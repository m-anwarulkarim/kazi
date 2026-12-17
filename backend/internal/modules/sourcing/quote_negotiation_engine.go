package sourcing

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const negotiationSelectCols = `
	SELECT id, COALESCE(order_code, '') AS order_code, COALESCE(order_kind, 'customer_concierge') AS order_kind,
	       status, customer_id, merchant_id, COALESCE(guest_token, '') AS guest_token,
	       COALESCE(source_url, '') AS source_url, COALESCE(source_domain, '') AS source_domain,
	       COALESCE(origin_country, '') AS origin_country, product_snapshot, COALESCE(quantity, 1) AS quantity,
	       COALESCE(source_cost_minor, 0) AS source_cost_minor, COALESCE(commission_minor, 0) AS commission_minor,
	       COALESCE(inbound_shipping_minor, 0) AS inbound_shipping_minor, COALESCE(last_mile_fee_minor, 0) AS last_mile_fee_minor,
	       COALESCE(delivery_charge_minor, 0) AS delivery_charge_minor, COALESCE(total_price_minor, 0) AS total_price_minor,
	       COALESCE(advance_required_minor, 0) AS advance_required_minor, COALESCE(advance_pct, 0) AS advance_pct,
	       COALESCE(target_unit_price_minor, 0) AS target_unit_price_minor, COALESCE(currency, 'BDT') AS currency,
	       COALESCE(eta_label, '') AS eta_label, COALESCE(notes, '') AS notes,
	       COALESCE(negotiation_round, 0) AS negotiation_round, COALESCE(last_offered_by, '') AS last_offered_by,
	       accepted_round_id, assigned_agent_id, COALESCE(assigned_agent_name, '') AS assigned_agent_name,
	       COALESCE(vendor_name, '') AS vendor_name, COALESCE(vendor_phone, '') AS vendor_phone,
	       COALESCE(raw_source_price_minor, 0) AS raw_source_price_minor, COALESCE(raw_source_currency, 'USD') AS raw_source_currency,
	       COALESCE(raw_shipping_minor, 0) AS raw_shipping_minor, COALESCE(fx_fee_pct, 2.5) AS fx_fee_pct,
	       COALESCE(delivery_price_unconfirmed, false) AS delivery_price_unconfirmed, created_at, updated_at
	FROM external_sourcing_orders
`

func (h *Handler) fetchOrderRow(ctx context.Context, orderID uuid.UUID) (*rawNegotiationRow, error) {
	var row rawNegotiationRow
	if err := h.engine.db.WithContext(ctx).Raw(negotiationSelectCols+` WHERE id = ? LIMIT 1`, orderID).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == uuid.Nil {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

func loadActorName(ctx context.Context, db *gorm.DB, userID uuid.UUID, fallback string) string {
	if db == nil || userID == uuid.Nil {
		return fallback
	}
	var name string
	_ = db.WithContext(ctx).Raw(
		`SELECT COALESCE(NULLIF(TRIM(full_name), ''), NULLIF(TRIM(email), ''), ?) FROM users WHERE id = ? LIMIT 1`,
		fallback, userID,
	).Scan(&name).Error
	if strings.TrimSpace(name) == "" {
		return fallback
	}
	return strings.TrimSpace(name)
}

func loadMerchantDisplayName(ctx context.Context, db *gorm.DB, merchantID uuid.UUID, fallback string) string {
	if db == nil || merchantID == uuid.Nil {
		return fallback
	}
	var name string
	_ = db.WithContext(ctx).Raw(
		`SELECT COALESCE(NULLIF(TRIM(name), ''), ?) FROM merchants WHERE id = ? LIMIT 1`,
		fallback, merchantID,
	).Scan(&name).Error
	if strings.TrimSpace(name) == "" {
		return fallback
	}
	return strings.TrimSpace(name)
}

func (h *Handler) executeCounterOffer(
	ctx context.Context,
	row *rawNegotiationRow,
	actorRole string,
	actorSide string,
	actorID *uuid.UUID,
	actorName string,
	in CounterOfferInput,
) (*NegotiationResponse, error) {
	if err := ValidateCounterOffer(row.Status); err != nil {
		return nil, err
	}
	qty := in.Quantity
	if qty < 1 {
		qty = row.Quantity
	}
	if qty < 1 {
		qty = 1
	}
	unit := in.UnitPriceMinor
	ship := in.ShippingMinor
	if ship < 0 {
		ship = 0
	}
	total := in.TotalPriceMinor
	if total <= 0 && unit > 0 {
		total = unit*int64(qty) + ship
	}
	if unit <= 0 && total > 0 {
		base := total - ship
		if base < 0 {
			base = total
		}
		unit = base / int64(qty)
	}
	if total <= 0 {
		return nil, fmt.Errorf("a positive unit or total price is required")
	}

	nextRound := row.NegotiationRound + 1
	newStatus := "counter_offered"
	actionType := "counter_offer"
	if nextRound == 1 && actorSide == "admin" && row.Status == "quote_requested" {
		newStatus = "quoted"
		actionType = "quote"
	}
	advPct := row.AdvancePct
	if advPct <= 0 {
		advPct = 25
	}
	advRequired := int64(math.Round(float64(total) * advPct / 100.0))
	eta := strings.TrimSpace(in.ETALabel)
	if eta == "" {
		eta = row.ETALabel
	}

	err := h.engine.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
			INSERT INTO quotation_negotiation_rounds (
				id, sourcing_order_id, round_number, actor_role, actor_id, actor_name,
				action_type, unit_price_minor, shipping_minor, total_price_minor, quantity,
				currency, eta_label, note, created_at
			) VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), NOW())
		`, row.ID, nextRound, actorRole, actorID, actorName, actionType, unit, ship, total, qty, row.Currency, eta, strings.TrimSpace(in.Note)).Error; err != nil {
			return err
		}
		clearUnconfirmed := actorSide == "admin" && in.ConfirmDeliveryCost
		return tx.Exec(`
			UPDATE external_sourcing_orders
			SET status = ?,
			    negotiation_round = ?,
			    last_offered_by = ?,
			    quantity = ?,
			    delivery_charge_minor = ?,
			    total_price_minor = ?,
			    advance_required_minor = ?,
			    eta_label = COALESCE(NULLIF(?, ''), eta_label),
			    delivery_price_unconfirmed = CASE WHEN ? THEN false ELSE delivery_price_unconfirmed END,
			    assigned_agent_id = CASE WHEN ? = 'admin' AND assigned_agent_id IS NULL THEN ? ELSE assigned_agent_id END,
			    assigned_agent_name = CASE WHEN ? = 'admin' AND COALESCE(assigned_agent_name, '') = '' THEN ? ELSE assigned_agent_name END,
			    updated_at = NOW()
			WHERE id = ?
		`, newStatus, nextRound, actorSide, qty, ship, total, advRequired, eta, clearUnconfirmed, actorSide, actorID, actorSide, actorName, row.ID).Error
	})
	if err != nil {
		return nil, err
	}

	if actorSide == "admin" {
		link := "/quotations"
		if row.MerchantID != nil && *row.MerchantID != uuid.Nil {
			link = "/merchant/quotations"
		}
		if row.CustomerID != nil && *row.CustomerID != uuid.Nil {
			h.notifyUserBell(ctx, *row.CustomerID,
				fmt.Sprintf("Quotation Round %d Received", nextRound),
				fmt.Sprintf("KAZI sent an updated offer for %s (%s). Review, counter, or approve.", row.OrderCode, formatMajorAmount(total, row.Currency)),
				link)
		}
	} else {
		h.notifyAdmins(ctx,
			fmt.Sprintf("Buyer Counter-Offer (Round %d)", nextRound),
			fmt.Sprintf("%s countered %s at %s.", actorName, row.OrderCode, formatMajorAmount(total, row.Currency)),
			"/admin/sourcing")
		if row.AssignedAgentID != nil && *row.AssignedAgentID != uuid.Nil {
			h.notifyUserBell(ctx, *row.AssignedAgentID,
				fmt.Sprintf("Counter-Offer on %s (Round %d)", row.OrderCode, nextRound),
				fmt.Sprintf("%s proposed %s.", actorName, formatMajorAmount(total, row.Currency)),
				"/admin/sourcing")
		}
	}

	updated, err := h.fetchOrderRow(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	return h.buildNegotiationResponse(ctx, updated, actorSide == "admin", actorSide)
}

func (h *Handler) executeDecision(
	ctx context.Context,
	row *rawNegotiationRow,
	actorRole string,
	actorSide string,
	actorID *uuid.UUID,
	actorName string,
	in DecisionInput,
) (*NegotiationResponse, error) {
	if err := ValidateDecision(row.Status, row.LastOfferedBy, actorSide, in.Action); err != nil {
		return nil, err
	}
	act := strings.ToLower(strings.TrimSpace(in.Action))
	newStatus := "approved"
	actionType := "approved"
	if act == "reject" {
		newStatus = "rejected"
		actionType = "rejected"
	}
	nextRound := row.NegotiationRound + 1
	roundID := uuid.New()
	qty := row.Quantity
	if qty < 1 {
		qty = 1
	}
	unit := row.TotalPriceMinor / int64(qty)

	err := h.engine.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
			INSERT INTO quotation_negotiation_rounds (
				id, sourcing_order_id, round_number, actor_role, actor_id, actor_name,
				action_type, unit_price_minor, shipping_minor, total_price_minor, quantity,
				currency, eta_label, note, created_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), NOW())
		`, roundID, row.ID, nextRound, actorRole, actorID, actorName, actionType, unit, row.DeliveryChargeMinor, row.TotalPriceMinor, qty, row.Currency, row.ETALabel, strings.TrimSpace(in.Note)).Error; err != nil {
			return err
		}
		var acceptedID *uuid.UUID
		if act == "approve" {
			acceptedID = &roundID
		}
		return tx.Exec(`
			UPDATE external_sourcing_orders
			SET status = ?,
			    negotiation_round = ?,
			    accepted_round_id = COALESCE(?, accepted_round_id),
			    updated_at = NOW()
			WHERE id = ?
		`, newStatus, nextRound, acceptedID, row.ID).Error
	})
	if err != nil {
		return nil, err
	}

	if actorSide == "admin" && row.CustomerID != nil && *row.CustomerID != uuid.Nil {
		link := "/quotations"
		if row.MerchantID != nil && *row.MerchantID != uuid.Nil {
			link = "/merchant/quotations"
		}
		h.notifyUserBell(ctx, *row.CustomerID,
			fmt.Sprintf("Quotation %s %s", row.OrderCode, strings.ToUpper(newStatus)),
			fmt.Sprintf("Your quotation %s was %s by KAZI.", row.OrderCode, newStatus),
			link)
	} else if actorSide == "buyer" {
		h.notifyAdmins(ctx,
			fmt.Sprintf("Quotation %s %s by Buyer", row.OrderCode, strings.ToUpper(newStatus)),
			fmt.Sprintf("%s %s quotation %s.", actorName, newStatus, row.OrderCode),
			"/admin/sourcing")
	}

	updated, err := h.fetchOrderRow(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	return h.buildNegotiationResponse(ctx, updated, actorSide == "admin", actorSide)
}
