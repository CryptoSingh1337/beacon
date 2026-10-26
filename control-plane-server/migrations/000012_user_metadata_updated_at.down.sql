CREATE OR REPLACE TRIGGER update_user_metadata_updated_at
    BEFORE UPDATE
    ON user_metadata
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
