-- name: CreateApplication :one
INSERT INTO party_agent_applications (
  user_id,
  party_id,
  election_group_id,
  polling_unit_id,
  state_id,
  lga_id,
  ward_id,
  status
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, 'pending'
) RETURNING id;

-- name: UpdateUserAgentDetails :one
UPDATE users
SET
  avatar = COALESCE($2, avatar),
  current_state = $3,
  current_lga = $4,
  current_ward = $5,
  polling_unit_id = sqlc.arg(polling_unit_id),
  updated_at = NOW()
WHERE id = $1
RETURNING avatar_file_id, avatar;

-- name: GetApplicationByID :one
SELECT * FROM party_agent_applications
WHERE id = $1 LIMIT 1;

-- name: ListPartyApplicationsForAdmin :many
SELECT 
  pa.id,
  pa.user_id,
  pa.party_id,
  pa.election_group_id,
  pa.polling_unit_id,
  pa.role,
  pa.state_id AS app_state_id,
  pa.lga_id AS app_lga_id,
  pa.ward_id AS app_ward_id,
  pa.status,
  pa.rejected_reason,
  pa.created_at,
  pa.updated_at,
  u.first_name,
  u.last_name,
  u.phone,
  u.username,
  u.avatar,
  u.current_country,
  pa.state_id AS current_state,
  pa.lga_id AS current_lga,
  u.current_city,
  uba.account_number AS bank_account_number,
  uba.bank_code AS bank_code,
  up.educational_status,
  up.highest_degree,
  up.graduation_year,
  up.school_name,
  up.religion,
  up.marital_status,
  up.address,
  pa.ward_id AS current_ward,
  eg.name AS election_group_name,
  eg.election_date,
  p.name AS party_name,
  p.short_name AS party_short_name,
  p.logo AS party_logo,
  st.name AS state_name,
  lg.name AS lga_name,
  ct.name AS city_name,
  w.name AS ward_name,
  pu.name AS polling_unit_name,
  pu.pu_code AS polling_unit_code,
  CASE 
    WHEN pa.polling_unit_id IS NOT NULL THEN (
      SELECT COUNT(*)::integer
      FROM polling_unit_assignments pua
      WHERE pua.polling_unit_id = pa.polling_unit_id
        AND pua.party_id = pa.party_id
        AND pua.election_group_id = pa.election_group_id
    )
    ELSE 0
  END AS agents_count
FROM party_agent_applications pa
JOIN users u ON pa.user_id = u.id
LEFT JOIN user_more_infos up ON u.id = up.user_id
JOIN election_groups eg ON pa.election_group_id = eg.id
JOIN parties p ON pa.party_id = p.id
LEFT JOIN polling_units pu ON pa.polling_unit_id = pu.id
LEFT JOIN c_states st ON pa.state_id = st.id
LEFT JOIN lgas lg ON pa.lga_id = lg.id
LEFT JOIN wards w ON pa.ward_id = w.id
LEFT JOIN c_cities ct ON u.current_city = ct.id
LEFT JOIN user_bank_accounts uba ON uba.user_id = u.id AND uba.is_primary = true
WHERE 
  pa.party_id = sqlc.arg(party_id) AND
  pa.election_group_id = sqlc.arg(election_group_id) AND
  pa.state_id = sqlc.arg(state_id) AND
  pa.status = sqlc.arg(status) AND
  (sqlc.arg(lga_id)::integer = 0 OR pa.lga_id = sqlc.arg(lga_id)) AND
  (sqlc.arg(ward_id)::integer = 0 OR pa.ward_id = sqlc.arg(ward_id)) AND
  (sqlc.arg(polling_unit_id)::integer = 0 OR pa.polling_unit_id = sqlc.arg(polling_unit_id)) AND
  (sqlc.arg(role)::text = '' OR pa.role = sqlc.arg(role)) AND
  (sqlc.arg(cursor)::bigint = 0 OR pa.id < sqlc.arg(cursor))
ORDER BY pa.id DESC
LIMIT sqlc.arg(limit_val);

-- name: ListUserApplications :many
SELECT 
  pa.id,
  pa.user_id,
  pa.party_id,
  pa.election_group_id,
  pa.polling_unit_id,
  pa.role,
  pa.state_id AS app_state_id,
  pa.lga_id AS app_lga_id,
  pa.ward_id AS app_ward_id,
  pa.status,
  pa.rejected_reason,
  pa.created_at,
  pa.updated_at,
  eg.name AS election_group_name,
  eg.election_date,
  p.name AS party_name,
  p.short_name AS party_short_name,
  p.logo AS party_logo,
  st.name AS state_name,
  lg.name AS lga_name,
  w.name AS ward_name,
  pu.name AS polling_unit_name,
  pu.pu_code AS polling_unit_code
FROM party_agent_applications pa
JOIN election_groups eg ON pa.election_group_id = eg.id
JOIN parties p ON pa.party_id = p.id
LEFT JOIN polling_units pu ON pa.polling_unit_id = pu.id
LEFT JOIN c_states st ON pa.state_id = st.id
LEFT JOIN lgas lg ON pa.lga_id = lg.id
LEFT JOIN wards w ON pa.ward_id = w.id
WHERE 
  pa.user_id = sqlc.arg(user_id) AND
  (sqlc.arg(party_id)::smallint = 0 OR pa.party_id = sqlc.arg(party_id)) AND
  pa.status = sqlc.arg(status) AND
  (NOT sqlc.arg(active_election_only)::boolean OR (eg.active = TRUE AND eg.election_date >= CURRENT_DATE)) AND
  (sqlc.arg(cursor)::bigint = 0 OR pa.id < sqlc.arg(cursor))
ORDER BY pa.id DESC
LIMIT sqlc.arg(limit_val);

-- name: UpdateApplicationStatus :one
UPDATE party_agent_applications
SET
  status = $2,
  rejected_reason = $3,
  updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateApplicationApproval :one
UPDATE party_agent_applications
SET
  status = 'accepted',
  role = sqlc.arg(role),
  polling_unit_id = sqlc.arg(polling_unit_id),
  state_id = sqlc.arg(state_id),
  lga_id = sqlc.arg(lga_id),
  ward_id = sqlc.arg(ward_id),
  updated_at = NOW()
WHERE id = sqlc.arg(id)
RETURNING *;

-- name: GetPollingUnitsWithAgentCounts :many
SELECT
  pu.id,
  pu.name,
  pu.ward_id,
  pu.ward_name,
  pu.lga_id,
  pu.lga_name,
  pu.state_id,
  pu.state_name,
  COALESCE(
    (
      SELECT COUNT(*)::integer
      FROM polling_unit_assignments pua
      WHERE pua.polling_unit_id = pu.id
        AND pua.party_id = sqlc.arg(party_id)::smallint
        AND pua.election_group_id = sqlc.arg(election_group_id)::integer
    ),
    0
  )::integer AS agents_count
FROM polling_units pu
WHERE
  (sqlc.arg(lga_id)::integer = 0 OR pu.lga_id = sqlc.arg(lga_id)::integer) AND
  (sqlc.arg(ward_id)::integer = 0 OR pu.ward_id = sqlc.arg(ward_id)::integer)
ORDER BY agents_count ASC, pu.id ASC
LIMIT sqlc.arg(limit_val)::integer;

-- name: GetPendingApplicationForAutoAccept :one
SELECT 
  pa.id,
  pa.party_id,
  pa.election_group_id,
  pa.polling_unit_id,
  pa.role,
  pa.state_id,
  pa.lga_id,
  pa.ward_id,
  p.auto_accept_applications
FROM party_agent_applications pa
JOIN parties p ON pa.party_id = p.id
WHERE pa.user_id = $1 
  AND pa.election_group_id = $2 
  AND pa.status = 'pending'
LIMIT 1;

-- name: GetPendingApplicationsForUserAutoAccept :many
SELECT 
  pa.id,
  pa.party_id,
  pa.election_group_id,
  pa.polling_unit_id,
  pa.role,
  pa.state_id,
  pa.lga_id,
  pa.ward_id,
  p.auto_accept_applications
FROM party_agent_applications pa
JOIN parties p ON pa.party_id = p.id
WHERE pa.user_id = $1 
  AND pa.status = 'pending';


-- name: GetAcceptedApplicationForUser :one
SELECT 
  pa.id,
  pa.user_id,
  pa.party_id,
  pa.election_group_id,
  pa.polling_unit_id,
  pa.state_id,
  pa.lga_id,
  pa.ward_id,
  pa.role,
  pa.status
FROM party_agent_applications pa
WHERE pa.user_id = $1 
  AND pa.election_group_id = $2 
  AND pa.status = 'accepted'
LIMIT 1;

-- name: HasActiveAgentApplication :one
SELECT EXISTS (
  -- 1. Pending or accepted party application
  SELECT 1 
  FROM party_agent_applications pa
  JOIN election_groups eg ON pa.election_group_id = eg.id
  WHERE pa.user_id = $1
    AND pa.status IN ('pending', 'accepted')
    AND eg.active = TRUE 
    AND eg.election_date >= CURRENT_DATE

  UNION ALL

  -- 2. Already assigned as a Polling Agent
  SELECT 1
  FROM polling_unit_assignments pua
  JOIN election_groups eg ON pua.election_group_id = eg.id
  WHERE pua.user_id = $1
    AND eg.active = TRUE
    AND eg.election_date >= CURRENT_DATE

  UNION ALL

  -- 3. Already assigned as a Ward Supervisor
  SELECT 1
  FROM ward_election_supervisors wes
  JOIN election_groups eg ON wes.election_group_id = eg.id
  WHERE wes.user_id = $1
    AND eg.active = TRUE
    AND eg.election_date >= CURRENT_DATE

  UNION ALL

  -- 4. Already assigned as an LGA Supervisor
  SELECT 1
  FROM lga_election_supervisors les
  JOIN election_groups eg ON les.election_group_id = eg.id
  WHERE les.user_id = $1
    AND eg.active = TRUE
    AND eg.election_date >= CURRENT_DATE

  UNION ALL

  -- 5. Already assigned as a State Supervisor
  SELECT 1
  FROM state_election_supervisors ses
  JOIN election_groups eg ON ses.election_group_id = eg.id
  WHERE ses.user_id = $1
    AND eg.active = TRUE
    AND eg.election_date >= CURRENT_DATE
) AS has_active;



-- name: IsPollingUnitInElectionGroup :one
SELECT EXISTS (
  SELECT 1
  FROM elections e
  JOIN polling_units pu ON pu.id = sqlc.arg('polling_unit_id')::integer
  WHERE e.election_group_id = sqlc.arg('election_group_id')::integer
    AND (
      e.scope = 'nationwide'
      OR (e.scope = 'state' AND e.state_id = pu.state_id)
      OR (e.scope = 'senatorial-district' AND e.senatorial_district_id = pu.senatorial_district_id)
      OR (e.scope = 'federal-constituency' AND e.federal_constituency_id = pu.federal_constituency_id)
      OR (e.scope = 'state-constituency' AND e.state_constituency_id = pu.state_constituency_id)
      OR (e.scope = 'lga' AND e.lga_id = pu.lga_id)
      OR (e.scope = 'ward' AND e.ward_id = pu.ward_id)
    )
) AS is_available;

-- name: ListPendingApplicationsForBatchApproval :many
SELECT id, user_id, party_id, election_group_id, polling_unit_id, state_id, lga_id, ward_id, role
FROM party_agent_applications
WHERE party_id = sqlc.arg(party_id)::smallint
  AND election_group_id = sqlc.arg(election_group_id)::integer
  AND state_id = sqlc.arg(state_id)::smallint
  AND lga_id = sqlc.arg(lga_id)::integer
  AND (sqlc.arg(ward_id)::integer = 0 OR ward_id = sqlc.arg(ward_id)::integer)
  AND role = 'polling_agent'
  AND status = 'pending'
ORDER BY id ASC;
