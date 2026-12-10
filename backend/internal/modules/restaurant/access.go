package restaurant

import (
	"context"

	"github.com/kazi/delivery-platform/internal/middleware"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Merchant access roles (who the caller is relative to a store).
const (
	restoFixRoleOwner      = "owner"
	restoFixRoleManager    = "manager"
	restoFixRoleCashier    = "cashier"
	restoFixRoleKitchen    = "kitchen"
	restoFixRolePharmacist = "pharmacist"
	restoFixRoleDispense   = "dispense"
	restoFixRolePacker     = "packer"
)

// MerchantAccess describes the store a user may act on and in which capacity.
type MerchantAccess struct {
	MerchantID  uuid.UUID
	Role        string // owner | manager | cashier | kitchen | pharmacist | dispense | packer | staff
	Status      string // active | invited | suspended
	Permissions []string
}

// IsOwner reports whether the caller owns the store.
func (a *MerchantAccess) IsOwner() bool { return a != nil && a.Role == restoFixRoleOwner }

// HasPermission reports whether the caller holds the given store permission.
func (a *MerchantAccess) HasPermission(perm string) bool {
	if a == nil || a.Status != "active" {
		return false
	}
	if a.IsOwner() {
		return true
	}
	return middleware.HasPermission(a.Permissions, perm)
}

// restoFixResolveAccess finds the store a user belongs to: the store they own first, otherwise
// the store where they are an ACTIVE staff member. Returns nil (no error) when neither exists.
func restoFixResolveAccess(ctx context.Context, db *gorm.DB, userID uuid.UUID) (*MerchantAccess, error) {
	acc, err := middleware.ResolveMerchantAccess(ctx, db, userID, uuid.Nil)
	if err != nil || acc == nil || acc.Status != "active" {
		return nil, err
	}
	return &MerchantAccess{
		MerchantID:  acc.MerchantID,
		Role:        acc.Role,
		Status:      acc.Status,
		Permissions: acc.Permissions,
	}, nil
}

// restoFixIsActiveStaff reports whether userID is an active staff member of merchantID.
func restoFixIsActiveStaff(ctx context.Context, db *gorm.DB, merchantID, userID uuid.UUID) (bool, error) {
	var n int64
	err := db.WithContext(ctx).Raw(
		`SELECT COUNT(*)::bigint FROM merchant_staff WHERE merchant_id = ? AND user_id = ? AND is_active = true AND COALESCE(status, 'active') = 'active'`,
		merchantID, userID).Scan(&n).Error
	return n > 0, err
}
