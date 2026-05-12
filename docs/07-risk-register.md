# 07 — 风险登记册

**日期:** 2026-05-11
**状态:** 基于 17 轮深度访谈 + ralplan 共识 + pre-mortem 分析

---

## 风险分级

| 级别 | 含义 |
|------|------|
| **CRITICAL** | 项目无法完成核心目标 |
| **HIGH** | 显著延迟或质量问题 |
| **MEDIUM** | 可控范围内, 需要关注 |
| **LOW** | 已知, 接受 |

---

## 风险清单

### R1: Event Log 完整性 (CRITICAL)

**描述:** 事件日志是 source of truth。如果 event log 损坏且无法恢复，整个项目的状态连续性丢失。

**影响:** 系统无法从日志重建状态。所有派生状态（state files, git commit 引用）失去可信度。

**可能性:** LOW (append-only + fsync 降低了风险)
**严重性:** CRITICAL

**缓解措施:**
- Append-only + fsync 写入协议
- SHA-256 hash chain 检测 tampering
- 启动恢复检查 trailing incomplete entry
- 定期 integrity check (6 memory checks)
- Pre-mortem Scenario 1 已分析此风险

**残留风险:** 磁盘硬件故障或文件系统 corruption 仍然可能破坏 event log。Post-MVP 可考虑备份 + segment 校验。

### R2: MCP 兼容性 (HIGH)

**描述:** MCP 协议规范与实现之间可能存在差距。Codex 的 MCP client 实现可能与 autoforge 的 MCP server 不完全兼容。

**影响:** Codex 无法连接 harness 或调用 tools。

**可能性:** MEDIUM (Codex 和 MCP 都在快速演进)
**严重性:** HIGH (MCP 是唯一集成通道)

**缓解措施:**
- 在 open-questions.md 中跟踪 MCP protocol version
- `autoforge mcp --validate` 验证模式
- 参考 MCP 官方 spec 实现 JSON-RPC 消息格式
- 降级方案: 如果 MCP 不可用, CLI tools 仍可手动调用

**残留风险:** MCP 协议自身变更可能要求重写 adapter。

### R3: Codex 执行不可靠 (HIGH)

**描述:** Codex 可能产生错误的代码、超时、或返回不完整的结果。

**影响:** Task 失败率高, 需要大量重试和人工干预。

**可能性:** HIGH (AI coding agent 固有属性)
**严重性:** MEDIUM (失败在预期之内)

**缓解措施:**
- 8-class failure taxonomy 确保不同失败类型有对应恢复策略
- Task 粒度控制在单次 Codex dispatch 可完成的规模
- Evidence-based completion check 验证 Codex 输出
- Pre-mortem Scenario 3 已分析 dispatch-crash 场景

**残留风险:** 如果 Codex 服务不可用, 系统完全阻塞。对于高可用需求, post-MVP 可考虑多模型回退。

### R4: 人类确认疲劳 (MEDIUM)

**描述:** 即使 5 行 decision card 格式简化了确认, 如果 gate 过于频繁或 card 内容质量差, 人类仍可能开始 rubber-stamping。

**影响:** 人类失去实际 oversight, 系统在 rubber-stamp 模式下自循环, 质量下降。

**可能性:** MEDIUM
**严重性:** HIGH

**缓解措施:**
- Calibrated Confirmation Quality 追踪 8 个指标
- 100% fast approval 自动标记为 warning
- Regret rate 追踪
- Gate frequency 由 phase 结构控制 (不是每个 task 都 gate)
- Green 默认折叠减少噪音

**残留风险:** 确认质量取决于 card 内容质量。Card 生成质量取决于 evidence collection 质量。

### R5: Spec 不完整或错误 (MEDIUM)

**描述:** Deep interview 可能遗漏关键需求, 导致 Spec 在实施中发现不足以支撑开发。

**影响:** 后期需要大幅修改 Spec, 导致已完成的 task 可能需要重做。

**可能性:** MEDIUM (大型项目固有属性)
**严重性:** MEDIUM (渐进式 Spec 设计允许修正)

**缓解措施:**
- Convergence-budgeted interview 检测收敛
- P0/P1 要求显式检查
- Spec Readiness Gate 在 plan 生成前验证
- Spec delta 记录变更历史
- Progressive Spec 允许阶段间修正

**残留风险:** 某些需求只有到实现阶段才会暴露。

### R6: 状态机复杂度 (MEDIUM)

**描述:** 11 个状态 + 8 类失败 + 多触发条件可能导致状态转换表过于复杂，在实现或 Debug 时出现遗漏。

**影响:** 状态卡住, 转换逻辑错误, 恢复路径未覆盖。

**可能性:** MEDIUM
**严重性:** MEDIUM

**缓解措施:**
- 每个状态转换必须记录到 event log
- 状态机测试覆盖所有 11 状态和所有转换
- 状态转换图可视化 (ASCII diagram)
- sync.Mutex 防止并发状态损坏

**残留风险:** 真实项目中可能触发未达到的组合条件。Post-MVP 可考虑 formal state machine verification。

### R7: Go 单二进制部署限制 (LOW)

**描述:** 单二进制虽然部署简单, 但 CLI 命令和 MCP server 共享同一进程, 如果 MCP server crash 会同时丢失 CLI 功能。

**影响:** 无法在 MCP server crash 后使用 CLI 诊断。

**可能性:** LOW (Go 稳定性高)
**严重性:** LOW (重启即可恢复)

**缓解措施:**
- Event log 持久化确保 crash 后状态可恢复
- CLI 命令在 MCP 模式下也可用于诊断
- Pre-mortem Scenario 3 分析了 crash 场景

**残留风险:** 单进程模型对 MVP 足够。Post-MVP 可分离为 CLI 和 MCP 两个二进制。

### R8: Codex CLI 或 API 变更 (LOW)

**描述:** OpenAI 可能更改 Codex CLI 的接口、参数、输出格式或行为。

**影响:** Executor adapter 需要更新以适配新版本。

**可能性:** LOW (但不可控)
**严重性:** MEDIUM (adapter 需要维护)

**缓解措施:**
- MCP adapter 基于标准协议而非 Codex 特定 hook
- CLI tools 使用标准接口 (stdin/stdout/exit code)
- Codex CLI 版本检测和兼容性警告
- Executor adapter 隔离在内部模块中, 不影响核心状态机

**残留风险:** 如果 Codex CLI 废弃或大改, adapter 需要重写。

---

## Pre-Mortem 分析 (3 Scenarios)

从 implementation plan DELIBERATE mode 提取。

### Scenario 1: Event Log Corruption Mid-Write

**故障:** OS 或进程在 `file.Write()` 期间崩溃, 留下不完整的 JSON 行在 event log 末尾。

**后果:** Hash chain 断裂, 状态重建失败。

**缓解措施:** Append-only + fsync 协议。启动时检测尾部完整性 → 截断到最后一个完整行 → 记录 recovery event。

### Scenario 2: Human Timeout Blocks Pipeline

**故障:** Phase-gate decision card 展示后, 人类长时间不响应。状态机卡在 HUMAN_REQUIRED。

**后果:** 所有进度停止。

**缓解措施:** 可配置超时 (默认 24h)。超时后 card 过期 → EXPIRED, 记录 escalation event, 状态机进入 BLOCKED。

### Scenario 3: MCP Server Crash Mid-Task

**故障:** MCP server 在 dispatch task 后但在收到 Codex completion 前崩溃。

**后果:** 重启后 task 状态未知——Codex 可能完成了、失败了、或从未开始。

**缓解措施:** Task dispatch 在 MCP response 发送前写入 event log。重启时检测已 dispatch 但未完成的 task → 标记为 INTERRUPTED → 状态机进入 HUMAN_REQUIRED, 列出中断的 task 供人类决策。

---

## 风险监控

| 指标 | 监控方式 | 阈值 |
|------|----------|------|
| Task failure rate | Event log 查询 | >30% → 检查 task 质量和 Codex 表现 |
| Human regret rate | Calibrated Confirmation Quality | >10% → 检查 card 质量 |
| Event log size | 文件系统 | >10MB → 考虑 checkpoint compression |
| Phase completion time | Event log timestamp diff | 超出预期 → 检查阻塞因素 |
| Drift detection frequency | EventDriftDetected 计数 | 每次 phase gate >0 → 检查 spec/plan 质量 |
