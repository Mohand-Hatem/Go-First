package routes

import (
	"github.com/Mohand-Hatem/task-management/internal/handler"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(router *gin.Engine, db *gorm.DB) {
	taskHandler := handler.NewTaskHandler(db)

	router.GET("/health", handler.HealthCheck)
	router.GET("/tasks", taskHandler.GetTasks)
	router.GET("/tasks/:id", taskHandler.GetTaskByID)
	router.POST("/tasks", taskHandler.CreateTask)
	router.PUT("/tasks/:id", taskHandler.UpdateTask)
	router.PATCH("/tasks/:id", taskHandler.PatchTask)
	router.DELETE("/tasks/:id", taskHandler.DeleteTask)
}
