package finance

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// AdminHandler serves the admin finance reporting, reconciliation and backfill-preview endpoints.
// Everything is admin-only and read-mostly (a manual reconciliation run is the only write).
type AdminHandler struct {
	db *gorm.DB
}

func NewAdminHandler(db *gorm.DB) *AdminHandler { return &AdminHandler{db: db} }

func (h *AdminHandler) RegisterAdminRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Use(middleware.RequireRole("admin", "super_admin"))
		p.Use(middleware.RequireAdminPermission(h.db, nil, "finance.view"))

		p.Get("/finance/pnl", h.PnL)
		p.Get("/finance/pnl/export", h.PnLExport)
		p.Get("/finance/journal/recent", h.RecentJournal)
		p.Get("/finance/journal/{kind}/{id}", h.EntityJournal)

		p.Get("/finance/reconciliation", h.ListRecon)
		p.With(middleware.RequireAdminPermission(h.db, nil, "finance.edit")).Post("/finance/reconciliation/run", h.RunRecon)
		p.Get("/finance/reconciliation/{id}", h.GetRecon)
		p.With(middleware.RequireAdminPermission(h.db, nil, "finance.approve")).Post("/finance/reconciliation/settle/{kind}/{id}", h.SettleEntity)

		p.Get("/finance/backfill/dry-run", h.BackfillPreview)
		p.With(middleware.RequireAdminPermission(h.db, nil, "finance.approve")).Post("/finance/backfill/apply", h.BackfillApply)
	})
}

func taka(p int64) string {
	neg := ""
	if p < 0 {
		neg = "-"
		p = -p
	}
	return fmt.Sprintf("%s%d.%02d", neg, p/100, p%100)
}

// parseRange reads inclusive from/to dates (YYYY-MM-DD, UTC). Default: the last 30 days incl. today.
// The returned `to` is exclusive (the day after the requested end date).
func parseRange(r *http.Request) (time.Time, time.Time, error) {
	today := dateOf(time.Now())
	from := today.AddDate(0, 0, -29)
	toIncl := today
	if v := r.URL.Query().Get("from"); v != "" {
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			return from, toIncl, fmt.Errorf("from must be YYYY-MM-DD")
		}
		from = t
	}
	if v := r.URL.Query().Get("to"); v != "" {
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			return from, toIncl, fmt.Errorf("to must be YYYY-MM-DD")
		}
		toIncl = t
	}
	if toIncl.Before(from) {
		return from, toIncl, fmt.Errorf("to must not be before from")
	}
	return from, toIncl.AddDate(0, 0, 1), nil
}

func (h *AdminHandler) PnL(w http.ResponseWriter, r *http.Request) {
	from, to, err := parseRange(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	rep, err := BuildReport(r.Context(), h.db, from, to, r.URL.Query().Get("group"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "OK", rep)
}

func writeCSV(w http.ResponseWriter, filename string, header []string, rows [][]string) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	_, _ = w.Write([]byte("\xef\xbb\xbf")) // BOM so Excel reads UTF-8
	cw := csv.NewWriter(w)
	_ = cw.Write(header)
	for _, row := range rows {
		_ = cw.Write(row)
	}
	cw.Flush()
}

// csvSafe neutralises spreadsheet formula injection in text cells.
func csvSafe(s string) string {
	if s != "" && strings.ContainsAny(s[:1], "=+-@\t\r") {
		return "'" + s
	}
	return s
}

func (h *AdminHandler) PnLExport(w http.ResponseWriter, r *http.Request) {
	from, to, err := parseRange(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	rep, err := BuildReport(r.Context(), h.db, from, to, r.URL.Query().Get("group"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	stamp := rep.From + "_" + rep.To
	switch r.URL.Query().Get("kind") {
	case "merchant", "zone", "vehicle":
		kind := r.URL.Query().Get("kind")
		src := rep.ByMerchant
		if kind == "zone" {
			src = rep.ByZone
		} else if kind == "vehicle" {
			src = rep.ByVehicle
		}
		rows := make([][]string, 0, len(src))
		for _, b := range src {
			rows = append(rows, []string{csvSafe(b.Label), b.Key, strconv.FormatInt(b.Orders, 10), taka(b.GOV), taka(b.Commission), taka(b.Fees), taka(b.NetRevenue)})
		}
		writeCSV(w, "kazi-pnl-"+kind+"-"+stamp+".csv", []string{"name", "key", "settled_count", "gross_order_value_bdt", "commission_bdt", "fees_bdt", "net_revenue_bdt"}, rows)
	case "summary":
		rows := [][]string{
			{"gross_order_value", taka(rep.GrossOrderValue)},
			{"commission_revenue", taka(rep.CommissionRevenue)},
			{"commission_food", taka(rep.CommissionFood)},
			{"commission_ride", taka(rep.CommissionRide)},
			{"commission_parcel", taka(rep.CommissionParcel)},
			{"fee_revenue", taka(rep.FeeRevenue)},
			{"service_fee", taka(rep.ServiceFee)},
			{"delivery_share", taka(rep.DeliveryShare)},
			{"other_fees", taka(rep.OtherFees)},
			{"payout_fee_revenue", taka(rep.PayoutFeeRevenue)},
			{"subsidy_expense", taka(rep.Subsidy)},
			{"promo_expense", taka(rep.PromoExpense)},
			{"refunds", taka(rep.Refunds)},
			{"tax_payable_collected", taka(rep.TaxPayable)},
			{"net_platform_profit", taka(rep.NetRevenue)},
			{"take_rate_percent", fmt.Sprintf("%.2f", float64(rep.TakeRateBP)/100)},
			{"liability_merchant_payable", taka(rep.Liabilities.MerchantPayable)},
			{"liability_rider_payable", taka(rep.Liabilities.RiderPayable)},
			{"liability_rider_cash_held", taka(rep.Liabilities.RiderCashLiability)},
			{"liability_tax_payable", taka(rep.Liabilities.TaxPayable)},
			{"payouts_in_flight", taka(rep.Liabilities.PayoutsInFlight)},
		}
		writeCSV(w, "kazi-pnl-summary-"+stamp+".csv", []string{"metric", "value_bdt"}, rows)
	default:
		rows := make([][]string, 0, len(rep.Series))
		for _, p := range rep.Series {
			rows = append(rows, []string{p.Period, strconv.FormatInt(p.Settlements, 10), taka(p.GOV), taka(p.Commission), taka(p.Fees), taka(p.Subsidy), taka(p.Promo), taka(p.NetRevenue)})
		}
		writeCSV(w, "kazi-pnl-"+rep.Group+"-"+stamp+".csv", []string{"period", "settlements", "gross_order_value_bdt", "commission_bdt", "fees_bdt", "subsidy_bdt", "promo_bdt", "net_revenue_bdt"}, rows)
	}
}

func (h *AdminHandler) EntityJournal(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid id")
		return
	}
	out, err := EntityJournalFor(r.Context(), h.db, chi.URLParam(r, "kind"), id)
	if err != nil {
		if err == ErrUnknownKind {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "Could not load journal")
		return
	}
	response.Success(w, http.StatusOK, "OK", out)
}

func (h *AdminHandler) ListRecon(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	runs, err := ListReconRuns(r.Context(), h.db, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not load reconciliation runs")
		return
	}
	response.Success(w, http.StatusOK, "OK", runs)
}

func (h *AdminHandler) GetRecon(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid id")
		return
	}
	run, err := GetReconRun(r.Context(), h.db, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			response.Error(w, http.StatusNotFound, "Run not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Could not load run")
		return
	}
	response.Success(w, http.StatusOK, "OK", run)
}

func (h *AdminHandler) RunRecon(w http.ResponseWriter, r *http.Request) {
	days, _ := strconv.Atoi(r.URL.Query().Get("window_days"))
	run, err := RunReconciliation(r.Context(), h.db, days, "manual")
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Reconciliation failed")
		return
	}
	response.Success(w, http.StatusOK, "OK", run)
}

// SettleEntity provides on-demand single-click settlement for an unsettled order or ride from reconciliation.
func (h *AdminHandler) SettleEntity(w http.ResponseWriter, r *http.Request) {
	kind := strings.ToLower(chi.URLParam(r, "kind"))
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid entity id")
		return
	}

	switch kind {
	case "order":
		res, err := SettleDeliveredOrder(r.Context(), h.db, id)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to settle order: "+err.Error())
			return
		}
		response.Success(w, http.StatusOK, "Order settled successfully", res)
	case "ride":
		res, err := SettleCompletedRide(r.Context(), h.db, id)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to settle ride: "+err.Error())
			return
		}
		response.Success(w, http.StatusOK, "Ride settled successfully", res)
	case "parcel":
		res, err := SettleCompletedParcel(r.Context(), h.db, id)
		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to settle parcel: "+err.Error())
			return
		}
		response.Success(w, http.StatusOK, "Parcel settled successfully", res)
	default:
		response.Error(w, http.StatusBadRequest, "Unsupported settlement entity kind: "+kind)
	}
}

// BackfillApply applies historical settlements into the double-entry journal and aligns rider cash counters.
func (h *AdminHandler) BackfillApply(w http.ResponseWriter, r *http.Request) {
	res, err := BackfillApply(r.Context(), h.db)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to apply backfill: "+err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Backfill applied successfully", res)
}

// BackfillPreview is strictly read-only: it shows what settling old, unsettled work would book.
func (h *AdminHandler) BackfillPreview(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	plan, err := BackfillDryRun(r.Context(), h.db, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not compute backfill preview")
		return
	}
	if r.URL.Query().Get("format") != "csv" {
		view := *plan
		if len(view.Rows) > 200 {
			view.Rows = view.Rows[:200]
		}
		response.Success(w, http.StatusOK, "DRY RUN — nothing was written", view)
		return
	}
	switch r.URL.Query().Get("view") {
	case "merchants", "riders":
		src := plan.PerMerchant
		name := "merchants"
		if r.URL.Query().Get("view") == "riders" {
			src, name = plan.PerRider, "riders"
		}
		rows := make([][]string, 0, len(src))
		for _, t := range src {
			rows = append(rows, []string{csvSafe(t.Label), t.ID, strconv.FormatInt(t.Count, 10), taka(t.GOV), taka(t.WouldCredit), taka(t.LegacyCredit), taka(t.Delta), taka(t.Commission), taka(t.CashHeld)})
		}
		writeCSV(w, "kazi-backfill-dryrun-"+name+".csv", []string{"name", "id", "items", "gross_bdt", "would_credit_bdt", "legacy_credit_bdt", "balance_change_bdt", "commission_bdt", "cash_held_bdt"}, rows)
	default:
		rows := make([][]string, 0, len(plan.Rows))
		for _, x := range plan.Rows {
			at := ""
			if x.At != nil {
				at = x.At.UTC().Format(time.RFC3339)
			}
			legacy := ""
			if x.LegacyNet != nil {
				legacy = taka(*x.LegacyNet)
			}
			rows = append(rows, []string{x.Kind, csvSafe(x.Reference), x.ID.String(), at, taka(x.GOV), taka(x.MerchantNet), legacy, taka(x.RiderPay), taka(x.LegacyPay), taka(x.Commission), taka(x.Tax), taka(x.Subsidy), taka(x.CashHeld)})
		}
		writeCSV(w, "kazi-backfill-dryrun-rows.csv", []string{"kind", "reference", "id", "at", "gross_bdt", "merchant_net_bdt", "legacy_merchant_net_bdt", "rider_pay_bdt", "legacy_rider_pay_bdt", "commission_bdt", "tax_bdt", "subsidy_bdt", "cash_held_bdt"}, rows)
	}
}

func (h *AdminHandler) RecentJournal(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	rows, err := RecentEntries(r.Context(), h.db, limit)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Could not load recent entries")
		return
	}
	response.Success(w, http.StatusOK, "OK", rows)
}
