package referral

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/loyalty"
	"gorm.io/gorm"
)

// LoyaltyEarner is the minimal loyalty-crediting surface referral needs — kept as a narrow
// interface (rather than importing the full loyalty.LoyaltyService) so referralService only
// depends on what it actually calls.
type LoyaltyEarner interface {
	EarnPoints(ctx context.Context, userID uuid.UUID, points int, reason string, refID *uuid.UUID) error
}

type ReferralService interface {
	GenerateCode(ctx context.Context, userID uuid.UUID) (*Referral, error)
	ApplyCode(ctx context.Context, newUserID uuid.UUID, code, phone string) error
	GetMyReferrals(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Referral, int64, error)
	GetStats(ctx context.Context, userID uuid.UUID) (*ReferralStats, error)
	// ResolveCode is the public, pre-signup lookup backing GET /referrals/resolve/{code} — it must
	// never leak the referrer's phone/email, only a display name.
	ResolveCode(ctx context.Context, code string) (valid bool, referrerName string, err error)
	// QualifyReferral is called once a referred user's role is "resolved" — either they stayed a
	// customer and completed their first delivered order, or they were promoted to driver/merchant.
	// It is best-effort and MUST NOT fail/error the caller's broader flow (order delivery, approval)
	// just because no referral or no applicable reward rule exists — errors are logged, not returned,
	// except for genuine DB failures mid-credit (so the caller can see those in logs via the err).
	QualifyReferral(ctx context.Context, refereeUserID uuid.UUID, resolvedRole string) error

	// Admin reward-rule management (backs /admin/referrals/rules).
	ListRewardRules(ctx context.Context) ([]ReferralRewardRule, error)
	UpdateRewardRule(ctx context.Context, id uuid.UUID, rewardAmount *int64, isActive *bool) error

	// Admin referral review (backs /admin/referrals).
	ListAdmin(ctx context.Context, filter AdminListFilter) ([]AdminReferralRow, int64, error)
	GetAdminAnalytics(ctx context.Context) (*ReferralAnalytics, error)
	MarkPayoutPaid(ctx context.Context, id uuid.UUID, paidBy *uuid.UUID, reference, notes string) error

	SetLoyaltyService(l LoyaltyEarner)
}

type referralService struct {
	repo    ReferralRepository
	db      *gorm.DB
	loyalty LoyaltyEarner
}

func NewReferralService(repo ReferralRepository, db *gorm.DB) ReferralService {
	return &referralService{repo: repo, db: db}
}

func (s *referralService) SetLoyaltyService(l LoyaltyEarner) {
	s.loyalty = l
}

// compile-time check that the real loyalty.LoyaltyService satisfies the narrow LoyaltyEarner
// surface this package depends on, so a signature drift in loyalty fails the build here too.
var _ LoyaltyEarner = loyalty.LoyaltyService(nil)

func (s *referralService) GenerateCode(ctx context.Context, userID uuid.UUID) (*Referral, error) {
	role, err := s.repo.GetUserRole(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve referrer role: %w", err)
	}
	code := generateCode()
	ref := &Referral{
		ReferrerID: userID,
		Code:       code,
		Status:     "pending",
		CreatedAt:  time.Now().UTC(),
	}
	if role != "" {
		ref.ReferrerRole = &role
	}
	if err := s.repo.Create(ctx, ref); err != nil {
		return nil, fmt.Errorf("failed to create referral: %w", err)
	}
	return ref, nil
}

func (s *referralService) ApplyCode(ctx context.Context, newUserID uuid.UUID, code, phone string) error {
	existing, err := s.repo.GetByRefereeID(ctx, newUserID)
	if err != nil {
		return err
	}
	if existing != nil {
		return errors.New("you have already used a referral code")
	}

	ref, err := s.repo.GetByCode(ctx, strings.ToUpper(strings.TrimSpace(code)))
	if err != nil {
		return err
	}
	if ref == nil {
		return errors.New("invalid referral code")
	}
	if ref.ReferrerID == newUserID {
		return errors.New("cannot use your own referral code")
	}

	// The HTTP manual-apply path (an already-registered user typing a code into /referrals later)
	// doesn't have the phone handy the way Register() does — look it up so the fraud guard below
	// still applies uniformly regardless of which caller reached ApplyCode.
	if phone == "" {
		if p, err := s.repo.GetUserPhone(ctx, newUserID); err == nil {
			phone = p
		}
	}
	phoneHash := hashPhone(phone)
	if phoneHash != "" {
		dupCount, err := s.repo.CountByPhoneHash(ctx, phoneHash, ref.ReferrerID)
		if err != nil {
			return err
		}
		if dupCount > 0 {
			return errors.New("this phone number has already been used for a referral")
		}
	}

	// Link only — no crediting here. Reward crediting happens later from QualifyReferral, once
	// the referee's role is resolved (stays customer + first delivered order, or promoted to
	// driver/merchant). This replaces the old instant flat-100-point credit on signup.
	return s.repo.LinkReferee(ctx, ref.ID, newUserID, phoneHash)
}

func hashPhone(phone string) string {
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(phone))
	return hex.EncodeToString(sum[:])
}

func (s *referralService) ResolveCode(ctx context.Context, code string) (bool, string, error) {
	ref, err := s.repo.GetByCode(ctx, strings.ToUpper(strings.TrimSpace(code)))
	if err != nil {
		return false, "", err
	}
	if ref == nil {
		return false, "", nil
	}
	var name string
	if err := s.db.WithContext(ctx).Raw(`SELECT full_name FROM users WHERE id = ?`, ref.ReferrerID).Scan(&name).Error; err != nil {
		return true, "", nil // code is valid even if the name lookup fails
	}
	return true, name, nil
}

func (s *referralService) QualifyReferral(ctx context.Context, refereeUserID uuid.UUID, resolvedRole string) error {
	ref, err := s.repo.GetByRefereeID(ctx, refereeUserID)
	if err != nil {
		return err
	}
	if ref == nil || ref.Status == "completed" {
		return nil // no pending referral for this user, or already qualified — nothing to do
	}

	referrerRole := ""
	if ref.ReferrerRole != nil {
		referrerRole = *ref.ReferrerRole
	}

	rule, err := s.matchRewardRule(ctx, referrerRole, resolvedRole)
	if err != nil {
		return err
	}
	if rule == nil {
		log.Printf("referral: no active reward rule for referrer_role=%q referred_role=%q (referral %s) — leaving pending", referrerRole, resolvedRole, ref.ID)
		return nil
	}

	payoutStatus := "n/a"
	switch rule.RewardType {
	case "loyalty_points":
		if s.loyalty == nil {
			log.Printf("referral: loyalty service not wired, cannot credit referral %s", ref.ID)
			return nil
		}
		if err := s.loyalty.EarnPoints(ctx, ref.ReferrerID, int(rule.RewardAmount), "referral_bonus", &ref.ID); err != nil {
			return fmt.Errorf("failed to credit loyalty referral bonus: %w", err)
		}
	case "wallet_cash":
		if err := s.creditDriverWallet(ctx, ref.ReferrerID, ref.ID, rule.RewardAmount); err != nil {
			return fmt.Errorf("failed to credit driver referral bonus: %w", err)
		}
	case "pending_manual":
		payoutStatus = "pending_manual"
	default:
		log.Printf("referral: unknown reward_type %q on rule for referral %s — skipping credit", rule.RewardType, ref.ID)
		return nil
	}

	return s.repo.QualifyAndCredit(ctx, ref.ID, resolvedRole, rule.RewardType, rule.RewardAmount, payoutStatus)
}

// matchRewardRule tries an exact (referrerRole, referredRole) rule first, then falls back to
// ("any", referredRole), then to any active rule at all for referredRole.
func (s *referralService) matchRewardRule(ctx context.Context, referrerRole, referredRole string) (*ReferralRewardRule, error) {
	if referrerRole != "" {
		if rule, err := s.repo.GetRewardRule(ctx, referrerRole, referredRole); err != nil {
			return nil, err
		} else if rule != nil {
			return rule, nil
		}
	}
	if rule, err := s.repo.GetRewardRule(ctx, "any", referredRole); err != nil {
		return nil, err
	} else if rule != nil {
		return rule, nil
	}
	rules, err := s.repo.ListRewardRules(ctx)
	if err != nil {
		return nil, err
	}
	for _, r := range rules {
		if r.ReferredRole == referredRole && r.IsActive {
			rc := r
			return &rc, nil
		}
	}
	return nil, nil
}

// creditDriverWallet mirrors the existing rider-incentive crediting pattern (see
// internal/modules/logistics/earnings_incentives.go): a models.DriverEarning ledger row plus a
// running total on drivers.total_earnings, inside one transaction.
func (s *referralService) creditDriverWallet(ctx context.Context, referrerUserID, referralID uuid.UUID, amountPaisa int64) error {
	var driverID uuid.UUID
	if err := s.db.WithContext(ctx).Raw(`SELECT id FROM drivers WHERE user_id = ?`, referrerUserID).Scan(&driverID).Error; err != nil {
		return err
	}
	if driverID == uuid.Nil {
		return fmt.Errorf("no driver record found for user %s", referrerUserID)
	}
	amountTaka := amountPaisa / 100
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	earnType := "referral"
	desc := "Referral bonus"
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		earning := models.DriverEarning{
			ID:          uuid.New(),
			DriverID:    driverID,
			Type:        &earnType,
			Amount:      amountTaka,
			Currency:    "BDT",
			Description: &desc,
			PeriodDate:  today,
			CreatedAt:   now,
		}
		if err := tx.Create(&earning).Error; err != nil {
			return err
		}
		return tx.Exec(`UPDATE drivers SET total_earnings = total_earnings + ?, updated_at = now() WHERE id = ?`, amountTaka, driverID).Error
	})
}

func (s *referralService) GetMyReferrals(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Referral, int64, error) {
	return s.repo.GetByReferrerID(ctx, userID, limit, offset)
}

func (s *referralService) GetStats(ctx context.Context, userID uuid.UUID) (*ReferralStats, error) {
	return s.repo.GetStats(ctx, userID)
}

func (s *referralService) ListRewardRules(ctx context.Context) ([]ReferralRewardRule, error) {
	return s.repo.ListRewardRules(ctx)
}

func (s *referralService) UpdateRewardRule(ctx context.Context, id uuid.UUID, rewardAmount *int64, isActive *bool) error {
	return s.repo.UpdateRewardRule(ctx, id, rewardAmount, isActive)
}

func (s *referralService) ListAdmin(ctx context.Context, filter AdminListFilter) ([]AdminReferralRow, int64, error) {
	return s.repo.ListAdmin(ctx, filter)
}

func (s *referralService) GetAdminAnalytics(ctx context.Context) (*ReferralAnalytics, error) {
	return s.repo.GetAdminAnalytics(ctx)
}

func (s *referralService) MarkPayoutPaid(ctx context.Context, id uuid.UUID, paidBy *uuid.UUID, reference, notes string) error {
	return s.repo.MarkPayoutPaid(ctx, id, paidBy, reference, notes)
}

func generateCode() string {
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 8)
	for i := range b {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		b[i] = charset[n.Int64()]
	}
	return "KAZI" + string(b)
}
