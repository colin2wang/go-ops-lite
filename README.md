# OpsLite

A lightweight automated operations tool built with Go, designed for offline/intranet environments. Packages into a single executable with embedded Web UI — zero external dependencies.

## Documentation

| Document | Description |
|----------|-------------|
| [Changelog](docs/CHANGE_HISTORY.md) | Version history and release notes |
| [Architecture & Design](docs/architecture.md) | Full system architecture, UI design, feature specs, database schema, API reference |
| [Architecture Summary](docs/architecture-summary.md) | Quick overview of modules, tech stack, and key endpoints |
| [Quick Reference](docs/quick-reference.md) | Cheat sheet for features, commands, and configuration |
| [Task Checklist](docs/TASKS.md) | Development task tracking |

## Features

- **Authentication** — Runtime-generated 16-char password, JWT-based session with 7-day expiry, IP rate limiting, persistent secrets across restarts
- **System Monitoring** — Real-time CPU, memory, disk, network metrics via WebSocket with history persistence
- **Deploy Configs** — Save and manage reusable deployment configurations with Form/DSL dual editing modes
- **Deployment** — 5 deployment types (JAR, static, binary, Docker, script) with SHA256 integrity verification
- **DSL Engine** — YAML-based task orchestration with bidirectional Form/DSL conversion
- **Rollback** — One-click restore from backup history
- **Scheduled Tasks** — Full 6-field cron scheduling tied to deploy configs, with CRUD and manual trigger
- **Environment Check** — OS info, disk partitions, auto-detection of dependencies (java, nginx, etc.)
- **Embedded Frontend** — Vue 3 + Element Plus with i18n (5 languages), compiled into the binary via `go:embed`
- **Data Cleanup** — Automatic old data and backup retention management

## Screenshots

### Login

Password-only authentication with runtime-generated credentials. The admin password is printed to the console and copied to clipboard on startup.

![Login](docs/images/001.png)

### Dashboard

Real-time system monitoring with CPU, memory, disk, and network gauges. WebSocket-powered updates every 3 seconds. Color-coded indicators: green (<60%), yellow (<80%), red (>=80%).

![Dashboard](docs/images/002.png)

### Deploy — Form Mode

Manage deploy configs on the left, configure deployment parameters on the right. Supports JAR, static, binary, Docker, and script deployment types. Switch between Form and DSL editing modes.

![Deploy Form Mode](docs/images/003.png)

### Deploy — DSL Mode

Edit deploy configs as YAML DSL with bidirectional Form/DSL conversion. One-click execution with real-time log streaming.

![Deploy DSL Mode](docs/images/004.png)

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Backend | Go 1.25+, Gin v1.12, gopsutil v3, gorilla/websocket, robfig/cron/v3 |
| Frontend | Vue 3 (Composition API), Element Plus, Vite 5, vue-i18n |
| Storage | SQLite (modernc.org/sqlite, pure-Go, no CGO) |
| Auth | JWT (golang-jwt), crypto/rand, IP rate limiter, persistent secret store |

## Quick Start

### Prerequisites

- Go 1.25+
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

## Project Structure

```
opslite/
├── main.go                         # Entry point, embed frontend, graceful shutdown
├── embed.go                        # go:embed web/dist
├── build.ps1                       # Cross-platform build script
├── configs/config.yaml             # Default configuration
├── internal/
│   ├── api/                        # Gin route handlers
│   │   ├── router.go               # Route registration, CORS, middleware
│   │   ├── auth.go                 # Login + JWT middleware
│   │   ├── deploy.go               # Deploy + history + rollback + log streaming
│   │   ├── deploy_config.go        # Deploy config CRUD + DSL conversion
│   │   ├── dsl.go                  # DSL CRUD + execute
│   │   ├── scheduler.go            # Scheduled task CRUD
│   │   ├── monitor.go              # WebSocket metrics + history
│   │   └── system.go               # Environment check
│   ├── auth/                       # Authentication components
│   │   ├── jwt.go                  # JWT manager
│   │   ├── password.go             # Random password generator
│   │   ├── rate_limiter.go         # IP rate limiter
│   │   └── secret_store.go         # Persistent secret storage
│   ├── config/config.go            # YAML config loader
│   ├── database/database.go        # SQLite connection + migrations + cleanup
│   ├── models/models.go            # Data model structs
│   ├── service/                    # Business logic
│   │   ├── deploy.go               # Deploy orchestration
│   │   ├── deploy_jar.go           # JAR deployment
│   │   ├── deploy_static.go        # Static resource deployment
│   │   ├── deploy_binary.go        # Binary deployment
│   │   ├── deploy_docker.go        # Docker Compose deployment
│   │   ├── deploy_script.go        # Script execution
│   │   ├── deploy_config.go        # Deploy config service + DSL conversion
│   │   ├── dsl.go                  # DSL parser + executor
│   │   ├── scheduler.go            # Cron scheduler
│   │   ├── monitor.go              # System monitoring (gopsutil)
│   │   ├── system.go               # Environment check
│   │   ├── cleanup.go              # Old data cleanup service
│   │   ├── pid_manager.go          # Process ID tracking
│   │   ├── path_safety.go          # Path traversal protection
│   │   ├── process_unix.go         # Unix process management
│   │   ├── process_windows.go      # Windows process management
│   │   ├── process_stop_unix.go    # Unix process stop
│   │   └── process_stop_windows.go # Windows process stop
│   └── utils/                      # Utility functions
│       ├── file.go                 # File operations
│       └── archive.go              # Archive extraction (zip/tar.gz)
├── web/
│   ├── src/
│   │   ├── views/                  # Vue pages (Login, Dashboard, Deploy, Scheduler, System)
│   │   ├── api/                    # Axios API layer
│   │   ├── locales/                # i18n translations (en, zh, ja, ko, de)
│   │   ├── router/                 # Vue Router with auth guard
│   │   └── utils/                  # WebSocket utilities
│   └── dist/                       # Built frontend (embedded)
└── docs/
    ├── architecture.md             # Full architecture documentation
    ├── architecture-summary.md     # Architecture quick overview
    ├── quick-reference.md          # Feature cheat sheet
    ├── TASKS.md                    # Development task checklist
    └── images/                     # Screenshots (001-004.png)
```

## API Endpoints

All endpoints except `/auth/login` and `/health` require `Authorization: Bearer <token>`.

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| **Auth** | | |
| POST | `/api/v1/auth/login` | Login with admin password |
| **System** | | |
| GET | `/api/v1/system/check` | Environment check report |
| WS | `/api/v1/system/metrics?token=` | Real-time system metrics |
| GET | `/api/v1/system/metrics/history` | Metrics history (hours param) |
| **Deploy** | | |
| POST | `/api/v1/deploy/jar` | Upload and deploy JAR |
| POST | `/api/v1/deploy/static` | Upload and deploy static resources |
| POST | `/api/v1/deploy/binary` | Upload and deploy binary |
| POST | `/api/v1/deploy/docker` | Deploy Docker Compose |
| POST | `/api/v1/deploy/script` | Execute shell script |
| POST | `/api/v1/deploy/rollback/:id` | Rollback to history version |
| GET | `/api/v1/deploy/history` | Deployment history (last 50) |
| GET | `/api/v1/deploy/history/:id/logs` | Deployment logs |
| **Deploy Configs** | | |
| GET | `/api/v1/deploy/configs` | List deploy configs |
| GET | `/api/v1/deploy/configs/:id` | Get deploy config |
| POST | `/api/v1/deploy/configs` | Create deploy config |
| PUT | `/api/v1/deploy/configs/:id` | Update deploy config |
| DELETE | `/api/v1/deploy/configs/:id` | Delete deploy config |
| POST | `/api/v1/deploy/configs/:id/execute` | Execute deploy config |
| POST | `/api/v1/deploy/configs/:id/to-dsl` | Convert config to DSL |
| POST | `/api/v1/deploy/configs/from-dsl` | Convert DSL to config |
| **DSL** | | |
| GET | `/api/v1/dsl/list` | List DSL configs |
| POST | `/api/v1/dsl/save` | Save DSL config (with validation) |
| POST | `/api/v1/dsl/execute/:id` | Execute DSL task |
| DELETE | `/api/v1/dsl/:id` | Delete DSL config |
| **Scheduler** | | |
| GET | `/api/v1/scheduler/list` | List scheduled tasks |
| GET | `/api/v1/scheduler/:id` | Get scheduled task |
| POST | `/api/v1/scheduler/create` | Create scheduled task |
| PUT | `/api/v1/scheduler/:id` | Update scheduled task |
| DELETE | `/api/v1/scheduler/:id` | Delete scheduled task |
| POST | `/api/v1/scheduler/:id/run` | Trigger task immediately |
| **Logs** | | |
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

Environment variables:
- `CONFIG_PATH` — Override config file path
- `PORT` — Override server port

## DSL Example

```yaml
name: "Production Deploy"
tasks:
  - type: java_deploy
    name: "deploy"
    params:
      target_path: "/opt/app/my-app.jar"
      start_cmd: "java -Xms512m -Xmx1024m -jar /opt/app/my-app.jar"
      stop_cmd: "pkill -f my-app.jar"
      health_check_url: "http://localhost:8080/health"

  - type: static_deploy
    name: "deploy"
    params:
      target_path: "/var/www/html"
```

## License

MIT
