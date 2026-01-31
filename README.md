# Segundo Cerebro - Backend API

API REST en Go con arquitectura hexagonal para el sistema de segundo cerebro tipo Notion.

## 🏗️ Arquitectura Hexagonal

Este proyecto sigue los principios de arquitectura hexagonal (puertos y adaptadores):

```
segundo-cerebro-backend/
├── cmd/
│   └── api/                    # Punto de entrada de la aplicación
│       └── main.go
├── internal/
│   ├── core/                   # Núcleo de negocio (Domain Layer)
│   │   ├── domain/             # Entidades y lógica de dominio
│   │   │   ├── user.go
│   │   │   ├── task.go
│   │   │   ├── project.go
│   │   │   ├── workspace.go
│   │   │   ├── transaction.go
│   │   │   └── errors.go
│   │   └── ports/              # Interfaces (Puertos)
│   │       ├── repositories.go # Interfaces de repositorios
│   │       └── services.go     # Interfaces de servicios
│   ├── adapters/               # Adaptadores (implementaciones)
│   │   ├── handlers/
│   │   │   └── http/           # HTTP handlers (API REST)
│   │   │       └── task_handler.go
│   │   ├── repositories/
│   │   │   └── postgresql/     # Implementación PostgreSQL
│   │   │       ├── user_repository.go
│   │   │       └── task_repository.go
│   │   ├── services/           # Implementación de servicios
│   │   │   └── task_service.go
│   │   └── middleware/         # Middlewares HTTP
│   │       └── auth.go
│   └── infrastructure/         # Infraestructura
│       ├── database/           # Conexión a BD
│       │   └── postgres.go
│       ├── logger/             # Logging
│       └── config/             # Configuración
│           └── config.go
├── pkg/                        # Paquetes compartidos
│   ├── errors/                 # Manejo de errores
│   ├── utils/                  # Utilidades
│   └── validator/              # Validaciones
├── .env.example                # Variables de entorno ejemplo
├── docker-compose.yml          # Docker compose
├── Makefile                    # Comandos útiles
└── go.mod                      # Dependencias Go
```

## 🚀 Inicio Rápido

### Requisitos Previos

- Go 1.21 o superior
- PostgreSQL 12+
- Redis (opcional, para caché)
- Docker y Docker Compose (opcional)

### 1. Clonar el Repositorio

```bash
git clone https://github.com/tuusuario/segundo-cerebro.git
cd segundo-cerebro/backend
```

### 2. Configurar Variables de Entorno

```bash
cp .env.example .env
# Edita .env con tus configuraciones
```

### 3. Iniciar Base de Datos con Docker

```bash
make docker-up
```

O manualmente:

```bash
docker-compose up -d postgres redis
```

### 4. Ejecutar Migraciones

```bash
# Asegúrate de tener los scripts SQL en el directorio raíz
psql -U postgres -d segundo_cerebro -f ../segundo-cerebro-schema.sql
```

O usando make:

```bash
make migrate-up
```

### 5. Instalar Dependencias

```bash
make deps
```

### 6. Ejecutar la Aplicación

```bash
# Modo desarrollo (con hot reload)
make dev

# O modo normal
make run
```

La API estará disponible en: `http://localhost:8080`

## 📋 Endpoints Principales

### Health Check
```http
GET /health
```

### Tareas (Tasks)

```http
# Crear tarea
POST /api/v1/tasks
Content-Type: application/json
Authorization: Bearer {token}

{
  "title": "Mi nueva tarea",
  "description": "Descripción de la tarea",
  "priority": "high",
  "due_date": "2026-02-15",
  "tags": ["trabajo", "importante"]
}

# Obtener tareas del usuario
GET /api/v1/tasks?status=todo&priority=high

# Obtener tarea específica
GET /api/v1/tasks/{id}

# Actualizar tarea
PUT /api/v1/tasks/{id}

# Eliminar tarea
DELETE /api/v1/tasks/{id}

# Estadísticas de tareas
GET /api/v1/tasks/stats
```

### Proyectos (próximamente)
```http
POST /api/v1/projects
GET /api/v1/projects
GET /api/v1/projects/{id}
PUT /api/v1/projects/{id}
DELETE /api/v1/projects/{id}
```

### Workspaces (próximamente)
```http
POST /api/v1/workspaces
GET /api/v1/workspaces
GET /api/v1/workspaces/{id}
PUT /api/v1/workspaces/{id}
DELETE /api/v1/workspaces/{id}
```

## 🔧 Comandos Make

```bash
make help           # Ver todos los comandos disponibles
make build          # Compilar la aplicación
make run            # Ejecutar la aplicación
make dev            # Ejecutar con hot reload
make test           # Ejecutar tests
make test-coverage  # Tests con cobertura
make lint           # Ejecutar linters
make fmt            # Formatear código
make docker-up      # Iniciar servicios Docker
make docker-down    # Detener servicios Docker
make db-console     # Abrir consola PostgreSQL
make db-seed        # Llenar BD con datos de prueba
```

## 🧪 Testing

### Ejecutar Tests
```bash
make test
```

### Tests con Cobertura
```bash
make test-coverage
```

### Ejemplo de Test
```go
func TestCreateTask(t *testing.T) {
    // Arrange
    task := domain.NewTask(userID, "Test Task")
    
    // Act
    err := service.CreateTask(context.Background(), task)
    
    // Assert
    assert.NoError(t, err)
    assert.NotEqual(t, uuid.Nil, task.ID)
}
```

## 🔒 Autenticación

La API usa JWT (JSON Web Tokens) para autenticación.

### Obtener Token
```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "usuario@ejemplo.com",
  "password": "contraseña"
}

Response:
{
  "user": {...},
  "access_token": "eyJhbGc...",
  "refresh_token": "eyJhbGc...",
  "expires_in": 86400
}
```

### Usar Token
```http
GET /api/v1/tasks
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

## 🗄️ Base de Datos

### Estructura
Ver: [Database Schema](../segundo-cerebro-schema.sql)

### Migraciones
```bash
# Aplicar migraciones
make migrate-up

# Revertir migraciones
make migrate-down

# Sembrar datos de prueba
make db-seed
```

### Acceso Directo
```bash
# Via make
make db-console

# Via Docker
docker exec -it segundo-cerebro-postgres psql -U postgres -d segundo_cerebro

# Via pgAdmin
# Abrir: http://localhost:5050
# Email: admin@segundo-cerebro.com
# Password: admin
```

## 🐳 Docker

### Desarrollo Local
```bash
# Iniciar solo base de datos y Redis
docker-compose up -d postgres redis

# Ver logs
docker-compose logs -f

# Detener servicios
docker-compose down
```

### Producción
```dockerfile
# Crear imagen
docker build -t segundo-cerebro-api .

# Ejecutar contenedor
docker run -d \
  --name segundo-cerebro-api \
  -p 8080:8080 \
  --env-file .env \
  segundo-cerebro-api
```

## 📁 Estructura de Dominio

### User (Usuario)
```go
type User struct {
    ID        uuid.UUID
    Email     string
    Name      string
    AvatarURL *string
    Settings  map[string]interface{}
    CreatedAt time.Time
    UpdatedAt time.Time
}
```

### Task (Tarea)
```go
type Task struct {
    ID               uuid.UUID
    UserID           uuid.UUID
    ProjectID        *uuid.UUID
    Title            string
    Description      *string
    Status           TaskStatus
    Priority         TaskPriority
    DueDate          *time.Time
    EstimatedTime    *int
    ActualTime       *int
    Tags             []string
    IsRecurring      bool
    RecurrencePattern map[string]interface{}
}
```

## 🔐 Variables de Entorno

```bash
# Server
SERVER_PORT=8080
SERVER_HOST=0.0.0.0
SERVER_ENV=development

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=segundo_cerebro

# JWT
JWT_SECRET=tu-secret-super-seguro
JWT_EXPIRATION=24h

# Redis (opcional)
REDIS_HOST=localhost
REDIS_PORT=6379

# CORS
CORS_ALLOWED_ORIGINS=http://localhost:3000
```

## 📝 Convenciones de Código

### Nombres
- **Paquetes**: minúsculas, singular (domain, service)
- **Archivos**: snake_case (user_service.go)
- **Funciones públicas**: PascalCase (CreateTask)
- **Funciones privadas**: camelCase (validateInput)

### Comentarios
```go
// CreateTask creates a new task for the user
// It validates the task before creating it in the database
func (s *taskService) CreateTask(ctx context.Context, task *domain.Task) error {
    // Implementation
}
```

### Errores
```go
// Domain errors
var (
    ErrTaskNotFound = errors.New("task not found")
    ErrInvalidInput = errors.New("invalid input")
)

// Wrapping errors
return fmt.Errorf("failed to create task: %w", err)
```

## 🚧 Próximas Funcionalidades

- [ ] Sistema completo de autenticación (registro, login, refresh token)
- [ ] CRUD completo de Projects
- [ ] CRUD completo de Workspaces
- [ ] Sistema de Notas con búsqueda full-text
- [ ] Gestión de Finanzas (Transacciones, Cuentas)
- [ ] Sistema de Metas e Hitos
- [ ] Gestión de Hábitos con streaks
- [ ] API de Analytics y Reportes
- [ ] WebSockets para notificaciones en tiempo real
- [ ] Sistema de archivos y uploads
- [ ] Exportación de datos (PDF, CSV)
- [ ] API de integración con calendarios
- [ ] GraphQL endpoint (opcional)

## 🤝 Contribuir

1. Fork el proyecto
2. Crea una rama para tu feature (`git checkout -b feature/AmazingFeature`)
3. Commit tus cambios (`git commit -m 'Add some AmazingFeature'`)
4. Push a la rama (`git push origin feature/AmazingFeature`)
5. Abre un Pull Request

## 📄 Licencia

Este proyecto es de código abierto.

## 📞 Soporte

Para preguntas o soporte:
- Abre un issue en GitHub
- Email: soporte@segundo-cerebro.com

---

**Desarrollado con ❤️ usando Go y Arquitectura Hexagonal**
