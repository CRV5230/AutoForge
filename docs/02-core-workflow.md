# 02 — 核心工作流

**日期:** 2026-05-11
**状态:** 基于 17 轮深度访谈 + ralplan 共识

---

AutoForge V2 的核心工作流包含 13 个节点。每个节点定义输入、输出、状态变化和失败处理。

---

## 流程总览

```
Project Intake → Deep Interview → Panorama Build → Progressive Spec
                                                       │
                                                       ▼
                                              Work Breakdown
                                                       │
                                                       ▼
                                              Execution Plan
                                                       │
                                                       ▼
         ┌───────────────────────────── Codex Dispatch ──┐
         │                                               │
         ▼                                               ▼
  Evidence Collection                            Memory Commit
         │                                               │
         ▼                                               ▼
    Gate Review ──────────────────────────▶ Plan Reconciliation
         │                                               │
         ▼                                               ▼
 Human Decision Card                          Next Slice Generation
         │
         ▼
   (Approved) → Next Phase / Slice
   (Revised)  → Back to Spec / Plan
   (Blocked)  → Stop, escalate
```

---

## 节点 1: Project Intake (项目输入)

**为什么需要:** 建立项目的初始上下文，设定目标和不做范围。

**输入:** 用户的项目描述（自然语言或已有 spec 片段）
**输出:** 项目初始上下文摘要，包括目标、硬约束、已知模块
**状态变化:** IDLE → RUNNING（初始化完成后）
**失败处理:** 如果输入不足以生成任何上下文 → 直接进入 Deep Interview

## 节点 2: Deep Interview (深度访谈)

**为什么需要:** 消除歧义，暴露假设。不经过结构化访谈的 Spec 本质上是未验证的假设集合。

**输入:** 项目初始上下文 + 用户的硬约束
**输出:** 结构化的 Spec Schema (JSON/YAML) + Human Summary
**状态变化:** RUNNING (interview active)
**失败处理:** 访谈不收敛 → 软上限（20 问题）后停止，标记未解决的 P0 为阻塞项
**收敛条件:** 连续 2 轮无新 P0/P1 实体，无重大目标变更，无新模块边界

**关键约束:**
- Soft cap: 12-20 高价值问题
- 停止条件: 收敛 或 用户说"够了"
- P0 ambiguity 未解决 → 阻止 handoff 到 Plan Engine
- 非阻塞不确定性 → 显式标记，转为 spike/research 任务

## 节点 3: Panorama Build (全景图构建)

**为什么需要:** 将 Spec 中的模块、组件、功能、边界、风险、里程碑组装成可视化的项目全景图。

**输入:** Spec Schema (JSON) + Human Summary
**输出:** 项目全景图（目标、模块、组件、功能、边界、风险、里程碑、依赖图）
**状态变化:** RUNNING → (phase_complete 时进入 HUMAN_REQUIRED)
**失败处理:** Spec 中缺少全景图所需的字段 → 标记为待确认，不阻塞

## 节点 4: Progressive Spec (渐进式 Spec)

**为什么需要:** 初始 Spec 不完整，需要在实施前/实施中对局部进行再次 Spec。单次全量 Spec 对大型项目不切实际。

**输入:** 全景图 + 当前 Spec + 变更请求（来自 Gate Review 或 Human Decision）
**输出:** 更新的 Spec + Spec Delta（变更记录）
**状态变化:** SPEC_REVISION_REQUIRED → HUMAN_REQUIRED → RUNNING
**失败处理:** Spec 变更与已有 task 冲突 → 触发 replan

**核心规则:** Hidden ambiguity blocks handoff; explicit uncertainty becomes planned work.

## 节点 5: Work Breakdown (任务拆分)

**为什么需要:** 将 Spec 拆分为 Codex 可独立执行的 task。拆分方式直接影响执行效率和验证质量。

**输入:** Spec Schema + 全景图 + 模块依赖信息
**输出:** Task DAG (dependency-first 拓扑排序)
**状态变化:** RUNNING (building DAG)
**失败处理:** DAG 无法构建（循环依赖/缺失依赖） → 回到 Spec Revision

**拆分规则 (8 条):**
1. 一个主要意图 (one primary intent)
2. 一次 Codex dispatch (fit in one context)
3. 一个 completion check (binary/evidence-based)
4. 可审查的 diff (60-120s review)
5. 测试/证据包含在内
6. 显式依赖声明
7. 可逆/低风险（或标记为高风险需人类门禁）
8. 可追溯至 spec acceptance criterion

**DAG 约束:** 每 phase 5-12 任务, 关键路径 ≤8-10, 最多 4 层, 活跃前沿 3-5

## 节点 6: Execution Plan (实施计划)

**为什么需要:** 在 Codex 执行任何任务之前，验证 Plan 的 readiness。不是证明 Plan "正确"，而是验证它"可以安全开始执行"。

**输入:** Task DAG
**输出:** 批准的执行计划 (Passed Plan Readiness Gate)
**状态变化:** HUMAN_REQUIRED (Plan Gate card)
**失败处理:** Plan Readiness Gate 未通过 → 修订 DAG，不 dispatch

**Plan Readiness Gate (8 criteria):**
1. 每个 spec requirement 追溯到 ≥1 task
2. 每个 task 有 binary/evidence-based completion check
3. DAG 结构有效（无环、依赖完整、拓扑可执行）
4. Task/Module 间接口足够显式
5. 高风险项前置
6. 第一个可执行 slice 小、可逆、安全
7. 独立 reviewer/agent 检查通过
8. 包含 empirical checkpoint

## 节点 7: Codex Dispatch (执行调度)

**为什么需要:** 状态机将 task 从 DAG 中取出，通过 MCP + CLI 发送给 Codex 执行。

**输入:** Approved Execution Plan + Active Frontier (3-5 runnable tasks)
**输出:** Task execution result (success/failure + evidence)
**状态变化:** RUNNING → task_complete → RUNNING (自循环) 或 RUNNING → task_failed → FAILED_CLASSIFIED
**失败处理:** 见 8-class failure taxonomy（节点 7b）

**每次 dispatch 前:** 写入 EventTaskDispatched 到 event log
**每次 completion 后:** 写入 EventTaskCompleted 到 event log
**重启恢复:** 发现 INTERRUPTED tasks → 进入 HUMAN_REQUIRED

## 节点 7b: Failure Classification (失败分类)

**为什么需要:** 不同类型的失败需要不同的恢复策略。统一"重试"策略会导致不可逆损害或无限等待。

**8 类失败:**

| Class | 类型 | 示例 | 恢复策略 |
|-------|------|------|----------|
| 1 | Transient Execution | timeout, network, rate limit | 自动 retry + backoff |
| 2 | Deterministic Code | build fail, test fail, lint error | bounded fix task |
| 3 | Task Definition | vague task, missing context | BLOCKED → revise task |
| 4 | Plan Structural | wrong DAG dep, interface mismatch | replan + human approve |
| 5 | Spec Contradiction | contradictory criteria, missing boundary | return to Spec Engine |
| 6 | Verification Gap | code exists but evidence missing | create verification tasks |
| 7 | Memory/Git State | event log can't replay, corruption | STOP — no auto-recovery |
| 8 | High-Risk Irreversible | db migration, file deletion, security change | require human |

**状态转换:** FAILED_CLASSIFIED → RETRYING | FIX_TASK_CREATED | REPLAN_REQUIRED | SPEC_REVISION_REQUIRED | HUMAN_REQUIRED

## 节点 8: Evidence Collection (证据收集)

**为什么需要:** Gate review 需要可验证的证据，不是 agent 自述。

**输入:** Task completion events
**输出:** Evidence 包 (test results, file hashes, git diff, lint output, LSP diagnostics)
**状态变化:** RUNNING (collecting) → evidence_stored
**失败处理:** 证据缺失或不完整 → Verification Gateway 标记为 FAILED

**证据类型:**
- File evidence (文件存在, hash 匹配)
- Git diff evidence (变更范围)
- Test evidence (测试通过/失败)
- Static check evidence (lint, build)
- Human decision evidence (decision card 结果)

## 节点 9: Gate Review (阶段门禁)

**为什么需要:** 交叉判断阶段是否真的完成，不接受 agent 自己声称完成。

**输入:** Evidence 包 + Task completion status + Phase definition
**输出:** Gate result (5 种状态)
**状态变化:** HUMAN_REQUIRED（如果 gate card 需要人审阅）
**失败处理:** Hard block failure → 不通过，进入 Fix/Replan/Spec Revision

**5 Gate Result States:** VERIFIED, FAILED, ADVISORY, NOT VERIFIED, REQUIRES HUMAN
**10 Hard Blocks:** 见 `docs/05-gate-review.md`
**10 Advisory Flags:** 见 `docs/05-gate-review.md`

## 节点 10: Human Decision Card (人类确认卡)

**为什么需要:** 把长 Markdown 报告压缩为人类愿意审阅的 5 行决策卡。

**输入:** Gate result + Current state + Changed items + Risk assessment
**输出:** Decision card (5 行格式 + 可展开 evidence)
**状态变化:** HUMAN_REQUIRED → (approved/rejected/blocked)
**失败处理:** Timeout → 决策卡过期, 状态机进入 BLOCKED, 记录 escalation event

**Card 生命周期:** CREATED → PRESENTED → PENDING → RESOLVED (APPROVED/REVISED/BLOCKED) 或 EXPIRED → CANCELLED

**规则:**
- 同一时间只允许一张 pending card
- 可配置超时 (默认 24h)
- REVISED 自动创建新 card 重新走流程
- 100% fast approval 是 warning sign

## 节点 11: Memory Commit (记忆提交)

**为什么需要:** 将当前阶段的所有事件和决策持久化，确保跨会话连续性。

**输入:** Event log entries + State snapshot + Decisions
**输出:** 持久化的 event log + updated state files + optional git commit
**状态变化:** 与其他节点并行，不改变主状态
**失败处理:** Event log write failure → 状态机进入 ABORTED（不可恢复）

**Memory 写入协议:**
1. 序列化 entry 为 JSON
2. `os.O_APPEND | os.O_CREATE | os.O_WRONLY` 打开 event log
3. 计算 SHA-256 hash, 设置 Checksum 和 PrevHash
4. 写入完整的 JSON 行（换行终止）
5. `file.Sync()` (fsync)

## 节点 12: Plan Reconciliation (计划修正)

**为什么需要:** 当 spec 变更、task 失败或漂移检测发现不一致时，修正 plan 以反映新现实。

**输入:** Spec delta + Failed task evidence + Drift detection report
**输出:** Updated Plan (新版 DAG) 或回退决策
**状态变化:** REPLAN_REQUIRED → HUMAN_REQUIRED
**失败处理:** 无法修正 → 保持当前 plan，标记不一致，请求人类决策

**触发条件:**
- Spec 变更导致 plan 不再匹配
- Multiple task failures 暗示 plan 结构错误
- Drift Detection 发现 spec/plan/task 不一致
- 人类在 decision card 中选择 REVISED

## 节点 13: Next Slice Generation (下一阶段)

**为什么需要:** 当前 phase 通过 gate 后，生成下一 phase/slice 的 task 队列。

**输入:** Updated Plan + Approved Gate + Remaining DAG nodes
**输出:** 下一 phase 的 Active Frontier (3-5 runnable tasks)
**状态变化:** RUNNING → phase_complete → HUMAN_REQUIRED → (approved) → RUNNING
**失败处理:** Plan 中无剩余 task 且 spec 通过所有 criteria → all_done → RECOVERED

---

## 核心规则

1. 每个节点必须记录输入、输出和状态转换到 event log
2. 任何节点失败都有明确的恢复路径，不盲目重试
3. 人类在 12 个关键决策点介入，不在常规执行中介入
4. "Autonomy inside approved boundaries" 贯穿所有节点
