package repository

import (
	"oauth2-service/internal/models"
	"time"

	"gorm.io/gorm"
)

type TokenRepository interface {
	Create(token *models.Token) error
	GetByAccessToken(accessToken string) (*models.Token, error)
	GetByRefreshToken(refreshToken string) (*models.Token, error)
	GetByUserID(userID string) ([]*models.Token, error)
	GetByClientID(clientID string) ([]*models.Token, error)
	Delete(id string) error
	DeleteByAccessToken(accessToken string) error
	DeleteByRefreshToken(refreshToken string) error
	DeleteExpired() error
	CleanupExpiredTokens() error
}

type tokenRepository struct {
	db *gorm.DB
}

func NewTokenRepository(db *gorm.DB) TokenRepository {
	return &tokenRepository{db: db}
}

func (r *tokenRepository) Create(token *models.Token) error {
	return r.db.Create(token).Error
}

func (r *tokenRepository) GetByAccessToken(accessToken string) (*models.Token, error) {
	var token models.Token
	err := r.db.Preload("Client").Where("access_token = ?", accessToken).First(&token).Error
	if err != nil {
		return nil, err
	}
	return &token, nil
}

func (r *tokenRepository) GetByRefreshToken(refreshToken string) (*models.Token, error) {
	var token models.Token
	err := r.db.Preload("Client").Where("refresh_token = ?", refreshToken).First(&token).Error
	if err != nil {
		return nil, err
	}
	return &token, nil
}

func (r *tokenRepository) GetByUserID(userID string) ([]*models.Token, error) {
	var tokens []*models.Token
	err := r.db.Preload("Client").Where("user_id = ?", userID).Find(&tokens).Error
	return tokens, err
}

func (r *tokenRepository) GetByClientID(clientID string) ([]*models.Token, error) {
	var tokens []*models.Token
	err := r.db.Preload("Client").Where("client_id = ?", clientID).Find(&tokens).Error
	return tokens, err
}

func (r *tokenRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&models.Token{}).Error
}

func (r *tokenRepository) DeleteByAccessToken(accessToken string) error {
	return r.db.Where("access_token = ?", accessToken).Delete(&models.Token{}).Error
}

func (r *tokenRepository) DeleteByRefreshToken(refreshToken string) error {
	return r.db.Where("refresh_token = ?", refreshToken).Delete(&models.Token{}).Error
}

func (r *tokenRepository) DeleteExpired() error {
	return r.db.Where("expires_at < ?", time.Now()).Delete(&models.Token{}).Error
}

func (r *tokenRepository) CleanupExpiredTokens() error {
	// Удаляем истекшие токены
	return r.db.Where("expires_at < ?", time.Now()).Delete(&models.Token{}).Error
}