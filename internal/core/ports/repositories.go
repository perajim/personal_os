package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/tuusuario/segundo-cerebro/internal/core/domain"
)

// UserRepository define las operaciones para usuarios
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]*domain.User, error)
}

// TaskRepository define las operaciones para tareas
type TaskRepository interface {
	Create(ctx context.Context, task *domain.Task) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error)
	GetByUserID(ctx context.Context, userID uuid.UUID, filters TaskFilters) ([]*domain.Task, error)
	GetByProjectID(ctx context.Context, projectID uuid.UUID) ([]*domain.Task, error)
	Update(ctx context.Context, task *domain.Task) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*domain.Task, error)
	CountByStatus(ctx context.Context, userID uuid.UUID, status domain.TaskStatus) (int, error)
}

// TaskFilters define los filtros para búsqueda de tareas
type TaskFilters struct {
	Status    *domain.TaskStatus
	Priority  *domain.TaskPriority
	ProjectID *uuid.UUID
	DueBefore *string
	DueAfter  *string
	Tags      []string
}

// ProjectRepository define las operaciones para proyectos
type ProjectRepository interface {
	Create(ctx context.Context, project *domain.Project) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Project, error)
	Update(ctx context.Context, project *domain.Project) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*domain.Project, error)
	GetWithStats(ctx context.Context, id uuid.UUID) (*ProjectWithStats, error)
}

// ProjectWithStats incluye estadísticas del proyecto
type ProjectWithStats struct {
	*domain.Project
	TotalTasks      int `json:"total_tasks"`
	CompletedTasks  int `json:"completed_tasks"`
	InProgressTasks int `json:"in_progress_tasks"`
	PendingTasks    int `json:"pending_tasks"`
}

// WorkspaceRepository define las operaciones para workspaces
type WorkspaceRepository interface {
	Create(ctx context.Context, workspace *domain.Workspace) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Workspace, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Workspace, error)
	Update(ctx context.Context, workspace *domain.Workspace) error
	Delete(ctx context.Context, id uuid.UUID) error
	Archive(ctx context.Context, id uuid.UUID) error
	Unarchive(ctx context.Context, id uuid.UUID) error
	UpdatePositions(ctx context.Context, userID uuid.UUID, positions map[uuid.UUID]int) error
}

// TransactionRepository define las operaciones para transacciones
type TransactionRepository interface {
	Create(ctx context.Context, transaction *domain.Transaction) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error)
	GetByUserID(ctx context.Context, userID uuid.UUID, filters TransactionFilters) ([]*domain.Transaction, error)
	GetByAccountID(ctx context.Context, accountID uuid.UUID) ([]*domain.Transaction, error)
	Update(ctx context.Context, transaction *domain.Transaction) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*domain.Transaction, error)
	GetSummary(ctx context.Context, userID uuid.UUID, startDate, endDate string) (*TransactionSummary, error)
}

// TransactionFilters define los filtros para búsqueda de transacciones
type TransactionFilters struct {
	Type       *domain.TransactionType
	CategoryID *uuid.UUID
	AccountID  *uuid.UUID
	StartDate  *string
	EndDate    *string
	MinAmount  *float64
	MaxAmount  *float64
}

// TransactionSummary representa un resumen de transacciones
type TransactionSummary struct {
	TotalIncome   float64 `json:"total_income"`
	TotalExpenses float64 `json:"total_expenses"`
	NetAmount     float64 `json:"net_amount"`
	Transactions  int     `json:"transactions"`
}

// NoteRepository define las operaciones para notas
type NoteRepository interface {
	Create(ctx context.Context, note *Note) error
	GetByID(ctx context.Context, id uuid.UUID) (*Note, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]*Note, error)
	Update(ctx context.Context, note *Note) error
	Delete(ctx context.Context, id uuid.UUID) error
	Search(ctx context.Context, userID uuid.UUID, query string) ([]*Note, error)
	GetByTags(ctx context.Context, userID uuid.UUID, tags []string) ([]*Note, error)
}

// GoalRepository define las operaciones para metas
type GoalRepository interface {
	Create(ctx context.Context, goal *Goal) error
	GetByID(ctx context.Context, id uuid.UUID) (*Goal, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]*Goal, error)
	Update(ctx context.Context, goal *Goal) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetWithMilestones(ctx context.Context, id uuid.UUID) (*GoalWithMilestones, error)
}

// GoalWithMilestones incluye los hitos de una meta
type GoalWithMilestones struct {
	*Goal
	Milestones []*GoalMilestone `json:"milestones"`
}

// Note representa una nota (simplificada)
type Note struct {
	ID          uuid.UUID              `json:"id"`
	UserID      uuid.UUID              `json:"user_id"`
	Title       string                 `json:"title"`
	Content     map[string]interface{} `json:"content"`
	Tags        []string               `json:"tags"`
	IsFavorite  bool                   `json:"is_favorite"`
	CreatedAt   string                 `json:"created_at"`
	UpdatedAt   string                 `json:"updated_at"`
}

// Goal representa una meta (simplificada)
type Goal struct {
	ID                 uuid.UUID `json:"id"`
	UserID             uuid.UUID `json:"user_id"`
	Title              string    `json:"title"`
	Status             string    `json:"status"`
	ProgressPercentage int       `json:"progress_percentage"`
	Deadline           *string   `json:"deadline,omitempty"`
}

// GoalMilestone representa un hito de meta
type GoalMilestone struct {
	ID          uuid.UUID `json:"id"`
	GoalID      uuid.UUID `json:"goal_id"`
	Title       string    `json:"title"`
	IsCompleted bool      `json:"is_completed"`
	TargetDate  *string   `json:"target_date,omitempty"`
}
