package admin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/order"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"gorm.io/gorm"
)

var validOrderFilterStatuses = map[string]bool{
	"": true, "all": true, "placed": true, "new": true, "pending": true,
	"assigned": true, "rider_assigned": true, "confirmed": true,
	"preparing": true, "ready": true, "ready_for_pickup": true,
	"picked_up": true, "on_the_way": true, "delivered": true,
	"cancelled": true, "canceled": true, "refunded": true,
}

func (h *AdminHandler) GetOverview(w http.ResponseWriter, r *http.Request) {
	scope := OverviewScope{
		CurrencyCode:   "USD",
		CurrencySymbol: "$",
		Timezone:       "UTC",
	}

	if gc := middleware.GetGeoContext(r); gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		cid := gc.CountryID
		scope.CountryID = &cid
		scope.CountryCode = gc.CountryCode

		if db := h.service.GetDB(); db != nil {
			var row struct {
				Code           string `gorm:"column:code"`
				CurrencyCode   string `gorm:"column:currency_code"`
				CurrencySymbol string `gorm:"column:currency_symbol"`
				Timezone       string `gorm:"column:timezone"`
			}
			err := db.WithContext(r.Context()).Raw(`
				SELECT code,
				       COALESCE(NULLIF(currency_code, ''), NULLIF(currency, ''), 'USD') AS currency_code,
				       COALESCE(currency_symbol, '') AS currency_symbol,
				       COALESCE(NULLIF(timezone, ''), 'UTC') AS timezone
				FROM countries
				WHERE id = ?`, cid).Scan(&row).Error
			if err == nil && row.Code != "" {
				scope.CountryCode = row.Code
				scope.CurrencyCode = strings.ToUpper(strings.TrimSpace(row.CurrencyCode))
				scope.CurrencySymbol = strings.TrimSpace(row.CurrencySymbol)
				scope.Timezone = strings.TrimSpace(row.Timezone)
			}
		}

		if scope.CurrencyCode == "" && gc.Country != nil {
			if cur := strings.ToUpper(strings.TrimSpace(gc.Country.CurrencyCode)); cur != "" {
				scope.CurrencyCode = cur
			} else if cur := strings.ToUpper(strings.TrimSpace(gc.Country.Currency)); cur != "" {
				scope.CurrencyCode = cur
			}
		}
		if scope.CurrencySymbol == "" && gc.Country != nil {
			scope.CurrencySymbol = strings.TrimSpace(gc.Country.CurrencySymbol)
		}
		if scope.Timezone == "" && gc.Country != nil && gc.Country.Timezone != nil {
			scope.Timezone = strings.TrimSpace(*gc.Country.Timezone)
		}
		if scope.CurrencyCode == "" {
			scope.CurrencyCode = "USD"
		}
		if scope.Timezone == "" {
			scope.Timezone = "UTC"
		}
	}

	cacheKey := "overview:global"
	if scope.CountryID != nil {
		cacheKey = "overview:" + scope.CountryID.String()
	}
	cached, err := dashboardCache.get(r.Context(), cacheKey, overviewCacheTTL, func(ctx context.Context) (any, error) {
		return h.service.GetOverview(ctx, scope)
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load admin overview", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Admin overview loaded successfully", cached)
}

func (h *AdminHandler) GetOrders(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	q := OrderListQuery{
		Status:        qs.Get("status"),
		Search:        qs.Get("search"),
		PaymentMethod: qs.Get("payment_method"),
		PaymentStatus: qs.Get("payment_status"),
		MerchantID:    qs.Get("merchant_id"),
		DateFrom:      qs.Get("date_from"),
		DateTo:        qs.Get("date_to"),
		Archived:      qs.Get("archived") == "1" || qs.Get("archived") == "true",
	}
	if gc := middleware.GetGeoContext(r); gc != nil && !gc.IsGlobal && gc.CountryID != uuid.Nil {
		cid := gc.CountryID
		q.CountryID = &cid
	}
	if p, err := strconv.Atoi(qs.Get("page")); err == nil {
		q.Page = p
	}
	if l, err := strconv.Atoi(qs.Get("limit")); err == nil {
		q.Limit = l
	}
	if exportStr := qs.Get("export"); exportStr == "true" || exportStr == "1" {
		q.IsExport = true
	} else if isExportStr := qs.Get("is_export"); isExportStr == "true" || isExportStr == "1" {
		q.IsExport = true
	}

	if !validOrderFilterStatuses[strings.ToLower(strings.TrimSpace(q.Status))] {
		response.Error(w, http.StatusBadRequest, fmt.Sprintf("Invalid status filter: %q", q.Status))
		return
	}

	data, err := h.service.GetOrders(r.Context(), q)
	if err != nil {
		if errors.Is(err, ErrInvalidOrderStatus) || errors.Is(err, ErrInvalidDateRange) || errors.Is(err, ErrInvalidDateFormat) {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to fetch orders", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Orders retrieved", data)
}

func (h *AdminHandler) GetOrderDetail(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	data, err := h.service.GetOrderDetail(r.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || strings.Contains(strings.ToLower(err.Error()), "not found") {
			response.Error(w, http.StatusNotFound, "Order not found", err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to retrieve order detail", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Order detail retrieved", data)
}

func (h *AdminHandler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req UpdateOrderStatusRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdateOrderStatus(r.Context(), id, &req); err != nil {
		var trErr *order.TransitionError
		switch {
		case errors.As(err, &trErr):
			response.Error(w, http.StatusConflict, trErr.Msg)
		case errors.Is(err, ErrInvalidOrderStatus):
			response.Error(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, gorm.ErrRecordNotFound) || err.Error() == "order not found":
			response.Error(w, http.StatusNotFound, "Order not found")
		default:
			response.Error(w, http.StatusInternalServerError, "Failed to update status", err.Error())
		}
		return
	}
	response.Success(w, http.StatusOK, "Order status updated successfully", nil)
}

func (h *AdminHandler) UpdatePaymentStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req UpdatePaymentStatusRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdatePaymentStatus(r.Context(), id, &req); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || strings.Contains(strings.ToLower(err.Error()), "not found") {
			response.Error(w, http.StatusNotFound, "Order not found")
			return
		}
		if errors.Is(err, ErrInvalidPaymentStatus) || strings.Contains(strings.ToLower(err.Error()), "invalid") || strings.Contains(strings.ToLower(err.Error()), "cannot") {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to update payment status", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Payment status updated successfully", nil)
}

func (h *AdminHandler) UpdateCallStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req UpdateCallStatusRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdateCallStatus(r.Context(), id, &req); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || strings.Contains(strings.ToLower(err.Error()), "not found") {
			response.Error(w, http.StatusNotFound, "Order not found")
			return
		}
		if strings.Contains(strings.ToLower(err.Error()), "invalid") {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to update call notes", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Call status and notes updated", nil)
}

// UpdateOrderField backs the order-detail inline double-click-to-edit UI
// (customer_name, customer_phone, delivery_address, total_amount).
func (h *AdminHandler) UpdateOrderField(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	var req UpdateOrderFieldRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdateOrderField(r.Context(), id, &req); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || strings.Contains(strings.ToLower(err.Error()), "not found") {
			response.Error(w, http.StatusNotFound, "Order not found")
			return
		}
		if strings.Contains(strings.ToLower(err.Error()), "not editable") ||
			strings.Contains(strings.ToLower(err.Error()), "cannot be empty") ||
			strings.Contains(strings.ToLower(err.Error()), "invalid") ||
			strings.Contains(strings.ToLower(err.Error()), "too long") ||
			strings.Contains(strings.ToLower(err.Error()), "must be a non-negative number") {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to update order field", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Order updated", nil)
}

func (h *AdminHandler) UpdateOrderItemQuantity(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	itemID, err := uuid.Parse(chi.URLParam(r, "itemId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid item ID")
		return
	}
	var req UpdateOrderItemRequest
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.service.UpdateOrderItemQuantity(r.Context(), orderID, itemID, req.Quantity); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "not found") {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Order item quantity updated", nil)
}

func (h *AdminHandler) RemoveOrderItem(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid order ID")
		return
	}
	itemID, err := uuid.Parse(chi.URLParam(r, "itemId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid item ID")
		return
	}
	if err := h.service.RemoveOrderItem(r.Context(), orderID, itemID); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "not found") {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Order item removed", nil)
}

func (h *AdminHandler) ListReviews(w http.ResponseWriter, r *http.Request) {
	qs := r.URL.Query()
	q := ReviewListQuery{TargetType: qs.Get("target_type")}
	if p, err := strconv.Atoi(qs.Get("page")); err == nil {
		q.Page = p
	}
	if l, err := strconv.Atoi(qs.Get("limit")); err == nil {
		q.Limit = l
	}
	if fv := qs.Get("flagged"); fv != "" {
		flagged := fv == "1" || fv == "true"
		q.Flagged = &flagged
	}
	data, err := h.service.ListReviews(r.Context(), q)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load reviews", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Reviews retrieved", data)
}

func (h *AdminHandler) SetReviewFlag(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid review ID")
		return
	}
	var req struct {
		IsFlagged bool `json:"is_flagged"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}
	if err := h.service.SetReviewFlag(r.Context(), id, req.IsFlagged); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Review not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to update review", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Review updated", nil)
}

func (h *AdminHandler) DeleteReview(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid review ID")
		return
	}
	if err := h.service.DeleteReview(r.Context(), id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Review not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to delete review", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Review deleted", nil)
}
