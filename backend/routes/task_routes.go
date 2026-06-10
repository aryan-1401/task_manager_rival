package routes

import (
	"task-manager/controllers"
	"task-manager/repository"

	"github.com/gin-gonic/gin"
)

func RegisterTaskRoutes(router *gin.Engine) {
	taskRepo := repository.NewTaskRepository()
	taskController := controllers.NewTaskController(taskRepo)

	v1 := router.Group("/api/v1")
	{
		v1.POST("/tasks", taskController.CreateTask)
		v1.GET("/tasks", taskController.ListTasks)
		v1.GET("/tasks/:id", taskController.GetTaskByID)
		v1.PATCH("/tasks/:id", taskController.UpdateTask)
		v1.DELETE("/tasks/:id", taskController.DeleteTask)
	}
}
