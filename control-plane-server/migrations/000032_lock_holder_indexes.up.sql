CREATE INDEX IF NOT EXISTS change_requests_project_id_status_idx ON change_requests (project_id, status) WHERE NOT is_deleted;
CREATE INDEX IF NOT EXISTS invitations_role_id_idx ON invitations (role_id) WHERE accepted_at IS NULL AND NOT is_deleted;
