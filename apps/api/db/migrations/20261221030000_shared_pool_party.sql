-- +goose Up
-- Shared observer / monitor pool support:
-- - parties.is_shared_pool: marks internal observer pool rows (e.g. 'IND' / Independent Monitors) so public/ballot party listings exclude them.
-- - control_center_access.data_source_party_id: per-user, per-party, per-election-group override.
--   When set, Control Center branding/auth/URL stay on the subscriber's party_id while field data
--   (agents, updates, results, rollups) is read from data_source_party_id.
--   This lets e.g. a PDP candidate in Lagos use PDP's own agents while a PDP candidate in Kano uses IND monitors.
ALTER TABLE parties
  ADD COLUMN IF NOT EXISTS is_shared_pool BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE control_center_access
  ADD COLUMN IF NOT EXISTS data_source_party_id SMALLINT REFERENCES parties(id) ON DELETE SET NULL;

ALTER TABLE control_center_access
  ADD CONSTRAINT chk_cca_no_self_data_source
  CHECK (data_source_party_id IS NULL OR data_source_party_id <> party_id);

CREATE INDEX IF NOT EXISTS idx_cca_data_source_party_id
  ON control_center_access (data_source_party_id)
  WHERE data_source_party_id IS NOT NULL;

-- Seed the default shared observer pool (excluded from public party listings via is_shared_pool = TRUE)
INSERT INTO parties (short_name, name, logo, display_order, status, is_shared_pool, color_hex, dark_color_hex)
VALUES ('IND', 'Independent Monitors', '', 9999, 'active', TRUE, '#475569', '#94A3B8')
ON CONFLICT (short_name) DO NOTHING;

SELECT setval(pg_get_serial_sequence('parties', 'id'), (SELECT MAX(id) FROM parties));

-- +goose Down
DELETE FROM parties WHERE short_name = 'IND' AND is_shared_pool = TRUE;
DROP INDEX IF EXISTS idx_cca_data_source_party_id;
ALTER TABLE control_center_access DROP CONSTRAINT IF EXISTS chk_cca_no_self_data_source;
ALTER TABLE control_center_access DROP COLUMN IF EXISTS data_source_party_id;
ALTER TABLE parties DROP COLUMN IF EXISTS is_shared_pool;
