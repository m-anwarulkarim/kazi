package sourcing

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AutomationSettings struct {
	SupplierScrutinyDays     int  `json:"supplier_scrutiny_days"`
	AllowUserSupplierSubmit  bool `json:"allow_user_supplier_submit"`
	SearchCacheTTLMinutes    int  `json:"search_cache_ttl_minutes"`
	SeekRetryIntervalMinutes int  `json:"seek_retry_interval_minutes"`
	SeekMaxAttempts          int  `json:"seek_max_attempts"`
}

type SupplierWebsite struct {
	ID                   uuid.UUID  `json:"id"`
	Domain               string     `json:"domain"`
	DisplayName          string     `json:"display_name"`
	CountryID            *uuid.UUID `json:"country_id,omitempty"`
	CountryCode          string     `json:"country_code"`
	Priority             int        `json:"priority"`
	Status               string     `json:"status"`
	AddedBy              *uuid.UUID `json:"added_by,omitempty"`
	AddedByName          string     `json:"added_by_name,omitempty"`
	AddedByRole          string     `json:"added_by_role"`
	ConfirmedBy          *uuid.UUID `json:"confirmed_by,omitempty"`
	ConfirmedAt          *time.Time `json:"confirmed_at,omitempty"`
	ExpiresUnconfirmedAt *time.Time `json:"expires_unconfirmed_at,omitempty"`
	LapsedAt             *time.Time `json:"lapsed_at,omitempty"`
	Notes                string     `json:"notes"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

func LoadAutomationSettings(ctx context.Context, db *gorm.DB) AutomationSettings {
	cfg := AutomationSettings{
		SupplierScrutinyDays:     3,
		AllowUserSupplierSubmit:  false,
		SearchCacheTTLMinutes:    30,
		SeekRetryIntervalMinutes: 15,
		SeekMaxAttempts:          24,
	}
	if db == nil {
		return cfg
	}
	var rows []struct {
		Key   string `gorm:"column:key"`
		Value string `gorm:"column:value"`
	}
	_ = db.WithContext(ctx).Raw(`
		SELECT key, value FROM system_settings
		WHERE key IN (
			'sourcing.supplier_scrutiny_days',
			'sourcing.allow_user_supplier_submit',
			'sourcing.search_cache_ttl_minutes',
			'sourcing.seek_retry_interval_minutes',
			'sourcing.seek_max_attempts'
		)
	`).Scan(&rows).Error
	for _, r := range rows {
		switch r.Key {
		case "sourcing.supplier_scrutiny_days":
			if v, err := strconv.Atoi(strings.TrimSpace(r.Value)); err == nil && v >= 1 && v <= 30 {
				cfg.SupplierScrutinyDays = v
			}
		case "sourcing.allow_user_supplier_submit":
			cfg.AllowUserSupplierSubmit = strings.EqualFold(strings.TrimSpace(r.Value), "true")
		case "sourcing.search_cache_ttl_minutes":
			if v, err := strconv.Atoi(strings.TrimSpace(r.Value)); err == nil && v >= 5 && v <= 180 {
				cfg.SearchCacheTTLMinutes = v
			}
		case "sourcing.seek_retry_interval_minutes":
			if v, err := strconv.Atoi(strings.TrimSpace(r.Value)); err == nil && v >= 5 && v <= 120 {
				cfg.SeekRetryIntervalMinutes = v
			}
		case "sourcing.seek_max_attempts":
			if v, err := strconv.Atoi(strings.TrimSpace(r.Value)); err == nil && v >= 1 && v <= 96 {
				cfg.SeekMaxAttempts = v
			}
		}
	}
	return cfg
}

// NormalizeAndValidateSupplierHost normalizes user/staff URLs (e.g. "www.Amazon.co.uk/dp/123")
// into a clean lowercase domain while strictly blocking SSRF/IPs/localhost/internal/invalid hosts.
func NormalizeAndValidateSupplierHost(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", errors.New("supplier website URL or domain is required")
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil {
		return "", errors.New("invalid website URL")
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	host = strings.TrimPrefix(host, "www.")
	host = strings.TrimSuffix(host, ".")
	if host == "" || len(host) > 250 || !strings.Contains(host, ".") {
		return "", errors.New("please enter a valid public domain (e.g. amazon.co.uk)")
	}
	if host == "localhost" || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") || strings.HasSuffix(host, ".localhost") {
		return "", errors.New("private or internal hostnames are not allowed")
	}
	if ip := net.ParseIP(host); ip != nil {
		return "", errors.New("raw IP addresses are not allowed")
	}
	parts := strings.Split(host, ".")
	tld := parts[len(parts)-1]
	if len(tld) < 2 || len(tld) > 24 {
		return "", errors.New("invalid domain extension")
	}
	for _, p := range parts {
		if p == "" || strings.HasPrefix(p, "-") || strings.HasSuffix(p, "-") {
			return "", errors.New("invalid domain format")
		}
		for _, ch := range p {
			if !((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '-') {
				return "", errors.New("domain contains invalid characters")
			}
		}
	}
	return host, nil
}

// InferCountryCodeFromSupplierDomain detects explicit ccTLDs (.bd -> BD, .uk -> GB, etc.)
// and returns "" (Global) for generic TLDs (.com, .net, .org) so quick-add never mislabels domains.
func InferCountryCodeFromSupplierDomain(domain string) string {
	d := strings.ToLower(strings.TrimSpace(domain))
	switch {
	case strings.HasSuffix(d, ".bd"):
		return "BD"
	case strings.HasSuffix(d, ".uk"):
		return "GB"
	case strings.HasSuffix(d, ".ae"):
		return "AE"
	case strings.HasSuffix(d, ".sa"):
		return "SA"
	case strings.HasSuffix(d, ".au"):
		return "AU"
	case strings.HasSuffix(d, ".ca"):
		return "CA"
	default:
		return ""
	}
}

// LoadActiveSupplierDomains returns active + non-expired temporary_active supplier domains
// scoped to countryCode (plus global domains where country_code = ''), ordered by priority DESC.
func LoadActiveSupplierDomains(ctx context.Context, db *gorm.DB, countryCode string) []string {
	if db == nil {
		return nil
	}
	cc := strings.ToUpper(strings.TrimSpace(countryCode))
	var domains []string
	_ = db.WithContext(ctx).Raw(`
		SELECT domain
		FROM sourcing_supplier_websites
		WHERE (status = 'active' OR (status = 'temporary_active' AND (expires_unconfirmed_at IS NULL OR expires_unconfirmed_at > now())))
		  AND (country_code = '' OR UPPER(country_code) = ?)
		ORDER BY (UPPER(country_code) = ?) DESC, priority DESC, created_at ASC
		LIMIT 12
	`, cc, cc).Scan(&domains).Error
	return domains
}

// BuildSupplierSiteQuery creates a prioritized SearXNG site: filter query for Supplier Bank domains.
func BuildSupplierSiteQuery(query string, domains []string) string {
	cleanQ := strings.TrimSpace(query)
	if cleanQ == "" || len(domains) == 0 {
		return cleanQ
	}
	limit := len(domains)
	if limit > 8 {
		limit = 8
	}
	parts := make([]string, 0, limit)
	for _, d := range domains[:limit] {
		if d = strings.TrimSpace(d); d != "" {
			parts = append(parts, "site:"+d)
		}
	}
	if len(parts) == 0 {
		return cleanQ
	}
	return fmt.Sprintf("%s (%s)", cleanQ, strings.Join(parts, " OR "))
}

// RunSupplierLapseSweep transitions expired temporary_active supplier websites to lapsed_inactive.
func RunSupplierLapseSweep(ctx context.Context, db *gorm.DB) int64 {
	if db == nil {
		return 0
	}
	res := db.WithContext(ctx).Exec(`
		UPDATE sourcing_supplier_websites
		SET status = 'lapsed_inactive', lapsed_at = now(), updated_at = now()
		WHERE status = 'temporary_active'
		  AND expires_unconfirmed_at IS NOT NULL
		  AND expires_unconfirmed_at <= now()
	`)
	return res.RowsAffected
}
