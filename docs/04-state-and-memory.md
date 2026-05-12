# 04 — 状态与记忆

**日期:** 2026-05-11
**状态:** 基于 17 轮深度访谈 + ralplan 共识

---

## 第一部分: 状态机

### 11 个状态

```
                    ┌──────────────────────────────┐
                    │                              ▼
IDLE ──[start]──▶ RUNNING ──[task_complete]──▶ RUNNING (autonomous loop)
                    │    │
                    │    └──[task_failed]──▶ FAILED_CLASSIFIED
                    │                              │
                    │              ┌───────────────┼───────────────┐
                    │              │               │               │
                    │         [Class 1-2]    [Class 3]      [Class 4-5]
                    │              │               │               │
                    │              ▼               ▼               ▼
                    │         RETRYING        BLOCKED      REPLAN_REQUIRED
                    │         / FIX_TASK        │               │
                    │              │               │               │
                    │              └───────────────┼───────────────┘
                    │                              │
                    │                    [Class 6]  │  [Class 7-8]
                    │                              │
                    │              ▼               ▼               ▼
                    │     SPEC_REVISION_REQUIRED  HUMAN_REQUIRED
                    │              │               │
                    │              └───────────────┘
                    │                              │
                    │                    [human_decision]
                    │                              │
                    │              ┌───────────────┼───────────────┐
                    │              │               │               │
                    │         [approved]     [revised]       [blocked]
                    │              │               │               │
                    │              ▼               ▼               ▼
                    │          RUNNING      REPLAN/RE-SPEC     BLOCKED
                    │                              │               │
                    └──────────────────────────────┘               │
                                                                   │
                    RUNNING ──[phase_complete]──▶ HUMAN_REQUIRED   │
                                                                   │
                    RUNNING ──[all_done]──▶ RECOVERED              │
                                               │                   │
                    RECOVERED ──[session_start]──▶ IDLE            │
                                                                   │
                    ABORTED (terminal, unrecoverable) ◀────────────┘
```

### 状态说明

| 状态 | 含义 | 进入条件 | 退出条件 |
|------|------|----------|----------|
| IDLE | 就绪，等待启动 | 初始化或 RECOVERED→IDLE | start 事件 |
| RUNNING | 正常执行中 | start, task_complete, human approve, recovery success | task_failed, phase_complete, all_done |
| FAILED_CLASSIFIED | 失败已被分类，等待路由 | task_failed + failure class 判定 | 按 class 路由到不同状态 |
| RETRYING | 重试中 (Class 1) | FAILED_CLASSIFIED → Class 1 | retry success → RUNNING, retry exhausted → BLOCKED |
| FIX_TASK_CREATED | 修复任务生成 (Class 2) | FAILED_CLASSIFIED → Class 2 | fix task complete → RUNNING |
| REPLAN_REQUIRED | 需要重规划 (Class 4-5) | FAILED_CLASSIFIED → Class 4-5 | human approval → replan → RUNNING |
| SPEC_REVISION_REQUIRED | 需要修改 Spec (Class 6) | FAILED_CLASSIFIED → Class 6 | human approval → spec revise → RUNNING |
| HUMAN_REQUIRED | 等待人类决策 | phase_complete, Class 7-8, gate yellow/red, spec/plan handoff | human_decision |
| BLOCKED | 被阻断 | Class 3, human blocks, decision timeout | human unblocks → RUNNING / REPLAN_REQUIRED |
| RECOVERED | 会话完成 | all_done | session_start → IDLE |
| ABORTED | 不可恢复终止 | memory corruption 无法修复, 无法写入 event log | 需要人工干预恢复 |

### 状态转换规则

1. 所有状态转换必须通过 event log 记录
2. HUMAN_REQUIRED 是唯一可以无限等待的状态（等待外部人类输入）
3. BLOCKED 有超时机制，超时后 escalation event 记录
4. ABORTED 是 terminal——只能人工恢复
5. RUNNING → RUNNING 自循环严格限制在：active frontier 非空，且下一个 task 的 risk class 为低/可逆

---

## 第二部分: 事件日志

### Event Log 结构

```json
{
  "event_id": "evt_001",
  "event_type": "state_transition | task_dispatched | task_completed | task_failed | human_decision | gate_result | spec_changed | plan_changed | failure_classified | recovery_action | decision_card_created | decision_card_expired | memory_check | drift_detected | all_done",
  "timestamp": "2026-05-11T10:00:00Z",
  "payload": { /* type-specific data */ },
  "checksum": "sha256_hex",
  "prev_hash": "sha256_of_previous_entry"
}
```

### 写入协议

```
1. 打开 event log: os.O_APPEND | os.O_CREATE | os.O_WRONLY (mode 0644)
2. 序列化新 entry 为 JSON
3. 计算 SHA-256 hash (over all fields except Checksum)
4. 设置 Checksum 和 PrevHash
5. 写入完整 JSON 行 (single line, newline-terminated)
6. file.Sync() (fsync) 确保持久化
```

### 启动恢复

```
1. 检查 .autoforge/event.log 是否存在
2. 如果不存在 → fresh init → IDLE
3. 如果存在 → 顺序读取所有 entry
4. 验证 hash chain 完整性
   - 每个 entry 的 PrevHash 必须匹配前一个 entry 的 Checksum
   - 任何断裂 → 标记 corruption
5. 检查最后一个 entry 是否为完整 JSON
   - 不完整 → truncate to last complete newline boundary
6. 从头到尾重放事件 → 重建当前状态
7. 如果最终状态为 RECOVERED → session_start → IDLE
8. 如果不可恢复 → ABORTED, 通知人类
```

### Event Type 枚举

| EventType | 触发条件 |
|-----------|----------|
| state_transition | 任何状态转换 |
| task_dispatched | Task 发送给 Codex |
| task_completed | Codex 返回成功 |
| task_failed | Codex 返回失败 |
| human_decision | 人类做出决策 |
| gate_result | Gate check 完成 |
| spec_changed | Spec 发生变更 |
| plan_changed | Plan 发生变更 |
| failure_classified | 失败分类完成 |
| recovery_action | 恢复动作执行 |
| decision_card_created | 决策卡创建 |
| decision_card_expired | 决策卡超时 |
| memory_check | Memory 验证完成 |
| drift_detected | 漂移检测到 |
| all_done | 所有 task 完成，所有 spec criterion 通过 |

---

## 第三部分: 5-Tier Memory Retention

| Tier | 内容 | 保留策略 | 存储位置 |
|------|------|----------|----------|
| **1. Permanent Audit Ledger** | 状态转换, 人类决策, gate 结果, spec/plan 版本, 失败分类, 证据哈希, git ref | 永久 | Event Log (JSONL) |
| **2. Hot Working Memory** | 当前 phase, 活跃 DAG, 待定决策, 最近执行日志, 最近 N 次会话 | 当前会话 + 最近 N 次 | State Files |
| **3. Warm Compressed Memory** | 旧会话结构化摘要: 项目状态, 决策, 未解决问题, 风险 | 压缩后的上下文快照 | State Files (compressed) |
| **4. Prunable Advisory** | Agent review prose, 重复分析, 旧失败 draft, 低风险 advisory | 可配置 TTL, 可摘要或删除 | State Files (prunable) |
| **5. Never Store** | Secrets, tokens, credentials, 不必要的私有数据 | 永久不存储 | N/A |

**MVP 约束:** Event log 是 append-only 的，不做任何删除。Tier 4 的修剪和 Tier 3 的压缩是 post-MVP 优化。

---

## 第四部分: 6 Memory Verification Checks

当 Verification Gateway 执行 memory check 时运行：

1. **Event Log Integrity Check** — 验证 hash chain 完整, 无 missing/tampered entries
2. **Event Replay Check** — 从空状态重放所有事件, 验证重建状态与当前 state file 一致
3. **Projection Consistency Check** — 验证 state files 与 event log 派生状态一致
4. **Git Evidence Check** — 验证 git commit 引用的 event ID 在 event log 中存在
5. **Restart Recovery Check** — 模拟重启后状态重建的完整性
6. **Decision Context Drift Check** — 验证在相同事实下, 重启后的 gate 结果和 decision surface 不变
