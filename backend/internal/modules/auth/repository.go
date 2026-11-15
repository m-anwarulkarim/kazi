package auth

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	FindByID(ctx context.Context, id uint) (*User, error)
	FindByPhone(ctx context.Context, phone string) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	Update(ctx context.Context, user *User) error
	UpdatePassword(ctx context.Context, userID uint, newPasswordHash string) error
	CreateAddress(ctx context.Context, address *Address) error
	GetAddressesByUserID(ctx context.Context, userID uint) ([]Address, error)
	DeleteAddress(ctx context.Context, addressID uint, userID uint) error
	SaveSession(ctx context.Context, session *Session) error
	RevokeSession(ctx context.Context, refreshToken string) error
	GetNotifications(ctx context.Context, userID uint, limit, offset int) ([]Notification, error)
	MarkNotificationAsRead(ctx context.Context, id uint, userID uint) error
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *userRepository) FindByID(ctx context.Context, id uint) (*User, error) {
	var user User
	err := r.db.WithContext(ctx).Preload("Addresses").First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *userRepository) FindByPhone(ctx context.Context, phone string) (*User, error) {
	var user User
	err := r.db.WithContext(ctx).Where("phone = ?", phone).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *userRepository) Update(ctx context.Context, user *User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

func (r *userRepository) UpdatePassword(ctx context.Context, userID uint, newPasswordHash string) error {
	return r.db.WithContext(ctx).Model(&User{}).Where("id = ?", userID).Update("password_hash", newPasswordHash).Error
}

func (r *userRepository) CreateAddress(ctx context.Context, address *Address) error {
	return r.db.WithContext(ctx).Create(address).Error
}

func (r *userRepository) GetAddressesByUserID(ctx context.Context, userID uint) ([]Address, error) {
	var addresses []Address
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("is_default DESC, id DESC").Find(&addresses).Error
	return addresses, err
}

func (r *userRepository) DeleteAddress(ctx context.Context, addressID uint, userID uint) error {
	return r.db.WithContext(ctx).Where("id = ? AND user_id = ?", addressID, userID).Delete(&Address{}).Error
}

func (r *userRepository) SaveSession(ctx context.Context, session *Session) error {
	return r.db.WithContext(ctx).Create(session).Error
}

func (r *userRepository) RevokeSession(ctx context.Context, refreshToken string) error {
	return r.db.WithContext(ctx).Model(&Session{}).Where("refresh_token = ?", refreshToken).Update("is_revoked", true).Error
}

func (r *userRepository) GetNotifications(ctx context.Context, userID uint, limit, offset int) ([]Notification, error) {
	if limit <= 0 {
		limit = 20
	}
	var list []Notification
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error
	return list, err
}

func (r *userRepository) MarkNotificationAsRead(ctx context.Context, id uint, userID uint) error {
	return r.db.WithContext(ctx).Model(&Notification{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("is_read", true).Error
}
