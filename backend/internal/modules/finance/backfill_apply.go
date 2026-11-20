package finance

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BackfillApplyResult struct {
	Settled  int      `json:"settled"`
	Skipped  int      `json:"skipped"`
	Failed   int      `json:"failed"`
	Errors   []string `json:"errors,omitempty"`
	Aligned  int      `json:"riders_cash_aligned"`
	AlignAmt int64    `json:"cash_aligned_amount"`
}

// BackfillApply settles every historical delivered order, completed ride and delivered parcel that has
// no journal entry yet, one transaction per item (a failure never blocks the others). Idempotent: the
// settlement idempotency keys make a second run a no-op. Legacy balances are never reduced and legacy
// cash counters are not bumped again; rider cash the journal would show beyond the legacy counter is
// offset by an explicit, tagged alignment entry (that cash was settled before the engine existed).
func BackfillApply(ctx context.Context, db *gorm.DB) (*BackfillApplyResult, error) {
	plan, err := BackfillDryRun(ctx, db, maxBackfillRows)
	if err != nil {
		return nil, err
	}
	out := &BackfillApplyResult{}
	for _, row := range plan.Rows {
		at := time.Now()
		if row.At != nil {
			at = *row.At
		}
		bctx := WithBackfill(ctx, at)
		var res *Result
		var e error
		switch row.Kind {
		case "order":
			res, e = SettleDeliveredOrder(bctx, db, row.ID)
		case "ride":
			res, e = SettleCompletedRide(bctx, db, row.ID)
		case "parcel":
			res, e = SettleCompletedParcel(bctx, db, row.ID)
		default:
			continue
		}
		switch {
		case e != nil:
			out.Failed++
			if len(out.Errors) < 20 {
				out.Errors = append(out.Errors, fmt.Sprintf("%s %s: %v", row.Kind, row.ID, e))
			}
		case res == nil || !res.Created:
			out.Skipped++
		default:
			out.Settled++
		}
	}

	var riders []struct {
		DriverID uuid.UUID `gorm:"column:owner_id"`
		Journal  int64     `gorm:"column:j"`
		Legacy   int64     `gorm:"column:l"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT x.owner_id, x.j::bigint AS j, COALESCE(r.collected_cash,0)::bigint AS l
		FROM (SELECT owner_id, SUM(CASE direction WHEN 'D' THEN amount ELSE -amount END) AS j
		      FROM fin_journal_lines WHERE account = 'rider_cash_liability' AND owner_id IS NOT NULL
		      GROUP BY owner_id) x
		LEFT JOIN rider_cash_limits r ON r.rider_id = x.owner_id`).Scan(&riders).Error; err != nil {
		return out, err
	}
	for _, r := range riders {
		if diff := r.Journal - r.Legacy; diff > 0 {
			if ok, e := RecordRiderCashDeposit(WithBackfill(ctx, time.Now()), db, r.DriverID, diff, "backfill_align:"+r.DriverID.String()); e == nil && ok {
				out.Aligned++
				out.AlignAmt += diff
			}
		}
	}
	return out, nil
}
