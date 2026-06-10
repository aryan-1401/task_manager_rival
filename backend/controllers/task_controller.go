package controllers

import (
	"errors"
	"net/http"
	"strconv"
	"task-manager/models"
	"task-manager/repository"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TaskController struct {
	repo repository.TaskRepository
}

func NewTaskController(repo repository.TaskRepository) *TaskController {
	return &TaskController{repo: repo}
}

// Struct for explicit, strongly-typed PATCH binding
type TaskUpdateInput struct {
	Title       *string    `json:"title" binding:"omitempty,min=3"`
	Description *string    `json:"description"`
	Status      *string    `json:"status" binding:"omitempty,oneof=pending in_progress completed"`
	Priority    *string    `json:"priority" binding:"omitempty,oneof=low medium high"`
	DueDate     *time.Time `json:"due_date"`
}

// POST /api/v1/tasks
func (tc *TaskController) CreateTask(c *gin.Context) {
	var input models.Task
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed: " + err.Error()})
		return
	}

	if err := tc.repo.Create(&input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to persist task record"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": input})
}

// GET /api/v1/tasks
func (tc *TaskController) ListTasks(c *gin.Context) {
	statusFilter := c.Query("status")
	search := c.Query("search")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	tasks, err := tc.repo.GetAll(statusFilter, search, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query task records"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  tasks,
		"page":  page,
		"limit": limit,
	})
}

// GET /api/v1/tasks/:id
func (tc *TaskController) GetTaskByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID parameter"})
		return
	}

	task, err := tc.repo.GetByID(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Target task resource not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal database read anomaly"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": task})
}

// PATCH /api/v1/tasks/:id
func (tc *TaskController) UpdateTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID parameter"})
		return
	}

	// 1. Ensure the task exists first
	task, err := tc.repo.GetByID(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Target task record not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database lookup failed"})
		return
	}

	// 2. Bind and validate partial input using pointers
	var input TaskUpdateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed: " + err.Error()})
		return
	}

	// 3. Update fields conditionally based on pointer presence
	if input.Title != nil {
		task.Title = *input.Title
	}
	if input.Description != nil {
		task.Description = *input.Description
	}
	if input.Status != nil {
		task.Status = *input.Status
	}
	if input.Priority != nil {
		task.Priority = *input.Priority
	}
	if input.DueDate != nil {
		task.DueDate = *input.DueDate
	}

	// 4. Save the fully aligned model back to database
	if err := tc.repo.Update(task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update task state context"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": task})
}

// DELETE /api/v1/tasks/:id
func (tc *TaskController) DeleteTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID parameter"})
		return
	}

	// Ensure the record actually exists before firing delete query
	_, err = tc.repo.GetByID(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Task record does not exist"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database verification error"})
		return
	}

	if err := tc.repo.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to safely delete record"})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
