package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AuthCode представляет код авторизации OAuth 2.0
type AuthCode struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	ClientID     string    `json:"client_id" gorm:"not null;index"`
	UserID       string    `json:"user_id" gorm:"not null;index"`
	Code         string    `json:"code" gorm:"uniqueIndex;not null"`
	RedirectURI  string    `json:"redirect_uri" gorm:"not null"`
	Scopes       []string  `json:"scopes" gorm:"type:text[]"`
	ExpiresAt    time.Time `json:"expires_at" gorm:"not null"`
	IsUsed       bool      `json:"is_used" gorm:"default:false"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	
	// Связи
	Client Client `json:"client,omitempty" gorm:"foreignKey:ClientID"`
}

// BeforeCreate генерирует UUID для кода авторизации перед созданием
func (ac *AuthCode) BeforeCreate(tx *gorm.DB) error {
	if ac.ID == "" {
		ac.ID = uuid.New().String()
	}
	return nil
}

// IsExpired проверяет, истек ли код авторизации
func (ac *AuthCode) IsExpired() bool {
	return time.Now().After(ac.ExpiresAt)
}

// IsValid проверяет, валиден ли код авторизации (не истек и не использован)
func (ac *AuthCode) IsValid() bool {
	return !ac.IsExpired() && !ac.IsUsed
}

// HasScope проверяет, содержит ли код авторизации указанную область
func (ac *AuthCode) HasScope(scope string) bool {
	for _, s := range ac.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}

// MarkAsUsed помечает код авторизации как использованный
func (ac *AuthCode) MarkAsUsed() {
	ac.IsUsed = true
}