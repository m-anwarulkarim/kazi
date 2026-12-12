package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	aicore "github.com/kazi/delivery-platform/internal/ai"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/imageproc"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/storage"
)

type GenerateProductImageRequest struct {
	Name        string `json:"name"`
	Vertical    string `json:"vertical"`
	Description string `json:"description"`
	Brand       string `json:"brand"`
	Style       string `json:"style"`
}

func buildStudioProductImagePrompt(req GenerateProductImageRequest) string {
	bucket := normalizeVerticalBucket(req.Vertical)
	name := strings.TrimSpace(req.Name)
	brand := strings.TrimSpace(req.Brand)
	desc := strings.TrimSpace(req.Description)
	if len(desc) > 220 {
		desc = desc[:220]
	}

	subject := name
	if brand != "" && !strings.Contains(strings.ToLower(name), strings.ToLower(brand)) {
		subject = fmt.Sprintf("%s by %s", name, brand)
	}
	if desc != "" {
		subject = fmt.Sprintf("%s (%s)", subject, desc)
	}

	if bucket == "food" {
		return fmt.Sprintf(
			"Commercial editorial food photography of %s, freshly plated on a clean modern ceramic dish, "+
				"appetizing natural studio lighting, warm subtle tabletop surface, crisp focus, high resolution, "+
				"no text overlays, no watermarks, no logos, no borders.",
			subject,
		)
	}

	return fmt.Sprintf(
		"Ultra-clean commercial e-commerce studio product packshot of %s, centered on a pure white background (#FFFFFF), "+
			"soft natural contact shadow underneath, sharp studio lighting, realistic packaging/product texture, "+
			"no watermarks, no price tags, no gibberish text, no borders.",
		subject,
	)
}

// AdminGenerateProductImage handles POST /api/v1/admin/ai/generate-product-image
func (h *AIHandler) AdminGenerateProductImage(w http.ResponseWriter, r *http.Request) {
	role := strings.ToLower(strings.TrimSpace(middleware.GetUserRole(r)))
	if role != "admin" && role != "super_admin" {
		response.Error(w, http.StatusForbidden, "Admin access required")
		return
	}

	var req GenerateProductImageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if len(req.Name) < 2 {
		response.Error(w, http.StatusBadRequest, "Product name is required (at least 2 characters) to generate an image.")
		return
	}

	if h.s3 == nil {
		response.Error(w, http.StatusServiceUnavailable, "Media storage is currently unavailable. Please try again later.")
		return
	}

	var imgGen interface {
		GenerateProductImage(ctx context.Context, prompt string) ([]byte, string, error)
	}
	if h.service != nil && h.service.provider != nil {
		if g, ok := h.service.provider.(*aicore.GeminiProvider); ok && g.IsAvailable() {
			imgGen = g
		}
	}
	if imgGen == nil {
		response.Error(w, http.StatusServiceUnavailable, "AI image generation is not configured right now. Please upload a photo manually.")
		return
	}

	prompt := buildStudioProductImagePrompt(req)
	genCtx, cancel := context.WithTimeout(r.Context(), 40*time.Second)
	defer cancel()

	rawBytes, modelUsed, err := imgGen.GenerateProductImage(genCtx, prompt)
	if err != nil {
		log.Printf("[ai/generate-product-image] failed name=%q vertical=%q err=%v", req.Name, req.Vertical, err)
		response.Error(w, http.StatusBadGateway, "AI could not generate an image right now. Please try again or upload a photo manually.")
		return
	}

	preset := imageproc.PresetFor("products")
	webpRes, convErr := imageproc.ToWebP(rawBytes, preset)
	if convErr != nil {
		log.Printf("[ai/generate-product-image] webp conversion failed: %v", convErr)
		response.Error(w, http.StatusInternalServerError, "Generated image could not be processed. Please try again.")
		return
	}

	diskName := fmt.Sprintf("ai_%d_%s.webp", time.Now().UnixNano(), uuid.New().String()[:8])
	objectPath := storage.ObjectPath("products", diskName)

	fileURL, upErr := h.s3.Upload(r.Context(), objectPath, bytes.NewReader(webpRes.Data), int64(len(webpRes.Data)), imageproc.ContentTypeOut)
	if upErr != nil {
		log.Printf("[ai/generate-product-image] storage upload failed: %v", upErr)
		response.Error(w, http.StatusInternalServerError, "Could not save generated image to media storage. Please try again.")
		return
	}

	if h.service != nil {
		h.service.RecordAuditLog(r.Context(), AIAuditEntry{
			UserID:   middleware.GetUserID(r),
			UserRole: role,
			Feature:  "admin_generate_product_image",
			Model:    modelUsed,
			Prompt:   req.Name + " [" + req.Vertical + "]",
			Status:   "success",
			Note:     fileURL,
		})
	}

	response.Success(w, http.StatusCreated, "Product image generated successfully", map[string]interface{}{
		"url":        fileURL,
		"model_used": modelUsed,
		"filename":   diskName,
		"size":       len(webpRes.Data),
	})
}
