UPDATE actions SET is_deleted = TRUE WHERE name IN ('api_key:read', 'api_key:create', 'api_key:revoke');
