package importexport

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// Actor is the authenticated caller. MerchantID is only set for merchants and always comes from
// the merchants table (looked up by the JWT user), never from the request.
type Actor struct {
	UserID     uuid.UUID
	Admin      bool
	MerchantID uuid.UUID
}

func (a Actor) roleName() string {
	if a.Admin {
		return "admin"
	}
	return "merchant"
}

const (
	sampleRows      = 50
	maxStoredErrors = 5000
	maxShownErrors  = 200
)

// PreviewRow is one line of the preview table.
type PreviewRow struct {
	Row    int               `json:"row"`
	OK     bool              `json:"ok"`
	Action string            `json:"action,omitempty"` // create | update
	Values map[string]string `json:"values"`
	Errors []RowError        `json:"errors,omitempty"`
}

// PreviewResult is the dry-run answer; nothing is written except the job row.
type PreviewResult struct {
	JobID      uuid.UUID    `json:"job_id"`
	Dataset    string       `json:"dataset"`
	Total      int          `json:"total"`
	Valid      int          `json:"valid"`
	Invalid    int          `json:"invalid"`
	Create     int          `json:"create"`
	Update     int          `json:"update"`
	ErrorCount int          `json:"error_count"`
	Errors     []RowError   `json:"errors"`
	Sample     []PreviewRow `json:"sample"`
	Truncated  bool         `json:"errors_truncated"`
}

type outcome struct {
	row     int
	vals    []string
	errs    []RowError
	key     string
	payload any
}

// Preview validates the upload against the dataset and stores the valid rows for a later commit.
// merchantID is the target store when an admin imports products or categories.
func (s *Service) Preview(ctx context.Context, a Actor, key string, merchantID uuid.UUID, fileName string, data []byte) (*PreviewResult, error) {
	ds, ok := findImportDataset(key, a.Admin)
	if !ok {
		return nil, fileErr("unknown_dataset", "This dataset cannot be imported", "এই ডেটাসেট ইমপোর্ট করা যায় না")
	}
	target := uuid.Nil
	if ds.NeedsMerchant {
		target = a.MerchantID
		if a.Admin {
			target = merchantID
		}
		if err := s.requireMerchant(ctx, target); err != nil {
			return nil, err
		}
	}
	pf, perr := parseUpload(fileName, data)
	if perr != nil {
		return nil, perr
	}
	have := map[string]bool{}
	for _, h := range pf.Headers {
		have[h] = true
	}
	for _, c := range ds.Columns {
		if c.Required && !have[c.Name] {
			return nil, fileErr("missing_column", "Missing column: "+c.Name, "কলাম নেই: "+c.Name)
		}
	}

	outs, err := s.validateAll(ctx, ds, target, pf)
	if err != nil {
		return nil, err
	}
	res, payloads, errs := s.summarise(ctx, ds, target, pf, outs)

	if payloads == nil {
		payloads = []any{}
	}
	rowsJSON, _ := json.Marshal(payloads)
	stored := errs
	if stored == nil {
		stored = []RowError{}
	}
	if len(stored) > maxStoredErrors {
		stored = stored[:maxStoredErrors]
	}
	errsJSON, _ := json.Marshal(stored)
	var tgt any
	if target != uuid.Nil {
		tgt = target
	}
	if err := s.db.WithContext(ctx).Raw(`
		INSERT INTO import_jobs (user_id, role, merchant_id, dataset, file_name, total_rows, rows, errors)
		VALUES (?, ?, ?, ?, ?, ?, ?::text::jsonb, ?::text::jsonb) RETURNING id`,
		a.UserID, a.roleName(), tgt, key, truncate(fileName, 255), res.Total, string(rowsJSON), string(errsJSON)).
		Row().Scan(&res.JobID); err != nil {
		return nil, fmt.Errorf("store import job: %w", err)
	}
	res.Dataset = key
	return res, nil
}

func truncate(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func (s *Service) requireMerchant(ctx context.Context, id uuid.UUID) *importError {
	if id == uuid.Nil {
		return fileErr("merchant_required", "Choose the store to import into", "কোন স্টোরে ইমপোর্ট হবে তা বেছে নিন")
	}
	var ok bool
	if err := s.db.WithContext(ctx).Raw(`SELECT EXISTS(SELECT 1 FROM merchants WHERE id = ? AND deleted_at IS NULL)`, id).Scan(&ok).Error; err != nil || !ok {
		return fileErr("merchant_not_found", "That store was not found", "স্টোরটি পাওয়া যায়নি")
	}
	return nil
}

// validateAll validates every row and flags duplicates inside the file.
func (s *Service) validateAll(ctx context.Context, ds *ImportDataset, target uuid.UUID, pf *parsedFile) ([]outcome, error) {
	var cats map[string]uuid.UUID
	if ds.Key == "products" {
		var err error
		if cats, err = s.loadCategories(ctx, target); err != nil {
			return nil, err
		}
	}
	outs := make([]outcome, len(pf.Rows))
	firstSeen := map[string]int{}
	for i, vals := range pf.Rows {
		rr := newRowReader(pf.Headers, vals, pf.RowNums[i])
		o := outcome{row: pf.RowNums[i], vals: vals}
		switch ds.Key {
		case "products":
			p := validateProduct(rr, cats, s.storageBase)
			o.key, o.payload = p.SKU, p
		case "categories":
			c := validateCategory(rr)
			o.key, o.payload = strings.ToLower(c.Name), c
		case "coupons":
			c := validateCoupon(rr)
			o.key, o.payload = c.Code, c
		}
		if o.key != "" {
			if first, dup := firstSeen[o.key]; dup {
				rr.fail(ds.Columns[0].Name, "duplicate_in_file", fmt.Sprintf("Duplicate of row %d in this file", first), fmt.Sprintf("এই ফাইলের %d নম্বর সারির সাথে ডুপ্লিকেট", first))
			} else {
				firstSeen[o.key] = o.row
			}
		}
		o.errs = rr.errs
		outs[i] = o
	}
	return outs, nil
}

func (s *Service) loadCategories(ctx context.Context, merchantID uuid.UUID) (map[string]uuid.UUID, error) {
	var rows []struct {
		ID   uuid.UUID
		Name string
	}
	if err := s.db.WithContext(ctx).Raw(`SELECT id, name FROM product_categories WHERE merchant_id = ?`, merchantID).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("load categories: %w", err)
	}
	m := make(map[string]uuid.UUID, len(rows))
	for _, r := range rows {
		m[strings.ToLower(r.Name)] = r.ID
	}
	return m, nil
}

// existingKeys returns which of the keys already exist (so the preview can say create vs update).
func (s *Service) existingKeys(ctx context.Context, ds *ImportDataset, target uuid.UUID, keys []string) map[string]bool {
	found := map[string]bool{}
	for start := 0; start < len(keys); start += 1000 {
		end := min(start+1000, len(keys))
		var got []string
		q := s.db.WithContext(ctx)
		switch ds.Key {
		case "products":
			q.Raw(`SELECT sku FROM products WHERE merchant_id = ? AND deleted_at IS NULL AND sku IN ?`, target, keys[start:end]).Scan(&got)
		case "categories":
			q.Raw(`SELECT lower(name) FROM product_categories WHERE merchant_id = ? AND lower(name) IN ?`, target, keys[start:end]).Scan(&got)
		case "coupons":
			q.Raw(`SELECT code FROM coupons WHERE code IN ?`, keys[start:end]).Scan(&got)
		}
		for _, k := range got {
			found[k] = true
		}
	}
	return found
}

// summarise builds the preview, the list of valid payloads to store, and all row errors.
func (s *Service) summarise(ctx context.Context, ds *ImportDataset, target uuid.UUID, pf *parsedFile, outs []outcome) (*PreviewResult, []any, []RowError) {
	var keys []string
	for _, o := range outs {
		if len(o.errs) == 0 {
			keys = append(keys, o.key)
		}
	}
	exists := s.existingKeys(ctx, ds, target, keys)

	res := &PreviewResult{Total: len(outs), Errors: []RowError{}, Sample: []PreviewRow{}}
	var payloads []any
	var allErrs []RowError
	for i, o := range outs {
		ok := len(o.errs) == 0
		action := ""
		if ok {
			res.Valid++
			payloads = append(payloads, o.payload)
			if exists[o.key] {
				action, res.Update = "update", res.Update+1
			} else {
				action, res.Create = "create", res.Create+1
			}
		} else {
			res.Invalid++
			allErrs = append(allErrs, o.errs...)
		}
		if i < sampleRows {
			res.Sample = append(res.Sample, PreviewRow{Row: o.row, OK: ok, Action: action, Values: valuesMap(ds, pf.Headers, o.vals), Errors: o.errs})
		}
	}
	res.ErrorCount = len(allErrs)
	res.Truncated = len(allErrs) > maxShownErrors
	res.Errors = allErrs[:min(len(allErrs), maxShownErrors)]
	return res, payloads, allErrs
}

func valuesMap(ds *ImportDataset, headers, vals []string) map[string]string {
	m := make(map[string]string, len(ds.Columns))
	for i, h := range headers {
		if h != "" && i < len(vals) {
			m[h] = vals[i]
		}
	}
	return m
}
