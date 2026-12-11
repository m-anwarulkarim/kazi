package platform

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// Archive = soft delete for the admin lists. Nothing is ever removed: orders, rides and parcels carry
// money, commission and audit history, and onboarding applications are part of the approval trail.
// Only finished records can be archived, so a live job can never disappear from the dispatch board.

type archiveTarget struct {
	table    string
	finished string // SQL predicate: the record may be archived (finished, or never started)
	label    string
	// onArchive is an extra SET clause applied when archiving (orders: a never-started order is cancelled).
	onArchive string
}

var archiveTargets = map[string]archiveTarget{
	// A brand-new order that no rider has taken and nobody has paid for may also go. It is cancelled first,
	// so the merchant and the customer never keep looking at a ghost order.
	"order": {"orders", "(status IN ('delivered','cancelled','refunded','completed') OR (status IN ('pending','placed','confirmed') AND driver_id IS NULL AND COALESCE(payment_status, 'unpaid') <> 'paid'))", "Order",
		", status = CASE WHEN status IN ('pending','placed','confirmed') THEN 'cancelled' ELSE status END, cancel_reason = CASE WHEN status IN ('pending','placed','confirmed') THEN COALESCE(cancel_reason, 'Deleted by admin') ELSE cancel_reason END, cancelled_at = CASE WHEN status IN ('pending','placed','confirmed') THEN now() ELSE cancelled_at END"},
	"ride":                 {"ride_trips", "status IN ('completed','cancelled')", "Ride", ""},
	"parcel":               {"parcel_orders", "status IN ('delivered','cancelled','returned')", "Parcel", ""},
	"service":              {"service_bookings", "status IN ('completed','cancelled')", "Service booking", ""},
	"merchant_application": {"merchant_onboarding_applications", "1=1", "Merchant application", ""},
	"rider_application":    {"driver_onboarding_applications", "1=1", "Rider application", ""},
	"product":              {"products", "1=1", "Product", ""},
}

type archiveRequest struct {
	EntityType string `json:"entity_type"`
	ID         string `json:"id"`
	Reason     string `json:"reason"`
	Force      bool   `json:"force"`
}

func archiveFail(w http.ResponseWriter, status int, code, en, _ string) {
	response.Error(w, status, en, map[string]interface{}{"code": code})
}

func (h *Handler) decodeArchiveRequest(w http.ResponseWriter, r *http.Request) (*archiveRequest, *archiveTarget, uuid.UUID, bool) {
	var req archiveRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&req); err != nil {
		archiveFail(w, http.StatusBadRequest, "invalid_request", "Invalid request", "")
		return nil, nil, uuid.Nil, false
	}
	t, ok := archiveTargets[strings.TrimSpace(req.EntityType)]
	if !ok {
		archiveFail(w, http.StatusBadRequest, "invalid_entity_type", "Unknown record type", "")
		return nil, nil, uuid.Nil, false
	}
	id, err := uuid.Parse(strings.TrimSpace(req.ID))
	if err != nil {
		archiveFail(w, http.StatusBadRequest, "invalid_id", "Invalid ID", "")
		return nil, nil, uuid.Nil, false
	}
	return &req, &t, id, true
}

// ArchiveRecord hides a finished record from the default admin lists (reversible).
func (h *Handler) ArchiveRecord(w http.ResponseWriter, r *http.Request) {
	req, t, id, ok := h.decodeArchiveRequest(w, r)
	if !ok {
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if len(reason) < 3 {
		archiveFail(w, http.StatusBadRequest, "reason_required", "Please give a short reason", "")
		return
	}
	if len(reason) > 300 {
		reason = reason[:300]
	}
	actor := middleware.GetUserID(r)
	force := req.Force || strings.EqualFold(strings.TrimSpace(r.URL.Query().Get("force")), "true")

	if force && (req.EntityType == "order" || req.EntityType == "ride" || req.EntityType == "parcel" || req.EntityType == "service") {
		if err := h.forceArchiveBooking(r, req.EntityType, t, id, actor, reason); err != nil {
			if strings.Contains(err.Error(), "not found") {
				archiveFail(w, http.StatusNotFound, "not_found", "Record not found", "")
				return
			}
			if strings.Contains(err.Error(), "already archived") {
				archiveFail(w, http.StatusConflict, "already_archived", "Already archived", "")
				return
			}
			log.Printf("[admin] force archive %s %s: %v", req.EntityType, id, err)
			archiveFail(w, http.StatusInternalServerError, "archive_failed", "Could not force-archive this record", "")
			return
		}
		h.archiveAudit(r, actor, "FORCE_ARCHIVE_"+strings.ToUpper(req.EntityType), id, reason)
		response.Success(w, http.StatusOK, "Force-cancelled & archived", map[string]interface{}{"id": id, "archived": true, "forced": true})
		return
	}

	res := h.db.WithContext(r.Context()).Exec(fmt.Sprintf(
		`UPDATE %s SET archived_at = now(), archived_by = ?, archive_reason = ?%s
		 WHERE id = ? AND archived_at IS NULL AND %s`, t.table, t.onArchive, t.finished), actor, reason, id)
	if res.Error != nil {
		log.Printf("[admin] archive %s %s: %v", req.EntityType, id, res.Error)
		archiveFail(w, http.StatusInternalServerError, "archive_failed", "Could not archive this record", "")
		return
	}
	if res.RowsAffected == 0 {
		h.archiveExplain(w, r, t, id, false)
		return
	}
	h.archiveAudit(r, actor, "ARCHIVE_"+strings.ToUpper(req.EntityType), id, reason)
	response.Success(w, http.StatusOK, "Archived", map[string]interface{}{"id": id, "archived": true})
}

// forceArchiveBooking safely cancels an active/in-progress booking, releases any assigned rider,
// voids unsettled pending payment holds (without mutating settled finance journal entries), and archives it.
func (h *Handler) forceArchiveBooking(r *http.Request, entityType string, t *archiveTarget, id, actor uuid.UUID, reason string) error {
	cancelReason := "Archived/deleted by admin: " + reason
	if len(cancelReason) > 250 {
		cancelReason = cancelReason[:250]
	}

	var releasedDriverID uuid.UUID
	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		switch entityType {
		case "order":
			var row struct {
				ID         uuid.UUID  `gorm:"column:id"`
				Status     string     `gorm:"column:status"`
				DriverID   *uuid.UUID `gorm:"column:driver_id"`
				ArchivedAt *time.Time `gorm:"column:archived_at"`
			}
			if err := tx.Raw(`SELECT id, status, driver_id, archived_at FROM orders WHERE id = ? FOR UPDATE`, id).Scan(&row).Error; err != nil || row.ID == uuid.Nil {
				return fmt.Errorf("record not found")
			}
			if row.ArchivedAt != nil {
				return fmt.Errorf("already archived")
			}
			isTerminal := row.Status == "delivered" || row.Status == "completed" || row.Status == "cancelled" || row.Status == "refunded"
			if !isTerminal && row.DriverID != nil && *row.DriverID != uuid.Nil {
				releasedDriverID = *row.DriverID
			}
			if err := tx.Exec(`
				UPDATE orders
				SET status = CASE WHEN status NOT IN ('delivered','completed','cancelled','refunded') THEN 'cancelled' ELSE status END,
				    cancel_reason = CASE WHEN status NOT IN ('delivered','completed','cancelled','refunded') THEN COALESCE(NULLIF(cancel_reason, ''), ?) ELSE cancel_reason END,
				    cancelled_at = CASE WHEN status NOT IN ('delivered','completed','cancelled','refunded') THEN COALESCE(cancelled_at, now()) ELSE cancelled_at END,
				    driver_id = CASE WHEN status NOT IN ('delivered','completed','cancelled','refunded') THEN NULL ELSE driver_id END,
				    pre_assigned_driver_id = NULL,
				    payment_status = CASE WHEN payment_status = 'pending' THEN 'cancelled' ELSE payment_status END,
				    archived_at = now(),
				    archived_by = ?,
				    archive_reason = ?,
				    updated_at = now()
				WHERE id = ?`, cancelReason, actor, reason, id).Error; err != nil {
				return err
			}

		case "ride":
			var row struct {
				ID         uuid.UUID  `gorm:"column:id"`
				Status     string     `gorm:"column:status"`
				DriverID   *uuid.UUID `gorm:"column:driver_id"`
				ArchivedAt *time.Time `gorm:"column:archived_at"`
			}
			if err := tx.Raw(`SELECT id, status, driver_id, archived_at FROM ride_trips WHERE id = ? FOR UPDATE`, id).Scan(&row).Error; err != nil || row.ID == uuid.Nil {
				return fmt.Errorf("record not found")
			}
			if row.ArchivedAt != nil {
				return fmt.Errorf("already archived")
			}
			isTerminal := row.Status == "completed" || row.Status == "cancelled"
			if !isTerminal && row.DriverID != nil && *row.DriverID != uuid.Nil {
				releasedDriverID = *row.DriverID
			}
			if err := tx.Exec(`
				UPDATE ride_trips
				SET status = CASE WHEN status NOT IN ('completed','cancelled') THEN 'cancelled' ELSE status END,
				    cancel_reason = CASE WHEN status NOT IN ('completed','cancelled') THEN COALESCE(NULLIF(cancel_reason, ''), ?) ELSE cancel_reason END,
				    cancelled_at = CASE WHEN status NOT IN ('completed','cancelled') THEN COALESCE(cancelled_at, now()) ELSE cancelled_at END,
				    driver_id = CASE WHEN status NOT IN ('completed','cancelled') THEN NULL ELSE driver_id END,
				    archived_at = now(),
				    archived_by = ?,
				    archive_reason = ?,
				    updated_at = now()
				WHERE id = ?`, cancelReason, actor, reason, id).Error; err != nil {
				return err
			}

		case "parcel":
			var row struct {
				ID         uuid.UUID  `gorm:"column:id"`
				Status     string     `gorm:"column:status"`
				DriverID   *uuid.UUID `gorm:"column:driver_id"`
				ArchivedAt *time.Time `gorm:"column:archived_at"`
			}
			if err := tx.Raw(`SELECT id, status, driver_id, archived_at FROM parcel_orders WHERE id = ? FOR UPDATE`, id).Scan(&row).Error; err != nil || row.ID == uuid.Nil {
				return fmt.Errorf("record not found")
			}
			if row.ArchivedAt != nil {
				return fmt.Errorf("already archived")
			}
			isTerminal := row.Status == "delivered" || row.Status == "cancelled" || row.Status == "returned"
			if !isTerminal && row.DriverID != nil && *row.DriverID != uuid.Nil {
				releasedDriverID = *row.DriverID
			}
			if err := tx.Exec(`
				UPDATE parcel_orders
				SET status = CASE WHEN status NOT IN ('delivered','cancelled','returned') THEN 'cancelled' ELSE status END,
				    driver_id = CASE WHEN status NOT IN ('delivered','cancelled','returned') THEN NULL ELSE driver_id END,
				    archived_at = now(),
				    archived_by = ?,
				    archive_reason = ?,
				    updated_at = now()
				WHERE id = ?`, actor, reason, id).Error; err != nil {
				return err
			}

		case "service":
			var row struct {
				ID         uuid.UUID  `gorm:"column:id"`
				Status     string     `gorm:"column:status"`
				ArchivedAt *time.Time `gorm:"column:archived_at"`
			}
			if err := tx.Raw(`SELECT id, status, archived_at FROM service_bookings WHERE id = ? FOR UPDATE`, id).Scan(&row).Error; err != nil || row.ID == uuid.Nil {
				return fmt.Errorf("record not found")
			}
			if row.ArchivedAt != nil {
				return fmt.Errorf("already archived")
			}
			if err := tx.Exec(`
				UPDATE service_bookings
				SET status = CASE WHEN status NOT IN ('completed','cancelled') THEN 'cancelled' ELSE status END,
				    payment_status = CASE WHEN payment_status = 'pending' THEN 'cancelled' ELSE payment_status END,
				    archived_at = now(),
				    archived_by = ?,
				    archive_reason = ?,
				    updated_at = now()
				WHERE id = ?`, actor, reason, id).Error; err != nil {
				return err
			}
		}

		// Release rider back to online if they have no other active jobs
		if releasedDriverID != uuid.Nil {
			var remaining int64
			_ = tx.Raw(`
				SELECT
					(SELECT COUNT(*) FROM orders WHERE driver_id = ? AND deleted_at IS NULL AND archived_at IS NULL AND status NOT IN ('delivered','completed','cancelled','refunded')) +
					(SELECT COUNT(*) FROM ride_trips WHERE driver_id = ? AND archived_at IS NULL AND status NOT IN ('completed','cancelled')) +
					(SELECT COUNT(*) FROM parcel_orders WHERE driver_id = ? AND archived_at IS NULL AND status NOT IN ('delivered','cancelled','returned'))`,
				releasedDriverID, releasedDriverID, releasedDriverID,
			).Scan(&remaining).Error
			if remaining == 0 {
				_ = tx.Exec(`
					UPDATE drivers
					SET status = CASE WHEN status = 'busy' THEN 'online' ELSE status END,
					    current_active_orders = 0,
					    eta_free_at = NULL,
					    updated_at = now()
					WHERE id = ?`, releasedDriverID).Error
			} else {
				_ = tx.Exec(`
					UPDATE drivers
					SET current_active_orders = ?,
					    updated_at = now()
					WHERE id = ?`, remaining, releasedDriverID).Error
			}
		}
		return nil
	})
	return err
}

// UnarchiveRecord brings an archived record back into the default lists.
func (h *Handler) UnarchiveRecord(w http.ResponseWriter, r *http.Request) {
	req, t, id, ok := h.decodeArchiveRequest(w, r)
	if !ok {
		return
	}
	actor := middleware.GetUserID(r)
	res := h.db.WithContext(r.Context()).Exec(fmt.Sprintf(
		`UPDATE %s SET archived_at = NULL, archived_by = NULL, archive_reason = NULL
		 WHERE id = ? AND archived_at IS NOT NULL`, t.table), id)
	if res.Error != nil {
		log.Printf("[admin] unarchive %s %s: %v", req.EntityType, id, res.Error)
		archiveFail(w, http.StatusInternalServerError, "unarchive_failed", "Could not restore this record", "")
		return
	}
	if res.RowsAffected == 0 {
		h.archiveExplain(w, r, t, id, true)
		return
	}
	h.archiveAudit(r, actor, "UNARCHIVE_"+strings.ToUpper(req.EntityType), id, "restored")
	response.Success(w, http.StatusOK, "Restored", map[string]interface{}{"id": id, "archived": false})
}

// archiveExplain tells the admin why nothing changed (missing, still active, already in that state).
func (h *Handler) archiveExplain(w http.ResponseWriter, r *http.Request, t *archiveTarget, id uuid.UUID, restoring bool) {
	var row struct {
		Exists   bool `gorm:"column:exists"`
		Archived bool `gorm:"column:archived"`
	}
	err := h.db.WithContext(r.Context()).Raw(fmt.Sprintf(
		`SELECT TRUE AS exists, (archived_at IS NOT NULL) AS archived FROM %s WHERE id = ?`, t.table), id).Scan(&row).Error
	if err != nil {
		archiveFail(w, http.StatusInternalServerError, "archive_failed", "Could not check this record", "")
		return
	}
	switch {
	case !row.Exists:
		archiveFail(w, http.StatusNotFound, "not_found", "Record not found", "")
	case restoring:
		archiveFail(w, http.StatusConflict, "not_archived", "This record is not archived", "")
	case row.Archived:
		archiveFail(w, http.StatusConflict, "already_archived", "Already archived", "")
	default:
		archiveFail(w, http.StatusConflict, "not_archivable", t.label+" is in progress (a rider took it or it is paid). Cancel or finish it first.", "")
	}
}

func (h *Handler) archiveAudit(r *http.Request, actor uuid.UUID, action string, id uuid.UUID, reason string) {
	var u struct {
		FullName string `gorm:"column:full_name"`
		Role     string `gorm:"column:role"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`SELECT full_name, role FROM users WHERE id = ?`, actor).Scan(&u).Error
	err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO activity_logs (id, user_id, user_name, user_role, action, details, entity_type, entity_id, badge, badge_color, created_at)
		VALUES (gen_random_uuid(), ?, ?, ?, ?, ?, ?, ?, ?, ?, now())`,
		actor, u.FullName, u.Role, action, reason, "archive", id.String(), "ARCHIVE", "bg-slate-100 text-slate-700 border-slate-300").Error
	if err != nil {
		log.Printf("[admin] archive audit %s %s: %v", action, id, err)
	}
}

// SetCouponActive switches a coupon on or off. Coupons are referenced by orders and usage history, so
// they are deactivated instead of deleted; an inactive coupon disappears from the active list.
func (h *Handler) SetCouponActive(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		archiveFail(w, http.StatusBadRequest, "invalid_id", "Invalid ID", "")
		return
	}
	var body struct {
		Active *bool `json:"active"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&body); err != nil || body.Active == nil {
		archiveFail(w, http.StatusBadRequest, "invalid_request", "Send {\"active\": true|false}", "")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`UPDATE coupons SET is_active = ? WHERE id = ?`, *body.Active, id)
	if res.Error != nil {
		log.Printf("[admin] set coupon active %s: %v", id, res.Error)
		archiveFail(w, http.StatusInternalServerError, "coupon_update_failed", "Could not update the coupon", "")
		return
	}
	if res.RowsAffected == 0 {
		archiveFail(w, http.StatusNotFound, "not_found", "Coupon not found", "")
		return
	}
	h.archiveAudit(r, middleware.GetUserID(r), map[bool]string{true: "ACTIVATE_COUPON", false: "DEACTIVATE_COUPON"}[*body.Active], id, "coupon")
	response.Success(w, http.StatusOK, "Updated", map[string]interface{}{"id": id, "active": *body.Active})
}

// archiveListSQL describes, per record type, how to show an archived row in the Archive page.
var archiveListSQL = map[string]struct{ from, ref, title, subtitle string }{
	"order": {
		from:     "orders x LEFT JOIN users cu ON cu.id = x.user_id LEFT JOIN merchants m ON m.id = x.merchant_id",
		ref:      "'#' || x.order_number",
		title:    "COALESCE(cu.full_name, '')",
		subtitle: "COALESCE(m.business_name, '')",
	},
	"ride": {
		from:     "ride_trips x LEFT JOIN users cu ON cu.id = x.rider_id",
		ref:      "'RID-' || UPPER(LEFT(x.id::text, 8))",
		title:    "COALESCE(cu.full_name, x.metadata->>'customer_name', '')",
		subtitle: "COALESCE(x.pickup_address, '')",
	},
	"parcel": {
		from:     "parcel_orders x",
		ref:      "x.tracking_code",
		title:    "COALESCE(x.sender_name, '')",
		subtitle: "COALESCE(x.dropoff_address, '')",
	},
	"service": {
		from:     "service_bookings x LEFT JOIN users cu ON cu.id = x.user_id",
		ref:      "x.booking_number",
		title:    "COALESCE(cu.full_name, x.service_title, '')",
		subtitle: "COALESCE(x.service_title, x.vertical, '')",
	},
	"merchant_application": {
		from:     "merchant_onboarding_applications x LEFT JOIN users cu ON cu.id = x.user_id",
		ref:      "x.business_name",
		title:    "COALESCE(cu.full_name, '')",
		subtitle: "COALESCE(x.business_type, '')",
	},
	"rider_application": {
		from:     "driver_onboarding_applications x",
		ref:      "x.full_name",
		title:    "COALESCE(x.phone, '')",
		subtitle: "COALESCE(x.vehicle_type, '')",
	},
	"product": {
		from:     "products x LEFT JOIN merchants m ON m.id = x.merchant_id",
		ref:      "COALESCE(x.sku, LEFT(x.id::text, 8))",
		title:    "x.name",
		subtitle: "COALESCE(m.business_name, '')",
	},
}

type archivedRow struct {
	ID         uuid.UUID `json:"id" gorm:"column:id"`
	Ref        string    `json:"ref" gorm:"column:ref"`
	Title      string    `json:"title" gorm:"column:title"`
	Subtitle   string    `json:"subtitle" gorm:"column:subtitle"`
	Status     string    `json:"status" gorm:"column:status"`
	ArchivedAt time.Time `json:"archived_at" gorm:"column:archived_at"`
	ArchivedBy string    `json:"archived_by" gorm:"column:archived_by_name"`
	Reason     string    `json:"reason" gorm:"column:reason"`
}

// ListArchived is the one place archived records can be seen and restored from.
// GET /admin/archive?type=order|ride|parcel|merchant_application|rider_application&q=&limit=&offset=
func (h *Handler) ListArchived(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	typ := strings.TrimSpace(q.Get("type"))
	if typ == "" {
		typ = "order"
	}
	spec, ok := archiveListSQL[typ]
	if !ok {
		archiveFail(w, http.StatusBadRequest, "invalid_entity_type", "Unknown record type", "")
		return
	}
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	if offset < 0 {
		offset = 0
	}
	search := strings.TrimSpace(q.Get("q"))

	where := "x.archived_at IS NOT NULL"
	args := []interface{}{}
	if search != "" {
		like := "%" + escapeLike(search) + "%"
		where += fmt.Sprintf(" AND (%s ILIKE ? OR %s ILIKE ?)", spec.ref, spec.title)
		args = append(args, like, like)
	}

	rows := []archivedRow{}
	listArgs := append(append([]interface{}{}, args...), limit, offset)
	err := h.db.WithContext(r.Context()).Raw(fmt.Sprintf(`
		SELECT x.id, %s AS ref, %s AS title, %s AS subtitle, COALESCE(x.status, '') AS status,
		       x.archived_at, COALESCE(au.full_name, '') AS archived_by_name, COALESCE(x.archive_reason, '') AS reason
		FROM %s LEFT JOIN users au ON au.id = x.archived_by
		WHERE %s ORDER BY x.archived_at DESC LIMIT ? OFFSET ?`,
		spec.ref, spec.title, spec.subtitle, spec.from, where), listArgs...).Scan(&rows).Error
	if err != nil {
		log.Printf("[admin] list archived %s: %v", typ, err)
		archiveFail(w, http.StatusInternalServerError, "archive_failed", "Could not load the archive", "")
		return
	}

	// Badge counts for every tab (not affected by the search box).
	counts := map[string]int64{}
	for key, t := range archiveTargets {
		var n int64
		if err := h.db.WithContext(r.Context()).Raw(fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE archived_at IS NOT NULL`, t.table)).Scan(&n).Error; err == nil {
			counts[key] = n
		}
	}
	var total int64
	_ = h.db.WithContext(r.Context()).Raw(fmt.Sprintf(`SELECT COUNT(*) FROM %s WHERE %s`, spec.from, where), args...).Scan(&total).Error

	response.Success(w, http.StatusOK, "Archive", map[string]interface{}{
		"type": typ, "items": rows, "total": total, "counts": counts,
	})
}

// permanentBlockers lists, per type, the tables that hold money, ratings or support history for a record.
// A record with any such row can never be erased: those tables are the audit trail.
var permanentBlockers = map[string][]struct{ table, col string }{
	"order": {{"fin_journal_entries", "order_id"}, {"payments", "order_id"}, {"refunds", "order_id"}, {"refund_claims", "order_id"},
		{"driver_earnings", "order_id"}, {"merchant_commission_ledger", "order_id"}, {"reviews", "order_id"},
		{"support_tickets", "order_id"}, {"coupon_usages", "order_id"}, {"charity_donations", "order_id"}},
	"ride":    {{"fin_journal_entries", "ride_id"}},
	"parcel":  {{"fin_journal_entries", "parcel_id"}},
	"product": {{"order_items", "product_id"}},
}

// permanentChildren are rows that only make sense together with their order and go with it.
var permanentChildren = map[string][]struct{ table, col string }{
	"order": {{"order_items", "order_id"}, {"order_status_history", "order_id"}, {"order_tracking", "order_id"},
		{"payment_gateway_logs", "order_id"}, {"fraud_alerts", "order_id"}, {"carbon_tracking", "order_id"},
		{"batch_delivery_items", "order_id"}, {"courier_consignments", "order_id"}, {"conversations", "order_id"}},
	"product": {{"product_variants", "product_id"}, {"product_addons", "product_id"}, {"merchant_stock_logs", "product_id"}},
}

// DeleteArchived erases an ARCHIVED record for good. Super admin only, and never when the record has
// money, review or support history (the archive then stays its final resting place).
// DELETE /admin/archive {entity_type, id}
func (h *Handler) DeleteArchived(w http.ResponseWriter, r *http.Request) {
	if role := middleware.GetUserRole(r); role != "super_admin" {
		archiveFail(w, http.StatusForbidden, "super_admin_only", "Only a super admin can delete permanently", "")
		return
	}
	req, t, id, ok := h.decodeArchiveRequest(w, r)
	if !ok {
		return
	}
	actor := middleware.GetUserID(r)

	var archived bool
	if err := h.db.WithContext(r.Context()).Raw(fmt.Sprintf(`SELECT COALESCE(bool_or(archived_at IS NOT NULL), FALSE) FROM %s WHERE id = ?`, t.table), id).Scan(&archived).Error; err != nil {
		log.Printf("[admin] permanent delete check %s %s: %v", req.EntityType, id, err)
		archiveFail(w, http.StatusInternalServerError, "delete_failed", "Could not check this record", "")
		return
	}
	if !archived {
		archiveFail(w, http.StatusConflict, "not_archived", "Only archived records can be deleted permanently", "")
		return
	}
	for _, b := range permanentBlockers[req.EntityType] {
		var has bool
		if err := h.db.WithContext(r.Context()).Raw(fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s WHERE %s = ?)`, b.table, b.col), id).Scan(&has).Error; err != nil {
			log.Printf("[admin] permanent delete blocker %s: %v", b.table, err)
			archiveFail(w, http.StatusInternalServerError, "delete_failed", "Could not check this record", "")
			return
		}
		if has {
			archiveFail(w, http.StatusConflict, "delete_blocked",
				"This record has payment, accounting or review history, so it must be kept. It stays safely in the archive.",
				"")
			return
		}
	}

	h.archiveAudit(r, actor, "DELETE_"+strings.ToUpper(req.EntityType), id, "permanently deleted from archive")
	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		for _, c := range permanentChildren[req.EntityType] {
			if err := tx.Exec(fmt.Sprintf(`DELETE FROM %s WHERE %s = ?`, c.table, c.col), id).Error; err != nil {
				return err
			}
		}
		return tx.Exec(fmt.Sprintf(`DELETE FROM %s WHERE id = ? AND archived_at IS NOT NULL`, t.table), id).Error
	})
	if err != nil {
		log.Printf("[admin] permanent delete %s %s: %v", req.EntityType, id, err)
		archiveFail(w, http.StatusConflict, "delete_blocked", "This record could not be deleted because other data still depends on it. It stays in the archive.", "")
		return
	}
	response.Success(w, http.StatusOK, "Deleted permanently", map[string]interface{}{"id": id, "deleted": true})
}
