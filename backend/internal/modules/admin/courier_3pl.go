package admin

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
	pEnabled := parseJSONBoolSetting(pEnabledRaw)
	pLive := pEnabled && isRealCredential(parseJSONStringSetting(pClientIDRaw)) && isRealCredential(parseJSONStringSetting(pSecretRaw))
	pMode := "not_configured"
	if pLive {
		pMode = "live"
	} else if pEnabled {
		pMode = "sandbox"
	}

	rEnabledRaw, _ := s.repo.GetSetting(ctx, "courier-partners.redx_enabled")
	rTokenRaw, _ := s.repo.GetSetting(ctx, "courier-partners.redx_api_token")
	rSandboxRaw, _ := s.repo.GetSetting(ctx, "courier-partners.redx_sandbox")
	rEnabled := parseJSONBoolSetting(rEnabledRaw)
	rSandbox := parseJSONBoolSetting(rSandboxRaw)
	rLive := rEnabled && !rSandbox && isRealCredential(parseJSONStringSetting(rTokenRaw))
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
		_, _ = s.repo.UpdateOrderStatus(ctx, orderID, "on_the_way", "", statusNote, changedBy, "admin")
	}

	s.logAdminAction(
		ctx,
		fmt.Sprintf("%s 3PL Booked (%s)", strings.ToUpper(provider), strings.ToUpper(mode)),
		fmt.Sprintf("Booked %s consignment for %s (Tracking: %s, COD: ৳%.0f, Charge: ৳%.0f)", strings.ToUpper(provider), ordDetail.OrderNumber, trackingCode, FromPaisa(codAmountPaisa), chargeTaka),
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
				Message:   fmt.Sprintf("Steadfast Live API কানেকশন ব্যর্থ হয়েছে: %v", err),
				LatencyMs: latency,
				Providers: providers,
			}, nil
		}
		return &CourierTestResponse{
			Connected: true,
			Mode:      "live",
			Provider:  "steadfast",
			Message:   fmt.Sprintf("Steadfast Live API কানেক্টেড! বর্তমান ব্যালেন্স: ৳%.2f", bal),
			Balance:   &bal,
			LatencyMs: latency,
			Providers: providers,
		}, nil
	}

	latency := time.Since(start).Milliseconds()
	msg := "বর্তমানে Sandbox Mode চালু আছে (টেস্ট কী ব্যবহৃত হচ্ছে)। লাইভ Steadfast পার্সেল বুকিংয়ের জন্য আসল API Key ও Secret Key সংরক্ষণ করুন। এই টেস্টে কোনো কনসাইনমেন্ট পরিবর্তন করা হয়নি।"
	if overallMode == "not_configured" {
		msg = "কোনো 3PL কুরিয়ার API Key কনফিগার করা হয়নি। নিচে Steadfast, Pathao বা RedX ক্রেডেনশিয়াল দিন।"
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
						_, _ = s.repo.UpdateOrderStatus(ctx, c.OrderID, "delivered", "", "Synced as delivered from Steadfast 3PL", changedBy, "system")
					}
				}
			}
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
						_, _ = s.repo.UpdateOrderStatus(ctx, c.OrderID, "delivered", "", "Sandbox 3PL sync marked parcel delivered", changedBy, "admin")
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

	msg := fmt.Sprintf("লাইভ API থেকে %d টি কনসাইনমেন্ট চেক করা হয়েছে, %d টি আপডেট হয়েছে।", liveChecked, updatedCount)
	if !sfLive && !simulateAdvance {
		msg = fmt.Sprintf("Sandbox Mode-এ %d টি পেন্ডিং কনসাইনমেন্ট পাওয়া গেছে। দুর্ঘটনাবশত ডেটা পরিবর্তন এড়াতে স্ট্যাটাস অটো-চেঞ্জ করা হয়নি — ম্যানুয়ালি স্ট্যাটাস বদলাতে টেবিলের ড্রপডাউন ব্যবহার করুন।", sandboxCount)
	} else if !sfLive && simulateAdvance {
		msg = fmt.Sprintf("Sandbox সিমুলেশনে %d টি কনসাইনমেন্ট আপডেট হয়েছে।", updatedCount)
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
		_, _ = s.repo.UpdateOrderStatus(ctx, c.OrderID, "delivered", "", note, changedBy, "admin")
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
	if expectedSecret != "" {
		cleanAuth := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if cleanAuth != expectedSecret {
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
		_, _ = s.repo.UpdateOrderStatus(ctx, c.OrderID, "delivered", "", note, nil, "system")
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
