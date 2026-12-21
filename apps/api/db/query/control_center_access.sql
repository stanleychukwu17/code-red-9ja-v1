-- name: GetControlCenterAccessByUserPartyAndElectionGroup :one
SELECT
  id,
  user_id,
  party_id,
  data_source_party_id,
  election_group_id,
  scope,
  state_id,
  is_active,
  expires_at
FROM control_center_access
WHERE user_id = $1
  AND party_id = $2
  AND election_group_id = $3
  AND is_active = TRUE
LIMIT 1;
