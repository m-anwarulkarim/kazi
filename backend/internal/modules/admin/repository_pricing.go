package admin

import (
	"context"
	"github.com/google/uuid"
	"time"
)

// ── Surge Pricing ───────────────────────────────────────────────────

func (r *adminRepo) GetSurgeZones(ctx context.Context) ([]SurgeZone, error) {
	var zones []SurgeZone
	err := r.db.WithContext(ctx).Table("surge_zones").
		Select("surge_zones.*, COALESCE(zones.name, '') AS zone_name").
		Joins("LEFT JOIN zones ON zones.id = surge_zones.zone_id").
		Order("surge_zones.is_active DESC, surge_zones.created_at DESC").
		Scan(&zones).Error
	if zones == nil {
		zones = []SurgeZone{}
	}
	return zones, err
}

func (r *adminRepo) CreateSurgeZone(ctx context.Context, sz *SurgeZone) error {
	return r.db.WithContext(ctx).Create(sz).Error
}

func (r *adminRepo) UpdateSurgeZone(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&SurgeZone{}).Where("id = ?", id).Updates(updates).Error
}

func (r *adminRepo) DeleteSurgeZone(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&SurgeZone{}, "id = ?", id).Error
}

// ── Pricing Config ──────────────────────────────────────────────────

func (r *adminRepo) GetPricingConfigs(ctx context.Context) ([]PricingConfig, error) {
	var cfgs []PricingConfig
	err := r.db.WithContext(ctx).Table("pricing_configs").
		Select("pricing_configs.*, COALESCE(zones.name, '') AS zone_name").
		Joins("LEFT JOIN zones ON zones.id = pricing_configs.zone_id").
		Order("pricing_configs.config_type ASC, pricing_configs.is_active DESC, pricing_configs.created_at DESC").
		Scan(&cfgs).Error
	if cfgs == nil {
		cfgs = []PricingConfig{}
	}
	return cfgs, err
}

func (r *adminRepo) CreatePricingConfig(ctx context.Context, cfg *PricingConfig) error {
	return r.db.WithContext(ctx).Create(cfg).Error
}

func (r *adminRepo) UpdatePricingConfig(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&PricingConfig{}).Where("id = ?", id).Updates(updates).Error
}

func (r *adminRepo) DeletePricingConfig(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&PricingConfig{}, "id = ?", id).Error
}
