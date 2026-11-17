package referral

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ReferralRepository interface {
	Create(ctx context.Context, r *Referral) error
	GetByCode(ctx context.Context, code string) (*Referral, error)
	GetByReferrerID(ctx context.Context, referrerID uuid.UUID, limit, offset int) ([]Referral, int64, error)
	GetByRefereeID(ctx context.Context, refereeID uuid.UUID) (*Referral, error)
	MarkCompleted(ctx context.Context, id uuid.UUID, refereeID uuid.UUID, points int) error
	GetStats(ctx context.Context, referrerID uuid.UUID) (*ReferralStats, error)
}

type referralRepository struct {
	db *gorm.DB
}

func NewReferralRepository(db *gorm.DB) ReferralRepository {
	return &referralRepository{db: db}
}

func (r *referralRepository) Create(ctx context.Context, ref *Referral) error {
	if ref.ID == uuid.Nil {
		ref.ID = uuid.New()
	}
	return r.db.WithContext(ctx).Create(ref).Error
}

func (r *referralRepository) GetByCode(ctx context.Context, code string) (*Referral, error) {
	var ref Referral
	err := r.db.WithContext(ctx).Where("code = ?", code).First(&ref).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &ref, err
}

func (r *referralRepository) GetByReferrerID(ctx context.Context, referrerID uuid.UUID, limit, offset int) ([]Referral, int64, error) {
	var refs []Referral
	var total int64
	q := r.db.WithContext(ctx).Model(&Referral{}).Where("referrer_id = ?", referrerID)
	q.Count(&total)
	if limit <= 0 {
		limit = 20
	}
	err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&refs).Error
	return refs, total, err
}

func (r *referralRepository) GetByRefereeID(ctx context.Context, refereeID uuid.UUID) (*Referral, error) {
	var ref Referral
	err := r.db.WithContext(ctx).Where("referee_id = ?", refereeID).First(&ref).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &ref, err
}

func (r *referralRepository) MarkCompleted(ctx context.Context, id uuid.UUID, refereeID uuid.UUID, points int) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&Referral{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":        "completed",
		"referee_id":    refereeID,
		"reward_points": points,
		"completed_at":  now,
	}).Error
}

func (r *referralRepository) GetStats(ctx context.Context, referrerID uuid.UUID) (*ReferralStats, error) {
	stats := &ReferralStats{}
	r.db.WithContext(ctx).Model(&Referral{}).Where("referrer_id = ?", referrerID).Count(new(int64)).Scan(&stats.TotalReferrals)

	var total int64
	r.db.WithContext(ctx).Model(&Referral{}).Where("referrer_id = ?", referrerID).Count(&total)
	stats.TotalReferrals = int(total)

	var completed int64
	r.db.WithContext(ctx).Model(&Referral{}).Where("referrer_id = ? AND status = 'completed'", referrerID).Count(&completed)
	stats.CompletedReferrals = int(completed)

	var points struct{ Sum int }
	r.db.WithContext(ctx).Model(&Referral{}).
		Where("referrer_id = ? AND status = 'completed'", referrerID).
		Select("COALESCE(SUM(reward_points), 0) as sum").
		Scan(&points)
	stats.TotalPointsEarned = points.Sum

	return stats, nil
}
