-- +goose Up
-- Option A: Auto-enrolled parties for per-party INEC flag outcome rollups (won/lost on flagged PUs)
CREATE TABLE IF NOT EXISTS election_flag_rollup_parties (
  election_id  INT      NOT NULL REFERENCES elections(id) ON DELETE CASCADE,
  party_id     SMALLINT NOT NULL REFERENCES parties(id) ON DELETE CASCADE,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (election_id, party_id)
);

-- Sparse per-flag-code rollups across all 7 geographic tiers.
-- For source = 'inec':
--   - party_id = 0 stores shared nationwide/tier counts (pu_count)
--   - party_id = X (enrolled in election_flag_rollup_parties) stores per-party won/lost counts on flagged INEC sheets
-- For source = 'agent':
--   - party_id = X stores that party's dispute, inec_mismatch, and disruption counts + won/lost counts
CREATE TABLE IF NOT EXISTS election_flag_code_rollups (
  election_id        INT         NOT NULL REFERENCES elections(id) ON DELETE CASCADE,
  election_group_id  INT         NOT NULL REFERENCES election_groups(id) ON DELETE CASCADE,
  source             VARCHAR(10) NOT NULL CHECK (source IN ('agent', 'inec')),
  party_id           SMALLINT    NOT NULL DEFAULT 0,
  scope_type         VARCHAR(30) NOT NULL CHECK (scope_type IN ('nationwide', 'state', 'senatorial_district', 'federal_constituency', 'state_constituency', 'lga', 'ward')),
  scope_id           INT         NOT NULL DEFAULT 0,
  flag_category      VARCHAR(20) NOT NULL CHECK (flag_category IN ('dispute', 'inec_mismatch', 'disruption')),
  flag_code          VARCHAR(60) NOT NULL,

  pu_count           INT         NOT NULL DEFAULT 0,
  lost_pu_count      INT         NOT NULL DEFAULT 0,
  won_pu_count       INT         NOT NULL DEFAULT 0,
  updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (election_id, source, party_id, scope_type, scope_id, flag_category, flag_code)
);

-- +goose Down
DROP TABLE IF EXISTS election_flag_code_rollups;
DROP TABLE IF EXISTS election_flag_rollup_parties;
