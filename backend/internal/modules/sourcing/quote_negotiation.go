package sourcing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// QuotationRound represents a single offer, counter-offer, approval, or rejection in a quotation thread.
type QuotationRound struct {
	ID              uuid.UUID  `json:"id" gorm:"column:id"`
	SourcingOrderID uuid.UUID  `json:"sourcing_order_id" gorm:"column:sourcing_order_id"`
	RoundNumber     int        `json:"round_number" gorm:"column:round_number"`
	ActorRole       string     `json:"actor_role" gorm:"column:actor_role"` // admin | customer | merchant
	ActorID         *uuid.UUID `json:"actor_id,omitempty" gorm:"column:actor_id"`
	ActorName       string     `json:"actor_name" gorm:"column:actor_name"`
	ActionType      string     `json:"action_type" gorm:"column:action_type"` // initial_request | quote | counter_offer | approved | rejected
	UnitPriceMinor  int64      `json:"unit_price_minor" gorm:"column:unit_price_minor"`
	ShippingMinor   int64      `json:"shipping_minor" gorm:"column:shipping_minor"`
	TotalPriceMinor int64      `json:"total_price_minor" gorm:"column:total_price_minor"`
	Quantity        int        `json:"quantity" gorm:"column:quantity"`
	Currency        string     `json:"currency" gorm:"column:currency"`
	ETALabel        string     `json:"eta_label,omitempty" gorm:"column:eta_label"`
	Note            string     `json:"note,omitempty" gorm:"column:note"`
	CreatedAt       time.Time  `json:"created_at" gorm:"column:created_at"`
}

// AdminSupplierXRay contains strictly confidential supplier and 2-hop FX margin data (Admin-only).
type AdminSupplierXRay struct {
	SourceURL                string         `json:"source_url"`
	SourceDomain             string         `json:"source_domain"`
	OriginCountry            string         `json:"origin_country"`
	DeliveryPriceUnconfirmed bool           `json:"delivery_price_unconfirmed"`
	SourceCostMinor          int64          `json:"source_cost_minor"`
	CommissionMinor          int64          `json:"commission_minor"`
	InboundShippingMinor     int64          `json:"inbound_shipping_minor"`
	LastMileFeeMinor         int64          `json:"last_mile_fee_minor"`
	VendorName               string         `json:"vendor_name,omitempty"`
	VendorPhone              string         `json:"vendor_phone,omitempty"`
	AssignedAgentID          *uuid.UUID     `json:"assigned_agent_id,omitempty"`
	AssignedAgentName        string         `json:"assigned_agent_name,omitempty"`
	FXChain                  SupplierFxXRay `json:"fx_chain"`
}

// QuotationOrderSummary is the safe quotation view returned to Admin, Customer, or Merchant.
// SupplierXRay is ALWAYS nil for non-admin callers.
type QuotationOrderSummary struct {
	ID                       uuid.UUID          `json:"id"`
	OrderCode                string             `json:"order_code"`
	OrderKind                string             `json:"order_kind"`
	Status                   string             `json:"status"`
	Title                    string             `json:"title"`
	ImageURL                 string             `json:"image_url,omitempty"`
	Quantity                 int                `json:"quantity"`
	UnitPriceMinor           int64              `json:"unit_price_minor"`
	DeliveryChargeMinor      int64              `json:"delivery_charge_minor"`
	TotalPriceMinor          int64              `json:"total_price_minor"`
	AdvanceRequiredMinor     int64              `json:"advance_required_minor"`
	TargetUnitPriceMinor     int64              `json:"target_unit_price_minor,omitempty"`
	Currency                 string             `json:"currency"`
	ETALabel                 string             `json:"eta_label,omitempty"`
	Notes                    string             `json:"notes,omitempty"`
	NegotiationRound         int                `json:"negotiation_round"`
	LastOfferedBy            string             `json:"last_offered_by,omitempty"`
	AcceptedRoundID          *uuid.UUID         `json:"accepted_round_id,omitempty"`
	MerchantID               *uuid.UUID         `json:"merchant_id,omitempty"`
	CustomerID               *uuid.UUID         `json:"customer_id,omitempty"`
	AssignedAgentID          *uuid.UUID         `json:"assigned_agent_id,omitempty"`
	AssignedAgentName        string             `json:"assigned_agent_name,omitempty"`
	VendorName               string             `json:"vendor_name,omitempty"`
	VendorPhone              string             `json:"vendor_phone,omitempty"`
	DeliveryPriceUnconfirmed bool               `json:"delivery_price_unconfirmed"`
	CreatedAt                time.Time          `json:"created_at"`
	UpdatedAt                time.Time          `json:"updated_at"`
	SupplierXRay             *AdminSupplierXRay `json:"supplier_xray,omitempty"`
}

// NegotiationResponse wraps the order summary and its full ordered round history.
type NegotiationResponse struct {
	Order        QuotationOrderSummary `json:"order"`
	Rounds       []QuotationRound      `json:"rounds"`
	CanCounter   bool                  `json:"can_counter"`
	CanApprove   bool                  `json:"can_approve"`
	CanReject    bool                  `json:"can_reject"`
	WaitingOn    string                `json:"waiting_on"` // admin | buyer | closed
}

// CounterOfferInput is the payload for sending an Admin or Buyer counter-offer.
type CounterOfferInput struct {
	UnitPriceMinor      int64  `json:"unit_price_minor"`
	ShippingMinor       int64  `json:"shipping_minor"`
	TotalPriceMinor     int64  `json:"total_price_minor"`
	Quantity            int    `json:"quantity"`
	ETALabel            string `json:"eta_label"`
	Note                string `json:"note"`
	ConfirmDeliveryCost bool   `json:"confirm_delivery_cost"`
}

// DecisionInput is the payload for approving or rejecting an active quotation.
type DecisionInput struct {
	Action string `json:"action"` // approve | reject
	Note   string `json:"note"`
}

// rawNegotiationRow maps all columns needed from external_sourcing_orders.
type rawNegotiationRow struct {
	ID                       uuid.UUID  `gorm:"column:id"`
	OrderCode                string     `gorm:"column:order_code"`
	OrderKind                string     `gorm:"column:order_kind"`
	Status                   string     `gorm:"column:status"`
	CustomerID               *uuid.UUID `gorm:"column:customer_id"`
	MerchantID               *uuid.UUID `gorm:"column:merchant_id"`
	GuestToken               string     `gorm:"column:guest_token"`
	SourceURL                string     `gorm:"column:source_url"`
	SourceDomain             string     `gorm:"column:source_domain"`
	OriginCountry            string     `gorm:"column:origin_country"`
	ProductSnapshot          []byte     `gorm:"column:product_snapshot"`
	Quantity                 int        `gorm:"column:quantity"`
	SourceCostMinor          int64      `gorm:"column:source_cost_minor"`
	CommissionMinor          int64      `gorm:"column:commission_minor"`
	InboundShippingMinor     int64      `gorm:"column:inbound_shipping_minor"`
	LastMileFeeMinor         int64      `gorm:"column:last_mile_fee_minor"`
	DeliveryChargeMinor      int64      `gorm:"column:delivery_charge_minor"`
	TotalPriceMinor          int64      `gorm:"column:total_price_minor"`
	AdvanceRequiredMinor     int64      `gorm:"column:advance_required_minor"`
	AdvancePct               float64    `gorm:"column:advance_pct"`
	TargetUnitPriceMinor     int64      `gorm:"column:target_unit_price_minor"`
	Currency                 string     `gorm:"column:currency"`
	ETALabel                 string     `gorm:"column:eta_label"`
	Notes                    string     `gorm:"column:notes"`
	NegotiationRound         int        `gorm:"column:negotiation_round"`
	LastOfferedBy            string     `gorm:"column:last_offered_by"`
	AcceptedRoundID          *uuid.UUID `gorm:"column:accepted_round_id"`
	AssignedAgentID          *uuid.UUID `gorm:"column:assigned_agent_id"`
	AssignedAgentName        string     `gorm:"column:assigned_agent_name"`
	VendorName               string     `gorm:"column:vendor_name"`
	VendorPhone              string     `gorm:"column:vendor_phone"`
	RawSourcePriceMinor      int64      `gorm:"column:raw_source_price_minor"`
	RawSourceCurrency        string     `gorm:"column:raw_source_currency"`
	RawShippingMinor         int64      `gorm:"column:raw_shipping_minor"`
	FXFeePct                 float64    `gorm:"column:fx_fee_pct"`
	DeliveryPriceUnconfirmed bool       `gorm:"column:delivery_price_unconfirmed"`
	CreatedAt                time.Time  `gorm:"column:created_at"`
	UpdatedAt                time.Time  `gorm:"column:updated_at"`
}

// ValidateCounterOffer enforces that unlimited counter-offers are allowed while negotiation is open.
func ValidateCounterOffer(status string) error {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "quote_requested", "quoted", "counter_offered":
		return nil
	case "approved", "advance_paid", "purchasing", "inbound_transit", "arrived_hub", "out_for_delivery", "delivered":
		return errors.New("quotation is already approved or in fulfillment")
	case "rejected", "cancelled", "refunded":
		return errors.New("quotation is already closed")
	default:
		return fmt.Errorf("quotation status %q cannot be counter-offered", status)
	}
}

// ValidateDecision enforces strict no-self-approval:
// Only the receiving party may approve an active offer. Either party may reject while open.
func ValidateDecision(status, lastOfferedBy, actorSide, action string) error {
	act := strings.ToLower(strings.TrimSpace(action))
	if act != "approve" && act != "reject" {
		return errors.New("action must be 'approve' or 'reject'")
	}
	if err := ValidateCounterOffer(status); err != nil {
		return err
	}
	if act == "reject" {
		return nil
	}
	side := strings.ToLower(strings.TrimSpace(actorSide))
	last := strings.ToLower(strings.TrimSpace(lastOfferedBy))
	if last == "" {
		if side == "buyer" && strings.EqualFold(status, "quoted") {
			return nil
		}
		return errors.New("no active offer to approve yet")
	}
	if last == side {
		return errors.New("cannot approve your own offer; wait for the other party to respond or send a counter-offer")
	}
	return nil
}

// ComputeNegotiationPermissions determines available actions for a viewerSide ("admin" | "buyer").
func ComputeNegotiationPermissions(status, lastOfferedBy, viewerSide string) (canCounter, canApprove, canReject bool, waitingOn string) {
	if ValidateCounterOffer(status) != nil {
		return false, false, false, "closed"
	}
	canCounter = true
	canReject = true
	canApprove = ValidateDecision(status, lastOfferedBy, viewerSide, "approve") == nil
	switch strings.ToLower(strings.TrimSpace(lastOfferedBy)) {
	case "admin":
		waitingOn = "buyer"
	case "buyer":
		waitingOn = "admin"
	default:
		if strings.EqualFold(status, "quoted") {
			waitingOn = "buyer"
		} else {
			waitingOn = "admin"
		}
	}
	return canCounter, canApprove, canReject, waitingOn
}

// StripXRayForNonAdmin guarantees zero raw supplier URLs, domains, FX margins, or vendor phone leaks to non-admins.
func StripXRayForNonAdmin(resp *NegotiationResponse) {
	if resp == nil {
		return
	}
	resp.Order.SupplierXRay = nil
	resp.Order.VendorPhone = ""
}

func extractSnapshotMeta(raw []byte) (title, imgURL string, rawPrice int64, rawCur string) {
	if len(raw) == 0 {
		return "Sourcing Quotation", "", 0, ""
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return "Sourcing Quotation", "", 0, ""
	}
	if t, ok := m["title"].(string); ok && strings.TrimSpace(t) != "" {
		title = strings.TrimSpace(t)
	} else {
		title = "Sourcing Quotation"
	}
	if img, ok := m["image_url"].(string); ok {
		imgURL = strings.TrimSpace(img)
	}
	if c, ok := m["currency"].(string); ok {
		rawCur = strings.ToUpper(strings.TrimSpace(c))
	}
	if v, ok := m["raw_price_minor"].(float64); ok && v > 0 {
		rawPrice = int64(v)
	}
	return title, imgURL, rawPrice, rawCur
}

func (h *Handler) buildNegotiationResponse(ctx context.Context, row *rawNegotiationRow, includeXRay bool, viewerSide string) (*NegotiationResponse, error) {
	title, imgURL, snapRawPrice, snapRawCur := extractSnapshotMeta(row.ProductSnapshot)
	qty := row.Quantity
	if qty < 1 {
		qty = 1
	}
	unitMinor := row.TotalPriceMinor / int64(qty)
	summary := QuotationOrderSummary{
		ID:                       row.ID,
		OrderCode:                row.OrderCode,
		OrderKind:                row.OrderKind,
		Status:                   row.Status,
		Title:                    title,
		ImageURL:                 imgURL,
		Quantity:                 qty,
		UnitPriceMinor:           unitMinor,
		DeliveryChargeMinor:      row.DeliveryChargeMinor,
		TotalPriceMinor:          row.TotalPriceMinor,
		AdvanceRequiredMinor:     row.AdvanceRequiredMinor,
		TargetUnitPriceMinor:     row.TargetUnitPriceMinor,
		Currency:                 row.Currency,
		ETALabel:                 row.ETALabel,
		Notes:                    row.Notes,
		NegotiationRound:         row.NegotiationRound,
		LastOfferedBy:            row.LastOfferedBy,
		AcceptedRoundID:          row.AcceptedRoundID,
		MerchantID:               row.MerchantID,
		CustomerID:               row.CustomerID,
		AssignedAgentID:          row.AssignedAgentID,
		AssignedAgentName:        row.AssignedAgentName,
		VendorName:               row.VendorName,
		VendorPhone:              row.VendorPhone,
		DeliveryPriceUnconfirmed: row.DeliveryPriceUnconfirmed,
		CreatedAt:                row.CreatedAt,
		UpdatedAt:                row.UpdatedAt,
	}

	if includeXRay {
		fxCfg := LoadFXConfig(ctx, h.engine.db)
		rawPrice := row.RawSourcePriceMinor
		if rawPrice <= 0 {
			rawPrice = snapRawPrice
		}
		if rawPrice <= 0 {
			rawPrice = row.SourceCostMinor
		}
		rawCur := row.RawSourceCurrency
		if rawCur == "" {
			rawCur = snapRawCur
		}
		if rawCur == "" {
			rawCur = row.Currency
		}
		fxFee := row.FXFeePct
		if fxFee <= 0 {
			fxFee = LoadDefaultFXConversionFeePct(ctx, h.engine.db)
		}
		fxChain := BuildSupplierFxXRay(fxCfg, rawPrice, row.RawShippingMinor, rawCur, row.Currency, fxFee)
		summary.SupplierXRay = &AdminSupplierXRay{
			SourceURL:                row.SourceURL,
			SourceDomain:             row.SourceDomain,
			OriginCountry:            row.OriginCountry,
			DeliveryPriceUnconfirmed: row.DeliveryPriceUnconfirmed,
			SourceCostMinor:          row.SourceCostMinor,
			CommissionMinor:          row.CommissionMinor,
			InboundShippingMinor:     row.InboundShippingMinor,
			LastMileFeeMinor:         row.LastMileFeeMinor,
			VendorName:               row.VendorName,
			VendorPhone:              row.VendorPhone,
			AssignedAgentID:          row.AssignedAgentID,
			AssignedAgentName:        row.AssignedAgentName,
			FXChain:                  fxChain,
		}
	}

	var rounds []QuotationRound
	_ = h.engine.db.WithContext(ctx).Raw(`
		SELECT id, sourcing_order_id, round_number, actor_role, actor_id,
		       COALESCE(actor_name, '') AS actor_name, action_type,
		       unit_price_minor, shipping_minor, total_price_minor, quantity,
		       currency, COALESCE(eta_label, '') AS eta_label, COALESCE(note, '') AS note, created_at
		FROM quotation_negotiation_rounds
		WHERE sourcing_order_id = ?
		ORDER BY round_number ASC, created_at ASC
	`, row.ID).Scan(&rounds).Error
	if rounds == nil {
		rounds = []QuotationRound{}
	}

	canCounter, canApprove, canReject, waitingOn := ComputeNegotiationPermissions(row.Status, row.LastOfferedBy, viewerSide)
	resp := &NegotiationResponse{
		Order:      summary,
		Rounds:     rounds,
		CanCounter: canCounter,
		CanApprove: canApprove,
		CanReject:  canReject,
		WaitingOn:  waitingOn,
	}
	if !includeXRay {
		StripXRayForNonAdmin(resp)
	}
	return resp, nil
}
