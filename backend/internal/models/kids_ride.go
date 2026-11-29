package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// ChildProfile represents a registered child under a parent account
type ChildProfile struct {
	ID                       uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ParentID                 uuid.UUID  `gorm:"type:uuid;not null;index" json:"parent_id"`
	FullName                 string     `gorm:"size:120;not null" json:"full_name"`
	DateOfBirth              *time.Time `json:"date_of_birth,omitempty"`
	Age                      *int       `json:"age,omitempty"`
	Gender                   *string    `gorm:"size:20" json:"gender,omitempty"`
	SchoolOrInstitutionName  string     `gorm:"size:200;not null" json:"school_or_institution_name"`
	SchoolBranchOrCampus     *string    `gorm:"size:100" json:"school_branch_or_campus,omitempty"`
	GradeOrClass             *string    `gorm:"size:50" json:"grade_or_class,omitempty"`
	PhotoURL                 *string    `gorm:"type:text" json:"photo_url,omitempty"`
	MedicalOrAllergyNotes    *string    `gorm:"type:text" json:"medical_or_allergy_notes,omitempty"`
	EmergencyContactPhone    string     `gorm:"size:30;not null" json:"emergency_contact_phone"`
	CountryCode              string     `gorm:"size:10;default:'US'" json:"country_code"`
	CreatedAt                time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt                time.Time  `gorm:"default:now()" json:"updated_at"`

	Parent     *User                `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Guardians  []AuthorizedGuardian `gorm:"foreignKey:ChildID" json:"guardians,omitempty"`
}

func (ChildProfile) TableName() string { return "child_profiles" }

// AuthorizedGuardian represents a pre-authorized individual eligible to receive/hand off the child at destination
type AuthorizedGuardian struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ChildID         uuid.UUID `gorm:"type:uuid;not null;index" json:"child_id"`
	FullName        string    `gorm:"size:120;not null" json:"full_name"`
	RoleOrRelation  string    `gorm:"size:60;not null" json:"role_or_relation"` // school_staff, teacher, relative, guardian, security_guard
	Phone           string    `gorm:"size:30;not null" json:"phone"`
	PhotoURL        *string   `gorm:"type:text" json:"photo_url,omitempty"`
	GovernmentIDNo  *string   `gorm:"size:100" json:"government_id_no,omitempty"`
	IsActive        bool      `gorm:"default:true" json:"is_active"`
	CreatedAt       time.Time `gorm:"default:now()" json:"created_at"`
}

func (AuthorizedGuardian) TableName() string { return "authorized_guardians" }

// RecurringKidsRide represents an automated recurring school commute plan
type RecurringKidsRide struct {
	ID                  uuid.UUID     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ParentID            uuid.UUID     `gorm:"type:uuid;not null;index" json:"parent_id"`
	ChildID             uuid.UUID     `gorm:"type:uuid;not null" json:"child_id"`
	DaysOfWeek          pq.Int64Array `gorm:"type:integer[]" json:"days_of_week"` // 1=Mon .. 7=Sun
	PickupTime          string        `gorm:"type:time;not null" json:"pickup_time"`
	ReturnPickupTime    *string       `gorm:"type:time" json:"return_pickup_time,omitempty"`
	PickupAddress       string        `gorm:"type:text;not null" json:"pickup_address"`
	PickupLat           float64       `json:"pickup_lat"`
	PickupLng           float64       `json:"pickup_lng"`
	DropoffAddress      string        `gorm:"type:text;not null" json:"dropoff_address"`
	DropoffLat          float64       `json:"dropoff_lat"`
	DropoffLng          float64       `json:"dropoff_lng"`
	PreferredDriverID   *uuid.UUID    `gorm:"type:uuid" json:"preferred_driver_id,omitempty"`
	Currency            string        `gorm:"size:10;default:'USD'" json:"currency"`
	FareEstimatePerTrip int64         `gorm:"default:0" json:"fare_estimate_per_trip"`
	IsActive            bool          `gorm:"default:true" json:"is_active"`
	CreatedAt           time.Time     `gorm:"default:now()" json:"created_at"`
	UpdatedAt           time.Time     `gorm:"default:now()" json:"updated_at"`

	Child           *ChildProfile `gorm:"foreignKey:ChildID" json:"child,omitempty"`
	PreferredDriver *Driver       `gorm:"foreignKey:PreferredDriverID" json:"preferred_driver,omitempty"`
}

func (RecurringKidsRide) TableName() string { return "recurring_kids_rides" }

// DriverCareCertification represents specialized vetting and childcare certification for drivers
type DriverCareCertification struct {
	ID                       uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	DriverID                 uuid.UUID  `gorm:"type:uuid;unique;not null" json:"driver_id"`
	BackgroundCheckProvider  *string    `gorm:"size:100" json:"background_check_provider,omitempty"`
	BackgroundCheckRefNo     *string    `gorm:"size:150" json:"background_check_ref_no,omitempty"`
	ChildcareCertified       bool       `gorm:"default:false" json:"childcare_certified"`
	FirstAidCertified        bool       `gorm:"default:false" json:"first_aid_certified"`
	IsCareCertified          bool       `gorm:"default:false" json:"is_care_certified"`
	VerifiedByAdminID        *uuid.UUID `gorm:"type:uuid" json:"verified_by_admin_id,omitempty"`
	VerifiedAt               *time.Time `json:"verified_at,omitempty"`
	TotalKidsRides           int        `gorm:"default:0" json:"total_kids_rides"`
	Notes                    *string    `gorm:"type:text" json:"notes,omitempty"`
	CreatedAt                time.Time  `gorm:"default:now()" json:"created_at"`
	UpdatedAt                time.Time  `gorm:"default:now()" json:"updated_at"`

	Driver *Driver `gorm:"foreignKey:DriverID" json:"driver,omitempty"`
}

func (DriverCareCertification) TableName() string { return "driver_care_certifications" }
