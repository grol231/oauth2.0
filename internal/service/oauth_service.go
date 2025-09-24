package service

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"oauth2-service/internal/models"
	"oauth2-service/internal/repository"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type OAuthService struct {
	clientRepo   repository.ClientRepository
	tokenRepo    repository.TokenRepository
	authCodeRepo repository.AuthCodeRepository
	userRepo     repository.UserRepository
	jwtSecret    string
}

func NewOAuthService(
	clientRepo repository.ClientRepository,
	tokenRepo repository.TokenRepository,
	authCodeRepo repository.AuthCodeRepository,
	jwtSecret string,
) *OAuthService {
	return &OAuthService{
		clientRepo:   clientRepo,
		tokenRepo:    tokenRepo,
		authCodeRepo: authCodeRepo,
		jwtSecret:    jwtSecret,
	}
}

// AuthorizeRequest представляет запрос авторизации
type AuthorizeRequest struct {
	ClientID     string `form:"client_id" binding:"required"`
	RedirectURI  string `form:"redirect_uri" binding:"required"`
	ResponseType string `form:"response_type" binding:"required"`
	Scope        string `form:"scope"`
	State        string `form:"state"`
}

// AuthorizeResponse представляет ответ авторизации
type AuthorizeResponse struct {
	Code  string `json:"code"`
	State string `json:"state,omitempty"`
}

// TokenRequest представляет запрос токена
type TokenRequest struct {
	GrantType    string `form:"grant_type" binding:"required"`
	Code         string `form:"code"`
	RedirectURI  string `form:"redirect_uri"`
	ClientID     string `form:"client_id" binding:"required"`
	ClientSecret string `form:"client_secret" binding:"required"`
	RefreshToken string `form:"refresh_token"`
	Scope        string `form:"scope"`
}

// TokenResponse представляет ответ с токеном
type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int64  `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
	Scope        string `json:"scope,omitempty"`
}

// UserInfo представляет информацию о пользователе
type UserInfo struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Name     string `json:"name"`
}

// Authorize обрабатывает запрос авторизации
func (s *OAuthService) Authorize(req *AuthorizeRequest, userID string) (*AuthorizeResponse, error) {
	// Проверяем клиента
	client, err := s.clientRepo.GetByClientID(req.ClientID)
	if err != nil {
		return nil, errors.New("invalid_client")
	}

	if !client.IsActive {
		return nil, errors.New("invalid_client")
	}

	// Проверяем redirect URI
	if !client.IsValidRedirectURI(req.RedirectURI) {
		return nil, errors.New("invalid_request")
	}

	// Проверяем response type
	if req.ResponseType != "code" {
		return nil, errors.New("unsupported_response_type")
	}

	// Проверяем grant type
	if !client.HasGrantType("authorization_code") {
		return nil, errors.New("unauthorized_client")
	}

	// Проверяем scope
	requestedScopes := strings.Split(req.Scope, " ")
	for _, scope := range requestedScopes {
		if scope != "" && !client.HasScope(scope) {
			return nil, errors.New("invalid_scope")
		}
	}

	// Генерируем код авторизации
	code, err := s.generateRandomString(32)
	if err != nil {
		return nil, errors.New("server_error")
	}

	// Создаем код авторизации
	authCode := &models.AuthCode{
		ClientID:    client.ID,
		UserID:      userID,
		Code:        code,
		RedirectURI: req.RedirectURI,
		Scopes:      requestedScopes,
		ExpiresAt:   time.Now().Add(10 * time.Minute), // Код действителен 10 минут
	}

	if err := s.authCodeRepo.Create(authCode); err != nil {
		return nil, errors.New("server_error")
	}

	return &AuthorizeResponse{
		Code:  code,
		State: req.State,
	}, nil
}

// Token обрабатывает запрос токена
func (s *OAuthService) Token(req *TokenRequest) (*TokenResponse, error) {
	// Проверяем клиента
	client, err := s.clientRepo.GetByClientID(req.ClientID)
	if err != nil {
		return nil, errors.New("invalid_client")
	}

	if !client.IsActive {
		return nil, errors.New("invalid_client")
	}

	// Проверяем client secret (в реальном приложении это должно быть захешировано)
	if client.Secret != req.ClientSecret {
		return nil, errors.New("invalid_client")
	}

	switch req.GrantType {
	case "authorization_code":
		return s.handleAuthorizationCodeGrant(req, client)
	case "refresh_token":
		return s.handleRefreshTokenGrant(req, client)
	default:
		return nil, errors.New("unsupported_grant_type")
	}
}

// handleAuthorizationCodeGrant обрабатывает grant type "authorization_code"
func (s *OAuthService) handleAuthorizationCodeGrant(req *TokenRequest, client *models.Client) (*TokenResponse, error) {
	// Получаем код авторизации
	authCode, err := s.authCodeRepo.GetByCode(req.Code)
	if err != nil {
		return nil, errors.New("invalid_grant")
	}

	// Проверяем валидность кода
	if !authCode.IsValid() {
		return nil, errors.New("invalid_grant")
	}

	// Проверяем клиента
	if authCode.ClientID != client.ID {
		return nil, errors.New("invalid_grant")
	}

	// Проверяем redirect URI
	if authCode.RedirectURI != req.RedirectURI {
		return nil, errors.New("invalid_grant")
	}

	// Помечаем код как использованный
	if err := s.authCodeRepo.MarkAsUsed(req.Code); err != nil {
		return nil, errors.New("server_error")
	}

	// Генерируем токены
	accessToken, err := s.generateAccessToken(authCode.UserID, client.ID, authCode.Scopes)
	if err != nil {
		return nil, errors.New("server_error")
	}

	refreshToken, err := s.generateRefreshToken(authCode.UserID, client.ID, authCode.Scopes)
	if err != nil {
		return nil, errors.New("server_error")
	}

	// Сохраняем токены в базе данных
	token := &models.Token{
		ClientID:     client.ID,
		UserID:       authCode.UserID,
		TokenType:    models.AccessToken,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		Scopes:       authCode.Scopes,
		ExpiresAt:    time.Now().Add(1 * time.Hour), // Access token действителен 1 час
	}

	if err := s.tokenRepo.Create(token); err != nil {
		return nil, errors.New("server_error")
	}

	return &TokenResponse{
		AccessToken:  accessToken,
		TokenType:    "Bearer",
		ExpiresIn:    3600, // 1 час
		RefreshToken: refreshToken,
		Scope:        strings.Join(authCode.Scopes, " "),
	}, nil
}

// handleRefreshTokenGrant обрабатывает grant type "refresh_token"
func (s *OAuthService) handleRefreshTokenGrant(req *TokenRequest, client *models.Client) (*TokenResponse, error) {
	// Получаем токен по refresh token
	token, err := s.tokenRepo.GetByRefreshToken(req.RefreshToken)
	if err != nil {
		return nil, errors.New("invalid_grant")
	}

	// Проверяем валидность токена
	if !token.IsValid() {
		return nil, errors.New("invalid_grant")
	}

	// Проверяем клиента
	if token.ClientID != client.ID {
		return nil, errors.New("invalid_grant")
	}

	// Генерируем новый access token
	newAccessToken, err := s.generateAccessToken(token.UserID, client.ID, token.Scopes)
	if err != nil {
		return nil, errors.New("server_error")
	}

	// Обновляем access token в базе данных
	token.AccessToken = newAccessToken
	token.ExpiresAt = time.Now().Add(1 * time.Hour)

	if err := s.tokenRepo.Update(token); err != nil {
		return nil, errors.New("server_error")
	}

	return &TokenResponse{
		AccessToken: newAccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   3600, // 1 час
		Scope:       strings.Join(token.Scopes, " "),
	}, nil
}

// RevokeToken отзывает токен
func (s *OAuthService) RevokeToken(token string) error {
	// Удаляем токен из базы данных
	return s.tokenRepo.DeleteByAccessToken(token)
}

// GetUserInfo возвращает информацию о пользователе по токену
func (s *OAuthService) GetUserInfo(accessToken string) (*UserInfo, error) {
	// Получаем токен
	token, err := s.tokenRepo.GetByAccessToken(accessToken)
	if err != nil {
		return nil, errors.New("invalid_token")
	}

	// Проверяем валидность токена
	if !token.IsValid() {
		return nil, errors.New("invalid_token")
	}

	// Получаем пользователя
	user, err := s.userRepo.GetByID(token.UserID)
	if err != nil {
		return nil, errors.New("invalid_token")
	}

	return &UserInfo{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Name:     user.GetFullName(),
	}, nil
}

// generateAccessToken генерирует JWT access token
func (s *OAuthService) generateAccessToken(userID, clientID string, scopes []string) (string, error) {
	claims := jwt.MapClaims{
		"sub":    userID,
		"client": clientID,
		"scope":  strings.Join(scopes, " "),
		"iat":    time.Now().Unix(),
		"exp":    time.Now().Add(1 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

// generateRefreshToken генерирует refresh token
func (s *OAuthService) generateRefreshToken(userID, clientID string, scopes []string) (string, error) {
	return s.generateRandomString(64)
}

// generateRandomString генерирует случайную строку
func (s *OAuthService) generateRandomString(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// CreateClient создает нового клиента
func (s *OAuthService) CreateClient(name, secret string, redirectURIs, grantTypes, scopes []string) (*models.Client, error) {
	client := &models.Client{
		Name:         name,
		Secret:       secret,
		RedirectURIs: redirectURIs,
		GrantTypes:   grantTypes,
		Scopes:       scopes,
		IsActive:     true,
	}

	if err := s.clientRepo.Create(client); err != nil {
		return nil, err
	}

	return client, nil
}

// GetClient получает клиента по ID
func (s *OAuthService) GetClient(id string) (*models.Client, error) {
	return s.clientRepo.GetByClientID(id)
}

// UpdateClient обновляет клиента
func (s *OAuthService) UpdateClient(client *models.Client) error {
	return s.clientRepo.Update(client)
}

// DeleteClient удаляет клиента
func (s *OAuthService) DeleteClient(id string) error {
	return s.clientRepo.Delete(id)
}