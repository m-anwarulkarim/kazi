package sourcing

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/config"
	"github.com/kazi/delivery-platform/internal/search"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const searchCacheTTL = 30 * time.Minute

type Engine struct {
	db           *gorm.DB
	rdb          *redis.Client
	searchClient *search.SearchClient
	aiProvider   aicore.AIProvider
	cfg          *config.Config
}

func NewEngine(
	db *gorm.DB,
	rdb *redis.Client,
	searchClient *search.SearchClient,
	aiProvider aicore.AIProvider,
	cfg *config.Config,
) *Engine {
	return &Engine{
		db:           db,
		rdb:          rdb,
		searchClient: searchClient,
		aiProvider:   aiProvider,
		cfg:          cfg,
	}
}

func (e *Engine) resolveTargetCountryAndCurrency(ctx context.Context, req SearchRequest) (countryID *uuid.UUID, countryCode, currency string) {
	countryID = req.CountryID
	countryCode = strings.ToUpper(strings.TrimSpace(req.CountryCode))
	currency = "BDT"

	if e.db == nil {
		if countryCode == "GB" {
			return nil, "GB", "GBP"
		}
		if countryCode == "" {
			countryCode = "BD"
		}
		return nil, countryCode, currency
	}

	// Derive country_id from scope if scope_type is country/zone/merchant
	if countryID == nil && req.ScopeID != nil && *req.ScopeID != uuid.Nil {
		switch strings.ToLower(req.ScopeType) {
		case "country":
			id := *req.ScopeID
			countryID = &id
		case "zone":
			var cidStr string
			if err := e.db.WithContext(ctx).Raw(`SELECT country_id FROM zones WHERE id = ? LIMIT 1`, *req.ScopeID).Scan(&cidStr).Error; err == nil {
				if cid, parseErr := uuid.Parse(strings.TrimSpace(cidStr)); parseErr == nil && cid != uuid.Nil {
					countryID = &cid
				}
			}
		case "merchant":
			var cidStr string
			if err := e.db.WithContext(ctx).Raw(`SELECT country_id FROM merchants WHERE id = ? LIMIT 1`, *req.ScopeID).Scan(&cidStr).Error; err == nil {
				if cid, parseErr := uuid.Parse(strings.TrimSpace(cidStr)); parseErr == nil && cid != uuid.Nil {
					countryID = &cid
				}
			}
		}
	}

	var cRow struct {
		ID       uuid.UUID `gorm:"column:id"`
		Code     string    `gorm:"column:code"`
		Currency string    `gorm:"column:currency"`
	}
	if countryID != nil && *countryID != uuid.Nil {
		_ = e.db.WithContext(ctx).Raw(`SELECT id, UPPER(code) AS code, COALESCE(NULLIF(UPPER(currency_code),''), NULLIF(UPPER(currency),''), 'BDT') AS currency FROM countries WHERE id = ? LIMIT 1`, *countryID).Scan(&cRow).Error
	} else if countryCode != "" {
		_ = e.db.WithContext(ctx).Raw(`SELECT id, UPPER(code) AS code, COALESCE(NULLIF(UPPER(currency_code),''), NULLIF(UPPER(currency),''), 'BDT') AS currency FROM countries WHERE UPPER(code) = ? LIMIT 1`, countryCode).Scan(&cRow).Error
	}
	if cRow.ID != uuid.Nil {
		id := cRow.ID
		return &id, cRow.Code, cRow.Currency
	}
	if countryCode == "" {
		countryCode = "BD"
	}
	return countryID, countryCode, currency
}

// Search runs the full 3-Tier Zero-Miss Sourcing orchestration pipeline.
func (e *Engine) Search(ctx context.Context, req SearchRequest) (*SearchResponse, error) {
	totalStart := time.Now()
	rawQ := strings.TrimSpace(req.Query)
	if rawQ == "" {
		return nil, fmt.Errorf("search query is required")
	}

	// Map explicit scope_type/scope_id into merchant/zone/country IDs for cascade resolution
	merchantID := req.MerchantID
	zoneID := req.ZoneID
	countryID := req.CountryID
	if req.ScopeID != nil && *req.ScopeID != uuid.Nil {
		id := *req.ScopeID
		switch strings.ToLower(strings.TrimSpace(req.ScopeType)) {
		case "merchant":
			merchantID = &id
		case "zone":
			zoneID = &id
		case "country":
			countryID = &id
		}
	}

	resolvedCountryID, targetCountry, targetCurrency := e.resolveTargetCountryAndCurrency(ctx, req)
	if countryID == nil {
		countryID = resolvedCountryID
	}

	settings, _ := ResolveEffectiveSettings(ctx, e.db, merchantID, zoneID, countryID)
	rates := LoadFXRates(ctx, e.db)
	fxCfg := LoadFXConfig(ctx, e.db)

	// Step 1: Query Normalization (Bangla/Banglish/typos -> clean query)
	normStart := time.Now()
	norm := NormalizeSearchQuery(ctx, e.aiProvider, rawQ, targetCountry)
	normMS := time.Since(normStart).Milliseconds()

	var priorBaseline int64
	if settings.GapSharingEnabled {
		priorBaseline = LookupPriorBaselineMinor(ctx, e.db, req.CustomerID, merchantID, norm.NormalizedQuery, targetCurrency, fxCfg)
	}

	// Step 2: Check 30-min Redis Cache
	scopeKey := settings.ScopeType
	if settings.ScopeID != nil {
		scopeKey += ":" + settings.ScopeID.String()
	}
	buyerCacheSuffix := ""
	if settings.GapSharingEnabled {
		if req.CustomerID != nil && *req.CustomerID != uuid.Nil {
			buyerCacheSuffix = ":c:" + req.CustomerID.String()
		} else if merchantID != nil && *merchantID != uuid.Nil {
			buyerCacheSuffix = ":m:" + merchantID.String()
		}
	}
	qHash := sha256.Sum256([]byte(strings.ToLower(norm.NormalizedQuery)))
	cacheKey := fmt.Sprintf("sourcing:search:v2:%s%s:%s:%t:%t:%s", scopeKey, buyerCacheSuffix, targetCountry, req.ForceAllTiers, req.ExternalOnly, hex.EncodeToString(qHash[:8]))

	if e.rdb != nil && !req.BypassCache {
		if cached, err := e.rdb.Get(ctx, cacheKey).Bytes(); err == nil && len(cached) > 0 {
			var cachedResp SearchResponse
			if err := json.Unmarshal(cached, &cachedResp); err == nil {
				cachedResp.CacheHit = true
				cachedResp.Timings.TotalMS = time.Since(totalStart).Milliseconds()
				return &cachedResp, nil
			}
		}
	}

	filtered := make([]FilteredCandidate, 0)

	// Step 3: Tier 1 — KAZI Internal Catalog (skipped when ExternalOnly is requested, e.g. Merchant External Importer)
	t1Start := time.Now()
	tier1 := []SourcingCandidate{}
	if !req.ExternalOnly {
		tier1 = searchTier1Internal(ctx, e.db, e.searchClient, norm.NormalizedQuery, countryID, merchantID, targetCurrency, settings, rates, req.MaxResults)
		if len(tier1) == 0 && !strings.EqualFold(norm.NormalizedQuery, rawQ) {
			tier1 = searchTier1Internal(ctx, e.db, e.searchClient, rawQ, countryID, merchantID, targetCurrency, settings, rates, req.MaxResults)
		}
	}
	t1MS := time.Since(t1Start).Milliseconds()

	// Step 4 & 5: Run Tier 2 (Partner APIs) + Tier 3 (SearXNG + Crawl4AI) concurrently
	// whenever ExternalOnly / ForceAllTiers is requested or Tier 1 has < 10 matches.
	wantExternal := req.ForceAllTiers || req.ExternalOnly || len(tier1) < 10
	runTier2 := req.ForceAllTiers || (settings.Tier2PartnerAPIsEnabled && wantExternal)
	runTier3 := req.ForceAllTiers || (settings.Tier3WebSearchEnabled && wantExternal)

	tier2 := []SourcingCandidate{}
	tier3 := []SourcingCandidate{}
	var t2Filt, t3Filt []FilteredCandidate
	var t2MS, t3MS int64

	var wg sync.WaitGroup
	if runTier2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			t2Start := time.Now()
			tier2, t2Filt = searchTier2PartnerAPIs(ctx, e.db, e.rdb, norm.NormalizedQuery, targetCountry, targetCurrency, settings, rates)
			t2MS = time.Since(t2Start).Milliseconds()
		}()
	} else if !settings.Tier2PartnerAPIsEnabled && len(tier1) == 0 {
		filtered = append(filtered, FilteredCandidate{
			Tier: 2, Stage: "tier_disabled", SourceDomain: "partner_apis",
			Reason: "Tier-2 Partner APIs disabled in resolved scope (" + settings.ScopeLabel + ")",
		})
	}

	if runTier3 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			t3Start := time.Now()
			cachedHits := SearchLocalSupplierCache(ctx, e.db, norm.NormalizedQuery, targetCountry, targetCurrency, settings, rates, 6)
			if len(cachedHits) >= 4 && !req.BypassCache {
				tier3 = cachedHits
				t3MS = time.Since(t3Start).Milliseconds()
				return
			}
			searxURL, crawlURL, crawlToken := "", "", ""
			if e.cfg != nil {
				searxURL = e.cfg.SearXNGURL
				crawlURL = e.cfg.Crawl4AIURL
				crawlToken = e.cfg.Crawl4AIAPIToken
			}
			liveTier3, liveFilt := searchTier3Web(ctx, e.db, e.aiProvider, norm, targetCountry, targetCurrency, settings, rates, searxURL, crawlURL, crawlToken)
			tier3 = append(cachedHits, liveTier3...)
			t3Filt = liveFilt
			t3MS = time.Since(t3Start).Milliseconds()
		}()
	} else if !settings.Tier3WebSearchEnabled && len(tier1) == 0 {
		filtered = append(filtered, FilteredCandidate{
			Tier: 3, Stage: "tier_disabled", SourceDomain: "web_search",
			Reason: "Tier-3 Web Search disabled in resolved scope (" + settings.ScopeLabel + ")",
		})
	}
	wg.Wait()
	if len(t2Filt) > 0 {
		filtered = append(filtered, t2Filt...)
	}
	if len(t3Filt) > 0 {
		filtered = append(filtered, t3Filt...)
	}

	// Combine, deduplicate by canonicalized (domain + title), and rank:
	// Tier 1 internal items first (when present), then all external items (Tier 2 & Tier 3)
	// strictly by lowest landed total price (TotalPriceMinor ASC).
	rawAccepted := make([]SourcingCandidate, 0, len(tier1)+len(tier2)+len(tier3))
	rawAccepted = append(rawAccepted, tier1...)
	rawAccepted = append(rawAccepted, tier2...)
	rawAccepted = append(rawAccepted, tier3...)

	dedupIdx := make(map[string]int, len(rawAccepted))
	accepted := make([]SourcingCandidate, 0, len(rawAccepted))
	for _, cand := range rawAccepted {
		dom := NormalizeDomain(cand.SourceURL)
		if dom == "" {
			dom = strings.ToLower(strings.TrimSpace(cand.SourceDomain))
		}
		dedupKey := dom + "|" + strings.ToLower(strings.Join(strings.Fields(cand.Title), " "))
		if existingIdx, ok := dedupIdx[dedupKey]; ok {
			curPrice := int64(0)
			if accepted[existingIdx].Pricing != nil {
				curPrice = accepted[existingIdx].Pricing.TotalPriceMinor
			}
			newPrice := int64(0)
			if cand.Pricing != nil {
				newPrice = cand.Pricing.TotalPriceMinor
			}
			if newPrice > 0 && (curPrice == 0 || newPrice < curPrice) {
				accepted[existingIdx] = cand
			}
			continue
		}
		dedupIdx[dedupKey] = len(accepted)
		accepted = append(accepted, cand)
	}

	sort.SliceStable(accepted, func(i, j int) bool {
		t1i := accepted[i].Tier == 1
		t1j := accepted[j].Tier == 1
		if t1i != t1j {
			return t1i
		}
		pi := int64(0)
		pj := int64(0)
		if accepted[i].Pricing != nil {
			pi = accepted[i].Pricing.TotalPriceMinor
		}
		if accepted[j].Pricing != nil {
			pj = accepted[j].Pricing.TotalPriceMinor
		}
		if pi != pj {
			return pi < pj
		}
		return accepted[i].Tier < accepted[j].Tier
	})

	accepted, feasFiltered, undeliverableCount := applyFeasibilityAndPricingBrain(
		accepted, targetCountry, targetCurrency, settings, rates, priorBaseline,
	)
	if len(feasFiltered) > 0 {
		filtered = append(filtered, feasFiltered...)
	}

	resp := &SearchResponse{
		RawQuery:            rawQ,
		NormalizedQuery:     norm.NormalizedQuery,
		CoreProduct:         norm.CoreProduct,
		ExcludedTerms:       norm.ExcludedTerms,
		TargetCurrency:      targetCurrency,
		TargetCountry:       targetCountry,
		CacheHit:            false,
		ResolvedScope:       settings,
		Tier1Results:        tier1,
		Tier2Results:        tier2,
		Tier3Results:        tier3,
		Accepted:            accepted,
		Filtered:            filtered,
		UndeliverableCount:  undeliverableCount,
		DeliveryUnavailable: len(accepted) == 0 && undeliverableCount > 0,
		Timings: TierTimings{
			NormalizeMS: normMS,
			Tier1MS:     t1MS,
			Tier2MS:     t2MS,
			Tier3MS:     t3MS,
			TotalMS:     time.Since(totalStart).Milliseconds(),
		},
		SearchedAt: time.Now().UTC(),
	}

	if e.rdb != nil {
		if b, err := json.Marshal(resp); err == nil {
			ttl := searchCacheTTL
			if autoCfg := LoadAutomationSettings(ctx, e.db); autoCfg.SearchCacheTTLMinutes >= 5 {
				ttl = time.Duration(autoCfg.SearchCacheTTLMinutes) * time.Minute
			}
			_ = e.rdb.Set(ctx, cacheKey, b, ttl).Err()
		}
	}

	return resp, nil
}

// applyFeasibilityAndPricingBrain evaluates delivery feasibility on sorted candidates,
// moves undeliverable external candidates to filtered (so 2nd/3rd cheapest deliverable becomes #1),
// and applies the Pricing Brain (Gap-Sharing + Tiered Advance) to deliverable candidates.
func applyFeasibilityAndPricingBrain(
	candidates []SourcingCandidate,
	targetCountry string,
	targetCurrency string,
	settings *ResolvedSettings,
	rates FXRates,
	priorBaseline int64,
) (deliverable []SourcingCandidate, rejected []FilteredCandidate, undeliverableCount int) {
	deliverable = make([]SourcingCandidate, 0, len(candidates))
	rejected = make([]FilteredCandidate, 0)

	for _, cand := range candidates {
		if cand.Tier == 1 {
			origin := cand.OriginCountry
			if origin == "" {
				origin = targetCountry
			}
			_, method, eta, _ := EvaluateDeliveryFeasibility(origin, targetCountry, settings)
			cand.OriginCountry = origin
			cand.DeliveryMethod = method
			cand.ETALabel = eta
			cand.Deliverable = true
			deliverable = append(deliverable, cand)
			continue
		}

		srcCur := ""
		if cand.Pricing != nil {
			srcCur = cand.Pricing.SourceCurrency
		}
		domOrURL := cand.SourceURL
		if strings.TrimSpace(domOrURL) == "" {
			domOrURL = cand.SourceDomain
		}
		origin := strings.TrimSpace(cand.OriginCountry)
		if origin == "" {
			origin = InferOriginCountry(domOrURL, srcCur, targetCountry)
		}

		ok, method, eta, reason := EvaluateDeliveryFeasibility(origin, targetCountry, settings)
		if !ok {
			undeliverableCount++
			rejected = append(rejected, FilteredCandidate{
				Tier:         cand.Tier,
				Stage:        "delivery_feasibility",
				SourceDomain: cand.SourceDomain,
				SourceURL:    cand.SourceURL,
				Title:        cand.Title,
				Reason:       reason,
			})
			continue
		}

		cand.OriginCountry = origin
		cand.DeliveryMethod = method
		cand.ETALabel = eta
		cand.Deliverable = true
		if priorBaseline > 0 && cand.Pricing != nil {
			ApplyPricingBrain(cand.Pricing, priorBaseline, targetCurrency, settings, rates)
		}
		deliverable = append(deliverable, cand)
	}

	return deliverable, rejected, undeliverableCount
}
