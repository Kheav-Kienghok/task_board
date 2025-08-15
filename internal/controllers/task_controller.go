package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	utils "github.com/kheav-kienghok/task_board/internal"
	"github.com/kheav-kienghok/task_board/internal/database"
	"github.com/kheav-kienghok/task_board/internal/middleware"
	"github.com/kheav-kienghok/task_board/internal/models"
)

type TaskController struct {
	db *database.Database
}

func NewTaskController() *TaskController {
	return &TaskController{
		db: database.GlobalDB,
	}
}

func formatDueDate(d *models.DateOnly) *string {
	if d == nil {
		return nil
	}
	str := d.Time.Format("2006-01-02") // assuming DateOnly has an underlying Time field
	return &str
}

func (tc *TaskController) ListTasks(c *gin.Context) {
	user, err := middleware.GetCurrentUser(c)
	if err != nil {
		utils.UnauthorizedError(c, err)
		return
	}

	var tasks []models.Task
	if err := tc.db.GetDB().
		Where("user_id = ?", user.ID).
		Preload("User"). // <-- preload the User relation
		Find(&tasks).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, "Failed to fetch tasks", "error", nil)
		return
	}

	// Convert to response structs
	var response []models.TaskResponse
	for _, t := range tasks {
		response = append(response, models.TaskResponse{
			ID:          t.ID,
			Title:       t.Title,
			Description: t.Description,
			Status:      string(t.Status),
			DueDate:     formatDueDate(t.DueDate),
		})
	}

	utils.JSONResponse(c, http.StatusOK, "Tasks retrieved successfully", "success", response)
}

func (tc *TaskController) GetTask(c *gin.Context) {
	user, err := middleware.GetCurrentUser(c)
	if err != nil {
		utils.UnauthorizedError(c, err)
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, "Invalid task ID", "error", nil)
		return
	}

	var task models.Task
	if err := tc.db.GetDB().Where("id = ? AND user_id = ?", id, user.ID).First(&task).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, "Task not found", "error", nil)
		return
	}

	response := models.TaskResponse{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
		DueDate:     formatDueDate(task.DueDate),
	}

	utils.JSONResponse(c, http.StatusOK, "Task retrieved successfully", "success", response)
}

func (tc *TaskController) CreateTask(c *gin.Context) {
	user, err := middleware.GetCurrentUser(c)
	if err != nil {
		utils.UnauthorizedError(c, err)
		return
	}

	var task models.Task
	if err := c.ShouldBindJSON(&task); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, "Invalid input: "+err.Error(), "error", nil)
		return
	}

	// Set the user ID for the task
	task.UserID = user.ID

	// Create task
	if err := tc.db.GetDB().Create(&task).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, "Failed to create task: "+err.Error(), "error", nil)
		return
	}

	response := models.TaskResponse{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
		DueDate:     formatDueDate(task.DueDate),
	}

	utils.JSONResponse(c, http.StatusCreated, "Task created successfully", "success", response)
}

func (tc *TaskController) UpdateTask(c *gin.Context) {
	user, err := middleware.GetCurrentUser(c)
	if err != nil {
		utils.UnauthorizedError(c, err)
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, "Invalid task ID", "error", nil)
		return
	}

	var task models.Task
	if err := tc.db.GetDB().Where("id = ? AND user_id = ?", id, user.ID).First(&task).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, "Task not found", "error", nil)
		return
	}

	var input models.Task
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, "Invalid input: "+err.Error(), "error", nil)
		return
	}

	// Update only the allowed fields
	task.Title = input.Title
	task.Description = input.Description
	task.Status = input.Status
	task.DueDate = input.DueDate

	if err := tc.db.GetDB().Save(&task).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, "Failed to update task: "+err.Error(), "error", nil)
		return
	}

	response := models.TaskResponse{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
		DueDate:     formatDueDate(task.DueDate),
	}

	utils.JSONResponse(c, http.StatusOK, "Task updated successfully", "success", response)
}

func (tc *TaskController) DeleteTask(c *gin.Context) {
	user, err := middleware.GetCurrentUser(c)
	if err != nil {
		utils.UnauthorizedError(c, err)
		return
	}

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.JSONResponse(c, http.StatusBadRequest, "Invalid task ID", "error", nil)
		return
	}

	// Check if task exists and belongs to user
	var task models.Task
	if err := tc.db.GetDB().Where("id = ? AND user_id = ?", id, user.ID).First(&task).Error; err != nil {
		utils.JSONResponse(c, http.StatusNotFound, "Task not found", "error", nil)
		return
	}

	if err := tc.db.GetDB().Delete(&task).Error; err != nil {
		utils.JSONResponse(c, http.StatusInternalServerError, "Failed to delete task: "+err.Error(), "error", nil)
		return
	}

	utils.JSONResponse(c, http.StatusOK, "Task deleted successfully", "success", nil)
}
