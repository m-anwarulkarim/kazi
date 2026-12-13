-- 000195_sourcing_serpapi_adapters.up.sql
-- Allow SerpApi Google Shopping and SerpApi Amazon Tier-2 Partner API adapters.

ALTER TABLE partner_api_sources
    DROP CONSTRAINT IF EXISTS partner_api_sources_adapter_type_check;

ALTER TABLE partner_api_sources
    ADD CONSTRAINT partner_api_sources_adapter_type_check
    CHECK (adapter_type IN (
        'shopify',
        'woocommerce',
        'rest_json',
        'affiliate_feed',
        'serpapi_shopping',
        'serpapi_amazon',
        'custom'
    ));
