package upload

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/storage"
)

const maxVideoUploadSize = 50 << 20 // 50 MB max for short-form reels & product videos

var videoAllowedFolders = map[string]bool{
	"reels":    true,
	"products": true,
	"ads":      true,
}

// DetectVideoMIME inspects raw magic bytes to safely validate MP4, WebM, and QuickTime MOV files.
// Returns (mimeType, extension, true) when valid, or ("", "", false) for spoofed/unsupported payloads.
func DetectVideoMIME(raw []byte) (string, string, bool) {
	if len(raw) < 12 {
		return "", "", false
	}
	// WebM / Matroska EBML header: 0x1A 0x45 0xDF 0xA3
	if raw[0] == 0x1A && raw[1] == 0x45 && raw[2] == 0xDF && raw[3] == 0xA3 {
		return "video/webm", ".webm", true
	}
	// ISO Base Media File Format (MP4 / QuickTime MOV): bytes 4..8 == "ftyp"
	if bytes.Equal(raw[4:8], []byte("ftyp")) {
		brand := string(raw[8:12])
		if brand == "qt  " {
			return "video/quicktime", ".mov", true
		}
		return "video/mp4", ".mp4", true
	}
	return "", "", false
}

// UploadVideo handles POST /api/v1/upload/video?folder=reels (up to 50MB raw video direct to S3/SeaweedFS).
func (h *UploadHandler) UploadVideo(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxVideoUploadSize+4096)
	if err := r.ParseMultipartForm(maxVideoUploadSize); err != nil {
		response.Error(w, http.StatusBadRequest, "Video file too large (max 50MB)")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Missing 'file' field in form data")
		return
	}
	defer file.Close()

	if header.Size > maxVideoUploadSize {
		response.Error(w, http.StatusBadRequest, "Video exceeds 50MB limit")
		return
	}

	folder := r.URL.Query().Get("folder")
	if folder == "" {
		folder = "reels"
	}
	if !videoAllowedFolders[folder] {
		response.Error(w, http.StatusBadRequest, fmt.Sprintf("Video upload not allowed in folder '%s'", folder))
		return
	}

	role := middleware.GetUserRole(r)
	isAdmin := role == "admin" || role == "super_admin"
	isMerchant := role == "merchant" || isAdmin
	if merchantOrAdminFolders[folder] && !isMerchant {
		response.Error(w, http.StatusForbidden, "Forbidden: merchant or admin role required to upload videos")
		return
	}

	raw, err := io.ReadAll(file)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to read video file")
		return
	}

	mimeType, ext, ok := DetectVideoMIME(raw)
	if !ok {
		response.Error(w, http.StatusBadRequest, "Unsupported video format — upload MP4, WebM, or MOV")
		return
	}

	if h.s3 == nil {
		response.Error(w, http.StatusServiceUnavailable, "Storage service unavailable")
		return
	}

	diskName := fmt.Sprintf("%d_%s%s", time.Now().UnixNano(), uuid.New().String()[:8], ext)
	objectPath := storage.ObjectPath(folder, diskName)

	fileURL, err := h.s3.Upload(r.Context(), objectPath, bytes.NewReader(raw), int64(len(raw)), mimeType)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to upload video to storage")
		return
	}

	response.Success(w, http.StatusOK, "Video uploaded successfully", map[string]interface{}{
		"url":          fileURL,
		"path":         objectPath,
		"folder":       folder,
		"size":         len(raw),
		"content_type": mimeType,
		"kind":         "video",
	})
}
