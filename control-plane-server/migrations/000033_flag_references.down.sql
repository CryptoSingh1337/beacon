DROP INDEX IF EXISTS flags_attribute_paths_idx;
DROP INDEX IF EXISTS flags_segment_keys_idx;

ALTER TABLE flags DROP COLUMN IF EXISTS attribute_paths, DROP COLUMN IF EXISTS segment_keys;
