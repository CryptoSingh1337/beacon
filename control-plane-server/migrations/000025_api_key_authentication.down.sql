CREATE OR REPLACE TRIGGER update_user_api_keys_updated_at
    BEFORE UPDATE
    ON user_api_keys
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE TRIGGER update_api_keys_updated_at
    BEFORE UPDATE
    ON api_keys
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

ALTER TABLE audit_events DROP COLUMN IF EXISTS api_key_id;
