package admin

import (
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

type GlobalSearchOrder struct {
	ID           uuid.UUID `json:"id"`
	OrderNumber  string    `json:"order_number"`
	Status       string    `json:"status"`
	TotalAmount  int64     `json:"total_amount"`
	Currency     string    `json:"currency"`
	CustomerName string    `json:"customer_name"`
	MerchantName string    `json:"merchant_name"`
	Href         string    `json:"href"`
}

type GlobalSearchCustomer struct {
	ID       uuid.UUID `json:"id"`
	FullName string    `json:"full_name"`
	Phone    string    `json:"phone"`
	Email    string    `json:"email"`
	Status   string    `json:"status"`
	Href     string    `json:"href"`
}

type GlobalSearchStore struct {
	ID           uuid.UUID `json:"id"`
	BusinessName string    `json:"business_name"`
	BusinessType string    `json:"business_type"`
	City         string    `json:"city"`
	Status       string    `json:"status"`
	LogoURL      string    `json:"logo_url"`
	Href         string    `json:"href"`
}

type GlobalSearchProduct struct {
	ID           uuid.UUID `json:"id"`
	Name         string    `json:"name"`
	Price        int64     `json:"price"`
	Currency     string    `json:"currency"`
	MerchantName string    `json:"merchant_name"`
	ImageURL     string    `json:"image_url"`
	Href         string    `json:"href"`
}

type GlobalSearchRider struct {
	ID          uuid.UUID `json:"id"`
	FullName    string    `json:"full_name"`
	Phone       string    `json:"phone"`
	VehicleType string    `json:"vehicle_type"`
	Status      string    `json:"status"`
	Href        string    `json:"href"`
}

type GlobalSearchResponse struct {
	Query     string                 `json:"query"`
	Orders    []GlobalSearchOrder    `json:"orders"`
	Customers []GlobalSearchCustomer `json:"customers"`
	Stores    []GlobalSearchStore    `json:"stores"`
	Products  []GlobalSearchProduct  `json:"products"`
	Riders    []GlobalSearchRider    `json:"riders"`
}

// GlobalSearch implements GET /api/v1/admin/search?q=&limit=5.
// Runs parallel, RBAC-scoped, prefix-first searches across orders, customers, stores, products, and riders.
func (h *AdminHandler) GlobalSearch(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	db := h.db()
	if db == nil {
		response.Error(w, http.StatusInternalServerError, "Database unavailable")
		return
	}

	userID := middleware.GetUserID(r)
	role := middleware.GetUserRole(r)
	access, err := middleware.ResolveAdminAccess(ctx, db, h.service.GetRDB(), userID, role)
	if err != nil || access == nil || strings.EqualFold(access.Status, "suspended") {
		response.Error(w, http.StatusForbidden, "Admin access denied")
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	limit := 5
	if rawLim := strings.TrimSpace(r.URL.Query().Get("limit")); rawLim != "" {
		if n, convErr := strconv.Atoi(rawLim); convErr == nil && n >= 1 && n <= 10 {
			limit = n
		}
	}

	out := GlobalSearchResponse{
		Query:     q,
		Orders:    []GlobalSearchOrder{},
		Customers: []GlobalSearchCustomer{},
		Stores:    []GlobalSearchStore{},
		Products:  []GlobalSearchProduct{},
		Riders:    []GlobalSearchRider{},
	}
	if len(q) == 0 {
		response.Success(w, http.StatusOK, "Search results", out)
		return
	}

	can := func(perm string) bool {
		return middleware.HasPermissionWithDeny(access.Permissions, access.DeniedPermissions, perm)
	}

	var countryFilter *uuid.UUID
	if geo := middleware.GetGeoContext(r); geo != nil && !geo.IsGlobal && geo.CountryID != uuid.Nil {
		cid := geo.CountryID
		countryFilter = &cid
	}

	prefix := q + "%"
	contains := "%" + q + "%"

	var wg sync.WaitGroup
	var mu sync.Mutex

	// 1. Orders
	if can("orders.view") {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var rows []GlobalSearchOrder
			sql := `
				SELECT
					o.id,
					COALESCE(o.order_number, '') AS order_number,
					COALESCE(o.status, '') AS status,
					COALESCE(o.total_amount, 0) AS total_amount,
					COALESCE(NULLIF(o.currency, ''), 'BDT') AS currency,
					COALESCE(u.full_name, u.phone, '') AS customer_name,
					COALESCE(m.business_name, '') AS merchant_name
				FROM orders o
				LEFT JOIN users u ON u.id = o.user_id
				LEFT JOIN merchants m ON m.id = o.merchant_id
				WHERE o.archived_at IS NULL
				  AND (?::uuid IS NULL OR COALESCE(o.country_id, m.country_id) = ?)
				  AND (
					o.order_number ILIKE ?
					OR COALESCE(u.full_name, '') ILIKE ?
					OR COALESCE(u.phone, '') ILIKE ?
					OR COALESCE(m.business_name, '') ILIKE ?
				  )
				ORDER BY
					CASE
						WHEN o.order_number ILIKE ? THEN 0
						WHEN COALESCE(u.full_name, '') ILIKE ? THEN 1
						WHEN COALESCE(m.business_name, '') ILIKE ? THEN 2
						ELSE 3
					END,
					o.created_at DESC
				LIMIT ?
			`
			if err := db.WithContext(ctx).Raw(sql,
				countryFilter, countryFilter,
				contains, contains, contains, contains,
				prefix, prefix, prefix,
				limit,
			).Scan(&rows).Error; err == nil && len(rows) > 0 {
				for i := range rows {
					rows[i].Href = "/admin/orders/" + rows[i].ID.String()
				}
				mu.Lock()
				out.Orders = rows
				mu.Unlock()
			}
		}()
	}

	// 2. Customers
	if can("users.view") {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var rows []GlobalSearchCustomer
			sql := `
				SELECT
					u.id,
					COALESCE(u.full_name, '') AS full_name,
					COALESCE(u.phone, '') AS phone,
					COALESCE(u.email, '') AS email,
					COALESCE(u.status, 'active') AS status
				FROM users u
				WHERE u.deleted_at IS NULL
				  AND u.role = 'customer'
				  AND (?::uuid IS NULL OR u.country_id = ? OR u.country_id IS NULL)
				  AND (
					COALESCE(u.full_name, '') ILIKE ?
					OR COALESCE(u.phone, '') ILIKE ?
					OR COALESCE(u.email, '') ILIKE ?
				  )
				ORDER BY
					CASE
						WHEN COALESCE(u.full_name, '') ILIKE ? THEN 0
						WHEN COALESCE(u.phone, '') ILIKE ? THEN 1
						WHEN COALESCE(u.email, '') ILIKE ? THEN 2
						ELSE 3
					END,
					u.created_at DESC
				LIMIT ?
			`
			if err := db.WithContext(ctx).Raw(sql,
				countryFilter, countryFilter,
				contains, contains, contains,
				prefix, prefix, prefix,
				limit,
			).Scan(&rows).Error; err == nil && len(rows) > 0 {
				for i := range rows {
					rows[i].Href = "/admin/customers/" + rows[i].ID.String()
				}
				mu.Lock()
				out.Customers = rows
				mu.Unlock()
			}
		}()
	}

	// 3. Merchants / Stores
	if can("merchants.view") {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var rows []GlobalSearchStore
			sql := `
				SELECT
					m.id,
					COALESCE(m.business_name, '') AS business_name,
					COALESCE(m.business_type, '') AS business_type,
					COALESCE(m.city, '') AS city,
					COALESCE(m.status, '') AS status,
					COALESCE(m.logo_url, '') AS logo_url
				FROM merchants m
				WHERE m.deleted_at IS NULL
				  AND m.archived_at IS NULL
				  AND (?::uuid IS NULL OR m.country_id = ?)
				  AND (
					COALESCE(m.business_name, '') ILIKE ?
					OR COALESCE(m.slug, '') ILIKE ?
					OR COALESCE(m.city, '') ILIKE ?
					OR COALESCE(m.phone, '') ILIKE ?
				  )
				ORDER BY
					CASE
						WHEN COALESCE(m.business_name, '') ILIKE ? THEN 0
						WHEN COALESCE(m.city, '') ILIKE ? THEN 1
						ELSE 2
					END,
					m.created_at DESC
				LIMIT ?
			`
			if err := db.WithContext(ctx).Raw(sql,
				countryFilter, countryFilter,
				contains, contains, contains, contains,
				prefix, prefix,
				limit,
			).Scan(&rows).Error; err == nil && len(rows) > 0 {
				for i := range rows {
					rows[i].Href = "/admin/stores/" + rows[i].ID.String()
				}
				mu.Lock()
				out.Stores = rows
				mu.Unlock()
			}
		}()
	}

	// 4. Products
	if can("catalog.view") {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var rows []GlobalSearchProduct
			sql := `
				SELECT
					p.id,
					COALESCE(p.name, '') AS name,
					COALESCE(p.price, 0) AS price,
					COALESCE(NULLIF(p.currency, ''), 'BDT') AS currency,
					COALESCE(m.business_name, '') AS merchant_name,
					COALESCE(p.image_url, '') AS image_url
				FROM products p
				LEFT JOIN merchants m ON m.id = p.merchant_id
				WHERE p.deleted_at IS NULL
				  AND p.archived_at IS NULL
				  AND (?::uuid IS NULL OR m.country_id = ?)
				  AND (
					COALESCE(p.name, '') ILIKE ?
					OR COALESCE(p.sku, '') ILIKE ?
					OR COALESCE(m.business_name, '') ILIKE ?
				  )
				ORDER BY
					CASE
						WHEN COALESCE(p.name, '') ILIKE ? THEN 0
						WHEN COALESCE(p.sku, '') ILIKE ? THEN 1
						ELSE 2
					END,
					p.created_at DESC
				LIMIT ?
			`
			if err := db.WithContext(ctx).Raw(sql,
				countryFilter, countryFilter,
				contains, contains, contains,
				prefix, prefix,
				limit,
			).Scan(&rows).Error; err == nil && len(rows) > 0 {
				for i := range rows {
					rows[i].Href = "/admin/catalog/products/" + rows[i].ID.String() + "/edit"
				}
				mu.Lock()
				out.Products = rows
				mu.Unlock()
			}
		}()
	}

	// 5. Riders
	if can("riders.view") {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var rows []GlobalSearchRider
			sql := `
				SELECT
					d.id,
					COALESCE(u.full_name, '') AS full_name,
					COALESCE(u.phone, '') AS phone,
					COALESCE(d.vehicle_type, '') AS vehicle_type,
					COALESCE(d.status, 'offline') AS status
				FROM drivers d
				LEFT JOIN users u ON u.id = d.user_id
				WHERE d.deleted_at IS NULL
				  AND (?::uuid IS NULL OR d.country_id = ?)
				  AND (
					COALESCE(u.full_name, '') ILIKE ?
					OR COALESCE(u.phone, '') ILIKE ?
					OR COALESCE(d.vehicle_number, '') ILIKE ?
				  )
				ORDER BY
					CASE
						WHEN COALESCE(u.full_name, '') ILIKE ? THEN 0
						WHEN COALESCE(u.phone, '') ILIKE ? THEN 1
						ELSE 2
					END,
					d.updated_at DESC
				LIMIT ?
			`
			if err := db.WithContext(ctx).Raw(sql,
				countryFilter, countryFilter,
				contains, contains, contains,
				prefix, prefix,
				limit,
			).Scan(&rows).Error; err == nil && len(rows) > 0 {
				for i := range rows {
					rows[i].Href = "/admin/riders/" + rows[i].ID.String()
				}
				mu.Lock()
				out.Riders = rows
				mu.Unlock()
			}
		}()
	}

	wg.Wait()
	response.Success(w, http.StatusOK, "Search results", out)
}
