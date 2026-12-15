package finance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CommissionTier defines one range slab for a tiered commission rule.
// Matching condition: MinAmount <= evalAmount && (MaxAmount == nil || evalAmount < *MaxAmount).
// All amounts are in minor currency units (paisa/pence/cents).
type CommissionTier struct {
	MinAmount int64   `json:"min_amount"`
	MaxAmount *int64  `json:"max_amount"` // nil = unbounded upper tier
	RateType  string  `json:"rate_type"`  // "percentage" | "flat_amount"
	RateValue float64 `json:"rate_value"` // % (0..100) for percentage, or minor units for flat_amount
}

// CommissionRuleSpec is the normalized rule representation consumed by the pure Hybrid Commission Engine.
type CommissionRuleSpec struct {
	ID                uuid.UUID
	Name              string
	RuleType          string // "product" | "category" | "merchant" | "zone" | "city" | "country" | "global"
	CalcType          string // "percentage" | "flat_amount" | "tiered"
	TierBasis         string // "amount" | "quantity"
	RatePct           float64
	FlatAmount        int64  // minor units
	ApplyPer          string // "order" | "item"
	Tiers             []CommissionTier
	CountryID         *uuid.UUID
	CityName          string
	MerchantID        *uuid.UUID
	ZoneID            *uuid.UUID
	CategoryID        *uuid.UUID // merchant_categories.id
	ProductID         *uuid.UUID // products.id
	ProductCategoryID *uuid.UUID // product_categories.id
	MinOrder          int64      // minor units
	Priority          int
	IsActive          bool
	StartsAt          *time.Time
	EndsAt            *time.Time
	CreatedAt         time.Time
}

// CommissionLineInput describes one order line item for hybrid evaluation.
type CommissionLineInput struct {
	OrderItemID       *uuid.UUID `json:"order_item_id,omitempty"`
	ProductID         *uuid.UUID `json:"product_id,omitempty"`
	ProductCategoryID *uuid.UUID `json:"product_category_id,omitempty"`
	MasterCategoryID  *uuid.UUID `json:"master_category_id,omitempty"`
	Name              string     `json:"name,omitempty"`
	Quantity          int        `json:"quantity"`
	LineTotal         int64      `json:"line_total"` // minor units
}

// CommissionEvalInput is the complete input for EvaluateHybridCommission.
type CommissionEvalInput struct {
	MerchantID          uuid.UUID
	ZoneID              *uuid.UUID
	CityName            string
	CountryID           *uuid.UUID
	MerchantCategoryIDs []uuid.UUID
	MerchantDefaultPct  *float64
	PlatformDefaultPct  float64
	CommissionBase      int64 // subtotal net of inclusive tax & merchant-funded discount (minor units)
	Items               []CommissionLineInput
	Now                 time.Time
}

// CommissionLineBreakdown records the winning rule and commission for one line item.
type CommissionLineBreakdown struct {
	OrderItemID       *uuid.UUID `json:"order_item_id,omitempty"`
	ProductID         *uuid.UUID `json:"product_id,omitempty"`
	ProductCategoryID *uuid.UUID `json:"product_category_id,omitempty"`
	Name              string     `json:"name,omitempty"`
	Quantity          int        `json:"quantity"`
	LineTotal         int64      `json:"line_total"`
	RuleID            *uuid.UUID `json:"rule_id,omitempty"`
	RuleName          string     `json:"rule_name"`
	Scope             string     `json:"scope"`     // product | category | merchant | zone | global | merchant_default | platform_default
	CalcType          string     `json:"calc_type"` // percentage | flat_amount | tiered
	ApplyPer          string     `json:"apply_per"` // order | item
	RateLabel         string     `json:"rate_label"`
	CommissionAmount  int64      `json:"commission_amount"`
}

// CommissionEvalResult is the full deterministic breakdown returned by the Hybrid Commission Engine.
type CommissionEvalResult struct {
	CommissionBase   int64                     `json:"commission_base"`
	TotalCommission  int64                     `json:"total_commission"`
	NetToMerchant    int64                     `json:"net_to_merchant"`
	EffectiveRateBP  int64                     `json:"effective_rate_bp"`
	EffectiveRatePct float64                   `json:"effective_rate_pct"`
	WinningRuleID    *uuid.UUID                `json:"winning_rule_id,omitempty"`
	WinningRuleName  string                    `json:"winning_rule_name"`
	WinningScope     string                    `json:"winning_scope"`
	IsHybrid         bool                      `json:"is_hybrid"`
	Lines            []CommissionLineBreakdown `json:"lines"`
}

// ValidateTiers validates that tiered slabs are well-formed, sorted, and non-overlapping.
func ValidateTiers(tiers []CommissionTier) error {
	if len(tiers) == 0 {
		return errors.New("tiered commission requires at least one range tier")
	}
	sorted := append([]CommissionTier(nil), tiers...)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].MinAmount < sorted[j].MinAmount
	})
	for i, tier := range sorted {
		if tier.MinAmount < 0 {
			return fmt.Errorf("tier %d: min_amount must be >= 0", i+1)
		}
		if tier.MaxAmount != nil && *tier.MaxAmount <= tier.MinAmount {
			return fmt.Errorf("tier %d: max_amount must be greater than min_amount", i+1)
		}
		rt := strings.ToLower(strings.TrimSpace(tier.RateType))
		if rt != "percentage" && rt != "flat_amount" {
			return fmt.Errorf("tier %d: rate_type must be 'percentage' or 'flat_amount'", i+1)
		}
		if tier.RateValue < 0 {
			return fmt.Errorf("tier %d: rate_value must be >= 0", i+1)
		}
		if rt == "percentage" && tier.RateValue > 100 {
			return fmt.Errorf("tier %d: percentage rate_value cannot exceed 100", i+1)
		}
		if i > 0 {
			prev := sorted[i-1]
			if prev.MaxAmount == nil {
				return fmt.Errorf("tier %d: cannot add tier after an unbounded (max_amount = null) tier", i+1)
			}
			if tier.MinAmount < *prev.MaxAmount {
				return fmt.Errorf("tier %d: overlaps previous tier (%d < %d)", i+1, tier.MinAmount, *prev.MaxAmount)
			}
		}
	}
	return nil
}

func clampInt64(v, lo, hi int64) int64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func calcPercentMinor(base int64, pct float64) int64 {
	if base <= 0 || pct <= 0 {
		return 0
	}
	if pct >= 100 {
		return base
	}
	return clampInt64(int64(math.Round(float64(base)*pct/100.0)), 0, base)
}

func evalRuleAmount(rule *CommissionRuleSpec, base int64, qty int) (int64, string) {
	if base <= 0 || rule == nil {
		return 0, "0%"
	}
	if qty <= 0 {
		qty = 1
	}
	calcType := strings.ToLower(strings.TrimSpace(rule.CalcType))
	if calcType == "" {
		calcType = "percentage"
	}
	applyPer := strings.ToLower(strings.TrimSpace(rule.ApplyPer))
	if applyPer == "" {
		applyPer = "order"
	}

	switch calcType {
	case "flat_amount":
		amt := rule.FlatAmount
		label := fmt.Sprintf("flat %d / order", rule.FlatAmount)
		if applyPer == "item" {
			amt = rule.FlatAmount * int64(qty)
			label = fmt.Sprintf("flat %d x %d", rule.FlatAmount, qty)
		}
		return clampInt64(amt, 0, base), label

	case "tiered":
		tierBasis := strings.ToLower(strings.TrimSpace(rule.TierBasis))
		if tierBasis != "quantity" {
			tierBasis = "amount"
		}
		evalMetric := base
		if tierBasis == "quantity" {
			evalMetric = int64(qty)
		}
		for _, tier := range rule.Tiers {
			if evalMetric >= tier.MinAmount && (tier.MaxAmount == nil || evalMetric < *tier.MaxAmount) {
				rt := strings.ToLower(strings.TrimSpace(tier.RateType))
				if rt == "flat_amount" {
					flat := int64(math.Round(tier.RateValue))
					if applyPer == "item" {
						flat *= int64(qty)
					}
					if tierBasis == "quantity" {
						return clampInt64(flat, 0, base), fmt.Sprintf("tiered(qty) flat %d", int64(math.Round(tier.RateValue)))
					}
					return clampInt64(flat, 0, base), fmt.Sprintf("tiered flat %d", int64(math.Round(tier.RateValue)))
				}
				if tierBasis == "quantity" {
					return calcPercentMinor(base, tier.RateValue), fmt.Sprintf("tiered(qty) %.2f%%", tier.RateValue)
				}
				return calcPercentMinor(base, tier.RateValue), fmt.Sprintf("tiered %.2f%%", tier.RateValue)
			}
		}
		// Fallback to rule.RatePct if no tier matched
		return calcPercentMinor(base, rule.RatePct), fmt.Sprintf("%.2f%%", rule.RatePct)

	default: // "percentage"
		return calcPercentMinor(base, rule.RatePct), fmt.Sprintf("%.2f%%", rule.RatePct)
	}
}

func ruleActiveForOrder(r CommissionRuleSpec, orderBase int64, now time.Time) bool {
	if !r.IsActive {
		return false
	}
	if r.MinOrder > 0 && orderBase < r.MinOrder {
		return false
	}
	if r.StartsAt != nil && now.Before(*r.StartsAt) {
		return false
	}
	if r.EndsAt != nil && now.After(*r.EndsAt) {
		return false
	}
	return true
}

func uuidPtrEq(a *uuid.UUID, b uuid.UUID) bool {
	return a != nil && *a != uuid.Nil && b != uuid.Nil && *a == b
}

func uuidPtrPtrEq(a, b *uuid.UUID) bool {
	return a != nil && b != nil && *a != uuid.Nil && *a == *b
}

type matchedRule struct {
	rule        *CommissionRuleSpec
	specificity int
	scope       string
}

func resolveRuleForItem(
	in CommissionEvalInput,
	item *CommissionLineInput,
	activeRules []CommissionRuleSpec,
	merchantCatSet map[uuid.UUID]bool,
) matchedRule {
	best := matchedRule{specificity: -1}
	for i := range activeRules {
		r := activeRules[i]
		spec := -1
		scope := ""
		switch strings.ToLower(strings.TrimSpace(r.RuleType)) {
		case "product":
			if item != nil && uuidPtrPtrEq(r.ProductID, item.ProductID) {
				if r.MerchantID == nil || *r.MerchantID == uuid.Nil || *r.MerchantID == in.MerchantID {
					spec = 7
					scope = "product"
				}
			}
		case "category":
			catMatch := false
			if item != nil && uuidPtrPtrEq(r.ProductCategoryID, item.ProductCategoryID) {
				catMatch = true
			} else if r.CategoryID != nil && *r.CategoryID != uuid.Nil {
				if item != nil && (uuidPtrPtrEq(r.CategoryID, item.MasterCategoryID) || uuidPtrPtrEq(r.CategoryID, item.ProductCategoryID)) {
					catMatch = true
				} else if (item == nil || (item.ProductCategoryID == nil && item.MasterCategoryID == nil)) && merchantCatSet[*r.CategoryID] {
					catMatch = true
				}
			}
			if catMatch {
				if r.MerchantID != nil && *r.MerchantID != uuid.Nil {
					if *r.MerchantID == in.MerchantID {
						spec = 6
						scope = "category"
					}
				} else {
					spec = 5
					scope = "category"
				}
			}
		case "merchant":
			if uuidPtrEq(r.MerchantID, in.MerchantID) {
				spec = 4
				scope = "merchant"
			}
		case "zone":
			if uuidPtrPtrEq(r.ZoneID, in.ZoneID) {
				spec = 3
				scope = "zone"
			}
		case "city":
			if strings.TrimSpace(r.CityName) != "" && strings.EqualFold(strings.TrimSpace(r.CityName), strings.TrimSpace(in.CityName)) {
				spec = 2
				scope = "city"
			}
		case "country":
			if uuidPtrPtrEq(r.CountryID, in.CountryID) {
				spec = 1
				scope = "country"
			}
		case "global":
			spec = 0
			scope = "global"
		}

		if spec < 0 {
			continue
		}
		if best.rule == nil ||
			spec > best.specificity ||
			(spec == best.specificity && r.Priority > best.rule.Priority) ||
			(spec == best.specificity && r.Priority == best.rule.Priority && r.CreatedAt.After(best.rule.CreatedAt)) {
			rc := r
			best = matchedRule{rule: &rc, specificity: spec, scope: scope}
		}
	}
	return best
}

// EvaluateHybridCommission computes the exact commission for an order using 3-level hybrid rules:
// Product (5) > Store+Category (4) > Global Category (3) > Store/Merchant (2) > Zone (1) > Global (0) > Merchant Default > Platform Default.
func EvaluateHybridCommission(in CommissionEvalInput, rules []CommissionRuleSpec) CommissionEvalResult {
	base := in.CommissionBase
	if base < 0 {
		base = 0
	}
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	platformDefault := in.PlatformDefaultPct
	if platformDefault <= 0 {
		platformDefault = 15.0
	}

	merchantCatSet := make(map[uuid.UUID]bool, len(in.MerchantCategoryIDs))
	for _, cid := range in.MerchantCategoryIDs {
		if cid != uuid.Nil {
			merchantCatSet[cid] = true
		}
	}

	active := make([]CommissionRuleSpec, 0, len(rules))
	for _, r := range rules {
		if ruleActiveForOrder(r, base, now) {
			active = append(active, r)
		}
	}

	fallbackPct := platformDefault
	fallbackScope := "platform_default"
	fallbackName := fmt.Sprintf("Platform Default (%.2f%%)", platformDefault)
	if in.MerchantDefaultPct != nil && *in.MerchantDefaultPct > 0 {
		fallbackPct = *in.MerchantDefaultPct
		fallbackScope = "merchant_default"
		fallbackName = fmt.Sprintf("Store Default (%.2f%%)", fallbackPct)
	}

	// Single order-level evaluation when no line items are provided
	if len(in.Items) == 0 {
		m := resolveRuleForItem(in, nil, active, merchantCatSet)
		var comm int64
		var winID *uuid.UUID
		winName := fallbackName
		winScope := fallbackScope
		calcType := "percentage"
		applyPer := "order"
		rateLabel := fmt.Sprintf("%.2f%%", fallbackPct)

		if m.rule != nil {
			comm, rateLabel = evalRuleAmount(m.rule, base, 1)
			id := m.rule.ID
			winID = &id
			winName = m.rule.Name
			winScope = m.scope
			calcType = m.rule.CalcType
			applyPer = m.rule.ApplyPer
		} else {
			comm = calcPercentMinor(base, fallbackPct)
		}
		comm = clampInt64(comm, 0, base)
		effBP := int64(0)
		effPct := 0.0
		if base > 0 {
			effPct = math.Round(float64(comm)*10000.0/float64(base)) / 100.0
			effBP = int64(math.Round(float64(comm) * 10000.0 / float64(base)))
		}
		return CommissionEvalResult{
			CommissionBase:   base,
			TotalCommission:  comm,
			NetToMerchant:    base - comm,
			EffectiveRateBP:  effBP,
			EffectiveRatePct: effPct,
			WinningRuleID:    winID,
			WinningRuleName:  winName,
			WinningScope:     winScope,
			IsHybrid:         false,
			Lines: []CommissionLineBreakdown{{
				Quantity:         1,
				LineTotal:        base,
				RuleID:           winID,
				RuleName:         winName,
				Scope:            winScope,
				CalcType:         calcType,
				ApplyPer:         applyPer,
				RateLabel:        rateLabel,
				CommissionAmount: comm,
			}},
		}
	}

	// Resolve winning rule per line item
	matches := make([]matchedRule, len(in.Items))
	var sumLineTotals int64
	uniqueRuleKeys := make(map[string]bool)
	for i := range in.Items {
		if in.Items[i].LineTotal > 0 {
			sumLineTotals += in.Items[i].LineTotal
		}
		m := resolveRuleForItem(in, &in.Items[i], active, merchantCatSet)
		matches[i] = m
		if m.rule != nil {
			uniqueRuleKeys[m.rule.ID.String()] = true
		} else {
			uniqueRuleKeys["fallback:"+fallbackScope] = true
		}
	}

	// Scale item bases proportionally if tax-inclusive or merchant-funded discount reduced CommissionBase below sum(LineTotal)
	itemBases := make([]int64, len(in.Items))
	if sumLineTotals > 0 && base != sumLineTotals {
		var allocated int64
		for i, it := range in.Items {
			if i == len(in.Items)-1 {
				itemBases[i] = clampInt64(base-allocated, 0, base)
			} else {
				share := int64(math.Round(float64(it.LineTotal) * float64(base) / float64(sumLineTotals)))
				itemBases[i] = clampInt64(share, 0, base-allocated)
				allocated += itemBases[i]
			}
		}
	} else {
		for i, it := range in.Items {
			itemBases[i] = it.LineTotal
		}
	}

	// If every item resolves to the SAME order-level rule, evaluate once against full CommissionBase
	if len(uniqueRuleKeys) == 1 && matches[0].rule != nil && strings.ToLower(matches[0].rule.ApplyPer) != "item" {
		r := matches[0].rule
		totalComm, rateLabel := evalRuleAmount(r, base, 1)
		totalComm = clampInt64(totalComm, 0, base)
		lines := make([]CommissionLineBreakdown, len(in.Items))
		var allocated int64
		for i, it := range in.Items {
			var lineComm int64
			if i == len(in.Items)-1 {
				lineComm = totalComm - allocated
			} else if base > 0 {
				lineComm = int64(math.Round(float64(itemBases[i]) * float64(totalComm) / float64(base)))
				allocated += lineComm
			}
			id := r.ID
			lines[i] = CommissionLineBreakdown{
				OrderItemID:       it.OrderItemID,
				ProductID:         it.ProductID,
				ProductCategoryID: it.ProductCategoryID,
				Name:              it.Name,
				Quantity:          it.Quantity,
				LineTotal:         it.LineTotal,
				RuleID:            &id,
				RuleName:          r.Name,
				Scope:             matches[0].scope,
				CalcType:          r.CalcType,
				ApplyPer:          r.ApplyPer,
				RateLabel:         rateLabel,
				CommissionAmount:  lineComm,
			}
		}
		effBP := int64(0)
		effPct := 0.0
		if base > 0 {
			effPct = math.Round(float64(totalComm)*10000.0/float64(base)) / 100.0
			effBP = int64(math.Round(float64(totalComm) * 10000.0 / float64(base)))
		}
		id := r.ID
		return CommissionEvalResult{
			CommissionBase:   base,
			TotalCommission:  totalComm,
			NetToMerchant:    base - totalComm,
			EffectiveRateBP:  effBP,
			EffectiveRatePct: effPct,
			WinningRuleID:    &id,
			WinningRuleName:  r.Name,
			WinningScope:     matches[0].scope,
			IsHybrid:         false,
			Lines:            lines,
		}
	}

	// Hybrid / item-level evaluation:
	// Group order-level flat_amount or tiered rules so an order-level flat fee is charged ONCE per group,
	// not multiplied by the number of fallback items!
	orderGroupIndices := make(map[uuid.UUID][]int)
	for i, m := range matches {
		if m.rule != nil && strings.ToLower(m.rule.ApplyPer) != "item" &&
			(strings.ToLower(m.rule.CalcType) == "flat_amount" || strings.ToLower(m.rule.CalcType) == "tiered") {
			orderGroupIndices[m.rule.ID] = append(orderGroupIndices[m.rule.ID], i)
		}
	}

	lines := make([]CommissionLineBreakdown, len(in.Items))
	handled := make([]bool, len(in.Items))

	// First evaluate grouped order-level flat/tiered rules once per group
	for _, idxs := range orderGroupIndices {
		r := matches[idxs[0]].rule
		scope := matches[idxs[0]].scope
		var groupBase int64
		for _, idx := range idxs {
			groupBase += itemBases[idx]
		}
		groupComm, rateLabel := evalRuleAmount(r, groupBase, 1)
		groupComm = clampInt64(groupComm, 0, groupBase)
		var allocated int64
		for k, idx := range idxs {
			it := in.Items[idx]
			var lineComm int64
			if k == len(idxs)-1 {
				lineComm = groupComm - allocated
			} else if groupBase > 0 {
				lineComm = int64(math.Round(float64(itemBases[idx]) * float64(groupComm) / float64(groupBase)))
				allocated += lineComm
			}
			id := r.ID
			lines[idx] = CommissionLineBreakdown{
				OrderItemID:       it.OrderItemID,
				ProductID:         it.ProductID,
				ProductCategoryID: it.ProductCategoryID,
				Name:              it.Name,
				Quantity:          it.Quantity,
				LineTotal:         it.LineTotal,
				RuleID:            &id,
				RuleName:          r.Name,
				Scope:             scope,
				CalcType:          r.CalcType,
				ApplyPer:          r.ApplyPer,
				RateLabel:         rateLabel,
				CommissionAmount:  lineComm,
			}
			handled[idx] = true
		}
	}

	// Evaluate remaining items individually (item-level rules, percentage rules, or fallback)
	for i, it := range in.Items {
		if handled[i] {
			continue
		}
		m := matches[i]
		if m.rule != nil {
			comm, rateLabel := evalRuleAmount(m.rule, itemBases[i], it.Quantity)
			id := m.rule.ID
			lines[i] = CommissionLineBreakdown{
				OrderItemID:       it.OrderItemID,
				ProductID:         it.ProductID,
				ProductCategoryID: it.ProductCategoryID,
				Name:              it.Name,
				Quantity:          it.Quantity,
				LineTotal:         it.LineTotal,
				RuleID:            &id,
				RuleName:          m.rule.Name,
				Scope:             m.scope,
				CalcType:          m.rule.CalcType,
				ApplyPer:          m.rule.ApplyPer,
				RateLabel:         rateLabel,
				CommissionAmount:  comm,
			}
		} else {
			comm := calcPercentMinor(itemBases[i], fallbackPct)
			lines[i] = CommissionLineBreakdown{
				OrderItemID:       it.OrderItemID,
				ProductID:         it.ProductID,
				ProductCategoryID: it.ProductCategoryID,
				Name:              it.Name,
				Quantity:          it.Quantity,
				LineTotal:         it.LineTotal,
				RuleName:          fallbackName,
				Scope:             fallbackScope,
				CalcType:          "percentage",
				ApplyPer:          "order",
				RateLabel:         fmt.Sprintf("%.2f%%", fallbackPct),
				CommissionAmount:  comm,
			}
		}
	}

	var totalComm int64
	for _, l := range lines {
		totalComm += l.CommissionAmount
	}
	totalComm = clampInt64(totalComm, 0, base)

	effBP := int64(0)
	effPct := 0.0
	if base > 0 {
		effPct = math.Round(float64(totalComm)*10000.0/float64(base)) / 100.0
		effBP = int64(math.Round(float64(totalComm) * 10000.0 / float64(base)))
	}

	isHybrid := len(uniqueRuleKeys) > 1
	winName := fallbackName
	winScope := fallbackScope
	var winID *uuid.UUID
	if isHybrid {
		winName = fmt.Sprintf("Hybrid (%d rules)", len(uniqueRuleKeys))
		winScope = "hybrid"
	} else if len(lines) > 0 {
		winID = lines[0].RuleID
		winName = lines[0].RuleName
		winScope = lines[0].Scope
	}

	return CommissionEvalResult{
		CommissionBase:   base,
		TotalCommission:  totalComm,
		NetToMerchant:    base - totalComm,
		EffectiveRateBP:  effBP,
		EffectiveRatePct: effPct,
		WinningRuleID:    winID,
		WinningRuleName:  winName,
		WinningScope:     winScope,
		IsHybrid:         isHybrid,
		Lines:            lines,
	}
}

// LoadActiveCommissionRulesDB loads all active commission_rules rows into normalized CommissionRuleSpec structs.
func LoadActiveCommissionRulesDB(ctx context.Context, db *gorm.DB) ([]CommissionRuleSpec, error) {
	type dbRow struct {
		ID                uuid.UUID  `gorm:"column:id"`
		Name              string     `gorm:"column:name"`
		RuleType          string     `gorm:"column:rule_type"`
		CalcType          string     `gorm:"column:calc_type"`
		TierBasis         string     `gorm:"column:tier_basis"`
		CommissionPct     float64    `gorm:"column:commission_pct"`
		FlatAmount        int64      `gorm:"column:flat_amount"`
		ApplyPer          string     `gorm:"column:apply_per"`
		TiersRaw          []byte     `gorm:"column:tiers"`
		CountryID         *uuid.UUID `gorm:"column:country_id"`
		CityName          string     `gorm:"column:city_name"`
		MerchantID        *uuid.UUID `gorm:"column:merchant_id"`
		ZoneID            *uuid.UUID `gorm:"column:zone_id"`
		CategoryID        *uuid.UUID `gorm:"column:category_id"`
		ProductID         *uuid.UUID `gorm:"column:product_id"`
		ProductCategoryID *uuid.UUID `gorm:"column:product_category_id"`
		MinOrder          int64      `gorm:"column:min_order"`
		Priority          int        `gorm:"column:priority"`
		IsActive          bool       `gorm:"column:is_active"`
		StartsAt          *time.Time `gorm:"column:starts_at"`
		EndsAt            *time.Time `gorm:"column:ends_at"`
		CreatedAt         time.Time  `gorm:"column:created_at"`
	}
	var rows []dbRow
	err := db.WithContext(ctx).Raw(`
		SELECT id, name, rule_type,
		       COALESCE(NULLIF(calc_type, ''), 'percentage') AS calc_type,
		       COALESCE(NULLIF(tier_basis, ''), 'amount') AS tier_basis,
		       COALESCE(commission_pct, 0) AS commission_pct,
		       COALESCE(flat_amount, 0) AS flat_amount,
		       COALESCE(NULLIF(apply_per, ''), 'order') AS apply_per,
		       COALESCE(tiers, '[]'::jsonb) AS tiers,
		       country_id, COALESCE(city_name, '') AS city_name,
		       merchant_id, zone_id, category_id, product_id, product_category_id,
		       COALESCE(min_order, 0) AS min_order,
		       COALESCE(priority, 0) AS priority,
		       COALESCE(is_active, true) AS is_active,
		       starts_at, ends_at, created_at
		FROM commission_rules
		WHERE is_active = true
		ORDER BY priority DESC, created_at DESC
	`).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	out := make([]CommissionRuleSpec, 0, len(rows))
	for _, row := range rows {
		var tiers []CommissionTier
		if len(row.TiersRaw) > 0 {
			_ = json.Unmarshal(row.TiersRaw, &tiers)
		}
		out = append(out, CommissionRuleSpec{
			ID:                row.ID,
			Name:              row.Name,
			RuleType:          row.RuleType,
			CalcType:          row.CalcType,
			TierBasis:         row.TierBasis,
			RatePct:           row.CommissionPct,
			FlatAmount:        row.FlatAmount,
			ApplyPer:          row.ApplyPer,
			Tiers:             tiers,
			CountryID:         row.CountryID,
			CityName:          strings.TrimSpace(row.CityName),
			MerchantID:        row.MerchantID,
			ZoneID:            row.ZoneID,
			CategoryID:        row.CategoryID,
			ProductID:         row.ProductID,
			ProductCategoryID: row.ProductCategoryID,
			MinOrder:          row.MinOrder,
			Priority:          row.Priority,
			IsActive:          row.IsActive,
			StartsAt:          row.StartsAt,
			EndsAt:            row.EndsAt,
			CreatedAt:         row.CreatedAt,
		})
	}
	return out, nil
}

// EvaluateOrderCommissionDB loads active rules and merchant context from DB, then runs EvaluateHybridCommission.
func EvaluateOrderCommissionDB(
	ctx context.Context,
	db *gorm.DB,
	merchantID uuid.UUID,
	zoneIDOverride *uuid.UUID,
	commissionBase int64,
	items []CommissionLineInput,
	cfg Config,
) (CommissionEvalResult, error) {
	in := CommissionEvalInput{
		MerchantID:         merchantID,
		ZoneID:             zoneIDOverride,
		PlatformDefaultPct: cfg.DefaultCommissionPct,
		CommissionBase:     commissionBase,
		Items:              items,
		Now:                time.Now().UTC(),
	}

	if merchantID != uuid.Nil {
		var m struct {
			ZoneID         *uuid.UUID `gorm:"column:zone_id"`
			CountryID      *uuid.UUID `gorm:"column:country_id"`
			CityName       string     `gorm:"column:city_name"`
			CommissionRate *float64   `gorm:"column:commission_rate"`
		}
		if err := db.WithContext(ctx).Raw(
			`SELECT m.zone_id, m.country_id,
			        COALESCE(NULLIF(m.city_name, ''), COALESCE(ct.name, '')) AS city_name,
			        m.commission_rate
			 FROM merchants m
			 LEFT JOIN zones z ON z.id = m.zone_id
			 LEFT JOIN cities ct ON ct.id = z.city_id
			 WHERE m.id = ? LIMIT 1`,
			merchantID,
		).Scan(&m).Error; err == nil {
			if in.ZoneID == nil {
				in.ZoneID = m.ZoneID
			}
			in.CountryID = m.CountryID
			in.CityName = strings.TrimSpace(m.CityName)
			in.MerchantDefaultPct = m.CommissionRate
		}

		// Hydrate MasterCategoryID for each line item from product_categories.master_category_id
		pcIDs := make([]uuid.UUID, 0, len(in.Items))
		for _, it := range in.Items {
			if it.ProductCategoryID != nil && *it.ProductCategoryID != uuid.Nil && it.MasterCategoryID == nil {
				pcIDs = append(pcIDs, *it.ProductCategoryID)
			}
		}
		if len(pcIDs) > 0 {
			var pcRows []struct {
				ID               uuid.UUID  `gorm:"column:id"`
				MasterCategoryID *uuid.UUID `gorm:"column:master_category_id"`
			}
			if err := db.WithContext(ctx).Raw(
				`SELECT id, master_category_id FROM product_categories WHERE id IN ? AND master_category_id IS NOT NULL`,
				pcIDs,
			).Scan(&pcRows).Error; err == nil {
				pcMap := make(map[uuid.UUID]*uuid.UUID, len(pcRows))
				for _, r := range pcRows {
					pcMap[r.ID] = r.MasterCategoryID
				}
				for i := range in.Items {
					if in.Items[i].ProductCategoryID != nil && in.Items[i].MasterCategoryID == nil {
						if mc, ok := pcMap[*in.Items[i].ProductCategoryID]; ok {
							in.Items[i].MasterCategoryID = mc
						}
					}
				}
			}
		}

		var catIDs []uuid.UUID
		_ = db.WithContext(ctx).Raw(
			`SELECT category_id FROM merchant_category_map WHERE merchant_id = ?`,
			merchantID,
		).Scan(&catIDs).Error
		in.MerchantCategoryIDs = catIDs
	}

	rules, err := LoadActiveCommissionRulesDB(ctx, db)
	if err != nil {
		return EvaluateHybridCommission(in, nil), err
	}
	return EvaluateHybridCommission(in, rules), nil
}
