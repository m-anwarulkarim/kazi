package search

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/meilisearch/meilisearch-go"
)

type SearchResult struct {
	Hits             interface{} `json:"hits"`
	TotalHits        int64       `json:"total_hits"`
	ProcessingTimeMs int64       `json:"processing_time_ms"`
	Query            string      `json:"query"`
}

type SearchOpts struct {
	Query   string
	Filters string
	Sort    []string
	Limit   int64
	Offset  int64
}

func (s *SearchClient) SearchMerchants(ctx context.Context, opts SearchOpts) (*SearchResult, error) {
	if opts.Limit == 0 {
		opts.Limit = 20
	}

	req := &meilisearch.SearchRequest{
		Limit:  opts.Limit,
		Offset: opts.Offset,
	}
	if opts.Filters != "" {
		req.Filter = opts.Filters
	}
	if len(opts.Sort) > 0 {
		req.Sort = opts.Sort
	}

	resp, err := s.meili.Index(IndexMerchants).Search(ctx, opts.Query, req)
	if err != nil {
		return nil, fmt.Errorf("merchant search failed: %w", err)
	}

	return &SearchResult{
		Hits:             resp.Hits,
		TotalHits:        resp.EstimatedTotalHits,
		ProcessingTimeMs: resp.ProcessingTimeMs,
		Query:            opts.Query,
	}, nil
}

func (s *SearchClient) SearchProducts(ctx context.Context, opts SearchOpts) (*SearchResult, error) {
	if opts.Limit == 0 {
		opts.Limit = 20
	}

	req := &meilisearch.SearchRequest{
		Limit:  opts.Limit,
		Offset: opts.Offset,
	}
	if opts.Filters != "" {
		req.Filter = opts.Filters
	}
	if len(opts.Sort) > 0 {
		req.Sort = opts.Sort
	}

	resp, err := s.meili.Index(IndexProducts).Search(ctx, opts.Query, req)
	if err != nil {
		return nil, fmt.Errorf("product search failed: %w", err)
	}

	return &SearchResult{
		Hits:             resp.Hits,
		TotalHits:        resp.EstimatedTotalHits,
		ProcessingTimeMs: resp.ProcessingTimeMs,
		Query:            opts.Query,
	}, nil
}

// HitMaps returns the hits as editable maps that share storage with the result, so a caller can add
// fields (for example the display currency) before the result is sent. Nil when there are no search hits.
func (r *SearchResult) HitMaps() []map[string]json.RawMessage {
	if r == nil {
		return nil
	}
	hits, ok := r.Hits.([]meilisearch.Hit)
	if !ok {
		return nil
	}
	out := make([]map[string]json.RawMessage, len(hits))
	for i, h := range hits {
		out[i] = map[string]json.RawMessage(h)
	}
	return out
}
