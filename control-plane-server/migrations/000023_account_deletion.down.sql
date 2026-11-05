DELETE FROM user_identities WHERE is_deleted;

DROP INDEX IF EXISTS user_identities_provider_subject_key;

ALTER TABLE user_identities ADD CONSTRAINT user_identities_provider_subject_key UNIQUE (provider, provider_subject);

ALTER TABLE user_identities DROP COLUMN IF EXISTS is_deleted;
