package platform

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/kazi/delivery-platform/internal/middleware"
)

// Managing services must be admin-only: a logged-in customer, merchant or rider is refused.
func TestAdminServiceRoutesRequireAnAdminRole(t *testing.T) {
	asRole := func(role string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if role != "" {
					r = r.WithContext(context.WithValue(r.Context(), middleware.UserRoleKey, role))
				}
				next.ServeHTTP(w, r)
			})
		}
	}
	routes := []struct{ method, path string }{
		{http.MethodGet, "/admin/services"},
		{http.MethodPost, "/admin/services"},
		{http.MethodPut, "/admin/services/reorder"},
		{http.MethodDelete, "/admin/services/00000000-0000-0000-0000-000000000001"},
		{http.MethodPatch, "/admin/services/00000000-0000-0000-0000-000000000001/toggle"},
	}
	for _, role := range []string{"", "customer", "merchant", "driver"} {
		h := &Handler{} // nil db: the guard must reject before any handler runs
		r := chi.NewRouter()
		h.RegisterServiceRoutes(r, asRole(role))
		for _, rt := range routes {
			req := httptest.NewRequest(rt.method, rt.path, strings.NewReader("{}"))
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusForbidden && rec.Code != http.StatusUnauthorized {
				t.Errorf("role %q %s %s: status %d, want 401 or 403", role, rt.method, rt.path, rec.Code)
			}
		}
	}
}
