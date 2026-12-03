package simulation

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"
	"unicode/utf8"

	"free9ja/api/internal/db/queries"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Service struct {
	pool    *pgxpool.Pool
	queries queries.Querier
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{
		pool:    pool,
		queries: queries.New(pool),
	}
}

// ResetUpdates removes simulated/recorded updates and issues for the specified scope.
// CRITICAL: Deletes polling_unit_with_issues_main BEFORE polling_unit_updates because
// polling_unit_with_issues_main.update_id references polling_unit_updates(id) ON DELETE RESTRICT.
func (s *Service) ResetUpdates(ctx context.Context, req ResetUpdatesRequest) (*ResetUpdatesResponse, error) {
	started := time.Now()
	if req.ElectionGroupID <= 0 {
		return nil, errors.New("election_group_id is required")
	}
	if req.PartyID <= 0 {
		return nil, errors.New("party_id is required")
	}

	// PartyID is required above, so partyFilter always scopes queries to a single party
	partyFilter := req.PartyID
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
		  AND party_id = $2
		  AND ($3::smallint[] IS NULL OR state_id = ANY($3::smallint[]))
	`, req.ElectionGroupID, partyFilter, stateFilter)
	if err != nil {
		return nil, fmt.Errorf("failed to delete issues_main: %w", err)
	}

	// 2. Delete polling_unit_updates (cascades polling_unit_update_media & polling_unit_with_issues_each)
	delUpdatesTag, err := tx.Exec(ctx, `
		DELETE FROM polling_unit_updates
		WHERE election_group_id = $1
		  AND party_id = $2
		  AND ($3::smallint[] IS NULL OR state_id = ANY($3::smallint[]))
	`, req.ElectionGroupID, partyFilter, stateFilter)
	if err != nil {
		return nil, fmt.Errorf("failed to delete polling_unit_updates: %w", err)
	}

	// 3. Clear script playback tracking rows for the reset scope
	delRunsTag, err := tx.Exec(ctx, `
		DELETE FROM simulation_script_runs
		WHERE election_group_id = $1
		  AND party_id = $2
		  AND ($3::smallint[] IS NULL OR state_id = ANY($3::smallint[]))
	`, req.ElectionGroupID, partyFilter, stateFilter)
	if err != nil {
		return nil, fmt.Errorf("failed to delete simulation_script_runs: %w", err)
	}

	// 4. Reset tracking timestamps on matching polling_unit_assignments & supervisor tables
	if _, err := tx.Exec(ctx, `
		UPDATE polling_unit_assignments
		SET arrived_at = NULL,
		    election_started_at = NULL,
		    election_ended_at = NULL,
		    completed_at = NULL,
		    last_update_at = NULL
		WHERE election_group_id = $1
		  AND party_id = $2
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
			  AND party_id = $2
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
		DeletedRuns:    delRunsTag.RowsAffected(),
		DurationMs:     time.Since(started).Milliseconds(),
	}, nil
}

// GetStats returns assigned participant counts, existing simulated updates, and resolved media counts.
func (s *Service) GetStats(ctx context.Context, req SimulationStatsRequest) (*SimulationStatsResponse, error) {
	if req.ElectionGroupID <= 0 || req.PartyID <= 0 {
		return nil, errors.New("election_group_id and party_id are required")
	}

	stateFilter := req.StateIDs
	if len(stateFilter) == 0 {
		stateFilter = nil
	}

	store, err := LoadScriptStore()
	if err != nil {
		return nil, fmt.Errorf("load simulation script store: %w", err)
	}

	mediaRoot := strings.TrimSpace(req.MediaRootPrefix)
	if mediaRoot == "" {
		mediaRoot = "election-demo"
	}
	mediaIdx, err := LoadFolderIndex(ctx, s.pool, mediaRoot)
	if err != nil {
		return nil, err
	}

	stats, err := s.queries.GetSimulationScopeStats(ctx, queries.GetSimulationScopeStatsParams{
		ElectionGroupID: req.ElectionGroupID,
		PartyID:         req.PartyID,
		StateIds:        stateFilter,
	})
	if err != nil {
		return nil, fmt.Errorf("query simulation scope stats: %w", err)
	}

	return &SimulationStatsResponse{
		AssignedAgents:      stats.AssignedAgents,
		AssignedSupervisors: int64(stats.AssignedSupervisors),
		SimulatedUnits:      stats.SimulatedUnits,
		ExistingUpdates:     stats.ExistingUpdates,
		ScriptCounts:        store.CountByKind(),
		TotalMediaAssets:    mediaIdx.TotalAssets(),
		MediaFolders:        mediaIdx.Summaries(),
	}, nil
}

// RunFullDayDemo replays full-day 07:30-17:30 scripted updates for assigned agents and supervisors.
func (s *Service) RunFullDayDemo(ctx context.Context, req RunFullDayDemoRequest) (*RunFullDayDemoResponse, error) {
	started := time.Now()
	if req.ElectionGroupID <= 0 || req.PartyID <= 0 {
		return nil, errors.New("election_group_id and party_id are required")
	}
	if !req.IncludeAgents && !req.IncludeSupervisors {
		return nil, errors.New("at least one of include_agents or include_supervisors must be enabled")
	}

	stateFilter := req.StateIDs
	if len(stateFilter) == 0 {
		stateFilter = nil
	}

	var resetDeletedUpdates int64
	if req.ResetBeforeRun {
		resetRes, err := s.ResetUpdates(ctx, ResetUpdatesRequest{
			ElectionGroupID: req.ElectionGroupID,
			PartyID:         req.PartyID,
			StateIDs:        stateFilter,
		})
		if err != nil {
			return nil, fmt.Errorf("reset scope before simulation: %w", err)
		}
		resetDeletedUpdates = resetRes.DeletedUpdates
	}

	store, err := LoadScriptStore()
	if err != nil {
		return nil, fmt.Errorf("load script store: %w", err)
	}

	mediaRoot := strings.TrimSpace(req.MediaRootPrefix)
	if mediaRoot == "" {
		mediaRoot = "election-demo"
	}
	mediaIdx, err := LoadFolderIndex(ctx, s.pool, mediaRoot)
	if err != nil {
		return nil, err
	}

	baseClock, err := s.resolveBaseClock(ctx, req.ElectionGroupID, req.ClockMode)
	if err != nil {
		return nil, err
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	disruptionPct := clampPercent(req.DisruptionRatePct)
	rescuedPct := clampPercent(req.RescuedSharePct)
	supIncidentPct := clampPercent(req.SupervisorIncidentPct)

	resp := &RunFullDayDemoResponse{
		ResetDeletedUpdates: resetDeletedUpdates,
	}

	var (
		allUpdates      []preparedUpdate
		allRuns         []scriptRunRecord
		agentMilestones []agentMilestoneRecord
		supMilestones   []supervisorMilestoneRecord
	)

	if req.IncludeAgents {
		agents, err := s.queries.ListSimulationAgentsByScope(ctx, queries.ListSimulationAgentsByScopeParams{
			MaxPerState:     req.MaxPerState,
			ElectionGroupID: req.ElectionGroupID,
			PartyID:         req.PartyID,
			StateIds:        stateFilter,
		})
		if err != nil {
			return nil, fmt.Errorf("list simulation agents: %w", err)
		}

		updates, runs, milestones := buildAgentPlans(
			rng, agents, store, mediaIdx, baseClock, disruptionPct, rescuedPct, resp,
		)
		allUpdates = append(allUpdates, updates...)
		allRuns = append(allRuns, runs...)
		agentMilestones = append(agentMilestones, milestones...)
	}

	if req.IncludeSupervisors {
		sups, err := s.queries.ListSimulationSupervisorsByScope(ctx, queries.ListSimulationSupervisorsByScopeParams{
			ElectionGroupID: req.ElectionGroupID,
			PartyID:         req.PartyID,
			StateIds:        stateFilter,
		})
		if err != nil {
			return nil, fmt.Errorf("list simulation supervisors: %w", err)
		}

		updates, runs, milestones := buildSupervisorPlans(
			rng, sups, store, mediaIdx, baseClock, supIncidentPct, resp,
		)
		allUpdates = append(allUpdates, updates...)
		allRuns = append(allRuns, runs...)
		supMilestones = append(supMilestones, milestones...)
	}

	if len(allUpdates) > 0 {
		persisted, err := persistPlayback(ctx, s.pool, allUpdates, allRuns, agentMilestones, supMilestones)
		if err != nil {
			return nil, err
		}
		resp.UpdatesCreated = persisted.UpdatesCreated
		resp.MediaAttached = persisted.MediaAttached
		resp.IssuesOpened = persisted.IssuesOpened
		resp.IssuesResolved = persisted.IssuesResolved
	}

	resp.DurationMs = time.Since(started).Milliseconds()
	return resp, nil
}

func (s *Service) resolveBaseClock(ctx context.Context, electionGroupID int32, clockMode string) (time.Time, error) {
	watLoc := time.FixedZone("WAT", 3600)
	anchor := time.Now().In(watLoc)

	if clockMode == "election_date" {
		eg, err := s.queries.GetElectionGroupDate(ctx, electionGroupID)
		if err != nil {
			return time.Time{}, fmt.Errorf("fetch election group date: %w", err)
		}
		if eg.ElectionDate.Valid {
			anchor = eg.ElectionDate.Time
		}
	}

	return time.Date(anchor.Year(), anchor.Month(), anchor.Day(), 7, 30, 0, 0, watLoc), nil
}

func buildAgentPlans(
	rng *rand.Rand,
	agents []queries.ListSimulationAgentsByScopeRow,
	store *ScriptStore,
	mediaIdx *FolderMediaIndex,
	baseClock time.Time,
	disruptionPct int,
	rescuedPct int,
	resp *RunFullDayDemoResponse,
) ([]preparedUpdate, []scriptRunRecord, []agentMilestoneRecord) {
	updates := make([]preparedUpdate, 0, len(agents)*8)
	runs := make([]scriptRunRecord, 0, len(agents))
	milestones := make([]agentMilestoneRecord, 0, len(agents))

	for i := range agents {
		a := &agents[i]
		kind := ScriptKindAgentGood
		if rng.Intn(100) < disruptionPct {
			if rng.Intn(100) < rescuedPct {
				kind = ScriptKindAgentDisruptedRescued
			} else {
				kind = ScriptKindAgentDisruptedAbandoned
			}
		}

		script, ok := store.PickKind(rng, kind)
		if !ok || len(script.Steps) == 0 {
			continue
		}

		resp.AgentsSimulated++
		switch kind {
		case ScriptKindAgentGood:
			resp.AgentGoodCount++
		case ScriptKindAgentDisruptedRescued:
			resp.AgentRescuedCount++
		case ScriptKindAgentDisruptedAbandoned:
			resp.AgentAbandonedCount++
		}

		assignID := a.AssignmentID
		puID := a.PollingUnitID
		lgaID := a.LgaID
		wardID := a.WardID
		senDistID := int4ToPtr(a.SenatorialDistrictID)
		fedConstID := int4ToPtr(a.FederalConstituencyID)
		stateConstID := int4ToPtr(a.StateConstituencyID)
		zoneSlug := StateZoneSlug(a.StateID)

		runs = append(runs, scriptRunRecord{
			ElectionGroupID: a.ElectionGroupID,
			PartyID:         a.PartyID,
			RoleType:        "polling_agent",
			AssignmentID:    &assignID,
			UserID:          a.UserID,
			StateID:         a.StateID,
			PollingUnitID:   &puID,
			ScriptID:        int32(script.ID),
			ScriptKind:      script.Kind,
			CurrentStep:     int32(len(script.Steps)),
			TotalSteps:      int32(len(script.Steps)),
		})

		ms := agentMilestoneRecord{AssignmentID: a.AssignmentID}
		hasOpenIssue := false
		var prevTS time.Time

		for _, st := range script.Steps {
			ts := stepTimestamp(rng, baseClock, st.OffsetMin, prevTS)
			prevTS = ts

			var mediaAsset *DemoMediaAsset
			if st.HasMedia {
				if picked, ok := mediaIdx.PickMedia(rng, st.StatusSlug, zoneSlug); ok {
					mediaAsset = picked
				}
			}

			var optID *int16
			if st.StatusOptionID != nil {
				v := *st.StatusOptionID
				optID = &v
			}
			var issueCatID, issueOptID *int16
			if st.IssueCategoryID != nil && st.IssueOptionID != nil {
				c := *st.IssueCategoryID
				o := *st.IssueOptionID
				issueCatID = &c
				issueOptID = &o
				hasOpenIssue = true
			}

			resolveNow := false
			resolutionNote := ""
			if hasOpenIssue && (st.StatusCategoryID == 4 && kind == ScriptKindAgentDisruptedRescued || st.StatusCategoryID == 6) {
				resolveNow = true
				hasOpenIssue = false
				if kind == ScriptKindAgentDisruptedRescued {
					resolutionNote = "Unit stabilized after Ward Supervisor and task force intervention"
				} else {
					resolutionNote = "Issue resolved before conclusion of polling"
				}
			}

			title := truncateUTF8(RenderScriptText(st.Title, a.PuCode, a.PuName, a.WardName, a.LgaName, a.StateName, "", "", ""), 255)
			msg := RenderScriptText(st.Message, a.PuCode, a.PuName, a.WardName, a.LgaName, a.StateName, "", "", "")

			lat := jitterCoord(rng, a.Latitude)
			lng := jitterCoord(rng, a.Longitude)
			var acc *float64
			if lat != nil && lng != nil {
				v := 8.0 + rng.Float64()*14.0
				acc = &v
			}

			tsCopy := ts
			switch st.StatusCategoryID {
			case 1:
				if ms.ArrivedAt == nil {
					ms.ArrivedAt = &tsCopy
				}
			case 3:
				if ms.ElectionStartedAt == nil {
					ms.ElectionStartedAt = &tsCopy
				}
			case 6:
				if ms.ElectionEndedAt == nil {
					ms.ElectionEndedAt = &tsCopy
				}
			case 8:
				if ms.CompletedAt == nil {
					ms.CompletedAt = &tsCopy
				}
			}
			ms.LastUpdateAt = &tsCopy

			updates = append(updates, preparedUpdate{
				AssignmentID:                &assignID,
				ElectionGroupID:             a.ElectionGroupID,
				PartyID:                     a.PartyID,
				RoleType:                    "polling_agent",
				UserID:                      a.UserID,
				StateID:                     a.StateID,
				LgaID:                       &lgaID,
				WardID:                      &wardID,
				SenatorialDistrictID:        senDistID,
				FederalConstituencyID:       fedConstID,
				StateAssemblyConstituencyID: stateConstID,
				PollingUnitID:               &puID,
				StatusCategoryID:            st.StatusCategoryID,
				StatusOptionID:              optID,
				HasIssues:                   issueOptID != nil,
				IsEmergency:                 st.IsEmergency,
				IssueCategoryID:             issueCatID,
				IssueOptionID:               issueOptID,
				ResolvePriorIssues:          resolveNow,
				ResolutionNote:              resolutionNote,
				Title:                       title,
				Message:                     msg,
				Media:                       mediaAsset,
				Latitude:                    lat,
				Longitude:                   lng,
				AccuracyMeters:              acc,
				CreatedAt:                   ts,
			})
		}

		milestones = append(milestones, ms)
	}

	return updates, runs, milestones
}

func buildSupervisorPlans(
	rng *rand.Rand,
	sups []queries.ListSimulationSupervisorsByScopeRow,
	store *ScriptStore,
	mediaIdx *FolderMediaIndex,
	baseClock time.Time,
	supIncidentPct int,
	resp *RunFullDayDemoResponse,
) ([]preparedUpdate, []scriptRunRecord, []supervisorMilestoneRecord) {
	updates := make([]preparedUpdate, 0, len(sups)*5)
	runs := make([]scriptRunRecord, 0, len(sups))
	milestones := make([]supervisorMilestoneRecord, 0, len(sups))

	for i := range sups {
		sup := &sups[i]
		kind := ScriptKindSupervisorGood
		if rng.Intn(100) < supIncidentPct {
			kind = ScriptKindSupervisorIncident
		}

		script, ok := store.PickKind(rng, kind)
		if !ok || len(script.Steps) == 0 {
			continue
		}

		resp.SupervisorsSimulated++
		if kind == ScriptKindSupervisorGood {
			resp.SupervisorGoodCount++
		} else {
			resp.SupervisorIncidentCount++
		}

		lgaID := int32PosPtr(sup.LgaID)
		wardID := int32PosPtr(sup.WardID)
		senDistID := int4ToPtr(sup.SenatorialDistrictID)
		fedConstID := int4ToPtr(sup.FederalConstituencyID)
		stateConstID := int4ToPtr(sup.StateConstituencyID)
		zoneSlug := StateZoneSlug(sup.StateID)

		runs = append(runs, scriptRunRecord{
			ElectionGroupID: sup.ElectionGroupID,
			PartyID:         sup.PartyID,
			RoleType:        sup.RoleType,
			AssignmentID:    nil,
			UserID:          sup.UserID,
			StateID:         sup.StateID,
			PollingUnitID:   nil,
			ScriptID:        int32(script.ID),
			ScriptKind:      script.Kind,
			CurrentStep:     int32(len(script.Steps)),
			TotalSteps:      int32(len(script.Steps)),
		})

		ms := supervisorMilestoneRecord{
			RoleType:        sup.RoleType,
			ElectionGroupID: sup.ElectionGroupID,
			UserID:          sup.UserID,
		}
		hasOpenIssue := false
		var prevTS time.Time

		for _, st := range script.Steps {
			ts := stepTimestamp(rng, baseClock, st.OffsetMin, prevTS)
			prevTS = ts

			var mediaAsset *DemoMediaAsset
			if st.HasMedia {
				if picked, ok := mediaIdx.PickMedia(rng, st.StatusSlug, zoneSlug); ok {
					mediaAsset = picked
				}
			}

			var optID *int16
			if st.StatusOptionID != nil {
				v := *st.StatusOptionID
				optID = &v
			}
			var issueCatID, issueOptID *int16
			if st.IssueCategoryID != nil && st.IssueOptionID != nil {
				c := *st.IssueCategoryID
				o := *st.IssueOptionID
				issueCatID = &c
				issueOptID = &o
				hasOpenIssue = true
			}

			resolveNow := false
			resolutionNote := ""
			if hasOpenIssue && st.StatusCategoryID == 9 && st.StatusOptionID != nil && *st.StatusOptionID == 41 {
				resolveNow = true
				hasOpenIssue = false
				resolutionNote = "Collation stabilized and completed by supervisor"
			}

			if st.StatusCategoryID == 9 && st.StatusOptionID != nil {
				tsCopy := ts
				switch *st.StatusOptionID {
				case 37:
					if ms.ArrivedAt == nil {
						ms.ArrivedAt = &tsCopy
					}
				case 41:
					if ms.CompletedAt == nil {
						ms.CompletedAt = &tsCopy
					}
				}
			}

			title := truncateUTF8(RenderScriptText(st.Title, "", "", sup.WardName, sup.LgaName, sup.StateName, sup.AreaName, sup.Tier, sup.FormName), 255)
			msg := RenderScriptText(st.Message, "", "", sup.WardName, sup.LgaName, sup.StateName, sup.AreaName, sup.Tier, sup.FormName)

			updates = append(updates, preparedUpdate{
				AssignmentID:                nil,
				ElectionGroupID:             sup.ElectionGroupID,
				PartyID:                     sup.PartyID,
				RoleType:                    sup.RoleType,
				UserID:                      sup.UserID,
				StateID:                     sup.StateID,
				LgaID:                       lgaID,
				WardID:                      wardID,
				SenatorialDistrictID:        senDistID,
				FederalConstituencyID:       fedConstID,
				StateAssemblyConstituencyID: stateConstID,
				PollingUnitID:               nil,
				StatusCategoryID:            st.StatusCategoryID,
				StatusOptionID:              optID,
				HasIssues:                   issueOptID != nil,
				IsEmergency:                 st.IsEmergency,
				IssueCategoryID:             issueCatID,
				IssueOptionID:               issueOptID,
				ResolvePriorIssues:          resolveNow,
				ResolutionNote:              resolutionNote,
				Title:                       title,
				Message:                     msg,
				Media:                       mediaAsset,
				CreatedAt:                   ts,
			})
		}

		milestones = append(milestones, ms)
	}

	return updates, runs, milestones
}

func stepTimestamp(rng *rand.Rand, baseClock time.Time, offsetMin int, prev time.Time) time.Time {
	jitter := time.Duration(rng.Intn(45)) * time.Second
	ts := baseClock.Add(time.Duration(offsetMin)*time.Minute + jitter).Truncate(time.Second)
	if !prev.IsZero() && !ts.After(prev) {
		ts = prev.Add(time.Second)
	}
	return ts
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

func int4ToPtr(v pgtype.Int4) *int32 {
	if !v.Valid || v.Int32 <= 0 {
		return nil
	}
	val := v.Int32
	return &val
}

func int32PosPtr(v int32) *int32 {
	if v <= 0 {
		return nil
	}
	val := v
	return &val
}

func jitterCoord(rng *rand.Rand, v pgtype.Float8) *float64 {
	if !v.Valid {
		return nil
	}
	val := v.Float64 + (rng.Float64()-0.5)*0.0006
	return &val
}

func truncateUTF8(s string, maxRunes int) string {
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxRunes])
}
