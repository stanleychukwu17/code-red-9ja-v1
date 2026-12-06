-- +goose Up

CREATE TABLE IF NOT EXISTS control_center_access (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  user_id BIGINT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
  party_id SMALLINT REFERENCES parties(id) ON DELETE CASCADE NOT NULL,
  election_group_id INT REFERENCES election_groups(id) ON DELETE CASCADE NOT NULL,
  scope VARCHAR(20) NOT NULL CHECK (scope IN ('national', 'state', 'lga', 'ward')),
  state_id SMALLINT REFERENCES c_states(id) ON DELETE CASCADE,
  lga_id INT REFERENCES lgas(id) ON DELETE CASCADE,
  ward_id INT REFERENCES wards(id) ON DELETE CASCADE,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  expires_at TIMESTAMPTZ,
  granted_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT uq_control_center_access_user_party_eg UNIQUE (user_id, party_id, election_group_id)
);

-- +goose Down
DROP TABLE IF EXISTS control_center_access;
