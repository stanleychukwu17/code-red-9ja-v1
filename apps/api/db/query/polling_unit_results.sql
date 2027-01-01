-- name: SubmitPollingUnitResult :one
INSERT INTO polling_unit_results (
  assignment_id,
  election_id,
  election_group_id,
  polling_unit_id,
  submitted_by,
  party_id,
  state_id,
  senatorial_district_id,
  federal_constituency_id,
  state_constituency_id,
  lga_id,
  ward_id,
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
  status,
  pu_outcome,
  disruption_code,
  disputed_reason,
  ai_extracted_data,
  result_is_ai_generated,
  ai_confidence_score
) VALUES (
  sqlc.narg('assignment_id'),
  sqlc.arg('election_id'),
  sqlc.arg('election_group_id'),
  sqlc.arg('polling_unit_id'),
  sqlc.narg('submitted_by'),
  sqlc.arg('party_id'),
  sqlc.narg('state_id'),
  sqlc.narg('senatorial_district_id'),
  sqlc.narg('federal_constituency_id'),
  sqlc.narg('state_constituency_id'),
  sqlc.narg('lga_id'),
  sqlc.narg('ward_id'),
  sqlc.narg('result_sheet_image_url'),
  sqlc.narg('result_sheet_video_url'),
  sqlc.narg('result_sheet_image_file_id'),
  sqlc.narg('result_sheet_video_file_id'),
  sqlc.narg('image_captured_at'),
  sqlc.narg('image_device_model'),
  sqlc.narg('image_metadata'),
  sqlc.narg('video_captured_at'),
  sqlc.narg('video_device_model'),
  sqlc.narg('video_metadata'),
  COALESCE(sqlc.narg('status')::varchar(30), 'submitted'),
  COALESCE(NULLIF(sqlc.narg('pu_outcome')::varchar(30), ''), 'concluded'),
  sqlc.narg('disruption_code'),
  sqlc.narg('disputed_reason'),
  sqlc.narg('ai_extracted_data'),
  sqlc.narg('result_is_ai_generated'),
  sqlc.narg('ai_confidence_score')
) RETURNING *;

-- name: ListPollingUnitResults :many
SELECT *
FROM polling_unit_results
WHERE election_group_id = sqlc.arg('election_group_id')::int
  AND party_id          = sqlc.arg('party_id')::smallint
  AND polling_unit_id   = sqlc.arg('polling_unit_id')::int
  AND (sqlc.narg('election_id')::int IS NULL OR election_id = sqlc.narg('election_id')::int)
  AND (sqlc.narg('status')::text     IS NULL OR status      = sqlc.narg('status')::text)
  AND id < sqlc.arg('cursor')
ORDER BY id DESC
LIMIT sqlc.arg('limit');

-- name: GetAllPollingUnitResultsByPU :many
SELECT *
FROM polling_unit_results
WHERE election_id = $1 AND party_id = $2 AND polling_unit_id = $3
AND status IN ('ai_verified', 'disputed');

-- name: GetDistinctVerifiedPartiesForPU :many
SELECT DISTINCT party_id
FROM polling_unit_results
WHERE election_id = $1 AND polling_unit_id = $2
AND status IN ('ai_verified', 'disputed');

-- name: UpdateResultStatus :one
UPDATE polling_unit_results
SET
  status              = $2,
  ai_extracted_data   = $3,
  ai_confidence_score = $4,
  disputed_reason     = $5,
  result_is_ai_generated = $6,
  dispute_codes       = COALESCE(sqlc.narg('dispute_codes')::text[], '{}'),
  updated_at          = NOW()
WHERE id = $1
RETURNING *;

-- name: CountDistinctSubmittedResultsForAssignment :one
SELECT COUNT(*)::int
FROM polling_unit_results
WHERE assignment_id = $1::bigint;

-- name: MarkAssignmentCompleted :one
UPDATE polling_unit_assignments
SET
  completed_at = COALESCE(completed_at, $2),
  updated_at   = NOW()
WHERE id = $1
RETURNING id, completed_at;

-- name: UpdatePollingUnitResultAIExtraction :one
UPDATE polling_unit_results
SET
  registered_voters               = sqlc.arg('registered_voters'),
  accredited_voters               = sqlc.arg('accredited_voters'),
  ballot_papers_issued            = sqlc.arg('ballot_papers_issued'),
  unused_ballot_papers            = sqlc.arg('unused_ballot_papers'),
  spoiled_ballot_papers           = sqlc.arg('spoiled_ballot_papers'),
  votes_cast                      = sqlc.arg('votes_cast'),
  valid_votes                     = sqlc.arg('valid_votes'),
  rejected_votes                  = sqlc.arg('rejected_votes'),
  used_ballot_papers              = sqlc.arg('used_ballot_papers'),
  serial_number                   = sqlc.narg('serial_number'),
  sheet_date                      = sqlc.narg('sheet_date'),
  presiding_officer_name          = sqlc.narg('presiding_officer_name'),
  has_presiding_officer_signature = sqlc.arg('has_presiding_officer_signature'),
  status                          = sqlc.arg('status'),
  ai_extracted_data               = sqlc.narg('ai_extracted_data'),
  is_valid_result_sheet           = sqlc.narg('is_valid_result_sheet'),
  result_is_ai_generated          = sqlc.narg('result_is_ai_generated'),
  ai_confidence_score             = sqlc.narg('ai_confidence_score'),
  dispute_codes                   = COALESCE(sqlc.narg('dispute_codes')::text[], '{}'),
  disputed_reason                 = sqlc.narg('disputed_reason'),
  updated_at                      = NOW()
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: GetPollingUnitResultByUserAndElection :one
SELECT *
FROM polling_unit_results
WHERE election_id = $1 AND party_id = $2 AND polling_unit_id = $3 AND submitted_by = $4
LIMIT 1;

-- name: DeletePollingUnitResultScoresByResultID :exec
DELETE FROM polling_unit_result_scores
WHERE result_id = $1;

-- name: UpsertPollingUnitResultScore :one
INSERT INTO polling_unit_result_scores (
  result_id,
  election_id,
  election_group_id,
  polling_unit_id,
  party_id,
  party_short_name,
  vote_count,
  outcome,
  agent_name,
  has_signature
) VALUES (
  sqlc.arg('result_id'),
  sqlc.arg('election_id'),
  sqlc.arg('election_group_id'),
  sqlc.arg('polling_unit_id'),
  (SELECT id FROM parties WHERE UPPER(short_name) = UPPER(sqlc.arg('party_short_name')) LIMIT 1),
  UPPER(TRIM(sqlc.arg('party_short_name'))),
  sqlc.arg('vote_count'),
  sqlc.arg('outcome'),
  sqlc.narg('agent_name'),
  sqlc.arg('has_signature')
)
ON CONFLICT (result_id, party_short_name) DO UPDATE SET
  party_id      = COALESCE(EXCLUDED.party_id, polling_unit_result_scores.party_id),
  vote_count    = EXCLUDED.vote_count,
  outcome       = EXCLUDED.outcome,
  agent_name    = EXCLUDED.agent_name,
  has_signature = EXCLUDED.has_signature,
  updated_at    = NOW()
RETURNING *;

-- name: GetPollingUnitResultScoresByResultIDs :many
SELECT *
FROM polling_unit_result_scores
WHERE result_id = ANY(sqlc.arg('result_ids')::bigint[])
ORDER BY result_id, party_short_name;

-- name: GetLatestPollingUnitResultForFigures :one
SELECT *
FROM polling_unit_results
WHERE election_id = $1
  AND party_id = $2
  AND polling_unit_id = $3
ORDER BY created_at DESC
LIMIT 1;

-- name: AttachPollingUnitResultVideo :execrows
UPDATE polling_unit_results
SET
  result_sheet_video_url     = sqlc.arg('result_sheet_video_url'),
  result_sheet_video_file_id = sqlc.narg('result_sheet_video_file_id'),
  video_captured_at          = sqlc.narg('video_captured_at'),
  video_device_model         = sqlc.narg('video_device_model'),
  video_metadata             = sqlc.narg('video_metadata'),
  updated_at                 = NOW()
WHERE id = sqlc.arg('id')
  AND submitted_by = sqlc.arg('submitted_by');
