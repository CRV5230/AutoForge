([Files][1])([Files][2])([Files][3])([Files][4])([Files][5])([Files][6])([Files][7])

我不建议把你的原始内容全部塞进一次 `/deep-interview`。它现在同时要求“需求访谈、竞品调研、编程哲学、项目全景、功能 spec、阶段计划”，范围太大，Claude Code 很容易提前定型、遗漏边界，最后生成一大坨 Markdown 但不可执行。

更稳的做法是拆成 **6 批提示词**：

1. 需求澄清
2. 竞品/方法论调研
3. 产品哲学与项目全景
4. 功能 spec 与架构设计
5. 初始化仓库与 Bootstrap Memory
6. QA 门禁与下一轮任务拆解

OMC 当前确实适合这种拆法：`deep-interview` 用于苏格拉底式需求澄清，`ralplan` 用于共识规划，`ralph` 用于自循环执行，`ultraqa` 用于测试—验证—修复循环，`team` 可做多 agent 协同；但要注意 `/team` 是 Claude Code 会话内 team 工作流，而 `omc team` 是终端/tmux worker 路线，你这个项目初始构建阶段优先用会话内技能即可。([GitHub][8])
OpenSpec 的优势是轻量 spec 层、按 change 组织 proposal/spec/design/tasks，Superpowers 的优势是把“先澄清—再签核—再计划—再实现—再审查”固化成开发方法论，这两者都值得参考，但你的项目重点应该放在 **Codex 增强型 harness 的状态、记忆、门禁、任务切片和人类低负担确认机制** 上，而不是复刻它们。([GitHub][9])

---

## 批次 1：需求澄清提示词

```markdown
/oh-my-claudecode:deep-interview

# 任务：为 Codex 增强型 AI Harness 项目做深度需求澄清

你现在不是代码执行者，而是产品架构访谈者、系统设计顾问和 AI Coding Workflow 研究者。

我希望在当前项目下构建一个完整的 Coding Agent 增强插件 / 外部 AI Harness。该项目当前只针对 Codex，不以替代 Codex 为目标，而是增强 Codex 在大型项目中的需求澄清、Spec 构建、任务拆分、计划执行、阶段验收、记忆沉淀和持续推进能力。

## 一、硬约束

1. 当前只针对 Codex 构建。
2. 目标是增强 Codex，而不是替代 Codex。
3. 不做模型反代，不做绕过套餐限制，不做“把 Codex 包装成 API”的方案。
4. 可以参考 oh-my-codex、oh-my-claudecode、OpenSpec、Superpowers、Spec Kit 等项目，但只能参考理念和功能边界，不能照搬结构。
5. 技术栈优先考虑 Go。如果 Go 对某些模块没有优势，可以接受 Go + Python / Node.js 等多语言共存，但必须说明原因。
6. 项目应服务于真实大型项目开发，而不是 demo。
7. 生成内容必须可落地到文件、目录、命令、状态机、数据结构和执行流程。

## 二、项目初始目标

我希望这个系统在使用 Codex 完成整个项目时，至少具备以下能力：

1. 在项目开始前，通过深度访谈生成足够具体的项目 Spec。
2. 能够根据我的回答自动形成项目全景图，包括目标、模块、组件、功能、边界、风险、里程碑。
3. 当项目目标、组件、模块或功能发生变化时，能够及时修正全景图、Spec、计划和任务队列。
4. 能够基于 Spec 生成严格可执行的实施计划，并让 Coding Agent 按计划执行。
5. 每个阶段结束后设置门禁，交叉判断该阶段是否真的完成，而不是只看 agent 自己声称完成。
6. 能够减少长篇 Markdown 报告带来的人类确认疲劳，用更短、更结构化、更关键的确认机制替代“让人读几十页文档”。

## 三、我在实践中遇到的问题

请重点围绕以下真实问题进行追问和澄清：

1. 项目初始 Spec 通常不完整，很多组件、模块、功能需要在实施前或实施中再次局部 Spec。
2. 项目实施可以按模块、组件、功能、阶段、风险、依赖等多种角度拆分。我不确定哪种拆分方式最适合 AI Coding。
3. Spec、任务、审查、报告经常生成过长 Markdown，人类不愿意认真看，导致项目实际被完全交给 AI，缺少有效人工确认。
4. AI 在长期项目中容易出现目标漂移、计划漂移、完成度幻觉、重复实现、忘记前文、跳过测试、把文档当完成。
5. 多 agent / 多任务并行虽然快，但容易出现上下文不一致、接口不一致、重复劳动和合并困难。
6. 我希望系统既能自循环推进，又不能失控；既能减少人工负担，又要保留关键决策点。

## 四、你需要先做什么

请不要直接设计架构，不要直接写代码，不要直接给实施计划。

你需要先对我进行需求访谈。访谈目标是消除歧义，而不是展示你知道很多工具。

请从以下角度追问：

1. 项目定位：这是 CLI、Claude Code/OMC 插件、Codex 外部编排器、还是多形态工具？
2. Codex 集成方式：通过 `codex exec`、工作区文件、AGENTS.md、任务文件、Git diff、还是其他方式？
3. 用户交互方式：命令行、TUI、Markdown 工作流、VS Code、Web UI 是否需要？
4. 记忆系统：需要记录哪些内容？项目全景、决策、Spec、任务、验收、失败案例、提示词版本是否都要记录？
5. 门禁系统：阶段完成应该如何判断？测试、静态检查、代码审查、文件产物、人工签核分别占什么权重？
6. 人类低负担确认机制：如何把长报告压缩成可决策摘要？
7. 多 agent 策略：MVP 是否先不做并行，只做单 agent 严格状态机？
8. 技术栈：Go 是否作为主控层？Python/Node 是否只做辅助？
9. MVP 边界：第一版必须完成什么，明确不做什么？
10. 与现有产品差异：相比 OpenSpec、Superpowers、OMX、OMC，本项目到底要在哪些方面超越？

## 五、输出格式

请输出以下内容：

1. `需求澄清摘要`
   - 不超过 1000 字。
   - 只总结已经明确的内容。

2. `关键歧义清单`
   - 按 P0 / P1 / P2 分级。
   - P0 是不澄清就无法设计的内容。

3. `建议的追问问题`
   - 每个问题必须说明为什么重要。
   - 每个问题给出 2-4 个可选答案，方便我快速选择。

4. `初步 MVP 边界草案`
   - 分为 Must Have / Should Have / Won't Have。

5. `下一步建议`
   - 明确下一步是否进入竞品调研、产品哲学设计、项目全景图，还是继续访谈。
```

---

## 批次 2：竞品与方法论调研提示词

```markdown
/oh-my-claudecode:external-context

# 任务：调研 AI Coding Workflow / Spec-Driven Development / Agent Harness 相关项目

你现在是 AI Coding Workflow 研究员和产品架构分析师。

请基于公开资料调研以下项目或方法论：

1. oh-my-codex
2. oh-my-claudecode
3. OpenSpec
4. Superpowers
5. Spec Kit
6. Kiro
7. BMAD
8. 其他你认为与 AI Coding、Spec-Driven Development、Agent Harness、Multi-Agent Coding Workflow 相关的重要项目

## 一、调研目标

本次调研不是为了照搬功能，而是为了识别：

1. 这些项目解决了什么问题。
2. 这些项目没有解决什么问题。
3. 它们背后的编程哲学是什么。
4. 它们在大型项目、长期任务、多人协作、AI 自循环、人类确认、门禁验收方面的局限。
5. 我们的 Codex 增强型 AI Harness 应该如何避开它们的问题，并形成自己的优势。

## 二、重点分析维度

请按以下维度分析每个项目：

1. 核心定位
2. 典型工作流
3. 主要功能
4. 编程哲学
5. 对 Spec 的处理方式
6. 对任务拆分的处理方式
7. 对记忆 / 状态 / 上下文的处理方式
8. 对测试 / 验收 / 门禁的处理方式
9. 对多 agent / 并行执行的处理方式
10. 对人类确认负担的处理方式
11. 优点
12. 缺点
13. 不适合我们的地方
14. 可借鉴但需要改造的地方

## 三、必须回答的问题

请重点回答：

1. 为什么纯 prompt-flow 不足以支撑长期项目？
2. 为什么只做 Spec-Driven Development 仍然不够？
3. 为什么只做多 agent 并行可能会失控？
4. 为什么长 Markdown 报告会削弱人类确认质量？
5. 为什么 AI Coding 需要“状态机 + 记忆 + 门禁 + 人类低负担确认”？
6. 我们的项目如果要超越现有工具，应该避免哪些伪创新？
7. 我们真正应该创新的核心点是什么？

## 四、输出格式

请输出：

1. `竞品对比表`
2. `方法论对比`
3. `现有产品共同缺口`
4. `我们的机会点`
5. `不应该做的方向`
6. `可借鉴的功能清单`
7. `需要被重新设计的功能清单`
8. `对本项目 MVP 的影响`
9. `参考资料列表`

要求：

- 所有事实性结论必须标注来源。
- 不要为了显得全面而堆砌资料。
- 重点服务于后续项目设计。
```

---

## 批次 3：产品哲学与项目全景图提示词

```markdown
/oh-my-claudecode:ralplan

# 任务：基于需求访谈和竞品调研，形成项目编程哲学与项目全景图

你现在是项目总架构师、产品方法论设计者和 Coding Agent Harness 设计者。

请基于前面已经完成的需求澄清与竞品调研，设计一个面向 Codex 的增强型 AI Harness 项目。

## 一、项目核心定位

本项目不是新的大模型，不是 Codex 替代品，不是模型反代服务，也不是简单 prompt 集合。

本项目应定位为：

> Codex-first 的外部 AI Harness / 编排与治理层，用于增强 Codex 在大型项目中的需求澄清、Spec 演进、任务切片、状态管理、记忆沉淀、阶段门禁、质量审查和长期持续推进能力。

## 二、必须形成的编程哲学

请为本项目设计一套清晰的编程哲学，至少回答：

1. 人类应该在什么时候介入？
2. AI 应该在什么时候自主推进？
3. 什么信息必须进入长期记忆？
4. 什么信息只适合进入短期任务上下文？
5. Spec 应该一次性完整，还是渐进式演进？
6. 任务应该按模块拆、功能拆、组件拆、风险拆，还是混合拆？
7. 阶段完成应该由谁判断？
8. 如何防止“文档完成幻觉”？
9. 如何防止“代码实现幻觉”？
10. 如何防止“计划漂移”？
11. 如何把长文档变成人类愿意确认的短决策卡？
12. 如何让 Codex 既能持续执行，又不会失控？

## 三、建议采用的核心流程

请设计一套完整但可落地的流程。流程至少包括：

1. Project Intake：项目输入与目标澄清
2. Deep Interview：深度访谈
3. Panorama Build：项目全景图构建
4. Progressive Spec：渐进式 Spec
5. Work Breakdown：任务拆分
6. Execution Plan：实施计划
7. Codex Dispatch：Codex 执行任务
8. Evidence Collection：证据收集
9. Gate Review：阶段门禁
10. Human Decision Card：人类低负担确认卡
11. Memory Commit：记忆提交
12. Plan Reconciliation：计划修正
13. Next Slice Generation：下一阶段任务生成

## 四、项目全景图

请构建项目全景图，至少包括：

1. 项目目标
2. 非目标
3. 用户角色
4. 核心使用场景
5. 系统边界
6. 主要模块
7. 模块之间的数据流
8. 模块之间的控制流
9. 关键状态机
10. 关键数据结构
11. 关键文件目录
12. 关键命令
13. 与 Codex 的交互方式
14. 与 Git 的交互方式
15. 与本地文件系统的交互方式
16. 与可选外部工具的交互方式
17. 风险与约束
18. MVP 范围
19. 后续扩展路线

## 五、技术栈建议

请务实选择技术栈。优先考虑：

1. Go 作为主控 CLI / 编排器 / 状态机实现语言。
2. SQLite 作为本地状态存储。
3. JSONL 作为事件日志。
4. YAML 作为 workflow/spec/task 配置格式。
5. Markdown 作为人类可读报告格式。
6. Git CLI 作为变更检测和证据收集基础。
7. Codex CLI 作为第一阶段执行器。
8. Python / Node.js 仅在确有优势时作为辅助模块。

如果你认为某些选择不合理，必须给出替代方案和理由。

## 六、输出文件建议

请不要写代码。请生成以下设计文档草案：

1. `docs/00-product-philosophy.md`
2. `docs/01-project-panorama.md`
3. `docs/02-core-workflow.md`
4. `docs/03-module-map.md`
5. `docs/04-state-and-memory.md`
6. `docs/05-gate-review.md`
7. `docs/06-mvp-scope.md`
8. `docs/07-risk-register.md`

## 七、输出要求

1. 不要堆砌概念。
2. 每个模块都必须说明为什么需要。
3. 每个流程节点都必须说明输入、输出、状态变化和失败处理。
4. 每个门禁都必须说明验收证据。
5. 所有文档必须服务于后续代码实现。
6. 对于不确定内容，标记为 `待确认`，不要编造。
```

---

## 批次 4：功能 Spec 与分阶段计划提示词

```markdown
/oh-my-claudecode:ralplan

# 任务：为 Codex 增强型 AI Harness 生成功能 Spec 与分阶段实施计划

你现在是系统架构师、技术负责人和实施计划审查者。

请基于已生成的项目哲学、项目全景图和核心流程，进一步生成可实施的功能 Spec 与分阶段计划。

## 一、目标

将项目从“理念与全景图”推进到“可编码实现”的状态。

你需要把系统拆成清晰模块，并为每个模块生成：

1. 功能目标
2. 输入输出
3. 核心数据结构
4. 状态变化
5. 错误处理
6. 文件落点
7. CLI 命令
8. 测试策略
9. 门禁标准
10. 是否属于 MVP

## 二、建议模块

请至少评估并设计以下模块：

1. CLI Entry
   - 项目初始化
   - 工作流启动
   - 状态查看
   - 阶段推进
   - 门禁检查

2. Project Memory
   - 项目全景记忆
   - 决策记录
   - Spec 版本
   - 任务历史
   - 验收证据
   - 失败案例

3. Progressive Spec Engine
   - 全局 Spec
   - 模块 Spec
   - 功能 Spec
   - 变更 Spec
   - Spec Diff
   - Spec Reconciliation

4. Workflow Engine
   - 工作流定义
   - 阶段状态机
   - 任务队列
   - 重试策略
   - 暂停 / 恢复
   - 人类确认点

5. Codex Executor Adapter
   - 通过 `codex exec` 执行任务
   - 生成 Codex prompt
   - 收集输出
   - 记录日志
   - 处理失败
   - 不接管 Codex 内部实现

6. Gate Review Engine
   - 文件证据
   - Git diff 证据
   - 测试证据
   - 静态检查证据
   - 文档证据
   - 人类确认证据
   - 综合评分与阻断规则

7. Human Decision Card
   - 把长报告压缩成短确认卡
   - 标注关键变化、风险、待确认项、下一步
   - 支持 approve / reject / revise / ask-more

8. Report System
   - 长报告归档
   - 短摘要展示
   - 决策卡生成
   - 证据链接

9. Prompt Template System
   - Prompt 模板
   - 变量注入
   - 任务上下文裁剪
   - 防止 Prompt 漂移

10. Safety and Governance
    - 不保存密钥
    - 不越权访问
    - 不绕过认证
    - 不自动执行高风险命令
    - 所有外部命令可审计

## 三、分阶段计划

请把实施计划拆成阶段。每个阶段必须包含：

1. 阶段目标
2. 进入条件
3. 具体任务
4. 产物文件
5. 测试方式
6. 门禁标准
7. 失败处理
8. 人类确认卡内容
9. 下一阶段触发条件

建议阶段：

1. Phase 0：仓库初始化与治理文档
2. Phase 1：CLI 骨架与项目初始化
3. Phase 2：本地状态存储与事件日志
4. Phase 3：Project Memory
5. Phase 4：Progressive Spec Engine
6. Phase 5：Workflow Engine
7. Phase 6：Codex Executor Adapter
8. Phase 7：Gate Review Engine
9. Phase 8：Human Decision Card
10. Phase 9：端到端 MVP 工作流
11. Phase 10：真实项目试运行与修正

## 四、输出文件

请生成或更新以下文件：

1. `specs/000-system-overview.md`
2. `specs/001-cli-entry.md`
3. `specs/002-project-memory.md`
4. `specs/003-progressive-spec.md`
5. `specs/004-workflow-engine.md`
6. `specs/005-codex-executor-adapter.md`
7. `specs/006-gate-review.md`
8. `specs/007-human-decision-card.md`
9. `plans/000-roadmap.md`
10. `plans/001-mvp-implementation-plan.md`
11. `plans/002-gate-policy.md`
12. `plans/003-test-strategy.md`

## 五、严格要求

1. 不要开始写业务代码。
2. 不要把所有功能都塞进 MVP。
3. 每个模块必须区分 MVP / Post-MVP。
4. 每个任务必须能被 Codex 独立执行。
5. 每个阶段必须有验收证据。
6. 每个阶段必须有人类低负担确认卡。
7. 对不确定内容标记 `待确认`。
8. 如果发现当前全景图不合理，先修正全景图，再生成计划。
```

---

## 批次 5：初始化仓库骨架提示词

这一批才进入实际构建。建议先用 `ralph`，不要一上来用 `autopilot`。

````markdown
/oh-my-claudecode:ralph

# 任务：初始化 Codex 增强型 AI Harness 项目仓库骨架

你现在是谨慎的工程实现者。请只实现项目初始化骨架，不要提前实现复杂业务逻辑。

## 一、执行前检查

在写代码前，请先阅读以下文档：

1. `docs/00-product-philosophy.md`
2. `docs/01-project-panorama.md`
3. `docs/02-core-workflow.md`
4. `docs/03-module-map.md`
5. `docs/04-state-and-memory.md`
6. `docs/05-gate-review.md`
7. `docs/06-mvp-scope.md`
8. `specs/000-system-overview.md`
9. `plans/001-mvp-implementation-plan.md`

如果这些文件不存在，请停止，并输出缺失文件清单，不要自行发明设计。

## 二、本阶段目标

完成 Phase 0：仓库初始化与治理文档。

本阶段只允许完成以下内容：

1. 创建项目目录结构。
2. 创建基础 README。
3. 创建 AGENTS.md / CLAUDE.md / 项目治理说明。
4. 创建 Go 项目基础结构。
5. 创建 CLI 入口骨架。
6. 创建配置目录。
7. 创建 memory / specs / plans / workflows / reports / logs 等目录。
8. 创建事件日志和 SQLite 状态存储的接口定义，但不要求完整实现。
9. 创建最小可运行命令，例如：
   - `autoforge version`
   - `autoforge init`
   - `autoforge status`
10. 创建最小测试，确保项目可以构建和运行。

## 三、建议目录结构

请评估并生成类似结构：

```text
.
├── README.md
├── AGENTS.md
├── CLAUDE.md
├── go.mod
├── cmd/
│   └── autoforge/
│       └── main.go
├── internal/
│   ├── cli/
│   ├── config/
│   ├── memory/
│   ├── workflow/
│   ├── spec/
│   ├── gate/
│   ├── executor/
│   ├── report/
│   └── eventlog/
├── pkg/
├── docs/
├── specs/
├── plans/
├── workflows/
├── prompts/
├── reports/
├── memory/
├── logs/
├── testdata/
└── scripts/
```
````

你可以调整结构，但必须说明调整原因。

## 四、实现要求

1. 使用 Go 作为主语言。
2. CLI 可以使用 Cobra；如果不用 Cobra，必须说明原因。
3. 配置优先使用 YAML。
4. 事件日志预留 JSONL。
5. 状态存储预留 SQLite。
6. 所有命令必须有清晰 help 文本。
7. 不要引入复杂依赖。
8. 不要实现 Codex 执行器，只保留接口。
9. 不要实现完整 workflow engine，只保留骨架。
10. 所有新增文件必须服务于前面 Spec。

## 五、测试要求

至少完成：

1. `go test ./...`
2. `go run ./cmd/autoforge version`
3. `go run ./cmd/autoforge init --dry-run`
4. `go run ./cmd/autoforge status`

如果命令名或路径调整，必须更新 README。

## 六、输出要求

请输出：

1. 修改文件清单。
2. 新增目录说明。
3. 当前已实现能力。
4. 当前未实现能力。
5. 如何运行。
6. 测试结果。
7. Phase 0 门禁判断。
8. 下一阶段建议。

## 七、门禁标准

只有满足以下条件，Phase 0 才能判定通过：

1. 项目可以构建。
2. 基础 CLI 可以运行。
3. 目录结构与 Spec 一致。
4. README 能指导首次运行。
5. 没有提前实现超出 Phase 0 的复杂功能。
6. 测试通过。

````

---

## 批次 6：QA 门禁提示词

```markdown
/oh-my-claudecode:ultraqa

# 任务：对 Phase 0 项目初始化结果进行 QA 门禁审查

你现在是严格的质量审查者，而不是实现者。

请基于项目文档、Spec、计划和当前代码，对 Phase 0 进行验收。

## 一、审查范围

只审查 Phase 0：仓库初始化与治理文档。

不要审查后续尚未实现的模块是否完整。

## 二、必须检查

1. 文档是否存在：
   - README.md
   - AGENTS.md
   - CLAUDE.md
   - docs/
   - specs/
   - plans/

2. Go 项目是否可运行：
   - `go test ./...`
   - `go run ./cmd/autoforge version`
   - `go run ./cmd/autoforge init --dry-run`
   - `go run ./cmd/autoforge status`

3. 目录结构是否与计划一致。

4. CLI help 是否清晰。

5. 是否提前实现了不属于 Phase 0 的复杂功能。

6. 是否存在明显架构问题：
   - 包职责混乱
   - 内部模块循环依赖
   - 配置与状态混在一起
   - 文档与代码不一致
   - 命令名与 README 不一致

7. 是否存在后续扩展风险：
   - 无法接入 Codex Executor
   - 无法接入 Workflow Engine
   - 无法接入 Gate Review
   - 无法记录事件日志
   - 无法沉淀 Project Memory

## 三、输出格式

请输出：

1. `Phase 0 验收结论`
   - PASS / CONDITIONAL PASS / FAIL

2. `证据清单`
   - 每条结论必须对应文件、命令或测试结果。

3. `问题清单`
   - 按 Blocker / Major / Minor 分级。

4. `必须修复项`
   - 只列影响 Phase 0 通过的问题。

5. `建议修复项`
   - 不阻断 Phase 0，但建议后续处理。

6. `人类确认卡`
   - 不超过 500 字。
   - 只包含是否进入 Phase 1 需要我决策的信息。

7. `下一阶段输入`
   - 为 Phase 1 生成一个短任务摘要。
````

---

## 后续可选：把流程沉淀成 OMC Skill

当你跑完前几轮，流程稳定后，可以让 OMC 的 `learner` 把这套流程沉淀成你自己的项目初始化 skill。OMC registry 中 `learner` 的定位就是从当前会话提取 learned skill，适合在你验证流程有效后再用。([Tessl][10])

```markdown
/oh-my-claudecode:learner

# 任务：将本会话沉淀为 AutoForge 项目初始化 Skill

请基于本会话中已经验证有效的流程，提取一个可复用的 Skill，用于以后初始化 Codex-first AI Harness / AutoForge 类项目。

## Skill 目标

帮助用户完成：

1. 需求深度访谈
2. 竞品与方法论调研
3. 产品哲学设计
4. 项目全景图构建
5. Progressive Spec 生成
6. 分阶段实施计划
7. Phase 0 仓库初始化
8. QA 门禁
9. 下一阶段任务生成

## 要求

1. 不要把一次性项目细节硬编码进 Skill。
2. 保留可配置变量：
   - 项目名
   - 目标执行器
   - 技术栈
   - MVP 范围
   - 是否允许多 agent
   - 是否允许自动执行命令
   - 门禁强度
3. Skill 必须强调：
   - 先澄清，再计划，再执行
   - 长报告归档，短决策卡给人类确认
   - 阶段必须有证据，不接受“我完成了”式结论
   - Spec 可以渐进演进，但每次变更必须留下记录
4. 输出 `SKILL.md` 草案。
```

---

## 我建议你实际执行顺序

先跑：

```markdown
/oh-my-claudecode:deep-interview
```

用 **批次 1**。

等它问完问题、你回答后，再跑：

```markdown
/oh-my-claudecode:external-context
```

用 **批次 2**。

然后再进入：

```markdown
/oh-my-claudecode:ralplan
```

用 **批次 3 和 4**。

最后才用：

```markdown
/oh-my-claudecode:ralph
```

做仓库初始化。

不要一开始用 `autopilot`。你的任务属于”项目方法论 + 架构 + 长期 workflow + 工具实现”，如果一开始全自动，很容易生成看起来完整但后续难维护的骨架。

---

## 实际执行记录 (2026-05-11)

| 批次 | 内容 | 状态 | 产物 |
|------|------|------|------|
| 1. 需求澄清 | deep-interview | ✅ | `.omc/specs/deep-interview-auto-forge-v2.md` (17轮, 30% ambiguity) |
| 2. 竞品调研 | external-context | ✅ | `.omc/research/competitive-analysis.md` |
| 3. 产品哲学与全景 | 直接合成已有决策 | ✅ | `docs/00-07` (8份设计文档) |
| 4. 功能Spec与计划 | ralplan共识 | ✅ | `.omc/plans/auto-forge-v2-implementation.md` (2次迭代, APPROVED) |
| 5. 仓库初始化 | ralph | ⬜ 待执行 | |
| 6. QA门禁 | ultraqa | ⬜ 待执行 | |

**实际执行与计划的偏差:**
- 批次 3+4 合并：ralplan 在批次 1 之后就已经执行（作为 deep-interview 的 execution bridge），产生了实现计划。批次 3 的设计文档在批次 2 竞品调研完成后补充。
- 批次 2 在批次 3/4 之后补充，而非原定的在 deep-interview 之后。这影响了竞品调研对设计文档的 pre-influence（设计文档已经定稿后才完成调研），但调研结论确认了设计的差异化方向。

[1]: file://my_files/file_00000000c304720c8e55a09261741db1 "粘贴的文本 (1).txt"
[2]: file://my_files/file_0000000051dc71fdbf2165ecbc8c1384 "codex_models.txt"
[3]: file://my_files/file_00000000e42871f880ee1fb42585cb65 "create_resume_template.py"
[4]: file://my_files/file_00000000f84c720694dbacf551fb4a81 "01-level2-breakdown.md"
[5]: file://my_files/file_00000000806c7206a87ab28e1cabd415 "01-level2-breakdown.md"
[6]: file://my_files/file_00000000c92872099f2bd107dfc7b2aa "01-level2-breakdown.md"
[7]: file://my_files/file_000000002ff07209933422b1afdc0c7f "01-level2-breakdown.md"
[8]: https://github.com/yeachan-heo/oh-my-claudecode "GitHub - Yeachan-Heo/oh-my-claudecode: Teams-first Multi-agent orchestration for Claude Code · GitHub"
[9]: https://github.com/Fission-AI/OpenSpec "GitHub - Fission-AI/OpenSpec: Spec-driven development (SDD) for AI coding assistants. · GitHub"
[10]: https://tessl.io/registry/skills/github/Yeachan-Heo/oh-my-claudecode "Tessl • The package manager for agent skills"
