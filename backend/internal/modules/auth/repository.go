package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/kazi/delivery-platform/internal/models"
	"github.com/kazi/delivery-platform/internal/shared/phone"
	"gorm.io/gorm"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	FindByID(ctx context.Context, id uuid.UUID) (*models.User, error)
	FindByPhone(ctx context.Context, phone string) (*models.User, error)
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	UpdatePassword(ctx context.Context, userID uuid.UUID, newPasswordHash string) error
	CreateAddress(ctx context.Context, address *models.UserAddress) error
	GetAddressesByUserID(ctx context.Context, userID uuid.UUID) ([]models.UserAddress, error)
	DeleteAddress(ctx context.Context, addressID uuid.UUID, userID uuid.UUID) error
	SaveSession(ctx context.Context, session *models.UserSession) error
	RevokeSession(ctx context.Context, tokenHash string) error
	GetNotifications(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Notification, error)
	MarkNotificationAsRead(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	DB() *gorm.DB
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	if db != nil {
		_ = db.Exec("ALTER TABLE users ADD COLUMN IF NOT EXISTS next_of_kin_name VARCHAR(255)").Error
		_ = db.Exec("ALTER TABLE users ADD COLUMN IF NOT EXISTS next_of_kin_phone VARCHAR(20)").Error
	}
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *userRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).Preload("Addresses").First(&user, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *userRepository) FindByPhone(ctx context.Context, rawPhone string) (*models.User, error) {
	variants := phone.LookupVariants(rawPhone)
	if len(variants) == 0 {
		return nil, nil
	}

	var user models.User
	err := r.db.WithContext(ctx).
		Where("phone IN ?", variants).
		First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	cleanEmail := strings.ToLower(strings.TrimSpace(email))
	err := r.db.WithContext(ctx).Where("LOWER(email) = ?", cleanEmail).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *userRepository) Update(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

func (r *userRepository) UpdatePassword(ctx context.Context, userID uuid.UUID, newPasswordHash string) error {
	return r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", userID).Update("password_hash", newPasswordHash).Error
}

func (r *userRepository) CreateAddress(ctx context.Context, address *models.UserAddress) error {
	return r.db.WithContext(ctx).Create(address).Error
}

func (r *userRepository) GetAddressesByUserID(ctx context.Context, userID uuid.UUID) ([]models.UserAddress, error) {
	var addresses []models.UserAddress
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("is_default DESC, created_at DESC").Find(&addresses).Error
	return addresses, err
}

func (r *userRepository) DeleteAddress(ctx context.Context, addressID uuid.UUID, userID uuid.UUID) error {
	return r.db.WithContext(ctx).Where("id = ? AND user_id = ?", addressID, userID).Delete(&models.UserAddress{}).Error
}

func (r *userRepository) SaveSession(ctx context.Context, session *models.UserSession) error {
	return r.db.WithContext(ctx).Create(session).Error
}

func (r *userRepository) RevokeSession(ctx context.Context, tokenHash string) error {
	return r.db.WithContext(ctx).Where("token_hash = ?", tokenHash).Delete(&models.UserSession{}).Error
}

func (r *userRepository) GetNotifications(ctx context.Context, userID uuid.UUID, limit, offset int) ([]models.Notification, error) {
	if limit <= 0 {
		limit = 20
	}
	var list []models.Notification
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error
	return list, err
}

func (r *userRepository) MarkNotificationAsRead(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&models.Notification{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("read_at", gorm.Expr("now()")).Error
}

// DB returns the raw *gorm.DB handle.
func (r *userRepository) DB() *gorm.DB {
	return r.db
}
