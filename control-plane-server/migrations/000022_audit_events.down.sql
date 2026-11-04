DELETE FROM api_key_scopes WHERE action_id IN (SELECT id FROM actions WHERE name = 'audit_log:read');
DELETE FROM actions WHERE name = 'audit_log:read';

DROP TABLE IF EXISTS audit_events;
