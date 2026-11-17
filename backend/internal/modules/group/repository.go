package group

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type GroupRepository interface {
	CreateGroup(ctx context.Context, g *GroupAccount) error
	GetGroupByID(ctx context.Context, id uuid.UUID) (*GroupAccount, error)
	GetGroupsByUserID(ctx context.Context, userID uuid.UUID) ([]GroupAccount, error)
	AddMember(ctx context.Context, m *GroupMember) error
	RemoveMember(ctx context.Context, groupID, userID uuid.UUID) error
	GetMembers(ctx context.Context, groupID uuid.UUID) ([]GroupMember, error)
	GetMember(ctx context.Context, groupID, userID uuid.UUID) (*GroupMember, error)
	UpdateMemberLimit(ctx context.Context, groupID, userID uuid.UUID, limit int64) error
	GetTotalSpent(ctx context.Context, groupID uuid.UUID) (int64, error)
}

type groupRepository struct {
	db *gorm.DB
}

func NewGroupRepository(db *gorm.DB) GroupRepository {
	return &groupRepository{db: db}
}

func (r *groupRepository) CreateGroup(ctx context.Context, g *GroupAccount) error {
	if g.ID == uuid.Nil {
		g.ID = uuid.New()
	}
	return r.db.WithContext(ctx).Create(g).Error
}

func (r *groupRepository) GetGroupByID(ctx context.Context, id uuid.UUID) (*GroupAccount, error) {
	var g GroupAccount
	err := r.db.WithContext(ctx).Preload("Members").First(&g, "id = ?", id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &g, err
}

func (r *groupRepository) GetGroupsByUserID(ctx context.Context, userID uuid.UUID) ([]GroupAccount, error) {
	var groups []GroupAccount
	err := r.db.WithContext(ctx).
		Joins("JOIN group_members ON group_members.group_id = group_accounts.id").
		Where("group_members.user_id = ? AND group_members.status = 'active'", userID).
		Find(&groups).Error
	return groups, err
}

func (r *groupRepository) AddMember(ctx context.Context, m *GroupMember) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	if m.JoinedAt.IsZero() {
		m.JoinedAt = time.Now().UTC()
	}
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *groupRepository) RemoveMember(ctx context.Context, groupID, userID uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&GroupMember{}).
		Where("group_id = ? AND user_id = ?", groupID, userID).
		Update("status", "removed").Error
}

func (r *groupRepository) GetMembers(ctx context.Context, groupID uuid.UUID) ([]GroupMember, error) {
	var members []GroupMember
	err := r.db.WithContext(ctx).Where("group_id = ? AND status = 'active'", groupID).Find(&members).Error
	return members, err
}

func (r *groupRepository) GetMember(ctx context.Context, groupID, userID uuid.UUID) (*GroupMember, error) {
	var m GroupMember
	err := r.db.WithContext(ctx).Where("group_id = ? AND user_id = ? AND status = 'active'", groupID, userID).First(&m).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &m, err
}

func (r *groupRepository) UpdateMemberLimit(ctx context.Context, groupID, userID uuid.UUID, limit int64) error {
	return r.db.WithContext(ctx).Model(&GroupMember{}).
		Where("group_id = ? AND user_id = ?", groupID, userID).
		Update("spending_limit", limit).Error
}

func (r *groupRepository) GetTotalSpent(ctx context.Context, groupID uuid.UUID) (int64, error) {
	var result struct{ Sum int64 }
	err := r.db.WithContext(ctx).Model(&GroupMember{}).
		Where("group_id = ? AND status = 'active'", groupID).
		Select("COALESCE(SUM(total_spent), 0) as sum").
		Scan(&result).Error
	return result.Sum, err
}
