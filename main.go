package main

import (
	"log"
	"oauth2-service/internal/config"
	"oauth2-service/internal/database"
	"oauth2-service/internal/handlers"
	"oauth2-service/internal/middleware"
	"oauth2-service/internal/repository"
	"oauth2-service/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	// Загрузка конфигурации
	cfg := config.Load()

	// Инициализация базы данных
	db, err := database.InitDB(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Автомиграция схемы
	if err := database.Migrate(db); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Инициализация репозиториев
	clientRepo := repository.NewClientRepository(db)
	tokenRepo := repository.NewTokenRepository(db)
	authCodeRepo := repository.NewAuthCodeRepository(db)

	// Инициализация сервисов
	oauthService := service.NewOAuthService(clientRepo, tokenRepo, authCodeRepo, cfg.JWTSecret)

	// Инициализация обработчиков
	oauthHandler := handlers.NewOAuthHandler(oauthService)

	// Настройка роутера
	router := setupRouter(oauthHandler, cfg)

	// Запуск сервера
	log.Printf("Starting OAuth 2.0 server on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

func setupRouter(oauthHandler *handlers.OAuthHandler, cfg *config.Config) *gin.Engine {
	router := gin.Default()

	// Middleware
	router.Use(middleware.CORS())
	router.Use(middleware.Logger())

	// API routes
	api := router.Group("/api/v1")
	{
		// OAuth 2.0 endpoints
		api.GET("/authorize", oauthHandler.Authorize)
		api.POST("/token", oauthHandler.Token)
		api.POST("/revoke", oauthHandler.Revoke)
		api.GET("/userinfo", middleware.RequireAuth(cfg.JWTSecret), oauthHandler.UserInfo)
		
		// Client management endpoints
		api.POST("/clients", oauthHandler.CreateClient)
		api.GET("/clients/:id", oauthHandler.GetClient)
		api.PUT("/clients/:id", oauthHandler.UpdateClient)
		api.DELETE("/clients/:id", oauthHandler.DeleteClient)
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	return router
}