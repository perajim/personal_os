package domain

import (
	"time"

	"github.com/google/uuid"
)

// Workspace representa un espacio de trabajo
type Workspace struct {
	ID          uuid.UUID `json:"id" db:"id"`
	UserID      uuid.UUID `json:"user_id" db:"user_id"`
	Name        string    `json:"name" db:"name"`
	Description *string   `json:"description,omitempty" db:"description"`
	Icon        *string   `json:"icon,omitempty" db:"icon"`
	Color       *string   `json:"color,omitempty" db:"color"`
	Position    int       `json:"position" db:"position"`
	IsArchived  bool      `json:"is_archived" db:"is_archived"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// NewWorkspace crea una nueva instancia de Workspace
func NewWorkspace(userID uuid.UUID, name string) *Workspace {
	return &Workspace{
		ID:         uuid.New(),
		UserID:     userID,
		Name:       name,
		Position:   0,
		IsArchived: false,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}

// Validate valida los campos del workspace
func (w *Workspace) Validate() error {
	if w.Name == "" {
		return ErrInvalidWorkspace
	}
	if w.UserID == uuid.Nil {
		return ErrInvalidUserID
	}
	return nil
}

// Archive archiva el workspace
func (w *Workspace) Archive() {
	w.IsArchived = true
	w.UpdatedAt = time.Now()
}

// Unarchive desarchiva el workspace
func (w *Workspace) Unarchive() {
	w.IsArchived = false
	w.UpdatedAt = time.Now()
}

// UpdatePosition actualiza la posición del workspace
func (w *Workspace) UpdatePosition(position int) {
	w.Position = position
	w.UpdatedAt = time.Now()
}
