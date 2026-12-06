package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"taskflow-api/internal/middleware"
)

// NewRouter configures the Gin engine, middleware stack, and API routes.
func NewRouter(taskHandler *TaskHandler, allowedOrigins string) *gin.Engine {
	router := gin.New()
	router.Use(
		gin.Recovery(),
		middleware.RequestID(),
		middleware.CORS(allowedOrigins),
		middleware.Logger(),
	)

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to the TaskFlow API",
			"health":  "/api/v1/health",
		})
	})

	api := router.Group("/api/v1")
	{
		api.GET("/health", taskHandler.HealthCheck)

		api.GET("/tasks", taskHandler.GetTasks)
		api.GET("/tasks/:id", taskHandler.GetTaskByID)
		api.POST("/tasks", taskHandler.CreateTask)
		api.PUT("/tasks/:id", taskHandler.UpdateTask)
		api.PATCH("/tasks/:id", taskHandler.PatchTask)
		api.DELETE("/tasks/:id", taskHandler.DeleteTask)
	}

	return router
}
