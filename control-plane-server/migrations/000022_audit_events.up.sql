CREATE TABLE IF NOT EXISTS audit_events
(
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    organization_id BIGINT REFERENCES organizations (id),
    project_id      BIGINT REFERENCES projects (id),
    environment_id  BIGINT REFERENCES environments (id),
    type            VARCHAR(255) NOT NULL,
    target_id       BIGINT       NOT NULL,
    target_name     VARCHAR(255) NOT NULL,
    created_by      BIGINT       NOT NULL REFERENCES users (id),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS audit_events_project_id_id_idx ON audit_events (project_id, id) WHERE project_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS audit_events_organization_id_id_idx ON audit_events (organization_id, id) WHERE organization_id IS NOT NULL;

INSERT INTO actions (name, description)
VALUES ('project_audit_log:read', 'Read the project''s audit log');
