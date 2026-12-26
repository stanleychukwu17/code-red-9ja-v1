import { Calendar, Camera, FileCode, HardDrive, MapPin, ShieldAlert } from "lucide-react";

type PreviewMediaMetadataStripProps = {
  agentMetaSource?: any;
  inecData?: any;
  showingAgentVideo?: boolean;
};

type ParsedMediaMeta = {
  captured_at?: string;
  device_model?: string;
  make?: string;
  model?: string;
  software?: string;
  creator?: string;
  producer?: string;
  author?: string;
  title?: string;
  mime_type?: string;
  file_name?: string;
  size_bytes?: number;
  width?: number;
  height?: number;
  duration_seconds?: number;
  latitude?: number;
  longitude?: number;
  file_last_modified?: string;
  date_time_original?: string;
};

function readText(val: any): string {
  if (typeof val === "string") return val.trim();
  if (val && typeof val === "object" && "String" in val && val.Valid) {
    return String(val.String ?? "").trim();
  }
  return "";
}

function readTimestamp(val: any): string {
  if (typeof val === "string") return val.trim();
  if (val && typeof val === "object" && "Time" in val && val.Valid) {
    return String(val.Time ?? "").trim();
  }
  return "";
}

function parseMetaJSON(raw: any): ParsedMediaMeta {
  if (!raw) return {};
  if (typeof raw === "object") return raw as ParsedMediaMeta;
  if (typeof raw === "string") {
    try {
      const parsed = JSON.parse(raw);
      return parsed && typeof parsed === "object" ? (parsed as ParsedMediaMeta) : {};
    } catch {
      return {};
    }
  }
  return {};
}

function formatDateTime(iso: string): string {
  if (!iso) return "";
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return iso;
  return date.toLocaleString("en-NG", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
}

function formatBytes(bytes?: number): string {
  if (!bytes || bytes <= 0) return "";
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

function MetaRow({
  icon,
  label,
  value,
  href,
}: {
  icon: React.ReactNode;
  label: string;
  value: string;
  href?: string;
}) {
  return (
    <div className="flex items-start justify-between gap-3 py-1.5 border-b border-border/50 last:border-b-0">
      <span className="inline-flex items-center gap-1.5 text-[11px] text-muted-foreground shrink-0">
        {icon}
        {label}
      </span>
      {href ? (
        <a
          href={href}
          target="_blank"
          rel="noreferrer"
          className="text-[11px] font-medium text-blue-600 hover:underline text-right truncate"
          title={value}
        >
          {value}
        </a>
      ) : (
        <span className="text-[11px] font-medium text-foreground text-right break-all tabular-nums">
          {value}
        </span>
      )}
    </div>
  );
}

function MetadataCard({
  badge,
  badgeClassName,
  capturedAt,
  deviceModel,
  meta,
}: {
  badge: string;
  badgeClassName: string;
  capturedAt: string;
  deviceModel: string;
  meta: ParsedMediaMeta;
}) {
  const effectiveCaptured = capturedAt || meta.captured_at || meta.date_time_original || "";
  const effectiveDevice =
    deviceModel || meta.device_model || [meta.make, meta.model].filter(Boolean).join(" ").trim();
  const software = [meta.software, meta.creator, meta.producer]
    .filter((v, i, arr) => Boolean(v) && arr.indexOf(v) === i)
    .join(" · ");
  const dimensions =
    meta.width && meta.height ? `${meta.width} × ${meta.height}` : "";
  const fileDetails = [
    dimensions,
    formatBytes(meta.size_bytes),
    meta.mime_type,
    meta.duration_seconds ? `${meta.duration_seconds.toFixed(1)}s` : "",
  ]
    .filter(Boolean)
    .join(" · ");
  const hasGps =
    typeof meta.latitude === "number" &&
    typeof meta.longitude === "number" &&
    Number.isFinite(meta.latitude) &&
    Number.isFinite(meta.longitude);
  const gpsText = hasGps
    ? `${meta.latitude!.toFixed(5)}, ${meta.longitude!.toFixed(5)}`
    : "";
  const lastModified = meta.file_last_modified ? formatDateTime(meta.file_last_modified) : "";

  const hasAny =
    Boolean(effectiveCaptured) ||
    Boolean(effectiveDevice) ||
    Boolean(software) ||
    Boolean(fileDetails) ||
    hasGps ||
    Boolean(lastModified) ||
    Boolean(meta.file_name);

  return (
    <div className="rounded-lg border border-border bg-muted/20 p-3.5 space-y-2">
      <div className="flex items-center justify-between gap-2">
        <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-[10px] font-semibold text-white ${badgeClassName}`}>
          {badge}
        </span>
        {meta.file_name && (
          <span className="text-[10px] text-muted-foreground truncate max-w-[60%]" title={meta.file_name}>
            {meta.file_name}
          </span>
        )}
      </div>

      {!hasAny ? (
        <p className="text-xs text-muted-foreground py-2">No capture metadata extracted.</p>
      ) : (
        <div>
          {effectiveCaptured && (
            <MetaRow
              icon={<Calendar className="size-3.5 shrink-0" />}
              label="Captured At"
              value={formatDateTime(effectiveCaptured)}
            />
          )}
          {effectiveDevice && (
            <MetaRow
              icon={<Camera className="size-3.5 shrink-0" />}
              label="Device / Model"
              value={effectiveDevice}
            />
          )}
          {software && (
            <MetaRow
              icon={<FileCode className="size-3.5 shrink-0" />}
              label="Software / Producer"
              value={software}
            />
          )}
          {fileDetails && (
            <MetaRow
              icon={<HardDrive className="size-3.5 shrink-0" />}
              label="File Details"
              value={fileDetails}
            />
          )}
          {hasGps && (
            <MetaRow
              icon={<MapPin className="size-3.5 shrink-0" />}
              label="GPS Location"
              value={gpsText}
              href={`https://www.google.com/maps?q=${meta.latitude},${meta.longitude}`}
            />
          )}
          {lastModified && (
            <MetaRow
              icon={<Calendar className="size-3.5 shrink-0" />}
              label="File Modified"
              value={lastModified}
            />
          )}
        </div>
      )}
    </div>
  );
}

// Displays forensic capture/device/file metadata side-by-side for the agent upload and INEC document.
export function PreviewMediaMetadataStrip({
  agentMetaSource,
  inecData,
  showingAgentVideo = false,
}: PreviewMediaMetadataStripProps) {
  if (!agentMetaSource && !inecData) return null;

  const agentCapturedAt = readTimestamp(
    showingAgentVideo ? agentMetaSource?.video_captured_at : agentMetaSource?.image_captured_at,
  );
  const agentDeviceModel = readText(
    showingAgentVideo ? agentMetaSource?.video_device_model : agentMetaSource?.image_device_model,
  );
  const agentMeta = parseMetaJSON(
    showingAgentVideo ? agentMetaSource?.video_metadata : agentMetaSource?.image_metadata,
  );

  const inecCapturedAt = readTimestamp(inecData?.document_captured_at);
  const inecDeviceModel = readText(inecData?.document_device_model);
  const inecMeta = parseMetaJSON(inecData?.document_metadata);

  return (
    <section className="px-5 py-4 border-t border-border bg-card space-y-3 shrink-0">
      <div className="flex items-center gap-2">
        <ShieldAlert className="size-4 text-emerald-500 shrink-0" />
        <h3 className="text-sm font-semibold text-foreground">
          Capture &amp; File Metadata
        </h3>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
        <MetadataCard
          badge={showingAgentVideo ? "Agent Video" : "Agent Image"}
          badgeClassName="bg-indigo-600"
          capturedAt={agentCapturedAt}
          deviceModel={agentDeviceModel}
          meta={agentMeta}
        />
        <MetadataCard
          badge="INEC Document"
          badgeClassName="bg-cyan-500"
          capturedAt={inecCapturedAt}
          deviceModel={inecDeviceModel}
          meta={inecMeta}
        />
      </div>
    </section>
  );
}
