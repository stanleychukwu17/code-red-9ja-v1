-- =============================================================================
-- Election Result Rollups (write, rebuild, dirty queue, and <5ms read queries)
-- =============================================================================

-- name: MarkRollupWardDirty :exec
INSERT INTO election_rollup_dirty_queue (
  election_id, source, party_id, ward_id, lga_id,
  state_constituency_id, federal_constituency_id, senatorial_district_id, state_id
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (election_id, source, party_id, ward_id)
DO UPDATE SET marked_at = NOW();

-- name: DeleteElectionResultRollupsBySlice :exec
DELETE FROM election_result_rollups
WHERE election_id = $1 AND source = $2 AND party_id = $3;

-- name: DeleteElectionPartyVoteRollupsBySlice :exec
DELETE FROM election_party_vote_rollups
WHERE election_id = $1 AND source = $2 AND party_id = $3;

-- name: ClearElectionResultRollups :exec
DELETE FROM election_result_rollups
WHERE election_id = $1
  AND ((source = 'agent' AND party_id = $2) OR (source = 'inec' AND party_id = 0));

-- name: ClearElectionPartyVoteRollups :exec
DELETE FROM election_party_vote_rollups
WHERE election_id = $1
  AND ((source = 'agent' AND party_id = $2) OR (source = 'inec' AND party_id = 0));

-- name: ClearElectionRollupDirtyQueue :exec
DELETE FROM election_rollup_dirty_queue
WHERE election_id = $1
  AND ((source = 'agent' AND party_id = $2) OR (source = 'inec' AND party_id = 0));

-- name: InsertAgentResultRollupsAllScopes :exec
INSERT INTO election_result_rollups (
  election_id, election_group_id, source, party_id, scope_type, scope_id, parent_state_id,
  uploaded_count, disrupted_count, disrupted_inec_uploaded_count, inec_mismatch_count,
  flagged_count, over_voting_count,
  registered_voters, accredited_voters, votes_cast, valid_votes, rejected_votes
)
SELECT
  sqlc.arg('election_id')::int,
  sqlc.arg('election_group_id')::int,
  'agent',
  sqlc.arg('party_id')::smallint,
  CASE
    WHEN GROUPING(state_id) = 0 THEN 'state'
    WHEN GROUPING(senatorial_district_id) = 0 THEN 'senatorial_district'
    WHEN GROUPING(federal_constituency_id) = 0 THEN 'federal_constituency'
    WHEN GROUPING(state_constituency_id) = 0 THEN 'state_constituency'
    WHEN GROUPING(lga_id) = 0 THEN 'lga'
    WHEN GROUPING(ward_id) = 0 THEN 'ward'
    ELSE 'nationwide'
  END,
  CASE
    WHEN GROUPING(state_id) = 0 THEN state_id::int
    WHEN GROUPING(senatorial_district_id) = 0 THEN senatorial_district_id
    WHEN GROUPING(federal_constituency_id) = 0 THEN federal_constituency_id
    WHEN GROUPING(state_constituency_id) = 0 THEN state_constituency_id
    WHEN GROUPING(lga_id) = 0 THEN lga_id
    WHEN GROUPING(ward_id) = 0 THEN ward_id
    ELSE 0
  END,
  CASE
    WHEN GROUPING(state_id) = 0 THEN state_id
    WHEN GROUPING(senatorial_district_id) = 0
      OR GROUPING(federal_constituency_id) = 0
      OR GROUPING(state_constituency_id) = 0
      OR GROUPING(lga_id) = 0
      OR GROUPING(ward_id) = 0 THEN MIN(state_id)::smallint
    ELSE NULL::smallint
  END,
  COUNT(*)::int,
  COUNT(*) FILTER (WHERE pu_outcome = 'disrupted')::int,
  COUNT(*) FILTER (WHERE pu_outcome = 'disrupted' AND matches_inec IS NOT NULL)::int,
  COUNT(*) FILTER (WHERE matches_inec = FALSE)::int,
  COUNT(*) FILTER (WHERE result_status = 'disputed')::int,
  COUNT(*) FILTER (WHERE votes_cast > accredited_voters)::int,
  COALESCE(SUM(registered_voters), 0)::bigint,
  COALESCE(SUM(accredited_voters), 0)::bigint,
  COALESCE(SUM(votes_cast), 0)::bigint,
  COALESCE(SUM(valid_votes), 0)::bigint,
  COALESCE(SUM(rejected_votes), 0)::bigint
FROM election_polling_unit_final_results
WHERE election_id = sqlc.arg('election_id')::int
  AND party_id = sqlc.arg('party_id')::smallint
GROUP BY GROUPING SETS (
  (),
  (state_id),
  (senatorial_district_id),
  (federal_constituency_id),
  (state_constituency_id),
  (lga_id),
  (ward_id)
)
HAVING
  (GROUPING(state_id) = 1 AND GROUPING(senatorial_district_id) = 1 AND GROUPING(federal_constituency_id) = 1 AND GROUPING(state_constituency_id) = 1 AND GROUPING(lga_id) = 1 AND GROUPING(ward_id) = 1)
  OR (GROUPING(state_id) = 0 AND state_id IS NOT NULL)
  OR (GROUPING(senatorial_district_id) = 0 AND senatorial_district_id IS NOT NULL)
  OR (GROUPING(federal_constituency_id) = 0 AND federal_constituency_id IS NOT NULL)
  OR (GROUPING(state_constituency_id) = 0 AND state_constituency_id IS NOT NULL)
  OR (GROUPING(lga_id) = 0 AND lga_id IS NOT NULL)
  OR (GROUPING(ward_id) = 0 AND ward_id IS NOT NULL);

-- name: InsertInecResultRollupsAllScopes :exec
INSERT INTO election_result_rollups (
  election_id, election_group_id, source, party_id, scope_type, scope_id, parent_state_id,
  uploaded_count, disrupted_count, disrupted_inec_uploaded_count, inec_mismatch_count,
  flagged_count, over_voting_count,
  registered_voters, accredited_voters, votes_cast, valid_votes, rejected_votes
)
SELECT
  sqlc.arg('election_id')::int,
  sqlc.arg('election_group_id')::int,
  'inec',
  0::smallint,
  CASE
    WHEN GROUPING(state_id) = 0 THEN 'state'
    WHEN GROUPING(senatorial_district_id) = 0 THEN 'senatorial_district'
    WHEN GROUPING(federal_constituency_id) = 0 THEN 'federal_constituency'
    WHEN GROUPING(state_constituency_id) = 0 THEN 'state_constituency'
    WHEN GROUPING(lga_id) = 0 THEN 'lga'
    WHEN GROUPING(ward_id) = 0 THEN 'ward'
    ELSE 'nationwide'
  END,
  CASE
    WHEN GROUPING(state_id) = 0 THEN state_id::int
    WHEN GROUPING(senatorial_district_id) = 0 THEN senatorial_district_id
    WHEN GROUPING(federal_constituency_id) = 0 THEN federal_constituency_id
    WHEN GROUPING(state_constituency_id) = 0 THEN state_constituency_id
    WHEN GROUPING(lga_id) = 0 THEN lga_id
    WHEN GROUPING(ward_id) = 0 THEN ward_id
    ELSE 0
  END,
  CASE
    WHEN GROUPING(state_id) = 0 THEN state_id
    WHEN GROUPING(senatorial_district_id) = 0
      OR GROUPING(federal_constituency_id) = 0
      OR GROUPING(state_constituency_id) = 0
      OR GROUPING(lga_id) = 0
      OR GROUPING(ward_id) = 0 THEN MIN(state_id)::smallint
    ELSE NULL::smallint
  END,
  COUNT(*)::int,
  0,
  0,
  0,
  COUNT(*) FILTER (WHERE status = 'disputed')::int,
  COUNT(*) FILTER (WHERE votes_cast > accredited_voters)::int,
  COALESCE(SUM(registered_voters), 0)::bigint,
  COALESCE(SUM(accredited_voters), 0)::bigint,
  COALESCE(SUM(votes_cast), 0)::bigint,
  COALESCE(SUM(valid_votes), 0)::bigint,
  COALESCE(SUM(rejected_votes), 0)::bigint
FROM inec_polling_unit_results
WHERE election_id = sqlc.arg('election_id')::int
GROUP BY GROUPING SETS (
  (),
  (state_id),
  (senatorial_district_id),
  (federal_constituency_id),
  (state_constituency_id),
  (lga_id),
  (ward_id)
)
HAVING
  (GROUPING(state_id) = 1 AND GROUPING(senatorial_district_id) = 1 AND GROUPING(federal_constituency_id) = 1 AND GROUPING(state_constituency_id) = 1 AND GROUPING(lga_id) = 1 AND GROUPING(ward_id) = 1)
  OR (GROUPING(state_id) = 0 AND state_id IS NOT NULL)
  OR (GROUPING(senatorial_district_id) = 0 AND senatorial_district_id IS NOT NULL)
  OR (GROUPING(federal_constituency_id) = 0 AND federal_constituency_id IS NOT NULL)
  OR (GROUPING(state_constituency_id) = 0 AND state_constituency_id IS NOT NULL)
  OR (GROUPING(lga_id) = 0 AND lga_id IS NOT NULL)
  OR (GROUPING(ward_id) = 0 AND ward_id IS NOT NULL);

-- name: InsertAgentPartyVoteRollupsAllScopes :exec
WITH ward_totals AS (
  SELECT
    fr.state_id,
    fr.senatorial_district_id,
    fr.federal_constituency_id,
    fr.state_constituency_id,
    fr.lga_id,
    fr.ward_id,
    UPPER(TRIM(s.party_short_name))::text AS party_short_name,
    COALESCE(SUM(s.vote_count), 0)::bigint AS vote_count,
    COUNT(*) FILTER (WHERE s.outcome = 'won')::int AS polling_units_won
  FROM election_polling_unit_final_results fr
  JOIN polling_unit_result_scores s ON s.result_id = fr.polling_unit_result_id
  WHERE fr.election_id = sqlc.arg('election_id')::int
    AND fr.party_id = sqlc.arg('party_id')::smallint
  GROUP BY
    fr.state_id,
    fr.senatorial_district_id,
    fr.federal_constituency_id,
    fr.state_constituency_id,
    fr.lga_id,
    fr.ward_id,
    UPPER(TRIM(s.party_short_name))
)
INSERT INTO election_party_vote_rollups (
  election_id, election_group_id, source, party_id, scope_type, scope_id,
  party_short_name, vote_count, polling_units_won
)
SELECT
  sqlc.arg('election_id')::int,
  sqlc.arg('election_group_id')::int,
  'agent',
  sqlc.arg('party_id')::smallint,
  CASE
    WHEN GROUPING(state_id) = 0 THEN 'state'
    WHEN GROUPING(senatorial_district_id) = 0 THEN 'senatorial_district'
    WHEN GROUPING(federal_constituency_id) = 0 THEN 'federal_constituency'
    WHEN GROUPING(state_constituency_id) = 0 THEN 'state_constituency'
    WHEN GROUPING(lga_id) = 0 THEN 'lga'
    WHEN GROUPING(ward_id) = 0 THEN 'ward'
    ELSE 'nationwide'
  END,
  CASE
    WHEN GROUPING(state_id) = 0 THEN state_id::int
    WHEN GROUPING(senatorial_district_id) = 0 THEN senatorial_district_id
    WHEN GROUPING(federal_constituency_id) = 0 THEN federal_constituency_id
    WHEN GROUPING(state_constituency_id) = 0 THEN state_constituency_id
    WHEN GROUPING(lga_id) = 0 THEN lga_id
    WHEN GROUPING(ward_id) = 0 THEN ward_id
    ELSE 0
  END,
  party_short_name,
  COALESCE(SUM(vote_count), 0)::bigint,
  COALESCE(SUM(polling_units_won), 0)::int
FROM ward_totals
GROUP BY GROUPING SETS (
  (party_short_name),
  (state_id, party_short_name),
  (senatorial_district_id, party_short_name),
  (federal_constituency_id, party_short_name),
  (state_constituency_id, party_short_name),
  (lga_id, party_short_name),
  (ward_id, party_short_name)
)
HAVING
  (GROUPING(state_id) = 1 AND GROUPING(senatorial_district_id) = 1 AND GROUPING(federal_constituency_id) = 1 AND GROUPING(state_constituency_id) = 1 AND GROUPING(lga_id) = 1 AND GROUPING(ward_id) = 1)
  OR (GROUPING(state_id) = 0 AND state_id IS NOT NULL)
  OR (GROUPING(senatorial_district_id) = 0 AND senatorial_district_id IS NOT NULL)
  OR (GROUPING(federal_constituency_id) = 0 AND federal_constituency_id IS NOT NULL)
  OR (GROUPING(state_constituency_id) = 0 AND state_constituency_id IS NOT NULL)
  OR (GROUPING(lga_id) = 0 AND lga_id IS NOT NULL)
  OR (GROUPING(ward_id) = 0 AND ward_id IS NOT NULL);

-- name: InsertInecPartyVoteRollupsAllScopes :exec
WITH ward_totals AS (
  SELECT
    r.state_id,
    r.senatorial_district_id,
    r.federal_constituency_id,
    r.state_constituency_id,
    r.lga_id,
    r.ward_id,
    UPPER(TRIM(s.party_short_name))::text AS party_short_name,
    COALESCE(SUM(s.vote_count), 0)::bigint AS vote_count,
    COUNT(*) FILTER (WHERE s.outcome = 'won')::int AS polling_units_won
  FROM inec_polling_unit_results r
  JOIN inec_polling_unit_result_scores s ON s.inec_result_id = r.id
  WHERE r.election_id = sqlc.arg('election_id')::int
  GROUP BY
    r.state_id,
    r.senatorial_district_id,
    r.federal_constituency_id,
    r.state_constituency_id,
    r.lga_id,
    r.ward_id,
    UPPER(TRIM(s.party_short_name))
)
INSERT INTO election_party_vote_rollups (
  election_id, election_group_id, source, party_id, scope_type, scope_id,
  party_short_name, vote_count, polling_units_won
)
SELECT
  sqlc.arg('election_id')::int,
  sqlc.arg('election_group_id')::int,
  'inec',
  0::smallint,
  CASE
    WHEN GROUPING(state_id) = 0 THEN 'state'
    WHEN GROUPING(senatorial_district_id) = 0 THEN 'senatorial_district'
    WHEN GROUPING(federal_constituency_id) = 0 THEN 'federal_constituency'
    WHEN GROUPING(state_constituency_id) = 0 THEN 'state_constituency'
    WHEN GROUPING(lga_id) = 0 THEN 'lga'
    WHEN GROUPING(ward_id) = 0 THEN 'ward'
    ELSE 'nationwide'
  END,
  CASE
    WHEN GROUPING(state_id) = 0 THEN state_id::int
    WHEN GROUPING(senatorial_district_id) = 0 THEN senatorial_district_id
    WHEN GROUPING(federal_constituency_id) = 0 THEN federal_constituency_id
    WHEN GROUPING(state_constituency_id) = 0 THEN state_constituency_id
    WHEN GROUPING(lga_id) = 0 THEN lga_id
    WHEN GROUPING(ward_id) = 0 THEN ward_id
    ELSE 0
  END,
  party_short_name,
  COALESCE(SUM(vote_count), 0)::bigint,
  COALESCE(SUM(polling_units_won), 0)::int
FROM ward_totals
GROUP BY GROUPING SETS (
  (party_short_name),
  (state_id, party_short_name),
  (senatorial_district_id, party_short_name),
  (federal_constituency_id, party_short_name),
  (state_constituency_id, party_short_name),
  (lga_id, party_short_name),
  (ward_id, party_short_name)
)
HAVING
  (GROUPING(state_id) = 1 AND GROUPING(senatorial_district_id) = 1 AND GROUPING(federal_constituency_id) = 1 AND GROUPING(state_constituency_id) = 1 AND GROUPING(lga_id) = 1 AND GROUPING(ward_id) = 1)
  OR (GROUPING(state_id) = 0 AND state_id IS NOT NULL)
  OR (GROUPING(senatorial_district_id) = 0 AND senatorial_district_id IS NOT NULL)
  OR (GROUPING(federal_constituency_id) = 0 AND federal_constituency_id IS NOT NULL)
  OR (GROUPING(state_constituency_id) = 0 AND state_constituency_id IS NOT NULL)
  OR (GROUPING(lga_id) = 0 AND lga_id IS NOT NULL)
  OR (GROUPING(ward_id) = 0 AND ward_id IS NOT NULL);

-- name: BackfillResultRollupLeaders :exec
UPDATE election_result_rollups r
SET leading_party_short_name = p.party_short_name,
    leading_votes = p.vote_count
FROM (
  SELECT DISTINCT ON (scope_type, scope_id)
    scope_type, scope_id, party_short_name, vote_count
  FROM election_party_vote_rollups
  WHERE election_id = $1 AND source = $2 AND party_id = $3
  ORDER BY scope_type, scope_id, vote_count DESC, party_short_name ASC
) p
WHERE r.election_id = $1 AND r.source = $2 AND r.party_id = $3
  AND r.scope_type = p.scope_type AND r.scope_id = p.scope_id;

-- name: MarkPartyVoteRollupLeaders :exec
UPDATE election_party_vote_rollups p
SET is_leading = TRUE
FROM election_result_rollups r
WHERE p.election_id = $1 AND p.source = $2 AND p.party_id = $3
  AND r.election_id = $1 AND r.source = $2 AND r.party_id = $3
  AND p.scope_type = r.scope_type AND p.scope_id = r.scope_id
  AND p.party_short_name = r.leading_party_short_name
  AND r.leading_votes > 0;

-- name: BackfillNationwideWonCounts :exec
WITH wins AS (
  SELECT
    party_short_name,
    COUNT(*) FILTER (WHERE scope_type = 'ward' AND is_leading)::int AS wards_won,
    COUNT(*) FILTER (WHERE scope_type = 'state_constituency' AND is_leading)::int AS state_const_won,
    COUNT(*) FILTER (WHERE scope_type = 'lga' AND is_leading)::int AS lgas_won,
    COUNT(*) FILTER (WHERE scope_type = 'federal_constituency' AND is_leading)::int AS fed_const_won,
    COUNT(*) FILTER (WHERE scope_type = 'senatorial_district' AND is_leading)::int AS sen_dist_won,
    COUNT(*) FILTER (WHERE scope_type = 'state' AND is_leading)::int AS states_won
  FROM election_party_vote_rollups
  WHERE election_id = $1 AND source = $2 AND party_id = $3
  GROUP BY party_short_name
)
UPDATE election_party_vote_rollups p
SET wards_won = w.wards_won,
    state_constituencies_won = w.state_const_won,
    lgas_won = w.lgas_won,
    federal_constituencies_won = w.fed_const_won,
    senatorial_districts_won = w.sen_dist_won,
    states_won = w.states_won
FROM wins w
WHERE p.election_id = $1 AND p.source = $2 AND p.party_id = $3
  AND p.scope_type = 'nationwide' AND p.scope_id = 0
  AND p.party_short_name = w.party_short_name;

-- =============================================================================
-- Fast <5ms read queries for Control Center
-- =============================================================================

-- name: GetElectionResultRollup :one
SELECT *
FROM election_result_rollups
WHERE election_id = $1 AND source = $2 AND party_id = $3 AND scope_type = $4 AND scope_id = $5;

-- name: ListElectionPartyVoteRollups :many
SELECT *
FROM election_party_vote_rollups
WHERE election_id = $1 AND source = $2 AND party_id = $3 AND scope_type = $4 AND scope_id = $5
ORDER BY vote_count DESC, party_short_name ASC
LIMIT sqlc.arg('limit_val')::int;

-- name: ListDirtyRollupSlices :many
SELECT
  d.election_id,
  e.election_group_id,
  d.source,
  d.party_id,
  MAX(d.marked_at)::timestamptz AS max_marked_at
FROM election_rollup_dirty_queue d
JOIN elections e ON e.id = d.election_id
GROUP BY d.election_id, e.election_group_id, d.source, d.party_id;

-- name: AckDirtyRollupSlice :exec
DELETE FROM election_rollup_dirty_queue
WHERE election_id = $1
  AND source = $2
  AND party_id = $3
  AND marked_at <= $4;

-- =============================================================================
-- Incremental dirty-ward live rollup queries (avoid rescanning all 3M+ scores)
-- =============================================================================

-- name: ListDirtyRollupWardsForSlice :many
SELECT ward_id, lga_id, state_id
FROM election_rollup_dirty_queue
WHERE election_id = $1
  AND source = $2
  AND party_id = $3
  AND marked_at <= $4;

-- name: DeleteResultRollupsForWards :exec
DELETE FROM election_result_rollups
WHERE election_id = $1
  AND source = $2
  AND party_id = $3
  AND scope_type = 'ward'
  AND scope_id = ANY(sqlc.arg('ward_ids')::int[]);

-- name: DeletePartyVoteRollupsForWards :exec
DELETE FROM election_party_vote_rollups
WHERE election_id = $1
  AND source = $2
  AND party_id = $3
  AND scope_type = 'ward'
  AND scope_id = ANY(sqlc.arg('ward_ids')::int[]);

-- name: DeleteNonWardResultRollupsBySlice :exec
DELETE FROM election_result_rollups
WHERE election_id = $1
  AND source = $2
  AND party_id = $3
  AND scope_type <> 'ward';

-- name: DeleteNonWardPartyVoteRollupsBySlice :exec
DELETE FROM election_party_vote_rollups
WHERE election_id = $1
  AND source = $2
  AND party_id = $3
  AND scope_type <> 'ward';

-- name: InsertAgentResultRollupsForWards :exec
INSERT INTO election_result_rollups (
  election_id, election_group_id, source, party_id, scope_type, scope_id, parent_state_id,
  uploaded_count, disrupted_count, disrupted_inec_uploaded_count, inec_mismatch_count,
  flagged_count, over_voting_count,
  registered_voters, accredited_voters, votes_cast, valid_votes, rejected_votes
)
SELECT
  sqlc.arg('election_id')::int,
  sqlc.arg('election_group_id')::int,
  'agent',
  sqlc.arg('party_id')::smallint,
  'ward',
  ward_id,
  MIN(state_id)::smallint,
  COUNT(*)::int,
  COUNT(*) FILTER (WHERE pu_outcome = 'disrupted')::int,
  COUNT(*) FILTER (WHERE pu_outcome = 'disrupted' AND matches_inec IS NOT NULL)::int,
  COUNT(*) FILTER (WHERE matches_inec = FALSE)::int,
  COUNT(*) FILTER (WHERE result_status = 'disputed')::int,
  COUNT(*) FILTER (WHERE votes_cast > accredited_voters)::int,
  COALESCE(SUM(registered_voters), 0)::bigint,
  COALESCE(SUM(accredited_voters), 0)::bigint,
  COALESCE(SUM(votes_cast), 0)::bigint,
  COALESCE(SUM(valid_votes), 0)::bigint,
  COALESCE(SUM(rejected_votes), 0)::bigint
FROM election_polling_unit_final_results
WHERE election_id = sqlc.arg('election_id')::int
  AND party_id = sqlc.arg('party_id')::smallint
  AND state_id = ANY(sqlc.arg('state_ids')::smallint[])
  AND lga_id = ANY(sqlc.arg('lga_ids')::int[])
  AND ward_id = ANY(sqlc.arg('ward_ids')::int[])
GROUP BY ward_id;

-- name: InsertInecResultRollupsForWards :exec
INSERT INTO election_result_rollups (
  election_id, election_group_id, source, party_id, scope_type, scope_id, parent_state_id,
  uploaded_count, disrupted_count, disrupted_inec_uploaded_count, inec_mismatch_count,
  flagged_count, over_voting_count,
  registered_voters, accredited_voters, votes_cast, valid_votes, rejected_votes
)
SELECT
  sqlc.arg('election_id')::int,
  sqlc.arg('election_group_id')::int,
  'inec',
  0::smallint,
  'ward',
  ward_id,
  MIN(state_id)::smallint,
  COUNT(*)::int,
  0,
  0,
  0,
  COUNT(*) FILTER (WHERE status = 'disputed')::int,
  COUNT(*) FILTER (WHERE votes_cast > accredited_voters)::int,
  COALESCE(SUM(registered_voters), 0)::bigint,
  COALESCE(SUM(accredited_voters), 0)::bigint,
  COALESCE(SUM(votes_cast), 0)::bigint,
  COALESCE(SUM(valid_votes), 0)::bigint,
  COALESCE(SUM(rejected_votes), 0)::bigint
FROM inec_polling_unit_results
WHERE election_id = sqlc.arg('election_id')::int
  AND ward_id = ANY(sqlc.arg('ward_ids')::int[])
GROUP BY ward_id;

-- name: InsertAgentPartyVoteRollupsForWards :exec
INSERT INTO election_party_vote_rollups (
  election_id, election_group_id, source, party_id, scope_type, scope_id,
  party_short_name, vote_count, polling_units_won
)
SELECT
  sqlc.arg('election_id')::int,
  sqlc.arg('election_group_id')::int,
  'agent',
  sqlc.arg('party_id')::smallint,
  'ward',
  fr.ward_id,
  UPPER(TRIM(s.party_short_name))::text,
  COALESCE(SUM(s.vote_count), 0)::bigint,
  COUNT(*) FILTER (WHERE s.outcome = 'won')::int
FROM election_polling_unit_final_results fr
JOIN polling_unit_result_scores s ON s.result_id = fr.polling_unit_result_id
WHERE fr.election_id = sqlc.arg('election_id')::int
  AND fr.party_id = sqlc.arg('party_id')::smallint
  AND fr.state_id = ANY(sqlc.arg('state_ids')::smallint[])
  AND fr.lga_id = ANY(sqlc.arg('lga_ids')::int[])
  AND fr.ward_id = ANY(sqlc.arg('ward_ids')::int[])
GROUP BY fr.ward_id, UPPER(TRIM(s.party_short_name));

-- name: InsertInecPartyVoteRollupsForWards :exec
INSERT INTO election_party_vote_rollups (
  election_id, election_group_id, source, party_id, scope_type, scope_id,
  party_short_name, vote_count, polling_units_won
)
SELECT
  sqlc.arg('election_id')::int,
  sqlc.arg('election_group_id')::int,
  'inec',
  0::smallint,
  'ward',
  r.ward_id,
  UPPER(TRIM(s.party_short_name))::text,
  COALESCE(SUM(s.vote_count), 0)::bigint,
  COUNT(*) FILTER (WHERE s.outcome = 'won')::int
FROM inec_polling_unit_results r
JOIN inec_polling_unit_result_scores s ON s.inec_result_id = r.id
WHERE r.election_id = sqlc.arg('election_id')::int
  AND r.ward_id = ANY(sqlc.arg('ward_ids')::int[])
GROUP BY r.ward_id, UPPER(TRIM(s.party_short_name));

-- name: RollupResultParentsFromWards :exec
INSERT INTO election_result_rollups (
  election_id, election_group_id, source, party_id, scope_type, scope_id, parent_state_id,
  uploaded_count, disrupted_count, disrupted_inec_uploaded_count, inec_mismatch_count,
  flagged_count, over_voting_count,
  registered_voters, accredited_voters, votes_cast, valid_votes, rejected_votes
)
SELECT
  sqlc.arg('election_id')::int,
  sqlc.arg('election_group_id')::int,
  sqlc.arg('source')::varchar,
  sqlc.arg('party_id')::smallint,
  CASE
    WHEN GROUPING(w.state_id) = 0 THEN 'state'
    WHEN GROUPING(w.senatorial_district_id) = 0 THEN 'senatorial_district'
    WHEN GROUPING(w.federal_constituency_id) = 0 THEN 'federal_constituency'
    WHEN GROUPING(w.state_constituency_id) = 0 THEN 'state_constituency'
    WHEN GROUPING(w.lga_id) = 0 THEN 'lga'
    ELSE 'nationwide'
  END,
  CASE
    WHEN GROUPING(w.state_id) = 0 THEN w.state_id
    WHEN GROUPING(w.senatorial_district_id) = 0 THEN w.senatorial_district_id
    WHEN GROUPING(w.federal_constituency_id) = 0 THEN w.federal_constituency_id
    WHEN GROUPING(w.state_constituency_id) = 0 THEN w.state_constituency_id
    WHEN GROUPING(w.lga_id) = 0 THEN w.lga_id
    ELSE 0
  END,
  CASE
    WHEN GROUPING(w.state_id) = 0 THEN w.state_id::smallint
    WHEN GROUPING(w.senatorial_district_id) = 0
      OR GROUPING(w.federal_constituency_id) = 0
      OR GROUPING(w.state_constituency_id) = 0
      OR GROUPING(w.lga_id) = 0 THEN MIN(w.state_id)::smallint
    ELSE NULL::smallint
  END,
  COALESCE(SUM(r.uploaded_count), 0)::int,
  COALESCE(SUM(r.disrupted_count), 0)::int,
  COALESCE(SUM(r.disrupted_inec_uploaded_count), 0)::int,
  COALESCE(SUM(r.inec_mismatch_count), 0)::int,
  COALESCE(SUM(r.flagged_count), 0)::int,
  COALESCE(SUM(r.over_voting_count), 0)::int,
  COALESCE(SUM(r.registered_voters), 0)::bigint,
  COALESCE(SUM(r.accredited_voters), 0)::bigint,
  COALESCE(SUM(r.votes_cast), 0)::bigint,
  COALESCE(SUM(r.valid_votes), 0)::bigint,
  COALESCE(SUM(r.rejected_votes), 0)::bigint
FROM election_result_rollups r
JOIN wards w ON w.id = r.scope_id
WHERE r.election_id = sqlc.arg('election_id')::int
  AND r.source = sqlc.arg('source')::varchar
  AND r.party_id = sqlc.arg('party_id')::smallint
  AND r.scope_type = 'ward'
GROUP BY GROUPING SETS (
  (),
  (w.state_id),
  (w.senatorial_district_id),
  (w.federal_constituency_id),
  (w.state_constituency_id),
  (w.lga_id)
)
HAVING
  (GROUPING(w.state_id) = 1 AND GROUPING(w.senatorial_district_id) = 1 AND GROUPING(w.federal_constituency_id) = 1 AND GROUPING(w.state_constituency_id) = 1 AND GROUPING(w.lga_id) = 1)
  OR (GROUPING(w.state_id) = 0 AND w.state_id IS NOT NULL)
  OR (GROUPING(w.senatorial_district_id) = 0 AND w.senatorial_district_id IS NOT NULL)
  OR (GROUPING(w.federal_constituency_id) = 0 AND w.federal_constituency_id IS NOT NULL)
  OR (GROUPING(w.state_constituency_id) = 0 AND w.state_constituency_id IS NOT NULL)
  OR (GROUPING(w.lga_id) = 0 AND w.lga_id IS NOT NULL);

-- name: RollupPartyVoteParentsFromWards :exec
INSERT INTO election_party_vote_rollups (
  election_id, election_group_id, source, party_id, scope_type, scope_id,
  party_short_name, vote_count, polling_units_won
)
SELECT
  sqlc.arg('election_id')::int,
  sqlc.arg('election_group_id')::int,
  sqlc.arg('source')::varchar,
  sqlc.arg('party_id')::smallint,
  CASE
    WHEN GROUPING(w.state_id) = 0 THEN 'state'
    WHEN GROUPING(w.senatorial_district_id) = 0 THEN 'senatorial_district'
    WHEN GROUPING(w.federal_constituency_id) = 0 THEN 'federal_constituency'
    WHEN GROUPING(w.state_constituency_id) = 0 THEN 'state_constituency'
    WHEN GROUPING(w.lga_id) = 0 THEN 'lga'
    ELSE 'nationwide'
  END,
  CASE
    WHEN GROUPING(w.state_id) = 0 THEN w.state_id
    WHEN GROUPING(w.senatorial_district_id) = 0 THEN w.senatorial_district_id
    WHEN GROUPING(w.federal_constituency_id) = 0 THEN w.federal_constituency_id
    WHEN GROUPING(w.state_constituency_id) = 0 THEN w.state_constituency_id
    WHEN GROUPING(w.lga_id) = 0 THEN w.lga_id
    ELSE 0
  END,
  p.party_short_name,
  COALESCE(SUM(p.vote_count), 0)::bigint,
  COALESCE(SUM(p.polling_units_won), 0)::int
FROM election_party_vote_rollups p
JOIN wards w ON w.id = p.scope_id
WHERE p.election_id = sqlc.arg('election_id')::int
  AND p.source = sqlc.arg('source')::varchar
  AND p.party_id = sqlc.arg('party_id')::smallint
  AND p.scope_type = 'ward'
GROUP BY GROUPING SETS (
  (p.party_short_name),
  (w.state_id, p.party_short_name),
  (w.senatorial_district_id, p.party_short_name),
  (w.federal_constituency_id, p.party_short_name),
  (w.state_constituency_id, p.party_short_name),
  (w.lga_id, p.party_short_name)
)
HAVING
  (GROUPING(w.state_id) = 1 AND GROUPING(w.senatorial_district_id) = 1 AND GROUPING(w.federal_constituency_id) = 1 AND GROUPING(w.state_constituency_id) = 1 AND GROUPING(w.lga_id) = 1)
  OR (GROUPING(w.state_id) = 0 AND w.state_id IS NOT NULL)
  OR (GROUPING(w.senatorial_district_id) = 0 AND w.senatorial_district_id IS NOT NULL)
  OR (GROUPING(w.federal_constituency_id) = 0 AND w.federal_constituency_id IS NOT NULL)
  OR (GROUPING(w.state_constituency_id) = 0 AND w.state_constituency_id IS NOT NULL)
  OR (GROUPING(w.lga_id) = 0 AND w.lga_id IS NOT NULL);
