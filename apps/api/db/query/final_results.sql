-- name: UpsertPollingUnitFinalResult :one
INSERT INTO election_polling_unit_final_results (
  election_id,
  election_group_id,
  party_id,
  polling_unit_id,
  state_id,
  senatorial_district_id,
  federal_constituency_id,
  state_constituency_id,
  lga_id,
  ward_id,
  polling_unit_result_id,
  accredited_voters,
  votes_cast,
  valid_votes,
  rejected_votes,
  candidate_results,
  matching_submissions_count,
  total_submissions_count,
  registered_voters,
  ballot_papers_issued,
  unused_ballot_papers,
  spoiled_ballot_papers,
  used_ballot_papers,
  matches_inec,
  inec_mismatch_codes,
  inec_mismatch_reasons,
  all_agents_matched,
  result_status,
  dispute_codes,
  disputed_reason,
  pu_outcome,
  disruption_code
) VALUES (
  $1, $2, sqlc.narg('party_id'), $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, COALESCE(sqlc.narg('inec_mismatch_codes')::text[], '{}'), COALESCE(sqlc.narg('inec_mismatch_reasons')::text[], '{}'), sqlc.narg('all_agents_matched'), COALESCE(NULLIF(sqlc.narg('result_status')::varchar(30), ''), 'ai_verified'), COALESCE(sqlc.narg('dispute_codes')::text[], '{}'), sqlc.narg('disputed_reason'), COALESCE(NULLIF(sqlc.narg('pu_outcome')::varchar(30), ''), 'concluded'), sqlc.narg('disruption_code')
)
ON CONFLICT (election_id, party_id, polling_unit_id)
DO UPDATE SET
  state_id = EXCLUDED.state_id,
  senatorial_district_id = EXCLUDED.senatorial_district_id,
  federal_constituency_id = EXCLUDED.federal_constituency_id,
  state_constituency_id = EXCLUDED.state_constituency_id,
  lga_id = EXCLUDED.lga_id,
  ward_id = EXCLUDED.ward_id,
  polling_unit_result_id = EXCLUDED.polling_unit_result_id,
  accredited_voters = EXCLUDED.accredited_voters,
  votes_cast = EXCLUDED.votes_cast,
  valid_votes = EXCLUDED.valid_votes,
  rejected_votes = EXCLUDED.rejected_votes,
  candidate_results = EXCLUDED.candidate_results,
  matching_submissions_count = EXCLUDED.matching_submissions_count,
  total_submissions_count = EXCLUDED.total_submissions_count,
  registered_voters = EXCLUDED.registered_voters,
  ballot_papers_issued = EXCLUDED.ballot_papers_issued,
  unused_ballot_papers = EXCLUDED.unused_ballot_papers,
  spoiled_ballot_papers = EXCLUDED.spoiled_ballot_papers,
  used_ballot_papers = EXCLUDED.used_ballot_papers,
  matches_inec = EXCLUDED.matches_inec,
  inec_mismatch_codes = EXCLUDED.inec_mismatch_codes,
  inec_mismatch_reasons = EXCLUDED.inec_mismatch_reasons,
  all_agents_matched = EXCLUDED.all_agents_matched,
  result_status = EXCLUDED.result_status,
  dispute_codes = EXCLUDED.dispute_codes,
  disputed_reason = EXCLUDED.disputed_reason,
  pu_outcome = EXCLUDED.pu_outcome,
  disruption_code = EXCLUDED.disruption_code,
  updated_at = NOW()
RETURNING *;

-- name: GetPollingUnitFinalResult :one
SELECT * FROM election_polling_unit_final_results
WHERE election_id = $1 AND polling_unit_id = $2;

-- name: ListPollingUnitFinalResults :many
SELECT 
  fr.id,
  fr.election_id,
  fr.election_group_id,
  fr.polling_unit_id,
  pu.name AS polling_unit_name,
  fr.state_id,
  s.name AS state_name,
  fr.lga_id,
  l.name AS lga_name,
  fr.ward_id,
  fr.senatorial_district_id,
  fr.federal_constituency_id,
  fr.state_constituency_id,
  fr.polling_unit_result_id,
  r.result_sheet_image_url,
  r.result_sheet_video_url,
  fr.accredited_voters,
  fr.votes_cast,
  fr.valid_votes,
  fr.rejected_votes,
  fr.candidate_results,
  fr.created_at,
  u.first_name AS uploader_first_name,
  u.last_name AS uploader_last_name,
  u.avatar AS uploader_avatar
FROM election_polling_unit_final_results fr
JOIN polling_units pu ON fr.polling_unit_id = pu.id
LEFT JOIN c_states s ON fr.state_id = s.id
LEFT JOIN lgas l ON fr.lga_id = l.id
LEFT JOIN polling_unit_results r ON fr.polling_unit_result_id = r.id
LEFT JOIN users u ON r.submitted_by = u.id
WHERE
  (sqlc.narg('election_group_id')::int IS NULL OR fr.election_group_id = sqlc.narg('election_group_id'))
  AND (sqlc.narg('state_id')::smallint IS NULL OR fr.state_id = sqlc.narg('state_id'))
  AND (sqlc.narg('senatorial_district_id')::int IS NULL OR fr.senatorial_district_id = sqlc.narg('senatorial_district_id'))
  AND (sqlc.narg('federal_constituency_id')::int IS NULL OR fr.federal_constituency_id = sqlc.narg('federal_constituency_id'))
  AND (sqlc.narg('state_constituency_id')::int IS NULL OR fr.state_constituency_id = sqlc.narg('state_constituency_id'))
  AND (sqlc.narg('lga_id')::int IS NULL OR fr.lga_id = sqlc.narg('lga_id'))
  AND (sqlc.narg('ward_id')::int IS NULL OR fr.ward_id = sqlc.narg('ward_id'))
  AND (sqlc.narg('has_media')::boolean IS NULL OR (sqlc.narg('has_media') = true AND r.result_sheet_image_url IS NOT NULL) OR (sqlc.narg('has_media') = false))
  AND fr.id < sqlc.arg('cursor')::bigint
ORDER BY fr.id DESC
LIMIT sqlc.arg('limit')::int;

-- name: GetPartyResultUploadSummaryCounts :one
SELECT
  COUNT(*)::bigint AS uploaded_count,
  COUNT(*) FILTER (WHERE pu_outcome = 'disrupted')::bigint AS disrupted_count,
  COUNT(*) FILTER (WHERE matches_inec = FALSE)::bigint AS inec_mismatch_count,
  COUNT(*) FILTER (WHERE result_status = 'disputed')::bigint AS agents_flagged_count,
  COUNT(*) FILTER (WHERE pu_outcome = 'disrupted' AND matches_inec IS NOT NULL)::bigint AS disrupted_inec_uploaded_count
FROM election_polling_unit_final_results
WHERE election_id = sqlc.arg('election_id')
  AND party_id = sqlc.arg('party_id')
  AND (sqlc.narg('state_id')::smallint IS NULL OR state_id = sqlc.narg('state_id')::smallint)
  AND (COALESCE(array_length(sqlc.narg('lga_ids')::int[], 1), 0) = 0 OR lga_id = ANY(sqlc.narg('lga_ids')::int[]))
  AND (sqlc.narg('ward_id')::int IS NULL OR ward_id = sqlc.narg('ward_id')::int)
  AND (sqlc.narg('polling_unit_id')::int IS NULL OR polling_unit_id = sqlc.narg('polling_unit_id')::int);

-- name: ListControlCenterFinalResults :many
SELECT
  fr.id,
  fr.election_group_id,
  fr.election_id,
  fr.party_id,
  fr.polling_unit_id,
  fr.state_id,
  fr.lga_id,
  fr.ward_id,
  fr.polling_unit_result_id,
  fr.registered_voters,
  fr.accredited_voters,
  COALESCE(r.ballot_papers_issued, 0)::int AS ballot_papers_issued,
  COALESCE(r.unused_ballot_papers, 0)::int AS unused_ballot_papers,
  COALESCE(r.spoiled_ballot_papers, 0)::int AS spoiled_ballot_papers,
  fr.votes_cast,
  fr.valid_votes,
  fr.rejected_votes,
  COALESCE(r.used_ballot_papers, 0)::int AS used_ballot_papers,
  fr.candidate_results,
  fr.matches_inec,
  fr.pu_outcome,
  fr.disruption_code,
  fr.result_status,
  fr.dispute_codes,
  fr.disputed_reason,
  fr.created_at,
  fr.updated_at,
  COALESCE(r.result_sheet_image_url, '')::text AS result_sheet_image_url,
  COALESCE(r.result_sheet_video_url, '')::text AS result_sheet_video_url,
  COALESCE(r.serial_number, '')::text AS serial_number,
  r.sheet_date,
  COALESCE(r.presiding_officer_name, '')::text AS presiding_officer_name,
  COALESCE(r.has_presiding_officer_signature, false)::boolean AS has_presiding_officer_signature,
  COALESCE(r.status, '')::text AS status,
  pu.name AS polling_unit_name,
  pu.pu_code AS polling_unit_code,
  pu.ward_name,
  COALESCE(w.mongo_id, '')::text AS inec_ward_id,
  pu.lga_name,
  COALESCE(l.mongo_id, '')::text AS inec_lga_id,
  pu.state_name
FROM election_polling_unit_final_results fr
JOIN polling_units pu ON fr.polling_unit_id = pu.id
LEFT JOIN lgas l ON fr.lga_id = l.id
LEFT JOIN wards w ON fr.ward_id = w.id
LEFT JOIN polling_unit_results r ON fr.polling_unit_result_id = r.id
WHERE fr.election_id = sqlc.arg('election_id')
  AND fr.party_id = sqlc.arg('party_id')
  AND (sqlc.narg('state_id')::smallint IS NULL OR fr.state_id = sqlc.narg('state_id')::smallint)
  AND (COALESCE(array_length(sqlc.narg('lga_ids')::int[], 1), 0) = 0 OR fr.lga_id = ANY(sqlc.narg('lga_ids')::int[]))
  AND (sqlc.narg('ward_id')::int IS NULL OR fr.ward_id = sqlc.narg('ward_id')::int)
  AND (sqlc.narg('polling_unit_id')::int IS NULL OR fr.polling_unit_id = sqlc.narg('polling_unit_id')::int)
  AND (sqlc.narg('matches_inec')::boolean IS NULL OR fr.matches_inec = sqlc.narg('matches_inec')::boolean)
  AND (sqlc.narg('result_status')::text IS NULL OR fr.result_status = sqlc.narg('result_status')::text)
  AND (sqlc.narg('pu_outcome')::text IS NULL OR fr.pu_outcome = sqlc.narg('pu_outcome')::text)
  AND (sqlc.narg('cursor')::bigint IS NULL OR fr.id < sqlc.narg('cursor')::bigint)
ORDER BY fr.id DESC
LIMIT sqlc.arg('limit_val');

-- name: ListPollingUnitsAgentsNotUploaded :many
SELECT
  pua.id,
  pua.polling_unit_id,
  pu.name AS polling_unit_name,
  pu.pu_code AS polling_unit_code,
  pu.ward_id,
  pu.ward_name,
  pu.lga_id,
  pu.lga_name,
  pu.state_id,
  pu.state_name,
  EXISTS (
    SELECT 1
    FROM inec_polling_unit_results ir
    WHERE ir.election_id = sqlc.arg('election_id')
      AND ir.polling_unit_id = pua.polling_unit_id
  ) AS inec_uploaded
FROM polling_unit_assignments pua
JOIN polling_units pu ON pua.polling_unit_id = pu.id
WHERE pua.election_group_id = sqlc.arg('election_group_id')
  AND pua.party_id = sqlc.arg('party_id')
  AND (sqlc.narg('state_id')::smallint IS NULL OR pua.state_id = sqlc.narg('state_id')::smallint)
  AND (sqlc.narg('senatorial_district_id')::int IS NULL OR pu.senatorial_district_id = sqlc.narg('senatorial_district_id')::int)
  AND (sqlc.narg('federal_constituency_id')::int IS NULL OR pu.federal_constituency_id = sqlc.narg('federal_constituency_id')::int)
  AND (sqlc.narg('state_constituency_id')::int IS NULL OR pu.state_constituency_id = sqlc.narg('state_constituency_id')::int)
  AND (COALESCE(array_length(sqlc.narg('lga_ids')::int[], 1), 0) = 0 OR pua.lga_id = ANY(sqlc.narg('lga_ids')::int[]))
  AND (sqlc.narg('lga_id')::int IS NULL OR pua.lga_id = sqlc.narg('lga_id')::int)
  AND (sqlc.narg('ward_id')::int IS NULL OR pua.ward_id = sqlc.narg('ward_id')::int)
  AND (sqlc.narg('polling_unit_id')::int IS NULL OR pua.polling_unit_id = sqlc.narg('polling_unit_id')::int)
  AND (sqlc.narg('cursor')::bigint IS NULL OR pua.id > sqlc.narg('cursor')::bigint)
  AND NOT EXISTS (
    SELECT 1
    FROM election_polling_unit_final_results fr
    WHERE fr.election_id = sqlc.arg('election_id')
      AND fr.party_id = sqlc.arg('party_id')
      AND fr.polling_unit_id = pua.polling_unit_id
  )
ORDER BY pua.id ASC
LIMIT sqlc.arg('limit_val');

-- name: CountPollingUnitsAgentsNotUploaded :one
SELECT COUNT(*)::bigint
FROM polling_unit_assignments pua
JOIN polling_units pu ON pua.polling_unit_id = pu.id
WHERE pua.election_group_id = sqlc.arg('election_group_id')
  AND pua.party_id = sqlc.arg('party_id')
  AND (sqlc.narg('state_id')::smallint IS NULL OR pua.state_id = sqlc.narg('state_id')::smallint)
  AND (sqlc.narg('senatorial_district_id')::int IS NULL OR pu.senatorial_district_id = sqlc.narg('senatorial_district_id')::int)
  AND (sqlc.narg('federal_constituency_id')::int IS NULL OR pu.federal_constituency_id = sqlc.narg('federal_constituency_id')::int)
  AND (sqlc.narg('state_constituency_id')::int IS NULL OR pu.state_constituency_id = sqlc.narg('state_constituency_id')::int)
  AND (COALESCE(array_length(sqlc.narg('lga_ids')::int[], 1), 0) = 0 OR pua.lga_id = ANY(sqlc.narg('lga_ids')::int[]))
  AND (sqlc.narg('lga_id')::int IS NULL OR pua.lga_id = sqlc.narg('lga_id')::int)
  AND (sqlc.narg('ward_id')::int IS NULL OR pua.ward_id = sqlc.narg('ward_id')::int)
  AND (sqlc.narg('polling_unit_id')::int IS NULL OR pua.polling_unit_id = sqlc.narg('polling_unit_id')::int)
  AND NOT EXISTS (
    SELECT 1
    FROM election_polling_unit_final_results fr
    WHERE fr.election_id = sqlc.arg('election_id')
      AND fr.party_id = sqlc.arg('party_id')
      AND fr.polling_unit_id = pua.polling_unit_id
  );

-- name: ListControlCenterPUAgentsWithSubmissions :many
SELECT
  pua.id AS assignment_id,
  pua.user_id,
  u.first_name,
  u.last_name,
  COALESCE(u.username, '')::text AS username,
  COALESCE(u.avatar, '')::text AS avatar,
  COALESCE(u.phone, '')::text AS phone,
  COALESCE(
    ARRAY(
      SELECT upn.phone::text
      FROM users_phone_numbers upn
      WHERE upn.user_id = u.id AND upn.is_active = TRUE
      ORDER BY upn.is_default DESC, upn.id ASC
    ),
    '{}'::text[]
  )::text[] AS phones,
  r.id AS polling_unit_result_id,
  COALESCE(r.result_sheet_image_url, '')::text AS result_sheet_image_url,
  COALESCE(r.result_sheet_video_url, '')::text AS result_sheet_video_url,
  COALESCE(r.status, '')::text AS status,
  COALESCE(r.pu_outcome, '')::text AS pu_outcome,
  r.created_at AS submitted_at,
  r.image_captured_at,
  r.image_device_model,
  r.image_metadata,
  r.video_captured_at,
  r.video_device_model,
  r.video_metadata
FROM polling_unit_assignments pua
JOIN users u ON pua.user_id = u.id
LEFT JOIN polling_unit_results r
  ON r.election_id = sqlc.arg('election_id')
  AND r.party_id = pua.party_id
  AND r.polling_unit_id = pua.polling_unit_id
  AND r.submitted_by = pua.user_id
WHERE pua.election_group_id = sqlc.arg('election_group_id')
  AND pua.party_id = sqlc.arg('party_id')
  AND pua.polling_unit_id = sqlc.arg('polling_unit_id')
ORDER BY r.id IS NULL ASC, pua.id ASC;

-- name: GetControlCenterPUFinalResult :one
SELECT
  fr.id,
  fr.polling_unit_result_id,
  fr.registered_voters,
  fr.accredited_voters,
  COALESCE(r.ballot_papers_issued, 0)::int AS ballot_papers_issued,
  COALESCE(r.unused_ballot_papers, 0)::int AS unused_ballot_papers,
  COALESCE(r.spoiled_ballot_papers, 0)::int AS spoiled_ballot_papers,
  fr.votes_cast,
  fr.valid_votes,
  fr.rejected_votes,
  COALESCE(r.used_ballot_papers, 0)::int AS used_ballot_papers,
  fr.candidate_results,
  fr.matching_submissions_count,
  fr.total_submissions_count,
  fr.matches_inec,
  fr.inec_mismatch_codes,
  fr.inec_mismatch_reasons,
  fr.all_agents_matched,
  fr.pu_outcome,
  fr.disruption_code,
  COALESCE(r.result_sheet_image_url, '')::text AS result_sheet_image_url,
  COALESCE(r.result_sheet_video_url, '')::text AS result_sheet_video_url,
  COALESCE(r.serial_number, '')::text AS serial_number,
  r.sheet_date,
  COALESCE(r.presiding_officer_name, '')::text AS presiding_officer_name,
  COALESCE(r.has_presiding_officer_signature, false)::boolean AS has_presiding_officer_signature,
  COALESCE(r.status, '')::text AS status,
  r.image_captured_at,
  r.image_device_model,
  r.image_metadata,
  r.video_captured_at,
  r.video_device_model,
  r.video_metadata
FROM election_polling_unit_final_results fr
LEFT JOIN polling_unit_results r ON fr.polling_unit_result_id = r.id
WHERE fr.election_id = sqlc.arg('election_id')
  AND fr.party_id = sqlc.arg('party_id')
  AND fr.polling_unit_id = sqlc.arg('polling_unit_id')
LIMIT 1;

-- name: ListControlCenterPUAgents :many
SELECT
  pua.id AS assignment_id,
  pua.user_id,
  u.first_name,
  u.last_name,
  COALESCE(u.username, '')::text AS username,
  COALESCE(u.avatar, '')::text AS avatar,
  COALESCE(u.phone, '')::text AS phone
FROM polling_unit_assignments pua
JOIN users u ON pua.user_id = u.id
WHERE pua.election_group_id = sqlc.arg('election_group_id')
  AND pua.party_id = sqlc.arg('party_id')
  AND pua.polling_unit_id = sqlc.arg('polling_unit_id')
ORDER BY pua.id ASC;

-- name: ListControlCenterWardSupervisorsByPU :many
SELECT
  wes.id AS assignment_id,
  wes.user_id,
  u.first_name,
  u.last_name,
  COALESCE(u.username, '')::text AS username,
  COALESCE(u.avatar, '')::text AS avatar,
  COALESCE(u.phone, '')::text AS phone
FROM ward_election_supervisors wes
JOIN users u ON wes.user_id = u.id
JOIN polling_units pu ON pu.id = sqlc.arg('polling_unit_id')
WHERE wes.election_group_id = sqlc.arg('election_group_id')
  AND wes.party_id = sqlc.arg('party_id')
  AND wes.ward_id = pu.ward_id
ORDER BY wes.id ASC;

-- name: GetAgentPartyVoteTotals :many
SELECT
  UPPER(TRIM(s.party_short_name))::text AS party_short_name,
  SUM(s.vote_count)::bigint AS total_votes
FROM election_polling_unit_final_results fr
JOIN polling_unit_result_scores s ON s.result_id = fr.polling_unit_result_id
WHERE fr.election_id = sqlc.arg('election_id')
  AND fr.party_id = sqlc.arg('party_id')
  AND (sqlc.narg('state_id')::smallint IS NULL OR fr.state_id = sqlc.narg('state_id')::smallint)
  AND (sqlc.narg('senatorial_district_id')::int IS NULL OR fr.senatorial_district_id = sqlc.narg('senatorial_district_id')::int)
  AND (sqlc.narg('federal_constituency_id')::int IS NULL OR fr.federal_constituency_id = sqlc.narg('federal_constituency_id')::int)
  AND (sqlc.narg('state_constituency_id')::int IS NULL OR fr.state_constituency_id = sqlc.narg('state_constituency_id')::int)
  AND (COALESCE(array_length(sqlc.narg('lga_ids')::int[], 1), 0) = 0 OR fr.lga_id = ANY(sqlc.narg('lga_ids')::int[]))
  AND (sqlc.narg('ward_id')::int IS NULL OR fr.ward_id = sqlc.narg('ward_id')::int)
  AND (sqlc.narg('polling_unit_id')::int IS NULL OR fr.polling_unit_id = sqlc.narg('polling_unit_id')::int)
GROUP BY UPPER(TRIM(s.party_short_name))
ORDER BY total_votes DESC, party_short_name ASC
LIMIT sqlc.arg('limit_val');
