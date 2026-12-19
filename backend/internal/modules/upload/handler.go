package upload

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/modules/admin"
	"github.com/kazi/delivery-platform/internal/shared/imageproc"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/storage"
	"github.com/redis/go-redis/v9"
)

const maxUploadSize = 15 << 20 // 15 MB — room for high-res phone photos; output is always a small WebP

var allowedFolders = map[string]bool{
	"avatars":       true,
	"restaurants":   true,
	"stores":        true,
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
	"branding":      true,
	"categories":    true, // cuisine / category icons and covers from the admin catalogue
	"brands":        true, // brand logos from admin catalog
	"filters":       true, // storefront filter badge / sign icons (e.g. Halal, Vegan) from admin catalog
	"riders":        true, // rider avatars and documents from admin fleet
	"reels":         true, // merchant reel thumbnails/covers
	"ai-copilot":    true, // Kazi AI Copilot image attachments
	"order-chat":    true, // live order chat image attachments
	"receipts":      true, // rider combined-order receipts
	"shopforme":     true, // Shop-for-Me item photos
	"lists":         true, // Photo-to-Cart shopping lists
}

var adminOnlyFolders = map[string]bool{
	"branding":   true,
	"verticals":  true,
	"categories": true,
	"brands":     true,
	"filters":    true,
	"riders":     true,
	"gallery":    true,
}

var merchantOrAdminFolders = map[string]bool{
	"ads":         true,
	"products":    true,
	"stores":      true,
	"restaurants": true,
	"menu":        true,
	"banners":     true,
	"reels":       true,
}

type UploadHandler struct {
	s3      *storage.S3Client
	rdb     *redis.Client
	gallery interface {
		SaveGalleryMedia(context.Context, *admin.GalleryMedia) (*admin.GalleryMedia, error)
		GetGalleryMedia(context.Context, admin.GalleryListQuery) (*admin.GalleryListResponse, error)
	}
}

var galleryFolders = map[string]string{
	"products": "PRODUCT", "menu": "PRODUCT", "categories": "CATEGORY",
	"stores": "STORE", "restaurants": "STORE", "banners": "BANNER",
	"brands": "BRAND", "filters": "CATEGORY", "ads": "BANNER",
	"verticals": "BANNER", "gallery": "MANUAL_UPLOAD",
}

func (h *UploadHandler) SetGallery(gallery interface {
	SaveGalleryMedia(context.Context, *admin.GalleryMedia) (*admin.GalleryMedia, error)
	GetGalleryMedia(context.Context, admin.GalleryListQuery) (*admin.GalleryListResponse, error)
}) {
	h.gallery = gallery
}

func NewUploadHandler(s3 *storage.S3Client) *UploadHandler {
	return &UploadHandler{s3: s3}
}

func (h *UploadHandler) SetRedis(rdb *redis.Client) {
	h.rdb = rdb
}

func (h *UploadHandler) RegisterRoutes(r chi.Router, authMiddleware func(http.Handler) http.Handler) {
	r.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)
		rl := middleware.RateLimitMiddleware(h.rdb, "upload", 40, 15*time.Minute)
		protected.With(rl).Post("/", h.Upload)
		protected.With(rl).Post("/image", h.Upload)
		protected.With(rl).Post("/video", h.UploadVideo)
		protected.Get("/gallery", h.ListMyGallery)
		protected.With(rl).Post("/gallery/url", h.AddGalleryURL)
	})
}

func (h *UploadHandler) Upload(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	if userID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxVideoUploadSize+4096)

	if err := r.ParseMultipartForm(maxVideoUploadSize); err != nil {
		response.Error(w, http.StatusBadRequest, "File too large (max 50MB for video, 15MB for images)")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Missing 'file' field in form data")
		return
	}
	defer file.Close()

	folder := r.URL.Query().Get("folder")
	if folder == "" {
		folder = "general"
	}
	if !allowedFolders[folder] {
		response.Error(w, http.StatusBadRequest, fmt.Sprintf("Invalid folder '%s'", folder))
		return
	}
	role := middleware.GetUserRole(r)
	isAdmin := role == "admin" || role == "super_admin"
	isMerchant := role == "merchant" || isAdmin
	if adminOnlyFolders[folder] && !isAdmin {
		response.Error(w, http.StatusForbidden, "Forbidden: admin role required to upload to this folder")
		return
	}
	if merchantOrAdminFolders[folder] && !isMerchant {
		response.Error(w, http.StatusForbidden, "Forbidden: merchant or admin role required to upload to this folder")
		return
	}

	raw, err := io.ReadAll(file)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to read file")
		return
	}

	// Auto-route valid video files uploaded to reels/products/ads straight to S3 without WebP conversion.
	if videoAllowedFolders[folder] {
		if mimeType, ext, isVid := DetectVideoMIME(raw); isVid {
			if int64(len(raw)) > maxVideoUploadSize {
				response.Error(w, http.StatusBadRequest, "Video exceeds 50MB limit")
				return
			}
			if h.s3 == nil {
				response.Error(w, http.StatusServiceUnavailable, "Storage service unavailable")
				return
			}
			diskName := fmt.Sprintf("%d_%s%s", time.Now().UnixNano(), uuid.New().String()[:8], ext)
			objectPath := storage.ObjectPath(folder, diskName)
			fileURL, uErr := h.s3.Upload(r.Context(), objectPath, bytes.NewReader(raw), int64(len(raw)), mimeType)
			if uErr != nil {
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
			return
		}
	}

	if header.Size > maxUploadSize {
		response.Error(w, http.StatusBadRequest, "File exceeds 15MB limit")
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
			msg = "Not a supported image — use JPG, PNG, GIF or WebP"
		case errors.Is(convErr, imageproc.ErrHEIC):
			msg = "HEIC not supported — please upload JPG or PNG"
		case errors.Is(convErr, imageproc.ErrTooLarge):
			msg = "Image resolution is too large"
		case errors.Is(convErr, imageproc.ErrCorrupt):
			msg = "The image file is damaged or incomplete"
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
	if h.gallery != nil {
		if sourceType, ok := galleryFolders[folder]; ok {
			hash := sha256.Sum256(raw)
			fileName := filepath.Base(header.Filename)
			if len(fileName) > 255 {
				fileName = fileName[:255]
			}
			title := strings.TrimSuffix(fileName, filepath.Ext(fileName))
			if len(title) > 200 {
				title = title[:200]
			}
			item := &admin.GalleryMedia{
				Title:    title,
				FileName: fileName, FileURL: fileURL,
				FileSizeBytes:     int64(len(result.Data)),
				FileSizeFormatted: admin.FormatFileSize(int64(len(result.Data))),
				FileHash:          hex.EncodeToString(hash[:]), MimeType: imageproc.ContentTypeOut,
				Dimensions: fmt.Sprintf("%d × %d", result.Width, result.Height),
				SourceType: sourceType, SourceName: folder,
				UploadedByID: &userID, UploadedByName: role,
			}
			if _, galleryErr := h.gallery.SaveGalleryMedia(r.Context(), item); galleryErr != nil {
				fmt.Printf("gallery indexing failed for %s: %v\n", objectPath, galleryErr)
			}
		}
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

func (h *UploadHandler) ListMyGallery(w http.ResponseWriter, r *http.Request) {
	role := middleware.GetUserRole(r)
	if role != "merchant" && role != "admin" && role != "super_admin" {
		response.Error(w, http.StatusForbidden, "Merchant or admin access required")
		return
	}
	if h.gallery == nil {
		response.Error(w, http.StatusServiceUnavailable, "Gallery unavailable")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	query := admin.GalleryListQuery{Search: r.URL.Query().Get("search"), Limit: limit, Page: page}
	if role == "merchant" {
		userID := middleware.GetUserID(r)
		query.MerchantUserID = &userID
	}
	items, err := h.gallery.GetGalleryMedia(r.Context(), query)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load gallery")
		return
	}
	response.Success(w, http.StatusOK, "Gallery retrieved", items)
}

func (h *UploadHandler) AddGalleryURL(w http.ResponseWriter, r *http.Request) {
	role := middleware.GetUserRole(r)
	if role != "merchant" && role != "admin" && role != "super_admin" {
		response.Error(w, http.StatusForbidden, "Merchant or admin access required")
		return
	}
	if h.gallery == nil {
		response.Error(w, http.StatusServiceUnavailable, "Gallery unavailable")
		return
	}
	var input struct {
		URL        string `json:"url"`
		Title      string `json:"title"`
		SourceType string `json:"source_type"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid image URL")
		return
	}
	parsed, err := url.Parse(input.URL)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		response.Error(w, http.StatusBadRequest, "A public HTTP(S) image URL is required")
		return
	}
	userID := middleware.GetUserID(r)
	hash := sha256.Sum256([]byte(input.URL))
	title := strings.TrimSpace(input.Title)
	if title == "" {
		title = filepath.Base(parsed.Path)
	}
	if title == "" || title == "." || title == "/" {
		title = "Web image"
	}
	if len(title) > 200 {
		title = title[:200]
	}
	sourceType := "PRODUCT"
	if input.SourceType == "CATEGORY" {
		sourceType = "CATEGORY"
	}
	item := &admin.GalleryMedia{Title: title, FileName: title, FileURL: input.URL,
		FileHash: hex.EncodeToString(hash[:]), MimeType: "image/webp", SourceType: sourceType,
		SourceName: "URL upload", UploadedByID: &userID, UploadedByName: role}
	saved, err := h.gallery.SaveGalleryMedia(r.Context(), item)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to save gallery image")
		return
	}
	response.Success(w, http.StatusCreated, "Image added to gallery", saved)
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
