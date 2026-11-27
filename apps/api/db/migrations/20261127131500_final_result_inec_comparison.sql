-- +goose Up
ALTER TABLE election_polling_unit_final_results
  ADD COLUMN IF NOT EXISTS matches_inec BOOLEAN,
  ADD COLUMN IF NOT EXISTS inec_mismatch_reason TEXT;

CREATE INDEX IF NOT EXISTS idx_pu_final_results_matches_inec
  ON election_polling_unit_final_results (election_id, matches_inec)
  WHERE matches_inec = FALSE;

-- +goose Down
DROP INDEX IF EXISTS idx_pu_final_results_matches_inec;

ALTER TABLE election_polling_unit_final_results
  DROP COLUMN IF EXISTS inec_mismatch_reason,
  DROP COLUMN IF EXISTS matches_inec;
