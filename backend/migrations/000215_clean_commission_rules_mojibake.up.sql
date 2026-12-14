-- 000215_clean_commission_rules_mojibake.up.sql
-- Repairs Windows-1252 / Latin-1 UTF-8 mojibake (e.g. "â€”" -> "—", "â€“" -> "–", "â€™" -> "’")
-- in commission_rules.name using pure Unicode codepoints so shell pipe encoding can never corrupt it.

UPDATE commission_rules
SET
    name = REPLACE(
        REPLACE(
            REPLACE(
                REPLACE(
                    name,
                    chr(226) || chr(8364) || chr(8221), -- â€” (CP1252 mojibake for U+2014)
                    chr(8212)                           -- —
                ),
                chr(226) || chr(128) || chr(148),       -- Latin-1 mojibake for U+2014
                chr(8212)                               -- —
            ),
            chr(226) || chr(8364) || chr(8220),         -- â€“ (CP1252 mojibake for U+2013)
            chr(8211)                                   -- –
        ),
        chr(226) || chr(8364) || chr(8482),             -- â€™ (CP1252 mojibake for U+2019)
        chr(8217)                                       -- ’
    ),
    updated_at = NOW()
WHERE name LIKE '%' || chr(226) || chr(8364) || '%'
   OR name LIKE '%' || chr(226) || chr(128) || '%';
