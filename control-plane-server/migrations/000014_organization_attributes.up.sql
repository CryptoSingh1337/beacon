CREATE TABLE IF NOT EXISTS organization_attributes
(
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    organization_id BIGINT       NOT NULL REFERENCES organizations (id),
    key             VARCHAR(255) NOT NULL,
    value           TEXT         NOT NULL,
    is_deleted      BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS organization_attributes_organization_id_key_key ON organization_attributes (organization_id, key) WHERE NOT is_deleted;
