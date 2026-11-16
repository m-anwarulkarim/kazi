package search

import (
	"context"
	"log"

	"github.com/kazi/delivery-platform/internal/config"
	"github.com/meilisearch/meilisearch-go"
)

const (
	IndexMerchants = "merchants"
	IndexProducts  = "products"
)

type SearchClient struct {
	meili meilisearch.ServiceManager
}

func NewSearchClient(cfg *config.Config) (*SearchClient, error) {
	client := meilisearch.New(cfg.MeilisearchURL, meilisearch.WithAPIKey(cfg.MeilisearchAPIKey))

	sc := &SearchClient{meili: client}
	if err := sc.setupIndexes(); err != nil {
		return nil, err
	}

	log.Println("Meilisearch connected and indexes configured")
	return sc, nil
}

func strPtr(s string) *string { return &s }

func (s *SearchClient) setupIndexes() error {
	ctx := context.Background()

	s.meili.CreateIndex(ctx, &meilisearch.IndexConfig{
		Uid:        IndexMerchants,
		PrimaryKey: "id",
	})

	s.meili.CreateIndex(ctx, &meilisearch.IndexConfig{
		Uid:        IndexProducts,
		PrimaryKey: "id",
	})

	merchantIdx := s.meili.Index(IndexMerchants)
	merchantIdx.UpdateSearchableAttributes(ctx, &[]string{
		"business_name", "slug", "description", "full_address",
	})
	merchantIdx.UpdateFilterableAttributes(ctx, &[]interface{}{
		"status", "store_type", "rating_avg", "is_active",
	})
	merchantIdx.UpdateSortableAttributes(ctx, &[]string{
		"rating_avg", "created_at",
	})

	productIdx := s.meili.Index(IndexProducts)
	productIdx.UpdateSearchableAttributes(ctx, &[]string{
		"name", "description", "sku", "dietary_tags",
	})
	productIdx.UpdateFilterableAttributes(ctx, &[]interface{}{
		"merchant_id", "category_id", "status", "is_available", "price",
	})
	productIdx.UpdateSortableAttributes(ctx, &[]string{
		"price", "sort_order", "created_at",
	})

	return nil
}

func (s *SearchClient) Client() meilisearch.ServiceManager {
	return s.meili
}
