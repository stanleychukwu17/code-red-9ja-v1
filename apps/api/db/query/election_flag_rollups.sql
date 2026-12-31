-- ============================================================
-- Flag code rollups (dispute, inec_mismatch, disruption)
-- Option A: Auto-enrolled parties get per-party won/lost counts on flagged INEC sheets.
-- ============================================================

-- name: EnrollPartyForFlagRollup :execrows
INSERT INTO election_flag_rollup_parties (election_id, party_id)
VALUES (sqlc.arg('election_id')::int, sqlc.arg('party_id')::smallint)
ON CONFLICT (election_id, party_id) DO NOTHING;

-- name: UnEnrollPartyForFlagRollup :exec
DELETE FROM election_flag_rollup_parties
WHERE election_id = sqlc.arg('election_id')::int
  AND party_id = sqlc.arg('party_id')::smallint;

-- name: IsPartyEnrolledForFlagRollup :one
SELECT EXISTS (
  SELECT 1
  FROM election_flag_rollup_parties
  WHERE election_id = sqlc.arg('election_id')::int
    AND party_id = sqlc.arg('party_id')::smallint
)::boolean;

-- name: ListEnrolledFlagRollupParties :many
SELECT party_id
FROM election_flag_rollup_parties
WHERE election_id = sqlc.arg('election_id')::int
ORDER BY party_id ASC;

-- name: DeleteFlagCodeRollupsBySlice :exec
DELETE FROM election_flag_code_rollups
WHERE election_id = sqlc.arg('election_id')::int
  AND source = sqlc.arg('source')::varchar
  AND party_id = sqlc.arg('party_id')::smallint;

-- name: ClearElectionFlagCodeRollups :exec
DELETE FROM election_flag_code_rollups
WHERE election_id = sqlc.arg('election_id')::int
  AND (party_id = sqlc.arg('party_id')::smallint OR (source = 'inec' AND party_id = 0));

-- name: DeleteFlagCodeRollupsForWards :exec
DELETE FROM election_flag_code_rollups
WHERE election_id = sqlc.arg('election_id')::int
  AND source = sqlc.arg('source')::varchar
  AND party_id = sqlc.arg('party_id')::smallint
  AND scope_type = 'ward'
  AND scope_id = ANY(sqlc.arg('ward_ids')::int[]);

-- name: DeleteNonWardFlagCodeRollupsBySlice :exec
DELETE FROM election_flag_code_rollups
WHERE election_id = sqlc.arg('election_id')::int
  AND source = sqlc.arg('source')::varchar
  AND party_id = sqlc.arg('party_id')::smallint
  AND scope_type <> 'ward';

-- name: InsertInecFlagCodeRollupsAllScopes :exec
WITH flagged_pus AS (
  SELECT
    r.state_id,
    r.senatorial_district_id,
    r.federal_constituency_id,
    r.state_constituency_id,
    r.lga_id,
    r.ward_id,
    r.dispute_codes,
    s.outcome
  FROM inec_polling_unit_results r
  LEFT JOIN inec_polling_unit_result_scores s
    ON sqlc.arg('party_id')::smallint > 0
   AND s.inec_result_id = r.id
   AND s.party_id = sqlc.arg('party_id')::smallint
  WHERE r.election_id = sqlc.arg('election_id')::int
    AND cardinality(r.dispute_codes) > 0
),
flagged AS (
  SELECT
    fp.state_id,
    fp.senatorial_district_id,
    fp.federal_constituency_id,
    fp.state_constituency_id,
    fp.lga_id,
    fp.ward_id,
    'dispute'::varchar(20) AS flag_category,
    d.code::varchar(60) AS flag_code,
    fp.outcome
  FROM flagged_pus fp
  CROSS JOIN LATERAL UNNEST(fp.dispute_codes) AS d(code)
  WHERE d.code <> ''
)
INSERT INTO election_flag_code_rollups (
  election_id, election_group_id, source, party_id, scope_type, scope_id,
  flag_category, flag_code, pu_count, lost_pu_count, won_pu_count
)
SELECT
  sqlc.arg('election_id')::int,
  sqlc.arg('election_group_id')::int,
  'inec',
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
  flag_category,
  flag_code,
  COUNT(*)::int,
  COUNT(*) FILTER (WHERE outcome = 'lost')::int,
  COUNT(*) FILTER (WHERE outcome = 'won')::int
FROM flagged
GROUP BY GROUPING SETS (
  (flag_category, flag_code),
  (state_id, flag_category, flag_code),
  (senatorial_district_id, flag_category, flag_code),
  (federal_constituency_id, flag_category, flag_code),
  (state_constituency_id, flag_category, flag_code),
  (lga_id, flag_category, flag_code),
  (ward_id, flag_category, flag_code)
)
HAVING
  (GROUPING(state_id) = 1 AND GROUPING(senatorial_district_id) = 1 AND GROUPING(federal_constituency_id) = 1 AND GROUPING(state_constituency_id) = 1 AND GROUPING(lga_id) = 1 AND GROUPING(ward_id) = 1)
  OR (GROUPING(state_id) = 0 AND state_id IS NOT NULL)
  OR (GROUPING(senatorial_district_id) = 0 AND senatorial_district_id IS NOT NULL)
  OR (GROUPING(federal_constituency_id) = 0 AND federal_constituency_id IS NOT NULL)
  OR (GROUPING(state_constituency_id) = 0 AND state_constituency_id IS NOT NULL)
  OR (GROUPING(lga_id) = 0 AND lga_id IS NOT NULL)
  OR (GROUPING(ward_id) = 0 AND ward_id IS NOT NULL);

-- name: InsertInecFlagCodeRollupsForWards :exec
WITH flagged_pus AS (
  SELECT
    r.ward_id,
    r.dispute_codes,
    s.outcome
  FROM inec_polling_unit_results r
  LEFT JOIN inec_polling_unit_result_scores s
    ON sqlc.arg('party_id')::smallint > 0
   AND s.inec_result_id = r.id
   AND s.party_id = sqlc.arg('party_id')::smallint
  WHERE r.election_id = sqlc.arg('election_id')::int
    AND r.ward_id = ANY(sqlc.arg('ward_ids')::int[])
    AND cardinality(r.dispute_codes) > 0
),
flagged AS (
  SELECT
    fp.ward_id,
    'dispute'::varchar(20) AS flag_category,
    d.code::varchar(60) AS flag_code,
    fp.outcome
  FROM flagged_pus fp
  CROSS JOIN LATERAL UNNEST(fp.dispute_codes) AS d(code)
  WHERE d.code <> ''
)
INSERT INTO election_flag_code_rollups (
  election_id, election_group_id, source, party_id, scope_type, scope_id,
  flag_category, flag_code, pu_count, lost_pu_count, won_pu_count
)
SELECT
  sqlc.arg('election_id')::int,
  sqlc.arg('election_group_id')::int,
  'inec',
  sqlc.arg('party_id')::smallint,
  'ward',
  ward_id,
  flag_category,
  flag_code,
  COUNT(*)::int,
  COUNT(*) FILTER (WHERE outcome = 'lost')::int,
  COUNT(*) FILTER (WHERE outcome = 'won')::int
FROM flagged
WHERE ward_id IS NOT NULL
GROUP BY ward_id, flag_category, flag_code;

-- name: InsertAgentFlagCodeRollupsAllScopes :exec
WITH flagged AS (
  SELECT
    fr.state_id,
    fr.senatorial_district_id,
    fr.federal_constituency_id,
    fr.state_constituency_id,
    fr.lga_id,
    fr.ward_id,
    'dispute'::varchar(20) AS flag_category,
    d.code::varchar(60) AS flag_code,
    s.outcome
  FROM election_polling_unit_final_results fr
  CROSS JOIN LATERAL UNNEST(fr.dispute_codes) AS d(code)
  LEFT JOIN polling_unit_result_scores s
    ON s.result_id = fr.polling_unit_result_id
   AND s.party_id = sqlc.arg('party_id')::smallint
  WHERE fr.election_id = sqlc.arg('election_id')::int
    AND fr.party_id = sqlc.arg('party_id')::smallint
    AND cardinality(fr.dispute_codes) > 0
    AND d.code <> ''

  UNION ALL

  SELECT
    fr.state_id,
    fr.senatorial_district_id,
    fr.federal_constituency_id,
    fr.state_constituency_id,
    fr.lga_id,
    fr.ward_id,
    'inec_mismatch'::varchar(20) AS flag_category,
    m.code::varchar(60) AS flag_code,
    s.outcome
  FROM election_polling_unit_final_results fr
  CROSS JOIN LATERAL UNNEST(fr.inec_mismatch_codes) AS m(code)
  LEFT JOIN polling_unit_result_scores s
    ON s.result_id = fr.polling_unit_result_id
   AND s.party_id = sqlc.arg('party_id')::smallint
  WHERE fr.election_id = sqlc.arg('election_id')::int
    AND fr.party_id = sqlc.arg('party_id')::smallint
    AND cardinality(fr.inec_mismatch_codes) > 0
    AND m.code <> ''

  UNION ALL

  SELECT
    fr.state_id,
    fr.senatorial_district_id,
    fr.federal_constituency_id,
    fr.state_constituency_id,
    fr.lga_id,
    fr.ward_id,
    'disruption'::varchar(20) AS flag_category,
    fr.disruption_code::varchar(60) AS flag_code,
    s.outcome
  FROM election_polling_unit_final_results fr
  LEFT JOIN polling_unit_result_scores s
    ON s.result_id = fr.polling_unit_result_id
   AND s.party_id = sqlc.arg('party_id')::smallint
  WHERE fr.election_id = sqlc.arg('election_id')::int
    AND fr.party_id = sqlc.arg('party_id')::smallint
    AND fr.pu_outcome = 'disrupted'
    AND fr.disruption_code IS NOT NULL
    AND fr.disruption_code <> ''
)
INSERT INTO election_flag_code_rollups (
  election_id, election_group_id, source, party_id, scope_type, scope_id,
  flag_category, flag_code, pu_count, lost_pu_count, won_pu_count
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
  flag_category,
  flag_code,
  COUNT(*)::int,
  COUNT(*) FILTER (WHERE outcome = 'lost')::int,
  COUNT(*) FILTER (WHERE outcome = 'won')::int
FROM flagged
GROUP BY GROUPING SETS (
  (flag_category, flag_code),
  (state_id, flag_category, flag_code),
  (senatorial_district_id, flag_category, flag_code),
  (federal_constituency_id, flag_category, flag_code),
  (state_constituency_id, flag_category, flag_code),
  (lga_id, flag_category, flag_code),
  (ward_id, flag_category, flag_code)
)
HAVING
  (GROUPING(state_id) = 1 AND GROUPING(senatorial_district_id) = 1 AND GROUPING(federal_constituency_id) = 1 AND GROUPING(state_constituency_id) = 1 AND GROUPING(lga_id) = 1 AND GROUPING(ward_id) = 1)
  OR (GROUPING(state_id) = 0 AND state_id IS NOT NULL)
  OR (GROUPING(senatorial_district_id) = 0 AND senatorial_district_id IS NOT NULL)
  OR (GROUPING(federal_constituency_id) = 0 AND federal_constituency_id IS NOT NULL)
  OR (GROUPING(state_constituency_id) = 0 AND state_constituency_id IS NOT NULL)
  OR (GROUPING(lga_id) = 0 AND lga_id IS NOT NULL)
  OR (GROUPING(ward_id) = 0 AND ward_id IS NOT NULL);

-- name: InsertAgentFlagCodeRollupsForWards :exec
WITH flagged AS (
  SELECT
    fr.ward_id,
    'dispute'::varchar(20) AS flag_category,
    d.code::varchar(60) AS flag_code,
    s.outcome
  FROM election_polling_unit_final_results fr
  CROSS JOIN LATERAL UNNEST(fr.dispute_codes) AS d(code)
  LEFT JOIN polling_unit_result_scores s
    ON s.result_id = fr.polling_unit_result_id
   AND s.party_id = sqlc.arg('party_id')::smallint
  WHERE fr.election_id = sqlc.arg('election_id')::int
    AND fr.party_id = sqlc.arg('party_id')::smallint
    AND fr.ward_id = ANY(sqlc.arg('ward_ids')::int[])
    AND cardinality(fr.dispute_codes) > 0
    AND d.code <> ''

  UNION ALL

  SELECT
    fr.ward_id,
    'inec_mismatch'::varchar(20) AS flag_category,
    m.code::varchar(60) AS flag_code,
    s.outcome
  FROM election_polling_unit_final_results fr
  CROSS JOIN LATERAL UNNEST(fr.inec_mismatch_codes) AS m(code)
  LEFT JOIN polling_unit_result_scores s
    ON s.result_id = fr.polling_unit_result_id
   AND s.party_id = sqlc.arg('party_id')::smallint
  WHERE fr.election_id = sqlc.arg('election_id')::int
    AND fr.party_id = sqlc.arg('party_id')::smallint
    AND fr.ward_id = ANY(sqlc.arg('ward_ids')::int[])
    AND cardinality(fr.inec_mismatch_codes) > 0
    AND m.code <> ''

  UNION ALL

  SELECT
    fr.ward_id,
    'disruption'::varchar(20) AS flag_category,
    fr.disruption_code::varchar(60) AS flag_code,
    s.outcome
  FROM election_polling_unit_final_results fr
  LEFT JOIN polling_unit_result_scores s
    ON s.result_id = fr.polling_unit_result_id
   AND s.party_id = sqlc.arg('party_id')::smallint
  WHERE fr.election_id = sqlc.arg('election_id')::int
    AND fr.party_id = sqlc.arg('party_id')::smallint
    AND fr.ward_id = ANY(sqlc.arg('ward_ids')::int[])
    AND fr.pu_outcome = 'disrupted'
    AND fr.disruption_code IS NOT NULL
    AND fr.disruption_code <> ''
)
INSERT INTO election_flag_code_rollups (
  election_id, election_group_id, source, party_id, scope_type, scope_id,
  flag_category, flag_code, pu_count, lost_pu_count, won_pu_count
)
SELECT
  sqlc.arg('election_id')::int,
  sqlc.arg('election_group_id')::int,
  'agent',
  sqlc.arg('party_id')::smallint,
  'ward',
  ward_id,
  flag_category,
  flag_code,
  COUNT(*)::int,
  COUNT(*) FILTER (WHERE outcome = 'lost')::int,
  COUNT(*) FILTER (WHERE outcome = 'won')::int
FROM flagged
WHERE ward_id IS NOT NULL
GROUP BY ward_id, flag_category, flag_code;

-- name: RollupFlagCodeParentsFromWards :exec
INSERT INTO election_flag_code_rollups (
  election_id, election_group_id, source, party_id, scope_type, scope_id,
  flag_category, flag_code, pu_count, lost_pu_count, won_pu_count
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
  f.flag_category,
  f.flag_code,
  COALESCE(SUM(f.pu_count), 0)::int,
  COALESCE(SUM(f.lost_pu_count), 0)::int,
  COALESCE(SUM(f.won_pu_count), 0)::int
FROM election_flag_code_rollups f
JOIN wards w ON w.id = f.scope_id
WHERE f.election_id = sqlc.arg('election_id')::int
  AND f.source = sqlc.arg('source')::varchar
  AND f.party_id = sqlc.arg('party_id')::smallint
  AND f.scope_type = 'ward'
GROUP BY GROUPING SETS (
  (f.flag_category, f.flag_code),
  (w.state_id, f.flag_category, f.flag_code),
  (w.senatorial_district_id, f.flag_category, f.flag_code),
  (w.federal_constituency_id, f.flag_category, f.flag_code),
  (w.state_constituency_id, f.flag_category, f.flag_code),
  (w.lga_id, f.flag_category, f.flag_code)
)
HAVING
  (GROUPING(w.state_id) = 1 AND GROUPING(w.senatorial_district_id) = 1 AND GROUPING(w.federal_constituency_id) = 1 AND GROUPING(w.state_constituency_id) = 1 AND GROUPING(w.lga_id) = 1)
  OR (GROUPING(w.state_id) = 0 AND w.state_id IS NOT NULL)
  OR (GROUPING(w.senatorial_district_id) = 0 AND w.senatorial_district_id IS NOT NULL)
  OR (GROUPING(w.federal_constituency_id) = 0 AND w.federal_constituency_id IS NOT NULL)
  OR (GROUPING(w.state_constituency_id) = 0 AND w.state_constituency_id IS NOT NULL)
  OR (GROUPING(w.lga_id) = 0 AND w.lga_id IS NOT NULL);

-- name: ListElectionFlagCodeRollups :many
SELECT
  flag_category,
  flag_code,
  pu_count,
  lost_pu_count,
  won_pu_count
FROM election_flag_code_rollups
WHERE election_id = sqlc.arg('election_id')::int
  AND source = sqlc.arg('source')::varchar
  AND party_id = sqlc.arg('party_id')::smallint
  AND scope_type = sqlc.arg('scope_type')::varchar
  AND scope_id = sqlc.arg('scope_id')::int
ORDER BY pu_count DESC, flag_category ASC, flag_code ASC;
