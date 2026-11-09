DELETE FROM api_key_scopes WHERE action_id IN (SELECT id FROM actions WHERE name = 'change_request:approve');
DELETE FROM actions WHERE name = 'change_request:approve';

DROP TABLE IF EXISTS change_requests;

ALTER TABLE environments DROP COLUMN IF EXISTS protected;
