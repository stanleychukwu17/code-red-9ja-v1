# National Election Digital Twin & Simulation Architecture (v3)

This blueprint documents the live-built **Free9ja** Election Simulation Engine, pre-generated 30k full-day storyline scripts, Asynq/Redis async runner, flattened `election-demo/` folder-ID media resolution, geopolitical prompt catalogs, and Phase 2 result-upload (`EC8A` / `EC8B` / `EC8C` / `EC8D`) roadmap.

> **Companion Prompt Catalogs:**
> - [IMAGE_PROMPTS_BY_ZONE.md](./IMAGE_PROMPTS_BY_ZONE.md) — 72 zone-specific smartphone photo prompts (`12` numbered scenario folders × `6` geopolitical zones)
> - [VIDEO_PROMPTS_BY_ZONE.md](./VIDEO_PROMPTS_BY_ZONE.md) — 72 zone-specific vertical `9:16` handheld phone video prompts (`12` numbered scenario folders × `6` geopolitical zones)

---

## 1. System Vision & Mental Model (v3)

```mermaid
flowchart TD
    subgraph S1["1. Synthetic Media & Asset Sync (Cloudflare R2 + Postgres)"]
        MEDIA["Generated Images & Videos\n(election-demo/1..12/{zone}-images & -videos)"]
        EC8A_POOL["Scraped 2023 INEC EC8As\n(Phase 2: Pre-Extracted Offline Once)"]
        R2_SYNC["R2 Sync -> asset_folders & media_assets\n(Resolved by folder_id, Strict Zone Match)"]
    end

    subgraph S2["2. Embedded 30k Storyline Engine (Go API)"]
        GEN["CLI Generator (scripts/simulation/generator)\n30k Full-Day Chronological Scripts"]
        EMBED["Embedded data/*.json.gz Pools\n(agent_good, disrupted_rescued/abandoned, supervisor)"]
        RESOLVER["asset_resolver.go\n(Exact Zone Lookup, Multi-Asset Dedup)"]
    end

    subgraph S3["3. Async Playback Runner (Asynq + Redis + Postgres)"]
        UI["apps/admin Simulation Console\n(TargetScope, DemoRunner, ResetUpdates)"]
        WORKER["Asynq TaskProcessSimulationFullDay\n(No Retries, Redis Lock & Progress Polling)"]
        PERSIST["playback_persister.go (Batch 2000)\n(updates, media, issues_main/each, script_runs)"]
    end

    subgraph S4["4. Live Free9ja War Room & Phase 2 Results"]
        FEED["Situation Room Live Field Updates & Issues"]
        MAP["National / State Heatmap & Health Check"]
        RESULTS["Phase 2: Dual EC8A Insert (10% Anomalies)\n+ EC8B/EC8C/EC8D Collation Reconciliation"]
    end

    MEDIA --> R2_SYNC
    EC8A_POOL --> R2_SYNC
    GEN --> EMBED --> WORKER
    R2_SYNC --> RESOLVER --> WORKER
    UI --> WORKER --> PERSIST
    PERSIST --> FEED
    PERSIST --> MAP
    EC8A_POOL --> RESULTS
```

> [!IMPORTANT]
> **The Two-Beat Executive Pitch Playbook**
> - **Beat 1 — Live Phone & Gemini OCR Moment (Separate)**: Demo one real agent on stage using `/give-update` and `/upload-result` to showcase the offline IndexedDB outbox, WebP compression, GPS check, R2 presigned upload, live Gemini EC8A extraction, earnings, and notifications.
> - **Beat 2 — Dynamic Digital Twin Replay (Built Engine)**: Dynamically scale assigned Polling Agents and Ward/LGA/State Supervisors via `SeedApprovedPartyAgents` (e.g. **12-State Showcase / 2 per Zone**, **~6,000 PUs** for a single state, or full **~176,000+ PUs** nationwide), then trigger the async full-day simulation purely against Postgres + static Cloudflare R2 URLs. Zero live INEC scraping, zero live Gemini OCR calls, and zero earnings/notification fan-out overhead during the live pitch.

---

## 2. Embedded 30k Full-Day Storyline Architecture

Instead of generating isolated single-wave updates, the engine assigns every simulated Polling Agent and Supervisor a complete chronological **DayScript** (`apps/api/internal/service/simulation/script_store.go`), generated via `apps/api/scripts/simulation/generator/main.go` and embedded directly into the Go binary via `//go:embed data/*.json.gz`.

### 2.1. The 5 Embedded Storyline Pools

| Story Pool (`Kind`) | Target Role (`ForWho`) | Story Arc |
| :--- | :--- | :--- |
| `agent_good` | `agent` | Arrival (`1: just_arrived`) -> Setup (`2: not_started`) -> Voting (`3: active`) -> Queue cutoff (`6: concluded`) -> Counting (`7: counting_sorting`) -> Declaration (`8: results_declared`) |
| `agent_disrupted_rescued` | `agent` | Starts normally, encounters `4: suspended` / `5: disrupted` with open issue (`is_emergency`), later resolves prior issue (`ResolvePriorIssues = true` with `ResolutionNote`), concludes & declares |
| `agent_disrupted_abandoned` | `agent` | Encounters severe security/violence/material disruption (`5: disrupted`, `is_emergency = true`), leaves unit active-issue unresolved without counting/declaration |
| `supervisor_good` | `supervisor` | RAC dispatch (`11: logistics`) -> Field checks (`10: field_monitoring`) -> Collation Centre (`9: collation_centre`, options `37–41`) |
| `supervisor_incident` | `supervisor` | Encounters `11: logistics` / `12: security` or `9: collation_centre` objection (`40`, issue `25`/`29`/`32`/`37`) with emergency flags |

### 2.2. Runtime Placeholder Rendering & `simulation_script_runs`
- Titles (`>= 2` meaningful words) and messages dynamically substitute `{pu_code}`, `{pu_name}`, `{ward}`, `{lga}`, `{state}`, `{area}`, `{tier}`, and `{form}` (`RenderScriptText`).
- Playback progress and assigned `script_id` / `script_kind` per unit are persisted in `simulation_script_runs` (`20261203152000_simulation_script_runs.sql`, unique on `(election_group_id, user_id, role_type)`).
- Every step carries a deterministic `offset_min` from election start so updates appear in realistic chronological order across the day.

### 2.3. Unified Deterministic Status & Issue IDs

| Role Scope | `role_type` | Status Categories (`id: slug`) | Status Option IDs | Issue Option IDs |
| :--- | :--- | :--- | :--- | :--- |
| **Polling Agent** | `polling_agent` | `1: just_arrived`<br/>`2: not_started`<br/>`3: active`<br/>`4: suspended`<br/>`5: disrupted`<br/>`6: concluded`<br/>`7: counting_sorting`<br/>`8: results_declared` | `1–6` (Not Started)<br/>`7–12` (Active)<br/>`13–17` (Suspended)<br/>`18–22` (Disrupted)<br/>`23–26` (Concluded)<br/>`27–31` (Counting)<br/>`32–36` (Declared) | Violence: `1–7`<br/>Technical/BVAS: `8–11`<br/>Logistics: `12–16`<br/>Malpractice: `17–24` |
| **Supervisors** | `ward_election_supervisor`<br/>`lga_election_supervisor`<br/>`state_election_supervisor` | `9: collation_centre`<br/>`10: field_monitoring`<br/>`11: logistics`<br/>`12: security` | `37–42` (Collation)<br/>`43–47` (Field)<br/>`48–51` (Logistics)<br/>`52–55` (Security) | Violence: `25–28`<br/>Technical: `29–31`<br/>Logistics: `32–35`<br/>Malpractice: `36–40` |

### 2.4. Stateful Issues Split Schema & Reset Safety
- `polling_unit_with_issues_main`: One active issue per `(user_id, election_group_id, issue_option_id)`. `update_id` uses `ON DELETE RESTRICT`.
- `polling_unit_with_issues_each`: Links every follow-up update post to `main_issue_id` (`ON DELETE CASCADE`).
- **Reset Behavior (`ResetUpdates`)**: Deletes `polling_unit_with_issues_main` **before** `polling_unit_updates`, clears `simulation_script_runs`, resets assignment/supervisor tracking timestamps, and asynchronously runs `VACUUM ANALYZE` on all 5 simulation tables (`polling_unit_updates`, `polling_unit_update_media`, `polling_unit_with_issues_main`, `polling_unit_with_issues_each`, `simulation_script_runs`).

---

## 3. Async Runner, Redis Progress & Admin UI

### 3.1. Admin Endpoints (`apps/api/internal/router/router.go`)
- `POST /api/v1/admin/seed/approved-party-agents` — Seeds approved polling agents & supervisors directly for a chosen election group, party, and states (with `only_unassigned_pus` and `max_per_state` options) and enrolls them into campaign/team groups.
- `POST /api/v1/admin/simulation/updates/stats` — Returns assigned agents/supervisors, simulated units, existing updates, embedded `script_counts`, and resolved `media_folders` / `total_media_assets` under `DefaultMediaRootPrefix = "election-demo"`.
- `POST /api/v1/admin/simulation/updates/run` — Acquires a per-`(election_group_id, party_id)` Redis lock (`simulationLockTTL = 25m`), initializes `SimulationJobStatus` in Redis, and enqueues `TaskProcessSimulationFullDay` via Asynq (with `MaxRetry(0)`).
- `GET /api/v1/admin/simulation/updates/status` — Returns live `SimulationJobStatus` phases (`queued`, `starting`, `resetting`, `loading_scope`, `planning`, `persisting`, `completed`, `failed`).
- `POST /api/v1/admin/simulation/updates/reset` — Wipes simulated updates, issues, and script runs for the scoped election group + party.

### 3.2. Modular Admin Console (`apps/admin/src/components/simulation/`)
- `TargetScopeSection.tsx`: Selects Election Group, Party, States (with **12-State Showcase / 2 per Zone** preset), `Max PUs per State`, `Only Unassigned PUs`, and triggers `SeedApprovedPartyAgents`.
- `SimulationScopeCoverage.tsx`: Displays live agent/supervisor coverage, script pool counts, and expandable resolved `election-demo/` folders.
- `DemoRunnerSection.tsx`: Controls `DisruptionRatePct`, `RescuedSharePct`, `SupervisorIncidentPct`, and `ResetBeforeRun`, then polls live Asynq/Redis progress every `1.5s`.
- `ResetUpdatesSection.tsx`: Two-step scope wipe confirmation.
- **Asset Explorer Batching**: `CreateAssetFolderDialog.tsx` and `AssetFolderSection.tsx` support batch folder creation and natural sorting (`1-just-arrived` .. `12-supervisor-security`) so creating all 144 R2 folders takes seconds.

---

## 4. Cloudflare R2 Folder Layout (`election-demo/`) & Strict Regional Matching (`north` / `south`)

Media resolution (`apps/api/internal/service/simulation/asset_resolver.go`) resolves media strictly by `asset_folders.id` under **`DefaultMediaRootPrefix = "election-demo"`** — with **strict exact-region matching (`north` vs. `south`, no cross-region fallback)** and deduplicated multi-asset picks.

### 4.1. Exact 12 Numbered Scenario Folders × 4 `{region}-{media}` Leaf Folders (48 Folders)

```text
r2://<bucket>/election-demo/
├── 1-just-arrived/                  -> statusSlug: just_arrived
├── 2-not-started/                   -> statusSlug: not_started
├── 3-active/                        -> statusSlug: active
├── 4-suspended/                     -> statusSlug: suspended
├── 5-disrupted/                     -> statusSlug: disrupted
├── 6-concluded/                     -> statusSlug: concluded
├── 7-counting-sorting/              -> statusSlug: counting_sorting
├── 8-results-declared/              -> statusSlug: results_declared
├── 9-supervisor-collation-centre/   -> statusSlug: collation_centre
├── 10-supervisor-field-monitoring/  -> statusSlug: field_monitoring
├── 11-supervisor-logistics/         -> statusSlug: logistics
└── 12-supervisor-security/          -> statusSlug: security
    │
    │   Each scenario folder contains these exact 4 leaf folders:
    ├── north-images/                (20 Northern states + FCT)
    ├── north-videos/
    ├── south-images/                (17 Southern states)
    └── south-videos/
```

### 4.2. Gemini / Nano Banana Weighted Prompt CLI (`promptgen`)
- **CLI Generator**: `apps/api/scripts/simulation/promptgen/main.go` generates clean natural-language `9:16` smartphone prompts (zero Midjourney flags) weighted by scenario frequency:
  - `3-active`: `600` prompts per region (`1,200` total)
  - Other 7 agent folders: `180` prompts per region (`2,520` total)
  - 4 supervisor folders: `100` prompts per region (`800` total)
  - **Total**: `4,520` unique prompts (`1` per line in each `prompt.txt`), configurable via `-active`, `-agent`, and `-supervisor` flags.

> [!NOTE]
> - **No Cross-Region Fallback**: A Polling Unit in Northern Nigeria only resolves from `north-images` / `north-videos`; Southern PUs only resolve from `south-images` / `south-videos`.
> - **Audio Voice Notes (Optional Future Addition)**: `zoneMediaTargets` in `asset_resolver.go` currently indexes `-images` and `-videos`. To add voice notes later, add `north-audios` / `south-audios` entries to `zoneMediaTargets`.
> - **6-Zone Reference Catalogs**: Detailed per-zone creative references remain in [IMAGE_PROMPTS_BY_ZONE.md](./IMAGE_PROMPTS_BY_ZONE.md) and [VIDEO_PROMPTS_BY_ZONE.md](./VIDEO_PROMPTS_BY_ZONE.md).

---

## 5. Phase 2: Result Upload (`EC8A` / `EC8B` / `EC8C` / `EC8D`) & 10% Anomaly Matrix

Once media assets and full-day updates are finalized, Phase 2 extends the simulation engine to **end-of-day result uploads and collation reconciliation** without live Gemini OCR or live INEC scraping.

```mermaid
flowchart LR
    RAW_2023["Scraped 2023 INEC EC8As\n(R2 Static Pool)"] --> OFFLINE_OCR["One-Time Offline Gemini OCR\n(Extract Boxes #1-#8 + Party Votes)"]
    OFFLINE_OCR --> POOL["Static Pre-Extracted EC8A Pool\n(R2 URL + Verified JSON)"]
    
    POOL --> CLEAN["90% Clean PUs:\nIdentical URL + Identical Scores"]
    POOL --> RIG["10% Scripted Anomalies:\nTampered INEC / Ghost Disrupted / Over-Vote"]

    CLEAN --> DUAL_INS["Dual DB Insert:\npolling_unit_results +\ninec_polling_unit_results"]
    RIG --> DUAL_INS

    DUAL_INS --> FINAL["election_polling_unit_final_results\n(matches_inec & mismatch_codes)"]
    DUAL_INS --> GEN_COLL["Programmatic EC8B/EC8C/EC8D Renderer\n(Summed PU Votes -> R2 PNG)"]
    GEN_COLL --> COLL_TBL["collation_results\n(EC8B, EC8C, EC8D + ~1% Variance)"]
```

### 5.1. The 10% High-Impact Anomaly & Rigging Matrix (`internal/constants/results.go`)

| Share | Scenario Type | `polling_unit_results` (Agent) | `inec_polling_unit_results` (INEC) | Resulting Signal |
| :--- | :--- | :--- | :--- | :--- |
| **90%** | **Clean Concluded Match** | `pu_outcome = 'concluded'`, `status = 'ai_verified'`, real R2 EC8A image + pre-extracted numbers | Identical static EC8A image URL + identical numbers | `matches_inec = TRUE`, `all_agents_matched = TRUE` |
| **~4%** | **INEC Vote / Tally Tampering** | Real pre-extracted EC8A scores & image | Tampered party scores or altered `votes_cast` / `ballot_papers_issued` | `matches_inec = FALSE`, `inec_mismatch_codes` (`party_votes_mismatch`, `vote_totals_mismatch`, `ballot_accounting_mismatch`) |
| **~3%** | **Ghost Result on Disrupted PU** | `pu_outcome = 'disrupted'` (`violence_thugs`, `materials_snatched`, `bvas_failure`, etc.) — paired with `agent_disrupted_abandoned` units | INEC table still contains a full result for that PU | `matches_inec = FALSE`, `inec_mismatch_codes = ['disrupted_pu_has_inec_result']` |
| **~2%** | **Arithmetic / Over-Voting Dispute** | `status = 'disputed'`, `dispute_codes` (`over_voting`, `vote_arithmetic_mismatch`, `used_ballots_mismatch`, `party_sum_mismatch`, `accredited_exceeds_registered`) | Matching or slightly differing INEC record | Populates Control Center Dispute Queue |
| **~1%** | **Collation Sheet Alteration** | Clean `EC8A` PU results underneath | Supervisor submits `EC8B` / `EC8C` / `EC8D` in `collation_results` with altered totals | Flags variance between summed `EC8A` rollups and `collation_results` |

> [!WARNING]
> **NEVER AI-Generate EC8A Sheets:** Do **NOT** use Midjourney, Flux, or any image generator for close-up Form EC8A sheets (`8-results-declared` or `/upload-result`). Gemini's verification flags `result_is_ai_generated` / `ai_generated_image`, and executives expect real INEC ink and serial stamps. Always use real scraped 2023 EC8A scans paired with one-time offline extracted JSON.

---

## 6. Explicit Lean Exclusions (No Bottlenecks During Live Pitch)
To keep 2,000-row batch persistence and full-state / national playback fast and Postgres/Redis clean:
- **Skip `DistributeTaskExtractPUResultAI`**: Results in Phase 2 will be inserted pre-verified (`ai_verified` or `disputed`) from the offline pre-extracted pool.
- **Skip `inec_grabber_service` live scraping**: INEC records are dual-inserted alongside agent records.
- **Skip `CalculateAgentEarnings`**: Avoids crediting thousands of simulated wallets during demos.
- **Skip `SendNotification` / `SendPartyNotification`**: Avoids flooding notification tables and Redis queues during bulk replay.
