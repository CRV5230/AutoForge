# 05 — 门禁审查

**日期:** 2026-05-11
**状态:** 基于 17 轮深度访谈 + ralplan 共识

---

## 门禁系统总览

Verification Gateway 执行三级验证:

| Tier | 类型 | 阻断能力 | 执行者 |
|------|------|----------|--------|
| **1. Binary Task Checks** | 硬证据, 自动化 | **阻断** (FAIL → 不通过) | Gateway |
| **2. Independent Agent Review** | 定性分析, 建议 | **不阻断** (ADVISORY) | 独立 Agent |
| **3. Drift / Consistency Detection** | 结构性监控 | **阻断** (不一致 → SPEC/PLAN_REVISION) | Gateway |

---

## 5 种 Gate Result 状态

| 状态 | 含义 | 触发条件 | 后续动作 |
|------|------|----------|----------|
| **VERIFIED** | 全部通过 | 所有 hard blocks 通过, 所有 evidence 有效 | 进入下一 phase |
| **FAILED** | 硬证据未通过 | 任何 hard block 的 evidence 不满足 | 阻断, 进入 Fix/Replan |
| **ADVISORY** | 有定性关切 | 无 hard block 失败, 但 agent review 有发现 | 展示 yellow flag, 不阻断 |
| **NOT VERIFIED** | 无法判断 | Evidence 不足, 无法确认或否认 | 标记为 REQUIRES HUMAN |
| **REQUIRES HUMAN** | 必须人类决策 | Yellow/red items + 无足够 evidence 自动化判断 | 触发 decision card |

---

## 10 Hard Blocks (硬阻断)

每个 Hard Block 是二进制检查，基于可验证的证据。

| # | 检查项 | 证据 | 失败后果 |
|---|--------|------|----------|
| 1 | **Test Failure** | 测试运行结果, 退出码 | FAILED, task 返回 |
| 2 | **Required Files Missing** | 预期文件列表, 文件存在性检查 | FAILED, task 返回 |
| 3 | **DAG Invalid** | 拓扑排序结果, 循环检测 | FAILED, 需要 replan |
| 4 | **Event Log Integrity Broken** | Hash chain 验证 | FAILED, STOP (Class 7) |
| 5 | **State Replay Failed** | 从 event log 重放结果 | FAILED, STOP (Class 7) |
| 6 | **Acceptance Criteria Coverage Below Threshold** | Spec criteria → task mapping | FAILED, 需要补 task |
| 7 | **Task Evidence Missing** | 每个 task 的 evidence 字段 | FAILED, 需要补充 |
| 8 | **Spec/Plan/Task Traceability Broken** | Traceability matrix | FAILED, 需要 reconciliation |
| 9 | **Build / Static Check Failure** | Build 输出, lint 输出 | FAILED, task 返回 |
| 10 | **Required Human Decision Missing** | Pending decision cards | FAILED (决策缺失不能被绕过) |

---

## 10 Advisory Flags (建议标记)

Advisory Flags 不阻断 gate，但作为 yellow flag 在 decision card 上展示。

| # | 标记 | 检测方式 |
|---|------|----------|
| 1 | **Possible Architecture Drift** | 新增文件/包偏离声明式架构 |
| 2 | **Unclear Module Boundaries** | 跨模块 imports 超出预期 |
| 3 | **Weak Abstraction** | 重复代码 pattern 检测 |
| 4 | **Suspicious Complexity** | 文件行数/函数复杂度超出阈值 |
| 5 | **Security Concern** | 已知不安全操作 (eval, exec, raw SQL, 硬编码密钥) |
| 6 | **Performance Risk** | 无 benchmark evidence 的变更 |
| 7 | **UX Concern** | UI 变更无对应验收 evidence |
| 8 | **Maintainability Concern** | 缺乏注释/测试/文档的代码 |
| 9 | **Business Logic Ambiguity** | Spec criterion 与 code 行为匹配度低 |
| 10 | **Product Direction Concern** | 变更偏离 spec 声明的 non-goal |

---

## Drift Detection (漂移检测)

**目的:** 持续监控 spec/plan/task/memory 一致性，在漂移积累到不可修复前检测。

**检查频率:** 每个 phase gate 执行一次。

**检测维度:**

| 维度 | 检测内容 | 触发条件 |
|------|----------|----------|
| **Spec ↔ Plan** | Plan 中的 task 是否仍然覆盖所有 spec criteria | Spec 变更或 task 增删 |
| **Plan ↔ Task Status** | Task DAG 中的 task 状态与实际 event log 一致 | Task 完成后 event log 有冲突 |
| **Memory ↔ Git** | Event log 引用的 git commit 存在 | Commit 缺失或被重写 |
| **Spec ↔ Code** | 声明的模块/接口与实际文件结构一致 | `autoforge verify` 执行时 |
| **Decision ↔ State** | Human decisions 是否被正确应用到状态转换 | Decision card 批准后状态未变 |

**漂移检测结果:**

- **无漂移:** 继续
- **轻微漂移 (low severity):** ADVISORY flag, 记录在 event log
- **显著漂移 (high severity):** FAILED, 状态机进入 REPLAN_REQUIRED 或 SPEC_REVISION_REQUIRED

---

## Gate Review 执行流程

```
Phase Gate 触发
      │
      ▼
┌─────────────────┐
│ 1. 收集 Evidence │  (从 memory, git, task completions)
└─────────────────┘
      │
      ▼
┌─────────────────┐
│ 2. Run Hard      │  10 binary checks
│    Blocks        │  Any FAILED → gate FAILED
└─────────────────┘
      │ (all passed)
      ▼
┌─────────────────┐
│ 3. Run Advisory   │  10 qualitative checks
│    Flags         │  ADVISORY → yellow flag
└─────────────────┘
      │
      ▼
┌─────────────────┐
│ 4. Drift         │  Spec/Plan/Task/Memory 一致性
│    Detection     │  DRIFT → FAILED / ADVISORY
└─────────────────┘
      │
      ▼
┌─────────────────┐
│ 5. Aggregate     │  GateResult = VERIFIED | FAILED | ADVISORY | NOT VERIFIED | REQUIRES HUMAN
│    Result        │
└─────────────────┘
      │
      ▼
┌─────────────────┐
│ 6. Render        │  DecisionCard (5 lines + expandable)
│    Decision Card │
└─────────────────┘
      │
      ▼
┌─────────────────┐
│ 7. Human         │  Approve / Revise / Block
│    Decision      │
└─────────────────┘
```

---

## Gate Policy (门禁策略)

**规则:**
1. Hard blocks 是证据驱动的二进制检查。不允许不明确的 pass/fail。
2. Advisory flags 是定性分析，不得转化为 hard blocks 除非添加了定量 criterion。
3. Gateway 可以生成 decision card 但不得自动批准。只有人类可以批准。
4. Gate 必须在进入下一 phase 前通过。不可跳过。
5. Gate 结果必须记录到 event log 包含: 所有 check 结果、evidence 引用、drift 检测结果、decision card 状态。
6. 如果 Gateway 无法验证某项，必须输出 `NOT VERIFIED` 而不是猜测。

---

## 证据要求

每个 task 的 completion check 需要以下至少一项 evidence:

| Evidence 类型 | 内容 | 如何收集 |
|---------------|------|----------|
| test_results | 测试框架输出 (pass/fail, coverage) | Codex 执行测试, stdout 捕获 |
| file_hash | 预期文件 + SHA-256 | 文件系统扫描 |
| git_diff | 变更文件列表 + diff 大小 | `git diff --stat` |
| build_output | 编译结果 (exit code, errors) | `go build` 或等效命令 |
| lint_output | Lint 结果 (0 warnings = pass) | Linter 执行 |
| manual_evidence | 人类提供的确认 (用于 Class 8) | Decision card 结果 |
