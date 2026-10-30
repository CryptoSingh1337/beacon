ALTER TABLE flags ADD COLUMN IF NOT EXISTS expression TEXT, ADD COLUMN IF NOT EXISTS value TEXT;

UPDATE flags
SET expression = rules -> 0 ->> 'expression',
    value      = COALESCE((rules -> 0 -> 'value')::text,
                          CASE type
                              WHEN 'BOOLEAN' THEN 'false'
                              WHEN 'STRING' THEN '""'
                              WHEN 'NUMBER' THEN '0'
                              ELSE '{}'
                              END);

ALTER TABLE flags ALTER COLUMN value SET NOT NULL;
ALTER TABLE flags DROP COLUMN IF EXISTS rules;
