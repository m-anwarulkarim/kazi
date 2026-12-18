package restaurant

import (
	"encoding/json"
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
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
)

func (h *RestaurantHandler) RegisterExtendedRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		p.Use(authMiddleware)

		// Onboarding (applicant endpoints)
		p.Get("/onboarding/check-availability", h.CheckAvailability)
		p.Post("/onboarding", h.SubmitOnboarding)
		p.Patch("/onboarding", h.UpdateOnboarding)
		p.Put("/onboarding", h.UpdateOnboarding)
		p.Post("/onboarding/docs", h.UploadOnboardingDoc)
		p.Post("/onboarding/submit", h.SubmitOnboardingForReview)
		p.Get("/onboarding/status", h.GetOnboardingStatus)
		p.Get("/my/kyc-documents", h.GetMyKYCDocuments)
		p.Put("/my/kyc-documents", h.UpsertMyKYCDocuments)
		p.Post("/onboarding/change-request", h.SubmitChangeRequest)
		p.Get("/onboarding/change-request", h.GetMyChangeRequest)
		p.Delete("/onboarding/change-request", h.WithdrawChangeRequest)
		p.Post("/my/change-requests", h.SubmitServiceScopeChangeRequest)
		p.Get("/onboarding/history", h.GetMyOnboardingHistory)

		// Onboarding review — restricted strictly to admins
		p.Group(func(adminOnly chi.Router) {
			adminOnly.Use(middleware.RequireRole("admin", "super_admin"))
			adminOnly.Post("/onboarding/review", h.ReviewOnboarding)
		})

		// Today's earnings/orders card (owner + manager/cashier staff)
		p.Get("/my/today-summary", h.GetTodaySummary)

		// Analytics
		p.Get("/my/analytics", h.GetAnalytics)
		p.Get("/my/analytics/top-items", h.GetTopItems)
		p.Get("/my/analytics/revenue-chart", h.GetRevenueChart)
		p.Get("/my/analytics/peak-hours", h.GetPeakHours)

		// Payouts
		p.Get("/my/payouts/summary", h.GetPayoutSummary)
		p.Get("/my/payouts/statement", h.GetPayoutStatement)
		p.Post("/my/payouts/request", h.RequestPayout)
		p.Post("/my/payouts/{id}/cancel", h.CancelPayout)
		p.Get("/my/payouts/history", h.GetPayoutHistory)
		p.Get("/my/payouts/commissions", h.GetCommissionHistory)
		p.Get("/my/payout-accounts", h.GetPayoutAccounts)
		p.Put("/my/payout-accounts", h.UpdatePayoutAccounts)

		// Read-Only Hybrid Commission View, Preview & Rate Negotiation Requests
		p.Get("/my/commission", h.GetMyCommission)
		p.Post("/my/commission/preview", h.PreviewMyCommission)
		p.Get("/my/commission/requests", h.GetMyCommissionRequests)
		p.Post("/my/commission/requests", h.CreateMyCommissionRequest)

		// Inventory
		p.Get("/my/inventory/items", h.GetInventoryItems)
		p.Post("/my/inventory/stock", h.UpdateStock)
		p.Get("/my/inventory/alerts", h.GetStockAlerts)
		p.Get("/my/inventory/logs/{productId}", h.GetStockLogs)
		p.Put("/my/inventory/threshold", h.UpdateLowStockThreshold)

		// KDS & Full Merchant Menu (includes unavailable items for quick toggle)
		p.Get("/my/menu", h.GetMyMenuAll)
		p.Get("/my/kds/orders", h.GetKDSOrders)
		p.Put("/my/kds/orders/{orderId}/prep-time", h.UpdatePrepTime)

		// Staff
		p.Get("/my/staff", h.GetStaff)
		p.Post("/my/staff", h.AddStaff)
		p.Post("/my/staff/accept-invite", h.AcceptStaffInvite)
		p.Get("/my/staff/{staffId}", h.GetStaffMember)
		p.Put("/my/staff/{staffId}", h.UpdateStaffMember)
		p.Delete("/my/staff/{staffId}", h.RemoveStaff)

		// Promotions
		p.Get("/my/promotions", h.GetPromotions)
		p.Get("/my/promotions/{promoId}", h.GetPromotion)
		p.Post("/my/promotions", h.CreatePromotion)
		p.Put("/my/promotions/{promoId}", h.UpdatePromotion)
		p.Put("/my/promotions/{promoId}/toggle", h.TogglePromotion)
		p.Delete("/my/promotions/{promoId}", h.DeletePromotion)

		// Reviews
		p.Get("/my/reviews", h.GetMerchantReviews)
		p.Post("/my/reviews/{reviewId}/respond", h.RespondToReview)

		// Categories
		p.Get("/my/category-policy", h.GetMyCategoryPolicy)
		p.Get("/my/categories/tree", h.GetCategoryTree)
		p.Put("/my/categories/reorder", h.ReorderMerchantCategories)
		p.Post("/my/categories", h.CreateMerchantCategory)
		p.Put("/my/categories/{catId}", h.UpdateMerchantCategory)
		p.Delete("/my/categories/{catId}", h.DeleteMerchantCategory)

		// Cuisines (merchant self-service)
		p.Get("/my/cuisines", h.GetMyCuisines)
		p.Put("/my/cuisines", h.UpdateMyCuisines)

		// Products (my restaurant shorthand)
		p.Post("/my/products", h.CreateMyProduct)
		p.Put("/my/products/{productId}", h.UpdateMyProduct)
		p.Delete("/my/products/{productId}", h.DeleteMyProduct)
		p.Get("/my/products/{productId}/tags", h.GetMyProductTags)
		p.Put("/my/products/{productId}/cuisines", h.UpdateProductCuisines)
		p.Put("/my/products/{productId}/categories", h.UpdateProductCategories)

		// Global Master Catalog (browse & adopt to store)
		p.Get("/my/master-catalog", h.ListMerchantMasterCatalog)
		p.Post("/my/master-catalog/adopt", h.AdoptMasterProduct)

		// Store hours & settings
		p.Put("/my/store-hours", h.UpdateStoreHours)
		p.Put("/my/settings", h.UpdateMerchantSettings)

		// Master selectable brands
		p.Get("/my/brands", h.ListMyBrands)
		p.Post("/my/brands", h.CreateMyBrand)

		// Global shipping (merchant — enforced by 'global_shipping' feature flag)
		p.Group(func(gs chi.Router) {
			gs.Use(RequireMerchantFeature(h.service.GetDB(), "global_shipping"))
			gs.Get("/my/global-shipping", h.GetMyGlobalShipping)
			gs.Put("/my/global-shipping", h.UpdateMyGlobalShipping)
			gs.Get("/my/global-products", h.GetMyGlobalProducts)
			gs.Put("/my/products/{productId}/global-shipping", h.UpdateProductGlobalShipping)
		})
	})
}

// ── helpers ─────────────────────────────────────────────────────────

func (h *RestaurantHandler) getMerchantIDForUser(r *http.Request) (uuid.UUID, error) {
	userID := middleware.GetUserID(r)
	merchant, err := h.service.GetMyRestaurant(r.Context(), userID)
	if err != nil || merchant == nil {
		return uuid.Nil, err
	}
	return merchant.ID, nil
}

func queryInt(r *http.Request, key string, def int) int {
	v := r.URL.Query().Get(key)
	if n, err := strconv.Atoi(v); err == nil && n > 0 {
		return n
	}
	return def
}

// ── Onboarding ──────────────────────────────────────────────────────

func (h *RestaurantHandler) CheckAvailability(w http.ResponseWriter, r *http.Request) {
	userID := h.effectiveOnboardingUserID(r)
	phone := r.URL.Query().Get("phone")
	tradeLicense := r.URL.Query().Get("trade_license")
	nid := r.URL.Query().Get("nid")

	res, err := h.service.CheckMerchantAvailability(r.Context(), userID, phone, tradeLicense, nid)
	if err != nil {
		restoFixFail(w, "CheckAvailability", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Availability checked", res)
}

func (h *RestaurantHandler) SubmitOnboarding(w http.ResponseWriter, r *http.Request) {
	userID := h.effectiveOnboardingUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	var req SubmitMerchantOnboardingRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.BusinessType == "grocery" {
		req.BusinessType = "grocery_mart"
	}
	app, err := h.service.SubmitMerchantOnboarding(r.Context(), userID, &req)
	if err != nil {
		restoFixFail(w, "SubmitOnboarding", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusCreated, "Application submitted", app)
}

// effectiveOnboardingUserID resolves the target merchant owner's user_id when an Admin is
// acting in Managed Merchant Mode (X-Manage-Merchant-ID), falling back to the caller's userID.
func (h *RestaurantHandler) effectiveOnboardingUserID(r *http.Request) uuid.UUID {
	callerID := middleware.GetUserID(r)
	if callerID == uuid.Nil {
		return uuid.Nil
	}
	if mid, ok := middleware.GetManagedMerchantID(r.Context()); ok && mid != uuid.Nil {
		if db := h.service.GetDB(); db != nil {
			var row struct {
				UserID string `gorm:"column:user_id"`
			}
			if err := db.WithContext(r.Context()).Raw(
				`SELECT user_id::text AS user_id FROM merchants WHERE id = ? AND deleted_at IS NULL LIMIT 1`,
				mid,
			).Scan(&row).Error; err == nil {
				if parsed, pErr := uuid.Parse(strings.TrimSpace(row.UserID)); pErr == nil && parsed != uuid.Nil {
					return parsed
				}
			}
		}
	}
	return callerID
}

func (h *RestaurantHandler) UpdateOnboarding(w http.ResponseWriter, r *http.Request) {
	userID := h.effectiveOnboardingUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	var req SubmitMerchantOnboardingRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.BusinessType == "grocery" {
		req.BusinessType = "grocery_mart"
	}
	app, err := h.service.UpdateMerchantOnboarding(r.Context(), userID, &req)
	if err != nil {
		restoFixFail(w, "UpdateOnboarding", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Application updated", MerchantOnboardingStatusResponse{
		MerchantOnboardingApplication: *app,
		MissingDocuments:              computeMerchantMissingDocs(app.Status, app.Documents),
	})
}

func (h *RestaurantHandler) GetMyOnboardingHistory(w http.ResponseWriter, r *http.Request) {
	userID := h.effectiveOnboardingUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	logs, err := h.service.GetMyOnboardingAuditLogs(r.Context(), userID)
	if err != nil {
		restoFixFail(w, "GetMyOnboardingHistory", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Onboarding history retrieved", logs)
}

func (h *RestaurantHandler) UploadOnboardingDoc(w http.ResponseWriter, r *http.Request) {
	userID := h.effectiveOnboardingUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	var req UploadMerchantDocRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UploadMerchantDoc(r.Context(), userID, &req); err != nil {
		restoFixFail(w, "UploadOnboardingDoc", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Document uploaded", nil)
}

// SubmitOnboardingForReview is the applicant's explicit "Submit for review" action.
func (h *RestaurantHandler) SubmitOnboardingForReview(w http.ResponseWriter, r *http.Request) {
	userID := h.effectiveOnboardingUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	app, err := h.service.SubmitMerchantOnboardingForReview(r.Context(), userID)
	if err != nil {
		restoFixFail(w, "SubmitOnboardingForReview", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Application submitted for review", MerchantOnboardingStatusResponse{
		MerchantOnboardingApplication: *app,
		MissingDocuments:              computeDynamicMerchantMissingDocs(r.Context(), h.service.GetDB(), app),
	})
}

func computeMerchantMissingDocs(status string, documents models.JSON) []string {
	if status == models.MerchantOnboardingApproved {
		return []string{}
	}
	missing := make([]string, 0)
	docs := make(map[string]string)
	if documents != nil {
		_ = json.Unmarshal(documents, &docs)
	}
	for _, reqDoc := range []string{"trade_license", "nid_front", "nid_back"} {
		val, exists := docs[reqDoc]
		if !exists || strings.TrimSpace(val) == "" {
			missing = append(missing, reqDoc)
		}
	}
	return missing
}

func (h *RestaurantHandler) GetOnboardingStatus(w http.ResponseWriter, r *http.Request) {
	userID := h.effectiveOnboardingUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	app, err := h.service.GetMyOnboardingStatus(r.Context(), userID)
	if err != nil || app == nil {
		response.Success(w, http.StatusOK, "No application submitted yet", nil)
		return
	}
	missing := computeDynamicMerchantMissingDocs(r.Context(), h.service.GetDB(), app)
	resp := MerchantOnboardingStatusResponse{
		MerchantOnboardingApplication: *app,
		MissingDocuments:              missing,
	}
	response.Success(w, http.StatusOK, "Onboarding status", resp)
}

func (h *RestaurantHandler) ReviewOnboarding(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	var req ReviewMerchantOnboardingRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.ReviewMerchantOnboarding(r.Context(), userID, &req); err != nil {
		restoFixFail(w, "ReviewOnboarding", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Application reviewed", nil)
}

// ── Analytics ───────────────────────────────────────────────────────

func (h *RestaurantHandler) GetAnalytics(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	days := queryInt(r, "days", 30)
	data, err := h.service.GetMerchantAnalytics(r.Context(), mid, days)
	if err != nil {
		restoFixFail(w, "GetAnalytics", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Analytics summary", data)
}

func (h *RestaurantHandler) GetTopItems(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	days := queryInt(r, "days", 30)
	limit := queryInt(r, "limit", 10)
	items, err := h.service.GetMerchantTopItems(r.Context(), mid, days, limit)
	if err != nil {
		restoFixFail(w, "GetTopItems", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Top selling items", items)
}

func (h *RestaurantHandler) GetRevenueChart(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	days := queryInt(r, "days", 30)
	chart, err := h.service.GetMerchantRevenueChart(r.Context(), mid, days)
	if err != nil {
		restoFixFail(w, "GetRevenueChart", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Revenue chart", chart)
}

func (h *RestaurantHandler) GetPeakHours(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	days := queryInt(r, "days", 30)
	data, err := h.service.GetMerchantPeakHours(r.Context(), mid, days)
	if err != nil {
		restoFixFail(w, "GetPeakHours", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Peak hours", data)
}

// ── Payouts ─────────────────────────────────────────────────────────

func (h *RestaurantHandler) GetPayoutSummary(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	data, err := h.service.GetMerchantPayoutSummary(r.Context(), mid)
	if err != nil {
		restoFixFail(w, "GetPayoutSummary", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Payout summary", data)
}

func (h *RestaurantHandler) RequestPayout(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	var req RequestPayoutRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	req.IdempotencyKey = strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	payout, err := h.service.RequestPayout(r.Context(), mid, &req)
	if err != nil {
		if pe, ok := finance.AsPayoutError(err); ok {
			response.Error(w, pe.HTTP, pe.Message, pe.Extra)
			return
		}
		restoFixFail(w, "RequestPayout", err, http.StatusBadRequest)
		return
	}
	if payout != nil && payout.Replayed {
		w.Header().Set("Idempotent-Replay", "true")
		response.Success(w, http.StatusOK, "Payout already requested", payout)
		return
	}
	response.Success(w, http.StatusCreated, "Payout requested", payout)
}

func (h *RestaurantHandler) GetPayoutStatement(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	from, to := finance.ParseStatementRange(r.URL.Query().Get("from"), r.URL.Query().Get("to"), time.Now())
	st, err := h.service.GetMerchantStatement(r.Context(), mid, from, to)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not build the statement")
		return
	}
	response.Success(w, http.StatusOK, "Settlement statement", st)
}

func (h *RestaurantHandler) CancelPayout(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	payoutID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid payout ID")
		return
	}
	if err := h.service.CancelPayout(r.Context(), mid, payoutID); err != nil {
		restoFixFail(w, "CancelPayout", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Payout cancelled", nil)
}

func (h *RestaurantHandler) GetPayoutHistory(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	statusFilter := strings.TrimSpace(r.URL.Query().Get("status"))
	limit := queryInt(r, "limit", 50)
	if limit > 100 {
		limit = 100
	}
	payouts, err := h.service.GetMerchantPayoutHistory(r.Context(), mid, statusFilter, limit)
	if err != nil {
		restoFixFail(w, "GetPayoutHistory", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Payout history", payouts)
}

func (h *RestaurantHandler) GetCommissionHistory(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	limit := queryInt(r, "limit", 50)
	if limit > 100 {
		limit = 100
	}
	entries, err := h.service.GetMerchantCommissionHistory(r.Context(), mid, limit)
	if err != nil {
		restoFixFail(w, "GetCommissionHistory", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Commission history", entries)
}

func (h *RestaurantHandler) GetPayoutAccounts(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	acct, err := h.service.GetPayoutAccounts(r.Context(), mid)
	if err != nil {
		restoFixFail(w, "GetPayoutAccounts", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Payout accounts retrieved", acct)
}

func (h *RestaurantHandler) UpdatePayoutAccounts(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	var req MerchantPayoutAccount
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidBody)
		return
	}
	updated, err := h.service.UpdatePayoutAccounts(r.Context(), mid, &req)
	if err != nil {
		restoFixFail(w, "UpdatePayoutAccounts", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Payout accounts saved", updated)
}

// ── Inventory ───────────────────────────────────────────────────────

func (h *RestaurantHandler) GetInventoryItems(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	data, err := h.service.GetInventoryItems(r.Context(), mid)
	if err != nil {
		restoFixFail(w, "GetInventoryItems", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Inventory overview", data)
}

func (h *RestaurantHandler) UpdateStock(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	var req UpdateStockRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.ProductID == uuid.Nil {
		response.Error(w, http.StatusBadRequest, "product_id is required")
		return
	}
	if strings.TrimSpace(req.Reason) == "" {
		req.Reason = "manual"
	}
	result, err := h.service.UpdateStock(r.Context(), mid, &req)
	if err != nil {
		if errors.Is(err, ErrInventoryProductNotFound) {
			response.Error(w, http.StatusNotFound, "Product not found")
			return
		}
		if errors.Is(err, ErrInvalidStockRequest) {
			restoFixFail(w, "UpdateStock", err, http.StatusBadRequest)
			return
		}
		restoFixFail(w, "UpdateStock", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Stock updated", result)
}

func (h *RestaurantHandler) GetStockAlerts(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	alerts, err := h.service.GetStockAlerts(r.Context(), mid)
	if err != nil {
		restoFixFail(w, "GetStockAlerts", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Stock alerts", alerts)
}

func (h *RestaurantHandler) GetStockLogs(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidProductID)
		return
	}
	limit := queryInt(r, "limit", 20)
	logs, err := h.service.GetStockLogs(r.Context(), mid, pid, limit)
	if err != nil {
		if errors.Is(err, ErrInventoryProductNotFound) {
			response.Error(w, http.StatusNotFound, "Product not found")
			return
		}
		restoFixFail(w, "GetStockLogs", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Stock logs", logs)
}

func (h *RestaurantHandler) UpdateLowStockThreshold(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	var req UpdateLowStockThresholdRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdateLowStockThreshold(r.Context(), mid, req.LowStockThreshold); err != nil {
		if errors.Is(err, ErrInvalidStockRequest) {
			restoFixFail(w, "UpdateLowStockThreshold", err, http.StatusBadRequest)
			return
		}
		restoFixFail(w, "UpdateLowStockThreshold", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Low stock threshold updated", UpdateLowStockThresholdResponse{
		LowStockThreshold: req.LowStockThreshold,
	})
}

// ── KDS & Merchant Menu ─────────────────────────────────────────────

func (h *RestaurantHandler) GetMyMenuAll(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	_ = SyncMasterCategoriesForMerchant(r.Context(), h.service.GetDB(), mid)
	menu, err := h.service.GetMerchantMenuAll(r.Context(), mid)
	if err != nil {
		restoFixFail(w, "GetMyMenuAll", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Merchant menu retrieved", menu)
}

// kitchenMerchant resolves the store for the KDS endpoints: the owner or an active manager /
// cashier / kitchen staff member. It writes the 403 itself and returns false when refused.
func (h *RestaurantHandler) kitchenMerchant(w http.ResponseWriter, r *http.Request, allowCashier bool) (uuid.UUID, bool) {
	access, err := h.service.ResolveMerchantAccess(r.Context(), middleware.GetUserID(r))
	if err != nil {
		restoFixFail(w, "kitchenMerchant", err, http.StatusInternalServerError)
		return uuid.Nil, false
	}
	if access == nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return uuid.Nil, false
	}
	switch access.Role {
	case restoFixRoleOwner, restoFixRoleManager, restoFixRoleKitchen:
	case restoFixRoleCashier:
		if !allowCashier {
			restoFixCoded(w, http.StatusForbidden, "role_forbidden", "Your staff role cannot do this", nil)
			return uuid.Nil, false
		}
	default:
		restoFixCoded(w, http.StatusForbidden, "role_forbidden", "Your staff role cannot do this", nil)
		return uuid.Nil, false
	}
	return access.MerchantID, true
}

func (h *RestaurantHandler) GetKDSOrders(w http.ResponseWriter, r *http.Request) {
	mid, ok := h.kitchenMerchant(w, r, true)
	if !ok {
		return
	}
	var err error
	orders, err := h.service.GetKDSOrders(r.Context(), mid)
	if err != nil {
		restoFixFail(w, "GetKDSOrders", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "KDS orders", orders)
}

func (h *RestaurantHandler) UpdatePrepTime(w http.ResponseWriter, r *http.Request) {
	mid, ok := h.kitchenMerchant(w, r, false)
	if !ok {
		return
	}
	oid, err := uuid.Parse(chi.URLParam(r, "orderId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req UpdatePrepTimeRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdateOrderPrepTime(r.Context(), mid, oid, req.PrepTimeMin); err != nil {
		restoFixFail(w, "UpdatePrepTime", err, http.StatusForbidden)
		return
	}
	response.Success(w, http.StatusOK, "Prep time updated", nil)
}

// ── Staff ───────────────────────────────────────────────────────────

func (h *RestaurantHandler) GetStaff(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	access, err := h.service.ResolveMerchantAccess(r.Context(), userID)
	if err != nil || access == nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	if !access.HasPermission("staff.view") {
		response.Error(w, http.StatusForbidden, "Missing staff.view permission")
		return
	}
	staff, err := h.service.GetStaff(r.Context(), access.MerchantID)
	if err != nil {
		restoFixFail(w, "GetStaff", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Staff list", staff)
}

func (h *RestaurantHandler) GetStaffMember(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	access, err := h.service.ResolveMerchantAccess(r.Context(), userID)
	if err != nil || access == nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	if !access.HasPermission("staff.view") {
		response.Error(w, http.StatusForbidden, "Missing staff.view permission")
		return
	}
	sid, err := uuid.Parse(chi.URLParam(r, "staffId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid staff ID")
		return
	}
	staff, err := h.service.GetStaffByID(r.Context(), access.MerchantID, sid)
	if err != nil {
		restoFixFail(w, "GetStaffMember", err, http.StatusNotFound)
		return
	}
	response.Success(w, http.StatusOK, "Staff member", staff)
}

func (h *RestaurantHandler) AddStaff(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	access, err := h.service.ResolveMerchantAccess(r.Context(), userID)
	if err != nil || access == nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	var req AddStaffRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	staff, inviteToken, err := h.service.AddStaff(r.Context(), access, userID, &req)
	if err != nil {
		restoFixFail(w, "AddStaff", err, http.StatusBadRequest)
		return
	}
	if inviteToken != "" {
		response.Success(w, http.StatusCreated, "Staff invitation created", map[string]interface{}{
			"staff":        staff,
			"invite_token": inviteToken,
		})
		return
	}
	response.Success(w, http.StatusCreated, "Staff added", staff)
}

func (h *RestaurantHandler) UpdateStaffMember(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	access, err := h.service.ResolveMerchantAccess(r.Context(), userID)
	if err != nil || access == nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	sid, err := uuid.Parse(chi.URLParam(r, "staffId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid staff ID")
		return
	}
	var req UpdateStaffRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidBody)
		return
	}
	if err := h.service.UpdateStaffMember(r.Context(), access, sid, &req); err != nil {
		restoFixFail(w, "UpdateStaffMember", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Staff updated", nil)
}

func (h *RestaurantHandler) RemoveStaff(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	access, err := h.service.ResolveMerchantAccess(r.Context(), userID)
	if err != nil || access == nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	sid, err := uuid.Parse(chi.URLParam(r, "staffId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid staff ID")
		return
	}
	if err := h.service.RemoveStaff(r.Context(), access, sid); err != nil {
		restoFixFail(w, "RemoveStaff", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Staff removed", nil)
}

func (h *RestaurantHandler) AcceptStaffInvite(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	var req AcceptStaffInviteRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	staff, err := h.service.AcceptStaffInvite(r.Context(), userID, req.Token)
	if err != nil {
		restoFixFail(w, "AcceptStaffInvite", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Invitation accepted", staff)
}

// ── Promotions ──────────────────────────────────────────────────────

func (h *RestaurantHandler) GetPromotions(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	promos, err := h.service.GetPromotions(r.Context(), mid)
	if err != nil {
		restoFixFail(w, "GetPromotions", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Promotions", promos)
}

func (h *RestaurantHandler) GetPromotion(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "promoId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid promotion ID")
		return
	}
	promo, err := h.service.GetPromotion(r.Context(), mid, pid)
	if err != nil {
		restoFixFail(w, "GetPromotion", err, http.StatusNotFound)
		return
	}
	response.Success(w, http.StatusOK, "Promotion retrieved", promo)
}

func (h *RestaurantHandler) CreatePromotion(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	var req CreatePromotionRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	promo, err := h.service.CreatePromotion(r.Context(), mid, &req)
	if err != nil {
		restoFixFail(w, "CreatePromotion", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusCreated, "Promotion created", promo)
}

func (h *RestaurantHandler) UpdatePromotion(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "promoId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid promotion ID")
		return
	}
	var req CreatePromotionRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	promo, err := h.service.UpdatePromotion(r.Context(), mid, pid, &req)
	if err != nil {
		restoFixFail(w, "UpdatePromotion", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Promotion updated", promo)
}

func (h *RestaurantHandler) TogglePromotion(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "promoId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid promotion ID")
		return
	}
	var body struct {
		Active bool `json:"active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidBody)
		return
	}
	// Verify ownership before mutating
	if _, getErr := h.service.GetPromotion(r.Context(), mid, pid); getErr != nil {
		response.Error(w, http.StatusNotFound, "Promotion not found for this store")
		return
	}
	if err := h.service.TogglePromotion(r.Context(), pid, body.Active); err != nil {
		restoFixFail(w, "TogglePromotion", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Promotion updated", nil)
}

func (h *RestaurantHandler) DeletePromotion(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "promoId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid promotion ID")
		return
	}
	if _, getErr := h.service.GetPromotion(r.Context(), mid, pid); getErr != nil {
		response.Error(w, http.StatusNotFound, "Promotion not found for this store")
		return
	}
	if err := h.service.DeletePromotion(r.Context(), pid); err != nil {
		restoFixFail(w, "DeletePromotion", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Promotion deleted", nil)
}

// ── Reviews ─────────────────────────────────────────────────────────

func (h *RestaurantHandler) GetMerchantReviews(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	limit := queryInt(r, "limit", 20)
	offset := queryInt(r, "offset", 0)
	reviews, err := h.service.GetMerchantReviews(r.Context(), mid, limit, offset)
	if err != nil {
		restoFixFail(w, "GetMerchantReviews", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Reviews", reviews)
}

func (h *RestaurantHandler) RespondToReview(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	rid, err := uuid.Parse(chi.URLParam(r, "reviewId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid review ID")
		return
	}
	var req ReviewResponseRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.RespondToReview(r.Context(), mid, rid, req.ResponseText); err != nil {
		restoFixFail(w, "RespondToReview", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Response saved", nil)
}

// ── Categories ──────────────────────────────────────────────────────

func (h *RestaurantHandler) GetCategoryTree(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	_ = SyncMasterCategoriesForMerchant(r.Context(), h.service.GetDB(), mid)
	tree, err := h.service.GetCategoryTree(r.Context(), mid)
	if err != nil {
		restoFixFail(w, "GetCategoryTree", err, http.StatusInternalServerError)
		return
	}
	vertical := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("vertical")))
	if vertical == "" {
		vertical = strings.ToLower(strings.TrimSpace(r.URL.Query().Get("service_slug")))
	}
	if vertical != "" && vertical != "all" {
		verticalMap := map[uuid.UUID]string{}
		var rows []struct {
			ID       uuid.UUID `gorm:"column:id"`
			Vertical string    `gorm:"column:vertical"`
		}
		_ = h.service.GetDB().WithContext(r.Context()).
			Table("merchant_categories").
			Select("id, COALESCE(vertical, 'food') AS vertical").
			Find(&rows).Error
		for _, row := range rows {
			verticalMap[row.ID] = strings.ToLower(strings.TrimSpace(row.Vertical))
		}
		tree = filterCategoryTreeByVertical(tree, vertical, verticalMap)
	}
	response.Success(w, http.StatusOK, "Category tree", tree)
}

func filterCategoryTreeByVertical(nodes []models.ProductCategory, vertical string, verticalMap map[uuid.UUID]string) []models.ProductCategory {
	out := make([]models.ProductCategory, 0, len(nodes))
	for _, n := range nodes {
		n.Children = filterCategoryTreeByVertical(n.Children, vertical, verticalMap)
		if n.MasterCategoryID == nil {
			out = append(out, n)
			continue
		}
		mv := verticalMap[*n.MasterCategoryID]
		matches := mv == "" || mv == vertical ||
			(vertical == "grocery" && mv == "grocery_mart") ||
			(vertical == "mart" && mv == "grocery_mart")
		if matches || len(n.Children) > 0 {
			out = append(out, n)
		}
	}
	return out
}

func (h *RestaurantHandler) CreateMerchantCategory(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	var req CreateCategoryRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	cat, err := h.service.CreateMerchantCategory(r.Context(), mid, &req)
	if err != nil {
		restoFixFail(w, "CreateMerchantCategory", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusCreated, "Category created", cat)
}

func (h *RestaurantHandler) UpdateMerchantCategory(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	cid, err := uuid.Parse(chi.URLParam(r, "catId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}
	var req UpdateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidBody)
		return
	}
	if err := h.service.UpdateMerchantCategory(r.Context(), mid, cid, &req); err != nil {
		restoFixFail(w, "UpdateMerchantCategory", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Category updated", nil)
}

func (h *RestaurantHandler) DeleteMerchantCategory(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	cid, err := uuid.Parse(chi.URLParam(r, "catId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}
	if err := h.service.DeleteMerchantCategory(r.Context(), mid, cid); err != nil {
		restoFixFail(w, "DeleteMerchantCategory", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Category deleted", nil)
}

// ── My Products (shorthand for authenticated merchant) ──────────────

func (h *RestaurantHandler) CreateMyProduct(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	var req CreateProductRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	req.MerchantID = mid
	product, err := h.service.CreateProduct(r.Context(), &req)
	if err != nil {
		restoFixFail(w, "CreateMyProduct", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusCreated, "Product created successfully", product)
}

func (h *RestaurantHandler) UpdateMyProduct(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidProductID)
		return
	}
	var req UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidBody)
		return
	}
	product, err := h.service.UpdateProduct(r.Context(), mid, pid, &req)
	if err != nil {
		restoFixFail(w, "UpdateMyProduct", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Product updated successfully", product)
}

func (h *RestaurantHandler) DeleteMyProduct(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "productId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidProductID)
		return
	}
	if err := h.service.DeleteProduct(r.Context(), mid, pid); err != nil {
		restoFixFail(w, "DeleteMyProduct", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Product deleted successfully", nil)
}

// ── Store Hours & Settings ──────────────────────────────────────────

func (h *RestaurantHandler) UpdateStoreHours(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	var req UpdateStoreHoursRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidBody)
		return
	}
	if err := h.service.UpdateStoreHours(r.Context(), mid, &req); err != nil {
		restoFixFail(w, "UpdateStoreHours", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Store hours updated", nil)
}

func (h *RestaurantHandler) UpdateMerchantSettings(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	var settings map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&settings); err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidBody)
		return
	}
	allowed := map[string]bool{
		"auto_accept_orders":  true,
		"kds_enabled":         true,
		"low_stock_threshold": true,
		"payout_method":       true,
		"payout_schedule":     true,
	}
	filtered := make(map[string]interface{})
	for k, v := range settings {
		if allowed[k] {
			filtered[k] = v
		}
	}
	if len(filtered) == 0 {
		response.Error(w, http.StatusBadRequest, "No valid settings provided")
		return
	}
	if err := h.service.UpdateMerchantSettings(r.Context(), mid, filtered); err != nil {
		restoFixFail(w, "UpdateMerchantSettings", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Settings updated", nil)
}

// logVATOverrideAudit records an immutable activity_logs entry every time a store or product VAT%
// override changes (Part 3 Task 2 compliance requirement: every VAT override change must be audited).
func (h *RestaurantHandler) logVATOverrideAudit(r *http.Request, entityType string, entityID uuid.UUID, newValue *float64) {
	db := h.service.GetDB()
	if db == nil {
		return
	}
	uid := middleware.GetUserID(r)
	userName := "Merchant"
	if uid != uuid.Nil {
		_ = db.WithContext(r.Context()).Raw(`SELECT COALESCE(full_name, 'Merchant') FROM users WHERE id = ?`, uid).Scan(&userName).Error
	}
	valText := "inherit (null)"
	if newValue != nil {
		valText = fmt.Sprintf("%v%%", *newValue)
	}
	details := fmt.Sprintf("VAT rate override for %s set to %s", entityType, valText)
	_ = db.WithContext(r.Context()).Exec(`
		INSERT INTO activity_logs (id, user_id, user_name, user_role, action, details, entity_type, entity_id, badge, badge_color, created_at)
		VALUES (gen_random_uuid(), ?, ?, 'merchant', 'vat_rate_override_changed', ?, ?, ?, 'TAX', 'amber', now())
	`, uid, userName, details, entityType, entityID).Error
}
