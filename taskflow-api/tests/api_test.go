package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"

	"taskflow-api/internal/database"
	"taskflow-api/internal/handler"
	"taskflow-api/internal/model"
	"taskflow-api/internal/repository"
	"taskflow-api/internal/service"
	"taskflow-api/migrations"
)

func setupTestRouter(t *testing.T, dbPath string) http.Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := database.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := database.RunMigrations(context.Background(), db, migrations.FS); err != nil {
		t.Fatalf("run migrations: %v", err)
	}

	repo := repository.NewSQLiteTaskRepository(db)
	svc := service.NewTaskService(repo)
	h := handler.NewTaskHandler(svc, db)
	return handler.NewRouter(h, "*")
}

func doRequest(t *testing.T, router http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()

	var buf bytes.Buffer
	if body != nil {
		if raw, ok := body.(string); ok {
			buf.WriteString(raw)
		} else if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode request body: %v", err)
		}
	}

	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestHealthAndMiddlewareHeaders(t *testing.T) {
	router := setupTestRouter(t, ":memory:")

	rec := doRequest(t, router, http.MethodGet, "/api/v1/health", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-Request-ID") == "" {
		t.Fatalf("expected X-Request-ID header to be set")
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("expected CORS header to be *, got %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}

	var payload map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if payload["status"] != "healthy" || payload["database"] != "ok" {
		t.Fatalf("unexpected health payload: %+v", payload)
	}

	preflight := doRequest(t, router, http.MethodOptions, "/api/v1/tasks", nil)
	if preflight.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on OPTIONS preflight, got %d", preflight.Code)
	}
}

func TestTaskCRUDLifecycleAndFiltering(t *testing.T) {
	router := setupTestRouter(t, ":memory:")

	// Empty list should serialize as [] rather than null.
	rec := doRequest(t, router, http.MethodGet, "/api/v1/tasks", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if bytes.TrimSpace(rec.Body.Bytes()) == nil || string(bytes.TrimSpace(rec.Body.Bytes())) != "[]" {
		t.Fatalf("expected empty JSON array [], got %s", rec.Body.String())
	}

	// Create first task.
	rec = doRequest(t, router, http.MethodPost, "/api/v1/tasks", map[string]any{
		"title":       "Build REST API",
		"description": "Implement CRUD endpoints with SQLite",
		"priority":    "high",
		"due_date":    "2026-12-20",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	var first model.Task
	if err := json.Unmarshal(rec.Body.Bytes(), &first); err != nil {
		t.Fatalf("decode created task: %v", err)
	}
	if first.ID != 1 || first.Status != "pending" || first.Priority != "high" {
		t.Fatalf("unexpected created task: %+v", first)
	}

	// Create second task.
	rec = doRequest(t, router, http.MethodPost, "/api/v1/tasks", map[string]any{
		"title":       "Write GitHub Actions CI",
		"description": "Automate go test and build",
		"status":      "in_progress",
		"priority":    "medium",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}

	// Filter by status and search.
	rec = doRequest(t, router, http.MethodGet, "/api/v1/tasks?status=in_progress&search=github", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var filtered []model.Task
	if err := json.Unmarshal(rec.Body.Bytes(), &filtered); err != nil {
		t.Fatalf("decode filtered tasks: %v", err)
	}
	if len(filtered) != 1 || filtered[0].Title != "Write GitHub Actions CI" {
		t.Fatalf("unexpected filtered tasks: %+v", filtered)
	}

	// Get by ID.
	rec = doRequest(t, router, http.MethodGet, fmt.Sprintf("/api/v1/tasks/%d", first.ID), nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	// Update via PUT.
	rec = doRequest(t, router, http.MethodPut, fmt.Sprintf("/api/v1/tasks/%d", first.ID), map[string]any{
		"title":       "Build REST API v1",
		"description": "Completed persistence layer",
		"status":      "completed",
		"priority":    "high",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on PUT, got %d (%s)", rec.Code, rec.Body.String())
	}
	var updated model.Task
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode updated task: %v", err)
	}
	if updated.Status != "completed" || updated.Title != "Build REST API v1" {
		t.Fatalf("unexpected updated task: %+v", updated)
	}

	// Partial update via PATCH.
	rec = doRequest(t, router, http.MethodPatch, fmt.Sprintf("/api/v1/tasks/%d", first.ID), map[string]any{
		"priority": "low",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on PATCH, got %d (%s)", rec.Code, rec.Body.String())
	}
	var patched model.Task
	if err := json.Unmarshal(rec.Body.Bytes(), &patched); err != nil {
		t.Fatalf("decode patched task: %v", err)
	}
	if patched.Priority != "low" || patched.Status != "completed" {
		t.Fatalf("unexpected patched task: %+v", patched)
	}

	// Delete task.
	rec = doRequest(t, router, http.MethodDelete, fmt.Sprintf("/api/v1/tasks/%d", first.ID), nil)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on DELETE, got %d", rec.Code)
	}

	// Confirm deleted.
	rec = doRequest(t, router, http.MethodGet, fmt.Sprintf("/api/v1/tasks/%d", first.ID), nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %d", rec.Code)
	}
}

func TestTaskAPI_ErrorResponses(t *testing.T) {
	router := setupTestRouter(t, ":memory:")

	cases := []struct {
		name   string
		method string
		path   string
		body   any
		want   int
	}{
		{"invalid JSON", http.MethodPost, "/api/v1/tasks", "{bad json", http.StatusBadRequest},
		{"missing title", http.MethodPost, "/api/v1/tasks", map[string]any{"description": "no title"}, http.StatusBadRequest},
		{"invalid filter status", http.MethodGet, "/api/v1/tasks?status=unknown", nil, http.StatusBadRequest},
		{"invalid ID string", http.MethodGet, "/api/v1/tasks/abc", nil, http.StatusBadRequest},
		{"invalid ID zero", http.MethodDelete, "/api/v1/tasks/0", nil, http.StatusBadRequest},
		{"not found on GET", http.MethodGet, "/api/v1/tasks/999", nil, http.StatusNotFound},
		{"not found on PUT", http.MethodPut, "/api/v1/tasks/999", map[string]any{"title": "T", "status": "pending"}, http.StatusNotFound},
		{"not found on PATCH", http.MethodPatch, "/api/v1/tasks/999", map[string]any{"status": "completed"}, http.StatusNotFound},
		{"not found on DELETE", http.MethodDelete, "/api/v1/tasks/999", nil, http.StatusNotFound},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := doRequest(t, router, tc.method, tc.path, tc.body)
			if rec.Code != tc.want {
				t.Fatalf("expected %d, got %d (%s)", tc.want, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestSQLitePersistenceAcrossRestarts(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "persist.db")

	router1 := setupTestRouter(t, dbPath)
	rec := doRequest(t, router1, http.MethodPost, "/api/v1/tasks", map[string]any{
		"title": "Survive restart",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}

	router2 := setupTestRouter(t, dbPath)
	rec = doRequest(t, router2, http.MethodGet, "/api/v1/tasks", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var tasks []model.Task
	if err := json.Unmarshal(rec.Body.Bytes(), &tasks); err != nil {
		t.Fatalf("decode tasks: %v", err)
	}
	if len(tasks) != 1 || tasks[0].Title != "Survive restart" {
		t.Fatalf("expected persisted task, got %+v", tasks)
	}
}
