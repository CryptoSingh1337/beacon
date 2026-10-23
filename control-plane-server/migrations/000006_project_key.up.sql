ALTER TABLE projects ADD COLUMN IF NOT EXISTS key VARCHAR(22) NOT NULL
    DEFAULT rtrim(translate(encode(uuid_send(gen_random_uuid()), 'base64'), '+/', '-_'), '=');
ALTER TABLE projects ALTER COLUMN key DROP DEFAULT;

CREATE UNIQUE INDEX IF NOT EXISTS projects_key_key ON projects (key);
