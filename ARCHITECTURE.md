# Arquitectura del Sistema - Segundo Cerebro Backend

## 📐 Patrón de Arquitectura Hexagonal

La arquitectura hexagonal (también conocida como puertos y adaptadores) separa la lógica de negocio del código de infraestructura.

```
┌─────────────────────────────────────────────────────────────┐
│                      CAPA EXTERNA                            │
│  ┌──────────────────────────────────────────────────────┐   │
│  │              HTTP HANDLERS (API REST)                 │   │
│  │  - task_handler.go                                    │   │
│  │  - project_handler.go                                 │   │
│  │  - workspace_handler.go                               │   │
│  └────────────────┬─────────────────────────────────────┘   │
│                   │                                           │
│  ┌────────────────▼─────────────────────────────────────┐   │
│  │              CAPA DE SERVICIOS                        │   │
│  │  (Implementan interfaces de ports/services.go)       │   │
│  │  - task_service.go                                    │   │
│  │  - project_service.go                                 │   │
│  │  - auth_service.go                                    │   │
│  └────────────────┬─────────────────────────────────────┘   │
│                   │                                           │
└───────────────────┼───────────────────────────────────────────┘
                    │
┌───────────────────▼───────────────────────────────────────────┐
│                    NÚCLEO DE NEGOCIO                          │
│  ┌──────────────────────────────────────────────────────┐    │
│  │                 DOMAIN LAYER                          │    │
│  │  - Entidades (User, Task, Project, etc.)             │    │
│  │  - Lógica de dominio                                  │    │
│  │  - Reglas de negocio                                  │    │
│  │  - Validaciones                                       │    │
│  └──────────────────────────────────────────────────────┘    │
│                                                               │
│  ┌──────────────────────────────────────────────────────┐    │
│  │              PORTS (INTERFACES)                       │    │
│  │  - Repository interfaces                              │    │
│  │  - Service interfaces                                 │    │
│  │  - Contracts del dominio                              │    │
│  └──────────────────────────────────────────────────────┘    │
└───────────────────┬───────────────────────────────────────────┘
                    │
┌───────────────────▼───────────────────────────────────────────┐
│                  CAPA DE ADAPTADORES                          │
│  ┌──────────────────────────────────────────────────────┐    │
│  │           REPOSITORY IMPLEMENTATIONS                  │    │
│  │  (Implementan interfaces de ports/repositories.go)   │    │
│  │  - PostgreSQL repositories                            │    │
│  │  - Redis cache                                        │    │
│  └──────────────────────────────────────────────────────┘    │
│                                                               │
│  ┌──────────────────────────────────────────────────────┐    │
│  │              INFRASTRUCTURE                           │    │
│  │  - Database connection                                │    │
│  │  - Configuration                                      │    │
│  │  - Logger                                             │    │
│  └──────────────────────────────────────────────────────┘    │
└───────────────────────────────────────────────────────────────┘
```

## 🔄 Flujo de Datos

### Request Flow (Entrada)
```
1. HTTP Request
   ↓
2. Middleware (Auth, CORS, Logging)
   ↓
3. HTTP Handler (adapters/handlers/http)
   ↓
4. Service (adapters/services)
   ↓
5. Domain Logic (core/domain)
   ↓
6. Repository Interface (core/ports)
   ↓
7. Repository Implementation (adapters/repositories)
   ↓
8. Database (PostgreSQL)
```

### Response Flow (Salida)
```
1. Database Response
   ↓
2. Repository maps to Domain Entity
   ↓
3. Service processes business logic
   ↓
4. Handler formats HTTP response
   ↓
5. Middleware processes response
   ↓
6. HTTP Response to client
```

## 🎯 Responsabilidades por Capa

### 1. Domain Layer (Núcleo)
**Ubicación**: `internal/core/domain/`

**Responsabilidades**:
- Definir entidades de negocio
- Implementar reglas de negocio
- Validaciones de dominio
- Comportamiento de las entidades
- NO depende de ninguna otra capa

**Ejemplo**:
```go
// domain/task.go
type Task struct {
    ID     uuid.UUID
    Title  string
    Status TaskStatus
}

func (t *Task) MarkAsDone() {
    t.Status = TaskStatusDone
    t.UpdatedAt = time.Now()
}
```

### 2. Ports (Interfaces)
**Ubicación**: `internal/core/ports/`

**Responsabilidades**:
- Definir interfaces para repositorios
- Definir interfaces para servicios
- Contracts entre capas
- NO implementa lógica

**Ejemplo**:
```go
// ports/repositories.go
type TaskRepository interface {
    Create(ctx context.Context, task *domain.Task) error
    GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error)
}
```

### 3. Services (Casos de Uso)
**Ubicación**: `internal/adapters/services/`

**Responsabilidades**:
- Implementar casos de uso
- Orquestar operaciones de dominio
- Coordinar entre múltiples repositorios
- Transacciones de negocio

**Ejemplo**:
```go
// services/task_service.go
func (s *taskService) CreateTask(ctx context.Context, task *domain.Task) error {
    if err := task.Validate(); err != nil {
        return err
    }
    return s.taskRepo.Create(ctx, task)
}
```

### 4. Repositories (Persistencia)
**Ubicación**: `internal/adapters/repositories/postgresql/`

**Responsabilidades**:
- Implementar interfaces de repositorios
- Acceso a base de datos
- Mapeo de entidades a/desde DB
- Queries SQL

**Ejemplo**:
```go
// repositories/postgresql/task_repository.go
func (r *taskRepository) Create(ctx context.Context, task *domain.Task) error {
    query := "INSERT INTO tasks (...) VALUES (...)"
    _, err := r.db.ExecContext(ctx, query, ...)
    return err
}
```

### 5. HTTP Handlers (Presentación)
**Ubicación**: `internal/adapters/handlers/http/`

**Responsabilidades**:
- Manejar requests HTTP
- Validar entrada
- Formatear respuestas
- Códigos de estado HTTP

**Ejemplo**:
```go
// handlers/http/task_handler.go
func (h *TaskHandler) CreateTask(c *gin.Context) {
    var req CreateTaskRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, ErrorResponse{Error: err.Error()})
        return
    }
    // ...
}
```

### 6. Infrastructure
**Ubicación**: `internal/infrastructure/`

**Responsabilidades**:
- Configuración de la aplicación
- Conexiones a servicios externos
- Logging
- Caché

## 🔌 Dependency Injection

La inyección de dependencias se realiza en el `main.go`:

```go
// main.go
func main() {
    // 1. Setup infrastructure
    cfg := config.LoadConfig()
    db := database.NewPostgresConnection(cfg)
    
    // 2. Initialize repositories
    taskRepo := postgresql.NewTaskRepository(db)
    
    // 3. Initialize services (inject repositories)
    taskService := services.NewTaskService(taskRepo)
    
    // 4. Initialize handlers (inject services)
    taskHandler := http.NewTaskHandler(taskService)
    
    // 5. Setup routes
    router := setupRouter(taskHandler)
    
    // 6. Start server
    router.Run()
}
```

## ✅ Ventajas de esta Arquitectura

1. **Testabilidad**: Fácil hacer mocks de interfaces
2. **Mantenibilidad**: Separación clara de responsabilidades
3. **Escalabilidad**: Fácil agregar nuevas features
4. **Independencia**: Domain no depende de frameworks
5. **Flexibilidad**: Fácil cambiar implementaciones

## 🧪 Testing Strategy

### Unit Tests
```go
// domain/task_test.go
func TestTaskMarkAsDone(t *testing.T) {
    task := domain.NewTask(userID, "Test")
    task.MarkAsDone()
    assert.Equal(t, domain.TaskStatusDone, task.Status)
}
```

### Service Tests (con mocks)
```go
// services/task_service_test.go
func TestCreateTask(t *testing.T) {
    mockRepo := new(MockTaskRepository)
    service := NewTaskService(mockRepo)
    
    mockRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
    
    err := service.CreateTask(context.Background(), task)
    assert.NoError(t, err)
}
```

### Integration Tests
```go
// handlers/task_handler_integration_test.go
func TestCreateTaskEndpoint(t *testing.T) {
    router := setupTestRouter()
    req := httptest.NewRequest("POST", "/api/v1/tasks", body)
    resp := httptest.NewRecorder()
    
    router.ServeHTTP(resp, req)
    
    assert.Equal(t, 201, resp.Code)
}
```

## 📚 Referencias

- [Hexagonal Architecture](https://alistair.cockburn.us/hexagonal-architecture/)
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Domain-Driven Design](https://martinfowler.com/bliki/DomainDrivenDesign.html)
