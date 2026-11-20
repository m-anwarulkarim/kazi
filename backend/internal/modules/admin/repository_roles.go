package admin

import (
	"context"
	"github.com/google/uuid"
	"time"
)

// ── RBAC ────────────────────────────────────────────────────────────

func (r *adminRepo) GetAdminRoles(ctx context.Context) ([]AdminRole, error) {
	var roles []AdminRole
	err := r.db.WithContext(ctx).Order("is_system DESC, name ASC").Find(&roles).Error
	return roles, err
}

func (r *adminRepo) GetAdminRoleByID(ctx context.Context, id uuid.UUID) (*AdminRole, error) {
	var role AdminRole
	err := r.db.WithContext(ctx).First(&role, "id = ?", id).Error
	return &role, err
}

func (r *adminRepo) CreateAdminRole(ctx context.Context, role *AdminRole) error {
	return r.db.WithContext(ctx).Create(role).Error
}

func (r *adminRepo) UpdateAdminRole(ctx context.Context, id uuid.UUID, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now().UTC()
	return r.db.WithContext(ctx).Model(&AdminRole{}).Where("id = ? AND is_system = false", id).Updates(updates).Error
}

func (r *adminRepo) DeleteAdminRole(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&AdminRole{}, "id = ? AND is_system = false", id).Error
}

func (r *adminRepo) GetUserRoles(ctx context.Context, userID uuid.UUID) ([]AdminUserRole, error) {
	var urs []AdminUserRole
	err := r.db.WithContext(ctx).Preload("Role").Preload("User").Where("user_id = ?", userID).Find(&urs).Error
	return urs, err
}

func (r *adminRepo) GetAllUserRoles(ctx context.Context) ([]AdminUserRole, error) {
	var urs []AdminUserRole
	err := r.db.WithContext(ctx).Preload("Role").Preload("User").Order("created_at DESC").Find(&urs).Error
	return urs, err
}

func (r *adminRepo) AssignRole(ctx context.Context, ur *AdminUserRole) error {
	return r.db.WithContext(ctx).Create(ur).Error
}

func (r *adminRepo) RevokeRole(ctx context.Context, userID, roleID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("user_id = ? AND role_id = ?", userID, roleID).Delete(&AdminUserRole{}).Error
}

// ── Approval Workflows ──────────────────────────────────────────────

func (r *adminRepo) GetApprovalRequests(ctx context.Context, status string, limit int) ([]ApprovalRequest, error) {
	if limit <= 0 {
		limit = 20
	}
	q := r.db.WithContext(ctx).Preload("Requester").Preload("Votes.Voter").Order("created_at DESC").Limit(limit)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var reqs []ApprovalRequest
	err := q.Find(&reqs).Error
	return reqs, err
}

func (r *adminRepo) GetApprovalRequestByID(ctx context.Context, id uuid.UUID) (*ApprovalRequest, error) {
	var req ApprovalRequest
	err := r.db.WithContext(ctx).Preload("Requester").Preload("Votes.Voter").First(&req, "id = ?", id).Error
	return &req, err
}

func (r *adminRepo) CreateApprovalRequest(ctx context.Context, req *ApprovalRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *adminRepo) CastApprovalVote(ctx context.Context, vote *ApprovalVote) error {
	tx := r.db.WithContext(ctx).Begin()
	if err := tx.Create(vote).Error; err != nil {
		tx.Rollback()
		return err
	}

	var req ApprovalRequest
	if err := tx.First(&req, "id = ?", vote.RequestID).Error; err != nil {
		tx.Rollback()
		return err
	}

	if vote.Vote == "approve" {
		req.CurrentApprovals++
		if req.CurrentApprovals >= req.RequiredApprovals {
			req.Status = "approved"
			now := time.Now().UTC()
			req.ResolvedAt = &now
		}
	} else {
		req.Status = "rejected"
		now := time.Now().UTC()
		req.ResolvedAt = &now
	}
	req.UpdatedAt = time.Now().UTC()

	if err := tx.Save(&req).Error; err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit().Error
}
