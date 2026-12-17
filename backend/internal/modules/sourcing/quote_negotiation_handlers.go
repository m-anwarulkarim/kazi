package sourcing

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// --- Admin Handlers ---

func (h *Handler) AdminGetNegotiation(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid quotation id")
		return
	}
	row, err := h.fetchOrderRow(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "quotation not found")
		return
	}
	resp, err := h.buildNegotiationResponse(r.Context(), row, true, "admin")
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "", resp)
}

func (h *Handler) AdminCounterOffer(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid quotation id")
		return
	}
	var in CounterOfferInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	row, err := h.fetchOrderRow(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "quotation not found")
		return
	}
	uid := middleware.GetUserID(r)
	name := loadActorName(r.Context(), h.engine.db, uid, "KAZI Quote Agent")
	resp, err := h.executeCounterOffer(r.Context(), row, "admin", "admin", &uid, name, in)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Counter-offer sent", resp)
}

func (h *Handler) AdminDecision(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid quotation id")
		return
	}
	var in DecisionInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	row, err := h.fetchOrderRow(r.Context(), id)
	if err != nil {
		response.Error(w, http.StatusNotFound, "quotation not found")
		return
	}
	uid := middleware.GetUserID(r)
	name := loadActorName(r.Context(), h.engine.db, uid, "KAZI Quote Agent")
	resp, err := h.executeDecision(r.Context(), row, "admin", "admin", &uid, name, in)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Quotation updated", resp)
}

// --- Customer Handlers (IDOR-checked, X-Ray STRIPPED) ---

func (h *Handler) authorizeCustomerOrder(r *http.Request, row *rawNegotiationRow) bool {
	uid := middleware.GetUserID(r)
	if uid != uuid.Nil && row.CustomerID != nil && *row.CustomerID == uid {
		return true
	}
	gt := strings.TrimSpace(r.URL.Query().Get("guest_token"))
	if gt == "" {
		gt = strings.TrimSpace(r.Header.Get("X-Guest-Token"))
	}
	return gt != "" && row.GuestToken != "" && gt == row.GuestToken
}

func (h *Handler) CustomerListQuotations(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var rows []rawNegotiationRow
	_ = h.engine.db.WithContext(r.Context()).Raw(
		negotiationSelectCols+` WHERE customer_id = ? AND merchant_id IS NULL ORDER BY updated_at DESC LIMIT 50`, uid,
	).Scan(&rows).Error
	items := make([]QuotationOrderSummary, 0, len(rows))
	for i := range rows {
		res, _ := h.buildNegotiationResponse(r.Context(), &rows[i], false, "buyer")
		if res != nil {
			items = append(items, res.Order)
		}
	}
	response.Success(w, http.StatusOK, "", map[string]any{"quotations": items})
}

func (h *Handler) CustomerGetNegotiation(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid quotation id")
		return
	}
	row, err := h.fetchOrderRow(r.Context(), id)
	if err != nil || !h.authorizeCustomerOrder(r, row) {
		response.Error(w, http.StatusNotFound, "quotation not found")
		return
	}
	resp, err := h.buildNegotiationResponse(r.Context(), row, false, "buyer")
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "", resp)
}

func (h *Handler) CustomerCounterOffer(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid quotation id")
		return
	}
	row, err := h.fetchOrderRow(r.Context(), id)
	if err != nil || !h.authorizeCustomerOrder(r, row) {
		response.Error(w, http.StatusNotFound, "quotation not found")
		return
	}
	var in CounterOfferInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	uid := middleware.GetUserID(r)
	var actorPtr *uuid.UUID
	if uid != uuid.Nil {
		actorPtr = &uid
	}
	name := loadActorName(r.Context(), h.engine.db, uid, "Customer")
	resp, err := h.executeCounterOffer(r.Context(), row, "customer", "buyer", actorPtr, name, in)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Counter-offer submitted", resp)
}

func (h *Handler) CustomerDecision(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid quotation id")
		return
	}
	row, err := h.fetchOrderRow(r.Context(), id)
	if err != nil || !h.authorizeCustomerOrder(r, row) {
		response.Error(w, http.StatusNotFound, "quotation not found")
		return
	}
	var in DecisionInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	uid := middleware.GetUserID(r)
	var actorPtr *uuid.UUID
	if uid != uuid.Nil {
		actorPtr = &uid
	}
	name := loadActorName(r.Context(), h.engine.db, uid, "Customer")
	resp, err := h.executeDecision(r.Context(), row, "customer", "buyer", actorPtr, name, in)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Quotation updated", resp)
}

// --- Merchant Handlers (Managed-Merchant aware, IDOR-checked, X-Ray STRIPPED) ---

func (h *Handler) MerchantListQuotations(w http.ResponseWriter, r *http.Request) {
	merchant, err := h.resolveMerchantForActor(r.Context(), middleware.GetUserID(r))
	if err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}
	var rows []rawNegotiationRow
	_ = h.engine.db.WithContext(r.Context()).Raw(
		negotiationSelectCols+` WHERE merchant_id = ? ORDER BY updated_at DESC LIMIT 50`, merchant.ID,
	).Scan(&rows).Error
	items := make([]QuotationOrderSummary, 0, len(rows))
	for i := range rows {
		res, _ := h.buildNegotiationResponse(r.Context(), &rows[i], false, "buyer")
		if res != nil {
			items = append(items, res.Order)
		}
	}
	response.Success(w, http.StatusOK, "", map[string]any{"quotations": items})
}

func (h *Handler) MerchantGetNegotiation(w http.ResponseWriter, r *http.Request) {
	merchant, err := h.resolveMerchantForActor(r.Context(), middleware.GetUserID(r))
	if err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid quotation id")
		return
	}
	row, err := h.fetchOrderRow(r.Context(), id)
	if err != nil || row.MerchantID == nil || *row.MerchantID != merchant.ID {
		response.Error(w, http.StatusNotFound, "quotation not found")
		return
	}
	resp, err := h.buildNegotiationResponse(r.Context(), row, false, "buyer")
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "", resp)
}

func (h *Handler) MerchantCounterOffer(w http.ResponseWriter, r *http.Request) {
	merchant, err := h.resolveMerchantForActor(r.Context(), middleware.GetUserID(r))
	if err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid quotation id")
		return
	}
	row, err := h.fetchOrderRow(r.Context(), id)
	if err != nil || row.MerchantID == nil || *row.MerchantID != merchant.ID {
		response.Error(w, http.StatusNotFound, "quotation not found")
		return
	}
	var in CounterOfferInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	uid := middleware.GetUserID(r)
	name := loadMerchantDisplayName(r.Context(), h.engine.db, merchant.ID, loadActorName(r.Context(), h.engine.db, uid, "Merchant"))
	resp, err := h.executeCounterOffer(r.Context(), row, "merchant", "buyer", &uid, name, in)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Counter-offer submitted", resp)
}

func (h *Handler) MerchantDecision(w http.ResponseWriter, r *http.Request) {
	merchant, err := h.resolveMerchantForActor(r.Context(), middleware.GetUserID(r))
	if err != nil {
		response.Error(w, http.StatusForbidden, err.Error())
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid quotation id")
		return
	}
	row, err := h.fetchOrderRow(r.Context(), id)
	if err != nil || row.MerchantID == nil || *row.MerchantID != merchant.ID {
		response.Error(w, http.StatusNotFound, "quotation not found")
		return
	}
	var in DecisionInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	uid := middleware.GetUserID(r)
	name := loadMerchantDisplayName(r.Context(), h.engine.db, merchant.ID, loadActorName(r.Context(), h.engine.db, uid, "Merchant"))
	resp, err := h.executeDecision(r.Context(), row, "merchant", "buyer", &uid, name, in)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Quotation updated", resp)
}
