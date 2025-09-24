package handlers

import (
	"net/http"
	"oauth2-service/internal/service"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type OAuthHandler struct {
	oauthService *service.OAuthService
}

func NewOAuthHandler(oauthService *service.OAuthService) *OAuthHandler {
	return &OAuthHandler{
		oauthService: oauthService,
	}
}

// Authorize обрабатывает запрос авторизации
func (h *OAuthHandler) Authorize(c *gin.Context) {
	var req service.AuthorizeRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":             "invalid_request",
			"error_description": err.Error(),
		})
		return
	}

	// В реальном приложении здесь должна быть проверка аутентификации пользователя
	// Для демонстрации используем фиксированный user ID
	userID := "demo-user-id"

	response, err := h.oauthService.Authorize(&req, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":             err.Error(),
			"error_description": "Authorization failed",
		})
		return
	}

	// Перенаправляем на redirect URI с кодом авторизации
	redirectURL := req.RedirectURI + "?code=" + response.Code
	if response.State != "" {
		redirectURL += "&state=" + response.State
	}

	c.Redirect(http.StatusFound, redirectURL)
}

// Token обрабатывает запрос токена
func (h *OAuthHandler) Token(c *gin.Context) {
	var req service.TokenRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":             "invalid_request",
			"error_description": err.Error(),
		})
		return
	}

	response, err := h.oauthService.Token(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":             err.Error(),
			"error_description": "Token request failed",
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

// Revoke обрабатывает запрос отзыва токена
func (h *OAuthHandler) Revoke(c *gin.Context) {
	token := c.PostForm("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":             "invalid_request",
			"error_description": "Token is required",
		})
		return
	}

	if err := h.oauthService.RevokeToken(token); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":             "invalid_request",
			"error_description": "Token revocation failed",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Token revoked successfully"})
}

// UserInfo возвращает информацию о пользователе
func (h *OAuthHandler) UserInfo(c *gin.Context) {
	// Токен извлекается из middleware
	accessToken := c.GetHeader("Authorization")
	if strings.HasPrefix(accessToken, "Bearer ") {
		accessToken = strings.TrimPrefix(accessToken, "Bearer ")
	}

	userInfo, err := h.oauthService.GetUserInfo(accessToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":             "invalid_token",
			"error_description": "Invalid or expired token",
		})
		return
	}

	c.JSON(http.StatusOK, userInfo)
}

// CreateClient создает нового клиента
func (h *OAuthHandler) CreateClient(c *gin.Context) {
	var req struct {
		Name         string   `json:"name" binding:"required"`
		Secret       string   `json:"secret" binding:"required"`
		RedirectURIs []string `json:"redirect_uris" binding:"required"`
		GrantTypes   []string `json:"grant_types" binding:"required"`
		Scopes       []string `json:"scopes" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":             "invalid_request",
			"error_description": err.Error(),
		})
		return
	}

	client, err := h.oauthService.CreateClient(
		req.Name,
		req.Secret,
		req.RedirectURIs,
		req.GrantTypes,
		req.Scopes,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":             "server_error",
			"error_description": "Failed to create client",
		})
		return
	}

	c.JSON(http.StatusCreated, client)
}

// GetClient получает клиента по ID
func (h *OAuthHandler) GetClient(c *gin.Context) {
	id := c.Param("id")
	client, err := h.oauthService.GetClient(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":             "not_found",
			"error_description": "Client not found",
		})
		return
	}

	c.JSON(http.StatusOK, client)
}

// UpdateClient обновляет клиента
func (h *OAuthHandler) UpdateClient(c *gin.Context) {
	id := c.Param("id")
	
	var req struct {
		Name         string   `json:"name"`
		RedirectURIs []string `json:"redirect_uris"`
		GrantTypes   []string `json:"grant_types"`
		Scopes       []string `json:"scopes"`
		IsActive     *bool    `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":             "invalid_request",
			"error_description": err.Error(),
		})
		return
	}

	client, err := h.oauthService.GetClient(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error":             "not_found",
			"error_description": "Client not found",
		})
		return
	}

	// Обновляем поля
	if req.Name != "" {
		client.Name = req.Name
	}
	if req.RedirectURIs != nil {
		client.RedirectURIs = req.RedirectURIs
	}
	if req.GrantTypes != nil {
		client.GrantTypes = req.GrantTypes
	}
	if req.Scopes != nil {
		client.Scopes = req.Scopes
	}
	if req.IsActive != nil {
		client.IsActive = *req.IsActive
	}

	if err := h.oauthService.UpdateClient(client); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":             "server_error",
			"error_description": "Failed to update client",
		})
		return
	}

	c.JSON(http.StatusOK, client)
}

// DeleteClient удаляет клиента
func (h *OAuthHandler) DeleteClient(c *gin.Context) {
	id := c.Param("id")
	
	if err := h.oauthService.DeleteClient(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":             "server_error",
			"error_description": "Failed to delete client",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Client deleted successfully"})
}