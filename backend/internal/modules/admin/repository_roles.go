package admin

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrApprovalNotFound        = errors.New("approval request not found")
	ErrApprovalNotPending      = errors.New("approval request is no longer pending")
	ErrSelfApprovalForbidden   = errors.New("maker cannot approve or reject their own request")
	ErrDuplicateApprovalVote   = errors.New("you have already voted on this approval request")
	ErrApprovalCancelForbidden = errors.New("only the requester or a super admin can withdraw this request")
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

func (r *adminRepo) GetApprovalRequests(ctx context.Context, status string, countryID *uuid.UUID, limit int) ([]ApprovalRequest, error) {
	if limit <= 0 {
		limit = 50
	}
	q := r.db.WithContext(ctx).Preload("Requester").Preload("Votes.Voter").Order("created_at DESC").Limit(limit)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if countryID != nil && *countryID != uuid.Nil {
		q = q.Where("country_id = ?", *countryID)
	}
	var reqs []ApprovalRequest
	err := q.Find(&reqs).Error
	return reqs, err
}

func (r *adminRepo) GetApprovalRequestByID(ctx context.Context, id uuid.UUID) (*ApprovalRequest, error) {
	var req ApprovalRequest
	err := r.db.WithContext(ctx).Preload("Requester").Preload("Votes.Voter").First(&req, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrApprovalNotFound
	}
	return &req, err
}

func (r *adminRepo) CreateApprovalRequest(ctx context.Context, req *ApprovalRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *adminRepo) CastApprovalVote(ctx context.Context, vote *ApprovalVote) (*ApprovalRequest, error) {
	var updated ApprovalRequest
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var req ApprovalRequest
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&req, "id = ?", vote.RequestID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrApprovalNotFound
			}
			return err
		}

		now := time.Now().UTC()
		if req.Status == "pending" && req.ExpiresAt != nil && req.ExpiresAt.Before(now) {
			_ = tx.Model(&ApprovalRequest{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
				"status":      "expired",
				"resolved_at": now,
				"updated_at":  now,
			}).Error
			return ErrApprovalNotPending
		}
		if req.Status != "pending" {
			return ErrApprovalNotPending
		}
		if req.RequestedBy == vote.VoterID {
			return ErrSelfApprovalForbidden
		}

		var existingVotes int64
		if err := tx.Model(&ApprovalVote{}).
			Where("request_id = ? AND voter_id = ?", vote.RequestID, vote.VoterID).
			Count(&existingVotes).Error; err != nil {
			return err
		}
		if existingVotes > 0 {
			return ErrDuplicateApprovalVote
		}

		if err := tx.Create(vote).Error; err != nil {
			es := strings.ToLower(err.Error())
			if strings.Contains(es, "duplicate") || strings.Contains(es, "unique") {
				return ErrDuplicateApprovalVote
			}
			return err
		}

		if vote.Vote == "approve" {
			req.CurrentApprovals++
			if req.CurrentApprovals >= req.RequiredApprovals {
				req.Status = "approved"
				req.ResolvedAt = &now
			}
		} else {
			req.Status = "rejected"
			req.ResolvedAt = &now
		}
		req.UpdatedAt = now

		if err := tx.Save(&req).Error; err != nil {
			return err
		}
		updated = req
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.GetApprovalRequestByID(ctx, updated.ID)
}

func (r *adminRepo) CancelApprovalRequest(ctx context.Context, requestID, actorID uuid.UUID, isSuperAdmin bool) (*ApprovalRequest, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var req ApprovalRequest
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&req, "id = ?", requestID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrApprovalNotFound
			}
			return err
		}
		if req.Status != "pending" {
			return ErrApprovalNotPending
		}
		if req.RequestedBy != actorID && !isSuperAdmin {
			return ErrApprovalCancelForbidden
		}
		now := time.Now().UTC()
		return tx.Model(&ApprovalRequest{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
			"status":      "cancelled",
			"resolved_at": now,
			"updated_at":  now,
		}).Error
	})
	if err != nil {
		return nil, err
	}
	return r.GetApprovalRequestByID(ctx, requestID)
}

func (r *adminRepo) ClaimApprovalExecution(ctx context.Context, requestID uuid.UUID, note string) (bool, error) {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).Model(&ApprovalRequest{}).
		Where("id = ? AND status = ? AND executed_at IS NULL", requestID, "approved").
		Updates(map[string]interface{}{
			"executed_at":    now,
			"execution_note": note,
			"updated_at":     now,
		})
	return res.RowsAffected > 0, res.Error
}
