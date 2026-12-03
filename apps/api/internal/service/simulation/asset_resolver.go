package simulation

import (
	"context"
	"fmt"
	"math/rand"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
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

// normalizeScenarioSlug maps folder directory names (including numbered/role-prefixed folders
// like "1-just-arrived" or "10-supervisor-field-monitoring") and aliases to canonical status slugs.
func normalizeScenarioSlug(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "-", "_")
	s = strings.ReplaceAll(s, " ", "_")

	// Strip optional leading numeric ordering prefix (e.g. "1_", "10_", "12_")
	if idx := strings.IndexByte(s, '_'); idx > 0 {
		allDigits := true
		for i := 0; i < idx; i++ {
			if s[i] < '0' || s[i] > '9' {
				allDigits = false
				break
			}
		}
		if allDigits {
			s = s[idx+1:]
		}
	}

	// Strip optional "supervisor_" prefix (e.g. "supervisor_logistics" -> "logistics")
	s = strings.TrimPrefix(s, "supervisor_")

	switch s {
	case "arriving", "just_arrived", "arrival":
		return "just_arrived"
	case "not_started", "setup", "preparation":
		return "not_started"
	case "active", "voting", "accreditation":
		return "active"
	case "suspended", "paused", "pause":
		return "suspended"
	case "disrupted", "disruption", "violence", "emergency":
		return "disrupted"
	case "concluded", "closed", "close_of_polls":
		return "concluded"
	case "counting", "counting_sorting", "sorting":
		return "counting_sorting"
	case "declared", "results_declared", "result_declared":
		return "results_declared"
	case "collation", "collation_centre", "collation_center":
		return "collation_centre"
	case "monitoring", "field_monitoring", "inspection":
		return "field_monitoring"
	case "logistics":
		return "logistics"
	case "security":
		return "security"
	default:
		return s
	}
}

// normalizeZoneSlug normalizes geopolitical zone folder names into hyphenated slugs.
func normalizeZoneSlug(raw string) string {
	z := strings.ToLower(strings.TrimSpace(raw))
	z = strings.ReplaceAll(z, "_", "-")
	z = strings.ReplaceAll(z, " ", "-")
	return z
}

// mapLeafDirToMediaType converts a leaf directory name into a supported
// polling_unit_update_media.media_type ('image', 'video', 'audio').
func mapLeafDirToMediaType(leaf string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(leaf)) {
	case "images", "image", "photos", "photo", "pics":
		return "image", true
	case "videos", "video", "clips", "clip":
		return "video", true
	case "audios", "audio", "voice", "voices", "voice_notes", "voicenotes":
		return "audio", true
	default:
		return "", false
	}
}

// normalizeRootPrefix trims whitespace and surrounding slashes from an R2 root prefix,
// returning an empty string or a normalized prefix ending with "/".
func normalizeRootPrefix(root string) string {
	clean := strings.Trim(strings.TrimSpace(root), "/")
	if clean == "" {
		return ""
	}
	return clean + "/"
}

// parseFolderSegments parses `{root}/{scenario}/{zone}/{media_dir}` or `{root}/{scenario}/{media_dir}`.
func parseFolderSegments(r2Prefix, rootPrefix string) (scenarioSlug, zoneSlug, mediaType string, supported bool, ok bool) {
	rel := r2Prefix
	if rootPrefix != "" {
		if !strings.HasPrefix(rel, rootPrefix) {
			return "", "", "", false, false
		}
		rel = strings.TrimPrefix(rel, rootPrefix)
	}
	rel = strings.Trim(rel, "/")
	if rel == "" {
		return "", "", "", false, false
	}

	parts := strings.Split(rel, "/")
	switch len(parts) {
	case 2:
		// e.g. arriving/images
		mt, isSupported := mapLeafDirToMediaType(parts[1])
		return normalizeScenarioSlug(parts[0]), "general", mt, isSupported, true
	case 3:
		// e.g. arriving/south-east/images
		mt, isSupported := mapLeafDirToMediaType(parts[2])
		return normalizeScenarioSlug(parts[0]), normalizeZoneSlug(parts[1]), mt, isSupported, true
	default:
		// Handle deeper nesting where the leaf is still a recognized media directory
		if len(parts) > 3 {
			mt, isSupported := mapLeafDirToMediaType(parts[len(parts)-1])
			if isSupported {
				return normalizeScenarioSlug(parts[0]), normalizeZoneSlug(parts[1]), mt, true, true
			}
		}
		return "", "", "", false, false
	}
}

// LoadFolderIndex queries asset_folders and media_assets in bulk to build a
// fast in-memory resolver keyed by folder_id.
func LoadFolderIndex(ctx context.Context, pool *pgxpool.Pool, rootPrefix string) (*FolderMediaIndex, error) {
	idx := newFolderMediaIndex()
	normRoot := normalizeRootPrefix(rootPrefix)

	var query string
	var args []interface{}
	if normRoot != "" {
		query = `SELECT id, r2_prefix FROM asset_folders WHERE r2_prefix LIKE $1 ORDER BY r2_prefix ASC`
		args = []interface{}{normRoot + "%"}
	} else {
		query = `SELECT id, r2_prefix FROM asset_folders ORDER BY r2_prefix ASC`
	}

	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query asset_folders: %w", err)
	}
	defer rows.Close()

	type parsedFolder struct {
		id           int32
		r2Prefix     string
		scenarioSlug string
		zoneSlug     string
		mediaType    string
		supported    bool
	}

	var parsed []parsedFolder
	var folderIDs []int32

	for rows.Next() {
		var id int32
		var r2Prefix string
		if err := rows.Scan(&id, &r2Prefix); err != nil {
			return nil, fmt.Errorf("failed to scan asset_folder: %w", err)
		}

		scenario, zone, mt, supported, ok := parseFolderSegments(r2Prefix, normRoot)
		if !ok {
			continue
		}

		parsed = append(parsed, parsedFolder{
			id:           id,
			r2Prefix:     r2Prefix,
			scenarioSlug: scenario,
			zoneSlug:     zone,
			mediaType:    mt,
			supported:    supported,
		})
		folderIDs = append(folderIDs, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating asset_folders: %w", err)
	}

	if len(folderIDs) == 0 {
		return idx, nil
	}

	// Bulk load all assets belonging to matched folder IDs
	assetRows, err := pool.Query(ctx, `
		SELECT id, folder_id, public_url, file_type, duration_seconds, file_size_bytes
		FROM media_assets
		WHERE folder_id = ANY($1::int[])
	`, folderIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to query media_assets by folder_ids: %w", err)
	}
	defer assetRows.Close()

	for assetRows.Next() {
		var id, folderID int32
		var publicURL, fileType string
		var durSec *int32
		var sizeBytes int64
		if err := assetRows.Scan(&id, &folderID, &publicURL, &fileType, &durSec, &sizeBytes); err != nil {
			return nil, fmt.Errorf("failed to scan media_asset: %w", err)
		}

		idx.assetsByFolderID[folderID] = append(idx.assetsByFolderID[folderID], DemoMediaAsset{
			ID:              id,
			FolderID:        folderID,
			URL:             publicURL,
			MediaType:       fileType,
			DurationSeconds: durSec,
			FileSizeBytes:   sizeBytes,
		})
	}
	if err := assetRows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating media_assets: %w", err)
	}

	for _, pf := range parsed {
		assets := idx.assetsByFolderID[pf.id]
		count := len(assets)
		displayType := pf.mediaType
		if !pf.supported {
			displayType = "unsupported"
		}

		idx.summaries = append(idx.summaries, ResolvedMediaFolderSummary{
			FolderID:     pf.id,
			R2Prefix:     pf.r2Prefix,
			ScenarioSlug: pf.scenarioSlug,
			ZoneSlug:     pf.zoneSlug,
			MediaType:    displayType,
			AssetCount:   count,
		})

		if !pf.supported || count == 0 {
			continue
		}

		// Ensure asset MediaType matches the folder's supported type ('image', 'video', 'audio')
		for i := range assets {
			assets[i].MediaType = pf.mediaType
		}
		idx.assetsByFolderID[pf.id] = assets
		idx.totalAssets += count

		idx.registerFolder(pf.scenarioSlug, pf.zoneSlug, pf.mediaType, pf.id)
	}

	return idx, nil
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
