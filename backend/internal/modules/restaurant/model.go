package restaurant

import (
	"time"

	"github.com/google/uuid"
)

// Business types and statuses — must match merchants table CHECK constraints
const (
	StoreTypeRestaurant   = "restaurant"
	StoreTypeGrocery      = "grocery"
	StoreTypePharmacy     = "pharmacy"
	StoreTypeFashion      = "fashion"
	StoreTypeElectronics  = "electronics"
	StoreTypeRetail       = "retail"
	StoreTypeCloudKitchen = "cloud_kitchen"
	StoreTypeDarkStore    = "dark_store"

	StoreStatusPending   = "pending"
	StoreStatusActive    = "active"
	StoreStatusSuspended = "suspended"
	StoreStatusClosed    = "closed"

	FoodTypeHalal  = "halal"
	FoodTypeVeg    = "veg"
	FoodTypeNonVeg = "non_veg"
)

type FavoriteMerchant struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID     uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_fav_user_merchant" json:"user_id"`
	MerchantID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_fav_user_merchant" json:"merchant_id"`
	CreatedAt  time.Time `gorm:"default:now()" json:"created_at"`
}

func (FavoriteMerchant) TableName() string { return "favorite_merchants" }
