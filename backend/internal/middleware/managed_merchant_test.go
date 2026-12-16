package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

func TestResolveManagedMerchant(t *testing.T) {
	ukCountry := uuid.New()
	bdCountry := uuid.New()
	bentoStoreID := uuid.New()
	deletedStoreID := uuid.New()
	otherStoreID := uuid.New()

	superAdminID := uuid.New()
	scopedAdminID := uuid.New()
	unprivAdminID := uuid.New()
	deniedAdminID := uuid.New()
	merchantUserID := uuid.New()
	customerUserID := uuid.New()

	deps := managedMerchantDeps{
		resolveAdmin: func(_ context.Context, userID uuid.UUID, role string) (*AdminAccess, error) {
			switch userID {
			case superAdminID:
				return &AdminAccess{
					UserID:        userID,
					UserRole:      "super_admin",
					Status:        "active",
					Permissions:   []string{"*"},
					IsGlobalScope: true,
				}, nil
			case scopedAdminID:
				return &AdminAccess{
					UserID:           userID,
					UserRole:         "admin",
					Status:           "active",
					Permissions:      []string{"merchants.edit"},
					ScopedCountryIDs: []uuid.UUID{ukCountry},
					IsGlobalScope:    false,
				}, nil
			case unprivAdminID:
				return &AdminAccess{
					UserID:        userID,
					UserRole:      "admin",
					Status:        "active",
					Permissions:   []string{"merchants.view"},
					IsGlobalScope: true,
				}, nil
			case deniedAdminID:
				return &AdminAccess{
					UserID:            userID,
					UserRole:          "admin",
					Status:            "active",
					Permissions:       []string{"merchants.*"},
					DeniedPermissions: []string{"merchants.manage_panel"},
					IsGlobalScope:     true,
				}, nil
			default:
				return nil, nil
			}
		},
		resolveMerchant: func(_ context.Context, userID, targetID uuid.UUID) (*MerchantStaffAccess, error) {
			if userID == merchantUserID && targetID == otherStoreID {
				return &MerchantStaffAccess{
					MerchantID:  otherStoreID,
					Role:        "owner",
					IsOwner:     true,
					Status:      "active",
					Permissions: []string{"*"},
				}, nil
			}
			return nil, nil
		},
		loadStore: func(_ context.Context, targetID uuid.UUID) (*managedStoreInfo, error) {
			switch targetID {
			case bentoStoreID:
				return &managedStoreInfo{ID: bentoStoreID, CountryID: &ukCountry}, nil
			case otherStoreID:
				return &managedStoreInfo{ID: otherStoreID, CountryID: &bdCountry}, nil
			case deletedStoreID:
				return nil, nil
			default:
				return nil, nil
			}
		},
	}

	mw := resolveManagedMerchantWithDeps(deps)

	makeReq := func(userID uuid.UUID, role, headerVal string) (*httptest.ResponseRecorder, *MerchantStaffAccess) {
		var captured *MerchantStaffAccess
		h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			captured = GetManagedMerchantAccess(r.Context())
			w.WriteHeader(http.StatusOK)
		}))
		req := httptest.NewRequest(http.MethodGet, "/api/v1/restaurants/my", nil)
		if headerVal != "" {
			req.Header.Set(ManageMerchantHeader, headerVal)
		}
		ctx := context.WithValue(req.Context(), UserIDKey, userID)
		ctx = context.WithValue(ctx, UserRoleKey, role)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req.WithContext(ctx))
		return rec, captured
	}

	t.Run("super_admin override succeeds with owner permissions", func(t *testing.T) {
		rec, got := makeReq(superAdminID, "super_admin", bentoStoreID.String())
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if got == nil || got.MerchantID != bentoStoreID || !got.IsOwner || got.ActedByAdminID != superAdminID {
			t.Fatalf("unexpected managed access: %+v", got)
		}
	})

	t.Run("scoped admin with merchants.edit inside ScopedCountryIDs succeeds", func(t *testing.T) {
		rec, got := makeReq(scopedAdminID, "admin", bentoStoreID.String())
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if got == nil || got.MerchantID != bentoStoreID {
			t.Fatalf("expected managed merchant %s, got %+v", bentoStoreID, got)
		}
	})

	t.Run("cross-country admin is blocked with 403", func(t *testing.T) {
		rec, got := makeReq(scopedAdminID, "admin", otherStoreID.String())
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
		if got != nil {
			t.Fatalf("expected nil context on 403")
		}
	})

	t.Run("unprivileged admin without merchants.edit or manage_panel is blocked with 403", func(t *testing.T) {
		rec, _ := makeReq(unprivAdminID, "admin", bentoStoreID.String())
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("explicit deny on merchants.manage_panel overrides merchants.* wildcard with 403", func(t *testing.T) {
		rec, _ := makeReq(deniedAdminID, "admin", bentoStoreID.String())
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("merchant spoofing another store returns 403 IDOR block", func(t *testing.T) {
		rec, _ := makeReq(merchantUserID, "merchant", bentoStoreID.String())
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("customer spoofing any store returns 403 IDOR block", func(t *testing.T) {
		rec, _ := makeReq(customerUserID, "customer", bentoStoreID.String())
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}
	})

	t.Run("deleted or non-existent store returns 404", func(t *testing.T) {
		rec, _ := makeReq(superAdminID, "super_admin", deletedStoreID.String())
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", rec.Code)
		}
	})

	t.Run("invalid UUID header returns 400", func(t *testing.T) {
		rec, _ := makeReq(superAdminID, "super_admin", "not-a-uuid")
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}
	})

	t.Run("absent header passes through untouched", func(t *testing.T) {
		rec, got := makeReq(superAdminID, "super_admin", "")
		if rec.Code != http.StatusOK || got != nil {
			t.Fatalf("status = %d, got = %+v; want 200 and nil", rec.Code, got)
		}
	})
}
