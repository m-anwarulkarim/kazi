package admin

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/middleware"
)

func TestValidateAdminPrivilegeEscalation(t *testing.T) {
	h := &AdminHandler{}

	superActor := &middleware.AdminAccess{
		UserID:      uuid.New(),
		UserRole:    "super_admin",
		Status:      "active",
		Permissions: []string{"*"},
	}
	subAdminActor := &middleware.AdminAccess{
		UserID:      uuid.New(),
		UserRole:    "admin",
		Status:      "active",
		Permissions: []string{"orders.view", "orders.edit", "support.*"},
	}

	// 1. Sub-admin cannot create or modify a super_admin
	if err := h.validateAdminPrivilegeEscalation(context.Background(), subAdminActor, "super_admin", nil, nil); err == nil {
		t.Fatalf("expected sub-admin creating super_admin to be rejected")
	}

	// 2. Sub-admin cannot grant wildcard "*"
	if err := h.validateAdminPrivilegeEscalation(context.Background(), subAdminActor, "admin", nil, []string{"*"}); err == nil {
		t.Fatalf("expected sub-admin granting '*' to be rejected")
	}

	// 3. Sub-admin cannot grant admin.roles.*
	if err := h.validateAdminPrivilegeEscalation(context.Background(), subAdminActor, "admin", nil, []string{"admin.roles.edit"}); err == nil {
		t.Fatalf("expected sub-admin granting admin.roles.edit to be rejected")
	}

	// 4. Sub-admin cannot grant permissions they do not hold
	if err := h.validateAdminPrivilegeEscalation(context.Background(), subAdminActor, "admin", nil, []string{"finance.approve"}); err == nil {
		t.Fatalf("expected sub-admin granting unheld finance.approve to be rejected")
	}

	// 5. Sub-admin CAN grant a strict subset of their own non-privileged permissions
	if err := h.validateAdminPrivilegeEscalation(context.Background(), subAdminActor, "admin", nil, []string{"orders.view", "support.edit"}); err != nil {
		t.Fatalf("expected valid subset delegation to succeed, got: %v", err)
	}

	// 6. Super admin can create super_admin and grant "*"
	if err := h.validateAdminPrivilegeEscalation(context.Background(), superActor, "super_admin", nil, []string{"*"}); err != nil {
		t.Fatalf("expected super_admin to be allowed, got: %v", err)
	}
}
