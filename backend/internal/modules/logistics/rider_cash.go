package logistics

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"gorm.io/gorm"
)

const (
	defaultRiderCashLimit int64 = 300000 // ৳3,000 in paisa
	// rider_cash_limits.max_cash_limit defaults to this when no admin override was ever set.
	legacyDefaultCashLimit int64 = 500000
	cashWarnPercent              = 80
	maxPendingDepositReqs        = 3
)

// RiderCashStatus is how much platform cash a rider holds versus the allowed limit.
type RiderCashStatus struct {
	CashHeld      int64  `json:"cash_held"`
	CashLimit     int64  `json:"cash_limit"`
	CashRemaining int64  `json:"cash_remaining"`
	CashUsedPct   int    `json:"cash_used_pct"`
	CashLevel     string `json:"cash_level"` // ok | warning | blocked
}

func readSettingInt(ctx context.Context, db *gorm.DB, key string) (int64, bool) {
	var raw string
	if err := db.WithContext(ctx).Raw(`SELECT value FROM system_settings WHERE key = ? LIMIT 1`, key).Scan(&raw).Error; err != nil {
		return 0, false
	}
	n, err := strconv.ParseInt(strings.Trim(strings.TrimSpace(raw), `"`), 10, 64)
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

// effectiveCashLimit: a per-rider override (rider_cash_limits.max_cash_limit differing from the
// legacy default) wins, then finance.rider_cash_limit, then ৳3,000.
func effectiveCashLimit(ctx context.Context, db *gorm.DB, driverID uuid.UUID) int64 {
	var override int64
	_ = db.WithContext(ctx).Raw(`SELECT COALESCE(max_cash_limit, 0)::bigint FROM rider_cash_limits WHERE rider_id = ?`, driverID).Scan(&override).Error
	if override > 0 && override != legacyDefaultCashLimit {
		return override
	}
	if n, ok := readSettingInt(ctx, db, "finance.rider_cash_limit"); ok {
		return n
	}
	return defaultRiderCashLimit
}

func buildCashStatus(held, limit int64) RiderCashStatus {
	if held < 0 {
		held = 0
	}
	st := RiderCashStatus{CashHeld: held, CashLimit: limit, CashLevel: "ok"}
	if limit > 0 {
		pct := held * 100 / limit
		if pct > 100 {
			pct = 100
		}
		st.CashUsedPct = int(pct)
		st.CashRemaining = limit - held
		if st.CashRemaining < 0 {
			st.CashRemaining = 0
		}
		switch {
		case held >= limit:
			st.CashLevel = "blocked"
		case held*100 >= limit*cashWarnPercent:
			st.CashLevel = "warning"
		}
	}
	return st
}

// GetRiderCashStatus is shared by the cashout summary, earnings summary and accept guards.
func GetRiderCashStatus(ctx context.Context, db *gorm.DB, driverID uuid.UUID) RiderCashStatus {
	return buildCashStatus(finance.RiderCashHeld(ctx, db, driverID), effectiveCashLimit(ctx, db, driverID))
}

func cashBlockedError() error {
	return newRideError(http.StatusForbidden,
		"আপনার হাতে প্ল্যাটফর্মের নগদ টাকা সীমা ছাড়িয়েছে — নতুন ক্যাশ অর্ডার নিতে আগে টাকা জমা দিন",
		"Your cash in hand has reached the limit — deposit it before accepting new cash jobs")
}

// ensureCashCapacity blocks a rider who is at/over the limit from taking a NEW cash job.
func (s *logisticsService) ensureCashCapacity(ctx context.Context, driverID uuid.UUID) error {
	if s.db == nil {
		return nil
	}
	if GetRiderCashStatus(ctx, s.db, driverID).CashLevel == "blocked" {
		return cashBlockedError()
	}
	return nil
}

func isCashMethod(m *string) bool {
	if m == nil {
		return false
	}
	v := strings.ToLower(strings.TrimSpace(*m))
	return v == "cod" || v == "cash"
}

// ── Deposit requests ─────────────────────────────────────────────────

type CashDepositRequest struct {
	ID             uuid.UUID  `json:"id" gorm:"column:id"`
	DriverID       uuid.UUID  `json:"driver_id" gorm:"column:driver_id"`
	Amount         int64      `json:"amount" gorm:"column:amount"`
	ReceivedAmount *int64     `json:"received_amount,omitempty" gorm:"column:received_amount"`
	Method         string     `json:"method" gorm:"column:method"`
	Reference      string     `json:"reference" gorm:"column:reference"`
	Status         string     `json:"status" gorm:"column:status"`
	AdminNote      *string    `json:"admin_note,omitempty" gorm:"column:admin_note"`
	ConfirmedAt    *time.Time `json:"confirmed_at,omitempty" gorm:"column:confirmed_at"`
	CreatedAt      time.Time  `json:"created_at" gorm:"column:created_at"`
	DriverName     string     `json:"driver_name,omitempty" gorm:"column:driver_name"`
	DriverPhone    string     `json:"driver_phone,omitempty" gorm:"column:driver_phone"`
}

type CreateCashDepositRequest struct {
	Amount    int64  `json:"amount" validate:"required,min=100"`
	Method    string `json:"method" validate:"required,oneof=bkash nagad rocket bank agent_hub"`
	Reference string `json:"reference" validate:"max=120"`
}

type ConfirmCashDepositRequest struct {
	ReceivedAmount int64  `json:"received_amount"`
	Note           string `json:"note" validate:"max=500"`
}

type RejectCashDepositRequest struct {
	Note string `json:"note" validate:"required,min=2,max=500"`
}

// RiderCashService is satisfied by *logisticsService; the handler type-asserts to it so the
// LogisticsService interface (and its mocks) stay untouched.
type RiderCashService interface {
	GetRiderCashStatusFor(ctx context.Context, driverID uuid.UUID) RiderCashStatus
	CreateCashDeposit(ctx context.Context, driverID uuid.UUID, req CreateCashDepositRequest) (*CashDepositRequest, error)
	CancelCashDeposit(ctx context.Context, driverID, id uuid.UUID) error
	ListCashDeposits(ctx context.Context, driverID uuid.UUID, limit int) ([]CashDepositRequest, error)
	AdminListCashDeposits(ctx context.Context, status string, limit int) ([]CashDepositRequest, error)
	AdminConfirmCashDeposit(ctx context.Context, adminID, id uuid.UUID, received int64, note string) (*CashDepositRequest, error)
	AdminRejectCashDeposit(ctx context.Context, adminID, id uuid.UUID, note string) error
}

func (s *logisticsService) GetRiderCashStatusFor(ctx context.Context, driverID uuid.UUID) RiderCashStatus {
	return GetRiderCashStatus(ctx, s.db, driverID)
}

func (s *logisticsService) CreateCashDeposit(ctx context.Context, driverID uuid.UUID, req CreateCashDepositRequest) (*CashDepositRequest, error) {
	ref := strings.TrimSpace(req.Reference)
	if req.Method != "agent_hub" {
		if len(ref) < 3 {
			return nil, newRideError(http.StatusUnprocessableEntity, "রেফারেন্স বা TrxID নম্বর দেওয়া আবশ্যক", "Transaction reference or TrxID is required (min 3 characters)")
		}
	} else if ref == "" {
		ref = fmt.Sprintf("HUB-%d-%s", time.Now().Unix()%1000000, strings.ToUpper(uuid.New().String()[:6]))
	}

	held := finance.RiderCashHeld(ctx, s.db, driverID)
	if held <= 0 {
		return nil, newRideError(http.StatusConflict, "আপনার হাতে জমা দেওয়ার মতো নগদ টাকা নেই", "You have no cash in hand to deposit")
	}
	if req.Amount > held {
		return nil, newRideError(http.StatusUnprocessableEntity, "জমার পরিমাণ আপনার হাতের নগদ টাকার বেশি হতে পারে না", "Deposit amount cannot exceed your cash in hand")
	}
	var out CashDepositRequest
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Serialise a rider's own requests so the pending cap cannot be raced past.
		if err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtext(?))`, "cash_deposit:"+driverID.String()).Error; err != nil {
			return err
		}
		var pending int64
		if err := tx.Raw(`SELECT COUNT(*) FROM rider_cash_deposit_requests WHERE driver_id = ? AND status = 'pending'`, driverID).Scan(&pending).Error; err != nil {
			return err
		}
		if pending >= maxPendingDepositReqs {
			return newRideError(http.StatusConflict, "আপনার একাধিক জমার অনুরোধ অনুমোদনের অপেক্ষায় আছে", "You already have several deposit requests awaiting confirmation")
		}
		return tx.Raw(`
			INSERT INTO rider_cash_deposit_requests (driver_id, amount, method, reference)
			VALUES (?, ?, ?, ?)
			RETURNING id, driver_id, amount, received_amount, method, reference, status, admin_note, confirmed_at, created_at`,
			driverID, req.Amount, req.Method, ref).Scan(&out).Error
	})
	if err != nil {
		if isUniqueViolation(err) {
			return nil, newRideError(http.StatusConflict, "এই রেফারেন্স দিয়ে আগেই জমার অনুরোধ করা হয়েছে", "A deposit request with this reference already exists")
		}
		var re *rideError
		if errors.As(err, &re) {
			return nil, err
		}
		return nil, err
	}
	return &out, nil
}

func (s *logisticsService) CancelCashDeposit(ctx context.Context, driverID, id uuid.UUID) error {
	res := s.db.WithContext(ctx).Exec(`
		UPDATE rider_cash_deposit_requests SET status = 'cancelled', updated_at = now()
		WHERE id = ? AND driver_id = ? AND status = 'pending'`, id, driverID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return newRideError(http.StatusConflict, "এই অনুরোধ আর বাতিল করা যাবে না", "This request can no longer be cancelled")
	}
	return nil
}

func (s *logisticsService) ListCashDeposits(ctx context.Context, driverID uuid.UUID, limit int) ([]CashDepositRequest, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	out := []CashDepositRequest{}
	err := s.db.WithContext(ctx).Raw(`
		SELECT id, driver_id, amount, received_amount, method, reference, status, admin_note, confirmed_at, created_at
		FROM rider_cash_deposit_requests WHERE driver_id = ? ORDER BY created_at DESC LIMIT ?`, driverID, limit).Scan(&out).Error
	return out, err
}

func (s *logisticsService) AdminListCashDeposits(ctx context.Context, status string, limit int) ([]CashDepositRequest, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	out := []CashDepositRequest{}
	q := `
		SELECT r.id, r.driver_id, r.amount, r.received_amount, r.method, r.reference, r.status, r.admin_note,
		       r.confirmed_at, r.created_at,
		       COALESCE(u.full_name, '') AS driver_name, COALESCE(u.phone, '') AS driver_phone
		FROM rider_cash_deposit_requests r
		JOIN drivers d ON d.id = r.driver_id
		LEFT JOIN users u ON u.id = d.user_id`
	args := []interface{}{}
	if status != "" {
		q += ` WHERE r.status = ?`
		args = append(args, status)
	}
	q += ` ORDER BY r.created_at DESC LIMIT ?`
	args = append(args, limit)
	err := s.db.WithContext(ctx).Raw(q, args...).Scan(&out).Error
	return out, err
}

// AdminConfirmCashDeposit books the cash the admin actually received. Idempotent: a request can
// only be confirmed once (row lock + status check), and the journal entry is keyed on the request id.
func (s *logisticsService) AdminConfirmCashDeposit(ctx context.Context, adminID, id uuid.UUID, received int64, note string) (*CashDepositRequest, error) {
	var out CashDepositRequest
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var req CashDepositRequest
		if err := tx.Raw(`
			SELECT id, driver_id, amount, received_amount, method, reference, status, admin_note, confirmed_at, created_at
			FROM rider_cash_deposit_requests WHERE id = ? FOR UPDATE`, id).Scan(&req).Error; err != nil {
			return err
		}
		if req.ID == uuid.Nil {
			return newRideError(http.StatusNotFound, "অনুরোধ পাওয়া যায়নি", "Deposit request not found")
		}
		if req.Status != "pending" {
			return newRideError(http.StatusConflict, "এই অনুরোধ ইতিমধ্যে প্রক্রিয়া করা হয়েছে", "This request has already been processed")
		}
		amt := received
		if amt <= 0 {
			amt = req.Amount
		}
		// Lock the legacy cash row so concurrent settlements/deposits cannot overdraw it.
		var held int64
		if err := tx.Raw(`SELECT COALESCE(collected_cash,0)::bigint FROM rider_cash_limits WHERE rider_id = ? FOR UPDATE`, req.DriverID).Scan(&held).Error; err != nil {
			return err
		}
		if amt > held {
			return newRideError(http.StatusConflict, "গ্রহণ করা পরিমাণ রাইডারের হাতের নগদ টাকার বেশি", "Received amount exceeds the rider's cash in hand")
		}
		if _, err := finance.RecordRiderCashDeposit(ctx, tx, req.DriverID, amt, "req:"+req.ID.String()); err != nil {
			return err
		}
		limit := effectiveCashLimit(ctx, tx, req.DriverID)
		if err := tx.Exec(`
			UPDATE rider_cash_limits
			SET collected_cash = collected_cash - ?, is_blocked = (collected_cash - ?) >= ?,
			    last_deposit_at = now(), updated_at = now()
			WHERE rider_id = ?`, amt, amt, limit, req.DriverID).Error; err != nil {
			return err
		}
		if err := tx.Raw(`
			UPDATE rider_cash_deposit_requests
			SET status = 'confirmed', received_amount = ?, admin_note = NULLIF(?, ''), confirmed_by = ?,
			    confirmed_at = now(), updated_at = now()
			WHERE id = ?
			RETURNING id, driver_id, amount, received_amount, method, reference, status, admin_note, confirmed_at, created_at`,
			amt, note, adminID, req.ID).Scan(&out).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *logisticsService) AdminRejectCashDeposit(ctx context.Context, adminID, id uuid.UUID, note string) error {
	res := s.db.WithContext(ctx).Exec(`
		UPDATE rider_cash_deposit_requests
		SET status = 'rejected', admin_note = ?, confirmed_by = ?, confirmed_at = now(), updated_at = now()
		WHERE id = ? AND status = 'pending'`, note, adminID, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return newRideError(http.StatusConflict, "এই অনুরোধ ইতিমধ্যে প্রক্রিয়া করা হয়েছে বা পাওয়া যায়নি", "Request already processed or not found")
	}
	return nil
}

// ── Handlers ─────────────────────────────────────────────────────────

func (h *LogisticsHandler) cashService(w http.ResponseWriter) (RiderCashService, bool) {
	cs, ok := h.service.(RiderCashService)
	if !ok {
		response.Error(w, http.StatusNotImplemented, "Cash service unavailable")
	}
	return cs, ok
}

func (h *LogisticsHandler) riderForRequest(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return uuid.Nil, false
	}
	driver, err := h.service.GetDriverByUserID(r.Context(), userID)
	if err != nil || driver == nil {
		response.Error(w, http.StatusNotFound, "Driver profile not found")
		return uuid.Nil, false
	}
	return driver.ID, true
}

func cashErrStatus(w http.ResponseWriter, err error) {
	response.Error(w, statusFromError(err, http.StatusInternalServerError), err.Error())
}

func (h *LogisticsHandler) GetCashStatus(w http.ResponseWriter, r *http.Request) {
	cs, ok := h.cashService(w)
	if !ok {
		return
	}
	driverID, ok := h.riderForRequest(w, r)
	if !ok {
		return
	}
	response.Success(w, http.StatusOK, "Cash status", cs.GetRiderCashStatusFor(r.Context(), driverID))
}

func (h *LogisticsHandler) CreateCashDepositRequest(w http.ResponseWriter, r *http.Request) {
	cs, ok := h.cashService(w)
	if !ok {
		return
	}
	driverID, ok := h.riderForRequest(w, r)
	if !ok {
		return
	}
	var req CreateCashDepositRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	out, err := cs.CreateCashDeposit(r.Context(), driverID, req)
	if err != nil {
		cashErrStatus(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Deposit request submitted", out)
}

func (h *LogisticsHandler) CancelCashDepositRequest(w http.ResponseWriter, r *http.Request) {
	cs, ok := h.cashService(w)
	if !ok {
		return
	}
	driverID, ok := h.riderForRequest(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid id")
		return
	}
	if err := cs.CancelCashDeposit(r.Context(), driverID, id); err != nil {
		cashErrStatus(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Deposit request cancelled", nil)
}

func (h *LogisticsHandler) ListMyCashDeposits(w http.ResponseWriter, r *http.Request) {
	cs, ok := h.cashService(w)
	if !ok {
		return
	}
	driverID, ok := h.riderForRequest(w, r)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	out, err := cs.ListCashDeposits(r.Context(), driverID, limit)
	if err != nil {
		cashErrStatus(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Deposit requests", out)
}

func (h *LogisticsHandler) AdminListCashDeposits(w http.ResponseWriter, r *http.Request) {
	cs, ok := h.cashService(w)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	out, err := cs.AdminListCashDeposits(r.Context(), r.URL.Query().Get("status"), limit)
	if err != nil {
		cashErrStatus(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Deposit requests", out)
}

func (h *LogisticsHandler) AdminConfirmCashDeposit(w http.ResponseWriter, r *http.Request) {
	cs, ok := h.cashService(w)
	if !ok {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid id")
		return
	}
	var req ConfirmCashDepositRequest
	if r.ContentLength != 0 {
		if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
			response.Error(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
	}
	out, err := cs.AdminConfirmCashDeposit(r.Context(), middleware.GetUserID(r), id, req.ReceivedAmount, req.Note)
	if err != nil {
		cashErrStatus(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Deposit confirmed", out)
}

func (h *LogisticsHandler) AdminRejectCashDeposit(w http.ResponseWriter, r *http.Request) {
	cs, ok := h.cashService(w)
	if !ok {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid id")
		return
	}
	var req RejectCashDepositRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err := cs.AdminRejectCashDeposit(r.Context(), middleware.GetUserID(r), id, req.Note); err != nil {
		cashErrStatus(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Deposit rejected", nil)
}
