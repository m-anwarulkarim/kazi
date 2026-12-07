package order

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

const (
	maxItemQuantity = 99
	maxTipBDT       = 5000.0
)

// PricingError is a checkout validation failure (unavailable item, bad addon, wrong merchant...).
// It maps to HTTP 422 with a bilingual, client-safe message.
type PricingError struct{ Msg string }

func (e *PricingError) Error() string { return e.Msg }

func pricingErr(bn, en string) error { return &PricingError{Msg: bn + " | " + en} }

// addonPrice is an add-on (or variant option) price resolved from the database, in paisa.
type addonPrice struct {
	ID        uuid.UUID
	ProductID uuid.UUID
	Name      string
	Price     int64
	Available bool
}

// buildPricedItems computes order lines purely from database-sourced prices. Client-supplied
// unit_price / addon price / addon name are ignored entirely.
func buildPricedItems(items []OrderItemRequest, merchantID uuid.UUID, products map[uuid.UUID]models.Product, addons map[uuid.UUID]addonPrice) ([]models.OrderItem, int64, error) {
	var subtotal int64
	out := make([]models.OrderItem, 0, len(items))

	for _, it := range items {
		if it.Quantity < 1 || it.Quantity > maxItemQuantity {
			return nil, 0, pricingErr("পরিমাণ ১ থেকে ৯৯ এর মধ্যে হতে হবে", "Quantity must be between 1 and 99")
		}
		p, ok := products[it.ProductID]
		if !ok || p.DeletedAt.Valid {
			return nil, 0, pricingErr("একটি আইটেম আর পাওয়া যায় না", "An item in your cart no longer exists")
		}
		if p.MerchantID != merchantID {
			return nil, 0, pricingErr("আইটেমটি এই রেস্টুরেন্টের নয়", fmt.Sprintf("Item %q does not belong to this restaurant", p.Name))
		}
		if !p.IsAvailable || (p.Status != "" && p.Status != "active") {
			return nil, 0, pricingErr(fmt.Sprintf("%s এখন পাওয়া যাচ্ছে না", p.Name), fmt.Sprintf("%s is currently unavailable", p.Name))
		}
		if p.TrackStock && p.StockQuantity != nil && *p.StockQuantity < it.Quantity {
			return nil, 0, pricingErr(fmt.Sprintf("%s এর স্টক যথেষ্ট নয়", p.Name), fmt.Sprintf("Not enough stock for %s", p.Name))
		}
		if p.Price < 0 {
			return nil, 0, pricingErr("আইটেমের দাম সঠিক নয়", "Item price is invalid")
		}

		unit := p.Price
		lineTotal := unit * int64(it.Quantity)

		var selected []SelectedOption
		seen := map[uuid.UUID]bool{}
		for _, a := range it.Addons {
			if seen[a.AddonID] {
				return nil, 0, pricingErr("একই অ্যাড-অন দুইবার দেওয়া হয়েছে", "Duplicate add-on in item")
			}
			seen[a.AddonID] = true
			ap, ok := addons[a.AddonID]
			if !ok || ap.ProductID != p.ID {
				return nil, 0, pricingErr("অ্যাড-অন পাওয়া যায়নি", fmt.Sprintf("Add-on is not valid for %s", p.Name))
			}
			if !ap.Available {
				return nil, 0, pricingErr(fmt.Sprintf("%s এখন পাওয়া যাচ্ছে না", ap.Name), fmt.Sprintf("Add-on %s is currently unavailable", ap.Name))
			}
			lineTotal += ap.Price * int64(it.Quantity)
			selected = append(selected, SelectedOption{AddonID: ap.ID, AddonName: ap.Name, Price: ap.Price})
		}
		if lineTotal < 0 {
			return nil, 0, pricingErr("আইটেমের দাম সঠিক নয়", "Item price is invalid")
		}

		var optsJSON models.JSON
		if len(selected) > 0 {
			data, _ := json.Marshal(selected)
			optsJSON = models.JSON(data)
		}

		subtotal += lineTotal
		out = append(out, models.OrderItem{
			ProductID:           p.ID,
			ProductName:         p.Name,
			ShortName:           p.ShortName,
			Quantity:            it.Quantity,
			UnitPrice:           unit,
			TotalPrice:          lineTotal,
			SpecialInstructions: StrPtr(it.Notes),
			SelectedAddons:      optsJSON,
		})
	}
	return out, subtotal, nil
}

// loadPricingCatalog fetches products, add-ons and variant options for the cart in three batched queries.
func loadPricingCatalog(ctx context.Context, db *gorm.DB, items []OrderItemRequest) (map[uuid.UUID]models.Product, map[uuid.UUID]addonPrice, error) {
	productIDs := make([]uuid.UUID, 0, len(items))
	addonIDs := make([]uuid.UUID, 0)
	seenP := map[uuid.UUID]bool{}
	seenA := map[uuid.UUID]bool{}
	for _, it := range items {
		if !seenP[it.ProductID] {
			seenP[it.ProductID] = true
			productIDs = append(productIDs, it.ProductID)
		}
		for _, a := range it.Addons {
			if !seenA[a.AddonID] {
				seenA[a.AddonID] = true
				addonIDs = append(addonIDs, a.AddonID)
			}
		}
	}

	var prods []models.Product
	if err := db.WithContext(ctx).Where("id IN ? AND deleted_at IS NULL", productIDs).Find(&prods).Error; err != nil {
		return nil, nil, fmt.Errorf("failed to load products: %w", err)
	}
	products := make(map[uuid.UUID]models.Product, len(prods))
	for _, p := range prods {
		products[p.ID] = p
	}

	addons := map[uuid.UUID]addonPrice{}
	if len(addonIDs) > 0 {
		var pa []models.ProductAddon
		if err := db.WithContext(ctx).Where("id IN ?", addonIDs).Find(&pa).Error; err != nil {
			return nil, nil, fmt.Errorf("failed to load add-ons: %w", err)
		}
		for _, a := range pa {
			addons[a.ID] = addonPrice{ID: a.ID, ProductID: a.ProductID, Name: a.Name, Price: a.Price, Available: a.IsAvailable}
		}

		var opts []struct {
			ID            uuid.UUID `gorm:"column:id"`
			ProductID     uuid.UUID `gorm:"column:product_id"`
			Name          string    `gorm:"column:name"`
			PriceModifier int64     `gorm:"column:price_modifier"`
			IsAvailable   bool      `gorm:"column:is_available"`
		}
		if err := db.WithContext(ctx).Raw(`
			SELECT o.id, v.product_id, o.name, o.price_modifier, o.is_available
			FROM product_variant_options o
			JOIN product_variants v ON v.id = o.variant_id
			WHERE o.id IN ?`, addonIDs).Scan(&opts).Error; err != nil {
			return nil, nil, fmt.Errorf("failed to load variant options: %w", err)
		}
		for _, o := range opts {
			if _, exists := addons[o.ID]; !exists {
				addons[o.ID] = addonPrice{ID: o.ID, ProductID: o.ProductID, Name: o.Name, Price: o.PriceModifier, Available: o.IsAvailable}
			}
		}
	}
	return products, addons, nil
}

// priceOrderItems is the authoritative server-side pricing step used by CreateOrder.
func (s *orderService) priceOrderItems(ctx context.Context, req *CreateOrderRequest) ([]models.OrderItem, int64, error) {
	if s.db == nil {
		return nil, 0, fmt.Errorf("failed to price order: database unavailable")
	}
	products, addons, err := loadPricingCatalog(ctx, s.db, req.Items)
	if err != nil {
		return nil, 0, err
	}
	return buildPricedItems(req.Items, req.MerchantID, products, addons)
}

func validateTip(tipBDT float64) error {
	if tipBDT < 0 || tipBDT > maxTipBDT {
		return pricingErr("টিপের পরিমাণ সঠিক নয়", "Tip amount is invalid")
	}
	return nil
}
