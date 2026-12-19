package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/config"
	"github.com/kazi/delivery-platform/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type mockUserRepo struct {
	UserRepository
	usersByID    map[uuid.UUID]*models.User
	usersByEmail map[string]*models.User
	usersByPhone map[string]*models.User
	createErr    error
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		usersByID:    make(map[uuid.UUID]*models.User),
		usersByEmail: make(map[string]*models.User),
		usersByPhone: make(map[string]*models.User),
	}
}

func (m *mockUserRepo) Create(ctx context.Context, u *models.User) error {
	if m.createErr != nil {
		return m.createErr
	}
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	if _, exists := m.usersByPhone[u.Phone]; exists {
		return errors.New("duplicate key value violates unique constraint \"users_phone_key\"")
	}
	if u.Email != nil && *u.Email != "" {
		if _, exists := m.usersByEmail[*u.Email]; exists {
			return errors.New("duplicate key value violates unique constraint \"users_email_key\"")
		}
		m.usersByEmail[*u.Email] = u
	}
	m.usersByPhone[u.Phone] = u
	m.usersByID[u.ID] = u
	return nil
}

func (m *mockUserRepo) FindByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	if u, ok := m.usersByID[id]; ok {
		copied := *u
		return &copied, nil
	}
	return nil, nil
}

func (m *mockUserRepo) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	if u, ok := m.usersByEmail[email]; ok {
		copied := *u
		return &copied, nil
	}
	return nil, nil
}

func (m *mockUserRepo) FindByPhone(ctx context.Context, phone string) (*models.User, error) {
	if u, ok := m.usersByPhone[phone]; ok {
		copied := *u
		return &copied, nil
	}
	return nil, nil
}

func (m *mockUserRepo) Update(ctx context.Context, u *models.User) error {
	m.usersByID[u.ID] = u
	if u.Email != nil {
		m.usersByEmail[*u.Email] = u
	}
	m.usersByPhone[u.Phone] = u
	return nil
}

func (m *mockUserRepo) SaveSession(ctx context.Context, session *models.UserSession) error {
	return nil
}

func (m *mockUserRepo) DB() *gorm.DB {
	return nil
}

func newTestAuthService(repo UserRepository) *authService {
	cfg := &config.Config{
		AppName:          "KaziTest",
		JWTAccessSecret:  "test-access-secret-32-bytes-long!",
		JWTRefreshSecret: "test-refresh-secret-32-bytes-long!",
	}
	return &authService{
		repo:     repo,
		cfg:      cfg,
		profiles: &memProfileCache{m: map[uuid.UUID]*UserPublicResponse{}},
	}
}

// 1. Registration with any role (admin, super_admin, merchant, driver, zzz) always yields a customer.
func TestRegisterAlwaysYieldsCustomerRole(t *testing.T) {
	rolesToTest := []string{"admin", "super_admin", "merchant", "driver", "zzz", ""}
	for _, role := range rolesToTest {
		t.Run("role_"+role, func(t *testing.T) {
			repo := newMockUserRepo()
			svc := newTestAuthService(repo)
			ctx := context.Background()

			resp, err := svc.Register(ctx, &RegisterRequest{
				FullName: "Test User",
				Phone:    "+8801711111111",
				Password: "password123",
				Role:     role,
			})
			if err != nil {
				t.Fatalf("unexpected error during register: %v", err)
			}
			if resp.User.Role != RoleCustomer {
				t.Fatalf("expected response role to be %q, got %q", RoleCustomer, resp.User.Role)
			}

			savedUser := repo.usersByPhone["+8801711111111"]
			if savedUser == nil {
				t.Fatal("user was not saved in repo")
			}
			if savedUser.Role != RoleCustomer {
				t.Fatalf("expected saved user role in DB to be %q, got %q", RoleCustomer, savedUser.Role)
			}
		})
	}
}

// 2. Duplicate phone returns 409 code (phone_taken).
func TestRegisterDuplicatePhoneService(t *testing.T) {
	repo := newMockUserRepo()
	existing := &models.User{
		ID:       uuid.New(),
		Phone:    "+8801700000001",
		FullName: "Existing User",
		Role:     RoleCustomer,
		Status:   StatusActive,
	}
	repo.usersByPhone[existing.Phone] = existing
	repo.usersByID[existing.ID] = existing

	svc := newTestAuthService(repo)
	ctx := context.Background()

	_, err := svc.Register(ctx, &RegisterRequest{
		FullName: "New User",
		Phone:    "+8801700000001",
		Password: "password123",
	})
	if !errors.Is(err, ErrPhoneTaken) {
		t.Fatalf("expected ErrPhoneTaken, got %v", err)
	}
}

func TestRegisterDuplicatePhoneHandler(t *testing.T) {
	repo := newMockUserRepo()
	existing := &models.User{
		ID:       uuid.New(),
		Phone:    "+8801700000001",
		FullName: "Existing User",
		Role:     RoleCustomer,
		Status:   StatusActive,
	}
	repo.usersByPhone[existing.Phone] = existing
	repo.usersByID[existing.ID] = existing

	svc := newTestAuthService(repo)
	handler := NewAuthHandler(svc, "")

	reqBody := `{"full_name":"Test User","phone":"+8801700000001","password":"password123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.Register(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected status 409 Conflict, got %d. Body: %s", rec.Code, rec.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	errObj, ok := resp["error"].(map[string]interface{})
	if !ok || errObj["code"] != "phone_taken" {
		t.Fatalf("expected res.error.code to be 'phone_taken', got %v (body: %s)", resp["error"], rec.Body.String())
	}
}

// 3. Master backdoor login test fails without valid bcrypt hash.
func TestMasterBackdoorRemoved(t *testing.T) {
	repo := newMockUserRepo()
	// Password is encrypted with a completely different password
	diffHash, err := bcrypt.GenerateFromPassword([]byte("different_real_password_123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	devEmail := "kazi@gmail.com"
	user := &models.User{
		ID:           uuid.New(),
		Email:        &devEmail,
		Phone:        "+8801700000099",
		PasswordHash: string(diffHash),
		FullName:     "Dev Admin",
		Role:         "super_admin",
		Status:       StatusActive,
	}
	repo.usersByEmail[devEmail] = user
	repo.usersByID[user.ID] = user

	svc := newTestAuthService(repo)
	ctx := context.Background()

	// Attempting login with the old developer identity must fail because hardcoded bypass is removed
	_, err = svc.Login(ctx, &LoginRequest{
		Email:    devEmail,
		Password: "old-developer-password",
	}, "user-agent", "127.0.0.1")

	if err == nil {
		t.Fatal("expected login with old master password to fail, but it succeeded! Backdoor still active.")
	}
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

// 4. UpdateProfile cannot change role.
func TestUpdateProfileCannotChangeRole(t *testing.T) {
	repo := newMockUserRepo()
	id := uuid.New()
	email := "user@example.com"
	user := &models.User{
		ID:           id,
		Email:        &email,
		Phone:        "+8801700000002",
		FullName:     "Initial Name",
		Role:         RoleCustomer,
		Status:       StatusActive,
		PasswordHash: "dummyhash",
	}
	repo.usersByID[id] = user
	repo.usersByEmail[email] = user
	repo.usersByPhone[user.Phone] = user

	svc := newTestAuthService(repo)
	ctx := context.Background()

	updated, err := svc.UpdateProfile(ctx, id, &UpdateProfileRequest{
		FullName: "Changed Name",
	})
	if err != nil {
		t.Fatalf("unexpected error updating profile: %v", err)
	}
	if updated.FullName != "Changed Name" {
		t.Fatalf("expected full name 'Changed Name', got %q", updated.FullName)
	}
	if updated.Role != RoleCustomer {
		t.Fatalf("expected returned role to remain customer, got %q", updated.Role)
	}

	saved := repo.usersByID[id]
	if saved.Role != RoleCustomer {
		t.Fatalf("expected DB role to remain customer, got %q", saved.Role)
	}
}

// 5. Register normalizes UK phone numbers with omitted leading 0 into +447... and rejects bogus +7... for GB.
func TestRegisterCountryPhoneNormalization(t *testing.T) {
	repo := newMockUserRepo()
	svc := newTestAuthService(repo)
	ctx := context.Background()

	resp, err := svc.Register(ctx, &RegisterRequest{
		FullName:    "UK Rider",
		Phone:       "7873754167",
		CountryCode: "GB",
		Password:    "password123",
	})
	if err != nil {
		t.Fatalf("unexpected error registering UK 10-digit number: %v", err)
	}
	if resp.User.Phone != "+447873754167" || resp.User.CountryCode != "GB" {
		t.Fatalf("expected +447873754167 / GB, got %q / %q", resp.User.Phone, resp.User.CountryCode)
	}

	if _, err := svc.Register(ctx, &RegisterRequest{
		FullName:    "Bad UK Rider",
		Phone:       "+7873754167",
		CountryCode: "GB",
		Password:    "password123",
	}); !errors.Is(err, ErrInvalidPhone) {
		t.Fatalf("expected ErrInvalidPhone for +7873754167 in GB, got %v", err)
	}
}

// 6. UpdateProfile fixes a malformed phone number into canonical E.164 and prevents duplicates.
func TestUpdateProfileFixesPhoneAndCountry(t *testing.T) {
	repo := newMockUserRepo()
	id := uuid.New()
	user := &models.User{
		ID:           id,
		Phone:        "+7873754167",
		CountryCode:  "GB",
		FullName:     "Islam Driver",
		Role:         RoleCustomer,
		Status:       StatusActive,
		PasswordHash: "dummyhash",
	}
	repo.usersByID[id] = user
	repo.usersByPhone[user.Phone] = user

	svc := newTestAuthService(repo)
	ctx := context.Background()

	updated, err := svc.UpdateProfile(ctx, id, &UpdateProfileRequest{
		Phone:       "7873754167",
		CountryCode: "GB",
	})
	if err != nil {
		t.Fatalf("unexpected error updating phone: %v", err)
	}
	if updated.Phone != "+447873754167" || updated.CountryCode != "GB" {
		t.Fatalf("expected +447873754167 / GB, got %q / %q", updated.Phone, updated.CountryCode)
	}
}
