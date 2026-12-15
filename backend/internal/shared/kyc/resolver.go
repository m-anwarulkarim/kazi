package kyc

import (
	"context"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

// Template represents a row in kyc_document_templates.
type Template struct {
	ID                 uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Code               string         `gorm:"column:code;type:varchar(64);not null" json:"code"`
	Name               string         `gorm:"column:name;type:varchar(140);not null" json:"name"`
	Description        string         `gorm:"column:description;type:text;not null;default:''" json:"description"`
	CountryID          *uuid.UUID     `gorm:"column:country_id;type:uuid" json:"country_id"`
	CountryCode        string         `gorm:"->" json:"country_code,omitempty"`
	CountryName        string         `gorm:"->" json:"country_name,omitempty"`
	Vertical           string         `gorm:"column:vertical;type:varchar(64);not null;default:'all'" json:"vertical"`
	IsRequired         bool           `gorm:"column:is_required;not null;default:true" json:"is_required"`
	RequiresFile       bool           `gorm:"column:requires_file;not null;default:true" json:"requires_file"`
	RequiresNumber     bool           `gorm:"column:requires_number;not null;default:false" json:"requires_number"`
	NumberLabel        string         `gorm:"column:number_label;type:varchar(100);not null;default:'License / Registration Number'" json:"number_label"`
	RequiresIssueDate  bool           `gorm:"column:requires_issue_date;not null;default:false" json:"requires_issue_date"`
	RequiresExpiryDate bool           `gorm:"column:requires_expiry_date;not null;default:false" json:"requires_expiry_date"`
	AcceptedMimeTypes  pq.StringArray `gorm:"column:accepted_mime_types;type:text[]" json:"accepted_mime_types"`
	SortOrder          int            `gorm:"column:sort_order;not null;default:100" json:"sort_order"`
	IsActive           bool           `gorm:"column:is_active;not null;default:true" json:"is_active"`
	CreatedAt          time.Time      `gorm:"column:created_at" json:"created_at"`
	UpdatedAt          time.Time      `gorm:"column:updated_at" json:"updated_at"`
}

func (Template) TableName() string { return "kyc_document_templates" }

// MerchantDocument represents a row in merchant_kyc_documents.
type MerchantDocument struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	MerchantID      *uuid.UUID `gorm:"column:merchant_id;type:uuid" json:"merchant_id,omitempty"`
	ApplicationID   *uuid.UUID `gorm:"column:application_id;type:uuid" json:"application_id,omitempty"`
	TemplateID      *uuid.UUID `gorm:"column:template_id;type:uuid" json:"template_id,omitempty"`
	DocCode         string     `gorm:"column:doc_code;type:varchar(64);not null" json:"doc_code"`
	FileURL         string     `gorm:"column:file_url;type:text;not null;default:''" json:"file_url"`
	DocumentNumber  string     `gorm:"column:document_number;type:varchar(120);not null;default:''" json:"document_number"`
	IssuedAt        *time.Time `gorm:"column:issued_at;type:date" json:"issued_at,omitempty"`
	ExpiresAt       *time.Time `gorm:"column:expires_at;type:date" json:"expires_at,omitempty"`
	Status          string     `gorm:"column:status;type:varchar(24);not null;default:'pending'" json:"status"`
	RejectionReason string     `gorm:"column:rejection_reason;type:text;not null;default:''" json:"rejection_reason,omitempty"`
	ReviewedBy      *uuid.UUID `gorm:"column:reviewed_by;type:uuid" json:"reviewed_by,omitempty"`
	ReviewedAt      *time.Time `gorm:"column:reviewed_at" json:"reviewed_at,omitempty"`
	CreatedAt       time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at" json:"updated_at"`
}

func (MerchantDocument) TableName() string { return "merchant_kyc_documents" }

// DocumentInput is used for upserting a merchant or application KYC document.
type DocumentInput struct {
	TemplateID     *uuid.UUID `json:"template_id,omitempty"`
	DocCode        string     `json:"doc_code"`
	FileURL        string     `json:"file_url,omitempty"`
	DocumentNumber string     `json:"document_number,omitempty"`
	IssuedAt       string     `json:"issued_at,omitempty"`
	ExpiresAt      string     `json:"expires_at,omitempty"`
	Status         string     `json:"status,omitempty"`
}

var docCodeRe = regexp.MustCompile(`^[a-z0-9_]{2,64}$`)

// IsValidDocCode validates a normalized snake_case document code.
func IsValidDocCode(code string) bool {
	return docCodeRe.MatchString(strings.ToLower(strings.TrimSpace(code)))
}

// NormalizeVerticalSlug maps store business types / service slugs to their parent vertical slug
// while preserving explicit vertical slugs.
func NormalizeVerticalSlug(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch s {
	case "", "all":
		return "all"
	case "restaurant", "fast_food", "takeaway", "cafe", "bakery", "coffee_shop", "cloud_kitchen", "food_delivery", "food":
		return "food"
	case "grocery", "grocery_mart", "superstore", "super_store", "convenience_store", "convenience", "meat_fish", "fruits_veg":
		return "grocery"
	case "pharmacy", "medicine", "healthcare":
		return "pharmacy"
	case "retail", "fashion", "electronics", "beauty_cosmetics", "hardware_tools", "flowers_gifts", "pet_supplies", "books_stationery", "grocery_retail":
		return "retail"
	default:
		return s
	}
}

// ExpandVerticalSet returns a set of matching vertical tokens (both raw and normalized parent vertical).
func ExpandVerticalSet(verticals []string) map[string]bool {
	set := make(map[string]bool)
	for _, raw := range verticals {
		for _, part := range strings.Split(raw, ",") {
			p := strings.ToLower(strings.TrimSpace(part))
			if p == "" || p == "all" {
				continue
			}
			set[p] = true
			norm := NormalizeVerticalSlug(p)
			if norm != "" && norm != "all" {
				set[norm] = true
			}
		}
	}
	return set
}

// specificityScore ranks template precedence for deduplication by code:
// Country + Specific Vertical (4) > Country + All Verticals (3) >
// Global + Specific Vertical (2) > Global + All Verticals (1).
func specificityScore(t Template, targetCountryID *uuid.UUID, verticalSet map[string]bool) int {
	hasCountry := targetCountryID != nil && t.CountryID != nil && *t.CountryID == *targetCountryID
	v := strings.ToLower(strings.TrimSpace(t.Vertical))
	isSpecificVertical := v != "" && v != "all" && verticalSet[v]
	switch {
	case hasCountry && isSpecificVertical:
		return 4
	case hasCountry:
		return 3
	case isSpecificVertical:
		return 2
	default:
		return 1
	}
}

// MergeTemplates filters and deduplicates candidate templates by `code` using strict specificity precedence.
func MergeTemplates(candidates []Template, targetCountryID *uuid.UUID, verticalSet map[string]bool) []Template {
	bestByCode := make(map[string]Template, len(candidates))
	bestScore := make(map[string]int, len(candidates))

	for _, t := range candidates {
		if !t.IsActive {
			continue
		}
		if t.CountryID != nil {
			if targetCountryID == nil || *t.CountryID != *targetCountryID {
				continue
			}
		}
		v := strings.ToLower(strings.TrimSpace(t.Vertical))
		if v != "" && v != "all" && !verticalSet[v] {
			continue
		}
		code := strings.ToLower(strings.TrimSpace(t.Code))
		if code == "" {
			continue
		}
		score := specificityScore(t, targetCountryID, verticalSet)
		if prev, exists := bestScore[code]; !exists || score > prev {
			bestByCode[code] = t
			bestScore[code] = score
		}
	}

	out := make([]Template, 0, len(bestByCode))
	for _, t := range bestByCode {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].SortOrder != out[j].SortOrder {
			return out[i].SortOrder < out[j].SortOrder
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

// ResolveRequiredKYCTemplates loads and merges active KYC templates for the given country & vertical(s).
func ResolveRequiredKYCTemplates(ctx context.Context, db *gorm.DB, countryID *uuid.UUID, countryCode string, verticals []string) ([]Template, error) {
	if db == nil {
		return nil, nil
	}
	resolvedCountryID := countryID
	if resolvedCountryID == nil && strings.TrimSpace(countryCode) != "" {
		var cidStr string
		err := db.WithContext(ctx).Raw(
			`SELECT id::text FROM countries WHERE UPPER(code) = UPPER(?) LIMIT 1`,
			strings.TrimSpace(countryCode),
		).Scan(&cidStr).Error
		if err == nil {
			if cid, pErr := uuid.Parse(strings.TrimSpace(cidStr)); pErr == nil && cid != uuid.Nil {
				resolvedCountryID = &cid
			}
		}
	}

	verticalSet := ExpandVerticalSet(verticals)
	vList := make([]string, 0, len(verticalSet)+1)
	vList = append(vList, "all")
	for v := range verticalSet {
		vList = append(vList, v)
	}

	var rows []Template
	q := db.WithContext(ctx).Table("kyc_document_templates t").
		Select("t.*, COALESCE(c.code, '') AS country_code, COALESCE(c.name, '') AS country_name").
		Joins("LEFT JOIN countries c ON c.id = t.country_id").
		Where("t.is_active = true").
		Where("(t.vertical = '' OR LOWER(t.vertical) IN ?)", vList)
	if resolvedCountryID != nil {
		q = q.Where("(t.country_id IS NULL OR t.country_id = ?)", *resolvedCountryID)
	} else {
		q = q.Where("t.country_id IS NULL")
	}
	if err := q.Order("t.sort_order ASC, t.name ASC").Scan(&rows).Error; err != nil {
		return nil, err
	}
	return MergeTemplates(rows, resolvedCountryID, verticalSet), nil
}

// ComputeMissingRequiredDocs returns codes of mandatory templates that are not satisfied
// by either legacy JSONB documents or structured merchant_kyc_documents rows.
func ComputeMissingRequiredDocs(templates []Template, legacyDocs map[string]string, structured []MerchantDocument) []string {
	byCode := make(map[string]MerchantDocument, len(structured))
	for _, d := range structured {
		byCode[strings.ToLower(strings.TrimSpace(d.DocCode))] = d
	}

	missing := make([]string, 0)
	for _, tmpl := range templates {
		if !tmpl.IsRequired {
			continue
		}
		code := strings.ToLower(strings.TrimSpace(tmpl.Code))
		doc, hasStruct := byCode[code]
		legacyURL := strings.TrimSpace(legacyDocs[code])
		// Legacy alias: owner_id_proof satisfied by nid_front if present
		if legacyURL == "" && code == "owner_id_proof" {
			legacyURL = strings.TrimSpace(legacyDocs["nid_front"])
		}

		fileOK := !tmpl.RequiresFile || legacyURL != "" || (hasStruct && strings.TrimSpace(doc.FileURL) != "")
		numOK := !tmpl.RequiresNumber || legacyURL != "" || (hasStruct && strings.TrimSpace(doc.DocumentNumber) != "")
		if !fileOK || !numOK {
			missing = append(missing, code)
		}
	}
	return missing
}

// ParseOptionalDate parses YYYY-MM-DD or RFC3339 date strings.
func ParseOptionalDate(raw string) *time.Time {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return &t
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
		return &d
	}
	return nil
}

// UpsertMerchantKYCDocuments saves structured compliance documents and syncs merchants.drug_license_number
// for pharmacy license codes.
func UpsertMerchantKYCDocuments(ctx context.Context, db *gorm.DB, merchantID *uuid.UUID, applicationID *uuid.UUID, inputs []DocumentInput) error {
	if db == nil || (merchantID == nil && applicationID == nil) {
		return nil
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, in := range inputs {
			code := strings.ToLower(strings.TrimSpace(in.DocCode))
			if !IsValidDocCode(code) {
				continue
			}
			fileURL := strings.TrimSpace(in.FileURL)
			docNum := strings.TrimSpace(in.DocumentNumber)
			issuedAt := ParseOptionalDate(in.IssuedAt)
			expiresAt := ParseOptionalDate(in.ExpiresAt)
			status := strings.ToLower(strings.TrimSpace(in.Status))
			if status != "pending" && status != "approved" && status != "rejected" && status != "expired" {
				status = "pending"
			}

			if merchantID != nil {
				if err := tx.Exec(`
					INSERT INTO merchant_kyc_documents (
						merchant_id, application_id, template_id, doc_code,
						file_url, document_number, issued_at, expires_at, status, updated_at
					)
					VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, now())
					ON CONFLICT (merchant_id, doc_code) WHERE merchant_id IS NOT NULL
					DO UPDATE SET
						template_id = COALESCE(EXCLUDED.template_id, merchant_kyc_documents.template_id),
						file_url = CASE WHEN EXCLUDED.file_url <> '' THEN EXCLUDED.file_url ELSE merchant_kyc_documents.file_url END,
						document_number = CASE WHEN EXCLUDED.document_number <> '' THEN EXCLUDED.document_number ELSE merchant_kyc_documents.document_number END,
						issued_at = COALESCE(EXCLUDED.issued_at, merchant_kyc_documents.issued_at),
						expires_at = COALESCE(EXCLUDED.expires_at, merchant_kyc_documents.expires_at),
						status = EXCLUDED.status,
						updated_at = now()
				`, *merchantID, applicationID, in.TemplateID, code, fileURL, docNum, issuedAt, expiresAt, status).Error; err != nil {
					return err
				}
				if docNum != "" && (code == "drug_license" || code == "uk_gphc_license" || code == "us_pharmacy_license") {
					_ = tx.Exec(`UPDATE merchants SET drug_license_number = ?, updated_at = now() WHERE id = ?`, docNum, *merchantID).Error
				}
			} else if applicationID != nil {
				if err := tx.Exec(`
					INSERT INTO merchant_kyc_documents (
						application_id, template_id, doc_code,
						file_url, document_number, issued_at, expires_at, status, updated_at
					)
					VALUES (?, ?, ?, ?, ?, ?, ?, ?, now())
					ON CONFLICT (application_id, doc_code) WHERE application_id IS NOT NULL AND merchant_id IS NULL
					DO UPDATE SET
						template_id = COALESCE(EXCLUDED.template_id, merchant_kyc_documents.template_id),
						file_url = CASE WHEN EXCLUDED.file_url <> '' THEN EXCLUDED.file_url ELSE merchant_kyc_documents.file_url END,
						document_number = CASE WHEN EXCLUDED.document_number <> '' THEN EXCLUDED.document_number ELSE merchant_kyc_documents.document_number END,
						issued_at = COALESCE(EXCLUDED.issued_at, merchant_kyc_documents.issued_at),
						expires_at = COALESCE(EXCLUDED.expires_at, merchant_kyc_documents.expires_at),
						status = EXCLUDED.status,
						updated_at = now()
				`, *applicationID, in.TemplateID, code, fileURL, docNum, issuedAt, expiresAt, status).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}
