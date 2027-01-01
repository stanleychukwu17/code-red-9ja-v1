import type { ExtractedMediaMetadata } from "./media-metadata";

// Lightweight native IndexedDB storage for offline outbox updates, results, and active issues
const DB_NAME = "election_offline_store";
const DB_VERSION = 1;
const UPDATES_STORE_NAME = "pending_updates";
const RESULTS_STORE_NAME = "pending_results";

export type OutboxUpdateItem = {
  id: string;
  assignmentId: number;
  pollingUnitId?: number;
  electionGroupId: number;
  partyId?: number;
  statusCategoryId: number;
  statusOptionId?: number;
  hasIssues: boolean;
  isEmergency?: boolean;
  issueAction: "none" | "link_existing" | "create_new";
  existingIssueIds?: number[];
  newIssueOptionIds?: number[];
  title?: string;
  message: string;
  latitude?: number;
  longitude?: number;
  accuracyMeters?: number;
  mediaFiles: {
    name: string;
    type: "image" | "video" | "audio";
    blob: Blob;
    durationSeconds?: number;
  }[];
  createdAt: number;
  syncStatus: "pending" | "syncing" | "failed";
  retryCount: number;
  lastError?: string;
};

export type ResultFormType = "EC8A" | "EC8B" | "EC8C" | "EC8D";

export type OutboxResultItem = {
  id: string;
  formType?: ResultFormType; // Defaults to EC8A for legacy queued items
  electionId: number;
  electionGroupId: number;
  pollingUnitId?: number;
  assignmentId?: number;
  puOutcome?: "concluded" | "disrupted";
  disruptionCode?: string;
  disruptionReason?: string;
  image?: {
    name: string;
    blob: Blob;
  };
  video?: {
    name: string;
    blob: Blob;
  };
  imageMetadata?: ExtractedMediaMetadata;
  videoMetadata?: ExtractedMediaMetadata;
  // Cached upload results so retries never re-upload already-stored files
  uploadedImage?: {
    file_id: number;
    public_url: string;
  };
  uploadedVideo?: {
    file_id: number;
    public_url: string;
  };
  // Set once the sheet/image submission succeeds so the separate video lane can attach the video later
  submittedResultId?: number;
  videoSyncStatus?: "pending" | "syncing" | "failed";
  videoRetryCount?: number;
  videoLastError?: string;
  nextVideoRetryAt?: number; // epoch ms backoff timestamp for automatic video retries
  createdAt: number;
  syncStatus: "pending" | "syncing" | "failed";
  retryCount: number;
  lastError?: string;
};

// Open or initialize IndexedDB instance
function openDB(): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    // SSR guard
    if (typeof window === "undefined" || !window.indexedDB) {
      reject(new Error("IndexedDB is not supported in this environment"));
      return;
    }

    // Open database connection
    const request = indexedDB.open(DB_NAME, DB_VERSION);

    // Schema setup on initial create or version bump
    request.onupgradeneeded = (event) => {
      const db = (event.target as IDBOpenDBRequest).result;

      // Object store for queueing situation updates offline
      if (!db.objectStoreNames.contains(UPDATES_STORE_NAME)) {
        const store = db.createObjectStore(UPDATES_STORE_NAME, { keyPath: "id" });

        // Indexes for status queries and chronological sorting
        store.createIndex("syncStatus", "syncStatus", { unique: false });
        store.createIndex("createdAt", "createdAt", { unique: false });
      }

      // Object store for queueing polling unit result uploads offline
      if (!db.objectStoreNames.contains(RESULTS_STORE_NAME)) {
        const resultsStore = db.createObjectStore(RESULTS_STORE_NAME, { keyPath: "id" });
        resultsStore.createIndex("syncStatus", "syncStatus", { unique: false });
        resultsStore.createIndex("electionId", "electionId", { unique: false });
      }
    };

    request.onsuccess = () => resolve(request.result);
    request.onerror = () => {
      // If browser already has a higher version than DB_VERSION, open at the existing version
      if (request.error?.name === "VersionError") {
        const fallbackRequest = indexedDB.open(DB_NAME);
        fallbackRequest.onsuccess = () => resolve(fallbackRequest.result);
        fallbackRequest.onerror = () => reject(fallbackRequest.error);
        return;
      }
      reject(request.error);
    };
  });
}

// Save a new pending update to the outbox
export async function saveToOutbox(item: OutboxUpdateItem): Promise<void> {
  const db = await openDB();
  return new Promise((resolve, reject) => {
    const tx = db.transaction(UPDATES_STORE_NAME, "readwrite");
    const store = tx.objectStore(UPDATES_STORE_NAME);
    const request = store.put(item);

    request.onsuccess = () => resolve();
    request.onerror = () => reject(request.error);
  });
}

// Retrieve all pending or failed outbox updates
export async function getPendingUpdates(): Promise<OutboxUpdateItem[]> {
  const db = await openDB();

  return new Promise((resolve, reject) => {
    const tx = db.transaction(UPDATES_STORE_NAME, "readonly");
    const store = tx.objectStore(UPDATES_STORE_NAME);
    const request = store.getAll();

    request.onsuccess = () => {
      const items = (request.result as OutboxUpdateItem[]) || [];
      resolve(items.filter((i) => i.syncStatus !== "syncing"));
    };

    request.onerror = () => reject(request.error);
  });
}

// Retrieve count of pending outbox items
export async function getOutboxCount(): Promise<number> {
  const db = await openDB();
  return new Promise((resolve, reject) => {
    const tx = db.transaction(UPDATES_STORE_NAME, "readonly");
    const store = tx.objectStore(UPDATES_STORE_NAME);
    const request = store.count();

    request.onsuccess = () => resolve(request.result);
    request.onerror = () => reject(request.error);
  });
}

// Update status of an outbox item
export async function updateOutboxItemStatus(
  id: string,
  syncStatus: "pending" | "syncing" | "failed",
  error?: string,
): Promise<void> {
  const db = await openDB();
  return new Promise((resolve, reject) => {
    const tx = db.transaction(UPDATES_STORE_NAME, "readwrite");
    const store = tx.objectStore(UPDATES_STORE_NAME);
    const getReq = store.get(id);

    getReq.onsuccess = () => {
      const item = getReq.result as OutboxUpdateItem;
      if (!item) {
        resolve();
        return;
      }

      item.syncStatus = syncStatus;
      if (syncStatus === "failed") {
        item.retryCount = (item.retryCount || 0) + 1;
        item.lastError = error;
      }

      const putReq = store.put(item);
      putReq.onsuccess = () => resolve();
      putReq.onerror = () => reject(putReq.error);
    };

    getReq.onerror = () => reject(getReq.error);
  });
}

// Remove an item from the outbox upon successful sync
export async function removeUpdateFromOutbox(id: string): Promise<void> {
  const db = await openDB();
  return new Promise((resolve, reject) => {
    const tx = db.transaction(UPDATES_STORE_NAME, "readwrite");
    const store = tx.objectStore(UPDATES_STORE_NAME);
    const request = store.delete(id);

    request.onsuccess = () => resolve();
    request.onerror = () => reject(request.error);
  });
}

// Save a new pending result upload to the outbox
export async function saveResultToOutbox(item: OutboxResultItem): Promise<void> {
  const db = await openDB();
  return new Promise((resolve, reject) => {
    const tx = db.transaction(RESULTS_STORE_NAME, "readwrite");
    const store = tx.objectStore(RESULTS_STORE_NAME);
    const request = store.put(item);

    request.onsuccess = () => resolve();
    request.onerror = () => reject(request.error);
  });
}

// Retrieve queued result uploads (optionally including items currently syncing)
export async function getPendingResults(includeSyncing = false): Promise<OutboxResultItem[]> {
  const db = await openDB();

  return new Promise((resolve, reject) => {
    const tx = db.transaction(RESULTS_STORE_NAME, "readonly");
    const store = tx.objectStore(RESULTS_STORE_NAME);
    const request = store.getAll();

    request.onsuccess = () => {
      const items = (request.result as OutboxResultItem[]) || [];
      resolve(includeSyncing ? items : items.filter((i) => i.syncStatus !== "syncing"));
    };
    request.onerror = () => reject(request.error);
  });
}

// Update sync status of a queued result upload
export async function updateResultOutboxItemStatus(
  id: string,
  syncStatus: "pending" | "syncing" | "failed",
  error?: string,
): Promise<void> {
  const db = await openDB();

  return new Promise((resolve, reject) => {
    const tx = db.transaction(RESULTS_STORE_NAME, "readwrite");
    const store = tx.objectStore(RESULTS_STORE_NAME);
    const getReq = store.get(id);

    getReq.onsuccess = () => {
      const item = getReq.result as OutboxResultItem;
      if (!item) {
        resolve();
        return;
      }

      item.syncStatus = syncStatus;
      if (syncStatus === "failed") {
        item.retryCount = (item.retryCount || 0) + 1;
        item.lastError = error;
      }

      const putReq = store.put(item);
      putReq.onsuccess = () => resolve();
      putReq.onerror = () => reject(putReq.error);
    };

    getReq.onerror = () => reject(getReq.error);
  });
}

// Patch arbitrary fields on a queued result upload (e.g. cached uploadedImage/uploadedVideo or submittedResultId)
export async function patchResultOutboxItem(
  id: string,
  patch: Partial<OutboxResultItem>,
): Promise<void> {
  const db = await openDB();

  return new Promise((resolve, reject) => {
    const tx = db.transaction(RESULTS_STORE_NAME, "readwrite");
    const store = tx.objectStore(RESULTS_STORE_NAME);
    const getReq = store.get(id);

    getReq.onsuccess = () => {
      const item = getReq.result as OutboxResultItem;
      if (!item) {
        resolve();
        return;
      }

      const updated: OutboxResultItem = { ...item, ...patch };
      const putReq = store.put(updated);
      putReq.onsuccess = () => resolve();
      putReq.onerror = () => reject(putReq.error);
    };

    getReq.onerror = () => reject(getReq.error);
  });
}

// Remove a result upload from the outbox upon successful sync
export async function removeResultFromOutbox(id: string): Promise<void> {
  const db = await openDB();

  return new Promise((resolve, reject) => {
    const tx = db.transaction(RESULTS_STORE_NAME, "readwrite");
    const store = tx.objectStore(RESULTS_STORE_NAME);
    const request = store.delete(id);

    request.onsuccess = () => resolve();
    request.onerror = () => reject(request.error);
  });
}

// Count unsynced situation updates and result uploads waiting in IndexedDB
export async function getPendingOutboxCounts(): Promise<{ updates: number; results: number; total: number }> {
  const db = await openDB();

  return new Promise((resolve, reject) => {
    const tx = db.transaction([UPDATES_STORE_NAME, RESULTS_STORE_NAME], "readonly");
    let updates = 0;
    let results = 0;

    const updatesReq = tx.objectStore(UPDATES_STORE_NAME).count();
    const resultsReq = tx.objectStore(RESULTS_STORE_NAME).count();

    updatesReq.onsuccess = () => {
      updates = updatesReq.result;
    };
    resultsReq.onsuccess = () => {
      results = resultsReq.result;
    };

    tx.oncomplete = () => {
      db.close();
      resolve({ updates, results, total: updates + results });
    };
    tx.onerror = () => {
      db.close();
      reject(tx.error);
    };
  });
}

// Clear all offline outbox object stores cleanly without deleteDatabase blocking
export async function clearOutbox(): Promise<void> {
  const db = await openDB();

  return new Promise((resolve, reject) => {
    const tx = db.transaction([UPDATES_STORE_NAME, RESULTS_STORE_NAME], "readwrite");
    tx.objectStore(UPDATES_STORE_NAME).clear();
    tx.objectStore(RESULTS_STORE_NAME).clear();

    tx.oncomplete = () => {
      db.close();
      resolve();
    };

    tx.onerror = () => {
      db.close();
      reject(tx.error);
    };
  });
}
