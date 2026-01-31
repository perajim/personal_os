package domain

import (
	"time"

	"github.com/google/uuid"
)

// ProjectStatus representa el estado de un proyecto
type ProjectStatus string

const (
	ProjectStatusPlanning  ProjectStatus = "planning"
	ProjectStatusActive    ProjectStatus = "active"
	ProjectStatusOnHold    ProjectStatus = "on_hold"
	ProjectStatusCompleted ProjectStatus = "completed"
	ProjectStatusCancelled ProjectStatus = "cancelled"
)

// Priority representa la prioridad (compartida con tareas)
type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
	PriorityUrgent Priority = "urgent"
)

// Project representa un proyecto
type Project struct {
	ID                 uuid.UUID     `json:"id" db:"id"`
	UserID             uuid.UUID     `json:"user_id" db:"user_id"`
	WorkspaceID        *uuid.UUID    `json:"workspace_id,omitempty" db:"workspace_id"`
	ClientID           *uuid.UUID    `json:"client_id,omitempty" db:"client_id"`
	Name               string        `json:"name" db:"name"`
	Description        *string       `json:"description,omitempty" db:"description"`
	Status             ProjectStatus `json:"status" db:"status"`
	Priority           Priority      `json:"priority" db:"priority"`
	StartDate          *time.Time    `json:"start_date,omitempty" db:"start_date"`
	DueDate            *time.Time    `json:"due_date,omitempty" db:"due_date"`
	CompletionDate     *time.Time    `json:"completion_date,omitempty" db:"completion_date"`
	ProgressPercentage int           `json:"progress_percentage" db:"progress_percentage"`
	Tags               []string      `json:"tags" db:"tags"`
	CreatedAt          time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time     `json:"updated_at" db:"updated_at"`
}

// NewProject crea una nueva instancia de Project
func NewProject(userID uuid.UUID, name string) *Project {
	return &Project{
		ID:                 uuid.New(),
		UserID:             userID,
		Name:               name,
		Status:             ProjectStatusPlanning,
		Priority:           PriorityMedium,
		ProgressPercentage: 0,
		Tags:               []string{},
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}
}

// Validate valida los campos del proyecto
func (p *Project) Validate() error {
	if p.Name == "" {
		return ErrInvalidProject
	}
	if p.UserID == uuid.Nil {
		return ErrInvalidUserID
	}
	if p.ProgressPercentage < 0 || p.ProgressPercentage > 100 {
		return ErrInvalidProject
	}
	return nil
}

// UpdateProgress actualiza el progreso del proyecto
func (p *Project) UpdateProgress(percentage int) error {
	if percentage < 0 || percentage > 100 {
		return ErrInvalidProject
	}
	p.ProgressPercentage = percentage
	p.UpdatedAt = time.Now()
	
	if percentage == 100 && p.Status != ProjectStatusCompleted {
		p.Complete()
	}
	return nil
}

// Complete marca el proyecto como completado
func (p *Project) Complete() {
	p.Status = ProjectStatusCompleted
	now := time.Now()
	p.CompletionDate = &now
	p.ProgressPercentage = 100
	p.UpdatedAt = now
}

// IsOverdue verifica si el proyecto está vencido
func (p *Project) IsOverdue() bool {
	if p.DueDate == nil || p.Status == ProjectStatusCompleted {
		return false
	}
	return p.DueDate.Before(time.Now())
}
