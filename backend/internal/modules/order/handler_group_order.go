package order

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type GroupOrderHandler struct {
	service GroupOrderService
}

func NewGroupOrderHandler(service GroupOrderService) *GroupOrderHandler {
	return &GroupOrderHandler{service: service}
}

func (h *GroupOrderHandler) RegisterRoutes(r chi.Router, authMiddleware, optionalAuthMiddleware func(http.Handler) http.Handler) {
	r.Route("/group-orders", func(gr chi.Router) {
		gr.Get("/join/{shareCode}", h.GetByShareCode)

		gr.Group(func(optAuth chi.Router) {
			optAuth.Use(optionalAuthMiddleware)
			optAuth.Post("/", h.CreateGroupOrder)
			optAuth.Post("/join/{shareCode}", h.JoinGroupOrder)
			optAuth.Get("/{id}", h.GetGroupOrder)
			optAuth.Post("/{id}/lock", h.LockGroupOrder)
			optAuth.Post("/{id}/unlock", h.UnlockGroupOrder)
			optAuth.Post("/{id}/finalize", h.FinalizeGroupOrder)
			optAuth.Post("/{id}/cancel", h.CancelGroupOrder)
			optAuth.Delete("/{id}/members/{memberId}", h.RemoveMember)
			optAuth.Post("/members/{memberId}/items", h.AddItem)
			optAuth.Patch("/items/{itemId}", h.UpdateItem)
			optAuth.Delete("/members/{memberId}/items/{itemId}", h.RemoveItem)
			optAuth.Post("/members/{memberId}/ready", h.MemberReady)
		})

		gr.Group(func(protected chi.Router) {
			protected.Use(authMiddleware)

			protected.Get("/", h.GetUserGroupOrders)
			protected.Get("/{id}/my-share", h.MyShare)
			protected.Post("/{id}/pay-share", h.PayShare)
			protected.Post("/{id}/change-master", h.ChangeMaster)
		})
	})
}

func (h *GroupOrderHandler) resolveMasterUserID(r *http.Request, groupOrderID uuid.UUID) uuid.UUID {
	if userID := middleware.GetUserID(r); userID != uuid.Nil {
		return userID
	}
	rawMemberID := r.Header.Get("X-Group-Master-Member")
	if rawMemberID == "" {
		rawMemberID = r.URL.Query().Get("master_member_id")
	}
	if memberID, err := uuid.Parse(rawMemberID); err == nil && memberID != uuid.Nil {
		if masterID, err := h.service.ResolveMasterUserID(r.Context(), groupOrderID, memberID); err == nil && masterID != uuid.Nil {
			return masterID
		}
	}
	return uuid.Nil
}

func (h *GroupOrderHandler) CreateGroupOrder(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	var req CreateGroupOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	go_, err := h.service.CreateGroupOrder(r.Context(), userID, &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Group order created", go_)
}

func (h *GroupOrderHandler) GetGroupOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group order ID")
		return
	}

	go_, err := h.service.GetGroupOrder(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Group order retrieved", go_)
}

func (h *GroupOrderHandler) GetByShareCode(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "shareCode")
	if code == "" {
		response.Error(w, http.StatusBadRequest, "share code required")
		return
	}

	go_, err := h.service.GetGroupOrderByCode(r.Context(), code)
	if err != nil {
		response.Error(w, http.StatusNotFound, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Group order retrieved", go_)
}

func (h *GroupOrderHandler) JoinGroupOrder(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "shareCode")
	if code == "" {
		response.Error(w, http.StatusBadRequest, "share code required")
		return
	}

	var req JoinGroupOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	userID := middleware.GetUserID(r)
	if userID != uuid.Nil {
		req.UserID = &userID
	}

	member, err := h.service.JoinGroupOrder(r.Context(), code, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Joined group order", member)
}

func (h *GroupOrderHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	memberID, err := uuid.Parse(chi.URLParam(r, "memberId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid member ID")
		return
	}

	var req AddGroupItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	item, err := h.service.AddItem(r.Context(), memberID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Item added", item)
}

func (h *GroupOrderHandler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	itemID, err := uuid.Parse(chi.URLParam(r, "itemId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid item ID")
		return
	}

	var req UpdateGroupItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	item, err := h.service.UpdateItem(r.Context(), itemID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Item updated", item)
}

func (h *GroupOrderHandler) RemoveItem(w http.ResponseWriter, r *http.Request) {
	itemID, err := uuid.Parse(chi.URLParam(r, "itemId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid item ID")
		return
	}
	memberID, err := uuid.Parse(chi.URLParam(r, "memberId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid member ID")
		return
	}

	if err := h.service.RemoveItem(r.Context(), itemID, memberID); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Item removed", nil)
}

func (h *GroupOrderHandler) MemberReady(w http.ResponseWriter, r *http.Request) {
	memberID, err := uuid.Parse(chi.URLParam(r, "memberId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid member ID")
		return
	}

	member, err := h.service.MemberReady(r.Context(), memberID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Member marked as ready", member)
}

func (h *GroupOrderHandler) LockGroupOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group order ID")
		return
	}

	userID := h.resolveMasterUserID(r, id)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	go_, err := h.service.LockGroupOrder(r.Context(), id, userID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Group order locked", go_)
}

func (h *GroupOrderHandler) UnlockGroupOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group order ID")
		return
	}

	userID := h.resolveMasterUserID(r, id)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	go_, err := h.service.UnlockGroupOrder(r.Context(), id, userID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Group order unlocked", go_)
}

func (h *GroupOrderHandler) FinalizeGroupOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group order ID")
		return
	}

	userID := h.resolveMasterUserID(r, id)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req FinalizeGroupOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	go_, err := h.service.FinalizeGroupOrder(r.Context(), id, userID, &req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Group order finalized", go_)
}

func (h *GroupOrderHandler) CancelGroupOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group order ID")
		return
	}

	userID := h.resolveMasterUserID(r, id)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if err := h.service.CancelGroupOrder(r.Context(), id, userID); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Group order cancelled", nil)
}

func (h *GroupOrderHandler) ChangeMaster(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group order ID")
		return
	}

	userID := middleware.GetUserID(r)
	var body struct {
		NewMasterID uuid.UUID `json:"new_master_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	go_, err := h.service.ChangeMaster(r.Context(), id, userID, body.NewMasterID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Master changed", go_)
}

func (h *GroupOrderHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group order ID")
		return
	}
	memberID, err := uuid.Parse(chi.URLParam(r, "memberId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid member ID")
		return
	}

	userID := h.resolveMasterUserID(r, id)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if err := h.service.RemoveMember(r.Context(), id, userID, memberID); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Member removed", nil)
}

func (h *GroupOrderHandler) GetUserGroupOrders(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	status := r.URL.Query().Get("status")
	var statusPtr *string
	if status != "" {
		statusPtr = &status
	}

	limit := 20
	offset := 0
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil {
			limit = v
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil {
			offset = v
		}
	}

	orders, err := h.service.GetUserGroupOrders(r.Context(), userID, statusPtr, limit, offset)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Group orders retrieved", orders)
}

func (h *GroupOrderHandler) RegisterAdminRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Route("/group-orders", func(sub chi.Router) {
		sub.Use(authMiddleware, middleware.RequireRole("admin", "super_admin"))
		sub.Use(middleware.RequireAdminPermission(h.service.GetDB(), nil, "orders.view"))
		sub.Get("/", h.AdminListGroupOrders)
		sub.Get("/stats", h.AdminGroupStats)
		sub.Get("/export", h.AdminExport)
		sub.Get("/{id}/timeline", h.AdminTimeline)
		sub.Post("/{id}/unlock", middleware.RequireAdminPermission(h.service.GetDB(), nil, "orders.edit")(http.HandlerFunc(h.AdminUnlock)).ServeHTTP)
		sub.With(middleware.RequireAdminPermission(h.service.GetDB(), nil, "orders.edit")).Post("/{id}/remind", h.AdminRemind)
		sub.Get("/{id}", h.AdminGetGroupOrder)
		sub.With(middleware.RequireAdminPermission(h.service.GetDB(), nil, "orders.edit")).Put("/{id}", h.AdminUpdateGroupOrder)
		sub.Get("/{id}/cancel-preview", h.AdminCancelPreview)
		sub.Post("/{id}/cancel", middleware.RequireAdminPermission(h.service.GetDB(), nil, "orders.edit")(http.HandlerFunc(h.AdminCancelGroupOrder)).ServeHTTP)
		sub.With(middleware.RequireAdminPermission(h.service.GetDB(), nil, "orders.delete")).Delete("/{id}", h.AdminDeleteGroupOrder)
		sub.With(middleware.RequireAdminPermission(h.service.GetDB(), nil, "orders.edit")).Post("/{id}/restore", h.AdminRestoreGroupOrder)
	})
}

func (h *GroupOrderHandler) AdminDeleteGroupOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group order ID")
		return
	}
	var body struct {
		Reason string `json:"reason"`
		Force  bool   `json:"force"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "a delete reason is required")
		return
	}
	force := body.Force || r.URL.Query().Get("force") == "true"
	actorID := middleware.GetUserID(r)
	if force {
		// Cancel active group order first if needed so AdminDeleteGroupOrder succeeds cleanly
		_, _ = h.service.AdminCancelGroupOrder(r.Context(), id, actorID, body.Reason)
	}
	if err := h.service.AdminDeleteGroupOrder(r.Context(), id, actorID, body.Reason); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Group order moved to trash", nil)
}

func (h *GroupOrderHandler) AdminRestoreGroupOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group order ID")
		return
	}
	if err := h.service.AdminRestoreGroupOrder(r.Context(), id, middleware.GetUserID(r)); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Group order restored", nil)
}

func (h *GroupOrderHandler) AdminExport(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="group-orders.csv"`)
	if err := h.service.AdminExportGroupOrders(r.Context(), parseGroupListFilter(r.URL.Query()), w); err != nil {
		log.Printf("[group-order] export: %v", err)
	}
}

func (h *GroupOrderHandler) AdminTimeline(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group order ID")
		return
	}
	events, err := h.service.AdminGroupTimeline(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Timeline", events)
}

func (h *GroupOrderHandler) AdminUnlock(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group order ID")
		return
	}
	if err := h.service.AdminUnlockGroupOrder(r.Context(), id, middleware.GetUserID(r)); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Group order unlocked", nil)
}

func (h *GroupOrderHandler) AdminUpdateGroupOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group order ID")
		return
	}
	var req AdminUpdateGroupOrderInput
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	updated, err := h.service.AdminUpdateGroupOrder(r.Context(), id, middleware.GetUserID(r), req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Group order updated", updated)
}

func (h *GroupOrderHandler) AdminRemind(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group order ID")
		return
	}
	sent, err := h.service.AdminSendPaymentReminders(r.Context(), id, middleware.GetUserID(r))
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Reminders sent", map[string]int{"sent": sent})
}

func (h *GroupOrderHandler) AdminCancelPreview(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group order ID")
		return
	}
	preview, err := h.service.AdminCancelPreview(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Cancellation preview", preview)
}

func (h *GroupOrderHandler) AdminListGroupOrders(w http.ResponseWriter, r *http.Request) {
	filter := parseGroupListFilter(r.URL.Query())
	orders, total, err := h.service.AdminListGroupOrders(r.Context(), filter)
	if err != nil {
		log.Printf("[group-order] admin list: %v", err)
		response.Error(w, http.StatusInternalServerError, "could not load group orders")
		return
	}

	response.Success(w, http.StatusOK, "Group orders retrieved", map[string]interface{}{
		"orders": orders,
		"total":  total,
		"limit":  filter.Limit,
		"page":   filter.Page,
	})
}

// AdminGroupStats serves the summary numbers; day_start is the admin's local midnight (RFC 3339).
func (h *GroupOrderHandler) AdminGroupStats(w http.ResponseWriter, r *http.Request) {
	dayStart, err := time.Parse(time.RFC3339, r.URL.Query().Get("day_start"))
	if err != nil {
		dayStart = time.Now().Truncate(24 * time.Hour)
	}
	stats, err := h.service.AdminGroupStats(r.Context(), dayStart)
	if err != nil {
		log.Printf("[group-order] admin stats: %v", err)
		response.Error(w, http.StatusInternalServerError, "could not load group order stats")
		return
	}
	response.Success(w, http.StatusOK, "Group order stats", stats)
}

func (h *GroupOrderHandler) AdminGetGroupOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group order ID")
		return
	}

	order, err := h.service.GetGroupOrder(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Group order retrieved", order)
}

func (h *GroupOrderHandler) AdminCancelGroupOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid group order ID")
		return
	}

	var body struct {
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, "a cancellation reason is required")
		return
	}

	result, err := h.service.AdminCancelGroupOrder(r.Context(), id, middleware.GetUserID(r), body.Reason)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Group order cancelled", result)
}
