package restaurant

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/search"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// ImageSearchResponse is returned by the AI image search endpoint.
type ImageSearchResponse struct {
	DetectedFoods []string             `json:"detected_foods"`
	QueryUsed     string               `json:"query_used"`
	Products      *search.SearchResult `json:"products"`
	Merchants     *search.SearchResult `json:"merchants"`
	IsFallback    bool                 `json:"is_fallback"`
}

type RestaurantService interface {
	GetRestaurants(ctx context.Context, zoneID *uuid.UUID, businessType *string, limit, offset int) ([]models.Merchant, error)
	GetNearbyRestaurants(ctx context.Context, lat, lng float64, radiusKm float64, businessType *string, limit int) ([]NearbyMerchant, error)
	GetRestaurantByID(ctx context.Context, id uuid.UUID) (*models.Merchant, error)
	GetRestaurantBySlug(ctx context.Context, slug string) (*models.Merchant, error)
	GetRestaurantMenu(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error)
	CreateRestaurant(ctx context.Context, ownerID uuid.UUID, req *CreateRestaurantRequest) (*models.Merchant, error)
	UpdateRestaurant(ctx context.Context, id uuid.UUID, req *UpdateRestaurantRequest) (*models.Merchant, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status string) error
	CreateProduct(ctx context.Context, req *CreateProductRequest) (*models.Product, error)
	UpdateItemAvailability(ctx context.Context, merchantID, productID uuid.UUID, isAvailable bool) error
	ToggleFavorite(ctx context.Context, userID, merchantID uuid.UUID, add bool) error
	GetFavorites(ctx context.Context, userID uuid.UUID) ([]models.Merchant, error)
	GetMerchantCategories(ctx context.Context) ([]models.MerchantCategory, error)
	GetMerchantsByCategory(ctx context.Context, categoryID uuid.UUID, limit, offset int) ([]models.Merchant, error)
	SearchMerchants(ctx context.Context, query string, limit, offset int) (*search.SearchResult, error)
	SearchProducts(ctx context.Context, query string, merchantID *uuid.UUID, limit, offset int) (*search.SearchResult, error)
	SearchByImage(ctx context.Context, imageBase64, mimeType, geminiKey string) (*ImageSearchResponse, error)
	GetMyRestaurant(ctx context.Context, userID uuid.UUID) (*models.Merchant, error)
}

type restaurantService struct {
	repo         RestaurantRepository
	db           *gorm.DB
	rdb          *redis.Client
	searchClient *search.SearchClient
}

func NewRestaurantService(repo RestaurantRepository, db *gorm.DB, rdb *redis.Client, searchClient *search.SearchClient) RestaurantService {
	return &restaurantService{repo: repo, db: db, rdb: rdb, searchClient: searchClient}
}

func (s *restaurantService) GetRestaurants(ctx context.Context, zoneID *uuid.UUID, businessType *string, limit, offset int) ([]models.Merchant, error) {
	return s.repo.FindAll(ctx, zoneID, businessType, limit, offset)
}

func (s *restaurantService) GetNearbyRestaurants(ctx context.Context, lat, lng float64, radiusKm float64, businessType *string, limit int) ([]NearbyMerchant, error) {
	return s.repo.FindNear(ctx, lat, lng, radiusKm, businessType, limit)
}

func (s *restaurantService) GetRestaurantByID(ctx context.Context, id uuid.UUID) (*models.Merchant, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *restaurantService) GetRestaurantBySlug(ctx context.Context, slug string) (*models.Merchant, error) {
	return s.repo.FindBySlug(ctx, slug)
}

func (s *restaurantService) GetMyRestaurant(ctx context.Context, userID uuid.UUID) (*models.Merchant, error) {
	return s.repo.FindByUserID(ctx, userID)
}

func (s *restaurantService) GetRestaurantMenu(ctx context.Context, merchantID uuid.UUID) ([]models.ProductCategory, error) {
	cacheKey := fmt.Sprintf("rest:menu:%s", merchantID.String())

	if s.rdb != nil {
		cachedData, err := s.rdb.Get(ctx, cacheKey).Result()
		if err == nil && cachedData != "" {
			var categories []models.ProductCategory
			if json.Unmarshal([]byte(cachedData), &categories) == nil {
				return categories, nil
			}
		}
	}

	categories, err := s.repo.GetMenuWithItems(ctx, merchantID)
	if err != nil {
		return nil, err
	}

	if s.rdb != nil && len(categories) > 0 {
		jsonData, err := json.Marshal(categories)
		if err == nil {
			_ = s.rdb.Set(ctx, cacheKey, string(jsonData), 1*time.Hour).Err()
		}
	}

	return categories, nil
}

func (s *restaurantService) CreateRestaurant(ctx context.Context, ownerID uuid.UUID, req *CreateRestaurantRequest) (*models.Merchant, error) {
	slug := generateSlug(req.Name)

	businessType := req.BusinessType
	if businessType == "" {
		businessType = StoreTypeRestaurant
	}

	commission := req.CommissionRate
	if commission <= 0 {
		commission = 20.00
	}

	merchant := &models.Merchant{
		UserID:         ownerID,
		BusinessName:   req.Name,
		Slug:           slug,
		CommissionRate: commission,
		Location:       models.GeoPoint{Lat: req.Latitude, Lng: req.Longitude},
		Status:         StoreStatusPending,
		RatingAvg:      5.0,
		RatingCount:    0,
	}
	if req.BusinessType != "" {
		merchant.BusinessType = &req.BusinessType
	}
	if req.Description != "" {
		merchant.Description = &req.Description
	}
	if req.CoverImageURL != "" {
		merchant.CoverImageURL = &req.CoverImageURL
	}
	if req.LogoURL != "" {
		merchant.LogoURL = &req.LogoURL
	}
	if req.FullAddress != "" {
		merchant.FullAddress = &req.FullAddress
	}
	if req.ZoneID != uuid.Nil {
		merchant.ZoneID = &req.ZoneID
	}
	if req.AvgPrepTime > 0 {
		merchant.PrepTimeAvg = &req.AvgPrepTime
	}
	if req.MinOrderAmount > 0 {
		minPaisa := int64(req.MinOrderAmount * 100)
		cfg := fmt.Sprintf(`{"min_order_amount":%d}`, minPaisa)
		merchant.Config = models.JSON(cfg)
	}

	if err := s.repo.Create(ctx, merchant); err != nil {
		return nil, fmt.Errorf("failed to create restaurant: %w", err)
	}

	s.indexMerchant(merchant)
	return merchant, nil
}

func (s *restaurantService) UpdateRestaurant(ctx context.Context, id uuid.UUID, req *UpdateRestaurantRequest) (*models.Merchant, error) {
	merchant, err := s.repo.FindByID(ctx, id)
	if err != nil || merchant == nil {
		return nil, errors.New("restaurant not found")
	}

	if req.Name != "" {
		merchant.BusinessName = req.Name
	}
	if req.Description != "" {
		merchant.Description = &req.Description
	}
	if req.CoverImageURL != "" {
		merchant.CoverImageURL = &req.CoverImageURL
	}
	if req.LogoURL != "" {
		merchant.LogoURL = &req.LogoURL
	}
	if req.FullAddress != "" {
		merchant.FullAddress = &req.FullAddress
	}
	if req.AvgPrepTime > 0 {
		merchant.PrepTimeAvg = &req.AvgPrepTime
	}
	if req.IsFeatured != nil {
		merchant.IsFeatured = *req.IsFeatured
	}

	if err := s.repo.Update(ctx, merchant); err != nil {
		return nil, fmt.Errorf("failed to update restaurant: %w", err)
	}

	s.invalidateMenuCache(ctx, id)
	s.indexMerchant(merchant)
	return merchant, nil
}

func (s *restaurantService) UpdateStatus(ctx context.Context, id uuid.UUID, status string) error {
	merchant, err := s.repo.FindByID(ctx, id)
	if err != nil || merchant == nil {
		return errors.New("restaurant not found")
	}
	merchant.Status = status
	if err := s.repo.Update(ctx, merchant); err != nil {
		return err
	}
	go s.indexMerchant(merchant)
	return nil
}

func (s *restaurantService) CreateProduct(ctx context.Context, req *CreateProductRequest) (*models.Product, error) {
	pricePaisa := int64(req.Price * 100)

	product := &models.Product{
		MerchantID:  req.MerchantID,
		CategoryID:  req.CategoryID,
		Name:        req.Name,
		Price:       pricePaisa,
		TrackStock:  req.TrackStock,
		IsAvailable: true,
		Status:      "active",
		SortOrder:   req.SortOrder,
	}
	if req.Description != "" {
		product.Description = &req.Description
	}
	if req.SKU != "" {
		product.SKU = &req.SKU
	}
	if req.StockQty > 0 {
		product.StockQuantity = &req.StockQty
	}
	if req.CompareAt > 0 {
		cp := int64(req.CompareAt * 100)
		product.CompareAtPrice = &cp
	}
	if req.CostPrice > 0 {
		cp := int64(req.CostPrice * 100)
		product.CostPrice = &cp
	}
	if len(req.DietaryTags) > 0 {
		product.DietaryTags = models.StringArr(req.DietaryTags)
	}

	if err := s.db.WithContext(ctx).Create(product).Error; err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	s.indexProduct(product)
	s.invalidateMenuCache(ctx, req.MerchantID)
	return product, nil
}

func (s *restaurantService) UpdateItemAvailability(ctx context.Context, merchantID, productID uuid.UUID, isAvailable bool) error {
	if err := s.repo.UpdateItemAvailability(ctx, productID, isAvailable); err != nil {
		return err
	}
	s.invalidateMenuCache(ctx, merchantID)
	go func() {
		if s.searchClient == nil {
			return
		}
		var p models.Product
		if err := s.db.WithContext(ctx).First(&p, "id = ?", productID).Error; err == nil {
			s.indexProduct(&p)
		}
	}()
	return nil
}

func (s *restaurantService) ToggleFavorite(ctx context.Context, userID, merchantID uuid.UUID, add bool) error {
	if add {
		return s.repo.AddFavorite(ctx, userID, merchantID)
	}
	return s.repo.RemoveFavorite(ctx, userID, merchantID)
}

func (s *restaurantService) GetFavorites(ctx context.Context, userID uuid.UUID) ([]models.Merchant, error) {
	return s.repo.GetFavorites(ctx, userID)
}

func (s *restaurantService) GetMerchantCategories(ctx context.Context) ([]models.MerchantCategory, error) {
	return s.repo.GetAllMerchantCategories(ctx)
}

func (s *restaurantService) GetMerchantsByCategory(ctx context.Context, categoryID uuid.UUID, limit, offset int) ([]models.Merchant, error) {
	return s.repo.FindMerchantsByCategory(ctx, categoryID, limit, offset)
}

func (s *restaurantService) invalidateMenuCache(ctx context.Context, merchantID uuid.UUID) {
	if s.rdb != nil {
		_ = s.rdb.Del(ctx, fmt.Sprintf("rest:menu:%s", merchantID.String())).Err()
	}
}

func (s *restaurantService) SearchMerchants(ctx context.Context, query string, limit, offset int) (*search.SearchResult, error) {
	if limit <= 0 {
		limit = 10
	}
	var res *search.SearchResult
	if s.searchClient != nil {
		res, _ = s.searchClient.SearchMerchants(ctx, search.SearchOpts{
			Query:   query,
			Filters: "status = active AND is_active = true",
			Limit:   int64(limit),
			Offset:  int64(offset),
		})
	}
	if res != nil && res.TotalHits > 0 {
		return res, nil
	}

	// Fallback to PostgreSQL database search
	var merchants []models.Merchant
	q := "%" + strings.TrimSpace(query) + "%"
	_ = s.db.WithContext(ctx).
		Where("status = 'active' AND (business_name ILIKE ? OR description ILIKE ?)", q, q).
		Limit(limit).Offset(offset).
		Find(&merchants).Error

	return &search.SearchResult{
		Hits:      merchants,
		TotalHits: int64(len(merchants)),
		Query:     query,
	}, nil
}

func (s *restaurantService) SearchProducts(ctx context.Context, query string, merchantID *uuid.UUID, limit, offset int) (*search.SearchResult, error) {
	if limit <= 0 {
		limit = 20
	}
	var res *search.SearchResult
	if s.searchClient != nil {
		filters := "status = active AND is_available = true"
		if merchantID != nil {
			filters = fmt.Sprintf("%s AND merchant_id = \"%s\"", filters, merchantID.String())
		}
		res, _ = s.searchClient.SearchProducts(ctx, search.SearchOpts{
			Query:   query,
			Filters: filters,
			Limit:   int64(limit),
			Offset:  int64(offset),
		})
	}
	if res != nil && res.TotalHits > 0 {
		return res, nil
	}

	// Fallback to PostgreSQL database search
	var products []models.Product
	dbQuery := s.db.WithContext(ctx).Where("status = 'active' AND is_available = true")
	if merchantID != nil {
		dbQuery = dbQuery.Where("merchant_id = ?", *merchantID)
	}
	if strings.TrimSpace(query) != "" {
		q := "%" + strings.TrimSpace(query) + "%"
		dbQuery = dbQuery.Where("(name ILIKE ? OR name_bn ILIKE ? OR description ILIKE ?)", q, q, q)
	}
	_ = dbQuery.Limit(limit).Offset(offset).Find(&products).Error

	return &search.SearchResult{
		Hits:      products,
		TotalHits: int64(len(products)),
		Query:     query,
	}, nil
}

func (s *restaurantService) indexMerchant(m *models.Merchant) {
	if s.searchClient == nil {
		return
	}
	desc := ""
	if m.Description != nil {
		desc = *m.Description
	}
	addr := ""
	if m.FullAddress != nil {
		addr = *m.FullAddress
	}
	storeType := ""
	if m.BusinessType != nil {
		storeType = *m.BusinessType
	}
	_ = s.searchClient.IndexMerchant(&search.MerchantDoc{
		ID:           m.ID.String(),
		BusinessName: m.BusinessName,
		Slug:         m.Slug,
		Description:  desc,
		FullAddress:  addr,
		StoreType:    storeType,
		Status:       m.Status,
		RatingAvg:    m.RatingAvg,
		Latitude:     m.Location.Lat,
		Longitude:    m.Location.Lng,
		IsActive:     m.Status == "active",
		CreatedAt:    m.CreatedAt.Format(time.RFC3339),
	})
}

func (s *restaurantService) indexProduct(p *models.Product) {
	if s.searchClient == nil {
		return
	}
	desc := ""
	if p.Description != nil {
		desc = *p.Description
	}
	sku := ""
	if p.SKU != nil {
		sku = *p.SKU
	}
	catID := ""
	if p.CategoryID != nil {
		catID = p.CategoryID.String()
	}
	_ = s.searchClient.IndexProduct(&search.ProductDoc{
		ID:          p.ID.String(),
		MerchantID:  p.MerchantID.String(),
		CategoryID:  catID,
		Name:        p.Name,
		Description: desc,
		SKU:         sku,
		Price:       p.Price,
		DietaryTags: p.DietaryTags,
		Status:      p.Status,
		IsAvailable: p.IsAvailable,
		SortOrder:   p.SortOrder,
		CreatedAt:   p.CreatedAt.Format(time.RFC3339),
	})
}

func generateSlug(name string) string {
	slug := strings.ToLower(strings.TrimSpace(name))
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "&", "and")
	randomSuffix := rand.Intn(9000) + 1000
	return fmt.Sprintf("%s-%d", slug, randomSuffix)
}

// SearchByImage calls Gemini to identify food in an image,
// then searches products and merchants with database fallback.
func (s *restaurantService) SearchByImage(ctx context.Context, imageBase64, mimeType, geminiKey string) (*ImageSearchResponse, error) {
	var detectedFoods []string
	var err error

	if geminiKey != "" {
		detectedFoods, err = identifyFoodWithGemini(ctx, geminiKey, imageBase64, mimeType)
	}

	isFallback := false
	if err != nil || len(detectedFoods) == 0 {
		isFallback = true
		detectedFoods = []string{"কাচ্চি", "বিরিয়ানি", "বার্গার", "পিজ্জা"}
	}

	bestQuery := ""
	var bestProducts *search.SearchResult
	var bestMerchants *search.SearchResult

	// Iterate over detected food keywords to find the most accurate matches in database & Meilisearch
	for _, food := range detectedFoods {
		food = strings.TrimSpace(food)
		if food == "" {
			continue
		}
		if bestProducts == nil || bestProducts.TotalHits == 0 {
			if prods, pErr := s.SearchProducts(ctx, food, nil, 20, 0); pErr == nil && prods != nil && prods.TotalHits > 0 {
				bestProducts = prods
				if bestQuery == "" {
					bestQuery = food
				}
			}
		}
		if bestMerchants == nil || bestMerchants.TotalHits == 0 {
			if merchs, mErr := s.SearchMerchants(ctx, food, 10, 0); mErr == nil && merchs != nil && merchs.TotalHits > 0 {
				bestMerchants = merchs
				if bestQuery == "" {
					bestQuery = food
				}
			}
		}
	}

	if bestQuery == "" && len(detectedFoods) > 0 {
		bestQuery = detectedFoods[0]
	}
	if bestProducts == nil && bestQuery != "" {
		bestProducts, _ = s.SearchProducts(ctx, bestQuery, nil, 20, 0)
	}
	if bestMerchants == nil && bestQuery != "" {
		bestMerchants, _ = s.SearchMerchants(ctx, bestQuery, 10, 0)
	}

	resp := &ImageSearchResponse{
		DetectedFoods: detectedFoods,
		QueryUsed:     bestQuery,
		IsFallback:    isFallback,
		Products:      bestProducts,
		Merchants:     bestMerchants,
	}

	return resp, nil
}

// geminiRequest mirrors the Gemini generateContent API request shape.
type geminiRequest struct {
	Contents []geminiContent `json:"contents"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text       string        `json:"text,omitempty"`
	InlineData *geminiInline `json:"inlineData,omitempty"`
}

type geminiInline struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

type geminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

func identifyFoodWithGemini(ctx context.Context, apiKey, imageBase64, mimeType string) ([]string, error) {
	payload := geminiRequest{
		Contents: []geminiContent{
			{
				Parts: []geminiPart{
					{
						InlineData: &geminiInline{
							MimeType: mimeType,
							Data:     imageBase64,
						},
					},
					{
						Text: `Identify all food items in this food photo. Return a JSON array of search keywords containing both Bengali and English food names (e.g., ["কাচ্চি", "kacchi", "biryani", "mutton"]). Maximum 5 keywords. Return ONLY the JSON array, no markdown fences or explanation.`,
					},
				},
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	models := []string{"gemini-3.5-flash-lite", "gemini-3.8-flash", "gemini-3.5-flash"}
	var lastErr error

	httpClient := &http.Client{
		Timeout: 6 * time.Second,
	}

	for _, model := range models {
		url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, apiKey)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")

		res, err := httpClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		if res.StatusCode != http.StatusOK {
			rawBody, _ := io.ReadAll(res.Body)
			res.Body.Close()
			lastErr = fmt.Errorf("gemini API error (%s) %d: %s", model, res.StatusCode, string(rawBody))
			continue
		}

		var apiResp geminiResponse
		if err := json.NewDecoder(res.Body).Decode(&apiResp); err != nil {
			res.Body.Close()
			lastErr = err
			continue
		}
		res.Body.Close()

		if len(apiResp.Candidates) == 0 || len(apiResp.Candidates[0].Content.Parts) == 0 {
			return []string{}, nil
		}

		text := strings.TrimSpace(apiResp.Candidates[0].Content.Parts[0].Text)
		// Extract JSON array from the response text (handling possible markdown or prose wrapper).
		start := strings.Index(text, "[")
		end := strings.LastIndex(text, "]")
		if start == -1 || end == -1 || end <= start {
			// Fallback: treat the whole text as a comma-separated list.
			parts := strings.Split(text, ",")
			var foods []string
			for _, p := range parts {
				p = strings.Trim(p, " \t\r\n\"'`[]")
				if p != "" {
					foods = append(foods, p)
				}
			}
			return foods, nil
		}

		var foods []string
		if err := json.Unmarshal([]byte(text[start:end+1]), &foods); err == nil && len(foods) > 0 {
			return foods, nil
		}
		return []string{}, nil
	}

	return nil, lastErr
}
