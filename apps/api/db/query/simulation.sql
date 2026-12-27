-- name: GetSimulationScopeStats :one
SELECT
  (
    SELECT COUNT(*)::bigint
    FROM polling_unit_assignments pua
    WHERE pua.election_group_id = sqlc.arg('election_group_id')
      AND pua.party_id = sqlc.arg('party_id')
  ) AS assigned_agents,
  (
    COALESCE((
      SELECT COUNT(*)::bigint
      FROM ward_election_supervisors wes
      WHERE wes.election_group_id = sqlc.arg('election_group_id')
        AND wes.party_id = sqlc.arg('party_id')
    ), 0) + COALESCE((
      SELECT COUNT(*)::bigint
      FROM lga_election_supervisors les
      WHERE les.election_group_id = sqlc.arg('election_group_id')
        AND les.party_id = sqlc.arg('party_id')
    ), 0) + COALESCE((
      SELECT COUNT(*)::bigint
      FROM state_election_supervisors ses
      WHERE ses.election_group_id = sqlc.arg('election_group_id')
        AND ses.party_id = sqlc.arg('party_id')
    ), 0)
  )::bigint AS assigned_supervisors,
  (
    SELECT COUNT(*)::bigint
    FROM simulation_script_runs ssr
    WHERE ssr.election_group_id = sqlc.arg('election_group_id')
      AND ssr.party_id = sqlc.arg('party_id')
  ) AS simulated_units,
  (
    SELECT COUNT(*)::bigint
    FROM polling_unit_updates puu
    WHERE puu.election_group_id = sqlc.arg('election_group_id')
      AND puu.party_id = sqlc.arg('party_id')
  ) AS existing_updates;

-- name: ListSimulationAgentsByScope :many
SELECT
  pua.id AS assignment_id,
  pua.election_group_id,
  pua.party_id,
  pua.user_id,
  pua.state_id,
  pua.lga_id,
  pua.ward_id,
  pua.polling_unit_id,
  pu.senatorial_district_id,
  pu.federal_constituency_id,
  pu.state_constituency_id,
  COALESCE(pu.pu_code, pu.code, '')::varchar AS pu_code,
  pu.name AS pu_name,
  pu.ward_name,
  pu.lga_name,
  pu.state_name,
  pu.latitude,
  pu.longitude
FROM polling_unit_assignments pua
JOIN polling_units pu ON pu.id = pua.polling_unit_id
WHERE pua.election_group_id = sqlc.arg('election_group_id')
  AND pua.party_id = sqlc.arg('party_id')
  AND NOT EXISTS (
    SELECT 1 FROM simulation_script_runs ssr
    WHERE ssr.election_group_id = pua.election_group_id
      AND ssr.user_id = pua.user_id
      AND ssr.role_type = 'polling_agent'
  )
ORDER BY pua.state_id, pua.id;

-- name: ListSimulationSupervisorsByScope :many
SELECT
  'ward_election_supervisor'::varchar AS role_type,
  wes.election_group_id,
  wes.party_id,
  wes.user_id,
  wes.state_id,
  wes.lga_id::int AS lga_id,
  wes.ward_id::int AS ward_id,
  w.senatorial_district_id,
  w.federal_constituency_id,
  w.state_constituency_id,
  w.name::varchar AS area_name,
  w.name::varchar AS ward_name,
  l.name::varchar AS lga_name,
  s.name::varchar AS state_name,
  'Ward'::varchar AS tier,
  'EC8B'::varchar AS form_name
FROM ward_election_supervisors wes
JOIN wards w ON w.id = wes.ward_id
JOIN lgas l ON l.id = wes.lga_id
JOIN c_states s ON s.id = wes.state_id
WHERE wes.election_group_id = sqlc.arg('election_group_id')
  AND wes.party_id = sqlc.arg('party_id')
  AND NOT EXISTS (
    SELECT 1 FROM simulation_script_runs ssr
    WHERE ssr.election_group_id = wes.election_group_id
      AND ssr.user_id = wes.user_id
      AND ssr.role_type = 'ward_election_supervisor'
  )

UNION ALL

SELECT
  'lga_election_supervisor'::varchar AS role_type,
  les.election_group_id,
  les.party_id,
  les.user_id,
  les.state_id,
  les.lga_id::int AS lga_id,
  0::int AS ward_id,
  l.senatorial_district_id,
  l.federal_constituency_id,
  NULL::int AS state_constituency_id,
  l.name::varchar AS area_name,
  ''::varchar AS ward_name,
  l.name::varchar AS lga_name,
  s.name::varchar AS state_name,
  'LGA'::varchar AS tier,
  'EC8C'::varchar AS form_name
FROM lga_election_supervisors les
JOIN lgas l ON l.id = les.lga_id
JOIN c_states s ON s.id = les.state_id
WHERE les.election_group_id = sqlc.arg('election_group_id')
  AND les.party_id = sqlc.arg('party_id')
  AND NOT EXISTS (
    SELECT 1 FROM simulation_script_runs ssr
    WHERE ssr.election_group_id = les.election_group_id
      AND ssr.user_id = les.user_id
      AND ssr.role_type = 'lga_election_supervisor'
  )

UNION ALL

SELECT
  'state_election_supervisor'::varchar AS role_type,
  ses.election_group_id,
  ses.party_id,
  ses.user_id,
  ses.state_id,
  0::int AS lga_id,
  0::int AS ward_id,
  NULL::int AS senatorial_district_id,
  NULL::int AS federal_constituency_id,
  NULL::int AS state_constituency_id,
  s.name::varchar AS area_name,
  ''::varchar AS ward_name,
  ''::varchar AS lga_name,
  s.name::varchar AS state_name,
  'State'::varchar AS tier,
  'EC8D/EC8E'::varchar AS form_name
FROM state_election_supervisors ses
JOIN c_states s ON s.id = ses.state_id
WHERE ses.election_group_id = sqlc.arg('election_group_id')
  AND ses.party_id = sqlc.arg('party_id')
  AND NOT EXISTS (
    SELECT 1 FROM simulation_script_runs ssr
    WHERE ssr.election_group_id = ses.election_group_id
      AND ssr.user_id = ses.user_id
      AND ssr.role_type = 'state_election_supervisor'
  )
ORDER BY state_id, role_type, user_id;

-- name: ListSimulationAssetFoldersByPrefix :many
SELECT id, r2_prefix
FROM asset_folders
WHERE r2_prefix LIKE sqlc.arg('prefix')::text
ORDER BY r2_prefix ASC;

-- name: ListSimulationMediaAssetsByFolderIDs :many
SELECT id, folder_id, public_url, file_type, duration_seconds, file_size_bytes
FROM media_assets
WHERE folder_id = ANY(sqlc.arg('folder_ids')::int[]);

-- name: GetResultsSimulationStats :one
SELECT
  (
    SELECT COUNT(*)::bigint
    FROM polling_unit_assignments pua
    JOIN polling_units pu ON pu.id = pua.polling_unit_id
    WHERE pua.election_group_id = sqlc.arg('election_group_id')
      AND pua.party_id = sqlc.arg('party_id')
      AND (COALESCE(array_length(sqlc.narg('state_ids')::smallint[], 1), 0) = 0 OR pua.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
      AND (sqlc.narg('election_state_id')::smallint IS NULL OR pua.state_id = sqlc.narg('election_state_id')::smallint)
      AND (sqlc.narg('senatorial_district_id')::int IS NULL OR pu.senatorial_district_id = sqlc.narg('senatorial_district_id')::int)
      AND (sqlc.narg('federal_constituency_id')::int IS NULL OR pu.federal_constituency_id = sqlc.narg('federal_constituency_id')::int)
      AND (sqlc.narg('state_constituency_id')::int IS NULL OR pu.state_constituency_id = sqlc.narg('state_constituency_id')::int)
      AND (sqlc.narg('lga_id')::int IS NULL OR pua.lga_id = sqlc.narg('lga_id')::int)
      AND (sqlc.narg('ward_id')::int IS NULL OR pua.ward_id = sqlc.narg('ward_id')::int)
  ) AS assigned_agents,
  (
    SELECT COUNT(*)::bigint
    FROM polling_unit_results r
    WHERE r.election_id = sqlc.arg('election_id')
      AND r.party_id = sqlc.arg('party_id')
      AND (COALESCE(array_length(sqlc.narg('state_ids')::smallint[], 1), 0) = 0 OR r.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
  ) AS existing_agent_results,
  (
    SELECT COUNT(*)::bigint
    FROM election_polling_unit_final_results fr
    WHERE fr.election_id = sqlc.arg('election_id')
      AND fr.party_id = sqlc.arg('party_id')
      AND (COALESCE(array_length(sqlc.narg('state_ids')::smallint[], 1), 0) = 0 OR fr.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
  ) AS existing_final_results,
  (
    SELECT COUNT(*)::bigint
    FROM inec_polling_unit_results ir
    WHERE ir.election_id = sqlc.arg('election_id')
      AND (COALESCE(array_length(sqlc.narg('state_ids')::smallint[], 1), 0) = 0 OR ir.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
  ) AS existing_inec_results;

-- name: ListSimulationResultAgentsByElectionScope :many
SELECT
  pua.id AS assignment_id,
  pua.user_id,
  pua.polling_unit_id,
  pua.state_id,
  pua.lga_id,
  pua.ward_id,
  pu.senatorial_district_id,
  pu.federal_constituency_id,
  pu.state_constituency_id,
  COALESCE(NULLIF(TRIM(u.full_name), ''), TRIM(u.first_name || ' ' || u.last_name), 'Party Agent')::text AS agent_name,
  pu.state_name,
  pu.lga_name,
  pu.ward_name,
  pu.name AS pu_name
FROM polling_unit_assignments pua
JOIN polling_units pu ON pu.id = pua.polling_unit_id
JOIN users u ON u.id = pua.user_id
WHERE pua.election_group_id = sqlc.arg('election_group_id')
  AND pua.party_id = sqlc.arg('party_id')
  AND (COALESCE(array_length(sqlc.narg('state_ids')::smallint[], 1), 0) = 0 OR pua.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
  AND (sqlc.narg('election_state_id')::smallint IS NULL OR pua.state_id = sqlc.narg('election_state_id')::smallint)
  AND (sqlc.narg('senatorial_district_id')::int IS NULL OR pu.senatorial_district_id = sqlc.narg('senatorial_district_id')::int)
  AND (sqlc.narg('federal_constituency_id')::int IS NULL OR pu.federal_constituency_id = sqlc.narg('federal_constituency_id')::int)
  AND (sqlc.narg('state_constituency_id')::int IS NULL OR pu.state_constituency_id = sqlc.narg('state_constituency_id')::int)
  AND (sqlc.narg('lga_id')::int IS NULL OR pua.lga_id = sqlc.narg('lga_id')::int)
  AND (sqlc.narg('ward_id')::int IS NULL OR pua.ward_id = sqlc.narg('ward_id')::int)
  AND NOT EXISTS (
    SELECT 1 FROM polling_unit_results r
    WHERE r.election_id = sqlc.arg('election_id')
      AND r.party_id = pua.party_id
      AND r.polling_unit_id = pua.polling_unit_id
  )
ORDER BY pua.state_id, pua.lga_id, pua.id;

-- name: ResetSimulatedPollingUnitResults :execrows
DELETE FROM polling_unit_results
WHERE election_id = sqlc.arg('election_id')
  AND party_id = sqlc.arg('party_id')
  AND (COALESCE(array_length(sqlc.narg('state_ids')::smallint[], 1), 0) = 0 OR state_id = ANY(sqlc.narg('state_ids')::smallint[]));

-- name: ResetSimulatedFinalResults :execrows
DELETE FROM election_polling_unit_final_results
WHERE election_id = sqlc.arg('election_id')
  AND party_id = sqlc.arg('party_id')
  AND (COALESCE(array_length(sqlc.narg('state_ids')::smallint[], 1), 0) = 0 OR state_id = ANY(sqlc.narg('state_ids')::smallint[]));

-- name: ResetSimulatedInecResults :execrows
DELETE FROM inec_polling_unit_results
WHERE election_id = sqlc.arg('election_id')
  AND (COALESCE(array_length(sqlc.narg('state_ids')::smallint[], 1), 0) = 0 OR state_id = ANY(sqlc.narg('state_ids')::smallint[]));

-- name: ResetSimulatedCollationResults :execrows
DELETE FROM collation_results
WHERE election_id = sqlc.arg('election_id')
  AND party_id = sqlc.arg('party_id')
  AND (COALESCE(array_length(sqlc.narg('state_ids')::smallint[], 1), 0) = 0 OR state_id = ANY(sqlc.narg('state_ids')::smallint[]));

-- name: ResetElectionRollupDirtyQueue :execrows
DELETE FROM election_rollup_dirty_queue
WHERE election_id = sqlc.arg('election_id')
  AND (party_id = sqlc.arg('party_id') OR source = 'inec')
  AND (COALESCE(array_length(sqlc.narg('state_ids')::smallint[], 1), 0) = 0 OR state_id = ANY(sqlc.narg('state_ids')::smallint[]));

-- name: ResetINECResultGrabberLogs :execrows
DELETE FROM inec_result_grabber_logs
WHERE election_id = sqlc.arg('election_id');

-- name: ResetINECResultGrabberStatus :exec
UPDATE inec_result_grabber
SET sync_status = 'pending',
    sync_error_message = NULL,
    updated_at = NOW()
WHERE election_id = sqlc.arg('election_id');
