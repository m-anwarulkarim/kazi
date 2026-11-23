package restaurant

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

type mockRestaurantRepoForValidation struct {
	RestaurantRepository
}

func (m *mockRestaurantRepoForValidation) GetMerchantOnboardingByUserID(ctx context.Context, userID uuid.UUID) (*models.MerchantOnboardingApplication, error) {
	return nil, nil
}

func (m *mockRestaurantRepoForValidation) CreateMerchantOnboarding(ctx context.Context, app *models.MerchantOnboardingApplication) error {
	return nil
}

func TestSubmitMerchantOnboardingValidation(t *testing.T) {
	repo := &mockRestaurantRepoForValidation{}
	svc := NewRestaurantService(repo, nil, nil, nil)
	ctx := context.Background()
	userID := uuid.New()

	validLat := 23.7512
	validLng := 90.3742
	outOfBoundsLat := 195.5
	outOfBoundsLng := 250.2

	tests := []struct {
		name         string
		req          SubmitMerchantOnboardingRequest
		expectedCode string
	}{
		{
			name: "invalid phone - too short",
			req: SubmitMerchantOnboardingRequest{
				BusinessName: "Tasty Treats",
				BusinessType: "restaurant",
				StorePhone:   "017123",
				FullAddress:  "Road 27, Dhanmondi",
				Latitude:     &validLat,
				Longitude:    &validLng,
			},
			expectedCode: "invalid_phone",
		},
		{
			name: "invalid phone - invalid operator prefix",
			req: SubmitMerchantOnboardingRequest{
				BusinessName: "Tasty Treats",
				BusinessType: "restaurant",
				StorePhone:   "01212345678",
				FullAddress:  "Road 27, Dhanmondi",
				Latitude:     &validLat,
				Longitude:    &validLng,
			},
			expectedCode: "invalid_phone",
		},
		{
			name: "invalid phone - letters",
			req: SubmitMerchantOnboardingRequest{
				BusinessName: "Tasty Treats",
				BusinessType: "restaurant",
				StorePhone:   "0171234567a",
				FullAddress:  "Road 27, Dhanmondi",
				Latitude:     &validLat,
				Longitude:    &validLng,
			},
			expectedCode: "invalid_phone",
		},
		{
			name: "empty address",
			req: SubmitMerchantOnboardingRequest{
				BusinessName: "Tasty Treats",
				BusinessType: "restaurant",
				StorePhone:   "01712345678",
				FullAddress:  "   ",
				Latitude:     &validLat,
				Longitude:    &validLng,
			},
			expectedCode: "address_required",
		},
		{
			name: "nil coordinates",
			req: SubmitMerchantOnboardingRequest{
				BusinessName: "Tasty Treats",
				BusinessType: "restaurant",
				StorePhone:   "01712345678",
				FullAddress:  "Road 27, Dhanmondi",
				Latitude:     nil,
				Longitude:    nil,
			},
			expectedCode: "invalid_coordinates",
		},
		{
			name: "coordinates outside Bangladesh",
			req: SubmitMerchantOnboardingRequest{
				BusinessName: "Tasty Treats",
				BusinessType: "restaurant",
				StorePhone:   "01712345678",
				FullAddress:  "Road 27, Dhanmondi",
				Latitude:     &outOfBoundsLat,
				Longitude:    &outOfBoundsLng,
			},
			expectedCode: "invalid_coordinates",
		},
		{
			name: "valid submission with ASCII phone",
			req: SubmitMerchantOnboardingRequest{
				BusinessName: "Tasty Treats",
				BusinessType: "restaurant",
				StorePhone:   "01712345678",
				FullAddress:  "Road 27, Dhanmondi",
				Latitude:     &validLat,
				Longitude:    &validLng,
			},
			expectedCode: "",
		},
		{
			name: "valid submission with Bengali digits phone",
			req: SubmitMerchantOnboardingRequest{
				BusinessName: "Tasty Treats",
				BusinessType: "restaurant",
				StorePhone:   "০১৭১২৩৪৫৬৭৮",
				FullAddress:  "Road 27, Dhanmondi",
				Latitude:     &validLat,
				Longitude:    &validLng,
			},
			expectedCode: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			app, err := svc.SubmitMerchantOnboarding(ctx, userID, &tc.req)
			if tc.expectedCode != "" {
				if err == nil {
					t.Fatalf("expected error code %q, got nil", tc.expectedCode)
				}
				var userErr *restoFixUserError
				if !errors.As(err, &userErr) {
					t.Fatalf("expected restoFixUserError, got %v", err)
				}
				if userErr.Code != tc.expectedCode {
					t.Fatalf("expected error code %q, got %q (msg: %s)", tc.expectedCode, userErr.Code, userErr.Msg)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if app == nil {
					t.Fatalf("expected non-nil application")
				}
				if app.StorePhone == nil || *app.StorePhone != "+8801712345678" {
					t.Fatalf("expected normalized phone +8801712345678, got %v", app.StorePhone)
				}
				if app.Latitude == nil || *app.Latitude != validLat {
					t.Fatalf("expected latitude %v, got %v", validLat, app.Latitude)
				}
			}
		})
	}
}
