-- name: CreateElectionInstance :one
INSERT INTO elections (
  name, election_date, election_group_id,
  office_id, scope,
  state_id, senatorial_district_id, federal_constituency_id,
  state_constituency_id, lga_id, ward_id
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: GetElectionInstanceByID :one
SELECT * FROM elections WHERE id = $1;

-- name: GetElectionInstanceByFakeID :one
SELECT * FROM elections WHERE fake_id = $1;

-- name: ListElectionInstances :many
SELECT
  e.*,
  o.name AS office_name,
  ec.candidate_id,
  u.first_name AS candidate_first_name,
  u.last_name AS candidate_last_name,
  u.avatar AS candidate_avatar,
  ec.running_mate_id,
  rm.first_name AS running_mate_first_name,
  rm.last_name AS running_mate_last_name,
  rm.avatar AS running_mate_avatar
FROM elections e
JOIN offices o ON e.office_id = o.id
LEFT JOIN election_candidates ec ON ec.election_id = e.id AND ec.party_id = sqlc.narg('candidate_party_id')::smallint
LEFT JOIN users u ON ec.candidate_id = u.id
LEFT JOIN users rm ON ec.running_mate_id = rm.id
WHERE (
  sqlc.narg('cursor_election_date')::date IS NULL
  OR (e.election_date < sqlc.narg('cursor_election_date')::date)
  OR (e.election_date = sqlc.narg('cursor_election_date')::date AND e.id < sqlc.arg('cursor_id')::int)
)
AND (sqlc.narg('search')::text IS NULL OR e.name ILIKE '%' || sqlc.narg('search')::text || '%')
AND (sqlc.narg('election_group_ids')::int[] IS NULL OR e.election_group_id = ANY(sqlc.narg('election_group_ids')::int[]))
AND (sqlc.narg('scopes')::text[] IS NULL OR e.scope = ANY(sqlc.narg('scopes')::text[]))
AND (
  sqlc.narg('statuses')::text[] IS NULL
  OR ('upcoming' = ANY(sqlc.narg('statuses')::text[]) AND e.election_date > sqlc.arg('today')::date + 1)
  OR ('ongoing' = ANY(sqlc.narg('statuses')::text[]) AND e.election_date BETWEEN sqlc.arg('today')::date AND sqlc.arg('today')::date + 1)
  OR ('ended' = ANY(sqlc.narg('statuses')::text[]) AND e.election_date < sqlc.arg('today')::date)
)
AND (sqlc.narg('state_ids')::smallint[] IS NULL OR e.state_id = ANY(sqlc.narg('state_ids')::smallint[]))
AND (sqlc.narg('office_ids')::smallint[] IS NULL OR e.office_id = ANY(sqlc.narg('office_ids')::smallint[]))
AND (sqlc.narg('date_from')::date IS NULL OR e.election_date >= sqlc.narg('date_from')::date)
AND (sqlc.narg('date_to')::date IS NULL OR e.election_date <= sqlc.narg('date_to')::date)
ORDER BY e.election_date DESC, e.id DESC
LIMIT sqlc.arg('limit_count')::int;

-- name: UpdateElectionInstance :one
UPDATE elections
SET name = $1, election_date = $2, election_group_id = $3, updated_at = NOW()
WHERE id = $4
RETURNING *;

-- name: DeleteElectionInstance :exec
DELETE FROM elections WHERE id = $1;

-- name: CreateElectionCandidate :one
INSERT INTO election_candidates (election_id, election_group_id, candidate_id, party_id)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListElectionCandidatesByElectionID :many
SELECT * FROM election_candidates WHERE election_id = $1;

-- name: ListElectionCandidatesDetailedByElectionID :many
SELECT
    ec.id,
    ec.election_id,
    ec.election_group_id,
    ec.candidate_id,
    COALESCE(u.full_name, '')::varchar AS full_name,
    u.username,
    u.avatar,
    u.date_of_birth,
    u.state_of_origin,
    s.name AS state_name,
    ec.running_mate_id,
    rm.full_name AS running_mate_full_name,
    rm.username AS running_mate_username,
    rm.avatar AS running_mate_avatar,
    rm.date_of_birth AS running_mate_date_of_birth,
    rm.state_of_origin AS running_mate_state_of_origin,
    rms.name AS running_mate_state_name,
    ec.party_id,
    p.short_name AS party_short_name,
    p.logo AS party_logo,
    p.color_hex AS party_color_hex,
    p.dark_color_hex AS party_dark_color_hex
FROM election_candidates ec
JOIN users u ON ec.candidate_id = u.id
LEFT JOIN c_states s ON u.state_of_origin = s.id
LEFT JOIN users rm ON ec.running_mate_id = rm.id
LEFT JOIN c_states rms ON rm.state_of_origin = rms.id
JOIN parties p ON ec.party_id = p.id
WHERE ec.election_id = $1
ORDER BY ec.id ASC;

-- name: GetElectionCandidateForParty :one
SELECT * FROM election_candidates
WHERE election_id = $1 AND party_id = $2;

-- name: UpdateElectionCandidateRunningMate :one
UPDATE election_candidates
SET running_mate_id = $1, updated_at = NOW()
WHERE election_id = $2 AND party_id = $3
RETURNING *;

-- name: UpdateElectionCandidatePrincipal :one
UPDATE election_candidates
SET candidate_id = $1, updated_at = NOW()
WHERE election_id = $2 AND party_id = $3
RETURNING *;

-- name: DeleteElectionCandidateForParty :exec
DELETE FROM election_candidates
WHERE election_id = $1
AND party_id = $2;

-- name: GetElectionCandidatesCount :one
SELECT COUNT(*) FROM election_candidates WHERE election_id = $1;

-- name: ListElectionsDetailedByGroupID :many
SELECT
  e.*,
  o.election AS office_election,
  o.name AS office_name
FROM elections e
JOIN offices o ON e.office_id = o.id
WHERE e.election_group_id = $1;

-- name: BulkUpdateElectionGroup :exec
UPDATE elections
SET election_group_id = sqlc.arg('election_group_id')::int, updated_at = NOW()
WHERE id = ANY(sqlc.arg('election_ids')::int[]);

-- name: BulkUpdateElectionCandidatesGroup :exec
UPDATE election_candidates
SET election_group_id = sqlc.arg('election_group_id')::int, updated_at = NOW()
WHERE election_id = ANY(sqlc.arg('election_ids')::int[]);

-- name: GetCandidateCountsForElections :many
SELECT election_id, COUNT(*)::bigint AS candidate_count
FROM election_candidates
WHERE election_id = ANY(sqlc.arg('election_ids')::int[])
GROUP BY election_id;

-- name: BulkDeleteElectionInstances :exec
DELETE FROM elections
WHERE id = ANY(sqlc.arg('election_ids')::int[]);

-- name: GetElectionsByIDs :many
SELECT id, name, election_group_id, election_date
FROM elections
WHERE id = ANY(sqlc.arg('election_ids')::int[]);

-- name: GetUserActiveCandidacies :many
WITH user_candidacies AS (
    SELECT
        ec.id,
        ec.election_id,
        ec.election_group_id,
        ec.party_id,
        'principal'::text AS candidacy_type
    FROM election_candidates ec
    WHERE ec.candidate_id = sqlc.arg('candidate_id')

    UNION ALL

    SELECT
        ec.id,
        ec.election_id,
        ec.election_group_id,
        ec.party_id,
        'running_mate'::text AS candidacy_type
    FROM election_candidates ec
    WHERE ec.running_mate_id = sqlc.arg('candidate_id')
)
SELECT
    uc.id,
    uc.election_id,
    uc.election_group_id,
    uc.party_id,
    coalesce(p.logo, '') AS party_logo,
    e.name AS election_name,
    e.election_date,
    e.scope,
    coalesce(o.name, '') AS office_name,
    uc.candidacy_type
FROM user_candidacies uc
JOIN elections e ON uc.election_id = e.id
LEFT JOIN parties p ON uc.party_id = p.id
LEFT JOIN offices o ON e.office_id = o.id
WHERE e.election_date >= (CURRENT_TIMESTAMP AT TIME ZONE 'Africa/Lagos')::date
ORDER BY e.election_date ASC;

-- name: ListElectionCandidacyUsers :many
SELECT DISTINCT u.id, u.fake_id
FROM election_candidates ec
JOIN users u ON u.id = ec.candidate_id OR u.id = ec.running_mate_id
WHERE ec.election_id = ANY(sqlc.arg('election_ids')::int[]);

-- name: CheckIfUserEverContested :one
SELECT EXISTS (
    SELECT 1 FROM election_candidates
    WHERE candidate_id = $1 OR running_mate_id = $1
) AS has_contested;

-- name: CountExpectedElectionsForPollingUnit :one
SELECT COUNT(*)::int
FROM elections e
JOIN polling_units pu ON pu.id = sqlc.arg('polling_unit_id')::int
WHERE e.election_group_id = sqlc.arg('election_group_id')::int
  AND (
    e.scope = 'nationwide'
    OR (e.scope = 'state' AND e.state_id = pu.state_id)
    OR (e.scope = 'senatorial-district' AND e.senatorial_district_id = pu.senatorial_district_id)
    OR (e.scope = 'federal-constituency' AND e.federal_constituency_id = pu.federal_constituency_id)
    OR (e.scope = 'state-constituency' AND e.state_constituency_id = pu.state_constituency_id)
    OR (e.scope = 'lga' AND e.lga_id = pu.lga_id)
    OR (e.scope = 'ward' AND e.ward_id = pu.ward_id)
  );

-- name: GetElectionsForWard :many
SELECT e.id, e.fake_id, e.election_group_id, e.office_id, e.name, e.election_date, e.scope
FROM elections e
JOIN wards w ON w.id = sqlc.arg('ward_id')::int
WHERE e.election_group_id = sqlc.arg('election_group_id')::int
  AND (
    e.scope = 'nationwide'
    OR (e.scope = 'state' AND e.state_id = w.state_id)
    OR (e.scope = 'senatorial-district' AND e.senatorial_district_id = w.senatorial_district_id)
    OR (e.scope = 'federal-constituency' AND e.federal_constituency_id = w.federal_constituency_id)
    OR (e.scope = 'state-constituency' AND e.state_constituency_id = w.state_constituency_id)
    OR (e.scope = 'lga' AND e.lga_id = w.lga_id)
    OR (e.scope = 'ward' AND e.ward_id = w.id)
  )
ORDER BY e.office_id ASC, e.id ASC;

-- name: GetElectionsForLGA :many
SELECT e.id, e.fake_id, e.election_group_id, e.office_id, e.name, e.election_date, e.scope
FROM elections e
JOIN lgas l ON l.id = sqlc.arg('lga_id')::int
WHERE e.election_group_id = sqlc.arg('election_group_id')::int
  AND (
    e.scope = 'nationwide'
    OR (e.scope = 'state' AND e.state_id = l.state_id)
    OR (e.scope = 'senatorial-district' AND e.senatorial_district_id = l.senatorial_district_id)
    OR (e.scope = 'federal-constituency' AND e.federal_constituency_id = l.federal_constituency_id)
    OR (e.scope = 'lga' AND e.lga_id = l.id)
    OR (e.scope = 'state-constituency' AND EXISTS (
      SELECT 1 FROM state_constituencies sc WHERE sc.id = e.state_constituency_id AND sc.lga_id = l.id
    ))
    OR (e.scope = 'ward' AND EXISTS (
      SELECT 1 FROM wards w WHERE w.id = e.ward_id AND w.lga_id = l.id
    ))
  )
ORDER BY e.office_id ASC, e.id ASC;

-- name: GetElectionsForState :many
SELECT e.id, e.fake_id, e.election_group_id, e.office_id, e.name, e.election_date, e.scope
FROM elections e
WHERE e.election_group_id = sqlc.arg('election_group_id')::int
  AND (
    e.scope = 'nationwide'
    OR e.state_id = sqlc.arg('state_id')::smallint
  )
ORDER BY e.office_id ASC, e.id ASC;

-- name: GetElectionCandidatesByPartyShortNames :many
SELECT
  UPPER(TRIM(p.short_name))::text AS party_short_name,
  COALESCE(NULLIF(TRIM(u.full_name), ''), TRIM(u.first_name || ' ' || u.last_name), '')::text AS candidate_name
FROM election_candidates ec
JOIN users u ON ec.candidate_id = u.id
JOIN parties p ON ec.party_id = p.id
WHERE ec.election_id = sqlc.arg('election_id')
  AND UPPER(TRIM(p.short_name)) = ANY(sqlc.arg('party_short_names')::text[]);
