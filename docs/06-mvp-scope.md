# 06 — MVP 范围

**日期:** 2026-05-11
**状态:** 基于 17 轮深度访谈 + 竞品调研 + ralplan 共识

---

## MVP 定义

AutoForge V2 MVP 是一个 Go 单二进制 CLI 工具，提供 Codex 增强的 6 个核心能力：

1. 状态机驱动的项目编排
2. 事件日志 append-only 记忆
3. 深度访谈 + Spec 生成
4. Dependency-first plan 生成
5. 3 级 Verification Gateway
6. 5 行人类确认卡

---

## Must Have (MVP Ship)

### Orchestration Core
- [ ] 11 状态明确的状态机 (IDLE through ABORTED)
- [ ] 所有定义的状态转换 (包括 RUNNING → RUNNING 自主自循环)
- [ ] 8-class failure taxonomy with per-class recovery
- [ ] 每次状态转换记录到 event log
- [ ] 所有状态转换在 MCP 模式下由 sync.Mutex 保护

### Memory Kernel
- [ ] JSONL append-only event log
- [ ] SHA-256 hash chain (sequential IDs, Checksum, PrevHash)
- [ ] 原子写入协议: O_APPEND + fsync
- [ ] 启动恢复: hash chain 验证, 尾部截断, 事件重放
- [ ] State files (projections from event log)
- [ ] 1-2 级 memory retention (审计账本 + 热工作记忆)

### CLI
- [ ] `autoforge version` — 版本信息
- [ ] `autoforge init` — 项目初始化
- [ ] `autoforge interview` — 启动 deep interview
- [ ] `autoforge plan` — 生成 Task DAG
- [ ] `autoforge run` — 启动状态机
- [ ] `autoforge status` — 查看当前状态
- [ ] `autoforge verify` — 运行 gate checks
- [ ] `autoforge log` — 查看 event log
- [ ] `autoforge mcp` — 启动 MCP server

### MCP Server
- [ ] MCP server 启动/停止
- [ ] Tool definitions: `task.dispatch`, `task.complete`, `status`, `verify.run`
- [ ] JSON-RPC 消息处理
- [ ] 并发请求由 sync.Mutex 串行化

### Spec Engine
- [ ] 基本的 deep interview flow (convergence-budgeted)
- [ ] 双格式输出 (JSON schema + human summary)
- [ ] Spec Readiness Gate (8 criteria)
- [ ] 收敛检测 (2 consecutive rounds no new P0/P1 entities)

### Plan & Task Engine
- [ ] Dependency-first DAG 构建
- [ ] 拓扑排序
- [ ] Task 验证 (8 rules)
- [ ] Plan Readiness Gate (8 criteria)
- [ ] DAG 约束执行 (5-12 tasks/phase, critical path ≤8-10, max 4 levels)

### Verification Gateway
- [ ] 10 hard block 检查
- [ ] 5 结果状态 (VERIFIED/FAILED/ADVISORY/NOT VERIFIED/REQUIRES HUMAN)
- [ ] Advisory flags 生成 (不阻断)
- [ ] Basic drift detection (spec ↔ plan consistency)

### Confirmation Surface
- [ ] 5 行 DecisionCard 结构
- [ ] Green 折叠 / Yellow+Red 默认展示
- [ ] 可展开 evidence（至少 diff summary + acceptance checklist + test logs）
- [ ] 人类决策选项: Approve / Revise / Block
- [ ] Decision card lifecycle: CREATED → PRESENTED → PENDING → RESOLVED/EXPIRED

### 项目基础设施
- [ ] Go module (go.mod)
- [ ] 完整目录结构
- [ ] README 指导首次运行
- [ ] `go test ./...` 可运行
- [ ] CLI help 文本完整

---

## Should Have (MVP if time permits)

- [ ] Git backend (git commit 关联到 event ID)
- [ ] Decision card timeout + escalation
- [ ] Spec delta 生成
- [ ] `autoforge log --verbose` 详细日志查看
- [ ] `autoforge verify --all` 全量重新验证
- [ ] Event log 从 scratch 重放的集成测试
- [ ] `autoforge init --from-existing` 对已有项目的 adapter

---

## Won't Have (Post-MVP)

- [ ] SQLite query layer
- [ ] 多 agent 并行执行
- [ ] 多 Codex 实例协调
- [ ] Web UI / TUI dashboard
- [ ] VS Code extension
- [ ] Embedding-based semantic search over memory
- [ ] 多用户 / 实时协作
- [ ] CI/CD pipeline 集成
- [ ] Cloud / remote Codex dispatch
- [ ] Plugin system (MCP 工具可扩展性)
- [ ] 自定义 gate check 插件
- [ ] 跨项目 memory 共享
- [ ] Performance profiling / benchmarking suite
- [ ] i18n / 多语言支持
- [ ] Air-gapped / offline mode

---

## MVP 成功标准

1. 用户可以运行 `autoforge init` 并完成一个 deep interview
2. 系统从 interview 结果生成 spec
3. 用户批准 plan, 系统 dispatch 至少一个 task
4. Task 完成后, gateway 收集 evidence 并通过/不通过
5. 系统展示 5 行 decision card
6. 重启后状态不丢失, event log 可验证

---

## MVP 阶段划分

| Phase | 内容 | 预计文件数 |
|-------|------|-----------|
| **Phase 0** | 仓库骨架: go.mod, 目录结构, config, README, `autoforge version` | 8-10 |
| **Phase 1** | Event Log + State Machine + Shared Types | 8-10 |
| **Phase 2** | CLI command tree + MCP server skeleton | 10-12 |
| **Phase 3** | Spec Engine (interview + readiness gate) | 8-10 |
| **Phase 4** | Plan & Task Engine (DAG + validation + readiness gate) | 8-10 |
| **Phase 5** | Verification Gateway + Confirmation Surface | 10-12 |
| **Phase 6** | Integration: end-to-end flow, main.go wiring, tests | 8-10 |
| **Total** | | ~55-65 Go source files |
