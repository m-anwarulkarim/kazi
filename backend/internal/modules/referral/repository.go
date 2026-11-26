package referral

import (
	"context"
	"strings"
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

	// LinkReferee attaches a pending referral to the newly-registered referee, without crediting
	// anything yet — crediting happens later, only once QualifyReferral finds an applicable reward
	// rule for the referee's resolved role.
	LinkReferee(ctx context.Context, id, refereeID uuid.UUID, phoneHash string) error
	// CountByPhoneHash returns how many OTHER referrals (not ownedByReferrerID) already carry this
	// phone hash — used as a simple fraud guard against reusing the same real phone across referrals.
	CountByPhoneHash(ctx context.Context, phoneHash string, excludeReferrerID uuid.UUID) (int64, error)
	// QualifyAndCredit marks a referral completed with the resolved reward, in one update.
	QualifyAndCredit(ctx context.Context, id uuid.UUID, referredRole, rewardType string, rewardAmount int64, payoutStatus string) error
	GetUserRole(ctx context.Context, userID uuid.UUID) (string, error)
	GetUserPhone(ctx context.Context, userID uuid.UUID) (string, error)

	GetRewardRule(ctx context.Context, referrerRole, referredRole string) (*ReferralRewardRule, error)
	ListRewardRules(ctx context.Context) ([]ReferralRewardRule, error)
	UpdateRewardRule(ctx context.Context, id uuid.UUID, rewardAmount *int64, isActive *bool) error

	ListAdmin(ctx context.Context, filter AdminListFilter) ([]AdminReferralRow, int64, error)
	GetAdminAnalytics(ctx context.Context) (*ReferralAnalytics, error)
	MarkPayoutPaid(ctx context.Context, id uuid.UUID, paidBy *uuid.UUID, reference, notes string) error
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

// MarkCompleted is kept only for interface/back-compat — no remaining caller should use this for
// new logic; ApplyCode now uses LinkReferee (no crediting) and QualifyReferral uses QualifyAndCredit.
func (r *referralRepository) MarkCompleted(ctx context.Context, id uuid.UUID, refereeID uuid.UUID, points int) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&Referral{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":        "completed",
		"referee_id":    refereeID,
		"reward_points": points,
		"completed_at":  now,
	}).Error
}

func (r *referralRepository) LinkReferee(ctx context.Context, id, refereeID uuid.UUID, phoneHash string) error {
	updates := map[string]interface{}{"referee_id": refereeID}
	if phoneHash != "" {
		updates["referee_phone_hash"] = phoneHash
	}
	return r.db.WithContext(ctx).Model(&Referral{}).Where("id = ?", id).Updates(updates).Error
}

func (r *referralRepository) CountByPhoneHash(ctx context.Context, phoneHash string, excludeReferrerID uuid.UUID) (int64, error) {
	if phoneHash == "" {
		return 0, nil
	}
	var count int64
	err := r.db.WithContext(ctx).Model(&Referral{}).
		Where("referee_phone_hash = ? AND referrer_id != ?", phoneHash, excludeReferrerID).
		Count(&count).Error
	return count, err
}

func (r *referralRepository) QualifyAndCredit(ctx context.Context, id uuid.UUID, referredRole, rewardType string, rewardAmount int64, payoutStatus string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&Referral{}).Where("id = ?", id).Updates(map[string]interface{}{
		"status":        "completed",
		"completed_at":  now,
		"referred_role": referredRole,
		"reward_type":   rewardType,
		"reward_amount": rewardAmount,
		"payout_status": payoutStatus,
		"reward_points": rewardAmount, // keep the legacy flat column in sync for any old reader
	}).Error
}

func (r *referralRepository) GetUserRole(ctx context.Context, userID uuid.UUID) (string, error) {
	var role string
	err := r.db.WithContext(ctx).Raw(`SELECT role FROM users WHERE id = ?`, userID).Scan(&role).Error
	return role, err
}

func (r *referralRepository) GetUserPhone(ctx context.Context, userID uuid.UUID) (string, error) {
	var phone string
	err := r.db.WithContext(ctx).Raw(`SELECT phone FROM users WHERE id = ?`, userID).Scan(&phone).Error
	return phone, err
}

func (r *referralRepository) GetRewardRule(ctx context.Context, referrerRole, referredRole string) (*ReferralRewardRule, error) {
	var rule ReferralRewardRule
	err := r.db.WithContext(ctx).
		Where("referrer_role = ? AND referred_role = ? AND is_active", referrerRole, referredRole).
		First(&rule).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &rule, err
}

func (r *referralRepository) ListRewardRules(ctx context.Context) ([]ReferralRewardRule, error) {
	var rules []ReferralRewardRule
	err := r.db.WithContext(ctx).Order("referred_role, referrer_role").Find(&rules).Error
	return rules, err
}

func (r *referralRepository) UpdateRewardRule(ctx context.Context, id uuid.UUID, rewardAmount *int64, isActive *bool) error {
	updates := map[string]interface{}{"updated_at": time.Now().UTC()}
	if rewardAmount != nil {
		updates["reward_amount"] = *rewardAmount
	}
	if isActive != nil {
		updates["is_active"] = *isActive
	}
	return r.db.WithContext(ctx).Model(&ReferralRewardRule{}).Where("id = ?", id).Updates(updates).Error
}

// AdminReferralRow is the admin-facing referral list shape (joins referrer/referee display info).
type AdminReferralRow struct {
	ID              uuid.UUID  `json:"id"`
	Code            string     `json:"code"`
	Status          string     `json:"status"`
	ReferrerName    string     `json:"referrer_name"`
	ReferrerPhone   string     `json:"referrer_phone"`
	ReferrerRole    *string    `json:"referrer_role,omitempty"`
	RefereeName     *string    `json:"referee_name,omitempty"`
	RefereePhone    *string    `json:"referee_phone,omitempty"`
	ReferredRole    *string    `json:"referred_role,omitempty"`
	RewardType      *string    `json:"reward_type,omitempty"`
	RewardAmount    *int64     `json:"reward_amount,omitempty"`
	PayoutStatus    string     `json:"payout_status"`
	PayoutReference *string    `json:"payout_reference,omitempty"`
	PayoutNotes     *string    `json:"payout_notes,omitempty"`
	PaidBy          *uuid.UUID `json:"paid_by,omitempty"`
	PaidByName      *string    `json:"paid_by_name,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
}

func (r *referralRepository) ListAdmin(ctx context.Context, filter AdminListFilter) ([]AdminReferralRow, int64, error) {
	if filter.Limit <= 0 || filter.Limit > 200 {
		filter.Limit = 50
	}
	base := func() *gorm.DB {
		q := r.db.WithContext(ctx).Table("referrals ref").
			Joins("LEFT JOIN users ru ON ru.id = ref.referrer_id").
			Joins("LEFT JOIN users eu ON eu.id = ref.referee_id").
			Joins("LEFT JOIN users pu ON pu.id = ref.paid_by")
		if filter.Status != "" {
			q = q.Where("ref.status = ?", filter.Status)
		}
		if filter.PayoutStatus != "" {
			q = q.Where("ref.payout_status = ?", filter.PayoutStatus)
		}
		if filter.ReferrerRole != "" {
			q = q.Where("ref.referrer_role = ?", filter.ReferrerRole)
		}
		if filter.ReferredRole != "" {
			q = q.Where("ref.referred_role = ?", filter.ReferredRole)
		}
		if filter.Search != "" {
			pattern := "%" + strings.TrimSpace(filter.Search) + "%"
			q = q.Where("(ref.code ILIKE ? OR ru.full_name ILIKE ? OR ru.phone ILIKE ? OR eu.full_name ILIKE ? OR eu.phone ILIKE ? OR ref.payout_reference ILIKE ?)",
				pattern, pattern, pattern, pattern, pattern, pattern)
		}
		return q
	}

	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var rows []AdminReferralRow
	err := base().Select(`ref.id, ref.code, ref.status,
			COALESCE(ru.full_name, '') AS referrer_name, COALESCE(ru.phone, '') AS referrer_phone, ref.referrer_role,
			eu.full_name AS referee_name, eu.phone AS referee_phone,
			ref.referred_role, ref.reward_type, ref.reward_amount, ref.payout_status,
			ref.payout_reference, ref.payout_notes, ref.paid_by, pu.full_name AS paid_by_name,
			ref.created_at, ref.completed_at`).
		Order("ref.created_at DESC").Limit(filter.Limit).Offset(filter.Offset).Find(&rows).Error
	return rows, total, err
}

func (r *referralRepository) GetAdminAnalytics(ctx context.Context) (*ReferralAnalytics, error) {
	type rawAgg struct {
		TotalInvites          int64 `gorm:"column:total_invites"`
		TotalConversions      int64 `gorm:"column:total_conversions"`
		TotalPointsAwarded    int64 `gorm:"column:total_points_awarded"`
		TotalCashAwardedPaisa int64 `gorm:"column:total_cash_awarded_paisa"`
		PendingPayoutsCount   int64 `gorm:"column:pending_payouts_count"`
		PendingPayoutsPaisa   int64 `gorm:"column:pending_payouts_paisa"`
		PaidPayoutsCount      int64 `gorm:"column:paid_payouts_count"`
		PaidPayoutsPaisa      int64 `gorm:"column:paid_payouts_paisa"`
	}
	var agg rawAgg
	query := `
		SELECT
			COUNT(*) AS total_invites,
			COUNT(*) FILTER (WHERE status = 'completed') AS total_conversions,
			COALESCE(SUM(reward_amount) FILTER (WHERE status = 'completed' AND reward_type = 'loyalty_points'), 0) AS total_points_awarded,
			COALESCE(SUM(reward_amount) FILTER (WHERE status = 'completed' AND reward_type = 'wallet_cash'), 0) AS total_cash_awarded_paisa,
			COUNT(*) FILTER (WHERE payout_status = 'pending_manual') AS pending_payouts_count,
			COALESCE(SUM(reward_amount) FILTER (WHERE payout_status = 'pending_manual'), 0) AS pending_payouts_paisa,
			COUNT(*) FILTER (WHERE payout_status = 'paid') AS paid_payouts_count,
			COALESCE(SUM(reward_amount) FILTER (WHERE payout_status = 'paid'), 0) AS paid_payouts_paisa
		FROM referrals
	`
	if err := r.db.WithContext(ctx).Raw(query).Scan(&agg).Error; err != nil {
		return nil, err
	}

	analytics := &ReferralAnalytics{
		TotalInvites:          agg.TotalInvites,
		TotalConversions:      agg.TotalConversions,
		TotalPointsAwarded:    agg.TotalPointsAwarded,
		TotalCashAwardedPaisa: agg.TotalCashAwardedPaisa,
		PendingPayoutsCount:   agg.PendingPayoutsCount,
		PendingPayoutsPaisa:   agg.PendingPayoutsPaisa,
		PaidPayoutsCount:      agg.PaidPayoutsCount,
		PaidPayoutsPaisa:      agg.PaidPayoutsPaisa,
	}

	if analytics.TotalInvites > 0 {
		rate := (float64(analytics.TotalConversions) / float64(analytics.TotalInvites)) * 100
		analytics.ConversionRate = float64(int(rate*10)) / 10
	}

	return analytics, nil
}

func (r *referralRepository) MarkPayoutPaid(ctx context.Context, id uuid.UUID, paidBy *uuid.UUID, reference, notes string) error {
	updates := map[string]interface{}{
		"payout_status": "paid",
	}
	if reference != "" {
		updates["payout_reference"] = reference
	}
	if notes != "" {
		updates["payout_notes"] = notes
	}
	if paidBy != nil && *paidBy != uuid.Nil {
		updates["paid_by"] = *paidBy
	}

	res := r.db.WithContext(ctx).Model(&Referral{}).
		Where("id = ? AND payout_status = 'pending_manual'", id).
		Updates(updates)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *referralRepository) GetStats(ctx context.Context, referrerID uuid.UUID) (*ReferralStats, error) {
	stats := &ReferralStats{}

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
