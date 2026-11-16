package search

import (
	"context"
	"log"

	"github.com/google/uuid"
	"github.com/meilisearch/meilisearch-go"
)

type MerchantDoc struct {
	ID           string  `json:"id"`
	BusinessName string  `json:"business_name"`
	Slug         string  `json:"slug"`
	Description  string  `json:"description,omitempty"`
	FullAddress  string  `json:"full_address,omitempty"`
	StoreType    string  `json:"store_type"`
	Status       string  `json:"status"`
	RatingAvg    float64 `json:"rating_avg"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	IsActive     bool    `json:"is_active"`
	CreatedAt    string  `json:"created_at"`
}

type ProductDoc struct {
	ID          string   `json:"id"`
	MerchantID  string   `json:"merchant_id"`
	CategoryID  string   `json:"category_id,omitempty"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	SKU         string   `json:"sku,omitempty"`
	Price       int64    `json:"price"`
	DietaryTags []string `json:"dietary_tags,omitempty"`
	Status      string   `json:"status"`
	IsAvailable bool     `json:"is_available"`
	SortOrder   int      `json:"sort_order"`
	CreatedAt   string   `json:"created_at"`
}

func pkOpt() *meilisearch.DocumentOptions {
	pk := "id"
	return &meilisearch.DocumentOptions{PrimaryKey: &pk}
}

func (s *SearchClient) IndexMerchant(doc *MerchantDoc) error {
	_, err := s.meili.Index(IndexMerchants).AddDocuments(context.Background(), []MerchantDoc{*doc}, pkOpt())
	if err != nil {
		log.Printf("meilisearch index merchant error: %v", err)
	}
	return err
}

func (s *SearchClient) IndexMerchants(docs []MerchantDoc) error {
	if len(docs) == 0 {
		return nil
	}
	_, err := s.meili.Index(IndexMerchants).AddDocuments(context.Background(), docs, pkOpt())
	return err
}

func (s *SearchClient) IndexProduct(doc *ProductDoc) error {
	_, err := s.meili.Index(IndexProducts).AddDocuments(context.Background(), []ProductDoc{*doc}, pkOpt())
	if err != nil {
		log.Printf("meilisearch index product error: %v", err)
	}
	return err
}

func (s *SearchClient) IndexProducts(docs []ProductDoc) error {
	if len(docs) == 0 {
		return nil
	}
	_, err := s.meili.Index(IndexProducts).AddDocuments(context.Background(), docs, pkOpt())
	return err
}

func (s *SearchClient) DeleteMerchant(id uuid.UUID) error {
	_, err := s.meili.Index(IndexMerchants).DeleteDocument(context.Background(), id.String(), nil)
	return err
}

func (s *SearchClient) DeleteProduct(id uuid.UUID) error {
	_, err := s.meili.Index(IndexProducts).DeleteDocument(context.Background(), id.String(), nil)
	return err
}
