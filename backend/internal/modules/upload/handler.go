package upload

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/imageproc"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/storage"
)

const maxUploadSize = 15 << 20 // 15 MB — room for high-res phone photos; output is always a small WebP

var allowedFolders = map[string]bool{
	"avatars":       true,
	"restaurants":   true,
	"menu":          true,
	"banners":       true,
	"products":      true,
	"onboarding":    true,
	"deliveries":    true,
	"general":       true,
	"kyb":           true,
	"prescriptions": true,
	"reviews":       true,
	"support":       true,
	"verticals":     true,
	"ads":           true,
	"gallery":       true,
	"categories":    true, // cuisine / category icons and covers from the admin catalogue
}

type UploadHandler struct {
	s3 *storage.S3Client
}

func NewUploadHandler(s3 *storage.S3Client) *UploadHandler {
	return &UploadHandler{s3: s3}
}

func (h *UploadHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)
		protected.Post("/", h.Upload)
	})
}

func (h *UploadHandler) Upload(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize+512)

	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		response.Error(w, http.StatusBadRequest, "ফাইল অনেক বড় (সর্বোচ্চ 15MB) / File too large (max 15MB)")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Missing 'file' field in form data")
		return
	}
	defer file.Close()

	if header.Size > maxUploadSize {
		response.Error(w, http.StatusBadRequest, "ফাইল 15MB-এর বেশি / File exceeds 15MB limit")
		return
	}

	folder := r.URL.Query().Get("folder")
	if folder == "" {
		folder = "general"
	}
	if !allowedFolders[folder] {
		response.Error(w, http.StatusBadRequest, fmt.Sprintf("Invalid folder '%s'", folder))
		return
	}

	raw, err := io.ReadAll(file)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to read file")
		return
	}

	// ---------- convert to WebP ----------
	preset := imageproc.PresetFor(folder)
	result, convErr := imageproc.ToWebP(raw, preset)
	if convErr != nil {
		msg := convErr.Error()
		code := http.StatusBadRequest
		switch {
		case errors.Is(convErr, imageproc.ErrNotImage):
			msg = "এটি একটি সমর্থিত ইমেজ নয় — JPG, PNG, GIF বা WebP ব্যবহার করুন / Not a supported image — use JPG, PNG, GIF or WebP"
		case errors.Is(convErr, imageproc.ErrHEIC):
			msg = "HEIC/HEIF সমর্থিত নয় — JPG বা PNG আপলোড করুন / HEIC not supported — please upload JPG or PNG"
		case errors.Is(convErr, imageproc.ErrTooLarge):
			msg = "ইমেজের রেজোলিউশন অনেক বড় / Image resolution is too large"
		case errors.Is(convErr, imageproc.ErrCorrupt):
			msg = "ফাইলটি ক্ষতিগ্রস্ত বা অসম্পূর্ণ / The image file is damaged or incomplete"
			code = http.StatusUnprocessableEntity
		}
		response.Error(w, code, msg)
		return
	}

	// ---------- upload to S3 ----------
	diskName := fmt.Sprintf("%d_%s.webp", time.Now().UnixNano(), uuid.New().String()[:8])
	objectPath := storage.ObjectPath(folder, diskName)

	if h.s3 == nil {
		response.Error(w, http.StatusServiceUnavailable, "Storage service unavailable")
		return
	}

	fileURL, err := h.s3.Upload(r.Context(), objectPath, bytes.NewReader(result.Data), int64(len(result.Data)), imageproc.ContentTypeOut)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to upload file")
		return
	}

	response.Success(w, http.StatusCreated, "File uploaded successfully", map[string]interface{}{
		"url":           fileURL,
		"filename":      diskName,
		"original_name": header.Filename,
		"size":          len(result.Data),
		"original_size": len(raw),
		"content_type":  imageproc.ContentTypeOut,
		"folder":        folder,
		"width":         result.Width,
		"height":        result.Height,
		"animated":      result.Animated,
		"source_format": result.SourceFormat,
	})
}

// ImageInfoFromBytes is used by the gallery handler to get dimensions from a WebP result.
func ImageInfoFromBytes(data []byte, folder string) (w, h int, animated bool, err error) {
	preset := imageproc.PresetFor(folder)
	r, err := imageproc.ToWebP(data, preset)
	if err != nil {
		return 0, 0, false, err
	}
	return r.Width, r.Height, r.Animated, nil
}

// ConvertToWebP runs imageproc.ToWebP for a given folder preset and returns the result.
func ConvertToWebP(data []byte, folder string) (*imageproc.Result, error) {
	return imageproc.ToWebP(data, imageproc.PresetFor(folder))
}

// bilingualError returns a Bangla + English error string.
func bilingualError(bn, en string) string {
	return bn + " / " + en
}
