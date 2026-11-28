package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

type Task struct {
	ID int `json:"id"`
	Title string `json:"title"`
	Description string `json:"description"`
	Status string `json:"status"`
}

var tasks = []Task{
	{
		ID: 1,
		Title: "Learn GO",
		Description: "Learn GO fundamentals",
		Status: "pending",
	},
}

func main() {
	router := gin.Default()

	api := router.Group("/api/v1")
	{
		api.GET("/health", healthCheck)
		api.GET("/tasks", getTasks)
		api.GET("/tasks/:id", getTaskByID)
		api.POST("/tasks", createTask)
		api.PUT("/tasks/:id", updateTask)
		api.DELETE("/tasks/:id", deleteTask)
	}
	router.Run(":8080")
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
	})
}

func getTasks(c *gin.Context) {
	c.JSON(http.StatusOK, tasks)
}

func getTaskByID(c *gin.Context) {
	id := c.Param("id")

	for _, task := range tasks {
		if id == string(rune(task.ID+'0')) {
			c.JSON(http.StatusOK, task)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{
		"error": "Task not found",
	})
}

func createTask(c *gin.Context) {
	var newTask Task

	if err := c.ShouldBindJSON(&newTask); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	newTask.ID = len(tasks) + 1
	newTask.Status = "pending"

	tasks = append(tasks, newTask)
	c.JSON(http.StatusCreated, newTask)
}

func updateTask(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "update endpoint - coming next",
	})
}

func deleteTask(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "delete endpoint - coming next",
	})
}