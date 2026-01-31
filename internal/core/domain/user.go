package domain

import (
	"time"

	"github.com/google/uuid"
)

// User representa un usuario del sistema
type User struct {
	ID        uuid.UUID              `json:"id" db:"id"`
	Email     string                 `json:"email" db:"email"`
	Name      string                 `json:"name" db:"name"`
	AvatarURL *string                `json:"avatar_url,omitempty" db:"avatar_url"`
	Settings  map[string]interface{} `json:"settings" db:"settings"`
	CreatedAt time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt time.Time              `json:"updated_at" db:"updated_at"`
}

// NewUser crea una nueva instancia de User
func NewUser(email, name string) *User {
	return &User{
		ID:        uuid.New(),
		Email:     email,
		Name:      name,
		Settings:  make(map[string]interface{}),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// Validate valida los campos del usuario
func (u *User) Validate() error {
	if u.Email == "" {
		return ErrInvalidEmail
	}
	if u.Name == "" {
		return ErrInvalidName
	}
	return nil
}

// UpdateSettings actualiza la configuración del usuario
func (u *User) UpdateSettings(settings map[string]interface{}) {
	u.Settings = settings
	u.UpdatedAt = time.Now()
}
