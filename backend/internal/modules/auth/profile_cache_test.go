package auth

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"gorm.io/gorm"
)

type memProfileCache struct {
	m map[uuid.UUID]*UserPublicResponse
}

func (c *memProfileCache) Get(_ context.Context, id uuid.UUID) (*UserPublicResponse, bool) {
	p, ok := c.m[id]
	return p, ok
}
func (c *memProfileCache) Set(_ context.Context, id uuid.UUID, p *UserPublicResponse) { c.m[id] = p }
func (c *memProfileCache) Del(_ context.Context, id uuid.UUID)                        { delete(c.m, id) }

type countingRepo struct {
	UserRepository
	user  *models.User
	finds int
}

func (r *countingRepo) FindByID(_ context.Context, _ uuid.UUID) (*models.User, error) {
	r.finds++
	u := *r.user
	return &u, nil
}
func (r *countingRepo) Update(_ context.Context, u *models.User) error { r.user = u; return nil }
func (r *countingRepo) DB() *gorm.DB                                     { return nil }

func TestGetProfileCachesAndUpdateInvalidates(t *testing.T) {
	id := uuid.New()
	repo := &countingRepo{user: &models.User{ID: id, FullName: "Old", Role: "customer", Status: "active"}}
	svc := &authService{repo: repo, profiles: &memProfileCache{m: map[uuid.UUID]*UserPublicResponse{}}}
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		if _, err := svc.GetProfile(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	if repo.finds != 1 {
		t.Fatalf("expected 1 DB lookup for 5 reads, got %d", repo.finds)
	}

	if _, err := svc.UpdateProfile(ctx, id, &UpdateProfileRequest{FullName: "New"}); err != nil {
		t.Fatal(err)
	}
	p, err := svc.GetProfile(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if p.FullName != "New" {
		t.Fatalf("stale profile after update: %q", p.FullName)
	}
}

func TestGetProfileWithoutCacheAlwaysHitsDB(t *testing.T) {
	id := uuid.New()
	repo := &countingRepo{user: &models.User{ID: id, Status: "active"}}
	svc := &authService{repo: repo}
	for i := 0; i < 3; i++ {
		_, _ = svc.GetProfile(context.Background(), id)
	}
	if repo.finds != 3 {
		t.Fatalf("expected 3 lookups without cache, got %d", repo.finds)
	}
}
