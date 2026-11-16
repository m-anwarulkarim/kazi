-- ============================================================================
-- Migration 000001: Enable Required PostgreSQL Extensions
-- ============================================================================

-- PostGIS for geographic/spatial queries (driver locations, delivery zones)
CREATE EXTENSION IF NOT EXISTS postgis;

-- UUID generation (gen_random_uuid for UUID v7 style)
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Trigram matching for fuzzy text search (product/restaurant name search)
CREATE EXTENSION IF NOT EXISTS pg_trgm;
