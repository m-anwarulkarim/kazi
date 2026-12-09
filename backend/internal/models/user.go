package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Phone         string     `gorm:"size:20;uniqueIndex;not null" json:"phone"`
	Email         *string    `gorm:"size:255;uniqueIndex" json:"email,omitempty"`
	PasswordHash  string     `gorm:"size:255" json:"-"`
	FullName      string     `gorm:"size:100;not null" json:"full_name"`
	AvatarURL     *string    `gorm:"size:500" json:"avatar_url,omitempty"`
	Locale        string     `gorm:"size:10;default:'en'" json:"locale"`
	CountryCode   string     `gorm:"size:2;default:'BD'" json:"country_code"`
	Currency      string     `gorm:"size:3;default:'BDT'" json:"currency"`
	CountryID     *uuid.UUID `gorm:"type:uuid" json:"country_id,omitempty"`
	ZoneID        *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	Timezone      string     `gorm:"size:50;default:'Asia/Dhaka'" json:"timezone"`
	Role          string     `gorm:"size:20;not null" json:"role"`
	Status        string     `gorm:"size:20;default:'active'" json:"status"`
	EmailVerified bool       `gorm:"default:false" json:"email_verified"`
	PhoneVerified bool       `gorm:"default:true" json:"phone_verified"`
	LastLoginAt   *time.Time `json:"last_login_at,omitempty"`
	CreatedAt     time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"default:now()" json:"updated_at"`
	DeletedAt     *time.Time `gorm:"index" json:"-"`

	EmergencyContactName  *string `gorm:"type:varchar(255)" json:"emergency_contact_name,omitempty"`
	EmergencyContactPhone *string `gorm:"type:varchar(20)" json:"emergency_contact_phone,omitempty"`
	NextOfKinName         *string `gorm:"type:varchar(255)" json:"next_of_kin_name,omitempty"`
	NextOfKinPhone        *string `gorm:"type:varchar(20)" json:"next_of_kin_phone,omitempty"`

	Profile   *UserProfile  `gorm:"foreignKey:UserID" json:"profile,omitempty"`
	Addresses []UserAddress `gorm:"foreignKey:UserID" json:"addresses,omitempty"`
	Country   *Country      `gorm:"foreignKey:CountryID" json:"country,omitempty"`
	Zone      *Zone         `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
}

func (User) TableName() string { return "users" }

type UserProfile struct {
	ID                uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID            uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	ProfileType       *string   `gorm:"size:20" json:"profile_type,omitempty"`
	DateOfBirth       *string   `gorm:"type:date" json:"date_of_birth,omitempty"`
	Gender            *string   `gorm:"size:10" json:"gender,omitempty"`
	DietaryPrefs      StringArr `gorm:"type:varchar[]" json:"dietary_prefs,omitempty"`
	LanguagePref      string    `gorm:"size:10;default:'en'" json:"language_pref"`
	NotificationPrefs JSON      `gorm:"type:jsonb;default:'{}'" json:"notification_prefs"`
	PrivacySettings   JSON      `gorm:"type:jsonb;default:'{}'" json:"privacy_settings"`
	CreatedAt         time.Time `gorm:"default:now()" json:"created_at"`
	UpdatedAt         time.Time `gorm:"default:now()" json:"updated_at"`
}

func (UserProfile) TableName() string { return "user_profiles" }

type UserAddress struct {
	ID            uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	Label         *string    `gorm:"size:50" json:"label,omitempty"`
	FullAddress   string     `gorm:"type:text;not null" json:"full_address"`
	Street        *string    `gorm:"size:255" json:"street,omitempty"`
	Area          *string    `gorm:"size:100" json:"area,omitempty"`
	City          *string    `gorm:"size:100" json:"city,omitempty"`
	State         *string    `gorm:"size:100" json:"state,omitempty"`
	Country       string     `gorm:"size:3;default:'BD'" json:"country"`
	CountryID     *uuid.UUID `gorm:"type:uuid" json:"country_id,omitempty"`
	ZoneID        *uuid.UUID `gorm:"type:uuid" json:"zone_id,omitempty"`
	PostalCode    *string    `gorm:"size:20" json:"postal_code,omitempty"`
	FloorUnit     *string    `gorm:"size:50" json:"floor_unit,omitempty"`
	BuildingName  *string    `gorm:"size:100" json:"building_name,omitempty"`
	Landmark      *string    `gorm:"size:255" json:"landmark,omitempty"`
	SafePlaceNote *string    `gorm:"type:text" json:"safe_place_note,omitempty"`
	Location      GeoPoint   `gorm:"type:geography(Point,4326);not null" json:"location"`
	Lat           *float64   `json:"lat,omitempty"`
	Lng           *float64   `json:"lng,omitempty"`
	What3Words    *string    `gorm:"size:100;column:what3words" json:"what3words,omitempty"`
	IsDefault     bool       `gorm:"default:false" json:"is_default"`
	CreatedAt     time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt     time.Time  `gorm:"default:now()" json:"updated_at"`
	DeletedAt     *time.Time `gorm:"index" json:"-"`

	CountryRef *Country `gorm:"foreignKey:CountryID" json:"country_ref,omitempty"`
	Zone       *Zone    `gorm:"foreignKey:ZoneID" json:"zone,omitempty"`
}

func (UserAddress) TableName() string { return "user_addresses" }

type UserSession struct {
	ID               uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID           uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	TokenHash        string    `gorm:"size:255;not null" json:"-"`
	DeviceInfo       JSON      `gorm:"type:jsonb" json:"device_info,omitempty"`
	IPAddress        *string   `gorm:"type:inet" json:"ip_address,omitempty"`
	RefreshTokenHash *string   `gorm:"size:255" json:"-"`
	ExpiresAt        time.Time `gorm:"not null" json:"expires_at"`
	CreatedAt        time.Time `gorm:"default:now()" json:"created_at"`
}

func (UserSession) TableName() string { return "user_sessions" }

type FamilyAccount struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	OwnerID       uuid.UUID `gorm:"type:uuid;not null;index" json:"owner_id"`
	Name          *string   `gorm:"size:100" json:"name,omitempty"`
	MonthlyBudget *int64    `json:"monthly_budget,omitempty"`
	CreatedAt     time.Time `gorm:"default:now()" json:"created_at"`

	Owner   *User          `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
	Members []FamilyMember `gorm:"foreignKey:FamilyID" json:"members,omitempty"`
}

func (FamilyAccount) TableName() string { return "family_accounts" }

type FamilyMember struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	FamilyID      uuid.UUID `gorm:"type:uuid;not null;index" json:"family_id"`
	UserID        uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	Role          *string   `gorm:"size:20" json:"role,omitempty"`
	SpendingLimit *int64    `json:"spending_limit,omitempty"`
	IsApproved    bool      `gorm:"default:false" json:"is_approved"`
	CreatedAt     time.Time `gorm:"default:now()" json:"created_at"`

	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

func (FamilyMember) TableName() string { return "family_members" }

type UserPasskey struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	UserID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	CredentialID []byte     `gorm:"type:bytea;uniqueIndex;not null" json:"-"`
	PublicKey    []byte     `gorm:"type:bytea;not null" json:"-"`
	SignCount    int        `gorm:"default:0" json:"sign_count"`
	DeviceName   *string    `gorm:"size:100" json:"device_name,omitempty"`
	CreatedAt    time.Time  `gorm:"default:now()" json:"created_at"`
	LastUsedAt   *time.Time `json:"last_used_at,omitempty"`
}

func (UserPasskey) TableName() string { return "user_passkeys" }
