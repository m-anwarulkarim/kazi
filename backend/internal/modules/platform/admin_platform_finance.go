package platform

import (
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"net/http"
	"strconv"
	"time"
)

// ── Finance & Settlements ───────────────────────────────────────────

func (h *Handler) GetFinanceSummary(w http.ResponseWriter, r *http.Request) {
	var summary struct {
		TotalGMV               int64 `json:"total_gmv"`
		TotalCommission        int64 `json:"total_commission"`
		TotalPaidOut           int64 `json:"total_paid_out"`
		PendingSettlements     int64 `json:"pending_settlements"`
		PendingSettlementCount int64 `json:"pending_settlement_count"`
		PendingDriverCashouts  int64 `json:"pending_driver_cashouts"`
		PendingCashoutCount    int64 `json:"pending_cashout_count"`
		TotalDriverPaidOut     int64 `json:"total_driver_paid_out"`
		CompletedOrders        int64 `json:"completed_orders"`
		WalletFloat            int64 `json:"wallet_float"`
	}
	ctx := r.Context()
	_ = h.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(total_amount),0), COUNT(*) FROM orders WHERE status = 'delivered'`).Row().Scan(&summary.TotalGMV, &summary.CompletedOrders)
	_ = h.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(commission_amt),0) FROM merchant_commission_ledger`).Scan(&summary.TotalCommission)
	_ = h.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(amount),0) FROM merchant_payouts WHERE status = 'completed'`).Scan(&summary.TotalPaidOut)
	_ = h.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(amount),0), COUNT(*) FROM merchant_payouts WHERE status IN ('pending','processing','awaiting_second_approval')`).Row().Scan(&summary.PendingSettlements, &summary.PendingSettlementCount)
	_ = h.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(amount),0), COUNT(*) FROM driver_cashout_requests WHERE status IN ('pending','processing','awaiting_second_approval')`).Row().Scan(&summary.PendingDriverCashouts, &summary.PendingCashoutCount)
	_ = h.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(amount),0) FROM driver_cashout_requests WHERE status = 'completed'`).Scan(&summary.TotalDriverPaidOut)
	_ = h.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(balance),0) FROM wallets`).Scan(&summary.WalletFloat)

	response.Success(w, http.StatusOK, "Finance summary", summary)
}

func (h *Handler) ListCommissionLedger(w http.ResponseWriter, r *http.Request) {
	rows := make([]struct {
		ID              uuid.UUID `json:"id"`
		MerchantID      uuid.UUID `json:"merchant_id"`
		MerchantName    string    `json:"merchant_name"`
		OrderID         uuid.UUID `json:"order_id"`
		OrderNumber     string    `json:"order_number"`
		OrderTotal      int64     `json:"order_total"`
		CommissionRate  float64   `json:"commission_rate"`
		CommissionAmt   int64     `json:"commission_amt"`
		TaxOnCommission int64     `json:"tax_on_commission"`
		NetToMerchant   int64     `json:"net_to_merchant"`
		CreatedAt       time.Time `json:"created_at"`
	}, 0)
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT l.id, l.merchant_id, COALESCE(m.business_name, 'Merchant') AS merchant_name,
		       l.order_id, COALESCE(o.order_number, '') AS order_number,
		       l.order_total, l.commission_rate, l.commission_amt,
		       l.tax_on_commission, l.net_to_merchant, l.created_at
		FROM merchant_commission_ledger l
		LEFT JOIN merchants m ON m.id = l.merchant_id
		LEFT JOIN orders o ON o.id = l.order_id
		ORDER BY l.created_at DESC LIMIT 100`).Scan(&rows).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Commission ledger", rows)
}

// ── Audit Logs ──────────────────────────────────────────────────────

func (h *Handler) GetAuditLogs(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var rows []struct {
		ID           uuid.UUID  `json:"id"`
		UserID       *uuid.UUID `json:"user_id,omitempty"`
		UserName     string     `json:"user_name"`
		Action       string     `json:"action"`
		ResourceType string     `json:"resource_type"`
		ResourceID   string     `json:"resource_id"`
		IPAddress    string     `json:"ip_address"`
		CreatedAt    time.Time  `json:"created_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT a.id, a.user_id, COALESCE(u.full_name, 'System') AS user_name,
		       COALESCE(a.action, '') AS action, COALESCE(a.resource_type, '') AS resource_type,
		       COALESCE(a.resource_id::text, '') AS resource_id, COALESCE(a.ip_address::text, '') AS ip_address,
		       a.created_at
		FROM audit_logs a
		LEFT JOIN users u ON u.id = a.user_id
		ORDER BY a.created_at DESC LIMIT ?`, limit).Scan(&rows)
	response.Success(w, http.StatusOK, "Audit logs", rows)
}
