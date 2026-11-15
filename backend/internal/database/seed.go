package database

import (
	"log"
	"time"

	"github.com/kazi/delivery-platform/internal/modules/auth"
	"github.com/kazi/delivery-platform/internal/modules/logistics"
	"github.com/kazi/delivery-platform/internal/modules/order"
	"github.com/kazi/delivery-platform/internal/modules/payment"
	"github.com/kazi/delivery-platform/internal/modules/restaurant"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// SeedDatabase seeds initial development data if the database is fresh
func SeedDatabase(db *gorm.DB) error {
	var userCount int64
	db.Model(&auth.User{}).Count(&userCount)
	if userCount > 0 {
		// Already seeded
		return nil
	}

	log.Println("🌱 Fresh database detected. Seeding comprehensive international-grade data...")

	// 1. Password Hash (default: "Password@123")
	hash, err := bcrypt.GenerateFromPassword([]byte("Password@123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	defaultPassword := string(hash)

	// 2. Seed Users
	// Super Admin
	admin := auth.User{
		FullName:     "সুপার অ্যাডমিন (Super Admin)",
		Phone:        "+8801700000000",
		Email:        "admin@platform.com",
		PasswordHash: defaultPassword,
		Role:         auth.RoleAdmin,
		IsActive:     true,
		IsVerified:   true,
	}
	db.Create(&admin)

	// Merchant 1: Kacchi Bhai
	merchantKacchi := auth.User{
		FullName:     "কাচ্চি ভাই ম্যানেজার (Kacchi Bhai)",
		Phone:        "+8801711111111",
		Email:        "merchant@kacchibhai.com",
		PasswordHash: defaultPassword,
		Role:         auth.RoleMerchant,
		IsActive:     true,
		IsVerified:   true,
	}
	db.Create(&merchantKacchi)

	// Merchant 2: Turbo Mart
	merchantMart := auth.User{
		FullName:     "টার্বো মার্ট ম্যানেজার (Turbo Mart)",
		Phone:        "+8801711111112",
		Email:        "mart@turbomart.com",
		PasswordHash: defaultPassword,
		Role:         auth.RoleMerchant,
		IsActive:     true,
		IsVerified:   true,
	}
	db.Create(&merchantMart)

	// Merchant 3: Chillox
	merchantChillox := auth.User{
		FullName:     "চিলক্স ম্যানেজার (Chillox)",
		Phone:        "+8801711111113",
		Email:        "banani@chilloxbd.com",
		PasswordHash: defaultPassword,
		Role:         auth.RoleMerchant,
		IsActive:     true,
		IsVerified:   true,
	}
	db.Create(&merchantChillox)

	// Rider 1: Kamrul (Motorcycle)
	riderUser1 := auth.User{
		FullName:     "কামরুল হাসান (Rider 1)",
		Phone:        "+8801722222222",
		Email:        "rider1@platform.com",
		PasswordHash: defaultPassword,
		Role:         auth.RoleRider,
		IsActive:     true,
		IsVerified:   true,
	}
	db.Create(&riderUser1)

	// Rider 2: Shakil (Bicycle)
	riderUser2 := auth.User{
		FullName:     "শাকিল আহমেদ (Rider 2)",
		Phone:        "+8801722222223",
		Email:        "rider2@platform.com",
		PasswordHash: defaultPassword,
		Role:         auth.RoleRider,
		IsActive:     true,
		IsVerified:   true,
	}
	db.Create(&riderUser2)

	// Customer 1: Asif Ahmed
	customer1 := auth.User{
		FullName:     "আসিফ আহমেদ (Customer)",
		Phone:        "+8801733333333",
		Email:        "customer@gmail.com",
		PasswordHash: defaultPassword,
		Role:         auth.RoleCustomer,
		IsActive:     true,
		IsVerified:   true,
	}
	db.Create(&customer1)

	// Customer 2: Nusrat Jahan
	customer2 := auth.User{
		FullName:     "নুসরাত জাহান (Customer 2)",
		Phone:        "+8801733333334",
		Email:        "nusrat@gmail.com",
		PasswordHash: defaultPassword,
		Role:         auth.RoleCustomer,
		IsActive:     true,
		IsVerified:   true,
	}
	db.Create(&customer2)

	// Addresses
	db.Create(&auth.Address{
		UserID:               customer1.ID,
		Label:                "Home",
		AddressLine:          "বাড়ি ১২, রোড ৭, ধানমন্ডি, ঢাকা",
		Latitude:             23.7490,
		Longitude:            90.3780,
		DeliveryInstructions: "দারোয়ান মামার কাছে দিয়ে কল দিন",
		IsDefault:            true,
	})
	db.Create(&auth.Address{
		UserID:               customer1.ID,
		Label:                "Office",
		AddressLine:          "লেভেল ৫, হাউজ ৪২, কামাল আতাতুর্ক এভিনিউ, বনানী",
		Latitude:             23.7937,
		Longitude:            90.4066,
		DeliveryInstructions: "রিসিপশনে রেখে নাম এন্ট্রি করুন",
		IsDefault:            false,
	})
	db.Create(&auth.Address{
		UserID:               customer2.ID,
		Label:                "Home",
		AddressLine:          "অ্যাপার্টমেন্ট ৪-বি, গুলশান ২, ঢাকা",
		Latitude:             23.7925,
		Longitude:            90.4152,
		DeliveryInstructions: "লিফটের ৪ এ কলিংবেল চাপুন",
		IsDefault:            true,
	})

	// 3. Seed Delivery Zones
	zoneDhanmondi := restaurant.Zone{
		Name:            "ধানমন্ডি জোন (Dhanmondi)",
		City:            "Dhaka",
		BaseDeliveryFee: 30.00,
		PerKmFee:        10.00,
		SurgeMultiplier: 1.00,
		IsActive:        true,
	}
	db.Create(&zoneDhanmondi)

	zoneGulshan := restaurant.Zone{
		Name:            "গুলশান ও বনানী জোন (Gulshan & Banani)",
		City:            "Dhaka",
		BaseDeliveryFee: 40.00,
		PerKmFee:        12.00,
		SurgeMultiplier: 1.10,
		IsActive:        true,
	}
	db.Create(&zoneGulshan)

	zoneUttara := restaurant.Zone{
		Name:            "উত্তরা জোন (Uttara)",
		City:            "Dhaka",
		BaseDeliveryFee: 35.00,
		PerKmFee:        10.00,
		SurgeMultiplier: 1.00,
		IsActive:        true,
	}
	db.Create(&zoneUttara)

	// 4. Seed Stores
	// Store 1: Kacchi Bhai
	kacchiRest := restaurant.Restaurant{
		OwnerID:        merchantKacchi.ID,
		ZoneID:         zoneDhanmondi.ID,
		Name:           "কাচ্চি ভাই - ধানমন্ডি",
		Slug:           "kacchi-bhai-dhanmondi",
		StoreType:      restaurant.StoreTypeRestaurant,
		Description:    "ঐতিহ্যবাহী পুরান ঢাকার খাঁটি কাচ্চি বিরিয়ানি ও কাবাব।",
		AddressLine:    "রোড ২/এ, ধানমন্ডি, ঢাকা",
		Latitude:       23.7461,
		Longitude:      90.3742,
		CommissionRate: 15.00,
		AvgPrepTime:    25,
		Rating:         4.8,
		TotalReviews:   128,
		IsActive:       true,
		Status:         restaurant.StoreStatusApproved,
	}
	db.Create(&kacchiRest)

	// Store 2: Turbo Mart (10-min Grocery)
	turboMart := restaurant.Restaurant{
		OwnerID:        merchantMart.ID,
		ZoneID:         zoneDhanmondi.ID,
		Name:           "টার্বো এক্সপ্রেস মার্ট (১০-মিনিট গ্রোসারি)",
		Slug:           "turbo-express-mart-dhanmondi",
		StoreType:      restaurant.StoreTypeGrocery,
		Description:    "১০ মিনিটে তাজা দুধ, ডিম, রুটি ও নিত্যপ্রয়োজনীয় গ্রোসারি ডেলিভারি।",
		AddressLine:    "রোড ৮/এ, ধানমন্ডি, ঢাকা",
		Latitude:       23.7505,
		Longitude:      90.3768,
		CommissionRate: 10.00,
		AvgPrepTime:    10,
		Rating:         4.9,
		TotalReviews:   340,
		IsActive:       true,
		Status:         restaurant.StoreStatusApproved,
	}
	db.Create(&turboMart)

	// Store 3: Chillox Banani
	chilloxRest := restaurant.Restaurant{
		OwnerID:        merchantChillox.ID,
		ZoneID:         zoneGulshan.ID,
		Name:           "চিলক্স বার্গার্স - বনানী",
		Slug:           "chillox-burgers-banani",
		StoreType:      restaurant.StoreTypeRestaurant,
		Description:    "জুসি বিফ প্যাটি, চিজ ব্লাস্ট বার্গার ও প্রিমিয়াম শেক।",
		AddressLine:    "রোড ১১, ব্লক ডি, বনানী, ঢাকা",
		Latitude:       23.7942,
		Longitude:      90.4045,
		CommissionRate: 18.00,
		AvgPrepTime:    20,
		Rating:         4.7,
		TotalReviews:   215,
		IsActive:       true,
		Status:         restaurant.StoreStatusApproved,
	}
	db.Create(&chilloxRest)

	// Operating Hours for Stores
	for day := 0; day <= 6; day++ {
		db.Create(&restaurant.OperatingHour{
			RestaurantID: kacchiRest.ID,
			DayOfWeek:    day,
			OpenTime:     "11:00",
			CloseTime:    "23:00",
			IsClosed:     false,
		})
		db.Create(&restaurant.OperatingHour{
			RestaurantID: turboMart.ID,
			DayOfWeek:    day,
			OpenTime:     "07:00",
			CloseTime:    "23:59",
			IsClosed:     false,
		})
		db.Create(&restaurant.OperatingHour{
			RestaurantID: chilloxRest.ID,
			DayOfWeek:    day,
			OpenTime:     "12:00",
			CloseTime:    "23:30",
			IsClosed:     false,
		})
	}

	// 5. Seed Menu Items & Categories
	// Kacchi Bhai Menu
	catBiryani := restaurant.Category{
		RestaurantID: kacchiRest.ID,
		Name:         "বিরিয়ানি ও পোলাও",
		Slug:         "biryani-polao",
		Priority:     1,
		IsActive:     true,
	}
	db.Create(&catBiryani)

	itemKacchiBasmati := restaurant.MenuItem{
		RestaurantID:  kacchiRest.ID,
		CategoryID:    catBiryani.ID,
		Name:          "বাসমতি খাসির কাচ্চি বিরিয়ানি",
		Description:   "১:১ প্রিমিয়াম বাসমতি চাল, নরম খাসির মাংস ও স্পেশাল আলু সহ পরিবেশিত।",
		BasePrice:     320.00,
		DiscountPrice: 290.00,
		IsAvailable:   true,
		FoodType:      restaurant.FoodTypeHalal,
		SpicyLevel:    "MEDIUM",
		Priority:      1,
	}
	db.Create(&itemKacchiBasmati)

	addonKacchi := restaurant.AddonGroup{
		MenuItemID:   itemKacchiBasmati.ID,
		Name:         "অতিরিক্ত সাইড ও ড্রিংকস",
		MinSelection: 0,
		MaxSelection: 3,
		IsRequired:   false,
	}
	db.Create(&addonKacchi)
	db.Create(&restaurant.AddonOption{AddonGroupID: addonKacchi.ID, Name: "এক্সট্রা ঘি ভাজা আলু", Price: 20.00, IsAvailable: true})
	db.Create(&restaurant.AddonOption{AddonGroupID: addonKacchi.ID, Name: "স্পেশাল বোরহানি (২৫০ মি.লি.)", Price: 50.00, IsAvailable: true})
	db.Create(&restaurant.AddonOption{AddonGroupID: addonKacchi.ID, Name: "মচমচে জালি কাবাব", Price: 60.00, IsAvailable: true})

	itemMorogPolao := restaurant.MenuItem{
		RestaurantID:  kacchiRest.ID,
		CategoryID:    catBiryani.ID,
		Name:          "স্পেশাল মোরগ পোলাও",
		Description:   "দেশি ঘিয়ে রান্না সুগন্ধি চিনিগুঁড়া চাল ও বড় এক পিস চিকেন রোস্ট।",
		BasePrice:     260.00,
		DiscountPrice: 240.00,
		IsAvailable:   true,
		FoodType:      restaurant.FoodTypeHalal,
		SpicyLevel:    "MILD",
		Priority:      2,
	}
	db.Create(&itemMorogPolao)

	// Turbo Mart Menu (Express Grocery)
	catDairy := restaurant.Category{
		RestaurantID: turboMart.ID,
		Name:         "দুগ্ধজাত ও ডিম (Dairy & Eggs)",
		Slug:         "dairy-eggs",
		Priority:     1,
		IsActive:     true,
	}
	db.Create(&catDairy)

	db.Create(&restaurant.MenuItem{
		RestaurantID:  turboMart.ID,
		CategoryID:    catDairy.ID,
		Name:          "আড়ং ডেইরি পাস্তুরিত তরল দুধ (১ লিটার)",
		Description:   "১০০% খাঁটি ও তাজা গরুর দুধ।",
		BasePrice:     95.00,
		DiscountPrice: 90.00,
		IsAvailable:   true,
		FoodType:      restaurant.FoodTypeVeg,
		Priority:      1,
	})

	db.Create(&restaurant.MenuItem{
		RestaurantID:  turboMart.ID,
		CategoryID:    catDairy.ID,
		Name:          "ফার্মের লাল ডিম (১ ডজন - ১২ পিস)",
		Description:   "গ্রেড এ মানের পুষ্টিকর তাজা ডিম।",
		BasePrice:     155.00,
		DiscountPrice: 145.00,
		IsAvailable:   true,
		FoodType:      restaurant.FoodTypeHalal,
		Priority:      2,
	})

	// Chillox Burgers Menu
	catBurgers := restaurant.Category{
		RestaurantID: chilloxRest.ID,
		Name:         "গুরমে বার্গার্স (Gourmet Burgers)",
		Slug:         "gourmet-burgers",
		Priority:     1,
		IsActive:     true,
	}
	db.Create(&catBurgers)

	itemBurger := restaurant.MenuItem{
		RestaurantID:  chilloxRest.ID,
		CategoryID:    catBurgers.ID,
		Name:          "বিফ চিজ ব্লাস্ট বার্গার",
		Description:   "ডাবল বিফ প্যাটি, চিজ ফিলিং এবং স্পেশাল সিগনেচার সস।",
		BasePrice:     350.00,
		DiscountPrice: 320.00,
		IsAvailable:   true,
		FoodType:      restaurant.FoodTypeHalal,
		SpicyLevel:    "MEDIUM",
		Priority:      1,
	}
	db.Create(&itemBurger)

	addonBurger := restaurant.AddonGroup{
		MenuItemID:   itemBurger.ID,
		Name:         "এক্সট্রা টপিং",
		MinSelection: 0,
		MaxSelection: 2,
		IsRequired:   false,
	}
	db.Create(&addonBurger)
	db.Create(&restaurant.AddonOption{AddonGroupID: addonBurger.ID, Name: "আমেরিকান চিজ স্লাইস", Price: 40.00, IsAvailable: true})
	db.Create(&restaurant.AddonOption{AddonGroupID: addonBurger.ID, Name: "বিফ বেকন ক্রাঞ্চ", Price: 60.00, IsAvailable: true})

	// 6. Seed Riders & Shift
	rider1 := logistics.Rider{
		UserID:        riderUser1.ID,
		VehicleType:   logistics.VehicleBike,
		VehicleNumber: "ঢাকা মেট্রো-হ-১২৩৪",
		LicenseNumber: "DL-88291039",
		NIDNumber:     "1994829102910",
		IsOnline:      true,
		IsBusy:        false,
		CurrentLat:    23.7465,
		CurrentLng:    90.3748,
		Rating:        4.9,
		TotalTrips:    152,
		IsApproved:    true,
	}
	db.Create(&rider1)

	rider2 := logistics.Rider{
		UserID:        riderUser2.ID,
		VehicleType:   logistics.VehicleBicycle,
		VehicleNumber: "সাইকেল-ধানমন্ডি-০৯",
		NIDNumber:     "1998392019201",
		IsOnline:      true,
		IsBusy:        false,
		CurrentLat:    23.7495,
		CurrentLng:    90.3775,
		Rating:        4.8,
		TotalTrips:    84,
		IsApproved:    true,
	}
	db.Create(&rider2)

	// Rider Cash Limits
	db.Create(&payment.RiderCashLimit{
		RiderID:       rider1.ID,
		CollectedCash: 1250.00,
		MaxCashLimit:  5000.00,
		IsBlocked:     false,
	})
	db.Create(&payment.RiderCashLimit{
		RiderID:       rider2.ID,
		CollectedCash: 450.00,
		MaxCashLimit:  3000.00,
		IsBlocked:     false,
	})

	// 7. Seed Wallets & Ledger
	// Customer 1 Wallet
	wCustomer1 := payment.Wallet{
		UserID:    customer1.ID,
		UserRole:  "CUSTOMER",
		Currency:  "BDT",
		Balance:   500.00,
		Version:   2,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	db.Create(&wCustomer1)

	db.Create(&payment.WalletTransaction{
		WalletID:      wCustomer1.ID,
		UserID:        customer1.ID,
		Amount:        500.00,
		Type:          payment.TxTypeCredit,
		Source:        payment.SourceWalletTopup,
		ReferenceID:   "BKASH-TOPUP-99201",
		BalanceBefore: 0.00,
		BalanceAfter:  500.00,
		Description:   "bKash ওয়ালেট টপআপ সফল",
		CreatedAt:     time.Now().UTC().Add(-2 * time.Hour),
	})

	// Rider 1 Wallet
	wRider1 := payment.Wallet{
		UserID:    riderUser1.ID,
		UserRole:  "RIDER",
		Currency:  "BDT",
		Balance:   1450.00,
		Version:   3,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	db.Create(&wRider1)

	// Merchant Kacchi Wallet
	wMerchantKacchi := payment.Wallet{
		UserID:    merchantKacchi.ID,
		UserRole:  "MERCHANT",
		Currency:  "BDT",
		Balance:   18420.00,
		Version:   5,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	db.Create(&wMerchantKacchi)

	// 8. Seed Promotional Coupons
	now := time.Now().UTC()
	db.Create(&order.Coupon{
		Code:              "KAZI50",
		Title:             "৫০ টাকা ফ্ল্যাট ডিসকাউন্ট",
		DiscountType:      order.DiscountFixed,
		DiscountValue:     50.00,
		MinOrderAmount:    250.00,
		MaxDiscountAmount: 50.00,
		UsageLimit:        500,
		UsedCount:         12,
		ValidFrom:         now.Add(-24 * time.Hour),
		ValidUntil:        now.Add(30 * 24 * time.Hour),
		IsActive:          true,
	})

	db.Create(&order.Coupon{
		Code:              "SUPERAPP",
		Title:             "২০% স্পেশাল অফার",
		DiscountType:      order.DiscountPercentage,
		DiscountValue:     20.00,
		MinOrderAmount:    300.00,
		MaxDiscountAmount: 100.00,
		UsageLimit:        1000,
		UsedCount:         45,
		ValidFrom:         now.Add(-24 * time.Hour),
		ValidUntil:        now.Add(60 * 24 * time.Hour),
		IsActive:          true,
	})

	db.Create(&order.Coupon{
		Code:              "FREESHIP",
		Title:             "ফ্রি ডেলিভারি অফার",
		DiscountType:      order.DiscountFixed,
		DiscountValue:     30.00,
		MinOrderAmount:    200.00,
		MaxDiscountAmount: 30.00,
		UsageLimit:        2000,
		UsedCount:         89,
		ValidFrom:         now.Add(-24 * time.Hour),
		ValidUntil:        now.Add(90 * 24 * time.Hour),
		IsActive:          true,
	})

	// 9. Seed Sample Live Orders
	// Order 1: Active Order in Kitchen (PREPARING)
	order1 := order.Order{
		OrderNumber:        "ORD-202611-1001",
		CustomerID:         customer1.ID,
		RestaurantID:       &kacchiRest.ID,
		RiderID:            &rider1.ID,
		ZoneID:             zoneDhanmondi.ID,
		OrderType:          order.OrderTypeFood,
		Status:             order.StatusPreparing,
		ItemsTotal:         360.00,
		DeliveryFee:        30.00,
		PlatformFee:        5.00,
		DiscountAmount:     50.00,
		CouponCode:         "KAZI50",
		GrandTotal:         345.00,
		PaymentMethod:      order.PaymentMethodBKash,
		PaymentStatus:      order.PaymentStatusPaid,
		TransactionID:      "BKASH-TRX-88291039",
		HandoverPIN:        "4821",
		DeliveryOTP:        "9104",
		DeliveryAddress:    "বাড়ি ১২, রোড ৭, ধানমন্ডি, ঢাকা",
		DeliveryLat:        23.7490,
		DeliveryLng:        90.3780,
		DeliveryNotes:      "দারোয়ান মামার কাছে দিয়ে কল দিন",
		PrepTimeMinutes:    25,
		IsPriorityDelivery: true,
		CreatedAt:          now.Add(-15 * time.Minute),
		UpdatedAt:          now.Add(-5 * time.Minute),
	}
	db.Create(&order1)

	orderItem1 := order.OrderItem{
		OrderID:    order1.ID,
		MenuItemID: itemKacchiBasmati.ID,
		ItemName:   itemKacchiBasmati.Name,
		Quantity:   1,
		UnitPrice:  290.00,
		TotalPrice: 360.00,
		Notes:      "ঝাল কম দিবেন প্লিজ",
	}
	db.Create(&orderItem1)

	db.Create(&order.OrderItemAddon{
		OrderItemID:   orderItem1.ID,
		AddonOptionID: 1,
		AddonName:     "এক্সট্রা ঘি ভাজা আলু",
		Price:         20.00,
	})
	db.Create(&order.OrderItemAddon{
		OrderItemID:   orderItem1.ID,
		AddonOptionID: 2,
		AddonName:     "স্পেশাল বোরহানি (২৫০ মি.লি.)",
		Price:         50.00,
	})

	db.Create(&order.OrderStatusLog{
		OrderID:        order1.ID,
		PreviousStatus: "",
		NewStatus:      order.StatusPlaced,
		Notes:          "কাস্টমার bKash পেমেন্ট সম্পন্ন করে অর্ডার প্লেস করেছেন",
		CreatedAt:      now.Add(-15 * time.Minute),
	})
	db.Create(&order.OrderStatusLog{
		OrderID:        order1.ID,
		PreviousStatus: order.StatusPlaced,
		NewStatus:      order.StatusAcceptedByRest,
		Notes:          "কাচ্চি ভাই কিচেন অর্ডার গ্রহণ করেছে",
		CreatedAt:      now.Add(-12 * time.Minute),
	})
	db.Create(&order.OrderStatusLog{
		OrderID:        order1.ID,
		PreviousStatus: order.StatusAcceptedByRest,
		NewStatus:      order.StatusPreparing,
		Notes:          "খাবার রান্না ও প্যাকিং চলছে",
		CreatedAt:      now.Add(-5 * time.Minute),
	})

	// Order 2: Delivered Order with 5-star Review
	order2 := order.Order{
		OrderNumber:     "ORD-202611-0982",
		CustomerID:      customer1.ID,
		RestaurantID:    &chilloxRest.ID,
		RiderID:         &rider1.ID,
		ZoneID:          zoneGulshan.ID,
		OrderType:       order.OrderTypeFood,
		Status:          order.StatusDelivered,
		ItemsTotal:      320.00,
		DeliveryFee:     40.00,
		PlatformFee:     5.00,
		GrandTotal:      365.00,
		PaymentMethod:   order.PaymentMethodCOD,
		PaymentStatus:   order.PaymentStatusPaid,
		HandoverPIN:     "1234",
		DeliveryOTP:     "5678",
		DeliveryAddress: "বাড়ি ১২, রোড ৭, ধানমন্ডি, ঢাকা",
		DeliveryLat:     23.7490,
		DeliveryLng:     90.3780,
		CreatedAt:       now.Add(-2 * 24 * time.Hour),
		UpdatedAt:       now.Add(-2 * 24 * time.Hour + 35*time.Minute),
	}
	db.Create(&order2)

	db.Create(&order.OrderItem{
		OrderID:    order2.ID,
		MenuItemID: itemBurger.ID,
		ItemName:   itemBurger.Name,
		Quantity:   1,
		UnitPrice:  320.00,
		TotalPrice: 320.00,
	})

	db.Create(&order.Review{
		OrderID:      order2.ID,
		CustomerID:   customer1.ID,
		RestaurantID: &chilloxRest.ID,
		RiderID:      &rider1.ID,
		StoreRating:  5,
		RiderRating:  5,
		Comment:      "খুবই গরম এবং সুস্বাদু বার্গার ছিল! ডেলিভারিও অনেক ফাস্ট।",
		CreatedAt:    now.Add(-2 * 24 * time.Hour + 50*time.Minute),
		UpdatedAt:    now.Add(-2 * 24 * time.Hour + 50*time.Minute),
	})

	// Order 3: 3PL Courier Consignment (Steadfast Courier Booking)
	order3 := order.Order{
		OrderNumber:     "PARCEL-202611-3012",
		CustomerID:      customer2.ID,
		ZoneID:          zoneGulshan.ID,
		OrderType:       order.OrderTypeCourier,
		Status:          order.StatusPickedUp,
		ItemsTotal:      0.00,
		DeliveryFee:     130.00,
		PlatformFee:     10.00,
		GrandTotal:      140.00,
		PaymentMethod:   order.PaymentMethodCOD,
		PaymentStatus:   order.PaymentStatusUnpaid,
		HandoverPIN:     "7788",
		DeliveryOTP:     "3344",
		DeliveryAddress: "হাউজ ২১, রোড ৫, বায়েজিদ বোস্তামী, চট্টগ্রাম",
		DeliveryLat:     22.3569,
		DeliveryLng:     91.7832,
		CreatedAt:       now.Add(-5 * time.Hour),
		UpdatedAt:       now.Add(-2 * time.Hour),
	}
	db.Create(&order3)

	db.Create(&logistics.CourierConsignment{
		OrderID:       order3.ID,
		CourierName:   logistics.CourierSteadfast,
		ConsignmentID: "CONS-8829103",
		TrackingCode:  "STEAD-88392019",
		CourierStatus: "IN_TRANSIT",
		CODAmount:     1250.00,
		CourierCharge: 130.00,
		CreatedAt:     now.Add(-5 * time.Hour),
		UpdatedAt:     now.Add(-2 * time.Hour),
	})

	// 10. Seed Cuisine Tags (Rappi-style browsable categories)
	cuisineTags := []restaurant.CuisineTag{
		{Name: "Biryani", NameBn: "বিরিয়ানি", Slug: "biryani", Priority: 1, IsActive: true},
		{Name: "Burger", NameBn: "বার্গার", Slug: "burger", Priority: 2, IsActive: true},
		{Name: "Pizza", NameBn: "পিৎজা", Slug: "pizza", Priority: 3, IsActive: true},
		{Name: "Chicken", NameBn: "চিকেন", Slug: "chicken", Priority: 4, IsActive: true},
		{Name: "Kacchi", NameBn: "কাচ্চি", Slug: "kacchi", Priority: 5, IsActive: true},
		{Name: "Chinese", NameBn: "চাইনিজ", Slug: "chinese", Priority: 6, IsActive: true},
		{Name: "Thai", NameBn: "থাই", Slug: "thai", Priority: 7, IsActive: true},
		{Name: "Kebab", NameBn: "কাবাব", Slug: "kebab", Priority: 8, IsActive: true},
		{Name: "Dessert", NameBn: "ডেজার্ট", Slug: "dessert", Priority: 9, IsActive: true},
		{Name: "Juice & Shake", NameBn: "জুস ও শেক", Slug: "juice-shake", Priority: 10, IsActive: true},
		{Name: "Bengali", NameBn: "বাঙালি", Slug: "bengali", Priority: 11, IsActive: true},
		{Name: "Mughlai", NameBn: "মোঘলাই", Slug: "mughlai", Priority: 12, IsActive: true},
		{Name: "Fast Food", NameBn: "ফাস্ট ফুড", Slug: "fast-food", Priority: 13, IsActive: true},
		{Name: "Seafood", NameBn: "সি ফুড", Slug: "seafood", Priority: 14, IsActive: true},
		{Name: "Healthy", NameBn: "হেলদি", Slug: "healthy", Priority: 15, IsActive: true},
		{Name: "Bakery", NameBn: "বেকারি", Slug: "bakery", Priority: 16, IsActive: true},
	}
	for i := range cuisineTags {
		db.Create(&cuisineTags[i])
	}

	// Link restaurants to cuisines
	db.Create(&restaurant.RestaurantCuisine{RestaurantID: kacchiRest.ID, CuisineTagID: cuisineTags[0].ID})  // Biryani
	db.Create(&restaurant.RestaurantCuisine{RestaurantID: kacchiRest.ID, CuisineTagID: cuisineTags[4].ID})  // Kacchi
	db.Create(&restaurant.RestaurantCuisine{RestaurantID: kacchiRest.ID, CuisineTagID: cuisineTags[11].ID}) // Mughlai
	db.Create(&restaurant.RestaurantCuisine{RestaurantID: chilloxRest.ID, CuisineTagID: cuisineTags[1].ID}) // Burger
	db.Create(&restaurant.RestaurantCuisine{RestaurantID: chilloxRest.ID, CuisineTagID: cuisineTags[12].ID}) // Fast Food

	// 11. Seed Promo Banners (Rappi-style hero carousel)
	bannerStart := now.Add(-24 * time.Hour)
	bannerEnd := now.Add(30 * 24 * time.Hour)
	db.Create(&order.PromoBanner{
		Title:      "৫০% ছাড় প্রথম অর্ডারে!",
		Subtitle:   "সর্বোচ্চ ১০০ টাকা পর্যন্ত ডিসকাউন্ট",
		ImageURL:   "/uploads/banners/first-order-50off.webp",
		LinkURL:    "/restaurants",
		CouponCode: "KAZI50",
		Position:   order.BannerPositionHero,
		BgGradient: "linear-gradient(135deg, #5B4DFF 0%, #8B5CF6 100%)",
		Priority:   1,
		IsActive:   true,
		StartsAt:   &bannerStart,
		EndsAt:     &bannerEnd,
	})
	db.Create(&order.PromoBanner{
		Title:      "ফ্রি ডেলিভারি সারাদিন!",
		Subtitle:   "২০০ টাকার অর্ডারে ফ্রি ডেলিভারি",
		ImageURL:   "/uploads/banners/free-delivery.webp",
		LinkURL:    "/restaurants",
		CouponCode: "FREESHIP",
		Position:   order.BannerPositionHero,
		BgGradient: "linear-gradient(135deg, #10B981 0%, #059669 100%)",
		Priority:   2,
		IsActive:   true,
		StartsAt:   &bannerStart,
		EndsAt:     &bannerEnd,
	})
	db.Create(&order.PromoBanner{
		Title:      "টার্বো মার্ট - ১০ মিনিটে ডেলিভারি",
		Subtitle:   "দুধ, ডিম, রুটি সব এখন ১০ মিনিটে",
		ImageURL:   "/uploads/banners/turbo-mart-express.webp",
		LinkURL:    "/restaurants/turbo-express-mart-dhanmondi",
		Position:   order.BannerPositionMidPage,
		BgGradient: "linear-gradient(135deg, #F59E0B 0%, #D97706 100%)",
		Priority:   1,
		IsActive:   true,
		StartsAt:   &bannerStart,
		EndsAt:     &bannerEnd,
	})

	// 12. Seed Promo Campaign (Flash Sale)
	db.Create(&order.PromoCampaign{
		Name:                 "রমজান ফ্ল্যাশ সেল",
		Description:          "রমজানে প্রতিদিন ইফতারের আগে ২ ঘন্টা ফ্ল্যাশ সেল!",
		CampaignType:         order.CampaignFlashSale,
		DiscountType:         order.DiscountPercentage,
		DiscountValue:        30.00,
		MaxDiscount:          150.00,
		MinOrderAmount:       200.00,
		ApplicableStoreTypes: "RESTAURANT",
		IsActive:             true,
		StartsAt:             now.Add(-24 * time.Hour),
		EndsAt:               now.Add(30 * 24 * time.Hour),
		MaxRedemptions:       5000,
		CurrentRedemptions:   120,
	})

	// 13. Seed VIP Subscription
	db.Create(&payment.VIPSubscription{
		CustomerID:     customer1.ID,
		Plan:           payment.VIPPlanMonthly,
		Status:         payment.SubStatusActive,
		PricePaid:      199.00,
		Currency:       "BDT",
		StartsAt:       now.Add(-10 * 24 * time.Hour),
		ExpiresAt:      now.Add(20 * 24 * time.Hour),
		AutoRenew:      true,
		PaymentGateway: "BKASH",
		GatewayTrxID:   "BKASH-VIP-77291",
		FreeDeliveries: 15,
		UsedDeliveries: 4,
	})

	// 14. Seed Support Ticket & Refund Claim
	ticket := order.SupportTicket{
		TicketNumber: "TKT-202611-0001",
		CustomerID:   customer2.ID,
		OrderID:      &order2.ID,
		Category:     order.TicketCategoryLateDelivery,
		Subject:      "অর্ডার অনেক দেরিতে পৌঁছেছে",
		Description:  "অর্ডারটি ৩৫ মিনিটের প্রত্যাশিত সময়ের বদলে ১ ঘন্টা ২০ মিনিট পরে এসেছে। খাবার ঠান্ডা হয়ে গিয়েছিল।",
		Status:       order.TicketStatusResolved,
		AdminNotes:   "গ্রাহককে ওয়ালেটে ৫০ টাকা ক্রেডিট দেওয়া হয়েছে।",
		CreatedAt:    now.Add(-24 * time.Hour),
		UpdatedAt:    now.Add(-20 * time.Hour),
	}
	db.Create(&ticket)

	db.Create(&order.RefundClaim{
		SupportTicketID: ticket.ID,
		CustomerID:      customer2.ID,
		OrderID:         order2.ID,
		RequestedAmount: 50.00,
		ApprovedAmount:  50.00,
		Status:          order.RefundStatusCredited,
		Reason:          "দেরিতে ডেলিভারি ও ঠান্ডা খাবারের জন্য ওয়ালেট ক্রেডিট।",
		CreatedAt:       now.Add(-24 * time.Hour),
		UpdatedAt:       now.Add(-20 * time.Hour),
	})

	// 15. Seed Customer Favorite & Notifications
	db.Create(&restaurant.FavoriteRestaurant{
		CustomerID:   customer1.ID,
		RestaurantID: kacchiRest.ID,
		CreatedAt:    now.Add(-24 * time.Hour),
	})

	db.Create(&auth.Notification{
		UserID:    customer1.ID,
		Title:     "অর্ডার কনফার্মড!",
		Message:   "আপনার অর্ডার ORD-202611-1001 কাচ্চি ভাই কিচেনে প্রস্তুত করা হচ্ছে।",
		Type:      "ORDER",
		ActionURL: "/orders/1",
		IsRead:    false,
		CreatedAt: now.Add(-10 * time.Minute),
	})

	db.Create(&auth.Notification{
		UserID:    customer1.ID,
		Title:     "ওয়ালেট টপআপ সফল",
		Message:   "আপনার ওয়ালেটে ৳৫০০ সফলভাবে যোগ হয়েছে।",
		Type:      "WALLET",
		ActionURL: "/wallet",
		IsRead:    true,
		CreatedAt: now.Add(-2 * time.Hour),
	})

	log.Println("✅ Comprehensive international-grade seed data populated successfully!")
	return nil
}
