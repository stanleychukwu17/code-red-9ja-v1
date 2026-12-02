package simulation

import (
	"math/rand"
	"strings"
	"testing"
)

func TestStateZoneSlugCoverage(t *testing.T) {
	validZones := map[string]bool{
		"south-east":    true,
		"south-south":   true,
		"south-west":    true,
		"north-central": true,
		"north-east":    true,
		"north-west":    true,
	}

	for _, id := range AllNigerianStateIDs {
		zone := StateZoneSlug(id)
		if !validZones[zone] {
			t.Fatalf("state_id %d mapped to invalid zone %q", id, zone)
		}
	}

	if got := StateZoneSlug(14); got != "south-east" {
		t.Fatalf("expected Enugu (14) -> south-east, got %q", got)
	}
	if got := StateZoneSlug(17); got != "south-east" {
		t.Fatalf("expected Imo (17) -> south-east, got %q", got)
	}
	if got := StateZoneSlug(33); got != "south-south" {
		t.Fatalf("expected Rivers (33) -> south-south, got %q", got)
	}
	if got := StateZoneSlug(25); got != "south-west" {
		t.Fatalf("expected Lagos (25) -> south-west, got %q", got)
	}
}

func TestFolderMediaIndexPickMedia(t *testing.T) {
	idx := newFolderMediaIndex()
	rng := rand.New(rand.NewSource(42))

	// Simulate R2 prefixes: demo/arriving/south-east/{images,videos,audios}
	sc, zn, mt, supported, ok := parseFolderSegments("demo/arriving/south-east/images/", "demo/")
	if !ok || !supported || sc != "just_arrived" || zn != "south-east" || mt != "image" {
		t.Fatalf("unexpected parse result: sc=%q zn=%q mt=%q supported=%v ok=%v", sc, zn, mt, supported, ok)
	}

	idx.registerFolder("just_arrived", "south-east", "image", 101)
	idx.registerFolder("just_arrived", "south-east", "video", 102)
	idx.registerFolder("just_arrived", "general", "audio", 103)

	idx.assetsByFolderID[101] = []DemoMediaAsset{{ID: 1, FolderID: 101, URL: "https://cdn.test/img1.jpg", MediaType: "image"}}
	idx.assetsByFolderID[102] = []DemoMediaAsset{{ID: 2, FolderID: 102, URL: "https://cdn.test/vid1.mp4", MediaType: "video"}}
	idx.assetsByFolderID[103] = []DemoMediaAsset{{ID: 3, FolderID: 103, URL: "https://cdn.test/aud1.mp3", MediaType: "audio"}}

	// Unsupported directory (documents) should not mark supported=true
	_, _, _, docSupported, docOk := parseFolderSegments("demo/arriving/south-east/documents/", "demo/")
	if !docOk || docSupported {
		t.Fatalf("expected documents dir to be parsed as unsupported, got ok=%v supported=%v", docOk, docSupported)
	}

	// Exact match in south-east returns folder 101 or 102
	picked, found := idx.PickMedia(rng, "just_arrived", "south-east")
	if !found || (picked.FolderID != 101 && picked.FolderID != 102) {
		t.Fatalf("expected folder 101 or 102 for exact south-east match, got found=%v picked=%+v", found, picked)
	}

	// Empty zone falls back to "general" (folder 103)
	pickedFallback, foundFallback := idx.PickMedia(rng, "just_arrived", "north-west")
	if !foundFallback || pickedFallback.FolderID != 103 {
		t.Fatalf("expected fallback to general folder 103, got found=%v picked=%+v", foundFallback, pickedFallback)
	}

	// Unknown status returns false (text-only fallback)
	if _, foundMissing := idx.PickMedia(rng, "counting_sorting", "south-east"); foundMissing {
		t.Fatal("expected false when no assets exist for status")
	}
}

func TestBuildScriptsHaveMeaningfulTitles(t *testing.T) {
	rng := rand.New(rand.NewSource(99))
	waves := []string{
		WaveArrival, WaveSetup, WaveActive, WaveIssuesSurge,
		WaveCounting, WaveResultsDeclared, WaveCollation, WaveMixed,
	}

	for _, w := range waves {
		for i := 0; i < 20; i++ {
			ag := BuildAgentUpdateScript(rng, w, 30, 15, "St. Mary Primary School", "24/01/05/001", "Ikeja", "Ikeja")
			if words := strings.Fields(ag.Title); len(words) < 2 {
				t.Fatalf("agent title too short for wave %s: %q", w, ag.Title)
			}
			if ag.StatusCategoryID < 1 || ag.StatusCategoryID > 8 {
				t.Fatalf("invalid agent status_category_id %d for wave %s", ag.StatusCategoryID, w)
			}

			sup := BuildSupervisorUpdateScript(rng, w, "ward_election_supervisor", 30, 15, "Eziama", "ABIA")
			if words := strings.Fields(sup.Title); len(words) < 2 {
				t.Fatalf("supervisor title too short for wave %s: %q", w, sup.Title)
			}
			if sup.StatusCategoryID < 9 || sup.StatusCategoryID > 12 {
				t.Fatalf("invalid supervisor status_category_id %d for wave %s", sup.StatusCategoryID, w)
			}
		}
	}
}
