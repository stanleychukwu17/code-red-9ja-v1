package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/joho/godotenv"
	"google.golang.org/genai"
)

type options struct {
	dir             string
	mode            string
	model           string
	size            string
	aspect          string
	format          string
	quality         int
	limit           int
	activeLimit     int
	agentLimit      int
	supervisorLimit int
	folderFilter    string
	workers         int
	delayMs         int
	batchSize       int
	dryRun          bool
}

type imageTask struct {
	Key       string // e.g. "3-active/south-images/0001"
	FolderRel string // e.g. "3-active/south-images"
	FolderAbs string
	Index     int
	Prompt    string
	OutPath   string
}

type folderSummary struct {
	FolderRel string
	Total     int
	Skipped   int
	Pending   int
}

type batchJobRecord struct {
	JobName       string `json:"job_name"`
	DisplayName   string `json:"display_name"`
	InputFileName string `json:"input_file_name"`
	Model         string `json:"model"`
	Count         int    `json:"count"`
	Status        string `json:"status"`
	CreatedAt     string `json:"created_at"`
	Collected     bool   `json:"collected"`
	SavedCount    int    `json:"saved_count,omitempty"`
	FailedCount   int    `json:"failed_count,omitempty"`
}

func main() {
	var opts options
	flag.StringVar(&opts.dir, "dir", "election-demo", "Root election-demo directory containing scenario/region-images/prompt.txt")
	flag.StringVar(&opts.mode, "mode", "live", "Execution mode: live | batch-submit | batch-status | batch-collect")
	flag.StringVar(&opts.model, "model", "gemini-3.1-flash-image-preview", "Gemini image generation model ID (e.g. gemini-3.1-flash-image-preview)")
	flag.StringVar(&opts.size, "size", "", "Optional ImageConfig.ImageSize (e.g. 0.5K, 1K, 2K for gemini-3.1-flash-image)")
	flag.StringVar(&opts.aspect, "aspect", "9:16", "Output aspect ratio (e.g. 9:16)")
	flag.StringVar(&opts.format, "format", "jpg", "Output image format: jpg or png")
	flag.IntVar(&opts.quality, "quality", 82, "JPEG compression quality (1-100)")
	flag.IntVar(&opts.limit, "limit", 0, "Uniform max images per folder (0 = use weighted limits or all lines)")
	flag.IntVar(&opts.activeLimit, "active-limit", 0, "Max images per region folder for 3-active (when -limit=0)")
	flag.IntVar(&opts.agentLimit, "agent-limit", 0, "Max images per region folder for other agent scenarios (when -limit=0)")
	flag.IntVar(&opts.supervisorLimit, "supervisor-limit", 0, "Max images per region folder for supervisor scenarios 9-12 (when -limit=0)")
	flag.StringVar(&opts.folderFilter, "folder", "", "Optional folder filter substring (e.g. 3-active/south-images or 5-disrupted)")
	flag.IntVar(&opts.workers, "workers", 3, "Concurrent worker goroutines for live mode")
	flag.IntVar(&opts.delayMs, "delay-ms", 250, "Per-worker delay in milliseconds between live API calls")
	flag.IntVar(&opts.batchSize, "batch-size", 250, "Max requests per Gemini Batch API JSONL job")
	flag.BoolVar(&opts.dryRun, "dry-run", false, "Inspect pending tasks and estimated cost without calling Gemini API")
	flag.Parse()

	opts.format = strings.ToLower(strings.TrimSpace(opts.format))
	if opts.format != "jpg" && opts.format != "png" {
		log.Fatalf("invalid -format %q: must be 'jpg' or 'png'", opts.format)
	}
	if opts.quality < 1 || opts.quality > 100 {
		log.Fatalf("invalid -quality %d: must be between 1 and 100", opts.quality)
	}
	if opts.workers < 1 {
		opts.workers = 1
	}
	if opts.batchSize < 1 {
		opts.batchSize = 250
	}

	resolvedDir := resolveDemoDir(opts.dir)

	// Load .env files if present (ignore missing-file errors)
	_ = godotenv.Load(".env")
	_ = godotenv.Load("apps/api/.env")

	if opts.dryRun || (opts.mode != "batch-status" && opts.mode != "batch-collect") {
		tasks, summaries, totalSkipped, err := discoverTasks(resolvedDir, opts)
		if err != nil {
			log.Fatalf("discover tasks: %v", err)
		}
		printDiscoverySummary(opts, summaries, len(tasks), totalSkipped)

		if opts.dryRun {
			return
		}
		if len(tasks) == 0 {
			fmt.Println("Nothing to generate — all targeted images already exist on disk.")
			return
		}

		apiKey := strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
		if apiKey == "" {
			log.Fatal("GEMINI_API_KEY is not set in environment or .env")
		}

		ctx := context.Background()
		client, err := genai.NewClient(ctx, &genai.ClientConfig{
			APIKey:      apiKey,
			Backend:     genai.BackendGeminiAPI,
			HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
		})
		if err != nil {
			log.Fatalf("create Gemini client: %v", err)
		}

		switch opts.mode {
		case "live":
			runLive(ctx, client, tasks, opts)
		case "batch-submit":
			if err := runBatchSubmit(ctx, client, resolvedDir, tasks, opts); err != nil {
				log.Fatalf("batch-submit failed: %v", err)
			}
		default:
			log.Fatalf("unknown -mode %q (expected live, batch-submit, batch-status, or batch-collect)", opts.mode)
		}
		return
	}

	apiKey := strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
	if apiKey == "" {
		log.Fatal("GEMINI_API_KEY is not set in environment or .env")
	}

	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:      apiKey,
		Backend:     genai.BackendGeminiAPI,
		HTTPOptions: genai.HTTPOptions{APIVersion: "v1beta"},
	})
	if err != nil {
		log.Fatalf("create Gemini client: %v", err)
	}

	switch opts.mode {
	case "batch-status":
		if err := runBatchStatus(ctx, client, resolvedDir); err != nil {
			log.Fatalf("batch-status failed: %v", err)
		}
	case "batch-collect":
		if err := runBatchCollect(ctx, client, resolvedDir, opts); err != nil {
			log.Fatalf("batch-collect failed: %v", err)
		}
	}
}

func resolveDemoDir(dir string) string {
	if dir == "election-demo" {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			alt := filepath.Join("..", "..", "election-demo")
			if _, altErr := os.Stat(alt); altErr == nil {
				return alt
			}
		}
	}
	return dir
}

func folderCapForScenario(scenarioName string, opts options) int {
	if opts.limit > 0 {
		return opts.limit
	}
	if scenarioName == "3-active" && opts.activeLimit > 0 {
		return opts.activeLimit
	}
	if strings.HasPrefix(scenarioName, "9-") ||
		strings.HasPrefix(scenarioName, "10-") ||
		strings.HasPrefix(scenarioName, "11-") ||
		strings.HasPrefix(scenarioName, "12-") {
		if opts.supervisorLimit > 0 {
			return opts.supervisorLimit
		}
		return 0
	}
	if opts.agentLimit > 0 {
		return opts.agentLimit
	}
	return 0
}

func discoverTasks(rootDir string, opts options) ([]imageTask, []folderSummary, int, error) {
	if _, err := os.Stat(rootDir); err != nil {
		return nil, nil, 0, fmt.Errorf("directory %q not accessible: %w", rootDir, err)
	}

	var promptFiles []string
	err := filepath.WalkDir(rootDir, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		if d.Name() != "prompt.txt" {
			return nil
		}
		parentDir := filepath.Base(filepath.Dir(p))
		if !strings.HasSuffix(parentDir, "-images") {
			return nil
		}
		promptFiles = append(promptFiles, p)
		return nil
	})
	if err != nil {
		return nil, nil, 0, err
	}
	sort.Strings(promptFiles)

	filterLower := strings.ToLower(strings.TrimSpace(opts.folderFilter))
	var tasks []imageTask
	var summaries []folderSummary
	totalSkipped := 0

	for _, pf := range promptFiles {
		folderAbs := filepath.Dir(pf)
		rel, err := filepath.Rel(rootDir, folderAbs)
		if err != nil {
			return nil, nil, 0, err
		}
		folderRel := filepath.ToSlash(rel)
		if filterLower != "" && !strings.Contains(strings.ToLower(folderRel), filterLower) {
			continue
		}

		parts := strings.Split(folderRel, "/")
		scenarioName := parts[0]
		capLimit := folderCapForScenario(scenarioName, opts)

		rawBytes, err := os.ReadFile(pf)
		if err != nil {
			return nil, nil, 0, fmt.Errorf("read %s: %w", pf, err)
		}

		var prompts []string
		scanner := bufio.NewScanner(bytes.NewReader(rawBytes))
		scanner.Buffer(make([]byte, 64*1024), 1024*1024)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line != "" {
				prompts = append(prompts, line)
			}
		}
		if err := scanner.Err(); err != nil {
			return nil, nil, 0, fmt.Errorf("scan %s: %w", pf, err)
		}

		if capLimit > 0 && len(prompts) > capLimit {
			prompts = prompts[:capLimit]
		}

		skippedInFolder := 0
		pendingInFolder := 0

		for idx, prompt := range prompts {
			num := idx + 1
			baseName := fmt.Sprintf("%04d", num)
			jpgPath := filepath.Join(folderAbs, baseName+".jpg")
			jpegPath := filepath.Join(folderAbs, baseName+".jpeg")
			pngPath := filepath.Join(folderAbs, baseName+".png")
			webpPath := filepath.Join(folderAbs, baseName+".webp")

			if fileExists(jpgPath) || fileExists(jpegPath) || fileExists(pngPath) || fileExists(webpPath) {
				skippedInFolder++
				totalSkipped++
				continue
			}

			outPath := filepath.Join(folderAbs, baseName+"."+opts.format)
			tasks = append(tasks, imageTask{
				Key:       folderRel + "/" + baseName,
				FolderRel: folderRel,
				FolderAbs: folderAbs,
				Index:     num,
				Prompt:    prompt,
				OutPath:   outPath,
			})
			pendingInFolder++
		}

		summaries = append(summaries, folderSummary{
			FolderRel: folderRel,
			Total:     len(prompts),
			Skipped:   skippedInFolder,
			Pending:   pendingInFolder,
		})
	}

	return tasks, summaries, totalSkipped, nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Size() > 0
}

func estimateUnitCostUSD(opts options) float64 {
	isBatch := strings.HasPrefix(opts.mode, "batch")
	m := strings.ToLower(opts.model)
	s := strings.ToUpper(strings.TrimSpace(opts.size))

	var stdCost float64
	switch {
	case strings.Contains(m, "3.1"):
		switch s {
		case "0.5K":
			stdCost = 0.045
		case "2K":
			stdCost = 0.101
		default:
			stdCost = 0.067
		}
	default:
		stdCost = 0.039
	}

	if isBatch {
		return stdCost * 0.5
	}
	return stdCost
}

func printDiscoverySummary(opts options, summaries []folderSummary, pendingTotal, skippedTotal int) {
	fmt.Printf("Mode: %s | Model: %s | Aspect: %s | Format: %s\n", opts.mode, opts.model, opts.aspect, opts.format)
	fmt.Println(strings.Repeat("-", 72))
	for _, s := range summaries {
		fmt.Printf("%-40s total=%4d  done=%4d  pending=%4d\n", s.FolderRel, s.Total, s.Skipped, s.Pending)
	}
	fmt.Println(strings.Repeat("-", 72))
	estUnit := estimateUnitCostUSD(opts)
	fmt.Printf("Folders: %d | Already done: %d | Pending: %d | Est. cost (~$%.4f/img): ~$%.2f\n",
		len(summaries), skippedTotal, pendingTotal, estUnit, float64(pendingTotal)*estUnit)
}

func buildGenerateConfig(opts options) *genai.GenerateContentConfig {
	imgCfg := &genai.ImageConfig{
		AspectRatio: opts.aspect,
	}
	if strings.TrimSpace(opts.size) != "" {
		imgCfg.ImageSize = strings.TrimSpace(opts.size)
	}
	return &genai.GenerateContentConfig{
		ResponseModalities: []string{"IMAGE"},
		ImageConfig:        imgCfg,
	}
}

func runLive(ctx context.Context, client *genai.Client, tasks []imageTask, opts options) {
	started := time.Now()
	total := len(tasks)
	jobs := make(chan imageTask, total)
	for _, t := range tasks {
		jobs <- t
	}
	close(jobs)

	var completed int64
	var failed int64
	var wg sync.WaitGroup
	cfg := buildGenerateConfig(opts)

	for w := 0; w < opts.workers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for task := range jobs {
				if opts.delayMs > 0 {
					time.Sleep(time.Duration(opts.delayMs) * time.Millisecond)
				}

				imgBytes, mimeType, err := generateWithRetry(ctx, client, opts.model, task.Prompt, cfg, 4)
				if err != nil {
					f := atomic.AddInt64(&failed, 1)
					fmt.Printf("[worker-%d] FAIL (%d) %s: %v\n", workerID, f, task.Key, err)
					continue
				}

				if err := saveImageBytes(task.OutPath, imgBytes, mimeType, opts.format, opts.quality); err != nil {
					f := atomic.AddInt64(&failed, 1)
					fmt.Printf("[worker-%d] SAVE FAIL (%d) %s: %v\n", workerID, f, task.Key, err)
					continue
				}

				done := atomic.AddInt64(&completed, 1)
				if done%10 == 0 || int(done) == total {
					fmt.Printf("[%d/%d] saved %s (failed=%d, elapsed=%s)\n",
						done, total, task.Key, atomic.LoadInt64(&failed), time.Since(started).Round(time.Second))
				}
			}
		}(w + 1)
	}

	wg.Wait()
	fmt.Printf("\nLive generation finished: saved=%d failed=%d elapsed=%s\n",
		completed, failed, time.Since(started).Round(time.Second))
}

func generateWithRetry(
	ctx context.Context,
	client *genai.Client,
	model string,
	prompt string,
	cfg *genai.GenerateContentConfig,
	maxAttempts int,
) ([]byte, string, error) {
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		reqCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
		resp, err := client.Models.GenerateContent(reqCtx, model, genai.Text(prompt), cfg)
		cancel()

		if err == nil {
			imgBytes, mimeType, extractErr := extractResponseImage(resp)
			if extractErr == nil {
				return imgBytes, mimeType, nil
			}
			// Safety block / empty candidate: don't spin full backoff if blocked cleanly
			lastErr = extractErr
			if attempt >= 2 {
				return nil, "", lastErr
			}
		} else {
			lastErr = err
			if !isRetryableError(err) {
				return nil, "", err
			}
		}

		backoff := time.Duration(math.Pow(2, float64(attempt))) * time.Second
		time.Sleep(backoff)
	}
	return nil, "", lastErr
}

func isRetryableError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "429") ||
		strings.Contains(msg, "rate") ||
		strings.Contains(msg, "quota") ||
		strings.Contains(msg, "resource_exhausted") ||
		strings.Contains(msg, "500") ||
		strings.Contains(msg, "502") ||
		strings.Contains(msg, "503") ||
		strings.Contains(msg, "504") ||
		strings.Contains(msg, "timeout") ||
		strings.Contains(msg, "unavailable")
}

func extractResponseImage(resp *genai.GenerateContentResponse) ([]byte, string, error) {
	if resp == nil || len(resp.Candidates) == 0 {
		return nil, "", errors.New("no candidates returned by model")
	}
	cand := resp.Candidates[0]
	if cand.Content == nil || len(cand.Content.Parts) == 0 {
		return nil, "", fmt.Errorf("candidate returned empty content (finish_reason=%s)", cand.FinishReason)
	}
	for _, part := range cand.Content.Parts {
		if part.InlineData != nil && len(part.InlineData.Data) > 0 {
			return part.InlineData.Data, part.InlineData.MIMEType, nil
		}
	}
	return nil, "", fmt.Errorf("no inline image bytes in response (finish_reason=%s)", cand.FinishReason)
}

func saveImageBytes(outPath string, data []byte, mimeType string, targetFormat string, quality int) error {
	if len(data) == 0 {
		return errors.New("empty image bytes")
	}

	if err := os.MkdirAll(filepath.Dir(outPath), 0755); err != nil {
		return err
	}

	detected := strings.ToLower(http.DetectContentType(data))
	mimeLower := strings.ToLower(mimeType)

	var outBytes []byte

	switch targetFormat {
	case "png":
		if strings.Contains(detected, "png") || strings.Contains(mimeLower, "png") {
			outBytes = data
		} else {
			img, _, err := image.Decode(bytes.NewReader(data))
			if err != nil {
				return fmt.Errorf("decode image for png encode: %w", err)
			}
			var buf bytes.Buffer
			if err := png.Encode(&buf, img); err != nil {
				return fmt.Errorf("encode png: %w", err)
			}
			outBytes = buf.Bytes()
		}
	case "jpg":
		if strings.Contains(detected, "jpeg") || strings.Contains(mimeLower, "jpeg") {
			outBytes = data
		} else {
			img, _, err := image.Decode(bytes.NewReader(data))
			if err != nil {
				return fmt.Errorf("decode image for jpeg encode: %w", err)
			}
			var buf bytes.Buffer
			if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
				return fmt.Errorf("encode jpeg: %w", err)
			}
			outBytes = buf.Bytes()
		}
	default:
		return fmt.Errorf("unsupported format %q", targetFormat)
	}

	tmpPath := outPath + ".tmp"
	if err := os.WriteFile(tmpPath, outBytes, 0644); err != nil {
		return err
	}
	return os.Rename(tmpPath, outPath)
}

// --- 50%-Off Gemini Batch API Support ---

func batchRegistryPath(rootDir string) string {
	return filepath.Join(rootDir, ".imggen-batches.json")
}

func loadBatchRegistry(rootDir string) ([]batchJobRecord, error) {
	p := batchRegistryPath(rootDir)
	raw, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var records []batchJobRecord
	if err := json.Unmarshal(raw, &records); err != nil {
		return nil, err
	}
	return records, nil
}

func saveBatchRegistry(rootDir string, records []batchJobRecord) error {
	raw, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}
	tmp := batchRegistryPath(rootDir) + ".tmp"
	if err := os.WriteFile(tmp, raw, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, batchRegistryPath(rootDir))
}

func buildBatchJSONL(tasks []imageTask, opts options) ([]byte, error) {
	var buf bytes.Buffer
	imgCfg := map[string]interface{}{
		"aspectRatio": opts.aspect,
	}
	if strings.TrimSpace(opts.size) != "" {
		imgCfg["imageSize"] = strings.TrimSpace(opts.size)
	}

	for _, t := range tasks {
		lineObj := map[string]interface{}{
			"key": t.Key,
			"request": map[string]interface{}{
				"contents": []map[string]interface{}{
					{
						"parts": []map[string]interface{}{
							{"text": t.Prompt},
						},
					},
				},
				"generationConfig": map[string]interface{}{
					"responseModalities": []string{"IMAGE"},
					"imageConfig":        imgCfg,
				},
			},
		}
		lineBytes, err := json.Marshal(lineObj)
		if err != nil {
			return nil, err
		}
		buf.Write(lineBytes)
		buf.WriteByte('\n')
	}

	return buf.Bytes(), nil
}

func runBatchSubmit(ctx context.Context, client *genai.Client, rootDir string, tasks []imageTask, opts options) error {
	records, err := loadBatchRegistry(rootDir)
	if err != nil {
		return fmt.Errorf("load batch registry: %w", err)
	}

	totalChunks := (len(tasks) + opts.batchSize - 1) / opts.batchSize
	ts := time.Now().UTC().Format("20060102-150405")

	for chunkIdx := 0; chunkIdx < totalChunks; chunkIdx++ {
		start := chunkIdx * opts.batchSize
		end := start + opts.batchSize
		if end > len(tasks) {
			end = len(tasks)
		}
		chunk := tasks[start:end]

		jsonlBytes, err := buildBatchJSONL(chunk, opts)
		if err != nil {
			return fmt.Errorf("build JSONL chunk %d: %w", chunkIdx+1, err)
		}

		displayName := fmt.Sprintf("free9ja-imggen-%s-%d", ts, chunkIdx+1)
		uploaded, err := client.Files.Upload(ctx, bytes.NewReader(jsonlBytes), &genai.UploadFileConfig{
			MIMEType:    "application/jsonl",
			DisplayName: displayName,
		})
		if err != nil {
			return fmt.Errorf("upload batch JSONL chunk %d: %w", chunkIdx+1, err)
		}

		job, err := client.Batches.Create(ctx, opts.model, &genai.BatchJobSource{
			FileName: uploaded.Name,
		}, &genai.CreateBatchJobConfig{
			DisplayName: displayName,
		})
		if err != nil {
			return fmt.Errorf("create batch job chunk %d: %w", chunkIdx+1, err)
		}

		records = append(records, batchJobRecord{
			JobName:       job.Name,
			DisplayName:   displayName,
			InputFileName: uploaded.Name,
			Model:         opts.model,
			Count:         len(chunk),
			Status:        string(job.State),
			CreatedAt:     time.Now().UTC().Format(time.RFC3339),
			Collected:     false,
		})

		if err := saveBatchRegistry(rootDir, records); err != nil {
			return fmt.Errorf("save batch registry: %w", err)
		}

		fmt.Printf("[batch %d/%d] submitted %s (%d requests, state=%s)\n",
			chunkIdx+1, totalChunks, job.Name, len(chunk), job.State)
	}

	fmt.Printf("\nSubmitted %d batch job(s). Check progress with:\n  go run ./scripts/simulation/imggen/main.go -mode=batch-status\n", totalChunks)
	return nil
}

func runBatchStatus(ctx context.Context, client *genai.Client, rootDir string) error {
	records, err := loadBatchRegistry(rootDir)
	if err != nil {
		return err
	}
	if len(records) == 0 {
		fmt.Println("No tracked batch jobs found in .imggen-batches.json")
		return nil
	}

	fmt.Printf("%-44s %-24s %6s  %-9s\n", "JOB NAME", "STATE", "COUNT", "COLLECTED")
	fmt.Println(strings.Repeat("-", 90))

	for i := range records {
		job, err := client.Batches.Get(ctx, records[i].JobName, nil)
		if err != nil {
			fmt.Printf("%-44s %-24s %6d  %v (err: %v)\n",
				records[i].JobName, records[i].Status, records[i].Count, records[i].Collected, err)
			continue
		}
		records[i].Status = string(job.State)
		fmt.Printf("%-44s %-24s %6d  %v\n",
			records[i].JobName, records[i].Status, records[i].Count, records[i].Collected)
	}

	return saveBatchRegistry(rootDir, records)
}

func runBatchCollect(ctx context.Context, client *genai.Client, rootDir string, opts options) error {
	records, err := loadBatchRegistry(rootDir)
	if err != nil {
		return err
	}
	if len(records) == 0 {
		fmt.Println("No tracked batch jobs found in .imggen-batches.json")
		return nil
	}

	totalSaved := 0
	totalFailed := 0

	for i := range records {
		if records[i].Collected {
			continue
		}

		job, err := client.Batches.Get(ctx, records[i].JobName, nil)
		if err != nil {
			fmt.Printf("skip %s (status check failed: %v)\n", records[i].JobName, err)
			continue
		}
		records[i].Status = string(job.State)

		if job.State != genai.JobStateSucceeded && job.State != genai.JobStatePartiallySucceeded {
			fmt.Printf("skip %s (state=%s, not ready)\n", records[i].JobName, job.State)
			continue
		}

		if job.Dest == nil {
			fmt.Printf("skip %s (missing Dest)\n", records[i].JobName)
			continue
		}

		saved := 0
		failed := 0

		if job.Dest.FileName != "" {
			raw, dlErr := client.Files.Download(ctx, genai.NewDownloadURIFromFile(&genai.File{Name: job.Dest.FileName, DownloadURI: job.Dest.FileName}), nil)
			if dlErr != nil {
				return fmt.Errorf("download batch output %s: %w", job.Dest.FileName, dlErr)
			}

			scanner := bufio.NewScanner(bytes.NewReader(raw))
			// Base64-encoded image responses on a single JSONL line can be several MBs
			scanner.Buffer(make([]byte, 256*1024), 32*1024*1024)

			for scanner.Scan() {
				line := bytes.TrimSpace(scanner.Bytes())
				if len(line) == 0 {
					continue
				}
				key, imgBytes, mimeType, parseErr := extractBatchResponseImage(line)
				if parseErr != nil {
					failed++
					fmt.Printf("  parse error in %s: %v\n", records[i].JobName, parseErr)
					continue
				}
				outPath := filepath.Join(rootDir, filepath.FromSlash(key)+"."+opts.format)
				if fileExists(outPath) {
					continue
				}
				if saveErr := saveImageBytes(outPath, imgBytes, mimeType, opts.format, opts.quality); saveErr != nil {
					failed++
					fmt.Printf("  save error %s: %v\n", key, saveErr)
					continue
				}
				saved++
			}
			if scanErr := scanner.Err(); scanErr != nil {
				return fmt.Errorf("scan batch output %s: %w", records[i].JobName, scanErr)
			}
		} else if len(job.Dest.InlinedResponses) > 0 {
			for idx, ir := range job.Dest.InlinedResponses {
				if ir == nil || ir.Response == nil {
					failed++
					continue
				}
				imgBytes, mimeType, extErr := extractResponseImage(ir.Response)
				if extErr != nil {
					failed++
					continue
				}
				outPath := filepath.Join(rootDir, fmt.Sprintf("inlined_%s_%04d.%s", records[i].DisplayName, idx+1, opts.format))
				if saveErr := saveImageBytes(outPath, imgBytes, mimeType, opts.format, opts.quality); saveErr != nil {
					failed++
					continue
				}
				saved++
			}
		}

		records[i].Collected = true
		records[i].SavedCount = saved
		records[i].FailedCount = failed
		totalSaved += saved
		totalFailed += failed

		if err := saveBatchRegistry(rootDir, records); err != nil {
			return err
		}

		fmt.Printf("Collected %s: saved=%d failed=%d\n", records[i].JobName, saved, failed)
	}

	fmt.Printf("\nBatch collection finished: total_saved=%d total_failed=%d\n", totalSaved, totalFailed)
	return nil
}

type batchOutputLine struct {
	Key      string `json:"key"`
	Response *struct {
		Candidates []struct {
			FinishReason string `json:"finishReason"`
			Content      *struct {
				Parts []struct {
					InlineDataSnake *struct {
						MIMEType string `json:"mime_type"`
						Data     string `json:"data"`
					} `json:"inline_data"`
					InlineDataCamel *struct {
						MIMEType string `json:"mimeType"`
						Data     string `json:"data"`
					} `json:"inlineData"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	} `json:"response"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func extractBatchResponseImage(line []byte) (key string, imgBytes []byte, mimeType string, err error) {
	var parsed batchOutputLine
	if err := json.Unmarshal(line, &parsed); err != nil {
		return "", nil, "", fmt.Errorf("unmarshal batch line: %w", err)
	}
	if parsed.Key == "" {
		return "", nil, "", errors.New("missing key in batch output line")
	}
	if parsed.Error != nil {
		return parsed.Key, nil, "", fmt.Errorf("api error (%d): %s", parsed.Error.Code, parsed.Error.Message)
	}
	if parsed.Response == nil || len(parsed.Response.Candidates) == 0 {
		return parsed.Key, nil, "", errors.New("no candidates in batch response")
	}
	cand := parsed.Response.Candidates[0]
	if cand.Content == nil {
		return parsed.Key, nil, "", fmt.Errorf("empty content (finishReason=%s)", cand.FinishReason)
	}
	for _, p := range cand.Content.Parts {
		var b64, mt string
		if p.InlineDataCamel != nil && p.InlineDataCamel.Data != "" {
			b64 = p.InlineDataCamel.Data
			mt = p.InlineDataCamel.MIMEType
		} else if p.InlineDataSnake != nil && p.InlineDataSnake.Data != "" {
			b64 = p.InlineDataSnake.Data
			mt = p.InlineDataSnake.MIMEType
		}
		if b64 != "" {
			raw, decErr := base64.StdEncoding.DecodeString(b64)
			if decErr != nil {
				return parsed.Key, nil, "", fmt.Errorf("decode base64 image: %w", decErr)
			}
			return parsed.Key, raw, mt, nil
		}
	}
	return parsed.Key, nil, "", fmt.Errorf("no inline image data in response (finishReason=%s)", cand.FinishReason)
}
