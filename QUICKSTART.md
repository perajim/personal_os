# 🚀 Guía de Inicio Rápido - Segundo Cerebro Backend

Esta guía te ayudará a tener el backend funcionando en menos de 5 minutos.

## ⚡ Opción 1: Docker (Recomendado)

### Paso 1: Iniciar Servicios
```bash
# Clonar el repositorio
git clone https://github.com/tuusuario/segundo-cerebro.git
cd segundo-cerebro/backend

# Iniciar PostgreSQL y Redis
docker-compose up -d
```

### Paso 2: Configurar Base de Datos
```bash
# Esperar a que PostgreSQL esté listo (5-10 segundos)
sleep 10

# Crear el schema
docker exec -i segundo-cerebro-postgres psql -U postgres -d segundo_cerebro < ../segundo-cerebro-schema.sql

# (Opcional) Agregar datos de prueba
docker exec -i segundo-cerebro-postgres psql -U postgres -d segundo_cerebro < ../seed-data.sql
```

### Paso 3: Ejecutar el Backend
```bash
# Copiar variables de entorno
cp .env.example .env

# Instalar dependencias
go mod download

# Ejecutar en modo desarrollo
make dev
```

¡Listo! 🎉 El backend está corriendo en `http://localhost:8080`

---

## 💻 Opción 2: Sin Docker

### Requisitos
- Go 1.21+
- PostgreSQL 12+
- Redis (opcional)

### Paso 1: Instalar PostgreSQL

**macOS:**
```bash
brew install postgresql@15
brew services start postgresql@15
```

**Ubuntu/Debian:**
```bash
sudo apt update
sudo apt install postgresql postgresql-contrib
sudo systemctl start postgresql
```

**Windows:**
Descargar desde: https://www.postgresql.org/download/windows/

### Paso 2: Crear Base de Datos
```bash
# Crear usuario y base de datos
createdb segundo_cerebro

# O usando psql
psql -U postgres
postgres=# CREATE DATABASE segundo_cerebro;
postgres=# \q

# Ejecutar schema
psql -U postgres -d segundo_cerebro -f ../segundo-cerebro-schema.sql
```

### Paso 3: Configurar Variables de Entorno
```bash
cp .env.example .env

# Editar .env con tus configuraciones
# Especialmente:
# - DB_HOST=localhost
# - DB_USER=postgres
# - DB_PASSWORD=tu_password
# - JWT_SECRET=cambia-este-secret
```

### Paso 4: Ejecutar
```bash
# Instalar dependencias
go mod download

# Ejecutar
make run

# O en modo desarrollo con hot reload
make dev
```

---

## 🧪 Verificar Instalación

### 1. Health Check
```bash
curl http://localhost:8080/health
```

Respuesta esperada:
```json
{
  "status": "healthy",
  "time": "2026-01-30T15:04:05Z"
}
```

### 2. Crear una Tarea (requiere auth)

Primero, necesitas un token. Por ahora, puedes generar uno manualmente o saltarte la autenticación para pruebas:

```bash
# Crear tarea (una vez que implementes auth)
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "title": "Mi primera tarea",
    "description": "Probar el API",
    "priority": "high"
  }'
```

---

## 🛠️ Comandos Útiles

```bash
# Ver logs en tiempo real
docker-compose logs -f

# Acceder a la base de datos
make db-console

# Ejecutar tests
make test

# Formatear código
make fmt

# Ver todas las opciones
make help
```

---

## 🔧 Solución de Problemas

### Error: "connection refused"
```bash
# Verificar que PostgreSQL está corriendo
docker ps
# o
pg_isready

# Reiniciar servicios
docker-compose restart
```

### Error: "database does not exist"
```bash
# Crear la base de datos
docker exec -i segundo-cerebro-postgres psql -U postgres -c "CREATE DATABASE segundo_cerebro;"
```

### Error: "port 8080 already in use"
```bash
# Cambiar el puerto en .env
SERVER_PORT=8081

# O matar el proceso que usa el puerto
lsof -ti:8080 | xargs kill -9
```

### Error: "invalid JWT secret"
```bash
# Asegúrate de cambiar el JWT_SECRET en .env
JWT_SECRET=un-secret-muy-seguro-y-aleatorio-12345
```

---

## 📚 Próximos Pasos

1. **Leer la documentación**: [README.md](README.md)
2. **Entender la arquitectura**: [ARCHITECTURE.md](ARCHITECTURE.md)
3. **Ver el schema de la BD**: [segundo-cerebro-schema.sql](../segundo-cerebro-schema.sql)
4. **Implementar autenticación**: Crear el auth handler
5. **Agregar más endpoints**: Projects, Workspaces, etc.

---

## 🎓 Recursos de Aprendizaje

- [Arquitectura Hexagonal en Go](https://medium.com/@matiasvarela/hexagonal-architecture-in-go-cfd4e436faa3)
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Gin Framework](https://gin-gonic.com/docs/)
- [SQLX](http://jmoiron.github.io/sqlx/)

---

## 💡 Tips

1. **Desarrollo**: Usa `make dev` para hot reload automático
2. **Testing**: Escribe tests antes de nuevas features
3. **Commits**: Usa conventional commits (feat:, fix:, docs:)
4. **Code Review**: Revisa ARCHITECTURE.md antes de cambios grandes

---

## 🆘 Ayuda

¿Problemas? Abre un issue en GitHub o contacta a soporte@segundo-cerebro.com

¡Happy coding! 🚀
