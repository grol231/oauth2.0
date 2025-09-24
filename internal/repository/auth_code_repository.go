package repository

import (
	"oauth2-service/internal/models"
	"time"

	"gorm.io/gorm"
)

type AuthCodeRepository interface {
	Create(authCode *models.AuthCode) error
	GetByCode(code string) (*models.AuthCode, error)
	GetByUserID(userID string) ([]*models.AuthCode, error)
	GetByClientID(clientID string) ([]*models.AuthCode, error)
	Delete(id string) error
	DeleteByCode(code string) error
	DeleteExpired() error
	MarkAsUsed(code string) error
	CleanupExpiredCodes() error
}

type authCodeRepository struct {
	db *gorm.DB
}

func NewAuthCodeRepository(db *gorm.DB) AuthCodeRepository {
	return &authCodeRepository{db: db}
}

func (r *authCodeRepository) Create(authCode *models.AuthCode) error {
	return r.db.Create(authCode).Error
}

func (r *authCodeRepository) GetByCode(code string) (*models.AuthCode, error) {
	var authCode models.AuthCode
	err := r.db.Preload("Client").Where("code = ?", code).First(&authCode).Error
	if err != nil {
		return nil, err
	}
	return &authCode, nil
}

func (r *authCodeRepository) GetByUserID(userID string) ([]*models.AuthCode, error) {
	var authCodes []*models.AuthCode
	err := r.db.Preload("Client").Where("user_id = ?", userID).Find(&authCodes).Error
	return authCodes, err
}

func (r *authCodeRepository) GetByClientID(clientID string) ([]*models.AuthCode, error) {
	var authCodes []*models.AuthCode
	err := r.db.Preload("Client").Where("client_id = ?", clientID).Find(&authCodes).Error
	return authCodes, err
}

func (r *authCodeRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&models.AuthCode{}).Error
}

func (r *authCodeRepository) DeleteByCode(code string) error {
	return r.db.Where("code = ?", code).Delete(&models.AuthCode{}).Error
}

func (r *authCodeRepository) DeleteExpired() error {
	return r.db.Where("expires_at < ?", time.Now()).Delete(&models.AuthCode{}).Error
}

func (r *authCodeRepository) MarkAsUsed(code string) error {
	return r.db.Model(&models.AuthCode{}).Where("code = ?", code).Update("is_used", true).Error
}

func (r *authCodeRepository) CleanupExpiredCodes() error {
	// Удаляем истекшие коды авторизации
	return r.db.Where("expires_at < ?", time.Now()).Delete(&models.AuthCode{}).Error
}