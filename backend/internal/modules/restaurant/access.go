package restaurant

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Merchant access roles (who the caller is relative to a store).
const (
	restoFixRoleOwner   = "owner"
	restoFixRoleManager = "manager"
	restoFixRoleCashier = "cashier"
	restoFixRoleKitchen = "kitchen"
)

// MerchantAccess describes the store a user may act on and in which capacity.
type MerchantAccess struct {
	MerchantID uuid.UUID
	Role       string // owner | manager | cashier | kitchen | staff (unknown staff role)
}

// IsOwner reports whether the caller owns the store.
func (a *MerchantAccess) IsOwner() bool { return a != nil && a.Role == restoFixRoleOwner }

// restoFixResolveAccess finds the store a user belongs to: the store they own first, otherwise
// the store where they are an ACTIVE staff member. Returns nil (no error) when neither exists.
func restoFixResolveAccess(ctx context.Context, db *gorm.DB, userID uuid.UUID) (*MerchantAccess, error) {
	if userID == uuid.Nil {
		return nil, nil
	}
	var owned []string
	if err := db.WithContext(ctx).Raw(
		`SELECT id::text FROM merchants WHERE user_id = ? AND deleted_at IS NULL ORDER BY created_at ASC LIMIT 1`, userID,
	).Scan(&owned).Error; err != nil {
		return nil, err
	}
	if len(owned) > 0 {
		id, perr := uuid.Parse(owned[0])
		if perr != nil {
			return nil, perr
		}
		return &MerchantAccess{MerchantID: id, Role: restoFixRoleOwner}, nil
	}
	var staff []struct {
		MerchantID uuid.UUID `gorm:"column:merchant_id"`
		Role       string    `gorm:"column:role"`
	}
	if err := db.WithContext(ctx).Raw(`
		SELECT ms.merchant_id, ms.role
		FROM merchant_staff ms
		JOIN merchants m ON m.id = ms.merchant_id AND m.deleted_at IS NULL
		WHERE ms.user_id = ? AND ms.is_active = true
		ORDER BY ms.created_at ASC LIMIT 1`, userID,
	).Scan(&staff).Error; err != nil {
		return nil, err
	}
	if len(staff) == 0 {
		return nil, nil
	}
	role := strings.ToLower(strings.TrimSpace(staff[0].Role))
	if role == "" {
		role = "staff"
	}
	return &MerchantAccess{MerchantID: staff[0].MerchantID, Role: role}, nil
}

// restoFixIsActiveStaff reports whether userID is an active staff member of merchantID.
func restoFixIsActiveStaff(ctx context.Context, db *gorm.DB, merchantID, userID uuid.UUID) (bool, error) {
	var n int64
	err := db.WithContext(ctx).Raw(
		`SELECT COUNT(*)::bigint FROM merchant_staff WHERE merchant_id = ? AND user_id = ? AND is_active = true`,
		merchantID, userID).Scan(&n).Error
	return n > 0, err
}
