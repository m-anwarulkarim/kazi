package platform

import (
	"context"
	crand "crypto/rand"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/finance"
	"github.com/kazi/delivery-platform/internal/shared/response"
	"gorm.io/gorm"
)

func (h *Handler) RegisterWalletRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Get("/balance", h.GetWalletBalanceAlias)
		p.Post("/transfer", h.TransferP2P)
		p.Post("/bills", h.PayUtilityBill)
		h.RegisterPhase2WalletRoutes(p)
	})
}

func (h *Handler) RegisterAuthRoutes(r chi.Router, authMw func(http.Handler) http.Handler) {
	r.Group(func(p chi.Router) {
		p.Use(authMw)
		p.Delete("/me", h.DeleteMyAccountGDPR)
	})
}

func (h *Handler) RegisterVerticalsRoutes(r chi.Router, authMw, optMw func(http.Handler) http.Handler) {
	// Public read for surplus food rescue offers & super-app service offers
	r.Get("/sustainability/offers", h.ListSurplusOffers)
	r.Get("/summary", h.GetVerticalsSummary)
	r.Get("/offers", h.ListPublicVerticalOffers)
	r.Get("/offers/{id}", h.GetPublicVerticalOfferDetail)

	// Public / Guest parcel tracking & booking
	r.With(optMw).Get("/parcels/{codeOrId}", h.GetParcel)
	r.With(optMw).Post("/parcels", h.CreateParcel)

	r.Group(func(p chi.Router) {
		p.Use(authMw)
		// Parcels (Customer / Merchant / Public On-Demand Delivery)
		p.Get("/parcels", h.ListMyParcels)
		p.Post("/parcels/{id}/cancel", h.CancelParcel)
		p.Put("/parcels/{id}/status", h.UpdateParcelStatus)

		// Parcels (Driver / Rider Dispatch Console)
		p.Get("/drivers/parcels/available", h.ListAvailableParcelsForDriver)
		p.Get("/drivers/parcels/active", h.ListActiveParcelsForDriver)
		p.Post("/drivers/parcels/{id}/accept", h.AcceptParcelByDriver)
		p.Get("/drivers/parcels/history", h.ListDriverParcelHistory)

		// Super-App Service Verticals Bookings
		p.Get("/bookings", h.ListMyBookings)
		p.Post("/bookings", h.CreateBooking)
		p.Post("/bookings/{id}/cancel", h.CancelMyBooking)
		p.Post("/bookings/{id}/rate", h.RateMyBooking)
		h.RegisterPhase2DriverRoutes(p)

		// Sustainability
		p.Get("/sustainability", h.GetMySustainability)
		p.Post("/sustainability/rescue/{id}", h.RescueSurplusOffer)

		// Corporate B2B
		p.Get("/corporate", h.GetMyCorporate)
		p.Post("/corporate", h.CreateOrUpdateCorporate)

		// Mini-Games & Streaks
		p.Get("/games/status", h.GetGamesStatus)
		p.Post("/games/claim", h.ClaimGameReward)
	})
}

// ── Wallet P2P & Utility Bills ──────────────────────────────────────

const maxWalletMovementBDT = 500000.0

// closedLoopWalletMessage is the exact, user-facing refusal returned when the base
// wallet is operating in closed-loop mode (the regulatory default for every country
// unless explicitly opted out — see isClosedLoopWalletEnforced).
const closedLoopWalletMessage = "Base wallet operates in closed-loop mode: funds can only be used for KAZI platform purchases or withdrawn to your verified linked payout account."

// isClosedLoopWalletEnforced reports whether the base wallet must stay closed-loop
// (no P2P-off-platform transfer, no third-party bill pay) for the given country.
// Closed-loop is the default everywhere; a country can only opt into open-loop when
// BOTH the country's own config explicitly allows it AND the deployment has set
// WALLET_ALLOW_OPEN_LOOP=true — a single flag flip can never open every country at once.
func isClosedLoopWalletEnforced(ctx context.Context, db *gorm.DB, countryID *uuid.UUID) bool {
	if countryID == nil || db == nil {
		return true
	}
	if os.Getenv("WALLET_ALLOW_OPEN_LOOP") != "true" {
		return true
	}
	var raw models.JSON
	if err := db.WithContext(ctx).Table("countries").Select("config").Where("id = ?", *countryID).Scan(&raw).Error; err != nil || len(raw) == 0 {
		return true
	}
	var cfg map[string]interface{}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return true
	}
	allow, _ := cfg["allow_open_loop_wallet"].(string)
	return allow != "true"
}

// getUserCountryID looks up the authenticated holder's country for wallet-mode resolution.
func (h *Handler) getUserCountryID(ctx context.Context, userID uuid.UUID) *uuid.UUID {
	var row struct {
		CountryID *uuid.UUID `gorm:"column:country_id"`
	}
	_ = h.db.WithContext(ctx).Table("users").Select("country_id").Where("id = ?", userID).Take(&row).Error
	return row.CountryID
}

func (h *Handler) GetWalletBalanceAlias(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var bal int64
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COALESCE(balance, 0) FROM wallets WHERE user_id = ? LIMIT 1`, uid).Scan(&bal)
	response.Success(w, http.StatusOK, "Wallet balance", map[string]interface{}{
		"balance":     bal,
		"balance_bdt": float64(bal) / 100.0,
		"currency":    "BDT",
	})
}

func (h *Handler) TransferP2P(w http.ResponseWriter, r *http.Request) {
	senderID := middleware.GetUserID(r)
	var req struct {
		Recipient string  `json:"recipient"` // phone or email
		AmountBDT float64 `json:"amount_bdt"`
		Note      string  `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Recipient) == "" || req.AmountBDT < 10 {
		response.Error(w, http.StatusBadRequest, "Valid recipient and minimum amount required")
		return
	}
	if math.IsNaN(req.AmountBDT) || math.IsInf(req.AmountBDT, 0) || req.AmountBDT > maxWalletMovementBDT {
		response.Error(w, http.StatusBadRequest, "Amount must be between the minimum and maximum limit")
		return
	}
	if isClosedLoopWalletEnforced(r.Context(), h.db, h.getUserCountryID(r.Context(), senderID)) {
		response.Error(w, http.StatusForbidden, closedLoopWalletMessage)
		return
	}
	amountPaisa := int64(math.Round(req.AmountBDT * 100))
	recipientStr := strings.TrimSpace(req.Recipient)

	var receiver struct {
		ID       uuid.UUID
		FullName string
	}
	if err := h.db.WithContext(r.Context()).Raw(
		`SELECT id, full_name FROM users WHERE phone = ? OR LOWER(email) = LOWER(?) LIMIT 1`,
		recipientStr, recipientStr,
	).Scan(&receiver).Error; err != nil || receiver.ID == uuid.Nil {
		response.Error(w, http.StatusNotFound, "Recipient user not found")
		return
	}
	if receiver.ID == senderID {
		response.Error(w, http.StatusBadRequest, "Cannot transfer to your own account")
		return
	}

	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`SELECT 1 FROM wallets WHERE user_id IN (?, ?) ORDER BY user_id FOR UPDATE`, senderID, receiver.ID).Error; err != nil {
			return err
		}
		var senderWallet struct {
			ID      uuid.UUID
			Balance int64
		}
		if err := tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? FOR UPDATE`, senderID).Scan(&senderWallet).Error; err != nil || senderWallet.ID == uuid.Nil {
			return fmt.Errorf("sender wallet not found")
		}
		if senderWallet.Balance < amountPaisa {
			return fmt.Errorf("insufficient wallet balance (available %.2f)", float64(senderWallet.Balance)/100.0)
		}

		var recvWallet struct {
			ID      uuid.UUID
			Balance int64
		}
		_ = tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? FOR UPDATE`, receiver.ID).Scan(&recvWallet)
		if recvWallet.ID == uuid.Nil {
			recvWallet.ID = uuid.New()
			if err := tx.Exec(`INSERT INTO wallets (id, user_id, balance, currency, is_active, created_at, updated_at) VALUES (?, ?, 0, 'BDT', true, now(), now())`, recvWallet.ID, receiver.ID).Error; err != nil {
				return err
			}
		}

		newSenderBal := senderWallet.Balance - amountPaisa
		newRecvBal := recvWallet.Balance + amountPaisa
		if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newSenderBal, senderWallet.ID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newRecvBal, recvWallet.ID).Error; err != nil {
			return err
		}

		refID := uuid.New()
		descOut := fmt.Sprintf("P2P Transfer to %s (%s)", receiver.FullName, req.Note)
		descIn := fmt.Sprintf("P2P Received (%s)", req.Note)
		_ = tx.Exec(`INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at) VALUES (gen_random_uuid(), ?, 'debit', ?, ?, 'p2p_transfer', ?, ?, now())`,
			senderWallet.ID, amountPaisa, newSenderBal, refID, descOut)
		_ = tx.Exec(`INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at) VALUES (gen_random_uuid(), ?, 'credit', ?, ?, 'p2p_transfer', ?, ?, now())`,
			recvWallet.ID, amountPaisa, newRecvBal, refID, descIn)
		return nil
	})
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, fmt.Sprintf("BDT %.2f successfully sent to %s", req.AmountBDT, receiver.FullName), map[string]interface{}{
		"recipient_name": receiver.FullName,
		"amount_bdt":     req.AmountBDT,
	})
}

func (h *Handler) PayUtilityBill(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		BillerType    string  `json:"biller_type"` // electricity, gas, water, internet, mobile
		ProviderName  string  `json:"provider_name"`
		AccountNumber string  `json:"account_number"`
		AmountBDT     float64 `json:"amount_bdt"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.AmountBDT < 10 || strings.TrimSpace(req.AccountNumber) == "" {
		response.Error(w, http.StatusBadRequest, "Provider, account number, and amount >= BDT 10 required")
		return
	}
	if math.IsNaN(req.AmountBDT) || math.IsInf(req.AmountBDT, 0) || req.AmountBDT > maxWalletMovementBDT {
		response.Error(w, http.StatusBadRequest, "Amount must be between the minimum and maximum limit")
		return
	}
	if isClosedLoopWalletEnforced(r.Context(), h.db, h.getUserCountryID(r.Context(), uid)) {
		response.Error(w, http.StatusForbidden, closedLoopWalletMessage)
		return
	}
	amountPaisa := int64(math.Round(req.AmountBDT * 100))
	receiptNo := fmt.Sprintf("BILL-%d", time.Now().Unix()%1000000)

	err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var wal struct {
			ID      uuid.UUID
			Balance int64
		}
		if err := tx.Raw(`SELECT id, balance FROM wallets WHERE user_id = ? FOR UPDATE`, uid).Scan(&wal).Error; err != nil || wal.ID == uuid.Nil {
			return fmt.Errorf("wallet not found — please top up first")
		}
		if wal.Balance < amountPaisa {
			return fmt.Errorf("insufficient wallet balance (available %.2f)", float64(wal.Balance)/100.0)
		}
		newBal := wal.Balance - amountPaisa
		if err := tx.Exec(`UPDATE wallets SET balance = ?, updated_at = now() WHERE id = ?`, newBal, wal.ID).Error; err != nil {
			return err
		}
		desc := fmt.Sprintf("%s Bill: %s (%s) #%s", strings.ToUpper(req.BillerType), req.ProviderName, req.AccountNumber, receiptNo)
		return tx.Exec(`INSERT INTO wallet_transactions (id, wallet_id, type, amount, balance_after, reference_type, reference_id, description, created_at) VALUES (gen_random_uuid(), ?, 'debit', ?, ?, 'bill_payment', gen_random_uuid(), ?, now())`,
			wal.ID, amountPaisa, newBal, desc).Error
	})
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Bill paid successfully", map[string]interface{}{
		"receipt_no": receiptNo,
		"amount_bdt": req.AmountBDT,
		"provider":   req.ProviderName,
	})
}

// ── GDPR Account Deletion ───────────────────────────────────────────

func (h *Handler) DeleteMyAccountGDPR(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	if uid == uuid.Nil {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	anonEmail := fmt.Sprintf("deleted_%s@anon.kazi.local", uid.String()[:8])
	anonPhone := fmt.Sprintf("DEL-%s", uid.String()[:10])
	if err := h.db.WithContext(r.Context()).Exec(
		`UPDATE users SET full_name = 'Deleted User', email = ?, phone = ?, status = 'deleted', deleted_at = now(), updated_at = now() WHERE id = ?`,
		anonEmail, anonPhone, uid,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	_ = middleware.BlockUser(r.Context(), h.rdb, uid)
	response.Success(w, http.StatusOK, "Account anonymized and deactivated per GDPR", nil)
}

// ── Parcel Delivery (End-to-End Rider Dispatch + Pickup PIN + Delivery OTP) ──

func generateParcel4DigitCode() string {
	n, err := crand.Int(crand.Reader, big.NewInt(9000))
	if err != nil {
		return fmt.Sprintf("%04d", 1000+rand.Intn(9000))
	}
	return fmt.Sprintf("%04d", 1000+n.Int64())
}

func parcelHaversineKm(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6371.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLng := (lng2 - lng1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLng/2)*math.Sin(dLng/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

const parcelSelectWithDriverSQL = `
	SELECT
		p.id, p.tracking_code, p.user_id, p.driver_id, p.merchant_id, p.booked_by_role,
		p.sender_name, p.sender_phone, p.pickup_address, p.pickup_lat, p.pickup_lng,
		p.receiver_name, p.receiver_phone, p.dropoff_address, p.dropoff_lat, p.dropoff_lng,
		p.parcel_category, p.weight_kg, p.is_fragile, p.delivery_fee, p.cod_amount,
		p.payment_method, p.status, p.notes, p.pickup_pin, p.delivery_otp,
		p.accepted_at, p.picked_up_at, p.delivered_at, p.cancelled_at, p.cancel_reason,
		p.created_at, p.updated_at, p.vehicle_type, p.scheduled_at,
		COALESCE(du.full_name, '') AS driver_name,
		COALESCE(du.phone, '') AS driver_phone,
		COALESCE(d.vehicle_type, '') AS driver_vehicle_type,
		COALESCE(d.vehicle_number, '') AS driver_vehicle_number,
		COALESCE(d.rating_avg, 0) AS driver_rating,
		CASE WHEN d.current_location IS NOT NULL THEN ST_Y(d.current_location::geometry) ELSE NULL END AS driver_lat,
		CASE WHEN d.current_location IS NOT NULL THEN ST_X(d.current_location::geometry) ELSE NULL END AS driver_lng
	FROM parcel_orders p
	LEFT JOIN drivers d ON d.id = p.driver_id
	LEFT JOIN users du ON du.id = d.user_id
`

func stripParcelSecrets(row map[string]interface{}) {
	delete(row, "pickup_pin")
	delete(row, "delivery_otp")
}

func (h *Handler) lookupDriverID(ctx context.Context, userID uuid.UUID) (uuid.UUID, bool) {
	var drv struct {
		ID uuid.UUID `gorm:"column:id"`
	}
	if err := h.db.WithContext(ctx).Table("drivers").Select("id").Where("user_id = ? AND deleted_at IS NULL", userID).Take(&drv).Error; err != nil {
		return uuid.Nil, false
	}
	return drv.ID, true
}

func (h *Handler) getParcelPricing(ctx context.Context) (baseFareBDT, perKmRateBDT, minFareBDT float64) {
	baseFareBDT = 60.0
	perKmRateBDT = 8.0
	minFareBDT = 60.0

	var cfg struct {
		BaseFare  int64
		PerKmRate int64
		MinFare   int64
	}
	if err := h.db.WithContext(ctx).Raw(`
		SELECT base_fare, per_km_rate, min_fare
		FROM pricing_configs
		WHERE config_type = 'parcel' AND is_active = true
		ORDER BY created_at DESC LIMIT 1
	`).Scan(&cfg).Error; err == nil && cfg.BaseFare > 0 {
		baseFareBDT = float64(cfg.BaseFare) / 100.0
		if cfg.PerKmRate > 0 {
			perKmRateBDT = float64(cfg.PerKmRate) / 100.0
		}
		if cfg.MinFare > 0 {
			minFareBDT = float64(cfg.MinFare) / 100.0
		}
	}
	return
}

func (h *Handler) ListMyParcels(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var rows []map[string]interface{}
	_ = h.db.WithContext(r.Context()).
		Raw(parcelSelectWithDriverSQL+` WHERE p.user_id = ? AND p.archived_at IS NULL ORDER BY p.created_at DESC LIMIT 50`, uid).
		Scan(&rows)
	if rows == nil {
		rows = []map[string]interface{}{}
	}
	response.Success(w, http.StatusOK, "Parcels list", rows)
}

func (h *Handler) CreateParcel(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		SenderName     string  `json:"sender_name"`
		SenderPhone    string  `json:"sender_phone"`
		PickupAddress  string  `json:"pickup_address"`
		PickupLat      float64 `json:"pickup_lat"`
		PickupLng      float64 `json:"pickup_lng"`
		ReceiverName   string  `json:"receiver_name"`
		ReceiverPhone  string  `json:"receiver_phone"`
		DropoffAddress string  `json:"dropoff_address"`
		DropoffLat     float64 `json:"dropoff_lat"`
		DropoffLng     float64 `json:"dropoff_lng"`
		ParcelCategory string  `json:"parcel_category"`
		WeightKg       float64 `json:"weight_kg"`
		IsFragile      bool    `json:"is_fragile"`
		CODAmountBDT   float64 `json:"cod_amount_bdt"`
		PaymentMethod  string  `json:"payment_method"`
		BookedByRole   string  `json:"booked_by_role"`
		MerchantID     string  `json:"merchant_id"`
		Notes          string  `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.PickupAddress) == "" || strings.TrimSpace(req.DropoffAddress) == "" {
		response.Error(w, http.StatusBadRequest, "Pickup and drop-off addresses are required")
		return
	}
	if strings.TrimSpace(req.ReceiverName) == "" || strings.TrimSpace(req.ReceiverPhone) == "" {
		response.Error(w, http.StatusBadRequest, "Receiver name and phone number are required")
		return
	}

	if uid == uuid.Nil {
		cleanPhone := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(strings.TrimSpace(req.SenderPhone))
		if cleanPhone == "" {
			response.Error(w, http.StatusBadRequest, "Sender mobile number is required")
			return
		}
		cleanName := strings.TrimSpace(req.SenderName)
		if cleanName == "" {
			cleanName = "Guest Sender"
		}
		var existingUser struct {
			ID uuid.UUID `gorm:"column:id"`
		}
		if err := h.db.WithContext(r.Context()).Raw("SELECT id FROM users WHERE phone = ? OR phone = ? OR phone = ? LIMIT 1", cleanPhone, "+88"+cleanPhone, strings.TrimPrefix(cleanPhone, "+88")).Scan(&existingUser).Error; err == nil && existingUser.ID != uuid.Nil {
			uid = existingUser.ID
		} else {
			uid = uuid.New()
			_ = h.db.WithContext(r.Context()).Exec(
				"INSERT INTO users (id, phone, full_name, role, status, phone_verified, created_at, updated_at) VALUES (?, ?, ?, 'customer', 'active', true, now(), now())",
				uid, cleanPhone, cleanName,
			)
		}
	}
	if req.WeightKg <= 0 {
		req.WeightKg = 1.0
	}
	if req.PickupLat == 0 && req.PickupLng == 0 {
		if defLat, defLng, ok := middleware.GetDefaultCoordsFromContext(r.Context()); ok {
			req.PickupLat, req.PickupLng = defLat, defLng
		}
	}
	if req.DropoffLat == 0 && req.DropoffLng == 0 {
		if defLat, defLng, ok := middleware.GetDefaultCoordsFromContext(r.Context()); ok {
			req.DropoffLat, req.DropoffLng = defLat, defLng
		}
	}

	baseFareBDT, perKmRateBDT, minFareBDT := h.getParcelPricing(r.Context())
	distKm := parcelHaversineKm(req.PickupLat, req.PickupLng, req.DropoffLat, req.DropoffLng)
	extraDist := math.Max(0, distKm-3.0) * perKmRateBDT
	feeBDT := math.Round(baseFareBDT + extraDist + math.Max(0, req.WeightKg-1.0)*20.0)
	if feeBDT < minFareBDT {
		feeBDT = minFareBDT
	}
	if req.IsFragile {
		feeBDT += 30
	}
	// Honour the admin's live surge-pricing zones, same rule the ride fare engine uses.
	var liveSurge float64
	if err := h.db.WithContext(r.Context()).Raw(`
		SELECT COALESCE(MAX(COALESCE(surge_multiplier, multiplier)::float8), 1.0)
		FROM surge_zones
		WHERE is_active = true
		  AND (starts_at IS NULL OR starts_at <= now())
		  AND (ends_at IS NULL OR ends_at >= now())`).Scan(&liveSurge).Error; err == nil && liveSurge > 1.0 {
		feeBDT = math.Round(feeBDT * liveSurge)
	}
	feePaisa := int64(feeBDT * 100)
	codPaisa := int64(math.Max(0, req.CODAmountBDT) * 100)

	id := uuid.New()
	code := fmt.Sprintf("KZP-%d%03d", time.Now().Unix()%10000, rand.Intn(1000))
	pickupPin := generateParcel4DigitCode()
	deliveryOTP := generateParcel4DigitCode()

	if req.ParcelCategory == "" {
		req.ParcelCategory = "document"
	}
	if req.PaymentMethod == "" {
		req.PaymentMethod = "cod"
	}
	bookedBy := strings.ToLower(strings.TrimSpace(req.BookedByRole))
	if bookedBy != "merchant" && bookedBy != "admin" && bookedBy != "corporate" {
		bookedBy = "customer"
	}
	var merchantUUID *uuid.UUID
	if req.MerchantID != "" {
		if parsed, err := uuid.Parse(req.MerchantID); err == nil {
			merchantUUID = &parsed
		}
	}

	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO parcel_orders (
			id, tracking_code, user_id, merchant_id, booked_by_role,
			sender_name, sender_phone, pickup_address, pickup_lat, pickup_lng,
			receiver_name, receiver_phone, dropoff_address, dropoff_lat, dropoff_lng,
			parcel_category, weight_kg, is_fragile, delivery_fee, cod_amount,
			payment_method, status, notes, pickup_pin, delivery_otp, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'placed', ?, ?, ?, now(), now())`,
		id, code, uid, merchantUUID, bookedBy,
		req.SenderName, req.SenderPhone, req.PickupAddress, req.PickupLat, req.PickupLng,
		req.ReceiverName, req.ReceiverPhone, req.DropoffAddress, req.DropoffLat, req.DropoffLng,
		req.ParcelCategory, req.WeightKg, req.IsFragile, feePaisa, codPaisa,
		req.PaymentMethod, req.Notes, pickupPin, deliveryOTP,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.notifyParcelRiders(id, code, req.PickupAddress, req.PickupLat, req.PickupLng, uid)

	response.Success(w, http.StatusCreated, "Parcel booking successful! Pickup request sent to nearby riders.", map[string]interface{}{
		"id":            id,
		"tracking_code": code,
		"delivery_fee":  feeBDT,
		"cod_amount":    codPaisa,
		"distance_km":   math.Round(distKm*10) / 10,
		"pickup_pin":    pickupPin,
		"delivery_otp":  deliveryOTP,
		"status":        "placed",
	})
}

func (h *Handler) GetParcel(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	role := strings.ToLower(middleware.GetUserRole(r))
	key := chi.URLParam(r, "codeOrId")

	var row map[string]interface{}
	var err error
	if id, pErr := uuid.Parse(key); pErr == nil {
		err = h.db.WithContext(r.Context()).Raw(parcelSelectWithDriverSQL+` WHERE p.id = ? LIMIT 1`, id).Scan(&row).Error
	} else {
		err = h.db.WithContext(r.Context()).Raw(parcelSelectWithDriverSQL+` WHERE p.tracking_code = ? LIMIT 1`, key).Scan(&row).Error
	}
	if err != nil || len(row) == 0 {
		response.Error(w, http.StatusNotFound, "Parcel not found")
		return
	}

	// Only reveal pickup_pin and delivery_otp to the parcel creator or admin
	ownerIDStr := fmt.Sprintf("%v", row["user_id"])
	isOwner := uid != uuid.Nil && ownerIDStr == uid.String()
	isAdmin := role == "admin" || role == "super_admin"
	if !isOwner && !isAdmin {
		stripParcelSecrets(row)
	}

	response.Success(w, http.StatusOK, "Parcel details", row)
}

func (h *Handler) CancelParcel(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid parcel ID")
		return
	}
	var body struct {
		Reason string `json:"reason"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	var p struct {
		UserID   uuid.UUID  `gorm:"column:user_id"`
		DriverID *uuid.UUID `gorm:"column:driver_id"`
		Status   string     `gorm:"column:status"`
	}
	if err := h.db.WithContext(r.Context()).Table("parcel_orders").Select("user_id, driver_id, status").Where("id = ?", id).Take(&p).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Parcel not found")
		return
	}
	drvID, isDrv := h.lookupDriverID(r.Context(), uid)
	isAssignedDriver := isDrv && p.DriverID != nil && *p.DriverID == drvID
	role := strings.ToLower(middleware.GetUserRole(r))
	isAdmin := role == "admin" || role == "super_admin"

	if p.UserID != uid && !isAssignedDriver && !isAdmin {
		response.Error(w, http.StatusForbidden, "You do not have permission to cancel this parcel")
		return
	}
	if p.Status != "placed" && p.Status != "rider_assigned" {
		response.Error(w, http.StatusBadRequest, "Parcel cannot be cancelled after pickup")
		return
	}
	reason := strings.TrimSpace(body.Reason)
	if reason == "" {
		reason = "Cancelled by user"
	}
	if err := h.db.WithContext(r.Context()).Exec(
		`UPDATE parcel_orders SET status = 'cancelled', cancelled_at = now(), cancel_reason = ?, updated_at = now() WHERE id = ?`,
		reason, id,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	t, b := parcelStatusText("cancelled")
	h.notifyParcelParties(id, t, b, true)
	response.Success(w, http.StatusOK, "Parcel cancelled", map[string]string{"status": "cancelled"})
}

func (h *Handler) ListAvailableParcelsForDriver(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	if _, ok := h.lookupDriverID(r.Context(), uid); !ok {
		response.Error(w, http.StatusForbidden, "Driver profile not found")
		return
	}
	var rows []map[string]interface{}
	_ = h.db.WithContext(r.Context()).
		Raw(parcelSelectWithDriverSQL + ` WHERE p.status = 'placed' AND p.driver_id IS NULL AND p.archived_at IS NULL ORDER BY p.created_at DESC LIMIT 30`).
		Scan(&rows)
	if rows == nil {
		rows = []map[string]interface{}{}
	}
	for _, row := range rows {
		stripParcelSecrets(row)
	}
	response.Success(w, http.StatusOK, "Available parcel pickups", rows)
}

func (h *Handler) ListActiveParcelsForDriver(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	drvID, ok := h.lookupDriverID(r.Context(), uid)
	if !ok {
		response.Error(w, http.StatusForbidden, "Driver profile not found")
		return
	}
	var rows []map[string]interface{}
	_ = h.db.WithContext(r.Context()).
		Raw(parcelSelectWithDriverSQL+` WHERE p.driver_id = ? AND p.status IN ('rider_assigned','picked_up','in_transit') AND p.archived_at IS NULL ORDER BY p.accepted_at DESC`, drvID).
		Scan(&rows)
	if rows == nil {
		rows = []map[string]interface{}{}
	}
	for _, row := range rows {
		stripParcelSecrets(row)
	}
	response.Success(w, http.StatusOK, "Active driver parcels", rows)
}

func (h *Handler) AcceptParcelByDriver(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	drvID, ok := h.lookupDriverID(r.Context(), uid)
	if !ok {
		response.Error(w, http.StatusForbidden, "Driver profile not found")
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid parcel ID")
		return
	}

	var existing struct {
		UserID uuid.UUID `gorm:"column:user_id"`
	}
	if err := h.db.WithContext(r.Context()).Table("parcel_orders").Select("user_id").Where("id = ?", id).Take(&existing).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Parcel not found")
		return
	}
	if existing.UserID == uid {
		response.Error(w, http.StatusBadRequest, "You cannot accept a parcel you booked yourself")
		return
	}

	// Atomic compare-and-swap accept (race-condition safe)
	res := h.db.WithContext(r.Context()).Exec(
		`UPDATE parcel_orders SET driver_id = ?, status = 'rider_assigned', accepted_at = now(), updated_at = now() WHERE id = ? AND status = 'placed' AND driver_id IS NULL`,
		drvID, id,
	)
	if res.Error != nil {
		response.Error(w, http.StatusInternalServerError, res.Error.Error())
		return
	}
	if res.RowsAffected == 0 {
		response.Error(w, http.StatusConflict, "Sorry, this parcel has already been accepted by another rider or cancelled")
		return
	}

	t, b := parcelStatusText("rider_assigned")
	h.notifyParcelParties(id, t, b, false)

	var row map[string]interface{}
	_ = h.db.WithContext(r.Context()).Raw(parcelSelectWithDriverSQL+` WHERE p.id = ? LIMIT 1`, id).Scan(&row)
	stripParcelSecrets(row)
	response.Success(w, http.StatusOK, "Parcel pickup accepted successfully!", row)
}

func (h *Handler) ListDriverParcelHistory(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	drvID, ok := h.lookupDriverID(r.Context(), uid)
	if !ok {
		response.Error(w, http.StatusForbidden, "Driver profile not found")
		return
	}
	var rows []map[string]interface{}
	_ = h.db.WithContext(r.Context()).
		Raw(parcelSelectWithDriverSQL+` WHERE p.driver_id = ? AND p.status IN ('delivered','cancelled') AND p.archived_at IS NULL ORDER BY p.updated_at DESC LIMIT 30`, drvID).
		Scan(&rows)
	if rows == nil {
		rows = []map[string]interface{}{}
	}
	for _, row := range rows {
		stripParcelSecrets(row)
	}
	response.Success(w, http.StatusOK, "Driver parcel history", rows)
}

func (h *Handler) UpdateParcelStatus(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	role := strings.ToLower(middleware.GetUserRole(r))
	isAdmin := role == "admin" || role == "super_admin"

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid parcel ID")
		return
	}
	var req struct {
		Status string `json:"status"`
		PIN    string `json:"pin"`
		OTP    string `json:"otp"`
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	var p struct {
		ID           uuid.UUID  `gorm:"column:id"`
		TrackingCode string     `gorm:"column:tracking_code"`
		UserID       uuid.UUID  `gorm:"column:user_id"`
		DriverID     *uuid.UUID `gorm:"column:driver_id"`
		Status       string     `gorm:"column:status"`
		DeliveryFee  int64      `gorm:"column:delivery_fee"`
		PickupPIN    string     `gorm:"column:pickup_pin"`
		DeliveryOTP  string     `gorm:"column:delivery_otp"`
	}
	if err := h.db.WithContext(r.Context()).Table("parcel_orders").
		Select("id, tracking_code, user_id, driver_id, status, delivery_fee, COALESCE(pickup_pin,'') AS pickup_pin, COALESCE(delivery_otp,'') AS delivery_otp").
		Where("id = ?", id).Take(&p).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Parcel not found")
		return
	}

	drvID, isDrv := h.lookupDriverID(r.Context(), uid)
	isAssignedDriver := isDrv && p.DriverID != nil && *p.DriverID == drvID
	if !isAssignedDriver && !isAdmin {
		response.Error(w, http.StatusForbidden, "Only the assigned rider or an admin can update parcel status")
		return
	}

	target := strings.ToLower(strings.TrimSpace(req.Status))
	now := time.Now().UTC()

	switch target {
	case "picked_up":
		if p.Status != "rider_assigned" {
			response.Error(w, http.StatusBadRequest, "Only rider-assigned parcels can be picked up")
			return
		}
		if (isAssignedDriver || !isAdmin) && p.PickupPIN != "" {
			if strings.TrimSpace(req.PIN) != p.PickupPIN {
				response.Error(w, http.StatusBadRequest, "Incorrect pickup PIN. Please get the 4-digit PIN from the sender")
				return
			}
		}
		_ = h.db.WithContext(r.Context()).Exec(
			`UPDATE parcel_orders SET status = 'picked_up', picked_up_at = now(), updated_at = now() WHERE id = ?`, id,
		)

	case "in_transit":
		if p.Status != "picked_up" {
			response.Error(w, http.StatusBadRequest, "Parcel can only be marked in-transit after pickup")
			return
		}
		_ = h.db.WithContext(r.Context()).Exec(
			`UPDATE parcel_orders SET status = 'in_transit', updated_at = now() WHERE id = ?`, id,
		)

	case "delivered":
		if p.Status != "picked_up" && p.Status != "in_transit" {
			response.Error(w, http.StatusBadRequest, "Delivery cannot be completed before pickup")
			return
		}
		if (isAssignedDriver || !isAdmin) && p.DeliveryOTP != "" {
			provided := strings.TrimSpace(req.OTP)
			if provided == "" {
				provided = strings.TrimSpace(req.PIN)
			}
			if provided != p.DeliveryOTP {
				response.Error(w, http.StatusBadRequest, "Incorrect delivery OTP. Please get the 4-digit OTP from the receiver")
				return
			}
		}
		// Status change and money settlement commit together: a delivered parcel is always booked
		// in the journal (commission, rider pay, cash held) exactly once.
		settled := &finance.Result{}
		if txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
			if err := tx.Exec(
				`UPDATE parcel_orders SET status = 'delivered', delivered_at = now(), updated_at = now() WHERE id = ?`, id,
			).Error; err != nil {
				return err
			}
			res, err := finance.SettleCompletedParcel(r.Context(), tx, id)
			if err != nil {
				return err
			}
			if res != nil {
				settled = res
			}
			return nil
		}); txErr != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to complete delivery, please try again")
			return
		}
		// Shift counters and incentive progress, once per parcel (the first settlement only).
		if p.DriverID != nil && p.DeliveryFee > 0 && settled.Created {
			{
				bstNow := now.Add(6 * time.Hour)
				bstToday := time.Date(bstNow.Year(), bstNow.Month(), bstNow.Day(), 0, 0, 0, 0, time.UTC)
				bstWeekStart := bstToday.AddDate(0, 0, -int(bstToday.Weekday()))
				bstMonthStart := time.Date(bstNow.Year(), bstNow.Month(), 1, 0, 0, 0, 0, time.UTC)

				_ = h.db.WithContext(r.Context()).Exec(
					`UPDATE drivers SET total_deliveries = total_deliveries + 1, updated_at = now() WHERE id = $1`,
					*p.DriverID,
				).Error
				_ = h.db.WithContext(r.Context()).Exec(
					`UPDATE driver_shifts SET total_deliveries = total_deliveries + 1, total_earned = total_earned + $1 WHERE driver_id = $2 AND ended_at IS NULL`,
					settled.RiderEarning, *p.DriverID,
				).Error

				// Update active delivery_count & peak_hour incentives in BST period buckets
				var activeRules []models.DriverIncentiveRule
				_ = h.db.WithContext(r.Context()).
					Where("is_active = true AND (starts_at IS NULL OR starts_at <= ?) AND (ends_at IS NULL OR ends_at >= ?)", now, now).
					Find(&activeRules).Error
				for _, rule := range activeRules {
					if rule.IncentiveType != models.IncentiveDeliveryCount && rule.IncentiveType != models.IncentivePeakHour {
						continue
					}
					if rule.IncentiveType == models.IncentivePeakHour {
						sh, eh := 18, 22
						if rule.PeakStartHour != nil {
							sh = int(*rule.PeakStartHour)
						}
						if rule.PeakEndHour != nil {
							eh = int(*rule.PeakEndHour)
						}
						if bstNow.Hour() < sh || bstNow.Hour() >= eh {
							continue
						}
					}
					pDate := bstToday
					if rule.Period == "weekly" {
						pDate = bstWeekStart
					} else if rule.Period == "monthly" {
						pDate = bstMonthStart
					}
					isDone := 1 >= rule.TargetValue
					var doneAt *time.Time
					if isDone {
						doneAt = &now
					}
					_ = h.db.WithContext(r.Context()).Exec(`
						INSERT INTO driver_incentive_progress (id, driver_id, rule_id, period_date, current_value, target_value, is_completed, completed_at, created_at)
						VALUES (gen_random_uuid(), ?, ?, ?, 1, ?, ?, ?, now())
						ON CONFLICT (driver_id, rule_id, period_date)
						DO UPDATE SET current_value = driver_incentive_progress.current_value + 1,
						              is_completed = (driver_incentive_progress.current_value + 1) >= driver_incentive_progress.target_value,
						              completed_at = CASE WHEN (driver_incentive_progress.current_value + 1) >= driver_incentive_progress.target_value
						                             THEN COALESCE(driver_incentive_progress.completed_at, now())
						                             ELSE driver_incentive_progress.completed_at END`,
						*p.DriverID, rule.ID, pDate, rule.TargetValue, isDone, doneAt,
					).Error
				}
			}
		}

	case "cancelled":
		if p.Status != "placed" && p.Status != "rider_assigned" && !isAdmin {
			response.Error(w, http.StatusBadRequest, "Cannot cancel after pickup")
			return
		}
		if txErr := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
			if err := tx.Exec(
				`UPDATE parcel_orders SET status = 'cancelled', cancelled_at = now(), cancel_reason = ?, updated_at = now() WHERE id = ?`,
				strings.TrimSpace(req.Reason), id,
			).Error; err != nil {
				return err
			}
			// Cancelling a parcel that was already settled (admin override) reverses its money.
			_, err := finance.ReverseParcelSettlement(r.Context(), tx, id, "parcel cancelled")
			return err
		}); txErr != nil {
			response.Error(w, http.StatusInternalServerError, "Failed to cancel parcel, please try again")
			return
		}

	default:
		response.Error(w, http.StatusBadRequest, "Invalid parcel status")
		return
	}

	t, b := parcelStatusText(strings.ToLower(strings.TrimSpace(req.Status)))
	h.notifyParcelParties(id, t, b, strings.EqualFold(strings.TrimSpace(req.Status), "cancelled"))

	var updated map[string]interface{}
	_ = h.db.WithContext(r.Context()).Raw(parcelSelectWithDriverSQL+` WHERE p.id = ? LIMIT 1`, id).Scan(&updated)
	if !isAdmin {
		stripParcelSecrets(updated)
	}
	response.Success(w, http.StatusOK, "Parcel status updated", updated)
}

// ── Super-App Verticals Bookings (moved to verticals_offers.go) ──────

// ── Sustainability & Surplus Food Rescue ────────────────────────────

func (h *Handler) ListSurplusOffers(w http.ResponseWriter, r *http.Request) {
	var rows []map[string]interface{}
	_ = h.db.WithContext(r.Context()).Table("surplus_food_offers").Where("is_active = true AND quantity_left > 0").Order("created_at DESC").Find(&rows)
	response.Success(w, http.StatusOK, "Surplus food rescue offers", rows)
}

func (h *Handler) GetMySustainability(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var deliveredOrders int64
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM orders WHERE user_id = ? AND status = 'delivered'`, uid).Scan(&deliveredOrders)
	var offers []map[string]interface{}
	_ = h.db.WithContext(r.Context()).Table("surplus_food_offers").Where("is_active = true AND quantity_left > 0").Find(&offers)
	co2Kg := float64(deliveredOrders) * 0.42
	response.Success(w, http.StatusOK, "Sustainability profile", map[string]interface{}{
		"delivered_orders": deliveredOrders,
		"carbon_kg":        co2Kg,
		"eco_credits":      deliveredOrders * 15,
		"trees_equivalent": float64(deliveredOrders) * 0.08,
		"surplus_offers":   offers,
	})
}

func (h *Handler) RescueSurplusOffer(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid offer ID")
		return
	}
	res := h.db.WithContext(r.Context()).Exec(`UPDATE surplus_food_offers SET quantity_left = quantity_left - 1 WHERE id = ? AND quantity_left > 0`, id)
	if res.Error != nil || res.RowsAffected == 0 {
		response.Error(w, http.StatusBadRequest, "Offer sold out or unavailable")
		return
	}
	response.Success(w, http.StatusOK, "Surplus rescue bag reserved! Thank you for fighting food waste.", nil)
}

// ── Corporate B2B ───────────────────────────────────────────────────

func (h *Handler) GetMyCorporate(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var row map[string]interface{}
	if err := h.db.WithContext(r.Context()).Table("corporate_accounts").Where("owner_user_id = ?", uid).Take(&row).Error; err != nil {
		response.Success(w, http.StatusOK, "No corporate account yet", nil)
		return
	}
	response.Success(w, http.StatusOK, "Corporate account", row)
}

func (h *Handler) CreateOrUpdateCorporate(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var req struct {
		CompanyName      string  `json:"company_name"`
		CompanyEmail     string  `json:"company_email"`
		TradeLicense     string  `json:"trade_license"`
		MonthlyBudgetBDT float64 `json:"monthly_budget_bdt"`
		EmployeeCount    int     `json:"employee_count"`
		PerEmployeeBDT   float64 `json:"per_employee_bdt"`
		CostCenterCode   string  `json:"cost_center_code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.CompanyName) == "" {
		response.Error(w, http.StatusBadRequest, "Company name is required")
		return
	}
	if req.MonthlyBudgetBDT <= 0 {
		req.MonthlyBudgetBDT = 50000
	}
	if req.EmployeeCount <= 0 {
		req.EmployeeCount = 10
	}
	if req.PerEmployeeBDT <= 0 {
		req.PerEmployeeBDT = 500
	}
	var exRow struct{ ID uuid.UUID }
	_ = h.db.WithContext(r.Context()).Raw(`SELECT id FROM corporate_accounts WHERE owner_user_id = ? LIMIT 1`, uid).Scan(&exRow)
	existingID := exRow.ID
	if existingID != uuid.Nil {
		_ = h.db.WithContext(r.Context()).Exec(`
			UPDATE corporate_accounts SET company_name = ?, company_email = ?, trade_license = ?, monthly_budget = ?, employee_count = ?, per_employee_limit = ?, cost_center_code = ?, updated_at = now()
			WHERE id = ?`,
			req.CompanyName, req.CompanyEmail, req.TradeLicense, int64(req.MonthlyBudgetBDT*100), req.EmployeeCount, int64(req.PerEmployeeBDT*100), req.CostCenterCode, existingID,
		)
		response.Success(w, http.StatusOK, "Corporate profile updated", map[string]interface{}{"id": existingID})
		return
	}
	newID := uuid.New()
	if err := h.db.WithContext(r.Context()).Exec(`
		INSERT INTO corporate_accounts (id, owner_user_id, company_name, company_email, trade_license, monthly_budget, employee_count, per_employee_limit, cost_center_code, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'active', now(), now())`,
		newID, uid, req.CompanyName, req.CompanyEmail, req.TradeLicense, int64(req.MonthlyBudgetBDT*100), req.EmployeeCount, int64(req.PerEmployeeBDT*100), req.CostCenterCode,
	).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Corporate account activated", map[string]interface{}{"id": newID})
}

// ── Mini-Games & Daily Streak ───────────────────────────────────────

func (h *Handler) GetGamesStatus(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetUserID(r)
	var rows []struct {
		ID            uuid.UUID `json:"id"`
		GameType      string    `json:"game_type"`
		RewardLabel   string    `json:"reward_label"`
		PointsAwarded int       `json:"points_awarded"`
		CouponCode    *string   `json:"coupon_code,omitempty"`
		ClaimedAt     time.Time `json:"claimed_at"`
	}
	_ = h.db.WithContext(r.Context()).Raw(`SELECT id, game_type, reward_label, points_awarded, coupon_code, claimed_at FROM game_rewards WHERE user_id = ? ORDER BY claimed_at DESC LIMIT 20`, uid).Scan(&rows)
	var todayCount int64
	_ = h.db.WithContext(r.Context()).Raw(`SELECT COUNT(*) FROM game_rewards WHERE user_id = ? AND claimed_at >= CURRENT_DATE`, uid).Scan(&todayCount)
	response.Success(w, http.StatusOK, "Games status", map[string]interface{}{
		"claimed_today": todayCount > 0,
		"streak_days":   len(rows) + 1,
		"history":       rows,
	})
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
