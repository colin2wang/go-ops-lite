# Changelog

All notable changes to OpsLite are documented in this file.

## [0.1.0] - 2026-06-20

### Added

- **Authentication System**
  - Runtime-generated 16-char random admin password
  - JWT-based session management (HS256, 7-day expiry)
  - IP rate limiting (5 failed attempts → 10-minute lockout)
  - Persistent secret storage (`data/secrets.json`) for restart survival
  - Auto-copy password to clipboard on Windows

- **System Monitoring**
  - Real-time CPU, memory, disk, and network metrics via WebSocket
  - Per-core CPU usage tracking (background 1-second cache)
  - Metrics history persistence and retrieval API (`/api/v1/system/metrics/history`)
  - Color-coded dashboard gauges (green/yellow/red)

- **Deployment Engine**
  - JAR deployment: upload → SHA256 verify → backup → stop → replace → start → health check
  - Static resource deployment: upload → extract (zip/tar.gz) → atomic swap
  - Binary deployment: upload → backup → stop → replace → chmod 0755 → start
  - Docker Compose deployment: extract → down → backup → replace → up -d
  - Script deployment: upload/inline → write .sh → execute → stream logs
  - One-click rollback from backup history
  - SHA256 file integrity verification on all deploys

- **Deploy Configurations**
  - CRUD API for reusable deploy configs (`/api/v1/deploy/configs`)
  - Form and DSL dual editing modes with bidirectional conversion
  - Execute deploy configs directly from saved configurations

- **DSL Engine**
  - YAML-based task orchestration (`java_deploy`, `static_deploy`)
  - DSL config CRUD with validation
  - Form ↔ DSL conversion endpoints

- **Scheduled Tasks**
  - Full 6-field cron expression support (robfig/cron/v3)
  - Task types: `deploy` (config-based), `dsl` (content-based)
  - CRUD API with enable/disable toggle
  - Manual trigger endpoint

- **Environment Check**
  - OS information, disk partitions with usage bars
  - Auto-detection of dependencies (java, nginx, unzip, etc.)

- **Data Management**
  - Automatic cleanup service: old task logs, deploy history, and backups
  - Configurable retention periods

- **Frontend (Vue 3)**
  - Login page with dark theme
  - Dashboard with real-time monitoring gauges
  - Deploy page with Form/DSL mode toggle
  - Scheduled tasks management with CRUD dialog
  - Environment check page
  - Internationalization (5 languages): English, Chinese, Japanese, Korean, German

- **Infrastructure**
  - Single binary deployment via `go:embed`
  - Cross-platform build script (`build.ps1`) supporting 9 platforms
  - Graceful shutdown (SIGINT/SIGTERM, 10s timeout)
  - Dual logging: stdout + daily log files
  - CORS middleware
  - Health check endpoint (`/health`)
  - Windows auto-browser launch (Edge)

### Database Tables

| Table | Purpose |
|-------|---------|
| `deploy_history` | Deployment history records |
| `deploy_configs` | Reusable deploy configurations |
| `task_logs` | Task execution logs |
| `dsl_configs` | DSL configurations |
| `scheduled_tasks` | Scheduled tasks |
| `metrics_history` | System metrics snapshots |

### API Endpoints

- **Auth**: `POST /api/v1/auth/login`
- **System**: `GET /api/v1/system/check`, `WS /api/v1/system/metrics`, `GET /api/v1/system/metrics/history`
- **Deploy**: `POST /api/v1/deploy/{jar|static|binary|docker|script}`, `POST /api/v1/deploy/rollback/:id`, `GET /api/v1/deploy/history`, `GET /api/v1/deploy/history/:id/logs`
- **Deploy Configs**: `GET|POST /api/v1/deploy/configs`, `GET|PUT|DELETE /api/v1/deploy/configs/:id`, `POST /api/v1/deploy/configs/:id/{execute|to-dsl}`, `POST /api/v1/deploy/configs/from-dsl`
- **DSL**: `GET /api/v1/dsl/list`, `POST /api/v1/dsl/save`, `POST /api/v1/dsl/execute/:id`, `DELETE /api/v1/dsl/:id`
- **Scheduler**: `GET /api/v1/scheduler/list`, `GET|POST /api/v1/scheduler/{:id|create}`, `PUT|DELETE /api/v1/scheduler/:id`, `POST /api/v1/scheduler/:id/run`
- **Logs**: `WS /api/v1/logs/stream/:task_id`

### Dependencies

| Package | Version | Purpose |
|---------|---------|---------|
| Go | 1.25.0 | Runtime |
| Gin | v1.12.0 | HTTP framework |
| gopsutil | v3.23.10 | System monitoring |
| gorilla/websocket | v1.5.1 | WebSocket |
| golang-jwt | v5.2.0 | JWT auth |
| robfig/cron | v3.0.1 | Cron scheduling |
| modernc.org/sqlite | v1.52.0 | SQLite (pure-Go) |
| vue-i18n | - | Frontend i18n |
| Element Plus | - | UI components |
| Vite | 5 | Frontend build |

### Supported Platforms

| Platform | GOOS | GOARCH |
|----------|------|--------|
| win64 | windows | amd64 |
| win32 | windows | 386 |
| winarm64 | windows | arm64 |
| linux64 | linux | amd64 |
| linux32 | linux | 386 |
| linuxarm64 | linux | arm64 |
| linuxarm | linux | arm |
| mac64 | darwin | amd64 |
| macarm64 | darwin | arm64 |
