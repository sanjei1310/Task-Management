package service

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"taskflow-api/internal/model"
	"taskflow-api/internal/repository"
)

const maxTitleLength = 200

// ValidationError represents a client-fixable input validation failure.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func (e *ValidationError) Unwrap() error {
	return model.ErrInvalidInput
}

func newValidationError(msg string) error {
	return &ValidationError{Message: msg}
}

// TaskService defines business operations on tasks.
type TaskService interface {
	ListTasks(ctx context.Context, filter model.TaskFilter) ([]model.Task, error)
	GetTaskByID(ctx context.Context, id int64) (model.Task, error)
	CreateTask(ctx context.Context, req model.CreateTaskRequest) (model.Task, error)
	UpdateTask(ctx context.Context, id int64, req model.UpdateTaskRequest) (model.Task, error)
	PatchTask(ctx context.Context, id int64, req model.PatchTaskRequest) (model.Task, error)
	DeleteTask(ctx context.Context, id int64) error
}

type taskService struct {
	repo repository.TaskRepository
}

// NewTaskService constructs a TaskService backed by repo.
func NewTaskService(repo repository.TaskRepository) TaskService {
	return &taskService{repo: repo}
}

func (s *taskService) ListTasks(ctx context.Context, filter model.TaskFilter) ([]model.Task, error) {
	filter.Status = strings.TrimSpace(filter.Status)
	filter.Priority = strings.TrimSpace(filter.Priority)
	filter.Search = strings.TrimSpace(filter.Search)

	if filter.Status != "" && !model.IsValidStatus(filter.Status) {
		return nil, newValidationError("status must be pending, in_progress, or completed")
	}
	if filter.Priority != "" && !model.IsValidPriority(filter.Priority) {
		return nil, newValidationError("priority must be low, medium, or high")
	}

	return s.repo.List(ctx, filter)
}

func (s *taskService) GetTaskByID(ctx context.Context, id int64) (model.Task, error) {
	if id <= 0 {
		return model.Task{}, newValidationError("invalid task ID")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *taskService) CreateTask(ctx context.Context, req model.CreateTaskRequest) (model.Task, error) {
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = model.StatusPending
	}
	priority := strings.TrimSpace(req.Priority)
	if priority == "" {
		priority = model.PriorityMedium
	}

	task, err := normalizeAndValidateTask(model.Task{
		Title:       req.Title,
		Description: req.Description,
		Status:      status,
		Priority:    priority,
		DueDate:     req.DueDate,
	})
	if err != nil {
		return model.Task{}, err
	}

	return s.repo.Create(ctx, task)
}

func (s *taskService) UpdateTask(ctx context.Context, id int64, req model.UpdateTaskRequest) (model.Task, error) {
	if id <= 0 {
		return model.Task{}, newValidationError("invalid task ID")
	}

	priority := strings.TrimSpace(req.Priority)
	if priority == "" {
		priority = model.PriorityMedium
	}

	task, err := normalizeAndValidateTask(model.Task{
		ID:          id,
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
		Priority:    priority,
		DueDate:     req.DueDate,
	})
	if err != nil {
		return model.Task{}, err
	}

	return s.repo.Update(ctx, task)
}

func (s *taskService) PatchTask(ctx context.Context, id int64, req model.PatchTaskRequest) (model.Task, error) {
	if id <= 0 {
		return model.Task{}, newValidationError("invalid task ID")
	}

	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return model.Task{}, err
	}

	if req.Title != nil {
		existing.Title = *req.Title
	}
	if req.Description != nil {
		existing.Description = *req.Description
	}
	if req.Status != nil {
		existing.Status = *req.Status
	}
	if req.Priority != nil {
		existing.Priority = *req.Priority
	}
	if req.DueDate != nil {
		existing.DueDate = *req.DueDate
	}

	validated, err := normalizeAndValidateTask(existing)
	if err != nil {
		return model.Task{}, err
	}

	return s.repo.Update(ctx, validated)
}

func (s *taskService) DeleteTask(ctx context.Context, id int64) error {
	if id <= 0 {
		return newValidationError("invalid task ID")
	}
	return s.repo.Delete(ctx, id)
}

func normalizeAndValidateTask(task model.Task) (model.Task, error) {
	task.Title = strings.TrimSpace(task.Title)
	task.Description = strings.TrimSpace(task.Description)
	task.Status = strings.TrimSpace(task.Status)
	task.Priority = strings.TrimSpace(task.Priority)
	task.DueDate = strings.TrimSpace(task.DueDate)

	if task.Title == "" {
		return model.Task{}, newValidationError("title is required")
	}
	if utf8.RuneCountInString(task.Title) > maxTitleLength {
		return model.Task{}, newValidationError(fmt.Sprintf("title must be at most %d characters", maxTitleLength))
	}
	if !model.IsValidStatus(task.Status) {
		return model.Task{}, newValidationError("status must be pending, in_progress, or completed")
	}
	if !model.IsValidPriority(task.Priority) {
		return model.Task{}, newValidationError("priority must be low, medium, or high")
	}
	if task.DueDate != "" && !isValidDueDate(task.DueDate) {
		return model.Task{}, newValidationError("due_date must be YYYY-MM-DD or RFC3339")
	}

	return task, nil
}

func isValidDueDate(value string) bool {
	if _, err := time.Parse(time.DateOnly, value); err == nil {
		return true
	}
	if _, err := time.Parse(time.RFC3339, value); err == nil {
		return true
	}
	return false
}
