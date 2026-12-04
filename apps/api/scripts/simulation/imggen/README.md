# Election Demo Image Generator (`imggen`)

Resumable CLI tool that reads `prompt.txt` files inside `election-demo/<scenario>/*-images/` and generates compressed `9:16` smartphone-style images via the Google Gemini API (supporting both **live concurrent runs** and **50%-off Gemini Batch API runs**).

---

## Prerequisites

1. Run all commands from `apps/api`:
   ```powershell
   cd apps/api
   ```
2. Ensure `GEMINI_API_KEY` is set in `apps/api/.env` (or root `.env`).
3. Ensure `election-demo/` folders and `prompt.txt` files exist (generated via `promptgen`):
   ```powershell
   go run ./scripts/simulation/promptgen/main.go -out ../../election-demo
   ```
   > **Note on `promptgen`:** `promptgen` is **only** for scaffolding the `election-demo/` folder structure (`12` scenarios × `north`/`south` regions) and generating the unique text image prompts inside each `*-images/prompt.txt` file (defaulting to `4,520` prompts total across `24` files). It does **not** call Gemini or generate any images itself — `imggen` reads those `prompt.txt` files in the next steps to actually render the `.jpg` images.

---

## 1. Dry-Run (Check Counts & Estimated Cost First)

Preview pending files per folder and estimated cost without calling the Gemini API:

```powershell
# Preview 10 images per folder (240 total)
go run ./scripts/simulation/imggen/main.go -dry-run -limit=10

# Preview lean ~1,020-image pitch pool in 50%-off Batch mode
go run ./scripts/simulation/imggen/main.go -dry-run -mode=batch-submit -active-limit=150 -agent-limit=40 -supervisor-limit=20

# Preview full 4,520-image pool in 50%-off Batch mode
go run ./scripts/simulation/imggen/main.go -dry-run -mode=batch-submit
```

---

## 2. Quick Live Test Pass (Instant Visual Verification)

Generate a small sample first to inspect image quality before running large batches:

```powershell
# Single-folder test (5 images in 3-active/south-images)
go run ./scripts/simulation/imggen/main.go -folder=3-active/south-images -limit=5

# All 24 folders: 2 images per folder (48 images, ~$1.87)
go run ./scripts/simulation/imggen/main.go -limit=2 -workers=3

# All 24 folders: 10 images per folder (240 images, ~$9.36)
go run ./scripts/simulation/imggen/main.go -limit=10 -workers=3
```

---

## 3. 50%-Off Gemini Batch API Workflow (~1,020 Lean Pitch Images, ~$19.89)

Batch mode uploads JSONL chunks (`-batch-size=250` per job) and tracks job names in `election-demo/.imggen-batches.json`.

```powershell
# 1) Submit batch jobs (150 active, 40 other agent scenarios, 20 supervisor scenarios per region)
go run ./scripts/simulation/imggen/main.go -mode=batch-submit -active-limit=150 -agent-limit=40 -supervisor-limit=20

# 2) Check job progress
go run ./scripts/simulation/imggen/main.go -mode=batch-status

# 3) Download & save completed .jpg images into election-demo/
go run ./scripts/simulation/imggen/main.go -mode=batch-collect
```

To generate the **entire 4,520-image prompt bank** in batch mode instead, omit the limit flags:

```powershell
go run ./scripts/simulation/imggen/main.go -mode=batch-submit
```

---

## 4. Switching Models & Resolutions

Default model is `gemini-3.1-flash-image-preview` (**Nano Banana 2**: `~$0.067/img` standard / `~$0.0335/img` batch at default `1K`, or `~$0.045/img` standard / `~$0.0225/img` batch at `-size=0.5K`).

Pass `-size=0.5K` (or `1K` / `2K`) anytime to adjust resolution, or `-model=...` to switch models:

```powershell
# Live test on Nano Banana 2 at 0.5K (512px)
go run ./scripts/simulation/imggen/main.go -size=0.5K -limit=2 -workers=3

# 50%-off Batch submit on Nano Banana 2 at 0.5K (512px)
go run ./scripts/simulation/imggen/main.go -mode=batch-submit -size=0.5K -active-limit=150 -agent-limit=40 -supervisor-limit=20
```

---

## 5. CLI Flags Reference

| Flag | Default | Description |
| :--- | :--- | :--- |
| `-dir` | `"election-demo"` | Root `election-demo` directory (auto-resolves `../../election-demo` from `apps/api`) |
| `-mode` | `"live"` | Execution mode: `live`, `batch-submit`, `batch-status`, or `batch-collect` |
| `-model` | `"gemini-3.1-flash-image-preview"` | Gemini image generation model ID |
| `-size` | `""` | Optional `ImageConfig.ImageSize` (`0.5K`, `1K`, `2K` for `gemini-3.1-flash-image-*`) |
| `-aspect` | `"9:16"` | Output aspect ratio |
| `-format` | `"jpg"` | Output format: `jpg` or `png` |
| `-quality` | `82` | JPEG compression quality (`1–100`) |
| `-limit` | `0` | Uniform max images per folder (`0` = use weighted limits or all lines) |
| `-active-limit` | `0` | Max images per region folder for `3-active` (when `-limit=0`) |
| `-agent-limit` | `0` | Max images per region folder for other agent scenarios (when `-limit=0`) |
| `-supervisor-limit` | `0` | Max images per region folder for supervisor scenarios `9–12` (when `-limit=0`) |
| `-folder` | `""` | Optional folder filter substring (e.g. `3-active/south-images` or `5-disrupted`) |
| `-workers` | `3` | Concurrent worker goroutines (`live` mode) |
| `-delay-ms` | `250` | Per-worker delay in milliseconds between calls (`live` mode) |
| `-batch-size` | `250` | Max requests per Gemini Batch API JSONL job |
| `-dry-run` | `false` | Print pending counts and estimated cost without calling the Gemini API |

---

## 6. Resumability & Uploading to Cloudflare R2

- **Automatic Resume**: Every run checks if `0001.jpg` / `0001.png` already exists on disk and skips it, so interrupted `live` runs or incremental limit increases (`-limit=10` followed by `-active-limit=150`) never regenerate existing files.
- **R2 Upload Note**: Exclude `prompt.txt` and `.imggen-batches.json` when uploading `election-demo/` to Cloudflare R2 (or remove them from the upload staging copy) so `SyncFromR2` only indexes `.jpg`/`.png`/`.mp4` media assets into `media_assets`.
