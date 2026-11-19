package blog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("post not found")

type Service interface {
	Create(ctx context.Context, req *CreatePostRequest) (*Post, error)
	Update(ctx context.Context, id uuid.UUID, req *UpdatePostRequest) (*Post, error)
	Delete(ctx context.Context, id uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (*Post, error)
	ListAll(ctx context.Context, page, limit int) (*PublicPostListResponse, error)
	ListPublished(ctx context.Context, page int) (*PublicPostListResponse, error)
	GetPublishedBySlug(ctx context.Context, slug string) (*Post, error)
	IsEnabled(ctx context.Context) bool
}

type service struct {
	repo Repository
	db   *gorm.DB
}

func NewService(repo Repository, db *gorm.DB) Service {
	return &service{repo: repo, db: db}
}

var nonSlugChars = regexp.MustCompile(`[^\p{L}\p{N}]+`)

func slugify(title string) string {
	s := strings.ToLower(strings.TrimSpace(title))
	s = nonSlugChars.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		s = "post"
	}
	if len(s) > 200 {
		s = strings.Trim(s[:200], "-")
	}
	return s
}

func (s *service) uniqueSlug(ctx context.Context, base string, excludeID *uuid.UUID) (string, error) {
	candidate := base
	for i := 2; i < 1000; i++ {
		existing, err := s.repo.GetBySlug(ctx, candidate)
		if err != nil {
			return "", err
		}
		if existing == nil || (excludeID != nil && existing.ID == *excludeID) {
			return candidate, nil
		}
		candidate = fmt.Sprintf("%s-%d", base, i)
	}
	return "", errors.New("could not generate a unique slug")
}

func (s *service) readSetting(ctx context.Context, key string) (string, bool) {
	var row struct{ Value string }
	err := s.db.WithContext(ctx).Raw(`SELECT value FROM system_settings WHERE key = ? LIMIT 1`, key).Scan(&row).Error
	if err != nil || row.Value == "" {
		return "", false
	}
	return row.Value, true
}

func (s *service) IsEnabled(ctx context.Context) bool {
	raw, ok := s.readSetting(ctx, "blog.blog_enabled")
	if !ok {
		return true
	}
	var b bool
	if err := json.Unmarshal([]byte(raw), &b); err != nil {
		return strings.ToLower(strings.TrimSpace(raw)) != "false"
	}
	return b
}

func (s *service) postsPerPage(ctx context.Context) int {
	raw, ok := s.readSetting(ctx, "blog.posts_per_page")
	if !ok {
		return 12
	}
	var n float64
	if err := json.Unmarshal([]byte(raw), &n); err != nil || n < 1 {
		return 12
	}
	if n > 50 {
		return 50
	}
	return int(n)
}

func (s *service) defaultAuthor(ctx context.Context) string {
	raw, ok := s.readSetting(ctx, "blog.default_author_name")
	if !ok {
		return "KAZI Editorial Team"
	}
	var str string
	if err := json.Unmarshal([]byte(raw), &str); err != nil || strings.TrimSpace(str) == "" {
		return "KAZI Editorial Team"
	}
	return str
}

func (s *service) Create(ctx context.Context, req *CreatePostRequest) (*Post, error) {
	base := strings.TrimSpace(req.Slug)
	if base == "" {
		base = req.Title
	}
	slug, err := s.uniqueSlug(ctx, slugify(base), nil)
	if err != nil {
		return nil, err
	}

	status := req.Status
	if status == "" {
		status = "draft"
	}
	author := strings.TrimSpace(req.AuthorName)
	if author == "" {
		author = s.defaultAuthor(ctx)
	}

	now := time.Now().UTC()
	p := &Post{
		Title:           strings.TrimSpace(req.Title),
		Slug:            slug,
		Excerpt:         req.Excerpt,
		Content:         req.Content,
		CoverImageURL:   req.CoverImageURL,
		AuthorName:      author,
		Status:          status,
		IsFeatured:      req.IsFeatured,
		MetaTitle:       req.MetaTitle,
		MetaDescription: req.MetaDescription,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if status == "published" {
		p.PublishedAt = &now
	}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *service) Update(ctx context.Context, id uuid.UUID, req *UpdatePostRequest) (*Post, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrNotFound
	}

	fields := map[string]interface{}{"updated_at": time.Now().UTC()}
	if req.Title != nil {
		fields["title"] = strings.TrimSpace(*req.Title)
	}
	if req.Slug != nil && strings.TrimSpace(*req.Slug) != "" {
		slug, err := s.uniqueSlug(ctx, slugify(*req.Slug), &id)
		if err != nil {
			return nil, err
		}
		fields["slug"] = slug
	}
	if req.Excerpt != nil {
		fields["excerpt"] = *req.Excerpt
	}
	if req.Content != nil {
		fields["content"] = *req.Content
	}
	if req.CoverImageURL != nil {
		fields["cover_image_url"] = *req.CoverImageURL
	}
	if req.AuthorName != nil {
		fields["author_name"] = *req.AuthorName
	}
	if req.IsFeatured != nil {
		fields["is_featured"] = *req.IsFeatured
	}
	if req.MetaTitle != nil {
		fields["meta_title"] = *req.MetaTitle
	}
	if req.MetaDescription != nil {
		fields["meta_description"] = *req.MetaDescription
	}
	if req.Status != nil {
		fields["status"] = *req.Status
		if *req.Status == "published" && existing.PublishedAt == nil {
			fields["published_at"] = time.Now().UTC()
		}
	}

	if err := s.repo.Update(ctx, id, fields); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *service) Delete(ctx context.Context, id uuid.UUID) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotFound
	}
	return s.repo.Delete(ctx, id)
}

func (s *service) GetByID(ctx context.Context, id uuid.UUID) (*Post, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *service) ListAll(ctx context.Context, page, limit int) (*PublicPostListResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	posts, total, err := s.repo.ListAll(ctx, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}
	return &PublicPostListResponse{Posts: posts, Total: total, Page: page, Limit: limit}, nil
}

func (s *service) ListPublished(ctx context.Context, page int) (*PublicPostListResponse, error) {
	if page < 1 {
		page = 1
	}
	limit := s.postsPerPage(ctx)
	if !s.IsEnabled(ctx) {
		return &PublicPostListResponse{Posts: []Post{}, Total: 0, Page: page, Limit: limit}, nil
	}
	posts, total, err := s.repo.ListPublished(ctx, limit, (page-1)*limit)
	if err != nil {
		return nil, err
	}
	return &PublicPostListResponse{Posts: posts, Total: total, Page: page, Limit: limit}, nil
}

func (s *service) GetPublishedBySlug(ctx context.Context, slug string) (*Post, error) {
	if !s.IsEnabled(ctx) {
		return nil, ErrNotFound
	}
	p, err := s.repo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	if p == nil || p.Status != "published" {
		return nil, ErrNotFound
	}
	return p, nil
}
