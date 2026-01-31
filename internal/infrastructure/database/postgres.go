package database

import (
	"context"
	"fmt"
	"time"
	"net/url"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/tuusuario/segundo-cerebro/internal/infrastructure/config"
)

// Connection representa la conexión a la base de datos
type Connection struct {
	DB *sqlx.DB
}

// NewPostgresConnection crea una nueva conexión a PostgreSQL
func NewPostgresConnection(cfg *config.DatabaseConfig) (*Connection, error) {
	// 1. Construcción explícita del connection string (Supabase-friendly)
	dsn := fmt.Sprintf(
		"postgresql://%s:%s@%s:%s/%s?sslmode=%s",
		url.QueryEscape(cfg.User),
		url.QueryEscape(cfg.Password),
		cfg.Host,
		cfg.Port,
		cfg.DBName,
		cfg.SSLMode,
	)

	// 2. Conexión y verificación de salud
	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect and ping database: %w", err)
	}

	// 3. Configuración del pool de conexiones (recomendado para Supabase)
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	db.SetConnMaxIdleTime(5 * time.Minute)

	return &Connection{DB: db}, nil
}

// Close cierra la conexión a la base de datos
func (c *Connection) Close() error {
	return c.DB.Close()
}

// Health verifica el estado de la conexión
func (c *Connection) Health() error {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	if err := c.DB.PingContext(ctx); err != nil {
		return fmt.Errorf("database is unhealthy: %w", err)
	}

	return nil
}

// GetDB retorna la instancia de sqlx.DB
func (c *Connection) GetDB() *sqlx.DB {
	return c.DB
}
