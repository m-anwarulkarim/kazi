package auth

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// AuthSecurityController handles real WebAuthn P-256 Passkeys & Active Device Sessions.
type AuthSecurityController struct {
	db      *gorm.DB
	rdb     *redis.Client
	service AuthService
	memMu   sync.Mutex
	memChal map[string]passkeyChallengeRecord
}

type passkeyChallengeRecord struct {
	Challenge string
	UserID    string
	ExpiresAt time.Time
}

func NewAuthSecurityController(db *gorm.DB, rdb *redis.Client, svc AuthService) *AuthSecurityController {
	return &AuthSecurityController{
		db:      db,
		rdb:     rdb,
		service: svc,
		memChal: make(map[string]passkeyChallengeRecord),
	}
}

func (c *AuthSecurityController) RegisterRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	// Public Passkey login endpoints
	r.Post("/passkeys/login/options", c.GetLoginOptions)
	r.Post("/passkeys/login/verify", c.VerifyLogin)

	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Get("/passkeys", c.ListPasskeys)
		p.Post("/passkeys/register/options", c.GetRegisterOptions)
		p.Post("/passkeys/register/verify", c.VerifyRegister)
		p.Delete("/passkeys/{id}", c.DeletePasskey)

		p.Get("/sessions", c.ListSessions)
		p.Delete("/sessions/{id}", c.RevokeSessionByID)
		p.Post("/sessions/revoke-others", c.RevokeOtherSessions)
	})
}

func b64uDecode(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, errors.New("empty base64url string")
	}
	if b, err := base64.RawURLEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return base64.URLEncoding.DecodeString(s)
}

func b64uEncode(b []byte) string {
	return base64.RawURLEncoding.EncodeToString(b)
}

func allowedWebAuthnOrigins() []string {
	seen := map[string]bool{}
	var out []string
	add := func(raw string) {
		v := strings.TrimRight(strings.TrimSpace(raw), "/")
		if v == "" || seen[v] {
			return
		}
		if u, err := url.Parse(v); err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Host != "" {
			seen[v] = true
			out = append(out, v)
		}
	}
	for _, envKey := range []string{"CLIENT_URL", "FRONTEND_URL", "CORS_ALLOWED_ORIGINS"} {
		for _, part := range strings.Split(os.Getenv(envKey), ",") {
			add(part)
		}
	}
	if strings.ToLower(strings.TrimSpace(os.Getenv("APP_ENV"))) != "production" {
		add("http://localhost:5173")
		add("http://localhost:5174")
		add("http://localhost:3000")
		add("http://127.0.0.1:5173")
	}
	return out
}

func isAllowedWebAuthnOrigin(origin string) bool {
	norm := strings.TrimRight(strings.TrimSpace(origin), "/")
	if norm == "" {
		return false
	}
	allowed := allowedWebAuthnOrigins()
	for _, a := range allowed {
		if strings.EqualFold(norm, a) {
			return true
		}
	}
	return false
}

func resolveRPID(r *http.Request) string {
	// Prefer configured allowed origin host over untrusted request headers.
	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" && isAllowedWebAuthnOrigin(origin) {
		if u, err := url.Parse(origin); err == nil && u.Hostname() != "" {
			return u.Hostname()
		}
	}
	for _, a := range allowedWebAuthnOrigins() {
		if u, err := url.Parse(a); err == nil && u.Hostname() != "" {
			return u.Hostname()
		}
	}
	host := r.Host
	if idx := strings.IndexByte(host, ':'); idx > 0 {
		host = host[:idx]
	}
	if host == "" {
		return "localhost"
	}
	return host
}

func randomChallengeB64u() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return b64uEncode(buf), nil
}

func (c *AuthSecurityController) saveChallenge(ctx context.Context, kind, challenge, userID string) (string, error) {
	cid := uuid.New().String()
	rec := passkeyChallengeRecord{
		Challenge: challenge,
		UserID:    userID,
		ExpiresAt: time.Now().Add(5 * time.Minute),
	}
	if c.rdb != nil {
		b, _ := json.Marshal(rec)
		if err := c.rdb.Set(ctx, "webauthn:"+kind+":"+cid, b, 5*time.Minute).Err(); err == nil {
			return cid, nil
		}
	}
	c.memMu.Lock()
	defer c.memMu.Unlock()
	c.memChal[kind+":"+cid] = rec
	return cid, nil
}

func (c *AuthSecurityController) consumeChallenge(ctx context.Context, kind, cid string) (*passkeyChallengeRecord, error) {
	if strings.TrimSpace(cid) == "" {
		return nil, errors.New("challenge_id is required")
	}
	if c.rdb != nil {
		key := "webauthn:" + kind + ":" + cid
		raw, err := c.rdb.Get(ctx, key).Bytes()
		if err == nil && len(raw) > 0 {
			_ = c.rdb.Del(ctx, key)
			var rec passkeyChallengeRecord
			if json.Unmarshal(raw, &rec) == nil {
				return &rec, nil
			}
		}
	}
	c.memMu.Lock()
	defer c.memMu.Unlock()
	key := kind + ":" + cid
	rec, ok := c.memChal[key]
	if !ok {
		return nil, errors.New("passkey challenge expired or invalid")
	}
	delete(c.memChal, key)
	if time.Now().After(rec.ExpiresAt) {
		return nil, errors.New("passkey challenge expired")
	}
	return &rec, nil
}

// normalizeP256PublicKey accepts SPKI DER, uncompressed SEC1 (0x04||X||Y), or COSE EC2 P-256 bytes and normalizes to SPKI DER.
func normalizeP256PublicKey(raw []byte) ([]byte, error) {
	if len(raw) == 0 {
		return nil, errors.New("empty public key")
	}
	if pub, err := x509.ParsePKIXPublicKey(raw); err == nil {
		if ecdsaPub, ok := pub.(*ecdsa.PublicKey); ok && ecdsaPub.Curve == elliptic.P256() {
			return x509.MarshalPKIXPublicKey(ecdsaPub)
		}
	}
	if len(raw) == 65 && raw[0] == 0x04 {
		x := new(big.Int).SetBytes(raw[1:33])
		y := new(big.Int).SetBytes(raw[33:65])
		if elliptic.P256().IsOnCurve(x, y) {
			return x509.MarshalPKIXPublicKey(&ecdsa.PublicKey{Curve: elliptic.P256(), X: x, Y: y})
		}
	}
	return nil, errors.New("unsupported public key format (expected P-256 SPKI or uncompressed EC2 point)")
}

type webAuthnClientData struct {
	Type      string `json:"type"`
	Challenge string `json:"challenge"`
	Origin    string `json:"origin"`
}

func validateClientData(clientDataB64u, expectedType, expectedChallenge string) ([]byte, error) {
	raw, err := b64uDecode(clientDataB64u)
	if err != nil {
		return nil, fmt.Errorf("invalid clientDataJSON: %w", err)
	}
	var cd webAuthnClientData
	if err := json.Unmarshal(raw, &cd); err != nil {
		return nil, fmt.Errorf("malformed clientDataJSON: %w", err)
	}
	if cd.Type != expectedType {
		return nil, fmt.Errorf("unexpected WebAuthn ceremony type %q", cd.Type)
	}
	if cd.Challenge != expectedChallenge {
		return nil, errors.New("WebAuthn challenge mismatch")
	}
	if !isAllowedWebAuthnOrigin(cd.Origin) {
		return nil, fmt.Errorf("WebAuthn origin %q is not allowed", cd.Origin)
	}
	return raw, nil
}

func summarizeUserAgent(ua string) string {
	l := strings.ToLower(ua)
	if l == "" {
		return "Web Browser"
	}
	browser := "Browser"
	switch {
	case strings.Contains(l, "edg/"):
		browser = "Microsoft Edge"
	case strings.Contains(l, "chrome"):
		browser = "Google Chrome"
	case strings.Contains(l, "safari"):
		browser = "Safari"
	case strings.Contains(l, "firefox"):
		browser = "Firefox"
	}
	osName := "Device"
	switch {
	case strings.Contains(l, "android"):
		osName = "Android"
	case strings.Contains(l, "iphone") || strings.Contains(l, "ipad"):
		osName = "iOS"
	case strings.Contains(l, "windows"):
		osName = "Windows"
	case strings.Contains(l, "mac os"):
		osName = "macOS"
	case strings.Contains(l, "linux"):
		osName = "Linux"
	}
	return browser + " on " + osName
}

// ── Passkey Endpoints ────────────────────────────────────────────────

func (c *AuthSecurityController) ListPasskeys(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var rows []struct {
		ID         uuid.UUID  `json:"id"`
		DeviceName string     `json:"device_name"`
		SignCount  int        `json:"sign_count"`
		CreatedAt  time.Time  `json:"created_at"`
		LastUsedAt *time.Time `json:"last_used_at"`
	}
	_ = c.db.WithContext(r.Context()).Raw(`
		SELECT id, COALESCE(device_name, 'Passkey Device') AS device_name, sign_count, created_at, last_used_at
		FROM user_passkeys WHERE user_id = ? ORDER BY created_at DESC`, uid,
	).Scan(&rows)
	response.Success(w, http.StatusOK, "Registered passkeys", rows)
}

func (c *AuthSecurityController) GetRegisterOptions(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var user struct {
		FullName string
		Phone    string
		Email    *string
	}
	if err := c.db.WithContext(r.Context()).Raw(`SELECT full_name, phone, email FROM users WHERE id = ? LIMIT 1`, uid).Scan(&user).Error; err != nil {
		response.Error(w, http.StatusNotFound, "User not found")
		return
	}
	challenge, err := randomChallengeB64u()
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create challenge")
		return
	}
	cid, err := c.saveChallenge(r.Context(), "reg", challenge, uid.String())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	var existingCreds [][]byte
	_ = c.db.WithContext(r.Context()).Raw(`SELECT credential_id FROM user_passkeys WHERE user_id = ?`, uid).Scan(&existingCreds)
	exclude := make([]map[string]string, 0, len(existingCreds))
	for _, cred := range existingCreds {
		exclude = append(exclude, map[string]string{"type": "public-key", "id": b64uEncode(cred)})
	}
	userName := user.Phone
	if user.Email != nil && *user.Email != "" {
		userName = *user.Email
	}

	response.Success(w, http.StatusOK, "Passkey registration options", map[string]interface{}{
		"challenge_id": cid,
		"options": map[string]interface{}{
			"challenge": challenge,
			"rp": map[string]string{
				"name": "KAZI SuperApp",
				"id":   resolveRPID(r),
			},
			"user": map[string]string{
				"id":          b64uEncode([]byte(uid.String())),
				"name":        userName,
				"displayName": user.FullName,
			},
			"pubKeyCredParams": []map[string]interface{}{
				{"type": "public-key", "alg": -7}, // ES256 P-256
			},
			"excludeCredentials": exclude,
			"authenticatorSelection": map[string]string{
				"residentKey":      "preferred",
				"userVerification": "preferred",
			},
			"timeout": 60000,
		},
	})
}

func (c *AuthSecurityController) VerifyRegister(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		ChallengeID    string   `json:"challenge_id"`
		CredentialID   string   `json:"credential_id"`
		PublicKey      string   `json:"public_key"`
		ClientDataJSON string   `json:"client_data_json"`
		DeviceName     string   `json:"device_name"`
		Transports     []string `json:"transports"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	rec, err := c.consumeChallenge(r.Context(), "reg", req.ChallengeID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if rec.UserID != uid.String() {
		response.Error(w, http.StatusForbidden, "Challenge user mismatch")
		return
	}
	if _, err := validateClientData(req.ClientDataJSON, "webauthn.create", rec.Challenge); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	credBytes, err := b64uDecode(req.CredentialID)
	if err != nil || len(credBytes) == 0 {
		response.Error(w, http.StatusBadRequest, "Invalid credential_id")
		return
	}
	pkRaw, err := b64uDecode(req.PublicKey)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid public_key encoding")
		return
	}
	pkNorm, err := normalizeP256PublicKey(pkRaw)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	devName := strings.TrimSpace(req.DeviceName)
	if devName == "" {
		devName = summarizeUserAgent(r.UserAgent())
	}
	transJSON, _ := json.Marshal(req.Transports)
	if len(transJSON) == 0 || string(transJSON) == "null" {
		transJSON = []byte("[]")
	}

	pkID := uuid.New()
	if err := c.db.WithContext(r.Context()).Exec(`
		INSERT INTO user_passkeys (id, user_id, credential_id, public_key, sign_count, device_name, transports)
		VALUES (?, ?, ?, ?, 0, ?, ?::jsonb)`,
		pkID, uid, credBytes, pkNorm, devName, string(transJSON),
	).Error; err != nil {
		response.Error(w, http.StatusBadRequest, "This passkey is already registered or could not be saved")
		return
	}
	response.Success(w, http.StatusCreated, "Passkey registered", map[string]interface{}{
		"id":          pkID,
		"device_name": devName,
	})
}

func (c *AuthSecurityController) DeletePasskey(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid passkey ID")
		return
	}
	res := c.db.WithContext(r.Context()).Exec(`DELETE FROM user_passkeys WHERE id = ? AND user_id = ?`, id, uid)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Passkey not found")
		return
	}
	response.Success(w, http.StatusOK, "Passkey removed", nil)
}

func (c *AuthSecurityController) GetLoginOptions(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Identifier string `json:"identifier"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	challenge, err := randomChallengeB64u()
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to generate challenge")
		return
	}
	cid, err := c.saveChallenge(r.Context(), "login", challenge, "")
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	allow := make([]map[string]interface{}, 0)
	if ident := strings.TrimSpace(req.Identifier); ident != "" {
		var creds [][]byte
		_ = c.db.WithContext(r.Context()).Raw(`
			SELECT p.credential_id
			FROM user_passkeys p
			JOIN users u ON u.id = p.user_id
			WHERE u.phone = ? OR LOWER(u.email) = LOWER(?)`, ident, ident,
		).Scan(&creds)
		for _, cred := range creds {
			allow = append(allow, map[string]interface{}{"type": "public-key", "id": b64uEncode(cred)})
		}
	}

	response.Success(w, http.StatusOK, "Passkey login options", map[string]interface{}{
		"challenge_id": cid,
		"options": map[string]interface{}{
			"challenge":        challenge,
			"rpId":             resolveRPID(r),
			"timeout":          60000,
			"userVerification": "preferred",
			"allowCredentials": allow,
		},
	})
}

func (c *AuthSecurityController) VerifyLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ChallengeID       string `json:"challenge_id"`
		CredentialID      string `json:"credential_id"`
		ClientDataJSON    string `json:"client_data_json"`
		AuthenticatorData string `json:"authenticator_data"`
		Signature         string `json:"signature"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	rec, err := c.consumeChallenge(r.Context(), "login", req.ChallengeID)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, err.Error())
		return
	}
	clientRaw, err := validateClientData(req.ClientDataJSON, "webauthn.get", rec.Challenge)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, err.Error())
		return
	}
	credBytes, err := b64uDecode(req.CredentialID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid credential_id")
		return
	}
	authData, err := b64uDecode(req.AuthenticatorData)
	if err != nil || len(authData) < 37 {
		response.Error(w, http.StatusBadRequest, "Invalid authenticatorData")
		return
	}
	sigBytes, err := b64uDecode(req.Signature)
	if err != nil || len(sigBytes) == 0 {
		response.Error(w, http.StatusBadRequest, "Invalid signature")
		return
	}

	var pk struct {
		ID        uuid.UUID
		UserID    uuid.UUID
		PublicKey []byte
		SignCount uint32
	}
	if err := c.db.WithContext(r.Context()).Raw(`
		SELECT id, user_id, public_key, COALESCE(sign_count, 0) AS sign_count
		FROM user_passkeys WHERE credential_id = ? LIMIT 1`, credBytes,
	).Scan(&pk).Error; err != nil || pk.ID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Passkey not recognized")
		return
	}

	// Verify RP ID hash (first 32 bytes of authenticatorData must equal SHA-256(rpID)).
	expectedRPIDHash := sha256.Sum256([]byte(resolveRPID(r)))
	if !hmac.Equal(authData[:32], expectedRPIDHash[:]) {
		response.Error(w, http.StatusUnauthorized, "Passkey RP ID verification failed")
		return
	}

	// Verify User Present (UP) flag bit 0x01
	if (authData[32] & 0x01) == 0 {
		response.Error(w, http.StatusUnauthorized, "Passkey presence flag not set")
		return
	}
	pubAny, err := x509.ParsePKIXPublicKey(pk.PublicKey)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "Stored passkey invalid")
		return
	}
	ecdsaPub, ok := pubAny.(*ecdsa.PublicKey)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unsupported stored passkey algorithm")
		return
	}

	clientHash := sha256.Sum256(clientRaw)
	signedPayload := make([]byte, 0, len(authData)+len(clientHash))
	signedPayload = append(signedPayload, authData...)
	signedPayload = append(signedPayload, clientHash[:]...)
	digest := sha256.Sum256(signedPayload)

	if !ecdsa.VerifyASN1(ecdsaPub, digest[:], sigBytes) {
		response.Error(w, http.StatusUnauthorized, "Passkey cryptographic signature verification failed")
		return
	}

	newCount := binary.BigEndian.Uint32(authData[33:37])
	if pk.SignCount > 0 && newCount > 0 && newCount <= pk.SignCount {
		response.Error(w, http.StatusUnauthorized, "Passkey replay or cloned authenticator detected")
		return
	}
	_ = c.db.WithContext(r.Context()).Exec(`UPDATE user_passkeys SET sign_count = ?, last_used_at = now() WHERE id = ?`, newCount, pk.ID).Error

	authResp, err := c.service.IssueSessionForUser(r.Context(), pk.UserID, r.UserAgent(), r.RemoteAddr)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Passkey sign-in successful", authResp)
}

// ── Active Device Sessions ───────────────────────────────────────────

func (c *AuthSecurityController) ListSessions(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	curHash := ""
	if ah := r.Header.Get("Authorization"); strings.HasPrefix(ah, "Bearer ") {
		curHash = hashToken(strings.TrimPrefix(ah, "Bearer "))
	}
	var rows []struct {
		ID         uuid.UUID `json:"id"`
		TokenHash  string    `json:"-"`
		DeviceInfo []byte    `json:"-" gorm:"column:device_info"`
		IPAddress  *string   `json:"ip_address"`
		ExpiresAt  time.Time `json:"expires_at"`
		CreatedAt  time.Time `json:"created_at"`
	}
	_ = c.db.WithContext(r.Context()).Raw(`
		SELECT id, token_hash, COALESCE(device_info, '{}'::jsonb) AS device_info,
		       HOST(ip_address) AS ip_address, expires_at, created_at
		FROM user_sessions
		WHERE user_id = ? AND expires_at > now()
		ORDER BY created_at DESC LIMIT 25`, uid,
	).Scan(&rows)

	out := make([]map[string]interface{}, 0, len(rows))
	for _, s := range rows {
		var di map[string]string
		_ = json.Unmarshal(s.DeviceInfo, &di)
		ua := di["user_agent"]
		out = append(out, map[string]interface{}{
			"id":          s.ID,
			"device_name": summarizeUserAgent(ua),
			"user_agent":  ua,
			"ip_address":  s.IPAddress,
			"is_current":  curHash != "" && s.TokenHash == curHash,
			"expires_at":  s.ExpiresAt,
			"created_at":  s.CreatedAt,
		})
	}
	response.Success(w, http.StatusOK, "Active sessions", out)
}

func (c *AuthSecurityController) RevokeSessionByID(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid session ID")
		return
	}
	res := c.db.WithContext(r.Context()).Exec(`DELETE FROM user_sessions WHERE id = ? AND user_id = ?`, id, uid)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Session not found")
		return
	}
	response.Success(w, http.StatusOK, "Session revoked", nil)
}

func (c *AuthSecurityController) RevokeOtherSessions(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	curHash := ""
	if ah := r.Header.Get("Authorization"); strings.HasPrefix(ah, "Bearer ") {
		curHash = hashToken(strings.TrimPrefix(ah, "Bearer "))
	}
	if curHash != "" {
		_ = c.db.WithContext(r.Context()).Exec(`DELETE FROM user_sessions WHERE user_id = ? AND token_hash <> ?`, uid, curHash).Error
	} else {
		_ = c.db.WithContext(r.Context()).Exec(`DELETE FROM user_sessions WHERE user_id = ?`, uid).Error
		_ = middleware.RevokeUserTokensBefore(r.Context(), c.rdb, uid)
	}
	response.Success(w, http.StatusOK, "All other sessions revoked", nil)
}
