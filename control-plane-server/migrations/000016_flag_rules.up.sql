ALTER TABLE flags ADD COLUMN IF NOT EXISTS rules JSONB NOT NULL DEFAULT '[]';

UPDATE flags
SET rules = jsonb_build_array(
        CASE
            WHEN expression IS NULL THEN jsonb_build_object(
                    'id', rtrim(translate(encode(uuid_send(gen_random_uuid()), 'base64'), '+/', '-_'), '='),
                    'value', value::jsonb)
            ELSE jsonb_build_object(
                    'id', rtrim(translate(encode(uuid_send(gen_random_uuid()), 'base64'), '+/', '-_'), '='),
                    'expression', expression,
                    'value', value::jsonb)
            END);

ALTER TABLE flags ALTER COLUMN rules DROP DEFAULT;
ALTER TABLE flags DROP COLUMN IF EXISTS expression, DROP COLUMN IF EXISTS value;
