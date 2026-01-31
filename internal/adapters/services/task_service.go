package services

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/tuusuario/segundo-cerebro/internal/core/domain"
	"github.com/tuusuario/segundo-cerebro/internal/core/ports"
)

type taskService struct {
	taskRepo ports.TaskRepository
}

// NewTaskService crea una nueva instancia del servicio de tareas
func NewTaskService(taskRepo ports.TaskRepository) ports.TaskService {
	return &taskService{
		taskRepo: taskRepo,
	}
}

func (s *taskService) CreateTask(ctx context.Context, task *domain.Task) error {
	if err := task.Validate(); err != nil {
		return err
	}

	return s.taskRepo.Create(ctx, task)
}

func (s *taskService) GetTask(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	return s.taskRepo.GetByID(ctx, id)
}

func (s *taskService) GetUserTasks(ctx context.Context, userID uuid.UUID, filters ports.TaskFilters) ([]*domain.Task, error) {
	return s.taskRepo.GetByUserID(ctx, userID, filters)
}

func (s *taskService) GetProjectTasks(ctx context.Context, projectID uuid.UUID) ([]*domain.Task, error) {
	return s.taskRepo.GetByProjectID(ctx, projectID)
}

func (s *taskService) UpdateTask(ctx context.Context, task *domain.Task) error {
	if err := task.Validate(); err != nil {
		return err
	}

	task.UpdatedAt = time.Now()
	return s.taskRepo.Update(ctx, task)
}

func (s *taskService) UpdateTaskStatus(ctx context.Context, taskID uuid.UUID, status domain.TaskStatus) error {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return err
	}

	task.UpdateStatus(status)
	return s.taskRepo.Update(ctx, task)
}

func (s *taskService) DeleteTask(ctx context.Context, id uuid.UUID) error {
	return s.taskRepo.Delete(ctx, id)
}

func (s *taskService) GetTaskStats(ctx context.Context, userID uuid.UUID) (*ports.TaskStats, error) {
	stats := &ports.TaskStats{}

	// Count tasks by status
	todoCount, err := s.taskRepo.CountByStatus(ctx, userID, domain.TaskStatusTodo)
	if err != nil {
		return nil, err
	}
	stats.Todo = todoCount

	inProgressCount, err := s.taskRepo.CountByStatus(ctx, userID, domain.TaskStatusInProgress)
	if err != nil {
		return nil, err
	}
	stats.InProgress = inProgressCount

	doneCount, err := s.taskRepo.CountByStatus(ctx, userID, domain.TaskStatusDone)
	if err != nil {
		return nil, err
	}
	stats.Done = doneCount

	stats.Total = stats.Todo + stats.InProgress + stats.Done

	// Count overdue tasks
	now := time.Now().Format("2006-01-02")
	filters := ports.TaskFilters{
		DueBefore: &now,
	}
	
	overdueTasks, err := s.taskRepo.GetByUserID(ctx, userID, filters)
	if err != nil {
		return nil, err
	}
	
	// Count only non-completed overdue tasks
	overdueCount := 0
	for _, task := range overdueTasks {
		if task.Status != domain.TaskStatusDone && task.Status != domain.TaskStatusCancelled {
			overdueCount++
		}
	}
	stats.Overdue = overdueCount

	return stats, nil
}
