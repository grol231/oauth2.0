package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TokenType представляет тип токена
type TokenType string

const (
	AccessToken  TokenType = "access_token"
	RefreshToken TokenType = "refresh_token"
)

// Token представляет OAuth 2.0 токен
type Token struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	ClientID     string    `json:"client_id" gorm:"not null;index"`
	UserID       string    `json:"user_id" gorm:"not null;index"`
	TokenType    TokenType `json:"token_type" gorm:"not null"`
	AccessToken  string    `json:"access_token" gorm:"uniqueIndex;not null"`
	RefreshToken string    `json:"refresh_token,omitempty" gorm:"uniqueIndex"`
	Scopes       []string  `json:"scopes" gorm:"type:text[]"`
	ExpiresAt    time.Time `json:"expires_at" gorm:"not null"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	
	// Связи
	Client Client `json:"client,omitempty" gorm:"foreignKey:ClientID"`
}

// BeforeCreate генерирует UUID для токена перед созданием
func (t *Token) BeforeCreate(tx *gorm.DB) error {
	if t.ID == "" {
		t.ID = uuid.New().String()
	}
	return nil
}

// IsExpired проверяет, истек ли токен
func (t *Token) IsExpired() bool {
	return time.Now().After(t.ExpiresAt)
}

// HasScope проверяет, содержит ли токен указанную область
func (t *Token) HasScope(scope string) bool {
	for _, s := range t.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}

// IsValid проверяет, валиден ли токен (не истек и активен)
func (t *Token) IsValid() bool {
	return !t.IsExpired()
}