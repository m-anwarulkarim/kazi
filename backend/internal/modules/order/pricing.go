package order

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

const (
	maxItemQuantity = 99
)

// PricingError is a checkout validation failure (unavailable item, bad addon, wrong merchant...).
// It maps to HTTP 422 with a client-safe message.
type PricingError struct{ Msg string }

func (e *PricingError) Error() string { return e.Msg }

func pricingErr(msg string) error { return &PricingError{Msg: msg} }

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
func buildPricedItems(items []OrderItemRequest, merchantID uuid.UUID, products map[uuid.UUID]models.Product, addons map[uuid.UUID]addonPrice, modifierGroups map[uuid.UUID][]models.ProductModifierGroup) ([]models.OrderItem, int64, error) {
	var subtotal int64
	out := make([]models.OrderItem, 0, len(items))

	for _, it := range items {
		if it.Quantity < 1 || it.Quantity > maxItemQuantity {
			return nil, 0, pricingErr("Quantity must be between 1 and 99")
		}
		p, ok := products[it.ProductID]
		if !ok || p.DeletedAt.Valid {
			return nil, 0, pricingErr("An item in your cart no longer exists")
		}
		if p.MerchantID != merchantID {
			return nil, 0, pricingErr(fmt.Sprintf("Item %q does not belong to this store", p.Name))
		}
		if !p.IsAvailable || (p.Status != "" && p.Status != "active") {
			return nil, 0, pricingErr(fmt.Sprintf("%s is currently unavailable", p.Name))
		}
		if p.TrackStock && p.StockQuantity != nil && *p.StockQuantity < it.Quantity {
			return nil, 0, pricingErr(fmt.Sprintf("Not enough stock for %s", p.Name))
		}
		if p.Price < 0 {
			return nil, 0, pricingErr("Item price is invalid")
		}

		unit := p.Price
		var chosenVariantID *uuid.UUID
		var chosenVariantName *string
		if it.VariantID != nil && *it.VariantID != uuid.Nil {
			var matched *models.ProductSKUVariant
			for idx := range p.SKUVariants {
				if p.SKUVariants[idx].ID == *it.VariantID {
					matched = &p.SKUVariants[idx]
					break
				}
			}
			if matched == nil {
				return nil, 0, pricingErr(fmt.Sprintf("Selected variant is not valid for %s", p.Name))
			}
			if !matched.IsAvailable {
				return nil, 0, pricingErr(fmt.Sprintf("%s (%s) is currently unavailable", p.Name, matched.Name))
			}
			if matched.StockQuantity < it.Quantity {
				return nil, 0, pricingErr(fmt.Sprintf("Not enough stock for %s (%s)", p.Name, matched.Name))
			}
			unit = matched.Price
			vid := matched.ID
			vname := matched.Name
			chosenVariantID = &vid
			chosenVariantName = &vname
		}
		tierRes := EvaluateProductTierDiscount(p, unit, it.Quantity, time.Now().UTC())
		lineTotal := tierRes.EffectiveLineMinor
		effectiveUnit := unit
		if tierRes.DiscountMinor > 0 {
			effectiveUnit = tierRes.EffectiveUnitMinor
		}

		var selected []SelectedOption
		seen := map[uuid.UUID]bool{}
		for _, a := range it.Addons {
			if seen[a.AddonID] {
				return nil, 0, pricingErr("Duplicate add-on in item")
			}
			seen[a.AddonID] = true
			ap, ok := addons[a.AddonID]
			if !ok || ap.ProductID != p.ID {
				return nil, 0, pricingErr(fmt.Sprintf("Add-on is not valid for %s", p.Name))
			}
			if !ap.Available {
				return nil, 0, pricingErr(fmt.Sprintf("Add-on %s is currently unavailable", ap.Name))
			}
			lineTotal += ap.Price * int64(it.Quantity)
			selected = append(selected, SelectedOption{AddonID: ap.ID, AddonName: ap.Name, Price: ap.Price})
		}

		modTotal, modSelected, err := validateSelectedModifiers(it, p, modifierGroups[p.ID])
		if err != nil {
			return nil, 0, err
		}
		lineTotal += modTotal * int64(it.Quantity)
		selected = append(selected, modSelected...)

		if lineTotal < 0 {
			return nil, 0, pricingErr("Item price is invalid")
		}

		var optsJSON models.JSON
		if len(selected) > 0 {
			data, _ := json.Marshal(selected)
			optsJSON = models.JSON(data)
		}

		subtotal += lineTotal
		out = append(out, models.OrderItem{
			ProductID:           p.ID,
			VariantID:           chosenVariantID,
			VariantName:         chosenVariantName,
			ProductName:         p.Name,
			ShortName:           p.ShortName,
			Quantity:            it.Quantity,
			UnitPrice:           effectiveUnit,
			TotalPrice:          lineTotal,
			SpecialInstructions: StrPtr(it.Notes),
			SelectedAddons:      optsJSON,
		})
	}
	return out, subtotal, nil
}

// validateSelectedModifiers checks one cart item's chosen modifier groups
// against the product's active product_modifier_groups/options: every
// mandatory group must have enough selections, "single" groups allow at most
// one, "multiple" groups must stay within [MinSelect, MaxSelect], every
// option_id must genuinely belong to the group/product and be available, and
// duplicates within a group are rejected. Returns the total price delta (for
// one unit) and the SelectedOption rows to persist — client-sent prices are
// never trusted; everything comes from the DB rows in groups.
func validateSelectedModifiers(it OrderItemRequest, p models.Product, groups []models.ProductModifierGroup) (int64, []SelectedOption, error) {
	var total int64
	var out []SelectedOption

	chosenByGroup := make(map[uuid.UUID][]uuid.UUID, len(it.Modifiers))
	for _, m := range it.Modifiers {
		chosenByGroup[m.GroupID] = append(chosenByGroup[m.GroupID], m.OptionIDs...)
	}

	for _, g := range groups {
		if !g.IsActive {
			continue
		}
		chosen := chosenByGroup[g.ID]

		minRequired := g.MinSelect
		if g.IsMandatory && minRequired < 1 {
			minRequired = 1
		}
		if len(chosen) < minRequired {
			return 0, nil, pricingErr(fmt.Sprintf("%s: please choose %s", p.Name, g.Name))
		}

		switch g.SelectionType {
		case models.ModifierSelectionSingle:
			if len(chosen) > 1 {
				return 0, nil, pricingErr(fmt.Sprintf("%s: choose only one %s option", p.Name, g.Name))
			}
		case models.ModifierSelectionMultiple:
			max := g.MaxSelect
			if max < 1 {
				max = len(g.Options)
			}
			if len(chosen) > max {
				return 0, nil, pricingErr(fmt.Sprintf("%s: choose at most %d %s option(s)", p.Name, max, g.Name))
			}
		}

		seen := make(map[uuid.UUID]bool, len(chosen))
		byID := make(map[uuid.UUID]models.ProductModifierOption, len(g.Options))
		for _, o := range g.Options {
			byID[o.ID] = o
		}
		for _, optID := range chosen {
			if seen[optID] {
				return 0, nil, pricingErr(fmt.Sprintf("Duplicate option selected in %s", g.Name))
			}
			seen[optID] = true
			opt, ok := byID[optID]
			if !ok {
				return 0, nil, pricingErr(fmt.Sprintf("Option is not valid for %s", g.Name))
			}
			if !opt.IsAvailable {
				return 0, nil, pricingErr(fmt.Sprintf("%s is currently unavailable", opt.Name))
			}
			total += opt.PriceDelta
			out = append(out, SelectedOption{AddonID: opt.ID, AddonName: g.Name + ": " + opt.Name, Price: opt.PriceDelta})
		}
	}

	// Any group_id the client sent that doesn't correspond to a real active
	// group on this product is a client/catalog mismatch, not just a no-op.
	validGroupIDs := make(map[uuid.UUID]bool, len(groups))
	for _, g := range groups {
		if g.IsActive {
			validGroupIDs[g.ID] = true
		}
	}
	for _, m := range it.Modifiers {
		if !validGroupIDs[m.GroupID] {
			return 0, nil, pricingErr(fmt.Sprintf("%s: modifier group is not valid for this item", p.Name))
		}
	}

	return total, out, nil
}

// loadPricingCatalog fetches products, add-ons, variant options, and modifier
// groups/options for the cart in a small, fixed number of batched queries.
func loadPricingCatalog(ctx context.Context, db *gorm.DB, items []OrderItemRequest) (map[uuid.UUID]models.Product, map[uuid.UUID]addonPrice, map[uuid.UUID][]models.ProductModifierGroup, error) {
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
	if err := db.WithContext(ctx).Preload("SKUVariants").Where("id IN ? AND deleted_at IS NULL", productIDs).Find(&prods).Error; err != nil {
		return nil, nil, nil, fmt.Errorf("failed to load products: %w", err)
	}
	products := make(map[uuid.UUID]models.Product, len(prods))
	for _, p := range prods {
		products[p.ID] = p
	}

	addons := map[uuid.UUID]addonPrice{}
	if len(addonIDs) > 0 {
		var pa []models.ProductAddon
		if err := db.WithContext(ctx).Where("id IN ?", addonIDs).Find(&pa).Error; err != nil {
			return nil, nil, nil, fmt.Errorf("failed to load add-ons: %w", err)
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
			return nil, nil, nil, fmt.Errorf("failed to load variant options: %w", err)
		}
		for _, o := range opts {
			if _, exists := addons[o.ID]; !exists {
				addons[o.ID] = addonPrice{ID: o.ID, ProductID: o.ProductID, Name: o.Name, Price: o.PriceModifier, Available: o.IsAvailable}
			}
		}
	}

	modifierGroups := map[uuid.UUID][]models.ProductModifierGroup{}
	var groups []models.ProductModifierGroup
	if err := db.WithContext(ctx).
		Preload("Options").
		Where("product_id IN ? AND is_active = true", productIDs).
		Order("sort_order").
		Find(&groups).Error; err != nil {
		return nil, nil, nil, fmt.Errorf("failed to load modifier groups: %w", err)
	}
	for _, g := range groups {
		modifierGroups[g.ProductID] = append(modifierGroups[g.ProductID], g)
	}

	return products, addons, modifierGroups, nil
}

// priceOrderItems is the authoritative server-side pricing step used by CreateOrder.
func (s *orderService) priceOrderItems(ctx context.Context, req *CreateOrderRequest) ([]models.OrderItem, int64, error) {
	if s.db == nil {
		return nil, 0, fmt.Errorf("failed to price order: database unavailable")
	}
	products, addons, modifierGroups, err := loadPricingCatalog(ctx, s.db, req.Items)
	if err != nil {
		return nil, 0, err
	}
	return buildPricedItems(req.Items, req.MerchantID, products, addons, modifierGroups)
}

// validateTip rejects a negative tip or one over the market's configured cap
// (market.maxTipMinor, from countries.config.max_tip_minor — see market.go).
// tipAmount/orderAmount are in the market's major currency unit (e.g. 50.00),
// matching the existing ToPaisa conversion used by callers.
func validateTip(tipAmount float64, mkt market) error {
	capMinor := mkt.maxTipMinor()
	tipMinor := int64(tipAmount * 100)
	if tipMinor < 0 || tipMinor > capMinor {
		return pricingErr("Tip amount is invalid")
	}
	return nil
}
