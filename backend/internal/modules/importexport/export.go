package importexport

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"

	"github.com/kazi/delivery-platform/internal/search"
)

// Service owns the database access for exports and imports.
type Service struct {
	db          *gorm.DB
	rdb         *redis.Client
	search      *search.SearchClient
	storageBase string
}

// NewService wires the service. rdb and searchClient may be nil (cache/search side effects are skipped).
func NewService(db *gorm.DB, rdb *redis.Client, searchClient *search.SearchClient, storageBase string) *Service {
	return &Service{db: db, rdb: rdb, search: searchClient, storageBase: storageBase}
}

// ErrTooManyRows is returned when an export would exceed the row cap.
var ErrTooManyRows = errors.New("export exceeds row limit")

func rowCap(format string) int {
	if format == "xlsx" {
		return maxXLSXRows
	}
	return maxCSVRows
}

// CountRows returns how many rows the export would contain (capped at limit+1).
func (s *Service) CountRows(ctx context.Context, key string, sc scope, f exportFilter, format string) (int, int, error) {
	spec, ok := datasetSpec(key, sc.Admin)
	if !ok {
		return 0, 0, fmt.Errorf("unknown dataset %q", key)
	}
	limit := rowCap(format)
	sql, args := spec.countSQL(sc, f, limit)
	var n int
	if err := s.db.WithContext(ctx).Raw(sql, args...).Scan(&n).Error; err != nil {
		return 0, 0, fmt.Errorf("count export rows: %w", err)
	}
	return n, limit, nil
}

// StreamExport writes the dataset to w as CSV (UTF-8 with BOM) or XLSX, row by row.
func (s *Service) StreamExport(ctx context.Context, w http.ResponseWriter, key string, sc scope, f exportFilter, format string) (int, error) {
	spec, ok := datasetSpec(key, sc.Admin)
	if !ok {
		return 0, fmt.Errorf("unknown dataset %q", key)
	}
	n, limit, err := s.CountRows(ctx, key, sc, f, format)
	if err != nil {
		return 0, err
	}
	if n > limit {
		return 0, ErrTooManyRows
	}
	sql, args := spec.streamSQL(sc, f)
	rows, err := s.db.WithContext(ctx).Raw(sql, args...).Rows()
	if err != nil {
		return 0, fmt.Errorf("run export query: %w", err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return 0, fmt.Errorf("read export columns: %w", err)
	}

	name := fmt.Sprintf("kazi-%s-%s.%s", key, time.Now().In(dhaka).Format("20060102-1504"), format)
	h := w.Header()
	h.Set("Content-Disposition", `attachment; filename="`+name+`"`)
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")

	if format == "xlsx" {
		return writeXLSX(w, rows, cols)
	}
	return writeCSV(w, rows, cols)
}

type rowSource interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}

func scanRow(rows rowSource, n int) ([]any, error) {
	vals := make([]any, n)
	ptrs := make([]any, n)
	for i := range vals {
		ptrs[i] = &vals[i]
	}
	if err := rows.Scan(ptrs...); err != nil {
		return nil, err
	}
	for i := range vals {
		vals[i] = cellValue(vals[i])
	}
	return vals, nil
}

func writeCSV(w http.ResponseWriter, rows rowSource, cols []string) (int, error) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	if _, err := w.Write([]byte("\xEF\xBB\xBF")); err != nil { // BOM so Excel opens Bengali correctly
		return 0, err
	}
	cw := csv.NewWriter(w)
	if err := cw.Write(cols); err != nil {
		return 0, err
	}
	flusher, _ := w.(http.Flusher)
	count := 0
	rec := make([]string, len(cols))
	for rows.Next() {
		vals, err := scanRow(rows, len(cols))
		if err != nil {
			return count, fmt.Errorf("scan export row: %w", err)
		}
		for i, v := range vals {
			rec[i] = csvText(v)
		}
		if err := cw.Write(rec); err != nil {
			return count, err
		}
		count++
		if count%500 == 0 {
			cw.Flush()
			if flusher != nil {
				flusher.Flush()
			}
		}
	}
	cw.Flush()
	if err := rows.Err(); err != nil {
		return count, fmt.Errorf("read export rows: %w", err)
	}
	return count, cw.Error()
}

func writeXLSX(w http.ResponseWriter, rows rowSource, cols []string) (int, error) {
	f := excelize.NewFile()
	defer f.Close()
	const sheet = "Sheet1"
	sw, err := f.NewStreamWriter(sheet)
	if err != nil {
		return 0, fmt.Errorf("start xlsx: %w", err)
	}
	bold, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	head := make([]any, len(cols))
	for i, c := range cols {
		head[i] = excelize.Cell{StyleID: bold, Value: c}
	}
	if err := sw.SetRow("A1", head); err != nil {
		return 0, err
	}
	count := 0
	for rows.Next() {
		vals, err := scanRow(rows, len(cols))
		if err != nil {
			return count, fmt.Errorf("scan export row: %w", err)
		}
		cell, _ := excelize.CoordinatesToCellName(1, count+2)
		if err := sw.SetRow(cell, vals); err != nil {
			return count, err
		}
		count++
	}
	if err := rows.Err(); err != nil {
		return count, fmt.Errorf("read export rows: %w", err)
	}
	if err := sw.Flush(); err != nil {
		return count, err
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	return count, f.Write(w)
}
