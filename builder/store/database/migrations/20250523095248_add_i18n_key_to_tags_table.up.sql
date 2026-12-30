SET statement_timeout = 0;

--bun:split

ALTER TABLE tags ADD COLUMN IF NOT EXISTS i18n_key VARCHAR;

UPDATE tags
SET i18n_key = CASE
    -- Only these tags use the display name as the translation key.
    WHEN show_name <> '' AND (
        category IN ('license', 'program_language', 'runtime_framework', 'resource')
        OR name IN ('benchmark', 'agent-ui')
    ) THEN show_name
    ELSE name
END
WHERE built_in is true;