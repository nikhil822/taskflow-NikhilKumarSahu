package routes

import (
	"assignment/taskflow/internal/auth"
	"database/sql"

	"github.com/gin-gonic/gin"
)

func SetupRouter(db *sql.DB) *gin.Engine {
	router := gin.Default()

	authHandler := auth.NewAuthHandler(db)

	authRoutes := router.Group("/auth")
	{
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)
	}

	// protected := router.Group("/")
	// protected.Use(middleware.AuthMiddleware())
	// {

	// }

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "OK"})
	})

	return router
}
