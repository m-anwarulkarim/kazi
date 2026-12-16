package importexport

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/search"
)

const (
	batchSize     = 500
	asyncMinRows  = 2000
	commitTimeout = 30 * time.Minute
	previewTTL    = 2 * time.Hour
)

// jobRecord is one import_jobs row as the commit path needs it.
type jobRecord struct {
	ID         uuid.UUID  `gorm:"column:id"`
	UserID     uuid.UUID  `gorm:"column:user_id"`
	MerchantID *uuid.UUID `gorm:"column:merchant_id"`
	Dataset    string     `gorm:"column:dataset"`
	Status     string     `gorm:"column:status"`
	Total      int        `gorm:"column:total_rows"`
	ValidRows  int        `gorm:"column:valid_rows"`
	ErrorCount int        `gorm:"column:error_count"`
	Rows       string     `gorm:"column:rows"`
	CreatedAt  time.Time  `gorm:"column:created_at"`
}

// CommitResult is returned right after the commit request.
type CommitResult struct {
	JobID uuid.UUID `json:"job_id"`
	Async bool      `json:"async"`
	Job   *JobView  `json:"job"`
}

// Commit applies a previewed job. It is idempotent: the job is claimed with a single UPDATE, so a
// second request for the same job gets "already_processed" instead of importing twice.
func (s *Service) Commit(ctx context.Context, a Actor, jobID uuid.UUID, skipInvalid bool) (*CommitResult, error) {
	var job jobRecord
	err := s.db.WithContext(ctx).Raw(`
		SELECT id, user_id, merchant_id, dataset, status, total_rows, created_at, rows,
		       jsonb_array_length(rows) AS valid_rows, jsonb_array_length(errors) AS error_count
		FROM import_jobs WHERE id = ? AND user_id = ?`, jobID, a.UserID).Scan(&job).Error
	if err != nil || job.ID == uuid.Nil {
		return nil, fileErr("job_not_found", "Import not found", "")
	}
	if job.Status != "previewed" {
		return nil, fileErr("already_processed", "This import was already applied", "")
	}
	if time.Since(job.CreatedAt) > previewTTL {
		return nil, fileErr("preview_expired", "This preview expired. Upload the file again", "")
	}
	if job.ErrorCount > 0 && !skipInvalid {
		return nil, fileErr("has_errors", "Fix the errors or choose to skip invalid rows", "")
	}
	if job.ValidRows == 0 {
		return nil, fileErr("nothing_to_import", "There are no valid rows to import", "")
	}

	async := job.ValidRows > asyncMinRows
	status := "running"
	if async {
		status = "queued"
	}
	res := s.db.WithContext(ctx).Exec(`
		UPDATE import_jobs SET status = ?, skip_invalid = ?, skipped_count = ?
		WHERE id = ? AND user_id = ? AND status = 'previewed'`, status, skipInvalid, job.ErrorCount, jobID, a.UserID)
	if res.Error != nil {
		return nil, fmt.Errorf("claim import job: %w", res.Error)
	}
	if res.RowsAffected != 1 {
		return nil, fileErr("already_processed", "This import was already applied", "")
	}

	run := func() {
		rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), commitTimeout)
		defer cancel()
		s.execute(rctx, job, a)
	}
	if async {
		go run()
		view, _ := s.GetJob(ctx, a, jobID)
		return &CommitResult{JobID: jobID, Async: true, Job: view}, nil
	}
	run()
	view, err := s.GetJob(ctx, a, jobID)
	if err != nil {
		return nil, err
	}
	return &CommitResult{JobID: jobID, Job: view}, nil
}

// tally accumulates the result of a run.
type tally struct {
	created, updated, failed int
	ids                      []uuid.UUID
	errs                     []RowError
}

// execute runs the upserts and always leaves the job in a final state.
func (s *Service) execute(ctx context.Context, job jobRecord, a Actor) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[importexport] job %s panic: %v", job.ID, r)
			s.finishJob(job.ID, tally{}, fmt.Sprintf("internal error: %v", r))
		}
	}()
	_ = s.db.WithContext(ctx).Exec(`UPDATE import_jobs SET status = 'running' WHERE id = ?`, job.ID).Error

	var t tally
	var failure string
	switch job.Dataset {
	case "products":
		t, failure = runRows[productRow](ctx, s, job, func(tx *gorm.DB, r productRow) (uuid.UUID, bool, error) {
			return upsertProduct(tx, *job.MerchantID, r)
		}, func(r productRow) int { return r.Row })
	case "categories":
		t, failure = runRows[categoryRow](ctx, s, job, func(tx *gorm.DB, r categoryRow) (uuid.UUID, bool, error) {
			return upsertCategory(tx, *job.MerchantID, r)
		}, func(r categoryRow) int { return r.Row })
	case "coupons":
		t, failure = runRows[couponRow](ctx, s, job, func(tx *gorm.DB, r couponRow) (uuid.UUID, bool, error) {
			return upsertCoupon(tx, job.UserID, r)
		}, func(r couponRow) int { return r.Row })
	default:
		failure = "unknown dataset"
	}
	s.finishJob(job.ID, t, failure)
	if job.MerchantID != nil && (job.Dataset == "products" || job.Dataset == "categories") {
		s.refreshCatalog(ctx, *job.MerchantID, t.ids, job.Dataset == "products")
	}
	s.audit(ctx, a.UserID, "import", job.Dataset, job.ID, fmt.Sprintf("created %d, updated %d, failed %d", t.created, t.updated, t.failed))
}

// runRows decodes the stored rows and upserts them in batches. A failed batch is retried row by
// row so one bad row cannot sink 499 good ones.
func runRows[T any](ctx context.Context, s *Service, job jobRecord, upsert func(*gorm.DB, T) (uuid.UUID, bool, error), rowNo func(T) int) (tally, string) {
	var rows []T
	if err := json.Unmarshal([]byte(job.Rows), &rows); err != nil {
		return tally{}, "stored rows could not be read"
	}
	var t tally
	for start := 0; start < len(rows); start += batchSize {
		if ctx.Err() != nil {
			return t, "timed out before all rows were processed"
		}
		batch := rows[start:min(start+batchSize, len(rows))]
		var bt tally
		err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			bt = tally{}
			for _, r := range batch {
				id, inserted, err := upsert(tx, r)
				if err != nil {
					return err
				}
				bt.record(id, inserted)
			}
			return nil
		})
		if err != nil {
			bt = tally{}
			for _, r := range batch {
				var one tally
				rerr := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
					id, inserted, err := upsert(tx, r)
					if err == nil {
						one.record(id, inserted)
					}
					return err
				})
				if rerr != nil {
					log.Printf("[importexport] job %s row %d: %v", job.ID, rowNo(r), rerr)
					bt.failed++
					bt.errs = append(bt.errs, RowError{Row: rowNo(r), Code: "save_failed", En: "This row could not be saved", Bn: ""})
					continue
				}
				bt.created += one.created
				bt.updated += one.updated
				bt.ids = append(bt.ids, one.ids...)
			}
		}
		t.created += bt.created
		t.updated += bt.updated
		t.failed += bt.failed
		t.ids = append(t.ids, bt.ids...)
		t.errs = append(t.errs, bt.errs...)
		_ = s.db.WithContext(ctx).Exec(`UPDATE import_jobs SET created_count = ?, updated_count = ?, failed_count = ? WHERE id = ?`,
			t.created, t.updated, t.failed, job.ID).Error
	}
	return t, ""
}

func (t *tally) record(id uuid.UUID, inserted bool) {
	if inserted {
		t.created++
	} else {
		t.updated++
	}
	t.ids = append(t.ids, id)
}

func (s *Service) finishJob(id uuid.UUID, t tally, failure string) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	status := "done"
	var reason any
	if failure != "" {
		status, reason = "failed", failure
	}
	if t.errs == nil {
		t.errs = []RowError{}
	}
	errsJSON, _ := json.Marshal(t.errs)
	if err := s.db.WithContext(ctx).Exec(`
		UPDATE import_jobs SET status = ?, failure_reason = ?, created_count = ?, updated_count = ?, failed_count = ?,
		       errors = (errors || ?::text::jsonb), finished_at = now() WHERE id = ?`,
		status, reason, t.created, t.updated, t.failed, string(errsJSON), id).Error; err != nil {
		log.Printf("[importexport] finish job %s: %v", id, err)
	}
}

// refreshCatalog clears the cached menu and re-indexes imported products in search.
func (s *Service) refreshCatalog(ctx context.Context, merchantID uuid.UUID, productIDs []uuid.UUID, products bool) {
	if s.rdb != nil {
		_ = s.rdb.Del(ctx, fmt.Sprintf("rest:menu:%s", merchantID), fmt.Sprintf("restaurant:menu:%s", merchantID)).Err()
	}
	if !products || s.search == nil || len(productIDs) == 0 {
		return
	}
	for start := 0; start < len(productIDs); start += batchSize {
		ids := productIDs[start:min(start+batchSize, len(productIDs))]
		var rows []struct {
			ID          uuid.UUID
			CategoryID  *uuid.UUID
			Name        string
			Description *string
			Sku         *string
			Price       int64
			Status      string
			IsAvailable bool
			SortOrder   int
			CreatedAt   time.Time
		}
		if err := s.db.WithContext(ctx).Raw(`
			SELECT id, category_id, name, description, sku, price, status, COALESCE(is_available,true) AS is_available,
			       COALESCE(sort_order,0) AS sort_order, created_at FROM products WHERE id IN ?`, ids).Scan(&rows).Error; err != nil {
			log.Printf("[importexport] reindex read: %v", err)
			return
		}
		docs := make([]search.ProductDoc, 0, len(rows))
		for _, r := range rows {
			d := search.ProductDoc{ID: r.ID.String(), MerchantID: merchantID.String(), Name: r.Name, Price: r.Price,
				Status: r.Status, IsAvailable: r.IsAvailable, SortOrder: r.SortOrder, CreatedAt: r.CreatedAt.Format(time.RFC3339)}
			if r.CategoryID != nil {
				d.CategoryID = r.CategoryID.String()
			}
			if r.Description != nil {
				d.Description = *r.Description
			}
			if r.Sku != nil {
				d.SKU = *r.Sku
			}
			docs = append(docs, d)
		}
		if err := s.search.IndexProducts(docs); err != nil {
			log.Printf("[importexport] reindex: %v", err)
		}
	}
}

// audit records an import/export in the admin activity log.
func (s *Service) audit(ctx context.Context, actor uuid.UUID, kind, dataset string, id uuid.UUID, detail string) {
	var u struct {
		FullName string `gorm:"column:full_name"`
		Role     string `gorm:"column:role"`
	}
	_ = s.db.WithContext(ctx).Raw(`SELECT full_name, role FROM users WHERE id = ?`, actor).Scan(&u).Error
	badge, color := "IMPORT", "bg-indigo-100 text-indigo-700 border-indigo-300"
	if kind == "export" {
		badge, color = "EXPORT", "bg-emerald-100 text-emerald-700 border-emerald-300"
	}
	err := s.db.WithContext(ctx).Exec(`
		INSERT INTO activity_logs (id, user_id, user_name, user_role, action, details, entity_type, entity_id, badge, badge_color, created_at)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, ?, ?, ?, now())`,
		actor, u.FullName, u.Role, kind+"_"+dataset, detail, kind, id.String(), badge, color).Error
	if err != nil {
		log.Printf("[importexport] audit %s %s: %v", kind, dataset, err)
	}
}

// Audit is used by the HTTP layer for exports.
func (s *Service) Audit(ctx context.Context, actor uuid.UUID, kind, dataset, detail string) {
	s.audit(ctx, actor, kind, dataset, uuid.New(), detail)
}

var errNoMerchant = errors.New("no merchant for user")

// MerchantForUser resolves the merchant row that belongs to a signed-in merchant owner or active staff member.
func (s *Service) MerchantForUser(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	if managedID, ok := middleware.GetManagedMerchantID(ctx); ok {
		return managedID, nil
	}
	var id uuid.UUID
	err := s.db.WithContext(ctx).Raw(
		`SELECT id FROM merchants WHERE user_id = ? AND deleted_at IS NULL ORDER BY created_at LIMIT 1`, userID).Row().Scan(&id)
	if err == nil && id != uuid.Nil {
		return id, nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, fmt.Errorf("find merchant: %w", err)
	}
	err = s.db.WithContext(ctx).Raw(
		`SELECT ms.merchant_id FROM merchant_staff ms
		 JOIN merchants m ON m.id = ms.merchant_id AND m.deleted_at IS NULL
		 WHERE ms.user_id = ? AND ms.is_active = true AND COALESCE(ms.status, 'active') = 'active'
		 ORDER BY ms.created_at ASC LIMIT 1`, userID).Row().Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return uuid.Nil, errNoMerchant
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("find merchant staff: %w", err)
	}
	return id, nil
}
