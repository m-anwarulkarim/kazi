-- 000225_fix_utf8_mojibake_across_catalog_and_marketing.up.sql
-- Pure-ASCII lossless repair for UTF-8 strings double-encoded via Windows-1252 / Latin-1
-- across coupons, claimable_offers, ads, ad_sets, products, master_products, categories,
-- modifier groups/options, and service_items. Containing zero non-ASCII literals ensures
-- shell stdin / pipe encodings can never corrupt this migration.

CREATE OR REPLACE FUNCTION kazi_fix_cp1252_utf8(src text)
RETURNS text
LANGUAGE plpgsql
IMMUTABLE
AS $$
DECLARE
    b bytea := ''::bytea;
    ch text;
    cp int;
    bval int;
    i int;
    pat text := '(' || chr(224) || chr(166) || '|' || chr(224) || chr(167) || '|' ||
                chr(194) || chr(163) || '|' || chr(226) || chr(8364) || '|' ||
                chr(226) || chr(732) || ')';
BEGIN
    IF src IS NULL OR src !~ pat THEN
        RETURN src;
    END IF;

    FOR i IN 1..char_length(src) LOOP
        ch := substr(src, i, 1);
        cp := ascii(ch);
        IF cp <= 255 THEN
            bval := cp;
        ELSE
            bval := CASE cp
                WHEN 8364 THEN 128
                WHEN 8218 THEN 130
                WHEN 402  THEN 131
                WHEN 8222 THEN 132
                WHEN 8230 THEN 133
                WHEN 8224 THEN 134
                WHEN 8225 THEN 135
                WHEN 710  THEN 136
                WHEN 8240 THEN 137
                WHEN 352  THEN 138
                WHEN 8249 THEN 139
                WHEN 338  THEN 140
                WHEN 381  THEN 142
                WHEN 8216 THEN 145
                WHEN 8217 THEN 146
                WHEN 8220 THEN 147
                WHEN 8221 THEN 148
                WHEN 8226 THEN 149
                WHEN 8211 THEN 150
                WHEN 8212 THEN 151
                WHEN 732  THEN 152
                WHEN 8482 THEN 153
                WHEN 353  THEN 154
                WHEN 8250 THEN 155
                WHEN 339  THEN 156
                WHEN 382  THEN 158
                WHEN 376  THEN 159
                ELSE -1
            END;
        END IF;

        IF bval < 0 THEN
            -- Mixed already-decoded Unicode + partial mojibake tokens fallback
            RETURN replace(
                replace(
                    replace(
                        replace(
                            replace(
                                src,
                                chr(224) || chr(167) || chr(179), convert_from('\xe0a7b3'::bytea, 'UTF8')
                            ),
                            chr(194) || chr(163), convert_from('\xc2a3'::bytea, 'UTF8')
                        ),
                        chr(226) || chr(8364) || chr(8221), convert_from('\xe28094'::bytea, 'UTF8')
                    ),
                    chr(226) || chr(8364) || chr(8220), convert_from('\xe28093'::bytea, 'UTF8')
                ),
                chr(226) || chr(732) || chr(8230), convert_from('\xe29885'::bytea, 'UTF8')
            );
        END IF;

        b := b || set_byte('\x00'::bytea, 0, bval);
    END LOOP;

    RETURN convert_from(b, 'UTF8');
EXCEPTION WHEN OTHERS THEN
    RETURN src;
END;
$$;

DO $$
DECLARE
    r RECORD;
    pat text := '(' || chr(224) || chr(166) || '|' || chr(224) || chr(167) || '|' ||
                chr(194) || chr(163) || '|' || chr(226) || chr(8364) || '|' ||
                chr(226) || chr(732) || ')';
BEGIN
    -- 1. Repair all affected VARCHAR / TEXT columns in public tables (excluding views)
    FOR r IN
        SELECT c.table_name, c.column_name
        FROM information_schema.columns c
        JOIN information_schema.tables t
          ON t.table_schema = c.table_schema AND t.table_name = c.table_name
        WHERE c.table_schema = 'public'
          AND t.table_type = 'BASE TABLE'
          AND c.table_name <> 'schema_migrations'
          AND c.data_type IN ('character varying', 'text')
        ORDER BY c.table_name, c.column_name
    LOOP
        EXECUTE format(
            'UPDATE %I SET %I = kazi_fix_cp1252_utf8(%I) WHERE %I ~ $1 AND kazi_fix_cp1252_utf8(%I) IS DISTINCT FROM %I',
            r.table_name, r.column_name, r.column_name, r.column_name, r.column_name, r.column_name
        ) USING pat;
    END LOOP;

    -- 2. Repair all affected JSONB columns in public tables
    FOR r IN
        SELECT c.table_name, c.column_name
        FROM information_schema.columns c
        JOIN information_schema.tables t
          ON t.table_schema = c.table_schema AND t.table_name = c.table_name
        WHERE c.table_schema = 'public'
          AND t.table_type = 'BASE TABLE'
          AND c.table_name <> 'schema_migrations'
          AND c.data_type = 'jsonb'
        ORDER BY c.table_name, c.column_name
    LOOP
        EXECUTE format(
            'UPDATE %I SET %I = kazi_fix_cp1252_utf8(%I::text)::jsonb WHERE %I::text ~ $1 AND kazi_fix_cp1252_utf8(%I::text) IS DISTINCT FROM %I::text',
            r.table_name, r.column_name, r.column_name, r.column_name, r.column_name, r.column_name
        ) USING pat;
    END LOOP;
END;
$$;

DROP FUNCTION IF EXISTS kazi_fix_cp1252_utf8(text);
