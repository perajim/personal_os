package postgresql

import (
	"context"
	"database/sql"
	"fmt"


	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/tuusuario/segundo-cerebro/internal/core/domain"
	"github.com/tuusuario/segundo-cerebro/internal/core/ports"
)

type taskRepository struct {
	db *sqlx.DB
}

// NewTaskRepository crea una nueva instancia del repositorio de tareas
func NewTaskRepository(db *sqlx.DB) ports.TaskRepository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Create(ctx context.Context, task *domain.Task) error {
	query := `
		INSERT INTO tasks (
			id, user_id, project_id, page_id, parent_task_id,
			title, description, status, priority, due_date,
			due_time, estimated_time, actual_time, tags,
			is_recurring, recurrence_pattern, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
			$11, $12, $13, $14, $15, $16, $17, $18
		)
	`

	_, err := r.db.ExecContext(ctx, query,
		task.ID, task.UserID, task.ProjectID, task.PageID, task.ParentTaskID,
		task.Title, task.Description, task.Status, task.Priority, task.DueDate,
		task.DueTime, task.EstimatedTime, task.ActualTime, pq.Array(task.Tags),
		task.IsRecurring, task.RecurrencePattern, task.CreatedAt, task.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("error creating task: %w", err)
	}

	return nil
}

func (r *taskRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	var task domain.Task
	query := `
		SELECT 
			id, user_id, project_id, page_id, parent_task_id,
			title, description, status, priority, due_date,
			due_time, estimated_time, actual_time, tags,
			is_recurring, recurrence_pattern, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	err := r.db.GetContext(ctx, &task, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrTaskNotFound
		}
		return nil, fmt.Errorf("error getting task: %w", err)
	}

	return &task, nil
}

func (r *taskRepository) GetByUserID(ctx context.Context, userID uuid.UUID, filters ports.TaskFilters) ([]*domain.Task, error) {
	var tasks []*domain.Task
	
	query := `
		SELECT 
			id, user_id, project_id, page_id, parent_task_id,
			title, description, status, priority, due_date,
			due_time, estimated_time, actual_time, tags,
			is_recurring, recurrence_pattern, created_at, updated_at
		FROM tasks
		WHERE user_id = $1
	`

	args := []interface{}{userID}
	argCount := 1

	// Apply filters
	if filters.Status != nil {
		argCount++
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, *filters.Status)
	}

	if filters.Priority != nil {
		argCount++
		query += fmt.Sprintf(" AND priority = $%d", argCount)
		args = append(args, *filters.Priority)
	}

	if filters.ProjectID != nil {
		argCount++
		query += fmt.Sprintf(" AND project_id = $%d", argCount)
		args = append(args, *filters.ProjectID)
	}

	if filters.DueBefore != nil {
		argCount++
		query += fmt.Sprintf(" AND due_date < $%d", argCount)
		args = append(args, *filters.DueBefore)
	}

	if filters.DueAfter != nil {
		argCount++
		query += fmt.Sprintf(" AND due_date > $%d", argCount)
		args = append(args, *filters.DueAfter)
	}

	if len(filters.Tags) > 0 {
		argCount++
		query += fmt.Sprintf(" AND tags && $%d", argCount)
		args = append(args, pq.Array(filters.Tags))
	}

	query += " ORDER BY created_at DESC"

	err := r.db.SelectContext(ctx, &tasks, query, args...)
	if err != nil {
		return nil, fmt.Errorf("error getting tasks by user: %w", err)
	}

	return tasks, nil
}

func (r *taskRepository) GetByProjectID(ctx context.Context, projectID uuid.UUID) ([]*domain.Task, error) {
	var tasks []*domain.Task
	query := `
		SELECT 
			id, user_id, project_id, page_id, parent_task_id,
			title, description, status, priority, due_date,
			due_time, estimated_time, actual_time, tags,
			is_recurring, recurrence_pattern, created_at, updated_at
		FROM tasks
		WHERE project_id = $1
		ORDER BY created_at DESC
	`

	err := r.db.SelectContext(ctx, &tasks, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("error getting tasks by project: %w", err)
	}

	return tasks, nil
}

func (r *taskRepository) Update(ctx context.Context, task *domain.Task) error {
	query := `
		UPDATE tasks SET
			project_id = $2,
			page_id = $3,
			parent_task_id = $4,
			title = $5,
			description = $6,
			status = $7,
			priority = $8,
			due_date = $9,
			due_time = $10,
			estimated_time = $11,
			actual_time = $12,
			tags = $13,
			is_recurring = $14,
			recurrence_pattern = $15,
			updated_at = $16
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query,
		task.ID, task.ProjectID, task.PageID, task.ParentTaskID,
		task.Title, task.Description, task.Status, task.Priority, task.DueDate,
		task.DueTime, task.EstimatedTime, task.ActualTime, pq.Array(task.Tags),
		task.IsRecurring, task.RecurrencePattern, task.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("error updating task: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}

	if rows == 0 {
		return domain.ErrTaskNotFound
	}

	return nil
}

func (r *taskRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := "DELETE FROM tasks WHERE id = $1"
	
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("error deleting task: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}

	if rows == 0 {
		return domain.ErrTaskNotFound
	}

	return nil
}

func (r *taskRepository) List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*domain.Task, error) {
	var tasks []*domain.Task
	query := `
		SELECT 
			id, user_id, project_id, page_id, parent_task_id,
			title, description, status, priority, due_date,
			due_time, estimated_time, actual_time, tags,
			is_recurring, recurrence_pattern, created_at, updated_at
		FROM tasks
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	err := r.db.SelectContext(ctx, &tasks, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("error listing tasks: %w", err)
	}

	return tasks, nil
}

func (r *taskRepository) CountByStatus(ctx context.Context, userID uuid.UUID, status domain.TaskStatus) (int, error) {
	var count int
	query := "SELECT COUNT(*) FROM tasks WHERE user_id = $1 AND status = $2"
	
	err := r.db.GetContext(ctx, &count, query, userID, status)
	if err != nil {
		return 0, fmt.Errorf("error counting tasks: %w", err)
	}

	return count, nil
}
