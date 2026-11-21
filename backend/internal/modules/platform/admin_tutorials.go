package platform

import (
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// ExtractYouTubeID extracts video ID from various YouTube URL formats.
func ExtractYouTubeID(rawURL string) string {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return ""
	}

	// Short URL: youtu.be/<id>
	reShort := regexp.MustCompile(`youtu\.be\/([a-zA-Z0-9_-]{11})`)
	if match := reShort.FindStringSubmatch(rawURL); len(match) > 1 {
		return match[1]
	}

	// Embed/v/shorts: youtube.com/(embed|v|shorts)/<id>
	reEmbed := regexp.MustCompile(`youtube\.com\/(?:embed|v|shorts)\/([a-zA-Z0-9_-]{11})`)
	if match := reEmbed.FindStringSubmatch(rawURL); len(match) > 1 {
		return match[1]
	}

	// Standard watch: youtube.com/watch?v=<id>
	if u, err := url.Parse(rawURL); err == nil {
		if vid := u.Query().Get("v"); vid != "" && len(vid) == 11 {
			return vid
		}
	}

	// Direct 11-char ID
	if len(rawURL) == 11 && !strings.Contains(rawURL, "/") {
		return rawURL
	}

	return ""
}

type TutorialStats struct {
	TotalVideos    int64 `json:"total_videos"`
	MerchantVideos int64 `json:"merchant_videos"`
	RiderVideos    int64 `json:"rider_videos"`
	ActiveVideos   int64 `json:"active_videos"`
	TotalViews     int64 `json:"total_views"`
}

type AdminTutorialOverviewResponse struct {
	Stats     TutorialStats     `json:"stats"`
	Tutorials []models.Tutorial `json:"tutorials"`
}

type TutorialPayload struct {
	Title           string            `json:"title"`
	TitleBn         *string           `json:"title_bn,omitempty"`
	Description     *string           `json:"description,omitempty"`
	DescriptionBn   *string           `json:"description_bn,omitempty"`
	VideoSource     string            `json:"video_source"`
	VideoURL        string            `json:"video_url"`
	VideoID         *string           `json:"video_id,omitempty"`
	ThumbnailURL    *string           `json:"thumbnail_url,omitempty"`
	DurationSeconds int               `json:"duration_seconds"`
	Audience        string            `json:"audience"` // merchant, rider, all
	Category        string            `json:"category"` // onboarding, operations, finance, safety, features
	Tags            models.StringArr  `json:"tags,omitempty"`
	ActionLabel     *string           `json:"action_label,omitempty"`
	ActionLabelBn   *string           `json:"action_label_bn,omitempty"`
	ActionURL       *string           `json:"action_url,omitempty"`
	KeyTakeaways    models.StringArr  `json:"key_takeaways,omitempty"`
	KeyTakeawaysBn  models.StringArr  `json:"key_takeaways_bn,omitempty"`
	SortOrder       int               `json:"sort_order"`
	IsFeatured      bool              `json:"is_featured"`
	IsActive        *bool             `json:"is_active,omitempty"`
}

// AdminGetTutorials lists tutorials with KPI stats for admin dashboard
func (h *Handler) AdminGetTutorials(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()

	audience := strings.TrimSpace(q.Get("audience"))
	category := strings.TrimSpace(q.Get("category"))
	status := strings.TrimSpace(q.Get("status"))
	search := strings.TrimSpace(q.Get("search"))

	// 1. Calculate Stats
	var stats TutorialStats
	h.db.WithContext(ctx).Model(&models.Tutorial{}).Count(&stats.TotalVideos)
	h.db.WithContext(ctx).Model(&models.Tutorial{}).Where("audience = ? OR audience = 'all'", "merchant").Count(&stats.MerchantVideos)
	h.db.WithContext(ctx).Model(&models.Tutorial{}).Where("audience = ? OR audience = 'all'", "rider").Count(&stats.RiderVideos)
	h.db.WithContext(ctx).Model(&models.Tutorial{}).Where("is_active = true").Count(&stats.ActiveVideos)
	
	type ViewSum struct {
		TotalViews int64 `gorm:"column:total_views"`
	}
	var viewRes ViewSum
	h.db.WithContext(ctx).Model(&models.Tutorial{}).Select("COALESCE(SUM(views_count), 0) AS total_views").Scan(&viewRes)
	stats.TotalViews = viewRes.TotalViews

	// 2. Query Tutorials List
	query := h.db.WithContext(ctx).Model(&models.Tutorial{})

	if audience != "" && audience != "all" {
		query = query.Where("audience = ? OR audience = 'all'", audience)
	}
	if category != "" && category != "all" {
		query = query.Where("category = ?", category)
	}
	if status == "active" {
		query = query.Where("is_active = true")
	} else if status == "inactive" {
		query = query.Where("is_active = false")
	}
	if search != "" {
		like := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(title) LIKE ? OR LOWER(title_bn) LIKE ? OR LOWER(category) LIKE ?", like, like, like)
	}

	var tutorials []models.Tutorial
	if err := query.Order("sort_order ASC, created_at DESC").Find(&tutorials).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load tutorials: "+err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Tutorials loaded", AdminTutorialOverviewResponse{
		Stats:     stats,
		Tutorials: tutorials,
	})
}

// AdminCreateTutorial creates a new tutorial
func (h *Handler) AdminCreateTutorial(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var payload TutorialPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	if strings.TrimSpace(payload.Title) == "" {
		response.Error(w, http.StatusBadRequest, "Title is required")
		return
	}
	if strings.TrimSpace(payload.VideoURL) == "" {
		response.Error(w, http.StatusBadRequest, "Video URL is required")
		return
	}

	source := strings.ToLower(strings.TrimSpace(payload.VideoSource))
	if source == "" {
		source = "youtube"
	}

	videoID := ""
	if payload.VideoID != nil && strings.TrimSpace(*payload.VideoID) != "" {
		videoID = strings.TrimSpace(*payload.VideoID)
	} else if source == "youtube" {
		videoID = ExtractYouTubeID(payload.VideoURL)
	}

	thumbURL := ""
	if payload.ThumbnailURL != nil && strings.TrimSpace(*payload.ThumbnailURL) != "" {
		thumbURL = strings.TrimSpace(*payload.ThumbnailURL)
	} else if videoID != "" && source == "youtube" {
		thumbURL = "https://img.youtube.com/vi/" + videoID + "/hqdefault.jpg"
	}

	audience := strings.ToLower(strings.TrimSpace(payload.Audience))
	if audience != "merchant" && audience != "rider" && audience != "all" {
		audience = "merchant"
	}

	category := strings.ToLower(strings.TrimSpace(payload.Category))
	if category == "" {
		category = "general"
	}

	isActive := true
	if payload.IsActive != nil {
		isActive = *payload.IsActive
	}

	tutorial := models.Tutorial{
		Title:           strings.TrimSpace(payload.Title),
		TitleBn:         payload.TitleBn,
		Description:     payload.Description,
		DescriptionBn:   payload.DescriptionBn,
		VideoSource:     source,
		VideoURL:        strings.TrimSpace(payload.VideoURL),
		VideoID:         &videoID,
		ThumbnailURL:    &thumbURL,
		DurationSeconds: payload.DurationSeconds,
		Audience:        audience,
		Category:        category,
		Tags:            payload.Tags,
		ActionLabel:     payload.ActionLabel,
		ActionLabelBn:   payload.ActionLabelBn,
		ActionURL:       payload.ActionURL,
		KeyTakeaways:    payload.KeyTakeaways,
		KeyTakeawaysBn:  payload.KeyTakeawaysBn,
		SortOrder:       payload.SortOrder,
		IsFeatured:      payload.IsFeatured,
		IsActive:        isActive,
		ViewsCount:      0,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := h.db.WithContext(ctx).Create(&tutorial).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create tutorial: "+err.Error())
		return
	}

	response.Success(w, http.StatusCreated, "Tutorial created successfully", tutorial)
}

// AdminUpdateTutorial updates an existing tutorial
func (h *Handler) AdminUpdateTutorial(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid tutorial ID")
		return
	}

	var existing models.Tutorial
	if err := h.db.WithContext(ctx).First(&existing, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			response.Error(w, http.StatusNotFound, "Tutorial not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Database error: "+err.Error())
		return
	}

	var payload TutorialPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	if strings.TrimSpace(payload.Title) != "" {
		existing.Title = strings.TrimSpace(payload.Title)
	}
	if payload.TitleBn != nil {
		existing.TitleBn = payload.TitleBn
	}
	if payload.Description != nil {
		existing.Description = payload.Description
	}
	if payload.DescriptionBn != nil {
		existing.DescriptionBn = payload.DescriptionBn
	}
	if strings.TrimSpace(payload.VideoURL) != "" {
		existing.VideoURL = strings.TrimSpace(payload.VideoURL)
	}
	if strings.TrimSpace(payload.VideoSource) != "" {
		existing.VideoSource = strings.ToLower(strings.TrimSpace(payload.VideoSource))
	}

	if payload.VideoID != nil && strings.TrimSpace(*payload.VideoID) != "" {
		vid := strings.TrimSpace(*payload.VideoID)
		existing.VideoID = &vid
	} else if existing.VideoSource == "youtube" && existing.VideoURL != "" {
		vid := ExtractYouTubeID(existing.VideoURL)
		existing.VideoID = &vid
	}

	if payload.ThumbnailURL != nil && strings.TrimSpace(*payload.ThumbnailURL) != "" {
		thumb := strings.TrimSpace(*payload.ThumbnailURL)
		existing.ThumbnailURL = &thumb
	} else if existing.VideoID != nil && *existing.VideoID != "" && existing.VideoSource == "youtube" {
		thumb := "https://img.youtube.com/vi/" + *existing.VideoID + "/hqdefault.jpg"
		existing.ThumbnailURL = &thumb
	}

	if payload.DurationSeconds >= 0 {
		existing.DurationSeconds = payload.DurationSeconds
	}
	if strings.TrimSpace(payload.Audience) != "" {
		existing.Audience = strings.ToLower(strings.TrimSpace(payload.Audience))
	}
	if strings.TrimSpace(payload.Category) != "" {
		existing.Category = strings.ToLower(strings.TrimSpace(payload.Category))
	}
	if payload.Tags != nil {
		existing.Tags = payload.Tags
	}
	if payload.ActionLabel != nil {
		existing.ActionLabel = payload.ActionLabel
	}
	if payload.ActionLabelBn != nil {
		existing.ActionLabelBn = payload.ActionLabelBn
	}
	if payload.ActionURL != nil {
		existing.ActionURL = payload.ActionURL
	}
	if payload.KeyTakeaways != nil {
		existing.KeyTakeaways = payload.KeyTakeaways
	}
	if payload.KeyTakeawaysBn != nil {
		existing.KeyTakeawaysBn = payload.KeyTakeawaysBn
	}
	existing.SortOrder = payload.SortOrder
	existing.IsFeatured = payload.IsFeatured
	if payload.IsActive != nil {
		existing.IsActive = *payload.IsActive
	}
	existing.UpdatedAt = time.Now()

	if err := h.db.WithContext(ctx).Save(&existing).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update tutorial: "+err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Tutorial updated successfully", existing)
}

// AdminToggleTutorial toggles the active state of a tutorial
func (h *Handler) AdminToggleTutorial(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid tutorial ID")
		return
	}

	var tutorial models.Tutorial
	if err := h.db.WithContext(ctx).First(&tutorial, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			response.Error(w, http.StatusNotFound, "Tutorial not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Database error: "+err.Error())
		return
	}

	tutorial.IsActive = !tutorial.IsActive
	tutorial.UpdatedAt = time.Now()

	if err := h.db.WithContext(ctx).Model(&tutorial).Update("is_active", tutorial.IsActive).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to toggle tutorial: "+err.Error())
		return
	}

	response.Success(w, http.StatusOK, "Tutorial status updated", map[string]interface{}{
		"id":        tutorial.ID,
		"is_active": tutorial.IsActive,
	})
}

// AdminDeleteTutorial deletes a tutorial
func (h *Handler) AdminDeleteTutorial(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid tutorial ID")
		return
	}

	res := h.db.WithContext(ctx).Delete(&models.Tutorial{}, "id = ?", id)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete tutorial: "+res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Tutorial not found")
		return
	}

	response.Success(w, http.StatusOK, "Tutorial deleted successfully", map[string]interface{}{
		"id": id,
	})
}

// RegisterTutorialRoutes registers public/partner routes for viewing tutorials
func (h *Handler) RegisterTutorialRoutes(r chi.Router) {
	r.Get("/", h.GetPublicTutorials)
	r.Post("/{id}/view", h.IncrementTutorialView)
}

// GetPublicTutorials returns active tutorials for merchant or rider portals
func (h *Handler) GetPublicTutorials(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()

	audience := strings.ToLower(strings.TrimSpace(q.Get("audience")))
	category := strings.ToLower(strings.TrimSpace(q.Get("category")))
	search := strings.TrimSpace(q.Get("search"))

	query := h.db.WithContext(ctx).Model(&models.Tutorial{}).Where("is_active = true")

	if audience == "merchant" {
		query = query.Where("audience IN ('merchant', 'all')")
	} else if audience == "rider" {
		query = query.Where("audience IN ('rider', 'all')")
	} else if audience != "" && audience != "all" {
		query = query.Where("audience = ? OR audience = 'all'", audience)
	}

	if category != "" && category != "all" {
		query = query.Where("category = ?", category)
	}

	if search != "" {
		like := "%" + strings.ToLower(search) + "%"
		query = query.Where("LOWER(title) LIKE ? OR LOWER(title_bn) LIKE ? OR LOWER(description) LIKE ? OR LOWER(description_bn) LIKE ?", like, like, like, like)
	}

	var tutorials []models.Tutorial
	if err := query.Order("is_featured DESC, sort_order ASC, created_at DESC").Find(&tutorials).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to load tutorials: "+err.Error())
		return
	}

	// Distinct categories for active audience
	var distinctCategories []string
	catQuery := h.db.WithContext(ctx).Model(&models.Tutorial{}).Where("is_active = true")
	if audience == "merchant" {
		catQuery = catQuery.Where("audience IN ('merchant', 'all')")
	} else if audience == "rider" {
		catQuery = catQuery.Where("audience IN ('rider', 'all')")
	}
	catQuery.Distinct("category").Pluck("category", &distinctCategories)

	response.Success(w, http.StatusOK, "Tutorials fetched", map[string]interface{}{
		"tutorials":  tutorials,
		"categories": distinctCategories,
	})
}

// IncrementTutorialView increments the view count for a tutorial
func (h *Handler) IncrementTutorialView(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid tutorial ID")
		return
	}

	res := h.db.WithContext(ctx).Model(&models.Tutorial{}).
		Where("id = ?", id).
		UpdateColumn("views_count", gorm.Expr("views_count + 1"))

	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to increment view: "+res.Error.Error())
		return
	}

	response.Success(w, http.StatusOK, "View incremented", map[string]interface{}{
		"id": id,
	})
}
