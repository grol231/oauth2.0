package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// RequireAuth middleware для проверки JWT токена
func RequireAuth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":             "invalid_request",
				"error_description": "Authorization header is required",
			})
			c.Abort()
			return
		}

		// Проверяем формат "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":             "invalid_request",
				"error_description": "Invalid authorization header format",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Парсим и валидируем JWT токен
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Проверяем алгоритм подписи
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(jwtSecret), nil
		})

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":             "invalid_token",
				"error_description": "Invalid or expired token",
			})
			c.Abort()
			return
		}

		if !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":             "invalid_token",
				"error_description": "Invalid token",
			})
			c.Abort()
			return
		}

		// Извлекаем claims
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			// Сохраняем информацию о пользователе в контекст
			c.Set("user_id", claims["sub"])
			c.Set("client_id", claims["client"])
			c.Set("scope", claims["scope"])
		}

		c.Next()
	}
}

// RequireScope middleware для проверки scope
func RequireScope(requiredScope string) gin.HandlerFunc {
	return func(c *gin.Context) {
		scope, exists := c.Get("scope")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{
				"error":             "insufficient_scope",
				"error_description": "Required scope not granted",
			})
			c.Abort()
			return
		}

		scopeString, ok := scope.(string)
		if !ok {
			c.JSON(http.StatusForbidden, gin.H{
				"error":             "insufficient_scope",
				"error_description": "Invalid scope format",
			})
			c.Abort()
			return
		}

		// Проверяем, содержит ли scope требуемую область
		scopes := strings.Split(scopeString, " ")
		hasScope := false
		for _, s := range scopes {
			if s == requiredScope {
				hasScope = true
				break
			}
		}

		if !hasScope {
			c.JSON(http.StatusForbidden, gin.H{
				"error":             "insufficient_scope",
				"error_description": "Required scope not granted: " + requiredScope,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}