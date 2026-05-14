# 01 — 项目全景图

**日期:** 2026-05-11
**状态:** 基于 17 轮深度访谈 + 竞品调研 + ralplan 共识

---

## 1. 项目目标

构建一个 Codex-first 的外部 AI Harness，增强 Codex 在大型项目中的：

- 需求澄清（deep interview → 结构化 Spec）
- Spec 演进（渐进式 Spec + 动态全景图更新）
- 任务切片（dependency-first DAG 拆分）
- 阶段门禁（3 级自动验证 + 人类确认）
- 记忆沉淀（append-only event log + 事件溯源）
- 长期持续推进（状态机自循环, 防止漂移/幻觉/重复）

**核心一句话:** "State-machine-driven execution, memory-backed continuity, human-gated decisions, Codex-powered implementation."

## 2. 非目标

- 不替代 Codex 或任何 coding agent
- 不做模型反代/API 包装/绕过套餐限制
- MVP 不做多 agent 并行
- MVP 不做 Web UI / VS Code 扩展
- 不支持 Codex 以外的 coding agent
- 不做 embedding-based semantic search
- 不做实时协作/多用户

## 3. 用户角色

- **Developer:** 使用 autoforge CLI 管理项目生命周期。参与 deep interview，在 gate 点审阅 decision card，批准/修订/阻断状态转换。
- **Codex (Executor):** 通过 MCP + CLI tools 被调用。执行 state machine dispatch 的 task。不是"用户"，是执行器。

## 4. 核心使用场景

1. **项目初始化 (autoforge init):** 创建 `.autoforge/` 目录，初始化 event log，启动 Spec interview。
2. **深度访谈 (autoforge interview):** convergence-budgeted 苏格拉底式访谈，输出结构化 Spec。
3. **计划生成 (autoforge plan):** 从 Spec 构建 dependency-first DAG，通过 Plan Readiness Gate 后锁定任务队列。
4. **执行调度 (autoforge run):** 状态机自主 dispatch task 给 Codex，收集 evidence，在 phase gate 处暂停等待人类确认。
5. **状态查看 (autoforge status):** 查看当前 phase、active tasks、gate 状态、最近的 decision cards。
6. **证据审查 (autoforge verify):** 运行 gate checks，展示 evidence，render decision card。
7. **日志查询 (autoforge log):** 查看 event log 中的事件、决策、失败记录。
8. **MCP 服务模式 (autoforge mcp):** 启动 MCP server，Codex 通过 MCP 协议调用 tool definitions。

## 5. 系统边界

```
┌──────────────────────────────────────────────┐
│                  AutoForge V2                │
│                                              │
│  ┌──────────┐  ┌──────────┐  ┌───────────┐  │
│  │   Spec   │  │   Plan   │  │  Verify   │  │
│  │  Engine  │─▶│  Engine  │─▶│  Gateway  │  │
│  └──────────┘  └──────────┘  └───────────┘  │
│        │              │             │        │
│        └──────────────┼─────────────┘        │
│                       ▼                      │
│             ┌─────────────────┐              │
│             │  Orchestration  │              │
│             │      Core       │              │
│             │ (State Machine) │              │
│             └─────────────────┘              │
│                │          │                  │
│         ┌──────┘          └──────┐           │
│         ▼                        ▼           │
│  ┌──────────┐           ┌────────────┐       │
│  │  Memory  │           │ Confirmation│       │
│  │  Kernel  │           │  Surface    │       │
│  └──────────┘           └────────────┘       │
│         │                        │           │
└─────────┼────────────────────────┼───────────┘
          │                        │
    ┌─────┴─────┐            ┌─────┴─────┐
    │ Event Log │            │ Decision  │
    │ State     │            │ Cards     │
    │ Git       │            │ Display   │
    └───────────┘            └───────────┘
          ▲
          │ MCP + CLI
    ┌─────┴─────┐
    │   Codex   │
    │   (外部)   │
    └───────────┘
```

## 6. 主要模块

| 模块 | 路径 | 职责 |
|------|------|------|
| Orchestration Core | `internal/core/` | 11 状态机, 8-class failure taxonomy, 状态转换控制 |
| Spec Engine | `internal/spec/` | 深度访谈, 双格式输出, Spec Readiness Gate, 全景图管理 |
| Plan & Task Engine | `internal/plan/` | Dependency-first DAG, 8 条任务规则, Plan Readiness Gate |
| Verification Gateway | `internal/verify/` | 3 级验证, 5 结果状态, 10 hard blocks, 10 advisory flags |
| Memory Kernel | `internal/memory/` | Event log (JSONL), state files, git backend, hash chain |
| Confirmation Surface | `internal/confirm/` | 5 行决策卡, 8 确认质量指标, 展开式证据 |
| CLI Entry | `cmd/autoforge/` | cobra 命令树, MCP server 启动 |
| MCP Server | `internal/mcp/` | MCP 协议实现, tool definitions, JSON-RPC |
| Config | `internal/config/` | YAML 配置加载, 默认值, 验证 |
| Shared Types | `pkg/types/` | 所有模块共享的数据结构 |

## 7. 模块之间的数据流

```
User Input → CLI → Spec Engine → SpecHandoffPacket
                                    │
                                    ▼
                            Plan Engine → Task DAG
                                    │
                                    ▼
                          Orchestration Core
                           (State Machine)
                                    │
                          ┌─────────┼──────────┐
                          ▼         ▼          ▼
                      Memory    Codex       Verify
                      Kernel   Dispatch    Gateway
                          │         │          │
                          │         ▼          │
                          │    Evidence        │
                          │         │          │
                          └─────────┼──────────┘
                                    ▼
                            Gate Results
                                    │
                                    ▼
                          Confirmation Surface
                                    │
                                    ▼
                              Decision Card
                                    │
                                    ▼
                              Human Decision
                                    │
                                    ▼
                     State Machine (next transition)
```

## 8. 模块之间的控制流

控制流由 Orchestration Core 的状态机驱动。各模块是"被调用者"，不主动驱动流程：

```
State Machine
  ├── IDLE → start → RUNNING
  ├── RUNNING → task_complete → RUNNING (autonomous loop)
  ├── RUNNING → phase_complete → HUMAN_REQUIRED
  ├── RUNNING → task_failed → FAILED_CLASSIFIED
  │     ├── Class 1-2 → RETRYING / FIX_TASK_CREATED → RUNNING
  │     ├── Class 3 → BLOCKED → HUMAN_REQUIRED
  │     ├── Class 4-5 → REPLAN_REQUIRED → HUMAN_REQUIRED
  │     ├── Class 6 → SPEC_REVISION_REQUIRED → HUMAN_REQUIRED
  │     ├── Class 7 → HUMAN_REQUIRED (STOP, no auto-recovery)
  │     └── Class 8 → HUMAN_REQUIRED (STOP, no auto-recovery)
  ├── HUMAN_REQUIRED → human_decision → RUNNING / BLOCKED / ABORTED
  └── RUNNING → all_done → RECOVERED
        └── RECOVERED → session_start → IDLE
```

## 9. 关键状态机

见 `docs/04-state-and-memory.md` 完整定义。核心状态: IDLE, RUNNING, FAILED_CLASSIFIED, RETRYING, FIX_TASK_CREATED, REPLAN_REQUIRED, SPEC_REVISION_REQUIRED, HUMAN_REQUIRED, BLOCKED, RECOVERED, ABORTED (11 个).

## 10. 关键数据结构

见 `docs/04-state-and-memory.md` 和 `docs/03-module-map.md`.

## 11. 关键文件目录

```
.
├── cmd/autoforge/main.go
├── internal/
│   ├── core/          (state machine, interfaces, orchestrator)
│   ├── spec/           (interview engine, readiness gate)
│   ├── plan/           (DAG builder, task validator)
│   ├── verify/         (gate checks, drift detection)
│   ├── memory/         (event log, state files, git backend)
│   ├── confirm/        (decision card renderer)
│   ├── mcp/            (MCP server, tool definitions)
│   └── config/         (YAML config)
├── pkg/types/          (shared data structures)
├── docs/               (设计文档)
├── specs/              (项目 spec 文件)
├── plans/              (实施计划文件)
└── .autoforge/         (运行时状态目录)
    ├── event.log       (JSONL append-only)
    ├── state/          (state file snapshots)
    └── config.yaml     (项目配置)
```

## 12. 关键命令

| 命令 | 功能 |
|------|------|
| `autoforge init` | 初始化项目，创建 .autoforge/ 目录 |
| `autoforge interview` | 启动 deep interview |
| `autoforge plan` | 从 Spec 生成 Task DAG |
| `autoforge run` | 启动状态机，开始调度 |
| `autoforge status` | 查看当前状态 |
| `autoforge verify` | 运行 gate checks |
| `autoforge log` | 查看 event log |
| `autoforge mcp` | 启动 MCP server |
| `autoforge version` | 版本信息 |

## 13. 与 Codex 的交互方式

- **MCP (Model Context Protocol):** `autoforge mcp` 启动 server, Codex 作为 MCP client 连接。Tool definitions: `task.dispatch`, `task.complete`, `status`, `verify.run`
- **CLI tools:** Codex 通过 MCP 调用 autoforge CLI 子命令, 获取状态、提交 evidence、触发 gate check
- **Repo-local operator package（v0.6.0）:** AutoForge 提供可脚手架化的 Codex plugin / hook templates / role presets，用于人工审查后手动安装到操作员环境。
- **显式脚手架与诊断命令（v0.6.0）:** `autoforge codex scaffold --out <dir>` 只写入操作者指定目录且默认拒绝 `$HOME/.codex/**`；`autoforge codex doctor` 默认只做被动只读检查，主动 Codex 探测需显式 `--active-probe`。
- **边界仍然保守:** 不自动写 `~/.codex/**`，不创建 `--codex-home`，不把 AutoForge 变成产品内建多 agent scheduler，不依赖 `gh` / GitHub API，不做发布自动化或自动批准发布。

## 14. 与 Git 的交互方式

- Git 是 Memory Kernel 的可选 versioned audit 层
- 每次 spec version change, plan version change, decision record 触发 git commit
- Event ID 在 commit message 中引用以实现 traceability
- Git 不可用时系统降级运行，不丢失核心功能（event log 仍是 source of truth）
- `--no-git` flag 允许显式跳过 git 集成

## 15. 与本地文件系统的交互方式

- `.autoforge/` 目录在项目根目录下
- Event log: JSONL append-only 文件
- State files: JSON/YAML 快照文件
- Config: `.autoforge/config.yaml`
- Specs/Plans: 人类可读的 Markdown 文件在 `specs/` 和 `plans/` 目录

## 16. 与可选外部工具的交互方式

- **SQLite:** post-MVP 可选, 作为 event log 的 query 加速层
- **LSP:** post-MVP, 用于代码质量检查
- **Codex CLI:** 第一阶段执行器 (`codex exec`)

## 17. 风险与约束

见 `docs/07-risk-register.md`.

## 18. MVP 范围

见 `docs/06-mvp-scope.md`.

## 19. 后续扩展路线

1. **Post-MVP Phase 1:** SQLite query 层, 多 agent 并行执行
2. **Post-MVP Phase 2:** LSP 集成, 代码质量自动检查
3. **Post-MVP Phase 3:** Web UI 或 TUI 仪表板
4. **Post-MVP Phase 4:** 多 Codex 实例协调, CI/CD 集成

> 注：v0.6.0 的 Codex Usage Hardening 只增加 repo-local plugin/template/operator workflow，**不**改变上述产品边界；其中的 role presets 是 Codex 侧提示模板，不等于 AutoForge 内建多 agent 调度器。
