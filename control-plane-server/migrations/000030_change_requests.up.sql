ALTER TABLE environments ADD COLUMN IF NOT EXISTS protected BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE IF NOT EXISTS change_requests
(
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id     BIGINT       NOT NULL REFERENCES projects (id),
    environment_id BIGINT REFERENCES environments (id),
    type           VARCHAR(255) NOT NULL,
    status         VARCHAR(255) NOT NULL,
    target_name    VARCHAR(255) NOT NULL,
    change         JSONB        NOT NULL,
    is_deleted     BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by     BIGINT       NOT NULL REFERENCES users (id),
    updated_by     BIGINT REFERENCES users (id),
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS change_requests_project_id_id_idx ON change_requests (project_id, id) WHERE NOT is_deleted;

CREATE OR REPLACE TRIGGER update_change_requests_updated_at
    BEFORE UPDATE
    ON change_requests
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

INSERT INTO actions (name, description)
VALUES ('change_request:approve', 'Approve or close change requests in a protected environment');
