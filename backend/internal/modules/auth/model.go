package auth

import (
	"time"

	"gorm.io/gorm"
)

type Role string

const (
	RoleCustomer Role = "CUSTOMER"
	RoleMerchant Role = "MERCHANT"
	RoleRider    Role = "RIDER"
	RoleAdmin    Role = "ADMIN"
)

// User represents the central identity across the super-app (Uber Bonjour style)
type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	FullName     string         `gorm:"size:100;not null" json:"full_name"`
	Phone        string         `gorm:"size:20;uniqueIndex;not null" json:"phone"`
	Email        string         `gorm:"size:100;uniqueIndex" json:"email,omitempty"`
	PasswordHash string         `gorm:"size:255" json:"-"`
	Role         Role           `gorm:"type:varchar(20);default:'CUSTOMER';index;not null" json:"role"`
	AvatarURL    string         `gorm:"size:255" json:"avatar_url,omitempty"`
	IsActive     bool           `gorm:"default:true;index" json:"is_active"`
	IsVerified   bool           `gorm:"default:false" json:"is_verified"`
	IsVIP        bool           `gorm:"column:is_vip;default:false;index" json:"is_vip"` // Pandapro / RappiPrime subscription
	VIPExpiresAt *time.Time     `gorm:"column:vip_expires_at" json:"vip_expires_at,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Addresses     []Address      `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"addresses,omitempty"`
	Sessions      []Session      `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Notifications []Notification `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
}

// Address represents a saved customer delivery address with GPS coordinates
type Address struct {
	ID                   uint           `gorm:"primaryKey" json:"id"`
	UserID               uint           `gorm:"index;not null" json:"user_id"`
	Label                string         `gorm:"size:50;not null" json:"label"` // Home, Work, Other
	AddressLine          string         `gorm:"type:text;not null" json:"address_line"`
	Latitude             float64        `gorm:"type:decimal(10,8);not null" json:"latitude"`
	Longitude            float64        `gorm:"type:decimal(11,8);not null" json:"longitude"`
	DeliveryInstructions string         `gorm:"size:255" json:"delivery_instructions,omitempty"`
	IsDefault            bool           `gorm:"default:false" json:"is_default"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`
}

// Session represents active device login sessions and refresh tokens
type Session struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	UserID       uint      `gorm:"index;not null" json:"user_id"`
	RefreshToken string    `gorm:"size:500;uniqueIndex;not null" json:"-"`
	UserAgent    string    `gorm:"size:255" json:"user_agent"`
	IPAddress    string    `gorm:"size:45" json:"ip_address"`
	ExpiresAt    time.Time `gorm:"index;not null" json:"expires_at"`
	IsRevoked    bool      `gorm:"default:false;index" json:"is_revoked"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Notification stores in-app alerts and push history for customers, riders, and merchants
type Notification struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index;not null" json:"user_id"`
	Title     string    `gorm:"size:150;not null" json:"title"`
	Message   string    `gorm:"type:text;not null" json:"message"`
	Type      string    `gorm:"size:50;default:'ORDER';index" json:"type"` // ORDER, WALLET, PROMOTION, SYSTEM
	ActionURL string    `gorm:"size:255" json:"action_url,omitempty"`
	IsRead    bool      `gorm:"default:false;index" json:"is_read"`
	CreatedAt time.Time `gorm:"index" json:"created_at"`
}

// BlockedIP maintains IP blacklists for fraud protection (seedbd.shop admin style)
type BlockedIP struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	IPAddress   string    `gorm:"size:45;uniqueIndex;not null" json:"ip_address"`
	PhoneNumber string    `gorm:"size:30" json:"phone_number,omitempty"`
	BlockType   string    `gorm:"size:50;default:'Permanent'" json:"block_type,omitempty"`
	Reason      string    `gorm:"size:255" json:"reason,omitempty"`
	BlockedByID *uint     `gorm:"index" json:"blocked_by_id,omitempty"`
	CreatedAt   time.Time `gorm:"index" json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SystemSetting stores runtime configurable key-values without server restart
type SystemSetting struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Key         string    `gorm:"size:100;uniqueIndex;not null" json:"key"`
	Value       string    `gorm:"type:text;not null" json:"value"`
	Description string    `gorm:"size:255" json:"description,omitempty"`
	UpdatedAt   time.Time `json:"updated_at"`
}

