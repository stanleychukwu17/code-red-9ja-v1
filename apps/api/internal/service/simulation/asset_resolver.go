package simulation

import (
	"context"
	"fmt"
	"math/rand"
	"strings"

	"free9ja/api/internal/db/queries"
)

type DemoMediaAsset struct {
	ID              int32
	FolderID        int32
	URL             string
	MediaType       string // "image", "video", "audio"
	DurationSeconds *int32
	FileSizeBytes   int64
}

// FolderMediaIndex holds media assets grouped by folder_id and indexed by
// scenario -> zone -> mediaType -> []folderID.
type FolderMediaIndex struct {
	// folderMap[scenarioSlug][zoneSlug][mediaType] = []folderID
	folderMap        map[string]map[string]map[string][]int32
	assetsByFolderID map[int32][]DemoMediaAsset
	summaries        []ResolvedMediaFolderSummary
	totalAssets      int
}

func newFolderMediaIndex() *FolderMediaIndex {
	return &FolderMediaIndex{
		folderMap:        make(map[string]map[string]map[string][]int32),
		assetsByFolderID: make(map[int32][]DemoMediaAsset),
		summaries:        []ResolvedMediaFolderSummary{},
	}
}

// Fixed list of scenario folder names and their matching status slugs
var scenarioFolderSlugs = map[string]string{
	"1-just-arrived":                 "just_arrived",
	"2-not-started":                  "not_started",
	"3-active":                       "active",
	"4-suspended":                    "suspended",
	"5-disrupted":                    "disrupted",
	"6-concluded":                    "concluded",
	"7-counting-sorting":             "counting_sorting",
	"8-results-declared":             "results_declared",
	"9-supervisor-collation-centre":  "collation_centre",
	"10-supervisor-field-monitoring": "field_monitoring",
	"11-supervisor-logistics":        "logistics",
	"12-supervisor-security":         "security",
}

type zoneMediaTarget struct {
	zoneSlug  string
	mediaType string
}

// Fixed list of "{region}-{media}" folder names and their region + media type
var zoneMediaTargets = map[string]zoneMediaTarget{
	"north-images": {"north", "image"},
	"north-videos": {"north", "video"},
	"south-images": {"south", "image"},
	"south-videos": {"south", "video"},
}

// Clean up the root folder name so it ends with "/"
func normalizeRootPrefix(root string) string {
	clean := strings.Trim(strings.TrimSpace(root), "/")
	if clean == "" {
		return ""
	}
	return clean + "/"
}

// Match a folder path like "election-demo/1-just-arrived/north-central-images/" against our fixed maps.
func parseFolderSegments(r2Prefix, rootPrefix string) (scenarioSlug, zoneSlug, mediaType string, supported bool, ok bool) {
	// Skip folders outside the expected root (e.g. rootPrefix = "election-demo/")
	if !strings.HasPrefix(r2Prefix, rootPrefix) {
		return "", "", "", false, false
	}

	// Strip the root prefix and trailing slash, leaving only the relative folder path:
	// e.g. r2Prefix = "election-demo/1-just-arrived/north-images/"
	//   -> rel   = "1-just-arrived/north-images"
	//   -> parts = ["1-just-arrived", "north-images"]
	rel := strings.Trim(strings.TrimPrefix(r2Prefix, rootPrefix), "/")
	parts := strings.Split(rel, "/")
	if len(parts) != 2 {
		// Ignore root-only or parent-only folders like "election-demo/1-just-arrived/" (len 1)
		return "", "", "", false, false
	}

	// parts[0] is the numbered scenario folder, e.g. "1-just-arrived" or "10-supervisor-field-monitoring"
	// scenario is its mapped canonical status slug, e.g. "just_arrived" or "field_monitoring"
	scenario, hasScenario := scenarioFolderSlugs[parts[0]]
	if !hasScenario {
		return "", "", "", false, false
	}

	// parts[1] is the "{region}-{media}" leaf folder, e.g. "north-images" or "south-videos"
	// target is the resolved region + media pair, e.g. zoneMediaTarget{zoneSlug: "north", mediaType: "image"}
	target, hasTarget := zoneMediaTargets[parts[1]]
	if !hasTarget {
		// Skip folders that aren't in our fixed zone+media list
		return "", "", "", false, false
	}

	return scenario, target.zoneSlug, target.mediaType, true, true
}

// LoadFolderIndex queries asset_folders and media_assets in bulk to build a
// fast in-memory resolver keyed by folder_id.
func LoadFolderIndex(ctx context.Context, q queries.Querier, rootPrefix string) (*FolderMediaIndex, error) {
	// Clean up the root folder name (e.g. "election-demo/") and fail if it's empty
	normRoot := normalizeRootPrefix(rootPrefix)
	if normRoot == "" {
		return nil, fmt.Errorf("media root prefix is required")
	}

	// Create the empty lookup index we'll fill with folders and their media files
	folderIndex := newFolderMediaIndex()

	// Load all folders inside this root folder from the database
	folderRows, err := q.ListSimulationAssetFoldersByPrefix(ctx, normRoot+"%")
	if err != nil {
		return nil, fmt.Errorf("failed to query asset_folders: %w", err)
	}

	// Holds the scenario, zone, and media type we extract from each folder path
	type parsedFolder struct {
		id           int32
		r2Prefix     string
		scenarioSlug string
		zoneSlug     string
		mediaType    string
		supported    bool
	}

	// Keep the matched folder info and their IDs so we can load all media files in one query next
	var matchedFolders []parsedFolder
	var folderIDs []int32

	// Extract scenario, zone, and media type from each folder path, skipping unrecognized paths
	for _, row := range folderRows {
		// Split the folder path into scenario, zone, and media type; skip if it doesn't match
		scenario, zone, mediaTyp, supported, ok := parseFolderSegments(row.R2Prefix, normRoot)
		if !ok {
			continue
		}

		// Save the folder info so we can group its media files later
		matchedFolders = append(matchedFolders, parsedFolder{
			id:           row.ID,
			r2Prefix:     row.R2Prefix,
			scenarioSlug: scenario,
			zoneSlug:     zone,
			mediaType:    mediaTyp,
			supported:    supported,
		})

		// Save the folder ID so we can fetch all its files in one batch
		folderIDs = append(folderIDs, row.ID)
	}

	// if no folders, we can folderIndex which will mostly likely be an empty index
	if len(folderIDs) == 0 {
		return folderIndex, nil
	}

	// Bulk load all assets belonging to matched folder IDs
	assetRows, err := q.ListSimulationMediaAssetsByFolderIDs(ctx, folderIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to query media_assets by folder_ids: %w", err)
	}

	// Group each media file under its folder ID
	for _, a := range assetRows {
		// Grab video/audio length if it has one
		var durSec *int32
		if a.DurationSeconds.Valid {
			v := a.DurationSeconds.Int32
			durSec = &v
		}

		folderID := a.FolderID.Int32
		folderIndex.assetsByFolderID[folderID] = append(folderIndex.assetsByFolderID[folderID], DemoMediaAsset{
			ID:              a.ID,
			FolderID:        folderID,
			URL:             a.PublicUrl,
			MediaType:       a.FileType,
			DurationSeconds: durSec,
			FileSizeBytes:   a.FileSizeBytes,
		})
	}

	// Build a summary for each folder and register usable ones for picking media
	for _, folder := range matchedFolders {
		// Get all files we loaded for this folder
		assets := folderIndex.assetsByFolderID[folder.id]
		count := len(assets)
		displayType := folder.mediaType
		if !folder.supported {
			displayType = "unsupported"
		}

		// Save folder stats (name, zone, type, file count) for the admin preview UI
		folderIndex.summaries = append(folderIndex.summaries, ResolvedMediaFolderSummary{
			FolderID:     folder.id,
			R2Prefix:     folder.r2Prefix,
			ScenarioSlug: folder.scenarioSlug,
			ZoneSlug:     folder.zoneSlug,
			MediaType:    displayType,
			AssetCount:   count,
		})

		if !folder.supported || count == 0 {
			continue
		}

		// Ensure asset MediaType matches the folder's supported type ('image', 'video', 'audio')
		for i := range assets {
			assets[i].MediaType = folder.mediaType
		}
		folderIndex.assetsByFolderID[folder.id] = assets
		folderIndex.totalAssets += count

		// Index this folder ID under (scenarioSlug, zoneSlug, mediaType) for random lookup during playback.
		// Example outcome in folderIndex.folderMap:
		//   folderMap["just_arrived"]["south"]["image"] = []int32{104}
		folderIndex.registerFolder(folder.scenarioSlug, folder.zoneSlug, folder.mediaType, folder.id)
	}

	return folderIndex, nil
}

// registerFolder appends folderID to the nested (scenarioSlug -> zoneSlug -> mediaType) lookup map, initializing inner maps as needed.
func (folderIndex *FolderMediaIndex) registerFolder(scenarioSlug, zoneSlug, mediaType string, folderID int32) {
	// Ensure the scenario-level map exists before indexing by zone
	if folderIndex.folderMap[scenarioSlug] == nil {
		folderIndex.folderMap[scenarioSlug] = make(map[string]map[string][]int32)
	}

	// Ensure the zone-level map exists before appending by mediaType
	if folderIndex.folderMap[scenarioSlug][zoneSlug] == nil {
		folderIndex.folderMap[scenarioSlug][zoneSlug] = make(map[string][]int32)
	}

	// Append the folder ID to the slice for this (scenario, zone, mediaType)
	folderIndex.folderMap[scenarioSlug][zoneSlug][mediaType] = append(folderIndex.folderMap[scenarioSlug][zoneSlug][mediaType], folderID)
}

// Summaries returns the resolved media folder metadata and asset counts for UI preview.
func (folderIndex *FolderMediaIndex) Summaries() []ResolvedMediaFolderSummary {
	return folderIndex.summaries
}

// TotalAssets returns the total count of supported media assets indexed across all folders.
func (folderIndex *FolderMediaIndex) TotalAssets() int {
	return folderIndex.totalAssets
}

// PickMediaBatch returns up to count distinct random assets across non-empty folders
// for the given (statusSlug, zoneSlug).
func (folderIndex *FolderMediaIndex) PickMediaBatch(randomizer *rand.Rand, statusSlug string, zoneSlug string, count int) []DemoMediaAsset {
	if count <= 0 {
		return nil
	}

	// Look up all regional folders indexed under this status scenario.
	// Example `zones` value:
	//   map[string]map[string][]int32{
	//     "south": {"image": {104}, "video": {105}},
	//     "north": {"image": {112}, "video": {113}},
	//   }
	zones, ok := folderIndex.folderMap[statusSlug]
	if !ok || len(zones) == 0 {
		return nil
	}

	// Collect only non-empty folder IDs belonging to this exact zoneSlug (no cross-zone fallback)
	candidateIDs := folderIndex.collectNonEmptyFolders(zones[zoneSlug])
	if len(candidateIDs) == 0 {
		return nil
	}

	if count == 1 {
		if single, ok := folderIndex.pickFromFolderIDs(randomizer, candidateIDs); ok {
			return []DemoMediaAsset{*single}
		}
		return nil
	}

	picked := make([]DemoMediaAsset, 0, count)
	seen := make(map[int32]struct{}, count)
	maxAttempts := count * 6
	for attempt := 0; attempt < maxAttempts && len(picked) < count; attempt++ {
		item, ok := folderIndex.pickFromFolderIDs(randomizer, candidateIDs)
		if !ok {
			break
		}
		if _, exists := seen[item.ID]; exists {
			continue
		}
		seen[item.ID] = struct{}{}
		picked = append(picked, *item)
	}
	return picked
}

// collectNonEmptyFolders gathers all folder IDs across supported media types ("image", "video", "audio")
// that contain at least one indexed asset.
func (folderIndex *FolderMediaIndex) collectNonEmptyFolders(byMediaType map[string][]int32) []int32 {
	if len(byMediaType) == 0 {
		return nil
	}
	var ids []int32
	for _, mt := range []string{"image", "video", "audio"} {
		for _, fid := range byMediaType[mt] {
			if len(folderIndex.assetsByFolderID[fid]) > 0 {
				ids = append(ids, fid)
			}
		}
	}
	return ids
}

// pickFromFolderIDs uniformly chooses a folder from folderIDs and then returns a random asset inside that folder.
func (folderIndex *FolderMediaIndex) pickFromFolderIDs(randomizer *rand.Rand, folderIDs []int32) (*DemoMediaAsset, bool) {
	if len(folderIDs) == 0 {
		return nil, false
	}

	// Pick a random candidate folder, then select a random asset from it
	chosenFolderID := folderIDs[randomizer.Intn(len(folderIDs))]
	assets := folderIndex.assetsByFolderID[chosenFolderID]
	if len(assets) == 0 {
		return nil, false
	}

	chosen := assets[randomizer.Intn(len(assets))]
	return &chosen, true
}

// ResultsMediaPool holds image and video URLs loaded from "results-images" and "results-videos" folders.
type ResultsMediaPool struct {
	ImageURLs []string
	VideoURLs []string
}

// LoadResultsMediaPool loads media assets from any asset folder containing "results-images" or "results-videos".
func LoadResultsMediaPool(ctx context.Context, q queries.Querier) (*ResultsMediaPool, error) {
	resultsMediaPool := &ResultsMediaPool{
		ImageURLs: []string{},
		VideoURLs: []string{},
	}

	// Find all simulation asset folders matching "demo-results-*" and exit early if none exist
	folders, err := q.ListSimulationAssetFoldersByPrefix(ctx, "%demo-results-%")
	if err != nil {
		return nil, fmt.Errorf("failed to query results asset folders: %w", err)
	}
	if len(folders) == 0 {
		return resultsMediaPool, nil
	}

	// Track folder IDs for images and videos separately
	var imageFolderIDs []int32
	var videoFolderIDs []int32

	// Map each folder ID to "image" or "video" and collect all matching folder IDs
	folderKind := make(map[int32]string, len(folders))
	allFolderIDs := make([]int32, 0, len(folders))

	// Sort each folder into image or video based on its R2 prefix
	for _, f := range folders {
		lower := strings.ToLower(f.R2Prefix)
		switch {
		// Folder for result sheet images
		case strings.Contains(lower, "demo-results-images"):
			imageFolderIDs = append(imageFolderIDs, f.ID)
			folderKind[f.ID] = "image"
			allFolderIDs = append(allFolderIDs, f.ID)
		// Folder for result verification videos
		case strings.Contains(lower, "demo-results-videos"):
			videoFolderIDs = append(videoFolderIDs, f.ID)
			folderKind[f.ID] = "video"
			allFolderIDs = append(allFolderIDs, f.ID)
		}
	}

	// Stop early if no image or video folders matched
	if len(allFolderIDs) == 0 {
		return resultsMediaPool, nil
	}

	// Fetch all media assets inside the matched image and video folders
	assets, err := q.ListSimulationMediaAssetsByFolderIDs(ctx, allFolderIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to load results media assets: %w", err)
	}

	_ = imageFolderIDs
	_ = videoFolderIDs
	// Group non-empty asset URLs into image and video lists by their folder type
	for _, a := range assets {
		if a.PublicUrl == "" {
			continue
		}
		// Add image or video to the pool based on its folder type
		if folderKind[a.FolderID.Int32] == "image" {
			resultsMediaPool.ImageURLs = append(resultsMediaPool.ImageURLs, a.PublicUrl)
		} else if folderKind[a.FolderID.Int32] == "video" {
			resultsMediaPool.VideoURLs = append(resultsMediaPool.VideoURLs, a.PublicUrl)
		}
	}

	return resultsMediaPool, nil
}

func (p *ResultsMediaPool) PickRandomImage(rng *rand.Rand) string {
	if p != nil && len(p.ImageURLs) > 0 {
		return p.ImageURLs[rng.Intn(len(p.ImageURLs))]
	}
	return "/nigerian_result_sheet_mockup.png"
}

func (p *ResultsMediaPool) PickRandomVideo(rng *rand.Rand) string {
	if p != nil && len(p.VideoURLs) > 0 {
		return p.VideoURLs[rng.Intn(len(p.VideoURLs))]
	}
	return ""
}
