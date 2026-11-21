package restaurant

import (
	"encoding/json"
	"errors"
	"log"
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
		p.Post("/onboarding/docs", h.UploadOnboardingDoc)
		p.Post("/onboarding/submit", h.SubmitOnboardingForReview)
		p.Get("/onboarding/status", h.GetOnboardingStatus)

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
		p.Post("/my/categories", h.CreateMerchantCategory)
		p.Put("/my/categories/{catId}", h.UpdateMerchantCategory)
		p.Delete("/my/categories/{catId}", h.DeleteMerchantCategory)

		// Products (my restaurant shorthand)
		p.Post("/my/products", h.CreateMyProduct)
		p.Put("/my/products/{productId}", h.UpdateMyProduct)
		p.Delete("/my/products/{productId}", h.DeleteMyProduct)

		// Store hours & settings
		p.Put("/my/store-hours", h.UpdateStoreHours)
		p.Put("/my/settings", h.UpdateMerchantSettings)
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
	userID := middleware.GetUserID(r)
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
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	var req SubmitMerchantOnboardingRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	app, err := h.service.SubmitMerchantOnboarding(r.Context(), userID, &req)
	if err != nil {
		restoFixFail(w, "SubmitOnboarding", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusCreated, "Application submitted | আবেদন জমা দেওয়া হয়েছে", app)
}

func (h *RestaurantHandler) UploadOnboardingDoc(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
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
	response.Success(w, http.StatusOK, "Document uploaded | নথি আপলোড হয়েছে", nil)
}

// SubmitOnboardingForReview is the applicant's explicit "Submit for review" action.
func (h *RestaurantHandler) SubmitOnboardingForReview(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	app, err := h.service.SubmitMerchantOnboardingForReview(r.Context(), userID)
	if err != nil {
		restoFixFail(w, "SubmitOnboardingForReview", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Application submitted for review | আবেদন রিভিউয়ের জন্য জমা হয়েছে", MerchantOnboardingStatusResponse{
		MerchantOnboardingApplication: *app,
		MissingDocuments:              computeMerchantMissingDocs(app.Status, app.Documents),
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
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, restoFixMsgUnauthorized)
		return
	}
	app, err := h.service.GetMyOnboardingStatus(r.Context(), userID)
	if err != nil || app == nil {
		response.Success(w, http.StatusOK, "No application submitted yet | কোনো আবেদন পাওয়া যায়নি", nil)
		return
	}
	missing := computeMerchantMissingDocs(app.Status, app.Documents)
	resp := MerchantOnboardingStatusResponse{
		MerchantOnboardingApplication: *app,
		MissingDocuments:              missing,
	}
	response.Success(w, http.StatusOK, "Onboarding status | অনবোর্ডিং স্ট্যাটাস প্রাপ্ত হয়েছে", resp)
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
	response.Success(w, http.StatusOK, "Application reviewed | আবেদন পর্যালোচনা করা হয়েছে", nil)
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
	response.Success(w, http.StatusOK, "Analytics summary | অ্যানালিটিক্স সারাংশ", data)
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
	response.Success(w, http.StatusOK, "Top selling items | সর্বোচ্চ বিক্রিত আইটেম", items)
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
	response.Success(w, http.StatusOK, "Revenue chart | আয়ের চার্ট", chart)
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
	response.Success(w, http.StatusOK, "Peak hours | ব্যস্ততম সময়", data)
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
	response.Success(w, http.StatusOK, "Payout summary | পে-আউট সারাংশ", data)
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
		response.Success(w, http.StatusOK, "Payout already requested | পেআউট অনুরোধ ইতিমধ্যে করা হয়েছে", payout)
		return
	}
	response.Success(w, http.StatusCreated, "Payout requested | পেআউট অনুরোধ সফল হয়েছে", payout)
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
		response.Error(w, http.StatusInternalServerError, "Could not build the statement | স্টেটমেন্ট তৈরি করা যায়নি")
		return
	}
	response.Success(w, http.StatusOK, "Settlement statement | সেটেলমেন্ট স্টেটমেন্ট", st)
}

func (h *RestaurantHandler) CancelPayout(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	payoutID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid payout ID | পেআউটের আইডি সঠিক নয়")
		return
	}
	if err := h.service.CancelPayout(r.Context(), mid, payoutID); err != nil {
		restoFixFail(w, "CancelPayout", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Payout cancelled | পেআউট অনুরোধ বাতিল করা হয়েছে", nil)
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
	response.Success(w, http.StatusOK, "Payout history | পেআউট ইতিহাস", payouts)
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
	response.Success(w, http.StatusOK, "Commission history | কমিশন ইতিহাস", entries)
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
	response.Success(w, http.StatusOK, "Payout accounts retrieved | পেআউট অ্যাকাউন্ট প্রাপ্ত হয়েছে", acct)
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
	response.Success(w, http.StatusOK, "Payout accounts saved | পেআউট অ্যাকাউন্ট সংরক্ষণ করা হয়েছে", updated)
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
	response.Success(w, http.StatusOK, "Inventory overview | ইনভেন্টরি ওভারভিউ", data)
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
		response.Error(w, http.StatusBadRequest, "product_id is required | পণ্যের আইডি আবশ্যক")
		return
	}
	if strings.TrimSpace(req.Reason) == "" {
		req.Reason = "manual"
	}
	result, err := h.service.UpdateStock(r.Context(), mid, &req)
	if err != nil {
		if errors.Is(err, ErrInventoryProductNotFound) {
			response.Error(w, http.StatusNotFound, "Product not found | পণ্য পাওয়া যায়নি")
			return
		}
		if errors.Is(err, ErrInvalidStockRequest) {
			restoFixFail(w, "UpdateStock", err, http.StatusBadRequest)
			return
		}
		restoFixFail(w, "UpdateStock", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Stock updated | স্টক আপডেট করা হয়েছে", result)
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
	response.Success(w, http.StatusOK, "Stock alerts | স্টক অ্যালার্ট", alerts)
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
			response.Error(w, http.StatusNotFound, "Product not found | পণ্য পাওয়া যায়নি")
			return
		}
		restoFixFail(w, "GetStockLogs", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Stock logs | স্টক লগ", logs)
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
	response.Success(w, http.StatusOK, "Low stock threshold updated | লো-স্টক সীমা আপডেট করা হয়েছে", UpdateLowStockThresholdResponse{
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
	menu, err := h.service.GetMerchantMenuAll(r.Context(), mid)
	if err != nil {
		restoFixFail(w, "GetMyMenuAll", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Merchant menu retrieved | মার্চেন্ট মেনু প্রাপ্ত হয়েছে", menu)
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
			restoFixCoded(w, http.StatusForbidden, "role_forbidden", "Your staff role cannot do this | আপনার স্টাফ ভূমিকায় এটি করা যাবে না", nil)
			return uuid.Nil, false
		}
	default:
		restoFixCoded(w, http.StatusForbidden, "role_forbidden", "Your staff role cannot do this | আপনার স্টাফ ভূমিকায় এটি করা যাবে না", nil)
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
	response.Success(w, http.StatusOK, "KDS orders | কেডিএস অর্ডারসমূহ", orders)
}

func (h *RestaurantHandler) UpdatePrepTime(w http.ResponseWriter, r *http.Request) {
	mid, ok := h.kitchenMerchant(w, r, false)
	if !ok {
		return
	}
	oid, err := uuid.Parse(chi.URLParam(r, "orderId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID | অর্ডারের আইডি সঠিক নয়")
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
	response.Success(w, http.StatusOK, "Prep time updated | প্রস্তুতির সময় আপডেট করা হয়েছে", nil)
}

// ── Staff ───────────────────────────────────────────────────────────

func (h *RestaurantHandler) GetStaff(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	staff, err := h.service.GetStaff(r.Context(), mid)
	if err != nil {
		restoFixFail(w, "GetStaff", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Staff list | কর্মী তালিকা", staff)
}

func (h *RestaurantHandler) AddStaff(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	var req AddStaffRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	staff, err := h.service.AddStaff(r.Context(), mid, &req)
	if err != nil {
		restoFixFail(w, "AddStaff", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusCreated, "Staff added | কর্মী যোগ করা হয়েছে", staff)
}

func (h *RestaurantHandler) UpdateStaffMember(w http.ResponseWriter, r *http.Request) {
	sid, err := uuid.Parse(chi.URLParam(r, "staffId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid staff ID | স্টাফের আইডি সঠিক নয়")
		return
	}
	var req UpdateStaffRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidBody)
		return
	}
	if err := h.service.UpdateStaffMember(r.Context(), sid, &req); err != nil {
		restoFixFail(w, "UpdateStaffMember", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Staff updated | কর্মী তথ্য আপডেট করা হয়েছে", nil)
}

func (h *RestaurantHandler) RemoveStaff(w http.ResponseWriter, r *http.Request) {
	sid, err := uuid.Parse(chi.URLParam(r, "staffId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid staff ID | স্টাফের আইডি সঠিক নয়")
		return
	}
	if err := h.service.RemoveStaff(r.Context(), sid); err != nil {
		restoFixFail(w, "RemoveStaff", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Staff removed | কর্মী অপসারণ করা হয়েছে", nil)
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
	response.Success(w, http.StatusOK, "Promotions | প্রমোশন তালিকা", promos)
}

func (h *RestaurantHandler) GetPromotion(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "promoId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid promotion ID | প্রোমোশনের আইডি সঠিক নয়")
		return
	}
	promo, err := h.service.GetPromotion(r.Context(), mid, pid)
	if err != nil {
		restoFixFail(w, "GetPromotion", err, http.StatusNotFound)
		return
	}
	response.Success(w, http.StatusOK, "Promotion retrieved | প্রমোশন তথ্য", promo)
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
	response.Success(w, http.StatusCreated, "Promotion created | প্রমোশন তৈরি হয়েছে", promo)
}

func (h *RestaurantHandler) UpdatePromotion(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	pid, err := uuid.Parse(chi.URLParam(r, "promoId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid promotion ID | প্রোমোশনের আইডি সঠিক নয়")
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
	response.Success(w, http.StatusOK, "Promotion updated | প্রমোশন আপডেট হয়েছে", promo)
}

func (h *RestaurantHandler) TogglePromotion(w http.ResponseWriter, r *http.Request) {
	pid, err := uuid.Parse(chi.URLParam(r, "promoId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid promotion ID | প্রোমোশনের আইডি সঠিক নয়")
		return
	}
	var body struct {
		Active bool `json:"active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidBody)
		return
	}
	if err := h.service.TogglePromotion(r.Context(), pid, body.Active); err != nil {
		restoFixFail(w, "TogglePromotion", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Promotion updated | প্রমোশন আপডেট হয়েছে", nil)
}

func (h *RestaurantHandler) DeletePromotion(w http.ResponseWriter, r *http.Request) {
	pid, err := uuid.Parse(chi.URLParam(r, "promoId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid promotion ID | প্রোমোশনের আইডি সঠিক নয়")
		return
	}
	if err := h.service.DeletePromotion(r.Context(), pid); err != nil {
		restoFixFail(w, "DeletePromotion", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Promotion deleted | প্রমোশন মুছে ফেলা হয়েছে", nil)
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
	response.Success(w, http.StatusOK, "Reviews | রিভিউ তালিকা", reviews)
}

func (h *RestaurantHandler) RespondToReview(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	rid, err := uuid.Parse(chi.URLParam(r, "reviewId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid review ID | রিভিউয়ের আইডি সঠিক নয়")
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
	response.Success(w, http.StatusOK, "Response saved | উত্তর সংরক্ষিত হয়েছে", nil)
}

// ── Categories ──────────────────────────────────────────────────────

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
	response.Success(w, http.StatusCreated, "Category created | ক্যাটাগরি তৈরি হয়েছে", cat)
}

func (h *RestaurantHandler) UpdateMerchantCategory(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	cid, err := uuid.Parse(chi.URLParam(r, "catId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID | ক্যাটাগরির আইডি সঠিক নয়")
		return
	}
	var req UpdateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, restoFixMsgInvalidBody)
		return
	}
	if err := h.service.UpdateMerchantCategory(r.Context(), mid, cid, &req); err != nil {
		log.Printf("[merchant] UpdateMerchantCategory: %v", err)
		response.Error(w, http.StatusNotFound, "Category not found or access denied | ক্যাটাগরি পাওয়া যায়নি বা অনুমতি নেই")
		return
	}
	response.Success(w, http.StatusOK, "Category updated | ক্যাটাগরি আপডেট হয়েছে", nil)
}

func (h *RestaurantHandler) DeleteMerchantCategory(w http.ResponseWriter, r *http.Request) {
	mid, err := h.getMerchantIDForUser(r)
	if err != nil || mid == uuid.Nil {
		response.Error(w, http.StatusForbidden, restoFixMsgMerchantNotFound)
		return
	}
	cid, err := uuid.Parse(chi.URLParam(r, "catId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID | ক্যাটাগরির আইডি সঠিক নয়")
		return
	}
	if err := h.service.DeleteMerchantCategory(r.Context(), mid, cid); err != nil {
		log.Printf("[merchant] DeleteMerchantCategory: %v", err)
		response.Error(w, http.StatusNotFound, "Category not found or access denied | ক্যাটাগরি পাওয়া যায়নি বা অনুমতি নেই")
		return
	}
	response.Success(w, http.StatusOK, "Category deleted | ক্যাটাগরি মুছে ফেলা হয়েছে", nil)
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
	response.Success(w, http.StatusCreated, "Product created successfully | পণ্য সফলভাবে তৈরি হয়েছে", product)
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
	response.Success(w, http.StatusOK, "Product updated successfully | পণ্য সফলভাবে আপডেট হয়েছে", product)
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
	response.Success(w, http.StatusOK, "Product deleted successfully | পণ্য সফলভাবে মুছে ফেলা হয়েছে", nil)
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
	response.Success(w, http.StatusOK, "Store hours updated | স্টোরের সময়সূচি আপডেট করা হয়েছে", nil)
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
		response.Error(w, http.StatusBadRequest, "No valid settings provided | কোনো বৈধ সেটিংস দেওয়া হয়নি")
		return
	}
	if err := h.service.UpdateMerchantSettings(r.Context(), mid, filtered); err != nil {
		restoFixFail(w, "UpdateMerchantSettings", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Settings updated | সেটিংস আপডেট করা হয়েছে", nil)
}
