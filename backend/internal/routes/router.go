package routes

import (
	"assignment/taskflow/internal/auth"
	"assignment/taskflow/internal/middleware"
	"assignment/taskflow/internal/projects"
	"assignment/taskflow/internal/tasks"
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

	tasksHandler := tasks.NewTasksHandler(db)
	taskRoutes := router.Group("/", middleware.AuthMiddleware())
	{
		taskRoutes.POST("/projects/:id/tasks", tasksHandler.CreateTask)
		taskRoutes.GET("/projects/:id/tasks", tasksHandler.GetTasks)
		taskRoutes.PATCH("/tasks/:id", tasksHandler.UpdateTask)
		taskRoutes.DELETE("/tasks/:id", tasksHandler.DeleteTask)
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "OK"})
	})

	return router
}
