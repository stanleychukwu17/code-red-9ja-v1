-- name: UpsertINECPollingUnitResult :one
INSERT INTO inec_polling_unit_results (
  election_id,
  election_group_id,
  polling_unit_id,
  state_id,
  senatorial_district_id,
  federal_constituency_id,
  state_constituency_id,
  lga_id,
  ward_id,
  registered_voters,
  accredited_voters,
  ballot_papers_issued,
  unused_ballot_papers,
  spoiled_ballot_papers,
  rejected_votes,
  valid_votes,
  used_ballot_papers,
  votes_cast,
  result_sheet_image_url,
  irev_document_url,
  serial_number,
  sheet_date,
  presiding_officer_name,
  has_presiding_officer_signature,
  status,
  ai_extracted_data,
  is_valid_result_sheet,
  result_is_ai_generated,
  ai_confidence_score,
  document_captured_at,
  document_device_model,
  document_metadata,
  dispute_codes,
  disputed_reason
) VALUES (
  sqlc.arg('election_id'),
  sqlc.arg('election_group_id'),
  sqlc.arg('polling_unit_id'),
  sqlc.narg('state_id'),
  sqlc.narg('senatorial_district_id'),
  sqlc.narg('federal_constituency_id'),
  sqlc.narg('state_constituency_id'),
  sqlc.narg('lga_id'),
  sqlc.narg('ward_id'),
  COALESCE(sqlc.narg('registered_voters'), 0),
  sqlc.arg('accredited_voters'),
  COALESCE(sqlc.narg('ballot_papers_issued'), 0),
  COALESCE(sqlc.narg('unused_ballot_papers'), 0),
  COALESCE(sqlc.narg('spoiled_ballot_papers'), 0),
  sqlc.arg('rejected_votes'),
  sqlc.arg('valid_votes'),
  COALESCE(sqlc.narg('used_ballot_papers'), 0),
  sqlc.arg('votes_cast'),
  sqlc.narg('result_sheet_image_url'),
  sqlc.narg('irev_document_url'),
  sqlc.narg('serial_number'),
  sqlc.narg('sheet_date'),
  sqlc.narg('presiding_officer_name'),
  COALESCE(sqlc.narg('has_presiding_officer_signature'), false),
  COALESCE(sqlc.narg('status')::varchar(30), 'submitted'),
  sqlc.narg('ai_extracted_data'),
  sqlc.narg('is_valid_result_sheet'),
  sqlc.narg('result_is_ai_generated'),
  sqlc.narg('ai_confidence_score'),
  sqlc.narg('document_captured_at'),
  sqlc.narg('document_device_model'),
  sqlc.narg('document_metadata'),
  COALESCE(sqlc.narg('dispute_codes')::text[], '{}'),
  sqlc.narg('disputed_reason')
)
ON CONFLICT (election_id, polling_unit_id) DO UPDATE SET
  registered_voters               = EXCLUDED.registered_voters,
  accredited_voters               = EXCLUDED.accredited_voters,
  ballot_papers_issued            = EXCLUDED.ballot_papers_issued,
  unused_ballot_papers            = EXCLUDED.unused_ballot_papers,
  spoiled_ballot_papers           = EXCLUDED.spoiled_ballot_papers,
  rejected_votes                  = EXCLUDED.rejected_votes,
  valid_votes                     = EXCLUDED.valid_votes,
  used_ballot_papers              = EXCLUDED.used_ballot_papers,
  votes_cast                      = EXCLUDED.votes_cast,
  result_sheet_image_url          = COALESCE(EXCLUDED.result_sheet_image_url, inec_polling_unit_results.result_sheet_image_url),
  irev_document_url               = COALESCE(EXCLUDED.irev_document_url, inec_polling_unit_results.irev_document_url),
  serial_number                   = COALESCE(EXCLUDED.serial_number, inec_polling_unit_results.serial_number),
  sheet_date                      = COALESCE(EXCLUDED.sheet_date, inec_polling_unit_results.sheet_date),
  presiding_officer_name          = COALESCE(EXCLUDED.presiding_officer_name, inec_polling_unit_results.presiding_officer_name),
  has_presiding_officer_signature = EXCLUDED.has_presiding_officer_signature,
  status                          = EXCLUDED.status,
  ai_extracted_data               = EXCLUDED.ai_extracted_data,
  is_valid_result_sheet           = EXCLUDED.is_valid_result_sheet,
  result_is_ai_generated          = EXCLUDED.result_is_ai_generated,
  ai_confidence_score             = EXCLUDED.ai_confidence_score,
  document_captured_at            = COALESCE(EXCLUDED.document_captured_at, inec_polling_unit_results.document_captured_at),
  document_device_model           = COALESCE(EXCLUDED.document_device_model, inec_polling_unit_results.document_device_model),
  document_metadata               = COALESCE(EXCLUDED.document_metadata, inec_polling_unit_results.document_metadata),
  dispute_codes                   = EXCLUDED.dispute_codes,
  disputed_reason                 = EXCLUDED.disputed_reason,
  updated_at                      = NOW()
RETURNING *;

-- name: GetINECPollingUnitResultByElectionAndPU :one
SELECT *
FROM inec_polling_unit_results
WHERE election_id = $1 AND polling_unit_id = $2
LIMIT 1;

-- name: DeleteINECPollingUnitResultScoresByResultID :exec
DELETE FROM inec_polling_unit_result_scores
WHERE inec_result_id = $1;

-- name: UpsertINECPollingUnitResultScore :one
INSERT INTO inec_polling_unit_result_scores (
  inec_result_id,
  election_group_id,
  election_id,
  polling_unit_id,
  party_id,
  party_short_name,
  vote_count,
  outcome,
  agent_name,
  has_signature
) VALUES (
  sqlc.arg('inec_result_id'),
  sqlc.arg('election_group_id'),
  sqlc.arg('election_id'),
  sqlc.arg('polling_unit_id'),
  (SELECT id FROM parties WHERE UPPER(short_name) = UPPER(sqlc.arg('party_short_name')) LIMIT 1),
  UPPER(TRIM(sqlc.arg('party_short_name'))),
  sqlc.arg('vote_count'),
  sqlc.arg('outcome'),
  sqlc.narg('agent_name'),
  sqlc.arg('has_signature')
)
ON CONFLICT (inec_result_id, party_short_name) DO UPDATE SET
  party_id      = COALESCE(EXCLUDED.party_id, inec_polling_unit_result_scores.party_id),
  vote_count    = EXCLUDED.vote_count,
  outcome       = EXCLUDED.outcome,
  agent_name    = EXCLUDED.agent_name,
  has_signature = EXCLUDED.has_signature,
  updated_at    = NOW()
RETURNING *;

-- name: GetINECPollingUnitResultScoresByResultID :many
SELECT *
FROM inec_polling_unit_result_scores
WHERE inec_result_id = $1
ORDER BY party_short_name;

-- name: ListINECPollingUnitResults :many
SELECT
  r.id,
  r.election_group_id,
  r.election_id,
  r.polling_unit_id,
  r.state_id,
  r.senatorial_district_id,
  r.federal_constituency_id,
  r.state_constituency_id,
  r.lga_id,
  r.ward_id,
  r.registered_voters,
  r.accredited_voters,
  r.ballot_papers_issued,
  r.unused_ballot_papers,
  r.spoiled_ballot_papers,
  r.rejected_votes,
  r.valid_votes,
  r.used_ballot_papers,
  r.votes_cast,
  r.result_sheet_image_url,
  r.irev_document_url,
  r.serial_number,
  r.sheet_date,
  r.presiding_officer_name,
  r.has_presiding_officer_signature,
  r.status,
  r.is_valid_result_sheet,
  r.dispute_codes,
  r.disputed_reason,
  r.document_captured_at,
  r.document_device_model,
  r.document_metadata,
  r.created_at,
  r.updated_at,
  pu.name AS polling_unit_name,
  pu.pu_code AS polling_unit_code,
  pu.ward_name,
  COALESCE(w.mongo_id, '')::text AS inec_ward_id,
  pu.lga_name,
  COALESCE(l.mongo_id, '')::text AS inec_lga_id,
  pu.state_name,
  (fr.id IS NOT NULL)::boolean AS agent_uploaded,
  fr.result_status AS agent_result_status,
  fr.pu_outcome AS agent_pu_outcome,
  fr.matches_inec AS agent_matches_inec
FROM inec_polling_unit_results r
JOIN polling_units pu ON r.polling_unit_id = pu.id
LEFT JOIN lgas l ON pu.lga_id = l.id
LEFT JOIN wards w ON pu.ward_id = w.id
LEFT JOIN election_polling_unit_final_results fr
  ON fr.election_id = r.election_id
 AND fr.party_id = sqlc.arg('party_id')::smallint
 AND fr.polling_unit_id = r.polling_unit_id
WHERE r.election_id = sqlc.arg('election_id')
  AND (sqlc.narg('state_id')::smallint IS NULL OR r.state_id = sqlc.narg('state_id')::smallint)
  AND (COALESCE(array_length(sqlc.narg('lga_ids')::int[], 1), 0) = 0 OR r.lga_id = ANY(sqlc.narg('lga_ids')::int[]))
  AND (sqlc.narg('ward_id')::int IS NULL OR r.ward_id = sqlc.narg('ward_id')::int)
  AND (sqlc.narg('polling_unit_id')::int IS NULL OR r.polling_unit_id = sqlc.narg('polling_unit_id')::int)
  AND (COALESCE(array_length(sqlc.narg('statuses')::text[], 1), 0) = 0 OR r.status = ANY(sqlc.narg('statuses')::text[]))
  AND (sqlc.narg('dispute_code')::text IS NULL OR sqlc.narg('dispute_code')::text = ANY(r.dispute_codes))
  AND (sqlc.narg('cursor')::bigint IS NULL OR r.id < sqlc.narg('cursor')::bigint)
ORDER BY r.id DESC
LIMIT sqlc.arg('limit_val');

-- name: ListINECPollingUnitResultScoresByResultIDs :many
SELECT *
FROM inec_polling_unit_result_scores
WHERE inec_result_id = ANY(sqlc.arg('result_ids')::bigint[])
ORDER BY inec_result_id, vote_count DESC, party_short_name;

-- name: GetInecUploadSummaryCounts :one
SELECT
  COUNT(*)::bigint AS inec_uploaded_count,
  COUNT(*) FILTER (WHERE status = 'disputed')::bigint AS inec_flagged_count
FROM inec_polling_unit_results
WHERE election_id = sqlc.arg('election_id')
  AND (sqlc.narg('state_id')::smallint IS NULL OR state_id = sqlc.narg('state_id')::smallint)
  AND (COALESCE(array_length(sqlc.narg('lga_ids')::int[], 1), 0) = 0 OR lga_id = ANY(sqlc.narg('lga_ids')::int[]))
  AND (sqlc.narg('ward_id')::int IS NULL OR ward_id = sqlc.narg('ward_id')::int)
  AND (sqlc.narg('polling_unit_id')::int IS NULL OR polling_unit_id = sqlc.narg('polling_unit_id')::int);

-- name: CountINECPollingUnitResultsByDisputeCode :one
SELECT COUNT(*)::bigint
FROM inec_polling_unit_results
WHERE election_id = sqlc.arg('election_id')
  AND cardinality(dispute_codes) > 0
  AND sqlc.arg('dispute_code')::text = ANY(dispute_codes)
  AND (sqlc.narg('state_id')::smallint IS NULL OR state_id = sqlc.narg('state_id')::smallint)
  AND (COALESCE(array_length(sqlc.narg('lga_ids')::int[], 1), 0) = 0 OR lga_id = ANY(sqlc.narg('lga_ids')::int[]))
  AND (sqlc.narg('ward_id')::int IS NULL OR ward_id = sqlc.narg('ward_id')::int)
  AND (sqlc.narg('polling_unit_id')::int IS NULL OR polling_unit_id = sqlc.narg('polling_unit_id')::int)
  AND (COALESCE(array_length(sqlc.narg('statuses')::text[], 1), 0) = 0 OR status = ANY(sqlc.narg('statuses')::text[]));

-- name: ListPollingUnitsWithoutINECResults :many
SELECT
  pu.id,
  pu.name AS polling_unit_name,
  pu.pu_code AS polling_unit_code,
  pu.ward_id,
  pu.ward_name,
  COALESCE(w.mongo_id, '')::text AS inec_ward_id,
  pu.lga_id,
  pu.lga_name,
  COALESCE(l.mongo_id, '')::text AS inec_lga_id,
  pu.state_id,
  pu.state_name,
  (fr.id IS NOT NULL)::boolean AS agent_uploaded,
  fr.pu_outcome AS agent_pu_outcome,
  fr.result_status AS agent_result_status
FROM polling_units pu
LEFT JOIN lgas l ON pu.lga_id = l.id
LEFT JOIN wards w ON pu.ward_id = w.id
LEFT JOIN election_polling_unit_final_results fr
  ON fr.election_id = sqlc.arg('election_id')
 AND fr.party_id = sqlc.arg('party_id')
 AND fr.polling_unit_id = pu.id
WHERE pu.status = 'active'
  AND (sqlc.narg('state_id')::int IS NULL OR pu.state_id = sqlc.narg('state_id')::int)
  AND (sqlc.narg('senatorial_district_id')::int IS NULL OR pu.senatorial_district_id = sqlc.narg('senatorial_district_id')::int)
  AND (sqlc.narg('federal_constituency_id')::int IS NULL OR pu.federal_constituency_id = sqlc.narg('federal_constituency_id')::int)
  AND (sqlc.narg('state_constituency_id')::int IS NULL OR pu.state_constituency_id = sqlc.narg('state_constituency_id')::int)
  AND (COALESCE(array_length(sqlc.narg('lga_ids')::int[], 1), 0) = 0 OR pu.lga_id = ANY(sqlc.narg('lga_ids')::int[]))
  AND (sqlc.narg('lga_id')::int IS NULL OR pu.lga_id = sqlc.narg('lga_id')::int)
  AND (sqlc.narg('ward_id')::int IS NULL OR pu.ward_id = sqlc.narg('ward_id')::int)
  AND (sqlc.narg('polling_unit_id')::int IS NULL OR pu.id = sqlc.narg('polling_unit_id')::int)
  AND (sqlc.narg('cursor')::int IS NULL OR pu.id > sqlc.narg('cursor')::int)
  AND NOT EXISTS (
    SELECT 1
    FROM inec_polling_unit_results r
    WHERE r.election_id = sqlc.arg('election_id')
      AND r.polling_unit_id = pu.id
  )
ORDER BY pu.id ASC
LIMIT sqlc.arg('limit_val');

-- name: CountPollingUnitsWithoutINECResults :one
SELECT COUNT(*)::bigint
FROM polling_units pu
WHERE pu.status = 'active'
  AND (sqlc.narg('state_id')::int IS NULL OR pu.state_id = sqlc.narg('state_id')::int)
  AND (sqlc.narg('senatorial_district_id')::int IS NULL OR pu.senatorial_district_id = sqlc.narg('senatorial_district_id')::int)
  AND (sqlc.narg('federal_constituency_id')::int IS NULL OR pu.federal_constituency_id = sqlc.narg('federal_constituency_id')::int)
  AND (sqlc.narg('state_constituency_id')::int IS NULL OR pu.state_constituency_id = sqlc.narg('state_constituency_id')::int)
  AND (COALESCE(array_length(sqlc.narg('lga_ids')::int[], 1), 0) = 0 OR pu.lga_id = ANY(sqlc.narg('lga_ids')::int[]))
  AND (sqlc.narg('lga_id')::int IS NULL OR pu.lga_id = sqlc.narg('lga_id')::int)
  AND (sqlc.narg('ward_id')::int IS NULL OR pu.ward_id = sqlc.narg('ward_id')::int)
  AND (sqlc.narg('polling_unit_id')::int IS NULL OR pu.id = sqlc.narg('polling_unit_id')::int)
  AND NOT EXISTS (
    SELECT 1
    FROM inec_polling_unit_results r
    WHERE r.election_id = sqlc.arg('election_id')
      AND r.polling_unit_id = pu.id
  );

-- name: GetINECPartyVoteTotals :many
SELECT
  UPPER(TRIM(s.party_short_name))::text AS party_short_name,
  SUM(s.vote_count)::bigint AS total_votes
FROM inec_polling_unit_result_scores s
JOIN inec_polling_unit_results r ON s.inec_result_id = r.id
WHERE r.election_id = sqlc.arg('election_id')
  AND (sqlc.narg('state_id')::smallint IS NULL OR r.state_id = sqlc.narg('state_id')::smallint)
  AND (sqlc.narg('senatorial_district_id')::int IS NULL OR r.senatorial_district_id = sqlc.narg('senatorial_district_id')::int)
  AND (sqlc.narg('federal_constituency_id')::int IS NULL OR r.federal_constituency_id = sqlc.narg('federal_constituency_id')::int)
  AND (sqlc.narg('state_constituency_id')::int IS NULL OR r.state_constituency_id = sqlc.narg('state_constituency_id')::int)
  AND (COALESCE(array_length(sqlc.narg('lga_ids')::int[], 1), 0) = 0 OR r.lga_id = ANY(sqlc.narg('lga_ids')::int[]))
  AND (sqlc.narg('ward_id')::int IS NULL OR r.ward_id = sqlc.narg('ward_id')::int)
  AND (sqlc.narg('polling_unit_id')::int IS NULL OR r.polling_unit_id = sqlc.narg('polling_unit_id')::int)
GROUP BY UPPER(TRIM(s.party_short_name))
ORDER BY total_votes DESC, party_short_name ASC
LIMIT sqlc.arg('limit_val');
