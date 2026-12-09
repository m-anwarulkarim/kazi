package order

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

func testProduct(merchant uuid.UUID, price int64) models.Product {
	return models.Product{ID: uuid.New(), MerchantID: merchant, Name: "Kacchi", Price: price, IsAvailable: true, Status: "active"}
}

func TestBuildPricedItemsIgnoresClientPrices(t *testing.T) {
	m := uuid.New()
	p := testProduct(m, 25000)
	addon := addonPrice{ID: uuid.New(), ProductID: p.ID, Name: "Borhani", Price: 3000, Available: true}

	items := []OrderItemRequest{{
		ProductID: p.ID, ItemName: "Hacked", Quantity: 2, UnitPrice: 1,
		Addons: []OrderItemAddonRequest{{AddonID: addon.ID, AddonName: "Free", Price: 0}},
	}}
	got, subtotal, err := buildPricedItems(items, m, map[uuid.UUID]models.Product{p.ID: p}, map[uuid.UUID]addonPrice{addon.ID: addon}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := int64((25000 + 3000) * 2); subtotal != want {
		t.Fatalf("subtotal = %d, want %d", subtotal, want)
	}
	if got[0].UnitPrice != 25000 || got[0].TotalPrice != 56000 || got[0].ProductName != "Kacchi" {
		t.Fatalf("unexpected line: %+v", got[0])
	}
}

func TestBuildPricedItemsRejections(t *testing.T) {
	m := uuid.New()
	other := uuid.New()
	good := testProduct(m, 10000)
	foreign := testProduct(other, 10000)
	off := testProduct(m, 10000)
	off.IsAvailable = false
	inactive := testProduct(m, 10000)
	inactive.Status = "draft"
	deleted := testProduct(m, 10000)
	deleted.DeletedAt = gorm.DeletedAt{Time: time.Now(), Valid: true}
	stock := 1
	low := testProduct(m, 10000)
	low.TrackStock, low.StockQuantity = true, &stock

	products := map[uuid.UUID]models.Product{good.ID: good, foreign.ID: foreign, off.ID: off, inactive.ID: inactive, deleted.ID: deleted, low.ID: low}
	badAddon := addonPrice{ID: uuid.New(), ProductID: uuid.New(), Name: "x", Price: 100, Available: true}
	offAddon := addonPrice{ID: uuid.New(), ProductID: good.ID, Name: "y", Price: 100, Available: false}
	addons := map[uuid.UUID]addonPrice{badAddon.ID: badAddon, offAddon.ID: offAddon}

	cases := map[string]OrderItemRequest{
		"unknown product":   {ProductID: uuid.New(), Quantity: 1},
		"other merchant":    {ProductID: foreign.ID, Quantity: 1},
		"unavailable":       {ProductID: off.ID, Quantity: 1},
		"inactive status":   {ProductID: inactive.ID, Quantity: 1},
		"deleted":           {ProductID: deleted.ID, Quantity: 1},
		"insufficient":      {ProductID: low.ID, Quantity: 2},
		"zero quantity":     {ProductID: good.ID, Quantity: 0},
		"huge quantity":     {ProductID: good.ID, Quantity: 1000},
		"addon of other":    {ProductID: good.ID, Quantity: 1, Addons: []OrderItemAddonRequest{{AddonID: badAddon.ID}}},
		"unavailable addon": {ProductID: good.ID, Quantity: 1, Addons: []OrderItemAddonRequest{{AddonID: offAddon.ID}}},
		"unknown addon":     {ProductID: good.ID, Quantity: 1, Addons: []OrderItemAddonRequest{{AddonID: uuid.New()}}},
		"duplicate addon":   {ProductID: good.ID, Quantity: 1, Addons: []OrderItemAddonRequest{{AddonID: badAddon.ID}, {AddonID: badAddon.ID}}},
	}
	for name, it := range cases {
		_, _, err := buildPricedItems([]OrderItemRequest{it}, m, products, addons, nil)
		var pe *PricingError
		if !errors.As(err, &pe) {
			t.Errorf("%s: expected PricingError, got %v", name, err)
			continue
		}
		if st, _ := OrderErrorStatus(err); st != http.StatusUnprocessableEntity {
			t.Errorf("%s: status = %d, want 422", name, st)
		}
	}
}

func TestValidateTip(t *testing.T) {
	mkt := market{Code: "BD", Currency: "BDT"} // MaxTipMinor unset -> built-in 500000-minor (5000.00) cap
	for _, tip := range []float64{0, 10, 5000} {
		if err := validateTip(tip, mkt); err != nil {
			t.Errorf("tip %v should be valid: %v", tip, err)
		}
	}
	for _, tip := range []float64{-1, 5000.01, 1e9} {
		if err := validateTip(tip, mkt); err == nil {
			t.Errorf("tip %v should be rejected", tip)
		}
	}

	capMinor := int64(200000) // 2000.00 configured cap
	custom := market{Code: "GB", Currency: "GBP", MaxTipMinor: &capMinor}
	if err := validateTip(1999.99, custom); err != nil {
		t.Errorf("tip under configured cap should be valid: %v", err)
	}
	if err := validateTip(2000.01, custom); err == nil {
		t.Error("tip over configured cap should be rejected")
	}
}

func modGroup(productID uuid.UUID, mandatory bool, selType string, min, max int, opts ...models.ProductModifierOption) models.ProductModifierGroup {
	return models.ProductModifierGroup{
		ID: uuid.New(), ProductID: productID, Name: "Size", IsMandatory: mandatory,
		SelectionType: selType, MinSelect: min, MaxSelect: max, IsActive: true, Options: opts,
	}
}

func modOpt(name string, delta int64, available bool) models.ProductModifierOption {
	return models.ProductModifierOption{ID: uuid.New(), Name: name, PriceDelta: delta, IsAvailable: available}
}

func TestBuildPricedItemsModifierValidation(t *testing.T) {
	m := uuid.New()
	p := testProduct(m, 10000)

	small := modOpt("Small", 0, true)
	large := modOpt("Large", 500, true)
	sizeGroup := modGroup(p.ID, true, models.ModifierSelectionSingle, 1, 1, small, large)

	red := modOpt("Red", 0, true)
	blue := modOpt("Blue", 0, true)
	colorGroup := modGroup(p.ID, false, models.ModifierSelectionMultiple, 0, 1, red, blue)

	groups := map[uuid.UUID][]models.ProductModifierGroup{p.ID: {sizeGroup, colorGroup}}
	products := map[uuid.UUID]models.Product{p.ID: p}

	t.Run("mandatory single missing -> 422", func(t *testing.T) {
		it := OrderItemRequest{ProductID: p.ID, Quantity: 1}
		if _, _, err := buildPricedItems([]OrderItemRequest{it}, m, products, nil, groups); err == nil {
			t.Fatal("expected rejection for missing mandatory selection")
		}
	})

	t.Run("single group with two options -> 422", func(t *testing.T) {
		it := OrderItemRequest{ProductID: p.ID, Quantity: 1, Modifiers: []SelectedModifierRequest{
			{GroupID: sizeGroup.ID, OptionIDs: []uuid.UUID{small.ID, large.ID}},
		}}
		if _, _, err := buildPricedItems([]OrderItemRequest{it}, m, products, nil, groups); err == nil {
			t.Fatal("expected rejection for over-selecting a single-choice group")
		}
	})

	t.Run("multiple group over max_select -> 422", func(t *testing.T) {
		it := OrderItemRequest{ProductID: p.ID, Quantity: 1, Modifiers: []SelectedModifierRequest{
			{GroupID: sizeGroup.ID, OptionIDs: []uuid.UUID{small.ID}},
			{GroupID: colorGroup.ID, OptionIDs: []uuid.UUID{red.ID, blue.ID}},
		}}
		if _, _, err := buildPricedItems([]OrderItemRequest{it}, m, products, nil, groups); err == nil {
			t.Fatal("expected rejection for exceeding max_select")
		}
	})

	t.Run("valid size+color -> priced from DB", func(t *testing.T) {
		it := OrderItemRequest{ProductID: p.ID, Quantity: 2, Modifiers: []SelectedModifierRequest{
			{GroupID: sizeGroup.ID, OptionIDs: []uuid.UUID{large.ID}},
			{GroupID: colorGroup.ID, OptionIDs: []uuid.UUID{red.ID}},
		}}
		lines, subtotal, err := buildPricedItems([]OrderItemRequest{it}, m, products, nil, groups)
		if err != nil {
			t.Fatalf("expected success, got %v", err)
		}
		want := int64((10000 + 500) * 2) // unit price + Large's price_delta, x2 quantity; Red adds 0
		if subtotal != want {
			t.Fatalf("subtotal = %d, want %d", subtotal, want)
		}
		if len(lines[0].SelectedAddons) == 0 {
			t.Fatal("expected selected modifiers to be persisted")
		}
	})
}
