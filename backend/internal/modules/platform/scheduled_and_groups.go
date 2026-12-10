package platform

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// RegisterScheduledAndGroupRoutes mounts authenticated customer routes for:
//   - /scheduled-orders (recurring & one-time scheduled deliveries)
//   - /groups (family & corporate shared budget group accounts)
func (h *Handler) RegisterScheduledAndGroupRoutes(api chi.Router, authMiddleware func(http.Handler) http.Handler) {
	api.Route("/scheduled-orders", func(r chi.Router) {
		r.Use(authMiddleware)
		r.Get("/", h.ListMyScheduledOrders)
		r.Post("/", h.CreateScheduledOrder)
		r.Put("/{id}/toggle", h.ToggleScheduledOrder)
		r.Delete("/{id}", h.DeleteScheduledOrder)
	})

	api.Route("/groups", func(r chi.Router) {
		r.Use(authMiddleware)
		r.Get("/", h.ListMyGroups)
		r.Post("/", h.CreateGroupAccount)
		r.Get("/{id}", h.GetGroupAccountDetail)
		r.Get("/{id}/dashboard", h.GetGroupAccountDetail)
		r.Post("/{id}/members", h.AddGroupAccountMember)
		r.Put("/{id}/members/{memberId}/limit", h.SetGroupMemberLimit)
		r.Delete("/{id}/members/{memberId}", h.RemoveGroupAccountMember)
		r.Delete("/{id}", h.DeleteGroupAccount)
	})
}

// ── Scheduled Orders ────────────────────────────────────────────────────────

func computeNextRunAt(ctx context.Context, scheduleTime string) (time.Time, error) {
	parts := strings.Split(strings.TrimSpace(scheduleTime), ":")
	if len(parts) != 2 {
		return time.Time{}, fmt.Errorf("schedule_time must be HH:MM")
	}
	hh, err1 := strconv.Atoi(parts[0])
	mm, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || hh < 0 || hh > 23 || mm < 0 || mm > 59 {
		return time.Time{}, fmt.Errorf("invalid schedule_time %q", scheduleTime)
	}
	loc := requestLocation(ctx)
	now := time.Now().In(loc)
	candidate := time.Date(now.Year(), now.Month(), now.Day(), hh, mm, 0, 0, loc)
	if !candidate.After(now) {
		candidate = candidate.AddDate(0, 0, 1)
	}
	return candidate, nil
}

func (h *Handler) ListMyScheduledOrders(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	var rows []struct {
		ID              uuid.UUID  `gorm:"column:id"`
		MerchantID      uuid.UUID  `gorm:"column:merchant_id"`
		RestaurantName  string     `gorm:"column:restaurant_name"`
		ItemsRaw        []byte     `gorm:"column:items"`
		DeliveryAddress string     `gorm:"column:delivery_address"`
		ScheduleTime    string     `gorm:"column:schedule_time"`
		Recurrence      string     `gorm:"column:recurrence"`
		DaysOfWeek      *string    `gorm:"column:days_of_week"`
		Status          string     `gorm:"column:status"`
		NextRunAt       *time.Time `gorm:"column:next_run_at"`
		PaymentMethod   string     `gorm:"column:payment_method"`
		CreatedAt       time.Time  `gorm:"column:created_at"`
	}
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT so.id, so.merchant_id, COALESCE(m.business_name, 'KAZI Partner') AS restaurant_name,
		       so.items, so.delivery_address, so.schedule_time, so.recurrence, so.days_of_week,
		       so.status, so.next_run_at, COALESCE(so.payment_method, 'cod') AS payment_method, so.created_at
		FROM scheduled_orders so
		LEFT JOIN merchants m ON m.id = so.merchant_id
		WHERE so.user_id = ?
		ORDER BY so.created_at DESC
	`, userID).Scan(&rows).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load scheduled orders")
		return
	}

	out := make([]map[string]interface{}, 0, len(rows))
	for _, row := range rows {
		var items []interface{}
		if len(row.ItemsRaw) > 0 {
			_ = json.Unmarshal(row.ItemsRaw, &items)
		}
		if items == nil {
			items = []interface{}{}
		}
		out = append(out, map[string]interface{}{
			"id":               row.ID,
			"restaurant_id":    row.MerchantID,
			"merchant_id":      row.MerchantID,
			"restaurant_name":  row.RestaurantName,
			"items":            items,
			"delivery_address": row.DeliveryAddress,
			"schedule_time":    row.ScheduleTime,
			"recurrence":       row.Recurrence,
			"days_of_week":     row.DaysOfWeek,
			"status":           row.Status,
			"is_active":        strings.EqualFold(row.Status, "active"),
			"next_run_at":      row.NextRunAt,
			"payment_method":   row.PaymentMethod,
			"created_at":       row.CreatedAt,
		})
	}
	response.Success(w, http.StatusOK, "Scheduled orders retrieved", map[string]interface{}{
		"scheduled_orders": out,
	})
}

func (h *Handler) CreateScheduledOrder(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	var req struct {
		MerchantID      string        `json:"merchant_id"`
		RestaurantID    string        `json:"restaurant_id"`
		Items           []interface{} `json:"items"`
		DeliveryAddress string        `json:"delivery_address"`
		ScheduleTime    string        `json:"schedule_time"`
		Recurrence      string        `json:"recurrence"`
		DaysOfWeek      string        `json:"days_of_week"`
		PaymentMethod   string        `json:"payment_method"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	rawMerchantID := strings.TrimSpace(req.MerchantID)
	if rawMerchantID == "" {
		rawMerchantID = strings.TrimSpace(req.RestaurantID)
	}
	merchantID, err := uuid.Parse(rawMerchantID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Please select a valid restaurant or store")
		return
	}
	addr := strings.TrimSpace(req.DeliveryAddress)
	if addr == "" || len(addr) > 400 {
		response.Error(w, http.StatusBadRequest, "Delivery address is required")
		return
	}
	nextRun, err := computeNextRunAt(r.Context(), req.ScheduleTime)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	rec := strings.ToLower(strings.TrimSpace(req.Recurrence))
	switch rec {
	case "once", "daily", "weekly":
	default:
		rec = "once"
	}
	pm := strings.ToLower(strings.TrimSpace(req.PaymentMethod))
	if pm == "" {
		pm = "cod"
	}
	itemsJSON, _ := json.Marshal(req.Items)
	if len(req.Items) == 0 {
		itemsJSON = []byte("[]")
	}

	newID := uuid.New()
	var daysPtr *string
	if d := strings.TrimSpace(req.DaysOfWeek); d != "" {
		daysPtr = &d
	}
	err = h.db.WithContext(r.Context()).Exec(`
		INSERT INTO scheduled_orders
			(id, user_id, merchant_id, items, delivery_address, schedule_time, recurrence, days_of_week, status, next_run_at, payment_method, created_at, updated_at)
		VALUES (?, ?, ?, ?::jsonb, ?, ?, ?, ?, 'active', ?, ?, now(), now())
	`, newID, userID, merchantID, string(itemsJSON), addr, strings.TrimSpace(req.ScheduleTime), rec, daysPtr, nextRun, pm).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create scheduled order", err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Scheduled order created", map[string]interface{}{
		"id":          newID,
		"next_run_at": nextRun,
		"status":      "active",
	})
}

func (h *Handler) ToggleScheduledOrder(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid scheduled order ID")
		return
	}
	var cur struct {
		Status       string
		ScheduleTime string
	}
	res := h.db.WithContext(r.Context()).Raw(`SELECT status, schedule_time FROM scheduled_orders WHERE id = ? AND user_id = ?`, id, userID).Scan(&cur)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Scheduled order not found")
		return
	}
	nextStatus := "paused"
	if !strings.EqualFold(cur.Status, "active") {
		nextStatus = "active"
	}
	if nextStatus == "active" {
		nextRun, _ := computeNextRunAt(r.Context(), cur.ScheduleTime)
		err = h.db.WithContext(r.Context()).Exec(`UPDATE scheduled_orders SET status = 'active', next_run_at = ?, updated_at = now() WHERE id = ? AND user_id = ?`, nextRun, id, userID).Error
	} else {
		err = h.db.WithContext(r.Context()).Exec(`UPDATE scheduled_orders SET status = 'paused', updated_at = now() WHERE id = ? AND user_id = ?`, id, userID).Error
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update scheduled order")
		return
	}
	response.Success(w, http.StatusOK, "Scheduled order updated", map[string]interface{}{
		"status":    nextStatus,
		"is_active": nextStatus == "active",
	})
}

func (h *Handler) DeleteScheduledOrder(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid scheduled order ID")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`DELETE FROM scheduled_orders WHERE id = ? AND user_id = ?`, id, userID)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete scheduled order")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Scheduled order not found")
		return
	}
	response.Success(w, http.StatusOK, "Scheduled order deleted", nil)
}

// ── Family & Corporate Group Accounts (/groups) ─────────────────────────────

func (h *Handler) ListMyGroups(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	var rows []struct {
		ID           uuid.UUID `json:"id" gorm:"column:id"`
		Name         string    `json:"name" gorm:"column:name"`
		Type         string    `json:"type" gorm:"column:type"`
		OwnerID      uuid.UUID `json:"owner_id" gorm:"column:owner_id"`
		BudgetLimit  int64     `json:"budget_limit" gorm:"column:budget_limit"`
		BillingCycle string    `json:"billing_cycle" gorm:"column:billing_cycle"`
		MemberCount  int64     `json:"member_count" gorm:"column:member_count"`
		TotalSpent   int64     `json:"total_spent" gorm:"column:total_spent"`
		CreatedAt    time.Time `json:"created_at" gorm:"column:created_at"`
	}
	err := h.db.WithContext(r.Context()).Raw(`
		SELECT ga.id, ga.name, ga.type, ga.owner_id, ga.budget_limit, ga.billing_cycle, ga.created_at,
		       COALESCE((SELECT COUNT(*) FROM group_members gm WHERE gm.group_id = ga.id AND gm.status = 'active'), 0) AS member_count,
		       COALESCE((SELECT SUM(gm.total_spent) FROM group_members gm WHERE gm.group_id = ga.id), 0) AS total_spent
		FROM group_accounts ga
		WHERE ga.is_active = true
		  AND (ga.owner_id = ? OR EXISTS (SELECT 1 FROM group_members gm WHERE gm.group_id = ga.id AND gm.user_id = ? AND gm.status = 'active'))
		ORDER BY ga.created_at DESC
	`, userID, userID).Scan(&rows).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load groups")
		return
	}
	if rows == nil {
		rows = []struct {
			ID           uuid.UUID `json:"id" gorm:"column:id"`
			Name         string    `json:"name" gorm:"column:name"`
			Type         string    `json:"type" gorm:"column:type"`
			OwnerID      uuid.UUID `json:"owner_id" gorm:"column:owner_id"`
			BudgetLimit  int64     `json:"budget_limit" gorm:"column:budget_limit"`
			BillingCycle string    `json:"billing_cycle" gorm:"column:billing_cycle"`
			MemberCount  int64     `json:"member_count" gorm:"column:member_count"`
			TotalSpent   int64     `json:"total_spent" gorm:"column:total_spent"`
			CreatedAt    time.Time `json:"created_at" gorm:"column:created_at"`
		}{}
	}
	response.Success(w, http.StatusOK, "Groups retrieved", map[string]interface{}{
		"groups": rows,
	})
}

func (h *Handler) CreateGroupAccount(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	var req struct {
		Name         string `json:"name"`
		Type         string `json:"type"`
		BudgetLimit  int64  `json:"budget_limit"`
		BillingCycle string `json:"billing_cycle"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 100 {
		response.Error(w, http.StatusBadRequest, "Group name must be 1–100 characters")
		return
	}
	gType := strings.ToLower(strings.TrimSpace(req.Type))
	if gType != "family" && gType != "corporate" {
		gType = "family"
	}
	if req.BudgetLimit < 0 {
		response.Error(w, http.StatusBadRequest, "Budget limit must be non-negative")
		return
	}
	cycle := strings.ToLower(strings.TrimSpace(req.BillingCycle))
	if cycle == "" {
		cycle = "monthly"
	}

	groupID := uuid.New()
	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
			INSERT INTO group_accounts (id, name, type, owner_id, budget_limit, billing_cycle, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, true, now(), now())
		`, groupID, name, gType, userID, req.BudgetLimit, cycle).Error; err != nil {
			return err
		}
		return tx.Exec(`
			INSERT INTO group_members (id, group_id, user_id, role, spending_limit, total_spent, status, joined_at)
			VALUES (gen_random_uuid(), ?, ?, 'owner', ?, 0, 'active', now())
		`, groupID, userID, req.BudgetLimit).Error
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create group", err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Group created", map[string]interface{}{
		"id":           groupID,
		"name":         name,
		"type":         gType,
		"budget_limit": req.BudgetLimit,
	})
}

func (h *Handler) GetGroupAccountDetail(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid group ID")
		return
	}
	var grp struct {
		ID           uuid.UUID `json:"id" gorm:"column:id"`
		Name         string    `json:"name" gorm:"column:name"`
		Type         string    `json:"type" gorm:"column:type"`
		OwnerID      uuid.UUID `json:"owner_id" gorm:"column:owner_id"`
		BudgetLimit  int64     `json:"budget_limit" gorm:"column:budget_limit"`
		BillingCycle string    `json:"billing_cycle" gorm:"column:billing_cycle"`
		CreatedAt    time.Time `json:"created_at" gorm:"column:created_at"`
	}
	res := h.db.WithContext(r.Context()).Raw(`
		SELECT ga.id, ga.name, ga.type, ga.owner_id, ga.budget_limit, ga.billing_cycle, ga.created_at
		FROM group_accounts ga
		WHERE ga.id = ? AND ga.is_active = true
		  AND (ga.owner_id = ? OR EXISTS (SELECT 1 FROM group_members gm WHERE gm.group_id = ga.id AND gm.user_id = ? AND gm.status = 'active'))
	`, id, userID, userID).Scan(&grp)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Group not found")
		return
	}
	var members []struct {
		ID            uuid.UUID `json:"id" gorm:"column:id"`
		UserID        uuid.UUID `json:"user_id" gorm:"column:user_id"`
		FullName      string    `json:"full_name" gorm:"column:full_name"`
		Phone         string    `json:"phone" gorm:"column:phone"`
		Role          string    `json:"role" gorm:"column:role"`
		SpendingLimit int64     `json:"spending_limit" gorm:"column:spending_limit"`
		TotalSpent    int64     `json:"total_spent" gorm:"column:total_spent"`
		JoinedAt      time.Time `json:"joined_at" gorm:"column:joined_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT gm.id, gm.user_id, COALESCE(u.full_name, 'Member') AS full_name, COALESCE(u.phone, '') AS phone,
		       gm.role, gm.spending_limit, gm.total_spent, gm.joined_at
		FROM group_members gm
		LEFT JOIN users u ON u.id = gm.user_id
		WHERE gm.group_id = ? AND gm.status = 'active'
		ORDER BY (gm.role = 'owner') DESC, gm.joined_at ASC
	`, id).Scan(&members).Error
	var totalSpent int64
	for _, m := range members {
		totalSpent += m.TotalSpent
	}
	if members == nil {
		members = []struct {
			ID            uuid.UUID `json:"id" gorm:"column:id"`
			UserID        uuid.UUID `json:"user_id" gorm:"column:user_id"`
			FullName      string    `json:"full_name" gorm:"column:full_name"`
			Phone         string    `json:"phone" gorm:"column:phone"`
			Role          string    `json:"role" gorm:"column:role"`
			SpendingLimit int64     `json:"spending_limit" gorm:"column:spending_limit"`
			TotalSpent    int64     `json:"total_spent" gorm:"column:total_spent"`
			JoinedAt      time.Time `json:"joined_at" gorm:"column:joined_at"`
		}{}
	}
	response.Success(w, http.StatusOK, "Group detail", map[string]interface{}{
		"id":            grp.ID,
		"name":          grp.Name,
		"type":          grp.Type,
		"owner_id":      grp.OwnerID,
		"budget_limit":  grp.BudgetLimit,
		"billing_cycle": grp.BillingCycle,
		"total_spent":   totalSpent,
		"member_count":  len(members),
		"members":       members,
		"created_at":    grp.CreatedAt,
	})
}

func (h *Handler) AddGroupAccountMember(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	groupID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid group ID")
		return
	}
	var ownerID uuid.UUID
	if err := h.db.WithContext(r.Context()).Raw(`SELECT owner_id FROM group_accounts WHERE id = ? AND is_active = true`, groupID).Scan(&ownerID).Error; err != nil || ownerID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Group not found")
		return
	}
	if ownerID != userID {
		response.Error(w, http.StatusForbidden, "Only the group owner can add members")
		return
	}
	var req struct {
		Phone         string `json:"phone"`
		Identifier    string `json:"identifier"` // phone or email
		SpendingLimit int64  `json:"spending_limit"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	ident := strings.TrimSpace(req.Identifier)
	if ident == "" {
		ident = strings.TrimSpace(req.Phone)
	}
	if ident == "" {
		response.Error(w, http.StatusBadRequest, "Phone or email is required")
		return
	}
	// Normalize BD phone formats (+8801... / 8801... / 01...)
	altPhone := ident
	if strings.HasPrefix(ident, "01") && len(ident) == 11 {
		altPhone = "+88" + ident
	} else if strings.HasPrefix(ident, "+8801") && len(ident) == 14 {
		altPhone = "0" + ident[4:]
	}
	var targetUserID uuid.UUID
	if err := h.db.WithContext(r.Context()).Raw(`SELECT id FROM users WHERE phone = ? OR phone = ? OR LOWER(email) = LOWER(?) LIMIT 1`, ident, altPhone, ident).Scan(&targetUserID).Error; err != nil || targetUserID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "No KAZI user found with that phone or email")
		return
	}
	err = h.db.WithContext(r.Context()).Exec(`
		INSERT INTO group_members (id, group_id, user_id, role, spending_limit, total_spent, status, joined_at)
		VALUES (gen_random_uuid(), ?, ?, 'member', ?, 0, 'active', now())
		ON CONFLICT (group_id, user_id) DO UPDATE SET status = 'active', spending_limit = EXCLUDED.spending_limit
	`, groupID, targetUserID, req.SpendingLimit).Error
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to add member", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Member added", nil)
}

func (h *Handler) RemoveGroupAccountMember(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	groupID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid group ID")
		return
	}
	memberID, err := uuid.Parse(chi.URLParam(r, "memberId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid member ID")
		return
	}
	var ownerID uuid.UUID
	if err := h.db.WithContext(r.Context()).Raw(`SELECT owner_id FROM group_accounts WHERE id = ? AND is_active = true`, groupID).Scan(&ownerID).Error; err != nil || ownerID != userID {
		response.Error(w, http.StatusForbidden, "Only the group owner can remove members")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`DELETE FROM group_members WHERE (id = ? OR user_id = ?) AND group_id = ? AND role <> 'owner'`, memberID, memberID, groupID)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to remove member")
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusBadRequest, "Member not found or cannot remove group owner")
		return
	}
	response.Success(w, http.StatusOK, "Member removed", nil)
}

func (h *Handler) SetGroupMemberLimit(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	groupID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid group ID")
		return
	}
	memberID, err := uuid.Parse(chi.URLParam(r, "memberId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid member ID")
		return
	}
	var ownerID uuid.UUID
	if err := h.db.WithContext(r.Context()).Raw(`SELECT owner_id FROM group_accounts WHERE id = ? AND is_active = true`, groupID).Scan(&ownerID).Error; err != nil || ownerID != userID {
		response.Error(w, http.StatusForbidden, "Only the group owner can update spending limits")
		return
	}
	var req struct {
		SpendingLimit int64 `json:"spending_limit"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.SpendingLimit < 0 {
		response.Error(w, http.StatusBadRequest, "Valid non-negative spending_limit is required")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`UPDATE group_members SET spending_limit = ? WHERE (id = ? OR user_id = ?) AND group_id = ?`, req.SpendingLimit, memberID, memberID, groupID)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Member not found")
		return
	}
	response.Success(w, http.StatusOK, "Spending limit updated", nil)
}

func (h *Handler) DeleteGroupAccount(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	groupID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid group ID")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`UPDATE group_accounts SET is_active = false, updated_at = now() WHERE id = ? AND owner_id = ?`, groupID, userID)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Group not found")
		return
	}
	response.Success(w, http.StatusOK, "Group deleted", nil)
}
