package finance

import "github.com/google/uuid"

// OrderInput is the money-relevant snapshot of a delivered order (paisa).
type OrderInput struct {
	Subtotal, DeliveryFee, ServiceFee, Tax, Discount, Tip, Total int64
	HasDriver                                                    bool
}

// OrderSplit is how one order's customer payment is divided. Every paisa is assigned.
type OrderSplit struct {
	PaymentTotal     int64 // what the customer paid
	TaxInclusive     bool  // tax was inside the subtotal (carved out) vs added on top
	CommissionBP     int64
	Base             int64 // commission base: food subtotal net of tax and merchant-funded discounts
	Commission       int64
	MerchantNet      int64
	TaxPayable       int64
	RiderDeliveryPay int64
	RiderTip         int64 // 100% of the tip when a rider delivered
	TipHeld          int64 // tip with no rider (3PL courier) parked in tip_payable
	ServiceFee       int64
	DeliveryMargin   int64 // platform's share of the delivery fee
	Subsidy          int64 // guaranteed-minimum shortfall paid by the platform
	PromoExpense     int64 // platform-funded coupon discount
	Residual         int64 // balancing remainder (normally 0); positive = fee revenue, negative = debit
}

// computeOrderSplit applies the settlement rules:
//   - commission only on the food subtotal (never delivery fee, tax, tip or service fee)
//   - tax is a separate liability (carved from the subtotal when inclusive)
//   - service fee and the platform's delivery-fee share are platform revenue
//   - rider gets max(share of delivery fee, guaranteed minimum) + 100% tip; shortfall = platform subsidy
func computeOrderSplit(in OrderInput, cfg Config, commissionBP int64) OrderSplit {
	sp := computeOrderSplitBase(in, cfg)
	sp.CommissionBP = commissionBP
	sp.Commission = mulBP(sp.Base, commissionBP)
	if sp.Commission > sp.Base {
		sp.Commission = sp.Base
	}
	return finalizeOrderSplit(sp, in, cfg)
}

// computeOrderSplitWithAmount computes the exact balanced OrderSplit using an explicit commission
// amount (e.g. from the 3-Level Hybrid Commission Engine) while preserving all double-entry invariants.
func computeOrderSplitWithAmount(in OrderInput, cfg Config, commissionAmt, effectiveBP int64) OrderSplit {
	sp := computeOrderSplitBase(in, cfg)
	sp.CommissionBP = effectiveBP
	if commissionAmt < 0 {
		commissionAmt = 0
	}
	if commissionAmt > sp.Base {
		commissionAmt = sp.Base
	}
	sp.Commission = commissionAmt
	return finalizeOrderSplit(sp, in, cfg)
}

func computeOrderSplitBase(in OrderInput, cfg Config) OrderSplit {
	sp := OrderSplit{PaymentTotal: in.Total}

	discount := in.Discount
	if discount < 0 {
		discount = 0
	}

	expectedNoTax := in.Subtotal + in.DeliveryFee + in.ServiceFee + in.Tip - discount
	diff := in.Total - expectedNoTax
	taxExclusive := in.Tax > 0 && diff >= in.Tax

	baseGross := in.Subtotal
	if in.Tax > 0 {
		sp.TaxPayable = in.Tax
		if !taxExclusive {
			sp.TaxInclusive = true
			baseGross -= in.Tax
			if baseGross < 0 {
				baseGross = 0
			}
		}
	}

	merchantFunded := int64(0)
	if cfg.DiscountFundedBy == "merchant" {
		merchantFunded = discount
	}
	sp.PromoExpense = discount - merchantFunded

	sp.Base = baseGross - merchantFunded
	if sp.Base < 0 {
		sp.Base = 0
	}
	return sp
}

func finalizeOrderSplit(sp OrderSplit, in OrderInput, cfg Config) OrderSplit {
	sp.MerchantNet = sp.Base - sp.Commission

	sp.ServiceFee = in.ServiceFee

	if in.HasDriver {
		riderBase := int64(float64(in.DeliveryFee) * cfg.RiderDeliverySharePct / 100.0)
		if riderBase > in.DeliveryFee {
			riderBase = in.DeliveryFee
		}
		if riderBase < 0 {
			riderBase = 0
		}
		sp.RiderDeliveryPay = riderBase
		if cfg.RiderMinDeliveryPay > riderBase {
			sp.Subsidy = cfg.RiderMinDeliveryPay - riderBase
			sp.RiderDeliveryPay = cfg.RiderMinDeliveryPay
		}
		sp.DeliveryMargin = in.DeliveryFee - riderBase
		sp.RiderTip = in.Tip
	} else {
		sp.DeliveryMargin = in.DeliveryFee
		sp.TipHeld = in.Tip
	}

	credits := sp.MerchantNet + sp.Commission + sp.TaxPayable + sp.RiderDeliveryPay +
		sp.RiderTip + sp.TipHeld + sp.ServiceFee + sp.DeliveryMargin
	debits := sp.PaymentTotal + sp.PromoExpense + sp.Subsidy
	sp.Residual = debits - credits
	return sp
}

// orderLines turns a split into balanced journal lines.
func orderLines(sp OrderSplit, orderID, merchantID uuid.UUID, driverID *uuid.UUID, cod bool) []Line {
	var lines []Line
	switch {
	case cod && driverID != nil:
		lines = append(lines, Dr(AccRiderCashLiab, driverID, sp.PaymentTotal, "payment_cod_cash"))
	case cod:
		lines = append(lines, Dr(AccCODReceivable, nil, sp.PaymentTotal, "payment_cod_no_rider"))
	default:
		lines = append(lines, Dr(AccCustomerClearing, nil, sp.PaymentTotal, "payment"))
	}
	lines = append(lines,
		Dr(AccPromoExpense, nil, sp.PromoExpense, "promo"),
		Dr(AccSubsidy, nil, sp.Subsidy, "subsidy"),
		Cr(AccMerchantPayable, &merchantID, sp.MerchantNet, "merchant_net"),
		Cr(AccRevenueCommission, nil, sp.Commission, "commission"),
		Cr(AccTaxPayable, nil, sp.TaxPayable, "tax"),
		Cr(AccRiderPayable, driverID, sp.RiderDeliveryPay, "rider_delivery"),
		Cr(AccRiderPayable, driverID, sp.RiderTip, "tip"),
		Cr(AccTipPayable, nil, sp.TipHeld, "tip_unassigned"),
		Cr(AccRevenueFees, nil, sp.ServiceFee, "service_fee"),
		Cr(AccRevenueFees, nil, sp.DeliveryMargin, "delivery_margin"),
	)
	if sp.Residual > 0 {
		lines = append(lines, Cr(AccRevenueFees, nil, sp.Residual, "adjustment"))
	} else if sp.Residual < 0 {
		lines = append(lines, Dr(AccRevenueFees, nil, -sp.Residual, "adjustment"))
	}
	return lines
}

// RideSplit divides one ride fare.
type RideSplit struct {
	Fare         int64
	CommissionBP int64
	Commission   int64
	RiderPay     int64
}

func computeRideSplit(fare int64, cfg Config) RideSplit {
	bp := bpFromPct(cfg.RideCommissionPct)
	c := mulBP(fare, bp)
	if c > fare {
		c = fare
	}
	return RideSplit{Fare: fare, CommissionBP: bp, Commission: c, RiderPay: fare - c}
}

func rideLines(sp RideSplit, driverID uuid.UUID, cash bool) []Line {
	payment := Dr(AccCustomerClearing, nil, sp.Fare, "payment")
	if cash {
		payment = Dr(AccRiderCashLiab, &driverID, sp.Fare, "payment_cash")
	}
	return []Line{
		payment,
		Cr(AccRiderPayable, &driverID, sp.RiderPay, "rider_fare"),
		Cr(AccRevenueCommission, nil, sp.Commission, "ride_commission"),
	}
}
