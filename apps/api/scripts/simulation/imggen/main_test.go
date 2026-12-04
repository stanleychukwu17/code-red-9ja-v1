package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makeTinyPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.RGBA{R: 30, G: 140, B: 80, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode tiny png: %v", err)
	}
	return buf.Bytes()
}

func TestDiscoverTasksLimitsAndResume(t *testing.T) {
	tmp := t.TempDir()

	// Create 3-active/south-images, 1-just-arrived/north-images, and 9-supervisor-collation-centre/north-images
	dirs := map[string][]string{
		"3-active/south-images":                        {"p1", "p2", "p3", "p4"},
		"1-just-arrived/north-images":                  {"a1", "a2", "a3"},
		"9-supervisor-collation-centre/north-images":   {"s1", "s2", "s3"},
		"3-active/south-videos":                        {"should_ignore"},
	}

	for rel, lines := range dirs {
		full := filepath.Join(tmp, filepath.FromSlash(rel))
		if err := os.MkdirAll(full, 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(full, "prompt.txt"), []byte(strings.Join(lines, "\n")), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Simulate already-generated 0001.jpg in 3-active/south-images
	if err := os.WriteFile(filepath.Join(tmp, "3-active", "south-images", "0001.jpg"), []byte("fakejpg"), 0644); err != nil {
		t.Fatal(err)
	}

	// Test weighted limits + resume skip
	tasks, summaries, skipped, err := discoverTasks(tmp, options{
		format:          "jpg",
		activeLimit:     3,
		agentLimit:      2,
		supervisorLimit: 1,
	})
	if err != nil {
		t.Fatalf("discoverTasks failed: %v", err)
	}
	if skipped != 1 {
		t.Fatalf("expected 1 skipped existing file, got %d", skipped)
	}
	// Expected pending: 3-active (3-1=2) + 1-just-arrived (2) + 9-supervisor (1) = 5
	if len(tasks) != 5 {
		t.Fatalf("expected 5 pending tasks, got %d (%+v)", len(tasks), tasks)
	}
	if len(summaries) != 3 {
		t.Fatalf("expected 3 image folder summaries (videos ignored), got %d", len(summaries))
	}

	// Test folderFilter
	filtered, _, _, err := discoverTasks(tmp, options{
		format:       "jpg",
		limit:        2,
		folderFilter: "1-just-arrived",
	})
	if err != nil {
		t.Fatalf("discoverTasks filtered failed: %v", err)
	}
	if len(filtered) != 2 || filtered[0].Key != "1-just-arrived/north-images/0001" {
		t.Fatalf("unexpected filtered tasks: %+v", filtered)
	}
}

func TestBuildBatchJSONLAndExtractBatchResponseImage(t *testing.T) {
	tasks := []imageTask{
		{Key: "3-active/south-images/0001", Prompt: "Vertical 9:16 candid photo in Southern Nigeria."},
	}
	jsonl, err := buildBatchJSONL(tasks, options{
		aspect: "9:16",
		size:   "0.5K",
	})
	if err != nil {
		t.Fatalf("buildBatchJSONL failed: %v", err)
	}

	var req map[string]interface{}
	if err := json.Unmarshal(bytes.TrimSpace(jsonl), &req); err != nil {
		t.Fatalf("unmarshal jsonl line: %v", err)
	}
	if req["key"] != "3-active/south-images/0001" {
		t.Fatalf("unexpected key: %v", req["key"])
	}

	tiny := makeTinyPNG(t)
	b64 := base64.StdEncoding.EncodeToString(tiny)

	// Test camelCase inlineData
	camelLine := []byte(`{"key":"3-active/south-images/0001","response":{"candidates":[{"finishReason":"STOP","content":{"parts":[{"inlineData":{"mimeType":"image/png","data":"` + b64 + `"}}]}}]}}`)
	k1, img1, mt1, err := extractBatchResponseImage(camelLine)
	if err != nil || k1 != "3-active/south-images/0001" || mt1 != "image/png" || !bytes.Equal(img1, tiny) {
		t.Fatalf("camelCase parse failed: k=%q mt=%q len=%d err=%v", k1, mt1, len(img1), err)
	}

	// Test snake_case inline_data
	snakeLine := []byte(`{"key":"1-just-arrived/north-images/0002","response":{"candidates":[{"finishReason":"STOP","content":{"parts":[{"inline_data":{"mime_type":"image/png","data":"` + b64 + `"}}]}}]}}`)
	k2, img2, mt2, err := extractBatchResponseImage(snakeLine)
	if err != nil || k2 != "1-just-arrived/north-images/0002" || mt2 != "image/png" || !bytes.Equal(img2, tiny) {
		t.Fatalf("snake_case parse failed: k=%q mt=%q len=%d err=%v", k2, mt2, len(img2), err)
	}
}

func TestSaveImageBytesPNGToJPEG(t *testing.T) {
	tmp := t.TempDir()
	outPath := filepath.Join(tmp, "nested", "0001.jpg")
	tinyPNG := makeTinyPNG(t)

	if err := saveImageBytes(outPath, tinyPNG, "image/png", "jpg", 82); err != nil {
		t.Fatalf("saveImageBytes failed: %v", err)
	}

	raw, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read saved jpg: %v", err)
	}
	if _, err := jpeg.Decode(bytes.NewReader(raw)); err != nil {
		t.Fatalf("saved output is not valid JPEG: %v", err)
	}
	if _, err := os.Stat(outPath + ".tmp"); !os.IsNotExist(err) {
		t.Fatalf("temp file should not remain after atomic rename")
	}
}
