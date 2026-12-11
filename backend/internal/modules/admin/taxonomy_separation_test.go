package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type spyTaxonomyAdminService struct {
	AdminService
	lastFilter GlobalCategoryFilter
	lastCreate *GlobalCategoryFormInput
	lastUpdate *GlobalCategoryFormInput
}

func (s *spyTaxonomyAdminService) GetGlobalCategoriesFiltered(ctx context.Context, filter GlobalCategoryFilter) ([]GlobalCategoryItem, error) {
	s.lastFilter = filter
	return []GlobalCategoryItem{}, nil
}

func (s *spyTaxonomyAdminService) CreateGlobalCategory(ctx context.Context, req *GlobalCategoryFormInput) (*GlobalCategoryItem, error) {
	cp := *req
	s.lastCreate = &cp
	return &GlobalCategoryItem{ID: uuid.New(), Name: req.Name, Vertical: req.Vertical, TaxonomyType: req.TaxonomyType}, nil
}

func (s *spyTaxonomyAdminService) UpdateGlobalCategory(ctx context.Context, id uuid.UUID, req *GlobalCategoryFormInput) (*GlobalCategoryItem, error) {
	cp := *req
	s.lastUpdate = &cp
	return &GlobalCategoryItem{ID: id, Name: req.Name, Vertical: req.Vertical, TaxonomyType: req.TaxonomyType}, nil
}

func TestAdminTaxonomyEndpointIsolation(t *testing.T) {
	spy := &spyTaxonomyAdminService{}
	h := &AdminHandler{service: spy}

	// 1. GET /admin/catalog/global-categories strictly filters taxonomy_type = "category" + vertical + service_slug
	req := httptest.NewRequest(http.MethodGet, "/admin/catalog/global-categories?vertical=grocery_mart&service_slug=grocery", nil)
	rec := httptest.NewRecorder()
	h.GetGlobalCategories(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GetGlobalCategories status = %d, want 200", rec.Code)
	}
	if spy.lastFilter.TaxonomyType != "category" || spy.lastFilter.Vertical != "grocery_mart" || spy.lastFilter.ServiceSlug != "grocery" {
		t.Fatalf("unexpected filter for global categories: %+v", spy.lastFilter)
	}

	// 2. GET /admin/cuisines strictly filters taxonomy_type = "cuisine" + vertical = "food"
	req = httptest.NewRequest(http.MethodGet, "/admin/cuisines", nil)
	rec = httptest.NewRecorder()
	h.GetCuisines(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GetCuisines status = %d, want 200", rec.Code)
	}
	if spy.lastFilter.TaxonomyType != "cuisine" || spy.lastFilter.Vertical != "food" {
		t.Fatalf("unexpected filter for cuisines: %+v", spy.lastFilter)
	}

	// 3. POST /admin/catalog/global-categories forces taxonomy_type = "category" even if body sends "cuisine"
	body, _ := json.Marshal(map[string]any{"name": "Fresh Dairy", "vertical": "grocery_mart", "taxonomy_type": "cuisine"})
	req = httptest.NewRequest(http.MethodPost, "/admin/catalog/global-categories", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	h.CreateGlobalCategory(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("CreateGlobalCategory status = %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
	if spy.lastCreate == nil || spy.lastCreate.TaxonomyType != "category" {
		t.Fatalf("expected CreateGlobalCategory to force taxonomy_type=category, got %+v", spy.lastCreate)
	}

	// 4. POST /admin/cuisines forces taxonomy_type = "cuisine" and vertical = "food"
	body, _ = json.Marshal(map[string]any{"name": "Bangladeshi", "vertical": "pharmacy", "taxonomy_type": "category"})
	req = httptest.NewRequest(http.MethodPost, "/admin/cuisines", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	h.CreateCuisine(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("CreateCuisine status = %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
	if spy.lastCreate == nil || spy.lastCreate.TaxonomyType != "cuisine" || spy.lastCreate.Vertical != "food" {
		t.Fatalf("expected CreateCuisine to force taxonomy_type=cuisine & vertical=food, got %+v", spy.lastCreate)
	}

	// 5. PUT /admin/cuisines/{id} forces taxonomy_type = "cuisine" and vertical = "food"
	id := uuid.New()
	body, _ = json.Marshal(map[string]any{"name": "Mughlai", "vertical": "grocery_mart", "taxonomy_type": "category"})
	req = httptest.NewRequest(http.MethodPut, "/admin/cuisines/"+id.String(), bytes.NewReader(body))
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("id", id.String())
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec = httptest.NewRecorder()
	h.UpdateCuisine(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("UpdateCuisine status = %d, want 200 (%s)", rec.Code, rec.Body.String())
	}
	if spy.lastUpdate == nil || spy.lastUpdate.TaxonomyType != "cuisine" || spy.lastUpdate.Vertical != "food" {
		t.Fatalf("expected UpdateCuisine to force taxonomy_type=cuisine & vertical=food, got %+v", spy.lastUpdate)
	}
}
