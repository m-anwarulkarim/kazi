package platform

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestDispatchDenial(t *testing.T) {
	writer := dispatchAccess{Write: true}
	cases := []struct {
		name   string
		access dispatchAccess
		req    dispatchRequest
		denied bool
	}{
		{"admin cancels", dispatchAccess{Admin: true}, dispatchRequest{Status: "cancelled"}, false},
		{"read-only writes", dispatchAccess{}, dispatchRequest{}, true},
		{"dispatcher assigns", writer, dispatchRequest{}, false},
		{"dispatcher cancels", writer, dispatchRequest{Status: " Cancelled "}, true},
		{"dispatcher completes", writer, dispatchRequest{Status: "delivered"}, false},
	}
	for _, c := range cases {
		if got := dispatchDenial(c.access, c.req) != ""; got != c.denied {
			t.Errorf("%s: denied = %v, want %v", c.name, got, c.denied)
		}
	}
}

func TestDispatchAccessRestrictsAreaAndDrivers(t *testing.T) {
	staff := dispatchAccess{Zones: []uuid.UUID{uuid.New()}}

	sql, args := staff.restrict(dispatchArea{column: "z.city_id", id: uuid.New()}).condition("x")
	if !strings.Contains(sql, "z.id IN ?") || strings.Count(sql, "?") != len(args) || len(args) != 2 {
		t.Errorf("chosen city must stay inside own zones: %s %v", sql, args)
	}
	if sql, _ := (dispatchAccess{}).restrict(dispatchArea{}).condition("x"); sql != " AND FALSE" {
		t.Errorf("no zones must show nothing, got %q", sql)
	}
	if sql, _ := (dispatchAccess{}).driverFilter(); sql != "AND FALSE" {
		t.Errorf("no zones must list no riders, got %q", sql)
	}
	if sql, args := (dispatchAccess{Admin: true}).driverFilter(); sql != "" || args != nil {
		t.Error("admins see every rider")
	}
}

func TestDispatchGuardRefusesBeforeTheHandler(t *testing.T) {
	h := &Handler{}
	reached := false
	guarded := h.dispatchGuard(dispatchActionJob)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true }))

	req := httptest.NewRequest(http.MethodPut, "/dispatch/status", strings.NewReader(`{"status":"cancelled"}`))
	req = req.WithContext(contextWithDispatchAccess(req.Context(), dispatchAccess{Write: true}))
	rec := httptest.NewRecorder()
	guarded.ServeHTTP(rec, req)

	if reached || rec.Code != http.StatusForbidden {
		t.Errorf("reached = %v, status = %d, want a 403 before the handler", reached, rec.Code)
	}
}

func TestDispatchStaffInput(t *testing.T) {
	zone := uuid.New().String()
	ok := dispatchStaffInput{Contact: " 01700000000 ", Access: "read", Active: true, ZoneIDs: []string{zone, zone}}
	if zones, problem := ok.validate(); problem != "" || len(zones) != 1 {
		t.Errorf("valid input: %v %q", zones, problem)
	}
	for name, bad := range map[string]dispatchStaffInput{
		"no contact": {Access: "read"},
		"bad access": {Contact: "a@b.co", Access: "admin"},
		"no zones":   {Contact: "a@b.co", Access: "read", Active: true},
		"bad zone":   {Contact: "a@b.co", Access: "read", ZoneIDs: []string{"x"}},
	} {
		if _, problem := bad.validate(); problem == "" {
			t.Errorf("%s should be rejected", name)
		}
	}
}
