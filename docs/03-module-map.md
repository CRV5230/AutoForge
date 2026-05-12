# 03 — 模块映射

**日期:** 2026-05-11
**状态:** 基于 ralplan 共识实现计划

---

## 模块总览

```
cmd/autoforge/main.go          (入口, 依赖注入, CLI/MCP 分发)
│
├── internal/core/              (Orchestration Core)
│   ├── machine.go              (11 状态机)
│   ├── interfaces.go           (5 个核心接口)
│   └── orchestrator.go         (状态转换协调)
│
├── internal/spec/              (Spec Engine)
│   ├── interview.go            (深度访谈引擎)
│   ├── readiness.go            (Spec Readiness Gate, 8 criteria)
│   └── landscape.go            (全景图管理)
│
├── internal/plan/              (Plan & Task Engine)
│   ├── dag.go                  (DAG 构建与拓扑排序)
│   ├── validator.go            (Task 验证, 8 rules)
│   └── readiness.go            (Plan Readiness Gate, 8 criteria)
│
├── internal/verify/            (Verification Gateway)
│   ├── gateway.go              (Gate 执行引擎)
│   ├── hard_blocks.go          (10 hard block 检查)
│   ├── advisory.go             (10 advisory flags)
│   ├── drift.go                (Drift Detection)
│   └── memory_check.go         (6 memory verification checks)
│
├── internal/memory/            (Memory Kernel)
│   ├── event_log.go            (JSONL append-only log + hash chain)
│   ├── state_files.go          (State file projections)
│   ├── git_backend.go          (Git versioned audit)
│   └── retention.go            (5-tier retention policy)
│
├── internal/confirm/           (Confirmation Surface)
│   ├── card.go                 (5-line DecisionCard 结构 + 渲染)
│   └── quality.go              (8 Calibrated Confirmation Quality 度量)
│
├── internal/mcp/               (MCP Server)
│   ├── server.go               (MCP 服务器, JSON-RPC over HTTP)
│   └── tools.go                (6 Codex-facing tool definitions)
│
├── internal/config/            (配置)
│   └── config.go               (YAML 加载, 默认值, 验证)
│
└── pkg/types/                  (共享类型)
    ├── state.go                 (11 State constants)
    ├── event.go                 (EventType enum, EventLogEntry struct)
    ├── task.go                  (Task, TaskDAG, TaskStatus)
    ├── spec.go                  (SpecSchema, HandoffPacket)
    ├── gate.go                  (GateResult, HardBlock, AdvisoryFlag)
    ├── decision.go              (DecisionCard, DecisionCardStatus)
    └── failure.go               (FailureClass, RecoveryStrategy)
```

---

## 模块详细说明

### 1. Orchestration Core (`internal/core/`)

**为什么需要:** 状态机是整个产品的核心。没有显式状态机，执行流依赖 AI 重新推导当前状态，在长期项目中必然漂移。

**职责:**
- 管理 11 个状态及其转换规则
- 分类失败并路由到正确的恢复路径
- 在 MCP 模式下保护状态转换（sync.Mutex）
- 提供 Machine 接口给其他模块

**依赖:** `pkg/types`（共享类型）, `internal/core/interfaces.go`（自定义接口）
**被依赖:** 所有 spoke 模块通过接口消费 Machine

**关键接口:**
```go
type EventLogger interface {
    Append(entry EventLogEntry) error
    Replay(fromID string) ([]EventLogEntry, error)
    Validate() error
}
```

### 2. Spec Engine (`internal/spec/`)

**为什么需要:** 非结构化需求是 AI coding 失败的首要原因。Spec Engine 通过结构化访谈消除歧义。

**职责:**
- 运行 convergence-budgeted deep interview
- 输出双格式 Spec（JSON schema + human summary）
- 执行 Spec Readiness Gate (8 criteria)
- 管理全景图，响应动态变更

**依赖:** `EventLogger` 接口, `pkg/types`
**被依赖:** Plan Engine（消费 SpecHandoffPacket）

### 3. Plan & Task Engine (`internal/plan/`)

**为什么需要:** 好的 Spec 不直接等于好的执行序列。Plan Engine 将 Spec 转译为 Codex 可执行的 DAG。

**职责:**
- 从 Spec 构建 dependency-first DAG
- 验证 8 条 task 有效性规则
- 执行 Plan Readiness Gate (8 criteria)
- 在 spec 变更或 task 失败后重建 DAG

**依赖:** `EventLogger` 接口, `pkg/types`
**被依赖:** Orchestration Core（消费 TaskDAG）

### 4. Verification Gateway (`internal/verify/`)

**为什么需要:** Agent 自述完成不可信。Gateway 提供独立的、基于证据的验证。

**职责:**
- 运行 10 hard block 检查（二进制 pass/fail）
- 运行 10 advisory flags（定性建议）
- 检测 spec/plan/task/memory 漂移
- 执行 6 memory verification checks

**依赖:** `EventLogger` 接口, `PlanEngine` 接口 (读取 DAG), `pkg/types`
**被依赖:** Confirmation Surface（消费 GateResult）

### 5. Memory Kernel (`internal/memory/`)

**为什么需要:** 没有跨会话记忆的 AI 在每轮对话中从零开始。Memory Kernel 提供事件溯源式持久化。

**职责:**
- JSONL append-only event log（SHA-256 hash chain）
- State file projections（从 event log 派生的快照）
- Git backend（可选的 versioned audit）
- 5-tier retention（永久审计账本 → 不存储）
- 6 memory verification checks 的数据源

**依赖:** `pkg/types`
**被依赖:** 所有模块（通过 EventLogger 接口）, Verify Gateway（6 memory checks）

**为什么 Event Log 是 source of truth:** Event log 是 append-only + hash chain 的。State files 和 SQLite 是 projections/caches——可从 log 重放，丢失无损失。

### 6. Confirmation Surface (`internal/confirm/`)

**为什么需要:** 长 Markdown 报告导致确认疲劳和 rubber-stamping。5 行决策卡 + 可展开 evidence 在保留信息的同时减少认知负担。

**职责:**
- 渲染 5 行 DecisionCard
- Green 折叠 / Yellow+Red 默认展示
- 追踪 8 个 Calibrated Confirmation Quality 度量
- 管理 card 生命周期（创建→展示→待决→解决/过期/取消）

**依赖:** `EventLogger` 接口, `pkg/types`, GateResult (from verify)
**被依赖:** CLI（展示 card）, MCP（返回 card to Codex）

### 7. CLI Entry (`cmd/autoforge/`)

**为什么需要:** 用户与 Harness 交互的入口。

**职责:**
- cobra 命令树
- 依赖注入（EventLog → Machine → Engines → CLI / MCP）
- 分发到 MCP server 模式或 CLI 模式

**依赖:** 所有模块
**被依赖:** 无（入口点）

### 8. MCP Server (`internal/mcp/`)

**为什么需要:** Codex 集成的主要通道。

**职责:**
- 实现 JSON-RPC 消息处理
- 定义 6 tool definitions: `task.dispatch`, `task.complete`, `status`, `verify.run`, `log.query`, `decision.respond`
- 管理 MCP 会话和并发请求

**依赖:** `Machine` 接口, `EventLogger` 接口, `pkg/types`
**被依赖:** CLI（启动 MCP server）

### 9. Config (`internal/config/`)

**为什么需要:** 项目级配置（retry 参数, gate 阈值, 超时时间, memory 策略）。

**职责:**
- 加载 `.autoforge/config.yaml`
- 提供默认值
- 验证必需字段

### 10. Shared Types (`pkg/types/`)

**为什么需要:** 避免模块间直接依赖具体类型，防止循环导入。

**职责:** 定义所有共享数据结构（State, Event, Task, Spec, Gate, Decision, Failure）。

**被依赖:** 所有模块
**依赖:** 无（纯数据结构）

---

## 包依赖规则

1. `pkg/types` 不导入任何项目包
2. `internal/core/interfaces.go` 定义核心接口
3. Spoke 包可以导入 `internal/core` 仅用于 interface types，不能导入具体类型 (machine, orchestrator)
4. `internal/core` 不导入任何 spoke 包
5. `cmd/autoforge/main.go` 是唯一导入所有包并进行依赖注入的文件

---

## 数据流图

见 `docs/01-project-panorama.md` 第 7 节。
