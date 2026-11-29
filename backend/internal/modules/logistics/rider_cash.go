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
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"github.com/kazi/delivery-platform/internal/payment/bkash"
	"github.com/kazi/delivery-platform/internal/payment/sslcommerz"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	defaultRiderCashLimit int64 = 300000 // ৳3,000 in paisa
	// rider_cash_limits.max_cash_limit defaults to this when no admin override was ever set.
	legacyDefaultCashLimit int64 = 500000
	cashWarnPercent              = 80
	maxPendingDepositReqs        = 3

	// Instant gateway cash-deposit (bKash/SSLCommerz) — parallel to the manual deposit-request
	// flow above, see InitiateCashDepositPayment/ConfirmCashDepositPayment below.
	cashDepositRefPrefix        = "CASHDEP-"
	cashDepositIntentTTL        = 2 * time.Hour
	maxPendingCashDepositIntent = 3
	cashDepositConfirmedByHook  = "gateway-webhook"
)

var (
	ErrInvalidCashDepositMethod   = errors.New("Unsupported payment method")
	ErrTooManyPendingCashDeposits = errors.New("Too many pending gateway deposits, complete them first")
	ErrCashDepositIntentNotFound  = errors.New("Deposit intent not found")
	ErrCashDepositAmountMismatch  = errors.New("Paid amount does not match the deposit request")
	ErrCashDepositNotPending      = errors.New("This deposit request is no longer pending")
)

var allowedCashDepositMethods = map[string]bool{"bkash": true, "sslcommerz": true}

// RiderCashStatus is how much platform cash a rider holds versus the allowed limit.
type RiderCashStatus struct {
	CashHeld      int64  `json:"cash_held"`
	CashLimit     int64  `json:"cash_limit"`
	CashRemaining int64  `json:"cash_remaining"`
	CashUsedPct   int    `json:"cash_used_pct"`
	CashLevel     string `json:"cash_level"` // ok | warning | blocked
}

// cashLimitSQL is the SQL twin of effectiveCashLimit for the rider_cash_limits row aliased `rcl`:
// a real per-rider override wins, then the finance.rider_cash_limit setting, then ৳3,000.
func cashLimitSQL(ctx context.Context, db *gorm.DB) string {
	fallback := defaultRiderCashLimit
	if n, ok := readSettingInt(ctx, db, "finance.rider_cash_limit"); ok {
		fallback = n
	}
	return fmt.Sprintf("COALESCE(NULLIF(NULLIF(rcl.max_cash_limit, 0), %d), %d)::bigint", legacyDefaultCashLimit, fallback)
}

// depositRowsSQL lists both rider-submitted deposit requests and instant app payments
// (bKash/SSLCommerz) that already cleared, so admins see every taka that came in.
const depositRowsSQL = `
	SELECT r.id, r.driver_id, r.amount, r.received_amount, r.method, r.reference, r.status, r.admin_note,
	       r.confirmed_at, r.created_at, r.confirmed_by, 'request'::text AS source
	FROM rider_cash_deposit_requests r
	UNION ALL
	SELECT i.id, i.driver_id, i.amount, i.amount, i.method, COALESCE(i.gateway_txn_id, i.payment_ref), 'confirmed',
	       NULL::text, i.completed_at, i.created_at, NULL::uuid, 'gateway'::text
	FROM rider_cash_deposit_intents i
	WHERE i.status = 'completed'`

func depositSelectSQL(limitSQL string) string {
	return `
		SELECT r.id, r.driver_id, r.amount, r.received_amount, r.method, r.reference, r.status, r.admin_note,
		       r.confirmed_at, r.created_at, r.source,
		       COALESCE(u.full_name, '') AS driver_name, COALESCE(u.phone, '') AS driver_phone,
		       COALESCE(rcl.collected_cash, 0)::bigint AS cash_held,
		       (COALESCE(rcl.collected_cash, 0) >= ` + limitSQL + `) AS is_blocked,
		       ` + limitSQL + ` AS cash_limit,
		       COALESCE(cu.full_name, '') AS confirmed_by_name
		FROM (` + depositRowsSQL + `) r
		JOIN drivers d ON d.id = r.driver_id
		LEFT JOIN users u ON u.id = d.user_id
		LEFT JOIN rider_cash_limits rcl ON rcl.rider_id = r.driver_id
		LEFT JOIN users cu ON cu.id = r.confirmed_by`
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
	ID              uuid.UUID  `json:"id" gorm:"column:id"`
	DriverID        uuid.UUID  `json:"driver_id" gorm:"column:driver_id"`
	Amount          int64      `json:"amount" gorm:"column:amount"`
	ReceivedAmount  *int64     `json:"received_amount,omitempty" gorm:"column:received_amount"`
	Method          string     `json:"method" gorm:"column:method"`
	Reference       string     `json:"reference" gorm:"column:reference"`
	Status          string     `json:"status" gorm:"column:status"`
	AdminNote       *string    `json:"admin_note,omitempty" gorm:"column:admin_note"`
	ConfirmedAt     *time.Time `json:"confirmed_at,omitempty" gorm:"column:confirmed_at"`
	CreatedAt       time.Time  `json:"created_at" gorm:"column:created_at"`
	DriverName      string     `json:"driver_name,omitempty" gorm:"column:driver_name"`
	DriverPhone     string     `json:"driver_phone,omitempty" gorm:"column:driver_phone"`
	CashHeld        int64      `json:"cash_held" gorm:"column:cash_held"`
	IsBlocked       bool       `json:"is_blocked" gorm:"column:is_blocked"`
	CashLimit       int64      `json:"cash_limit" gorm:"column:cash_limit"`
	ConfirmedByName string     `json:"confirmed_by_name,omitempty" gorm:"column:confirmed_by_name"`
	// Source is "request" (rider submitted, admin confirms) or "gateway" (paid instantly in the app).
	Source string `json:"source,omitempty" gorm:"column:source"`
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

type AdminCashDepositFilter struct {
	Status   string
	Method   string
	Search   string
	DateFrom string
	DateTo   string
	Limit    int
}

type CashDepositSummary struct {
	PendingCount         int64            `json:"pending_count"`
	PendingAmount        int64            `json:"pending_amount"`
	TodayConfirmedCount  int64            `json:"today_confirmed_count"`
	TodayConfirmedAmount int64            `json:"today_confirmed_amount"`
	HighRiskRidersCount  int64            `json:"high_risk_riders_count"`
	TotalCollectedAmount int64            `json:"total_collected_amount"`
	MethodBreakdown      map[string]int64 `json:"method_breakdown"`
}

type ManualCashDepositRequest struct {
	DriverID  uuid.UUID `json:"driver_id" validate:"required"`
	Amount    int64     `json:"amount" validate:"required,min=100"`
	Reference string    `json:"reference" validate:"max=120"`
	Method    string    `json:"method" validate:"required,oneof=agent_hub bank bkash nagad rocket"`
	Note      string    `json:"note" validate:"max=500"`
}

type DriverCashSummaryItem struct {
	DriverID    uuid.UUID `json:"driver_id"`
	DriverName  string    `json:"driver_name"`
	DriverPhone string    `json:"driver_phone"`
	CashHeld    int64     `json:"cash_held"`
	CashLimit   int64     `json:"cash_limit"`
	IsBlocked   bool      `json:"is_blocked"`
}

// RiderCashService is satisfied by *logisticsService; the handler type-asserts to it so the
// LogisticsService interface (and its mocks) stay untouched.
type RiderCashService interface {
	GetRiderCashStatusFor(ctx context.Context, driverID uuid.UUID) RiderCashStatus
	CreateCashDeposit(ctx context.Context, driverID uuid.UUID, req CreateCashDepositRequest) (*CashDepositRequest, error)
	CancelCashDeposit(ctx context.Context, driverID, id uuid.UUID) error
	ListCashDeposits(ctx context.Context, driverID uuid.UUID, limit int) ([]CashDepositRequest, error)
	AdminListCashDeposits(ctx context.Context, filter AdminCashDepositFilter) ([]CashDepositRequest, error)
	AdminGetCashDepositSummary(ctx context.Context) (*CashDepositSummary, error)
	AdminCreateManualCashDeposit(ctx context.Context, adminID uuid.UUID, req ManualCashDepositRequest) (*CashDepositRequest, error)
	AdminSearchDriversForCash(ctx context.Context, query string) ([]DriverCashSummaryItem, error)
	AdminConfirmCashDeposit(ctx context.Context, adminID, id uuid.UUID, received int64, note string) (*CashDepositRequest, error)
	AdminRejectCashDeposit(ctx context.Context, adminID, id uuid.UUID, note string) error

	// Instant gateway cash deposit (bKash/SSLCommerz) — the rider pays their cash-in-hand debt
	// directly, no admin confirmation step. Parallel to the manual flow above.
	InitiateCashDepositPayment(ctx context.Context, driverID uuid.UUID, amount int64, method string) (*models.RiderCashDepositIntent, error)
	ConfirmCashDepositPayment(ctx context.Context, paymentRef string, paidAmount int64, gatewayTxnID, confirmedBy string) (bool, error)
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

func (s *logisticsService) AdminListCashDeposits(ctx context.Context, filter AdminCashDepositFilter) ([]CashDepositRequest, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	out := []CashDepositRequest{}
	q := depositSelectSQL(cashLimitSQL(ctx, s.db))

	conditions := []string{}
	args := []interface{}{}

	if filter.Status != "" && filter.Status != "all" {
		conditions = append(conditions, "r.status = ?")
		args = append(args, filter.Status)
	}
	if filter.Method != "" && filter.Method != "all" {
		conditions = append(conditions, "r.method = ?")
		args = append(args, filter.Method)
	}
	if filter.Search != "" {
		sPattern := "%" + strings.ToLower(filter.Search) + "%"
		conditions = append(conditions, "(LOWER(u.full_name) LIKE ? OR u.phone LIKE ? OR LOWER(r.reference) LIKE ?)")
		args = append(args, sPattern, "%"+filter.Search+"%", sPattern)
	}
	if filter.DateFrom != "" {
		conditions = append(conditions, "r.created_at >= ?")
		args = append(args, filter.DateFrom)
	}
	if filter.DateTo != "" {
		conditions = append(conditions, "r.created_at <= ?")
		args = append(args, filter.DateTo)
	}

	if len(conditions) > 0 {
		q += " WHERE " + strings.Join(conditions, " AND ")
	}

	q += ` ORDER BY r.created_at DESC LIMIT ?`
	args = append(args, limit)
	err := s.db.WithContext(ctx).Raw(q, args...).Scan(&out).Error
	return out, err
}

func (s *logisticsService) AdminGetCashDepositSummary(ctx context.Context) (*CashDepositSummary, error) {
	sum := &CashDepositSummary{
		MethodBreakdown: make(map[string]int64),
	}

	type statRow struct {
		PendingCount         int64 `gorm:"column:pending_count"`
		PendingAmount        int64 `gorm:"column:pending_amount"`
		TodayConfirmedCount  int64 `gorm:"column:today_confirmed_count"`
		TodayConfirmedAmount int64 `gorm:"column:today_confirmed_amount"`
		TotalCollectedAmount int64 `gorm:"column:total_collected_amount"`
	}
	var r statRow
	if err := s.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) FILTER (WHERE status = 'pending') AS pending_count,
			COALESCE(SUM(amount) FILTER (WHERE status = 'pending'), 0) AS pending_amount,
			COUNT(*) FILTER (WHERE status = 'confirmed' AND confirmed_at >= CURRENT_DATE) AS today_confirmed_count,
			COALESCE(SUM(COALESCE(received_amount, amount)) FILTER (WHERE status = 'confirmed' AND confirmed_at >= CURRENT_DATE), 0) AS today_confirmed_amount,
			COALESCE(SUM(COALESCE(received_amount, amount)) FILTER (WHERE status = 'confirmed'), 0) AS total_collected_amount
		FROM (` + depositRowsSQL + `) r
	`).Scan(&r).Error; err != nil {
		return nil, err
	}

	sum.PendingCount = r.PendingCount
	sum.PendingAmount = r.PendingAmount
	sum.TodayConfirmedCount = r.TodayConfirmedCount
	sum.TodayConfirmedAmount = r.TodayConfirmedAmount
	sum.TotalCollectedAmount = r.TotalCollectedAmount

	// High risk riders: holding at least 80% of their own effective cash limit
	if err := s.db.WithContext(ctx).Raw(fmt.Sprintf(`
		SELECT COUNT(*) FROM rider_cash_limits rcl
		WHERE rcl.collected_cash > 0 AND rcl.collected_cash * 100 >= %s * %d`, cashLimitSQL(ctx, s.db), cashWarnPercent),
	).Scan(&sum.HighRiskRidersCount).Error; err != nil {
		return nil, err
	}

	// Method breakdown (confirmed deposits)
	var methodRows []struct {
		Method string `gorm:"column:method"`
		Total  int64  `gorm:"column:total"`
	}
	if err := s.db.WithContext(ctx).Raw(`
		SELECT method, COALESCE(SUM(COALESCE(received_amount, amount)), 0) AS total
		FROM (` + depositRowsSQL + `) r
		WHERE status = 'confirmed'
		GROUP BY method
	`).Scan(&methodRows).Error; err != nil {
		return nil, err
	}
	for _, mr := range methodRows {
		sum.MethodBreakdown[mr.Method] = mr.Total
	}

	return sum, nil
}

func (s *logisticsService) AdminCreateManualCashDeposit(ctx context.Context, adminID uuid.UUID, req ManualCashDepositRequest) (*CashDepositRequest, error) {
	var out CashDepositRequest
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var driver struct {
			ID     uuid.UUID
			Status string
		}
		if err := tx.Raw(`SELECT id, status FROM drivers WHERE id = ? AND deleted_at IS NULL FOR UPDATE`, req.DriverID).Scan(&driver).Error; err != nil {
			return err
		}
		if driver.ID == uuid.Nil {
			return newRideError(http.StatusNotFound, "রাইডার পাওয়া যায়নি", "Driver not found")
		}

		amt := req.Amount
		var held int64
		if err := tx.Raw(`SELECT COALESCE(collected_cash,0)::bigint FROM rider_cash_limits WHERE rider_id = ? FOR UPDATE`, req.DriverID).Scan(&held).Error; err != nil {
			return err
		}
		if held <= 0 {
			return newRideError(http.StatusConflict, "এই রাইডারের হাতে জমা দেওয়ার মতো কোনো নগদ টাকা নেই", "This rider holds no platform cash to deposit")
		}
		if amt > held {
			return newRideError(http.StatusConflict,
				fmt.Sprintf("জমার পরিমাণ রাইডারের হাতের নগদ টাকার (৳%.2f) বেশি", float64(held)/100),
				fmt.Sprintf("Amount is more than the rider's cash in hand (৳%.2f)", float64(held)/100))
		}
		method := req.Method
		if method == "" {
			method = "agent_hub"
		}
		ref := strings.TrimSpace(req.Reference)
		if ref == "" {
			ref = fmt.Sprintf("HUB-%d", time.Now().UnixMilli()%10000000)
		}

		depID := uuid.New()
		now := time.Now().UTC()
		note := strings.TrimSpace(req.Note)
		if note == "" {
			note = "অফিস ক্যাশ কাউন্টারে সরাসরি জমা"
		}

		if err := tx.Exec(`
			INSERT INTO rider_cash_deposit_requests
			(id, driver_id, amount, received_amount, method, reference, status, admin_note, confirmed_by, confirmed_at, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, 'confirmed', ?, ?, ?, ?, ?)`,
			depID, req.DriverID, amt, amt, method, ref, note, adminID, now, now, now,
		).Error; err != nil {
			return err
		}

		if _, err := finance.RecordRiderCashDeposit(ctx, tx, req.DriverID, amt, "manual:"+depID.String()); err != nil {
			return err
		}

		limit := effectiveCashLimit(ctx, tx, req.DriverID)
		if err := tx.Exec(`
			UPDATE rider_cash_limits
			SET collected_cash = collected_cash - ?,
			    is_blocked = (collected_cash - ?) >= ?,
			    last_deposit_at = ?, updated_at = ?
			WHERE rider_id = ?`,
			amt, amt, limit, now, now, req.DriverID,
		).Error; err != nil {
			return err
		}

		return tx.Raw(depositSelectSQL(cashLimitSQL(ctx, tx))+` WHERE r.id = ?`, depID).Scan(&out).Error
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *logisticsService) AdminSearchDriversForCash(ctx context.Context, query string) ([]DriverCashSummaryItem, error) {
	var out []DriverCashSummaryItem
	pattern := "%" + strings.ToLower(strings.TrimSpace(query)) + "%"
	lim := cashLimitSQL(ctx, s.db)
	q := `
		SELECT d.id AS driver_id,
		       COALESCE(u.full_name, 'Rider') AS driver_name,
		       COALESCE(u.phone, '') AS driver_phone,
		       COALESCE(rcl.collected_cash, 0)::bigint AS cash_held,
		       ` + lim + ` AS cash_limit,
		       (COALESCE(rcl.collected_cash, 0) >= ` + lim + `) AS is_blocked
		FROM drivers d
		JOIN users u ON u.id = d.user_id
		LEFT JOIN rider_cash_limits rcl ON rcl.rider_id = d.id
		WHERE d.deleted_at IS NULL`
	args := []interface{}{}
	if strings.TrimSpace(query) != "" {
		q += ` AND (LOWER(u.full_name) LIKE ? OR u.phone LIKE ?)`
		args = append(args, pattern, "%"+strings.TrimSpace(query)+"%")
	}
	q += ` ORDER BY rcl.collected_cash DESC NULLS LAST, u.full_name ASC LIMIT 25`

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

// ── Instant gateway cash deposit (bKash/SSLCommerz) ───────────────────
// Mirrors internal/modules/wallet/topup.go's intent-then-confirm shape: a pending intent is
// created and (for bKash) immediately handed a gateway payment URL; the rider's cash-in-hand debt
// is only reduced once ConfirmCashDepositPayment verifies the payment, never by this call alone.

func (s *logisticsService) InitiateCashDepositPayment(ctx context.Context, driverID uuid.UUID, amount int64, method string) (*models.RiderCashDepositIntent, error) {
	method = strings.ToLower(strings.TrimSpace(method))
	if !allowedCashDepositMethods[method] {
		return nil, ErrInvalidCashDepositMethod
	}
	if amount <= 0 {
		return nil, newRideError(http.StatusUnprocessableEntity, "জমার পরিমাণ সঠিক নয়", "Invalid deposit amount")
	}
	held := finance.RiderCashHeld(ctx, s.db, driverID)
	if held <= 0 {
		return nil, newRideError(http.StatusConflict, "আপনার হাতে জমা দেওয়ার মতো নগদ টাকা নেই", "You have no cash in hand to deposit")
	}
	if amount > held {
		return nil, newRideError(http.StatusUnprocessableEntity, "জমার পরিমাণ আপনার হাতের নগদ টাকার বেশি হতে পারে না", "Deposit amount cannot exceed your cash in hand")
	}

	var pending int64
	if err := s.db.WithContext(ctx).Model(&models.RiderCashDepositIntent{}).
		Where("driver_id = ? AND status = ? AND expires_at > ?", driverID, models.CashDepositIntentStatusPending, time.Now()).
		Count(&pending).Error; err != nil {
		return nil, err
	}
	if pending >= maxPendingCashDepositIntent {
		return nil, ErrTooManyPendingCashDeposits
	}

	now := time.Now().UTC()
	intent := &models.RiderCashDepositIntent{
		ID:         uuid.New(),
		DriverID:   driverID,
		Amount:     amount,
		Method:     method,
		Status:     models.CashDepositIntentStatusPending,
		PaymentRef: cashDepositRefPrefix + uuid.New().String(),
		CreatedAt:  now,
		ExpiresAt:  now.Add(cashDepositIntentTTL),
	}
	if err := s.db.WithContext(ctx).Create(intent).Error; err != nil {
		return nil, err
	}

	var driverUser struct {
		UserID uuid.UUID
	}
	_ = s.db.WithContext(ctx).Raw(`SELECT user_id FROM drivers WHERE id = ?`, driverID).Scan(&driverUser)

	if method == "bkash" && s.bkashClient != nil {
		amountBDT := fmt.Sprintf("%.2f", float64(intent.Amount)/100.0)
		bkResp, err := s.bkashClient.CreatePayment(ctx, &bkash.CreatePaymentRequest{
			Amount:                amountBDT,
			MerchantInvoiceNumber: intent.PaymentRef,
			PayerReference:        driverUser.UserID.String(),
		})
		if err != nil {
			return nil, fmt.Errorf("bKash payment initiation failed: %w", err)
		}
		intent.GatewayURL = bkResp.BKashURL
		intent.PaymentID = bkResp.PaymentID
	}

	if method == "sslcommerz" && s.sslClient != nil {
		amountBDT := float64(intent.Amount) / 100.0
		tranID := fmt.Sprintf("KZ-CASHDEP-%d-%s", time.Now().Unix(), uuid.New().String()[:6])

		var u models.User
		_ = s.db.WithContext(ctx).First(&u, "id = ?", driverUser.UserID)
		name := "Rider"
		if u.FullName != "" {
			name = u.FullName
		}
		phone := "01700000000"
		if u.Phone != "" {
			phone = u.Phone
		}
		email := "rider@kaziapp.com"
		if u.Email != nil && *u.Email != "" {
			email = *u.Email
		}

		sslResp, err := s.sslClient.InitSession(ctx, &sslcommerz.InitSessionRequest{
			TotalAmount:     amountBDT,
			Currency:        "BDT",
			TranID:          tranID,
			CustomerName:    name,
			CustomerPhone:   phone,
			CustomerEmail:   email,
			ProductName:     "Rider Cash Deposit",
			ProductCategory: "Cash Deposit",
			ProductProfile:  "general",
			ValueA:          intent.PaymentRef,
			ValueB:          driverUser.UserID.String(),
		})
		if err != nil {
			return nil, fmt.Errorf("SSLCommerz payment initiation failed: %w", err)
		}
		intent.GatewayURL = sslResp.GatewayPageURL
		intent.PaymentID = tranID

		_ = s.db.WithContext(ctx).Create(&models.PaymentGatewayLog{
			OrderID:   intent.ID,
			Gateway:   "sslcommerz",
			PaymentID: tranID,
			Amount:    intent.Amount,
			Status:    "initiated",
			CreatedAt: time.Now().UTC(),
		})
	}

	return intent, nil
}

// ConfirmCashDepositPayment credits (reduces) the rider's cash-in-hand debt exactly once for a
// verified payment. Callers must have verified the payment (gateway validation) first. The bool
// return reports whether this call actually moved money (false on an already-completed intent —
// not an error, since gateway webhooks can retry).
func (s *logisticsService) ConfirmCashDepositPayment(ctx context.Context, paymentRef string, paidAmount int64, gatewayTxnID, confirmedBy string) (bool, error) {
	paymentRef = strings.TrimSpace(paymentRef)
	if paymentRef == "" {
		return false, errors.New("payment reference is required")
	}

	credited := false
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var intent models.RiderCashDepositIntent
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("payment_ref = ?", paymentRef).First(&intent).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrCashDepositIntentNotFound
			}
			return err
		}
		if intent.Status == models.CashDepositIntentStatusCompleted {
			return nil
		}
		if intent.Status != models.CashDepositIntentStatusPending {
			return ErrCashDepositNotPending
		}
		if paidAmount != intent.Amount {
			return ErrCashDepositAmountMismatch
		}

		// finance.RecordRiderCashDeposit is idempotent on this ref (IdempotencyKey:
		// "rider_deposit:"+ref), so a retried webhook after this transaction partially lands is
		// still safe even if the intent-status update below somehow raced.
		if _, err := finance.RecordRiderCashDeposit(ctx, tx, intent.DriverID, intent.Amount, intent.PaymentRef); err != nil {
			return err
		}

		limit := effectiveCashLimit(ctx, tx, intent.DriverID)
		if err := tx.Exec(`
			UPDATE rider_cash_limits
			SET collected_cash = GREATEST(0, collected_cash - ?),
			    is_blocked = GREATEST(0, collected_cash - ?) >= ?,
			    last_deposit_at = now(), updated_at = now()
			WHERE rider_id = ?`,
			intent.Amount, intent.Amount, limit, intent.DriverID,
		).Error; err != nil {
			return err
		}

		completedAt := time.Now().UTC()
		if err := tx.Model(&models.RiderCashDepositIntent{}).Where("id = ?", intent.ID).Updates(map[string]interface{}{
			"status":         models.CashDepositIntentStatusCompleted,
			"gateway_txn_id": gatewayTxnID,
			"confirmed_by":   confirmedBy,
			"completed_at":   completedAt,
		}).Error; err != nil {
			return err
		}
		credited = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return credited, nil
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
	filter := AdminCashDepositFilter{
		Status:   r.URL.Query().Get("status"),
		Method:   r.URL.Query().Get("method"),
		Search:   strings.TrimSpace(r.URL.Query().Get("search")),
		DateFrom: strings.TrimSpace(r.URL.Query().Get("date_from")),
		DateTo:   strings.TrimSpace(r.URL.Query().Get("date_to")),
		Limit:    limit,
	}
	out, err := cs.AdminListCashDeposits(r.Context(), filter)
	if err != nil {
		cashErrStatus(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Deposit requests", out)
}

func (h *LogisticsHandler) AdminGetCashDepositSummary(w http.ResponseWriter, r *http.Request) {
	cs, ok := h.cashService(w)
	if !ok {
		return
	}
	sum, err := cs.AdminGetCashDepositSummary(r.Context())
	if err != nil {
		cashErrStatus(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Cash deposit summary", sum)
}

func (h *LogisticsHandler) AdminCreateManualCashDeposit(w http.ResponseWriter, r *http.Request) {
	cs, ok := h.cashService(w)
	if !ok {
		return
	}
	var req ManualCashDepositRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	out, err := cs.AdminCreateManualCashDeposit(r.Context(), middleware.GetUserID(r), req)
	if err != nil {
		cashErrStatus(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Manual cash deposit recorded successfully", out)
}

func (h *LogisticsHandler) AdminSearchDriversForCash(w http.ResponseWriter, r *http.Request) {
	cs, ok := h.cashService(w)
	if !ok {
		return
	}
	q := r.URL.Query().Get("q")
	out, err := cs.AdminSearchDriversForCash(r.Context(), q)
	if err != nil {
		cashErrStatus(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Drivers for cash deposit", out)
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

// PayCashDeposit implements POST /drivers/cash/deposits/pay — the rider pays their cash-in-hand
// debt directly via bKash/SSLCommerz. Returns the gateway redirect data the frontend needs.
func (h *LogisticsHandler) PayCashDeposit(w http.ResponseWriter, r *http.Request) {
	cs, ok := h.cashService(w)
	if !ok {
		return
	}
	driverID, ok := h.riderForRequest(w, r)
	if !ok {
		return
	}
	var req struct {
		Amount float64 `json:"amount" validate:"required,min=1"`
		Method string  `json:"method" validate:"required,oneof=bkash sslcommerz"`
	}
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	amountPaisa := int64(req.Amount * 100)
	out, err := cs.InitiateCashDepositPayment(r.Context(), driverID, amountPaisa, req.Method)
	if err != nil {
		cashErrStatus(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Cash deposit payment initiated", out)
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
