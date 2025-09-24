package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Client представляет OAuth 2.0 клиента
type Client struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	Name         string    `json:"name" gorm:"not null"`
	Secret       string    `json:"-" gorm:"not null"` // Скрыт в JSON для безопасности
	RedirectURIs []string  `json:"redirect_uris" gorm:"type:text[]"`
	GrantTypes   []string  `json:"grant_types" gorm:"type:text[]"`
	Scopes       []string  `json:"scopes" gorm:"type:text[]"`
	IsActive     bool      `json:"is_active" gorm:"default:true"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// BeforeCreate генерирует UUID для клиента перед созданием
func (c *Client) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}

// HasGrantType проверяет, поддерживает ли клиент указанный тип гранта
func (c *Client) HasGrantType(grantType string) bool {
	for _, gt := range c.GrantTypes {
		if gt == grantType {
			return true
		}
	}
	return false
}

// HasScope проверяет, поддерживает ли клиент указанную область
func (c *Client) HasScope(scope string) bool {
	for _, s := range c.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}

// IsValidRedirectURI проверяет, является ли URI валидным для клиента
func (c *Client) IsValidRedirectURI(uri string) bool {
	for _, redirectURI := range c.RedirectURIs {
		if redirectURI == uri {
			return true
		}
	}
	return false
}