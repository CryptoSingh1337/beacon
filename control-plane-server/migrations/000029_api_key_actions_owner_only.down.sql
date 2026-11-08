UPDATE actions SET is_deleted = FALSE WHERE name IN ('api_key:read', 'api_key:create', 'api_key:revoke');
