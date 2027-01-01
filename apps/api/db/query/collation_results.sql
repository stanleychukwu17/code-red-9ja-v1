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
  result_sheet_image_file_id,
  result_sheet_video_file_id,
  image_captured_at,
  image_device_model,
  image_metadata,
  video_captured_at,
  video_device_model,
  video_metadata,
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
  sqlc.narg('result_sheet_image_file_id'),
  sqlc.narg('result_sheet_video_file_id'),
  sqlc.narg('image_captured_at'),
  sqlc.narg('image_device_model'),
  sqlc.narg('image_metadata'),
  sqlc.narg('video_captured_at'),
  sqlc.narg('video_device_model'),
  sqlc.narg('video_metadata'),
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
  END) FILTER (WHERE status = 'disputed')::bigint AS flagged_count,
  COUNT(DISTINCT CASE
    WHEN form_type = 'EC8B' THEN ward_id
    WHEN form_type = 'EC8C' THEN lga_id
    WHEN form_type = 'EC8D' THEN state_id::int
  END) FILTER (WHERE matches_agent = FALSE)::bigint AS agent_mismatch_count,
  COUNT(DISTINCT CASE
    WHEN form_type = 'EC8B' THEN ward_id
    WHEN form_type = 'EC8C' THEN lga_id
    WHEN form_type = 'EC8D' THEN state_id::int
  END) FILTER (WHERE matches_inec = FALSE)::bigint AS inec_mismatch_count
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

-- name: ListControlCenterCollationResults :many
SELECT
  cr.id,
  cr.election_id,
  cr.election_group_id,
  cr.submitted_by,
  cr.party_id,
  cr.form_type,
  cr.role_type,
  cr.state_id,
  COALESCE(s.name, '')::text AS state_name,
  cr.lga_id,
  COALESCE(l.name, '')::text AS lga_name,
  cr.ward_id,
  COALESCE(w.name, '')::text AS ward_name,
  cr.registered_voters,
  cr.accredited_voters,
  cr.votes_cast,
  cr.valid_votes,
  cr.rejected_votes,
  cr.candidate_results,
  cr.result_sheet_image_url,
  COALESCE(cr.result_sheet_video_url, '')::text AS result_sheet_video_url,
  cr.image_captured_at,
  cr.image_device_model,
  cr.image_metadata,
  cr.video_captured_at,
  cr.video_device_model,
  cr.video_metadata,
  COALESCE(cr.serial_number, '')::text AS serial_number,
  cr.sheet_date,
  COALESCE(cr.collation_officer_name, '')::text AS collation_officer_name,
  cr.has_collation_officer_signature,
  cr.status,
  cr.ai_confidence_score,
  cr.matches_agent,
  cr.matches_inec,
  cr.dispute_codes,
  COALESCE(cr.disputed_reason, '')::text AS disputed_reason,
  COALESCE(u.full_name, '')::text AS supervisor_name,
  COALESCE(u.phone, '')::text AS supervisor_phone,
  cr.created_at,
  cr.updated_at
FROM collation_results cr
JOIN c_states s ON s.id = cr.state_id
LEFT JOIN lgas l ON l.id = cr.lga_id
LEFT JOIN wards w ON w.id = cr.ward_id
LEFT JOIN users u ON u.id = cr.submitted_by
WHERE cr.election_id = sqlc.arg('election_id')::int
  AND cr.party_id = sqlc.arg('party_id')::smallint
  AND cr.form_type = sqlc.arg('form_type')::varchar
  AND (sqlc.narg('state_id')::smallint IS NULL OR cr.state_id = sqlc.narg('state_id')::smallint)
  AND (COALESCE(array_length(sqlc.narg('lga_ids')::int[], 1), 0) = 0 OR cr.lga_id = ANY(sqlc.narg('lga_ids')::int[]))
  AND (sqlc.narg('lga_id')::int IS NULL OR cr.lga_id = sqlc.narg('lga_id')::int)
  AND (sqlc.narg('ward_id')::int IS NULL OR cr.ward_id = sqlc.narg('ward_id')::int)
  AND (sqlc.narg('status')::varchar IS NULL OR cr.status = sqlc.narg('status')::varchar)
  AND (sqlc.narg('matches_agent')::boolean IS NULL OR cr.matches_agent = sqlc.narg('matches_agent')::boolean)
  AND (sqlc.narg('matches_inec')::boolean IS NULL OR cr.matches_inec = sqlc.narg('matches_inec')::boolean)
  AND (sqlc.narg('cursor')::bigint IS NULL OR cr.id < sqlc.narg('cursor')::bigint)
ORDER BY cr.id DESC
LIMIT sqlc.arg('limit_val')::int;

-- name: CountControlCenterCollationResults :one
SELECT COUNT(*)::bigint
FROM collation_results cr
WHERE cr.election_id = sqlc.arg('election_id')::int
  AND cr.party_id = sqlc.arg('party_id')::smallint
  AND cr.form_type = sqlc.arg('form_type')::varchar
  AND (sqlc.narg('state_id')::smallint IS NULL OR cr.state_id = sqlc.narg('state_id')::smallint)
  AND (COALESCE(array_length(sqlc.narg('lga_ids')::int[], 1), 0) = 0 OR cr.lga_id = ANY(sqlc.narg('lga_ids')::int[]))
  AND (sqlc.narg('lga_id')::int IS NULL OR cr.lga_id = sqlc.narg('lga_id')::int)
  AND (sqlc.narg('ward_id')::int IS NULL OR cr.ward_id = sqlc.narg('ward_id')::int)
  AND (sqlc.narg('status')::varchar IS NULL OR cr.status = sqlc.narg('status')::varchar)
  AND (sqlc.narg('matches_agent')::boolean IS NULL OR cr.matches_agent = sqlc.narg('matches_agent')::boolean)
  AND (sqlc.narg('matches_inec')::boolean IS NULL OR cr.matches_inec = sqlc.narg('matches_inec')::boolean);

-- name: ListWardsNotUploaded :many
SELECT
  w.id::int AS scope_id,
  w.state_id::int AS state_id,
  w.lga_id::int AS lga_id,
  w.name::text AS unit_name,
  w.state_name::text AS state_name,
  w.lga_name::text AS lga_name,
  COALESCE(w.polling_units_count, 0)::int AS total_pus,
  COALESCE(ar.uploaded_count, 0)::int AS agent_ec8a_uploaded,
  COALESCE(ir.uploaded_count, 0)::int AS inec_ec8a_uploaded
FROM wards w
LEFT JOIN election_result_rollups ar
  ON ar.election_id = sqlc.arg('election_id')::int
 AND ar.source = 'agent'
 AND ar.party_id = sqlc.arg('party_id')::smallint
 AND ar.scope_type = 'ward'
 AND ar.scope_id = w.id
LEFT JOIN election_result_rollups ir
  ON ir.election_id = sqlc.arg('election_id')::int
 AND ir.source = 'inec'
 AND ir.party_id = 0
 AND ir.scope_type = 'ward'
 AND ir.scope_id = w.id
WHERE (sqlc.narg('state_id')::smallint IS NULL OR w.state_id = sqlc.narg('state_id')::smallint)
  AND (COALESCE(array_length(sqlc.narg('lga_ids')::int[], 1), 0) = 0 OR w.lga_id = ANY(sqlc.narg('lga_ids')::int[]))
  AND (sqlc.narg('lga_id')::int IS NULL OR w.lga_id = sqlc.narg('lga_id')::int)
  AND (sqlc.narg('ward_id')::int IS NULL OR w.id = sqlc.narg('ward_id')::int)
  AND NOT EXISTS (
    SELECT 1 FROM collation_results cr
    WHERE cr.election_id = sqlc.arg('election_id')::int
      AND cr.party_id = sqlc.arg('party_id')::smallint
      AND cr.form_type = 'EC8B'
      AND cr.state_id = w.state_id
      AND cr.lga_id = w.lga_id
      AND cr.ward_id = w.id
  )
  AND (sqlc.narg('cursor')::int IS NULL OR w.id > sqlc.narg('cursor')::int)
ORDER BY w.id ASC
LIMIT sqlc.arg('limit_val')::int;

-- name: CountWardsNotUploaded :one
SELECT COUNT(*)::bigint
FROM wards w
WHERE (sqlc.narg('state_id')::smallint IS NULL OR w.state_id = sqlc.narg('state_id')::smallint)
  AND (COALESCE(array_length(sqlc.narg('lga_ids')::int[], 1), 0) = 0 OR w.lga_id = ANY(sqlc.narg('lga_ids')::int[]))
  AND (sqlc.narg('lga_id')::int IS NULL OR w.lga_id = sqlc.narg('lga_id')::int)
  AND (sqlc.narg('ward_id')::int IS NULL OR w.id = sqlc.narg('ward_id')::int)
  AND NOT EXISTS (
    SELECT 1 FROM collation_results cr
    WHERE cr.election_id = sqlc.arg('election_id')::int
      AND cr.party_id = sqlc.arg('party_id')::smallint
      AND cr.form_type = 'EC8B'
      AND cr.state_id = w.state_id
      AND cr.lga_id = w.lga_id
      AND cr.ward_id = w.id
  );

-- name: ListLGAsNotUploaded :many
SELECT
  l.id::int AS scope_id,
  l.state_id::int AS state_id,
  l.name::text AS unit_name,
  l.state_name::text AS state_name,
  COALESCE(l.polling_units_count, 0)::int AS total_pus,
  COALESCE(ar.uploaded_count, 0)::int AS agent_ec8a_uploaded,
  COALESCE(ir.uploaded_count, 0)::int AS inec_ec8a_uploaded
FROM lgas l
LEFT JOIN election_result_rollups ar
  ON ar.election_id = sqlc.arg('election_id')::int
 AND ar.source = 'agent'
 AND ar.party_id = sqlc.arg('party_id')::smallint
 AND ar.scope_type = 'lga'
 AND ar.scope_id = l.id
LEFT JOIN election_result_rollups ir
  ON ir.election_id = sqlc.arg('election_id')::int
 AND ir.source = 'inec'
 AND ir.party_id = 0
 AND ir.scope_type = 'lga'
 AND ir.scope_id = l.id
WHERE (sqlc.narg('state_id')::smallint IS NULL OR l.state_id = sqlc.narg('state_id')::smallint)
  AND (COALESCE(array_length(sqlc.narg('lga_ids')::int[], 1), 0) = 0 OR l.id = ANY(sqlc.narg('lga_ids')::int[]))
  AND (sqlc.narg('lga_id')::int IS NULL OR l.id = sqlc.narg('lga_id')::int)
  AND NOT EXISTS (
    SELECT 1 FROM collation_results cr
    WHERE cr.election_id = sqlc.arg('election_id')::int
      AND cr.party_id = sqlc.arg('party_id')::smallint
      AND cr.form_type = 'EC8C'
      AND cr.state_id = l.state_id
      AND cr.lga_id = l.id
  )
  AND (sqlc.narg('cursor')::int IS NULL OR l.id > sqlc.narg('cursor')::int)
ORDER BY l.id ASC
LIMIT sqlc.arg('limit_val')::int;

-- name: CountLGAsNotUploaded :one
SELECT COUNT(*)::bigint
FROM lgas l
WHERE (sqlc.narg('state_id')::smallint IS NULL OR l.state_id = sqlc.narg('state_id')::smallint)
  AND (COALESCE(array_length(sqlc.narg('lga_ids')::int[], 1), 0) = 0 OR l.id = ANY(sqlc.narg('lga_ids')::int[]))
  AND (sqlc.narg('lga_id')::int IS NULL OR l.id = sqlc.narg('lga_id')::int)
  AND NOT EXISTS (
    SELECT 1 FROM collation_results cr
    WHERE cr.election_id = sqlc.arg('election_id')::int
      AND cr.party_id = sqlc.arg('party_id')::smallint
      AND cr.form_type = 'EC8C'
      AND cr.state_id = l.state_id
      AND cr.lga_id = l.id
  );

-- name: ListStatesNotUploaded :many
SELECT
  s.id::int AS scope_id,
  s.name::text AS unit_name,
  s.name::text AS state_name,
  COALESCE(s.polling_units_count, 0)::int AS total_pus,
  COALESCE(ar.uploaded_count, 0)::int AS agent_ec8a_uploaded,
  COALESCE(ir.uploaded_count, 0)::int AS inec_ec8a_uploaded
FROM c_states s
LEFT JOIN election_result_rollups ar
  ON ar.election_id = sqlc.arg('election_id')::int
 AND ar.source = 'agent'
 AND ar.party_id = sqlc.arg('party_id')::smallint
 AND ar.scope_type = 'state'
 AND ar.scope_id = s.id
LEFT JOIN election_result_rollups ir
  ON ir.election_id = sqlc.arg('election_id')::int
 AND ir.source = 'inec'
 AND ir.party_id = 0
 AND ir.scope_type = 'state'
 AND ir.scope_id = s.id
WHERE s.country_id = sqlc.arg('country_id')::smallint
  AND (sqlc.narg('state_id')::smallint IS NULL OR s.id = sqlc.narg('state_id')::smallint)
  AND NOT EXISTS (
    SELECT 1 FROM collation_results cr
    WHERE cr.election_id = sqlc.arg('election_id')::int
      AND cr.party_id = sqlc.arg('party_id')::smallint
      AND cr.form_type = 'EC8D'
      AND cr.state_id = s.id
  )
  AND (sqlc.narg('cursor')::int IS NULL OR s.id > sqlc.narg('cursor')::int)
ORDER BY s.id ASC
LIMIT sqlc.arg('limit_val')::int;

-- name: CountStatesNotUploaded :one
SELECT COUNT(*)::bigint
FROM c_states s
WHERE s.country_id = sqlc.arg('country_id')::smallint
  AND (sqlc.narg('state_id')::smallint IS NULL OR s.id = sqlc.narg('state_id')::smallint)
  AND NOT EXISTS (
    SELECT 1 FROM collation_results cr
    WHERE cr.election_id = sqlc.arg('election_id')::int
      AND cr.party_id = sqlc.arg('party_id')::smallint
      AND cr.form_type = 'EC8D'
      AND cr.state_id = s.id
  );

-- name: AttachCollationResultVideo :execrows
UPDATE collation_results
SET
  result_sheet_video_url     = sqlc.arg('result_sheet_video_url'),
  result_sheet_video_file_id = sqlc.narg('result_sheet_video_file_id'),
  video_captured_at          = sqlc.narg('video_captured_at'),
  video_device_model         = sqlc.narg('video_device_model'),
  video_metadata             = sqlc.narg('video_metadata'),
  updated_at                 = NOW()
WHERE id = sqlc.arg('id')
  AND submitted_by = sqlc.arg('submitted_by');
