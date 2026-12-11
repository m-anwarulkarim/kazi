package admin

import (
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"github.com/kazi/delivery-platform/internal/shared/validator"
	"gorm.io/gorm"
	"net/http"
)

func (h *AdminHandler) GetLiveDrivers(w http.ResponseWriter, r *http.Request) {
	drivers, err := h.service.GetLiveDrivers(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to get drivers", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Drivers retrieved", drivers)
}

func (h *AdminHandler) GetDriverByID(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid driver ID")
		return
	}
	drv, err := h.service.GetDriverByID(r.Context(), driverID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Rider not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to get rider", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Rider retrieved", drv)
}

func (h *AdminHandler) ReleaseDriver(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid driver ID")
		return
	}
	res, err := h.service.ReleaseDriver(r.Context(), driverID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Rider not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to release driver", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Driver released and set online successfully", res)
}

func (h *AdminHandler) DeleteDriver(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid driver ID")
		return
	}
	if err := h.service.DeleteDriver(r.Context(), driverID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Rider not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to delete rider", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Rider deleted successfully", nil)
}

func (h *AdminHandler) UpdateDriverStatus(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid driver ID")
		return
	}
	var req UpdateDriverStatusInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	drv, err := h.service.UpdateDriverStatus(r.Context(), driverID, req.Status)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Rider not found")
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Driver status updated successfully", drv)
}

func (h *AdminHandler) CreateDriver(w http.ResponseWriter, r *http.Request) {
	var req AdminCreateDriverInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := h.service.CreateDriver(r.Context(), &req)
	if err != nil {
		if errors.Is(err, ErrDuplicatePhone) || errors.Is(err, ErrDuplicateEmail) ||
			errors.Is(err, ErrDuplicateNID) || errors.Is(err, ErrDuplicateLicense) || errors.Is(err, ErrDuplicateVehicle) {
			response.Error(w, http.StatusConflict, err.Error())
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Rider created successfully", res)
}

func (h *AdminHandler) UpdateDriver(w http.ResponseWriter, r *http.Request) {
	driverID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid driver ID")
		return
	}
	var req AdminUpdateDriverInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	drv, err := h.service.UpdateDriver(r.Context(), driverID, &req)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Rider not found")
			return
		}
		if errors.Is(err, ErrDuplicatePhone) || errors.Is(err, ErrDuplicateEmail) ||
			errors.Is(err, ErrDuplicateNID) || errors.Is(err, ErrDuplicateLicense) || errors.Is(err, ErrDuplicateVehicle) {
			response.Error(w, http.StatusConflict, err.Error())
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Rider updated successfully", drv)
}

func (h *AdminHandler) GetStores(w http.ResponseWriter, r *http.Request) {
	stores, err := h.service.GetStores(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to get stores", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Stores retrieved", stores)
}

func (h *AdminHandler) GetStoreByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid store ID")
		return
	}
	store, err := h.service.GetStoreByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Store not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to get store", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Store retrieved", store)
}

func (h *AdminHandler) CreateStore(w http.ResponseWriter, r *http.Request) {
	ownerID := middleware.GetUserID(r)
	if ownerID == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req AdminStoreFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	store, err := h.service.CreateStore(r.Context(), ownerID, &req)
	if err != nil {
		adminFail(w, "CreateStore", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusCreated, "Store created successfully", store)
}

func (h *AdminHandler) UpdateStore(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid store ID")
		return
	}
	var req AdminStoreFormInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	store, err := h.service.UpdateStore(r.Context(), id, &req)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Store not found")
			return
		}
		adminFail(w, "UpdateStore", err, http.StatusInternalServerError)
		return
	}
	response.Success(w, http.StatusOK, "Store updated successfully", store)
}

func (h *AdminHandler) UpdateStoreStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid store ID")
		return
	}
	var req AdminStoreStatusInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	store, err := h.service.UpdateStoreStatus(r.Context(), id, req.Status)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Store not found")
			return
		}
		response.Error(w, http.StatusBadRequest, "Failed to update store status", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Store status updated successfully", store)
}

func (h *AdminHandler) ReassignStoreZone(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid store ID")
		return
	}
	var req AdminStoreZoneInput
	if err := validator.DecodeAndValidate(r.Body, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	store, err := h.service.ReassignStoreZone(r.Context(), id, &req)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Store not found")
			return
		}
		adminFail(w, "ReassignStoreZone", err, http.StatusBadRequest)
		return
	}
	response.Success(w, http.StatusOK, "Store zone updated successfully", store)
}

func (h *AdminHandler) DeleteStore(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid store ID")
		return
	}
	if err := h.service.DeleteStore(r.Context(), id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Store not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "Failed to delete store", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Store deleted successfully", nil)
}

func (h *AdminHandler) GetCustomers(w http.ResponseWriter, r *http.Request) {
	customers, err := h.service.GetCustomers(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to get customers", err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Customers retrieved", customers)
}
