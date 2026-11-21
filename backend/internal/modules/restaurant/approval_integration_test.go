package restaurant

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("DISPATCH_TEST_DSN")
	if dsn == "" {
		t.Skip("DISPATCH_TEST_DSN not set; skipping integration test")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}
	return db
}

func createTestUser(t *testing.T, db *gorm.DB, role, phone, email string) *models.User {
	t.Helper()
	u := &models.User{
		ID:           uuid.New(),
		FullName:     "Test " + role,
		Phone:        phone,
		Email:        &email,
		Role:         role,
		Status:       "active",
		PasswordHash: "dummyhash",
	}
	if err := db.Create(u).Error; err != nil {
		t.Fatalf("create test user failed: %v", err)
	}
	return u
}

func TestMerchantApprovalIntegration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	repo := NewRestaurantRepository(db)
	svc := NewRestaurantService(repo, db, nil, nil)

	suffix := uuid.New().String()[:6]
	customer := createTestUser(t, db, "customer", "+8801799"+suffix, "cust_"+suffix+"@test.local")
	admin := createTestUser(t, db, "admin", "+8801788"+suffix, "adm_"+suffix+"@test.local")
	superAdmin := createTestUser(t, db, "super_admin", "+8801777"+suffix, "super_"+suffix+"@test.local")

	// 1. Submit onboarding application without documents
	app := &models.MerchantOnboardingApplication{
		ID:           uuid.New(),
		UserID:       customer.ID,
		BusinessName: "Test Kitchen " + suffix,
		BusinessType: "restaurant",
		Status:       models.MerchantOnboardingPending,
	}
	if err := db.Create(app).Error; err != nil {
		t.Fatalf("failed to create onboarding application: %v", err)
	}

	// 2. Approve without docs fails with 409 code documents_missing
	err := repo.ApproveMerchantOnboarding(ctx, app.ID, admin.ID, false, "")
	if err == nil {
		t.Fatal("expected ApproveMerchantOnboarding without docs to fail, but it succeeded")
	}
	var ue *restoFixUserError
	if !errors.As(err, &ue) || ue.Code != "documents_missing" {
		t.Fatalf("expected error code 'documents_missing', got: %v", err)
	}
	missingList, _ := ue.Data["missing"].([]string)
	if len(missingList) != 3 {
		t.Fatalf("expected 3 missing documents (trade_license, nid_front, nid_back), got: %v", missingList)
	}

	// 3. Force approve with admin (not super_admin) fails
	err = repo.ApproveMerchantOnboarding(ctx, app.ID, admin.ID, true, "Management override")
	if err == nil || !strings.Contains(err.Error(), "super admin") {
		t.Fatalf("expected super admin required error, got: %v", err)
	}

	// 4. Force approve with super_admin but empty reason fails
	err = repo.ApproveMerchantOnboarding(ctx, app.ID, superAdmin.ID, true, "   ")
	if err == nil {
		t.Fatal("expected reason_required error when force reason is empty, got nil")
	}

	// 5. Force approve with super_admin and non-empty reason succeeds and audits
	err = repo.ApproveMerchantOnboarding(ctx, app.ID, superAdmin.ID, true, "Legal exemption approved by CEO")
	if err != nil {
		t.Fatalf("force approval by super admin failed: %v", err)
	}

	// Check customer role upgraded to merchant
	var updatedCust models.User
	if err := db.First(&updatedCust, "id = ?", customer.ID).Error; err != nil {
		t.Fatal(err)
	}
	if updatedCust.Role != "merchant" {
		t.Fatalf("expected customer role upgraded to 'merchant', got: %s", updatedCust.Role)
	}

	// Check merchant row created
	var merchant models.Merchant
	if err := db.First(&merchant, "user_id = ?", customer.ID).Error; err != nil {
		t.Fatalf("expected merchant store row created in DB: %v", err)
	}

	// Check audit log row in activity_logs
	var actLogCount int64
	if err := db.Table("activity_logs").Where("entity_id = ? AND action = ?", app.ID.String(), "FORCE_APPROVE_ONBOARDING").Count(&actLogCount).Error; err != nil || actLogCount == 0 {
		t.Fatalf("expected audit trail log in activity_logs, count: %d, err: %v", actLogCount, err)
	}

	// 6. Idempotent double approve
	err = repo.ApproveMerchantOnboarding(ctx, app.ID, superAdmin.ID, false, "")
	if err != nil {
		t.Fatalf("expected idempotent double approve to succeed with nil, got: %v", err)
	}

	// Verify merchant rows not duplicated
	var mCount int64
	_ = db.Model(&models.Merchant{}).Where("user_id = ?", customer.ID).Count(&mCount).Error
	if mCount != 1 {
		t.Fatalf("expected exactly 1 merchant row, got: %d", mCount)
	}

	// 7. Duplicate NID protection
	nidVal := "19901234567890123"
	_ = db.Model(&app).Update("nid_number", nidVal).Error

	cust2 := createTestUser(t, db, "customer", "+8801766"+suffix, "cust2_"+suffix+"@test.local")
	app2 := &models.MerchantOnboardingApplication{
		ID:           uuid.New(),
		UserID:       cust2.ID,
		BusinessName: "Second Store " + suffix,
		BusinessType: "grocery",
		NIDNumber:    &nidVal,
		Status:       models.MerchantOnboardingPending,
		Documents:    models.JSON(`{"trade_license":"http://doc.local/tl","nid_front":"http://doc.local/nf","nid_back":"http://doc.local/nb"}`),
	}
	if err := db.Create(app2).Error; err != nil {
		t.Fatal(err)
	}

	err = repo.ApproveMerchantOnboarding(ctx, app2.ID, superAdmin.ID, false, "")
	if err == nil {
		t.Fatal("expected duplicate NID approval to fail, but it succeeded")
	}
	if !errors.As(err, &ue) || ue.Code != "nid_in_use" {
		t.Fatalf("expected 'nid_in_use' code, got: %v", err)
	}

	// 8. Rejection requires reason
	cust3 := createTestUser(t, db, "customer", "+8801755"+suffix, "cust3_"+suffix+"@test.local")
	app3 := &models.MerchantOnboardingApplication{
		ID:           uuid.New(),
		UserID:       cust3.ID,
		BusinessName: "Third Store " + suffix,
		BusinessType: "restaurant",
		Status:       models.MerchantOnboardingPending,
	}
	if err := db.Create(app3).Error; err != nil {
		t.Fatal(err)
	}

	err = svc.ReviewMerchantOnboarding(ctx, admin.ID, &ReviewMerchantOnboardingRequest{
		ApplicationID: app3.ID.String(),
		Action:        "reject",
		Reason:        "   ",
	})
	if err == nil {
		t.Fatal("expected reject without reason to fail")
	}

	err = svc.ReviewMerchantOnboarding(ctx, admin.ID, &ReviewMerchantOnboardingRequest{
		ApplicationID: app3.ID.String(),
		Action:        "reject",
		Reason:        "Invalid trade license documentation",
	})
	if err != nil {
		t.Fatalf("reject with reason failed: %v", err)
	}

	// Check status rejected and reviewer stored
	var rejApp models.MerchantOnboardingApplication
	_ = db.First(&rejApp, "id = ?", app3.ID).Error
	if rejApp.Status != models.MerchantOnboardingRejected || rejApp.RejectionReason == nil || *rejApp.RejectionReason != "Invalid trade license documentation" {
		t.Fatalf("expected application marked as rejected with reason stored, got: %+v", rejApp)
	}

	// 9. Reapplication after rejection allowed
	resubLat, resubLng := 23.7461, 90.3742
	newApp, err := svc.SubmitMerchantOnboarding(ctx, cust3.ID, &SubmitMerchantOnboardingRequest{
		BusinessName: "Third Store Resubmitted",
		BusinessType: "restaurant",
		StorePhone:   "01712345678",
		FullAddress:  "Road 27, Dhanmondi, Dhaka",
		Latitude:     &resubLat,
		Longitude:    &resubLng,
	})
	if err != nil {
		t.Fatalf("expected reapplication after rejection to be allowed, got error: %v", err)
	}
	if newApp.ID == app3.ID {
		t.Fatal("expected new application ID for reapplication")
	}
}

func TestMerchantNotificationOnReviewIntegration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	repo := NewRestaurantRepository(db)
	svc := NewRestaurantService(repo, db, nil, nil)

	suffix := uuid.New().String()[:6]
	applicant := createTestUser(t, db, "customer", "+8801755"+suffix, "notif_cust_"+suffix+"@test.local")
	admin := createTestUser(t, db, "admin", "+8801744"+suffix, "notif_adm_"+suffix+"@test.local")

	// 1. Submit application with docs
	docJSON, _ := json.Marshal(map[string]string{
		"trade_license": "https://s3.example.com/trade.pdf",
		"nid_front":     "https://s3.example.com/nid_f.jpg",
		"nid_back":      "https://s3.example.com/nid_b.jpg",
	})
	app := &models.MerchantOnboardingApplication{
		ID:           uuid.New(),
		UserID:       applicant.ID,
		BusinessName: "Notif Test Kitchen " + suffix,
		BusinessType: "restaurant",
		Documents:    docJSON,
		Status:       models.MerchantOnboardingDocsUploaded,
	}
	if err := db.Create(app).Error; err != nil {
		t.Fatalf("failed to create onboarding app: %v", err)
	}

	// 2. Move to under_review -> should create 1 notification row
	err := svc.ReviewMerchantOnboarding(ctx, admin.ID, &ReviewMerchantOnboardingRequest{
		ApplicationID: app.ID.String(),
		Action:        "under_review",
	})
	if err != nil {
		t.Fatalf("under_review review failed: %v", err)
	}

	var notifs []models.Notification
	if err := db.Where("user_id = ? AND type = ?", applicant.ID, "merchant_application_update").Order("created_at ASC").Find(&notifs).Error; err != nil {
		t.Fatalf("failed to query notifications: %v", err)
	}
	if len(notifs) != 1 {
		t.Fatalf("expected exactly 1 notification after under_review, got %d", len(notifs))
	}
	if notifs[0].Type != "merchant_application_update" {
		t.Fatalf("expected notification type merchant_application_update, got %s", notifs[0].Type)
	}

	// 3. Approve -> should create 2nd notification row (now exactly 2 total: under_review + approved)
	err = svc.ReviewMerchantOnboarding(ctx, admin.ID, &ReviewMerchantOnboardingRequest{
		ApplicationID: app.ID.String(),
		Action:        "approve",
	})
	if err != nil {
		t.Fatalf("approve review failed: %v", err)
	}

	notifs = nil
	if err := db.Where("user_id = ? AND type = ?", applicant.ID, "merchant_application_update").Order("created_at ASC").Find(&notifs).Error; err != nil {
		t.Fatalf("failed to query notifications: %v", err)
	}
	if len(notifs) != 2 {
		t.Fatalf("expected exactly 2 notifications after approve, got %d", len(notifs))
	}
	latest := notifs[1]
	if !strings.Contains(latest.Body, "approved") {
		t.Fatalf("expected latest notification body to contain 'approved', got: %s", latest.Body)
	}

	// 4. Double approve (idempotent) -> should NOT create any extra notification
	err = svc.ReviewMerchantOnboarding(ctx, admin.ID, &ReviewMerchantOnboardingRequest{
		ApplicationID: app.ID.String(),
		Action:        "approve",
	})
	if err != nil {
		t.Fatalf("double approve failed: %v", err)
	}

	var count int64
	db.Model(&models.Notification{}).Where("user_id = ? AND type = ?", applicant.ID, "merchant_application_update").Count(&count)
	if count != 2 {
		t.Fatalf("expected idempotent double approve to not create extra notifications, got count %d", count)
	}

	// 5. Test rejection creates exactly one notification row for rejected applicant
	applicant2 := createTestUser(t, db, "customer", "+8801733"+suffix, "notif_cust2_"+suffix+"@test.local")
	app2 := &models.MerchantOnboardingApplication{
		ID:           uuid.New(),
		UserID:       applicant2.ID,
		BusinessName: "Notif Test Kitchen 2 " + suffix,
		BusinessType: "restaurant",
		Status:       models.MerchantOnboardingPending,
	}
	if err := db.Create(app2).Error; err != nil {
		t.Fatalf("failed to create app2: %v", err)
	}

	err = svc.ReviewMerchantOnboarding(ctx, admin.ID, &ReviewMerchantOnboardingRequest{
		ApplicationID: app2.ID.String(),
		Action:        "reject",
		Reason:        "Invalid trade license image",
	})
	if err != nil {
		t.Fatalf("reject review failed: %v", err)
	}

	var rejNotifs []models.Notification
	if err := db.Where("user_id = ? AND type = ?", applicant2.ID, "merchant_application_update").Find(&rejNotifs).Error; err != nil {
		t.Fatalf("failed to query rejected applicant notifications: %v", err)
	}
	if len(rejNotifs) != 1 {
		t.Fatalf("expected exactly 1 notification row for rejected applicant, got %d", len(rejNotifs))
	}
	if !strings.Contains(rejNotifs[0].Body, "Invalid trade license image") {
		t.Fatalf("expected rejection notification to contain rejection reason, got: %s", rejNotifs[0].Body)
	}
}

func TestMerchantApprovalWithLocationAndNearbyIntegration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	repo := NewRestaurantRepository(db)
	svc := NewRestaurantService(repo, db, nil, nil)

	suffix := uuid.New().String()[:6]
	applicant := createTestUser(t, db, "customer", "+8801755"+suffix, "loc_cust_"+suffix+"@test.local")
	admin := createTestUser(t, db, "admin", "+8801744"+suffix, "loc_adm_"+suffix+"@test.local")

	lat := 23.7512
	lng := 90.3742
	phone := "+8801755" + suffix
	address := "House 12, Road 27, Dhanmondi, Dhaka"
	docsJSON, _ := json.Marshal(map[string]string{
		"trade_license": "https://example.local/trade.pdf",
		"nid_front":     "https://example.local/nid_front.jpg",
		"nid_back":      "https://example.local/nid_back.jpg",
	})

	app := &models.MerchantOnboardingApplication{
		ID:           uuid.New(),
		UserID:       applicant.ID,
		BusinessName: "Dhanmondi Diner " + suffix,
		BusinessType: "restaurant",
		StorePhone:   &phone,
		FullAddress:  &address,
		Latitude:     &lat,
		Longitude:    &lng,
		Documents:    models.JSON(docsJSON),
		Status:       models.MerchantOnboardingUnderReview,
	}
	if err := db.Create(app).Error; err != nil {
		t.Fatalf("failed to create onboarding application: %v", err)
	}

	// Approve application
	err := svc.ReviewMerchantOnboarding(ctx, admin.ID, &ReviewMerchantOnboardingRequest{
		ApplicationID: app.ID.String(),
		Action:        "approve",
	})
	if err != nil {
		t.Fatalf("approval failed: %v", err)
	}

	// Verify merchant row was created with phone, address, location, and config
	var merchant models.Merchant
	if err := db.Where("user_id = ? AND LOWER(business_name) = LOWER(?)", applicant.ID, app.BusinessName).First(&merchant).Error; err != nil {
		t.Fatalf("failed to find approved merchant: %v", err)
	}
	if merchant.Phone == nil || *merchant.Phone != phone {
		t.Fatalf("expected phone %s, got %v", phone, merchant.Phone)
	}
	if merchant.FullAddress == nil || *merchant.FullAddress != address {
		t.Fatalf("expected address %s, got %v", address, merchant.FullAddress)
	}
	if merchant.Location.Lat == 0 && merchant.Location.Lng == 0 {
		t.Fatalf("expected merchant location to be set, got %+v", merchant.Location)
	}

	// Verify nearby search finds the newly approved store
	nearby, err := svc.GetNearbyRestaurants(ctx, lat, lng, 5.0, nil, 10)
	if err != nil {
		t.Fatalf("nearby search failed: %v", err)
	}
	found := false
	for _, m := range nearby {
		if m.ID == merchant.ID {
			found = true
			if m.DistanceKm > 0.5 {
				t.Fatalf("expected store to be within 0.5 km of search origin, got %.2f km", m.DistanceKm)
			}
			break
		}
	}
	if !found {
		t.Fatalf("newly approved merchant %s not found in nearby search results (found %d stores)", merchant.ID, len(nearby))
	}

	// Verify backward compatibility: old application without location gets default location + needs_location=true
	legacyApplicant := createTestUser(t, db, "customer", "+8801722"+suffix, "legacy_cust_"+suffix+"@test.local")
	legacyApp := &models.MerchantOnboardingApplication{
		ID:           uuid.New(),
		UserID:       legacyApplicant.ID,
		BusinessName: "Legacy Kitchen " + suffix,
		BusinessType: "restaurant",
		Documents:    models.JSON(docsJSON),
		Status:       models.MerchantOnboardingUnderReview,
	}
	if err := db.Create(legacyApp).Error; err != nil {
		t.Fatalf("failed to create legacy app: %v", err)
	}
	if err := svc.ReviewMerchantOnboarding(ctx, admin.ID, &ReviewMerchantOnboardingRequest{
		ApplicationID: legacyApp.ID.String(),
		Action:        "approve",
	}); err != nil {
		t.Fatalf("legacy approval failed: %v", err)
	}

	var legacyMerchant models.Merchant
	if err := db.Where("user_id = ? AND LOWER(business_name) = LOWER(?)", legacyApplicant.ID, legacyApp.BusinessName).First(&legacyMerchant).Error; err != nil {
		t.Fatalf("failed to find legacy merchant: %v", err)
	}
	var cfg map[string]interface{}
	if err := json.Unmarshal(legacyMerchant.Config, &cfg); err != nil {
		t.Fatalf("failed to unmarshal config: %v", err)
	}
	if needsLoc, ok := cfg["needs_location"].(bool); !ok || !needsLoc {
		t.Fatalf("expected needs_location to be true in config for legacy merchant, got %v", cfg["needs_location"])
	}
}
