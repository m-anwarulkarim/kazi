package admin

import (
	"context"
	"github.com/google/uuid"
	"time"
)

// ── Banners ─────────────────────────────────────────────────────────

func (r *adminRepo) GetBanners(ctx context.Context) ([]Banner, error) {
	var banners []Banner
	err := r.db.WithContext(ctx).Order("position, sort_order ASC, created_at DESC").Find(&banners).Error
	return banners, err
}

func (r *adminRepo) CreateBanner(ctx context.Context, b *Banner) error {
	return r.db.WithContext(ctx).Create(b).Error
}

func (r *adminRepo) UpdateBanner(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&Banner{}).Where("id = ?", id).Updates(updates).Error
}

func (r *adminRepo) DeleteBanner(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&Banner{}, "id = ?", id).Error
}

// ── Campaigns ───────────────────────────────────────────────────────

func (r *adminRepo) GetCampaigns(ctx context.Context) ([]Campaign, error) {
	var campaigns []Campaign
	err := r.db.WithContext(ctx).Order("created_at DESC").Find(&campaigns).Error
	return campaigns, err
}

func (r *adminRepo) CreateCampaign(ctx context.Context, c *Campaign) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *adminRepo) UpdateCampaign(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&Campaign{}).Where("id = ?", id).Updates(updates).Error
}

func (r *adminRepo) DeleteCampaign(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&Campaign{}, "id = ?", id).Error
}
