package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHasPermissionWildcardsAndAliases(t *testing.T) {
	cases := []struct {
		name     string
		granted  []string
		required string
		want     bool
	}{
		{"global wildcard", []string{"*"}, "finance.approve", true},
		{"module wildcard", []string{"orders.*"}, "orders.approve", true},
		{"module wildcard mismatch", []string{"orders.*"}, "finance.view", false},
		{"exact match", []string{"catalog.edit"}, "catalog.edit", true},
		{"read aliases view", []string{"orders.read"}, "orders.view", true},
		{"view aliases read", []string{"orders.view"}, "orders.read", true},
		{"write aliases edit", []string{"orders.write"}, "orders.edit", true},
		{"manage aliases wildcard", []string{"menu.manage"}, "menu.delete", true},
		{"nested module wildcard", []string{"admin.roles.*"}, "admin.roles.delete", true},
		{"empty granted", nil, "orders.view", false},
		{"empty required", nil, "", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := HasPermission(tc.granted, tc.required); got != tc.want {
				t.Fatalf("HasPermission(%v, %q) = %v, want %v", tc.granted, tc.required, got, tc.want)
			}
		})
	}
}

func TestHasPermissionWithDeny(t *testing.T) {
	granted := []string{"orders.*", "finance.view"}
	denied := []string{"orders.delete"}

	if !HasPermissionWithDeny(granted, denied, "orders.edit") {
		t.Fatalf("expected orders.edit to be allowed")
	}
	if HasPermissionWithDeny(granted, denied, "orders.delete") {
		t.Fatalf("expected explicit deny on orders.delete to override orders.*")
	}
}

func TestIsPermissionSubsetAntiEscalation(t *testing.T) {
	actor := []string{"orders.*", "catalog.view", "catalog.edit"}

	if !IsPermissionSubset(actor, []string{"orders.view", "orders.approve", "catalog.edit"}) {
		t.Fatalf("expected valid subset to pass")
	}
	if IsPermissionSubset(actor, []string{"orders.view", "catalog.delete"}) {
		t.Fatalf("expected unheld catalog.delete to fail subset check")
	}
	if IsPermissionSubset(actor, []string{"*"}) {
		t.Fatalf("expected wildcard escalation to fail subset check")
	}
	if IsPermissionSubset(actor, []string{"catalog.*"}) {
		t.Fatalf("expected widening catalog.view/edit to catalog.* to fail")
	}
	if !IsPermissionSubset([]string{"*"}, []string{"*", "admin.roles.*", "finance.approve"}) {
		t.Fatalf("expected super_admin wildcard actor to cover any subset")
	}
}

func TestRequireRoleSuperAdminStrictness(t *testing.T) {
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	mw := RequireRole("super_admin")(okHandler)

	// Regular admin must be rejected by RequireRole("super_admin")
	reqAdmin := httptest.NewRequest(http.MethodGet, "/test", nil)
	reqAdmin = reqAdmin.WithContext(context.WithValue(reqAdmin.Context(), UserRoleKey, "admin"))
	recAdmin := httptest.NewRecorder()
	mw.ServeHTTP(recAdmin, reqAdmin)
	if recAdmin.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for admin on RequireRole(super_admin), got %d", recAdmin.Code)
	}

	// super_admin must be allowed
	reqSuper := httptest.NewRequest(http.MethodGet, "/test", nil)
	reqSuper = reqSuper.WithContext(context.WithValue(reqSuper.Context(), UserRoleKey, "super_admin"))
	recSuper := httptest.NewRecorder()
	mw.ServeHTTP(recSuper, reqSuper)
	if recSuper.Code != http.StatusOK {
		t.Fatalf("expected 200 for super_admin, got %d", recSuper.Code)
	}
}
