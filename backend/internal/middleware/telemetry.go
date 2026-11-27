package middleware

import (
	"bufio"
	"context"
	"math"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type botRule struct {
	Signature string
	BotKey    string
	BotName   string
	BotType   string
}

// Ordered from most specific to most generic so AI crawlers match before generic scrapers.
var knownBotRules = []botRule{
	// AI Crawlers
	{Signature: "gptbot", BotKey: "gptbot", BotName: "GPTBot (OpenAI)", BotType: "AI_CRAWLER"},
	{Signature: "chatgpt-user", BotKey: "gptbot", BotName: "ChatGPT-User (OpenAI)", BotType: "AI_CRAWLER"},
	{Signature: "oai-searchbot", BotKey: "gptbot", BotName: "OAI-SearchBot", BotType: "AI_CRAWLER"},
	{Signature: "claudebot", BotKey: "claudebot", BotName: "ClaudeBot (Anthropic)", BotType: "AI_CRAWLER"},
	{Signature: "claude-web", BotKey: "claudebot", BotName: "Claude-Web (Anthropic)", BotType: "AI_CRAWLER"},
	{Signature: "anthropic-ai", BotKey: "claudebot", BotName: "Anthropic AI", BotType: "AI_CRAWLER"},
	{Signature: "perplexitybot", BotKey: "perplexitybot", BotName: "PerplexityBot", BotType: "AI_CRAWLER"},
	{Signature: "perplexity-user", BotKey: "perplexitybot", BotName: "Perplexity-User", BotType: "AI_CRAWLER"},
	{Signature: "bytespider", BotKey: "bytespider", BotName: "Bytespider (ByteDance)", BotType: "AI_CRAWLER"},
	{Signature: "google-extended", BotKey: "google-extended", BotName: "Google-Extended", BotType: "AI_CRAWLER"},
	{Signature: "ccbot", BotKey: "ccbot", BotName: "CommonCrawl (CCBot)", BotType: "AI_CRAWLER"},
	{Signature: "cohere-ai", BotKey: "cohere", BotName: "Cohere AI", BotType: "AI_CRAWLER"},
	{Signature: "amazonbot", BotKey: "amazonbot", BotName: "Amazonbot", BotType: "AI_CRAWLER"},

	// Search Engines & Social Crawlers
	{Signature: "googlebot", BotKey: "googlebot", BotName: "Googlebot", BotType: "SEARCH_ENGINE"},
	{Signature: "bingbot", BotKey: "bingbot", BotName: "Bingbot", BotType: "SEARCH_ENGINE"},
	{Signature: "facebookexternalhit", BotKey: "facebookbot", BotName: "Facebook Crawler", BotType: "SEARCH_ENGINE"},
	{Signature: "facebot", BotKey: "facebookbot", BotName: "Facebook Crawler", BotType: "SEARCH_ENGINE"},
	{Signature: "meta-externalagent", BotKey: "facebookbot", BotName: "Meta External Agent", BotType: "SEARCH_ENGINE"},
	{Signature: "duckduckbot", BotKey: "duckduckbot", BotName: "DuckDuckBot", BotType: "SEARCH_ENGINE"},
	{Signature: "yandexbot", BotKey: "yandexbot", BotName: "YandexBot", BotType: "SEARCH_ENGINE"},
	{Signature: "baiduspider", BotKey: "baiduspider", BotName: "Baiduspider", BotType: "SEARCH_ENGINE"},
	{Signature: "applebot", BotKey: "applebot", BotName: "Applebot", BotType: "SEARCH_ENGINE"},
	{Signature: "twitterbot", BotKey: "twitterbot", BotName: "Twitterbot", BotType: "SEARCH_ENGINE"},
	{Signature: "linkedinbot", BotKey: "linkedinbot", BotName: "LinkedInBot", BotType: "SEARCH_ENGINE"},
	{Signature: "whatsapp", BotKey: "whatsapp", BotName: "WhatsApp Preview", BotType: "SEARCH_ENGINE"},

	// SEO & Automated Scrapers
	{Signature: "ahrefsbot", BotKey: "ahrefsbot", BotName: "AhrefsBot", BotType: "SCRAPER"},
	{Signature: "semrushbot", BotKey: "semrushbot", BotName: "SemrushBot", BotType: "SCRAPER"},
	{Signature: "mj12bot", BotKey: "scrapy", BotName: "MJ12bot", BotType: "SCRAPER"},
	{Signature: "dotbot", BotKey: "scrapy", BotName: "DotBot", BotType: "SCRAPER"},
	{Signature: "petalbot", BotKey: "scrapy", BotName: "PetalBot", BotType: "SCRAPER"},
	{Signature: "blexbot", BotKey: "scrapy", BotName: "BLEXBot", BotType: "SCRAPER"},
	{Signature: "dataforseobot", BotKey: "scrapy", BotName: "DataForSeoBot", BotType: "SCRAPER"},
	{Signature: "scrapy", BotKey: "scrapy", BotName: "Scrapy", BotType: "SCRAPER"},
	{Signature: "headlesschrome", BotKey: "scrapy", BotName: "HeadlessChrome", BotType: "SCRAPER"},
	{Signature: "python-requests", BotKey: "scrapy", BotName: "Python-Requests", BotType: "SCRAPER"},
	{Signature: "python-urllib", BotKey: "scrapy", BotName: "Python-Urllib", BotType: "SCRAPER"},
	{Signature: "wget/", BotKey: "scrapy", BotName: "Wget", BotType: "SCRAPER"},
}

// DetectBot inspects a User-Agent string and classifies known crawlers/bots.
func DetectBot(ua string) (bool, string, string, string) {
	lower := strings.ToLower(strings.TrimSpace(ua))
	if lower == "" {
		return false, "", "", ""
	}
	for _, rule := range knownBotRules {
		if strings.Contains(lower, rule.Signature) {
			return true, rule.BotKey, rule.BotName, rule.BotType
		}
	}
	return false, "", "", ""
}

type botPolicyCacheState struct {
	mu        sync.RWMutex
	policies  map[string]bool
	expiresAt time.Time
}

var botPoliciesCache = &botPolicyCacheState{
	policies: make(map[string]bool),
}

// InvalidateBotPolicyCache forces reload of bot_crawler_policies on the next request.
func InvalidateBotPolicyCache() {
	botPoliciesCache.mu.Lock()
	botPoliciesCache.expiresAt = time.Time{}
	botPoliciesCache.mu.Unlock()
}

func isBotKeyAllowed(ctx context.Context, db *gorm.DB, botKey string) bool {
	if db == nil {
		return true
	}
	now := time.Now()
	botPoliciesCache.mu.RLock()
	if now.Before(botPoliciesCache.expiresAt) {
		allowed, exists := botPoliciesCache.policies[botKey]
		botPoliciesCache.mu.RUnlock()
		if exists {
			return allowed
		}
		return true
	}
	botPoliciesCache.mu.RUnlock()

	var rows []struct {
		BotKey    string
		IsAllowed bool
	}
	qCtx, cancel := context.WithTimeout(ctx, 1*time.Second)
	defer cancel()
	if err := db.WithContext(qCtx).Table("bot_crawler_policies").Select("bot_key, is_allowed").Scan(&rows).Error; err != nil {
		return true
	}

	nextMap := make(map[string]bool, len(rows))
	for _, row := range rows {
		nextMap[strings.ToLower(strings.TrimSpace(row.BotKey))] = row.IsAllowed
	}

	botPoliciesCache.mu.Lock()
	botPoliciesCache.policies = nextMap
	botPoliciesCache.expiresAt = now.Add(15 * time.Second)
	botPoliciesCache.mu.Unlock()

	if allowed, exists := nextMap[botKey]; exists {
		return allowed
	}
	return true
}

type statusSizeWriter struct {
	http.ResponseWriter
	statusCode int
	bytes      int64
}

func (w *statusSizeWriter) WriteHeader(code int) {
	w.statusCode = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusSizeWriter) Write(b []byte) (int, error) {
	if w.statusCode == 0 {
		w.statusCode = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += int64(n)
	return n, err
}

func (w *statusSizeWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *statusSizeWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return hijackResponseWriter(w.ResponseWriter)
}

func (w *statusSizeWriter) Flush() {
	flushResponseWriter(w.ResponseWriter)
}

// BotTelemetryMiddleware detects real crawler/bot traffic, enforces active
// bot_crawler_policies, and records real telemetry into bot_activity_logs.
func BotTelemetryMiddleware(db *gorm.DB, _ *redis.Client) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if db == nil {
				next.ServeHTTP(w, r)
				return
			}

			path := r.URL.Path
			// Skip internal health, metrics, and admin endpoints so probes/admin calls never pollute bot logs
			if path == "/api/v1/health" || path == "/api/v1/metrics" || path == "/nginx-health" ||
				strings.HasPrefix(path, "/api/v1/admin/") || strings.HasPrefix(path, "/api/v1/analytics/") {
				next.ServeHTTP(w, r)
				return
			}

			ua := r.UserAgent()
			isBot, botKey, botName, botType := DetectBot(ua)
			if !isBot {
				next.ServeHTTP(w, r)
				return
			}

			start := time.Now()
			clientIP := ExtractClientIP(r)
			fullPath := r.URL.RequestURI()
			if len(fullPath) > 250 {
				fullPath = fullPath[:250]
			}

			// Enforce bot_crawler_policies
			if !isBotKeyAllowed(r.Context(), db, botKey) {
				response.Error(w, http.StatusForbidden, "Access Denied: Crawler blocked by edge bot policy")
				elapsedMs := int(time.Since(start).Milliseconds())
				if elapsedMs < 1 {
					elapsedMs = 1
				}
				go recordBotLog(db, botName, botType, clientIP, ua, fullPath, http.StatusForbidden, elapsedMs, 0.25, "BLOCKED")
				return
			}

			sw := &statusSizeWriter{ResponseWriter: w, statusCode: http.StatusOK}
			next.ServeHTTP(sw, r)

			elapsedMs := int(time.Since(start).Milliseconds())
			if elapsedMs < 1 {
				elapsedMs = 1
			}
			bwKB := math.Round((float64(sw.bytes)/1024.0)*100) / 100
			action := "ALLOWED"
			if sw.statusCode == http.StatusForbidden || sw.statusCode == http.StatusTooManyRequests {
				action = "BLOCKED"
			}
			go recordBotLog(db, botName, botType, clientIP, ua, fullPath, sw.statusCode, elapsedMs, bwKB, action)
		})
	}
}

func recordBotLog(db *gorm.DB, botName, botType, ip, ua, pathURL string, statusCode, responseTimeMS int, bwKB float64, action string) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = db.WithContext(ctx).Exec(`
		INSERT INTO bot_activity_logs (bot_name, bot_type, ip_address, user_agent, path_url, status_code, response_time_ms, bandwidth_kb, action_taken, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())
	`, botName, botType, ip, ua, pathURL, statusCode, responseTimeMS, bwKB, action).Error
}
