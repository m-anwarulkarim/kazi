package platform

import (
	"errors"
	"fmt"
	"math"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

// MerchantDispatchOrderRider implements POST /restaurants/my/orders/{id}/dispatch-rider.
//
// Everything happens in one transaction that row-locks the order, then reuses the admin dispatch
// core (nearest eligible rider, SKIP LOCKED, capacity re-check). The order status is never changed
// here: a pending order must be accepted by the merchant first (409 order_not_confirmed).
func (h *Handler) MerchantDispatchOrderRider(w http.ResponseWriter, r *http.Request) {
	orderID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		merchantFixFail(w, http.StatusBadRequest, "invalid_order", "Invalid order ID", "অর্ডার আইডি সঠিক নয়")
		return
	}
	ctx := r.Context()

	// Ownership: the ORDER decides the merchant. Owner, active staff (any role) and admins pass.
	var ord struct {
		MerchantID uuid.UUID `gorm:"column:merchant_id"`
	}
	if err := h.db.WithContext(ctx).Raw(`SELECT merchant_id FROM orders WHERE id = ?`, orderID).Scan(&ord).Error; err != nil {
		merchantFixInternal(w, "dispatch lookup", err)
		return
	}
	if ord.MerchantID == uuid.Nil {
		merchantFixFail(w, http.StatusNotFound, "not_found", "Order not found", "অর্ডার খুঁজে পাওয়া যায়নি")
		return
	}
	if _, ok := h.merchantFixRoleFor(r, ord.MerchantID); !ok {
		merchantFixFail(w, http.StatusForbidden, "not_your_order", "This order does not belong to your store", "এই অর্ডারটি আপনার স্টোরের নয়")
		return
	}

	var (
		already *dispatchCoreDriver
		auto    *dispatchCoreAutoResult
	)
	txErr := h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		already, auto = nil, nil
		e, err := dispatchCoreLockEntity(tx, "order", orderID) // SELECT ... FOR UPDATE; refuses terminal orders
		if err != nil {
			return err
		}
		if e.noRiderNeeded() {
			return dispatchCoreErrRiderNotNeeded()
		}
		if e.requiresConfirmation() {
			return dispatchCoreErrNotConfirmed()
		}
		if e.DriverID != nil {
			var d dispatchCoreDriver
			if err := tx.Raw(`SELECT `+dispatchCoreDriverCols+` FROM drivers d LEFT JOIN users u ON u.id = d.user_id WHERE d.id = ?`, *e.DriverID).Scan(&d).Error; err != nil {
				return err
			}
			already = &d
			return nil
		}
		a, err := dispatchCoreAutoAssignTx(tx, "order", orderID)
		if err != nil {
			return err
		}
		auto = a
		return nil
	})
	if txErr != nil {
		var ce *dispatchCoreError
		if errors.As(txErr, &ce) && ce.Code == "no_driver_available" {
			ce.with("assigned", false)
		}
		dispatchCoreFail(w, "merchant dispatch-rider", txErr)
		return
	}

	if already != nil {
		response.Success(w, http.StatusOK, dispatchCoreBi("A rider is already assigned to this order", "এই অর্ডারে ইতিমধ্যে একজন রাইডার অ্যাসাইন করা আছে"),
			map[string]interface{}{
				"assigned": true,
				"driver":   merchantFixDriverPublic(already.FullName, already.VehicleType, already.VehicleNumber),
			})
		return
	}

	h.dispatchCoreFinishAssign(r, &auto.dispatchCoreAssignResult, "merchant.dispatch.assign_rider", map[string]interface{}{
		"merchant_id": ord.MerchantID,
	})
	var distance interface{}
	if auto.DistanceKm != nil {
		distance = merchantFixRound05(math.Max(0, *auto.DistanceKm))
	}
	d := auto.Driver
	response.Success(w, http.StatusOK, dispatchCoreBi(
		fmt.Sprintf("Rider %s assigned to order %s", d.FullName, auto.Entity.Label),
		fmt.Sprintf("রাইডার %s অর্ডার %s-এর জন্য নির্ধারিত হয়েছেন", d.FullName, auto.Entity.Label)),
		map[string]interface{}{
			"assigned":    true,
			"driver":      merchantFixDriverPublic(d.FullName, d.VehicleType, d.VehicleNumber),
			"distance_km": distance,
		})
}
