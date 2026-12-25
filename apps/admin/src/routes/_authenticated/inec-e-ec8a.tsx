import { useMemo, useRef, useState, type DragEvent } from "react";
import { createFileRoute } from "@tanstack/react-router";
import { useQuery } from "@tanstack/react-query";
import { Layout, PageHeader } from "@repo/ui/components/custom/AdminLayouts";
import { Button } from "@repo/ui/components/button";
import { useElectionGroups, useNigeriaStates } from "#/hooks";
import { getElectionsByGroup } from "#/lib/server/elections";
import { getLGAs } from "#/lib/server/lgas";
import { getWards } from "#/lib/server/wards";
import { getPollingUnits } from "#/lib/server/polling_units";
import { getPageHeader } from "#/lib/shared/meta";
import {
  CheckCircle2,
  FileSpreadsheet,
  Image as ImageIcon,
  MapPin,
  RotateCcw,
  Trash2,
  Upload,
} from "lucide-react";
import { toast } from "sonner";

export const Route = createFileRoute("/_authenticated/inec-e-ec8a")({
  head: () => getPageHeader({ title: "INEC E-EC8A" }),
  component: InecEEc8aPage,
});

const SELECT_CLASS =
  "w-full rounded-lg border border-c-20 bg-white px-3 py-2.5 text-[14px] text-c-100 outline-none transition-colors focus:border-[#3BA93B] disabled:cursor-not-allowed disabled:bg-c-5 disabled:text-c-40";

type GeoOption = {
  id: number;
  name: string;
  pu_code?: string;
  code?: string;
};

type ElectionOption = {
  id: number;
  name: string;
  scope?: string;
  state_id?: number | null;
};

function formatFileSize(bytes: number) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
}

function InecEEc8aPage() {
  const fileInputRef = useRef<HTMLInputElement>(null);

  const [electionGroupId, setElectionGroupId] = useState<number>(0);
  const [electionId, setElectionId] = useState<number>(0);
  const [stateId, setStateId] = useState<number>(0);
  const [lgaId, setLgaId] = useState<number>(0);
  const [wardId, setWardId] = useState<number>(0);
  const [pollingUnitId, setPollingUnitId] = useState<number>(0);

  const [file, setFile] = useState<File | null>(null);
  const [previewUrl, setPreviewUrl] = useState<string | null>(null);
  const [isDragging, setIsDragging] = useState(false);

  // 1. Election Groups & Nigerian States (shared admin hooks)
  const { data: electionGroups = [], isLoading: loadingGroups } = useElectionGroups();
  const { data: states = [], isLoading: loadingStates } = useNigeriaStates();

  // 2. Elections inside selected group
  const { data: elections = [], isLoading: loadingElections } = useQuery<ElectionOption[]>({
    queryKey: ["admin-inec-eec8a-elections", electionGroupId],
    enabled: electionGroupId > 0,
    queryFn: async () => {
      const res = await getElectionsByGroup({ data: { electionGroupId } });
      return (res?.data?.elections ?? []) as ElectionOption[];
    },
    staleTime: 5 * 60 * 1000,
  });

  // 3. LGAs inside selected state
  const { data: lgas = [], isLoading: loadingLGAs } = useQuery<GeoOption[]>({
    queryKey: ["admin-inec-eec8a-lgas", stateId],
    enabled: stateId > 0,
    queryFn: async () => {
      const res: any = await getLGAs({ data: { stateId, limit: 200 } });
      return (res?.data?.lgas ?? res?.data ?? []) as GeoOption[];
    },
    staleTime: 5 * 60 * 1000,
  });

  // 4. Wards inside selected LGA
  const { data: wards = [], isLoading: loadingWards } = useQuery<GeoOption[]>({
    queryKey: ["admin-inec-eec8a-wards", lgaId],
    enabled: lgaId > 0,
    queryFn: async () => {
      const res: any = await getWards({ data: { localGovernmentId: lgaId, limit: 200 } });
      return (res?.data?.wards ?? res?.data ?? []) as GeoOption[];
    },
    staleTime: 5 * 60 * 1000,
  });

  // 5. Polling Units inside selected ward
  const { data: pollingUnits = [], isLoading: loadingPUs } = useQuery<GeoOption[]>({
    queryKey: ["admin-inec-eec8a-pus", wardId],
    enabled: wardId > 0,
    queryFn: async () => {
      const res: any = await getPollingUnits({ data: { wardId } });
      return (res?.data?.polling_units ?? res?.data?.pollingUnits ?? res?.data ?? []) as GeoOption[];
    },
    staleTime: 5 * 60 * 1000,
  });

  // Cascading reset handlers so stale child selections never linger
  const handleGroupChange = (nextId: number) => {
    setElectionGroupId(nextId);
    setElectionId(0);
  };

  const handleStateChange = (nextId: number) => {
    setStateId(nextId);
    setLgaId(0);
    setWardId(0);
    setPollingUnitId(0);
  };

  const handleLgaChange = (nextId: number) => {
    setLgaId(nextId);
    setWardId(0);
    setPollingUnitId(0);
  };

  const handleWardChange = (nextId: number) => {
    setWardId(nextId);
    setPollingUnitId(0);
  };

  const applyFile = (nextFile: File | null) => {
    if (previewUrl) {
      URL.revokeObjectURL(previewUrl);
    }
    if (!nextFile) {
      setFile(null);
      setPreviewUrl(null);
      if (fileInputRef.current) fileInputRef.current.value = "";
      return;
    }
    if (!nextFile.type.startsWith("image/")) {
      toast.error("Please upload an image file (JPG, PNG, or WebP).");
      return;
    }
    setFile(nextFile);
    setPreviewUrl(URL.createObjectURL(nextFile));
  };

  const handleDrop = (e: DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    setIsDragging(false);
    const dropped = e.dataTransfer.files?.[0] ?? null;
    if (dropped) applyFile(dropped);
  };

  const handleResetAll = () => {
    setElectionGroupId(0);
    setElectionId(0);
    setStateId(0);
    setLgaId(0);
    setWardId(0);
    setPollingUnitId(0);
    applyFile(null);
  };

  const selectedSummary = useMemo(() => {
    const group = electionGroups.find((g) => g.id === electionGroupId);
    const election = elections.find((e) => e.id === electionId);
    const state = states.find((s) => s.id === stateId);
    const lga = lgas.find((l) => l.id === lgaId);
    const ward = wards.find((w) => w.id === wardId);
    const pu = pollingUnits.find((p) => p.id === pollingUnitId);
    return { group, election, state, lga, ward, pu };
  }, [electionGroups, elections, states, lgas, wards, pollingUnits, electionGroupId, electionId, stateId, lgaId, wardId, pollingUnitId]);

  const completedSteps = [
    electionGroupId > 0,
    electionId > 0,
    stateId > 0,
    lgaId > 0,
    wardId > 0,
    pollingUnitId > 0,
    Boolean(file),
  ].filter(Boolean).length;

  const isReadyToSubmit = completedSteps === 7;

  const handleSubmit = () => {
    if (!isReadyToSubmit) return;
    toast.info("UI ready — backend upload endpoint for INEC E-EC8A is not wired yet.");
  };

  return (
    <Layout>
      <PageHeader title="INEC E-EC8A" />

      <div className="space-y-6 pb-16">
        {/* Intro banner */}
        <div className="rounded-xl border border-c-15 bg-white p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
          <div className="flex items-start gap-3">
            <div className="p-2.5 rounded-xl bg-[#3BA93B]/10 text-[#3BA93B] shrink-0">
              <FileSpreadsheet className="size-5" />
            </div>
            <div>
              <h2 className="text-[16px] font-semibold text-c-100">
                Mock INEC Form E-EC8A Upload
              </h2>
              <p className="text-[13px] text-c-50 mt-0.5">
                Select the election and polling unit, attach an EC8A result sheet image, and submit to simulate an INEC E-EC8A upload.
              </p>
            </div>
          </div>

          <div className="flex items-center gap-3 shrink-0">
            <span className="inline-flex items-center gap-1.5 rounded-full bg-c-5 border border-c-15 px-3 py-1 text-[12px] font-medium text-c-80 tabular-nums">
              {isReadyToSubmit && <CheckCircle2 className="size-3.5 text-[#3BA93B]" />}
              {completedSteps} / 7 complete
            </span>
            <button
              type="button"
              onClick={handleResetAll}
              className="inline-flex items-center gap-1.5 rounded-lg border border-c-20 px-3 py-1.5 text-[13px] font-medium text-c-80 hover:bg-c-5 transition-colors cursor-pointer"
            >
              <RotateCcw className="size-3.5" />
              Reset
            </button>
          </div>
        </div>

        {/* Main 2-column form */}
        <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-start">
          {/* Left: Election & Location Selects */}
          <div className="lg:col-span-7 rounded-xl border border-c-15 bg-white p-6 space-y-6">
            {/* Section 1: Election */}
            <div className="space-y-4">
              <div>
                <h3 className="text-[15px] font-semibold text-c-100">
                  1. Election Details
                </h3>
                <p className="text-[12px] text-c-50 mt-0.5">
                  Choose the election group and the specific election contest.
                </p>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label className="block text-[13px] font-medium text-c-80 mb-1.5">
                    Election Group
                  </label>
                  <select
                    value={electionGroupId}
                    onChange={(e) => handleGroupChange(Number(e.target.value))}
                    disabled={loadingGroups}
                    className={SELECT_CLASS}
                  >
                    <option value={0}>
                      {loadingGroups ? "Loading election groups..." : "Select election group..."}
                    </option>
                    {electionGroups.map((eg) => (
                      <option key={eg.id} value={eg.id}>
                        {eg.name} (#{eg.id})
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <label className="block text-[13px] font-medium text-c-80 mb-1.5">
                    Election
                  </label>
                  <select
                    value={electionId}
                    onChange={(e) => setElectionId(Number(e.target.value))}
                    disabled={electionGroupId === 0 || loadingElections}
                    className={SELECT_CLASS}
                  >
                    <option value={0}>
                      {electionGroupId === 0
                        ? "Select election group first..."
                        : loadingElections
                          ? "Loading elections..."
                          : "Select election..."}
                    </option>
                    {elections.map((el) => (
                      <option key={el.id} value={el.id}>
                        {el.name}
                      </option>
                    ))}
                  </select>
                </div>
              </div>
            </div>

            <div className="border-t border-c-10" />

            {/* Section 2: Location */}
            <div className="space-y-4">
              <div>
                <h3 className="text-[15px] font-semibold text-c-100">
                  2. Polling Unit Location
                </h3>
                <p className="text-[12px] text-c-50 mt-0.5">
                  Drill down from state to the exact polling unit for this EC8A sheet.
                </p>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label className="block text-[13px] font-medium text-c-80 mb-1.5">
                    State
                  </label>
                  <select
                    value={stateId}
                    onChange={(e) => handleStateChange(Number(e.target.value))}
                    disabled={loadingStates}
                    className={SELECT_CLASS}
                  >
                    <option value={0}>
                      {loadingStates ? "Loading states..." : "Select state..."}
                    </option>
                    {states.map((s) => (
                      <option key={s.id} value={s.id}>
                        {s.name}
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <label className="block text-[13px] font-medium text-c-80 mb-1.5">
                    LGA
                  </label>
                  <select
                    value={lgaId}
                    onChange={(e) => handleLgaChange(Number(e.target.value))}
                    disabled={stateId === 0 || loadingLGAs}
                    className={SELECT_CLASS}
                  >
                    <option value={0}>
                      {stateId === 0
                        ? "Select state first..."
                        : loadingLGAs
                          ? "Loading LGAs..."
                          : "Select LGA..."}
                    </option>
                    {lgas.map((l) => (
                      <option key={l.id} value={l.id}>
                        {l.name}
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <label className="block text-[13px] font-medium text-c-80 mb-1.5">
                    Ward
                  </label>
                  <select
                    value={wardId}
                    onChange={(e) => handleWardChange(Number(e.target.value))}
                    disabled={lgaId === 0 || loadingWards}
                    className={SELECT_CLASS}
                  >
                    <option value={0}>
                      {lgaId === 0
                        ? "Select LGA first..."
                        : loadingWards
                          ? "Loading wards..."
                          : "Select ward..."}
                    </option>
                    {wards.map((w) => (
                      <option key={w.id} value={w.id}>
                        {w.name}
                      </option>
                    ))}
                  </select>
                </div>

                <div>
                  <label className="block text-[13px] font-medium text-c-80 mb-1.5">
                    Polling Unit
                  </label>
                  <select
                    value={pollingUnitId}
                    onChange={(e) => setPollingUnitId(Number(e.target.value))}
                    disabled={wardId === 0 || loadingPUs}
                    className={SELECT_CLASS}
                  >
                    <option value={0}>
                      {wardId === 0
                        ? "Select ward first..."
                        : loadingPUs
                          ? "Loading polling units..."
                          : "Select polling unit..."}
                    </option>
                    {pollingUnits.map((pu) => (
                      <option key={pu.id} value={pu.id}>
                        {pu.pu_code ? `${pu.pu_code} — ${pu.name}` : pu.name}
                      </option>
                    ))}
                  </select>
                </div>
              </div>
            </div>

            {/* Selected location breadcrumb */}
            {(selectedSummary.state || selectedSummary.election) && (
              <div className="rounded-lg bg-c-5 border border-c-15 p-3.5 flex items-start gap-2.5 text-[12px] text-c-80">
                <MapPin className="size-4 text-[#3BA93B] shrink-0 mt-0.5" />
                <div className="space-y-0.5 min-w-0">
                  {selectedSummary.election && (
                    <p className="font-semibold text-c-100 truncate">
                      {selectedSummary.group?.name} &rarr; {selectedSummary.election.name}
                    </p>
                  )}
                  <p className="text-c-60 truncate">
                    {[
                      selectedSummary.state?.name,
                      selectedSummary.lga?.name,
                      selectedSummary.ward?.name,
                      selectedSummary.pu
                        ? `${selectedSummary.pu.pu_code ? `${selectedSummary.pu.pu_code} ` : ""}${selectedSummary.pu.name}`
                        : null,
                    ]
                      .filter(Boolean)
                      .join(" / ")}
                  </p>
                </div>
              </div>
            )}
          </div>

          {/* Right: EC8A Upload & Submit */}
          <div className="lg:col-span-5 rounded-xl border border-c-15 bg-white p-6 space-y-5">
            <div>
              <h3 className="text-[15px] font-semibold text-c-100">
                3. Form EC8A Sheet Image
              </h3>
              <p className="text-[12px] text-c-50 mt-0.5">
                Upload a clear photo or scan of the signed Form EC8A (JPG, PNG, or WebP).
              </p>
            </div>

            <input
              ref={fileInputRef}
              type="file"
              accept="image/jpeg,image/png,image/webp"
              onChange={(e) => applyFile(e.target.files?.[0] ?? null)}
              className="hidden"
            />

            {!previewUrl ? (
              <div
                role="button"
                tabIndex={0}
                onClick={() => fileInputRef.current?.click()}
                onKeyDown={(e) => {
                  if (e.key === "Enter" || e.key === " ") {
                    e.preventDefault();
                    fileInputRef.current?.click();
                  }
                }}
                onDragOver={(e) => {
                  e.preventDefault();
                  setIsDragging(true);
                }}
                onDragLeave={() => setIsDragging(false)}
                onDrop={handleDrop}
                className={`rounded-xl border-2 border-dashed p-8 text-center transition-colors cursor-pointer ${isDragging
                  ? "border-[#3BA93B] bg-[#3BA93B]/5"
                  : "border-c-20 bg-c-5/50 hover:border-[#3BA93B]/60 hover:bg-[#3BA93B]/[0.03]"
                  }`}
              >
                <div className="mx-auto size-12 rounded-full bg-white border border-c-15 flex items-center justify-center mb-3 shadow-xs">
                  <Upload className="size-5 text-[#3BA93B]" />
                </div>
                <p className="text-[14px] font-semibold text-c-100">
                  Click to upload or drag &amp; drop
                </p>
                <p className="text-[12px] text-c-50 mt-1">
                  JPG, PNG, or WebP result sheet photo
                </p>
              </div>
            ) : (
              <div className="rounded-xl border border-c-15 overflow-hidden bg-c-5">
                <div className="relative h-64 bg-c-10 flex items-center justify-center">
                  <img
                    src={previewUrl}
                    alt="EC8A preview"
                    className="h-full w-full object-contain"
                  />
                </div>
                <div className="p-3 flex items-center justify-between gap-3 bg-white border-t border-c-15">
                  <div className="flex items-center gap-2 min-w-0">
                    <ImageIcon className="size-4 text-[#3BA93B] shrink-0" />
                    <div className="min-w-0">
                      <p className="text-[13px] font-medium text-c-100 truncate">
                        {file?.name}
                      </p>
                      <p className="text-[11px] text-c-50 tabular-nums">
                        {file ? formatFileSize(file.size) : ""}
                      </p>
                    </div>
                  </div>
                  <div className="flex items-center gap-1.5 shrink-0">
                    <button
                      type="button"
                      onClick={() => fileInputRef.current?.click()}
                      className="rounded-lg border border-c-20 px-2.5 py-1 text-[12px] font-medium text-c-80 hover:bg-c-5 cursor-pointer"
                    >
                      Replace
                    </button>
                    <button
                      type="button"
                      onClick={() => applyFile(null)}
                      className="p-1.5 rounded-lg text-c-50 hover:text-red-600 hover:bg-red-50 transition-colors cursor-pointer"
                      aria-label="Remove image"
                    >
                      <Trash2 className="size-4" />
                    </button>
                  </div>
                </div>
              </div>
            )}

            <Button
              type="button"
              onClick={handleSubmit}
              disabled={!isReadyToSubmit}
              className="w-full h-11 rounded-lg bg-[#3BA93B] hover:bg-[#329332] text-white font-semibold text-[14px] disabled:opacity-50"
            >
              <Upload className="size-4 mr-2" />
              Upload E-EC8A Result
            </Button>

            {!isReadyToSubmit && (
              <p className="text-center text-[12px] text-c-50">
                Complete all 6 selections and attach an EC8A image to enable upload.
              </p>
            )}
          </div>
        </div>
      </div>
    </Layout>
  );
}
