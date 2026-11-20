package handlers

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/kazi/delivery-platform/internal/modules/finance"
)

// FinanceReconciler runs the daily money checks (journal balance, legacy mirrors, settlement gaps,
// payouts clearing) and alerts every admin when something does not add up.
type FinanceReconciler struct {
	db       *gorm.DB
	rdb      *redis.Client
	notifier *Notifier
	log      *zap.Logger

	WindowDays int
	MinGap     time.Duration // minimum time between runs
}

func NewFinanceReconciler(db *gorm.DB, rdb *redis.Client, notifier *Notifier, log *zap.Logger) *FinanceReconciler {
	return &FinanceReconciler{db: db, rdb: rdb, notifier: notifier, log: log, WindowDays: 7, MinGap: 24 * time.Hour}
}

// due reports whether a run should start now: once a day, preferably in the quiet hours
// (02:00-05:59 Bangladesh time), but never later than 1.5x the interval.
func (f *FinanceReconciler) due(last, now time.Time) bool {
	if last.IsZero() {
		return true
	}
	since := now.Sub(last)
	if since < f.MinGap {
		return false
	}
	bst := now.UTC().Add(6 * time.Hour)
	if h := bst.Hour(); h >= 2 && h < 6 {
		return true
	}
	return since >= f.MinGap+f.MinGap/2
}

// Run is meant to be called from a ticker (every few minutes). It is cheap when nothing is due and
// safe across several worker instances (Redis lock).
func (f *FinanceReconciler) Run(ctx context.Context) {
	if !f.due(finance.LastRunAt(ctx, f.db), time.Now()) {
		return
	}
	if f.rdb != nil {
		ok, err := f.rdb.SetNX(ctx, "finance:reconcile:lock", 1, 30*time.Minute).Result()
		if err == nil && !ok {
			return
		}
	}
	run, err := finance.RunReconciliation(ctx, f.db, f.WindowDays, "scheduled")
	if err != nil {
		f.log.Error("finance reconciliation failed to run", zap.Error(err))
		return
	}
	f.log.Info("finance reconciliation finished", zap.String("status", run.Status), zap.Int("issues", run.IssueCount))
	if run.IssueCount == 0 || f.notifier == nil {
		return
	}
	admins := f.notifier.AdminRecipients(ctx)
	if len(admins) == 0 {
		return
	}
	detail := ""
	shown := 0
	for _, is := range run.Report.Issues {
		if is.Severity == finance.SevInfo {
			continue
		}
		detail += fmt.Sprintf("\n• %s", is.Detail)
		shown++
		if shown == 3 {
			break
		}
	}
	f.notifier.NotifyMany(ctx, admins, "ADMIN_FINANCE_ALERT",
		"⚠️ হিসাব মিলছে না | Finance reconciliation found problems",
		fmt.Sprintf("%d টি সমস্যা পাওয়া গেছে | %d issue(s) found in the daily money check.%s", run.IssueCount, run.IssueCount, detail),
		map[string]interface{}{"run_id": run.ID.String(), "issues": run.IssueCount, "link": "/admin/finance/reconciliation"})
}
