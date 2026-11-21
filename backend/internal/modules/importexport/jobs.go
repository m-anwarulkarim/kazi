package importexport

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
)

// JobView is an import job as the UI shows it.
type JobView struct {
	ID            uuid.UUID  `json:"id" gorm:"column:id"`
	Dataset       string     `json:"dataset" gorm:"column:dataset"`
	FileName      string     `json:"file_name" gorm:"column:file_name"`
	Status        string     `json:"status" gorm:"column:status"`
	Total         int        `json:"total" gorm:"column:total_rows"`
	Created       int        `json:"created" gorm:"column:created_count"`
	Updated       int        `json:"updated" gorm:"column:updated_count"`
	Skipped       int        `json:"skipped" gorm:"column:skipped_count"`
	Failed        int        `json:"failed" gorm:"column:failed_count"`
	FailureReason *string    `json:"failure_reason" gorm:"column:failure_reason"`
	ErrorCount    int        `json:"error_count" gorm:"column:error_count"`
	CreatedAt     time.Time  `json:"created_at" gorm:"column:created_at"`
	FinishedAt    *time.Time `json:"finished_at" gorm:"column:finished_at"`
}

const jobCols = `id, dataset, file_name, status, total_rows, created_count, updated_count, skipped_count, failed_count,
	failure_reason, jsonb_array_length(errors) AS error_count, created_at, finished_at`

// ListJobs returns the caller's most recent imports.
func (s *Service) ListJobs(ctx context.Context, a Actor) ([]JobView, error) {
	out := []JobView{}
	if err := s.db.WithContext(ctx).Raw(`SELECT `+jobCols+` FROM import_jobs WHERE user_id = ? ORDER BY created_at DESC LIMIT 50`, a.UserID).Scan(&out).Error; err != nil {
		return nil, fmt.Errorf("list import jobs: %w", err)
	}
	return out, nil
}

// GetJob returns one of the caller's jobs (used for progress polling).
func (s *Service) GetJob(ctx context.Context, a Actor, id uuid.UUID) (*JobView, error) {
	var v JobView
	if err := s.db.WithContext(ctx).Raw(`SELECT `+jobCols+` FROM import_jobs WHERE id = ? AND user_id = ?`, id, a.UserID).Scan(&v).Error; err != nil {
		return nil, fmt.Errorf("load import job: %w", err)
	}
	if v.ID == uuid.Nil {
		return nil, fileErr("job_not_found", "Import not found", "ইমপোর্টটি পাওয়া যায়নি")
	}
	return &v, nil
}

// WriteErrorReport streams the job's row errors as a CSV file.
func (s *Service) WriteErrorReport(ctx context.Context, a Actor, id uuid.UUID, w http.ResponseWriter) error {
	var raw string
	if err := s.db.WithContext(ctx).Raw(`SELECT errors::text FROM import_jobs WHERE id = ? AND user_id = ?`, id, a.UserID).Scan(&raw).Error; err != nil {
		return fmt.Errorf("load import errors: %w", err)
	}
	if raw == "" {
		return fileErr("job_not_found", "Import not found", "ইমপোর্টটি পাওয়া যায়নি")
	}
	var errs []RowError
	_ = json.Unmarshal([]byte(raw), &errs)
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="import-errors-`+id.String()[:8]+`.csv"`)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte("\xEF\xBB\xBF"))
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"row", "column", "code", "message_en", "message_bn"})
	for _, e := range errs {
		_ = cw.Write([]string{strconv.Itoa(e.Row), SafeCell(e.Column), e.Code, SafeCell(e.En), SafeCell(e.Bn)})
	}
	cw.Flush()
	return cw.Error()
}

// WriteTemplate sends a header row plus example rows for an importable dataset.
func WriteTemplate(w http.ResponseWriter, key string, admin bool, format string) error {
	ds, ok := findImportDataset(key, admin)
	if !ok {
		return fileErr("unknown_dataset", "This dataset cannot be imported", "এই ডেটাসেট ইমপোর্ট করা যায় না")
	}
	name := fmt.Sprintf("kazi-%s-template.%s", key, format)
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Cache-Control", "no-store")
	if format == "xlsx" {
		f := excelize.NewFile()
		defer f.Close()
		const sheet = "Sheet1"
		grid := append([][]string{ds.headers()}, ds.examples...)
		for r, row := range grid {
			for c, v := range row {
				cell, _ := excelize.CoordinatesToCellName(c+1, r+1)
				_ = f.SetCellStr(sheet, cell, v)
			}
		}
		w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		return f.Write(w)
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	_, _ = w.Write([]byte("\xEF\xBB\xBF"))
	cw := csv.NewWriter(w)
	_ = cw.Write(ds.headers())
	for _, row := range ds.examples {
		_ = cw.Write(row)
	}
	cw.Flush()
	return cw.Error()
}
