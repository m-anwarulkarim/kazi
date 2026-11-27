package logistics

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
)

const testStorageBase = "https://files.example.test/media"

func errCode(err error) string {
	var ue *logisticsUserError
	if errors.As(err, &ue) {
		return ue.Code
	}
	return ""
}

func TestValidateVehicleType(t *testing.T) {
	for _, ok := range []string{"bicycle", " Motorcycle ", "ev_bike", "TRUCK"} {
		if _, err := validateVehicleType(ok); err != nil {
			t.Errorf("%q should be accepted: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "scooter", "rocket"} {
		if _, err := validateVehicleType(bad); errCode(err) != "invalid_vehicle_type" {
			t.Errorf("%q should give invalid_vehicle_type, got %v", bad, err)
		}
	}
}

func TestNormalizeNID(t *testing.T) {
	cases := []struct {
		in, want, code string
	}{
		{"1234567890", "1234567890", ""},
		{"1234 5678 90123", "1234567890123", ""},
		{"১২৩৪৫৬৭৮৯০", "1234567890", ""},
		{"12345678901234567", "12345678901234567", ""},
		{"123456789", "", "invalid_nid"},
		{"12345678901", "", "invalid_nid"},
		{"12345abcde", "", "invalid_nid"},
		{"", "", "invalid_nid"},
	}
	for _, c := range cases {
		got, err := normalizeNID(c.in)
		if got != c.want || errCode(err) != c.code {
			t.Errorf("normalizeNID(%q) = %q,%q want %q,%q", c.in, got, errCode(err), c.want, c.code)
		}
	}
}

func TestNormalizeVehicleNumber(t *testing.T) {
	if got, err := normalizeVehicleNumber("  dhaka  metro-la 12-3456 ", "motorcycle"); err != nil || got != "DHAKA METRO-LA 12-3456" {
		t.Errorf("got %q, %v", got, err)
	}
	if got, err := normalizeVehicleNumber("", "bicycle"); err != nil || got != "" {
		t.Errorf("bicycle without plate must be allowed: %q, %v", got, err)
	}
	if _, err := normalizeVehicleNumber("   ", "motorcycle"); errCode(err) != "invalid_vehicle_number" {
		t.Errorf("empty plate for motorcycle: %v", err)
	}
	if _, err := normalizeVehicleNumber(strings.Repeat("A", 31), "car"); errCode(err) != "invalid_vehicle_number" {
		t.Errorf("overlong plate: %v", err)
	}
}

func TestParseLicenseExpiry(t *testing.T) {
	// 20:00 UTC on 2026-06-10 is already 2026-06-11 in Dhaka.
	now := time.Date(2026, 6, 10, 20, 0, 0, 0, time.UTC)
	if d, err := parseLicenseExpiry("", now); err != nil || d != nil {
		t.Errorf("empty must be allowed: %v %v", d, err)
	}
	if _, err := parseLicenseExpiry("2026-06-11", now); err != nil {
		t.Errorf("today (Dhaka) must be valid: %v", err)
	}
	if _, err := parseLicenseExpiry("2026-06-10", now); errCode(err) != "license_expired" {
		t.Errorf("yesterday (Dhaka) must be expired: %v", err)
	}
	if _, err := parseLicenseExpiry("11/06/2026", now); errCode(err) != "invalid_license_expiry" {
		t.Errorf("bad format: %v", err)
	}
}

func TestNormalizeBDMobile(t *testing.T) {
	for _, in := range []string{"01712345678", "+8801712345678", "8801712345678", "০১৭১২৩৪৫৬৭৮", "1712345678", "01712-345678"} {
		got, err := normalizeBDMobile(in)
		if err != nil || got != "01712345678" {
			t.Errorf("normalizeBDMobile(%q) = %q, %v", in, got, err)
		}
	}
	for _, in := range []string{"", "0171234", "01212345678", "abc", "+8801712345678999"} {
		if _, err := normalizeBDMobile(in); errCode(err) != "invalid_phone" {
			t.Errorf("normalizeBDMobile(%q) should be invalid_phone, got %v", in, err)
		}
	}
}

func TestNormalizePhoneForCountry_UK_US(t *testing.T) {
	for _, in := range []string{"07873754167", "+447873754167", "7873754167", "+4407873754167"} {
		got, err := NormalizePhoneForCountry(in, "GB")
		if err != nil || got != "07873754167" {
			t.Errorf("NormalizePhoneForCountry(%q, GB) = %q, %v", in, got, err)
		}
	}
	if _, err := NormalizePhoneForCountry("+7873754167", "GB"); errCode(err) != "invalid_phone" {
		t.Errorf("+7873754167 must fail GB validation, got %v", err)
	}
	if got, err := NormalizePhoneForCountry("+12025550123", "US"); err != nil || got != "2025550123" {
		t.Errorf("NormalizePhoneForCountry US failed: %q, %v", got, err)
	}
}

func TestValidateDocType(t *testing.T) {
	for _, ok := range []string{"nid_front", "NID_BACK", "license", "vehicle_photo", "selfie"} {
		if _, err := validateDocType(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	if _, err := validateDocType("passport"); errCode(err) != "doc_type_invalid" {
		t.Errorf("passport: %v", err)
	}
}

func TestValidateFileURL(t *testing.T) {
	good := testStorageBase + "/onboarding/abc.jpg"
	if got, err := validateFileURL(good, testStorageBase); err != nil || got != good {
		t.Fatalf("own storage URL must pass: %q, %v", got, err)
	}
	if _, err := validateFileURL(good, testStorageBase+"/"); err != nil {
		t.Errorf("trailing slash on base must not matter: %v", err)
	}
	bad := []string{
		"https://evil.example.test/media/onboarding/a.jpg",
		"http://files.example.test/media/onboarding/a.jpg",
		"https://files.example.test/other/a.jpg",
		"https://files.example.test/media/../secret.jpg",
		"https://files.example.test.evil.test/media/a.jpg",
		"https://user:pw@files.example.test/media/a.jpg",
		"javascript:alert(1)",
		"/media/onboarding/a.jpg",
	}
	for _, u := range bad {
		if _, err := validateFileURL(u, testStorageBase); errCode(err) != "invalid_file_url" {
			t.Errorf("%q must be invalid_file_url, got %v", u, err)
		}
	}
	if _, err := validateFileURL("", testStorageBase); errCode(err) != "file_url_required" {
		t.Errorf("empty: %v", err)
	}
	if _, err := validateFileURL(good, ""); errCode(err) != "invalid_file_url" {
		t.Errorf("unconfigured storage must fail closed: %v", err)
	}
}

// numericPhone appends a random hex suffix to a phone prefix as digits only (a-f become 0-5), so test users
// always pass the Bangladeshi-mobile validation the onboarding flow now applies.
func numericPhone(prefix, hexSuffix string) string {
	var sb strings.Builder
	sb.WriteString(prefix)
	for _, r := range hexSuffix {
		if r >= 'a' && r <= 'f' {
			r = '0' + (r - 'a')
		}
		sb.WriteRune(r)
	}
	return sb.String()
}

// digitsPhone builds a unique, valid +88017XXXXXXXX number for a throwaway user.
func digitsPhone() string {
	return fmt.Sprintf("+88017%08d", time.Now().UnixNano()%100000000)
}

func TestRiderOnboardingSubmitAndUploadIntegration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	svc := NewLogisticsService(NewLogisticsRepository(db), db, nil, nil)
	svc.SetStorageBaseURL(testStorageBase)

	suffix := uuid.New().String()[:8]
	user := createTestUser(t, db, "customer", digitsPhone(), "rider_val_"+suffix+"@test.local")
	t.Cleanup(func() {
		db.Exec("DELETE FROM driver_onboarding_applications WHERE user_id = ?", user.ID)
		db.Exec("DELETE FROM users WHERE id = ?", user.ID)
	})

	var cityID uuid.UUID
	if err := db.Raw("SELECT id FROM cities WHERE is_active = true LIMIT 1").Scan(&cityID).Error; err != nil || cityID == uuid.Nil {
		t.Skip("no active city in test database")
	}
	future := time.Now().AddDate(1, 0, 0).Format("2006-01-02")
	valid := func() *SubmitOnboardingRequest {
		return &SubmitOnboardingRequest{
			VehicleType: "motorcycle", VehicleNumber: " dhaka metro-la 12-" + suffix[:4] + " ",
			LicenseNumber: "LIC123", LicenseExpiry: future, NIDNumber: "১২৩৪৫৬৭৮৯০",
			CityID: cityID.String(),
		}
	}

	errCases := []struct {
		name   string
		mutate func(*SubmitOnboardingRequest)
		code   string
	}{
		{"vehicle type", func(r *SubmitOnboardingRequest) { r.VehicleType = "rocket" }, "invalid_vehicle_type"},
		{"vehicle number", func(r *SubmitOnboardingRequest) { r.VehicleNumber = "  " }, "invalid_vehicle_number"},
		{"nid", func(r *SubmitOnboardingRequest) { r.NIDNumber = "123" }, "invalid_nid"},
		{"licence format", func(r *SubmitOnboardingRequest) { r.LicenseExpiry = "tomorrow" }, "invalid_license_expiry"},
		{"licence expired", func(r *SubmitOnboardingRequest) { r.LicenseExpiry = "2001-01-01" }, "license_expired"},
		{"city garbage", func(r *SubmitOnboardingRequest) { r.CityID = "not-a-uuid" }, "invalid_city"},
		{"city unknown", func(r *SubmitOnboardingRequest) { r.CityID = uuid.NewString() }, "invalid_city"},
	}
	for _, c := range errCases {
		req := valid()
		c.mutate(req)
		if _, err := svc.SubmitOnboarding(ctx, user.ID, req); errCode(err) != c.code {
			t.Errorf("%s: want %s, got %v", c.name, c.code, err)
		}
	}

	app, err := svc.SubmitOnboarding(ctx, user.ID, valid())
	if err != nil {
		t.Fatalf("valid submit failed: %v", err)
	}
	if app.NIDNumber == nil || *app.NIDNumber != "1234567890" {
		t.Errorf("NID not normalised: %v", app.NIDNumber)
	}
	if app.VehicleNumber == nil || !strings.HasPrefix(*app.VehicleNumber, "DHAKA METRO-LA 12-") {
		t.Errorf("vehicle number not normalised: %v", app.VehicleNumber)
	}

	if _, err := svc.SubmitOnboarding(ctx, user.ID, valid()); errCode(err) != "application_exists" {
		t.Errorf("duplicate application: %v", err)
	}

	good := testStorageBase + "/onboarding/nid-front.jpg"
	if _, err := svc.UploadOnboardingDoc(ctx, user.ID, &UploadOnboardingDocRequest{DocType: "passport", FileURL: good}); errCode(err) != "doc_type_invalid" {
		t.Errorf("doc type: %v", err)
	}
	if _, err := svc.UploadOnboardingDoc(ctx, user.ID, &UploadOnboardingDocRequest{DocType: "nid_front", FileURL: "https://evil.example.test/x.jpg"}); errCode(err) != "invalid_file_url" {
		t.Errorf("foreign url: %v", err)
	}
	up, err := svc.UploadOnboardingDoc(ctx, user.ID, &UploadOnboardingDocRequest{DocType: "nid_front", FileURL: good})
	if err != nil || up.NIDFrontURL == nil || *up.NIDFrontURL != good {
		t.Fatalf("own-storage upload failed: %v", err)
	}
	replacement := testStorageBase + "/onboarding/nid-front-2.jpg"
	up, err = svc.UploadOnboardingDoc(ctx, user.ID, &UploadOnboardingDocRequest{DocType: "nid_front", FileURL: replacement})
	if err != nil || *up.NIDFrontURL != replacement {
		t.Fatalf("replacing a document failed: %v", err)
	}
	if up.Status != models.OnboardingDocumentsUploaded {
		t.Errorf("status after first doc = %q", up.Status)
	}
}

func TestRiderSubmitRejectsInvalidAccountPhone(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	svc := NewLogisticsService(NewLogisticsRepository(db), db, nil, nil)
	suffix := uuid.New().String()[:8]
	user := createTestUser(t, db, "customer", "+88012"+fmt.Sprintf("%06d", time.Now().UnixNano()%1000000), "rider_ph_"+suffix+"@test.local") // 012… is not a mobile prefix
	t.Cleanup(func() { db.Exec("DELETE FROM users WHERE id = ?", user.ID) })
	_, err := svc.SubmitOnboarding(ctx, user.ID, &SubmitOnboardingRequest{VehicleType: "bicycle"})
	if errCode(err) != "invalid_phone" {
		t.Fatalf("want invalid_phone, got %v", err)
	}
}

func TestRiderSubmitForReviewIntegration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	svc := NewLogisticsService(NewLogisticsRepository(db), db, nil, nil)
	svc.SetStorageBaseURL(testStorageBase)

	suffix := uuid.New().String()[:8]
	user := createTestUser(t, db, "customer", digitsPhone(), "rider_sub_"+suffix+"@test.local")
	t.Cleanup(func() {
		db.Exec("DELETE FROM driver_onboarding_applications WHERE user_id = ?", user.ID)
		db.Exec("DELETE FROM users WHERE id = ?", user.ID)
	})

	if _, err := svc.SubmitOnboardingForReview(ctx, user.ID); errCode(err) != "no_application" {
		t.Fatalf("no application yet: want no_application, got %v", err)
	}
	if _, err := svc.SubmitOnboarding(ctx, user.ID, &SubmitOnboardingRequest{VehicleType: "bicycle"}); err != nil {
		t.Fatalf("application failed: %v", err)
	}

	var ue *logisticsUserError
	_, err := svc.SubmitOnboardingForReview(ctx, user.ID)
	if !errors.As(err, &ue) || ue.Code != "documents_missing" {
		t.Fatalf("want documents_missing, got %v", err)
	}
	if missing, _ := ue.Data["missing"].([]string); len(missing) != 5 {
		t.Fatalf("want 5 missing documents, got %v", ue.Data["missing"])
	}

	docs := []string{"nid_front", "nid_back", "license", "vehicle_photo", "selfie"}
	for i, d := range docs {
		app, err := svc.UploadOnboardingDoc(ctx, user.ID, &UploadOnboardingDocRequest{DocType: d, FileURL: testStorageBase + "/onboarding/" + d + ".jpg"})
		if err != nil {
			t.Fatalf("upload %s: %v", d, err)
		}
		// Uploading — even the last document — never submits the application on its own.
		if app.Status != models.OnboardingDocumentsUploaded {
			t.Fatalf("after %d/5 uploads status = %q, want documents_uploaded", i+1, app.Status)
		}
	}

	app, err := svc.SubmitOnboardingForReview(ctx, user.ID)
	if err != nil || app.Status != models.OnboardingUnderReview {
		t.Fatalf("submit failed: %v %+v", err, app)
	}
	if again, err := svc.SubmitOnboardingForReview(ctx, user.ID); err != nil || again.Status != models.OnboardingUnderReview {
		t.Fatalf("second submit must be idempotent: %v", err)
	}

	// Replacing a document after submission keeps the application in review.
	up, err := svc.UploadOnboardingDoc(ctx, user.ID, &UploadOnboardingDocRequest{DocType: "selfie", FileURL: testStorageBase + "/onboarding/selfie-2.jpg"})
	if err != nil || up.Status != models.OnboardingUnderReview {
		t.Fatalf("replacing a document must not leave review: %v %+v", err, up)
	}
}

// Multi-role support: a merchant account can also apply and be approved as a rider on the same login.
func TestRiderMultiRoleApprovalIntegration(t *testing.T) {
	db := openTestDB(t)
	ctx := context.Background()
	svc := NewLogisticsService(NewLogisticsRepository(db), db, nil, nil)
	svc.SetStorageBaseURL(testStorageBase)
	suffix := uuid.New().String()[:8]
	owner := createTestUser(t, db, "merchant", digitsPhone(), "multi_role_m_"+suffix+"@test.local")
	admin := createTestUser(t, db, "admin", numericPhone("+8801733", suffix[:6]), "multi_role_a_"+suffix+"@test.local")
	t.Cleanup(func() {
		if db.Migrator().HasTable("user_active_roles") {
			db.Exec("DELETE FROM user_active_roles WHERE user_id = ? OR approved_by = ?", owner.ID, admin.ID)
		}
		db.Exec("DELETE FROM notifications WHERE user_id = ?", owner.ID)
		db.Exec("DELETE FROM drivers WHERE user_id = ?", owner.ID)
		db.Exec("DELETE FROM driver_onboarding_applications WHERE user_id = ?", owner.ID)
		db.Exec("DELETE FROM users WHERE id IN (?, ?)", owner.ID, admin.ID)
	})

	vn := "DHAKA-" + strings.ToUpper(suffix)
	nid := "29" + fmt.Sprintf("%08d", time.Now().UnixNano()%100000000)
	app, err := svc.SubmitOnboarding(ctx, owner.ID, &SubmitOnboardingRequest{
		VehicleType:   "motorcycle",
		VehicleNumber: vn,
		LicenseNumber: "LIC-" + suffix,
		NIDNumber:     nid,
	})
	if err != nil {
		t.Fatalf("a merchant account applying as rider should succeed, got %v", err)
	}

	for _, doc := range []string{"nid_front", "nid_back", "license", "vehicle_photo", "selfie"} {
		if _, err := svc.UploadOnboardingDoc(ctx, owner.ID, &UploadOnboardingDocRequest{
			DocType: doc,
			FileURL: testStorageBase + "/onboarding/" + doc + ".jpg",
		}); err != nil {
			t.Fatalf("upload %s: %v", doc, err)
		}
	}
	if _, err := svc.SubmitOnboardingForReview(ctx, owner.ID); err != nil {
		t.Fatalf("submit for review failed: %v", err)
	}

	if err := svc.ReviewOnboarding(ctx, admin.ID, &ReviewOnboardingRequest{
		ApplicationID: app.ID.String(),
		Action:        "approve",
	}); err != nil {
		t.Fatalf("approving rider onboarding for merchant account failed: %v", err)
	}

	var driver models.Driver
	if err := db.First(&driver, "user_id = ?", owner.ID).Error; err != nil {
		t.Fatalf("expected driver row created for merchant user: %v", err)
	}
	if !driver.IsVerified {
		t.Fatalf("expected approved driver to be verified")
	}

	var role string
	if err := db.Raw("SELECT role FROM users WHERE id = ?", owner.ID).Scan(&role).Error; err != nil {
		t.Fatalf("query user role: %v", err)
	}
	if role != "merchant" {
		t.Fatalf("account must keep its active session role 'merchant' until switched, got %q", role)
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
		for _, want := range []string{"merchant", "customer", "driver"} {
			if !roleSet[want] {
				t.Fatalf("expected active role %q in user_active_roles, got %v", want, activeRoles)
			}
		}
	}

	if _, err := svc.SubmitOnboarding(ctx, owner.ID, &SubmitOnboardingRequest{VehicleType: "bicycle"}); errCode(err) != "application_approved" {
		t.Fatalf("re-applying after approval: want application_approved, got %v", err)
	}
}
