package restaurant

import (
	"context"
	"errors"
	"testing"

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

// One account has one role: a rider cannot also become a merchant with the same login.
func TestMerchantRoleConflictIntegration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	svc := NewRestaurantService(NewRestaurantRepository(db), db, nil, nil)
	suffix := uuid.New().String()[:6]
	owner := createTestUser(t, db, "driver", "+8801744"+suffix, "role_conf_d_"+suffix+"@test.local")
	admin := createTestUser(t, db, "admin", "+8801733"+suffix, "role_conf_a_"+suffix+"@test.local")
	t.Cleanup(func() {
		db.Exec("DELETE FROM merchants WHERE user_id = ?", owner.ID)
		db.Exec("DELETE FROM merchant_onboarding_applications WHERE user_id = ?", owner.ID)
		db.Exec("DELETE FROM users WHERE id IN (?, ?)", owner.ID, admin.ID)
	})

	lat, lng := 23.7461, 90.3742
	_, err := svc.SubmitMerchantOnboarding(ctx, owner.ID, &SubmitMerchantOnboardingRequest{
		BusinessName: "Conflict Kitchen " + suffix, BusinessType: "restaurant",
		StorePhone: "01712345678", FullAddress: "Road 27, Dhanmondi", Latitude: &lat, Longitude: &lng,
	})
	if submitErrCode(err) != "role_conflict" {
		t.Fatalf("a rider account applying as merchant: want role_conflict, got %v", err)
	}

	docs := models.JSON([]byte(`{"trade_license":"https://files.example.test/media/a.jpg","nid_front":"https://files.example.test/media/b.jpg","nid_back":"https://files.example.test/media/c.jpg"}`))
	app := &models.MerchantOnboardingApplication{
		ID: uuid.New(), UserID: owner.ID, BusinessName: "Conflict Kitchen " + suffix, BusinessType: "restaurant",
		Status: models.MerchantOnboardingUnderReview, Documents: docs,
	}
	if err := db.Create(app).Error; err != nil {
		t.Fatalf("create application: %v", err)
	}
	err = svc.ReviewMerchantOnboarding(ctx, admin.ID, &ReviewMerchantOnboardingRequest{ApplicationID: app.ID.String(), Action: "approve"})
	if submitErrCode(err) != "role_conflict" {
		t.Fatalf("approving into a rider account: want role_conflict, got %v", err)
	}
	var stores int64
	db.Raw("SELECT COUNT(*) FROM merchants WHERE user_id = ?", owner.ID).Scan(&stores)
	if stores != 0 {
		t.Fatalf("the refused approval must not leave a store behind, found %d", stores)
	}
}
