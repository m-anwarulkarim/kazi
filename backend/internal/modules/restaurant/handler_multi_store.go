package restaurant

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type StoreListItem struct {
	ID           uuid.UUID `json:"id"`
	BusinessName string    `json:"business_name"`
	Slug         string    `json:"slug"`
	BusinessType *string   `json:"business_type,omitempty"`
	CountryCode  string    `json:"country_code,omitempty"`
	LogoURL      *string   `json:"logo_url,omitempty"`
	Status       string    `json:"status"`
	Role         string    `json:"role"` // owner or staff role
	IsActive     bool      `json:"is_active"`
}

// RegisterMultiStoreRoutes adds endpoints for merchants with multiple stores.
func (h *RestaurantHandler) RegisterMultiStoreRoutes(r chi.Router, authMW func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		p.Use(authMW)
		p.Get("/restaurants/my/stores", h.ListMyStores)
		p.Post("/restaurants/my/stores/switch/{id}", h.SwitchStore)
	})
}

// ListMyStores returns ALL stores the user owns or works at.
func (h *RestaurantHandler) ListMyStores(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	db := h.service.GetDB()
	if db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}

	stores := make([]StoreListItem, 0)

	// Authorized platform admins see all manageable stores within their country scope.
	userRole := middleware.GetUserRole(r)
	if userRole == "admin" || userRole == "super_admin" {
		if adminAcc, aErr := middleware.ResolveAdminAccess(r.Context(), db, h.rdb, userID, userRole); aErr == nil && middleware.CanAdminManageMerchantPanel(adminAcc) {
			q := db.WithContext(r.Context()).Table("merchants AS m").
				Select(`m.id, m.business_name, m.slug, m.business_type, COALESCE(c.code, '') AS country_code, m.logo_url, m.status, 'admin' AS role, (m.status = 'active') AS is_active`).
				Joins(`LEFT JOIN countries c ON c.id = m.country_id`).
				Where(`m.deleted_at IS NULL`)
			if !adminAcc.IsGlobalScope && len(adminAcc.ScopedCountryIDs) > 0 {
				q = q.Where(`m.country_id IN ?`, adminAcc.ScopedCountryIDs)
			}
			if err := q.Order(`(m.status = 'active') DESC, m.business_name ASC`).Limit(300).Scan(&stores).Error; err != nil {
				response.Error(w, http.StatusInternalServerError, "Failed to load manageable stores")
				return
			}
			response.Success(w, http.StatusOK, "Stores loaded", stores)
			return
		}
	}

	// Owned stores
	if err := db.Raw(`
		SELECT m.id, m.business_name, m.slug, m.business_type, COALESCE(c.code, '') AS country_code, m.logo_url, m.status,
		       'owner' as role, true as is_active
		FROM merchants m
		LEFT JOIN countries c ON c.id = m.country_id
		WHERE m.user_id = ? AND m.deleted_at IS NULL
		ORDER BY m.created_at
	`, userID).Scan(&stores).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load stores")
		return
	}

	// Staff stores
	var staffStores []StoreListItem
	if err := db.Raw(`
		SELECT m.id, m.business_name, m.slug, m.logo_url, m.status,
		       ms.role, ms.is_active
		FROM merchant_staff ms
		JOIN merchants m ON m.id = ms.merchant_id AND m.deleted_at IS NULL
		WHERE ms.user_id = ? AND ms.is_active = true
		ORDER BY m.created_at
	`, userID).Scan(&staffStores).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load staff stores")
		return
	}

	seen := make(map[uuid.UUID]bool, len(stores))
	for _, s := range stores {
		seen[s.ID] = true
	}
	for _, s := range staffStores {
		if !seen[s.ID] {
			seen[s.ID] = true
			stores = append(stores, s)
		}
	}
	response.Success(w, http.StatusOK, "Stores loaded", stores)
}

// SwitchStore sets which store the merchant sees by default (stored in a cookie/header).
// The frontend handles the actual switch; this endpoint validates access.
func (h *RestaurantHandler) SwitchStore(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	db := h.service.GetDB()
	if db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}

	storeID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid store ID")
		return
	}

	// Check access — authorized admin (within country scope), owner, or active staff
	hasAccess := false
	userRole := middleware.GetUserRole(r)
	if userRole == "admin" || userRole == "super_admin" {
		if adminAcc, aErr := middleware.ResolveAdminAccess(r.Context(), db, h.rdb, userID, userRole); aErr == nil && middleware.CanAdminManageMerchantPanel(adminAcc) {
			if store, sErr := h.service.GetRestaurantByID(r.Context(), storeID); sErr == nil && store != nil {
				if adminAcc.IsGlobalScope || len(adminAcc.ScopedCountryIDs) == 0 {
					hasAccess = true
				} else if store.CountryID != nil {
					for _, cid := range adminAcc.ScopedCountryIDs {
						if cid == *store.CountryID {
							hasAccess = true
							break
						}
					}
				}
			}
		}
	}
	if !hasAccess {
		var count int64
		if err := db.Raw(`
			SELECT
				(SELECT COUNT(*) FROM merchants WHERE id = ? AND user_id = ? AND deleted_at IS NULL) +
				(SELECT COUNT(*) FROM merchant_staff WHERE merchant_id = ? AND user_id = ? AND is_active = true)
		`, storeID, userID, storeID, userID).Scan(&count).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to verify store access")
			return
		}
		hasAccess = count > 0
	}

	if !hasAccess {
		response.Error(w, http.StatusForbidden, "You don't have access to this store")
		return
	}

	// Get store info
	store, err := h.service.GetRestaurantByID(r.Context(), storeID)
	if err != nil || store == nil {
		response.Error(w, http.StatusNotFound, "Store not found")
		return
	}

	response.Success(w, http.StatusOK, "Switched to store", map[string]interface{}{
		"store_id":   store.ID,
		"store_name": store.BusinessName,
		"store_slug": store.Slug,
	})
}
