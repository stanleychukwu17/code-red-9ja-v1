package simulation

import (
	"context"
	"fmt"
	"math/rand"
	"sort"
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

// Fixed list of "{zone}-{media}" folder names and their zone + media type
var zoneMediaTargets = map[string]zoneMediaTarget{
	"north-central-images": {"north-central", "image"},
	"north-central-videos": {"north-central", "video"},
	"north-east-images":    {"north-east", "image"},
	"north-east-videos":    {"north-east", "video"},
	"north-west-images":    {"north-west", "image"},
	"north-west-videos":    {"north-west", "video"},
	"south-east-images":    {"south-east", "image"},
	"south-east-videos":    {"south-east", "video"},
	"south-south-images":   {"south-south", "image"},
	"south-south-videos":   {"south-south", "video"},
	"south-west-images":    {"south-west", "image"},
	"south-west-videos":    {"south-west", "video"},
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
	// e.g. r2Prefix = "election-demo/1-just-arrived/north-central-images/"
	//   -> rel   = "1-just-arrived/north-central-images"
	//   -> parts = ["1-just-arrived", "north-central-images"]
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

	// parts[1] is the "{zone}-{media}" leaf folder, e.g. "north-central-images" or "south-east-videos"
	// target is the resolved zone + media pair, e.g. zoneMediaTarget{zoneSlug: "north-central", mediaType: "image"}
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

		folderIndex.registerFolder(folder.scenarioSlug, folder.zoneSlug, folder.mediaType, folder.id)
	}

	return folderIndex, nil
}

func (idx *FolderMediaIndex) registerFolder(scenarioSlug, zoneSlug, mediaType string, folderID int32) {
	if idx.folderMap[scenarioSlug] == nil {
		idx.folderMap[scenarioSlug] = make(map[string]map[string][]int32)
	}
	if idx.folderMap[scenarioSlug][zoneSlug] == nil {
		idx.folderMap[scenarioSlug][zoneSlug] = make(map[string][]int32)
	}
	idx.folderMap[scenarioSlug][zoneSlug][mediaType] = append(idx.folderMap[scenarioSlug][zoneSlug][mediaType], folderID)
}

func (idx *FolderMediaIndex) Summaries() []ResolvedMediaFolderSummary {
	return idx.summaries
}

func (idx *FolderMediaIndex) TotalAssets() int {
	return idx.totalAssets
}

// PickMedia selects one random non-empty folder ID across (images, videos, audios)
// for the given (statusSlug, zoneSlug) and returns a random asset from that folder.
// Falls back to ("general") and then any other zone under the same statusSlug.
func (idx *FolderMediaIndex) PickMedia(rng *rand.Rand, statusSlug string, zoneSlug string) (*DemoMediaAsset, bool) {
	if idx == nil {
		return nil, false
	}

	zones, ok := idx.folderMap[statusSlug]
	if !ok || len(zones) == 0 {
		return nil, false
	}

	// 1. Exact zone match
	if candidateIDs := idx.collectNonEmptyFolders(zones[zoneSlug]); len(candidateIDs) > 0 {
		return idx.pickFromFolderIDs(rng, candidateIDs)
	}

	// 2. General zone fallback under same scenario
	if candidateIDs := idx.collectNonEmptyFolders(zones["general"]); len(candidateIDs) > 0 {
		return idx.pickFromFolderIDs(rng, candidateIDs)
	}

	// 3. Deterministic cross-zone fallback under same scenario
	otherZones := make([]string, 0, len(zones))
	for z := range zones {
		if z != zoneSlug && z != "general" {
			otherZones = append(otherZones, z)
		}
	}
	sort.Strings(otherZones)

	var allCandidateIDs []int32
	for _, z := range otherZones {
		allCandidateIDs = append(allCandidateIDs, idx.collectNonEmptyFolders(zones[z])...)
	}
	if len(allCandidateIDs) > 0 {
		return idx.pickFromFolderIDs(rng, allCandidateIDs)
	}

	return nil, false
}

func (idx *FolderMediaIndex) collectNonEmptyFolders(byMediaType map[string][]int32) []int32 {
	if len(byMediaType) == 0 {
		return nil
	}
	var ids []int32
	for _, mt := range []string{"image", "video", "audio"} {
		for _, fid := range byMediaType[mt] {
			if len(idx.assetsByFolderID[fid]) > 0 {
				ids = append(ids, fid)
			}
		}
	}
	return ids
}

func (idx *FolderMediaIndex) pickFromFolderIDs(rng *rand.Rand, folderIDs []int32) (*DemoMediaAsset, bool) {
	if len(folderIDs) == 0 {
		return nil, false
	}
	chosenFolderID := folderIDs[rng.Intn(len(folderIDs))]
	assets := idx.assetsByFolderID[chosenFolderID]
	if len(assets) == 0 {
		return nil, false
	}
	chosen := assets[rng.Intn(len(assets))]
	return &chosen, true
}
