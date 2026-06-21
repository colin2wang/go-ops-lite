# OpsLite Architecture & Design Document

> This document serves as the basis for project optimization and refactoring, covering system architecture, UI design, and feature specifications.

---

## 1. Project Overview

OpsLite is a lightweight automated operations tool built with Go backend + Vue 3 frontend, compiled into a **single executable** for offline/intranet environments.

**Core positioning:** Zero-dependency, single-binary, ready-to-use server management dashboard.

### Tech Stack

| Layer | Technology |
|------|---------|
| Backend Framework | Gin v1.12.0 |
| Database | SQLite (pure-Go, no CGO) |
| Authentication | JWT (HS256) + IP Rate Limiting |
| Real-time Communication | gorilla/websocket |
| System Monitoring | gopsutil v3 |
| Frontend Framework | Vue 3 (Composition API) |
| UI Component Library | Element Plus |
| Build Tool | Vite 5 |
| Internationalization | vue-i18n (5 languages) |
| Go Version | 1.25.0 |
| Node Version | Vite 5 |

---

## 2. System Architecture

### 2.1 Overall Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    Single Executable                     │
│                                                         │
│  ┌──────────────┐    ┌──────────────────────────────┐   │
│  │  Vue 3 SPA   │    │        Go Backend (Gin)       │   │
│  │  (go:embed)  │───▶│                                │   │
│  │  Port: 3000  │    │  ┌─────────┐  ┌──────────┐   │   │
│  │  (dev mode)  │    │  │  api/   │  │  auth/   │   │   │
│  └──────────────┘    │  └────┬────┘  └──────────┘   │   │
│                      │       │                        │   │
│                      │  ┌────▼────┐  ┌──────────┐   │   │
│                      │  │ service/│  │ config/  │   │   │
│                      │  └────┬────┘  └──────────┘   │   │
│                      │       │                        │   │
│                      │  ┌────▼────┐  ┌──────────┐   │   │
│                      │  │database/│  │  utils/  │   │   │
│                      │  └────┬────┘  └──────────┘   │   │
│                      │       │                        │   │
│                      │  ┌────▼────┐                   │   │
│                      │  │ SQLite  │                   │   │
│                      │  └─────────┘                   │   │
│                      └──────────────────────────────┘   │
└─────────────────────────────────────────────────────────┘
```

### 2.2 Package Structure

```
internal/
├── api/              # HTTP handlers (8 files)
│   ├── router.go         # Route registration, middleware
│   ├── auth.go           # Auth handlers
│   ├── deploy.go         # Deploy handlers
│   ├── deploy_config.go  # Deploy config CRUD + DSL conversion
│   ├── dsl.go            # DSL handlers
│   ├── monitor.go        # Monitor WebSocket
│   ├── scheduler.go      # Scheduled task CRUD
│   └── system.go         # System check
├── auth/             # Auth components (4 files)
│   ├── jwt.go            # JWT manager
│   ├── password.go       # Password generator
│   ├── rate_limiter.go   # IP rate limiter
│   └── secret_store.go   # Persistent secret storage
├── config/           # Config loader (1 file)
│   └── config.go         # YAML config parser
├── database/         # Database (1 file)
│   └── database.go       # SQLite connection + migrations
├── models/           # Data models (1 file)
│   └── models.go         # Struct definitions
├── service/          # Business logic (12 files)
│   ├── deploy.go         # Deploy orchestration (largest file ~560 lines)
│   ├── deploy_config.go  # Deploy config service + DSL conversion
│   ├── dsl.go            # DSL parser + executor
│   ├── monitor.go        # System monitoring
│   ├── scheduler.go      # Cron scheduler
│   ├── system.go         # Environment check
│   ├── cleanup.go        # Old data cleanup service
│   ├── process_unix.go   # Unix process management
│   ├── process_windows.go
│   ├── process_stop_unix.go
│   └── process_stop_windows.go
└── utils/            # Utility functions (2 files)
    ├── file.go           # File operations
    └── archive.go        # Archive extraction
```

### 2.3 Request Processing Flow

```
HTTP Request
    │
    ▼
┌─────────┐   ┌──────────┐   ┌─────────┐   ┌─────────┐
│  CORS   │──▶│ Recovery │──▶│  JWT    │──▶│ Handler │
│Middleware│   │Middleware│   │  Auth   │   │         │
└─────────┘   └──────────┘   └─────────┘   └────┬────┘
                                                 │
                                                 ▼
                                           ┌─────────┐
                                           │ Service │
                                           └────┬────┘
                                                 │
                                         ┌───────┼───────┐
                                         ▼       ▼       ▼
                                     ┌─────┐ ┌─────┐ ┌─────┐
                                     │ DB  │ │ OS  │ │ WS  │
                                     └─────┘ └─────┘ └─────┘
```

### 2.4 WebSocket Communication Flow

```
Frontend Page                       Backend Service
   │                                   │
   │  ── Connect ─────────────────▶    │  /api/v1/system/metrics?token=xxx
   │                                   │  /api/v1/logs/stream/:task_id
   │  ◀── JSON Data Stream ────────    │  Push metrics every 3s / real-time logs
   │                                   │
   │  ── Close ───────────────────▶    │  Cleanup subscribers
   │                                   │
```

---

## 3. UI Design

### 3.1 Login Page (`Login.vue`)

**Layout:** Full-screen dark gradient background + centered login card

```
┌─────────────────────────────────────┐
│                                     │
│         ┌─────────────────┐         │
│         │   OpsLite Login  │         │
│         │                 │         │
│         │  [Password    ]  │         │
│         │                 │         │
│         │   [  Login   ]   │         │
│         └─────────────────┘         │
│                                     │
└─────────────────────────────────────┘
```

- Single password input field (no username)
- JWT token stored in localStorage
- 401 auto-redirect back to login

### 3.2 Main Layout (`Layout.vue`)

**Layout:** Left sidebar + top bar + main content area

```
┌──────────┬──────────────────────────┐
│          │  ≡  │ Language  │ User ▼ │  ← Header
├──────────┼──────────────────────────┤
│          │                          │
│ ◉ System │                          │
│   Monitor│                          │
│          │       Main Content       │
│ ◎ Deploy │                          │
│          │                          │
│ ◎ Sched. │                          │
│   Tasks  │                          │
│          │                          │
│ ◎ Environ│                          │
│   ment   │                          │
└──────────┴──────────────────────────┘
```

- Dark sidebar, collapsible
- 4 navigation items: System Monitor, Deploy, Scheduled Tasks, Environment
- Top bar: collapse button + language selector + logout dropdown

### 3.3 Dashboard (`Dashboard.vue`)

```
┌──────────────────────────────────────────┐
│  ┌──────┐  ┌──────┐  ┌──────┐  ┌──────┐ │
│  │ CPU  │  │Memory│  │ Disk │  │ Net  │ │
│  │ 65%  │  │ 42%  │  │ 78%  │  │ ↑↓   │ │
│  │ ◉◉◉  │  │ ◉◉   │  │ ◉◉◉◉ │  │ 1.2G │ │
│  └──────┘  └──────┘  └──────┘  └──────┘ │
│                                          │
│  Recent Deployments                      │
│  ┌──────┬──────┬──────┬──────┬──────┐   │
│  │ Type │ Name │Status│ Time │Action│   │
│  ├──────┼──────┼──────┼──────┼──────┤   │
│  │ ...  │ ...  │ ...  │ ...  │Rollbk│   │
│  └──────┴──────┴──────┴──────┴──────┘   │
└──────────────────────────────────────────┘
```

- 4 metric cards: CPU, Memory, Disk, Network
- WebSocket real-time updates (every 3 seconds)
- Color coding: green (<60%), yellow (<80%), red (>=80%)
- Recent deployment history table + rollback action

### 3.4 Deploy Page (`Deploy.vue`)

```
┌─────────────────┬────────────────────────────────────┐
│ Deploy Configs  │  Add Config                        │
│                 │  [Form] [DSL]  [Save] [Cancel]     │
│ + Add Config    │                                     │
│                 │  Config Name: [___________]         │
│ ┌─────────────┐│  Type:         [JAR ▼]              │
│ │ Config A   ✓││  Target Path:  [/path/to/app]       │
│ ├─────────────┤│  Start Cmd:    [java -jar ...]      │
│ │ Config B    ││  Health Check  [http://...]          │
│ ├─────────────┤│  URL                                │
│ │ Config C    ││                                     │
│ └─────────────┘│  ── Deploy Type ──                  │
│                 │  Select File  [Select JAR File]     │
│                 │  Supports .jar files                │
│                 │                                     │
│                 │  [Start Deploy]                     │
└─────────────────┴────────────────────────────────────┘
```

- Split layout: config list + operation panel
- Form/DSL toggle for editing mode
- Supports 5 deploy types: JAR, static, binary, Docker, script
- File upload + real-time log streaming (WebSocket)
- Deploy history table + log viewer dialog + rollback

### 3.5 Deploy DSL Mode

```
┌─────────────────┬────────────────────────────────────┐
│ Deploy Configs  │  Add Config                        │
│                 │  [Form] [DSL]  [Save] [Cancel]     │
│ + Add Config    │                                     │
│                 │  [Form → DSL]  [DSL → Form]         │
│ ┌─────────────┐│                                     │
│ │ Config A   ✓││  name: ""                           │
│ ├─────────────┤│  tasks:                             │
│ │ Config B    ││    - type: static                   │
│ ├─────────────┤│      name: "deploy"                 │
│ │ Config C    ││      params:                        │
│ └─────────────┘│        target_path: "/opt/myapps"  │
│                 │                                     │
│                 │  ── Deploy Type ──                  │
│                 │  Select File  [Select Archive]      │
│                 │  Supports .zip, .tar.gz formats    │
└─────────────────┴────────────────────────────────────┘
```

- YAML editor with Form ↔ DSL bidirectional conversion
- Same deploy panel below the editor

### 3.6 Scheduled Tasks (`Scheduler.vue`)

```
┌──────────────────────────────────────────┐
│  Scheduled Tasks              [+New Task]│
│                                          │
│  ┌──────┬────────┬──────┬──────┬──────┐  │
│  │ ID   │ Task   │ Cron │Enabl.│Action│  │
│  ├──────┼────────┼──────┼──────┼──────┤  │
│  │  1   │ Backup │@daily│ ✓    │ Edit │  │
│  │      │        │      │      │ Del  │  │
│  │      │        │      │      │ Run  │  │
│  ├──────┼────────┼──────┼──────┼──────┤  │
│  │  2   │ Deploy │0 2 * │ ✓    │ Edit │  │
│  │      │        │  * * │      │ Del  │  │
│  └──────┴────────┴──────┴──────┴──────┘  │
│                                          │
│  ┌─ New Task Dialog ─────────────────┐   │
│  │ Task Name:    [___________]        │   │
│  │ Cron Expr:    [*/5 * * * * *]      │   │
│  │ Task Type:    [Select Deploy ▼]    │   │
│  │ Deploy Config:[Please select ▼]    │   │
│  │ Config (JSON):[{}]                │   │
│  │ Enabled:      [toggle]             │   │
│  │               [Cancel] [Save]      │   │
│  └────────────────────────────────────┘  │
└──────────────────────────────────────────┘
```

- Task list + enable/disable toggle
- Create/edit dialog: name, cron expression (6-field format), task type, deploy config reference, config JSON
- Manual trigger button

### 3.7 Environment Check (`System.vue`)

```
┌──────────────────────────────────────────┐
│  ── System Info ──                       │
│  OS: Linux amd64                         │
│                                          │
│  ── Disk Partitions ──                   │
│  ┌──────────┬──────┬──────┬──────┐       │
│  │Mount Point│Total │ Used │Usage│       │
│  ├──────────┼──────┼──────┼──────┤       │
│  │ /        │ 100G │ 78G  │ 78%  │       │
│  │ [████████░░] 78%                      │
│  └──────────┴──────┴──────┴──────┘       │
│                                          │
│  ── Dependency Check ──                  │
│  ┌──────┬────────┬────────┐              │
│  │ Dep. │ Status │ Version│              │
│  ├──────┼────────┼────────┤              │
│  │ Java │ ✓ Found│ 17.0.2 │              │
│  │ Nginx│ ✗ Not  │ -      │              │
│  │Unzip │ ✓ Found│ 6.0    │              │
│  └──────┴────────┴────────┘              │
└──────────────────────────────────────────┘
```

- System information display
- Disk partitions + usage progress bars
- Dependency detection table (auto-discovers java/nginx/unzip)

---

## 4. Feature Design

### 4.1 Authentication & Security

| Feature | Design |
|------|------|
| Password Generation | Random 16-char password generated on each startup, console output + clipboard copy |
| JWT Issuance | HS256 signing, configurable expiry days (default 7) |
| Rate Limiting | Per-IP login attempt tracking, 5 failures → 10-minute lockout |
| Route Protection | JWT middleware intercepts `/api/v1/*` (except `/auth/login`) |
| WebSocket Auth | Via query param `?token=` |
| Persistent Secrets | Admin password + JWT secret stored in `data/secrets.json` for restart persistence |
| Path Security | Path traversal protection during archive extraction |

### 4.2 Deploy Management

#### 4.2.1 Deploy Types

| Type | Function | Flow |
|------|------|------|
| **JAR** | Java application deployment | SHA256 verify → backup → stop process → replace file → start process → health check |
| **Static** | Web static files | SHA256 verify → extract → backup old directory → atomic swap |
| **Binary** | Executable files | SHA256 verify → backup → stop process → replace → chmod 0755 → start |
| **Docker** | Docker Compose | Extract → docker compose down → backup → replace → docker compose up -d |
| **Script** | Shell scripts | Upload file/inline content → write temp .sh → sh execute → stream output |

#### 4.2.2 Deploy Configs

Reusable deployment configurations with CRUD operations:

```yaml
# Deploy Config Structure
DeployConfig:
  id: 1
  name: "App Config Name"
  type: "jar|static|binary|docker|script"
  target_path: "/opt/app/app.jar"
  start_cmd: "java -jar /opt/app/app.jar"
  stop_cmd: "pkill -f app.jar"
  health_check_url: "http://localhost:8080/health"
  config_content: "Optional config content"
  dsl_content: "Auto-generated YAML DSL"
```

Deploy configs support bidirectional conversion between Form mode and DSL mode:

```yaml
# DSL representation of a deploy config
name: "App Config Name"
tasks:
  - type: jar
    name: "deploy"
    params:
      target_path: "/opt/app/app.jar"
      start_cmd: "java -jar /opt/app/app.jar"
      stop_cmd: "pkill -f app.jar"
      health_check_url: "http://localhost:8080/health"
```

#### 4.2.3 Deploy Flow

```
User uploads file
    │
    ▼
┌─────────────┐
│ Generate     │  (UUID)
│ Task ID      │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Return       │  (immediate return, async execution)
│ Task ID      │
└──────┬──────┘
       │
       ▼ (goroutine)
┌─────────────┐
│ Compute      │
│ SHA256       │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Create DB    │
│ Record       │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Backup       │
│ Existing     │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Stop Old     │  (platform-specific)
│ Process      │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Replace      │
│ File         │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Start New    │  (if applicable)
│ Process      │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Health Check │  (30 retries, 2s interval, 60s timeout)
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Update       │  success / failure
│ Status       │
└─────────────┘
```

#### 4.2.4 Rollback

Reads backup path from `deploy_history` table and copies backup files back to original path.

### 4.3 System Monitoring

| Metric | Data Source | Collection Frequency |
|------|---------|---------|
| CPU Overall Usage | gopsutil cpu.Percent | Every 3 seconds |
| CPU Per-Core Usage | gopsutil cpu.Percent(percpu) | Every 1 second (background cache) |
| Memory Usage | gopsutil mem.VirtualMemory | Every 3 seconds |
| Disk Partitions | gopsutil disk.Partitions + Usage | Every 3 seconds |
| Network Traffic | gopsutil net.IOCounters | Every 3 seconds |

**WebSocket Push Format:**

```json
{
  "cpu": {
    "overall": 65.2,
    "cores": [70.1, 60.3, 65.2, 59.8]
  },
  "memory": {
    "total": 8589934592,
    "used": 3612844032,
    "available": 4977090560,
    "used_percent": 42.1
  },
  "disk": {
    "partitions": [
      {"mount_point": "/", "total": 107374182400, "used": 83754106880, "free": 23620075520, "used_percent": 78.0}
    ]
  },
  "network": {
    "bytes_sent": 1234567890,
    "bytes_recv": 9876543210,
    "packets_sent": 1234567,
    "packets_recv": 9876543
  }
}
```

Metrics are also persisted to `metrics_history` table for historical queries via `/api/v1/system/metrics/history`.

### 4.4 DSL Task Orchestration

YAML DSL configuration format:

```yaml
tasks:
  - type: java_deploy        # Task type
    name: user-service       # Task name
    target: /opt/app/app.jar # Target path
    start_cmd: "java -jar /opt/app/app.jar"  # Start command
    stop_cmd: "pkill -f app.jar"             # Stop command
    health_check: "http://localhost:8080/health"  # Health check

  - type: static_deploy
    name: web-frontend
    target: /opt/nginx/html
    backup: true
```

Supported task types:
- `java_deploy` → calls `DeployService.DeployJar`
- `static_deploy` → calls `DeployService.DeployStatic`

### 4.5 Scheduled Tasks

| Feature | Description |
|------|------|
| Cron Expression | Full 6-field format (sec min hour day month week) via robfig/cron/v3 |
| Task Types | `deploy` (execute a deploy config), `dsl` (execute DSL content) |
| Execution Mechanism | Cron-based scheduling, checked every minute |
| Config Reference | `deploy` type references a `deploy_config_id`; `dsl` type embeds `dsl_content` |
| Persistence | Tasks registered/unregistered on enable/disable toggle |

### 4.6 Data Cleanup

| Feature | Description |
|------|------|
| CleanupService | Runs on startup, cleans old data |
| Task Logs | Removed after 30 days (configurable) |
| Deploy History | Removed after 30 days |
| Deploy Backups | Keeps latest 5 backups per config |

### 4.7 Logging System

- **Dual-write output**: stdout + daily log file (`logs/` directory)
- **Deploy logs**: Stored in `task_logs` table, streamed via WebSocket in real-time
- **Log subscriber management**: `DeployService` maintains `taskID → []*websocket.Conn` mapping

---

## 5. Database Design

### 5.1 ER Diagram

```
┌─────────────────┐     ┌──────────────────┐
│  deploy_history │     │  deploy_configs   │
├─────────────────┤     ├──────────────────┤
│ id (PK)         │     │ id (PK)          │
│ type            │     │ name             │
│ name            │     │ type             │
│ version         │     │ target_path      │
│ file_path       │     │ start_cmd        │
│ backup_path     │     │ stop_cmd         │
│ hash            │     │ health_check_url │
│ status          │     │ config_content   │
│ logs            │     │ dsl_content      │
│ created_at      │     │ created_at       │
└─────────────────┘     │ updated_at       │
                        └──────────────────┘

┌─────────────────┐     ┌──────────────────┐
│   task_logs     │     │ scheduled_tasks  │
├─────────────────┤     ├──────────────────┤
│ id (PK)         │     │ id (PK)          │
│ task_id         │     │ name             │
│ level           │     │ cron_expr        │
│ message         │     │ type             │
│ created_at      │     │ config           │
└─────────────────┘     │ enabled          │
                        │ created_at       │
┌─────────────────┐     └──────────────────┘
│  dsl_configs    │
├─────────────────┤     ┌──────────────────┐
│ id (PK)         │     │ metrics_history  │
│ name            │     ├──────────────────┤
│ content         │     │ id (PK)          │
│ created_at      │     │ cpu_usage        │
│ updated_at      │     │ mem_usage        │
└─────────────────┘     │ disk_usage       │
                        │ net_sent         │
                        │ net_recv         │
                        │ created_at       │
                        └──────────────────┘
```

### 5.2 Table Schema

| Table | Purpose | Key Fields |
|------|------|---------|
| `deploy_history` | Deployment history records | task_id, type, name, status, hash, file_path, backup_path |
| `deploy_configs` | Reusable deploy configurations | name, type, target_path, start_cmd, stop_cmd, health_check_url, dsl_content |
| `task_logs` | Task execution logs | task_id, level, message |
| `dsl_configs` | DSL configurations | name, content (YAML) |
| `scheduled_tasks` | Scheduled tasks | name, cron_expr, type, config, enabled |
| `metrics_history` | System metrics snapshots | cpu_usage, mem_usage, disk_usage, net_sent, net_recv |

---

## 6. API Design

### 6.1 Auth API

| Method | Path | Description |
|------|------|------|
| `POST` | `/api/v1/auth/login` | Login, returns JWT |

**Request:** `{"password": "xxx"}`
**Response:** `{"token": "eyJ..."}`

### 6.2 System API

| Method | Path | Description |
|------|------|------|
| `GET` | `/api/v1/system/check` | Environment check report |
| `WS` | `/api/v1/system/metrics?token=` | Real-time metrics stream |
| `GET` | `/api/v1/system/metrics/history` | Historical metrics (hours param) |

### 6.3 Deploy API

| Method | Path | Description |
|------|------|------|
| `POST` | `/api/v1/deploy/jar` | Deploy JAR |
| `POST` | `/api/v1/deploy/static` | Deploy static resources |
| `POST` | `/api/v1/deploy/binary` | Deploy binary |
| `POST` | `/api/v1/deploy/docker` | Deploy Docker Compose |
| `POST` | `/api/v1/deploy/script` | Execute script |
| `POST` | `/api/v1/deploy/rollback/:id` | Rollback |
| `GET` | `/api/v1/deploy/history` | History (last 50 records) |
| `GET` | `/api/v1/deploy/history/:id/logs` | Deploy logs |
| `WS` | `/api/v1/logs/stream/:task_id` | Real-time log stream |

### 6.4 Deploy Config API

| Method | Path | Description |
|------|------|------|
| `GET` | `/api/v1/deploy/configs` | List |
| `GET` | `/api/v1/deploy/configs/:id` | Get detail |
| `POST` | `/api/v1/deploy/configs` | Create |
| `PUT` | `/api/v1/deploy/configs/:id` | Update |
| `DELETE` | `/api/v1/deploy/configs/:id` | Delete |
| `POST` | `/api/v1/deploy/configs/:id/execute` | Execute deploy config |
| `POST` | `/api/v1/deploy/configs/:id/to-dsl` | Convert config to DSL |
| `POST` | `/api/v1/deploy/configs/from-dsl` | Convert DSL to config |

### 6.5 DSL API

| Method | Path | Description |
|------|------|------|
| `GET` | `/api/v1/dsl/list` | List |
| `POST` | `/api/v1/dsl/save` | Save (with validation) |
| `POST` | `/api/v1/dsl/execute/:id` | Execute |
| `DELETE` | `/api/v1/dsl/:id` | Delete |

### 6.6 Scheduler API

| Method | Path | Description |
|------|------|------|
| `GET` | `/api/v1/scheduler/list` | List |
| `GET` | `/api/v1/scheduler/:id` | Get detail |
| `POST` | `/api/v1/scheduler/create` | Create |
| `PUT` | `/api/v1/scheduler/:id` | Update |
| `DELETE` | `/api/v1/scheduler/:id` | Delete |
| `POST` | `/api/v1/scheduler/:id/run` | Manual execution |

---

## 7. Configuration

### 7.1 Config File Structure (`configs/config.yaml`)

```yaml
server:
  port: 8080
  host: "0.0.0.0"

jwt:
  secret: ""              # Empty = auto-generate on each boot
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

### 7.2 Environment Variables

| Variable | Description |
|------|------|
| `CONFIG_PATH` | Config file path (overrides default `configs/config.yaml`) |
| `PORT` | Server port (overrides config file) |

### 7.3 Persistent Secrets

On first startup, a random admin password and JWT secret are generated and stored in `data/secrets.json`. On subsequent startups, these persisted secrets are loaded automatically.

---

## 8. Build & Deployment

### 8.1 Build Flow (`build.ps1`)

```
1. npm install + npm run build (frontend)
    │
    ▼
2. Copy configs/ to dist/configs/
    │
    ▼
3. go build (CGO_ENABLED=0, cross-platform)
    │
    ▼
4. Output executable + report file size
```

### 8.2 Supported Platforms

| Platform | GOOS | GOARCH |
|------|------|--------|
| win64 | windows | amd64 |
| win32 | windows | 386 |
| winarm64 | windows | arm64 |
| linux64 | linux | amd64 |
| linux32 | linux | 386 |
| linuxarm64 | linux | arm64 |
| linuxarm | linux | arm |
| mac64 | darwin | amd64 |
| macarm64 | darwin | arm64 |

### 8.3 Deployment

```bash
# Direct run (auto-start, generate password, open browser)
./opslite

# Custom config file
CONFIG_PATH=/path/to/config.yaml ./opslite

# Custom port
PORT=9090 ./opslite
```

---

## 9. Key Design Patterns

| Pattern | Implementation |
|------|------|
| Single Binary | `go:embed` compiles Vue frontend into Go binary |
| Async Deploy | Handler returns Task ID immediately, work runs in goroutine |
| Backup First | Auto-backup existing files before every deploy |
| SHA256 Integrity | File hash computed during deploy, stored in history |
| Platform Adaptive | Build tags separate Unix/Windows process management |
| Zero CGO | Uses `modernc.org/sqlite` pure-Go implementation |
| WebSocket Pub/Sub | Logs distributed to all connected clients via subscriber pattern |
| Graceful Shutdown | SIGINT/SIGTERM signal handling, 10-second timeout |
| Secret Persistence | Admin password + JWT secret saved to disk for restart persistence |
| Form/DSL Duality | Deploy configs editable in both form and YAML DSL modes |
