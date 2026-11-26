package e2e

import (
	"context"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/config"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/modules/admin"
	"github.com/kazi/delivery-platform/internal/modules/auth"
	"github.com/kazi/delivery-platform/internal/modules/logistics"
	"github.com/kazi/delivery-platform/internal/modules/order"
	"github.com/kazi/delivery-platform/internal/modules/restaurant"
	"github.com/kazi/delivery-platform/internal/modules/wallet"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type countryScenario struct {
	code           string
	currency       string
	timezone       string
	custPhone      string
	merchPhone     string
	address        string
	postalCode     string
	stateCode      string
	lat            float64
	lng            float64
	itemPriceMinor int64
	payMethod      string
	expectAllowed  []string
	expectBlocked  []string
	expectDelivFee int64
	expectSvcFee   int64
}

func openE2EDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("KAZI_TEST_DB_DSN")
	if dsn == "" {
		dsn = os.Getenv("DISPATCH_TEST_DB_DSN")
	}
	if dsn == "" {
		dsn = "postgres://postgres:postgres@127.0.0.1:5433/delivery_db?sslmode=disable"
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Skipf("postgres unavailable (%v)", err)
	}
	return db
}

func TestE2E_MultiCountry_BD_GB_US_HumanJourney(t *testing.T) {
	db := openE2EDB(t)
	ctx := context.Background()

	cfg := &config.Config{
		JWTAccessSecret:  "e2e-test-access-secret-32-chars!!",
		JWTRefreshSecret: "e2e-test-refresh-secret-32-chars!",
		JWTAccessExpiry:  "15m",
		JWTRefreshExpiry: "168h",
	}

	userRepo := auth.NewUserRepository(db)
	authSvc := auth.NewAuthService(userRepo, nil, cfg, nil)
	restRepo := restaurant.NewRestaurantRepository(db)
	restSvc := restaurant.NewRestaurantService(restRepo, db, nil, nil)
	adminRepo := admin.NewAdminRepository(db)
	orderRepo := order.NewOrderRepository(db)
	orderSvc := order.NewOrderService(orderRepo, db, nil)
	walletRepo := wallet.NewWalletRepository(db)
	walletSvc := wallet.NewWalletService(walletRepo, db, nil)
	logRepo := logistics.NewLogisticsRepository(db)
	logSvc := logistics.NewLogisticsService(logRepo, db, nil, nil)

	// Create a temporary reviewer admin for approving applications cleanly.
	suffix := fmt.Sprintf("%06d", time.Now().UnixNano()%1000000)
	adminID := uuid.New()
	if err := db.Exec(`
		INSERT INTO users (id, phone, email, password_hash, full_name, role, status)
		VALUES (?, ?, ?, 'hash', 'E2E Reviewer Admin', 'super_admin', 'active')`,
		adminID, "+88019"+suffix+"99", fmt.Sprintf("e2e_admin_%s@kazi.local", suffix),
	).Error; err != nil {
		t.Fatalf("seed admin user: %v", err)
	}

	var cleanupUsers []uuid.UUID
	var cleanupMerchants []uuid.UUID
	var cleanupOrders []uuid.UUID
	var cleanupProducts []uuid.UUID
	var cleanupApps []uuid.UUID
	var cleanupDriverApps []uuid.UUID
	var cleanupRides []uuid.UUID
	cleanupUsers = append(cleanupUsers, adminID)

	t.Cleanup(func() {
		for _, rid := range cleanupRides {
			_ = db.Exec(`DELETE FROM ride_trips WHERE id = ?`, rid)
		}
		for _, daid := range cleanupDriverApps {
			_ = db.Exec(`DELETE FROM driver_onboarding_applications WHERE id = ?`, daid)
		}
		for _, oid := range cleanupOrders {
			_ = db.Exec(`DELETE FROM order_items WHERE order_id = ?`, oid)
			_ = db.Exec(`DELETE FROM orders WHERE id = ?`, oid)
		}
		for _, pid := range cleanupProducts {
			_ = db.Exec(`DELETE FROM products WHERE id = ?`, pid)
		}
		for _, mid := range cleanupMerchants {
			_ = db.Exec(`DELETE FROM merchants WHERE id = ?`, mid)
		}
		for _, aid := range cleanupApps {
			_ = db.Exec(`DELETE FROM merchant_onboarding_applications WHERE id = ?`, aid)
		}
		for _, uid := range cleanupUsers {
			_ = db.Exec(`DELETE FROM wallets WHERE user_id = ?`, uid)
			_ = db.Exec(`DELETE FROM user_sessions WHERE user_id = ?`, uid)
			_ = db.Exec(`DELETE FROM users WHERE id = ?`, uid)
		}
	})

	// Ensure all 3 country rows are active (as seeded by migrations 82 & 86).
	for _, code := range []string{"BD", "GB", "US"} {
		var cnt int64
		if err := db.Raw(`SELECT COUNT(*) FROM countries WHERE code = ? AND is_active = true`, code).Scan(&cnt).Error; err != nil || cnt == 0 {
			t.Fatalf("expected active country row for %s, got count=%d err=%v", code, cnt, err)
		}
	}

	scenarios := []countryScenario{
		{
			code:           "BD",
			currency:       "BDT",
			timezone:       "Asia/Dhaka",
			custPhone:      "017" + suffix + "11",
			merchPhone:     "+88017" + suffix + "22",
			address:        "House 14, Road 27, Dhanmondi, Dhaka",
			lat:            23.7512,
			lng:            90.3742,
			itemPriceMinor: 25000, // 250.00 BDT
			payMethod:      order.PaymentMethodCOD,
			expectAllowed:  []string{"cod", "card", "wallet"},
			expectBlocked:  []string{"apple_pay"},
			expectDelivFee: 3000,
			expectSvcFee:   500,
		},
		{
			code:           "GB",
			currency:       "GBP",
			timezone:       "Europe/London",
			custPhone:      "+447" + suffix + "111",
			merchPhone:     "+447" + suffix + "222",
			address:        "221B Baker Street, London",
			postalCode:     "NW1 6XE",
			lat:            51.5237,
			lng:            -0.1585,
			itemPriceMinor: 1500, // 15.00 GBP (above 5 GBP min, well below 100 GBP if BDT leaked!)
			payMethod:      "apple_pay",
			expectAllowed:  []string{"card", "apple_pay", "google_pay", "wallet"},
			expectBlocked:  []string{"cod", "bkash", "nagad"},
			expectDelivFee: 299,
			expectSvcFee:   99,
		},
		{
			code:           "US",
			currency:       "USD",
			timezone:       "America/New_York",
			custPhone:      "+12025" + suffix[1:] + "1",
			merchPhone:     "+12025" + suffix[1:] + "2",
			address:        "350 Fifth Avenue, New York, NY",
			postalCode:     "10118",
			stateCode:      "NY",
			lat:            40.7484,
			lng:            -73.9857,
			itemPriceMinor: 1800, // 18.00 USD (well below 100 USD!)
			payMethod:      order.PaymentMethodCard,
			expectAllowed:  []string{"card", "apple_pay", "google_pay", "wallet"},
			expectBlocked:  []string{"cod", "bkash", "nagad"},
			expectDelivFee: 399,
			expectSvcFee:   149,
		},
	}

	for _, sc := range scenarios {
		t.Run("Market_"+sc.code, func(t *testing.T) {
			// 1. Register Customer
			custAuth, err := authSvc.Register(ctx, &auth.RegisterRequest{
				FullName:    sc.code + " E2E Customer",
				Phone:       sc.custPhone,
				Email:       fmt.Sprintf("cust_%s_%s@kazi.local", sc.code, suffix),
				Password:    "SecretPass123!",
				CountryCode: sc.code,
			})
			if err != nil {
				t.Fatalf("[%s] customer register failed: %v", sc.code, err)
			}
			custUser := custAuth.User
			cleanupUsers = append(cleanupUsers, custUser.ID)
			if custUser.CountryCode != sc.code || custUser.Currency != sc.currency || custUser.Timezone != sc.timezone {
				t.Fatalf("[%s] customer locale mismatch: got country=%s cur=%s tz=%s", sc.code, custUser.CountryCode, custUser.Currency, custUser.Timezone)
			}

			// 2. Verify Wallet auto-creation uses country currency
			w, err := walletSvc.GetOrCreateWallet(ctx, custUser.ID)
			if err != nil {
				t.Fatalf("[%s] wallet create failed: %v", sc.code, err)
			}
			if w.Currency != sc.currency {
				t.Fatalf("[%s] wallet currency mismatch: got %s want %s", sc.code, w.Currency, sc.currency)
			}

			// 3. Register Merchant Applicant
			merchAuth, err := authSvc.Register(ctx, &auth.RegisterRequest{
				FullName:    sc.code + " E2E Merchant Owner",
				Phone:       sc.merchPhone,
				Email:       fmt.Sprintf("merch_%s_%s@kazi.local", sc.code, suffix),
				Password:    "SecretPass123!",
				CountryCode: sc.code,
			})
			if err != nil {
				t.Fatalf("[%s] merchant register failed: %v", sc.code, err)
			}
			merchUser := merchAuth.User
			cleanupUsers = append(cleanupUsers, merchUser.ID)

			// 4. Submit Merchant Onboarding Application
			app, err := restSvc.SubmitMerchantOnboarding(ctx, merchUser.ID, &restaurant.SubmitMerchantOnboardingRequest{
				BusinessName: sc.code + " Kitchen " + suffix,
				BusinessType: "restaurant",
				CountryCode:  sc.code,
				StorePhone:   sc.merchPhone,
				FullAddress:  sc.address,
				PostalCode:   sc.postalCode,
				StateCode:    sc.stateCode,
				Latitude:     &sc.lat,
				Longitude:    &sc.lng,
				TradeLicense: "LIC-" + sc.code + "-" + suffix,
			})
			if err != nil {
				t.Fatalf("[%s] merchant onboarding submit failed: %v", sc.code, err)
			}
			cleanupApps = append(cleanupApps, app.ID)
			if app.CountryCode != sc.code {
				t.Fatalf("[%s] onboarding app country mismatch: got %s", sc.code, app.CountryCode)
			}

			// Verify international phone duplicate detection catches this applicant from another user
			avail, err := restSvc.CheckMerchantAvailability(ctx, custUser.ID, sc.merchPhone, "LIC-"+sc.code+"-"+suffix, "")
			if err != nil {
				t.Fatalf("[%s] availability check failed: %v", sc.code, err)
			}
			if !avail.PhoneTaken || !avail.TradeLicenseTaken {
				t.Fatalf("[%s] expected duplicate check phone_taken=true license_taken=true, got %+v", sc.code, avail)
			}

			// 5. Admin Approves Merchant Application
			if err := adminRepo.ReviewMerchantApplication(ctx, app.ID, adminID, "approve", "Verified "+sc.code+" store", true); err != nil {
				t.Fatalf("[%s] admin approve failed: %v", sc.code, err)
			}

			var m models.Merchant
			if err := db.First(&m, "user_id = ?", merchUser.ID).Error; err != nil {
				t.Fatalf("[%s] approved merchant row not found: %v", sc.code, err)
			}
			cleanupMerchants = append(cleanupMerchants, m.ID)
			if m.CountryID == nil {
				t.Fatalf("[%s] approved merchant CountryID is nil!", sc.code)
			}
			if gotCur := m.ResolveCurrency(db); gotCur != sc.currency {
				t.Fatalf("[%s] merchant currency mismatch: got %s want %s", sc.code, gotCur, sc.currency)
			}
			loadedMerchant, err := restRepo.FindByID(ctx, m.ID)
			if err != nil || loadedMerchant == nil || loadedMerchant.Country == nil || loadedMerchant.Country.Currency != sc.currency {
				t.Fatalf("[%s] restRepo.FindByID Country preload mismatch: %+v err=%v", sc.code, loadedMerchant, err)
			}

			// 6. Seed Product in the approved merchant's catalog
			prodID := uuid.New()
			if err := db.Exec(`
				INSERT INTO products (id, merchant_id, name, price, is_available)
				VALUES (?, ?, ?, ?, true)`,
				prodID, m.ID, sc.code+" Signature Dish", sc.itemPriceMinor,
			).Error; err != nil {
				t.Fatalf("[%s] create product failed: %v", sc.code, err)
			}
			cleanupProducts = append(cleanupProducts, prodID)

			// 7. Quote Order as the Customer
			quoteReq := &order.CreateOrderRequest{
				MerchantID:      m.ID,
				OrderType:       order.OrderTypeDelivery,
				PaymentMethod:   sc.payMethod,
				DeliveryAddress: sc.address,
				DeliveryLat:     sc.lat + 0.005,
				DeliveryLng:     sc.lng + 0.005,
				Items: []order.OrderItemRequest{
					{ProductID: prodID, ItemName: sc.code + " Signature Dish", Quantity: 1},
				},
			}
			q, err := orderSvc.QuoteOrder(ctx, custUser.ID, quoteReq)
			if err != nil {
				t.Fatalf("[%s] QuoteOrder failed: %v", sc.code, err)
			}
			if !q.Deliverable || q.Reason != "" || q.PaymentError != "" {
				t.Fatalf("[%s] quote blocked unexpectedly: deliverable=%v reason=%q payErr=%q itemErrs=%+v", sc.code, q.Deliverable, q.Reason, q.PaymentError, q.ItemErrors)
			}
			if q.CountryCode != sc.code || q.Currency != sc.currency {
				t.Fatalf("[%s] quote currency/country mismatch: got %s/%s", sc.code, q.CountryCode, q.Currency)
			}
			if sc.code != "BD" {
				if q.DeliveryFee != sc.expectDelivFee || q.ServiceFee != sc.expectSvcFee {
					t.Fatalf("[%s] fees mismatch: got deliv=%d svc=%d, want %d/%d", sc.code, q.DeliveryFee, q.ServiceFee, sc.expectDelivFee, sc.expectSvcFee)
				}
			}
			for _, want := range sc.expectAllowed {
				if !slices.Contains(q.PaymentOptionsAllowed, want) {
					t.Fatalf("[%s] expected allowed payment %q in %v", sc.code, want, q.PaymentOptionsAllowed)
				}
			}
			for _, blocked := range sc.expectBlocked {
				if slices.Contains(q.PaymentOptionsAllowed, blocked) {
					t.Fatalf("[%s] unexpected blocked payment %q in %v", sc.code, blocked, q.PaymentOptionsAllowed)
				}
			}

			// Verify blocked payment method fails if explicitly requested
			if len(sc.expectBlocked) > 0 {
				badPayReq := *quoteReq
				badPayReq.PaymentMethod = sc.expectBlocked[0]
				badQ, err := orderSvc.QuoteOrder(ctx, custUser.ID, &badPayReq)
				if err != nil {
					t.Fatalf("[%s] soft quote error: %v", sc.code, err)
				}
				if badQ.PaymentError == "" {
					t.Fatalf("[%s] expected PaymentError when using disallowed method %q", sc.code, badPayReq.PaymentMethod)
				}
			}

			// 8. Place Real Order via CreateOrder
			ord, err := orderSvc.CreateOrder(ctx, custUser.ID, quoteReq, "127.0.0.1", "KAZI-E2E/1.0")
			if err != nil {
				t.Fatalf("[%s] CreateOrder failed: %v", sc.code, err)
			}
			cleanupOrders = append(cleanupOrders, ord.ID)
			if ord.CountryCode != sc.code || ord.Currency != sc.currency {
				t.Fatalf("[%s] persisted order country/currency mismatch: got %s/%s", sc.code, ord.CountryCode, ord.Currency)
			}
			if ord.TotalAmount <= sc.itemPriceMinor {
				t.Fatalf("[%s] expected positive total > subtotal %d, got %d", sc.code, sc.itemPriceMinor, ord.TotalAmount)
			}
		})
	}

	// Dedicated UK (GB) Rider Onboarding + London Ride Booking E2E verification
	t.Run("Market_GB_RiderOnboarding_And_LondonRide", func(t *testing.T) {
		ukRiderAuth, err := authSvc.Register(ctx, &auth.RegisterRequest{
			FullName:    "UK London Rider",
			Phone:       "+447" + suffix + "888",
			Email:       fmt.Sprintf("uk_rider_%s@kazi.local", suffix),
			Password:    "SecretPass123!",
			CountryCode: "GB",
		})
		if err != nil {
			t.Fatalf("UK rider register failed: %v", err)
		}
		ukRider := ukRiderAuth.User
		cleanupUsers = append(cleanupUsers, ukRider.ID)

		dApp, err := logSvc.SubmitOnboarding(ctx, ukRider.ID, &logistics.SubmitOnboardingRequest{
			VehicleType:   "car",
			VehicleNumber: "LD26 UKZ",
			LicenseNumber: "SMITH912345AB9XY",
			LicenseExpiry: time.Now().AddDate(2, 0, 0).Format("2006-01-02"),
			NIDNumber:     "QQ123456C", // UK National Insurance alphanumeric ID
		})
		if err != nil {
			t.Fatalf("UK rider onboarding failed: %v", err)
		}
		cleanupDriverApps = append(cleanupDriverApps, dApp.ID)
		if dApp.CountryCode != "GB" {
			t.Fatalf("UK driver onboarding app country_code mismatch: got %s", dApp.CountryCode)
		}

		// Approve UK Rider & verify drivers.country_id + country_code = GB
		if err := logRepo.ApproveOnboarding(ctx, dApp.ID, adminID, true, "Verified UK rider", true); err != nil {
			t.Fatalf("UK rider approve failed: %v", err)
		}
		var approvedDrv models.Driver
		if err := db.First(&approvedDrv, "user_id = ?", ukRider.ID).Error; err != nil {
			t.Fatalf("approved UK driver row missing: %v", err)
		}
		t.Cleanup(func() { _ = db.Exec(`DELETE FROM drivers WHERE id = ?`, approvedDrv.ID) })
		if approvedDrv.CountryID == nil || approvedDrv.CountryCode != "GB" {
			t.Fatalf("UK driver country mismatch: id=%v code=%q", approvedDrv.CountryID, approvedDrv.CountryCode)
		}

		ukPassengerAuth, err := authSvc.Register(ctx, &auth.RegisterRequest{
			FullName:    "UK Passenger",
			Phone:       "+447" + suffix + "777",
			Email:       fmt.Sprintf("uk_pass_%s@kazi.local", suffix),
			Password:    "SecretPass123!",
			CountryCode: "GB",
		})
		if err != nil {
			t.Fatalf("UK passenger register failed: %v", err)
		}
		cleanupUsers = append(cleanupUsers, ukPassengerAuth.User.ID)

		ride, err := logSvc.RequestRide(ctx, ukPassengerAuth.User.ID, &logistics.RequestRideRequest{
			VehicleType:    "car",
			PickupLat:      51.5074,
			PickupLng:      -0.1278,
			PickupAddress:  "Trafalgar Square, London WC2N 5DN",
			DropoffLat:     51.5155,
			DropoffLng:     -0.1419,
			DropoffAddress: "Oxford Circus, London W1B 3AG",
			PaymentMethod:  "apple_pay",
		})
		if err != nil {
			t.Fatalf("UK London ride request with apple_pay failed: %v", err)
		}
		cleanupRides = append(cleanupRides, ride.ID)
		if ride.CountryCode != "GB" || ride.Currency != "GBP" {
			t.Fatalf("UK ride country/currency mismatch: got %s/%s", ride.CountryCode, ride.Currency)
		}
	})
}
