-- ========================================================
-- USER BLOCKS
-- ========================================================

-- name: BlockUserByParty :one
INSERT INTO party_user_blocks (
  party_id,
  blocked_user_id,
  blocked_by_user_id,
  created_at,
  updated_at
) VALUES (
  $1, $2, $3, NOW(), NOW()
)
ON CONFLICT (party_id, blocked_user_id) DO UPDATE
SET
  blocked_by_user_id = EXCLUDED.blocked_by_user_id,
  updated_at = NOW()
RETURNING id, party_id, blocked_user_id, blocked_by_user_id, created_at, updated_at;

-- name: UnblockUserByParty :exec
DELETE FROM party_user_blocks
WHERE party_id = $1 AND blocked_user_id = $2;

-- name: IsUserBlockedByParty :one
SELECT EXISTS (
  SELECT 1 FROM party_user_blocks
  WHERE party_id = $1 AND blocked_user_id = $2
) AS is_blocked;

-- name: ListBlockedUsersByParty :many
SELECT
  pub.id,
  pub.party_id,
  pub.blocked_user_id,
  pub.blocked_by_user_id,
  pub.created_at,
  pub.updated_at,
  u.username AS blocked_username,
  u.first_name AS blocked_first_name,
  u.last_name AS blocked_last_name,
  u.avatar AS blocked_avatar,
  admin.username AS admin_username
FROM party_user_blocks pub
JOIN users u ON u.id = pub.blocked_user_id
LEFT JOIN users admin ON admin.id = pub.blocked_by_user_id
WHERE pub.party_id = sqlc.arg('party_id')::smallint
  AND (sqlc.narg('cursor')::bigint IS NULL OR pub.id < sqlc.narg('cursor')::bigint)
ORDER BY pub.id DESC
LIMIT sqlc.arg('limit_num')::int;

-- name: GetBlockedPartyIDsForUser :many
SELECT party_id
FROM party_user_blocks
WHERE blocked_user_id = $1;
