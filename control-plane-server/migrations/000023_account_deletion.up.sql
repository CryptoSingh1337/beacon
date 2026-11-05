ALTER TABLE user_identities ADD COLUMN IF NOT EXISTS is_deleted BOOLEAN NOT NULL DEFAULT FALSE;

ALTER TABLE user_identities DROP CONSTRAINT IF EXISTS user_identities_provider_subject_key;

CREATE UNIQUE INDEX IF NOT EXISTS user_identities_provider_subject_key ON user_identities (provider, provider_subject) WHERE NOT is_deleted;
