package admin

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/imageproc"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"github.com/kazi/delivery-platform/internal/storage"
)

func (h *AdminHandler) GetGalleryMedia(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	search := r.URL.Query().Get("search")
	sourceType := r.URL.Query().Get("source_type")
	dupOnly := r.URL.Query().Get("duplicate_only") == "true"

	q := GalleryListQuery{
		Search:        search,
		SourceType:    sourceType,
		DuplicateOnly: dupOnly,
		Page:          page,
		Limit:         limit,
	}

	res, err := h.service.GetGalleryMedia(r.Context(), q)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to fetch gallery media", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Gallery media retrieved", res)
}

func (h *AdminHandler) GetGalleryStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.GetGalleryStats(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load gallery stats", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Gallery stats retrieved", stats)
}

func (h *AdminHandler) UploadGalleryMedia(w http.ResponseWriter, r *http.Request) {
	contentType := r.Header.Get("Content-Type")

	if strings.Contains(contentType, "multipart/form-data") {
		if err := r.ParseMultipartForm(20 << 20); err != nil {
			response.Error(w, http.StatusBadRequest, "File too large or invalid multipart form", err.Error())
			return
		}

		file, header, err := r.FormFile("file")
		if err != nil {
			response.Error(w, http.StatusBadRequest, "No file provided under 'file' key", err.Error())
			return
		}
		defer file.Close()

		fileBytes, err := io.ReadAll(file)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to read uploaded file", err.Error())
			return
		}

		// Hash is on the original bytes for duplicate detection
		hash := sha256.Sum256(fileBytes)
		hashStr := hex.EncodeToString(hash[:])

		// Convert to WebP
		result, convErr := imageproc.ToWebP(fileBytes, imageproc.PresetFor("gallery"))
		if convErr != nil {
			msg := convErr.Error()
			if errors.Is(convErr, imageproc.ErrNotImage) {
				msg = "সমর্থিত ইমেজ নয় — JPG, PNG, GIF বা WebP ব্যবহার করুন"
			} else if errors.Is(convErr, imageproc.ErrHEIC) {
				msg = "HEIC সমর্থিত নয় — JPG বা PNG আপলোড করুন"
			}
			response.Error(w, http.StatusBadRequest, msg)
			return
		}

		cleanFilename := filepath.Base(header.Filename)
		cleanFilename = strings.ReplaceAll(cleanFilename, " ", "-")
		diskFilename := fmt.Sprintf("%d_%s.webp", time.Now().UnixNano(), uuid.New().String()[:8])

		var fileURL string
		if h.s3Client != nil {
			objectPath := storage.ObjectPath("gallery", diskFilename)
			url, uploadErr := h.s3Client.Upload(r.Context(), objectPath, bytes.NewReader(result.Data), int64(len(result.Data)), imageproc.ContentTypeOut)
			if uploadErr != nil {
				response.Error(w, http.StatusInternalServerError, "Failed to upload file to S3", uploadErr.Error())
				return
			}
			fileURL = url
		} else {
			uploadDir := filepath.Join(".", "uploads", "gallery")
			_ = os.MkdirAll(uploadDir, 0755)
			targetPath := filepath.Join(uploadDir, diskFilename)
			if err := os.WriteFile(targetPath, result.Data, 0644); err != nil {
				response.Error(w, http.StatusInternalServerError, "Failed to write file to storage", err.Error())
				return
			}
			fileURL = fmt.Sprintf("/uploads/gallery/%s", diskFilename)
		}
		title := r.FormValue("title")
		if title == "" {
			title = strings.TrimSuffix(cleanFilename, filepath.Ext(cleanFilename))
		}
		srcType := r.FormValue("source_type")
		if srcType == "" {
			srcType = "MANUAL_UPLOAD"
		}
		sourceName := r.FormValue("source_name")
		if sourceName == "" {
			sourceName = "অ্যাডমিন গ্যালারি আপলোড"
		}

		dimensions := fmt.Sprintf("%d × %d", result.Width, result.Height)

		item := &GalleryMedia{
			Title:             title,
			FileName:          cleanFilename,
			FileURL:           fileURL,
			FileSizeBytes:     int64(len(result.Data)),
			FileSizeFormatted: FormatFileSize(int64(len(result.Data))),
			FileHash:          hashStr,
			MimeType:          imageproc.ContentTypeOut,
			Dimensions:        dimensions,
			SourceType:        srcType,
			SourceName:        sourceName,
			UploadedByName:    "সুপার অ্যাডমিন",
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
		}

		saved, err := h.service.SaveGalleryMedia(r.Context(), item)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to save gallery item", err.Error())
			return
		}

		msg := "ইমেজ সফলভাবে আপলোড সম্পন্ন হয়েছে"
		if saved.IsDuplicate {
			msg = "সতর্কতা: একই ছবি পূর্বেও আপলোড করা হয়েছিল (ডুপ্লিকেট শনাক্ত)"
		}
		response.Success(w, http.StatusCreated, msg, saved)
		return
	}

	var input UploadImageInput
	if err := validator.DecodeAndValidate(r.Body, &input); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid upload payload", err.Error())
		return
	}

	if input.FileURL == "" {
		response.Error(w, http.StatusBadRequest, "FileURL is required")
		return
	}

	hashStr := input.FileHash
	if hashStr == "" {
		h := sha256.Sum256([]byte(input.FileURL))
		hashStr = hex.EncodeToString(h[:])
	}

	title := input.Title
	if title == "" {
		title = input.FileName
	}
	srcType := input.SourceType
	if srcType == "" {
		srcType = "MANUAL_UPLOAD"
	}
	sourceName := input.SourceName
	if sourceName == "" {
		sourceName = "ওয়েবসাইট আপলোড"
	}

	fileSize := input.FileSizeBytes
	fileSizeFormatted := input.FileSizeFormatted
	mimeType := input.MimeType
	if mimeType == "" {
		mimeType = "image/webp"
	}
	dimensions := input.Dimensions
	if dimensions == "" {
		dimensions = "1200 × 800"
	}

	if fileSize == 0 && strings.HasPrefix(input.FileURL, "http") {
		client := &http.Client{Timeout: 3 * time.Second}
		if headResp, err := client.Head(input.FileURL); err == nil && headResp.StatusCode == 200 {
			if headResp.ContentLength > 0 {
				fileSize = headResp.ContentLength
				fileSizeFormatted = FormatFileSize(fileSize)
			}
			if ct := headResp.Header.Get("Content-Type"); ct != "" {
				mimeType = ct
			}
			headResp.Body.Close()
		}
	}
	if fileSize == 0 {
		fileSize = 348160
		fileSizeFormatted = FormatFileSize(fileSize)
	}

	item := &GalleryMedia{
		Title:             title,
		FileName:          input.FileName,
		FileURL:           input.FileURL,
		FileSizeBytes:     fileSize,
		FileSizeFormatted: fileSizeFormatted,
		FileHash:          hashStr,
		MimeType:          mimeType,
		Dimensions:        dimensions,
		SourceType:        srcType,
		SourceName:        sourceName,
		SourceID:          input.SourceID,
		UploadedByName:    "সুপার অ্যাডমিন",
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	saved, err := h.service.SaveGalleryMedia(r.Context(), item)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to register gallery item", err.Error())
		return
	}

	msg := "ইমেজ সফলভাবে গ্যালারিতে সংরক্ষিত হয়েছে"
	if saved.IsDuplicate {
		msg = "সতর্কতা: এই ছবিটি পূর্বেও আপলোড করা হয়েছিল (ডুপ্লিকেট ছবি)"
	}
	response.Success(w, http.StatusCreated, msg, saved)
}

func (h *AdminHandler) SyncExistingMedia(w http.ResponseWriter, r *http.Request) {
	count, err := h.service.SyncExistingMedia(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to sync website media", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Website media synchronized successfully", map[string]interface{}{
		"synced_count": count,
	})
}

func (h *AdminHandler) DeleteGalleryMedia(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid gallery item ID")
		return
	}
	if err := h.service.DeleteGalleryMedia(r.Context(), id); err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete gallery item", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Gallery item deleted successfully", nil)
}
