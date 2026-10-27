CREATE TABLE IF NOT EXISTS organizations
(
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    key        VARCHAR(22)  NOT NULL,
    name       VARCHAR(255) NOT NULL,
    is_deleted BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by BIGINT       NOT NULL REFERENCES users (id),
    updated_by BIGINT REFERENCES users (id),
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS organizations_key_key ON organizations (key);

CREATE TABLE IF NOT EXISTS organization_members
(
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    organization_id BIGINT       NOT NULL REFERENCES organizations (id),
    user_id         BIGINT       NOT NULL REFERENCES users (id),
    role            VARCHAR(255) NOT NULL,
    is_deleted      BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by      BIGINT       NOT NULL REFERENCES users (id),
    updated_by      BIGINT REFERENCES users (id),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS organization_members_organization_id_user_id_key ON organization_members (organization_id, user_id) WHERE NOT is_deleted;
CREATE INDEX IF NOT EXISTS organization_members_user_id_idx ON organization_members (user_id);

CREATE TABLE IF NOT EXISTS organization_invitations
(
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    organization_id BIGINT       NOT NULL REFERENCES organizations (id),
    email           VARCHAR(255) NOT NULL,
    role            VARCHAR(255) NOT NULL,
    token_hash      VARCHAR(64)  NOT NULL,
    expires_at      TIMESTAMPTZ  NOT NULL,
    accepted_at     TIMESTAMPTZ,
    is_deleted      BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by      BIGINT       NOT NULL REFERENCES users (id),
    updated_by      BIGINT REFERENCES users (id),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ,
    CONSTRAINT organization_invitations_token_hash_key UNIQUE (token_hash)
);

CREATE UNIQUE INDEX IF NOT EXISTS organization_invitations_organization_id_email_key ON organization_invitations (organization_id, lower(email)) WHERE accepted_at IS NULL AND NOT is_deleted;

CREATE OR REPLACE TRIGGER update_organizations_updated_at
    BEFORE UPDATE
    ON organizations
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE TRIGGER update_organization_members_updated_at
    BEFORE UPDATE
    ON organization_members
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE TRIGGER update_organization_invitations_updated_at
    BEFORE UPDATE
    ON organization_invitations
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

INSERT INTO organizations (key, name, is_deleted, created_by, created_at)
SELECT rtrim(translate(encode(uuid_send(gen_random_uuid()), 'base64'), '+/', '-_'), '='), u.name, u.is_deleted, u.id, now()
FROM users u;

INSERT INTO organization_members (organization_id, user_id, role, created_by, created_at)
SELECT o.id, o.created_by, 'OWNER', o.created_by, o.created_at
FROM organizations o;

ALTER TABLE projects ADD COLUMN IF NOT EXISTS organization_id BIGINT REFERENCES organizations (id);

UPDATE projects p
SET organization_id = COALESCE(
        (SELECT o.id
         FROM project_members pm
                  JOIN member_roles mr ON mr.member_id = pm.id AND NOT mr.is_deleted
                  JOIN roles r ON r.id = mr.role_id AND r.project_id IS NULL AND r.name = 'OWNER'
                  JOIN organizations o ON o.created_by = pm.user_id
         WHERE pm.project_id = p.id
           AND NOT pm.is_deleted
         ORDER BY pm.created_at, pm.id
         LIMIT 1),
        (SELECT o.id FROM organizations o WHERE o.created_by = p.created_by));

ALTER TABLE projects ALTER COLUMN organization_id SET NOT NULL;
CREATE INDEX IF NOT EXISTS projects_organization_id_idx ON projects (organization_id);

INSERT INTO organization_members (organization_id, user_id, role, created_by, created_at)
SELECT DISTINCT ON (p.organization_id, pm.user_id) p.organization_id, pm.user_id, 'MEMBER', pm.created_by, pm.created_at
FROM project_members pm
         JOIN projects p ON p.id = pm.project_id AND NOT p.is_deleted
WHERE NOT pm.is_deleted
ORDER BY p.organization_id, pm.user_id, pm.created_at
ON CONFLICT (organization_id, user_id) WHERE NOT is_deleted DO NOTHING;
