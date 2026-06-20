# OpsLite 任务清单

## 已完成

- [x] 项目骨架搭建（目录结构、go.mod）
- [x] 认证系统（随机密码生成、JWT 签发/验证、IP 限流）
- [x] 配置文件加载（config.yaml → Go 结构体）
- [x] SQLite 持久化（migrate、deploy_history/dsl_configs/task_logs/scheduled_tasks 四张表）
- [x] 系统监控（gopsutil CPU/内存/磁盘/网络 + WebSocket 推送）
- [x] JAR 部署（上传、备份、停服、启动、健康检查）
- [x] 静态资源部署（上传、解压、原子替换）
- [x] 回滚功能（从备份恢复）
- [x] DSL 引擎（YAML 解析、执行 java_deploy/static_deploy）
- [x] WebSocket 日志推送
- [x] 环境检测（OS、磁盘、依赖检查）
- [x] 前端登录页（密码输入、JWT 存储、路由守卫）
- [x] 前端仪表盘（实时指标、部署历史、回滚按钮）
- [x] 前端部署管理（JAR/静态资源上传、实时日志）
- [x] 前端 DSL 配置（列表、YAML 编辑、模板、执行）
- [x] 前端环境检测（系统信息、磁盘、依赖表格）
- [x] 优雅停机（SIGINT/SIGTERM 信号捕获、等待请求完成）
- [x] 部署历史 API（GET /deploy/history）
- [x] 定时任务调度（cron 调度器、CRUD API、手动触发）
- [x] DSL 配置删除接口（DELETE /dsl/:id）
- [x] 文件完整性校验（部署时计算 SHA256 并存储）
- [x] go:embed 嵌入前端到二进制
- [x] Windows 进程停止适配（taskkill 替代 pkill）
- [x] 前端定时任务管理页面（CRUD、启用/禁用、手动触发）

## 未完成

（所有核心功能已完成）
