ALTER TABLE audit_events
    DROP COLUMN IF EXISTS mcp_id,
    DROP COLUMN IF EXISTS mcp_name;
