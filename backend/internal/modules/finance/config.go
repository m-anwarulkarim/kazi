package finance

import (
	"context"
	"math"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

// Config holds the admin-tunable finance rates (system_settings keys "finance.*").
type Config struct {
	DefaultCommissionPct        float64 // finance.default_commission_pct
	RideCommissionPct           float64 // finance.ride_commission_pct
	ParcelCommissionPct         float64 // finance.parcel_commission_pct
	RiderMinDeliveryPay         int64   // finance.rider_min_delivery_pay (paisa)
	RiderDeliverySharePct       float64 // finance.rider_delivery_share_pct
	DiscountFundedBy            string  // finance.discount_funded_by: platform | merchant
	PayoutDualApprovalThreshold int64   // finance.payout_dual_approval_threshold (paisa): above this two admins must approve
	PayoutAccountHoldHours      int     // finance.payout_account_hold_hours: wait before a new payout account may be paid
	MerchantReservePct          float64 // finance.merchant_reserve_pct: share of the last 14 days' net held back for refunds
	SettlementCycle             string  // finance.settlement_cycle: daily | weekly (non-wallet merchant payouts only)
	RiderPayoutFeePct           float64 // finance.rider_payout_fee_pct: fee on bKash/Nagad/Rocket cashouts
}

func DefaultConfig() Config {
	return Config{
		DefaultCommissionPct:  15,
		RideCommissionPct:     15,
		ParcelCommissionPct:   15,
		RiderMinDeliveryPay:   8000,
		RiderDeliverySharePct: 100,
		DiscountFundedBy:      "platform",

		PayoutDualApprovalThreshold: 2000000,
		PayoutAccountHoldHours:      24,
		SettlementCycle:             "weekly",
	}
}

// LoadConfig never fails: any missing or malformed setting keeps its default.
func LoadConfig(ctx context.Context, db *gorm.DB) Config {
	cfg := DefaultConfig()
	if db == nil {
		return cfg
	}
	var rows []struct {
		Key   string `gorm:"column:key"`
		Value string `gorm:"column:value"`
	}
	if err := db.WithContext(ctx).Raw(`SELECT key, value FROM system_settings WHERE key LIKE 'finance.%'`).Scan(&rows).Error; err != nil {
		return cfg
	}
	for _, r := range rows {
		v := strings.Trim(strings.TrimSpace(r.Value), `"`)
		switch r.Key {
		case "finance.default_commission_pct":
			if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 && f <= 100 {
				cfg.DefaultCommissionPct = f
			}
		case "finance.ride_commission_pct":
			if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 && f <= 100 {
				cfg.RideCommissionPct = f
			}
		case "finance.parcel_commission_pct":
			if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 && f <= 100 {
				cfg.ParcelCommissionPct = f
			}
		case "finance.rider_min_delivery_pay":
			if n, err := strconv.ParseInt(v, 10, 64); err == nil && n >= 0 {
				cfg.RiderMinDeliveryPay = n
			}
		case "finance.rider_delivery_share_pct":
			if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 && f <= 100 {
				cfg.RiderDeliverySharePct = f
			}
		case "finance.discount_funded_by":
			if v == "platform" || v == "merchant" {
				cfg.DiscountFundedBy = v
			}
		case "finance.payout_dual_approval_threshold":
			if n, err := strconv.ParseInt(v, 10, 64); err == nil && n >= 0 {
				cfg.PayoutDualApprovalThreshold = n
			}
		case "finance.payout_account_hold_hours":
			if n, err := strconv.Atoi(v); err == nil && n >= 0 && n <= 24*30 {
				cfg.PayoutAccountHoldHours = n
			}
		case "finance.merchant_reserve_pct":
			if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 && f <= 50 {
				cfg.MerchantReservePct = f
			}
		case "finance.settlement_cycle":
			if v == "daily" || v == "weekly" {
				cfg.SettlementCycle = v
			}
		case "finance.rider_payout_fee_pct":
			if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0 && f <= 20 {
				cfg.RiderPayoutFeePct = f
			}
		}
	}
	return cfg
}

// bpFromPct converts a percentage (15.5) to basis points (1550), clamped to 0..10000.
func bpFromPct(p float64) int64 {
	bp := int64(math.Round(p * 100))
	if bp < 0 {
		return 0
	}
	if bp > 10000 {
		return 10000
	}
	return bp
}

// mulBP returns amount * bp / 10000 rounded half-up, using integer math only.
func mulBP(amount, bp int64) int64 {
	if amount <= 0 || bp <= 0 {
		return 0
	}
	return (amount*bp + 5000) / 10000
}
