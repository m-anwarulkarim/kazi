package importexport

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

const (
	exportsPerMinute = 10
	importsPerMinute = 5
	maxRangeDays     = 731
)

var statusRe = regexp.MustCompile(`^[a-z_]{1,30}$`)

// Handler serves the Import / Export menu for admins and merchants.
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

// RegisterAdminRoutes mounts the admin endpoints (call inside the /admin route).
func (h *Handler) RegisterAdminRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Use(middleware.RequireRole("admin", "super_admin"))
		h.mount(p, true)
		p.Get("/import/merchants", h.merchantOptions)
	})
}

// RegisterMerchantRoutes mounts the merchant endpoints (call inside the /merchant route).
func (h *Handler) RegisterMerchantRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Use(middleware.RequireRole("merchant"))
		h.mount(p, false)
	})
}

func (h *Handler) mount(p chi.Router, admin bool) {
	p.Get("/export/datasets", h.wrap(admin, h.datasets))
	p.Get("/export/{dataset}/count", h.wrap(admin, h.exportCount))
	p.Get("/export/{dataset}", h.wrap(admin, h.export))
	p.Get("/import/jobs", h.wrap(admin, h.listJobs))
	p.Get("/import/jobs/{id}", h.wrap(admin, h.getJob))
	p.Get("/import/jobs/{id}/errors", h.wrap(admin, h.jobErrors))
	p.Get("/import/{dataset}/template", h.wrap(admin, h.template))
	p.Post("/import/{dataset}/preview", h.wrap(admin, h.preview))
	p.Post("/import/{dataset}/commit", h.wrap(admin, h.commit))
}

type handlerFunc func(w http.ResponseWriter, r *http.Request, a Actor)

// wrap resolves the caller. A merchant's store always comes from the merchants table.
func (h *Handler) wrap(admin bool, fn handlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a := Actor{UserID: middleware.GetUserID(r), Admin: admin}
		if !admin {
			id, err := h.svc.MerchantForUser(r.Context(), a.UserID)
			if errors.Is(err, errNoMerchant) {
				fail(w, http.StatusForbidden, "no_merchant", "You do not have a store yet", "আপনার কোনো স্টোর নেই")
				return
			}
			if err != nil {
				log.Printf("[importexport] merchant lookup: %v", err)
				fail(w, http.StatusInternalServerError, "server_error", "Something went wrong", "কিছু ভুল হয়েছে")
				return
			}
			a.MerchantID = id
		}
		fn(w, r, a)
	}
}

func fail(w http.ResponseWriter, status int, code, en, bn string) {
	response.Error(w, status, en+" | "+bn, map[string]any{"code": code})
}

var failStatus = map[string]int{
	"job_not_found": http.StatusNotFound, "already_processed": http.StatusConflict, "preview_expired": http.StatusGone,
	"has_errors": http.StatusConflict, "file_too_large": http.StatusRequestEntityTooLarge,
	"unknown_dataset": http.StatusNotFound, "merchant_not_found": http.StatusNotFound,
}

// failErr turns any service error into an API error; internal details are logged, not sent.
func failErr(w http.ResponseWriter, err error) {
	var ie *importError
	if errors.As(err, &ie) {
		status := http.StatusBadRequest
		if s, ok := failStatus[ie.Code]; ok {
			status = s
		}
		fail(w, status, ie.Code, ie.En, ie.Bn)
		return
	}
	log.Printf("[importexport] %v", err)
	fail(w, http.StatusInternalServerError, "server_error", "Something went wrong. Please try again", "কিছু ভুল হয়েছে। আবার চেষ্টা করুন")
}

// limited enforces a per-user, per-minute cap. A Redis outage never blocks the user.
func (h *Handler) limited(w http.ResponseWriter, r *http.Request, kind string, user uuid.UUID, max int64) bool {
	if h.svc.rdb == nil {
		return false
	}
	key := fmt.Sprintf("ie:rl:%s:%s", kind, user)
	n, err := h.svc.rdb.Incr(r.Context(), key).Result()
	if err != nil {
		return false
	}
	if n == 1 {
		_ = h.svc.rdb.Expire(r.Context(), key, time.Minute).Err()
	}
	if n > max {
		fail(w, http.StatusTooManyRequests, "rate_limited", "Too many requests. Wait a minute and try again", "অনেক বেশি অনুরোধ। এক মিনিট পরে আবার চেষ্টা করুন")
		return true
	}
	return false
}

func (h *Handler) datasets(w http.ResponseWriter, _ *http.Request, a Actor) {
	response.Success(w, http.StatusOK, "OK", map[string]any{
		"export": listExportDatasets(a.Admin),
		"import": listImportDatasets(a.Admin),
	})
}

// parseFilter validates the export query string. Dates are Dhaka calendar days.
func parseFilter(r *http.Request, a Actor) (exportFilter, *importError) {
	q := r.URL.Query()
	day := func(key string) (time.Time, bool, *importError) {
		v := q.Get(key)
		if v == "" {
			return time.Time{}, false, nil
		}
		t, err := time.ParseInLocation("2006-01-02", v, dhaka)
		if err != nil {
			return time.Time{}, false, fileErr("invalid_date", key+" must look like 2026-01-31", key+" এর ফরম্যাট 2026-01-31 এর মতো হতে হবে")
		}
		return t, true, nil
	}
	from, hasFrom, err := day("from")
	if err != nil {
		return exportFilter{}, err
	}
	to, hasTo, err := day("to")
	if err != nil {
		return exportFilter{}, err
	}
	now := time.Now().In(dhaka)
	tomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, dhaka)
	switch {
	case hasTo:
		to = to.AddDate(0, 0, 1) // the "to" day is inclusive
	default:
		to = tomorrow
	}
	if !hasFrom {
		from = to.AddDate(0, 0, -30)
	}
	if !to.After(from) {
		return exportFilter{}, fileErr("invalid_range", "The end date must be after the start date", "শেষ তারিখ শুরুর তারিখের পরে হতে হবে")
	}
	if to.Sub(from) > maxRangeDays*24*time.Hour {
		return exportFilter{}, fileErr("range_too_large", "Choose a range of at most 2 years", "সর্বোচ্চ ২ বছরের সময়সীমা বেছে নিন")
	}
	f := exportFilter{From: from, To: to}
	if s := q.Get("status"); s != "" {
		if !statusRe.MatchString(s) {
			return exportFilter{}, fileErr("invalid_status", "Unknown status filter", "স্ট্যাটাস ফিল্টারটি সঠিক নয়")
		}
		f.Status = s
	}
	if a.Admin {
		if m := q.Get("merchant_id"); m != "" {
			id, perr := uuid.Parse(m)
			if perr != nil {
				return exportFilter{}, fileErr("invalid_merchant", "Invalid store", "স্টোরটি সঠিক নয়")
			}
			f.MerchantID = id
		}
		f.IncludeArchived = q.Get("include_archived") == "1"
	}
	return f, nil
}

func exportFormat(r *http.Request) (string, bool) {
	switch v := r.URL.Query().Get("format"); v {
	case "", "csv":
		return "csv", true
	case "xlsx":
		return "xlsx", true
	}
	return "", false
}

func (h *Handler) exportCount(w http.ResponseWriter, r *http.Request, a Actor) {
	key := chi.URLParam(r, "dataset")
	if _, ok := findExportDataset(key, a.Admin); !ok {
		fail(w, http.StatusNotFound, "unknown_dataset", "Unknown dataset", "ডেটাসেটটি চেনা যায়নি")
		return
	}
	f, ferr := parseFilter(r, a)
	format, okFmt := exportFormat(r)
	if ferr != nil || !okFmt {
		if ferr != nil {
			failErr(w, ferr)
		} else {
			fail(w, http.StatusBadRequest, "invalid_format", "Format must be csv or xlsx", "ফরম্যাট csv বা xlsx হতে হবে")
		}
		return
	}
	n, limit, err := h.svc.CountRows(r.Context(), key, scope{Admin: a.Admin, MerchantID: a.MerchantID}, f, format)
	if err != nil {
		failErr(w, err)
		return
	}
	response.Success(w, http.StatusOK, "OK", map[string]any{"count": min(n, limit), "limit": limit, "over_limit": n > limit})
}

func (h *Handler) export(w http.ResponseWriter, r *http.Request, a Actor) {
	key := chi.URLParam(r, "dataset")
	if _, ok := findExportDataset(key, a.Admin); !ok {
		fail(w, http.StatusNotFound, "unknown_dataset", "Unknown dataset", "ডেটাসেটটি চেনা যায়নি")
		return
	}
	f, ferr := parseFilter(r, a)
	if ferr != nil {
		failErr(w, ferr)
		return
	}
	format, okFmt := exportFormat(r)
	if !okFmt {
		fail(w, http.StatusBadRequest, "invalid_format", "Format must be csv or xlsx", "ফরম্যাট csv বা xlsx হতে হবে")
		return
	}
	if h.limited(w, r, "export", a.UserID, exportsPerMinute) {
		return
	}
	n, err := h.svc.StreamExport(r.Context(), w, key, scope{Admin: a.Admin, MerchantID: a.MerchantID}, f, format)
	switch {
	case errors.Is(err, ErrTooManyRows):
		fail(w, http.StatusUnprocessableEntity, "export_too_large", "Too many rows. Narrow the date range or filters", "সারির সংখ্যা অনেক বেশি। তারিখের সীমা বা ফিল্টার ছোট করুন")
	case err != nil && n == 0:
		failErr(w, err)
	case err != nil:
		log.Printf("[importexport] export %s stopped after %d rows: %v", key, n, err)
	default:
		h.svc.Audit(r.Context(), a.UserID, "export", key, fmt.Sprintf("%d rows, %s", n, format))
	}
}

func (h *Handler) template(w http.ResponseWriter, r *http.Request, a Actor) {
	format, ok := exportFormat(r)
	if !ok {
		fail(w, http.StatusBadRequest, "invalid_format", "Format must be csv or xlsx", "ফরম্যাট csv বা xlsx হতে হবে")
		return
	}
	if err := WriteTemplate(w, chi.URLParam(r, "dataset"), a.Admin, format); err != nil {
		failErr(w, err)
	}
}

func (h *Handler) preview(w http.ResponseWriter, r *http.Request, a Actor) {
	if h.limited(w, r, "import", a.UserID, importsPerMinute) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, MaxFileBytes+(1<<20))
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		fail(w, http.StatusRequestEntityTooLarge, "file_too_large", "The file is larger than 5 MB", "ফাইলটি ৫ MB এর বেশি বড়")
		return
	}
	file, hdr, err := r.FormFile("file")
	if err != nil {
		fail(w, http.StatusBadRequest, "file_required", "Choose a file to upload", "আপলোডের জন্য একটি ফাইল বেছে নিন")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, MaxFileBytes+1))
	if err != nil {
		fail(w, http.StatusBadRequest, "unreadable_file", "The file could not be read", "ফাইলটি পড়া যায়নি")
		return
	}
	merchantID := uuid.Nil
	if a.Admin {
		merchantID, _ = uuid.Parse(strings.TrimSpace(r.FormValue("merchant_id")))
	}
	res, perr := h.svc.Preview(r.Context(), a, chi.URLParam(r, "dataset"), merchantID, hdr.Filename, data)
	if perr != nil {
		failErr(w, perr)
		return
	}
	response.Success(w, http.StatusOK, "OK", res)
}

func (h *Handler) commit(w http.ResponseWriter, r *http.Request, a Actor) {
	var body struct {
		JobID       string `json:"job_id"`
		SkipInvalid bool   `json:"skip_invalid"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		fail(w, http.StatusBadRequest, "invalid_request", "Invalid request", "অনুরোধটি সঠিক নয়")
		return
	}
	id, err := uuid.Parse(body.JobID)
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid_request", "Invalid request", "অনুরোধটি সঠিক নয়")
		return
	}
	if v, gerr := h.svc.GetJob(r.Context(), a, id); gerr == nil && v.Dataset != chi.URLParam(r, "dataset") {
		fail(w, http.StatusBadRequest, "dataset_mismatch", "This preview is for a different dataset", "এই প্রিভিউ অন্য ডেটাসেটের")
		return
	}
	res, cerr := h.svc.Commit(r.Context(), a, id, body.SkipInvalid)
	if cerr != nil {
		failErr(w, cerr)
		return
	}
	response.Success(w, http.StatusOK, "OK", res)
}

func (h *Handler) listJobs(w http.ResponseWriter, r *http.Request, a Actor) {
	jobs, err := h.svc.ListJobs(r.Context(), a)
	if err != nil {
		failErr(w, err)
		return
	}
	response.Success(w, http.StatusOK, "OK", jobs)
}

func (h *Handler) getJob(w http.ResponseWriter, r *http.Request, a Actor) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid_request", "Invalid request", "অনুরোধটি সঠিক নয়")
		return
	}
	v, gerr := h.svc.GetJob(r.Context(), a, id)
	if gerr != nil {
		failErr(w, gerr)
		return
	}
	response.Success(w, http.StatusOK, "OK", v)
}

func (h *Handler) jobErrors(w http.ResponseWriter, r *http.Request, a Actor) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		fail(w, http.StatusBadRequest, "invalid_request", "Invalid request", "অনুরোধটি সঠিক নয়")
		return
	}
	if werr := h.svc.WriteErrorReport(r.Context(), a, id, w); werr != nil {
		failErr(w, werr)
	}
}

// merchantOptions lets an admin pick the store to import into.
func (h *Handler) merchantOptions(w http.ResponseWriter, r *http.Request) {
	q := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(strings.TrimSpace(r.URL.Query().Get("q")))
	rows := []struct {
		ID   uuid.UUID `json:"id"`
		Name string    `json:"name"`
	}{}
	err := h.svc.db.WithContext(r.Context()).Raw(`
		SELECT id, business_name AS name FROM merchants
		WHERE deleted_at IS NULL AND (? = '' OR business_name ILIKE ?) ORDER BY business_name LIMIT 50`,
		q, "%"+q+"%").Scan(&rows).Error
	if err != nil {
		failErr(w, err)
		return
	}
	response.Success(w, http.StatusOK, "OK", rows)
}
