package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
)

// dispatchAccess is what the signed-in user may do on the dispatch board.
type dispatchAccess struct {
	Admin bool        `json:"admin"`
	Write bool        `json:"write"`
	Zones []uuid.UUID `json:"-"` // the only zones a non-admin sees
}

type dispatchAccessKey struct{}

func contextWithDispatchAccess(ctx context.Context, a dispatchAccess) context.Context {
	return context.WithValue(ctx, dispatchAccessKey{}, a)
}

// dispatchAccessFrom returns the access resolved by requireDispatchAccess.
// Handlers reached without it are the admin-only routes and tests.
func dispatchAccessFrom(ctx context.Context) dispatchAccess {
	if a, ok := ctx.Value(dispatchAccessKey{}).(dispatchAccess); ok {
		return a
	}
	return dispatchAccess{Admin: true, Write: true}
}

// restrict confines a board filter to the dispatcher's zones.
func (a dispatchAccess) restrict(area dispatchArea) dispatchArea {
	if !a.Admin {
		area.limited, area.limit = true, a.Zones
	}
	return area
}

// driverFilter keeps a dispatcher to the riders assigned to, or standing in, their zones.
func (a dispatchAccess) driverFilter() (string, []interface{}) {
	if a.Admin {
		return "", nil
	}
	if len(a.Zones) == 0 {
		return "AND FALSE", nil
	}
	return `AND (d.zone_id IN ?
		OR EXISTS (SELECT 1 FROM driver_zones dz WHERE dz.driver_id = d.id AND dz.zone_id IN ?)
		OR EXISTS (SELECT 1 FROM zones z WHERE z.id IN ? AND ST_Covers(z.boundary, d.current_location)))`,
		[]interface{}{a.Zones, a.Zones, a.Zones}
}

// requireDispatchAccess admits admins, and active dispatchers limited to their zones.
// The grant is read on every request, so removing it takes effect at once.
func (h *Handler) requireDispatchAccess(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role, _ := r.Context().Value(middleware.UserRoleKey).(string)
		access := dispatchAccess{Admin: true, Write: true}
		if role != "admin" && role != "super_admin" {
			db := h.db.WithContext(r.Context())
			userID := middleware.GetUserID(r)
			var level string
			err := db.Raw(`SELECT access FROM dispatch_staff WHERE user_id = ? AND active`, userID).Scan(&level).Error
			zones := []uuid.UUID{}
			if err == nil && level != "" {
				err = db.Raw(`SELECT zone_id FROM dispatch_staff_zones WHERE user_id = ?`, userID).Scan(&zones).Error
			}
			if err != nil {
				log.Printf("[dispatch] access lookup failed: %v", err)
				response.Error(w, http.StatusInternalServerError, "Could not check access")
				return
			}
			if userID == uuid.Nil || level == "" {
				response.Error(w, http.StatusForbidden, "You do not have dispatch access")
				return
			}
			access = dispatchAccess{Write: level == "write", Zones: zones}
		}
		next.ServeHTTP(w, r.WithContext(contextWithDispatchAccess(r.Context(), access)))
	})
}

// dispatchRequest holds the fields of a dispatch action that the access rules look at.
// It is decoded the way the handlers decode, so both read the same values.
type dispatchRequest struct {
	EntityType string  `json:"entity_type"`
	EntityID   string  `json:"entity_id"`
	Status     string  `json:"status"`
	DriverID   string  `json:"driver_id"`
	PickupLat  float64 `json:"pickup_lat"`
	PickupLng  float64 `json:"pickup_lng"`
}

type dispatchAction int

const (
	dispatchActionJob     dispatchAction = iota // change one job: assign, unassign, status
	dispatchActionBooking                       // take a new booking
	dispatchActionQuote                         // price a booking
)

// dispatchDenial is the part of the rules that needs no database: "" means go on.
func dispatchDenial(a dispatchAccess, req dispatchRequest) string {
	switch {
	case a.Admin:
		return ""
	case !a.Write:
		return "Your access is read-only"
	case strings.EqualFold(strings.TrimSpace(req.Status), "cancelled"):
		return "Only an admin can cancel a job"
	default:
		return ""
	}
}

// dispatchGuard applies the dispatcher rules to a write route before its handler runs.
func (h *Handler) dispatchGuard(action dispatchAction) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			access := dispatchAccessFrom(r.Context())
			if access.Admin {
				next.ServeHTTP(w, r)
				return
			}
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<16))
			var req dispatchRequest
			if err == nil {
				err = json.NewDecoder(bytes.NewReader(body)).Decode(&req)
			}
			if err != nil {
				response.Error(w, http.StatusBadRequest, "Invalid request")
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))

			if msg := dispatchDenial(access, req); msg != "" {
				response.Error(w, http.StatusForbidden, msg)
				return
			}
			allowed := true
			switch action {
			case dispatchActionJob:
				allowed = h.dispatchJobInZones(r.Context(), access, req.EntityType, req.EntityID)
			case dispatchActionBooking:
				allowed = h.dispatchPointInZones(r.Context(), access, req.PickupLat, req.PickupLng)
			}
			if allowed && strings.TrimSpace(req.DriverID) != "" {
				allowed = h.dispatchDriverInZones(r.Context(), access, req.DriverID)
			}
			if !allowed {
				response.Error(w, http.StatusForbidden, "This is outside your zones")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// dispatchBookingGuard limits the timeline route to jobs in the dispatcher's zones.
func (h *Handler) dispatchBookingGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		access := dispatchAccessFrom(r.Context())
		if !access.Admin && !h.dispatchJobInZones(r.Context(), access, chi.URLParam(r, "kind"), chi.URLParam(r, "id")) {
			response.Error(w, http.StatusForbidden, "This is outside your zones")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// dispatchJobQueries finds one job by id; the zone condition is appended. Other kinds are refused.
var dispatchJobQueries = map[string]struct{ from, point string }{
	"order":  {"orders o LEFT JOIN merchants m ON m.id = o.merchant_id WHERE o.id = ?", dispatchOrderPickupPoint},
	"ride":   {"ride_trips rt WHERE rt.id = ?", dispatchRidePickupPoint},
	"parcel": {"parcel_orders p WHERE p.id = ?", dispatchParcelPickupPoint},
}

func (h *Handler) dispatchExists(ctx context.Context, query string, args ...interface{}) bool {
	var found bool
	if err := h.db.WithContext(ctx).Raw("SELECT EXISTS ("+query+")", args...).Scan(&found).Error; err != nil {
		log.Printf("[dispatch] zone check failed: %v", err)
		return false // a failed check never grants access
	}
	return found
}

func (h *Handler) dispatchJobInZones(ctx context.Context, a dispatchAccess, kind, rawID string) bool {
	q, ok := dispatchJobQueries[strings.ToLower(strings.TrimSpace(kind))]
	id, err := uuid.Parse(strings.TrimSpace(rawID))
	if !ok || err != nil {
		return false
	}
	condition, args := a.restrict(dispatchArea{}).condition(q.point)
	return h.dispatchExists(ctx, "SELECT 1 FROM "+q.from+condition, append([]interface{}{id}, args...)...)
}

func (h *Handler) dispatchPointInZones(ctx context.Context, a dispatchAccess, lat, lng float64) bool {
	if len(a.Zones) == 0 {
		return false
	}
	return h.dispatchExists(ctx, `SELECT 1 FROM zones z WHERE z.is_active AND z.id IN ?
		AND ST_Covers(z.boundary, ST_SetSRID(ST_MakePoint(?, ?), 4326)::geography)`, a.Zones, lng, lat)
}

func (h *Handler) dispatchDriverInZones(ctx context.Context, a dispatchAccess, rawID string) bool {
	id, err := uuid.Parse(strings.TrimSpace(rawID))
	if err != nil {
		return false
	}
	filter, args := a.driverFilter()
	return h.dispatchExists(ctx, "SELECT 1 FROM drivers d WHERE d.id = ? "+filter, append([]interface{}{id}, args...)...)
}

// GetDispatchMe tells the board what to offer; the server enforces it regardless.
func (h *Handler) GetDispatchMe(w http.ResponseWriter, r *http.Request) {
	response.Success(w, http.StatusOK, "Dispatch access", dispatchAccessFrom(r.Context()))
}

// registerDispatchRoutes mounts the board routes that dispatchers may reach.
// Revealing codes and changing a rider's location mode stay admin-only.
func (h *Handler) registerDispatchRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Use(h.requireDispatchAccess)
		p.Get("/dispatch/me", h.GetDispatchMe)
		p.Get("/dispatch/overview", h.GetAdminDispatchOverview)
		p.Get("/dispatch/drivers", h.GetDispatchDrivers)
		p.Get("/dispatch/areas", h.GetDispatchAreas)
		p.Get("/dispatch/delay-thresholds", h.GetDispatchDelayThresholds)
		p.Put("/dispatch/delay-thresholds", h.SaveDispatchDelayThresholds)
		p.With(h.dispatchBookingGuard).Get("/dispatch/bookings/{kind}/{id}", h.GetAdminBookingDetail)

		job := p.With(h.dispatchGuard(dispatchActionJob))
		job.Post("/dispatch/assign", h.AdminAssignRider)
		job.Post("/dispatch/auto-assign", h.AdminAutoAssignRider)
		job.Post("/dispatch/unassign", h.AdminUnassignRider)
		job.Put("/dispatch/status", h.AdminUpdateDispatchStatus)
		job.Put("/dispatch/orders/{id}/sequence", h.AdminUpdateOrderRouteSequence)

		booking := p.With(h.dispatchGuard(dispatchActionBooking))
		booking.Post("/dispatch/book-ride", h.AdminManualBookRide)
		booking.Post("/dispatch/book-parcel", h.AdminManualBookParcel)
		p.With(h.dispatchGuard(dispatchActionQuote)).Post("/dispatch/estimate", h.EstimateDispatchBooking)
	})
}
