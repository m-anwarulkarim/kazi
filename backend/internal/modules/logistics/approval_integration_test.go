package logistics

import (
	"context"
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
		FullName:     "Test Rider " + role,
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

func TestRiderApprovalIntegration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	repo := NewLogisticsRepository(db)
	svc := NewLogisticsService(repo, db, nil, nil)

	suffix := uuid.New().String()[:6]
	customer := createTestUser(t, db, "customer", numericPhone("+8801744", suffix), "rider_cust_"+suffix+"@test.local")
	admin := createTestUser(t, db, "admin", numericPhone("+8801733", suffix), "rider_adm_"+suffix+"@test.local")
	superAdmin := createTestUser(t, db, "super_admin", numericPhone("+8801722", suffix), "rider_super_"+suffix+"@test.local")

	vehType := "motorcycle"
	vehNum := "DHAKA-METRO-HA-" + suffix
	nidNum := "2990123456" + suffix

	// 1. Submit rider onboarding application without mandatory docs
	app := &models.DriverOnboardingApplication{
		ID:            uuid.New(),
		UserID:        customer.ID,
		FullName:      customer.FullName,
		Phone:         customer.Phone,
		VehicleType:   &vehType,
		VehicleNumber: &vehNum,
		NIDNumber:     &nidNum,
		Status:        models.OnboardingPending,
	}
	if err := db.Create(app).Error; err != nil {
		t.Fatalf("failed to create rider onboarding application: %v", err)
	}

	// 2. Approve without docs fails with 409 code documents_missing
	err := repo.ApproveOnboarding(ctx, app.ID, admin.ID, false, "", false)
	if err == nil {
		t.Fatal("expected ApproveOnboarding without docs to fail, but it succeeded")
	}
	var ue *logisticsUserError
	if !errors.As(err, &ue) || ue.Code != "documents_missing" {
		t.Fatalf("expected error code 'documents_missing', got: %v", err)
	}
	missingList, _ := ue.Data["missing"].([]string)
	if len(missingList) != 5 {
		t.Fatalf("expected 5 missing documents (nid_front, nid_back, license, vehicle_photo, selfie), got: %v", missingList)
	}

	// 3. Force approve with admin (not super_admin) fails
	err = repo.ApproveOnboarding(ctx, app.ID, admin.ID, true, "Rider override", false)
	if err == nil || !strings.Contains(err.Error(), "super admin") {
		t.Fatalf("expected super admin required error, got: %v", err)
	}

	// 4. Force approve with super_admin but empty reason fails
	err = repo.ApproveOnboarding(ctx, app.ID, superAdmin.ID, true, "   ", false)
	if err == nil {
		t.Fatal("expected reason_required error when force reason is empty, got nil")
	}

	// 5. Force approve with super_admin, non-empty reason, and explicit nid_verified:true
	err = repo.ApproveOnboarding(ctx, app.ID, superAdmin.ID, true, "Special onboarding waiver", true)
	if err != nil {
		t.Fatalf("force approval by super admin failed: %v", err)
	}

	// Check customer role upgraded to driver
	var updatedCust models.User
	if err := db.First(&updatedCust, "id = ?", customer.ID).Error; err != nil {
		t.Fatal(err)
	}
	if updatedCust.Role != "driver" {
		t.Fatalf("expected customer role upgraded to 'driver', got: %s", updatedCust.Role)
	}

	// Check driver row created with NIDVerified=true and IsVerified=true
	var driver models.Driver
	if err := db.First(&driver, "user_id = ?", customer.ID).Error; err != nil {
		t.Fatalf("expected driver profile created in DB: %v", err)
	}
	if !driver.NIDVerified {
		t.Fatal("expected driver.NIDVerified to be true because admin sent nid_verified=true")
	}
	if !driver.IsVerified {
		t.Fatal("expected driver.IsVerified to be true after approval")
	}

	// Check audit trail recorded in activity_logs
	var actLogCount int64
	if err := db.Table("activity_logs").Where("entity_id = ? AND action = ?", app.ID.String(), "FORCE_APPROVE_ONBOARDING").Count(&actLogCount).Error; err != nil || actLogCount == 0 {
		t.Fatalf("expected audit trail log in activity_logs, count: %d, err: %v", actLogCount, err)
	}

	// 6. Idempotent double approve
	err = repo.ApproveOnboarding(ctx, app.ID, superAdmin.ID, false, "", false)
	if err != nil {
		t.Fatalf("expected idempotent double approve to succeed with nil, got: %v", err)
	}

	// 7. Duplicate protection (NID and vehicle number)
	cust2 := createTestUser(t, db, "customer", numericPhone("+8801711", suffix), "rider_cust2_"+suffix+"@test.local")
	diffVeh := "DHAKA-DIFF-" + suffix
	app2 := &models.DriverOnboardingApplication{
		ID:            uuid.New(),
		UserID:        cust2.ID,
		FullName:      cust2.FullName,
		Phone:         cust2.Phone,
		VehicleType:   &vehType,
		VehicleNumber: &diffVeh,
		NIDNumber:     &nidNum, // duplicate NID!
		Status:        models.OnboardingPending,
	}
	if err := db.Create(app2).Error; err != nil {
		t.Fatal(err)
	}

	err = repo.ApproveOnboarding(ctx, app2.ID, superAdmin.ID, true, "force test", false)
	if err == nil {
		t.Fatal("expected duplicate NID approval to fail, but it succeeded")
	}
	if !errors.As(err, &ue) || ue.Code != "nid_in_use" {
		t.Fatalf("expected 'nid_in_use' code, got: %v", err)
	}

	// Duplicate vehicle number test
	diffNID := "9999999" + suffix
	app2.NIDNumber = &diffNID
	app2.VehicleNumber = &vehNum // duplicate vehicle!
	_ = db.Save(app2).Error

	err = repo.ApproveOnboarding(ctx, app2.ID, superAdmin.ID, true, "force test", false)
	if err == nil {
		t.Fatal("expected duplicate vehicle_number approval to fail, but it succeeded")
	}
	if !errors.As(err, &ue) || ue.Code != "vehicle_in_use" {
		t.Fatalf("expected 'vehicle_in_use' code, got: %v", err)
	}

	// 8. Rejection requires reason
	cust3 := createTestUser(t, db, "customer", numericPhone("+8801700", suffix), "rider_cust3_"+suffix+"@test.local")
	app3 := &models.DriverOnboardingApplication{
		ID:          uuid.New(),
		UserID:      cust3.ID,
		FullName:    cust3.FullName,
		Phone:       cust3.Phone,
		VehicleType: &vehType,
		Status:      models.OnboardingPending,
	}
	if err := db.Create(app3).Error; err != nil {
		t.Fatal(err)
	}

	err = svc.ReviewOnboarding(ctx, admin.ID, &ReviewOnboardingRequest{
		ApplicationID: app3.ID.String(),
		Action:        "reject",
		Reason:        "   ",
	})
	if err == nil {
		t.Fatal("expected reject without reason to fail")
	}

	err = svc.ReviewOnboarding(ctx, admin.ID, &ReviewOnboardingRequest{
		ApplicationID: app3.ID.String(),
		Action:        "reject",
		Reason:        "Driving license expired and blurred selfie",
	})
	if err != nil {
		t.Fatalf("reject with reason failed: %v", err)
	}

	// Check status rejected and reviewer stored
	var rejApp models.DriverOnboardingApplication
	_ = db.First(&rejApp, "id = ?", app3.ID).Error
	if rejApp.Status != models.OnboardingRejected || rejApp.RejectionReason == nil || *rejApp.RejectionReason != "Driving license expired and blurred selfie" {
		t.Fatalf("expected application marked as rejected with reason stored, got: %+v", rejApp)
	}

	// 9. Reapplication after rejection allowed
	newApp, err := svc.SubmitOnboarding(ctx, cust3.ID, &SubmitOnboardingRequest{
		VehicleType: "bicycle",
	})
	if err != nil {
		t.Fatalf("expected reapplication after rejection to be allowed, got error: %v", err)
	}
	if newApp.ID == app3.ID {
		t.Fatal("expected new application ID for reapplication")
	}
}

func TestRiderNotificationOnReviewIntegration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	repo := NewLogisticsRepository(db)
	svc := NewLogisticsService(repo, db, nil, nil)

	suffix := uuid.New().String()[:6]
	applicant := createTestUser(t, db, "customer", numericPhone("+8801655", suffix), "rider_notif_cust_"+suffix+"@test.local")
	admin := createTestUser(t, db, "admin", numericPhone("+8801644", suffix), "rider_notif_adm_"+suffix+"@test.local")

	vehType := "motorcycle"
	vehNum := "DHAKA-NOTIF-" + suffix
	licNum := "DL-NOTIF-" + suffix
	nidNum := "5555555" + suffix
	docURL := "https://s3.example.com/doc.jpg"

	// 1. Submit application with docs
	app := &models.DriverOnboardingApplication{
		ID:              uuid.New(),
		UserID:          applicant.ID,
		FullName:        applicant.FullName,
		Phone:           applicant.Phone,
		VehicleType:     &vehType,
		VehicleNumber:   &vehNum,
		LicenseNumber:   &licNum,
		NIDNumber:       &nidNum,
		NIDFrontURL:     &docURL,
		NIDBackURL:      &docURL,
		LicenseURL:      &docURL,
		VehiclePhotoURL: &docURL,
		SelfieURL:       &docURL,
		Status:          models.OnboardingDocumentsUploaded,
	}
	if err := db.Create(app).Error; err != nil {
		t.Fatalf("failed to create onboarding app: %v", err)
	}

	// 2. Move to under_review -> should create 1 notification row
	err := svc.ReviewOnboarding(ctx, admin.ID, &ReviewOnboardingRequest{
		ApplicationID: app.ID.String(),
		Action:        "under_review",
	})
	if err != nil {
		t.Fatalf("under_review review failed: %v", err)
	}

	var notifs []models.Notification
	if err := db.Where("user_id = ? AND type = ?", applicant.ID, "rider_application_update").Order("created_at ASC").Find(&notifs).Error; err != nil {
		t.Fatalf("failed to query notifications: %v", err)
	}
	if len(notifs) != 1 {
		t.Fatalf("expected exactly 1 notification after under_review, got %d", len(notifs))
	}
	if notifs[0].Type != "rider_application_update" {
		t.Fatalf("expected notification type rider_application_update, got %s", notifs[0].Type)
	}

	// 3. Approve -> should create 2nd notification row (now exactly 2 total: under_review + approved)
	err = svc.ReviewOnboarding(ctx, admin.ID, &ReviewOnboardingRequest{
		ApplicationID: app.ID.String(),
		Action:        "approve",
	})
	if err != nil {
		t.Fatalf("approve review failed: %v", err)
	}

	notifs = nil
	if err := db.Where("user_id = ? AND type = ?", applicant.ID, "rider_application_update").Order("created_at ASC").Find(&notifs).Error; err != nil {
		t.Fatalf("failed to query notifications: %v", err)
	}
	if len(notifs) != 2 {
		t.Fatalf("expected exactly 2 notifications after approve, got %d", len(notifs))
	}
	latest := notifs[1]
	if !strings.Contains(latest.Body, "approved") {
		t.Fatalf("expected latest notification body to contain 'approved', got: %s", latest.Body)
	}

	// 4. Double approve (idempotent) -> should NOT create extra notification
	err = svc.ReviewOnboarding(ctx, admin.ID, &ReviewOnboardingRequest{
		ApplicationID: app.ID.String(),
		Action:        "approve",
	})
	if err != nil {
		t.Fatalf("double approve failed: %v", err)
	}

	var count int64
	db.Model(&models.Notification{}).Where("user_id = ? AND type = ?", applicant.ID, "rider_application_update").Count(&count)
	if count != 2 {
		t.Fatalf("expected idempotent double approve to not create extra notifications, got count %d", count)
	}

	// 5. Test rejection creates exactly one notification row for rejected applicant
	applicant2 := createTestUser(t, db, "customer", numericPhone("+8801633", suffix), "rider_notif_cust2_"+suffix+"@test.local")
	app2 := &models.DriverOnboardingApplication{
		ID:          uuid.New(),
		UserID:      applicant2.ID,
		FullName:    applicant2.FullName,
		Phone:       applicant2.Phone,
		VehicleType: &vehType,
		Status:      models.OnboardingPending,
	}
	if err := db.Create(app2).Error; err != nil {
		t.Fatalf("failed to create app2: %v", err)
	}

	err = svc.ReviewOnboarding(ctx, admin.ID, &ReviewOnboardingRequest{
		ApplicationID: app2.ID.String(),
		Action:        "reject",
		Reason:        "Blurred license photo and invalid vehicle registration",
	})
	if err != nil {
		t.Fatalf("reject review failed: %v", err)
	}

	var rejNotifs []models.Notification
	if err := db.Where("user_id = ? AND type = ?", applicant2.ID, "rider_application_update").Find(&rejNotifs).Error; err != nil {
		t.Fatalf("failed to query rejected applicant notifications: %v", err)
	}
	if len(rejNotifs) != 1 {
		t.Fatalf("expected exactly 1 notification row for rejected applicant, got %d", len(rejNotifs))
	}
	if !strings.Contains(rejNotifs[0].Body, "Blurred license photo") {
		t.Fatalf("expected rejection notification to contain rejection reason, got: %s", rejNotifs[0].Body)
	}
}
