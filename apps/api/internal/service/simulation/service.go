package simulation

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

type assignedAgentRow struct {
	AssignmentID          int64
	UserID                int64
	PartyID               int16
	StateID               int16
	StateName             string
	StateLat              *float64
	StateLng              *float64
	LgaID                 int32
	LgaName               string
	WardID                int32
	WardName              string
	PollingUnitID         int32
	PUName                string
	PUCode                string
	PULat                 *float64
	PULng                 *float64
	SenatorialDistrictID  pgtype.Int4
	FederalConstituencyID pgtype.Int4
	StateConstituencyID   pgtype.Int4
}

type assignedSupervisorRow struct {
	RoleType              string
	UserID                int64
	PartyID               int16
	StateID               int16
	StateName             string
	StateLat              *float64
	StateLng              *float64
	LgaID                 pgtype.Int4
	WardID                pgtype.Int4
	SenatorialDistrictID  pgtype.Int4
	FederalConstituencyID pgtype.Int4
	StateConstituencyID   pgtype.Int4
	AreaName              string
}

type preparedUpdate struct {
	RoleType              string
	AssignmentID          pgtype.Int8
	UserID                int64
	PollingUnitID         pgtype.Int4
	ElectionGroupID       int32
	PartyID               int16
	StateID               int16
	LgaID                 pgtype.Int4
	WardID                pgtype.Int4
	SenatorialDistrictID  pgtype.Int4
	FederalConstituencyID pgtype.Int4
	StateConstituencyID   pgtype.Int4
	Script                GeneratedUpdateScript
	Media                 *DemoMediaAsset
	Latitude              float64
	Longitude             float64
	AccuracyMeters        float64
	CreatedAt             time.Time
}

func clampPercent(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func boolOrDefault(ptr *bool, def bool) bool {
	if ptr == nil {
		return def
	}
	return *ptr
}

func normalizeMediaRoot(prefix string) string {
	trimmed := strings.TrimSpace(prefix)
	if trimmed == "" {
		return "demo"
	}
	return trimmed
}

func (s *Service) Preview(ctx context.Context, req PreviewRequest) (*PreviewResponse, error) {
	if req.ElectionGroupID <= 0 {
		return nil, errors.New("election_group_id is required")
	}

	stateFilter := req.StateIDs
	if len(stateFilter) == 0 {
		stateFilter = nil
	}

	var partyFilter interface{}
	if req.PartyID != nil && *req.PartyID > 0 {
		partyFilter = *req.PartyID
	}

	byStateMap := make(map[int16]*StateAssignmentCount)
	ensureState := func(id int16, name string) *StateAssignmentCount {
		if existing, ok := byStateMap[id]; ok {
			return existing
		}
		entry := &StateAssignmentCount{
			StateID:   id,
			StateName: name,
			ZoneSlug:  StateZoneSlug(id),
		}
		byStateMap[id] = entry
		return entry
	}

	// 1. Count polling unit assignments per state
	puRows, err := s.pool.Query(ctx, `
		SELECT pua.state_id, st.name, COUNT(*)::int
		FROM polling_unit_assignments pua
		JOIN c_states st ON st.id = pua.state_id
		WHERE pua.election_group_id = $1
		  AND ($2::smallint IS NULL OR pua.party_id = $2)
		  AND ($3::smallint[] IS NULL OR pua.state_id = ANY($3::smallint[]))
		GROUP BY pua.state_id, st.name
	`, req.ElectionGroupID, partyFilter, stateFilter)
	if err != nil {
		return nil, fmt.Errorf("failed to count polling unit assignments: %w", err)
	}
	defer puRows.Close()

	totalPUAgents := 0
	totalCappedPUAgents := 0
	for puRows.Next() {
		var stID int16
		var stName string
		var cnt int
		if err := puRows.Scan(&stID, &stName, &cnt); err != nil {
			return nil, err
		}
		entry := ensureState(stID, stName)
		entry.PollingAgents = cnt
		capped := cnt
		if req.MaxPerState > 0 && capped > req.MaxPerState {
			capped = req.MaxPerState
		}
		entry.CappedPollingAgents = capped
		totalPUAgents += cnt
		totalCappedPUAgents += capped
	}
	if err := puRows.Err(); err != nil {
		return nil, err
	}

	// 2. Count supervisor assignments per state (ward, lga, state)
	countSupervisors := func(table string, apply func(*StateAssignmentCount, int)) (int, error) {
		q := fmt.Sprintf(`
			SELECT s.state_id, st.name, COUNT(*)::int
			FROM %s s
			JOIN c_states st ON st.id = s.state_id
			WHERE s.election_group_id = $1
			  AND ($2::smallint IS NULL OR s.party_id = $2)
			  AND ($3::smallint[] IS NULL OR s.state_id = ANY($3::smallint[]))
			GROUP BY s.state_id, st.name
		`, table)
		rows, qErr := s.pool.Query(ctx, q, req.ElectionGroupID, partyFilter, stateFilter)
		if qErr != nil {
			return 0, qErr
		}
		defer rows.Close()
		total := 0
		for rows.Next() {
			var stID int16
			var stName string
			var cnt int
			if sErr := rows.Scan(&stID, &stName, &cnt); sErr != nil {
				return 0, sErr
			}
			apply(ensureState(stID, stName), cnt)
			total += cnt
		}
		return total, rows.Err()
	}

	wardTotal, err := countSupervisors("ward_election_supervisors", func(s *StateAssignmentCount, c int) { s.WardSupervisors = c })
	if err != nil {
		return nil, fmt.Errorf("failed to count ward supervisors: %w", err)
	}
	lgaTotal, err := countSupervisors("lga_election_supervisors", func(s *StateAssignmentCount, c int) { s.LgaSupervisors = c })
	if err != nil {
		return nil, fmt.Errorf("failed to count lga supervisors: %w", err)
	}
	stateSupTotal, err := countSupervisors("state_election_supervisors", func(s *StateAssignmentCount, c int) { s.StateSupervisors = c })
	if err != nil {
		return nil, fmt.Errorf("failed to count state supervisors: %w", err)
	}

	// 3. Existing simulated/live updates & issues count for context
	var existingUpdates int
	if err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int
		FROM polling_unit_updates
		WHERE election_group_id = $1
		  AND ($2::smallint IS NULL OR party_id = $2)
		  AND ($3::smallint[] IS NULL OR state_id = ANY($3::smallint[]))
	`, req.ElectionGroupID, partyFilter, stateFilter).Scan(&existingUpdates); err != nil {
		return nil, fmt.Errorf("failed to count existing updates: %w", err)
	}

	var existingIssues int
	if err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int
		FROM polling_unit_with_issues_main
		WHERE election_group_id = $1
		  AND ($2::smallint IS NULL OR party_id = $2)
		  AND ($3::smallint[] IS NULL OR state_id = ANY($3::smallint[]))
	`, req.ElectionGroupID, partyFilter, stateFilter).Scan(&existingIssues); err != nil {
		return nil, fmt.Errorf("failed to count existing issues: %w", err)
	}

	// 4. Load folder-ID media index
	mediaIdx, err := LoadFolderIndex(ctx, s.pool, normalizeMediaRoot(req.MediaRootPrefix))
	if err != nil {
		return nil, err
	}

	byState := make([]StateAssignmentCount, 0, len(byStateMap))
	for _, entry := range byStateMap {
		byState = append(byState, *entry)
	}
	sort.Slice(byState, func(i, j int) bool {
		return byState[i].StateName < byState[j].StateName
	})

	return &PreviewResponse{
		ElectionGroupID:       req.ElectionGroupID,
		AssignedPollingAgents: totalPUAgents,
		CappedPollingAgents:   totalCappedPUAgents,
		WardSupervisors:       wardTotal,
		LgaSupervisors:        lgaTotal,
		StateSupervisors:      stateSupTotal,
		ExistingUpdatesCount:  existingUpdates,
		ExistingIssuesCount:   existingIssues,
		TotalMediaAssets:      mediaIdx.TotalAssets(),
		ByState:               byState,
		MediaFolders:          mediaIdx.Summaries(),
	}, nil
}

func (s *Service) RunUpdatesWave(ctx context.Context, req RunUpdatesWaveRequest) (*RunUpdatesWaveResponse, error) {
	started := time.Now()
	if req.ElectionGroupID <= 0 {
		return nil, errors.New("election_group_id is required")
	}

	includeAgents := boolOrDefault(req.IncludeAgents, true)
	includeSupervisors := boolOrDefault(req.IncludeSupervisors, true)
	if !includeAgents && !includeSupervisors {
		return nil, errors.New("at least one of include_agents or include_supervisors must be true")
	}

	wave := strings.TrimSpace(req.Wave)
	if wave == "" {
		wave = WaveActive
	}

	issueRate := clampPercent(req.IssueRate)
	emergencyRate := clampPercent(req.EmergencyRate)
	mediaRate := clampPercent(req.MediaAttachRate)

	var partyFilter interface{}
	if req.PartyID != nil && *req.PartyID > 0 {
		partyFilter = *req.PartyID
	}
	stateFilter := req.StateIDs
	if len(stateFilter) == 0 {
		stateFilter = nil
	}

	// Compute agent vs supervisor targets when Limit is specified (e.g., Live Drip batching)
	agentLimit := 0
	supervisorLimit := 0
	if req.Limit > 0 {
		if includeAgents && includeSupervisors {
			supervisorLimit = req.Limit / 6 // ~15% supervisors when both enabled
			if supervisorLimit < 1 && req.Limit >= 5 {
				supervisorLimit = 1
			}
			agentLimit = req.Limit - supervisorLimit
		} else if includeAgents {
			agentLimit = req.Limit
		} else {
			supervisorLimit = req.Limit
		}
	}

	var agents []assignedAgentRow
	if includeAgents {
		var err error
		agents, err = s.fetchAssignedAgents(ctx, req.ElectionGroupID, partyFilter, stateFilter, req.MaxPerState, agentLimit)
		if err != nil {
			return nil, err
		}
	}

	var supervisors []assignedSupervisorRow
	if includeSupervisors {
		var err error
		supervisors, err = s.fetchAssignedSupervisors(ctx, req.ElectionGroupID, partyFilter, stateFilter, supervisorLimit)
		if err != nil {
			return nil, err
		}
	}

	if len(agents) == 0 && len(supervisors) == 0 {
		return &RunUpdatesWaveResponse{
			Wave:       wave,
			DurationMs: time.Since(started).Milliseconds(),
		}, nil
	}

	// Load media folder index once
	mediaIdx, err := LoadFolderIndex(ctx, s.pool, normalizeMediaRoot(req.MediaRootPrefix))
	if err != nil {
		return nil, err
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	baseTime := time.Now().UTC()
	if req.SimulatedTime != nil && !req.SimulatedTime.IsZero() {
		baseTime = req.SimulatedTime.UTC()
	}

	items := make([]preparedUpdate, 0, len(agents)+len(supervisors))

	for _, ag := range agents {
		zoneSlug := StateZoneSlug(ag.StateID)
		script := BuildAgentUpdateScript(rng, wave, issueRate, emergencyRate, ag.PUName, ag.PUCode, ag.WardName, ag.LgaName)

		var media *DemoMediaAsset
		if mediaRate > 0 && rng.Intn(100) < mediaRate {
			if picked, ok := mediaIdx.PickMedia(rng, script.StatusSlug, zoneSlug); ok {
				media = picked
			}
		}

		lat, lng := jitterCoordinates(rng, ag.PULat, ag.PULng, ag.StateLat, ag.StateLng)
		acc := 6.0 + rng.Float64()*16.0
		createdAt := baseTime.Add(-time.Duration(rng.Intn(120)) * time.Second)

		items = append(items, preparedUpdate{
			RoleType:              "polling_agent",
			AssignmentID:          pgtype.Int8{Int64: ag.AssignmentID, Valid: true},
			UserID:                ag.UserID,
			PollingUnitID:         pgtype.Int4{Int32: ag.PollingUnitID, Valid: true},
			ElectionGroupID:       req.ElectionGroupID,
			PartyID:               ag.PartyID,
			StateID:               ag.StateID,
			LgaID:                 pgtype.Int4{Int32: ag.LgaID, Valid: ag.LgaID > 0},
			WardID:                pgtype.Int4{Int32: ag.WardID, Valid: ag.WardID > 0},
			SenatorialDistrictID:  ag.SenatorialDistrictID,
			FederalConstituencyID: ag.FederalConstituencyID,
			StateConstituencyID:   ag.StateConstituencyID,
			Script:                script,
			Media:                 media,
			Latitude:              lat,
			Longitude:             lng,
			AccuracyMeters:        acc,
			CreatedAt:             createdAt,
		})
	}

	for _, sup := range supervisors {
		zoneSlug := StateZoneSlug(sup.StateID)
		script := BuildSupervisorUpdateScript(rng, wave, sup.RoleType, issueRate, emergencyRate, sup.AreaName, sup.StateName)

		var media *DemoMediaAsset
		if mediaRate > 0 && rng.Intn(100) < mediaRate {
			if picked, ok := mediaIdx.PickMedia(rng, script.StatusSlug, zoneSlug); ok {
				media = picked
			}
		}

		lat, lng := jitterCoordinates(rng, nil, nil, sup.StateLat, sup.StateLng)
		acc := 8.0 + rng.Float64()*18.0
		createdAt := baseTime.Add(-time.Duration(rng.Intn(120)) * time.Second)

		items = append(items, preparedUpdate{
			RoleType:              sup.RoleType,
			AssignmentID:          pgtype.Int8{Valid: false},
			UserID:                sup.UserID,
			PollingUnitID:         pgtype.Int4{Valid: false},
			ElectionGroupID:       req.ElectionGroupID,
			PartyID:               sup.PartyID,
			StateID:               sup.StateID,
			LgaID:                 sup.LgaID,
			WardID:                sup.WardID,
			SenatorialDistrictID:  sup.SenatorialDistrictID,
			FederalConstituencyID: sup.FederalConstituencyID,
			StateConstituencyID:   sup.StateConstituencyID,
			Script:                script,
			Media:                 media,
			Latitude:              lat,
			Longitude:             lng,
			AccuracyMeters:        acc,
			CreatedAt:             createdAt,
		})
	}

	// Shuffle order so agents & supervisors interleave naturally in the feed
	rng.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })

	const chunkSize = 500
	var updatesCreated, mediaAttached, issuesCreated, emergenciesCreated int

	for start := 0; start < len(items); start += chunkSize {
		end := start + chunkSize
		if end > len(items) {
			end = len(items)
		}
		uCnt, mCnt, iCnt, eCnt, err := s.insertUpdateChunk(ctx, items[start:end])
		if err != nil {
			return nil, err
		}
		updatesCreated += uCnt
		mediaAttached += mCnt
		issuesCreated += iCnt
		emergenciesCreated += eCnt
	}

	return &RunUpdatesWaveResponse{
		Wave:               wave,
		TargetAgents:       len(agents),
		TargetSupervisors:  len(supervisors),
		UpdatesCreated:     updatesCreated,
		MediaAttached:      mediaAttached,
		IssuesCreated:      issuesCreated,
		EmergenciesCreated: emergenciesCreated,
		DurationMs:         time.Since(started).Milliseconds(),
	}, nil
}

func (s *Service) insertUpdateChunk(ctx context.Context, chunk []preparedUpdate) (updatesCreated, mediaAttached, issuesCreated, emergenciesCreated int, err error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, 0, 0, 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// 1. Insert polling_unit_updates and collect generated IDs
	updateBatch := &pgx.Batch{}
	for _, it := range chunk {
		hasIssues := it.Script.IssueOptionID != nil
		hasMedia := it.Media != nil

		updateBatch.Queue(`
			INSERT INTO polling_unit_updates (
				role_type, assignment_id, user_id, polling_unit_id, election_group_id, party_id,
				state_id, lga_id, ward_id, senatorial_district_id, federal_constituency_id, state_assembly_constituency_id,
				status_category_id, status_option_id, has_issues, is_emergency, title, message, has_media,
				latitude, longitude, accuracy_meters, created_at
			) VALUES (
				$1, $2, $3, $4, $5, $6,
				$7, $8, $9, $10, $11, $12,
				$13, $14, $15, $16, $17, $18, $19,
				$20, $21, $22, $23
			) RETURNING id
		`,
			it.RoleType,
			it.AssignmentID,
			it.UserID,
			it.PollingUnitID,
			it.ElectionGroupID,
			it.PartyID,
			it.StateID,
			it.LgaID,
			it.WardID,
			it.SenatorialDistrictID,
			it.FederalConstituencyID,
			it.StateConstituencyID,
			it.Script.StatusCategoryID,
			it.Script.StatusOptionID,
			hasIssues,
			it.Script.IsEmergency,
			it.Script.Title,
			it.Script.Message,
			hasMedia,
			it.Latitude,
			it.Longitude,
			it.AccuracyMeters,
			it.CreatedAt,
		)
	}

	br := tx.SendBatch(ctx, updateBatch)
	updateIDs := make([]int64, len(chunk))
	for i := range chunk {
		var uID int64
		if scanErr := br.QueryRow().Scan(&uID); scanErr != nil {
			_ = br.Close()
			return 0, 0, 0, 0, fmt.Errorf("insert update row %d: %w", i, scanErr)
		}
		updateIDs[i] = uID
		updatesCreated++
		if chunk[i].Script.IsEmergency {
			emergenciesCreated++
		}
	}
	if closeErr := br.Close(); closeErr != nil {
		return 0, 0, 0, 0, fmt.Errorf("close update batch: %w", closeErr)
	}

	// 2. Insert media attachments, main issues, and assignment milestone tracking in parallel batch
	followBatch := &pgx.Batch{}
	type issueRef struct {
		updateID   int64
		categoryID int16
		optionID   int16
	}
	var issueRefs []issueRef

	for i, it := range chunk {
		uID := updateIDs[i]

		if it.Media != nil {
			followBatch.Queue(`
				INSERT INTO polling_unit_update_media (
					update_id, file_id, media_type, url, thumbnail_url, duration_seconds, file_size_bytes
				) VALUES ($1, NULL, $2, $3, NULL, $4, $5)
			`, uID, it.Media.MediaType, it.Media.URL, it.Media.DurationSeconds, it.Media.FileSizeBytes)
			mediaAttached++
		}

		if it.Script.IssueOptionID != nil && it.Script.IssueCategoryID != nil {
			issueRefs = append(issueRefs, issueRef{
				updateID:   uID,
				categoryID: *it.Script.IssueCategoryID,
				optionID:   *it.Script.IssueOptionID,
			})
		}

		// Update assignment milestone timestamps directly (no earnings/notifications fan-out)
		if it.RoleType == "polling_agent" && it.AssignmentID.Valid {
			var arrivedAt, startedAt, endedAt pgtype.Timestamptz
			switch it.Script.StatusCategoryID {
			case 1:
				arrivedAt = pgtype.Timestamptz{Time: it.CreatedAt, Valid: true}
			case 3:
				startedAt = pgtype.Timestamptz{Time: it.CreatedAt, Valid: true}
			case 6:
				endedAt = pgtype.Timestamptz{Time: it.CreatedAt, Valid: true}
			}
			followBatch.Queue(`
				UPDATE polling_unit_assignments
				SET
					last_update_at = GREATEST(COALESCE(last_update_at, $2), $2),
					arrived_at = COALESCE(arrived_at, $3),
					election_started_at = COALESCE(election_started_at, $4),
					election_ended_at = COALESCE(election_ended_at, $5)
				WHERE id = $1
			`, it.AssignmentID.Int64, it.CreatedAt, arrivedAt, startedAt, endedAt)
		} else if it.Script.StatusCategoryID == 9 && it.Script.StatusOptionID != nil {
			var arrivedAt, completedAt pgtype.Timestamptz
			if *it.Script.StatusOptionID == 37 {
				arrivedAt = pgtype.Timestamptz{Time: it.CreatedAt, Valid: true}
			} else if *it.Script.StatusOptionID == 41 {
				completedAt = pgtype.Timestamptz{Time: it.CreatedAt, Valid: true}
			}
			if arrivedAt.Valid || completedAt.Valid {
				var table string
				switch it.RoleType {
				case "ward_election_supervisor":
					table = "ward_election_supervisors"
				case "lga_election_supervisor":
					table = "lga_election_supervisors"
				case "state_election_supervisor":
					table = "state_election_supervisors"
				}
				if table != "" {
					followBatch.Queue(fmt.Sprintf(`
						UPDATE %s
						SET arrived_at = COALESCE(arrived_at, $3),
						    completed_at = COALESCE(completed_at, $4)
						WHERE user_id = $1 AND election_group_id = $2
					`, table), it.UserID, it.ElectionGroupID, arrivedAt, completedAt)
				}
			}
		}
	}

	if followBatch.Len() > 0 {
		fbr := tx.SendBatch(ctx, followBatch)
		for i := 0; i < followBatch.Len(); i++ {
			if _, execErr := fbr.Exec(); execErr != nil {
				_ = fbr.Close()
				return 0, 0, 0, 0, fmt.Errorf("follow batch exec %d: %w", i, execErr)
			}
		}
		if closeErr := fbr.Close(); closeErr != nil {
			return 0, 0, 0, 0, fmt.Errorf("close follow batch: %w", closeErr)
		}
	}

	// 3. Upsert polling_unit_with_issues_main and link polling_unit_with_issues_each
	if len(issueRefs) > 0 {
		mainIssueBatch := &pgx.Batch{}
		refIndex := 0
		for _, it := range chunk {
			if it.Script.IssueOptionID == nil || it.Script.IssueCategoryID == nil {
				continue
			}
			uID := issueRefs[refIndex].updateID
			refIndex++

			mainIssueBatch.Queue(`
				INSERT INTO polling_unit_with_issues_main (
					update_id, role_type, election_group_id, party_id, user_id,
					state_id, lga_id, ward_id, senatorial_district_id, federal_constituency_id, state_assembly_constituency_id, polling_unit_id,
					issue_category_id, issue_option_id, is_active, time_issue_started
				) VALUES (
					$1, $2, $3, $4, $5,
					$6, $7, $8, $9, $10, $11, $12,
					$13, $14, true, $15
				)
				ON CONFLICT (user_id, election_group_id, issue_option_id) WHERE is_active = true
				DO UPDATE SET update_id = polling_unit_with_issues_main.update_id
				RETURNING id
			`,
				uID, it.RoleType, it.ElectionGroupID, it.PartyID, it.UserID,
				it.StateID, it.LgaID, it.WardID, it.SenatorialDistrictID, it.FederalConstituencyID, it.StateConstituencyID, it.PollingUnitID,
				*it.Script.IssueCategoryID, *it.Script.IssueOptionID, it.CreatedAt,
			)
		}

		mbr := tx.SendBatch(ctx, mainIssueBatch)
		mainIDs := make([]int64, len(issueRefs))
		for i := range issueRefs {
			var mID int64
			if scanErr := mbr.QueryRow().Scan(&mID); scanErr != nil {
				_ = mbr.Close()
				return 0, 0, 0, 0, fmt.Errorf("upsert main issue %d: %w", i, scanErr)
			}
			mainIDs[i] = mID
			issuesCreated++
		}
		if closeErr := mbr.Close(); closeErr != nil {
			return 0, 0, 0, 0, fmt.Errorf("close main issue batch: %w", closeErr)
		}

		eachBatch := &pgx.Batch{}
		for i, ref := range issueRefs {
			eachBatch.Queue(`
				INSERT INTO polling_unit_with_issues_each (update_id, main_issue_id, issue_category_id, issue_option_id)
				VALUES ($1, $2, $3, $4)
				ON CONFLICT (update_id, issue_option_id) DO NOTHING
			`, ref.updateID, mainIDs[i], ref.categoryID, ref.optionID)
		}
		ebr := tx.SendBatch(ctx, eachBatch)
		for i := 0; i < eachBatch.Len(); i++ {
			if _, execErr := ebr.Exec(); execErr != nil {
				_ = ebr.Close()
				return 0, 0, 0, 0, fmt.Errorf("insert issue_each %d: %w", i, execErr)
			}
		}
		if closeErr := ebr.Close(); closeErr != nil {
			return 0, 0, 0, 0, fmt.Errorf("close issue_each batch: %w", closeErr)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, 0, 0, 0, fmt.Errorf("commit update chunk: %w", err)
	}

	return updatesCreated, mediaAttached, issuesCreated, emergenciesCreated, nil
}

func (s *Service) fetchAssignedAgents(ctx context.Context, electionGroupID int32, partyFilter interface{}, stateFilter []int16, maxPerState, limit int) ([]assignedAgentRow, error) {
	var query string
	var args []interface{}

	if maxPerState > 0 {
		query = `
			WITH ranked AS (
				SELECT
					pua.id AS assignment_id,
					pua.user_id,
					pua.party_id,
					pua.state_id,
					st.name AS state_name,
					st.latitude AS state_lat,
					st.longitude AS state_lng,
					pua.lga_id,
					pu.lga_name,
					pua.ward_id,
					pu.ward_name,
					pua.polling_unit_id,
					pu.name AS pu_name,
					COALESCE(pu.pu_code, pu.code, '') AS pu_code,
					pu.latitude AS pu_lat,
					pu.longitude AS pu_lng,
					pu.senatorial_district_id,
					pu.federal_constituency_id,
					pu.state_constituency_id,
					ROW_NUMBER() OVER (PARTITION BY pua.state_id ORDER BY random()) AS rn
				FROM polling_unit_assignments pua
				JOIN polling_units pu ON pu.id = pua.polling_unit_id
				JOIN c_states st ON st.id = pua.state_id
				WHERE pua.election_group_id = $1
				  AND ($2::smallint IS NULL OR pua.party_id = $2)
				  AND ($3::smallint[] IS NULL OR pua.state_id = ANY($3::smallint[]))
			)
			SELECT
				assignment_id, user_id, party_id, state_id, state_name, state_lat, state_lng,
				lga_id, lga_name, ward_id, ward_name, polling_unit_id, pu_name, pu_code,
				pu_lat, pu_lng, senatorial_district_id, federal_constituency_id, state_constituency_id
			FROM ranked
			WHERE rn <= $4
			ORDER BY random()
		`
		args = []interface{}{electionGroupID, partyFilter, stateFilter, maxPerState}
		if limit > 0 {
			query += ` LIMIT $5`
			args = append(args, limit)
		}
	} else {
		query = `
			SELECT
				pua.id AS assignment_id,
				pua.user_id,
				pua.party_id,
				pua.state_id,
				st.name AS state_name,
				st.latitude AS state_lat,
				st.longitude AS state_lng,
				pua.lga_id,
				pu.lga_name,
				pua.ward_id,
				pu.ward_name,
				pua.polling_unit_id,
				pu.name AS pu_name,
				COALESCE(pu.pu_code, pu.code, '') AS pu_code,
				pu.latitude AS pu_lat,
				pu.longitude AS pu_lng,
				pu.senatorial_district_id,
				pu.federal_constituency_id,
				pu.state_constituency_id
			FROM polling_unit_assignments pua
			JOIN polling_units pu ON pu.id = pua.polling_unit_id
			JOIN c_states st ON st.id = pua.state_id
			WHERE pua.election_group_id = $1
			  AND ($2::smallint IS NULL OR pua.party_id = $2)
			  AND ($3::smallint[] IS NULL OR pua.state_id = ANY($3::smallint[]))
			ORDER BY random()
		`
		args = []interface{}{electionGroupID, partyFilter, stateFilter}
		if limit > 0 {
			query += ` LIMIT $4`
			args = append(args, limit)
		}
	}

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch assigned polling agents: %w", err)
	}
	defer rows.Close()

	var result []assignedAgentRow
	for rows.Next() {
		var r assignedAgentRow
		if err := rows.Scan(
			&r.AssignmentID, &r.UserID, &r.PartyID, &r.StateID, &r.StateName, &r.StateLat, &r.StateLng,
			&r.LgaID, &r.LgaName, &r.WardID, &r.WardName, &r.PollingUnitID, &r.PUName, &r.PUCode,
			&r.PULat, &r.PULng, &r.SenatorialDistrictID, &r.FederalConstituencyID, &r.StateConstituencyID,
		); err != nil {
			return nil, fmt.Errorf("failed to scan assigned polling agent: %w", err)
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

func (s *Service) fetchAssignedSupervisors(ctx context.Context, electionGroupID int32, partyFilter interface{}, stateFilter []int16, limit int) ([]assignedSupervisorRow, error) {
	query := `
		SELECT
			'ward_election_supervisor'::text AS role_type,
			wes.user_id, wes.party_id, wes.state_id, st.name AS state_name, st.latitude AS state_lat, st.longitude AS state_lng,
			wes.lga_id, wes.ward_id,
			w.senatorial_district_id, w.federal_constituency_id, w.state_constituency_id,
			w.name AS area_name
		FROM ward_election_supervisors wes
		JOIN wards w ON w.id = wes.ward_id
		JOIN c_states st ON st.id = wes.state_id
		WHERE wes.election_group_id = $1
		  AND ($2::smallint IS NULL OR wes.party_id = $2)
		  AND ($3::smallint[] IS NULL OR wes.state_id = ANY($3::smallint[]))

		UNION ALL

		SELECT
			'lga_election_supervisor'::text AS role_type,
			les.user_id, les.party_id, les.state_id, st.name AS state_name, st.latitude AS state_lat, st.longitude AS state_lng,
			les.lga_id, NULL::int AS ward_id,
			NULL::int AS senatorial_district_id, NULL::int AS federal_constituency_id, NULL::int AS state_constituency_id,
			l.name AS area_name
		FROM lga_election_supervisors les
		JOIN lgas l ON l.id = les.lga_id
		JOIN c_states st ON st.id = les.state_id
		WHERE les.election_group_id = $1
		  AND ($2::smallint IS NULL OR les.party_id = $2)
		  AND ($3::smallint[] IS NULL OR les.state_id = ANY($3::smallint[]))

		UNION ALL

		SELECT
			'state_election_supervisor'::text AS role_type,
			ses.user_id, ses.party_id, ses.state_id, st.name AS state_name, st.latitude AS state_lat, st.longitude AS state_lng,
			NULL::int AS lga_id, NULL::int AS ward_id,
			NULL::int AS senatorial_district_id, NULL::int AS federal_constituency_id, NULL::int AS state_constituency_id,
			st.name AS area_name
		FROM state_election_supervisors ses
		JOIN c_states st ON st.id = ses.state_id
		WHERE ses.election_group_id = $1
		  AND ($2::smallint IS NULL OR ses.party_id = $2)
		  AND ($3::smallint[] IS NULL OR ses.state_id = ANY($3::smallint[]))

		ORDER BY random()
	`
	args := []interface{}{electionGroupID, partyFilter, stateFilter}
	if limit > 0 {
		query += ` LIMIT $4`
		args = append(args, limit)
	}

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch assigned supervisors: %w", err)
	}
	defer rows.Close()

	var result []assignedSupervisorRow
	for rows.Next() {
		var r assignedSupervisorRow
		if err := rows.Scan(
			&r.RoleType, &r.UserID, &r.PartyID, &r.StateID, &r.StateName, &r.StateLat, &r.StateLng,
			&r.LgaID, &r.WardID, &r.SenatorialDistrictID, &r.FederalConstituencyID, &r.StateConstituencyID, &r.AreaName,
		); err != nil {
			return nil, fmt.Errorf("failed to scan assigned supervisor: %w", err)
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

func jitterCoordinates(rng *rand.Rand, puLat, puLng, stateLat, stateLng *float64) (float64, float64) {
	if puLat != nil && puLng != nil && *puLat != 0 && *puLng != 0 {
		// +/- ~40m around actual PU coordinates
		return *puLat + (rng.Float64()*2-1)*0.0004, *puLng + (rng.Float64()*2-1)*0.0004
	}
	if stateLat != nil && stateLng != nil && *stateLat != 0 && *stateLng != 0 {
		// Spread around state centroid when PU has null lat/lng
		return *stateLat + (rng.Float64()*2-1)*0.025, *stateLng + (rng.Float64()*2-1)*0.025
	}
	// Fallback Nigeria center (Abuja)
	return 9.0765 + (rng.Float64()*2-1)*0.02, 7.3986 + (rng.Float64()*2-1)*0.02
}

// ResetUpdates removes simulated/recorded updates and issues for the specified scope.
// CRITICAL: Deletes polling_unit_with_issues_main BEFORE polling_unit_updates because
// polling_unit_with_issues_main.update_id references polling_unit_updates(id) ON DELETE RESTRICT.
func (s *Service) ResetUpdates(ctx context.Context, req ResetUpdatesRequest) (*ResetUpdatesResponse, error) {
	started := time.Now()
	if req.ElectionGroupID <= 0 {
		return nil, errors.New("election_group_id is required")
	}

	var partyFilter interface{}
	if req.PartyID != nil && *req.PartyID > 0 {
		partyFilter = *req.PartyID
	}
	stateFilter := req.StateIDs
	if len(stateFilter) == 0 {
		stateFilter = nil
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin reset tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// 1. Delete from polling_unit_with_issues_main first (ON DELETE RESTRICT on update_id)
	delIssuesTag, err := tx.Exec(ctx, `
		DELETE FROM polling_unit_with_issues_main
		WHERE election_group_id = $1
		  AND ($2::smallint IS NULL OR party_id = $2)
		  AND ($3::smallint[] IS NULL OR state_id = ANY($3::smallint[]))
	`, req.ElectionGroupID, partyFilter, stateFilter)
	if err != nil {
		return nil, fmt.Errorf("failed to delete issues_main: %w", err)
	}

	// 2. Delete polling_unit_updates (cascades polling_unit_update_media & polling_unit_with_issues_each)
	delUpdatesTag, err := tx.Exec(ctx, `
		DELETE FROM polling_unit_updates
		WHERE election_group_id = $1
		  AND ($2::smallint IS NULL OR party_id = $2)
		  AND ($3::smallint[] IS NULL OR state_id = ANY($3::smallint[]))
	`, req.ElectionGroupID, partyFilter, stateFilter)
	if err != nil {
		return nil, fmt.Errorf("failed to delete polling_unit_updates: %w", err)
	}

	// 3. Reset tracking timestamps on matching polling_unit_assignments & supervisor tables
	if _, err := tx.Exec(ctx, `
		UPDATE polling_unit_assignments
		SET arrived_at = NULL,
		    election_started_at = NULL,
		    election_ended_at = NULL,
		    last_update_at = NULL
		WHERE election_group_id = $1
		  AND ($2::smallint IS NULL OR party_id = $2)
		  AND ($3::smallint[] IS NULL OR state_id = ANY($3::smallint[]))
	`, req.ElectionGroupID, partyFilter, stateFilter); err != nil {
		return nil, fmt.Errorf("failed to reset polling_unit_assignments timestamps: %w", err)
	}

	for _, tbl := range []string{"ward_election_supervisors", "lga_election_supervisors", "state_election_supervisors"} {
		q := fmt.Sprintf(`
			UPDATE %s
			SET arrived_at = NULL,
			    completed_at = NULL
			WHERE election_group_id = $1
			  AND ($2::smallint IS NULL OR party_id = $2)
			  AND ($3::smallint[] IS NULL OR state_id = ANY($3::smallint[]))
		`, tbl)
		if _, err := tx.Exec(ctx, q, req.ElectionGroupID, partyFilter, stateFilter); err != nil {
			return nil, fmt.Errorf("failed to reset %s timestamps: %w", tbl, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit reset tx: %w", err)
	}

	return &ResetUpdatesResponse{
		DeletedIssues:  delIssuesTag.RowsAffected(),
		DeletedUpdates: delUpdatesTag.RowsAffected(),
		DurationMs:     time.Since(started).Milliseconds(),
	}, nil
}
