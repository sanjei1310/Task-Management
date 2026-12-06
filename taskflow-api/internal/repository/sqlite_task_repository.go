package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"taskflow-api/internal/model"
)

// SQLiteTaskRepository implements TaskRepository using database/sql and SQLite.
type SQLiteTaskRepository struct {
	db *sql.DB
}

// NewSQLiteTaskRepository returns a SQLite-backed TaskRepository.
func NewSQLiteTaskRepository(db *sql.DB) *SQLiteTaskRepository {
	return &SQLiteTaskRepository{db: db}
}

func (r *SQLiteTaskRepository) List(ctx context.Context, filter model.TaskFilter) ([]model.Task, error) {
	query := strings.Builder{}
	query.WriteString(`SELECT id, title, description, status, priority, due_date, created_at, updated_at FROM tasks`)

	var conditions []string
	var args []any

	if filter.Status != "" {
		conditions = append(conditions, `status = ?`)
		args = append(args, filter.Status)
	}
	if filter.Priority != "" {
		conditions = append(conditions, `priority = ?`)
		args = append(args, filter.Priority)
	}
	if filter.Search != "" {
		conditions = append(conditions, `(LOWER(title) LIKE ? OR LOWER(description) LIKE ?)`)
		pattern := "%" + strings.ToLower(filter.Search) + "%"
		args = append(args, pattern, pattern)
	}

	if len(conditions) > 0 {
		query.WriteString(` WHERE `)
		query.WriteString(strings.Join(conditions, ` AND `))
	}
	query.WriteString(` ORDER BY id ASC`)

	rows, err := r.db.QueryContext(ctx, query.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]model.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tasks: %w", err)
	}

	return tasks, nil
}

func (r *SQLiteTaskRepository) GetByID(ctx context.Context, id int64) (model.Task, error) {
	const query = `SELECT id, title, description, status, priority, due_date, created_at, updated_at FROM tasks WHERE id = ?`
	row := r.db.QueryRowContext(ctx, query, id)

	task, err := scanTask(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Task{}, model.ErrTaskNotFound
		}
		return model.Task{}, fmt.Errorf("get task %d: %w", id, err)
	}
	return task, nil
}

func (r *SQLiteTaskRepository) Create(ctx context.Context, task model.Task) (model.Task, error) {
	now := time.Now().UTC()
	const query = `
		INSERT INTO tasks (title, description, status, priority, due_date, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	res, err := r.db.ExecContext(ctx, query,
		task.Title,
		task.Description,
		task.Status,
		task.Priority,
		task.DueDate,
		now,
		now,
	)
	if err != nil {
		return model.Task{}, fmt.Errorf("insert task: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return model.Task{}, fmt.Errorf("last insert id: %w", err)
	}

	return r.GetByID(ctx, id)
}

func (r *SQLiteTaskRepository) Update(ctx context.Context, task model.Task) (model.Task, error) {
	now := time.Now().UTC()
	const query = `
		UPDATE tasks
		SET title = ?, description = ?, status = ?, priority = ?, due_date = ?, updated_at = ?
		WHERE id = ?`

	res, err := r.db.ExecContext(ctx, query,
		task.Title,
		task.Description,
		task.Status,
		task.Priority,
		task.DueDate,
		now,
		task.ID,
	)
	if err != nil {
		return model.Task{}, fmt.Errorf("update task %d: %w", task.ID, err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return model.Task{}, fmt.Errorf("rows affected on update %d: %w", task.ID, err)
	}
	if affected == 0 {
		return model.Task{}, model.ErrTaskNotFound
	}

	return r.GetByID(ctx, task.ID)
}

func (r *SQLiteTaskRepository) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM tasks WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete task %d: %w", id, err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected on delete %d: %w", id, err)
	}
	if affected == 0 {
		return model.ErrTaskNotFound
	}

	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanTask(s scanner) (model.Task, error) {
	var t model.Task
	err := s.Scan(
		&t.ID,
		&t.Title,
		&t.Description,
		&t.Status,
		&t.Priority,
		&t.DueDate,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		return model.Task{}, err
	}
	t.CreatedAt = t.CreatedAt.UTC()
	t.UpdatedAt = t.UpdatedAt.UTC()
	return t, nil
}
