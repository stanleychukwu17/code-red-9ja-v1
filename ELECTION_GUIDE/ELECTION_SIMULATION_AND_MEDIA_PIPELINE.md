# National Election Digital Twin & Simulation Architecture (v2)

This blueprint defines the upgraded simulation engine, unified Polling Agent + Supervisor script matrix, Cloudflare R2 / `media_assets` tag taxonomy, AI prompt catalog, and static pre-extracted 2023 INEC Form EC8A / EC8B / EC8C / EC8D data pipeline for **Free9ja**.

---

## 1. System Vision & Mental Model (v2)

```mermaid
flowchart TD
    subgraph S1["1. Offline Asset Prep (One-Time)"]
        SYNTH["~4,000 Synthetic Media Assets\n(Images, 9:16 Videos, Voice Notes)"]
        SCRAPED["Scraped 2023 INEC EC8As\n(Pre-Extracted Once Offline)"]
        COLL_SHEETS["Programmatic EC8B / EC8C / EC8D\nCollation Sheet Renders"]
        R2_DB["Cloudflare R2 + Postgres\n(asset_folders & media_assets GIN tags)"]
    end

    subgraph S2["2. Scenario & Script Engine"]
        ROLES["Unified Role Timelines\n(Polling Agents + Ward/LGA/State Supervisors)"]
        CADENCE["18-Slot Schedule (08:00-17:00)\n+ Counting & Collation (17:00-20:00)"]
        ANOMALY["10% Scripted Rigging & Disruption\n(Mismatches, Ghost Results, Over-Voting)"]
    end

    subgraph S3["3. Lean Digital Twin Engine (Direct DB / Zero Live External Calls)"]
        UPDATES["Updates Writer\n(polling_unit_updates, media, issues)"]
        RESULTS["Dual Result Writer\n(polling_unit_results + inec_polling_unit_results)"]
        COLL_WRITE["Collation Writer\n(collation_results: EC8B, EC8C, EC8D)"]
    end

    subgraph S4["4. Live Free9ja War Room"]
        FEED["Situation Room Feed & Emergency Alerts"]
        MAP["National Heatmap & Geo Turnout"]
        MISMATCH["INEC Mismatch & Control Center Dispute Queue"]
        RECON["Bottom-Up EC8A vs EC8B/EC8C/EC8D Reconciliation"]
    end

    SYNTH --> R2_DB
    SCRAPED --> R2_DB
    COLL_SHEETS --> R2_DB
    R2_DB --> S2
    ROLES --> CADENCE --> ANOMALY
    ANOMALY --> S3
    UPDATES --> FEED
    UPDATES --> MAP
    RESULTS --> MISMATCH
    COLL_WRITE --> RECON
```

> [!IMPORTANT]
> **The Two-Beat Executive Pitch Playbook**
> - **Beat 1 — Live Phone & Gemini OCR Moment (Separate)**: Demo one real agent on stage using `/give-update` and `/upload-result` to showcase the offline IndexedDB outbox, WebP compression, GPS check, R2 presigned upload, live Gemini EC8A extraction, earnings, and notifications.
> - **Beat 2 — Dynamic Digital Twin Replay (This Pipeline)**: Dynamically scale simulated Polling Agents and Ward/LGA/State Supervisors to match the pitch scope (e.g., **~6,000 PUs** when showcasing a single state up to all **~176,000+ PUs** nationwide across 36 States + FCT), running purely against Postgres + static Cloudflare R2 URLs. Zero live INEC scraping, zero live Gemini OCR calls, and zero earnings/notification fan-out overhead during the live pitch.

---

## 2. Unified Role Taxonomy & 18-Slot Election Day Timeline

All updates now flow through the unified `polling_unit_updates` pipeline (`20260702115000_polling_unit_updates.sql` and `update-options.ts`), supporting both **Polling Unit Agents** (`for_who = 'agent'`) and **Supervisors** (`for_who = 'supervisor'`).

### 2.1. Deterministic Status & Issue IDs

| Role Scope | `role_type` | Status Categories (`id: slug`) | Status Option IDs | Issue Option IDs |
| :--- | :--- | :--- | :--- | :--- |
| **Polling Agent** | `polling_agent` | `1: just_arrived`<br/>`2: not_started`<br/>`3: active`<br/>`4: suspended`<br/>`5: disrupted`<br/>`6: concluded`<br/>`7: counting_sorting`<br/>`8: results_declared` | `1–6` (Not Started)<br/>`7–12` (Active)<br/>`13–17` (Suspended)<br/>`18–22` (Disrupted)<br/>`23–26` (Concluded)<br/>`27–31` (Counting)<br/>`32–36` (Declared) | Violence: `1–7`<br/>Technical/BVAS: `8–11`<br/>Logistics: `12–16`<br/>Malpractice: `17–24` |
| **Supervisors** | `ward_election_supervisor`<br/>`lga_election_supervisor`<br/>`state_election_supervisor` | `9: collation_centre`<br/>`10: field_monitoring`<br/>`11: logistics`<br/>`12: security` | `37–42` (Collation)<br/>`43–47` (Field)<br/>`48–51` (Logistics)<br/>`52–55` (Security) | Violence: `25–28`<br/>Technical: `29–31`<br/>Logistics: `32–35`<br/>Malpractice: `36–40` |

### 2.2. The 18-Slot Schedule + Collation Window

Matching `update_schedule_config` (`target_updates_count: 18`, `start_time: "08:00"`, `end_time: "17:00"`, `interval_minutes: 30`) plus evening declaration & collation:

| Window | Slots | Agent Behaviour (`polling_agent`) | Supervisor Behaviour (`ward`/`lga`/`state`) |
| :--- | :--- | :--- | :--- |
| **07:30 – 08:30** | Slots 1–2 | `1: just_arrived` -> `2: not_started` (options `1–5`: RAC delivery, setup, early queue) | `11: logistics` (`48`, `50`: RAC distribution monitoring; issues `32`, `34`) |
| **08:30 – 12:30** | Slots 3–10 | `3: active` (`7–11`: peaceful voting, queues, slow BVAS); ~8% enter `4: suspended` (`13–16`) | `10: field_monitoring` (`43–46`: routine inspection, agent support) |
| **12:30 – 14:30** | Slots 11–14 | Peak midday updates; ~3% hotspot PUs hit `5: disrupted` (`18–21`) with `is_emergency = TRUE` | `12: security` (`52–54`) & `11: logistics` (`49`: widespread BVAS failure, issue `29`) |
| **14:30 – 17:00** | Slots 15–18 | `6: concluded` (`23–25`) -> `7: counting_sorting` (`27–30`: public sorting/tallying, darkness) | `9: collation_centre` (`37–38`: arrived at collation centre, receiving EC8A/B/C) |
| **17:00 – 20:00** | Post-Slot | `8: results_declared` (`32–35`) + `polling_unit_results` EC8A upload | `9: collation_centre` (`39–41`: collation in progress, objections, EC8B/C/D signed) + `collation_results` upload |

### 2.3. Update Payload Integrity Rules
- **Headline (`title`)**: Must be a **meaningful, context-specific headline directly related to the update's status, issue, and location** (e.g., `"BVAS facial failure at PU 018"`, `"Smooth morning voting in Ikeja Ward 4"`, `"URGENT: Ballot box snatched at PU 011"`) — never generic filler — while also satisfying the `>= 2` word client validation in `give-update/index.tsx`.
- **Assignment Linkage**: Populate `assignment_id` for `polling_agent` rows; keep `assignment_id = NULL` for all supervisor rows.
- **Emergency Flag (`is_emergency`)**: Set `TRUE` on critical incidents (e.g., issue options `1–3`, `5`, `18`, `20`, `25`, `26`, `37` or status `5: disrupted` / `12: security`).
- **GPS Jitter**: Generate `latitude`, `longitude`, and `accuracy_meters` (`5–25m`) by applying a realistic `±15m–60m` jitter around each Polling Unit's real coordinates (with ~2% intentional out-of-range anomalies for realism).
- **Stateful Issues (`polling_unit_with_issues`)**: When a PU opens an issue (`is_active = TRUE`), resolve ~60% of `technical`/`logistics` issues in a later slot (`is_active = FALSE`, `time_issue_ended`, `resolution_notes`) while leaving critical disruptions active.

---

## 3. The 10% High-Impact Anomaly & Rigging Matrix

To ensure any state or LGA a party executive inspects immediately reveals actionable intelligence, **90%** of Polling Units run clean while **10%** execute scripted anomaly scenarios matching `apps/api/internal/constants/results.go`:

| Share | Scenario Type | `polling_unit_results` (Agent) | `inec_polling_unit_results` (INEC) | Resulting Signal in `election_polling_unit_final_results` / `collation_results` |
| :--- | :--- | :--- | :--- | :--- |
| **90%** | **Clean Concluded Match** | `pu_outcome = 'concluded'`, `status = 'ai_verified'`, real R2 EC8A image + pre-extracted numbers | Identical static EC8A image URL + identical numbers | `matches_inec = TRUE`, `all_agents_matched = TRUE` |
| **~4%** | **INEC Vote / Tally Tampering** | Real pre-extracted EC8A scores & image | Tampered party scores (`+120` shifted to rival, or altered `votes_cast` / `ballot_papers_issued`) | `matches_inec = FALSE`, `inec_mismatch_codes = ['party_votes_mismatch']` (or `['vote_totals_mismatch']`, `['ballot_accounting_mismatch']`) |
| **~3%** | **Ghost Result on Disrupted PU** | `pu_outcome = 'disrupted'`, `disruption_code` (`violence_thugs`, `materials_snatched`, `bvas_failure`, `officials_absent`, `inec_official_cancelled_election`) + video/audio proof + `is_emergency = TRUE` update | INEC table still contains a full result for the disrupted PU | `pu_outcome = 'disrupted'`, `matches_inec = FALSE`, `inec_mismatch_codes = ['disrupted_pu_has_inec_result']` |
| **~2%** | **Arithmetic / Over-Voting Dispute** | `status = 'disputed'`, `dispute_codes` (`over_voting`, `vote_arithmetic_mismatch`, `used_ballots_mismatch`, `party_sum_mismatch`, `accredited_exceeds_registered`) | Matching or slightly differing INEC record | Populates Control Center Dispute Queue with `disputed_reason` |
| **~1%** | **Collation Sheet Alteration** | Clean `EC8A` PU results underneath | Supervisor submits `EC8B` / `EC8C` / `EC8D` in `collation_results` with altered candidate totals (`issue_option_id = 37`) | Side-by-side reconciliation flags variance between summed `EC8A` rollups and `collation_results` |

---

## 4. Cloudflare R2 Folder Layout & Native `media_assets` Tag Taxonomy

Drop any external `manifest.json`. Store and curate all ~4,000 demo media files and scraped EC8A/collation sheets directly in **Cloudflare R2** and index them in Postgres `asset_folders` and `media_assets` via `SyncFromR2` (`20260926110000_asset_folders_and_media_assets.sql`).

> [!NOTE]
> `DetectFileType` in `apps/api/internal/service/media_assets/assets_service.go` already categorizes `image`, `video`, and `audio` (`mp3`, `wav`, `ogg`, `aac`, `flac`). If any voice notes are exported as `.m4a`, add `"m4a"` to the `"audio"` switch case in `DetectFileType` before syncing.

### 4.1. R2 Directory Hierarchy
```text
r2://<bucket>/demo/
├── images/
│   ├── agent/
│   │   ├── just_arrived/
│   │   ├── not_started/
│   │   ├── active/
│   │   ├── suspended/
│   │   ├── disrupted/
│   │   ├── concluded/
│   │   ├── counting_sorting/
│   │   └── results_declared/          <-- Pasted EC8A photos / crowd celebration (NOT AI-generated EC8As)
│   └── supervisor/
│       ├── collation_centre/
│       ├── field_monitoring/
│       ├── logistics/
│       └── security/
├── videos/
│   ├── agent/
│   │   ├── active/
│   │   ├── suspended/
│   │   ├── disrupted/
│   │   └── counting_sorting/
│   └── supervisor/
│       ├── collation_centre/
│       ├── logistics/
│       └── security/
├── audios/
│   ├── north_west/
│   ├── north_east/
│   ├── north_central/
│   ├── south_west/
│   ├── south_east/
│   └── south_south/
├── ec8a/
│   └── 2023_scraped/                  <-- Real 2023 INEC EC8A scans (paired offline with extracted JSON)
└── collation/
    ├── ec8b/                          <-- Programmatically rendered Ward sheets
    ├── ec8c/                          <-- Programmatically rendered LGA sheets
    └── ec8d/                          <-- Programmatically rendered State sheets
```

### 4.2. Structured `media_assets.tags TEXT[]` Schema
Tag each asset in `media_assets.tags` (backed by `idx_media_assets_tags` GIN index) using deterministic `key:value` tags:

- **Scope**: `demo`
- **Role**: `role:agent` | `role:supervisor`
- **Status**: `status:just_arrived` | `status:not_started` | `status:active` | `status:suspended` | `status:disrupted` | `status:concluded` | `status:counting_sorting` | `status:results_declared` | `status:collation_centre` | `status:field_monitoring` | `status:logistics` | `status:security`
- **Issue**: `issue:violence` | `issue:technical` | `issue:logistics` | `issue:malpractice`
- **Severity**: `emergency:true` | `emergency:false`
- **Geopolitical Zone**: `zone:north_west` | `zone:north_east` | `zone:north_central` | `zone:south_west` | `zone:south_east` | `zone:south_south`
- **Time of Day**: `time:morning` | `time:midday` | `time:afternoon` | `time:dusk` | `time:night`
- **Setting**: `setting:school` | `setting:open_space` | `setting:collation_hall`

#### Example Fast GIN Tag Lookup Query
```sql
SELECT id, public_url, file_type, duration_seconds, file_size_bytes
FROM media_assets
WHERE file_type = $1
  AND tags @> ARRAY['demo', $2, $3, $4] -- e.g. 'role:agent', 'status:disrupted', 'zone:south_south'
ORDER BY random()
LIMIT 1;
```
*(Fallback progressively from `[role, status, zone, time]` -> `[role, status, zone]` -> `[role, status]` so every scenario always resolves an asset.)*

---

## 5. AI Prompt Catalog Templates (Images, Videos, Voice Notes & Text)

> [!WARNING]
> **CRITICAL RULE FOR EC8A FORMS:** Do **NOT** generate Form EC8A images with Midjourney, Flux, or any image generator. Gemini's verification pipeline flags synthetic forms (`result_is_ai_generated` / `ai_generated_image`), and party executives inspecting zoomed-in result sheets expect real INEC ink and serial stamps. Use real scraped 2023 EC8A scans in `demo/ec8a/2023_scraped/` exclusively for PU results.

### 5.1. Image Prompts (Flux.1 / Midjourney v6)
*Style rule: Always specify budget Android smartphone optics (Tecno Camon / Infinix), harsh West African daylight or fluorescent hall lighting, natural dust, and `9:16` or `4:5` mobile framing.*

1. **Agent — Morning Setup (`role:agent`, `status:not_started`, `time:morning`)**
   ```text
   Candid smartphone photo taken on an Infinix phone at 7:45 AM in a Nigerian public primary school courtyard in {state_region}. Blue INEC ballot boxes and collapsed cardboard voting cubicles beside a plastic folding table. Two young NYSC ad-hoc staff in green INEC reflective vests organizing voter register sheets while early voters sit on wooden benches under a mango tree. Harsh morning sunlight, raw unedited mobile photo --ar 9:16 --v 6.0 --style raw
   ```
2. **Agent — Peaceful Active Voting (`role:agent`, `status:active`, `time:midday`)**
   ```text
   Candid eye-level mobile phone photo of an orderly queue of Nigerian voters standing in a dusty open compound polling unit in {state_region}. Everyday casual clothing, ankara wraps, polo shirts, sun umbrellas. INEC canopy banner visible in background, security officer in black police uniform standing calmly near the entrance. Natural midday glare, slight motion blur, authentic smartphone camera --ar 9:16 --v 6.0 --style raw
   ```
3. **Agent — BVAS Malfunction (`role:agent`, `status:suspended`, `issue:technical`, `time:midday`)**
   ```text
   Close-up handheld smartphone photo over a voter's shoulder showing an INEC BVAS biometric tablet held by a female NYSC presiding officer in green vest. Screen displays accreditation retry prompt. Anxious Nigerian voters leaning in around the wooden desk in a crowded outdoor polling unit. Authentic daylight, unpolished phone camera grain --ar 9:16 --v 6.0 --style raw
   ```
4. **Agent — Security Disruption (`role:agent`, `status:disrupted`, `issue:violence`, `emergency:true`)**
   ```text
   Shaky urgent smartphone photo from a distance at a chaotic Nigerian outdoor polling unit. Overturned plastic chairs on red earth, scattered papers, people hurrying away toward a school building gate, billowing dust. Authentic low-res mobile compression and motion blur, documentary journalism style --ar 9:16 --v 6.0 --style raw
   ```
5. **Agent — Dusk Ballot Counting (`role:agent`, `status:counting_sorting`, `time:dusk`)**
   ```text
   Raw mobile phone photo taken at twilight in an open Nigerian school veranda. Crowd of citizens and party agents holding smartphone flashlights over a wooden table covered with stacked paper ballot piles. Presiding officer holding a thumbprinted ballot high for public verification. Warm dusk shadows, smartphone flash glare, realistic noise --ar 9:16 --v 6.0 --style raw
   ```
6. **Supervisor — Ward/LGA Collation Centre (`role:supervisor`, `status:collation_centre`, `time:night`, `setting:collation_hall`)**
   ```text
   Candid handheld smartphone photo inside a brightly lit Nigerian local government town hall at night used as an INEC collation centre. Long rows of folding tables stacked with brown INEC result envelopes and EC8B sheets, fluorescent ceiling tubes, armed police officers standing by the doorway, tired party agents watching from plastic chairs. Realistic mobile camera look --ar 9:16 --v 6.0 --style raw
   ```
7. **Supervisor — Collation Dispute / Objection (`role:supervisor`, `status:collation_centre`, `issue:malpractice`, `time:night`)**
   ```text
   Handheld vertical phone photo inside a crowded Nigerian collation hall at night. Party supervisors in suits and casual shirts standing up and pointing toward a collation officer's table while holding paper copies of result sheets. Tense heated discussion, fluorescent lighting, authentic smartphone photojournalism --ar 9:16 --v 6.0 --style raw
   ```

### 5.2. Video Prompts (Kling AI / Luma Dream Machine / Runway Gen-3)
*Generate 5–8 second `9:16` vertical clips with realistic handheld shake.*

- **Agent — Queue Pan (`status:active`)**: `Vertical 9:16 handheld phone video slowly panning down a long peaceful line of Nigerian voters standing under trees at a primary school polling unit, people fanning themselves with voter cards, natural ambient sunlight, slight camera shake.`
- **Agent — BVAS Tension (`status:suspended`, `issue:technical`)**: `Vertical 9:16 shaky mobile video of voters crowding an INEC table, an official tapping a handheld BVAS tablet repeatedly while gesturing calmly to impatient voters, realistic smartphone footage.`
- **Agent — Rain Suspension (`status:suspended`, `time:afternoon`)**: `Vertical 9:16 phone footage looking out from a school veranda into sudden heavy tropical rain soaking an empty dirt compound as INEC staff rush plastic ballot boxes under cover.`
- **Agent — Counting Cheer (`status:counting_sorting`, `time:dusk`)**: `Vertical 9:16 low-light smartphone video lit by phone torches, INEC officer reading ballot papers aloud beside a table as crowd raises hands and claps, natural night grain.`
- **Supervisor — Collation Hall Pan (`role:supervisor`, `status:collation_centre`, `time:night`)**: `Vertical 9:16 handheld phone pan across a busy fluorescent-lit Nigerian LGA collation hall at 11 PM, collation officers sorting brown envelopes while party supervisors and police watch.`

### 5.3. Audio Voice Note Scripts (ElevenLabs / Kokoro + Background Ambience)
*Mix voice tracks with subtle field ambience (wind, distant chatter, generator hum, hall echo, or whistles) and export as `.mp3` / `.ogg` (or `.m4a` once added to `DetectFileType`).*

| Zone / Accent | Role & Tags | Script Text |
| :--- | :--- | :--- |
| **South-South (Warri/PH Pidgin)** | `role:agent`, `status:not_started`, `issue:logistics`, `time:morning` | *"Morning Chairman! I dey PU 004, Ward 2 now. Time don reach 8:15, INEC bus just land from RAC with materials. Dem dey mount canopy now, queue don long well-well. Once BVAS start I go drop update."* |
| **North-West (Hausa-English)** | `role:agent`, `status:suspended`, `issue:technical`, `time:midday` | *"Salam alaikum, State Coordinator. Update from Sabon Gari Ward, PU 018. Accreditation started smoothly, but the BVAS battery has gone down and facial capture is failing for elderly voters. We are waiting for the RAC technician."* |
| **South-West (Lagos/Ibadan)** | `role:agent`, `status:disrupted`, `issue:violence`, `emergency:true` | *"Emergency alert! Some hoodlums just stormed PU 011 right now trying to scatter the queue and carry the ballot box! Security men are pushing them back, everybody is scattered. Please send backup to this ward immediately!"* |
| **South-East (Enugu/Anambra)** | `role:agent`, `status:counting_sorting`, `time:dusk` | *"Good evening oga. Voting has closed at PU 007. We are using phone torchlights to do the sorting and counting right now. Everything is transparent and all party agents are standing right beside the table."* |
| **North-Central (Supervisor)** | `role:supervisor`, `status:collation_centre`, `issue:malpractice`, `time:night` | *"Control room, Ward Supervisor reporting from the LGA Collation Centre. Three EC8A totals we received from the field do not match the figures the collation officer just read onto the EC8B sheet. We are raising a formal objection right now."* |

### 5.4. Structured Text Update Templates
Every simulated update uses a parameterized template producing a `>= 2` word `title` and detailed `message`:

- **Agent — Peaceful Active**:
  - `title`: `"Smooth accreditation in {pu_name}"`
  - `message`: `"Accreditation and voting are proceeding peacefully at {pu_code} ({pu_name}). Queue is moving steadily with {turnout_desc} turnout and security personnel on ground."`
- **Agent — Emergency Disruption**:
  - `title`: `"URGENT: Voting disrupted at {pu_code}"`
  - `message`: `"Voting halted at {pu_name} due to {issue_name}. INEC officials and voters have moved to safety. Immediate security intervention requested."` (`is_emergency: true`)
- **Supervisor — Collation Objection**:
  - `title`: `"Collation discrepancy at {ward_or_lga_name}"`
  - `message`: `"Monitoring {collation_type} collation for {ward_or_lga_name}. Flagged variance between field agent EC8A copies and official collation tallies; duplicate sheet demanded."`

---

## 6. Static Scraped EC8A + Dual-Insert + Programmatic EC8B/EC8C/EC8D Pipeline

```mermaid
flowchart LR
    RAW_2023["Scraped 2023 INEC EC8As\n(Uploaded to R2 demo/ec8a/)"] --> OFFLINE_OCR["One-Time Offline Gemini OCR\n(Extract Boxes #1-#8 + Party Votes)"]
    OFFLINE_OCR --> POOL["Static Pre-Extracted EC8A Pool\n(R2 URL + Verified JSON)"]
    
    POOL --> CLEAN["90% Clean PUs:\nIdentical URL + Identical Scores"]
    POOL --> RIG["10% Scripted Anomalies:\nTampered INEC / Ghost Disrupted / Over-Vote"]

    CLEAN --> DUAL_INS["Dual DB Insert:\npolling_unit_results +\ninec_polling_unit_results"]
    RIG --> DUAL_INS

    DUAL_INS --> FINAL["election_polling_unit_final_results\n(matches_inec & mismatch_codes)"]
    DUAL_INS --> GEN_COLL["Programmatic EC8B/EC8C/EC8D Renderer\n(Summed PU Votes -> R2 PNG)"]
    GEN_COLL --> COLL_TBL["collation_results\n(EC8B, EC8C, EC8D + ~1% Variance)"]
```

### Step-by-Step Execution
1. **Curate Static EC8A Pool in R2**: Sync scraped 2023 EC8A scans into `demo/ec8a/2023_scraped/` via your Media Assets explorer.
2. **One-Time Offline Pre-Extraction**: Run Gemini OCR **once offline** across your curated EC8A pool (e.g., 300–1,000 clear EC8As) and save a static mapping of `(r2_url, registered_voters, accredited_voters, ballot_accounting_boxes, candidate_results)`.
   - *Why this matters*: When any clean PU is inspected during the pitch, the zoomed-in EC8A handwriting matches the exact dashboard numbers—without making a single live Gemini API call during the demo.
3. **Dual Fake-Insert (Zero Live Gemini)**:
   - **Clean PUs (90%)**: Insert the **same** static `result_sheet_image_url` and pre-extracted numbers into both `polling_unit_results` (`status = 'ai_verified'`) + `polling_unit_result_scores` **and** `inec_polling_unit_results` (`status = 'ai_verified'`) + `inec_polling_unit_result_scores`.
   - **Anomaly PUs (10%)**: Apply the scripted perturbations from Section 3 (tampered INEC party counts, ghost INEC results on `disrupted` PUs, or arithmetic/over-voting disputes).
4. **Final Result Reconciliation**: Populate `election_polling_unit_final_results` directly (or invoke your pure-Go/SQL `CalculateFinalResult` comparison logic with zero external API calls) so `matches_inec`, `inec_mismatch_codes`, and `dispute_codes` populate immediately on the Control Center dashboard.
5. **Programmatic `EC8B` / `EC8C` / `EC8D` Sheet Rendering**:
   - Aggregate the inserted PU results by Ward (`EC8B`), LGA (`EC8C`), and State (`EC8D`).
   - Render realistic scanned-paper images (HTML/Canvas or Go `gg`/Chromedp template with handwritten-style fonts, red INEC stamp, serial number, and signatures) and upload them to `demo/collation/{ec8b,ec8c,ec8d}/`.
   - Have simulated `ward_election_supervisor`, `lga_election_supervisor`, and `state_election_supervisor` accounts insert them into `collation_results` (injecting ~1% altered collation totals so your Control Center reconciliation view shines).

---

## 7. Lean Simulation Engine Scope & Package Layout

### 7.1. Proposed Go Package Structure (`apps/api/internal/simulation/`)
```text
apps/api/internal/simulation/
├── orchestrator.go      <-- Replay clock (15-min full day or interactive phase stepping)
├── scenario_picker.go   <-- Assigns clean vs. 10% anomaly/disruption scripts per PU/Ward
├── asset_resolver.go    <-- Queries Postgres media_assets using GIN tag arrays
├── update_writer.go     <-- Batch-inserts polling_unit_updates, media, and issues
├── result_writer.go     <-- Dual-inserts PU & INEC results + final reconciliation
└── collation_writer.go  <-- Inserts supervisor EC8B, EC8C, EC8D collation_results
```

### 7.2. Explicit Exclusions for Demo Lean Mode
To keep dynamic-scale playback (from ~6k PUs for a state showcase up to ~176k PUs nationwide) instantaneous and DB/Redis clean:
- **Skip `DistributeTaskExtractPUResultAI`**: Results are inserted pre-verified (`ai_verified` or `disputed`) using offline pre-extracted data.
- **Skip `inec_grabber_service` live scraping**: INEC records are fake-inserted alongside agent records from the static pool.
- **Skip `CalculateAgentEarnings`**: Avoids crediting thousands of fake wallets during demos.
- **Skip `SendNotification` / `SendPartyNotification`**: Avoids flooding notification tables and Redis queues during bulk replay.

### 7.3. Pitch Replay Controls
- **Dynamic Scope Selector**: The orchestrator accepts a target election scope (`state`, `lga`, `senatorial`, or `nationwide`) to dynamically scale active simulated agents (e.g., ~6,000 PUs for a single state pitch vs. all ~176,000+ PUs for a national presidential pitch).
- **Accelerated Clock Mode**: Replay the full 08:00–20:00 timeline in ~10–15 minutes (e.g., 1 simulated hour every 45 seconds) so executives watch the map turn green, emergency incidents flare up, and EC8A/EC8B/EC8C results roll in live.
- **Spotlight Phase / Incident Trigger**: Admin trigger to jump directly to a phase (e.g., *"Start Afternoon Counting"* or *"Inject 10% INEC Mismatches in Rivers & Kano"*) on demand during Q&A.
