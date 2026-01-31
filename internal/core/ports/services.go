package ports

import (
	"context"

	"github.com/google/uuid"
	"github.com/tuusuario/segundo-cerebro/internal/core/domain"
)

// UserService define las operaciones de negocio para usuarios
type UserService interface {
	CreateUser(ctx context.Context, email, name string) (*domain.User, error)
	GetUser(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	UpdateUser(ctx context.Context, user *domain.User) error
	DeleteUser(ctx context.Context, id uuid.UUID) error
	UpdateSettings(ctx context.Context, userID uuid.UUID, settings map[string]interface{}) error
}

// TaskService define las operaciones de negocio para tareas
type TaskService interface {
	CreateTask(ctx context.Context, task *domain.Task) error
	GetTask(ctx context.Context, id uuid.UUID) (*domain.Task, error)
	GetUserTasks(ctx context.Context, userID uuid.UUID, filters TaskFilters) ([]*domain.Task, error)
	GetProjectTasks(ctx context.Context, projectID uuid.UUID) ([]*domain.Task, error)
	UpdateTask(ctx context.Context, task *domain.Task) error
	UpdateTaskStatus(ctx context.Context, taskID uuid.UUID, status domain.TaskStatus) error
	DeleteTask(ctx context.Context, id uuid.UUID) error
	GetTaskStats(ctx context.Context, userID uuid.UUID) (*TaskStats, error)
}

// TaskStats representa estadísticas de tareas
type TaskStats struct {
	Total       int `json:"total"`
	Todo        int `json:"todo"`
	InProgress  int `json:"in_progress"`
	Done        int `json:"done"`
	Overdue     int `json:"overdue"`
}

// ProjectService define las operaciones de negocio para proyectos
type ProjectService interface {
	CreateProject(ctx context.Context, project *domain.Project) error
	GetProject(ctx context.Context, id uuid.UUID) (*domain.Project, error)
	GetProjectWithStats(ctx context.Context, id uuid.UUID) (*ProjectWithStats, error)
	GetUserProjects(ctx context.Context, userID uuid.UUID) ([]*domain.Project, error)
	UpdateProject(ctx context.Context, project *domain.Project) error
	UpdateProjectProgress(ctx context.Context, projectID uuid.UUID, percentage int) error
	CompleteProject(ctx context.Context, projectID uuid.UUID) error
	DeleteProject(ctx context.Context, id uuid.UUID) error
}

// WorkspaceService define las operaciones de negocio para workspaces
type WorkspaceService interface {
	CreateWorkspace(ctx context.Context, workspace *domain.Workspace) error
	GetWorkspace(ctx context.Context, id uuid.UUID) (*domain.Workspace, error)
	GetUserWorkspaces(ctx context.Context, userID uuid.UUID) ([]*domain.Workspace, error)
	UpdateWorkspace(ctx context.Context, workspace *domain.Workspace) error
	ArchiveWorkspace(ctx context.Context, id uuid.UUID) error
	UnarchiveWorkspace(ctx context.Context, id uuid.UUID) error
	ReorderWorkspaces(ctx context.Context, userID uuid.UUID, positions map[uuid.UUID]int) error
	DeleteWorkspace(ctx context.Context, id uuid.UUID) error
}

// TransactionService define las operaciones de negocio para transacciones
type TransactionService interface {
	CreateTransaction(ctx context.Context, transaction *domain.Transaction) error
	GetTransaction(ctx context.Context, id uuid.UUID) (*domain.Transaction, error)
	GetUserTransactions(ctx context.Context, userID uuid.UUID, filters TransactionFilters) ([]*domain.Transaction, error)
	GetAccountTransactions(ctx context.Context, accountID uuid.UUID) ([]*domain.Transaction, error)
	UpdateTransaction(ctx context.Context, transaction *domain.Transaction) error
	DeleteTransaction(ctx context.Context, id uuid.UUID) error
	GetMonthlySummary(ctx context.Context, userID uuid.UUID, year, month int) (*TransactionSummary, error)
	GetYearlySummary(ctx context.Context, userID uuid.UUID, year int) (*TransactionSummary, error)
}

// AuthService define las operaciones de autenticación
type AuthService interface {
	Register(ctx context.Context, email, password, name string) (*AuthResponse, error)
	Login(ctx context.Context, email, password string) (*AuthResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*AuthResponse, error)
	Logout(ctx context.Context, userID uuid.UUID) error
	ValidateToken(ctx context.Context, token string) (*TokenClaims, error)
}

// AuthResponse representa la respuesta de autenticación
type AuthResponse struct {
	User         *domain.User `json:"user"`
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	ExpiresIn    int64        `json:"expires_in"`
}

// TokenClaims representa los claims del JWT
type TokenClaims struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
	Exp    int64     `json:"exp"`
}

// CacheService define las operaciones de caché
type CacheService interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value interface{}, expiration int) error
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) (bool, error)
}

// FileService define las operaciones para archivos
type FileService interface {
	Upload(ctx context.Context, userID uuid.UUID, filename string, data []byte) (string, error)
	Delete(ctx context.Context, userID uuid.UUID, filename string) error
	GetURL(ctx context.Context, filename string) (string, error)
}
