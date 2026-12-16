package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

// Guest checkout takes a phone number with no OTP, so it must never sign anyone into an account
// that already exists: whoever types the number would own it.
func TestGuestCheckoutNeverIssuesSessionForExistingAccount(t *testing.T) {
	for _, role := range []string{RoleCustomer, "admin", "super_admin", "merchant", "driver"} {
		t.Run(role, func(t *testing.T) {
			repo := newMockUserRepo()
			victim := &models.User{ID: uuid.New(), Phone: "+8801700000009", FullName: "Victim", Role: role, Status: StatusActive}
			repo.usersByPhone[victim.Phone] = victim
			repo.usersByID[victim.ID] = victim

			user, session, err := newTestAuthService(repo).GetOrCreateGuestUser(context.Background(), victim.Phone, "Attacker", "ua", "1.2.3.4")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if user.ID != victim.ID {
				t.Fatal("order should still attach to the account that owns the phone")
			}
			if session != nil {
				t.Fatalf("session tokens were issued for an existing %s account", role)
			}
		})
	}
}

func TestGuestCheckoutSignsInOnlyTheAccountItJustCreated(t *testing.T) {
	user, session, err := newTestAuthService(newMockUserRepo()).GetOrCreateGuestUser(context.Background(), "+8801700000010", "New", "ua", "1.2.3.4")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user == nil || session == nil || session.AccessToken == "" {
		t.Fatal("a brand new guest should be signed in")
	}
}

func TestGuestCheckoutRefusesDisabledAccount(t *testing.T) {
	repo := newMockUserRepo()
	repo.usersByPhone["+8801700000011"] = &models.User{ID: uuid.New(), Phone: "+8801700000011", Role: RoleCustomer, Status: "banned"}

	_, _, err := newTestAuthService(repo).GetOrCreateGuestUser(context.Background(), "+8801700000011", "X", "ua", "1.2.3.4")
	if !errors.Is(err, ErrAccountDisabled) {
		t.Fatalf("expected ErrAccountDisabled, got %v", err)
	}
}
