package finance

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Severity levels: "error" and "warning" count as issues (and alert admins); "info" is reported only.
const (
	SevError   = "error"
	SevWarning = "warning"
	SevInfo    = "info"
)

type ReconIssue struct {
	Check      string `json:"check"`
	Severity   string `json:"severity"`
	Ref        string `json:"ref"`
	EntityKind string `json:"entity_kind,omitempty"` // "order", "ride", "parcel", "rider", "journal", "payout"
	EntityRef  string `json:"entity_ref,omitempty"`  // human-readable reference e.g. "ORD-1234", "PKG-5678", name
	Detail     string `json:"detail"`
	Amount     int64  `json:"amount,omitempty"` // paisa difference where relevant
}

type ReconCheck struct {
	Name   string `json:"name"`
	Title  string `json:"title"`
	Status string `json:"status"` // ok | issues | skipped
	Count  int    `json:"count"`
	Note   string `json:"note,omitempty"`
}

type ReconReport struct {
	WindowDays  int          `json:"window_days"`
	Cutover     *time.Time   `json:"cutover,omitempty"`
	Checks      []ReconCheck `json:"checks"`
	Issues      []ReconIssue `json:"issues"`
	IssueCount  int          `json:"issue_count"`
	Truncated   bool         `json:"truncated"`
	GeneratedAt time.Time    `json:"generated_at"`
}

type ReconRun struct {
	ID         uuid.UUID   `json:"id"`
	StartedAt  time.Time   `json:"started_at"`
	FinishedAt *time.Time  `json:"finished_at,omitempty"`
	WindowDays int         `json:"window_days"`
	Status     string      `json:"status"`
	IssueCount int         `json:"issue_count"`
	Trigger    string      `json:"trigger"`
	Report     ReconReport `json:"report"`
}

const maxIssuesKept = 200

type reconCollector struct {
	report *ReconReport
}

func (c *reconCollector) finish(name, title, note string, found []ReconIssue) {
	counted := 0
	for _, is := range found {
		if is.Severity != SevInfo {
			counted++
		}
		if len(c.report.Issues) < maxIssuesKept {
			c.report.Issues = append(c.report.Issues, is)
		} else {
			c.report.Truncated = true
		}
	}
	c.report.IssueCount += counted
	status := "ok"
	if counted > 0 {
		status = "issues"
	}
	c.report.Checks = append(c.report.Checks, ReconCheck{Name: name, Title: title, Status: status, Count: len(found), Note: note})
}

func (c *reconCollector) skip(name, title, note string) {
	c.report.Checks = append(c.report.Checks, ReconCheck{Name: name, Title: title, Status: "skipped", Note: note})
}

// Reconcile runs every consistency check over the last windowDays and returns the findings.
// It only reads; pass a transaction to test against uncommitted data.
func Reconcile(ctx context.Context, db *gorm.DB, windowDays int) (*ReconReport, error) {
	if windowDays <= 0 || windowDays > 365 {
		windowDays = 7
	}
	now := time.Now().UTC()
	since := dateOf(now.AddDate(0, 0, -windowDays))
	rep := &ReconReport{WindowDays: windowDays, Issues: []ReconIssue{}, Checks: []ReconCheck{}, GeneratedAt: now}
	c := &reconCollector{report: rep}

	var cutover *time.Time
	{
		var ts struct {
			T *time.Time `gorm:"column:t"`
		}
		if err := db.WithContext(ctx).Raw(`SELECT MIN(created_at) AS t FROM fin_journal_entries WHERE entry_type LIKE '%settlement'`).Scan(&ts).Error; err != nil {
			return nil, err
		}
		cutover = ts.T
	}
	rep.Cutover = cutover

	// 1. Every journal entry balances and matches its stated total.
	{
		var rows []struct {
			ID    uuid.UUID `gorm:"column:id"`
			Type  string    `gorm:"column:entry_type"`
			Total int64     `gorm:"column:total_amount"`
			D     int64     `gorm:"column:d"`
			C     int64     `gorm:"column:c"`
		}
		if err := db.WithContext(ctx).Raw(`
			SELECT e.id, e.entry_type, e.total_amount, COALESCE(x.d,0)::bigint AS d, COALESCE(x.c,0)::bigint AS c
			FROM fin_journal_entries e
			LEFT JOIN (SELECT entry_id,
			                  SUM(amount) FILTER (WHERE direction='D') AS d,
			                  SUM(amount) FILTER (WHERE direction='C') AS c
			           FROM fin_journal_lines WHERE period_date >= ? GROUP BY entry_id) x ON x.entry_id = e.id
			WHERE e.period_date >= ?
			  AND (COALESCE(x.d,0) <> COALESCE(x.c,0) OR COALESCE(x.d,0) <> e.total_amount)
			LIMIT 200`, since, since).Scan(&rows).Error; err != nil {
			return nil, err
		}
		var found []ReconIssue
		for _, r := range rows {
			diff := r.D - r.C
			found = append(found, ReconIssue{
				Check:      "journal_balanced",
				Severity:   SevError,
				Ref:        r.ID.String(),
				EntityKind: "journal",
				EntityRef:  r.Type,
				Detail:     fmt.Sprintf("%s entry: debits %d, credits %d, stated total %d", r.Type, r.D, r.C, r.Total),
				Amount:     diff,
			})
		}
		c.finish("journal_balanced", "Every journal entry balances", "", found)
	}

	if cutover == nil {
		c.skip("merchant_mirror", "Merchant ledger matches journal", "No settlements booked yet")
		c.skip("rider_mirror", "Rider earnings match journal", "No settlements booked yet")
		c.skip("settlement_gaps", "Delivered work is settled", "No settlements booked yet")
	} else {
		// 2a. merchant_commission_ledger vs journal merchant_payable, per order.
		{
			var rows []struct {
				OrderID     uuid.UUID `gorm:"column:order_id"`
				OrderNumber string    `gorm:"column:order_number"`
				JNet        int64     `gorm:"column:jnet"`
				LNet        *int64    `gorm:"column:lnet"`
				BF          bool      `gorm:"column:bf"`
			}
			if err := db.WithContext(ctx).Raw(`
				SELECT j.order_id, j.net::bigint AS jnet, l.net_to_merchant AS lnet,
				       COALESCE(o.order_number, '') AS order_number,
				       EXISTS (SELECT 1 FROM fin_journal_entries be WHERE be.order_id = j.order_id AND be.metadata->>'backfill' = 'true') AS bf
				FROM (SELECT order_id,
				             SUM(CASE WHEN account = 'merchant_payable' THEN (CASE direction WHEN 'C' THEN amount ELSE -amount END) ELSE 0 END) AS net
				      FROM fin_journal_lines
				      WHERE order_id IS NOT NULL AND period_date >= ?
				      GROUP BY order_id HAVING bool_or(account = 'merchant_payable')) j
				LEFT JOIN merchant_commission_ledger l ON l.order_id = j.order_id
				LEFT JOIN orders o ON o.id = j.order_id
				WHERE l.order_id IS NULL OR l.net_to_merchant <> j.net
				LIMIT 200`, since).Scan(&rows).Error; err != nil {
				return nil, err
			}
			var found []ReconIssue
			for _, r := range rows {
				label := r.OrderNumber
				if label == "" {
					label = "Order " + r.OrderID.String()[:8]
				}
				if r.LNet == nil {
					found = append(found, ReconIssue{
						Check:      "merchant_mirror",
						Severity:   SevError,
						Ref:        r.OrderID.String(),
						EntityKind: "order",
						EntityRef:  label,
						Detail:     fmt.Sprintf("journal says merchant is owed %d but there is no merchant_commission_ledger row", r.JNet),
						Amount:     r.JNet,
					})
					continue
				}
				sev := SevError
				if r.BF {
					sev = SevInfo // pre-engine order: legacy ledger kept as paid, journal shows today's rules
				}
				found = append(found, ReconIssue{
					Check:      "merchant_mirror",
					Severity:   sev,
					Ref:        r.OrderID.String(),
					EntityKind: "order",
					EntityRef:  label,
					Detail:     fmt.Sprintf("journal merchant net %d vs ledger net_to_merchant %d", r.JNet, *r.LNet),
					Amount:     r.JNet - *r.LNet,
				})
			}
			c.finish("merchant_mirror", "Merchant ledger matches journal", "", found)
		}

		// 2b. driver_earnings vs journal rider_payable, per order / ride / parcel.
		{
			var rows []struct {
				Ref  uuid.UUID `gorm:"column:ref"`
				Kind string    `gorm:"column:kind"`
				Code string    `gorm:"column:code"`
				JNet int64     `gorm:"column:jnet"`
				ENet int64     `gorm:"column:enet"`
				BF   bool      `gorm:"column:bf"`
			}
			if err := db.WithContext(ctx).Raw(`
				WITH j AS (
					SELECT COALESCE(order_id, ride_id, parcel_id) AS ref,
					       CASE
					           WHEN order_id IS NOT NULL THEN 'order'
					           WHEN ride_id IS NOT NULL THEN 'ride'
					           WHEN parcel_id IS NOT NULL THEN 'parcel'
					           ELSE 'other'
					       END AS kind,
					       SUM(CASE WHEN account = 'rider_payable' THEN (CASE direction WHEN 'C' THEN amount ELSE -amount END) ELSE 0 END)::bigint AS net
					FROM fin_journal_lines
					WHERE period_date >= ? AND COALESCE(order_id, ride_id, parcel_id) IS NOT NULL
					GROUP BY 1, 2 HAVING bool_or(account = 'rider_payable'))
				SELECT j.ref, j.kind, j.net AS jnet, e.amt AS enet,
				       COALESCE(o.order_number, p.tracking_code, '') AS code,
				       EXISTS (SELECT 1 FROM fin_journal_entries be WHERE COALESCE(be.order_id, be.ride_id, be.parcel_id) = j.ref AND be.metadata->>'backfill' = 'true') AS bf
				FROM j
				LEFT JOIN orders o ON o.id = j.ref AND j.kind = 'order'
				LEFT JOIN parcel_orders p ON p.id = j.ref AND j.kind = 'parcel'
				CROSS JOIN LATERAL (SELECT COALESCE(SUM(amount),0)::bigint AS amt FROM driver_earnings
				                    WHERE order_id = j.ref AND type IN ('delivery','tip','adjustment')) e
				WHERE j.net <> e.amt
				LIMIT 200`, since).Scan(&rows).Error; err != nil {
				return nil, err
			}
			var found []ReconIssue
			for _, r := range rows {
				sev := SevError
				if r.BF {
					sev = SevInfo
				}
				label := r.Code
				if label == "" {
					label = fmt.Sprintf("%s %s", r.Kind, r.Ref.String()[:8])
				}
				found = append(found, ReconIssue{
					Check:      "rider_mirror",
					Severity:   sev,
					Ref:        r.Ref.String(),
					EntityKind: r.Kind,
					EntityRef:  label,
					Detail:     fmt.Sprintf("journal rider pay %d vs driver_earnings %d", r.JNet, r.ENet),
					Amount:     r.JNet - r.ENet,
				})
			}
			c.finish("rider_mirror", "Rider earnings match journal", "", found)
		}

		// 2c. rider cash: the journal must never say a rider holds more than the legacy row does.
		{
			var rows []struct {
				DriverID    uuid.UUID `gorm:"column:driver_id"`
				DriverName  string    `gorm:"column:driver_name"`
				DriverPhone string    `gorm:"column:driver_phone"`
				Journal     int64     `gorm:"column:jbal"`
				Legacy      int64     `gorm:"column:lbal"`
			}
			if err := db.WithContext(ctx).Raw(`
				SELECT j.driver_id, j.bal AS jbal, COALESCE(r.collected_cash, 0)::bigint AS lbal,
				       COALESCE(u.full_name, '') AS driver_name, COALESCE(u.phone, '') AS driver_phone
				FROM (SELECT owner_id AS driver_id,
				             SUM(CASE direction WHEN 'D' THEN amount ELSE -amount END)::bigint AS bal
				      FROM fin_journal_lines WHERE account = 'rider_cash_liability' AND owner_id IS NOT NULL
				      GROUP BY owner_id) j
				LEFT JOIN rider_cash_limits r ON r.rider_id = j.driver_id
				LEFT JOIN users u ON u.id = j.driver_id
				WHERE j.bal > COALESCE(r.collected_cash, 0)
				LIMIT 200`).Scan(&rows).Error; err != nil {
				return nil, err
			}
			var found []ReconIssue
			for _, r := range rows {
				label := r.DriverName
				if label == "" {
					label = r.DriverPhone
				}
				if label == "" {
					label = "Rider " + r.DriverID.String()[:8]
				}
				found = append(found, ReconIssue{
					Check:      "rider_cash",
					Severity:   SevWarning,
					Ref:        r.DriverID.String(),
					EntityKind: "rider",
					EntityRef:  label,
					Detail:     fmt.Sprintf("journal says rider holds %d but rider_cash_limits shows %d", r.Journal, r.Legacy),
					Amount:     r.Journal - r.Legacy,
				})
			}
			c.finish("rider_cash", "Rider cash held matches journal", "", found)
		}

		// 3. Delivered / completed work after the cutover that never reached the journal.
		{
			grace := now.Add(-2 * time.Minute)
			from := *cutover
			if w := now.AddDate(0, 0, -windowDays); w.After(from) {
				from = w
			}
			var found []ReconIssue
			var orders []struct {
				ID    uuid.UUID `gorm:"column:id"`
				Num   string    `gorm:"column:order_number"`
				Total int64     `gorm:"column:total_amount"`
			}
			if err := db.WithContext(ctx).Raw(`
				SELECT o.id, o.order_number, o.total_amount FROM orders o
				WHERE o.status = 'delivered' AND o.total_amount > 0 AND o.updated_at >= ? AND o.updated_at < ?
				  AND NOT EXISTS (SELECT 1 FROM fin_journal_entries e WHERE e.idempotency_key = 'order_settle:' || o.id::text)
				LIMIT 100`, from, grace).Scan(&orders).Error; err != nil {
				return nil, err
			}
			for _, o := range orders {
				found = append(found, ReconIssue{
					Check:      "settlement_gaps",
					Severity:   SevError,
					Ref:        o.ID.String(),
					EntityKind: "order",
					EntityRef:  o.Num,
					Detail:     fmt.Sprintf("order %s delivered (total %d) but not settled in the journal", o.Num, o.Total),
					Amount:     o.Total,
				})
			}
			var rides []struct {
				ID   uuid.UUID `gorm:"column:id"`
				Fare int64     `gorm:"column:total_fare"`
			}
			if err := db.WithContext(ctx).Raw(`
				SELECT r.id, r.total_fare FROM ride_trips r
				WHERE r.status = 'completed' AND r.driver_id IS NOT NULL AND r.total_fare > 0
				  AND r.completed_at >= ? AND r.completed_at < ?
				  AND NOT EXISTS (SELECT 1 FROM fin_journal_entries e WHERE e.idempotency_key = 'ride_settle:' || r.id::text)
				LIMIT 100`, from, grace).Scan(&rides).Error; err != nil {
				return nil, err
			}
			for _, r := range rides {
				found = append(found, ReconIssue{
					Check:      "settlement_gaps",
					Severity:   SevError,
					Ref:        r.ID.String(),
					EntityKind: "ride",
					EntityRef:  "Ride #" + r.ID.String()[:8],
					Detail:     fmt.Sprintf("ride completed (fare %d) but not settled in the journal", r.Fare),
					Amount:     r.Fare,
				})
			}
			var parcels []struct {
				ID   uuid.UUID `gorm:"column:id"`
				Code string    `gorm:"column:tracking_code"`
				Fee  int64     `gorm:"column:delivery_fee"`
			}
			if err := db.WithContext(ctx).Raw(`
				SELECT p.id, p.tracking_code, p.delivery_fee FROM parcel_orders p
				WHERE p.status = 'delivered' AND p.delivery_fee > 0 AND p.updated_at >= ? AND p.updated_at < ?
				  AND NOT EXISTS (SELECT 1 FROM fin_journal_entries e WHERE e.idempotency_key = 'parcel_settle:' || p.id::text)
				LIMIT 100`, from, grace).Scan(&parcels).Error; err != nil {
				return nil, err
			}
			for _, p := range parcels {
				found = append(found, ReconIssue{
					Check:      "settlement_gaps",
					Severity:   SevError,
					Ref:        p.ID.String(),
					EntityKind: "parcel",
					EntityRef:  p.Code,
					Detail:     fmt.Sprintf("parcel %s delivered (fee %d) but not settled in the journal", p.Code, p.Fee),
					Amount:     p.Fee,
				})
			}
			c.finish("settlement_gaps", "Delivered work is settled", "", found)
		}
	}

	// 4. payouts_clearing vs completed payouts since payouts started being journaled.
	{
		var first struct {
			T *time.Time `gorm:"column:t"`
		}
		if err := db.WithContext(ctx).Raw(`
			SELECT MIN(created_at) AS t FROM fin_journal_lines WHERE account = 'payouts_clearing'`).Scan(&first).Error; err != nil {
			return nil, err
		}
		if first.T == nil {
			c.skip("payouts_clearing", "Payouts clearing matches completed payouts", "Payouts are not journaled yet")
		} else {
			jBal, err := AccountBalance(ctx, db, AccPayoutsClearing, nil)
			if err != nil {
				return nil, err
			}
			var held int64
			if err := db.WithContext(ctx).Raw(`
				SELECT (SELECT COALESCE(SUM(p.amount),0) FROM merchant_payouts p
				        WHERE p.status IN (` + HeldStatusesSQL + `)
				          AND EXISTS (SELECT 1 FROM fin_journal_entries e WHERE e.idempotency_key = 'payout:hold:merchant:' || p.id::text))
				     + (SELECT COALESCE(SUM(r.amount),0) FROM driver_cashout_requests r
				        WHERE r.status IN (` + HeldStatusesSQL + `)
				          AND EXISTS (SELECT 1 FROM fin_journal_entries e WHERE e.idempotency_key = 'payout:hold:rider:' || r.id::text))`).Row().Scan(&held); err != nil {
				return nil, err
			}
			var found []ReconIssue
			if jBal != held {
				found = append(found, ReconIssue{
					Check:      "payouts_clearing",
					Severity:   SevWarning,
					Ref:        "payouts_clearing",
					EntityKind: "payout",
					EntityRef:  "Clearing Account",
					Detail:     fmt.Sprintf("journal payouts_clearing %d vs payouts still on hold %d", jBal, held),
					Amount:     jBal - held,
				})
			}
			c.finish("payouts_clearing", "Payouts clearing matches completed payouts", "", found)
		}
	}

	return rep, nil
}

// RunReconciliation executes Reconcile and stores the outcome in fin_reconciliation_runs.
func RunReconciliation(ctx context.Context, db *gorm.DB, windowDays int, trigger string) (*ReconRun, error) {
	if trigger != "manual" {
		trigger = "scheduled"
	}
	if windowDays <= 0 || windowDays > 365 {
		windowDays = 7
	}
	run := &ReconRun{ID: uuid.New(), StartedAt: time.Now().UTC(), WindowDays: windowDays, Status: "running", Trigger: trigger}
	if err := db.WithContext(ctx).Exec(`
		INSERT INTO fin_reconciliation_runs (id, started_at, window_days, status, trigger) VALUES (?, ?, ?, 'running', ?)`,
		run.ID, run.StartedAt, windowDays, trigger).Error; err != nil {
		return nil, err
	}
	rep, err := Reconcile(ctx, db, windowDays)
	finished := time.Now().UTC()
	run.FinishedAt = &finished
	if err != nil {
		run.Status = "error"
		run.Report = ReconReport{WindowDays: windowDays, Issues: []ReconIssue{{Check: "run", Severity: SevError, Detail: err.Error()}}, Checks: []ReconCheck{}, IssueCount: 1, GeneratedAt: finished}
		run.IssueCount = 1
	} else {
		run.Report = *rep
		run.IssueCount = rep.IssueCount
		run.Status = "ok"
		if rep.IssueCount > 0 {
			run.Status = "issues"
		}
	}
	raw, _ := json.Marshal(run.Report)
	if uErr := db.WithContext(ctx).Exec(`
		UPDATE fin_reconciliation_runs SET finished_at = ?, status = ?, issue_count = ?, report = ?::jsonb WHERE id = ?`,
		finished, run.Status, run.IssueCount, string(raw), run.ID).Error; uErr != nil {
		return nil, uErr
	}
	return run, nil
}

type reconRunRow struct {
	ID         uuid.UUID  `gorm:"column:id"`
	StartedAt  time.Time  `gorm:"column:started_at"`
	FinishedAt *time.Time `gorm:"column:finished_at"`
	WindowDays int        `gorm:"column:window_days"`
	Status     string     `gorm:"column:status"`
	IssueCount int        `gorm:"column:issue_count"`
	Trigger    string     `gorm:"column:trigger"`
	Report     []byte     `gorm:"column:report"`
}

func (r reconRunRow) toRun(withReport bool) ReconRun {
	run := ReconRun{ID: r.ID, StartedAt: r.StartedAt, FinishedAt: r.FinishedAt, WindowDays: r.WindowDays,
		Status: r.Status, IssueCount: r.IssueCount, Trigger: r.Trigger}
	if withReport {
		_ = json.Unmarshal(r.Report, &run.Report)
	}
	return run
}

// ListReconRuns returns the latest runs (without full reports).
func ListReconRuns(ctx context.Context, db *gorm.DB, limit int) ([]ReconRun, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	var rows []reconRunRow
	if err := db.WithContext(ctx).Raw(`
		SELECT id, started_at, finished_at, window_days, status, issue_count, trigger, '{}'::jsonb AS report
		FROM fin_reconciliation_runs ORDER BY started_at DESC LIMIT ?`, limit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]ReconRun, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.toRun(false))
	}
	return out, nil
}

// GetReconRun returns one run with its full report.
func GetReconRun(ctx context.Context, db *gorm.DB, id uuid.UUID) (*ReconRun, error) {
	var rows []reconRunRow
	if err := db.WithContext(ctx).Raw(`
		SELECT id, started_at, finished_at, window_days, status, issue_count, trigger, report
		FROM fin_reconciliation_runs WHERE id = ?`, id).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	run := rows[0].toRun(true)
	return &run, nil
}

// LastRunAt returns when the most recent finished run started (zero time if none).
func LastRunAt(ctx context.Context, db *gorm.DB) time.Time {
	var ts struct {
		T *time.Time `gorm:"column:t"`
	}
	_ = db.WithContext(ctx).Raw(`SELECT MAX(started_at) AS t FROM fin_reconciliation_runs WHERE status <> 'running'`).Scan(&ts).Error
	if ts.T == nil {
		return time.Time{}
	}
	return *ts.T
}
