package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"taskflow-api/internal/database"
	"taskflow-api/internal/model"
	"taskflow-api/internal/repository"
	"taskflow-api/internal/service"
	"taskflow-api/migrations"
)

func newTestService(t *testing.T) service.TaskService {
	t.Helper()

	db, err := database.OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := database.RunMigrations(context.Background(), db, migrations.FS); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	repo := repository.NewSQLiteTaskRepository(db)
	return service.NewTaskService(repo)
}

func TestTaskService_CreateDefaultsAndTrimming(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, err := svc.CreateTask(ctx, model.CreateTaskRequest{
		Title:       "  Write Go tests  ",
		Description: "  Cover service validation  ",
		DueDate:     "2026-12-31",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if created.ID <= 0 {
		t.Fatalf("expected positive ID, got %d", created.ID)
	}
	if created.Title != "Write Go tests" {
		t.Fatalf("expected trimmed title, got %q", created.Title)
	}
	if created.Description != "Cover service validation" {
		t.Fatalf("expected trimmed description, got %q", created.Description)
	}
	if created.Status != model.StatusPending {
		t.Fatalf("expected default status %q, got %q", model.StatusPending, created.Status)
	}
	if created.Priority != model.PriorityMedium {
		t.Fatalf("expected default priority %q, got %q", model.PriorityMedium, created.Priority)
	}
	if created.DueDate != "2026-12-31" {
		t.Fatalf("expected due_date 2026-12-31, got %q", created.DueDate)
	}
}

func TestTaskService_ValidationErrors(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	cases := []struct {
		name string
		req  model.CreateTaskRequest
	}{
		{
			name: "empty title",
			req:  model.CreateTaskRequest{Title: "   "},
		},
		{
			name: "title too long",
			req:  model.CreateTaskRequest{Title: strings.Repeat("a", 201)},
		},
		{
			name: "invalid status",
			req:  model.CreateTaskRequest{Title: "Task", Status: "archived"},
		},
		{
			name: "invalid priority",
			req:  model.CreateTaskRequest{Title: "Task", Priority: "urgent"},
		},
		{
			name: "invalid due date",
			req:  model.CreateTaskRequest{Title: "Task", DueDate: "12/31/2026"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.CreateTask(ctx, tc.req)
			if !errors.Is(err, model.ErrInvalidInput) {
				t.Fatalf("expected ErrInvalidInput, got %v", err)
			}
		})
	}
}

func TestTaskService_PatchAndDelete(t *testing.T) {
	svc := newTestService(t)
	ctx := context.Background()

	created, err := svc.CreateTask(ctx, model.CreateTaskRequest{
		Title:    "Initial task",
		Priority: model.PriorityLow,
	})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}

	newStatus := model.StatusCompleted
	newPriority := model.PriorityHigh
	patched, err := svc.PatchTask(ctx, created.ID, model.PatchTaskRequest{
		Status:   &newStatus,
		Priority: &newPriority,
	})
	if err != nil {
		t.Fatalf("patch failed: %v", err)
	}

	if patched.Title != "Initial task" {
		t.Fatalf("expected title to remain unchanged, got %q", patched.Title)
	}
	if patched.Status != model.StatusCompleted || patched.Priority != model.PriorityHigh {
		t.Fatalf("unexpected patched state: %+v", patched)
	}

	if err := svc.DeleteTask(ctx, created.ID); err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	_, err = svc.GetTaskByID(ctx, created.ID)
	if !errors.Is(err, model.ErrTaskNotFound) {
		t.Fatalf("expected ErrTaskNotFound after delete, got %v", err)
	}
}
