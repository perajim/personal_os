package domain

import (
	"time"

	"github.com/google/uuid"
)

// TaskStatus representa el estado de una tarea
type TaskStatus string

const (
	TaskStatusTodo       TaskStatus = "todo"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusWaiting    TaskStatus = "waiting"
	TaskStatusDone       TaskStatus = "done"
	TaskStatusCancelled  TaskStatus = "cancelled"
)

// TaskPriority representa la prioridad de una tarea
type TaskPriority string

const (
	TaskPriorityLow    TaskPriority = "low"
	TaskPriorityMedium TaskPriority = "medium"
	TaskPriorityHigh   TaskPriority = "high"
	TaskPriorityUrgent TaskPriority = "urgent"
)

// Task representa una tarea en el sistema
type Task struct {
	ID               uuid.UUID               `json:"id" db:"id"`
	UserID           uuid.UUID               `json:"user_id" db:"user_id"`
	ProjectID        *uuid.UUID              `json:"project_id,omitempty" db:"project_id"`
	PageID           *uuid.UUID              `json:"page_id,omitempty" db:"page_id"`
	ParentTaskID     *uuid.UUID              `json:"parent_task_id,omitempty" db:"parent_task_id"`
	Title            string                  `json:"title" db:"title"`
	Description      *string                 `json:"description,omitempty" db:"description"`
	Status           TaskStatus              `json:"status" db:"status"`
	Priority         TaskPriority            `json:"priority" db:"priority"`
	DueDate          *time.Time              `json:"due_date,omitempty" db:"due_date"`
	DueTime          *time.Time              `json:"due_time,omitempty" db:"due_time"`
	EstimatedTime    *int                    `json:"estimated_time,omitempty" db:"estimated_time"`
	ActualTime       *int                    `json:"actual_time,omitempty" db:"actual_time"`
	Tags             []string                `json:"tags" db:"tags"`
	IsRecurring      bool                    `json:"is_recurring" db:"is_recurring"`
	RecurrencePattern map[string]interface{} `json:"recurrence_pattern,omitempty" db:"recurrence_pattern"`
	CreatedAt        time.Time               `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time               `json:"updated_at" db:"updated_at"`
}

// NewTask crea una nueva instancia de Task
func NewTask(userID uuid.UUID, title string) *Task {
	return &Task{
		ID:        uuid.New(),
		UserID:    userID,
		Title:     title,
		Status:    TaskStatusTodo,
		Priority:  TaskPriorityMedium,
		Tags:      []string{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// Validate valida los campos de la tarea
func (t *Task) Validate() error {
	if t.Title == "" {
		return ErrInvalidTitle
	}
	if t.UserID == uuid.Nil {
		return ErrInvalidUserID
	}
	return nil
}

// UpdateStatus actualiza el estado de la tarea
func (t *Task) UpdateStatus(status TaskStatus) {
	t.Status = status
	t.UpdatedAt = time.Now()
	
	if status == TaskStatusDone && t.EstimatedTime != nil && t.ActualTime == nil {
		t.ActualTime = t.EstimatedTime
	}
}

// MarkAsDone marca la tarea como completada
func (t *Task) MarkAsDone() {
	t.UpdateStatus(TaskStatusDone)
}

// IsOverdue verifica si la tarea está vencida
func (t *Task) IsOverdue() bool {
	if t.DueDate == nil || t.Status == TaskStatusDone {
		return false
	}
	return t.DueDate.Before(time.Now())
}
