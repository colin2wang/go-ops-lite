# OpsLite Task Checklist

## Completed

- [x] Project skeleton setup (directory structure, go.mod)
- [x] Auth system (random password generation, JWT sign/verify, IP rate limiting)
- [x] Config file loading (config.yaml -> Go struct)
- [x] SQLite persistence (migrations, deploy_history/dsl_configs/task_logs/scheduled_tasks tables)
- [x] System monitoring (gopsutil CPU/memory/disk/network + WebSocket push)
- [x] JAR deployment (upload, backup, stop, start, health check)
- [x] Static resource deployment (upload, extract, atomic swap)
- [x] Rollback (restore from backup)
- [x] DSL engine (YAML parsing, execute java_deploy/static_deploy)
- [x] WebSocket log streaming
- [x] Environment check (OS, disk, dependency detection)
- [x] Frontend login page (password input, JWT storage, route guard)
- [x] Frontend dashboard (real-time metrics, deploy history, rollback button)
- [x] Frontend deploy management (JAR/static resource upload, real-time logs)
- [x] Frontend DSL config (list, YAML editor, templates, execute)
- [x] Frontend environment check (system info, disk, dependency table)
- [x] Graceful shutdown (SIGINT/SIGTERM signal handling, wait for in-flight requests)
- [x] Deploy history API (GET /deploy/history)
- [x] Scheduled task scheduling (cron scheduler, CRUD API, manual trigger)
- [x] DSL config delete endpoint (DELETE /dsl/:id)
- [x] File integrity check (SHA256 hash computed and stored during deploy)
- [x] go:embed frontend into binary
- [x] Windows process stop adaptation (taskkill instead of pkill)
- [x] Frontend scheduled task management page (CRUD, enable/disable, manual trigger)

## Pending

All core features completed.
