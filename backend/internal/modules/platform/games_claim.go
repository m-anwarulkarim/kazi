package platform

import (
	"crypto/rand"
	"math/big"
	"net/http"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

type gamePrize struct {
	Label  string
	Points int
}

var gamePrizes = []gamePrize{
	{"৫০ লয়্যালটি পয়েন্ট জিতেছেন! | You won 50 loyalty points!", 50},
	{"১০০ লয়্যালটি পয়েন্ট বোনাস! | 100 bonus loyalty points!", 100},
	{"৩০ লয়্যালটি পয়েন্ট জিতেছেন! | You won 30 loyalty points!", 30},
	{"২৫ লয়্যালটি পয়েন্ট জিতেছেন! | You won 25 loyalty points!", 25},
	{"১৫০ সুপার বোনাস পয়েন্ট! | 150 super bonus points!", 150},
}

var allowedGameTypes = map[string]bool{"spin_wheel": true, "daily_streak": true, "mystery_box": true}

func pickGamePrize() gamePrize {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(gamePrizes))))
	if err != nil {
		return gamePrizes[0]
	}
	return gamePrizes[n.Int64()]
}

// ClaimGameReward grants at most one reward per user per day. The reward is chosen
// server-side and the claim check + insert + points credit run in one transaction
// guarded by a per-user advisory lock, so parallel requests cannot double-claim.
func (h *Handler) ClaimGameReward(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	gameType := r.URL.Query().Get("game_type")
	if !allowedGameTypes[gameType] {
		gameType = "spin_wheel"
	}
	pick := pickGamePrize()
	alreadyClaimed := false

	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`SELECT pg_advisory_xact_lock(hashtextextended(?, 0))`, "game_claim:"+uid.String()).Error; err != nil {
			return err
		}
		var today int64
		if err := tx.Raw(`SELECT COUNT(*) FROM game_rewards WHERE user_id = ? AND claimed_at >= CURRENT_DATE`, uid).Scan(&today).Error; err != nil {
			return err
		}
		if today > 0 {
			alreadyClaimed = true
			return nil
		}
		if err := tx.Exec(`
			INSERT INTO game_rewards (id, user_id, game_type, reward_label, points_awarded, coupon_code, claimed_at)
			VALUES (gen_random_uuid(), ?, ?, ?, ?, NULL, now())`,
			uid, gameType, pick.Label, pick.Points).Error; err != nil {
			return err
		}
		var accountID uuid.UUID
		var balance int
		if err := tx.Raw(`
			INSERT INTO loyalty_accounts (id, user_id, total_points, available_points, lifetime_points)
			VALUES (gen_random_uuid(), ?, ?, ?, ?)
			ON CONFLICT (user_id) DO UPDATE SET
				total_points = loyalty_accounts.total_points + EXCLUDED.total_points,
				available_points = loyalty_accounts.available_points + EXCLUDED.available_points,
				lifetime_points = loyalty_accounts.lifetime_points + EXCLUDED.lifetime_points,
				updated_at = now()
			RETURNING id, available_points`,
			uid, pick.Points, pick.Points, pick.Points).Row().Scan(&accountID, &balance); err != nil {
			return err
		}
		// Ledger entry is best-effort (partitioned table may lack a future month); never block the reward.
		_ = tx.Transaction(func(sp *gorm.DB) error {
			return sp.Exec(`
				INSERT INTO loyalty_transactions (account_id, type, points, balance_after, reference_type, description)
				VALUES (?, 'game', ?, ?, 'game_reward', ?)`,
				accountID, pick.Points, balance, pick.Label).Error
		})
		return nil
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "পুরস্কার দেওয়া যায়নি, আবার চেষ্টা করুন | Could not grant the reward, please try again")
		return
	}
	if alreadyClaimed {
		response.Error(w, http.StatusTooManyRequests, "আজকের পুরস্কার নেওয়া হয়ে গেছে, কাল আবার আসুন | You already claimed today's reward, come back tomorrow")
		return
	}

	response.Success(w, http.StatusOK, pick.Label, map[string]interface{}{
		"reward_label":   pick.Label,
		"points_awarded": pick.Points,
		"coupon_code":    "",
	})
}
