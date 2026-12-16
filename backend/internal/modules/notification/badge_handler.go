package notification

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// BadgeHandler exposes a single GET /badges endpoint that returns role-scoped
// nav badge counts for the authenticated user.
type BadgeHandler struct {
	svc *BadgeService
}

// NewBadgeHandler creates a BadgeHandler.
func NewBadgeHandler(svc *BadgeService) *BadgeHandler {
	return &BadgeHandler{svc: svc}
}

// RegisterBadgeRoutes mounts GET /badges under the given router (should be
// /api/v1/notifications).
func (h *BadgeHandler) RegisterBadgeRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)
		protected.Get("/badges", h.GetBadgeCounts)
	})
}

// GetBadgeCounts returns badge counts scoped to the authenticated user's role.
//
// - admin / super_admin → global counts
// - merchant           → merchant-scoped counts (looks up merchant row by user_id)
// - driver / rider     → rider-scoped counts   (uses user_id directly)
func (h *BadgeHandler) GetBadgeCounts(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	role := middleware.GetUserRole(r)

	var counts BadgeCounts
	var err error

	if managedID, ok := middleware.GetManagedMerchantID(r.Context()); ok {
		counts, err = h.svc.GetMerchantCounts(r.Context(), managedID)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to compute badge counts")
			return
		}
		response.Success(w, http.StatusOK, "Badge counts", counts)
		return
	}

	switch role {
	case "admin", "super_admin", "staff":
		counts, err = h.svc.GetAdminCounts(r.Context())

	case "merchant":
		// Resolve the merchant row that belongs to this user (owner or active staff).
		var merchantRow struct{ ID uuid.UUID }
		if dbErr := h.svc.db.WithContext(r.Context()).
			Raw(`SELECT id FROM merchants WHERE user_id = ? AND deleted_at IS NULL ORDER BY created_at ASC LIMIT 1`, userID).
			Scan(&merchantRow).Error; dbErr != nil || merchantRow.ID == uuid.Nil {
			_ = h.svc.db.WithContext(r.Context()).
				Raw(`SELECT ms.merchant_id AS id FROM merchant_staff ms
				     JOIN merchants m ON m.id = ms.merchant_id AND m.deleted_at IS NULL
				     WHERE ms.user_id = ? AND ms.is_active = true AND COALESCE(ms.status, 'active') = 'active'
				     ORDER BY ms.created_at ASC LIMIT 1`, userID).
				Scan(&merchantRow)
		}
		if merchantRow.ID == uuid.Nil {
			// Merchant row not found — return empty counts (user may still be setting up).
			response.Success(w, http.StatusOK, "Badge counts", BadgeCounts{})
			return
		}
		counts, err = h.svc.GetMerchantCounts(r.Context(), merchantRow.ID)

	case "driver", "rider":
		counts, err = h.svc.GetRiderCounts(r.Context(), userID)

	default:
		response.Success(w, http.StatusOK, "Badge counts", BadgeCounts{})
		return
	}

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to retrieve badge counts")
		return
	}

	response.Success(w, http.StatusOK, "Badge counts", counts)
}
