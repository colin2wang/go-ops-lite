# OpsLite Quick Reference

## Project Overview

OpsLite is a lightweight automated operations tool designed for offline/intranet environments. Single binary, zero dependencies.

## Core Features

| Feature | Description |
|------|------|
| Authentication | JWT + runtime password + IP rate limiting |
| Monitoring | Real-time CPU/Memory/Disk/Network via WebSocket |
| Deploy | JAR/Static/Binary/Docker/Script with SHA256 verification |
| Deploy Configs | Save and reuse deployment configurations with Form/DSL editing |
| DSL | YAML task orchestration with bidirectional Form conversion |
| Scheduled Tasks | Cron-based scheduling tied to deploy configs |
| Rollback | One-click restore from backup |
| Cleanup | Automatic old data and backup cleanup |

## Tech Stack

- **Backend**: Go 1.25+ + Gin v1.12 + gopsutil v3
- **Frontend**: Vue 3 + Element Plus + Vite 5 + vue-i18n
- **Storage**: SQLite (pure-Go, no CGO)
- **Auth**: JWT (golang-jwt) + IP rate limiter
- **Scheduling**: robfig/cron/v3

## Quick Start

```bash
# Build frontend
cd web && npm install && npm run build

# Build backend
go build -o opslite .

# Run
./opslite
```

## Key Endpoints

| Endpoint | Purpose |
|------|------|
| `POST /api/v1/auth/login` | Login |
| `GET /api/v1/system/check` | Environment check |
| `WS /api/v1/system/metrics` | Real-time monitoring |
| `POST /api/v1/deploy/jar` | JAR deploy |
| `GET /api/v1/deploy/history` | Deploy history |
| `GET /api/v1/deploy/configs` | List deploy configs |
| `POST /api/v1/deploy/configs/:id/execute` | Execute deploy config |
| `POST /api/v1/deploy/configs/:id/to-dsl` | Config → DSL |
| `POST /api/v1/deploy/configs/from-dsl` | DSL → Config |
| `GET /api/v1/scheduler/list` | List scheduled tasks |
| `WS /api/v1/logs/stream/:task_id` | Stream task logs |

## Project Structure

```
opslite/
├── main.go              # Entry point
├── internal/
│   ├── api/             # API layer (handlers + router)
│   ├── auth/            # JWT, password, rate limiter, secret store
│   ├── config/          # YAML config loader
│   ├── database/        # SQLite + migrations
│   ├── models/          # Data models
│   ├── service/         # Business logic
│   └── utils/           # File/archive utilities
├── web/
│   └── src/
│       ├── views/       # Vue pages
│       ├── api/         # Axios API layer
│       └── locales/     # i18n (en/zh/ja/ko/de)
└── configs/
    └── config.yaml      # Configuration file
```

## Pages

1. **Login** - Password-only authentication
2. **Dashboard** - System monitoring + deploy history
3. **Deploy** - Config management (Form/DSL modes) + deploy execution
4. **Scheduled Tasks** - Cron-based task scheduling
5. **Environment** - System info + dependency check

## Configuration

```yaml
server:
  port: 8080
deploy:
  work_dir: "./work"
  backup_dir: "./backup"
monitor:
  interval_seconds: 3
security:
  max_login_attempts: 5
  lockout_minutes: 10
```

## Environment Variables

| Variable | Description |
|------|------|
| `CONFIG_PATH` | Config file path |
| `PORT` | Server port |

## Security Features

- Runtime-generated random password (persisted across restarts)
- JWT authentication (7-day expiry)
- IP rate limiting (5 attempts / 10 minutes)
- SHA256 file integrity verification
- Automatic backup before deploy
- Path traversal protection

## Database Tables

| Table | Purpose |
|------|------|
| `deploy_history` | Deployment history records |
| `deploy_configs` | Reusable deploy configurations |
| `task_logs` | Task execution logs |
| `dsl_configs` | DSL configurations |
| `scheduled_tasks` | Scheduled tasks |
| `metrics_history` | System metrics snapshots |

---

**More details**: [Full Architecture Document](architecture.md)
