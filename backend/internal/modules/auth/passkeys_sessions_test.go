package auth

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/config"
	"github.com/kazi/delivery-platform/internal/middleware"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func TestNormalizeP256PublicKey(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("keygen: %v", err)
	}
	spki, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatalf("marshal spki: %v", err)
	}
	out1, err := normalizeP256PublicKey(spki)
	if err != nil || !bytes.Equal(out1, spki) {
		t.Fatalf("expected SPKI to pass through, got err=%v", err)
	}

	// Uncompressed SEC1 point 0x04 || X(32) || Y(32)
	sec1 := make([]byte, 65)
	sec1[0] = 0x04
	priv.PublicKey.X.FillBytes(sec1[1:33])
	priv.PublicKey.Y.FillBytes(sec1[33:65])
	out2, err := normalizeP256PublicKey(sec1)
	if err != nil || !bytes.Equal(out2, spki) {
		t.Fatalf("expected SEC1 point to normalize to SPKI, got err=%v", err)
	}

	if _, err := normalizeP256PublicKey([]byte{1, 2, 3}); err == nil {
		t.Fatal("expected invalid public key bytes to return an error")
	}
}

func TestValidateClientData(t *testing.T) {
	chal := "abc123_test_challenge"
	cd, _ := json.Marshal(map[string]string{
		"type":      "webauthn.get",
		"challenge": chal,
		"origin":    "http://localhost:3000",
	})
	raw, err := validateClientData(b64uEncode(cd), "webauthn.get", chal)
	if err != nil || len(raw) == 0 {
		t.Fatalf("expected valid clientDataJSON, got %v", err)
	}
	if _, err := validateClientData(b64uEncode(cd), "webauthn.create", chal); err == nil {
		t.Fatal("expected ceremony type mismatch error")
	}
	if _, err := validateClientData(b64uEncode(cd), "webauthn.get", "wrong_challenge"); err == nil {
		t.Fatal("expected challenge mismatch error")
	}
}

func TestSummarizeUserAgent(t *testing.T) {
	cases := map[string]string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/120.0.0.0": "Google Chrome on Windows",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) Safari/604.1":           "Safari on iOS",
		"Mozilla/5.0 (X11; Linux x86_64; rv:121.0) Firefox/121.0":                       "Firefox on Linux",
	}
	for ua, want := range cases {
		if got := summarizeUserAgent(ua); got != want {
			t.Errorf("summarizeUserAgent(%q) = %q, want %q", ua, got, want)
		}
	}
}

func TestIntegration_PasskeysAndSessions_Crypto(t *testing.T) {
	dsn := os.Getenv("KAZI_TEST_DB_DSN")
	if dsn == "" {
		t.Skip("KAZI_TEST_DB_DSN not set")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}

	uid := uuid.New()
	phone := fmt.Sprintf("+88016%08d", uid.ID()%100000000)
	email := fmt.Sprintf("pk_test_%s@kazi.local", uid.String()[:8])

	if err := db.Exec(`
		INSERT INTO users (id, phone, email, password_hash, full_name, role, status)
		VALUES (?, ?, ?, 'test_hash', 'Passkey E2E Tester', 'customer', 'active')`,
		uid, phone, email,
	).Error; err != nil {
		t.Fatalf("insert test user: %v", err)
	}

	t.Cleanup(func() {
		_ = db.Exec(`DELETE FROM user_passkeys WHERE user_id = ?`, uid)
		_ = db.Exec(`DELETE FROM user_sessions WHERE user_id = ?`, uid)
		_ = db.Exec(`DELETE FROM users WHERE id = ?`, uid)
	})

	cfg := &config.Config{
		JWTAccessSecret:  "kazi-test-access-secret-key",
		JWTRefreshSecret: "kazi-test-refresh-secret-key",
		JWTAccessExpiry:  "15m",
		JWTRefreshExpiry: "24h",
	}
	repo := NewUserRepository(db)
	svc := NewAuthService(repo, nil, cfg, nil)
	ctrl := NewAuthSecurityController(db, nil, svc)

	authMw := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), middleware.UserIDKey, uid)
			ctx = context.WithValue(ctx, middleware.UserRoleKey, "customer")
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}

	r := chi.NewRouter()
	r.Route("/auth", func(sub chi.Router) {
		ctrl.RegisterRoutes(sub, authMw)
	})

	call := func(method, target string, body interface{}, ua string) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		req := httptest.NewRequest(method, target, &buf)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "http://localhost:3000")
		req.RemoteAddr = "127.0.0.1:54321"
		if ua != "" {
			req.Header.Set("User-Agent", ua)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	// 1. Register Passkey using real ECDSA P-256 keypair
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("ecdsa keygen: %v", err)
	}
	spki, _ := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	credID := make([]byte, 32)
	_, _ = rand.Read(credID)
	credIDB64 := b64uEncode(credID)

	regOptRec := call(http.MethodPost, "/auth/passkeys/register/options", map[string]interface{}{}, "")
	if regOptRec.Code != http.StatusOK {
		t.Fatalf("register/options failed (%d): %s", regOptRec.Code, regOptRec.Body.String())
	}
	var regOptWrap struct {
		Data struct {
			ChallengeID string `json:"challenge_id"`
			Options     struct {
				Challenge string `json:"challenge"`
			} `json:"options"`
		} `json:"data"`
	}
	_ = json.Unmarshal(regOptRec.Body.Bytes(), &regOptWrap)

	regClientData, _ := json.Marshal(map[string]string{
		"type":      "webauthn.create",
		"challenge": regOptWrap.Data.Options.Challenge,
		"origin":    "http://localhost:3000",
	})
	regVerifyRec := call(http.MethodPost, "/auth/passkeys/register/verify", map[string]interface{}{
		"challenge_id":     regOptWrap.Data.ChallengeID,
		"credential_id":    credIDB64,
		"public_key":       b64uEncode(spki),
		"client_data_json": b64uEncode(regClientData),
		"device_name":      "CI Test Hardware Key",
		"transports":       []string{"internal"},
	}, "")
	if regVerifyRec.Code != http.StatusCreated {
		t.Fatalf("register/verify failed (%d): %s", regVerifyRec.Code, regVerifyRec.Body.String())
	}
	var regVerifyWrap struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(regVerifyRec.Body.Bytes(), &regVerifyWrap)
	pkID := regVerifyWrap.Data.ID
	if pkID == "" {
		t.Fatal("expected registered passkey id")
	}

	// 2. List Passkeys
	listRec := call(http.MethodGet, "/auth/passkeys", nil, "")
	if listRec.Code != http.StatusOK || !bytes.Contains(listRec.Body.Bytes(), []byte("CI Test Hardware Key")) {
		t.Fatalf("list passkeys failed (%d): %s", listRec.Code, listRec.Body.String())
	}

	// 3. Passwordless Login Challenge + Real ECDSA Signature Assertion
	loginOptRec := call(http.MethodPost, "/auth/passkeys/login/options", map[string]string{
		"identifier": phone,
	}, "")
	if loginOptRec.Code != http.StatusOK {
		t.Fatalf("login/options failed (%d): %s", loginOptRec.Code, loginOptRec.Body.String())
	}
	var loginOptWrap struct {
		Data struct {
			ChallengeID string `json:"challenge_id"`
			Options     struct {
				Challenge string `json:"challenge"`
				RpID      string `json:"rpId"`
			} `json:"options"`
		} `json:"data"`
	}
	_ = json.Unmarshal(loginOptRec.Body.Bytes(), &loginOptWrap)

	// authenticatorData = sha256(rpId) [32] || flags [1] (0x05 = UP|UV) || signCount [4] (=1)
	rpHash := sha256.Sum256([]byte(loginOptWrap.Data.Options.RpID))
	authData := make([]byte, 37)
	copy(authData[0:32], rpHash[:])
	authData[32] = 0x05
	binary.BigEndian.PutUint32(authData[33:37], 1)

	loginClientData, _ := json.Marshal(map[string]string{
		"type":      "webauthn.get",
		"challenge": loginOptWrap.Data.Options.Challenge,
		"origin":    "http://localhost:3000",
	})
	clientHash := sha256.Sum256(loginClientData)
	signedPayload := append(append([]byte{}, authData...), clientHash[:]...)
	digest := sha256.Sum256(signedPayload)
	sig, err := ecdsa.SignASN1(rand.Reader, priv, digest[:])
	if err != nil {
		t.Fatalf("sign assertion: %v", err)
	}

	loginVerifyRec := call(http.MethodPost, "/auth/passkeys/login/verify", map[string]interface{}{
		"challenge_id":       loginOptWrap.Data.ChallengeID,
		"credential_id":      credIDB64,
		"client_data_json":   b64uEncode(loginClientData),
		"authenticator_data": b64uEncode(authData),
		"signature":          b64uEncode(sig),
	}, "Mozilla/5.0 (Windows NT 10.0) Chrome/120.0.0.0")
	if loginVerifyRec.Code != http.StatusOK || !bytes.Contains(loginVerifyRec.Body.Bytes(), []byte("access_token")) {
		t.Fatalf("login/verify failed (%d): %s", loginVerifyRec.Code, loginVerifyRec.Body.String())
	}

	// 4. Reject tampered signature on fresh challenge
	badOptRec := call(http.MethodPost, "/auth/passkeys/login/options", map[string]string{}, "")
	var badOptWrap struct {
		Data struct {
			ChallengeID string `json:"challenge_id"`
			Options     struct {
				Challenge string `json:"challenge"`
			} `json:"options"`
		} `json:"data"`
	}
	_ = json.Unmarshal(badOptRec.Body.Bytes(), &badOptWrap)
	badClientData, _ := json.Marshal(map[string]string{
		"type":      "webauthn.get",
		"challenge": badOptWrap.Data.Options.Challenge,
		"origin":    "http://localhost:3000",
	})
	tampered := append([]byte{}, sig...)
	tampered[len(tampered)-1] ^= 0xff
	tamperedRec := call(http.MethodPost, "/auth/passkeys/login/verify", map[string]interface{}{
		"challenge_id":       badOptWrap.Data.ChallengeID,
		"credential_id":      credIDB64,
		"client_data_json":   b64uEncode(badClientData),
		"authenticator_data": b64uEncode(authData),
		"signature":          b64uEncode(tampered),
	}, "")
	if tamperedRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on tampered signature, got %d: %s", tamperedRec.Code, tamperedRec.Body.String())
	}

	// 5. Verify active session created by passkey login, then revoke & delete passkey
	sessRec := call(http.MethodGet, "/auth/sessions", nil, "")
	if sessRec.Code != http.StatusOK || !bytes.Contains(sessRec.Body.Bytes(), []byte("Google Chrome on Windows")) {
		t.Fatalf("expected active session in GET /auth/sessions, got (%d): %s", sessRec.Code, sessRec.Body.String())
	}

	revokeRec := call(http.MethodPost, "/auth/sessions/revoke-others", map[string]interface{}{}, "")
	if revokeRec.Code != http.StatusOK {
		t.Fatalf("revoke-others failed (%d): %s", revokeRec.Code, revokeRec.Body.String())
	}

	delRec := call(http.MethodDelete, "/auth/passkeys/"+pkID, nil, "")
	if delRec.Code != http.StatusOK {
		t.Fatalf("delete passkey failed (%d): %s", delRec.Code, delRec.Body.String())
	}
}
