-- +goose Up
-- Pre-aggregated election result rollup tables powering <5ms lookups across
-- Control Center (results-uploaded/summary, party-totals, and result-figures).
-- Uses lean composite primary keys (no surrogate id) and party_id = 0 as the
-- sentinel for source = 'inec' (INEC results are shared across all parties).

-- 1. Unit-level upload counts, voter totals, and leading party per geographic scope
CREATE TABLE IF NOT EXISTS election_result_rollups (
  election_id                    INT         NOT NULL REFERENCES elections(id) ON DELETE CASCADE,
  election_group_id              INT         NOT NULL REFERENCES election_groups(id) ON DELETE CASCADE,
  source                         VARCHAR(10) NOT NULL CHECK (source IN ('agent', 'inec')),
  party_id                       SMALLINT    NOT NULL DEFAULT 0, -- 0 for 'inec' (shared across parties)
  scope_type                     VARCHAR(30) NOT NULL CHECK (scope_type IN ('nationwide', 'state', 'senatorial_district', 'federal_constituency', 'state_constituency', 'lga', 'ward')),
  scope_id                       INT         NOT NULL DEFAULT 0, -- 0 for 'nationwide'
  parent_state_id                SMALLINT,                       -- supports fast state-level drill-downs

  -- Upload / integrity counts
  uploaded_count                 INT         NOT NULL DEFAULT 0,
  disrupted_count                INT         NOT NULL DEFAULT 0,
  disrupted_inec_uploaded_count  INT         NOT NULL DEFAULT 0,
  inec_mismatch_count            INT         NOT NULL DEFAULT 0,
  flagged_count                  INT         NOT NULL DEFAULT 0,
  over_voting_count              INT         NOT NULL DEFAULT 0,

  -- Voter totals
  registered_voters              BIGINT      NOT NULL DEFAULT 0,
  accredited_voters              BIGINT      NOT NULL DEFAULT 0,
  votes_cast                     BIGINT      NOT NULL DEFAULT 0,
  valid_votes                    BIGINT      NOT NULL DEFAULT 0,
  rejected_votes                 BIGINT      NOT NULL DEFAULT 0,

  -- Current leading candidate party at this scope
  leading_party_short_name       VARCHAR(30),
  leading_votes                  BIGINT      NOT NULL DEFAULT 0,

  updated_at                     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (election_id, source, party_id, scope_type, scope_id)
);

-- Fast drill-down listing (e.g. all LGAs in a state, all states nationwide)
CREATE INDEX IF NOT EXISTS idx_err_scope_drilldown
  ON election_result_rollups (election_id, source, party_id, scope_type, parent_state_id);

-- 2. Per-party vote totals and won-unit counts across all 7 geographic tiers
CREATE TABLE IF NOT EXISTS election_party_vote_rollups (
  election_id                  INT         NOT NULL REFERENCES elections(id) ON DELETE CASCADE,
  election_group_id            INT         NOT NULL REFERENCES election_groups(id) ON DELETE CASCADE,
  source                       VARCHAR(10) NOT NULL CHECK (source IN ('agent', 'inec')),
  party_id                     SMALLINT    NOT NULL DEFAULT 0, -- owning control-center party (0 for 'inec')
  scope_type                   VARCHAR(30) NOT NULL CHECK (scope_type IN ('nationwide', 'state', 'senatorial_district', 'federal_constituency', 'state_constituency', 'lga', 'ward')),
  scope_id                     INT         NOT NULL DEFAULT 0, -- 0 for 'nationwide'
  party_short_name             VARCHAR(30) NOT NULL,

  vote_count                   BIGINT      NOT NULL DEFAULT 0,

  -- Won-unit counts across all 7 Nigerian geographic tiers
  polling_units_won            INT         NOT NULL DEFAULT 0,
  wards_won                    INT         NOT NULL DEFAULT 0,
  state_constituencies_won     INT         NOT NULL DEFAULT 0,
  lgas_won                     INT         NOT NULL DEFAULT 0,
  federal_constituencies_won   INT         NOT NULL DEFAULT 0,
  senatorial_districts_won     INT         NOT NULL DEFAULT 0,
  states_won                   INT         NOT NULL DEFAULT 0,

  is_leading                   BOOLEAN     NOT NULL DEFAULT FALSE,
  updated_at                   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (election_id, source, party_id, scope_type, scope_id, party_short_name)
);

-- Fast leaderboard ordering at any scope (Overview Hero, /party-totals, Candidates)
CREATE INDEX IF NOT EXISTS idx_epvr_leaderboard
  ON election_party_vote_rollups (election_id, source, party_id, scope_type, scope_id, vote_count DESC);

-- 3. Dirty-ward queue for throttled live election-day incremental rollups
CREATE TABLE IF NOT EXISTS election_rollup_dirty_queue (
  election_id             INT         NOT NULL REFERENCES elections(id) ON DELETE CASCADE,
  source                  VARCHAR(10) NOT NULL CHECK (source IN ('agent', 'inec')),
  party_id                SMALLINT    NOT NULL DEFAULT 0,
  ward_id                 INT         NOT NULL,
  lga_id                  INT         NOT NULL,
  state_constituency_id   INT,
  federal_constituency_id INT,
  senatorial_district_id  INT,
  state_id                SMALLINT    NOT NULL,
  marked_at               TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (election_id, source, party_id, ward_id)
);





-- 4. Auto-enrolled parties for per-party INEC flag outcome rollups (won/lost on flagged PUs)
CREATE TABLE IF NOT EXISTS election_flag_rollup_parties (
  election_id  INT         NOT NULL REFERENCES elections(id) ON DELETE CASCADE,
  party_id     SMALLINT    NOT NULL REFERENCES parties(id) ON DELETE CASCADE,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (election_id, party_id)
);

-- 5. Sparse per-flag-code rollups across all 7 geographic tiers.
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
DROP TABLE IF EXISTS election_rollup_dirty_queue;
DROP TABLE IF EXISTS election_party_vote_rollups;
DROP TABLE IF EXISTS election_result_rollups;
