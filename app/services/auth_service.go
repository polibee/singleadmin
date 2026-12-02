package services

import (
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"goravel/app/models"
)

var (
	ErrInvalidCredentials = errors.New("邮箱或密码错误")
	ErrAccountDisabled    = errors.New("该账号已被禁用，请联系管理员")
	ErrEmailTaken         = errors.New("该邮箱已被其他账号使用")
	ErrCurrentPassword    = errors.New("当前密码不正确")
)

// AuthService encapsulates authentication and profile management logic.
type AuthService struct {
	db *gorm.DB
}

func NewAuthService(db *gorm.DB) *AuthService {
	return &AuthService{db: db}
}

// Attempt verifies credentials, checks account status, and records last login time.
func (s *AuthService) Attempt(email, password string) (*models.User, error) {
	normalized := strings.TrimSpace(strings.ToLower(email))
	if normalized == "" || password == "" {
		return nil, ErrInvalidCredentials
	}

	var user models.User
	if err := s.db.Where("email = ?", normalized).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	if !user.IsActive {
		return nil, ErrAccountDisabled
	}

	now := time.Now()
	user.LastLoginAt = &now
	_ = s.db.Model(&user).Update("last_login_at", now).Error

	return &user, nil
}

// FindByID retrieves an active or inactive user by primary key.
func (s *AuthService) FindByID(id uint) (*models.User, error) {
	if id == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	var user models.User
	if err := s.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateProfile updates the authenticated user's name, email, and optional avatar URL.
func (s *AuthService) UpdateProfile(userID uint, name, email string, avatar ...string) (*models.User, error) {
	normalized := strings.TrimSpace(strings.ToLower(email))
	cleanName := strings.TrimSpace(name)

	var count int64
	if err := s.db.Model(&models.User{}).
		Where("email = ? AND id <> ?", normalized, userID).
		Count(&count).Error; err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, ErrEmailTaken
	}

	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, err
	}
	user.Name = cleanName
	user.Email = normalized
	if len(avatar) > 0 {
		user.Avatar = strings.TrimSpace(avatar[0])
	}
	if err := s.db.Save(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdatePassword verifies the current password and saves the new bcrypt hash.
func (s *AuthService) UpdatePassword(userID uint, currentPassword, newPassword string) error {
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(currentPassword)); err != nil {
		return ErrCurrentPassword
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.db.Model(&user).Update("password", string(hash)).Error
}
