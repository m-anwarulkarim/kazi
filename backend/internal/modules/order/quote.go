package order

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

const maxQuoteItems = 100

// priceInputs are the already-resolved money inputs (paisa) of an order.
type priceInputs struct {
	Subtotal     int64
	DeliveryFee  int64 // excludes the priority surcharge
	ServiceFee   int64
	PriorityFee  int64
	Tip          int64
	Discount     int64
	VATPercent   float64
	TaxInclusive bool

	// PrecomputedTax/PrecomputedTaxAdded, when set, override the VATPercent-derived tax with the sum
	// of each order line's own resolved VAT% (product > merchant > country precedence). Nil preserves
	// the original flat-rate behavior exactly.
	PrecomputedTax      *int64
	PrecomputedTaxAdded *int64
}

// priceBreakdown is the single arithmetic definition of an order total, shared by CreateOrder and the quote.
type priceBreakdown struct {
	Subtotal    int64
	DeliveryFee int64 // excludes priority
	ServiceFee  int64
	PriorityFee int64
	Tax         int64 // VAT shown on the receipt (included or added)
	TaxAdded    int64 // VAT charged on top of the subtotal (0 when prices are tax-inclusive)
	Discount    int64
	Tip         int64
	Total       int64
}

// StoredDeliveryFee is what the order row keeps: the priority surcharge is folded into the delivery fee.
func (b priceBreakdown) StoredDeliveryFee() int64 { return b.DeliveryFee + b.PriorityFee }

func assemblePrice(in priceInputs) priceBreakdown {
	var tax, taxAdded int64
	switch {
	case in.PrecomputedTax != nil:
		tax = *in.PrecomputedTax
		if in.PrecomputedTaxAdded != nil {
			taxAdded = *in.PrecomputedTaxAdded
		}
	case in.VATPercent > 0:
		if in.TaxInclusive {
			tax = int64(float64(in.Subtotal) * in.VATPercent / (100 + in.VATPercent))
		} else {
			tax = int64(float64(in.Subtotal) * in.VATPercent / 100)
			taxAdded = tax
		}
	}
	total := in.Subtotal + in.DeliveryFee + in.PriorityFee + in.ServiceFee + taxAdded + in.Tip - in.Discount
	if total < 0 {
		total = 0
	}
	return priceBreakdown{
		Subtotal: in.Subtotal, DeliveryFee: in.DeliveryFee, ServiceFee: in.ServiceFee, PriorityFee: in.PriorityFee,
		Tax: tax, TaxAdded: taxAdded, Discount: in.Discount, Tip: in.Tip, Total: total,
	}
}

// QuoteItemError describes one cart line that cannot be ordered.
type QuoteItemError struct {
	ProductID uuid.UUID `json:"product_id"`
	Message   string    `json:"message"`
}

// QuoteLine is one priced cart line (paisa).
type QuoteLine struct {
	ProductID uuid.UUID `json:"product_id"`
	Name      string    `json:"name"`
	UnitPrice int64     `json:"unit_price"`
	Quantity  int       `json:"quantity"`
	LineTotal int64     `json:"line_total"`
}

// QuoteResponse is the read-only price preview. All money fields are integer paisa.
type QuoteResponse struct {
	Subtotal    int64 `json:"subtotal"`
	DeliveryFee int64 `json:"delivery_fee"`
	ServiceFee  int64 `json:"service_fee"`
	PriorityFee int64 `json:"priority_fee"`
	Tax             int64 `json:"tax"`
	TaxAdded        int64 `json:"tax_added"`
	Discount        int64 `json:"discount"`
	ItemTierSavings int64 `json:"item_tier_savings"`
	Tip             int64 `json:"tip"`
	Total       int64 `json:"total"`

	CountryCode string `json:"country_code"`
	Currency    string `json:"currency"`

	DistanceKm            *float64 `json:"distance_km"`
	DeliveryRadiusKm      *float64 `json:"delivery_radius_km"`
	Deliverable           bool     `json:"deliverable"`
	Reason                string   `json:"reason,omitempty"`
	FreeDeliveryRemaining *int64   `json:"free_delivery_remaining"`

	Lines                 []QuoteLine      `json:"lines"`
	ItemErrors            []QuoteItemError `json:"item_errors,omitempty"`
	CouponError           string           `json:"coupon_error,omitempty"`
	PaymentError          string           `json:"payment_error,omitempty"`
	PaymentOptionsAllowed []string         `json:"payment_options_allowed"`

	MerchantBusy    bool `json:"merchant_busy"`
	EtaExtraMinutes int  `json:"eta_extra_minutes"`
}

// orderPricing is the full server-side pricing result used to build an order.
type orderPricing struct {
	Items           []models.OrderItem
	Breakdown       priceBreakdown
	ItemTierSavings int64
	CouponID    *uuid.UUID
	PayMethod   string
	Market      market
	MerchantCfg merchantPricingCfg
	DistanceKm  *float64
	RadiusKm    float64

	// Soft problems (only collected when soft=true; in hard mode the first one is returned as an error).
	ItemErrors   []QuoteItemError
	CouponError  string
	PaymentError string
	Reason       string // merchant / location / minimum-order problem

	MerchantBusy bool // rush mode: customer ETA is +orderFixBusyExtraMinutes

	// FreeDeliveryRemaining: when the drop-off is within the merchant's free-delivery radius but the
	// cart is still under its free-delivery minimum order, this is how much more (paisa) is needed.
	FreeDeliveryRemaining *int64
}

// merchantPricingCfg is the merchant row's delivery-pricing/VAT/prep-time configuration (Part 3 Task 1/2).
type merchantPricingCfg struct {
	FreeDeliveryRadius       float64
	FreeDeliveryMinOrder     int64
	ExtraPerMileCharge       int64
	MaxDeliveryRadius        *float64
	VATRateOverride          *float64
	AvgPrepTimeMins          *int
	CustomerDeliveryTimeMins *int
	CODEnabled               bool
	CODStatus                string
}

func (c merchantPricingCfg) codApproved() bool {
	return c.CODEnabled && c.CODStatus == "approved"
}

// loadMerchantPricingCfg reads the merchant's delivery-pricing and VAT override settings added in
// migration 000152. A lookup failure or missing merchant degrades to all-zero/nil (no free delivery,
// no per-mile surcharge, no VAT override, no custom prep/ETA) rather than failing the order.
func (s *orderService) loadMerchantPricingCfg(ctx context.Context, merchantID uuid.UUID) merchantPricingCfg {
	if s.db == nil || merchantID == uuid.Nil {
		return merchantPricingCfg{}
	}
	var row struct {
		FreeDeliveryRadius       float64  `gorm:"column:free_delivery_radius"`
		FreeDeliveryMinOrder     int64    `gorm:"column:free_delivery_min_order"`
		ExtraPerMileCharge       int64    `gorm:"column:extra_per_mile_charge"`
		MaxDeliveryRadius        *float64 `gorm:"column:max_delivery_radius"`
		VATRateOverride          *float64 `gorm:"column:vat_rate_override"`
		AvgPrepTimeMins          *int     `gorm:"column:avg_prep_time_mins"`
		CustomerDeliveryTimeMins *int     `gorm:"column:customer_delivery_time_mins"`
		CODEnabled               bool     `gorm:"column:cod_enabled"`
		CODStatus                string   `gorm:"column:cod_status"`
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT free_delivery_radius, free_delivery_min_order, extra_per_mile_charge,
		       max_delivery_radius, vat_rate_override, avg_prep_time_mins, customer_delivery_time_mins,
		       COALESCE(cod_enabled, false) AS cod_enabled,
		       COALESCE(cod_status, 'disabled') AS cod_status
		FROM merchants WHERE id = ?`, merchantID).Scan(&row).Error; err != nil {
		return merchantPricingCfg{}
	}
	return merchantPricingCfg{
		FreeDeliveryRadius: row.FreeDeliveryRadius, FreeDeliveryMinOrder: row.FreeDeliveryMinOrder,
		ExtraPerMileCharge: row.ExtraPerMileCharge, MaxDeliveryRadius: row.MaxDeliveryRadius,
		VATRateOverride: row.VATRateOverride, AvgPrepTimeMins: row.AvgPrepTimeMins,
		CustomerDeliveryTimeMins: row.CustomerDeliveryTimeMins,
		CODEnabled:               row.CODEnabled, CODStatus: row.CODStatus,
	}
}

func couponMessage(err error) string {
	switch {
	case errors.Is(err, ErrCouponNotFound):
		return "Coupon not found or inactive"
	case errors.Is(err, ErrCouponExpired):
		return "This coupon has expired"
	case errors.Is(err, ErrCouponLimit):
		return "This coupon's usage limit has been reached"
	case errors.Is(err, ErrCouponMinSpend):
		return "Order does not meet the minimum amount for this coupon"
	}
	return "This coupon cannot be applied"
}

var allPaymentMethods = []string{PaymentMethodCOD, PaymentMethodBKash, PaymentMethodNagad, PaymentMethodCard, PaymentMethodWallet, "stripe", "bnpl", "apple_pay", "google_pay", "paypal"}

func normalizePayMethod(m string) string {
	m = strings.ToLower(strings.TrimSpace(m))
	if m == "" || m == "cash_on_delivery" {
		return PaymentMethodCOD
	}
	return m
}

// checkPaymentMethod validates a method against the allow-list, the admin switches and the COD cap.
func (s *orderService) checkPaymentMethod(ctx context.Context, payMethod string, totalPaisa int64, mkt ...market) error {
	m := defaultMarket
	if len(mkt) > 0 && mkt[0].Code != "" {
		m = mkt[0]
	}
	known := false
	for _, x := range allPaymentMethods {
		if x == payMethod {
			known = true
		}
	}
	if !known {
		return fmt.Errorf("Invalid payment method %q", payMethod)
	}
	if flag := paymentMethodSettingKey(payMethod); flag != "" && !s.getSettingBool(ctx, "payment-methods", flag, true) {
		return fmt.Errorf("Payment method %q is currently unavailable, please choose another", payMethod)
	}
	if m.isPrimaryMarket(ctx, s.db) {
		if prefix := paymentMethodLimitPrefix(payMethod); prefix != "" {
			minAmt := s.getSettingInt64(ctx, "payment-methods", prefix+"_min_amount", 0)
			maxAmt := s.getSettingInt64(ctx, "payment-methods", prefix+"_max_amount", 0)
			if err := paymentLimitError(payMethod, totalPaisa, minAmt, maxAmt, m.Currency); err != nil {
				return err
			}
		}
		if payMethod == PaymentMethodCOD {
			if maxCodBdt := s.getSettingInt64(ctx, "order-settings", "max_cod_limit_bdt", 10000); maxCodBdt > 0 && totalPaisa > maxCodBdt*100 {
				return fmt.Errorf("Cash on delivery is limited to BDT %d per order, please choose another payment method", maxCodBdt)
			}
		}
	}
	return nil
}

func (s *orderService) allowedPaymentMethods(ctx context.Context, totalPaisa int64, mkt ...market) []string {
	out := make([]string, 0, len(allPaymentMethods))
	for _, pm := range allPaymentMethods {
		if s.checkPaymentMethod(ctx, pm, totalPaisa, mkt...) == nil {
			out = append(out, pm)
		}
	}
	return out
}

// checkMerchantOrderable makes sure the restaurant exists and is active. A busy (rush mode) restaurant
// stays orderable: busy only adds orderFixBusyExtraMinutes to the customer ETA; the flag is returned.
func (s *orderService) checkMerchantOrderable(ctx context.Context, merchantID uuid.UUID) (bool, error) {
	if s.db == nil {
		return false, nil
	}
	var m struct {
		Status      string `gorm:"column:status"`
		IsBusy      bool   `gorm:"column:is_busy"`
		PauseOrders bool   `gorm:"column:pause_orders"`
	}
	res := s.db.WithContext(ctx).Raw(
		`SELECT status, is_busy, COALESCE((config->>'pause_orders')::boolean, false) AS pause_orders
		 FROM merchants WHERE id = ? AND deleted_at IS NULL`, merchantID).Scan(&m)
	if res.Error != nil {
		return false, fmt.Errorf("failed to check restaurant: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return false, pricingErr("Restaurant not found")
	}
	if m.Status != "active" || m.PauseOrders {
		return false, pricingErr("This restaurant is not accepting orders right now")
	}
	return m.IsBusy, nil
}

func problemText(err error) string {
	if err == nil {
		return ""
	}
	_, msg := OrderErrorStatus(err)
	return msg
}

// priceOrder is the ONE pricing path for both CreateOrder (soft=false: first problem is returned as an
// error) and the read-only quote (soft=true: item/coupon/location/payment problems are collected and
// pricing continues with whatever is valid). Nothing here writes to the database.
func (s *orderService) priceOrder(ctx context.Context, customerID uuid.UUID, req *CreateOrderRequest, soft bool) (*orderPricing, error) {
	isPrescriptionOnly := len(req.Items) == 0 && strings.TrimSpace(req.PrescriptionURL) != ""
	if len(req.Items) == 0 && !isPrescriptionOnly {
		return nil, pricingErr("Cannot create an order with zero items")
	}
	out := &orderPricing{PayMethod: normalizePayMethod(req.PaymentMethod)}
	out.Market = s.merchantMarket(ctx, req.MerchantID)
	merchantCfg := s.loadMerchantPricingCfg(ctx, req.MerchantID)
	out.MerchantCfg = merchantCfg

	fail := func(err error, reason *string) error {
		if !soft {
			return err
		}
		if *reason == "" {
			*reason = problemText(err)
		}
		return nil
	}

	busy, err := s.checkMerchantOrderable(ctx, req.MerchantID)
	out.MerchantBusy = busy
	if err != nil {
		var prErr *PricingError
		if !errors.As(err, &prErr) {
			return nil, err
		}
		if e := fail(err, &out.Reason); e != nil {
			return nil, e
		}
	}

	if req.OrderType == "" || req.OrderType == OrderTypeDelivery || req.OrderType == OrderTypeScheduled {
		dist, radius, err := s.deliveryRangeInfo(ctx, req.MerchantID, req.DeliveryLat, req.DeliveryLng)
		out.DistanceKm = dist
		out.RadiusKm = radius
		if err != nil {
			if e := fail(err, &out.Reason); e != nil {
				return nil, e
			}
		}
	}

	if err := validateTip(req.Tip, out.Market); err != nil {
		return nil, err
	}

	if s.db == nil {
		return nil, fmt.Errorf("failed to price order: database unavailable")
	}
	taxInclusive := out.Market.taxInclusive(s.getSettingBool(ctx, "currency", "tax_inclusive_prices", true))
	globalVATPercent := vatPercentFor(out.Market, s.getSettingFloat64(ctx, "currency", "vat_percent", 5))

	var subtotal, totalTax, totalTaxAdded int64
	if len(req.Items) > 0 {
		products, addons, modifierGroups, err := loadPricingCatalog(ctx, s.db, req.Items)
		if err != nil {
			return nil, err
		}
		for _, it := range req.Items {
			lines, lineTotal, err := buildPricedItems([]OrderItemRequest{it}, req.MerchantID, products, addons, modifierGroups)
			if err != nil {
				if !soft {
					return nil, err
				}
				out.ItemErrors = append(out.ItemErrors, QuoteItemError{ProductID: it.ProductID, Message: problemText(err)})
				continue
			}
			out.Items = append(out.Items, lines...)
			subtotal += lineTotal
			if prod, ok := products[it.ProductID]; ok {
				baseUnit := prod.Price
				if it.VariantID != nil && *it.VariantID != uuid.Nil {
					for idx := range prod.SKUVariants {
						if prod.SKUVariants[idx].ID == *it.VariantID {
							baseUnit = prod.SKUVariants[idx].Price
							break
						}
					}
				}
				tierEval := EvaluateProductTierDiscount(prod, baseUnit, it.Quantity, time.Now().UTC())
				out.ItemTierSavings += tierEval.DiscountMinor
			}
		}

		// Per-line VAT snapshot (Part 3 Task 2): product.VATRateOverride > merchant.VATRateOverride >
		// the country/global VAT%. Every item gets its own immutable VATRate/TaxAmount, and the order
		// totals are the sum of those lines rather than one flat rate over the whole subtotal.
		for i := range out.Items {
			item := &out.Items[i]
			vat := globalVATPercent
			if merchantCfg.VATRateOverride != nil {
				vat = *merchantCfg.VATRateOverride
			}
			if p, ok := products[item.ProductID]; ok && p.VATRateOverride != nil {
				vat = *p.VATRateOverride
			}
			var lineTax int64
			if vat > 0 {
				if taxInclusive {
					lineTax = int64(float64(item.TotalPrice) * vat / (100 + vat))
				} else {
					lineTax = int64(float64(item.TotalPrice) * vat / 100)
					totalTaxAdded += lineTax
				}
			}
			item.VATRate = vat
			item.TaxAmount = lineTax
			totalTax += lineTax
		}
	}

	minOrderMinor := out.Market.defaultMinOrderMinor(ctx, s.db)
	if out.Market.isPrimaryMarket(ctx, s.db) {
		if minOrderBdt := s.getSettingInt64(ctx, "order-settings", "min_order_bdt", 100); minOrderBdt > 0 {
			minOrderMinor = minOrderBdt * 100
		} else {
			minOrderMinor = 0
		}
	}
	if minOrderMinor > 0 && subtotal < minOrderMinor && len(out.ItemErrors) == 0 && !isPrescriptionOnly {
		disp := out.Market.formatDisplayMinor(minOrderMinor)
		err := pricingErr(fmt.Sprintf("Minimum order amount is %s", disp))
		if e := fail(err, &out.Reason); e != nil {
			return nil, e
		}
	}

	deliveryFee, serviceFee := s.resolveDynamicFees(ctx, &req.MerchantID, out.Market)
	var priorityFee int64
	if !orderFixRequiresRider(req.OrderType) {
		// pickup / dine_in: no rider, so no delivery fee, rider surge or priority-delivery surcharge.
		deliveryFee = 0
	} else if out.DistanceKm != nil && merchantCfg.FreeDeliveryRadius > 0 {
		// Free-delivery radius & per-mile/km overage (Part 3 Task 1). The radius and overage charge
		// are stored in the merchant's own country distance unit, so convert the haversine km distance
		// to that unit before comparing.
		distUnit := *out.DistanceKm
		if out.Market.distanceUnitOrDefault() == "miles" {
			distUnit = *out.DistanceKm / 1.60934
		}
		if distUnit <= merchantCfg.FreeDeliveryRadius {
			if merchantCfg.FreeDeliveryMinOrder <= 0 || subtotal >= merchantCfg.FreeDeliveryMinOrder {
				deliveryFee = 0
			} else {
				remaining := merchantCfg.FreeDeliveryMinOrder - subtotal
				out.FreeDeliveryRemaining = &remaining
			}
		} else if merchantCfg.ExtraPerMileCharge > 0 {
			overage := distUnit - merchantCfg.FreeDeliveryRadius
			deliveryFee += int64(overage * float64(merchantCfg.ExtraPerMileCharge))
		}
	}
	if orderFixRequiresRider(req.OrderType) && req.IsPriority {
		if out.Market.isPrimaryMarket(ctx, s.db) {
			priorityFee = s.getSettingInt64(ctx, "delivery-charge", "priority_fee_bdt", 25) * 100
		} else {
			_, _, priorityFee = out.Market.defaultFeesMinor()
		}
	}

	var discount int64
	if req.CouponCode != "" {
		coupon, d, err := s.repo.ValidateCoupon(ctx, req.CouponCode, subtotal)
		switch {
		case err != nil:
			msg := couponMessage(err)
			if !soft {
				return nil, &PricingError{Msg: msg}
			}
			out.CouponError = msg
		default:
			limitHit := false
			if coupon.MaxUsesPerUser > 0 && customerID != uuid.Nil {
				if used, _ := s.repo.GetCouponUsageCount(ctx, coupon.ID, customerID); int(used) >= coupon.MaxUsesPerUser {
					limitHit = true
				}
			}
			if limitHit {
				msg := "You have already reached the maximum usage limit for this coupon"
				if !soft {
					return nil, &PricingError{Msg: msg}
				}
				out.CouponError = msg
			} else {
				if coupon.Type != nil && *coupon.Type == "free_delivery" {
					deliveryFee = 0
					discount = 0
				} else {
					discount = d
				}
				id := coupon.ID
				out.CouponID = &id
			}
		}
	}

	out.Breakdown = assemblePrice(priceInputs{
		Subtotal:            subtotal,
		DeliveryFee:         deliveryFee,
		ServiceFee:          serviceFee,
		PriorityFee:         priorityFee,
		Tip:                 ToPaisa(req.Tip),
		Discount:            discount,
		VATPercent:          globalVATPercent,
		TaxInclusive:        taxInclusive,
		PrecomputedTax:      &totalTax,
		PrecomputedTaxAdded: &totalTaxAdded,
	})

	payErr := s.checkPaymentMethod(ctx, out.PayMethod, out.Breakdown.Total, out.Market)
	if payErr == nil && !out.Market.methodAllowed(out.PayMethod) {
		payErr = out.Market.methodError(out.PayMethod)
	}
	if payErr == nil && (out.PayMethod == PaymentMethodCOD || strings.EqualFold(out.PayMethod, "CASH_ON_DELIVERY")) && !out.MerchantCfg.codApproved() {
		payErr = pricingErr("Cash on Delivery is not enabled for this store")
	}
	if err := payErr; err != nil {
		if !soft {
			return nil, err
		}
		out.PaymentError = err.Error()
	}
	return out, nil
}

// QuoteOrder previews the price of a cart without creating anything: no order, no stock change,
// no coupon usage. It goes through exactly the same priceOrder path as CreateOrder.
func (s *orderService) QuoteOrder(ctx context.Context, customerID uuid.UUID, req *CreateOrderRequest) (*QuoteResponse, error) {
	if len(req.Items) > maxQuoteItems {
		return nil, pricingErr("Too many items in the cart")
	}
	p, err := s.priceOrder(ctx, customerID, req, true)
	if err != nil {
		return nil, err
	}
	b := p.Breakdown
	paymentOpts := filterByMarket(s.allowedPaymentMethods(ctx, b.Total, p.Market), p.Market)
	if !p.MerchantCfg.codApproved() {
		filtered := make([]string, 0, len(paymentOpts))
		for _, pm := range paymentOpts {
			if strings.EqualFold(pm, PaymentMethodCOD) || strings.EqualFold(pm, "CASH_ON_DELIVERY") {
				continue
			}
			filtered = append(filtered, pm)
		}
		paymentOpts = filtered
	}
	resp := &QuoteResponse{
		Subtotal: b.Subtotal, DeliveryFee: b.DeliveryFee, ServiceFee: b.ServiceFee, PriorityFee: b.PriorityFee,
		Tax: b.Tax, TaxAdded: b.TaxAdded, Discount: b.Discount, ItemTierSavings: p.ItemTierSavings, Tip: b.Tip, Total: b.Total,
		CountryCode:           p.Market.Code,
		Currency:              p.Market.Currency,
		DistanceKm:            p.DistanceKm,
		Reason:                p.Reason,
		ItemErrors:            p.ItemErrors,
		CouponError:           p.CouponError,
		PaymentError:          p.PaymentError,
		PaymentOptionsAllowed: paymentOpts,
		Lines:                 make([]QuoteLine, 0, len(p.Items)),
	}
	if p.RadiusKm > 0 {
		r := p.RadiusKm
		resp.DeliveryRadiusKm = &r
	}
	resp.MerchantBusy = p.MerchantBusy
	if p.MerchantBusy {
		resp.EtaExtraMinutes = orderFixBusyExtraMinutes
	}
	resp.FreeDeliveryRemaining = p.FreeDeliveryRemaining
	resp.Deliverable = p.Reason == "" && len(p.ItemErrors) == 0
	if !resp.Deliverable && resp.Reason == "" && len(p.ItemErrors) > 0 {
		resp.Reason = p.ItemErrors[0].Message
	}
	for _, it := range p.Items {
		resp.Lines = append(resp.Lines, QuoteLine{ProductID: it.ProductID, Name: it.ProductName, UnitPrice: it.UnitPrice, Quantity: it.Quantity, LineTotal: it.TotalPrice})
	}
	return resp, nil
}

// vatPercentFor prefers the country's own VAT/tax rate; BD keeps using the admin setting.
func vatPercentFor(m market, global float64) float64 {
	return m.vatPercent(global)
}

// filterByMarket drops payment methods the order's country does not offer (no bKash in the UK, no Apple Pay in BD).
func filterByMarket(methods []string, m market) []string {
	out := make([]string, 0, len(methods))
	for _, x := range methods {
		if m.methodAllowed(x) {
			out = append(out, x)
		}
	}
	return out
}
