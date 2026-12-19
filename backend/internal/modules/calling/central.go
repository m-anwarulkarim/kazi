package calling

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

func (h *Handler) centralRequest(r *http.Request, body map[string]any) (map[string]any, int) {
	secret := strings.TrimSpace(os.Getenv("CALL_CENTER_BRIDGE_SECRET"))
	if secret == "" {
		return map[string]any{"message": "Call center is not configured"}, 503
	}
	base := strings.TrimRight(os.Getenv("CALL_CENTER_URL"), "/")
	if base == "" {
		base = "https://call.kaziai.tech"
	}
	payload, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(r.Context(), "POST", base+"/api/internal/kazi-calls", bytes.NewReader(payload))
	if err != nil {
		return nil, 503
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Bridge-Secret", secret)
	res, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return map[string]any{"message": "Call center is temporarily unavailable"}, 503
	}
	defer res.Body.Close()
	var out map[string]any
	if json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&out) != nil {
		return nil, 502
	}
	return out, res.StatusCode
}

func (h *Handler) StartCentralCall(w http.ResponseWriter, r *http.Request) {
	var input struct {
		CallerName  string `json:"caller_name"`
		CallerPhone string `json:"caller_phone"`
		MerchantID  string `json:"target_merchant_id"`
		RiderID     string `json:"target_driver_id"`
		OrderID     string `json:"order_id"`
		EntryPath   string `json:"entry_path"`
	}
	if json.NewDecoder(io.LimitReader(r.Body, 16384)).Decode(&input) != nil {
		response.Error(w, 400, "Invalid call request")
		return
	}
	uid := middleware.GetUserID(r)
	role := "guest"
	name, phone := strings.TrimSpace(input.CallerName), strings.TrimSpace(input.CallerPhone)
	if uid != uuid.Nil {
		var user struct{ FullName, Phone, Role string }
		if err := h.db.WithContext(r.Context()).Raw("SELECT full_name, phone, role FROM users WHERE id = ? AND deleted_at IS NULL", uid).Scan(&user).Error; err != nil || user.Role == "" {
			response.Error(w, 403, "Caller account unavailable")
			return
		}
		name, phone, role = user.FullName, user.Phone, user.Role
		if role == "driver" {
			role = "rider"
		}
		if role == "super_admin" || role == "support" {
			role = "admin"
		}
		if role != "merchant" && role != "rider" && role != "admin" {
			role = "customer"
		}
	}
	if name == "" {
		name = "KAZI Customer"
	}
	entry := "/"
	if parsed, err := url.Parse(input.EntryPath); err == nil && parsed.Host == "" && strings.HasPrefix(parsed.Path, "/") && !strings.HasPrefix(parsed.Path, "//") {
		entry = parsed.Path
	}
	context := map[string]any{"callerRole": role, "entryPath": entry}
	if uid != uuid.Nil {
		context["callerUserId"] = uid.String()
	}
	// Public store/product references are resolved from database, not trusted labels.
	merchantID := input.MerchantID
	if strings.HasPrefix(entry, "/merchant/") || entry == "/merchant" {
		if managedMerchantID, ok := middleware.GetManagedMerchantID(r.Context()); ok {
			merchantID = managedMerchantID.String()
		}
	}
	if strings.HasPrefix(entry, "/rider/") || entry == "/rider" {
		if managedRiderID, ok := middleware.GetManagedRiderID(r.Context()); ok {
			context["riderId"] = managedRiderID.String()
		}
	}
	parts := strings.Split(strings.Trim(entry, "/"), "/")
	if len(parts) >= 2 && parts[0] == "products" {
		if pid, err := uuid.Parse(parts[1]); err == nil {
			var mid string
			h.db.WithContext(r.Context()).Raw("SELECT merchant_id::text FROM products WHERE id = ? AND deleted_at IS NULL", pid).Scan(&mid)
			if mid != "" {
				merchantID = mid
				context["productId"] = pid.String()
			}
		}
	}
	storeRef := ""
	if len(parts) >= 2 && (parts[0] == "restaurants" || parts[0] == "grocery" || parts[0] == "turbo-mart") {
		storeRef = parts[1]
	}
	if len(parts) >= 3 && parts[0] == "pharmacy" && parts[1] == "store" {
		storeRef = parts[2]
	}
	if merchantID == "" && storeRef != "" {
		h.db.WithContext(r.Context()).Raw("SELECT id::text FROM merchants WHERE (id::text = ? OR slug = ?) AND deleted_at IS NULL LIMIT 1", storeRef, storeRef).Scan(&merchantID)
	}
	if role == "merchant" && merchantID == "" {
		h.db.WithContext(r.Context()).Raw("SELECT id::text FROM merchants WHERE user_id = ? AND deleted_at IS NULL LIMIT 1", uid).Scan(&merchantID)
	}
	if merchantID != "" {
		mid, err := uuid.Parse(merchantID)
		if err != nil {
			response.Error(w, 400, "Invalid merchant")
			return
		}
		var exists bool
		h.db.WithContext(r.Context()).Raw("SELECT EXISTS(SELECT 1 FROM merchants WHERE id = ? AND deleted_at IS NULL)", mid).Scan(&exists)
		if !exists {
			response.Error(w, 404, "Merchant not found")
			return
		}
		context["merchantId"] = mid.String()
	}
	if role == "rider" {
		var did string
		h.db.WithContext(r.Context()).Raw("SELECT id::text FROM drivers WHERE user_id = ? LIMIT 1", uid).Scan(&did)
		if did != "" {
			context["riderId"] = did
		}
	}
	if input.RiderID != "" {
		did, err := uuid.Parse(input.RiderID)
		if err != nil {
			response.Error(w, 400, "Invalid rider")
			return
		}
		var exists bool
		h.db.WithContext(r.Context()).Raw("SELECT EXISTS(SELECT 1 FROM drivers WHERE id = ?)", did).Scan(&exists)
		if !exists {
			response.Error(w, 404, "Rider not found")
			return
		}
		context["riderId"] = did.String()
	}
	if input.OrderID != "" {
		oid, err := uuid.Parse(input.OrderID)
		if err != nil || uid == uuid.Nil {
			response.Error(w, 403, "Order access required")
			return
		}
		var order struct {
			MerchantID, DriverID string
			Allowed              bool
		}
		h.db.WithContext(r.Context()).Raw(`SELECT COALESCE(o.merchant_id::text,'') AS merchant_id, COALESCE(o.driver_id::text,'') AS driver_id, (o.user_id=? OR m.user_id=? OR d.user_id=?) AS allowed FROM orders o LEFT JOIN merchants m ON m.id=o.merchant_id LEFT JOIN drivers d ON d.id=o.driver_id WHERE o.id=?`, uid, uid, uid, oid).Scan(&order)
		allowed := order.Allowed
		if !allowed && role != "admin" {
			response.Error(w, 403, "Order access denied")
			return
		}
		context["orderId"] = oid.String()
		if order.MerchantID != "" {
			context["merchantId"] = order.MerchantID
		}
		if order.DriverID != "" {
			context["riderId"] = order.DriverID
		}
	}
	id := uuid.New()
	out, status := h.centralRequest(r, map[string]any{"action": "start", "id": id.String(), "context": context, "name": name, "phone": phone})
	if status >= 400 {
		message, _ := out["message"].(string)
		if message == "" {
			message = "Unable to start call"
		}
		response.Error(w, status, message)
		return
	}
	response.Success(w, 201, "Calling central support", map[string]any{
		"call":  map[string]any{"id": id, "room_name": out["room_name"], "caller_name": name, "caller_phone": phone, "caller_role": role, "target_type": "admin", "target_name": "KAZI Call Center", "topic": "KAZI support", "status": "ringing", "delivered": true, "started_at": time.Now().UTC()},
		"token": out["token"], "livekit_url": out["livekit_url"], "guest_token": h.mintGuestCallToken(id),
	})
}

func (h *Handler) CentralCallAction(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil || !h.verifyGuestCallToken(id, r.URL.Query().Get("call_token")) {
		response.Error(w, 403, "Call access denied")
		return
	}
	action := chi.URLParam(r, "action")
	if (action == "status" && r.Method != "GET") || (action != "status" && r.Method != "POST") {
		response.Error(w, 405, "Method not allowed")
		return
	}
	if action != "status" && action != "end" && action != "rating" {
		response.Error(w, 400, "Unsupported call action")
		return
	}
	body := map[string]any{"id": id.String(), "action": action}
	if action == "rating" {
		var rating struct {
			Rating int `json:"rating"`
		}
		_ = json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&rating)
		body["rating"] = rating.Rating
	}
	out, status := h.centralRequest(r, body)
	if status >= 400 {
		response.Error(w, status, "Call operation failed")
		return
	}
	if action == "status" {
		call, _ := out["call"].(map[string]any)
		if call == nil {
			response.Error(w, 502, "Invalid call status")
			return
		}
		startedAt, _ := call["startedAt"].(float64)
		response.Success(w, 200, "Call status", map[string]any{"id": id, "room_name": call["roomName"], "caller_name": call["callerName"], "caller_phone": call["callerPhone"], "caller_role": "customer", "target_type": "admin", "target_name": "KAZI Call Center", "status": call["status"], "answered_by_name": call["agentName"], "duration_sec": call["durationSec"], "delivered": true, "started_at": time.UnixMilli(int64(startedAt)).UTC()})
		return
	}
	response.Success(w, 200, "Call updated", out)
}
