package models

import "errors"

// Определяем кастомные ошибки для лучшей обработки
var (
	ErrClientNotFound      = errors.New("client not found")
	ErrTokenNotFound       = errors.New("token not found")
	ErrAuthCodeNotFound    = errors.New("authorization code not found")
	ErrUserNotFound        = errors.New("user not found")
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrTokenExpired        = errors.New("token expired")
	ErrAuthCodeExpired     = errors.New("authorization code expired")
	ErrAuthCodeUsed        = errors.New("authorization code already used")
)

// ClientNotFoundError представляет ошибку "клиент не найден"
type ClientNotFoundError struct{}

func (e *ClientNotFoundError) Error() string {
	return "client not found"
}

// TokenNotFoundError представляет ошибку "токен не найден"
type TokenNotFoundError struct{}

func (e *TokenNotFoundError) Error() string {
	return "token not found"
}

// AuthCodeNotFoundError представляет ошибку "код авторизации не найден"
type AuthCodeNotFoundError struct{}

func (e *AuthCodeNotFoundError) Error() string {
	return "authorization code not found"
}

// UserNotFoundError представляет ошибку "пользователь не найден"
type UserNotFoundError struct{}

func (e *UserNotFoundError) Error() string {
	return "user not found"
}