-- +goose Up
-- Tracks assigned full-day demo script & playback progress per simulated agent/supervisor.
CREATE TABLE IF NOT EXISTS simulation_script_runs (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  election_group_id INT NOT NULL REFERENCES election_groups(id) ON DELETE CASCADE,
  party_id SMALLINT NOT NULL REFERENCES parties(id) ON DELETE CASCADE,
  role_type VARCHAR(50) NOT NULL CHECK (
    role_type IN (
      'polling_agent',
      'ward_election_supervisor',
      'lga_election_supervisor',
      'state_election_supervisor'
    )
  ),
  assignment_id BIGINT,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  state_id SMALLINT NOT NULL REFERENCES c_states(id) ON DELETE CASCADE,
  polling_unit_id INTEGER REFERENCES polling_units(id) ON DELETE CASCADE,
  script_id INT NOT NULL,
  script_kind VARCHAR(50) NOT NULL,
  current_step INT NOT NULL DEFAULT 0,
  total_steps INT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  CONSTRAINT uq_simulation_script_run_unit UNIQUE (election_group_id, user_id, role_type)
);

CREATE INDEX idx_sim_script_runs_scope
  ON simulation_script_runs (election_group_id, party_id, state_id);

CREATE INDEX idx_sim_script_runs_pending
  ON simulation_script_runs (election_group_id, party_id)
  WHERE current_step < total_steps;

-- +goose Down
DROP TABLE IF EXISTS simulation_script_runs;
