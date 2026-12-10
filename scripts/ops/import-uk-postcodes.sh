#!/usr/bin/env bash
# Imports UK postcodes into the uk_postcodes table (see migration 000152) for the
# offline-first GET /geo/postcode/search lookup.
#
# Expected input: a CSV with header row and columns, in this exact order:
#   postcode,lat,lng,district,town,county
# district/town/county may be empty. Two common sources produce this shape:
#   1. Postcodes.io bulk CSV export (https://postcodes.io/docs/bulk-lookups) --
#      already ships postcode/latitude/longitude; rename/reorder columns to match.
#   2. OS Code-Point Open (https://osdatahub.os.uk/downloads/open/CodePointOpen) --
#      ships OSGB36 eastings/northings, NOT lat/lng. Convert those to WGS84 lat/lng
#      first (e.g. with a local script using the `proj`/`pyproj` OSGB36->WGS84
#      transform) before running this importer; this script does not do that
#      conversion itself.
#
# Usage: ./scripts/ops/import-uk-postcodes.sh <path-to-csv>
set -euo pipefail
CSV_FILE="${1:?Usage: ./scripts/ops/import-uk-postcodes.sh <path-to-csv>}"
[ -f "$CSV_FILE" ] || { echo "[KAZI] CSV file not found: $CSV_FILE" >&2; exit 1; }

echo "[KAZI] Importing UK postcodes from $CSV_FILE..."

# Everything below runs as ONE psql session (TEMP TABLE is connection-scoped, so the
# staging table, the \copy, and the final INSERT must all share a single invocation).
{
  cat <<'SQL_HEADER'
CREATE TEMP TABLE uk_postcodes_staging (
  postcode VARCHAR(10),
  lat      DOUBLE PRECISION,
  lng      DOUBLE PRECISION,
  district VARCHAR(120),
  town     VARCHAR(120),
  county   VARCHAR(120)
);
\copy uk_postcodes_staging (postcode, lat, lng, district, town, county) FROM STDIN WITH (FORMAT csv, HEADER true)
SQL_HEADER
  cat "$CSV_FILE"
  cat <<'SQL_FOOTER'
INSERT INTO uk_postcodes (postcode, postcode_norm, lat, lng, district, town, county)
SELECT
  postcode,
  upper(regexp_replace(postcode, '\s+', '', 'g')) AS postcode_norm,
  lat, lng, district, town, county
FROM uk_postcodes_staging
WHERE postcode IS NOT NULL AND lat IS NOT NULL AND lng IS NOT NULL
ON CONFLICT (postcode) DO UPDATE SET
  postcode_norm = EXCLUDED.postcode_norm,
  lat = EXCLUDED.lat,
  lng = EXCLUDED.lng,
  district = EXCLUDED.district,
  town = EXCLUDED.town,
  county = EXCLUDED.county;
SQL_FOOTER
} | docker exec -i kazi_postgres psql -U "${DB_USER:-postgres}" -d "${DB_NAME:-delivery_db}"

echo "[KAZI] UK postcode import complete."
