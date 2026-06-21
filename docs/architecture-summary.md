# OpsLite Architecture Overview

## Quick Navigation

- **Full Documentation**: [architecture.md](architecture.md)
- **Project Root**: [README.md](../README.md)

## System Architecture

```
┌─────────────────────────────────────────┐
│       Vue 3 + Element Plus              │
│       (Embedded Frontend)               │
└─────────────────────┬───────────────────┘
                      │ HTTP/WebSocket
                      ▼
┌─────────────────────────────────────────┐
│           Gin HTTP Server               │
│  - JWT Auth Middleware                  │
│  - CORS Middleware                      │
│  - Route Dispatching                    │
└─────────────────────┬───────────────────┘
                      │
          ┌───────────┼───────────┐
          ▼           ▼           ▼
┌─────────────┐ ┌─────────────┐ ┌─────────────┐
│  API Layer  │ │  Service    │ │  Data Layer │
│  Handlers   │ │  Business   │ │  SQLite     │
└─────────────┘ └─────────────┘ └─────────────┘
```

## Core Modules

### 1. Authentication
- Runtime-generated 16-char random password
- Persistent secrets (admin password + JWT secret saved to disk)
- JWT session management (7-day expiry)
- IP rate limiting (5 attempts / 10 minutes)

### 2. Monitoring
- Real-time system metrics (CPU/Memory/Disk/Network)
- WebSocket push (3-second interval)
- Metrics history persistence
- Environment detection report

### 3. Deploy
- JAR deploy (upload → backup → stop → replace → start → health check)
- Static resource deploy (upload → extract → atomic swap)
- Binary/Docker/Script deploy
- SHA256 integrity verification
- One-click rollback
- Deploy Configs (CRUD + execute + Form/DSL conversion)

### 4. DSL Engine
- YAML task orchestration
- Form ↔ DSL bidirectional conversion
- Supported types: java_deploy, static_deploy
- Task execution and logging

### 5. Scheduled Tasks
- Full 6-field cron expression scheduling (robfig/cron/v3)
- Task types: deploy (config-based), DSL (content-based)
- CRUD management with enable/disable toggle
- Manual trigger

### 6. Data Cleanup
- Automatic old data cleanup on startup
- Configurable retention periods

## Tech Stack

| Layer | Technology |
|------|------|
| Backend | Go 1.25+, Gin v1.12, gopsutil v3, gorilla/websocket |
| Frontend | Vue 3, Element Plus, Vite 5, vue-i18n |
| Storage | SQLite (modernc.org/sqlite) |
| Auth | JWT (golang-jwt), crypto/rand |
| Scheduling | robfig/cron/v3 |

## API Endpoints

### Auth
- `POST /api/v1/auth/login` - Login

### System Monitoring
- `GET /api/v1/system/check` - Environment check
- `GET /api/v1/system/metrics` - Real-time metrics (WebSocket)
- `GET /api/v1/system/metrics/history` - Metrics history

### Deploy
- `POST /api/v1/deploy/jar` - JAR deploy
- `POST /api/v1/deploy/static` - Static resource deploy
- `POST /api/v1/deploy/binary` - Binary deploy
- `POST /api/v1/deploy/docker` - Docker deploy
- `POST /api/v1/deploy/script` - Script deploy
- `POST /api/v1/deploy/rollback/:id` - Rollback
- `GET /api/v1/deploy/history` - Deploy history
- `GET /api/v1/deploy/history/:id/logs` - Deploy logs

### Deploy Configs
- `GET /api/v1/deploy/configs` - List configs
- `POST /api/v1/deploy/configs` - Create config
- `PUT /api/v1/deploy/configs/:id` - Update config
- `DELETE /api/v1/deploy/configs/:id` - Delete config
- `POST /api/v1/deploy/configs/:id/execute` - Execute config
- `POST /api/v1/deploy/configs/:id/to-dsl` - Config → DSL
- `POST /api/v1/deploy/configs/from-dsl` - DSL → Config

### DSL
- `GET /api/v1/dsl/list` - List DSL configs
- `POST /api/v1/dsl/save` - Save DSL config
- `POST /api/v1/dsl/execute/:id` - Execute DSL
- `DELETE /api/v1/dsl/:id` - Delete DSL config

### Scheduled Tasks
- `GET /api/v1/scheduler/list` - List tasks
- `GET /api/v1/scheduler/:id` - Get task
- `POST /api/v1/scheduler/create` - Create task
- `PUT /api/v1/scheduler/:id` - Update task
- `DELETE /api/v1/scheduler/:id` - Delete task
- `POST /api/v1/scheduler/:id/run` - Trigger task

### Logs
- `WS /api/v1/logs/stream/:task_id` - Stream logs

## UI Structure

### Page Components
1. **Login.vue** - Login page (password-only)
2. **Layout.vue** - Main layout (sidebar + top nav)
3. **Dashboard.vue** - System monitoring + deploy history
4. **Deploy.vue** - Deploy management (Form/DSL modes)
5. **Scheduler.vue** - Scheduled tasks
6. **System.vue** - Environment check

### Route Structure
```
/login          - Login page
/dashboard      - Dashboard
/deploy         - Deploy management
/scheduler      - Scheduled tasks
/system         - Environment check
```

## Data Models

### DeployHistory
- ID, Type, Name, Version, FilePath, Hash, Status, Logs, CreatedAt

### DeployConfig
- ID, Name, Type, TargetPath, StartCmd, StopCmd, HealthCheckURL, ConfigContent, DSLContent, CreatedAt, UpdatedAt

### DSLConfig
- ID, Name, Content, CreatedAt, UpdatedAt

### TaskLog
- ID, TaskID, Level, Message, CreatedAt

### ScheduledTask
- ID, Name, CronExpr, Type, Config, Enabled, CreatedAt

### MetricsHistory
- ID, CPUUsage, MemUsage, DiskUsage, NetSent, NetRecv, CreatedAt

## Configuration

```yaml
server:
  port: 8080
  host: "0.0.0.0"

jwt:
  secret: ""
  expire_days: 7

database:
  path: "./data/opslite.db"

deploy:
  work_dir: "./work"
  backup_dir: "./backup"
  log_dir: "./logs"

security:
  max_login_attempts: 5
  lockout_minutes: 10

monitor:
  interval_seconds: 3
```

## Build Commands

```bash
# Development
cd web && npm run dev
go run main.go

# Production build
cd web && npm install && npm run build
go build -o opslite .

# Cross-platform
.\build.ps1 -All
```

## Security Features

- JWT authentication
- IP rate limiting
- SHA256 file integrity verification
- Backup mechanism
- Operation logging
- Persistent secret storage

## Performance Features

- Embedded frontend (single binary)
- SQLite lightweight storage
- WebSocket real-time push
- Go goroutine concurrent processing
- Metrics history with periodic cleanup

## Extensibility

- Modular design
- Plugin architecture (support new deploy types)
- Configuration-driven
- API versioning
- Form/DSL duality for deploy configs

---

**Document Version**: v1.0
**Last Updated**: 2026-06-21
