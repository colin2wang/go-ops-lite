# OpsLite

A lightweight automated operations tool built with Go, designed for offline/intranet environments. Packages into a single executable with embedded Web UI — zero external dependencies.

## Features

- **Authentication** — Runtime-generated 16-char password, JWT-based session with 7-day expiry, IP rate limiting
- **System Monitoring** — Real-time CPU, memory, disk, network metrics via WebSocket
- **JAR Deployment** — Upload, backup, stop, replace, start, health check
- **Static Resource Deployment** — Upload, extract (zip/tar.gz), atomic swap
- **Rollback** — One-click restore from backup
- **DSL Engine** — YAML-based task orchestration (java_deploy, static_deploy)
- **Scheduled Tasks** — Cron-based scheduling with CRUD API
- **Environment Check** — OS info, disk space, dependency detection (java, nginx, etc.)
- **Embedded Frontend** — Vue 3 + Element Plus, compiled into the binary via `go:embed`

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Backend | Go 1.20+, Gin, gopsutil, gorilla/websocket |
| Frontend | Vue 3, Element Plus, Vite |
| Storage | SQLite (modernc.org/sqlite) |
| Auth | JWT (golang-jwt), crypto/rand |

## Quick Start

### Prerequisites

- Go 1.20+
- Node.js 18+
- npm

### Build

```bash
# Install frontend dependencies and build
cd web && npm install && npm run build

# Build Go binary
cd .. && go build -o opslite .
```

Or use the cross-compile script:

```powershell
# Default: win64 + linux64
.\build.ps1

# All platforms
.\build.ps1 -All

# Specific platforms
.\build.ps1 -Platforms "win64,linuxarm64,macarm64"

# With version
.\build.ps1 -All -Version "1.0.0" -Clean
```

### Run

```bash
./opslite
```

The server prints a random admin password on startup:

```
[INFO] Admin Password: xY9$aB12cD34eF56
[INFO] Starting OpsLite server...
[INFO] Server running on http://0.0.0.0:8080
```

Open `http://localhost:8080` and login with the password from the console.

## Screenshots

![Login](docs/images/001.png)

![Dashboard](docs/images/002.png)

## Project Structure

```
opslite/
├── main.go                     # Entry point, embed frontend, graceful shutdown
├── embed.go                    # go:embed web/dist
├── internal/
│   ├── api/                    # Gin route handlers
│   │   ├── router.go           # Route registration
│   │   ├── auth.go             # Login + JWT middleware
│   │   ├── deploy.go           # Deploy + history + rollback
│   │   ├── dsl.go              # DSL CRUD + execute
│   │   ├── scheduler.go        # Scheduled task CRUD
│   │   ├── monitor.go          # WebSocket metrics
│   │   └── system.go           # Environment check
│   ├── auth/                   # Password generation, JWT, rate limiter
│   ├── config/                 # YAML config loader
│   ├── database/               # SQLite persistence
│   ├── models/                 # Data models
│   ├── service/                # Business logic
│   │   ├── deploy.go           # Deploy core (SHA256 integrity)
│   │   ├── scheduler.go        # Cron scheduler
│   │   ├── monitor.go          # gopsutil metrics
│   │   ├── dsl.go              # DSL parser
│   │   ├── system.go           # Environment check
│   │   └── process_*.go        # Cross-platform process management
│   └── utils/                  # Archive extraction, file operations
├── web/
│   ├── src/
│   │   ├── views/              # Vue pages
│   │   ├── api/                # Axios API layer
│   │   └── router/             # Vue Router
│   └── dist/                   # Built frontend (embedded)
└── configs/config.yaml         # Default configuration
```

## API Endpoints

All endpoints except `/auth/login` require `Authorization: Bearer <token>`.

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/auth/login` | Login with admin password |
| GET | `/api/v1/system/check` | Environment check report |
| WS | `/api/v1/system/metrics` | Real-time system metrics |
| POST | `/api/v1/deploy/jar` | Upload and deploy JAR |
| POST | `/api/v1/deploy/static` | Upload and deploy static resources |
| POST | `/api/v1/deploy/rollback/:id` | Rollback to history version |
| GET | `/api/v1/deploy/history` | Deployment history |
| GET | `/api/v1/dsl/list` | List DSL configs |
| POST | `/api/v1/dsl/save` | Save DSL config |
| POST | `/api/v1/dsl/execute/:id` | Execute DSL task |
| DELETE | `/api/v1/dsl/:id` | Delete DSL config |
| GET | `/api/v1/scheduler/list` | List scheduled tasks |
| GET | `/api/v1/scheduler/:id` | Get scheduled task |
| POST | `/api/v1/scheduler/create` | Create scheduled task |
| PUT | `/api/v1/scheduler/:id` | Update scheduled task |
| DELETE | `/api/v1/scheduler/:id` | Delete scheduled task |
| POST | `/api/v1/scheduler/:id/run` | Trigger task immediately |
| WS | `/api/v1/logs/stream/:task_id` | Stream task logs |

## Configuration

`configs/config.yaml`:

```yaml
server:
  port: 8080
  host: "0.0.0.0"

jwt:
  secret: ""          # Empty = auto-generate per boot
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

## DSL Example

```yaml
version: "1.0"
name: "Production Deploy"
tasks:
  - name: "Deploy backend"
    type: java_deploy
    config:
      jar_name: "my-app.jar"
      target_path: "/opt/app/my-app.jar"
      start_cmd: "java -Xms512m -Xmx1024m -jar /opt/app/my-app.jar"
      health_check_url: "http://localhost:8080/health"

  - name: "Deploy frontend"
    type: static_deploy
    config:
      package_name: "web-dist.zip"
      target_path: "/var/www/html"
```

## License

MIT
