# 00 — 产品编程哲学

**日期:** 2026-05-11
**来源:** 17 轮深度访谈 + 竞品调研 + ralplan 共识规划

---

## 核心定位

> **"State-machine-driven execution, memory-backed continuity, human-gated decisions, Codex-powered implementation."**

AutoForge V2 是一个 Codex-first 的外部 AI Harness / 编排与治理层。不是新的大模型，不是 Codex 替代品，不是模型反代，不是 prompt 集合。

---

## 12 条编程哲学

### 1. 人类应该在什么时候介入？

**在边界、风险、意图或不可逆状态变更时介入。不在常规执行中打扰。**

12 个强制人类门禁点：spec 移交、plan 移交、phase 转换、DAG 重构、架构/API/schema/auth/security 变更、高风险/不可逆操作、需要 replan/spec revision 的失败恢复、memory 损坏、yellow/red 门禁项、release/merge/deploy。

人类不应在以下场景被要求介入：routine task dispatch、可逆低风险代码变更、test/build/lint、证据收集、event log append、decision card 生成、advisory review、transient retry、deterministic fix tasks、green gate checks。

### 2. AI 应该在什么时候自主推进？

**在已批准的边界内自主推进。不在边界处自行扩展。**

状态机在 RUNNING 状态内通过 `task_complete` 自循环，自动 dispatch active frontier 中的下一个可用 task。自主推进的前提：plan 已经人类批准、task 在批准的 DAG 内、risk class 为低/可逆、gate check 全部 green。

### 3. 什么信息必须进入长期记忆？

**永久审计账本（Permanent Audit Ledger）：**

- 每次状态转换 (state transition)
- 每个人类决策 (human decision)
- 每次 phase gate 结果
- 每个 spec 版本
- 每个 plan 版本
- 每个 task DAG 版本
- 每次 task 状态变更
- 每次失败分类和恢复动作
- 证据哈希 (evidence hash)
- 产物路径 (artifact path)
- Git commit 引用

### 4. 什么信息只适合进入短期任务上下文？

**适合短期上下文但不进入永久账本：**

- Codex 单次 dispatch 的完整 prompt 文本
- Agent review 的详细 prose
- 失败的中间产物 draft
- 低风险 advisory comment
- Verbose log 细节

这些可以进入 warm compressed memory（摘要形式）或 prunable advisory memory（可配置 TTL）。

### 5. Spec 应该一次性完整，还是渐进式演进？

**渐进式演进。不追求一次完整。**

- 初始 Spec 通过 convergence-budgeted deep interview 生成（12-20 问题，收敛或人类说"够了"时停止）
- P0/P1 要求必须明确，非阻塞不确定性显式标记并转化为 spike/research 任务
- Spec 随项目演进而更新，每次变更触发 Spec Delta 记录和 Plan Reconciliation
- Spec Handoff Packet 是紧凑的快照，Plan Engine 不消费原始 transcript

核心规则：**"Hidden ambiguity blocks handoff; explicit uncertainty becomes planned work."**

### 6. 任务应该按什么拆分？

**Dependency-first — 按"什么阻塞什么"拆分，不按模块边界。**

- 核心拆分轴：依赖关系（阻碍图）
- 模块/组件/功能边界是任务的自然属性，但不是拆分的主轴
- 风险是排序的重要因素：高风险高不确定性任务前置（front-loaded），不隐藏在后面
- 8 条任务有效性规则（见 04-state-and-memory.md）
- 每 phase 5-12 个任务，关键路径 ≤8-10，最多 4 个概念层级，活跃前沿 3-5 个可运行任务

### 7. 阶段完成应该由谁判断？

**Gateway 验证证据，Agent 提供建议，人类决定意义和权衡。**

- Gateway 负责检查 10 个 hard block 项（二进制通过/失败，基于证据）
- 独立 Agent 负责提供 advisory review（定性，不阻断）
- 人类负责最终判断：权衡、风险接受、产品方向
- 不接受 "agent 声称完成了" 作为完成证据

### 8. 如何防止"文档完成幻觉"？

**不把文档当作完成证据。**

- 每个 task 必须有 binary/evidence-based completion check（测试通过、文件存在、命令成功、接口编译）
- Spec/Plan 文档存在 ≠ 阶段完成。阶段完成的唯一证据是 gate check 结果 + human decision
- "文档完成"是 advisory flag 的一项检测：Task 标记为完成但只有 .md 文件变更，触发 `REQUIRES HUMAN`

### 9. 如何防止"代码实现幻觉"？

**不接受代码存在作为完成证据。要求证据链闭合。**

- Code 存在但测试未覆盖 → `NOT VERIFIED`
- Code 存在但 spec 未 trace → `ADVISORY` 或 `FAILED`
- Code 存在但 gate check 缺失 → `FAILED`
- 每个 task 的 completion check 验证的是行为和证据，不只是产物存在

### 10. 如何防止"计划漂移"？

**Drift Detection 持续监控 spec/plan/task/memory 一致性。**

- 每次 phase gate 检查：plan 是否仍然匹配 spec？task 状态是否与 event log 一致？memory 是否与 git 证据一致？
- 漂移检测到不一致 → 状态机进入 `REPLAN_REQUIRED` 或 `SPEC_REVISION_REQUIRED`
- 漂移不自动修复 → 人类确认后才可以调整 plan/spec

### 11. 如何把长文档变成人类愿意确认的短决策卡？

**5 行状态转换决策卡。Green 折叠，Yellow/Red 默认展示。**

```
Gate: Phase 2 → Phase 3 | CONDITIONAL PASS | 8/10 checks passed
Changed: CLI init + memory skeleton + config loading | Spec delta: 2
Needs review: 2 yellow items — config path policy, retry boundary
Risk: Medium — Codex executor is still mocked, not real-run validated
Decision: Approve transition / Revise yellow items / Block transition
```

完整 evidence（diff summary, acceptance checklist, test logs, agent review）按需展开。

8 个确认质量指标：regret rate, surprise rate, risk-calibrated evidence expansion, intervention rate, missed-risk rate, decision latency by risk class, evidence usefulness, audit sample pass rate。

关键反模式警报：**100% fast approvals 被视为 warning sign，不是 success。**

### 12. 如何让 Codex 既能持续执行，又不会失控？

**"Autonomy inside approved boundaries."**

- Codex 在已批准的 plan 内可以持续 dispatch 多个 task（状态机自循环 RUNNING → RUNNING）
- 遇到边界（phase boundary, failure class 4-8, human-gated events）时自动停止，请求人类确认
- 8-class failure taxonomy 确保不同类型的失败有对应的恢复策略
- Memory/state corruption (Class 7) 和高风险不可逆操作 (Class 8) 永不自主恢复

---

## 五个核心设计原则

1. **State Machine First, Everything Else Serves It.** 状态机是产品核心，Memory 是共核基础设施，其他组件服务状态机。

2. **Append-Only Over Mutable State.** Event Log (JSONL + hash chain) 是 source of truth，state files 和 git commits 是从 log 派生的可重放缓存。

3. **Evidence Gates, Not Confidence Gates.** Verification Gateway 基于硬证据阻断，不基于定性判断。Advisory flag 告知但不阻断。

4. **Autonomy Inside Approved Boundaries.** 已批准边界内自主执行，边界/风险/意图/不可逆状态变更需要人类批准。

5. **Conservative First, Async Later.** MVP 是单 agent 严格状态机。不做多 agent 并行、SQLite、Web UI、embedding search。
