-- name: SubmitCollationResult :one
INSERT INTO collation_results (
  election_id,
  election_group_id,
  submitted_by,
  party_id,
  form_type,
  role_type,
  state_id,
  senatorial_district_id,
  federal_constituency_id,
  state_constituency_id,
  lga_id,
  ward_id,
  registered_voters,
  accredited_voters,
  votes_cast,
  valid_votes,
  rejected_votes,
  candidate_results,
  result_sheet_image_url,
  result_sheet_video_url,
  serial_number,
  collation_officer_name,
  has_collation_officer_signature,
  status,
  ai_extracted_data,
  result_is_ai_generated,
  ai_confidence_score
) VALUES (
  sqlc.arg('election_id'),
  sqlc.arg('election_group_id'),
  sqlc.narg('submitted_by'),
  sqlc.arg('party_id'),
  sqlc.arg('form_type'),
  sqlc.arg('role_type'),
  sqlc.arg('state_id'),
  sqlc.narg('senatorial_district_id'),
  sqlc.narg('federal_constituency_id'),
  sqlc.narg('state_constituency_id'),
  sqlc.narg('lga_id'),
  sqlc.narg('ward_id'),
  COALESCE(sqlc.narg('registered_voters'), 0),
  COALESCE(sqlc.narg('accredited_voters'), 0),
  COALESCE(sqlc.narg('votes_cast'), 0),
  COALESCE(sqlc.narg('valid_votes'), 0),
  COALESCE(sqlc.narg('rejected_votes'), 0),
  COALESCE(sqlc.narg('candidate_results')::jsonb, '[]'::jsonb),
  sqlc.arg('result_sheet_image_url'),
  sqlc.narg('result_sheet_video_url'),
  sqlc.narg('serial_number'),
  sqlc.narg('collation_officer_name'),
  COALESCE(sqlc.narg('has_collation_officer_signature'), false),
  COALESCE(sqlc.narg('status')::varchar(30), 'submitted'),
  sqlc.narg('ai_extracted_data'),
  COALESCE(sqlc.narg('result_is_ai_generated'), false),
  sqlc.narg('ai_confidence_score')
) RETURNING *;

-- name: GetCollationResultByID :one
SELECT * FROM collation_results
WHERE id = $1;

-- name: GetCollationResultBySupervisorSubmission :one
SELECT * FROM collation_results
WHERE election_id = $1
  AND submitted_by = $2
  AND form_type = $3
LIMIT 1;

-- name: ListMyCollationResultsByElectionGroup :many
SELECT * FROM collation_results
WHERE election_group_id = $1
  AND submitted_by = $2;

-- name: ListCollationResultsByScope :many
SELECT * FROM collation_results
WHERE election_group_id = sqlc.arg('election_group_id')
  AND (sqlc.narg('election_id')::int IS NULL OR election_id = sqlc.narg('election_id'))
  AND (sqlc.narg('form_type')::varchar IS NULL OR form_type = sqlc.narg('form_type'))
  AND (sqlc.narg('state_id')::smallint IS NULL OR state_id = sqlc.narg('state_id'))
  AND (sqlc.narg('lga_id')::int IS NULL OR lga_id = sqlc.narg('lga_id'))
  AND (sqlc.narg('ward_id')::int IS NULL OR ward_id = sqlc.narg('ward_id'))
ORDER BY created_at DESC
LIMIT sqlc.arg('limit_count') OFFSET sqlc.arg('offset_count');

-- name: UpdateCollationResultAIExtraction :one
UPDATE collation_results
SET
  registered_voters               = $2,
  accredited_voters               = $3,
  votes_cast                      = $4,
  valid_votes                     = $5,
  rejected_votes                  = $6,
  candidate_results               = $7,
  serial_number                   = $8,
  sheet_date                      = $9,
  collation_officer_name          = $10,
  has_collation_officer_signature = $11,
  status                          = $12,
  ai_extracted_data               = $13,
  is_valid_result_sheet           = $14,
  result_is_ai_generated          = $15,
  ai_confidence_score             = $16,
  dispute_codes                   = $17,
  disputed_reason                 = $18,
  updated_at                      = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateCollationResultStatus :one
UPDATE collation_results
SET
  status          = $2,
  dispute_codes   = $3,
  disputed_reason = $4,
  updated_at      = NOW()
WHERE id = $1
RETURNING *;

-- name: GetLatestCollationResultForFigures :one
SELECT *
FROM collation_results
WHERE election_id = sqlc.arg('election_id')
  AND party_id = sqlc.arg('party_id')
  AND form_type = sqlc.arg('form_type')
  AND state_id = sqlc.arg('state_id')
  AND (sqlc.narg('lga_id')::int IS NULL OR lga_id = sqlc.narg('lga_id'))
  AND (sqlc.narg('ward_id')::int IS NULL OR ward_id = sqlc.narg('ward_id'))
ORDER BY created_at DESC
LIMIT 1;

-- name: ListCollationResultsForReconciliation :many
SELECT id, form_type, state_id, lga_id, ward_id, candidate_results, matches_agent, matches_inec
FROM collation_results
WHERE election_id = sqlc.arg('election_id')::int
  AND (sqlc.narg('party_id')::smallint IS NULL OR party_id = sqlc.narg('party_id')::smallint);

-- name: ListPartyVoteRollupsForCollationScopes :many
SELECT scope_type, scope_id, party_short_name, vote_count
FROM election_party_vote_rollups
WHERE election_id = sqlc.arg('election_id')::int
  AND source = sqlc.arg('source')::varchar
  AND party_id = sqlc.arg('party_id')::smallint
  AND scope_type IN ('ward', 'lga', 'state');

-- name: UpdateCollationResultMatchesAgent :exec
UPDATE collation_results
SET matches_agent = $2, updated_at = NOW()
WHERE id = $1;

-- name: UpdateCollationResultMatchesInec :exec
UPDATE collation_results
SET matches_inec = $2, updated_at = NOW()
WHERE id = $1;

-- name: GetCollationResultSummaryCounts :many
SELECT
  form_type,
  COUNT(DISTINCT CASE
    WHEN form_type = 'EC8B' THEN ward_id
    WHEN form_type = 'EC8C' THEN lga_id
    WHEN form_type = 'EC8D' THEN state_id::int
  END)::bigint AS uploaded_count,
  COUNT(DISTINCT CASE
    WHEN form_type = 'EC8B' THEN ward_id
    WHEN form_type = 'EC8C' THEN lga_id
    WHEN form_type = 'EC8D' THEN state_id::int
  END) FILTER (WHERE status = 'disputed')::bigint AS flagged_count
FROM collation_results
WHERE election_id = sqlc.arg('election_id')::int
  AND party_id = sqlc.arg('party_id')::smallint
  AND form_type IN ('EC8B', 'EC8C', 'EC8D')
  AND (sqlc.narg('state_id')::smallint IS NULL OR state_id = sqlc.narg('state_id')::smallint)
  AND (sqlc.narg('lga_id')::int IS NULL OR lga_id = sqlc.narg('lga_id')::int)
  AND (sqlc.narg('ward_id')::int IS NULL OR ward_id = sqlc.narg('ward_id')::int)
  AND (sqlc.narg('lga_ids')::int[] IS NULL OR lga_id = ANY(sqlc.narg('lga_ids')::int[]))
GROUP BY form_type;

-- name: GetCollationStateBreakdown :many
SELECT
  s.id AS state_id,
  s.name AS state_name,
  s.polling_units_count::bigint AS total_pus,
  COALESCE(er.uploaded_count, 0)::bigint AS ec8a_uploaded,
  s.wards_count::bigint AS total_wards,
  COALESCE(cr.ec8b_uploaded, 0)::bigint AS ec8b_uploaded,
  s.lgas_count::bigint AS total_lgas,
  COALESCE(cr.ec8c_uploaded, 0)::bigint AS ec8c_uploaded,
  1::bigint AS total_states,
  COALESCE(cr.ec8d_uploaded, 0)::bigint AS ec8d_uploaded
FROM c_states s
LEFT JOIN election_result_rollups er
  ON er.election_id = sqlc.arg('election_id')::int
 AND er.source = 'agent'
 AND er.party_id = sqlc.arg('party_id')::smallint
 AND er.scope_type = 'state'
 AND er.scope_id = s.id
LEFT JOIN (
  SELECT
    state_id,
    COUNT(DISTINCT ward_id) FILTER (WHERE form_type = 'EC8B')::bigint AS ec8b_uploaded,
    COUNT(DISTINCT lga_id) FILTER (WHERE form_type = 'EC8C')::bigint AS ec8c_uploaded,
    COUNT(DISTINCT state_id) FILTER (WHERE form_type = 'EC8D')::bigint AS ec8d_uploaded
  FROM collation_results
  WHERE election_id = sqlc.arg('election_id')::int
    AND party_id = sqlc.arg('party_id')::smallint
    AND form_type IN ('EC8B', 'EC8C', 'EC8D')
    AND (sqlc.narg('state_id')::smallint IS NULL OR state_id = sqlc.narg('state_id')::smallint)
  GROUP BY state_id
) cr ON cr.state_id = s.id
WHERE s.country_id = sqlc.arg('country_id')::smallint
  AND (sqlc.narg('state_id')::smallint IS NULL OR s.id = sqlc.narg('state_id')::smallint)
ORDER BY s.name ASC;
