package admin

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/logistics"
)

// ConsignmentListQuery filters the 3PL courier consignment hub table.
type ConsignmentListQuery struct {
	Status   string `json:"status"`
	Provider string `json:"provider"`
	Search   string `json:"search"`
	Page     int    `json:"page"`
	Limit    int    `json:"limit"`
}

// ConsignmentView enriches CourierConsignment with linked order & customer fields for the hub & chalan print.
type ConsignmentView struct {
	ID              uuid.UUID `json:"id"`
	OrderID         uuid.UUID `json:"order_id"`
	OrderNumber     string    `json:"order_number"`
	OrderStatus     string    `json:"order_status"`
	PaymentMethod   string    `json:"payment_method"`
	PaymentStatus   string    `json:"payment_status"`
	OrderTotal      float64   `json:"order_total"`
	CustomerName    string    `json:"customer_name"`
	CustomerPhone   string    `json:"customer_phone"`
	DeliveryAddress string    `json:"delivery_address"`
	DeliveryNotes   string    `json:"delivery_notes"`
	MerchantName    string    `json:"merchant_name"`
	CourierName     string    `json:"courier_name"`
	ConsignmentID   string    `json:"consignment_id"`
	TrackingCode    string    `json:"tracking_code"`
	CourierStatus   string    `json:"courier_status"`
	CODAmount       int64     `json:"cod_amount"`
	CourierCharge   int64     `json:"courier_charge"`
	Mode            string    `json:"mode"`
	RawResponse     string    `json:"raw_response"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// CourierProviderStatus reflects live vs sandbox readiness of each 3PL partner.
type CourierProviderStatus struct {
	Name       string `json:"name"`
	Label      string `json:"label"`
	Enabled    bool   `json:"enabled"`
	Configured bool   `json:"configured"`
	Mode       string `json:"mode"` // "live" | "sandbox" | "not_configured"
}

// CourierHubSummary provides consistent server-side metrics across Courier Hub and Overview Banner.
type CourierHubSummary struct {
	TotalCount         int64                   `json:"total_count"`
	PlacedCount        int64                   `json:"placed_count"`
	InTransitCount     int64                   `json:"in_transit_count"`
	DeliveredCount     int64                   `json:"delivered_count"`
	CancelledCount     int64                   `json:"cancelled_count"`
	DeliveredCODTaka   float64                 `json:"delivered_cod_taka"`
	PendingCODTaka     float64                 `json:"pending_cod_taka"`
	TotalChargesTaka   float64                 `json:"total_charges_taka"`
	NetSettlementTaka  float64                 `json:"net_settlement_taka"`
	LastSyncedAt       string                  `json:"last_synced_at"`
	Mode               string                  `json:"mode"`
	APIConnected       bool                    `json:"api_connected"`
	DhakaCharge        float64                 `json:"dhaka_charge"`
	OutsideDhakaCharge float64                 `json:"outside_dhaka_charge"`
	Providers          []CourierProviderStatus `json:"providers"`
}

// ConsignmentsResponse is the paginated response for GET /admin/courier/consignments.
type ConsignmentsResponse struct {
	Consignments []ConsignmentView `json:"consignments"`
	Total        int64             `json:"total"`
	Page         int               `json:"page"`
	Limit        int               `json:"limit"`
	TotalPages   int               `json:"total_pages"`
	Summary      CourierHubSummary `json:"summary"`
}

// UpdateConsignmentStatusRequest lets admins manually update or cancel a consignment.
type UpdateConsignmentStatusRequest struct {
	Status    string `json:"status" validate:"required"`
	Note      string `json:"note"`
	SyncOrder *bool  `json:"sync_order,omitempty"`
}

// CourierSyncRequest controls optional sandbox demo advancement during sync.
type CourierSyncRequest struct {
	SimulateAdvance bool `json:"simulate_advance"`
}

// CourierSyncResponse reports exact sync counts without silent mutation.
type CourierSyncResponse struct {
	UpdatedCount int    `json:"updated_count"`
	LiveChecked  int    `json:"live_checked"`
	SandboxCount int    `json:"sandbox_count"`
	Mode         string `json:"mode"`
	LastSyncedAt string `json:"last_synced_at"`
	Message      string `json:"message"`
}

// CourierTestResponse reports real non-mutating 3PL connection status.
type CourierTestResponse struct {
	Connected bool                    `json:"connected"`
	Mode      string                  `json:"mode"`
	Provider  string                  `json:"provider"`
	Message   string                  `json:"message"`
	Balance   *float64                `json:"balance,omitempty"`
	LatencyMs int64                   `json:"latency_ms"`
	Providers []CourierProviderStatus `json:"providers"`
}

// EligibleCourierOrder lists unbooked active orders for the Direct Book Courier Modal.
type EligibleCourierOrder struct {
	ID              uuid.UUID `json:"id"`
	OrderNumber     string    `json:"order_number"`
	Status          string    `json:"status"`
	CustomerName    string    `json:"customer_name"`
	CustomerPhone   string    `json:"customer_phone"`
	DeliveryAddress string    `json:"delivery_address"`
	MerchantName    string    `json:"merchant_name"`
	TotalAmount     float64   `json:"total_amount"`
	PaymentMethod   string    `json:"payment_method"`
	CreatedAt       time.Time `json:"created_at"`
}

// CourierWebhookPayload handles Steadfast, Pathao, and RedX status callbacks.
type CourierWebhookPayload struct {
	ConsignmentID  interface{} `json:"consignment_id"`
	TrackingCode   string      `json:"tracking_code"`
	Invoice        string      `json:"invoice"`
	Status         string      `json:"status"`
	DeliveryStatus string      `json:"delivery_status"`
	OrderStatus    string      `json:"order_status"`
	CODAmount      float64     `json:"cod_amount"`
	DeliveryCharge float64     `json:"delivery_charge"`
	Note           string      `json:"note"`
}

// isRealCredential returns false for empty or obvious placeholder/test credentials.
func isRealCredential(v string) bool {
	s := strings.ToLower(strings.TrimSpace(v))
	if s == "" || len(s) < 6 {
		return false
	}
	placeholders := []string{
		"test_key", "test_secret", "test", "demo", "placeholder",
		"your_api_key", "your_secret", "changeme", "example", "xxx", "dummy", "fake",
	}
	for _, p := range placeholders {
		if s == p || strings.HasPrefix(s, p+"_") || strings.Contains(s, "xxxx") {
			return false
		}
	}
	return true
}

func normalizeCourierProvider(p string) string {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "pathao", "pathao_courier":
		return "pathao"
	case "redx", "redx_logistics":
		return "redx"
	case "steadfast", "steadfast_3pl", "":
		return logistics.CourierSteadfast
	default:
		return logistics.CourierSteadfast
	}
}

func normalizeCourierStatus(s string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "placed", "pending", "in_review", "booked", "assigned":
		return "placed", nil
	case "in_transit", "picked_up", "pickup", "hold", "partial_delivered", "partial_delivered_approval_pending", "unknown_approval_pending", "on_the_way":
		return "in_transit", nil
	case "delivered", "delivered_approval_pending":
		return "delivered", nil
	case "cancelled", "canceled", "cancelled_approval_pending", "returned":
		return "cancelled", nil
	default:
		return "", fmt.Errorf("invalid courier status: %s", s)
	}
}

func detectConsignmentMode(raw string) string {
	if strings.Contains(strings.ToLower(raw), `"mode":"live"`) || strings.Contains(strings.ToLower(raw), `"mode": "live"`) {
		return "live"
	}
	return "sandbox"
}

func parseJSONStringSetting(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	var s string
	if err := json.Unmarshal([]byte(raw), &s); err == nil {
		return strings.TrimSpace(s)
	}
	return strings.Trim(raw, `"`)
}

func parseJSONBoolSetting(raw string) bool {
	raw = strings.ToLower(strings.TrimSpace(raw))
	return raw == "true" || raw == `"true"` || raw == "1"
}

func parseFloatSetting(raw string, fallback float64) float64 {
	s := parseJSONStringSetting(raw)
	if s == "" {
		return fallback
	}
	if v, err := strconv.ParseFloat(s, 64); err == nil && v >= 0 {
		return v
	}
	return fallback
}

func (s *adminService) getProviderStatuses(ctx context.Context) ([]CourierProviderStatus, string, bool, float64, float64) {
	sfKey, _ := s.repo.GetSetting(ctx, "courier:steadfast:api_key")
	sfSecret, _ := s.repo.GetSetting(ctx, "courier:steadfast:secret_key")

	sfLive := isRealCredential(sfKey) && isRealCredential(sfSecret)
	sfMode := "not_configured"
	if sfLive {
		sfMode = "live"
	} else if strings.TrimSpace(sfKey) != "" || strings.TrimSpace(sfSecret) != "" {
		sfMode = "sandbox"
	}

	pEnabledRaw, _ := s.repo.GetSetting(ctx, "courier-partners.pathao_enabled")
	pClientIDRaw, _ := s.repo.GetSetting(ctx, "courier-partners.pathao_client_id")
	pSecretRaw, _ := s.repo.GetSetting(ctx, "courier-partners.pathao_client_secret")
	pUserRaw, _ := s.repo.GetSetting(ctx, "courier-partners.pathao_username")
	pPassRaw, _ := s.repo.GetSetting(ctx, "courier-partners.pathao_password")
	pStoreRaw, _ := s.repo.GetSetting(ctx, "courier-partners.pathao_store_id")
	pEnabled := parseJSONBoolSetting(pEnabledRaw)
	// Pathao issues tokens via OAuth2 password grant, so all four credentials plus a store id are required for live booking.
	pLive := pEnabled &&
		isRealCredential(parseJSONStringSetting(pClientIDRaw)) &&
		isRealCredential(parseJSONStringSetting(pSecretRaw)) &&
		isRealCredential(parseJSONStringSetting(pUserRaw)) &&
		isRealCredential(parseJSONStringSetting(pPassRaw)) &&
		strings.TrimSpace(parseJSONStringSetting(pStoreRaw)) != ""
	pMode := "not_configured"
	if pLive {
		pMode = "live"
	} else if pEnabled {
		pMode = "sandbox"
	}

	rEnabledRaw, _ := s.repo.GetSetting(ctx, "courier-partners.redx_enabled")
	rEnabled := parseJSONBoolSetting(rEnabledRaw)
	// RedX booking is not implemented (no verified public API client), so it must never be reported as live.
	rLive := false
	rMode := "not_configured"
	if rLive {
		rMode = "live"
	} else if rEnabled {
		rMode = "sandbox"
	}

	providers := []CourierProviderStatus{
		{Name: "steadfast", Label: "Steadfast 3PL", Enabled: true, Configured: sfLive, Mode: sfMode},
		{Name: "pathao", Label: "Pathao Courier", Enabled: pEnabled, Configured: pLive, Mode: pMode},
		{Name: "redx", Label: "RedX Logistics", Enabled: rEnabled, Configured: rLive, Mode: rMode},
	}

	overallLive := sfLive || pLive || rLive
	overallMode := "sandbox"
	if overallLive {
		overallMode = "live"
	} else if sfMode == "not_configured" && !pEnabled && !rEnabled {
		overallMode = "not_configured"
	}

	dhakaRaw, _ := s.repo.GetSetting(ctx, "courier:dhaka_charge")
	outsideRaw, _ := s.repo.GetSetting(ctx, "courier:outside_dhaka_charge")
	dhakaCharge := parseFloatSetting(dhakaRaw, 60)
	outsideCharge := parseFloatSetting(outsideRaw, 120)

	return providers, overallMode, overallLive, dhakaCharge, outsideCharge
}

// callSteadfastCreateOrder posts a real order to Steadfast Packzy API v1.
func callSteadfastCreateOrder(ctx context.Context, baseURL, apiKey, secretKey string, payload map[string]interface{}) (consignmentID string, trackingCode string, rawResp string, err error) {
	url := strings.TrimRight(baseURL, "/") + "/create_order"
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", "", "", err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", "", "", err
	}
	httpReq.Header.Set("Api-Key", apiKey)
	httpReq.Header.Set("Secret-Key", secretKey)
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return "", "", "", fmt.Errorf("steadfast API unreachable: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", string(respBody), fmt.Errorf("steadfast API error (HTTP %d): %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	var parsed struct {
		Status      int    `json:"status"`
		Message     string `json:"message"`
		Consignment struct {
			ConsignmentID interface{} `json:"consignment_id"`
			TrackingCode  string      `json:"tracking_code"`
		} `json:"consignment"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", "", string(respBody), fmt.Errorf("invalid steadfast response JSON: %w", err)
	}
	if parsed.Status != 200 && parsed.Consignment.TrackingCode == "" {
		return "", "", string(respBody), fmt.Errorf("steadfast rejected booking: %s", parsed.Message)
	}

	cid := strings.TrimSpace(fmt.Sprintf("%v", parsed.Consignment.ConsignmentID))
	if cid == "" || cid == "<nil>" {
		cid = fmt.Sprintf("SF-%d", time.Now().Unix())
	}
	tc := strings.TrimSpace(parsed.Consignment.TrackingCode)
	if tc == "" {
		tc = cid
	}

	wrapped, _ := json.Marshal(map[string]interface{}{
		"mode":     "live",
		"provider": "steadfast",
		"response": json.RawMessage(respBody),
	})
	return cid, tc, string(wrapped), nil
}

// callSteadfastGetBalance pings GET /get_balance without mutating anything.
func callSteadfastGetBalance(ctx context.Context, baseURL, apiKey, secretKey string) (float64, error) {
	url := strings.TrimRight(baseURL, "/") + "/get_balance"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	httpReq.Header.Set("Api-Key", apiKey)
	httpReq.Header.Set("Secret-Key", secretKey)
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return 0, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	var parsed struct {
		Status         int     `json:"status"`
		CurrentBalance float64 `json:"current_balance"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return 0, err
	}
	return parsed.CurrentBalance, nil
}

// callSteadfastStatus checks live delivery_status by consignment ID or tracking code.
func callSteadfastStatus(ctx context.Context, baseURL, apiKey, secretKey, consignmentID, trackingCode string) (string, error) {
	endpoint := strings.TrimRight(baseURL, "/") + "/status_by_cid/" + consignmentID
	if strings.TrimSpace(consignmentID) == "" {
		endpoint = strings.TrimRight(baseURL, "/") + "/status_by_trackingcode/" + trackingCode
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}
	httpReq.Header.Set("Api-Key", apiKey)
	httpReq.Header.Set("Secret-Key", secretKey)
	httpReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	var parsed struct {
		Status         int    `json:"status"`
		DeliveryStatus string `json:"delivery_status"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", err
	}
	if strings.TrimSpace(parsed.DeliveryStatus) == "" {
		return "", fmt.Errorf("empty delivery_status")
	}
	return normalizeCourierStatus(parsed.DeliveryStatus)
}

const pathaoDefaultBaseURL = "https://courier-api-hermes.pathao.com/aladdin/api/v1"

// pathaoCreds holds the Pathao merchant API credentials saved under the "courier-partners" settings group.
type pathaoCreds struct {
	enabled      bool
	baseURL      string
	clientID     string
	clientSecret string
	username     string
	password     string
	storeID      string
}

// live reports whether every credential Pathao's OAuth2 password grant needs is a real (non-placeholder) value.
func (c pathaoCreds) live() bool {
	return c.enabled &&
		isRealCredential(c.clientID) && isRealCredential(c.clientSecret) &&
		isRealCredential(c.username) && isRealCredential(c.password) &&
		c.storeID != ""
}

func (s *adminService) loadPathaoCreds(ctx context.Context) pathaoCreds {
	get := func(k string) string {
		raw, _ := s.repo.GetSetting(ctx, "courier-partners."+k)
		return parseJSONStringSetting(raw)
	}
	enabledRaw, _ := s.repo.GetSetting(ctx, "courier-partners.pathao_enabled")
	base := get("pathao_base_url")
	if base == "" {
		base = pathaoDefaultBaseURL
	}
	return pathaoCreds{
		enabled:      parseJSONBoolSetting(enabledRaw),
		baseURL:      strings.TrimRight(base, "/"),
		clientID:     get("pathao_client_id"),
		clientSecret: get("pathao_client_secret"),
		username:     get("pathao_username"),
		password:     get("pathao_password"),
		storeID:      get("pathao_store_id"),
	}
}

// pathaoRequest performs one JSON request against the Pathao merchant API and returns the raw body.
func pathaoRequest(ctx context.Context, method, endpoint, token string, payload interface{}) ([]byte, error) {
	var body io.Reader
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}
		body = bytes.NewReader(b)
	}
	httpReq, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")
	if token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+token)
	}

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("pathao API unreachable: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return respBody, fmt.Errorf("pathao API error (HTTP %d): %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	return respBody, nil
}

// getPathaoAccessToken exchanges merchant credentials for a bearer token (OAuth2 password grant, POST /issue-token).
func getPathaoAccessToken(ctx context.Context, c pathaoCreds) (string, error) {
	respBody, err := pathaoRequest(ctx, http.MethodPost, c.baseURL+"/issue-token", "", map[string]string{
		"client_id":     c.clientID,
		"client_secret": c.clientSecret,
		"username":      c.username,
		"password":      c.password,
		"grant_type":    "password",
	})
	if err != nil {
		return "", err
	}
	var parsed struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", fmt.Errorf("invalid pathao token response JSON: %w", err)
	}
	if strings.TrimSpace(parsed.AccessToken) == "" {
		return "", fmt.Errorf("pathao returned no access_token")
	}
	return parsed.AccessToken, nil
}

// pathaoResolveCityZone maps a free-form delivery address to Pathao's numeric city/zone ids via
// GET /city-list and GET /cities/{id}/zone-list. Matching is a best-effort substring match against the address;
// zoneMatched=false means the first zone of the city was used because no zone name appeared in the address.
func pathaoResolveCityZone(ctx context.Context, c pathaoCreds, token, address string) (cityID, zoneID int, zoneMatched bool, err error) {
	addr := strings.ToLower(address)

	cityBody, err := pathaoRequest(ctx, http.MethodGet, c.baseURL+"/city-list", token, nil)
	if err != nil {
		return 0, 0, false, fmt.Errorf("pathao city lookup failed: %w", err)
	}
	var cities struct {
		Data struct {
			Data []struct {
				CityID   int    `json:"city_id"`
				CityName string `json:"city_name"`
			} `json:"data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(cityBody, &cities); err != nil || len(cities.Data.Data) == 0 {
		return 0, 0, false, fmt.Errorf("pathao city list empty or invalid")
	}
	for _, ct := range cities.Data.Data {
		name := strings.ToLower(strings.TrimSpace(ct.CityName))
		if name != "" && strings.Contains(addr, name) {
			cityID = ct.CityID
			break
		}
	}
	if cityID == 0 {
		// KAZI operates Dhaka-first; default to Dhaka when the address names no other Pathao city.
		for _, ct := range cities.Data.Data {
			if strings.EqualFold(strings.TrimSpace(ct.CityName), "dhaka") {
				cityID = ct.CityID
				break
			}
		}
	}
	if cityID == 0 {
		return 0, 0, false, fmt.Errorf("could not determine pathao city for address")
	}

	zoneBody, err := pathaoRequest(ctx, http.MethodGet, fmt.Sprintf("%s/cities/%d/zone-list", c.baseURL, cityID), token, nil)
	if err != nil {
		return 0, 0, false, fmt.Errorf("pathao zone lookup failed: %w", err)
	}
	var zones struct {
		Data struct {
			Data []struct {
				ZoneID   int    `json:"zone_id"`
				ZoneName string `json:"zone_name"`
			} `json:"data"`
		} `json:"data"`
	}
	if err := json.Unmarshal(zoneBody, &zones); err != nil || len(zones.Data.Data) == 0 {
		return 0, 0, false, fmt.Errorf("pathao zone list empty or invalid")
	}
	for _, z := range zones.Data.Data {
		name := strings.ToLower(strings.TrimSpace(z.ZoneName))
		if name != "" && strings.Contains(addr, name) {
			return cityID, z.ZoneID, true, nil
		}
	}
	return cityID, zones.Data.Data[0].ZoneID, false, nil
}

// normalizeBDPhone converts +8801XXXXXXXXX / 8801XXXXXXXXX / spaced forms into Pathao's 11-digit 01XXXXXXXXX format.
func normalizeBDPhone(p string) string {
	var digits strings.Builder
	for _, r := range p {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}
	d := digits.String()
	if strings.HasPrefix(d, "880") && len(d) == 13 {
		d = d[2:]
	}
	return d
}

// callPathaoCreateOrder books a real parcel via POST /orders (token from getPathaoAccessToken).
func callPathaoCreateOrder(ctx context.Context, c pathaoCreds, token string, payload map[string]interface{}) (consignmentID string, trackingCode string, rawResp string, err error) {
	respBody, err := pathaoRequest(ctx, http.MethodPost, c.baseURL+"/orders", token, payload)
	if err != nil {
		return "", "", string(respBody), err
	}
	var parsed struct {
		Message string `json:"message"`
		Code    int    `json:"code"`
		Data    struct {
			ConsignmentID interface{} `json:"consignment_id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return "", "", string(respBody), fmt.Errorf("invalid pathao response JSON: %w", err)
	}
	cid := strings.TrimSpace(fmt.Sprintf("%v", parsed.Data.ConsignmentID))
	if cid == "" || cid == "<nil>" {
		return "", "", string(respBody), fmt.Errorf("pathao rejected booking: %s", parsed.Message)
	}

	wrapped, _ := json.Marshal(map[string]interface{}{
		"mode":     "live",
		"provider": "pathao",
		"response": json.RawMessage(respBody),
	})
	// Pathao's consignment_id doubles as the public tracking code.
	return cid, cid, string(wrapped), nil
}

func (s *adminService) BookSteadfastCourier(ctx context.Context, orderID uuid.UUID, req *BookCourierRequest) (*CourierConsignment, error) {
	ordDetail, err := s.repo.GetOrderDetail(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("order not found: %w", err)
	}

	if ordDetail.Consignment != nil {
		return ordDetail.Consignment, nil
	}
	if ordDetail.Status == "cancelled" || ordDetail.Status == "refunded" {
		return nil, fmt.Errorf("cannot book courier for a %s order", ordDetail.Status)
	}

	provider := normalizeCourierProvider(req.CourierProvider)
	_, _, _, dhakaCharge, outsideCharge := s.getProviderStatuses(ctx)

	chargeTaka := dhakaCharge
	if strings.EqualFold(strings.TrimSpace(req.DeliveryZone), "outside_dhaka") {
		chargeTaka = outsideCharge
	}
	if req.CourierCharge > 0 {
		chargeTaka = req.CourierCharge
	}

	codAmountPaisa := ToPaisa(ordDetail.TotalAmount)
	if req.CODAmount >= 0 && req.CODAmount > 0 {
		codAmountPaisa = ToPaisa(req.CODAmount)
	}

	defaultNote, _ := s.repo.GetSetting(ctx, "courier:default_note")
	note := strings.TrimSpace(req.DeliveryNotes)
	if note == "" {
		note = strings.TrimSpace(ordDetail.DeliveryNotes)
	}
	if note == "" {
		note = defaultNote
	}

	var consignmentID, trackingCode, rawResp, mode string

	if provider == logistics.CourierSteadfast {
		apiKey, _ := s.repo.GetSetting(ctx, "courier:steadfast:api_key")
		secretKey, _ := s.repo.GetSetting(ctx, "courier:steadfast:secret_key")
		baseURL, _ := s.repo.GetSetting(ctx, "courier:steadfast:base_url")
		if strings.TrimSpace(baseURL) == "" {
			baseURL = "https://portal.packzy.com/api/v1"
		}

		if isRealCredential(apiKey) && isRealCredential(secretKey) {
			invoice := ordDetail.OrderNumber
			if invoice == "" {
				invoice = orderID.String()[:12]
			}
			recipientName := ordDetail.CustomerName
			if recipientName == "" {
				recipientName = "KAZI Customer"
			}
			recipientPhone := ordDetail.CustomerPhone
			if recipientPhone == "" {
				recipientPhone = "01700000000"
			}
			recipientAddr := ordDetail.DeliveryAddress
			if recipientAddr == "" {
				recipientAddr = "Dhaka, Bangladesh"
			}

			cid, tc, raw, apiErr := callSteadfastCreateOrder(ctx, baseURL, apiKey, secretKey, map[string]interface{}{
				"invoice":           invoice,
				"recipient_name":    recipientName,
				"recipient_phone":   recipientPhone,
				"recipient_address": recipientAddr,
				"cod_amount":        FromPaisa(codAmountPaisa),
				"note":              note,
			})
			if apiErr != nil {
				return nil, fmt.Errorf("Steadfast Live API failed: %w", apiErr)
			}
			consignmentID = cid
			trackingCode = tc
			rawResp = raw
			mode = "live"
		}
	}

	if provider == "pathao" {
		pc := s.loadPathaoCreds(ctx)
		if pc.live() {
			recipientName := ordDetail.CustomerName
			if recipientName == "" {
				recipientName = "KAZI Customer"
			}
			recipientAddr := ordDetail.DeliveryAddress
			if recipientAddr == "" {
				recipientAddr = "Dhaka, Bangladesh"
			}
			invoice := ordDetail.OrderNumber
			if invoice == "" {
				invoice = orderID.String()[:12]
			}

			token, tokErr := getPathaoAccessToken(ctx, pc)
			if tokErr != nil {
				return nil, fmt.Errorf("Pathao Live API failed: %w", tokErr)
			}
			cityID, zoneID, zoneMatched, zErr := pathaoResolveCityZone(ctx, pc, token, recipientAddr)
			if zErr != nil {
				return nil, fmt.Errorf("Pathao Live API failed: %w", zErr)
			}
			storeID, _ := strconv.Atoi(pc.storeID)

			cid, tc, raw, apiErr := callPathaoCreateOrder(ctx, pc, token, map[string]interface{}{
				"store_id":            storeID,
				"merchant_order_id":   invoice,
				"recipient_name":      recipientName,
				"recipient_phone":     normalizeBDPhone(ordDetail.CustomerPhone),
				"recipient_address":   recipientAddr,
				"recipient_city":      cityID,
				"recipient_zone":      zoneID,
				"delivery_type":       48,
				"item_type":           2,
				"special_instruction": note,
				"item_quantity":       1,
				"item_weight":         0.5,
				"amount_to_collect":   int(FromPaisa(codAmountPaisa) + 0.5),
			})
			if apiErr != nil {
				return nil, fmt.Errorf("Pathao Live API failed: %w", apiErr)
			}
			consignmentID = cid
			trackingCode = tc
			mode = "live"
			// Record whether the zone came from a real address match or the city's first-zone fallback.
			var wrapped map[string]interface{}
			if json.Unmarshal([]byte(raw), &wrapped) == nil {
				wrapped["zone_matched"] = zoneMatched
				wrapped["city_id"] = cityID
				wrapped["zone_id"] = zoneID
				if b, mErr := json.Marshal(wrapped); mErr == nil {
					raw = string(b)
				}
			}
			rawResp = raw
		}
	}

	// Sandbox / fallback for test credentials or non-live partner providers
	if consignmentID == "" {
		mode = "sandbox"
		tokenBytes := make([]byte, 4)
		_, _ = rand.Read(tokenBytes)
		prefix := "SF"
		switch provider {
		case "pathao":
			prefix = "PT"
		case "redx":
			prefix = "RX"
		}
		trackingCode = fmt.Sprintf("%s-%s-%s", prefix, orderID.String()[:8], strings.ToUpper(hex.EncodeToString(tokenBytes)))
		consignmentID = fmt.Sprintf("CSG-%s-%s-%d", prefix, orderID.String()[:6], time.Now().Unix()%100000)

		rawBytes, _ := json.Marshal(map[string]interface{}{
			"status":   200,
			"mode":     "sandbox",
			"provider": provider,
			"zone":     req.DeliveryZone,
			"note":     note,
			"message":  fmt.Sprintf("Consignment booked via %s (Sandbox Mode — configure live API keys in /admin/settings/courier for production dispatch)", strings.ToUpper(provider)),
		})
		rawResp = string(rawBytes)
	}

	consignment := &CourierConsignment{
		OrderID:       orderID,
		CourierName:   provider,
		ConsignmentID: consignmentID,
		TrackingCode:  trackingCode,
		CourierStatus: "placed",
		CODAmount:     codAmountPaisa,
		CourierCharge: ToPaisa(chargeTaka),
		RawResponse:   rawResp,
	}

	if err := s.repo.CreateConsignment(ctx, consignment); err != nil {
		return nil, err
	}

	// Update parent order to valid status 'on_the_way' (previously tried invalid 'assigned' which violated orders_status_check!)
	var changedBy *uuid.UUID
	if uid, ok := ctx.Value(middleware.UserIDKey).(uuid.UUID); ok && uid != uuid.Nil {
		changedBy = &uid
	}
	if ordDetail.Status != "delivered" && ordDetail.Status != "on_the_way" {
		statusNote := fmt.Sprintf("Booked with %s 3PL (%s) — Tracking: %s", strings.ToUpper(provider), strings.ToUpper(mode), trackingCode)
		if s.orderSvc != nil {
			if err := s.orderSvc.AdminUpdateStatus(ctx, orderID, "on_the_way", changedBy, statusNote, true); err != nil {
				log.Printf("[courier_3pl] failed to update order %s to on_the_way: %v", orderID, err)
			}
		} else {
			if _, err := s.repo.UpdateOrderStatus(ctx, orderID, "on_the_way", "", statusNote, changedBy, "admin"); err != nil {
				log.Printf("[courier_3pl] fallback failed to update order %s to on_the_way: %v", orderID, err)
			}
		}
	}

	currCode := middleware.GetCurrencyCodeFromContext(ctx)
	s.logAdminAction(
		ctx,
		fmt.Sprintf("%s 3PL Booked (%s)", strings.ToUpper(provider), strings.ToUpper(mode)),
		fmt.Sprintf("Booked %s consignment for %s (Tracking: %s, COD: %s %.0f, Charge: %s %.0f)", strings.ToUpper(provider), ordDetail.OrderNumber, trackingCode, currCode, FromPaisa(codAmountPaisa), currCode, chargeTaka),
		"COURIER",
		orderID.String(),
		strings.ToUpper(provider),
		"bg-purple-50 text-purple-700 border-purple-200",
	)

	return consignment, nil
}

func (s *adminService) GetConsignmentsEnriched(ctx context.Context, q ConsignmentListQuery) (*ConsignmentsResponse, error) {
	if q.Limit <= 0 || q.Limit > 100 {
		q.Limit = 20
	}
	if q.Page <= 0 {
		q.Page = 1
	}

	list, total, summary, err := s.repo.GetConsignmentsEnriched(ctx, q)
	if err != nil {
		return nil, err
	}

	providers, mode, apiConnected, dhakaCharge, outsideCharge := s.getProviderStatuses(ctx)
	summary.Providers = providers
	summary.Mode = mode
	summary.APIConnected = apiConnected
	summary.DhakaCharge = dhakaCharge
	summary.OutsideDhakaCharge = outsideCharge

	totalPages := int((total + int64(q.Limit) - 1) / int64(q.Limit))
	if totalPages == 0 {
		totalPages = 1
	}

	return &ConsignmentsResponse{
		Consignments: list,
		Total:        total,
		Page:         q.Page,
		Limit:        q.Limit,
		TotalPages:   totalPages,
		Summary:      summary,
	}, nil
}

func (s *adminService) TestCourierConnection(ctx context.Context) (*CourierTestResponse, error) {
	start := time.Now()
	providers, overallMode, _, _, _ := s.getProviderStatuses(ctx)

	apiKey, _ := s.repo.GetSetting(ctx, "courier:steadfast:api_key")
	secretKey, _ := s.repo.GetSetting(ctx, "courier:steadfast:secret_key")
	baseURL, _ := s.repo.GetSetting(ctx, "courier:steadfast:base_url")
	if strings.TrimSpace(baseURL) == "" {
		baseURL = "https://portal.packzy.com/api/v1"
	}

	if isRealCredential(apiKey) && isRealCredential(secretKey) {
		bal, err := callSteadfastGetBalance(ctx, baseURL, apiKey, secretKey)
		latency := time.Since(start).Milliseconds()
		if err != nil {
			return &CourierTestResponse{
				Connected: false,
				Mode:      "live",
				Provider:  "steadfast",
				Message:   fmt.Sprintf("Steadfast Live API connection failed: %v", err),
				LatencyMs: latency,
				Providers: providers,
			}, nil
		}
		currCode := middleware.GetCurrencyCodeFromContext(ctx)
		return &CourierTestResponse{
			Connected: true,
			Mode:      "live",
			Provider:  "steadfast",
			Message:   fmt.Sprintf("Steadfast Live API connected! Current balance: %s %.2f", currCode, bal),
			Balance:   &bal,
			LatencyMs: latency,
			Providers: providers,
		}, nil
	}

	if pc := s.loadPathaoCreds(ctx); pc.live() {
		_, tokErr := getPathaoAccessToken(ctx, pc)
		latency := time.Since(start).Milliseconds()
		if tokErr != nil {
			return &CourierTestResponse{
				Connected: false,
				Mode:      "live",
				Provider:  "pathao",
				Message:   fmt.Sprintf("Pathao Live API connection failed: %v", tokErr),
				LatencyMs: latency,
				Providers: providers,
			}, nil
		}
		return &CourierTestResponse{
			Connected: true,
			Mode:      "live",
			Provider:  "pathao",
			Message:   "Pathao Live API connected! OAuth token issued successfully.",
			LatencyMs: latency,
			Providers: providers,
		}, nil
	}

	latency := time.Since(start).Milliseconds()
	msg := "Currently running in Sandbox Mode (using test keys). Save live API Key and Secret Key for live Steadfast parcel bookings. No consignments were modified during this test."
	if overallMode == "not_configured" {
		msg = "No 3PL courier API key configured. Please enter Steadfast, Pathao, or RedX credentials below."
	}
	return &CourierTestResponse{
		Connected: false,
		Mode:      overallMode,
		Provider:  "steadfast",
		Message:   msg,
		LatencyMs: latency,
		Providers: providers,
	}, nil
}

func (s *adminService) SyncConsignmentsDetailed(ctx context.Context, simulateAdvance bool) (*CourierSyncResponse, error) {
	list, _, err := s.repo.GetConsignments(ctx, 200, 0)
	if err != nil {
		return nil, err
	}

	apiKey, _ := s.repo.GetSetting(ctx, "courier:steadfast:api_key")
	secretKey, _ := s.repo.GetSetting(ctx, "courier:steadfast:secret_key")
	baseURL, _ := s.repo.GetSetting(ctx, "courier:steadfast:base_url")
	if strings.TrimSpace(baseURL) == "" {
		baseURL = "https://portal.packzy.com/api/v1"
	}
	sfLive := isRealCredential(apiKey) && isRealCredential(secretKey)

	now := time.Now()
	updatedCount := 0
	liveChecked := 0
	sandboxCount := 0

	var changedBy *uuid.UUID
	if uid, ok := ctx.Value(middleware.UserIDKey).(uuid.UUID); ok && uid != uuid.Nil {
		changedBy = &uid
	}

	for _, c := range list {
		if c.CourierStatus == "delivered" || c.CourierStatus == "cancelled" {
			continue
		}

		cMode := detectConsignmentMode(c.RawResponse)
		if sfLive && c.CourierName == logistics.CourierSteadfast && cMode == "live" {
			liveChecked++
			newStatus, apiErr := callSteadfastStatus(ctx, baseURL, apiKey, secretKey, c.ConsignmentID, c.TrackingCode)
			if apiErr == nil && newStatus != "" && newStatus != c.CourierStatus {
				c.CourierStatus = newStatus
				c.UpdatedAt = now
				if err := s.repo.CreateConsignment(ctx, &c); err == nil {
					updatedCount++
					if newStatus == "delivered" {
						deliveredNote := "Synced as delivered from Steadfast 3PL"
						if s.orderSvc != nil {
							if err := s.orderSvc.AdminUpdateStatus(ctx, c.OrderID, "delivered", changedBy, deliveredNote, true); err != nil {
								log.Printf("[courier_3pl] failed to mark order %s delivered from Steadfast sync: %v", c.OrderID, err)
							}
						} else {
							if _, err := s.repo.UpdateOrderStatus(ctx, c.OrderID, "delivered", "", deliveredNote, changedBy, "system"); err != nil {
								log.Printf("[courier_3pl] fallback failed to mark order %s delivered: %v", c.OrderID, err)
							}
						}
					}
				}
			}
			continue
		}

		if cMode == "live" {
			// Live consignments from partners without a status-poll client (e.g. Pathao) are updated by webhook only; never simulate them.
			continue
		}

		sandboxCount++
		if simulateAdvance {
			nextStatus := ""
			if c.CourierStatus == "placed" {
				nextStatus = "in_transit"
			} else if c.CourierStatus == "in_transit" {
				nextStatus = "delivered"
			}
			if nextStatus != "" {
				c.CourierStatus = nextStatus
				c.UpdatedAt = now
				if err := s.repo.CreateConsignment(ctx, &c); err == nil {
					updatedCount++
					if nextStatus == "delivered" {
						sandboxNote := "Sandbox 3PL sync marked parcel delivered"
						if s.orderSvc != nil {
							if err := s.orderSvc.AdminUpdateStatus(ctx, c.OrderID, "delivered", changedBy, sandboxNote, true); err != nil {
								log.Printf("[courier_3pl] failed to mark order %s delivered from sandbox sync: %v", c.OrderID, err)
							}
						} else {
							if _, err := s.repo.UpdateOrderStatus(ctx, c.OrderID, "delivered", "", sandboxNote, changedBy, "admin"); err != nil {
								log.Printf("[courier_3pl] fallback failed to mark order %s delivered (sandbox): %v", c.OrderID, err)
							}
						}
					}
				}
			}
		}
	}

	lastSynced := now.Format("03:04 PM, 02 Jan")
	_ = s.repo.SaveSetting(ctx, "courier:last_synced_at", lastSynced, "Last 3PL courier sync timestamp")

	mode := "sandbox"
	if sfLive {
		mode = "live"
	}

	msg := fmt.Sprintf("Checked %d consignments from live API, %d updated.", liveChecked, updatedCount)
	if !sfLive && !simulateAdvance {
		msg = fmt.Sprintf("Found %d pending consignments in Sandbox Mode. Statuses were not auto-changed to avoid accidental data modification — use the table dropdown to update status manually.", sandboxCount)
	} else if !sfLive && simulateAdvance {
		msg = fmt.Sprintf("Updated %d consignments in Sandbox simulation.", updatedCount)
	}

	s.logAdminAction(
		ctx,
		"Courier Sync Completed",
		fmt.Sprintf("3PL sync (%s): checked=%d live, %d sandbox, updated=%d", mode, liveChecked, sandboxCount, updatedCount),
		"COURIER",
		"sync",
		"SYNCED",
		"bg-indigo-50 text-indigo-700 border-indigo-200",
	)

	return &CourierSyncResponse{
		UpdatedCount: updatedCount,
		LiveChecked:  liveChecked,
		SandboxCount: sandboxCount,
		Mode:         mode,
		LastSyncedAt: lastSynced,
		Message:      msg,
	}, nil
}

func (s *adminService) UpdateConsignmentStatus(ctx context.Context, consignmentUUID uuid.UUID, req *UpdateConsignmentStatusRequest) (*CourierConsignment, error) {
	normalized, err := normalizeCourierStatus(req.Status)
	if err != nil {
		return nil, err
	}

	c, err := s.repo.GetConsignmentByID(ctx, consignmentUUID)
	if err != nil {
		return nil, fmt.Errorf("consignment not found: %w", err)
	}

	oldStatus := c.CourierStatus
	c.CourierStatus = normalized
	c.UpdatedAt = time.Now()
	if err := s.repo.CreateConsignment(ctx, c); err != nil {
		return nil, err
	}

	shouldSyncOrder := true
	if req.SyncOrder != nil {
		shouldSyncOrder = *req.SyncOrder
	}

	var changedBy *uuid.UUID
	if uid, ok := ctx.Value(middleware.UserIDKey).(uuid.UUID); ok && uid != uuid.Nil {
		changedBy = &uid
	}

	if shouldSyncOrder && normalized == "delivered" {
		note := strings.TrimSpace(req.Note)
		if note == "" {
			note = fmt.Sprintf("3PL consignment %s marked delivered", c.TrackingCode)
		}
		if s.orderSvc != nil {
			if err := s.orderSvc.AdminUpdateStatus(ctx, c.OrderID, "delivered", changedBy, note, true); err != nil {
				log.Printf("[courier_3pl] failed to update consignment order %s to delivered: %v", c.OrderID, err)
			}
		} else {
			if _, err := s.repo.UpdateOrderStatus(ctx, c.OrderID, "delivered", "", note, changedBy, "admin"); err != nil {
				log.Printf("[courier_3pl] fallback failed to mark consignment order %s delivered: %v", c.OrderID, err)
			}
		}
	}

	s.logAdminAction(
		ctx,
		"Consignment Status Updated",
		fmt.Sprintf("Consignment %s (%s): %s → %s", c.ConsignmentID, strings.ToUpper(c.CourierName), oldStatus, normalized),
		"COURIER",
		c.OrderID.String(),
		strings.ToUpper(normalized),
		"bg-blue-50 text-blue-700 border-blue-200",
	)

	return c, nil
}

func (s *adminService) GetEligibleOrdersForCourier(ctx context.Context, limit int) ([]EligibleCourierOrder, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	return s.repo.GetEligibleOrdersForCourier(ctx, limit)
}

func (s *adminService) ProcessCourierWebhook(ctx context.Context, provider, authHeader string, payload *CourierWebhookPayload) (*CourierConsignment, error) {
	expectedSecret, _ := s.repo.GetSetting(ctx, "courier:webhook_secret")
	expectedSecret = strings.TrimSpace(expectedSecret)
	if expectedSecret == "" {
		if strings.EqualFold(os.Getenv("APP_ENV"), "production") {
			return nil, fmt.Errorf("unauthorized: courier webhook secret is not configured")
		}
	} else {
		cleanAuth := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if subtle.ConstantTimeCompare([]byte(cleanAuth), []byte(expectedSecret)) != 1 {
			return nil, fmt.Errorf("unauthorized webhook secret")
		}
	}

	cid := ""
	if payload.ConsignmentID != nil {
		cid = strings.TrimSpace(fmt.Sprintf("%v", payload.ConsignmentID))
		if cid == "<nil>" {
			cid = ""
		}
	}
	tc := strings.TrimSpace(payload.TrackingCode)
	if cid == "" && tc == "" {
		return nil, fmt.Errorf("consignment_id or tracking_code is required")
	}

	c, err := s.repo.GetConsignmentByExternalRef(ctx, cid, tc)
	if err != nil {
		return nil, fmt.Errorf("consignment not found for webhook reference")
	}

	rawStatus := payload.DeliveryStatus
	if rawStatus == "" {
		rawStatus = payload.Status
	}
	if rawStatus == "" {
		rawStatus = payload.OrderStatus
	}
	normalized, err := normalizeCourierStatus(rawStatus)
	if err != nil {
		return nil, err
	}

	c.CourierStatus = normalized
	if payload.CODAmount > 0 {
		c.CODAmount = ToPaisa(payload.CODAmount)
	}
	if payload.DeliveryCharge > 0 {
		c.CourierCharge = ToPaisa(payload.DeliveryCharge)
	}
	c.UpdatedAt = time.Now()
	if err := s.repo.CreateConsignment(ctx, c); err != nil {
		return nil, err
	}

	if normalized == "delivered" {
		note := fmt.Sprintf("Delivered via %s 3PL webhook (%s)", strings.ToUpper(normalizeCourierProvider(provider)), c.TrackingCode)
		if s.orderSvc != nil {
			if err := s.orderSvc.AdminUpdateStatus(ctx, c.OrderID, "delivered", nil, note, true); err != nil {
				log.Printf("[courier_3pl] failed to mark order %s delivered via webhook: %v", c.OrderID, err)
			}
		} else {
			if _, err := s.repo.UpdateOrderStatus(ctx, c.OrderID, "delivered", "", note, nil, "system"); err != nil {
				log.Printf("[courier_3pl] fallback failed to mark order %s delivered via webhook: %v", c.OrderID, err)
			}
		}
	}

	_ = s.repo.SaveSetting(ctx, "courier:last_synced_at", time.Now().Format("03:04 PM, 02 Jan"), "Last 3PL courier sync timestamp")
	s.logAdminAction(
		ctx,
		"3PL Webhook Received",
		fmt.Sprintf("%s webhook updated %s → %s", strings.ToUpper(normalizeCourierProvider(provider)), c.TrackingCode, normalized),
		"COURIER",
		c.OrderID.String(),
		"WEBHOOK",
		"bg-emerald-50 text-emerald-700 border-emerald-200",
	)

	return c, nil
}
