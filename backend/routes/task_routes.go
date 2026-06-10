package routes

import (
	"task-manager/controllers"
	"task-manager/middleware"
	"task-manager/repository"

	"github.com/gin-gonic/gin"
)

func RegisterTaskRoutes(router *gin.Engine) {
	taskRepo := repository.NewTaskRepository()
	taskController := controllers.NewTaskController(taskRepo)

	v1 := router.Group("/api/v1")
	{
		// Public Authentication Endpoints
		auth := v1.Group("/auth")
		{
			auth.POST("/register", controllers.Register)
			auth.POST("/login", controllers.Login)
		}

		// Private Guarded Endpoints (Requires valid Bearer JWT header)
		tasks := v1.Group("/tasks")
		tasks.Use(middleware.AuthRequired())
		{
			tasks.POST("", taskController.CreateTask)
			tasks.GET("", taskController.ListTasks)
			tasks.GET("/:id", taskController.GetTaskByID)
			tasks.PATCH("/:id", taskController.UpdateTask)
			tasks.DELETE("/:id", taskController.DeleteTask)
		}
	}
}
