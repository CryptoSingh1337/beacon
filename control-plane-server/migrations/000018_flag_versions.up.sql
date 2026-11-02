CREATE TABLE IF NOT EXISTS flag_versions
(
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    flag_id    BIGINT      NOT NULL REFERENCES flags (id),
    version    INTEGER     NOT NULL,
    snapshot   JSONB       NOT NULL,
    created_by BIGINT      NOT NULL REFERENCES users (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS flag_versions_flag_id_version_key ON flag_versions (flag_id, version);

INSERT INTO flag_versions (flag_id, version, snapshot, created_by, created_at)
SELECT id,
       version,
       jsonb_build_object('schema', 'v1', 'name', name, 'description', description, 'rules', rules,
                          'starts_at', starts_at, 'ends_at', ends_at),
       COALESCE(updated_by, created_by),
       COALESCE(updated_at, created_at)
FROM flags
WHERE NOT is_deleted;
