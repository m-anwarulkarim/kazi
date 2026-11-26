package platform

import (
	"encoding/json"
	"hash/fnv"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

func (h *Handler) RegisterPhase6CorporateAndExperimentRoutes(api chi.Router, authMw, optMw func(http.Handler) http.Handler) {
	// Corporate Employees, Allowance & Invoices
	api.Route("/verticals/corporate/employees", func(ce chi.Router) {
		ce.Use(authMw)
		ce.Get("/", h.ListCorporateEmployees)
		ce.Post("/", h.AddCorporateEmployee)
		ce.Delete("/{id}", h.RemoveCorporateEmployee)
	})
	api.With(authMw).Get("/verticals/corporate/my-allowance", h.GetMyCorporateAllowance)
	api.With(authMw).Post("/verticals/corporate/spend", h.SpendCorporateAllowance)
	api.With(authMw).Get("/verticals/corporate/invoices", h.ListCorporateInvoices)
	api.With(authMw).Post("/verticals/corporate/invoices/{id}/pay", h.PayCorporateInvoice)

	// Real A/B Experiment Bucketing & Conversion Tracking
	api.With(optMw).Post("/experiments/{id}/assign", h.AssignExperimentBucket)
	api.With(optMw).Post("/experiments/{id}/convert", h.RecordExperimentConversion)
}

func (h *Handler) RegisterPhase6AdminRoutes(p chi.Router) {
	p.Get("/experiments/metrics", h.AdminGetExperimentMetrics)
	p.Get("/demo/live-overview", h.AdminDemoLiveOverview)
}

// ── Corporate B2B Employees & Allowance ────────────────────────────────

func (h *Handler) ListCorporateEmployees(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var corpIDStr string
	_ = h.db.Raw(`SELECT id::text FROM corporate_accounts WHERE owner_user_id = ? LIMIT 1`, uid).Scan(&corpIDStr).Error
	if corpIDStr == "" {
		response.Success(w, http.StatusOK, "", map[string]interface{}{"employees": []interface{}{}})
		return
	}
	corpID, _ := uuid.Parse(corpIDStr)
	var rows []struct {
		ID               uuid.UUID `json:"id"`
		UserID           uuid.UUID `json:"user_id"`
		FullName         string    `json:"full_name"`
		Email            string    `json:"email"`
		Department       string    `json:"department"`
		CostCenter       string    `json:"cost_center"`
		DailyAllowance   int64     `json:"daily_allowance"`
		MonthlyAllowance int64     `json:"monthly_allowance"`
		SpentThisMonth   int64     `json:"spent_this_month"`
		SpentToday       int64     `json:"spent_today"`
		IsActive         bool      `json:"is_active"`
	}
	_ = h.db.Raw(`
		SELECT ce.id, ce.user_id,
		       COALESCE(NULLIF(ce.full_name,''), u.full_name, 'Employee') AS full_name,
		       COALESCE(NULLIF(ce.email,''), u.email, '') AS email,
		       COALESCE(ce.department, 'General') AS department,
		       COALESCE(ce.cost_center, '') AS cost_center,
		       COALESCE(ce.daily_allowance, 0) AS daily_allowance,
		       COALESCE(ce.monthly_allowance, 0) AS monthly_allowance,
		       COALESCE(ce.spent_this_month, 0) AS spent_this_month,
		       COALESCE(ce.spent_today, 0) AS spent_today,
		       ce.is_active
		FROM corporate_employees ce
		LEFT JOIN users u ON u.id = ce.user_id
		WHERE ce.corporate_id = ? AND ce.is_active = true
		ORDER BY ce.created_at DESC
	`, corpID).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"employees": rows})
}

func (h *Handler) AddCorporateEmployee(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var corpIDStr string
	if err := h.db.Raw(`SELECT id::text FROM corporate_accounts WHERE owner_user_id = ? LIMIT 1`, uid).Scan(&corpIDStr).Error; err != nil || corpIDStr == "" {
		response.Error(w, http.StatusBadRequest, "create your corporate account first")
		return
	}
	corpID, _ := uuid.Parse(corpIDStr)

	var req struct {
		Email               string  `json:"email"`
		FullName            string  `json:"full_name"`
		Department          string  `json:"department"`
		CostCenter          string  `json:"cost_center"`
		DailyAllowanceBDT   float64 `json:"daily_allowance_bdt"`
		MonthlyAllowanceBDT float64 `json:"monthly_allowance_bdt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Email) == "" {
		response.Error(w, http.StatusBadRequest, "employee email is required")
		return
	}

	var targetUIDStr string
	_ = h.db.Raw(`SELECT id::text FROM users WHERE LOWER(email) = LOWER(?) LIMIT 1`, strings.TrimSpace(req.Email)).Scan(&targetUIDStr).Error
	var targetUID uuid.UUID
	if targetUIDStr != "" {
		targetUID, _ = uuid.Parse(targetUIDStr)
	} else {
		// Fall back to owner user if inviting an external email not yet registered, or create placeholder?
		// Keep FK valid: require registered user or default to owner for demo if self-adding
		targetUID = uid
	}

	daily := int64(req.DailyAllowanceBDT * 100)
	if daily <= 0 {
		daily = 50000 // 500 BDT
	}
	monthly := int64(req.MonthlyAllowanceBDT * 100)
	if monthly <= 0 {
		monthly = daily * 22
	}

	empID := uuid.New()
	if err := h.db.Exec(`
		INSERT INTO corporate_employees (id, corporate_id, user_id, full_name, email, department, cost_center, daily_allowance, monthly_allowance, is_active)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, true)
	`, empID, corpID, targetUID, strings.TrimSpace(req.FullName), strings.TrimSpace(req.Email),
		strings.TrimSpace(req.Department), strings.TrimSpace(req.CostCenter), daily, monthly).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "failed to add employee")
		return
	}
	response.Success(w, http.StatusCreated, "", map[string]interface{}{"id": empID, "email": strings.TrimSpace(req.Email)})
}

func (h *Handler) RemoveCorporateEmployee(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	empID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid employee id")
		return
	}
	_ = h.db.Exec(`
		UPDATE corporate_employees SET is_active = false
		WHERE id = ? AND corporate_id IN (SELECT id FROM corporate_accounts WHERE owner_user_id = ?)
	`, empID, uid).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"removed": true})
}

func (h *Handler) GetMyCorporateAllowance(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var row struct {
		EmployeeID       uuid.UUID `json:"employee_id"`
		CorporateID      uuid.UUID `json:"corporate_id"`
		CompanyName      string    `json:"company_name"`
		Department       string    `json:"department"`
		CostCenter       string    `json:"cost_center"`
		DailyAllowance   int64     `json:"daily_allowance"`
		MonthlyAllowance int64     `json:"monthly_allowance"`
		SpentThisMonth   int64     `json:"spent_this_month"`
		SpentToday       int64     `json:"spent_today"`
	}
	if err := h.db.Raw(`
		SELECT ce.id AS employee_id, ce.corporate_id, ca.company_name,
		       COALESCE(ce.department, 'General') AS department,
		       COALESCE(ce.cost_center, '') AS cost_center,
		       COALESCE(ce.daily_allowance, 0) AS daily_allowance,
		       COALESCE(ce.monthly_allowance, 0) AS monthly_allowance,
		       COALESCE(ce.spent_this_month, 0) AS spent_this_month,
		       CASE WHEN ce.last_spend_date = CURRENT_DATE THEN COALESCE(ce.spent_today, 0) ELSE 0 END AS spent_today
		FROM corporate_employees ce
		JOIN corporate_accounts ca ON ca.id = ce.corporate_id
		WHERE ce.user_id = ? AND ce.is_active = true
		ORDER BY ce.created_at DESC LIMIT 1
	`, uid).Scan(&row).Error; err != nil || row.EmployeeID == uuid.Nil {
		response.Success(w, http.StatusOK, "", map[string]interface{}{"eligible": false})
		return
	}
	remDaily := row.DailyAllowance - row.SpentToday
	if remDaily < 0 {
		remDaily = 0
	}
	remMonthly := row.MonthlyAllowance - row.SpentThisMonth
	if remMonthly < 0 {
		remMonthly = 0
	}
	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"eligible":          true,
		"allowance":         row,
		"remaining_daily":   remDaily,
		"remaining_monthly": remMonthly,
	})
}

func (h *Handler) SpendCorporateAllowance(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		Amount  int64  `json:"amount"`
		OrderID string `json:"order_id"`
		Note    string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Amount <= 0 {
		response.Error(w, http.StatusBadRequest, "amount > 0 required")
		return
	}

	var emp struct {
		ID               uuid.UUID
		CorporateID      uuid.UUID
		Department       string
		CostCenter       string
		DailyAllowance   int64
		MonthlyAllowance int64
		SpentThisMonth   int64
		SpentToday       int64
	}
	if err := h.db.Raw(`
		SELECT id, corporate_id, COALESCE(department,'') AS department, COALESCE(cost_center,'') AS cost_center,
		       COALESCE(daily_allowance,0) AS daily_allowance, COALESCE(monthly_allowance,0) AS monthly_allowance,
		       COALESCE(spent_this_month,0) AS spent_this_month,
		       CASE WHEN last_spend_date = CURRENT_DATE THEN COALESCE(spent_today, 0) ELSE 0 END AS spent_today
		FROM corporate_employees WHERE user_id = ? AND is_active = true LIMIT 1
	`, uid).Scan(&emp).Error; err != nil || emp.ID == uuid.Nil {
		response.Error(w, http.StatusForbidden, "no active corporate employee allowance")
		return
	}

	if emp.DailyAllowance > 0 && emp.SpentToday+req.Amount > emp.DailyAllowance {
		response.Error(w, http.StatusBadRequest, "exceeds daily corporate allowance limit")
		return
	}
	if emp.MonthlyAllowance > 0 && emp.SpentThisMonth+req.Amount > emp.MonthlyAllowance {
		response.Error(w, http.StatusBadRequest, "exceeds monthly corporate allowance limit")
		return
	}

	_ = h.db.Exec(`
		UPDATE corporate_employees
		SET spent_this_month = spent_this_month + ?,
		    spent_today = CASE WHEN last_spend_date = CURRENT_DATE THEN spent_today + ? ELSE ? END,
		    last_spend_date = CURRENT_DATE
		WHERE id = ?
	`, req.Amount, req.Amount, req.Amount, emp.ID).Error

	var oid *uuid.UUID
	if p, err := uuid.Parse(strings.TrimSpace(req.OrderID)); err == nil {
		oid = &p
	}
	txnID := uuid.New()
	_ = h.db.Exec(`
		INSERT INTO corporate_allowance_txns (id, corporate_id, employee_id, user_id, order_id, amount, department, cost_center, note)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`, txnID, emp.CorporateID, emp.ID, uid, oid, req.Amount, emp.Department, emp.CostCenter, strings.TrimSpace(req.Note)).Error

	// Upsert monthly corporate invoice
	month := time.Now().UTC().Format("2006-01")
	_ = h.db.Exec(`
		INSERT INTO corporate_invoices (id, corporate_id, billing_month, total_amount, status)
		VALUES (gen_random_uuid(), ?, ?, ?, 'issued')
		ON CONFLICT (corporate_id, billing_month)
		DO UPDATE SET total_amount = corporate_invoices.total_amount + EXCLUDED.total_amount
	`, emp.CorporateID, month, req.Amount).Error

	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"txn_id":       txnID,
		"amount":       req.Amount,
		"corporate_id": emp.CorporateID,
		"month":        month,
	})
}

func (h *Handler) ListCorporateInvoices(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var rows []struct {
		ID           uuid.UUID `json:"id"`
		BillingMonth string    `json:"billing_month"`
		TotalAmount  int64     `json:"total_amount"`
		Status       string    `json:"status"`
		DueDate      time.Time `json:"due_date"`
		CreatedAt    time.Time `json:"created_at"`
	}
	_ = h.db.Raw(`
		SELECT ci.id, ci.billing_month, ci.total_amount, ci.status, ci.due_date, ci.created_at
		FROM corporate_invoices ci
		JOIN corporate_accounts ca ON ca.id = ci.corporate_id
		WHERE ca.owner_user_id = ?
		ORDER BY ci.billing_month DESC LIMIT 12
	`, uid).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"invoices": rows})
}

func (h *Handler) PayCorporateInvoice(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	invID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid invoice id")
		return
	}
	_ = h.db.Exec(`
		UPDATE corporate_invoices SET status = 'paid'
		WHERE id = ? AND corporate_id IN (SELECT id FROM corporate_accounts WHERE owner_user_id = ?)
	`, invID, uid).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"id": invID, "status": "paid"})
}

// ── Real Deterministic A/B Experiment Bucketing ────────────────────────

func deterministicBucket(expID, userID string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(expID + ":" + userID))
	if h.Sum32()%2 == 0 {
		return "control"
	}
	return "variant_b"
}

func (h *Handler) AssignExperimentBucket(w http.ResponseWriter, r *http.Request) {
	expID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid experiment id")
		return
	}
	uid := middleware.GetUserID(r)
	var req struct {
		GeoZone string `json:"geo_zone"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	variant := deterministicBucket(expID.String(), uid.String())
	if uid != uuid.Nil {
		var existing string
		_ = h.db.Raw(`SELECT variant FROM experiment_assignments WHERE experiment_id = ? AND user_id = ?`, expID, uid).Scan(&existing).Error
		if existing != "" {
			variant = existing
		} else {
			_ = h.db.Exec(`
				INSERT INTO experiment_assignments (id, experiment_id, user_id, variant)
				VALUES (gen_random_uuid(), ?, ?, ?) ON CONFLICT (experiment_id, user_id) DO NOTHING
			`, expID, uid, variant).Error
		}
	}

	var uidPtr *uuid.UUID
	if uid != uuid.Nil {
		uidPtr = &uid
	}
	_ = h.db.Exec(`
		INSERT INTO experiment_events (id, experiment_id, user_id, variant, event_type, geo_zone)
		VALUES (gen_random_uuid(), ?, ?, ?, 'impression', ?)
	`, expID, uidPtr, variant, strings.TrimSpace(req.GeoZone)).Error

	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"experiment_id": expID,
		"variant":       variant,
	})
}

func (h *Handler) RecordExperimentConversion(w http.ResponseWriter, r *http.Request) {
	expID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid experiment id")
		return
	}
	uid := middleware.GetUserID(r)
	var req struct {
		Variant string `json:"variant"`
		GeoZone string `json:"geo_zone"`
		Revenue int64  `json:"revenue"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	variant := strings.TrimSpace(req.Variant)
	if variant == "" && uid != uuid.Nil {
		_ = h.db.Raw(`SELECT variant FROM experiment_assignments WHERE experiment_id = ? AND user_id = ?`, expID, uid).Scan(&variant).Error
	}
	if variant == "" {
		variant = deterministicBucket(expID.String(), uid.String())
	}

	var uidPtr *uuid.UUID
	if uid != uuid.Nil {
		uidPtr = &uid
	}
	_ = h.db.Exec(`
		INSERT INTO experiment_events (id, experiment_id, user_id, variant, event_type, geo_zone, revenue)
		VALUES (gen_random_uuid(), ?, ?, ?, 'conversion', ?, ?)
	`, expID, uidPtr, variant, strings.TrimSpace(req.GeoZone), req.Revenue).Error

	response.Success(w, http.StatusOK, "", map[string]interface{}{
		"experiment_id": expID,
		"variant":       variant,
		"converted":     true,
	})
}

func (h *Handler) AdminGetExperimentMetrics(w http.ResponseWriter, r *http.Request) {
	var rows []struct {
		ExperimentID uuid.UUID `json:"experiment_id"`
		Name         string    `json:"name"`
		Status       string    `json:"status"`
		Variant      string    `json:"variant"`
		Users        int       `json:"users"`
		Impressions  int       `json:"impressions"`
		Conversions  int       `json:"conversions"`
		Revenue      int64     `json:"revenue"`
	}
	_ = h.db.Raw(`
		SELECT e.id AS experiment_id, e.name, e.status,
		       COALESCE(ev.variant, 'control') AS variant,
		       COUNT(DISTINCT ea.user_id) AS users,
		       COUNT(*) FILTER (WHERE ev.event_type = 'impression') AS impressions,
		       COUNT(*) FILTER (WHERE ev.event_type = 'conversion') AS conversions,
		       COALESCE(SUM(ev.revenue) FILTER (WHERE ev.event_type = 'conversion'), 0) AS revenue
		FROM experiments e
		LEFT JOIN experiment_events ev ON ev.experiment_id = e.id
		LEFT JOIN experiment_assignments ea ON ea.experiment_id = e.id AND ea.variant = ev.variant
		GROUP BY e.id, e.name, e.status, COALESCE(ev.variant, 'control')
		ORDER BY e.created_at DESC
	`).Scan(&rows).Error
	response.Success(w, http.StatusOK, "", map[string]interface{}{"metrics": rows})
}

// ── Real Live Overview for /admin/demo (Zero Hardcoded Stats) ──────────

func (h *Handler) AdminDemoLiveOverview(w http.ResponseWriter, r *http.Request) {
	var stats struct {
		TotalGMV         int64 `json:"total_gmv"`
		TotalOrders      int   `json:"total_orders"`
		DeliveredOrders  int   `json:"delivered_orders"`
		ActiveMerchants  int   `json:"active_merchants"`
		TotalUsers       int   `json:"total_users"`
		ActiveRiders     int   `json:"active_riders"`
		ActiveReels      int   `json:"active_reels"`
		ActiveBoxes      int   `json:"active_boxes"`
		CorporateCount   int   `json:"corporate_count"`
		SurplusListings  int   `json:"surplus_listings"`
	}
	_ = h.db.Raw(`
		SELECT
		  COALESCE((SELECT SUM(total_amount) FROM orders WHERE status <> 'cancelled'), 0) AS total_gmv,
		  (SELECT COUNT(*) FROM orders) AS total_orders,
		  (SELECT COUNT(*) FROM orders WHERE status = 'delivered') AS delivered_orders,
		  (SELECT COUNT(*) FROM merchants WHERE deleted_at IS NULL) AS active_merchants,
		  (SELECT COUNT(*) FROM users WHERE deleted_at IS NULL) AS total_users,
		  (SELECT COUNT(*) FROM users WHERE role IN ('driver','rider') AND deleted_at IS NULL) AS active_riders,
		  (SELECT COUNT(*) FROM shoppable_reels WHERE status = 'published') AS active_reels,
		  (SELECT COUNT(*) FROM subscription_boxes WHERE status = 'active') AS active_boxes,
		  (SELECT COUNT(*) FROM corporate_accounts) AS corporate_count,
		  (SELECT COUNT(*) FROM surplus_food_listings WHERE status = 'available') AS surplus_listings
	`).Scan(&stats).Error

	response.Success(w, http.StatusOK, "", stats)
}
