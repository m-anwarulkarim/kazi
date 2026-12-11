package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"github.com/kazi/delivery-platform/internal/payment/bkash"
	"github.com/kazi/delivery-platform/internal/settingscrypt"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// payoutSpec describes one of the two payout flows handled by the shared admin workflow.
type payoutSpec struct {
	kind       finance.PayoutKind
	table      string
	ownerCol   string
	ownerTable string
	doneCol    string
	netExpr    string
	valid      map[string]bool
	validHint  string
	auditName  string
	auditType  string
	notifType  string
	notifTitle string
	refType    string
	walletDesc string
	label      string
}

var merchantPayoutSpec = payoutSpec{
	kind: finance.KindMerchant, table: "merchant_payouts", ownerCol: "merchant_id", ownerTable: "merchants",
	doneCol: "settled_at", netExpr: "r.net_amount",
	valid:     map[string]bool{"pending": true, "processing": true, "completed": true, "failed": true, "rejected": true},
	validHint: "pending, processing, completed, failed, rejected",
	auditName: "update_settlement", auditType: "merchant_payout",
	notifType: "payout_update", notifTitle: "Settlement status update",
	refType: "merchant_payout", walletDesc: "Merchant settlement paid to KAZI Wallet",
	label: "Settlement",
}

var driverCashoutSpec = payoutSpec{
	kind: finance.KindRider, table: "driver_cashout_requests", ownerCol: "driver_id", ownerTable: "drivers",
	doneCol: "processed_at", netExpr: "(r.amount - r.fee)",
	valid:     map[string]bool{"pending": true, "processing": true, "completed": true, "failed": true, "cancelled": true},
	validHint: "pending, processing, completed, failed, cancelled",
	auditName: "update_driver_cashout", auditType: "driver_cashout",
	notifType: "cashout_update", notifTitle: "Cashout status update",
	refType: "driver_cashout", walletDesc: "Rider earnings paid to KAZI Wallet",
	label: "Driver cashout",
}

type payoutRow struct {
	ID            uuid.UUID `gorm:"column:id"`
	OwnerID       uuid.UUID `gorm:"column:owner_id"`
	Amount        int64     `gorm:"column:amount"`
	Fee           int64     `gorm:"column:fee"`
	Net           int64     `gorm:"column:net"`
	Method        string    `gorm:"column:method"`
	AccountNumber string    `gorm:"column:account_number"`
	Status        string    `gorm:"column:status"`
	UserID        uuid.UUID `gorm:"column:user_id"`
	OwnerStatus   string    `gorm:"column:owner_status"`
	Currency      string    `gorm:"column:currency"`
}

type payoutOutcome struct {
	Status                 string `json:"status"`
	AwaitingSecondApproval bool   `json:"awaiting_second_approval"`
	Approvals              int    `json:"approvals"`
	RequiredApprovals      int    `json:"required_approvals"`
}

type payoutHTTPError struct {
	status int
	msg    string
}

func (e *payoutHTTPError) Error() string { return e.msg }

func (h *Handler) UpdateSettlementStatus(w http.ResponseWriter, r *http.Request) {
	h.updatePayoutStatus(w, r, merchantPayoutSpec)
}

func (h *Handler) UpdateDriverCashoutStatus(w http.ResponseWriter, r *http.Request) {
	h.updatePayoutStatus(w, r, driverCashoutSpec)
}

// updatePayoutStatus is the single admin workflow for payouts: every money movement is journaled,
// payouts above the dual-approval threshold need two different admins, and rejecting releases the hold.
func (h *Handler) updatePayoutStatus(w http.ResponseWriter, r *http.Request, sp payoutSpec) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid ID")
		return
	}
	adminID := middleware.GetUserID(r)
	if adminID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req struct {
		Status        string `json:"status"`
		ReferenceID   string `json:"reference_id"`
		ReferenceNo   string `json:"reference_no"`
		FailureReason string `json:"failure_reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	status := strings.ToLower(strings.TrimSpace(req.Status))
	if !sp.valid[status] {
		response.Error(w, http.StatusBadRequest, "Invalid status; must be one of "+sp.validHint)
		return
	}
	ref := strings.TrimSpace(req.ReferenceID)
	if ref == "" {
		ref = strings.TrimSpace(req.ReferenceNo)
	}
	failReason := strings.TrimSpace(req.FailureReason)
	isReject := status == "failed" || status == "rejected" || status == "cancelled"
	cfg := finance.LoadConfig(r.Context(), h.db)

	var info payoutRow
	var outcome payoutOutcome

	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		ownerStatus := "'' AS owner_status"
		if sp.ownerTable == "merchants" || sp.ownerTable == "drivers" {
			ownerStatus = "COALESCE(o.status, '') AS owner_status"
		}
		q := fmt.Sprintf(`
			SELECT r.id, r.%[1]s AS owner_id, r.amount, r.fee, %[2]s AS net, r.method,
			       COALESCE(r.account_number, '') AS account_number, r.status,
			       COALESCE(o.user_id, '00000000-0000-0000-0000-000000000000'::uuid) AS user_id, %[3]s,
			       COALESCE(NULLIF(c.currency_code, ''), NULLIF(c.currency, ''), 'BDT') AS currency
			FROM %[4]s r
			LEFT JOIN %[5]s o ON o.id = r.%[1]s
			LEFT JOIN countries c ON c.id = o.country_id
			WHERE r.id = ?
			FOR UPDATE OF r`, sp.ownerCol, sp.netExpr, ownerStatus, sp.table, sp.ownerTable)
		if err := tx.Raw(q, id).Scan(&info).Error; err != nil {
			return err
		}
		if info.ID == uuid.Nil {
			return &payoutHTTPError{http.StatusNotFound, sp.label + " request not found"}
		}
		switch info.Status {
		case "completed", "failed", "cancelled", "rejected":
			return &payoutHTTPError{http.StatusBadRequest, "This request is already final and cannot be changed"}
		}

		now := time.Now().UTC()
		var doneAt *time.Time
		if status == "completed" || isReject {
			doneAt = &now
		}
		outcome.RequiredApprovals = finance.RequiredApprovals(info.Amount, cfg)
		outcome.Status = status

		update := func(newStatus string) error {
			if newStatus == "completed" && info.Method == "wallet" && ref == "" {
				ref = "KZW-" + strings.ToUpper(id.String()[:8])
			}
			var stamp *time.Time
			if newStatus == "completed" || isReject {
				stamp = doneAt
			}
			return tx.Exec(fmt.Sprintf(`
				UPDATE %s
				SET status = ?,
				    reference_id = COALESCE(NULLIF(?, ''), reference_id),
				    failure_reason = COALESCE(NULLIF(?, ''), failure_reason),
				    %s = COALESCE(?, %s)
				WHERE id = ?`, sp.table, sp.doneCol, sp.doneCol),
				newStatus, ref, failReason, stamp, id).Error
		}

		switch {
		case isReject:
			if err := finance.RecordRejection(r.Context(), tx, sp.kind, id, adminID, failReason); err != nil {
				return err
			}
			if err := update(status); err != nil {
				return err
			}
			return finance.PostPayoutRelease(r.Context(), tx, sp.kind, info.OwnerID, id, status+" by admin")

		case status == "pending":
			if info.Status == finance.StatusAwaitingSecond {
				return &payoutHTTPError{http.StatusConflict, "A payout awaiting its second approval cannot be set back to pending"}
			}
			return update("pending")

		default: // processing | completed => an approval
			if info.OwnerStatus == "suspended" || (sp.kind == finance.KindMerchant && info.OwnerStatus == "closed") {
				return &payoutHTTPError{http.StatusConflict, "Payouts are blocked for a suspended account"}
			}
			state, err := finance.RecordApproval(r.Context(), tx, sp.kind, id, adminID, info.Amount, cfg)
			if err != nil {
				if pe, ok := finance.AsPayoutError(err); ok {
					return &payoutHTTPError{pe.HTTP, pe.Message}
				}
				return err
			}
			outcome.Approvals, outcome.RequiredApprovals = state.Approvals, state.Required
			if !state.Final {
				outcome.AwaitingSecondApproval = true
				outcome.Status = finance.StatusAwaitingSecond
				return update(finance.StatusAwaitingSecond)
			}
			if status == "processing" {
				return update("processing")
			}
			if err := update("completed"); err != nil {
				return err
			}
			if info.Method == "wallet" && info.UserID != uuid.Nil {
				if err := creditWalletForPayout(tx, info, sp, id, now); err != nil {
					return err
				}
			}
			if info.Method == "bkash" {
				trxID, disburseErr := h.disburseBKash(r.Context(), info, id)
				if disburseErr != nil {
					failMsg := "bKash disbursement failed: " + disburseErr.Error()
					if dbErr := tx.Exec(fmt.Sprintf(
						`UPDATE %s SET status = 'failed', failure_reason = ?, settled_at = NULL WHERE id = ?`,
						sp.table), failMsg, id).Error; dbErr != nil {
						return dbErr
					}
					if relErr := finance.PostPayoutRelease(r.Context(), tx, sp.kind, info.OwnerID, id, failMsg); relErr != nil {
						return relErr
					}
					outcome.Status = "failed"
					return nil
				}
				ref = trxID
				if dbErr := tx.Exec(fmt.Sprintf(
					`UPDATE %s SET reference_id = ? WHERE id = ?`, sp.table), trxID, id).Error; dbErr != nil {
					return dbErr
				}
			}
			return finance.PostPayoutComplete(r.Context(), tx, sp.kind, info.OwnerID, id, info.Amount, info.Fee)
		}
	})
	if txErr != nil {
		if he, ok := txErr.(*payoutHTTPError); ok {
			response.Error(w, he.status, he.msg)
			return
		}
		response.Error(w, http.StatusInternalServerError, txErr.Error())
		return
	}

	if info.UserID != uuid.Nil && !outcome.AwaitingSecondApproval {
		currency := strings.TrimSpace(info.Currency)
		if currency == "" {
			currency = "BDT"
		}
		body := fmt.Sprintf("Your %s %.2f request is now '%s'.", currency, float64(info.Amount)/100.0, outcome.Status)
		if ref != "" {
			body += fmt.Sprintf("Ref: %s", ref)
		}
		if isReject && failReason != "" {
			body += fmt.Sprintf("Reason: %s", failReason)
		}
		h.sendDispatchNotification(r.Context(), info.UserID, sp.notifType, sp.notifTitle, body, map[string]interface{}{
			"payout_id":      id.String(),
			"owner_id":       info.OwnerID.String(),
			"amount":         info.Amount,
			"status":         outcome.Status,
			"reference_id":   ref,
			"failure_reason": failReason,
		})
	}

	h.writeAudit(r, sp.auditName, sp.auditType, id.String(), map[string]interface{}{
		"status":                   outcome.Status,
		"requested_status":         status,
		"reference_id":             ref,
		"failure_reason":           failReason,
		"owner_id":                 info.OwnerID,
		"amount":                   info.Amount,
		"fee":                      info.Fee,
		"approvals":                outcome.Approvals,
		"required_approvals":       outcome.RequiredApprovals,
		"awaiting_second_approval": outcome.AwaitingSecondApproval,
	})

	msg := sp.label + " status updated"
	if outcome.AwaitingSecondApproval {
		msg = "First approval recorded; a second admin must approve"
	}
	response.Success(w, http.StatusOK, msg, outcome)
}

func creditWalletForPayout(tx *gorm.DB, info payoutRow, sp payoutSpec, id uuid.UUID, now time.Time) error {
	var wal struct {
		ID      uuid.UUID `gorm:"column:id"`
		Balance int64     `gorm:"column:balance"`
	}
	if err := tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? FOR UPDATE`, info.UserID).Scan(&wal).Error; err != nil {
		return err
	}
	if wal.ID == uuid.Nil {
		currency := strings.TrimSpace(info.Currency)
		if currency == "" {
			currency = "BDT"
		}
		if err := tx.Exec(`
			INSERT INTO wallets (id, user_id, balance, currency, is_active, daily_limit, created_at, updated_at)
			VALUES (?, ?, 0, ?, true, 50000000, ?, ?)
			ON CONFLICT (user_id) DO NOTHING`, uuid.New(), info.UserID, currency, now, now).Error; err != nil {
			return err
		}
		if err := tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? FOR UPDATE`, info.UserID).Scan(&wal).Error; err != nil {
			return err
		}
	}
	credit := info.Net
	if credit <= 0 {
		credit = info.Amount
	}
	newBal := wal.Balance + credit
	if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = ? WHERE id = ?`, newBal, now, wal.ID).Error; err != nil {
		return err
	}
	return tx.Exec(`
		INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
		VALUES (?, ?, 'payout', ?, ?, ?, ?, ?, ?)`,
		uuid.New(), wal.ID, credit, newBal, sp.refType, id, sp.walletDesc, now).Error
}

// disburseBKash loads bKash credentials from system_settings and sends B2C disbursement.
// Returns the bKash trxID on success.
func (h *Handler) disburseBKash(ctx context.Context, info payoutRow, payoutID uuid.UUID) (string, error) {
	if info.AccountNumber == "" {
		return "", fmt.Errorf("account_number (bKash wallet) is missing on payout %s", payoutID)
	}
	cfg := h.loadGroupConfig(ctx, paymentSettingsGroup)
	appKey := cfgString(cfg, "bkash_app_key")
	appSecret := settingscrypt.MustDecrypt(cfgString(cfg, "bkash_app_secret"))
	username := settingscrypt.MustDecrypt(cfgString(cfg, "bkash_username"))
	password := settingscrypt.MustDecrypt(cfgString(cfg, "bkash_password"))
	if appKey == "" || appSecret == "" || username == "" || password == "" {
		return "", fmt.Errorf("bKash credentials are not configured; complete the Payment Settings first")
	}
	baseURL := cfgString(cfg, "bkash_base_url")
	if baseURL == "" {
		if cfgString(cfg, "bkash_mode") == "live" {
			baseURL = "https://tokenized.pay.bka.sh/v1.2.0-beta"
		} else {
			baseURL = "https://tokenized.sandbox.bka.sh/v1.2.0-beta"
		}
	}
	logger, _ := zap.NewProduction()
	defer logger.Sync() //nolint:errcheck
	cl := bkash.NewClient(bkash.Config{
		BaseURL:   baseURL,
		AppKey:    appKey,
		AppSecret: appSecret,
		Username:  username,
		Password:  password,
	}, h.rdb, logger)

	amountTaka := fmt.Sprintf("%.2f", float64(info.Amount)/100.0)
	resp, err := cl.DisburseB2C(ctx, &bkash.DisburseRequest{
		ReceiverMSISDN:        info.AccountNumber,
		Amount:                amountTaka,
		MerchantInvoiceNumber: "PAYOUT-" + payoutID.String(),
	})
	if err != nil {
		return "", err
	}
	return resp.TrxID, nil
}

// ── Lists ────────────────────────────────────────────────────────────────────

func (h *Handler) ListSettlements(w http.ResponseWriter, r *http.Request) {
	type row struct {
		ID                     uuid.UUID  `json:"id"`
		MerchantID             uuid.UUID  `json:"merchant_id"`
		MerchantName           string     `json:"merchant_name"`
		Amount                 int64      `json:"amount"`
		Fee                    int64      `json:"fee"`
		NetAmount              int64      `json:"net_amount"`
		Currency               string     `json:"currency"`
		Method                 string     `json:"method"`
		AccountNumber          string     `json:"account_number"`
		AccountName            string     `json:"account_name"`
		Status                 string     `json:"status"`
		ReferenceNo            *string    `json:"reference_no,omitempty"`
		FailureReason          *string    `json:"failure_reason,omitempty"`
		RequestedAt            time.Time  `json:"requested_at"`
		CompletedAt            *time.Time `json:"completed_at,omitempty"`
		ApprovalsCount         int        `json:"approvals_count"`
		RequiredApprovals      int        `json:"required_approvals"`
		AwaitingSecondApproval bool       `json:"awaiting_second_approval"`
	}
	rows := make([]row, 0)
	query := `
		SELECT p.id, p.merchant_id, COALESCE(m.business_name, 'Merchant') AS merchant_name,
		       p.amount, p.fee, p.net_amount,
		       COALESCE(NULLIF(c.currency_code, ''), NULLIF(c.currency, ''), 'BDT') AS currency,
		       p.method,
		       COALESCE(p.account_number, '') AS account_number,
		       COALESCE(p.account_name, '') AS account_name,
		       p.status, p.reference_id AS reference_no, p.failure_reason, p.created_at AS requested_at, p.settled_at AS completed_at
		FROM merchant_payouts p
		JOIN merchants m ON m.id = p.merchant_id
		LEFT JOIN countries c ON c.id = m.country_id`
	var args []interface{}
	if gc := middleware.GetGeoContext(r); gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		query += ` WHERE m.country_id = ?`
		args = append(args, gc.CountryID)
	}
	query += ` ORDER BY p.created_at DESC LIMIT 100`
	err := h.db.WithContext(r.Context()).Raw(query, args...).Scan(&rows).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, x := range rows {
		ids = append(ids, x.ID)
	}
	cfg := finance.LoadConfig(r.Context(), h.db)
	counts, _ := finance.ApprovalCounts(r.Context(), h.db, finance.KindMerchant, ids)
	for i := range rows {
		rows[i].ApprovalsCount = counts[rows[i].ID]
		rows[i].RequiredApprovals = finance.RequiredApprovals(rows[i].Amount, cfg)
		rows[i].AwaitingSecondApproval = rows[i].Status == finance.StatusAwaitingSecond
	}
	response.Success(w, http.StatusOK, "Settlements list", rows)
}

func (h *Handler) ListDriverCashouts(w http.ResponseWriter, r *http.Request) {
	type row struct {
		ID                     uuid.UUID  `json:"id"`
		DriverID               uuid.UUID  `json:"driver_id"`
		DriverName             string     `json:"driver_name"`
		DriverPhone            string     `json:"driver_phone"`
		Amount                 int64      `json:"amount"`
		Fee                    int64      `json:"fee"`
		NetAmount              int64      `json:"net_amount"`
		Method                 string     `json:"method"`
		AccountNumber          string     `json:"account_number"`
		AccountName            string     `json:"account_name"`
		Status                 string     `json:"status"`
		ReferenceID            *string    `json:"reference_id,omitempty"`
		FailureReason          *string    `json:"failure_reason,omitempty"`
		ProcessedAt            *time.Time `json:"processed_at,omitempty"`
		CreatedAt              time.Time  `json:"created_at"`
		ApprovalsCount         int        `json:"approvals_count"`
		RequiredApprovals      int        `json:"required_approvals"`
		AwaitingSecondApproval bool       `json:"awaiting_second_approval"`
	}
	rows := make([]row, 0)
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT r.id, r.driver_id,
		       COALESCE(u.full_name, 'KAZI Rider') AS driver_name,
		       COALESCE(u.phone, '') AS driver_phone,
		       r.amount, r.fee, (r.amount - r.fee) AS net_amount, r.method,
		       COALESCE(r.account_number, '') AS account_number,
		       COALESCE(r.account_name, '') AS account_name,
		       r.status, r.reference_id, r.failure_reason, r.processed_at, r.created_at
		FROM driver_cashout_requests r
		LEFT JOIN drivers d ON d.id = r.driver_id
		LEFT JOIN users u ON u.id = d.user_id
		ORDER BY r.created_at DESC LIMIT 100`).Scan(&rows).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	ids := make([]uuid.UUID, 0, len(rows))
	for _, x := range rows {
		ids = append(ids, x.ID)
	}
	cfg := finance.LoadConfig(r.Context(), h.db)
	counts, _ := finance.ApprovalCounts(r.Context(), h.db, finance.KindRider, ids)
	for i := range rows {
		rows[i].ApprovalsCount = counts[rows[i].ID]
		rows[i].RequiredApprovals = finance.RequiredApprovals(rows[i].Amount, cfg)
		rows[i].AwaitingSecondApproval = rows[i].Status == finance.StatusAwaitingSecond
	}
	response.Success(w, http.StatusOK, "Driver cashouts list", rows)
}
