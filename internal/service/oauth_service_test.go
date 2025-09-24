package service

import (
	"oauth2-service/internal/models"
	"testing"
	"time"
)

// Mock repositories для тестирования
type mockClientRepository struct {
	clients map[string]*models.Client
}

func (m *mockClientRepository) Create(client *models.Client) error {
	m.clients[client.ID] = client
	return nil
}

func (m *mockClientRepository) GetByID(id string) (*models.Client, error) {
	client, exists := m.clients[id]
	if !exists {
		return nil, &models.ClientNotFoundError{}
	}
	return client, nil
}

func (m *mockClientRepository) GetByClientID(clientID string) (*models.Client, error) {
	return m.GetByID(clientID)
}

func (m *mockClientRepository) Update(client *models.Client) error {
	m.clients[client.ID] = client
	return nil
}

func (m *mockClientRepository) Delete(id string) error {
	delete(m.clients, id)
	return nil
}

func (m *mockClientRepository) List(limit, offset int) ([]*models.Client, error) {
	var clients []*models.Client
	count := 0
	for _, client := range m.clients {
		if count >= offset && count < offset+limit {
			clients = append(clients, client)
		}
		count++
	}
	return clients, nil
}

type mockTokenRepository struct {
	tokens map[string]*models.Token
}

func (m *mockTokenRepository) Create(token *models.Token) error {
	m.tokens[token.ID] = token
	return nil
}

func (m *mockTokenRepository) GetByAccessToken(accessToken string) (*models.Token, error) {
	for _, token := range m.tokens {
		if token.AccessToken == accessToken {
			return token, nil
		}
	}
	return nil, &models.TokenNotFoundError{}
}

func (m *mockTokenRepository) GetByRefreshToken(refreshToken string) (*models.Token, error) {
	for _, token := range m.tokens {
		if token.RefreshToken == refreshToken {
			return token, nil
		}
	}
	return nil, &models.TokenNotFoundError{}
}

func (m *mockTokenRepository) GetByUserID(userID string) ([]*models.Token, error) {
	var tokens []*models.Token
	for _, token := range m.tokens {
		if token.UserID == userID {
			tokens = append(tokens, token)
		}
	}
	return tokens, nil
}

func (m *mockTokenRepository) GetByClientID(clientID string) ([]*models.Token, error) {
	var tokens []*models.Token
	for _, token := range m.tokens {
		if token.ClientID == clientID {
			tokens = append(tokens, token)
		}
	}
	return tokens, nil
}

func (m *mockTokenRepository) Delete(id string) error {
	delete(m.tokens, id)
	return nil
}

func (m *mockTokenRepository) DeleteByAccessToken(accessToken string) error {
	for id, token := range m.tokens {
		if token.AccessToken == accessToken {
			delete(m.tokens, id)
			break
		}
	}
	return nil
}

func (m *mockTokenRepository) DeleteByRefreshToken(refreshToken string) error {
	for id, token := range m.tokens {
		if token.RefreshToken == refreshToken {
			delete(m.tokens, id)
			break
		}
	}
	return nil
}

func (m *mockTokenRepository) DeleteExpired() error {
	now := time.Now()
	for id, token := range m.tokens {
		if token.ExpiresAt.Before(now) {
			delete(m.tokens, id)
		}
	}
	return nil
}

func (m *mockTokenRepository) CleanupExpiredTokens() error {
	return m.DeleteExpired()
}

type mockAuthCodeRepository struct {
	authCodes map[string]*models.AuthCode
}

func (m *mockAuthCodeRepository) Create(authCode *models.AuthCode) error {
	m.authCodes[authCode.ID] = authCode
	return nil
}

func (m *mockAuthCodeRepository) GetByCode(code string) (*models.AuthCode, error) {
	for _, authCode := range m.authCodes {
		if authCode.Code == code {
			return authCode, nil
		}
	}
	return nil, &models.AuthCodeNotFoundError{}
}

func (m *mockAuthCodeRepository) GetByUserID(userID string) ([]*models.AuthCode, error) {
	var authCodes []*models.AuthCode
	for _, authCode := range m.authCodes {
		if authCode.UserID == userID {
			authCodes = append(authCodes, authCode)
		}
	}
	return authCodes, nil
}

func (m *mockAuthCodeRepository) GetByClientID(clientID string) ([]*models.AuthCode, error) {
	var authCodes []*models.AuthCode
	for _, authCode := range m.authCodes {
		if authCode.ClientID == clientID {
			authCodes = append(authCodes, authCode)
		}
	}
	return authCodes, nil
}

func (m *mockAuthCodeRepository) Delete(id string) error {
	delete(m.authCodes, id)
	return nil
}

func (m *mockAuthCodeRepository) DeleteByCode(code string) error {
	for id, authCode := range m.authCodes {
		if authCode.Code == code {
			delete(m.authCodes, id)
			break
		}
	}
	return nil
}

func (m *mockAuthCodeRepository) DeleteExpired() error {
	now := time.Now()
	for id, authCode := range m.authCodes {
		if authCode.ExpiresAt.Before(now) {
			delete(m.authCodes, id)
		}
	}
	return nil
}

func (m *mockAuthCodeRepository) MarkAsUsed(code string) error {
	for _, authCode := range m.authCodes {
		if authCode.Code == code {
			authCode.MarkAsUsed()
			break
		}
	}
	return nil
}

func (m *mockAuthCodeRepository) CleanupExpiredCodes() error {
	return m.DeleteExpired()
}

type mockUserRepository struct {
	users map[string]*models.User
}

func (m *mockUserRepository) Create(user *models.User) error {
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepository) GetByID(id string) (*models.User, error) {
	user, exists := m.users[id]
	if !exists {
		return nil, &models.UserNotFoundError{}
	}
	return user, nil
}

func (m *mockUserRepository) GetByUsername(username string) (*models.User, error) {
	for _, user := range m.users {
		if user.Username == username {
			return user, nil
		}
	}
	return nil, &models.UserNotFoundError{}
}

func (m *mockUserRepository) GetByEmail(email string) (*models.User, error) {
	for _, user := range m.users {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, &models.UserNotFoundError{}
}

func (m *mockUserRepository) Update(user *models.User) error {
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepository) Delete(id string) error {
	delete(m.users, id)
	return nil
}

func (m *mockUserRepository) List(limit, offset int) ([]*models.User, error) {
	var users []*models.User
	count := 0
	for _, user := range m.users {
		if count >= offset && count < offset+limit {
			users = append(users, user)
		}
		count++
	}
	return users, nil
}

func (m *mockUserRepository) Authenticate(username, password string) (*models.User, error) {
	user, err := m.GetByUsername(username)
	if err != nil {
		return nil, err
	}
	
	if !user.CheckPassword(password) {
		return nil, &models.UserNotFoundError{}
	}
	
	return user, nil
}

// Тесты для OAuthService
func TestOAuthService_Authorize(t *testing.T) {
	// Создаем mock репозитории
	clientRepo := &mockClientRepository{
		clients: make(map[string]*models.Client),
	}
	tokenRepo := &mockTokenRepository{
		tokens: make(map[string]*models.Token),
	}
	authCodeRepo := &mockAuthCodeRepository{
		authCodes: make(map[string]*models.AuthCode),
	}
	
	// Создаем OAuth сервис
	oauthService := NewOAuthService(clientRepo, tokenRepo, authCodeRepo, "test-secret")
	
	// Создаем тестового клиента
	client := &models.Client{
		ID:           "test-client-id",
		Name:         "Test Client",
		Secret:       "test-secret",
		RedirectURIs: []string{"https://example.com/callback"},
		GrantTypes:   []string{"authorization_code"},
		Scopes:       []string{"read", "write"},
		IsActive:     true,
	}
	clientRepo.Create(client)
	
	// Тест успешной авторизации
	req := &AuthorizeRequest{
		ClientID:     "test-client-id",
		RedirectURI:  "https://example.com/callback",
		ResponseType: "code",
		Scope:        "read write",
		State:        "test-state",
	}
	
	response, err := oauthService.Authorize(req, "test-user-id")
	if err != nil {
		t.Fatalf("Authorize() failed: %v", err)
	}
	
	if response.Code == "" {
		t.Error("Authorization code should not be empty")
	}
	
	if response.State != "test-state" {
		t.Errorf("State = %s, expected test-state", response.State)
	}
}

func TestOAuthService_CreateClient(t *testing.T) {
	clientRepo := &mockClientRepository{
		clients: make(map[string]*models.Client),
	}
	tokenRepo := &mockTokenRepository{
		tokens: make(map[string]*models.Token),
	}
	authCodeRepo := &mockAuthCodeRepository{
		authCodes: make(map[string]*models.AuthCode),
	}
	
	oauthService := NewOAuthService(clientRepo, tokenRepo, authCodeRepo, "test-secret")
	
	client, err := oauthService.CreateClient(
		"Test Client",
		"test-secret",
		[]string{"https://example.com/callback"},
		[]string{"authorization_code"},
		[]string{"read", "write"},
	)
	
	if err != nil {
		t.Fatalf("CreateClient() failed: %v", err)
	}
	
	if client.Name != "Test Client" {
		t.Errorf("Client name = %s, expected Test Client", client.Name)
	}
	
	if !client.IsActive {
		t.Error("Client should be active")
	}
}