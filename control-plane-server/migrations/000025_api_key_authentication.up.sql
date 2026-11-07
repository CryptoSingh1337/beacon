ALTER TABLE audit_events ADD COLUMN IF NOT EXISTS api_key_id BIGINT REFERENCES api_keys (id);

CREATE OR REPLACE TRIGGER update_api_keys_updated_at
    BEFORE UPDATE
    ON api_keys
    FOR EACH ROW
    WHEN (OLD.last_used_at IS NOT DISTINCT FROM NEW.last_used_at)
EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE TRIGGER update_user_api_keys_updated_at
    BEFORE UPDATE
    ON user_api_keys
    FOR EACH ROW
    WHEN (OLD.last_used_at IS NOT DISTINCT FROM NEW.last_used_at)
EXECUTE FUNCTION update_updated_at_column();
