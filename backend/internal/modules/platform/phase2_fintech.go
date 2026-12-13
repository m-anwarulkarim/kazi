package platform

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

func (h *Handler) RegisterPhase2WalletRoutes(p chi.Router) {
	// Auto Top-Up Rules
	p.Get("/auto-topup", h.GetAutoTopUpRule)
	p.Put("/auto-topup", h.SaveAutoTopUpRule)

	// Goal Savings Pockets & Round-Up Micro-Savings
	p.Get("/savings", h.ListSavingsPockets)
	p.Post("/savings", h.CreateSavingsPocket)
	p.Post("/savings/{id}/transfer", h.TransferSavingsPocket)
	p.Patch("/savings/{id}/lock", h.ToggleSavingsPocketLock)
	p.Delete("/savings/{id}", h.DeleteSavingsPocket)
	p.Put("/roundup", h.UpdateRoundUpConfig)
	p.Post("/roundup/sweep", h.TriggerRoundUpSweep)

	// Group Expense & Bill Splitting
	p.Get("/bill-splits", h.ListBillSplits)
	p.Post("/bill-splits", h.CreateBillSplit)
	p.Post("/bill-splits/{id}/pay", h.PayBillSplitShare)

	// KAZI PayLater (BNPL Credit & Installments)
	p.Get("/bnpl", h.GetBNPLSummary)
	p.Post("/bnpl/draw", h.DrawBNPLCredit)
	p.Post("/bnpl/installments/{id}/repay", h.RepayBNPLInstallment)
}

func (h *Handler) RegisterPhase2DriverRoutes(p chi.Router) {
	p.Group(func(d chi.Router) {
		d.Use(middleware.RequireRole("driver", "rider", "admin", "super_admin"))
		d.Get("/drivers/ewa", h.GetDriverEWAStatus)
		d.Post("/drivers/ewa/advance", h.RequestDriverEWAAdvance)
		h.RegisterPhase3DriverReturnRoutes(d)
		h.RegisterPhase5DriverWetMarketRoutes(d)
	})
}

func ensureWalletRowTx(tx *gorm.DB, userID uuid.UUID) (uuid.UUID, int64, error) {
	var wal struct {
		ID      uuid.UUID
		Balance int64
	}
	err := tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? FOR UPDATE`, userID).Scan(&wal).Error
	if err == nil && wal.ID != uuid.Nil {
		return wal.ID, wal.Balance, nil
	}
	walID := uuid.New()
	if insErr := tx.Exec(`
		INSERT INTO wallets (id, user_id, balance, currency, is_active, created_at, updated_at)
		VALUES (?, ?, 0, 'BDT', true, now(), now())`, walID, userID,
	).Error; insErr != nil {
		return uuid.Nil, 0, insErr
	}
	return walID, 0, nil
}

// ── 1. Wallet Auto Top-Up Rules ──────────────────────────────────────

func (h *Handler) GetAutoTopUpRule(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var row struct {
		ID            uuid.UUID  `json:"id"`
		IsEnabled     bool       `json:"is_enabled"`
		MinBalance    int64      `json:"min_balance"`
		TopupAmount   int64      `json:"topup_amount"`
		SourceMethod  string     `json:"source_method"`
		MaxPerDay     int        `json:"max_per_day"`
		TodayCount    int        `json:"today_count"`
		LastTriggered *time.Time `json:"last_triggered"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT ar.id, ar.is_enabled, ar.min_balance, ar.topup_amount, ar.source_method, ar.max_per_day, ar.today_count, ar.last_triggered
		FROM wallet_auto_topup_rules ar
		JOIN wallets wa ON wa.id = ar.wallet_id
		WHERE wa.user_id = ?
		ORDER BY ar.updated_at DESC LIMIT 1`, uid,
	).Scan(&row)
	if row.ID == uuid.Nil {
		response.Success(w, http.StatusOK, "Auto top-up rule", map[string]interface{}{
			"is_enabled":       false,
			"min_balance_bdt":  100,
			"topup_amount_bdt": 500,
			"source_method":    "bkash",
			"max_per_day":      3,
		})
		return
	}
	response.Success(w, http.StatusOK, "Auto top-up rule", map[string]interface{}{
		"id":               row.ID,
		"is_enabled":       row.IsEnabled,
		"min_balance_bdt":  float64(row.MinBalance) / 100.0,
		"topup_amount_bdt": float64(row.TopupAmount) / 100.0,
		"source_method":    row.SourceMethod,
		"max_per_day":      row.MaxPerDay,
		"today_count":      row.TodayCount,
		"last_triggered":   row.LastTriggered,
	})
}

func (h *Handler) SaveAutoTopUpRule(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		IsEnabled      bool    `json:"is_enabled"`
		MinBalanceBDT  float64 `json:"min_balance_bdt"`
		TopupAmountBDT float64 `json:"topup_amount_bdt"`
		SourceMethod   string  `json:"source_method"`
		MaxPerDay      int     `json:"max_per_day"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if req.MinBalanceBDT < 20 || req.TopupAmountBDT < 50 || req.TopupAmountBDT > 50000 {
		response.Error(w, http.StatusBadRequest, "Minimum balance threshold must be >= BDT 20 and top-up amount must be between BDT 50 and BDT 50,000")
		return
	}
	if req.MaxPerDay <= 0 || req.MaxPerDay > 10 {
		req.MaxPerDay = 3
	}
	method := strings.ToLower(strings.TrimSpace(req.SourceMethod))
	if method != "card" && method != "nagad" {
		method = "bkash"
	}

	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		walID, _, err := ensureWalletRowTx(tx, uid)
		if err != nil {
			return err
		}
		_ = tx.Exec(`DELETE FROM wallet_auto_topup_rules WHERE wallet_id = ?`, walID).Error
		return tx.Exec(`
			INSERT INTO wallet_auto_topup_rules (id, wallet_id, is_enabled, min_balance, topup_amount, source_method, max_per_day, updated_at)
			VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, now())`,
			walID, req.IsEnabled, int64(math.Round(req.MinBalanceBDT*100)), int64(math.Round(req.TopupAmountBDT*100)), method, req.MaxPerDay,
		).Error
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Auto top-up preferences saved", nil)
}

// ── 2. Savings Pockets & Round-Up Micro-Savings ──────────────────────

func (h *Handler) ListSavingsPockets(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var roundUp struct {
		RoundUpEnabled    bool       `json:"round_up_enabled"`
		RoundUpPocketID   *uuid.UUID `json:"round_up_pocket_id"`
		RoundUpNearestBDT int        `json:"round_up_nearest_bdt"`
		Balance           int64      `json:"-"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT COALESCE(round_up_enabled, false) AS round_up_enabled,
		       round_up_pocket_id,
		       COALESCE(round_up_nearest_bdt, 10) AS round_up_nearest_bdt,
		       balance
		FROM wallets WHERE user_id = ? LIMIT 1`, uid,
	).Scan(&roundUp)

	var pockets []struct {
		ID         uuid.UUID  `json:"id"`
		Name       string     `json:"name"`
		GoalAmount *int64     `json:"goal_amount"`
		Balance    int64      `json:"balance"`
		Emoji      string     `json:"emoji"`
		IsLocked   bool       `json:"is_locked"`
		TargetDate *time.Time `json:"target_date"`
		CreatedAt  time.Time  `json:"created_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT sp.id, sp.name, sp.goal_amount, sp.balance, COALESCE(sp.emoji, 'target') AS emoji, sp.is_locked, sp.target_date, sp.created_at
		FROM wallet_savings_pockets sp
		JOIN wallets wa ON wa.id = sp.wallet_id
		WHERE wa.user_id = ?
		ORDER BY sp.created_at DESC`, uid,
	).Scan(&pockets)

	items := make([]map[string]interface{}, 0, len(pockets))
	var totalSaved int64
	for _, p := range pockets {
		totalSaved += p.Balance
		goalBdt := 0.0
		if p.GoalAmount != nil {
			goalBdt = float64(*p.GoalAmount) / 100.0
		}
		items = append(items, map[string]interface{}{
			"id":          p.ID,
			"name":        p.Name,
			"emoji":       p.Emoji,
			"goal_bdt":    goalBdt,
			"balance_bdt": float64(p.Balance) / 100.0,
			"is_locked":   p.IsLocked,
			"target_date": p.TargetDate,
			"created_at":  p.CreatedAt,
		})
	}
	response.Success(w, http.StatusOK, "Savings pockets", map[string]interface{}{
		"pockets":              items,
		"total_saved_bdt":      float64(totalSaved) / 100.0,
		"round_up_enabled":     roundUp.RoundUpEnabled,
		"round_up_pocket_id":   roundUp.RoundUpPocketID,
		"round_up_nearest_bdt": roundUp.RoundUpNearestBDT,
	})
}

func (h *Handler) CreateSavingsPocket(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		Name       string  `json:"name"`
		Emoji      string  `json:"emoji"`
		GoalBDT    float64 `json:"goal_bdt"`
		TargetDate string  `json:"target_date"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		response.Error(w, http.StatusBadRequest, "Pocket name is required")
		return
	}
	emoji := strings.TrimSpace(req.Emoji)
	if emoji == "" {
		emoji = "target"
	}
	var goalPtr *int64
	if req.GoalBDT > 0 {
		g := int64(math.Round(req.GoalBDT * 100))
		goalPtr = &g
	}
	var tdPtr *string
	if strings.TrimSpace(req.TargetDate) != "" {
		td := strings.TrimSpace(req.TargetDate)
		tdPtr = &td
	}

	var id uuid.UUID
	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		walID, _, err := ensureWalletRowTx(tx, uid)
		if err != nil {
			return err
		}
		id = uuid.New()
		return tx.Exec(`
			INSERT INTO wallet_savings_pockets (id, wallet_id, name, goal_amount, balance, emoji, is_locked, target_date)
			VALUES (?, ?, ?, ?, 0, ?, false, ?::date)`,
			id, walID, strings.TrimSpace(req.Name), goalPtr, emoji, tdPtr,
		).Error
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Savings pocket created", map[string]interface{}{"id": id})
}

func (h *Handler) TransferSavingsPocket(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	pocketID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid pocket ID")
		return
	}
	var req struct {
		Direction string  `json:"direction"` // deposit | withdraw
		AmountBDT float64 `json:"amount_bdt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.AmountBDT < 10 || req.AmountBDT > 500000 {
		response.Error(w, http.StatusBadRequest, "Valid amount between BDT 10 and BDT 500,000 required")
		return
	}
	dir := strings.ToLower(strings.TrimSpace(req.Direction))
	if dir != "deposit" && dir != "withdraw" {
		response.Error(w, http.StatusBadRequest, "direction must be 'deposit' or 'withdraw'")
		return
	}
	paisa := int64(math.Round(req.AmountBDT * 100))

	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var sp struct {
			ID       uuid.UUID
			WalletID uuid.UUID
			Name     string
			Balance  int64
			IsLocked bool
		}
		if err := tx.Raw(`
			SELECT sp.id, sp.wallet_id, sp.name, sp.balance, sp.is_locked
			FROM wallet_savings_pockets sp
			JOIN wallets wa ON wa.id = sp.wallet_id
			WHERE sp.id = ? AND wa.user_id = ? FOR UPDATE`, pocketID, uid,
		).Scan(&sp).Error; err != nil || sp.ID == uuid.Nil {
			return fmt.Errorf("Savings pocket not found")
		}
		var walBal int64
		if err := tx.Raw(`SELECT balance FROM wallets WHERE id = ? FOR UPDATE`, sp.WalletID).Scan(&walBal).Error; err != nil {
			return err
		}

		if dir == "deposit" {
			if walBal < paisa {
				return fmt.Errorf("Insufficient wallet balance (current: BDT %.2f)", float64(walBal)/100.0)
			}
			newWal := walBal - paisa
			newPock := sp.Balance + paisa
			if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newWal, sp.WalletID).Error; err != nil {
				return err
			}
			if err := tx.Exec(`UPDATE wallet_savings_pockets SET balance = ?, updated_at = now() WHERE id = ?`, newPock, sp.ID).Error; err != nil {
				return err
			}
			_ = tx.Exec(`
				INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
				VALUES (gen_random_uuid(), ?, 'debit', ?, ?, 'savings_deposit', ?, ?, now())`,
				sp.WalletID, paisa, newWal, sp.ID, fmt.Sprintf("Saved to Pocket: %s", sp.Name),
			).Error
		} else {
			if sp.IsLocked {
				return fmt.Errorf("This savings pocket is locked — unlock it before withdrawing")
			}
			if sp.Balance < paisa {
				return fmt.Errorf("Insufficient balance in pocket (current: BDT %.2f)", float64(sp.Balance)/100.0)
			}
			newWal := walBal + paisa
			newPock := sp.Balance - paisa
			if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newWal, sp.WalletID).Error; err != nil {
				return err
			}
			if err := tx.Exec(`UPDATE wallet_savings_pockets SET balance = ?, updated_at = now() WHERE id = ?`, newPock, sp.ID).Error; err != nil {
				return err
			}
			_ = tx.Exec(`
				INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
				VALUES (gen_random_uuid(), ?, 'credit', ?, ?, 'savings_withdraw', ?, ?, now())`,
				sp.WalletID, paisa, newWal, sp.ID, fmt.Sprintf("Withdrawn from Pocket: %s", sp.Name),
			).Error
		}
		return nil
	})
	if txErr != nil {
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusOK, "Savings transfer completed", nil)
}

func (h *Handler) ToggleSavingsPocketLock(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	pocketID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid pocket ID")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`
		UPDATE wallet_savings_pockets sp SET is_locked = NOT sp.is_locked, updated_at = now()
		FROM wallets wa WHERE sp.wallet_id = wa.id AND sp.id = ? AND wa.user_id = ?`, pocketID, uid)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Pocket not found")
		return
	}
	response.Success(w, http.StatusOK, "Pocket lock toggled", nil)
}

func (h *Handler) DeleteSavingsPocket(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	pocketID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid pocket ID")
		return
	}
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var sp struct {
			ID       uuid.UUID
			WalletID uuid.UUID
			Name     string
			Balance  int64
		}
		if err := tx.Raw(`
			SELECT sp.id, sp.wallet_id, sp.name, sp.balance
			FROM wallet_savings_pockets sp JOIN wallets wa ON wa.id = sp.wallet_id
			WHERE sp.id = ? AND wa.user_id = ? FOR UPDATE`, pocketID, uid,
		).Scan(&sp).Error; err != nil || sp.ID == uuid.Nil {
			return fmt.Errorf("pocket not found")
		}
		if sp.Balance > 0 {
			var walBal int64
			_ = tx.Raw(`SELECT balance FROM wallets WHERE id = ? FOR UPDATE`, sp.WalletID).Scan(&walBal)
			newBal := walBal + sp.Balance
			_ = tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newBal, sp.WalletID).Error
			_ = tx.Exec(`
				INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
				VALUES (gen_random_uuid(), ?, 'credit', ?, ?, 'savings_close', ?, ?, now())`,
				sp.WalletID, sp.Balance, newBal, sp.ID, fmt.Sprintf("Closed Pocket Refund: %s", sp.Name),
			).Error
		}
		return tx.Exec(`DELETE FROM wallet_savings_pockets WHERE id = ?`, sp.ID).Error
	})
	if txErr != nil {
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusOK, "Savings pocket closed & refunded", nil)
}

func (h *Handler) UpdateRoundUpConfig(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		Enabled    bool   `json:"round_up_enabled"`
		PocketID   string `json:"round_up_pocket_id"`
		NearestBDT int    `json:"round_up_nearest_bdt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON")
		return
	}
	if req.NearestBDT != 10 && req.NearestBDT != 50 && req.NearestBDT != 100 {
		req.NearestBDT = 10
	}
	var pocketPtr *uuid.UUID
	if strings.TrimSpace(req.PocketID) != "" {
		pid, err := uuid.Parse(strings.TrimSpace(req.PocketID))
		if err == nil {
			pocketPtr = &pid
		}
	}
	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		walID, _, err := ensureWalletRowTx(tx, uid)
		if err != nil {
			return err
		}
		return tx.Exec(`
			UPDATE wallets SET round_up_enabled = ?, round_up_pocket_id = ?, round_up_nearest_bdt = ?, updated_at = now() WHERE id = ?`,
			req.Enabled, pocketPtr, req.NearestBDT, walID,
		).Error
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Round-up configuration saved", nil)
}

func (h *Handler) TriggerRoundUpSweep(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var sweptBdt float64
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var wRow struct {
			ID         uuid.UUID
			Balance    int64
			PocketID   *uuid.UUID
			NearestBDT int
		}
		if err := tx.Raw(`SELECT id, balance, round_up_pocket_id AS pocket_id, COALESCE(round_up_nearest_bdt, 10) AS nearest_bdt FROM wallets WHERE user_id = ? FOR UPDATE`, uid).Scan(&wRow).Error; err != nil || wRow.ID == uuid.Nil {
			return fmt.Errorf("Wallet not found")
		}
		if wRow.PocketID == nil {
			return fmt.Errorf("Please select a savings pocket first")
		}
		unitPaisa := int64(maxInt(10, wRow.NearestBDT)) * 100
		rem := wRow.Balance % unitPaisa
		if rem == 0 {
			return fmt.Errorf("No spare change available to round up right now")
		}
		if rem < 100 {
			rem = minInt64(wRow.Balance, unitPaisa)
		}
		newBal := wRow.Balance - rem
		if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newBal, wRow.ID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE wallet_savings_pockets SET balance = balance + ?, updated_at = now() WHERE id = ?`, rem, *wRow.PocketID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
			VALUES (gen_random_uuid(), ?, 'debit', ?, ?, 'roundup_micro_save', ?, 'Auto Round-Up Micro-Savings Sweep', now())`,
			wRow.ID, rem, newBal, *wRow.PocketID,
		).Error; err != nil {
			return err
		}
		sweptBdt = float64(rem) / 100.0
		return nil
	})
	if txErr != nil {
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusOK, fmt.Sprintf("BDT %.2f round-up added to your savings pocket!", sweptBdt), map[string]interface{}{"swept_bdt": sweptBdt})
}

func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// ── 3. Group Expenses & Bill Splitting ───────────────────────────────

func (h *Handler) ListBillSplits(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var rows []struct {
		ID          uuid.UUID  `json:"id"`
		CreatorID   uuid.UUID  `json:"creator_id"`
		Title       string     `json:"title"`
		TotalAmount int64      `json:"total_amount"`
		SplitType   string     `json:"split_type"`
		Status      string     `json:"status"`
		SettledAt   *time.Time `json:"settled_at"`
		CreatedAt   time.Time  `json:"created_at"`
		CreatorName string     `json:"creator_name"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT DISTINCT ge.id, ge.creator_id, ge.title, ge.total_amount, ge.split_type, ge.status, ge.settled_at, ge.created_at,
		       COALESCE(u.full_name, 'User') AS creator_name
		FROM group_expenses ge
		JOIN users u ON u.id = ge.creator_id
		LEFT JOIN group_expense_members gem ON gem.group_expense_id = ge.id
		WHERE ge.creator_id = ? OR gem.user_id = ?
		ORDER BY ge.created_at DESC LIMIT 50`, uid, uid,
	).Scan(&rows)

	out := make([]map[string]interface{}, 0, len(rows))
	for _, ge := range rows {
		var members []struct {
			ID          uuid.UUID  `json:"id"`
			UserID      uuid.UUID  `json:"user_id"`
			MemberName  string     `json:"member_name"`
			MemberPhone string     `json:"member_phone"`
			ShareAmount int64      `json:"share_amount"`
			PaidAmount  int64      `json:"paid_amount"`
			Status      string     `json:"status"`
			PaidAt      *time.Time `json:"paid_at"`
		}
		_ = h.db.WithContext(r.Context()).Raw(`
			SELECT gem.id, gem.user_id,
			       COALESCE(NULLIF(gem.member_name,''), u.full_name, 'Member') AS member_name,
			       COALESCE(NULLIF(gem.member_phone,''), u.phone, '') AS member_phone,
			       gem.share_amount, gem.paid_amount, gem.status, gem.paid_at
			FROM group_expense_members gem
			LEFT JOIN users u ON u.id = gem.user_id
			WHERE gem.group_expense_id = ?
			ORDER BY gem.created_at ASC`, ge.ID,
		).Scan(&members)

		mList := make([]map[string]interface{}, 0, len(members))
		for _, m := range members {
			mList = append(mList, map[string]interface{}{
				"id":           m.ID,
				"user_id":      m.UserID,
				"member_name":  m.MemberName,
				"member_phone": m.MemberPhone,
				"share_bdt":    float64(m.ShareAmount) / 100.0,
				"paid_bdt":     float64(m.PaidAmount) / 100.0,
				"status":       m.Status,
				"paid_at":      m.PaidAt,
				"is_me":        m.UserID == uid,
			})
		}
		out = append(out, map[string]interface{}{
			"id":           ge.ID,
			"creator_id":   ge.CreatorID,
			"is_creator":   ge.CreatorID == uid,
			"creator_name": ge.CreatorName,
			"title":        ge.Title,
			"total_bdt":    float64(ge.TotalAmount) / 100.0,
			"split_type":   ge.SplitType,
			"status":       ge.Status,
			"settled_at":   ge.SettledAt,
			"created_at":   ge.CreatedAt,
			"members":      mList,
		})
	}
	response.Success(w, http.StatusOK, "Bill splits", out)
}

func (h *Handler) CreateBillSplit(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		Title        string   `json:"title"`
		TotalBDT     float64  `json:"total_bdt"`
		SplitType    string   `json:"split_type"` // equal | custom
		MemberPhones []string `json:"member_phones"`
		CustomShares []struct {
			Identifier string  `json:"identifier"`
			ShareBDT   float64 `json:"share_bdt"`
		} `json:"custom_shares"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Title) == "" || req.TotalBDT < 10 {
		response.Error(w, http.StatusBadRequest, "Title and total amount >= BDT 10 required")
		return
	}
	totalPaisa := int64(math.Round(req.TotalBDT * 100))
	splitType := strings.ToLower(strings.TrimSpace(req.SplitType))
	if splitType != "custom" {
		splitType = "equal"
	}

	var splitID uuid.UUID
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		type resolvedMember struct {
			ID    uuid.UUID
			Name  string
			Phone string
			Share int64
		}
		members := make([]resolvedMember, 0)
		seen := map[uuid.UUID]bool{uid: true}

		resolveUser := func(ident string) (uuid.UUID, string, string, error) {
			s := strings.TrimSpace(ident)
			var u struct {
				ID       uuid.UUID
				FullName string
				Phone    string
			}
			if err := tx.Raw(`SELECT id, full_name, phone FROM users WHERE phone = ? OR LOWER(email) = LOWER(?) LIMIT 1`, s, s).Scan(&u).Error; err != nil || u.ID == uuid.Nil {
				return uuid.Nil, "", "", fmt.Errorf("User '%s' not found", s)
			}
			return u.ID, u.FullName, u.Phone, nil
		}

		if splitType == "custom" && len(req.CustomShares) > 0 {
			for _, cs := range req.CustomShares {
				id, nm, ph, err := resolveUser(cs.Identifier)
				if err != nil {
					return err
				}
				if seen[id] || cs.ShareBDT <= 0 {
					continue
				}
				seen[id] = true
				members = append(members, resolvedMember{ID: id, Name: nm, Phone: ph, Share: int64(math.Round(cs.ShareBDT * 100))})
			}
		} else {
			for _, ident := range req.MemberPhones {
				if strings.TrimSpace(ident) == "" {
					continue
				}
				id, nm, ph, err := resolveUser(ident)
				if err != nil {
					return err
				}
				if seen[id] {
					continue
				}
				seen[id] = true
				members = append(members, resolvedMember{ID: id, Name: nm, Phone: ph})
			}
			if len(members) == 0 {
				return fmt.Errorf("Add at least 1 registered member (phone/email)")
			}
			// Split equally across (creator + members)
			perHead := totalPaisa / int64(len(members)+1)
			for i := range members {
				members[i].Share = perHead
			}
		}

		if len(members) == 0 {
			return fmt.Errorf("At least 1 member is required")
		}

		splitID = uuid.New()
		if err := tx.Exec(`
			INSERT INTO group_expenses (id, creator_id, title, total_amount, currency, split_type, status)
			VALUES (?, ?, ?, ?, 'BDT', ?, 'pending')`,
			splitID, uid, strings.TrimSpace(req.Title), totalPaisa, splitType,
		).Error; err != nil {
			return err
		}
		for _, m := range members {
			if err := tx.Exec(`
				INSERT INTO group_expense_members (id, group_expense_id, user_id, member_name, member_phone, share_amount, paid_amount, status)
				VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, 0, 'pending')`,
				splitID, m.ID, m.Name, m.Phone, m.Share,
			).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if txErr != nil {
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Bill split created", map[string]interface{}{"id": splitID})
}

func (h *Handler) PayBillSplitShare(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	splitID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid bill split ID")
		return
	}
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var ge struct {
			ID        uuid.UUID
			CreatorID uuid.UUID
			Title     string
			Status    string
		}
		if err := tx.Raw(`SELECT id, creator_id, title, status FROM group_expenses WHERE id = ? FOR UPDATE`, splitID).Scan(&ge).Error; err != nil || ge.ID == uuid.Nil {
			return fmt.Errorf("Bill split not found")
		}
		var mem struct {
			ID          uuid.UUID
			ShareAmount int64
			Status      string
		}
		if err := tx.Raw(`SELECT id, share_amount, status FROM group_expense_members WHERE group_expense_id = ? AND user_id = ? FOR UPDATE`, splitID, uid).Scan(&mem).Error; err != nil || mem.ID == uuid.Nil {
			return fmt.Errorf("You do not have a share in this bill split")
		}
		if mem.Status == "paid" {
			return fmt.Errorf("You have already paid your share")
		}
		payerWalID, payerBal, err := ensureWalletRowTx(tx, uid)
		if err != nil {
			return err
		}
		if payerBal < mem.ShareAmount {
			return fmt.Errorf("Insufficient wallet balance (required: BDT %.2f)", float64(mem.ShareAmount)/100.0)
		}
		creatorWalID, creatorBal, err := ensureWalletRowTx(tx, ge.CreatorID)
		if err != nil {
			return err
		}
		newPayerBal := payerBal - mem.ShareAmount
		newCreatorBal := creatorBal + mem.ShareAmount
		if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newPayerBal, payerWalID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newCreatorBal, creatorWalID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
			VALUES (gen_random_uuid(), ?, 'debit', ?, ?, 'bill_split_pay', ?, ?, now())`,
			payerWalID, mem.ShareAmount, newPayerBal, ge.ID, fmt.Sprintf("Bill Split Paid: %s", ge.Title),
		).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
			VALUES (gen_random_uuid(), ?, 'credit', ?, ?, 'bill_split_receive', ?, ?, now())`,
			creatorWalID, mem.ShareAmount, newCreatorBal, ge.ID, fmt.Sprintf("Bill Split Received: %s", ge.Title),
		).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE group_expense_members SET paid_amount = share_amount, status = 'paid', paid_at = now() WHERE id = ?`, mem.ID).Error; err != nil {
			return err
		}

		var pendingCnt int64
		if err := tx.Raw(`SELECT COUNT(*) FROM group_expense_members WHERE group_expense_id = ? AND status <> 'paid'`, ge.ID).Scan(&pendingCnt).Error; err != nil {
			return err
		}
		if pendingCnt == 0 {
			if err := tx.Exec(`UPDATE group_expenses SET status = 'settled', settled_at = now(), updated_at = now() WHERE id = ?`, ge.ID).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if txErr != nil {
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusOK, "Your share has been paid", nil)
}

// ── 4. KAZI PayLater (BNPL Credit & Installments) ────────────────────

func (h *Handler) GetBNPLSummary(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var acct struct {
		ID               uuid.UUID `json:"id"`
		CreditLimitPaisa int64     `json:"credit_limit_paisa"`
		UsedPaisa        int64     `json:"used_paisa"`
		Status           string    `json:"status"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`SELECT id, credit_limit_paisa, used_paisa, status FROM bnpl_accounts WHERE user_id = ? LIMIT 1`, uid).Scan(&acct)
	if acct.ID == uuid.Nil {
		_ = h.db.WithContext(r.Context()).Exec(`INSERT INTO bnpl_accounts (user_id, credit_limit_paisa, used_paisa, status) VALUES (?, 500000, 0, 'active') ON CONFLICT (user_id) DO NOTHING`, uid).Error
		_ = h.db.WithContext(r.Context()).Raw(`SELECT id, credit_limit_paisa, used_paisa, status FROM bnpl_accounts WHERE user_id = ? LIMIT 1`, uid).Scan(&acct)
	}

	var plans []struct {
		ID               uuid.UUID `json:"id"`
		ReferenceLabel   string    `json:"reference_label"`
		PrincipalPaisa   int64     `json:"principal_paisa"`
		PaidPaisa        int64     `json:"paid_paisa"`
		InstallmentCount int       `json:"installment_count"`
		PaidInstallments int       `json:"paid_installments"`
		NextDueAt        time.Time `json:"next_due_at"`
		Status           string    `json:"status"`
		CreatedAt        time.Time `json:"created_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT id, reference_label, principal_paisa, paid_paisa, installment_count, paid_installments, next_due_at, status, created_at
		FROM bnpl_installments WHERE user_id = ? ORDER BY created_at DESC LIMIT 20`, uid,
	).Scan(&plans)

	items := make([]map[string]interface{}, 0, len(plans))
	for _, p := range plans {
		items = append(items, map[string]interface{}{
			"id":                p.ID,
			"reference_label":   p.ReferenceLabel,
			"principal_bdt":     float64(p.PrincipalPaisa) / 100.0,
			"paid_bdt":          float64(p.PaidPaisa) / 100.0,
			"remaining_bdt":     float64(maxInt64(0, p.PrincipalPaisa-p.PaidPaisa)) / 100.0,
			"installment_count": p.InstallmentCount,
			"paid_installments": p.PaidInstallments,
			"next_due_at":       p.NextDueAt,
			"status":            p.Status,
			"created_at":        p.CreatedAt,
		})
	}
	avail := maxInt64(0, acct.CreditLimitPaisa-acct.UsedPaisa)
	response.Success(w, http.StatusOK, "BNPL account summary", map[string]interface{}{
		"credit_limit_bdt": float64(acct.CreditLimitPaisa) / 100.0,
		"used_bdt":         float64(acct.UsedPaisa) / 100.0,
		"available_bdt":    float64(avail) / 100.0,
		"status":           acct.Status,
		"installments":     items,
	})
}

func (h *Handler) DrawBNPLCredit(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		AmountBDT        float64 `json:"amount_bdt"`
		InstallmentCount int     `json:"installment_count"`
		ReferenceLabel   string  `json:"reference_label"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.AmountBDT < 100 || req.AmountBDT > 50000 {
		response.Error(w, http.StatusBadRequest, "Amount between BDT 100 and BDT 50,000 is required")
		return
	}
	if req.InstallmentCount <= 0 || req.InstallmentCount > 6 {
		req.InstallmentCount = 3
	}
	if strings.TrimSpace(req.ReferenceLabel) == "" {
		req.ReferenceLabel = fmt.Sprintf("KAZI PayLater (%dx EMI)", req.InstallmentCount)
	}
	paisa := int64(math.Round(req.AmountBDT * 100))

	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		_ = tx.Exec(`INSERT INTO bnpl_accounts (user_id, credit_limit_paisa, used_paisa, status) VALUES (?, 500000, 0, 'active') ON CONFLICT (user_id) DO NOTHING`, uid).Error
		var acct struct {
			ID               uuid.UUID
			CreditLimitPaisa int64
			UsedPaisa        int64
			Status           string
		}
		if err := tx.Raw(`SELECT id, credit_limit_paisa, used_paisa, status FROM bnpl_accounts WHERE user_id = ? FOR UPDATE`, uid).Scan(&acct).Error; err != nil || acct.ID == uuid.Nil {
			return fmt.Errorf("BNPL account not found")
		}
		if acct.Status != "active" {
			return fmt.Errorf("Your PayLater account is currently %s", acct.Status)
		}
		avail := acct.CreditLimitPaisa - acct.UsedPaisa
		if avail < paisa {
			return fmt.Errorf("Insufficient PayLater credit limit (available: BDT %.2f)", float64(avail)/100.0)
		}
		walID, walBal, err := ensureWalletRowTx(tx, uid)
		if err != nil {
			return err
		}
		newWalBal := walBal + paisa
		newUsed := acct.UsedPaisa + paisa
		planID := uuid.New()
		if err := tx.Exec(`UPDATE bnpl_accounts SET used_paisa = ?, updated_at = now() WHERE id = ?`, newUsed, acct.ID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`
			INSERT INTO bnpl_installments (id, user_id, reference_label, principal_paisa, paid_paisa, installment_count, paid_installments, status)
			VALUES (?, ?, ?, ?, 0, ?, 0, 'active')`,
			planID, uid, strings.TrimSpace(req.ReferenceLabel), paisa, req.InstallmentCount,
		).Error; err != nil {
			return err
		}
		_ = tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newWalBal, walID).Error
		return tx.Exec(`
			INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
			VALUES (gen_random_uuid(), ?, 'credit', ?, ?, 'bnpl_credit', ?, ?, now())`,
			walID, paisa, newWalBal, planID, fmt.Sprintf("PayLater Credit: %s", strings.TrimSpace(req.ReferenceLabel)),
		).Error
	})
	if txErr != nil {
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusCreated, "PayLater credit added to your KAZI Wallet", nil)
}

func (h *Handler) RepayBNPLInstallment(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	planID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid plan ID")
		return
	}
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var plan struct {
			ID               uuid.UUID
			ReferenceLabel   string
			PrincipalPaisa   int64
			PaidPaisa        int64
			InstallmentCount int
			PaidInstallments int
			Status           string
		}
		if err := tx.Raw(`
			SELECT id, reference_label, principal_paisa, paid_paisa, installment_count, paid_installments, status
			FROM bnpl_installments WHERE id = ? AND user_id = ? FOR UPDATE`, planID, uid,
		).Scan(&plan).Error; err != nil || plan.ID == uuid.Nil {
			return fmt.Errorf("Installment plan not found")
		}
		if plan.Status == "paid" || plan.PaidPaisa >= plan.PrincipalPaisa {
			return fmt.Errorf("This plan is already fully paid")
		}
		rem := plan.PrincipalPaisa - plan.PaidPaisa
		remCount := maxInt(1, plan.InstallmentCount-plan.PaidInstallments)
		dueNow := rem / int64(remCount)
		if remCount == 1 || dueNow > rem {
			dueNow = rem
		}

		walID, walBal, err := ensureWalletRowTx(tx, uid)
		if err != nil {
			return err
		}
		if walBal < dueNow {
			return fmt.Errorf("Insufficient wallet balance (installment due: BDT %.2f)", float64(dueNow)/100.0)
		}
		newWalBal := walBal - dueNow
		newPaid := plan.PaidPaisa + dueNow
		newInst := plan.PaidInstallments + 1
		newStatus := "active"
		if newPaid >= plan.PrincipalPaisa || newInst >= plan.InstallmentCount {
			newPaid = plan.PrincipalPaisa
			newStatus = "paid"
		}
		if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newWalBal, walID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE bnpl_installments SET paid_paisa = ?, paid_installments = ?, status = ?, next_due_at = now() + interval '30 days', updated_at = now() WHERE id = ?`,
			newPaid, newInst, newStatus, plan.ID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE bnpl_accounts SET used_paisa = GREATEST(used_paisa - ?, 0), updated_at = now() WHERE user_id = ?`, dueNow, uid).Error; err != nil {
			return err
		}
		return tx.Exec(`
			INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
			VALUES (gen_random_uuid(), ?, 'debit', ?, ?, 'bnpl_repay', ?, ?, now())`,
			walID, dueNow, newWalBal, plan.ID, fmt.Sprintf("PayLater Repay (%d/%d): %s", newInst, plan.InstallmentCount, plan.ReferenceLabel),
		).Error
	})
	if txErr != nil {
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusOK, "Installment repaid successfully", nil)
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

// ── 5. Rider Earned Wage Access (EWA Instant Advances) ───────────────

func (h *Handler) computeDriverEWAPools(tx *gorm.DB, userID uuid.UUID) (driverID uuid.UUID, earnedWeekPaisa, alreadyDisbursedPaisa, eligiblePaisa int64, err error) {
	var drv struct {
		ID uuid.UUID
	}
	if err = tx.Raw(`SELECT id FROM drivers WHERE user_id = ? LIMIT 1`, userID).Scan(&drv).Error; err != nil || drv.ID == uuid.Nil {
		return uuid.Nil, 0, 0, 0, fmt.Errorf("Rider profile not found")
	}
	driverID = drv.ID
	if err = tx.Raw(`
		SELECT COALESCE(SUM(amount), 0)
		FROM driver_earnings
		WHERE driver_id = ? AND created_at >= now() - interval '7 days'`, driverID,
	).Scan(&earnedWeekPaisa).Error; err != nil {
		return uuid.Nil, 0, 0, 0, err
	}
	// Fallback check: include cumulative rider earnings on drivers profile if 7-day driver_earnings ledger has zero rows
	if earnedWeekPaisa == 0 {
		if err = tx.Raw(`SELECT COALESCE(total_earnings, 0) FROM drivers WHERE id = ?`, driverID).Scan(&earnedWeekPaisa).Error; err != nil {
			return uuid.Nil, 0, 0, 0, err
		}
	}
	if err = tx.Raw(`SELECT COALESCE(SUM(amount_paisa), 0) FROM rider_ewa_advances WHERE driver_id = ? AND status = 'disbursed'`, driverID).Scan(&alreadyDisbursedPaisa).Error; err != nil {
		return uuid.Nil, 0, 0, 0, err
	}
	// Up to 70% of unlocked earnings minus open advances
	cap70 := (earnedWeekPaisa * 70) / 100
	eligiblePaisa = maxInt64(0, cap70-alreadyDisbursedPaisa)
	return driverID, earnedWeekPaisa, alreadyDisbursedPaisa, eligiblePaisa, nil
}

func (h *Handler) GetDriverEWAStatus(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	driverID, earnedPaisa, disbursedPaisa, eligiblePaisa, err := h.computeDriverEWAPools(h.db.WithContext(r.Context()), uid)
	if err != nil {
		response.Success(w, http.StatusOK, "No rider profile", map[string]interface{}{
			"has_rider_profile": false,
			"earned_bdt":        0,
			"disbursed_bdt":     0,
			"eligible_bdt":      0,
			"advances":          []interface{}{},
		})
		return
	}
	var history []struct {
		ID          uuid.UUID `json:"id"`
		AmountPaisa int64     `json:"amount_paisa"`
		FeePaisa    int64     `json:"fee_paisa"`
		NetPaisa    int64     `json:"net_paisa"`
		Status      string    `json:"status"`
		DisbursedAt time.Time `json:"disbursed_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT id, amount_paisa, fee_paisa, net_paisa, status, disbursed_at
		FROM rider_ewa_advances WHERE driver_id = ? ORDER BY disbursed_at DESC LIMIT 20`, driverID,
	).Scan(&history)

	rows := make([]map[string]interface{}, 0, len(history))
	for _, a := range history {
		rows = append(rows, map[string]interface{}{
			"id":           a.ID,
			"amount_bdt":   float64(a.AmountPaisa) / 100.0,
			"fee_bdt":      float64(a.FeePaisa) / 100.0,
			"net_bdt":      float64(a.NetPaisa) / 100.0,
			"status":       a.Status,
			"disbursed_at": a.DisbursedAt,
		})
	}
	currencyCode := strings.ToUpper(strings.TrimSpace(middleware.GetCurrencyCodeFromContext(r.Context())))
	if currencyCode == "" {
		currencyCode = "BDT"
	}
	minAdvanceMajor := 50.0
	if currencyCode != "BDT" {
		minAdvanceMajor = 5.0
	}
	response.Success(w, http.StatusOK, "Rider EWA status", map[string]interface{}{
		"has_rider_profile": true,
		"currency_code":     currencyCode,
		"earned_bdt":        float64(earnedPaisa) / 100.0,
		"disbursed_bdt":     float64(disbursedPaisa) / 100.0,
		"eligible_bdt":      float64(eligiblePaisa) / 100.0,
		"fee_percent":       1.5,
		"min_advance_bdt":   minAdvanceMajor,
		"min_advance":       minAdvanceMajor,
		"advances":          rows,
	})
}

func (h *Handler) RequestDriverEWAAdvance(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	currencyCode := strings.ToUpper(strings.TrimSpace(middleware.GetCurrencyCodeFromContext(r.Context())))
	if currencyCode == "" {
		currencyCode = "BDT"
	}
	minAdvanceMajor := 50.0
	minFeeMinor := int64(500) // 5.00 BDT
	if currencyCode != "BDT" {
		minAdvanceMajor = 5.0
		minFeeMinor = 50 // 0.50 GBP/USD/EUR
	}
	var req struct {
		AmountBDT float64 `json:"amount_bdt"`
		Amount    float64 `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, fmt.Sprintf("Minimum EWA advance is %s %.0f", currencyCode, minAdvanceMajor))
		return
	}
	reqAmt := req.AmountBDT
	if reqAmt <= 0 {
		reqAmt = req.Amount
	}
	if reqAmt < minAdvanceMajor {
		response.Error(w, http.StatusBadRequest, fmt.Sprintf("Minimum EWA advance is %s %.0f", currencyCode, minAdvanceMajor))
		return
	}
	grossPaisa := int64(math.Round(reqAmt * 100))

	var netBDT float64
	txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		driverID, _, _, eligiblePaisa, err := h.computeDriverEWAPools(tx, uid)
		if err != nil {
			return err
		}
		if eligiblePaisa < grossPaisa {
			return fmt.Errorf("Maximum eligible Earned Wage Access (EWA) limit: %s %.2f", currencyCode, float64(eligiblePaisa)/100.0)
		}
		feePaisa := maxInt64(minFeeMinor, (grossPaisa*15)/1000) // 1.5% or currency-aware min fee
		if feePaisa >= grossPaisa {
			feePaisa = 0
		}
		netPaisa := grossPaisa - feePaisa

		walID, walBal, err := ensureWalletRowTx(tx, uid)
		if err != nil {
			return err
		}
		newWalBal := walBal + netPaisa
		advID := uuid.New()
		if err := tx.Exec(`
			INSERT INTO rider_ewa_advances (id, driver_id, user_id, amount_paisa, fee_paisa, net_paisa, status, source_note)
			VALUES (?, ?, ?, ?, ?, ?, 'disbursed', 'Instant EWA to Wallet')`,
			advID, driverID, uid, grossPaisa, feePaisa, netPaisa,
		).Error; err != nil {
			return err
		}
		_ = tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newWalBal, walID).Error
		_ = tx.Exec(`
			INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at)
			VALUES (gen_random_uuid(), ?, 'credit', ?, ?, 'rider_ewa', ?, ?, now())`,
			walID, netPaisa, newWalBal, advID, fmt.Sprintf("Earned Wage Access (EWA) Advance %s %.0f", currencyCode, reqAmt),
		).Error
		netBDT = float64(netPaisa) / 100.0
		return nil
	})
	if txErr != nil {
		response.Error(w, http.StatusBadRequest, txErr.Error())
		return
	}
	response.Success(w, http.StatusCreated, fmt.Sprintf("%s %.2f EWA added to your wallet!", currencyCode, netBDT), map[string]interface{}{"net_bdt": netBDT, "currency_code": currencyCode})
}
