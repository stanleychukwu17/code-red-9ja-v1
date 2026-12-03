-- name: GetElectionGroupDate :one
SELECT id, name, election_date
FROM election_groups
WHERE id = $1;

-- name: GetSimulationScopeStats :one
SELECT
  (
    SELECT COUNT(*)::bigint
    FROM polling_unit_assignments pua
    WHERE pua.election_group_id = sqlc.arg('election_group_id')
      AND pua.party_id = sqlc.arg('party_id')
      AND (sqlc.narg('state_ids')::smallint[] IS NULL OR pua.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
  ) AS assigned_agents,
  (
    COALESCE((
      SELECT COUNT(*)::bigint
      FROM ward_election_supervisors wes
      WHERE wes.election_group_id = sqlc.arg('election_group_id')
        AND wes.party_id = sqlc.arg('party_id')
        AND (sqlc.narg('state_ids')::smallint[] IS NULL OR wes.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
    ), 0) + COALESCE((
      SELECT COUNT(*)::bigint
      FROM lga_election_supervisors les
      WHERE les.election_group_id = sqlc.arg('election_group_id')
        AND les.party_id = sqlc.arg('party_id')
        AND (sqlc.narg('state_ids')::smallint[] IS NULL OR les.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
    ), 0) + COALESCE((
      SELECT COUNT(*)::bigint
      FROM state_election_supervisors ses
      WHERE ses.election_group_id = sqlc.arg('election_group_id')
        AND ses.party_id = sqlc.arg('party_id')
        AND (sqlc.narg('state_ids')::smallint[] IS NULL OR ses.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
    ), 0)
  )::bigint AS assigned_supervisors,
  (
    SELECT COUNT(*)::bigint
    FROM simulation_script_runs ssr
    WHERE ssr.election_group_id = sqlc.arg('election_group_id')
      AND ssr.party_id = sqlc.arg('party_id')
      AND (sqlc.narg('state_ids')::smallint[] IS NULL OR ssr.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
  ) AS simulated_units,
  (
    SELECT COUNT(*)::bigint
    FROM polling_unit_updates puu
    WHERE puu.election_group_id = sqlc.arg('election_group_id')
      AND puu.party_id = sqlc.arg('party_id')
      AND (sqlc.narg('state_ids')::smallint[] IS NULL OR puu.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
  ) AS existing_updates;

-- name: ListSimulationAgentsByScope :many
WITH ranked AS (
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
    pu.longitude,
    ROW_NUMBER() OVER (PARTITION BY pua.state_id ORDER BY pua.id) AS rn
  FROM polling_unit_assignments pua
  JOIN polling_units pu ON pu.id = pua.polling_unit_id
  WHERE pua.election_group_id = sqlc.arg('election_group_id')
    AND pua.party_id = sqlc.arg('party_id')
    AND (sqlc.narg('state_ids')::smallint[] IS NULL OR pua.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
    AND NOT EXISTS (
      SELECT 1 FROM simulation_script_runs ssr
      WHERE ssr.election_group_id = pua.election_group_id
        AND ssr.user_id = pua.user_id
        AND ssr.role_type = 'polling_agent'
    )
)
SELECT
  assignment_id,
  election_group_id,
  party_id,
  user_id,
  state_id,
  lga_id,
  ward_id,
  polling_unit_id,
  senatorial_district_id,
  federal_constituency_id,
  state_constituency_id,
  pu_code,
  pu_name,
  ward_name,
  lga_name,
  state_name,
  latitude,
  longitude
FROM ranked
WHERE sqlc.arg('max_per_state')::int <= 0 OR rn <= sqlc.arg('max_per_state')::int
ORDER BY state_id, assignment_id;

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
  AND (sqlc.narg('state_ids')::smallint[] IS NULL OR wes.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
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
  AND (sqlc.narg('state_ids')::smallint[] IS NULL OR les.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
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
  AND (sqlc.narg('state_ids')::smallint[] IS NULL OR ses.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
  AND NOT EXISTS (
    SELECT 1 FROM simulation_script_runs ssr
    WHERE ssr.election_group_id = ses.election_group_id
      AND ssr.user_id = ses.user_id
      AND ssr.role_type = 'state_election_supervisor'
  )
ORDER BY state_id, role_type, user_id;
