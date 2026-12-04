package restaurant

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
)

// requireApprovedStore keeps a merchant whose store is still pending approval read-only:
// they can browse their dashboard and edit their onboarding application, but cannot change
// the live store (menu, busy mode). Admins are never blocked.
func (h *RestaurantHandler) requireApprovedStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isAdminRole(middleware.GetUserRole(r)) {
			next.ServeHTTP(w, r)
			return
		}
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			next.ServeHTTP(w, r) // the handler reports the malformed id itself
			return
		}
		m, err := h.service.GetRestaurantByID(r.Context(), id)
		if err == nil && m != nil && strings.EqualFold(m.Status, StoreStatusPending) {
			restoFixCoded(w, http.StatusForbidden, "merchant_not_approved",
				"Your store is awaiting approval. Complete your onboarding to unlock this action.", nil)
			return
		}
		next.ServeHTTP(w, r)
	})
}
