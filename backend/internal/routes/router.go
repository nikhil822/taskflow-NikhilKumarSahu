package routes

import (
	"assignment/taskflow/internal/auth"
	"assignment/taskflow/internal/middleware"
	"assignment/taskflow/internal/projects"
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

	projectHandler := projects.NewProjectsHandler(db)
	projectRoutes := router.Group("/", middleware.AuthMiddleware())
	{
		projectRoutes.POST("/projects", projectHandler.CreateProject)
		projectRoutes.GET("/projects", projectHandler.GetProjects)
		projectRoutes.GET("/projects/:id", projectHandler.GetProjectById)
		projectRoutes.PATCH("/projects/:id", projectHandler.UpdateProject)
		projectRoutes.DELETE("/projects/:id", projectHandler.DeleteProject)
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "OK"})
	})

	return router
}
