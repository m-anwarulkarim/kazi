package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"golang.org/x/crypto/bcrypt"
)

type apiError struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Error   struct {
		Code string `json:"code"`
	} `json:"error"`
}

func decodeAPIError(t *testing.T, rec *httptest.ResponseRecorder) apiError {
	t.Helper()
	var out apiError
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("response is not JSON: %v (%s)", err, rec.Body.String())
	}
	return out
}

func TestWriteAuthErrorGivesFriendlyMessages(t *testing.T) {
	cases := []struct {
		err    error
		status int
		code   string
	}{
		{ErrInvalidCredentials, http.StatusUnauthorized, "invalid_credentials"},
		{ErrAccountDisabled, http.StatusForbidden, "account_disabled"},
		{ErrIdentifierRequired, http.StatusBadRequest, "identifier_required"},
		{ErrOTPRateLimited, http.StatusTooManyRequests, "otp_rate_limited"},
		{ErrOTPExpired, http.StatusUnauthorized, "otp_expired"},
		{ErrOTPIncorrect, http.StatusUnauthorized, "otp_incorrect"},
		{fmt.Errorf("%w: boom", ErrOTPSendFailed), http.StatusBadGateway, "otp_send_failed"},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		writeAuthError(rec, "test", c.err)
		got := decodeAPIError(t, rec)
		if rec.Code != c.status || got.Error.Code != c.code {
			t.Errorf("%v: status %d code %q, want %d %q", c.err, rec.Code, got.Error.Code, c.status, c.code)
		}
		// English only since the English-default sweep; the apps translate on screen.
		if !strings.Contains(got.Message, " ") {
			t.Errorf("%s: message is not a sentence: %q", c.code, got.Message)
		}
		if strings.Contains(got.Message, c.code) {
			t.Errorf("%s: machine code leaked into the message: %q", c.code, got.Message)
		}
	}
}

func TestWriteAuthErrorNeverLeaksInternalText(t *testing.T) {
	rec := httptest.NewRecorder()
	writeAuthError(rec, "test", errors.New(`pq: relation "users" does not exist (SQLSTATE 42P01)`))
	got := decodeAPIError(t, rec)
	if rec.Code != http.StatusInternalServerError || got.Error.Code != "auth_unavailable" {
		t.Fatalf("unexpected response: %d %+v", rec.Code, got)
	}
	if strings.Contains(strings.ToLower(got.Message), "sqlstate") || strings.Contains(got.Message, "users") {
		t.Fatalf("internal error text leaked: %q", got.Message)
	}
}

func TestWriteSignInValidationIsOneClearInstruction(t *testing.T) {
	rec := httptest.NewRecorder()
	writeSignInValidation(rec)
	got := decodeAPIError(t, rec)
	if rec.Code != http.StatusBadRequest || got.Error.Code != "validation_error" || strings.Contains(got.Message, "field '") {
		t.Fatalf("unexpected response: %d %+v", rec.Code, got)
	}
}

// A disabled account must look exactly like a missing one until the correct password is given.
func TestLoginDisabledAccountOnlyRevealedWithCorrectPassword(t *testing.T) {
	repo := newMockUserRepo()
	hash, err := bcrypt.GenerateFromPassword([]byte("right-password-123"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	email := "disabled@example.test"
	user := &models.User{ID: uuid.New(), Email: &email, Phone: "+8801712345678", PasswordHash: string(hash), FullName: "Off", Role: "customer", Status: "suspended"}
	repo.usersByEmail[email] = user
	repo.usersByID[user.ID] = user

	svc := newTestAuthService(repo)
	ctx := context.Background()

	if _, err := svc.Login(ctx, &LoginRequest{Email: email, Password: "wrong-password"}, "ua", "127.0.0.1"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong password on a disabled account must look like invalid credentials, got %v", err)
	}
	if _, err := svc.Login(ctx, &LoginRequest{Email: email, Password: "right-password-123"}, "ua", "127.0.0.1"); !errors.Is(err, ErrAccountDisabled) {
		t.Fatalf("correct password on a disabled account must say disabled, got %v", err)
	}
	if _, err := svc.Login(ctx, &LoginRequest{Email: "nobody@example.test", Password: "x"}, "ua", "127.0.0.1"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("unknown account: %v", err)
	}
}
