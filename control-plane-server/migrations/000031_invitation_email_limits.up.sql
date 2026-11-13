CREATE INDEX IF NOT EXISTS invitations_created_by_created_at_idx ON invitations (created_by, created_at);
CREATE INDEX IF NOT EXISTS invitations_email_created_at_idx ON invitations (lower(email), created_at);
CREATE INDEX IF NOT EXISTS organization_invitations_created_by_created_at_idx ON organization_invitations (created_by, created_at);
CREATE INDEX IF NOT EXISTS organization_invitations_email_created_at_idx ON organization_invitations (lower(email), created_at);
