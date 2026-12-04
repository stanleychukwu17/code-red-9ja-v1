package simulation

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const persistBatchSize = 2000

type preparedUpdate struct {
	AssignmentID                *int64
	ElectionGroupID             int32
	PartyID                     int16
	RoleType                    string
	UserID                      int64
	StateID                     int16
	LgaID                       *int32
	WardID                      *int32
	SenatorialDistrictID        *int32
	FederalConstituencyID       *int32
	StateAssemblyConstituencyID *int32
	PollingUnitID               *int32
	StatusCategoryID            int16
	StatusOptionID              *int16
	HasIssues                   bool
	IsEmergency                 bool
	IssueCategoryID             *int16
	IssueOptionID               *int16
	ResolvePriorIssues          bool
	ResolutionNote              string
	Title                       string
	Message                     string
	Media                       *DemoMediaAsset
	Latitude                    *float64
	Longitude                   *float64
	AccuracyMeters              *float64
	CreatedAt                   time.Time
}

type scriptRunRecord struct {
	ElectionGroupID int32
	PartyID         int16
	RoleType        string
	AssignmentID    *int64
	UserID          int64
	StateID         int16
	PollingUnitID   *int32
	ScriptID        int32
	ScriptKind      string
	CurrentStep     int32
	TotalSteps      int32
}

type agentMilestoneRecord struct {
	AssignmentID      int64
	ArrivedAt         *time.Time
	ElectionStartedAt *time.Time
	ElectionEndedAt   *time.Time
	CompletedAt       *time.Time
	LastUpdateAt      *time.Time
}

type supervisorMilestoneRecord struct {
	RoleType        string
	ElectionGroupID int32
	UserID          int64
	ArrivedAt       *time.Time
	CompletedAt     *time.Time
}

type persistResult struct {
	UpdatesCreated int64
	MediaAttached  int64
	IssuesOpened   int64
	IssuesResolved int64
}

type updateMatchKey struct {
	UserID      int64
	RoleType    string
	CreatedUSec int64
}

type issueDedupKey struct {
	UserID          int64
	ElectionGroupID int32
	IssueOptionID   int16
}

type pendingIssueOpen struct {
	UpdateID int64
	Update   *preparedUpdate
}

type pendingIssueResolve struct {
	EndedAt         time.Time
	Note            string
	ElectionGroupID int32
	UserID          int64
	RoleType        string
}

func persistPlayback(
	ctx context.Context,
	pool *pgxpool.Pool,
	updates []preparedUpdate,
	runs []scriptRunRecord,
	agentMilestones []agentMilestoneRecord,
	supMilestones []supervisorMilestoneRecord,
	onProgress func(persistResult),
) (*persistResult, error) {
	// Sort chronologically across all simulated units so cursor pagination (ORDER BY id DESC)
	// reflects true 07:30 -> 17:30 election-day ordering.
	sort.SliceStable(updates, func(i, j int) bool {
		if !updates[i].CreatedAt.Equal(updates[j].CreatedAt) {
			return updates[i].CreatedAt.Before(updates[j].CreatedAt)
		}
		if updates[i].UserID != updates[j].UserID {
			return updates[i].UserID < updates[j].UserID
		}
		return updates[i].RoleType < updates[j].RoleType
	})

	res := &persistResult{}

	// Commit each 2,000-row chunk in its own short transaction so large 48k+ PU runs
	// do not hold a massive single WAL transaction or lock table rows for minutes.
	for start := 0; start < len(updates); start += persistBatchSize {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		end := start + persistBatchSize
		if end > len(updates) {
			end = len(updates)
		}

		if err := persistUpdateChunkTx(ctx, pool, updates[start:end], res); err != nil {
			return nil, err
		}
		if onProgress != nil {
			onProgress(*res)
		}
	}

	if err := upsertScriptRuns(ctx, pool, runs); err != nil {
		return nil, err
	}
	if err := updateAgentMilestones(ctx, pool, agentMilestones); err != nil {
		return nil, err
	}
	if err := updateSupervisorMilestones(ctx, pool, supMilestones); err != nil {
		return nil, err
	}

	return res, nil
}

func persistUpdateChunkTx(ctx context.Context, pool *pgxpool.Pool, chunk []preparedUpdate, res *persistResult) error {
	if len(chunk) == 0 {
		return nil
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin chunk tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := persistUpdateChunk(ctx, tx, chunk, res); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit chunk tx: %w", err)
	}
	return nil
}

func persistUpdateChunk(ctx context.Context, tx pgx.Tx, chunk []preparedUpdate, res *persistResult) error {
	n := len(chunk)
	if n == 0 {
		return nil
	}

	assignmentIDs := make([]*int64, n)
	electionGroupIDs := make([]int32, n)
	partyIDs := make([]int16, n)
	roleTypes := make([]string, n)
	userIDs := make([]int64, n)
	stateIDs := make([]int16, n)
	lgaIDs := make([]*int32, n)
	wardIDs := make([]*int32, n)
	senDistIDs := make([]*int32, n)
	fedConstIDs := make([]*int32, n)
	stateConstIDs := make([]*int32, n)
	puIDs := make([]*int32, n)
	statusCatIDs := make([]int16, n)
	statusOptIDs := make([]*int16, n)
	hasIssuesArr := make([]bool, n)
	isEmergencyArr := make([]bool, n)
	titles := make([]string, n)
	messages := make([]string, n)
	hasMediaArr := make([]bool, n)
	latitudes := make([]*float64, n)
	longitudes := make([]*float64, n)
	accuracies := make([]*float64, n)
	createdAts := make([]time.Time, n)

	for i := range chunk {
		u := &chunk[i]
		assignmentIDs[i] = u.AssignmentID
		electionGroupIDs[i] = u.ElectionGroupID
		partyIDs[i] = u.PartyID
		roleTypes[i] = u.RoleType
		userIDs[i] = u.UserID
		stateIDs[i] = u.StateID
		lgaIDs[i] = u.LgaID
		wardIDs[i] = u.WardID
		senDistIDs[i] = u.SenatorialDistrictID
		fedConstIDs[i] = u.FederalConstituencyID
		stateConstIDs[i] = u.StateAssemblyConstituencyID
		puIDs[i] = u.PollingUnitID
		statusCatIDs[i] = u.StatusCategoryID
		statusOptIDs[i] = u.StatusOptionID
		hasIssuesArr[i] = u.HasIssues
		isEmergencyArr[i] = u.IsEmergency
		titles[i] = u.Title
		messages[i] = u.Message
		hasMediaArr[i] = u.Media != nil
		latitudes[i] = u.Latitude
		longitudes[i] = u.Longitude
		accuracies[i] = u.AccuracyMeters
		createdAts[i] = u.CreatedAt
	}

	rows, err := tx.Query(ctx, `
		INSERT INTO polling_unit_updates (
			assignment_id, election_group_id, party_id, role_type, user_id,
			state_id, lga_id, ward_id, senatorial_district_id, federal_constituency_id,
			state_assembly_constituency_id, polling_unit_id, status_category_id, status_option_id,
			has_issues, is_emergency, title, message, has_media,
			latitude, longitude, accuracy_meters, created_at, updated_at
		)
		SELECT
			u.assignment_id, u.election_group_id, u.party_id, u.role_type, u.user_id,
			u.state_id, u.lga_id, u.ward_id, u.senatorial_district_id, u.federal_constituency_id,
			u.state_assembly_constituency_id, u.polling_unit_id, u.status_category_id, u.status_option_id,
			u.has_issues, u.is_emergency, u.title, u.message, u.has_media,
			u.latitude, u.longitude, u.accuracy_meters, u.created_at, u.created_at
		FROM unnest(
			$1::bigint[], $2::int[], $3::smallint[], $4::varchar[], $5::bigint[],
			$6::smallint[], $7::int[], $8::int[], $9::int[], $10::int[],
			$11::int[], $12::int[], $13::smallint[], $14::smallint[],
			$15::boolean[], $16::boolean[], $17::varchar[], $18::text[], $19::boolean[],
			$20::double precision[], $21::double precision[], $22::double precision[], $23::timestamptz[]
		) AS u(
			assignment_id, election_group_id, party_id, role_type, user_id,
			state_id, lga_id, ward_id, senatorial_district_id, federal_constituency_id,
			state_assembly_constituency_id, polling_unit_id, status_category_id, status_option_id,
			has_issues, is_emergency, title, message, has_media,
			latitude, longitude, accuracy_meters, created_at
		)
		RETURNING id, user_id, role_type, created_at
	`,
		assignmentIDs, electionGroupIDs, partyIDs, roleTypes, userIDs,
		stateIDs, lgaIDs, wardIDs, senDistIDs, fedConstIDs,
		stateConstIDs, puIDs, statusCatIDs, statusOptIDs,
		hasIssuesArr, isEmergencyArr, titles, messages, hasMediaArr,
		latitudes, longitudes, accuracies, createdAts,
	)
	if err != nil {
		return fmt.Errorf("batch insert polling_unit_updates: %w", err)
	}

	idByKey := make(map[updateMatchKey]int64, n)
	for rows.Next() {
		var id, uid int64
		var role string
		var created time.Time
		if err := rows.Scan(&id, &uid, &role, &created); err != nil {
			rows.Close()
			return fmt.Errorf("scan inserted update id: %w", err)
		}
		idByKey[updateMatchKey{
			UserID:      uid,
			RoleType:    role,
			CreatedUSec: created.UTC().UnixMicro(),
		}] = id
		res.UpdatesCreated++
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate inserted update ids: %w", err)
	}
	rows.Close()

	var (
		mediaRows  [][]interface{}
		issueOpens []pendingIssueOpen
		resolves   []pendingIssueResolve
	)
	seenOpens := make(map[issueDedupKey]struct{})

	for i := range chunk {
		u := &chunk[i]
		updateID, ok := idByKey[updateMatchKey{
			UserID:      u.UserID,
			RoleType:    u.RoleType,
			CreatedUSec: u.CreatedAt.UTC().UnixMicro(),
		}]
		if !ok {
			continue
		}

		if u.Media != nil {
			mediaRows = append(mediaRows, []interface{}{
				updateID,
				u.Media.MediaType,
				u.Media.URL,
				u.Media.DurationSeconds,
				u.Media.FileSizeBytes,
				u.CreatedAt,
			})
		}

		if u.IssueCategoryID != nil && u.IssueOptionID != nil {
			dk := issueDedupKey{
				UserID:          u.UserID,
				ElectionGroupID: u.ElectionGroupID,
				IssueOptionID:   *u.IssueOptionID,
			}
			if _, exists := seenOpens[dk]; !exists {
				seenOpens[dk] = struct{}{}
				issueOpens = append(issueOpens, pendingIssueOpen{
					UpdateID: updateID,
					Update:   u,
				})
			}
		}

		if u.ResolvePriorIssues {
			resolves = append(resolves, pendingIssueResolve{
				EndedAt:         u.CreatedAt,
				Note:            u.ResolutionNote,
				ElectionGroupID: u.ElectionGroupID,
				UserID:          u.UserID,
				RoleType:        u.RoleType,
			})
		}
	}

	if len(mediaRows) > 0 {
		copied, err := tx.CopyFrom(
			ctx,
			pgx.Identifier{"polling_unit_update_media"},
			[]string{"update_id", "media_type", "url", "duration_seconds", "file_size_bytes", "created_at"},
			pgx.CopyFromRows(mediaRows),
		)
		if err != nil {
			return fmt.Errorf("copy polling_unit_update_media: %w", err)
		}
		res.MediaAttached += copied
	}

	if len(issueOpens) > 0 {
		opened, err := bulkOpenIssues(ctx, tx, issueOpens)
		if err != nil {
			return err
		}
		res.IssuesOpened += opened
	}

	if len(resolves) > 0 {
		resolved, err := bulkResolveIssues(ctx, tx, resolves)
		if err != nil {
			return err
		}
		res.IssuesResolved += resolved
	}

	return nil
}

func bulkOpenIssues(ctx context.Context, tx pgx.Tx, opens []pendingIssueOpen) (int64, error) {
	m := len(opens)
	updateIDs := make([]int64, m)
	roleTypes := make([]string, m)
	egIDs := make([]int32, m)
	partyIDs := make([]int16, m)
	userIDs := make([]int64, m)
	stateIDs := make([]int16, m)
	lgaIDs := make([]*int32, m)
	wardIDs := make([]*int32, m)
	senDistIDs := make([]*int32, m)
	fedConstIDs := make([]*int32, m)
	stateConstIDs := make([]*int32, m)
	puIDs := make([]*int32, m)
	issueCatIDs := make([]int16, m)
	issueOptIDs := make([]int16, m)
	createdAts := make([]time.Time, m)

	for i, item := range opens {
		u := item.Update
		updateIDs[i] = item.UpdateID
		roleTypes[i] = u.RoleType
		egIDs[i] = u.ElectionGroupID
		partyIDs[i] = u.PartyID
		userIDs[i] = u.UserID
		stateIDs[i] = u.StateID
		lgaIDs[i] = u.LgaID
		wardIDs[i] = u.WardID
		senDistIDs[i] = u.SenatorialDistrictID
		fedConstIDs[i] = u.FederalConstituencyID
		stateConstIDs[i] = u.StateAssemblyConstituencyID
		puIDs[i] = u.PollingUnitID
		issueCatIDs[i] = *u.IssueCategoryID
		issueOptIDs[i] = *u.IssueOptionID
		createdAts[i] = u.CreatedAt
	}

	ct, err := tx.Exec(ctx, `
		WITH src AS (
			SELECT * FROM unnest(
				$1::bigint[], $2::varchar[], $3::int[], $4::smallint[], $5::bigint[],
				$6::smallint[], $7::int[], $8::int[], $9::int[], $10::int[],
				$11::int[], $12::int[], $13::smallint[], $14::smallint[], $15::timestamptz[]
			) AS t(
				update_id, role_type, election_group_id, party_id, user_id,
				state_id, lga_id, ward_id, senatorial_district_id, federal_constituency_id,
				state_assembly_constituency_id, polling_unit_id, issue_category_id, issue_option_id, created_at
			)
		),
		main AS (
			INSERT INTO polling_unit_with_issues_main (
				update_id, role_type, election_group_id, party_id, user_id,
				state_id, lga_id, ward_id, senatorial_district_id,
				federal_constituency_id, state_assembly_constituency_id,
				polling_unit_id, issue_category_id, issue_option_id,
				is_active, time_issue_started
			)
			SELECT
				update_id, role_type, election_group_id, party_id, user_id,
				state_id, lga_id, ward_id, senatorial_district_id,
				federal_constituency_id, state_assembly_constituency_id,
				polling_unit_id, issue_category_id, issue_option_id,
				true, created_at
			FROM src
			ON CONFLICT (user_id, election_group_id, issue_option_id) WHERE is_active = true
			DO UPDATE SET update_id = polling_unit_with_issues_main.update_id
			RETURNING id, user_id, election_group_id, issue_option_id
		)
		INSERT INTO polling_unit_with_issues_each (
			update_id, main_issue_id, issue_category_id, issue_option_id, created_at
		)
		SELECT src.update_id, main.id, src.issue_category_id, src.issue_option_id, src.created_at
		FROM src
		JOIN main
		  ON main.user_id = src.user_id
		 AND main.election_group_id = src.election_group_id
		 AND main.issue_option_id = src.issue_option_id
		ON CONFLICT (update_id, issue_option_id) DO NOTHING
	`,
		updateIDs, roleTypes, egIDs, partyIDs, userIDs,
		stateIDs, lgaIDs, wardIDs, senDistIDs, fedConstIDs,
		stateConstIDs, puIDs, issueCatIDs, issueOptIDs, createdAts,
	)
	if err != nil {
		return 0, fmt.Errorf("bulk open simulation issues: %w", err)
	}
	return ct.RowsAffected(), nil
}

func bulkResolveIssues(ctx context.Context, tx pgx.Tx, resolves []pendingIssueResolve) (int64, error) {
	m := len(resolves)
	endedAts := make([]time.Time, m)
	notes := make([]string, m)
	egIDs := make([]int32, m)
	userIDs := make([]int64, m)
	roleTypes := make([]string, m)

	for i, r := range resolves {
		endedAts[i] = r.EndedAt
		notes[i] = r.Note
		egIDs[i] = r.ElectionGroupID
		userIDs[i] = r.UserID
		roleTypes[i] = r.RoleType
	}

	ct, err := tx.Exec(ctx, `
		UPDATE polling_unit_with_issues_main m
		SET is_active = false,
		    time_issue_ended = v.ended_at,
		    resolution_notes = v.note
		FROM unnest(
			$1::timestamptz[], $2::text[], $3::int[], $4::bigint[], $5::varchar[]
		) AS v(ended_at, note, election_group_id, user_id, role_type)
		WHERE m.election_group_id = v.election_group_id
		  AND m.user_id = v.user_id
		  AND m.role_type = v.role_type
		  AND m.is_active = true
	`, endedAts, notes, egIDs, userIDs, roleTypes)
	if err != nil {
		return 0, fmt.Errorf("bulk resolve simulation issues: %w", err)
	}
	return ct.RowsAffected(), nil
}

func upsertScriptRuns(ctx context.Context, pool *pgxpool.Pool, runs []scriptRunRecord) error {
	for start := 0; start < len(runs); start += persistBatchSize {
		end := start + persistBatchSize
		if end > len(runs) {
			end = len(runs)
		}
		chunk := runs[start:end]
		n := len(chunk)

		egIDs := make([]int32, n)
		partyIDs := make([]int16, n)
		roles := make([]string, n)
		assignIDs := make([]*int64, n)
		userIDs := make([]int64, n)
		stateIDs := make([]int16, n)
		puIDs := make([]*int32, n)
		scriptIDs := make([]int32, n)
		scriptKinds := make([]string, n)
		currSteps := make([]int32, n)
		totalSteps := make([]int32, n)

		for i := range chunk {
			r := &chunk[i]
			egIDs[i] = r.ElectionGroupID
			partyIDs[i] = r.PartyID
			roles[i] = r.RoleType
			assignIDs[i] = r.AssignmentID
			userIDs[i] = r.UserID
			stateIDs[i] = r.StateID
			puIDs[i] = r.PollingUnitID
			scriptIDs[i] = r.ScriptID
			scriptKinds[i] = r.ScriptKind
			currSteps[i] = r.CurrentStep
			totalSteps[i] = r.TotalSteps
		}

		if _, err := pool.Exec(ctx, `
			INSERT INTO simulation_script_runs (
				election_group_id, party_id, role_type, assignment_id,
				user_id, state_id, polling_unit_id, script_id, script_kind,
				current_step, total_steps
			)
			SELECT
				u.election_group_id, u.party_id, u.role_type, u.assignment_id,
				u.user_id, u.state_id, u.polling_unit_id, u.script_id, u.script_kind,
				u.current_step, u.total_steps
			FROM unnest(
				$1::int[], $2::smallint[], $3::varchar[], $4::bigint[],
				$5::bigint[], $6::smallint[], $7::int[], $8::int[], $9::varchar[],
				$10::int[], $11::int[]
			) AS u(
				election_group_id, party_id, role_type, assignment_id,
				user_id, state_id, polling_unit_id, script_id, script_kind,
				current_step, total_steps
			)
			ON CONFLICT (election_group_id, user_id, role_type) DO UPDATE
			SET script_id = EXCLUDED.script_id,
			    script_kind = EXCLUDED.script_kind,
			    current_step = EXCLUDED.current_step,
			    total_steps = EXCLUDED.total_steps,
			    updated_at = NOW()
		`,
			egIDs, partyIDs, roles, assignIDs,
			userIDs, stateIDs, puIDs, scriptIDs, scriptKinds,
			currSteps, totalSteps,
		); err != nil {
			return fmt.Errorf("upsert simulation_script_runs: %w", err)
		}
	}
	return nil
}

func updateAgentMilestones(ctx context.Context, pool *pgxpool.Pool, records []agentMilestoneRecord) error {
	for start := 0; start < len(records); start += persistBatchSize {
		end := start + persistBatchSize
		if end > len(records) {
			end = len(records)
		}
		chunk := records[start:end]
		n := len(chunk)

		ids := make([]int64, n)
		arrived := make([]*time.Time, n)
		started := make([]*time.Time, n)
		ended := make([]*time.Time, n)
		completed := make([]*time.Time, n)
		lastUpdated := make([]*time.Time, n)

		for i := range chunk {
			r := &chunk[i]
			ids[i] = r.AssignmentID
			arrived[i] = r.ArrivedAt
			started[i] = r.ElectionStartedAt
			ended[i] = r.ElectionEndedAt
			completed[i] = r.CompletedAt
			lastUpdated[i] = r.LastUpdateAt
		}

		if _, err := pool.Exec(ctx, `
			UPDATE polling_unit_assignments p
			SET arrived_at = COALESCE(p.arrived_at, v.arrived_at),
			    election_started_at = COALESCE(p.election_started_at, v.election_started_at),
			    election_ended_at = COALESCE(p.election_ended_at, v.election_ended_at),
			    completed_at = COALESCE(p.completed_at, v.completed_at),
			    last_update_at = GREATEST(COALESCE(p.last_update_at, v.last_update_at), v.last_update_at)
			FROM unnest(
				$1::bigint[], $2::timestamptz[], $3::timestamptz[],
				$4::timestamptz[], $5::timestamptz[], $6::timestamptz[]
			) AS v(id, arrived_at, election_started_at, election_ended_at, completed_at, last_update_at)
			WHERE p.id = v.id
		`, ids, arrived, started, ended, completed, lastUpdated); err != nil {
			return fmt.Errorf("update polling_unit_assignments milestones: %w", err)
		}
	}
	return nil
}

func updateSupervisorMilestones(ctx context.Context, pool *pgxpool.Pool, records []supervisorMilestoneRecord) error {
	byRole := map[string][]supervisorMilestoneRecord{
		"ward_election_supervisor":  nil,
		"lga_election_supervisor":   nil,
		"state_election_supervisor": nil,
	}
	for _, r := range records {
		if r.ArrivedAt == nil && r.CompletedAt == nil {
			continue
		}
		byRole[r.RoleType] = append(byRole[r.RoleType], r)
	}

	roleTables := map[string]string{
		"ward_election_supervisor":  "ward_election_supervisors",
		"lga_election_supervisor":   "lga_election_supervisors",
		"state_election_supervisor": "state_election_supervisors",
	}

	for role, tbl := range roleTables {
		list := byRole[role]
		for start := 0; start < len(list); start += persistBatchSize {
			end := start + persistBatchSize
			if end > len(list) {
				end = len(list)
			}
			chunk := list[start:end]
			n := len(chunk)

			egIDs := make([]int32, n)
			userIDs := make([]int64, n)
			arrived := make([]*time.Time, n)
			completed := make([]*time.Time, n)

			for i := range chunk {
				egIDs[i] = chunk[i].ElectionGroupID
				userIDs[i] = chunk[i].UserID
				arrived[i] = chunk[i].ArrivedAt
				completed[i] = chunk[i].CompletedAt
			}

			q := fmt.Sprintf(`
				UPDATE %s s
				SET arrived_at = COALESCE(s.arrived_at, v.arrived_at),
				    completed_at = COALESCE(s.completed_at, v.completed_at)
				FROM unnest(
					$1::int[], $2::bigint[], $3::timestamptz[], $4::timestamptz[]
				) AS v(election_group_id, user_id, arrived_at, completed_at)
				WHERE s.election_group_id = v.election_group_id
				  AND s.user_id = v.user_id
			`, tbl)
			if _, err := pool.Exec(ctx, q, egIDs, userIDs, arrived, completed); err != nil {
				return fmt.Errorf("update %s milestones: %w", tbl, err)
			}
		}
	}

	return nil
}
