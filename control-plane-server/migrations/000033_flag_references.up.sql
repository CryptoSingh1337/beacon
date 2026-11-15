ALTER TABLE flags
    ADD COLUMN IF NOT EXISTS segment_keys    JSONB NOT NULL DEFAULT '[]',
    ADD COLUMN IF NOT EXISTS attribute_paths JSONB NOT NULL DEFAULT '[]';

CREATE INDEX IF NOT EXISTS flags_segment_keys_idx ON flags USING GIN (segment_keys) WHERE NOT is_deleted;
CREATE INDEX IF NOT EXISTS flags_attribute_paths_idx ON flags USING GIN (attribute_paths) WHERE NOT is_deleted;
