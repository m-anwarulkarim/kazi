package finance

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCommissionPrecedence_CountryCityAndMultiDepartmentSuperstore(t *testing.T) {
	now := time.Now().UTC()
	merchantID := uuid.New()
	zoneID := uuid.New()
	countryID := uuid.New()

	prodSpecialID := uuid.New()
	prodPharmaID := uuid.New()
	prodGroceryID := uuid.New()

	pcPharmaID := uuid.New()
	pcGroceryID := uuid.New()
	masterPharmaCatID := uuid.New()
	masterGroceryCatID := uuid.New()

	rGlobal := CommissionRuleSpec{ID: uuid.New(), Name: "Global 15%", RuleType: "global", CalcType: "percentage", RatePct: 15, IsActive: true, CreatedAt: now}
	rCountry := CommissionRuleSpec{ID: uuid.New(), Name: "UK 14%", RuleType: "country", CountryID: &countryID, CalcType: "percentage", RatePct: 14, IsActive: true, CreatedAt: now}
	rCity := CommissionRuleSpec{ID: uuid.New(), Name: "London 12%", RuleType: "city", CityName: "London", CalcType: "percentage", RatePct: 12, IsActive: true, CreatedAt: now}
	rZone := CommissionRuleSpec{ID: uuid.New(), Name: "Central 11%", RuleType: "zone", ZoneID: &zoneID, CalcType: "percentage", RatePct: 11, IsActive: true, CreatedAt: now}
	rMerchant := CommissionRuleSpec{ID: uuid.New(), Name: "Superstore 10%", RuleType: "merchant", MerchantID: &merchantID, CalcType: "percentage", RatePct: 10, IsActive: true, CreatedAt: now}
	rPharmaCat := CommissionRuleSpec{ID: uuid.New(), Name: "Pharmacy Global Cat 8%", RuleType: "category", CategoryID: &masterPharmaCatID, CalcType: "percentage", RatePct: 8, IsActive: true, CreatedAt: now}
	rProduct := CommissionRuleSpec{ID: uuid.New(), Name: "Hero SKU 5%", RuleType: "product", ProductID: &prodSpecialID, CalcType: "percentage", RatePct: 5, IsActive: true, CreatedAt: now}

	// 1. Multi-department Superstore order: Product (5%) + Pharmacy Global Category (8%) + Store fallback (10%)
	in := CommissionEvalInput{
		MerchantID:          merchantID,
		ZoneID:              &zoneID,
		CityName:            "london", // case-insensitive match
		CountryID:           &countryID,
		MerchantCategoryIDs: []uuid.UUID{masterPharmaCatID, masterGroceryCatID},
		CommissionBase:      30000,
		Items: []CommissionLineInput{
			{ProductID: &prodSpecialID, ProductCategoryID: &pcGroceryID, MasterCategoryID: &masterGroceryCatID, Name: "Hero SKU", Quantity: 1, LineTotal: 10000},
			{ProductID: &prodPharmaID, ProductCategoryID: &pcPharmaID, MasterCategoryID: &masterPharmaCatID, Name: "Paracetamol", Quantity: 1, LineTotal: 10000},
			{ProductID: &prodGroceryID, ProductCategoryID: &pcGroceryID, MasterCategoryID: &masterGroceryCatID, Name: "Fresh Milk", Quantity: 1, LineTotal: 10000},
		},
		Now: now,
	}

	res := EvaluateHybridCommission(in, []CommissionRuleSpec{rGlobal, rCountry, rCity, rZone, rMerchant, rPharmaCat, rProduct})
	if !res.IsHybrid {
		t.Fatalf("expected IsHybrid=true for multi-rule superstore order")
	}
	if len(res.Lines) != 3 {
		t.Fatalf("expected 3 line breakdowns, got %d", len(res.Lines))
	}
	// Item 0: Product rule (5% of 10000 = 500)
	if res.Lines[0].Scope != "product" || res.Lines[0].CommissionAmount != 500 {
		t.Fatalf("item 0: expected product/500, got %s/%d", res.Lines[0].Scope, res.Lines[0].CommissionAmount)
	}
	// Item 1: Pharmacy Global Category rule (8% of 10000 = 800)
	if res.Lines[1].Scope != "category" || res.Lines[1].CommissionAmount != 800 {
		t.Fatalf("item 1: expected category/800, got %s/%d", res.Lines[1].Scope, res.Lines[1].CommissionAmount)
	}
	// Item 2: Grocery item must NOT get Pharmacy category rule — should fall back to Merchant rule (10% of 10000 = 1000)
	if res.Lines[2].Scope != "merchant" || res.Lines[2].CommissionAmount != 1000 {
		t.Fatalf("item 2: expected merchant/1000 (not pharmacy category), got %s/%d", res.Lines[2].Scope, res.Lines[2].CommissionAmount)
	}
	if res.TotalCommission != 2300 {
		t.Fatalf("expected total commission 2300, got %d", res.TotalCommission)
	}

	// 2. Verify Zone > City > Country > Global cascade
	singleIn := CommissionEvalInput{
		MerchantID:     merchantID,
		ZoneID:         &zoneID,
		CityName:       "London",
		CountryID:      &countryID,
		CommissionBase: 10000,
		Items:          []CommissionLineInput{{ProductID: &prodGroceryID, ProductCategoryID: &pcGroceryID, MasterCategoryID: &masterGroceryCatID, Quantity: 1, LineTotal: 10000}},
		Now:            now,
	}

	if got := EvaluateHybridCommission(singleIn, []CommissionRuleSpec{rGlobal, rCountry, rCity, rZone}); got.WinningScope != "zone" || got.TotalCommission != 1100 {
		t.Fatalf("expected zone/1100, got %s/%d", got.WinningScope, got.TotalCommission)
	}
	if got := EvaluateHybridCommission(singleIn, []CommissionRuleSpec{rGlobal, rCountry, rCity}); got.WinningScope != "city" || got.TotalCommission != 1200 {
		t.Fatalf("expected city/1200, got %s/%d", got.WinningScope, got.TotalCommission)
	}
	if got := EvaluateHybridCommission(singleIn, []CommissionRuleSpec{rGlobal, rCountry}); got.WinningScope != "country" || got.TotalCommission != 1400 {
		t.Fatalf("expected country/1400, got %s/%d", got.WinningScope, got.TotalCommission)
	}
	if got := EvaluateHybridCommission(singleIn, []CommissionRuleSpec{rGlobal}); got.WinningScope != "global" || got.TotalCommission != 1500 {
		t.Fatalf("expected global/1500, got %s/%d", got.WinningScope, got.TotalCommission)
	}
}
