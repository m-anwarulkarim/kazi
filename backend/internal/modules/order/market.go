package order

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/modules/countrycfg"
)

// market is the country a merchant sells in: it decides currency, VAT, fees and which payment methods are allowed.
// Orders never mix markets: the whole order is priced and paid in the merchant's currency.
type market struct {
	Code                        string
	Currency                    string
	TaxInclusive                *bool    // nil => use the global admin setting (legacy BD behaviour)
	VATPercent                  *float64 // nil => use the global admin setting (legacy BD behaviour)
	TaxDefaultPct               *float64 // fallback tax rate when TaxInclusive is false and VATPercent is nil
	Methods                     []string // empty => no per-country restriction
	LocalPaymentMethods         []string
	InternationalPaymentMethods []string
}

var defaultMarket = market{Code: "BD", Currency: "BDT"}

// merchantMarket resolves the merchant's country. Any lookup problem falls back to BD/BDT so existing
// behaviour is unchanged when the country tables are not populated.
func (s *orderService) merchantMarket(ctx context.Context, merchantID uuid.UUID) market {
	if s.db == nil || merchantID == uuid.Nil {
		return defaultMarket
	}
	var row struct {
		Code     string `gorm:"column:code"`
		Currency string `gorm:"column:currency"`
		Config   string `gorm:"column:config"`
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT c.code, c.currency, COALESCE(c.config, '{}'::jsonb)::text AS config
		FROM merchants m JOIN countries c ON c.id = m.country_id
		WHERE m.id = ? LIMIT 1`, merchantID).Scan(&row).Error; err != nil || row.Code == "" {
		return defaultMarket
	}
	return marketFrom(row.Code, row.Currency, row.Config)
}

func marketFrom(code, currency, configJSON string) market {
	m := market{Code: strings.ToUpper(strings.TrimSpace(code)), Currency: strings.ToUpper(strings.TrimSpace(currency))}
	if m.Code == "" || m.Currency == "" {
		return defaultMarket
	}
	var cfg struct {
		PricesIncludeTax            *bool    `json:"prices_include_tax"`
		VATPercent                  *float64 `json:"vat_percent"`
		TaxDefaultPct               *float64 `json:"tax_default_pct"`
		PaymentMethods              []string `json:"payment_methods"`
		LocalPaymentMethods         []string `json:"local_payment_methods"`
		InternationalPaymentMethods []string `json:"international_payment_methods"`
	}
	if json.Unmarshal([]byte(configJSON), &cfg) == nil {
		m.TaxInclusive = cfg.PricesIncludeTax
		m.VATPercent = cfg.VATPercent
		m.TaxDefaultPct = cfg.TaxDefaultPct
		for _, pm := range cfg.PaymentMethods {
			m.Methods = append(m.Methods, strings.ToLower(strings.TrimSpace(pm)))
		}
		for _, pm := range cfg.LocalPaymentMethods {
			m.LocalPaymentMethods = append(m.LocalPaymentMethods, strings.ToLower(strings.TrimSpace(pm)))
		}
		for _, pm := range cfg.InternationalPaymentMethods {
			m.InternationalPaymentMethods = append(m.InternationalPaymentMethods, strings.ToLower(strings.TrimSpace(pm)))
		}

		// Ensure m.Methods is a union of all allowed methods (flat, local, international)
		methodSet := make(map[string]bool)
		for _, pm := range m.Methods {
			methodSet[pm] = true
		}
		for _, pm := range m.LocalPaymentMethods {
			if !methodSet[pm] {
				m.Methods = append(m.Methods, pm)
				methodSet[pm] = true
			}
		}
		for _, pm := range m.InternationalPaymentMethods {
			if !methodSet[pm] {
				m.Methods = append(m.Methods, pm)
				methodSet[pm] = true
			}
		}
	}
	return m
}

func (m market) isBD() bool {
	return m.Code == "" || m.Code == "BD"
}

func (m market) taxInclusive(global bool) bool {
	if m.TaxInclusive != nil {
		return *m.TaxInclusive
	}
	return global
}

func (m market) vatPercent(global float64) float64 {
	if m.VATPercent != nil {
		return *m.VATPercent
	}
	if m.TaxDefaultPct != nil {
		return *m.TaxDefaultPct
	}
	return global
}

func (m market) defaultFeesMinor() (delivery int64, service int64, priority int64) {
	switch m.Code {
	case "GB":
		return 299, 99, 199
	case "US":
		return 399, 149, 249
	default:
		return 3000, 500, 2500
	}
}

func (m market) defaultMinOrderMinor() int64 {
	switch m.Code {
	case "GB", "US":
		return 500
	default:
		return 10000
	}
}

func (m market) formatDisplayMinor(minor int64) string {
	if minor%100 == 0 {
		return fmt.Sprintf("%s%d", countrycfg.Symbol(m.Currency), minor/100)
	}
	return countrycfg.FormatMinor(minor, m.Currency)
}

// methodAllowed reports whether the country allows the payment method (no restriction when the list is empty).
func (m market) methodAllowed(method string) bool {
	if len(m.Methods) == 0 {
		return true
	}
	for _, x := range m.Methods {
		if x == method {
			return true
		}
	}
	return false
}

func (m market) methodError(method string) error {
	return fmt.Errorf("Payment method %q is not available in %s", method, m.Code)
}
