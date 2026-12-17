package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

func TestResolveManagedRider_SuperAdminAllowed(t *testing.T) {
	adminID := uuid.New()
	driverID := uuid.New()
	driverUserID := uuid.New()

	mw := resolveManagedRiderWithDeps(managedRiderDeps{
		resolveAdmin: func(_ context.Context, uid uuid.UUID, role string) (*AdminAccess, error) {
			return &AdminAccess{UserID: uid, UserRole: role, Status: "active", IsGlobalScope: true}, nil
		},
		loadRider: func(_ context.Context, tid uuid.UUID) (*managedRiderInfo, error) {
			if tid == driverID {
				return &managedRiderInfo{ID: driverID, UserID: driverUserID}, nil
			}
			return nil, nil
		},
	})

	var gotDriverID uuid.UUID
	var gotDriverUserID uuid.UUID
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotDriverID, _ = GetManagedRiderID(r.Context())
		gotDriverUserID, _ = GetManagedRiderUserID(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/drivers/profile", nil)
	req.Header.Set(ManageRiderHeader, driverID.String())
	ctx := context.WithValue(req.Context(), UserIDKey, adminID)
	ctx = context.WithValue(ctx, UserRoleKey, "super_admin")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req.WithContext(ctx))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if gotDriverID != driverID || gotDriverUserID != driverUserID {
		t.Fatalf("managed rider mismatch: got (%s, %s)", gotDriverID, gotDriverUserID)
	}
}

func TestResolveManagedRider_NonAdminIDORBlocked(t *testing.T) {
	callerID := uuid.New()
	otherDriverID := uuid.New()
	otherUserID := uuid.New()

	mw := resolveManagedRiderWithDeps(managedRiderDeps{
		resolveAdmin: func(_ context.Context, _ uuid.UUID, _ string) (*AdminAccess, error) { return nil, nil },
		loadRider: func(_ context.Context, _ uuid.UUID) (*managedRiderInfo, error) {
			return &managedRiderInfo{ID: otherDriverID, UserID: otherUserID}, nil
		},
	})

	h := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/drivers/profile", nil)
	req.Header.Set(ManageRiderHeader, otherDriverID.String())
	ctx := context.WithValue(req.Context(), UserIDKey, callerID)
	ctx = context.WithValue(ctx, UserRoleKey, "driver")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req.WithContext(ctx))

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for IDOR attempt, got %d", rec.Code)
	}
}

func TestResolveManagedRider_CountryScopeEnforced(t *testing.T) {
	adminID := uuid.New()
	bdCountry := uuid.New()
	gbCountry := uuid.New()
	driverID := uuid.New()

	mw := resolveManagedRiderWithDeps(managedRiderDeps{
		resolveAdmin: func(_ context.Context, uid uuid.UUID, role string) (*AdminAccess, error) {
			return &AdminAccess{
				UserID:           uid,
				UserRole:         role,
				Status:           "active",
				Permissions:      []string{"riders.manage_panel"},
				IsGlobalScope:    false,
				ScopedCountryIDs: []uuid.UUID{bdCountry},
			}, nil
		},
		loadRider: func(_ context.Context, _ uuid.UUID) (*managedRiderInfo, error) {
			return &managedRiderInfo{ID: driverID, UserID: uuid.New(), CountryID: &gbCountry}, nil
		},
	})

	h := mw(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/drivers/profile", nil)
	req.Header.Set(ManageRiderHeader, driverID.String())
	ctx := context.WithValue(req.Context(), UserIDKey, adminID)
	ctx = context.WithValue(ctx, UserRoleKey, "admin")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req.WithContext(ctx))

	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-country admin, got %d", rec.Code)
	}
}
