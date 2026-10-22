CREATE TABLE IF NOT EXISTS invitations
(
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id  BIGINT       NOT NULL REFERENCES projects (id),
    email       VARCHAR(255) NOT NULL,
    role_id     BIGINT       NOT NULL REFERENCES roles (id),
    token_hash  VARCHAR(64)  NOT NULL,
    expires_at  TIMESTAMPTZ  NOT NULL,
    accepted_at TIMESTAMPTZ,
    is_deleted  BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by  BIGINT       NOT NULL REFERENCES users (id),
    updated_by  BIGINT REFERENCES users (id),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ,
    CONSTRAINT invitations_token_hash_key UNIQUE (token_hash)
);

CREATE UNIQUE INDEX IF NOT EXISTS invitations_project_id_email_key ON invitations (project_id, lower(email)) WHERE accepted_at IS NULL AND NOT is_deleted;

CREATE OR REPLACE TRIGGER update_invitations_updated_at
    BEFORE UPDATE
    ON invitations
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

INSERT INTO permissions (name, description)
VALUES ('member:invite', 'Invite people to the project and manage pending invitations');

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
         JOIN permissions p ON p.name = 'member:invite'
WHERE r.name = 'OWNER';
