// handler_actions.go handles call accept/reject/end, participant invites, transfers, recordings, merchant availability, logs, and push notifications.
package calling

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

func (h *Handler) AcceptCall(w http.ResponseWriter, r *http.Request) {
	callID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid call ID")
		return
	}
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	ctx := r.Context()

	var existing CallSessionDTO
	resCheck := h.db.WithContext(ctx).Raw(`SELECT `+callSelectCols+` FROM call_sessions WHERE id = ? LIMIT 1`, callID).Scan(&existing)
	if resCheck.Error != nil || resCheck.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Call not found")
		return
	}
	if !h.canAnswerOrReject(r, existing, uid) {
		response.Error(w, http.StatusForbidden, "Not authorized to answer this call")
		return
	}

	partInvite := h.findMatchingParticipantInvite(ctx, callID, uid)

	answerName := existing.TargetName
	if partInvite != nil && partInvite.DisplayName != "" {
		answerName = partInvite.DisplayName
	}
	var u struct {
		Name string `gorm:"column:name"`
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT COALESCE(NULLIF(TRIM(full_name), ''), email, 'User') AS name
		FROM users WHERE id = ? LIMIT 1
	`, uid).Scan(&u).Error; err == nil && u.Name != "" {
		if existing.TargetType == "admin" && partInvite == nil {
			answerName = u.Name
		} else if answerName == "" {
			answerName = u.Name
		}
	}

	if partInvite != nil {
		_ = h.db.WithContext(ctx).Exec(`
			UPDATE call_participants
			SET status = 'joined', joined_at = COALESCE(joined_at, NOW()), delivered_at = COALESCE(delivered_at, NOW())
			WHERE id = ?
		`, partInvite.ID).Error
	}

	var call CallSessionDTO
	res := h.db.WithContext(ctx).Raw(`
		UPDATE call_sessions
		SET status = 'active',
		    answered_by = COALESCE(answered_by, ?),
		    answered_by_name = CASE WHEN answered_by_name = '' THEN ? ELSE answered_by_name END,
		    answered_at = COALESCE(answered_at, NOW()),
		    delivered_at = COALESCE(delivered_at, NOW())
		WHERE id = ? AND status IN ('ringing', 'active')
		RETURNING `+callSelectCols,
		uid, answerName, callID,
	).Scan(&call)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusConflict, "Call is no longer active")
		return
	}

	viewerIsAdmin := h.isUserAdmin(ctx, uid)
	hydrateCallDTO(&call, viewerIsAdmin)
	pm := h.loadParticipantsMap(ctx, []uuid.UUID{call.ID})
	call.Participants = pm[call.ID]

	identity := fmt.Sprintf("callee-%s", uid.String()[:8])
	if partInvite != nil {
		identity = fmt.Sprintf("part-%s", partInvite.ID.String()[:8])
	}
	lkURL, token, err := mintLiveKitTokenForRequest(r, call.RoomName, identity, answerName)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to mint LiveKit token")
		return
	}

	response.Success(w, http.StatusOK, "Call accepted", map[string]any{
		"call":        call,
		"livekit_url": lkURL,
		"token":       token,
		"room_name":   call.RoomName,
	})
}

func (h *Handler) RejectCall(w http.ResponseWriter, r *http.Request) {
	callID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid call ID")
		return
	}
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	ctx := r.Context()
	var existing CallSessionDTO
	if res := h.db.WithContext(ctx).Raw(`SELECT `+callSelectCols+` FROM call_sessions WHERE id = ? LIMIT 1`, callID).Scan(&existing); res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Call not found")
		return
	}
	if !h.canAnswerOrReject(r, existing, uid) {
		response.Error(w, http.StatusForbidden, "Not authorized to decline this call")
		return
	}

	// If rejecting a 3-way invite on an already active call, only decline the participant leg!
	if partInvite := h.findMatchingParticipantInvite(ctx, callID, uid); partInvite != nil && existing.Status == "active" {
		_ = h.db.WithContext(ctx).Exec(`
			UPDATE call_participants SET status = 'rejected', left_at = NOW() WHERE id = ?
		`, partInvite.ID).Error
		response.Success(w, http.StatusOK, "Conference invite declined", nil)
		return
	}

	_ = h.db.WithContext(ctx).Exec(`
		UPDATE call_sessions SET status = 'rejected', ended_at = NOW()
		WHERE id = ? AND status = 'ringing'
	`, callID).Error
	go h.sendCallCancelledPush(existing)
	response.Success(w, http.StatusOK, "Call rejected", nil)
}

func (h *Handler) EndCall(w http.ResponseWriter, r *http.Request) {
	callID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid call ID")
		return
	}
	ctx := r.Context()
	var prev CallSessionDTO
	res := h.db.WithContext(ctx).Raw(`SELECT `+callSelectCols+` FROM call_sessions WHERE id = ? LIMIT 1`, callID).Scan(&prev)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Call not found")
		return
	}
	if !h.canAccessCall(ctx, r, &prev) {
		response.Error(w, http.StatusForbidden, "Not authorized to end this call")
		return
	}

	_ = h.db.WithContext(ctx).Exec(`
		UPDATE call_sessions
		SET status = CASE WHEN status = 'ringing' THEN 'cancelled' ELSE 'ended' END,
		    is_on_hold = false,
		    ended_at = NOW(),
		    duration_sec = CASE WHEN answered_at IS NOT NULL THEN GREATEST(0, EXTRACT(EPOCH FROM (NOW() - answered_at))::int) ELSE 0 END
		WHERE id = ? AND status IN ('ringing', 'active')
	`, callID).Error
	_ = h.db.WithContext(ctx).Exec(`
		UPDATE call_participants
		SET status = CASE WHEN status = 'ringing' THEN 'cancelled' ELSE 'left' END,
		    left_at = COALESCE(left_at, NOW())
		WHERE call_id = ? AND status IN ('ringing', 'joined')
	`, callID).Error

	if prev.ID != uuid.Nil && prev.Status == "ringing" {
		go h.sendCallCancelledPush(prev)
	}
	response.Success(w, http.StatusOK, "Call ended", nil)
}

// InviteParticipant (Module 3) invites a 3rd party (Merchant, Rider, Customer, or Admin) into an active LiveKit room.
func (h *Handler) InviteParticipant(w http.ResponseWriter, r *http.Request) {
	h.handleParticipantAdd(w, r, false)
}

// TransferCall (Module 3) warm-transfers an active call to a Merchant, Rider, or Admin so the current agent can leave.
func (h *Handler) TransferCall(w http.ResponseWriter, r *http.Request) {
	h.handleParticipantAdd(w, r, true)
}

func (h *Handler) handleParticipantAdd(w http.ResponseWriter, r *http.Request, isTransfer bool) {
	callID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid call ID")
		return
	}
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	ctx := r.Context()

	var call CallSessionDTO
	if res := h.db.WithContext(ctx).Raw(`SELECT `+callSelectCols+` FROM call_sessions WHERE id = ? LIMIT 1`, callID).Scan(&call); res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Call not found")
		return
	}
	if call.Status != "active" && call.Status != "ringing" {
		response.Error(w, http.StatusConflict, "Call is not active")
		return
	}
	// Only admins or active participants/caller may invite or transfer
	isAuthorized := h.isUserAdmin(ctx, uid) || (call.CallerID != nil && *call.CallerID == uid) || (call.AnsweredBy != nil && *call.AnsweredBy == uid)
	if !isAuthorized {
		response.Error(w, http.StatusForbidden, "Not authorized to invite participants")
		return
	}

	var req struct {
		TargetType       string `json:"target_type"` // merchant | rider | customer | admin
		TargetMerchantID string `json:"target_merchant_id"`
		TargetDriverID   string `json:"target_driver_id"`
		TargetUserID     string `json:"target_user_id"`
		TargetName       string `json:"target_name"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	hydrateCallDTO(&call, true)
	targetType := strings.ToLower(strings.TrimSpace(req.TargetType))
	if targetType != "merchant" && targetType != "rider" && targetType != "customer" && targetType != "admin" {
		targetType = "merchant"
	}

	// Auto-resolve from call's OrderContext when omitted!
	if call.OrderContext != nil {
		if targetType == "merchant" && strings.TrimSpace(req.TargetMerchantID) == "" && call.OrderContext.MerchantID != "" {
			req.TargetMerchantID = call.OrderContext.MerchantID
		}
		if targetType == "rider" && strings.TrimSpace(req.TargetDriverID) == "" && call.OrderContext.DriverID != "" {
			req.TargetDriverID = call.OrderContext.DriverID
		}
		if targetType == "customer" && strings.TrimSpace(req.TargetUserID) == "" && call.OrderContext.CustomerID != "" {
			req.TargetUserID = call.OrderContext.CustomerID
		}
	}

	var pUserID, pMerchID, pDrvID *uuid.UUID
	displayName := strings.TrimSpace(req.TargetName)

	switch targetType {
	case "merchant":
		mid, err := uuid.Parse(strings.TrimSpace(req.TargetMerchantID))
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Store ID not found")
			return
		}
		var m struct {
			ID           uuid.UUID  `gorm:"column:id"`
			OwnerID      *uuid.UUID `gorm:"column:user_id"`
			BusinessName string     `gorm:"column:business_name"`
		}
		res := h.db.WithContext(ctx).Raw(`SELECT id, user_id, business_name FROM merchants WHERE id = ? AND deleted_at IS NULL LIMIT 1`, mid).Scan(&m)
		if res.Error != nil || res.RowsAffected == 0 {
			response.Error(w, http.StatusNotFound, "Store not found")
			return
		}
		pMerchID = &m.ID
		pUserID = m.OwnerID
		if displayName == "" {
			displayName = m.BusinessName
		}

	case "rider":
		rawDID := strings.TrimSpace(req.TargetDriverID)
		if rawDID == "" {
			rawDID = strings.TrimSpace(req.TargetUserID)
		}
		did, err := uuid.Parse(rawDID)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Rider ID not found")
			return
		}
		var drv struct {
			ID     uuid.UUID `gorm:"column:id"`
			UserID uuid.UUID `gorm:"column:user_id"`
			Name   string    `gorm:"column:name"`
		}
		res := h.db.WithContext(ctx).Raw(`
			SELECT d.id, d.user_id, COALESCE(NULLIF(TRIM(u.full_name), ''), u.phone, 'KAZI Rider') AS name
			FROM drivers d JOIN users u ON u.id = d.user_id
			WHERE d.id = ? OR d.user_id = ? LIMIT 1
		`, did, did).Scan(&drv)
		if res.Error != nil || res.RowsAffected == 0 {
			response.Error(w, http.StatusNotFound, "Rider not found")
			return
		}
		pDrvID = &drv.ID
		pUserID = &drv.UserID
		if displayName == "" {
			displayName = drv.Name
		}

	case "customer":
		cuid, err := uuid.Parse(strings.TrimSpace(req.TargetUserID))
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Customer user_id required")
			return
		}
		pUserID = &cuid
		if displayName == "" {
			displayName = "KAZI Customer"
		}

	case "admin":
		if displayName == "" {
			displayName = "KAZI Support"
		}
	}

	var part CallParticipantDTO
	if err := h.db.WithContext(ctx).Raw(`
		INSERT INTO call_participants (call_id, user_id, merchant_id, driver_id, target_type, display_name, invited_by, is_transfer, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'ringing')
		RETURNING id, call_id, user_id, merchant_id, driver_id, target_type, display_name, is_transfer, status, created_at, joined_at
	`, call.ID, pUserID, pMerchID, pDrvID, targetType, displayName, uid, isTransfer).Scan(&part).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Send high-priority FCM push to the invited 3rd party
	invitePushCall := call
	invitePushCall.TargetType = targetType
	invitePushCall.TargetUserID = pUserID
	invitePushCall.TargetMerchantID = pMerchID
	invitePushCall.TargetDriverID = pDrvID
	invitePushCall.CallerPhone = maskPhone(invitePushCall.CallerPhone)
	if isTransfer {
		invitePushCall.Topic = fmt.Sprintf("Transferred Call · %s", call.Topic)
	} else {
		invitePushCall.Topic = fmt.Sprintf("3-Way Conference · %s", call.Topic)
	}
	go h.sendIncomingCallPush(invitePushCall)

	pm := h.loadParticipantsMap(ctx, []uuid.UUID{call.ID})
	msg := "Participant invited to conference"
	if isTransfer {
		msg = "Call transfer initiated"
	}
	response.Success(w, http.StatusOK, msg, map[string]any{
		"participant":  part,
		"participants": pm[call.ID],
		"is_transfer":  isTransfer,
	})
}

// detectSafeAudioType inspects magic bytes and returns a server-side allowlisted MIME type & extension.
// Client-supplied Content-Type headers are never trusted (prevents HTML/SVG stored XSS on storage origin).
func detectSafeAudioType(data []byte) (contentType, ext string, ok bool) {
	if len(data) < 12 {
		return "", "", false
	}
	// WebM / Matroska (EBML magic: 1A 45 DF A3)
	if data[0] == 0x1A && data[1] == 0x45 && data[2] == 0xDF && data[3] == 0xA3 {
		return "audio/webm", ".webm", true
	}
	// Ogg ("OggS")
	if string(data[0:4]) == "OggS" {
		return "audio/ogg", ".ogg", true
	}
	// MP4 / M4A ("ftyp" at offset 4)
	if string(data[4:8]) == "ftyp" {
		return "audio/mp4", ".m4a", true
	}
	// WAV ("RIFF....WAVE")
	if string(data[0:4]) == "RIFF" && string(data[8:12]) == "WAVE" {
		return "audio/wav", ".wav", true
	}
	return "", "", false
}

// UploadCallRecording (Module 4) stores the mixed WebRTC audio (.webm/.ogg/.m4a/.wav) in SeaweedFS/MinIO (with local ./uploads fallback)
// and links recording_url on call_sessions for 1-click Admin QA playback.
func (h *Handler) UploadCallRecording(w http.ResponseWriter, r *http.Request) {
	callID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid call ID")
		return
	}
	ctx := r.Context()
	actorID := middleware.GetUserID(r)
	actorRole := middleware.GetUserRole(r)
	if actorID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	var exists bool
	_ = h.db.WithContext(ctx).Raw(`SELECT EXISTS(SELECT 1 FROM call_sessions WHERE id = ?)`, callID).Scan(&exists).Error
	if !exists {
		response.Error(w, http.StatusNotFound, "Call session not found")
		return
	}
	if actorRole != "admin" && actorRole != "super_admin" {
		var isParticipant bool
		_ = h.db.WithContext(ctx).Raw(`
			SELECT EXISTS(
				SELECT 1 FROM call_participants WHERE call_id = ? AND user_id = ?
				UNION
				SELECT 1 FROM call_sessions WHERE id = ? AND (caller_id = ? OR callee_id = ?)
			)`, callID, actorID, callID, actorID, actorID).Scan(&isParticipant).Error
		if !isParticipant {
			response.Error(w, http.StatusForbidden, "Forbidden: only call participants or admins can upload recordings")
			return
		}
	}

	const maxAudioBytes = 25 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxAudioBytes+4096)
	if err := r.ParseMultipartForm(maxAudioBytes); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid or oversized multipart audio upload (max 25MB)")
		return
	}
	file, _, err := r.FormFile("audio")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Missing 'audio' file field")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, maxAudioBytes+1))
	if err != nil || len(data) < 64 || len(data) > maxAudioBytes {
		response.Error(w, http.StatusBadRequest, "Empty, invalid, or oversized recording")
		return
	}

	contentType, ext, ok := detectSafeAudioType(data)
	if !ok {
		response.Error(w, http.StatusUnsupportedMediaType, "Unsupported audio format (allowed: WebM, Ogg, M4A/MP4, WAV)")
		return
	}
	dateFolder := time.Now().UTC().Format("2006-01-02")
	objectPath := fmt.Sprintf("calls/%s/%s%s", dateFolder, callID.String(), ext)

	var recordingURL string
	if h.s3 != nil {
		if uploadedURL, s3Err := h.s3.Upload(ctx, objectPath, bytes.NewReader(data), int64(len(data)), contentType); s3Err == nil && uploadedURL != "" {
			recordingURL = uploadedURL
		}
	}
	// Fallback to local ./uploads/calls/... if S3/MinIO was temporarily unreachable
	if recordingURL == "" {
		localDir := filepath.Join(".", "uploads", "calls", dateFolder)
		_ = os.MkdirAll(localDir, 0755)
		localFile := filepath.Join(localDir, callID.String()+ext)
		if writeErr := os.WriteFile(localFile, data, 0644); writeErr != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to save call recording")
			return
		}
		recordingURL = fmt.Sprintf("/uploads/calls/%s/%s%s", dateFolder, callID.String(), ext)
	}

	_ = h.db.WithContext(ctx).Exec(`
		UPDATE call_sessions SET recording_url = ? WHERE id = ?
	`, recordingURL, callID).Error

	response.Success(w, http.StatusOK, "Call recording saved", map[string]any{
		"recording_url": recordingURL,
	})
}

func (h *Handler) GetMerchantCallAvailability(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var row struct {
		MerchantID      uuid.UUID `json:"merchant_id" gorm:"column:id"`
		BusinessName    string    `json:"business_name" gorm:"column:business_name"`
		AcceptsWebCalls bool      `json:"accepts_web_calls" gorm:"column:accepts_web_calls"`
		CallReceiveMode string    `json:"call_receive_mode" gorm:"column:call_receive_mode"`
	}
	res := h.db.WithContext(r.Context()).Raw(`
		SELECT id, business_name,
		       COALESCE(accepts_web_calls, true) AS accepts_web_calls,
		       COALESCE(call_receive_mode, 'inherit') AS call_receive_mode
		FROM merchants WHERE user_id = ? AND deleted_at IS NULL ORDER BY created_at ASC LIMIT 1
	`, uid).Scan(&row)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Success(w, http.StatusOK, "No merchant", map[string]any{"accepts_web_calls": true})
		return
	}
	response.Success(w, http.StatusOK, "Merchant call availability", row)
}

func (h *Handler) SetMerchantCallAvailability(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req struct {
		AcceptsWebCalls bool `json:"accepts_web_calls"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request")
		return
	}
	var mode string
	_ = h.db.WithContext(r.Context()).Raw(`
		SELECT COALESCE(call_receive_mode, 'inherit') FROM merchants WHERE user_id = ? AND deleted_at IS NULL ORDER BY created_at ASC LIMIT 1
	`, uid).Scan(&mode).Error
	if mode == "force_on" || mode == "force_off" {
		response.Error(w, http.StatusForbidden, "Your store's call status is managed by admin")
		return
	}
	_ = h.db.WithContext(r.Context()).Exec(`
		UPDATE merchants SET accepts_web_calls = ? WHERE user_id = ? AND deleted_at IS NULL
	`, req.AcceptsWebCalls, uid).Error
	response.Success(w, http.StatusOK, "Merchant call availability updated", map[string]any{
		"accepts_web_calls": req.AcceptsWebCalls,
	})
}

func (h *Handler) GetCallLogs(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logs := make([]CallSessionDTO, 0)
	_ = h.db.WithContext(ctx).Raw(`
		SELECT ` + callSelectCols + `
		FROM call_sessions
		ORDER BY started_at DESC
		LIMIT 50
	`).Scan(&logs).Error

	ids := make([]uuid.UUID, 0, len(logs))
	for i := range logs {
		hydrateCallDTO(&logs[i], true)
		ids = append(ids, logs[i].ID)
	}
	pm := h.loadParticipantsMap(ctx, ids)
	for i := range logs {
		logs[i].Participants = pm[logs[i].ID]
	}

	var kpi struct {
		ActiveCalls    int64 `json:"active_calls"`
		RingingCalls   int64 `json:"ringing_calls"`
		TotalToday     int64 `json:"total_today"`
		AvgDurationSec int64 `json:"avg_duration_sec"`
		RecordedCalls  int64 `json:"recorded_calls"`
	}
	_ = h.db.WithContext(ctx).Raw(`
		SELECT
			COUNT(*) FILTER (WHERE status = 'active') AS active_calls,
			COUNT(*) FILTER (WHERE status = 'ringing') AS ringing_calls,
			COUNT(*) FILTER (WHERE started_at >= CURRENT_DATE) AS total_today,
			COALESCE(ROUND(AVG(duration_sec) FILTER (WHERE duration_sec > 0))::bigint, 0) AS avg_duration_sec,
			COUNT(*) FILTER (WHERE recording_url <> '') AS recorded_calls
		FROM call_sessions
	`).Scan(&kpi).Error

	response.Success(w, http.StatusOK, "Call logs", map[string]any{
		"kpi":  kpi,
		"logs": logs,
	})
}

func (h *Handler) GetCallDirectory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	like := "%" + q + "%"

	merchants := make([]struct {
		ID                      uuid.UUID `json:"id"`
		BusinessName            string    `json:"business_name"`
		Phone                   string    `json:"phone"`
		AcceptsWebCalls         bool      `json:"accepts_web_calls"`
		CallReceiveMode         string    `json:"call_receive_mode"`
		CanReceivePreorderCalls bool      `json:"can_receive_preorder_calls"`
		CanCallCustomers        bool      `json:"can_call_customers"`
		CanCallRiders           bool      `json:"can_call_riders"`
	}, 0)
	if q != "" {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT id, business_name, COALESCE(phone, '') AS phone,
			       COALESCE(accepts_web_calls, true) AS accepts_web_calls,
			       COALESCE(call_receive_mode, 'inherit') AS call_receive_mode,
			       COALESCE(can_receive_preorder_calls, false) AS can_receive_preorder_calls,
			       COALESCE(can_call_customers, true) AS can_call_customers,
			       COALESCE(can_call_riders, true) AS can_call_riders
			FROM merchants
			WHERE deleted_at IS NULL AND (business_name ILIKE ? OR phone ILIKE ?)
			ORDER BY business_name ASC LIMIT 30
		`, like, like).Scan(&merchants).Error
	} else {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT id, business_name, COALESCE(phone, '') AS phone,
			       COALESCE(accepts_web_calls, true) AS accepts_web_calls,
			       COALESCE(call_receive_mode, 'inherit') AS call_receive_mode,
			       COALESCE(can_receive_preorder_calls, false) AS can_receive_preorder_calls,
			       COALESCE(can_call_customers, true) AS can_call_customers,
			       COALESCE(can_call_riders, true) AS can_call_riders
			FROM merchants
			WHERE deleted_at IS NULL
			ORDER BY business_name ASC LIMIT 30
		`).Scan(&merchants).Error
	}

	riders := make([]struct {
		DriverID      uuid.UUID `json:"driver_id"`
		UserID        uuid.UUID `json:"user_id"`
		Name          string    `json:"name"`
		Phone         string    `json:"phone"`
		VehicleType   string    `json:"vehicle_type"`
		IsOnline      bool      `json:"is_online"`
		IsCallBlocked bool      `json:"is_call_blocked"`
	}, 0)
	if q != "" {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT d.id AS driver_id, d.user_id,
			       COALESCE(NULLIF(TRIM(u.full_name), ''), u.phone, 'Rider') AS name,
			       COALESCE(u.phone, '') AS phone,
			       COALESCE(d.vehicle_type, 'bike') AS vehicle_type,
			       COALESCE(d.is_online, false) AS is_online,
			       COALESCE(u.is_call_blocked, false) AS is_call_blocked
			FROM drivers d
			JOIN users u ON u.id = d.user_id
			WHERE u.deleted_at IS NULL
			  AND (u.full_name ILIKE ? OR u.phone ILIKE ?)
			ORDER BY d.is_online DESC, u.created_at DESC LIMIT 30
		`, like, like).Scan(&riders).Error
	} else {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT d.id AS driver_id, d.user_id,
			       COALESCE(NULLIF(TRIM(u.full_name), ''), u.phone, 'Rider') AS name,
			       COALESCE(u.phone, '') AS phone,
			       COALESCE(d.vehicle_type, 'bike') AS vehicle_type,
			       COALESCE(d.is_online, false) AS is_online,
			       COALESCE(u.is_call_blocked, false) AS is_call_blocked
			FROM drivers d
			JOIN users u ON u.id = d.user_id
			WHERE u.deleted_at IS NULL
			ORDER BY d.is_online DESC, u.created_at DESC LIMIT 30
		`).Scan(&riders).Error
	}

	customers := make([]struct {
		ID            uuid.UUID `json:"id"`
		Name          string    `json:"name"`
		Phone         string    `json:"phone"`
		Email         string    `json:"email"`
		IsCallBlocked bool      `json:"is_call_blocked"`
	}, 0)
	if q != "" {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT id,
			       COALESCE(NULLIF(TRIM(full_name), ''), phone, email, 'Customer') AS name,
			       COALESCE(phone, '') AS phone,
			       COALESCE(email, '') AS email,
			       COALESCE(is_call_blocked, false) AS is_call_blocked
			FROM users
			WHERE deleted_at IS NULL AND role = 'customer'
			  AND (full_name ILIKE ? OR phone ILIKE ? OR email ILIKE ?)
			ORDER BY created_at DESC LIMIT 30
		`, like, like, like).Scan(&customers).Error
	} else {
		_ = h.db.WithContext(ctx).Raw(`
			SELECT id,
			       COALESCE(NULLIF(TRIM(full_name), ''), phone, email, 'Customer') AS name,
			       COALESCE(phone, '') AS phone,
			       COALESCE(email, '') AS email,
			       COALESCE(is_call_blocked, false) AS is_call_blocked
			FROM users
			WHERE deleted_at IS NULL AND role = 'customer'
			ORDER BY created_at DESC LIMIT 30
		`).Scan(&customers).Error
	}

	response.Success(w, http.StatusOK, "Call directory", map[string]any{
		"merchants": merchants,
		"riders":    riders,
		"customers": customers,
	})
}

func (h *Handler) collectTargetPushTokens(ctx context.Context, call CallSessionDTO) []string {
	if h.db == nil {
		return nil
	}
	tokens := make([]string, 0)
	switch call.TargetType {
	case "admin":
		_ = h.db.WithContext(ctx).Raw(`
			SELECT DISTINCT pt.token
			FROM push_tokens pt
			JOIN users u ON u.id = pt.user_id
			WHERE pt.is_active = true AND u.role IN ('admin', 'super_admin', 'support')
			LIMIT 50
		`).Scan(&tokens).Error
	case "merchant":
		if call.TargetMerchantID != nil {
			_ = h.db.WithContext(ctx).Raw(`
				SELECT DISTINCT pt.token
				FROM push_tokens pt
				JOIN merchants m ON m.user_id = pt.user_id
				WHERE pt.is_active = true AND m.id = ?
				LIMIT 20
			`, *call.TargetMerchantID).Scan(&tokens).Error
		}
		if len(tokens) == 0 && call.TargetUserID != nil {
			_ = h.db.WithContext(ctx).Raw(`
				SELECT DISTINCT token FROM push_tokens WHERE is_active = true AND user_id = ? LIMIT 20
			`, *call.TargetUserID).Scan(&tokens).Error
		}
	case "rider":
		if call.TargetDriverID != nil {
			_ = h.db.WithContext(ctx).Raw(`
				SELECT DISTINCT pt.token
				FROM push_tokens pt
				JOIN drivers d ON d.user_id = pt.user_id
				WHERE pt.is_active = true AND d.id = ?
				LIMIT 20
			`, *call.TargetDriverID).Scan(&tokens).Error
		}
		if len(tokens) == 0 && call.TargetUserID != nil {
			_ = h.db.WithContext(ctx).Raw(`
				SELECT DISTINCT token FROM push_tokens WHERE is_active = true AND user_id = ? LIMIT 20
			`, *call.TargetUserID).Scan(&tokens).Error
		}
	case "customer":
		if call.TargetUserID != nil {
			_ = h.db.WithContext(ctx).Raw(`
				SELECT DISTINCT token FROM push_tokens WHERE is_active = true AND user_id = ? LIMIT 20
			`, *call.TargetUserID).Scan(&tokens).Error
		}
	}
	return tokens
}

func acceptLinkForCall(call CallSessionDTO) string {
	switch call.TargetType {
	case "admin":
		return fmt.Sprintf("/admin/call-center?accept_call=%s", call.ID.String())
	case "merchant":
		return fmt.Sprintf("/merchant?accept_call=%s", call.ID.String())
	case "rider":
		return fmt.Sprintf("/rider?accept_call=%s", call.ID.String())
	default:
		return fmt.Sprintf("/?accept_call=%s", call.ID.String())
	}
}

func (h *Handler) sendIncomingCallPush(call CallSessionDTO) {
	if h.pusher == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	tokens := h.collectTargetPushTokens(ctx, call)
	if len(tokens) == 0 {
		return
	}
	title := fmt.Sprintf("Incoming Call: %s", call.CallerName)
	body := call.Topic
	if call.CallerPhone != "" {
		body = fmt.Sprintf("%s · %s", call.CallerPhone, call.Topic)
	}
	orderNumber := call.OrderRef
	orderStatus := ""
	if call.OrderContext != nil {
		if call.OrderContext.OrderNumber != "" {
			orderNumber = call.OrderContext.OrderNumber
		}
		orderStatus = call.OrderContext.OrderStatus
	}
	data := map[string]string{
		"type":         "INCOMING_CALL",
		"call_id":      call.ID.String(),
		"caller_name":  call.CallerName,
		"caller_phone": call.CallerPhone,
		"caller_role":  call.CallerRole,
		"target_type":  call.TargetType,
		"room_name":    call.RoomName,
		"order_ref":    orderNumber,
		"order_status": orderStatus,
		"topic":        call.Topic,
		"link_url":     acceptLinkForCall(call),
		"click_url":    acceptLinkForCall(call),
	}
	_ = h.pusher.SendMulti(ctx, tokens, title, body, data)
}

func (h *Handler) sendCallCancelledPush(call CallSessionDTO) {
	if h.pusher == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tokens := h.collectTargetPushTokens(ctx, call)
	if len(tokens) == 0 {
		return
	}
	data := map[string]string{
		"type":    "CALL_CANCELLED",
		"call_id": call.ID.String(),
	}
	_ = h.pusher.SendMulti(ctx, tokens, "Call Ended", "The incoming call has ended", data)
}
