package restaurant

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

const submitTestStorage = "https://files.example.test/media"

func submitErrCode(err error) string {
	var ue *restoFixUserError
	if errors.As(err, &ue) {
		return ue.Code
	}
	return ""
}

func TestMerchantSubmitForReviewIntegration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	svc := NewRestaurantService(NewRestaurantRepository(db), db, nil, nil)
	svc.SetStorageBaseURL(submitTestStorage)

	suffix := uuid.New().String()[:6]
	user := createTestUser(t, db, "customer", "+8801744"+suffix, "submit_"+suffix+"@test.local")
	t.Cleanup(func() {
		db.Exec("DELETE FROM merchant_onboarding_applications WHERE user_id = ?", user.ID)
		db.Exec("DELETE FROM users WHERE id = ?", user.ID)
	})

	if _, err := svc.SubmitMerchantOnboardingForReview(ctx, user.ID); submitErrCode(err) != "no_application" {
		t.Fatalf("no application yet: want no_application, got %v", err)
	}

	lat, lng := 23.7461, 90.3742
	if _, err := svc.SubmitMerchantOnboarding(ctx, user.ID, &SubmitMerchantOnboardingRequest{
		BusinessName: "Submit Kitchen " + suffix, BusinessType: "restaurant",
		StorePhone: "01712345678", FullAddress: "Road 27, Dhanmondi", Latitude: &lat, Longitude: &lng,
	}); err != nil {
		t.Fatalf("application failed: %v", err)
	}

	// Nothing uploaded yet: the submit is refused and lists all three mandatory documents.
	_, err := svc.SubmitMerchantOnboardingForReview(ctx, user.ID)
	var ue *restoFixUserError
	if !errors.As(err, &ue) || ue.Code != "documents_missing" {
		t.Fatalf("want documents_missing, got %v", err)
	}
	if missing, _ := ue.Data["missing"].([]string); len(missing) != 3 {
		t.Fatalf("want 3 missing documents, got %v", ue.Data["missing"])
	}

	// A document from a foreign host is refused.
	if err := svc.UploadMerchantDoc(ctx, user.ID, &UploadMerchantDocRequest{DocType: "trade_license", FileURL: "https://evil.example.test/x.jpg"}); submitErrCode(err) != "invalid_file_url" {
		t.Fatalf("foreign url: want invalid_file_url, got %v", err)
	}

	for _, doc := range []string{"trade_license", "nid_front"} {
		if err := svc.UploadMerchantDoc(ctx, user.ID, &UploadMerchantDocRequest{DocType: doc, FileURL: submitTestStorage + "/onboarding/" + doc + ".jpg"}); err != nil {
			t.Fatalf("upload %s: %v", doc, err)
		}
	}
	if _, err := svc.SubmitMerchantOnboardingForReview(ctx, user.ID); submitErrCode(err) != "documents_missing" {
		t.Fatalf("still one document short: want documents_missing, got %v", err)
	}

	if err := svc.UploadMerchantDoc(ctx, user.ID, &UploadMerchantDocRequest{DocType: "nid_back", FileURL: submitTestStorage + "/onboarding/nid_back.jpg"}); err != nil {
		t.Fatalf("upload nid_back: %v", err)
	}
	// Uploading alone must not submit.
	if app, _ := svc.GetMyOnboardingStatus(ctx, user.ID); app == nil || app.Status != models.MerchantOnboardingDocsUploaded {
		t.Fatalf("after uploads the status must be documents_uploaded, got %+v", app)
	}

	app, err := svc.SubmitMerchantOnboardingForReview(ctx, user.ID)
	if err != nil || app.Status != models.MerchantOnboardingUnderReview {
		t.Fatalf("submit failed: %v %+v", err, app)
	}
	if again, err := svc.SubmitMerchantOnboardingForReview(ctx, user.ID); err != nil || again.Status != models.MerchantOnboardingUnderReview {
		t.Fatalf("second submit must be idempotent: %v", err)
	}

	// Replacing a document after submission keeps the application in review.
	if err := svc.UploadMerchantDoc(ctx, user.ID, &UploadMerchantDocRequest{DocType: "nid_back", FileURL: submitTestStorage + "/onboarding/nid_back_v2.jpg"}); err != nil {
		t.Fatalf("replace after submit: %v", err)
	}
	if app, _ := svc.GetMyOnboardingStatus(ctx, user.ID); app == nil || app.Status != models.MerchantOnboardingUnderReview {
		t.Fatalf("replacing a document must not leave review, got %+v", app)
	}
}

// Multi-role support: a rider account can also apply and be approved as a merchant on the same login.
func TestMerchantMultiRoleApprovalIntegration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	svc := NewRestaurantService(NewRestaurantRepository(db), db, nil, nil)
	svc.SetStorageBaseURL(submitTestStorage)
	suffix := uuid.New().String()[:6]
	owner := createTestUser(t, db, "driver", "+8801744"+suffix, "multi_role_d_"+suffix+"@test.local")
	admin := createTestUser(t, db, "admin", "+8801733"+suffix, "multi_role_a_"+suffix+"@test.local")
	t.Cleanup(func() {
		if db.Migrator().HasTable("user_active_roles") {
			db.Exec("DELETE FROM user_active_roles WHERE user_id = ? OR approved_by = ?", owner.ID, admin.ID)
		}
		db.Exec("DELETE FROM notifications WHERE user_id = ?", owner.ID)
		db.Exec("DELETE FROM merchants WHERE user_id = ?", owner.ID)
		db.Exec("DELETE FROM merchant_onboarding_applications WHERE user_id = ?", owner.ID)
		db.Exec("DELETE FROM users WHERE id IN (?, ?)", owner.ID, admin.ID)
	})

	lat, lng := 23.7461, 90.3742
	storePhone := fmt.Sprintf("017%08d", time.Now().UnixNano()%100000000)
	app, err := svc.SubmitMerchantOnboarding(ctx, owner.ID, &SubmitMerchantOnboardingRequest{
		BusinessName: "MultiRole Kitchen " + suffix,
		BusinessType: "restaurant",
		StorePhone:   storePhone,
		FullAddress:  "Road 27, Dhanmondi",
		Latitude:     &lat,
		Longitude:    &lng,
	})
	if err != nil {
		t.Fatalf("a rider account applying as merchant should succeed, got %v", err)
	}

	for _, doc := range []string{"trade_license", "nid_front", "nid_back"} {
		if err := svc.UploadMerchantDoc(ctx, owner.ID, &UploadMerchantDocRequest{
			DocType: doc,
			FileURL: submitTestStorage + "/onboarding/" + doc + ".jpg",
		}); err != nil {
			t.Fatalf("upload %s: %v", doc, err)
		}
	}
	if _, err := svc.SubmitMerchantOnboardingForReview(ctx, owner.ID); err != nil {
		t.Fatalf("submit for review failed: %v", err)
	}

	if err := svc.ReviewMerchantOnboarding(ctx, admin.ID, &ReviewMerchantOnboardingRequest{
		ApplicationID: app.ID.String(),
		Action:        "approve",
	}); err != nil {
		t.Fatalf("approving merchant onboarding for rider account failed: %v", err)
	}

	var stores int64
	if err := db.Raw("SELECT COUNT(*) FROM merchants WHERE user_id = ?", owner.ID).Scan(&stores).Error; err != nil {
		t.Fatalf("query merchants: %v", err)
	}
	if stores != 1 {
		t.Fatalf("expected 1 merchant store created for rider user, found %d", stores)
	}

	var role string
	if err := db.Raw("SELECT role FROM users WHERE id = ?", owner.ID).Scan(&role).Error; err != nil {
		t.Fatalf("query user role: %v", err)
	}
	if role != "driver" {
		t.Fatalf("account must keep its active session role 'driver' until switched, got %q", role)
	}

	if db.Migrator().HasTable("user_active_roles") {
		var activeRoles []string
		if err := db.Raw("SELECT role FROM user_active_roles WHERE user_id = ? AND is_active = true", owner.ID).Scan(&activeRoles).Error; err != nil {
			t.Fatalf("query user_active_roles: %v", err)
		}
		roleSet := make(map[string]bool, len(activeRoles))
		for _, r := range activeRoles {
			roleSet[r] = true
		}
		for _, want := range []string{"driver", "customer", "merchant"} {
			if !roleSet[want] {
				t.Fatalf("expected active role %q in user_active_roles, got %v", want, activeRoles)
			}
		}
	}

	if _, err := svc.SubmitMerchantOnboarding(ctx, owner.ID, &SubmitMerchantOnboardingRequest{
		BusinessName: "Second Kitchen " + suffix,
		BusinessType: "restaurant",
		StorePhone:   storePhone,
		FullAddress:  "Road 27, Dhanmondi",
		Latitude:     &lat,
		Longitude:    &lng,
	}); submitErrCode(err) != "application_approved" {
		t.Fatalf("re-applying after approval: want application_approved, got %v", err)
	}
}
