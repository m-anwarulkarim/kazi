package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"testing"

	"github.com/kazi/delivery-platform/internal/config"
)

func TestLoginWithGoogleRejectsMissingTokenAndUnconfiguredClient(t *testing.T) {
	svc := &authService{cfg: &config.Config{GoogleClientID: "test-client-id.apps.googleusercontent.com"}}

	// Empty id_token must always fail closed even when email is provided.
	if _, err := svc.LoginWithGoogle(context.Background(), &GoogleLoginRequest{
		Email: "superadmin@example.com",
	}, "ua", "127.0.0.1"); err == nil {
		t.Fatal("expected LoginWithGoogle to reject empty id_token")
	}

	// Missing server GoogleClientID must fail closed.
	unconfigured := &authService{cfg: &config.Config{GoogleClientID: ""}}
	if _, err := unconfigured.LoginWithGoogle(context.Background(), &GoogleLoginRequest{
		IDToken: "fake-token",
		Email:   "user@example.com",
	}, "ua", "127.0.0.1"); err == nil {
		t.Fatal("expected LoginWithGoogle to reject when GoogleClientID is not configured")
	}
}

func TestWebAuthnValidateClientDataRejectsUntrustedOrigin(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("CLIENT_URL", "https://kazi.com.bd")

	payload, _ := json.Marshal(webAuthnClientData{
		Type:      "webauthn.get",
		Challenge: "chal-123",
		Origin:    "https://evil.example.com",
	})
	encoded := base64.RawURLEncoding.EncodeToString(payload)

	if _, err := validateClientData(encoded, "webauthn.get", "chal-123"); err == nil {
		t.Fatal("expected validateClientData to reject untrusted origin")
	}

	goodPayload, _ := json.Marshal(webAuthnClientData{
		Type:      "webauthn.get",
		Challenge: "chal-123",
		Origin:    "https://kazi.com.bd",
	})
	goodEncoded := base64.RawURLEncoding.EncodeToString(goodPayload)
	if _, err := validateClientData(goodEncoded, "webauthn.get", "chal-123"); err != nil {
		t.Fatalf("expected trusted origin to pass, got: %v", err)
	}
}
