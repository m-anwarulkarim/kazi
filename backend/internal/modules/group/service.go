package group

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GroupService interface {
	CreateGroup(ctx context.Context, ownerID uuid.UUID, req *CreateGroupRequest) (*GroupAccount, error)
	GetMyGroups(ctx context.Context, userID uuid.UUID) ([]GroupAccount, error)
	GetDashboard(ctx context.Context, groupID, userID uuid.UUID) (*GroupDashboard, error)
	AddMember(ctx context.Context, groupID, requesterID uuid.UUID, req *AddMemberRequest) error
	RemoveMember(ctx context.Context, groupID, requesterID, targetUserID uuid.UUID) error
	SetMemberLimit(ctx context.Context, groupID, requesterID, targetUserID uuid.UUID, limit int64) error
}

type groupService struct {
	repo GroupRepository
	db   *gorm.DB
}

func NewGroupService(repo GroupRepository, db *gorm.DB) GroupService {
	return &groupService{repo: repo, db: db}
}

func (s *groupService) CreateGroup(ctx context.Context, ownerID uuid.UUID, req *CreateGroupRequest) (*GroupAccount, error) {
	bc := req.BillingCycle
	if bc == "" {
		bc = "monthly"
	}

	g := &GroupAccount{
		Name:         req.Name,
		Type:         req.Type,
		OwnerID:      ownerID,
		BudgetLimit:  int64(req.BudgetLimit * 100),
		BillingCycle: bc,
		IsActive:     true,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	if err := s.repo.CreateGroup(ctx, g); err != nil {
		return nil, err
	}

	ownerMember := &GroupMember{
		GroupID: g.ID,
		UserID:  ownerID,
		Role:    "owner",
		Status:  "active",
	}
	_ = s.repo.AddMember(ctx, ownerMember)

	return g, nil
}

func (s *groupService) GetMyGroups(ctx context.Context, userID uuid.UUID) ([]GroupAccount, error) {
	return s.repo.GetGroupsByUserID(ctx, userID)
}

func (s *groupService) GetDashboard(ctx context.Context, groupID, userID uuid.UUID) (*GroupDashboard, error) {
	g, err := s.repo.GetGroupByID(ctx, groupID)
	if err != nil || g == nil {
		return nil, errors.New("group not found")
	}

	member, err := s.repo.GetMember(ctx, groupID, userID)
	if err != nil || member == nil {
		return nil, errors.New("not a member of this group")
	}

	totalSpent, _ := s.repo.GetTotalSpent(ctx, groupID)
	members, _ := s.repo.GetMembers(ctx, groupID)

	var budgetPct float64
	if g.BudgetLimit > 0 {
		budgetPct = float64(totalSpent) / float64(g.BudgetLimit) * 100
	}

	return &GroupDashboard{
		Group:       g,
		TotalSpent:  totalSpent,
		MemberCount: len(members),
		BudgetUsed:  budgetPct,
	}, nil
}

func (s *groupService) AddMember(ctx context.Context, groupID, requesterID uuid.UUID, req *AddMemberRequest) error {
	g, err := s.repo.GetGroupByID(ctx, groupID)
	if err != nil || g == nil {
		return errors.New("group not found")
	}
	if g.OwnerID != requesterID {
		reqMember, _ := s.repo.GetMember(ctx, groupID, requesterID)
		if reqMember == nil || (reqMember.Role != "owner" && reqMember.Role != "admin") {
			return errors.New("only owner or admin can add members")
		}
	}

	role := req.Role
	if role == "" {
		role = "member"
	}

	return s.repo.AddMember(ctx, &GroupMember{
		GroupID:       groupID,
		UserID:        req.UserID,
		Role:          role,
		SpendingLimit: int64(req.SpendingLimit * 100),
		Status:        "active",
	})
}

func (s *groupService) RemoveMember(ctx context.Context, groupID, requesterID, targetUserID uuid.UUID) error {
	g, err := s.repo.GetGroupByID(ctx, groupID)
	if err != nil || g == nil {
		return errors.New("group not found")
	}
	if g.OwnerID != requesterID && requesterID != targetUserID {
		return errors.New("only the owner can remove members")
	}
	return s.repo.RemoveMember(ctx, groupID, targetUserID)
}

func (s *groupService) SetMemberLimit(ctx context.Context, groupID, requesterID, targetUserID uuid.UUID, limit int64) error {
	g, err := s.repo.GetGroupByID(ctx, groupID)
	if err != nil || g == nil {
		return errors.New("group not found")
	}
	if g.OwnerID != requesterID {
		return errors.New("only the owner can set spending limits")
	}
	return s.repo.UpdateMemberLimit(ctx, groupID, targetUserID, limit)
}
