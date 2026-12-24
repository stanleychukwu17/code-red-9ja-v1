-- name: GetINECResultGrabberByID :one
SELECT g.*, e.scope, e.election_date, e.state_id, COALESCE(st.name, '')::text AS state_name, e.senatorial_district_id, e.federal_constituency_id, e.state_constituency_id, e.lga_id, e.ward_id, e.office_id, o.inec_election_type_id, o.name AS office_name
FROM inec_result_grabber g
JOIN elections e ON g.election_id = e.id
JOIN offices o ON e.office_id = o.id
LEFT JOIN c_states st ON e.state_id = st.id
WHERE g.id = $1;

-- name: GetINECResultGrabberByElectionID :one
SELECT g.*, e.scope, e.election_date, e.state_id, e.office_id, o.inec_election_type_id, o.name AS office_name
FROM inec_result_grabber g
JOIN elections e ON g.election_id = e.id
JOIN offices o ON e.office_id = o.id
WHERE g.election_id = $1;

-- name: ListActiveINECResultGrabbers :many
SELECT g.*, e.scope, e.election_date, e.state_id, e.office_id, o.inec_election_type_id, o.name AS office_name
FROM inec_result_grabber g
JOIN elections e ON g.election_id = e.id
JOIN offices o ON e.office_id = o.id
WHERE e.election_date <= NOW()
  AND NOW() <= e.election_date + (sqlc.arg('active_sync_days_limit')::int || ' days')::INTERVAL
  AND (
    g.sync_status NOT IN ('syncing', 'completed', 'paused')
    OR (g.sync_status = 'syncing' AND g.updated_at < NOW() - INTERVAL '6 hours')
  )
ORDER BY g.id ASC;

-- name: ListINECResultGrabbersPaginated :many
SELECT
  g.*,
  e.name AS election_name,
  e.scope,
  e.election_date,
  e.office_id,
  o.name AS office_name,
  COALESCE(er.uploaded_count, 0)::bigint AS scraped_count
FROM inec_result_grabber g
JOIN elections e ON g.election_id = e.id
JOIN offices o ON e.office_id = o.id
-- Exact PK lookup on pre-aggregated INEC rollups (party_id = 0) instead of COUNT(*) per row
LEFT JOIN election_result_rollups er
  ON er.election_id = g.election_id
 AND er.source = 'inec'
 AND er.party_id = 0
 AND er.scope_type = REPLACE(e.scope, '-', '_')
 AND er.scope_id = CASE e.scope
   WHEN 'nationwide' THEN 0
   WHEN 'state' THEN COALESCE(e.state_id::int, 0)
   WHEN 'senatorial-district' THEN COALESCE(e.senatorial_district_id, 0)
   WHEN 'federal-constituency' THEN COALESCE(e.federal_constituency_id, 0)
   WHEN 'state-constituency' THEN COALESCE(e.state_constituency_id, 0)
   WHEN 'lga' THEN COALESCE(e.lga_id, 0)
   WHEN 'ward' THEN COALESCE(e.ward_id, 0)
   ELSE 0
 END
WHERE (sqlc.narg('cursor')::bigint IS NULL OR g.id < sqlc.narg('cursor')::bigint)
  AND (sqlc.narg('election_group_ids')::int[] IS NULL OR g.election_group_id = ANY(sqlc.narg('election_group_ids')::int[]))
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
ORDER BY g.id DESC
LIMIT sqlc.arg('limit');

-- name: CountAndSaveGrabberTotalPollingUnits :one
UPDATE inec_result_grabber g
SET
  total_polling_units = COALESCE((
    SELECT CASE e.scope
      WHEN 'nationwide' THEN (SELECT nm.polling_units_count FROM national_metrics nm WHERE nm.id = 1)
      WHEN 'state' THEN (SELECT s.polling_units_count FROM c_states s WHERE s.id = e.state_id)
      WHEN 'senatorial-district' THEN (SELECT sd.polling_units_count FROM senatorial_districts sd WHERE sd.id = e.senatorial_district_id)
      WHEN 'federal-constituency' THEN (SELECT fc.polling_units_count FROM federal_constituencies fc WHERE fc.id = e.federal_constituency_id)
      WHEN 'state-constituency' THEN (SELECT sc.polling_units_count FROM state_constituencies sc WHERE sc.id = e.state_constituency_id)
      WHEN 'lga' THEN (SELECT l.polling_units_count FROM lgas l WHERE l.id = e.lga_id)
      WHEN 'ward' THEN (SELECT w.polling_units_count FROM wards w WHERE w.id = e.ward_id)
      ELSE 0
    END
    FROM elections e
    WHERE e.id = g.election_id
  ), 0)::int,
  updated_at = NOW()
WHERE g.id = $1
RETURNING total_polling_units;

-- name: ToggleINECResultGrabberPause :one
UPDATE inec_result_grabber
SET
  sync_status = CASE 
    WHEN sync_status = 'paused' THEN 'pending'
    ELSE 'paused'
  END,
  updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateINECResultGrabberSyncStatus :one
UPDATE inec_result_grabber
SET
  sync_status = $2,
  sync_error_message = $3,
  updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateINECGrabberINECElectionIDForThatYear :exec
UPDATE inec_result_grabber
SET
  inec_election_id_for_that_year = $2,
  updated_at = NOW()
WHERE id = $1;

-- name: UpdateElectionINECElectionIDForThatYear :exec
UPDATE elections
SET
  inec_election_id_for_that_year = $2,
  updated_at = NOW()
WHERE id = $1;

-- name: CalculateElectionMetrics :one
WITH election_pu_totals AS (
  SELECT 
    pu.ward_id,
    pu.lga_id,
    COUNT(pu.id) AS total_pus,
    COUNT(ipr.polling_unit_id) AS uploaded_pus
  FROM polling_units pu
  LEFT JOIN inec_polling_unit_results ipr
    ON pu.id = ipr.polling_unit_id AND ipr.election_id = sqlc.arg('election_id')::int
  WHERE
    (sqlc.narg('state_id')::int IS NULL OR pu.state_id = sqlc.narg('state_id')::int)
    AND (sqlc.narg('senatorial_district_id')::int IS NULL OR pu.senatorial_district_id = sqlc.narg('senatorial_district_id')::int)
    AND (sqlc.narg('federal_constituency_id')::int IS NULL OR pu.federal_constituency_id = sqlc.narg('federal_constituency_id')::int)
    AND (sqlc.narg('state_constituency_id')::int IS NULL OR pu.state_constituency_id = sqlc.narg('state_constituency_id')::int)
    AND (sqlc.narg('lga_id')::int IS NULL OR pu.lga_id = sqlc.narg('lga_id')::int)
    AND (sqlc.narg('ward_id')::int IS NULL OR pu.ward_id = sqlc.narg('ward_id')::int)
  GROUP BY pu.ward_id, pu.lga_id
),
ward_completion AS (
  SELECT 
    ward_id,
    lga_id,
    uploaded_pus,
    (total_pus > 0 AND total_pus = uploaded_pus) AS is_ward_complete
  FROM election_pu_totals
),
lga_completion AS (
  SELECT 
    lga_id,
    BOOL_AND(is_ward_complete) AS is_lga_complete
  FROM ward_completion
  GROUP BY lga_id
)
SELECT 
  COALESCE((SELECT SUM(uploaded_pus)::bigint FROM ward_completion), 0)::bigint AS uploaded_results_count,
  (SELECT COUNT(*) FROM ward_completion WHERE is_ward_complete = true) AS wards_with_complete_results_count,
  (SELECT COUNT(*) FROM lga_completion WHERE is_lga_complete = true) AS lgas_with_complete_results_count,
  (SELECT COUNT(*) FROM ward_completion) AS total_wards_count,
  (SELECT COUNT(*) FROM lga_completion) AS total_lgas_count;

-- name: BatchUpdateLGAMongoIDs :execrows
UPDATE lgas AS l
SET mongo_id = COALESCE(NULLIF(l.mongo_id, ''), v.mongo_id)
FROM (
  SELECT UNNEST(sqlc.arg('ids')::int[]) AS id, UNNEST(sqlc.arg('mongo_ids')::text[]) AS mongo_id
) AS v
WHERE l.id = v.id;

-- name: BatchUpdateWardMongoIDs :execrows
UPDATE wards AS w
SET mongo_id = COALESCE(NULLIF(w.mongo_id, ''), v.mongo_id)
FROM (
  SELECT UNNEST(sqlc.arg('ids')::int[]) AS id, UNNEST(sqlc.arg('mongo_ids')::text[]) AS mongo_id
) AS v
WHERE w.id = v.id;

-- name: CountINECResultsByElectionID :one
SELECT COUNT(*)::bigint
FROM inec_polling_unit_results
WHERE election_id = $1;
