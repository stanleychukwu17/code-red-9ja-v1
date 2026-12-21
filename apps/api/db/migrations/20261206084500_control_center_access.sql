-- +goose Up

CREATE TABLE IF NOT EXISTS control_center_access (
  id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  user_id BIGINT REFERENCES users(id) ON DELETE CASCADE NOT NULL,
  party_id SMALLINT REFERENCES parties(id) ON DELETE CASCADE NOT NULL,
  data_source_party_id SMALLINT REFERENCES parties(id) ON DELETE SET NULL, -- optional shared pool override (e.g. IND) for field-data reads
  election_group_id INT REFERENCES election_groups(id) ON DELETE CASCADE NOT NULL,
  scope VARCHAR(20) NOT NULL CHECK (scope IN ('national', 'state')),
  state_id SMALLINT REFERENCES c_states(id) ON DELETE CASCADE,
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  expires_at TIMESTAMPTZ,
  granted_by BIGINT REFERENCES users(id) ON DELETE SET NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT uq_control_center_access_user_party_eg UNIQUE (user_id, party_id, election_group_id),
  CONSTRAINT chk_cca_no_self_data_source CHECK (data_source_party_id IS NULL OR data_source_party_id <> party_id)
);

-- +goose Down
DROP TABLE IF EXISTS control_center_access;
