CREATE INDEX IF NOT EXISTS flags_environment_id_id_idx ON flags (environment_id, id) WHERE NOT is_deleted;
