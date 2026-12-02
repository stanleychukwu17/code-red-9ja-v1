-- name: CountSimulationPollingUnitAssignmentsByState :many
SELECT pua.state_id, st.name AS state_name, COUNT(*)::int AS count
FROM polling_unit_assignments pua
JOIN c_states st ON st.id = pua.state_id
WHERE pua.election_group_id = sqlc.arg('election_group_id')
  AND pua.party_id = sqlc.arg('party_id')
  AND (sqlc.narg('state_ids')::smallint[] IS NULL OR pua.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
GROUP BY pua.state_id, st.name;

-- name: CountSimulationWardSupervisorsByState :many
SELECT wes.state_id, st.name AS state_name, COUNT(*)::int AS count
FROM ward_election_supervisors wes
JOIN c_states st ON st.id = wes.state_id
WHERE wes.election_group_id = sqlc.arg('election_group_id')
  AND wes.party_id = sqlc.arg('party_id')
  AND (sqlc.narg('state_ids')::smallint[] IS NULL OR wes.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
GROUP BY wes.state_id, st.name;

-- name: CountSimulationLgaSupervisorsByState :many
SELECT les.state_id, st.name AS state_name, COUNT(*)::int AS count
FROM lga_election_supervisors les
JOIN c_states st ON st.id = les.state_id
WHERE les.election_group_id = sqlc.arg('election_group_id')
  AND les.party_id = sqlc.arg('party_id')
  AND (sqlc.narg('state_ids')::smallint[] IS NULL OR les.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
GROUP BY les.state_id, st.name;

-- name: CountSimulationStateSupervisorsByState :many
SELECT ses.state_id, st.name AS state_name, COUNT(*)::int AS count
FROM state_election_supervisors ses
JOIN c_states st ON st.id = ses.state_id
WHERE ses.election_group_id = sqlc.arg('election_group_id')
  AND ses.party_id = sqlc.arg('party_id')
  AND (sqlc.narg('state_ids')::smallint[] IS NULL OR ses.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
GROUP BY ses.state_id, st.name;

-- name: CountSimulationExistingUpdates :one
SELECT COUNT(*)::int AS count
FROM polling_unit_updates
WHERE election_group_id = sqlc.arg('election_group_id')
  AND party_id = sqlc.arg('party_id')::smallint
  AND (sqlc.narg('state_ids')::smallint[] IS NULL OR state_id = ANY(sqlc.narg('state_ids')::smallint[]));

-- name: CountSimulationExistingIssues :one
SELECT COUNT(*)::int AS count
FROM polling_unit_with_issues_main
WHERE election_group_id = sqlc.arg('election_group_id')
  AND party_id = sqlc.arg('party_id')::smallint
  AND (sqlc.narg('state_ids')::smallint[] IS NULL OR state_id = ANY(sqlc.narg('state_ids')::smallint[]));

-- name: ListSimulationAssignedAgentsCapped :many
WITH ranked AS (
    SELECT
        pua.id AS assignment_id,
        pua.user_id,
        pua.party_id,
        pua.state_id,
        st.name AS state_name,
        COALESCE(st.latitude, 0)::float8 AS state_lat,
        COALESCE(st.longitude, 0)::float8 AS state_lng,
        pua.lga_id,
        pu.lga_name,
        pua.ward_id,
        pu.ward_name,
        pua.polling_unit_id,
        pu.name AS pu_name,
        COALESCE(pu.pu_code, pu.code, '')::text AS pu_code,
        pu.latitude AS pu_lat,
        pu.longitude AS pu_lng,
        pu.senatorial_district_id,
        pu.federal_constituency_id,
        pu.state_constituency_id,
        ROW_NUMBER() OVER (PARTITION BY pua.state_id ORDER BY random()) AS rn
    FROM polling_unit_assignments pua
    JOIN polling_units pu ON pu.id = pua.polling_unit_id
    JOIN c_states st ON st.id = pua.state_id
    WHERE pua.election_group_id = sqlc.arg('election_group_id')
      AND pua.party_id = sqlc.arg('party_id')
      AND (sqlc.narg('state_ids')::smallint[] IS NULL OR pua.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
)
SELECT
    assignment_id, user_id, party_id, state_id, state_name, state_lat, state_lng,
    lga_id, lga_name, ward_id, ward_name, polling_unit_id, pu_name, pu_code,
    pu_lat, pu_lng, senatorial_district_id, federal_constituency_id, state_constituency_id
FROM ranked
WHERE rn <= sqlc.arg('max_per_state')::int
ORDER BY random()
LIMIT sqlc.narg('row_limit')::int;

-- name: ListSimulationAssignedAgents :many
SELECT
    pua.id AS assignment_id,
    pua.user_id,
    pua.party_id,
    pua.state_id,
    st.name AS state_name,
    COALESCE(st.latitude, 0)::float8 AS state_lat,
    COALESCE(st.longitude, 0)::float8 AS state_lng,
    pua.lga_id,
    pu.lga_name,
    pua.ward_id,
    pu.ward_name,
    pua.polling_unit_id,
    pu.name AS pu_name,
    COALESCE(pu.pu_code, pu.code, '')::text AS pu_code,
    pu.latitude AS pu_lat,
    pu.longitude AS pu_lng,
    pu.senatorial_district_id,
    pu.federal_constituency_id,
    pu.state_constituency_id
FROM polling_unit_assignments pua
JOIN polling_units pu ON pu.id = pua.polling_unit_id
JOIN c_states st ON st.id = pua.state_id
WHERE pua.election_group_id = sqlc.arg('election_group_id')
  AND pua.party_id = sqlc.arg('party_id')
  AND (sqlc.narg('state_ids')::smallint[] IS NULL OR pua.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
ORDER BY random()
LIMIT sqlc.narg('row_limit')::int;

-- name: ListSimulationAssignedSupervisors :many
SELECT
    'ward_election_supervisor'::text AS role_type,
    wes.user_id, wes.party_id, wes.state_id, st.name AS state_name, COALESCE(st.latitude, 0)::float8 AS state_lat, COALESCE(st.longitude, 0)::float8 AS state_lng,
    wes.lga_id::int AS lga_id, wes.ward_id::int AS ward_id,
    w.senatorial_district_id, w.federal_constituency_id, w.state_constituency_id,
    w.name AS area_name
FROM ward_election_supervisors wes
JOIN wards w ON w.id = wes.ward_id
JOIN c_states st ON st.id = wes.state_id
WHERE wes.election_group_id = sqlc.arg('election_group_id')
  AND wes.party_id = sqlc.arg('party_id')
  AND (sqlc.narg('state_ids')::smallint[] IS NULL OR wes.state_id = ANY(sqlc.narg('state_ids')::smallint[]))

UNION ALL

SELECT
    'lga_election_supervisor'::text AS role_type,
    les.user_id, les.party_id, les.state_id, st.name AS state_name, COALESCE(st.latitude, 0)::float8 AS state_lat, COALESCE(st.longitude, 0)::float8 AS state_lng,
    les.lga_id::int AS lga_id, 0::int AS ward_id,
    NULL::int AS senatorial_district_id, NULL::int AS federal_constituency_id, NULL::int AS state_constituency_id,
    l.name AS area_name
FROM lga_election_supervisors les
JOIN lgas l ON l.id = les.lga_id
JOIN c_states st ON st.id = les.state_id
WHERE les.election_group_id = sqlc.arg('election_group_id')
  AND les.party_id = sqlc.arg('party_id')
  AND (sqlc.narg('state_ids')::smallint[] IS NULL OR les.state_id = ANY(sqlc.narg('state_ids')::smallint[]))

UNION ALL

SELECT
    'state_election_supervisor'::text AS role_type,
    ses.user_id, ses.party_id, ses.state_id, st.name AS state_name, COALESCE(st.latitude, 0)::float8 AS state_lat, COALESCE(st.longitude, 0)::float8 AS state_lng,
    0::int AS lga_id, 0::int AS ward_id,
    NULL::int AS senatorial_district_id, NULL::int AS federal_constituency_id, NULL::int AS state_constituency_id,
    st.name AS area_name
FROM state_election_supervisors ses
JOIN c_states st ON st.id = ses.state_id
WHERE ses.election_group_id = sqlc.arg('election_group_id')
  AND ses.party_id = sqlc.arg('party_id')
  AND (sqlc.narg('state_ids')::smallint[] IS NULL OR ses.state_id = ANY(sqlc.narg('state_ids')::smallint[]))

ORDER BY random()
LIMIT sqlc.narg('row_limit')::int;
