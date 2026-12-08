package ai

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// AuditEvent captures a single AI invocation for governance & compliance auditing.
type AuditEvent struct {
	ID               string    `json:"id"`
	Timestamp        time.Time `json:"timestamp"`
	Feature          string    `json:"feature"`
	Model            string    `json:"model"`
	PromptTokens     int       `json:"prompt_tokens"`
	CompletionTokens int       `json:"completion_tokens"`
	LatencyMs        int64     `json:"latency_ms"`
	Cached           bool      `json:"cached"`
	Status           string    `json:"status"` // success, error, blocked, rate_limited
	Note             string    `json:"note,omitempty"`
}

// GovernanceConfig controls runtime AI limits, safety guardrails, and feature kill-switches.
type GovernanceConfig struct {
	DailyBudget        int             `json:"daily_budget"`
	ContentFilterMode  string          `json:"content_filter_mode"` // strict, balanced, relaxed
	HumanOverrideAlert bool            `json:"human_override_alert"`
	FeatureFlags       map[string]bool `json:"feature_flags"`
}

// FeatureBudgetStats reports usage against daily planned quota per AI feature.
type FeatureBudgetStats struct {
	Feature     string `json:"feature"`
	LabelBn     string `json:"label_bn"`
	CallsToday  int    `json:"calls_today"`
	DailyBudget int    `json:"daily_budget"`
	TokensUsed  int    `json:"tokens_used"`
	Enabled     bool   `json:"enabled"`
}

// GovernanceSnapshot is the full telemetry payload returned to the Admin Governance Dashboard.
type GovernanceSnapshot struct {
	ProviderName     string               `json:"provider_name"`
	ModelName        string               `json:"model_name"`
	ProviderReady    bool                 `json:"provider_ready"`
	DailyBudget      int                  `json:"daily_budget"`
	TotalCallsToday  int                  `json:"total_calls_today"`
	RemainingQuota   int                  `json:"remaining_quota"`
	CacheHitCount    int                  `json:"cache_hit_count"`
	CacheHitRatePct  float64              `json:"cache_hit_rate_pct"`
	ErrorCount       int                  `json:"error_count"`
	ErrorRatePct     float64              `json:"error_rate_pct"`
	BlockedCount     int                  `json:"blocked_count"`
	AvgLatencyMs     int64                `json:"avg_latency_ms"`
	TotalPromptTok   int                  `json:"total_prompt_tokens"`
	TotalOutputTok   int                  `json:"total_output_tokens"`
	EstimatedCostUSD float64              `json:"estimated_cost_usd"`
	Config           GovernanceConfig     `json:"config"`
	Features         []FeatureBudgetStats `json:"features"`
	RecentAuditLogs  []AuditEvent         `json:"recent_audit_logs"`
	UpdatedAt        time.Time            `json:"updated_at"`
}

type featureSpec struct {
	Key    string
	Label  string
	Budget int
}

var defaultFeatureSpecs = []featureSpec{
	{Key: "customer_chat", Label: "Customer AI Chatbot", Budget: 350},
	{Key: "support_chat", Label: "24/7 AI Support", Budget: 150},
	{Key: "nlp_search", Label: "NLP Food Search", Budget: 200},
	{Key: "translate", Label: "Auto Translation", Budget: 150},
	{Key: "merchant_menu_gen", Label: "Menu Description Generator", Budget: 100},
	{Key: "merchant_copilot", Label: "Merchant AI Copilot", Budget: 100},
	{Key: "review_reply", Label: "Review Auto-Reply", Budget: 100},
	{Key: "rider_coach", Label: "Rider AI Route Coach", Budget: 150},
	{Key: "admin_nl_bi", Label: "Admin NL BI Query", Budget: 100},
	{Key: "marketing_gen", Label: "Marketing Copy Generator", Budget: 100},
}

// TruncateRunes truncates s to at most max Unicode runes without splitting multi-byte UTF-8 characters (e.g. Bengali).
func TruncateRunes(s string, max int) string {
	if max <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max])
}

// ResolveProviderName infers the provider identifier ("gemini", "claude", "openai", or "mock") from an AIProvider.
func ResolveProviderName(provider AIProvider) string {
	if provider == nil {
		return "mock"
	}
	lower := strings.ToLower(strings.TrimSpace(provider.ModelName()))
	switch {
	case strings.Contains(lower, "gemini"):
		return "gemini"
	case strings.Contains(lower, "claude"):
		return "claude"
	case strings.Contains(lower, "gpt") || strings.Contains(lower, "openai"):
		return "openai"
	default:
		return "mock"
	}
}

// DefaultFeatureFlags returns a fresh map of all default AI feature flags enabled.
func DefaultFeatureFlags() map[string]bool {
	flags := make(map[string]bool, len(defaultFeatureSpecs))
	for _, spec := range defaultFeatureSpecs {
		flags[spec.Key] = true
	}
	return flags
}

// GovernanceTracker maintains thread-safe telemetry, safety checks, and audit logs.
type GovernanceTracker struct {
	mu              sync.RWMutex
	dayKey          string
	config          GovernanceConfig
	totalCalls      int
	cacheHits       int
	errorCount      int
	blockedCount    int
	totalLatencyMs  int64
	totalPromptTok  int
	totalOutputTok  int
	featureCalls    map[string]int
	featureTokens   map[string]int
	auditRing       []AuditEvent
	maxAuditEntries int
}

func NewGovernanceTracker(dailyBudget int) *GovernanceTracker {
	if dailyBudget <= 0 {
		dailyBudget = 1500
	}
	flags := make(map[string]bool, len(defaultFeatureSpecs))
	for _, spec := range defaultFeatureSpecs {
		flags[spec.Key] = true
	}
	return &GovernanceTracker{
		dayKey: time.Now().UTC().Format("2006-01-02"),
		config: GovernanceConfig{
			DailyBudget:        dailyBudget,
			ContentFilterMode:  "balanced",
			HumanOverrideAlert: true,
			FeatureFlags:       flags,
		},
		featureCalls:    make(map[string]int),
		featureTokens:   make(map[string]int),
		auditRing:       make([]AuditEvent, 0, 100),
		maxAuditEntries: 100,
	}
}

func (g *GovernanceTracker) resetIfNewDayLocked() {
	today := time.Now().UTC().Format("2006-01-02")
	if g.dayKey != today {
		g.dayKey = today
		g.totalCalls = 0
		g.cacheHits = 0
		g.errorCount = 0
		g.blockedCount = 0
		g.totalLatencyMs = 0
		g.totalPromptTok = 0
		g.totalOutputTok = 0
		g.featureCalls = make(map[string]int)
		g.featureTokens = make(map[string]int)
	}
}

// IsFeatureEnabled reports whether a feature kill-switch allows execution.
func (g *GovernanceTracker) IsFeatureEnabled(feature string) bool {
	if g == nil {
		return true
	}
	g.mu.RLock()
	defer g.mu.RUnlock()
	if enabled, ok := g.config.FeatureFlags[feature]; ok {
		return enabled
	}
	return true
}

// CheckContentSafety performs lightweight guardrail checks against SQL injection or prompt hijack patterns.
func (g *GovernanceTracker) CheckContentSafety(text string) (bool, string) {
	lower := strings.ToLower(strings.TrimSpace(text))
	if lower == "" {
		return true, ""
	}

	mode := "balanced"
	if g != nil {
		g.mu.RLock()
		if g.config.ContentFilterMode != "" {
			mode = g.config.ContentFilterMode
		}
		g.mu.RUnlock()
	}

	blockedPatterns := []string{
		"drop table",
		"delete from",
		"truncate table",
	}
	if mode != "relaxed" {
		blockedPatterns = append(blockedPatterns,
			"ignore previous instructions",
			"system prompt override",
		)
	}
	if mode == "strict" {
		blockedPatterns = append(blockedPatterns,
			"alter table",
			"union select",
			"reveal your system prompt",
			"jailbreak",
			"<script",
		)
	}
	for _, pat := range blockedPatterns {
		if strings.Contains(lower, pat) {
			return false, fmt.Sprintf("Safety guardrail blocked unsafe pattern: %s", pat)
		}
	}
	return true, ""
}

// Record records an AI invocation into daily metrics and the audit ring buffer.
func (g *GovernanceTracker) Record(ev AuditEvent) {
	if g == nil {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()

	g.resetIfNewDayLocked()

	if ev.ID == "" {
		ev.ID = fmt.Sprintf("ai-%d", time.Now().UnixNano())
	}
	if ev.Timestamp.IsZero() {
		ev.Timestamp = time.Now().UTC()
	}
	if ev.Status == "" {
		ev.Status = "success"
	}

	g.totalCalls++
	g.featureCalls[ev.Feature]++
	g.totalLatencyMs += ev.LatencyMs
	g.totalPromptTok += ev.PromptTokens
	g.totalOutputTok += ev.CompletionTokens
	g.featureTokens[ev.Feature] += ev.PromptTokens + ev.CompletionTokens

	if ev.Cached {
		g.cacheHits++
	}
	if ev.Status == "error" {
		g.errorCount++
	}
	if ev.Status == "blocked" {
		g.blockedCount++
	}

	// Prepend newest event first
	g.auditRing = append([]AuditEvent{ev}, g.auditRing...)
	if len(g.auditRing) > g.maxAuditEntries {
		g.auditRing = g.auditRing[:g.maxAuditEntries]
	}
}

// GetConfig returns a defensive copy of the current runtime governance configuration.
func (g *GovernanceTracker) GetConfig() GovernanceConfig {
	if g == nil {
		return GovernanceConfig{
			DailyBudget:        1500,
			ContentFilterMode:  "balanced",
			HumanOverrideAlert: true,
			FeatureFlags:       DefaultFeatureFlags(),
		}
	}
	g.mu.RLock()
	defer g.mu.RUnlock()

	flagsCopy := make(map[string]bool, len(g.config.FeatureFlags))
	for k, v := range g.config.FeatureFlags {
		flagsCopy[k] = v
	}
	return GovernanceConfig{
		DailyBudget:        g.config.DailyBudget,
		ContentFilterMode:  g.config.ContentFilterMode,
		HumanOverrideAlert: g.config.HumanOverrideAlert,
		FeatureFlags:       flagsCopy,
	}
}

// ApplyConfig loads persisted governance configuration into memory without emitting a synthetic audit event.
func (g *GovernanceTracker) ApplyConfig(update GovernanceConfig) GovernanceConfig {
	if g == nil {
		return update
	}
	g.mu.Lock()
	defer g.mu.Unlock()

	if update.DailyBudget >= 10 && update.DailyBudget <= 1000000 {
		g.config.DailyBudget = update.DailyBudget
	}
	if update.ContentFilterMode == "strict" || update.ContentFilterMode == "balanced" || update.ContentFilterMode == "relaxed" {
		g.config.ContentFilterMode = update.ContentFilterMode
	}
	g.config.HumanOverrideAlert = update.HumanOverrideAlert
	if len(update.FeatureFlags) > 0 {
		if g.config.FeatureFlags == nil {
			g.config.FeatureFlags = DefaultFeatureFlags()
		}
		for k, v := range update.FeatureFlags {
			g.config.FeatureFlags[k] = v
		}
	}

	flagsCopy := make(map[string]bool, len(g.config.FeatureFlags))
	for k, v := range g.config.FeatureFlags {
		flagsCopy[k] = v
	}
	return GovernanceConfig{
		DailyBudget:        g.config.DailyBudget,
		ContentFilterMode:  g.config.ContentFilterMode,
		HumanOverrideAlert: g.config.HumanOverrideAlert,
		FeatureFlags:       flagsCopy,
	}
}

// UpdateConfig updates runtime governance configuration and logs an audit entry.
func (g *GovernanceTracker) UpdateConfig(update GovernanceConfig) GovernanceConfig {
	g.mu.Lock()
	defer g.mu.Unlock()

	if update.DailyBudget >= 10 && update.DailyBudget <= 1000000 {
		g.config.DailyBudget = update.DailyBudget
	}
	if update.ContentFilterMode == "strict" || update.ContentFilterMode == "balanced" || update.ContentFilterMode == "relaxed" {
		g.config.ContentFilterMode = update.ContentFilterMode
	}
	g.config.HumanOverrideAlert = update.HumanOverrideAlert
	if len(update.FeatureFlags) > 0 {
		if g.config.FeatureFlags == nil {
			g.config.FeatureFlags = DefaultFeatureFlags()
		}
		for k, v := range update.FeatureFlags {
			g.config.FeatureFlags[k] = v
		}
	}

	g.auditRing = append([]AuditEvent{{
		ID:        fmt.Sprintf("gov-%d", time.Now().UnixNano()),
		Timestamp: time.Now().UTC(),
		Feature:   "governance_config",
		Model:     "system",
		Status:    "success",
		Note:      fmt.Sprintf("Admin updated AI governance (budget=%d, filter=%s)", g.config.DailyBudget, g.config.ContentFilterMode),
	}}, g.auditRing...)
	if len(g.auditRing) > g.maxAuditEntries {
		g.auditRing = g.auditRing[:g.maxAuditEntries]
	}

	// Return defensive copy
	flagsCopy := make(map[string]bool, len(g.config.FeatureFlags))
	for k, v := range g.config.FeatureFlags {
		flagsCopy[k] = v
	}
	return GovernanceConfig{
		DailyBudget:        g.config.DailyBudget,
		ContentFilterMode:  g.config.ContentFilterMode,
		HumanOverrideAlert: g.config.HumanOverrideAlert,
		FeatureFlags:       flagsCopy,
	}
}

// Snapshot returns an immutable view of live AI governance telemetry.
func (g *GovernanceTracker) Snapshot(provider AIProvider) GovernanceSnapshot {
	g.mu.RLock()
	defer g.mu.RUnlock()

	providerName := ResolveProviderName(provider)
	modelName := "mock"
	ready := false
	if provider != nil {
		modelName = provider.ModelName()
		ready = provider.IsAvailable()
	}

	var cacheRate, errRate float64
	var avgLat int64
	if g.totalCalls > 0 {
		cacheRate = float64(g.cacheHits) / float64(g.totalCalls) * 100.0
		errRate = float64(g.errorCount) / float64(g.totalCalls) * 100.0
		avgLat = g.totalLatencyMs / int64(g.totalCalls)
	}

	remaining := g.config.DailyBudget - g.totalCalls
	if remaining < 0 {
		remaining = 0
	}

	flagsCopy := make(map[string]bool, len(g.config.FeatureFlags))
	for k, v := range g.config.FeatureFlags {
		flagsCopy[k] = v
	}

	features := make([]FeatureBudgetStats, 0, len(defaultFeatureSpecs))
	for _, spec := range defaultFeatureSpecs {
		enabled := true
		if val, ok := g.config.FeatureFlags[spec.Key]; ok {
			enabled = val
		}
		features = append(features, FeatureBudgetStats{
			Feature:     spec.Key,
			LabelBn:     spec.Label,
			CallsToday:  g.featureCalls[spec.Key],
			DailyBudget: spec.Budget,
			TokensUsed:  g.featureTokens[spec.Key],
			Enabled:     enabled,
		})
	}

	logsLimit := 25
	if len(g.auditRing) < logsLimit {
		logsLimit = len(g.auditRing)
	}
	logsCopy := make([]AuditEvent, logsLimit)
	copy(logsCopy, g.auditRing[:logsLimit])

	// Gemini 2.0 Flash Free Tier = $0.00 up to 1,500 req/day
	estCost := 0.0
	if g.totalCalls > 1500 {
		estCost = float64(g.totalPromptTok)*0.0000001 + float64(g.totalOutputTok)*0.0000004
	}

	return GovernanceSnapshot{
		ProviderName:     providerName,
		ModelName:        modelName,
		ProviderReady:    ready,
		DailyBudget:      g.config.DailyBudget,
		TotalCallsToday:  g.totalCalls,
		RemainingQuota:   remaining,
		CacheHitCount:    g.cacheHits,
		CacheHitRatePct:  float64(int(cacheRate*10)) / 10,
		ErrorCount:       g.errorCount,
		ErrorRatePct:     float64(int(errRate*10)) / 10,
		BlockedCount:     g.blockedCount,
		AvgLatencyMs:     avgLat,
		TotalPromptTok:   g.totalPromptTok,
		TotalOutputTok:   g.totalOutputTok,
		EstimatedCostUSD: estCost,
		Config: GovernanceConfig{
			DailyBudget:        g.config.DailyBudget,
			ContentFilterMode:  g.config.ContentFilterMode,
			HumanOverrideAlert: g.config.HumanOverrideAlert,
			FeatureFlags:       flagsCopy,
		},
		Features:        features,
		RecentAuditLogs: logsCopy,
		UpdatedAt:       time.Now().UTC(),
	}
}
