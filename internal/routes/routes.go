package routes

import (
	"net/http"

	"app-learning-backend/internal/config"
	"app-learning-backend/internal/handlers"
	"app-learning-backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, cfg config.Config) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.CORS(cfg.FrontendURL))

	authHandler := &handlers.AuthHandler{
		DB:        db,
		JWTSecret: cfg.JWTSecret,
	}
	postHandler := &handlers.PostHandler{
		DB: db,
	}

	api := r.Group("/api")
	{
		// Health check
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "ok"})
		})

		// Versi API
		api.GET("/version", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"version": cfg.AppVersion})
		})

		// Auth (Public)
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Posts (Public - bisa diakses tanpa login)
		api.GET("/posts", postHandler.GetAll)
		api.GET("/posts/:id", postHandler.GetByID)

		// Protected routes (wajib membawa header Authorization: Bearer <token>)
		protected := api.Group("")
		protected.Use(middleware.AuthRequired(cfg.JWTSecret))
		{
			protected.GET("/me", authHandler.Me)
			protected.POST("/posts", postHandler.Create)
			protected.PUT("/posts/:id", postHandler.Update)
			protected.DELETE("/posts/:id", postHandler.Delete)
		}
	}

	return r
}
