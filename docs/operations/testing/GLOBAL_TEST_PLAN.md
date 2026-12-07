# AiCoding 全局功能测试计划

默认 Smoke 检查本地配置。Full 验证开发行为。Release 检查交付源码与发布说明，并生成 ZIP、清单和 SHA-256。

## 1. 测试目标

本计划用于验证 AiCoding 仓库在“功能收敛、Go Fast Path、C 语言 Skill、文档同步、Git 治理、生命周期/外部 skill 工作流、Release gate”上的实际可用性。

核心问题：

1. **功能是否收敛到 Go CLI 正式控制面**：lifecycle/doctor/verify/test/release 是否职责清晰，Smoke/Full/Release 是否只由唯一 test engine 执行。
2. **C 语言 skill 是否可验证风格一致性**：`C语言编程规范` 的 status、templates、fmt/check、C Kit fast verify、`.clang-format` 投影与 source-of-truth 是否一致。
3. **下载安装外部 skill / 创建用户 skill 相关流程是否规范**：kit registry、manifest、lifecycle plan、export、rollback/fresh-clone 路径是否可检查。
4. **Go 并发和核心对象是否可靠**：ExecutionPlan 的不可变选择、snapshot/digest、runner 并发、race 检查和 CLI 并发只读调用是否稳定。
5. **README 与文档是否同步**：README/README_CN/README_EN、COMMANDS、C 语言 Skill 文档、DocSync gate 是否对齐。
6. **Git 仓库治理是否可执行**：hook、repo-text、release-notes、tag audit、governance lint 是否可重复执行并输出 JSON。
7. **测试结果是否可交付给用户检查**：输出标准 Markdown 报告、JSON 结果、原始 stdout/stderr。

## 2. 测试原则

- **官方入口统一在 Go CLI**：`bin\aicoding.exe test --profile Smoke|Full|Release --json` 和 `bin\aicoding.exe test latest`。
- 三档的职责见[契约冻结与获取/激活边界](../../architecture/FREEZE_AND_ACQUISITION_BOUNDARY.md)。
- **所有命令必须有超时**：测试驱动使用 `context.WithTimeout`，禁止无限等待。
- **优先非破坏性测试**：默认只跑 plan/check/gate/export，不直接修改用户全局状态。
- **结果可追溯**：每个用例保留原始 stdout/stderr、耗时、退出码、判定依据。
- 成功运行写完报告后按 `test-results` 保留规则清理旧报告。失败或取消的运行保留现场。validation report 只有在无 Receipt/alias 引用时才可清理。详见[本地生成物观测与保留](../../COMMANDS.md#本地生成物观测与保留)。
- PR 和 push 运行 Full。手动发布在新 runner 从源码构建，运行 Release 并上传 ZIP 三件套和检查报告。每周执行独立的 Go 审计。
- **验证绑定内容**：成功运行可把 PASS 结论绑定到 Git Tree 与验证语义；commit message amend 不失效，tracked/untracked/submodule 脏状态 fail-closed。
- Smoke 和 Full 可按整树或节点复用结果。Release 每次实跑，只记录供推送校验的整树收据。
- Full 运行 Staticcheck。每周或手动审计分别执行 race 与完整 vet、可达漏洞扫描。执行失败会在 Actions 日志中标出。
- **测试夹具并行边界**：CLI、Kit、Validation Evidence 与 Test Engine 的包测试各由
  `TestMain` 一次建立只读 Git 模板，测试复制到自己的 `t.TempDir`；只有不调用
  `os.Chdir`、不写进程环境且不修改包级注入点的测试可使用 `t.Parallel()`。CLI 外部路由
  测试复用 `TestMain` 一次构建的二进制，构建失败在执行用例前 fail-fast。
- **数据化输出**：统计总用例、通过、失败、告警、跳过、总耗时、各命令耗时。
- **标准 Markdown 文档**：测试计划、测试用例、报告均使用 `.md`。
- **全局分功能框架**：用例按照 ENV/BOOTSTRAP/GO/C_LANGUAGE_SKILL/DOCSYNC/LIFECYCLE/EXPORT/FRESH_CLONE/README_DOCS/GIT_GOVERNANCE/PWSH_BOUNDARY/RELEASE_GATE 分类。

## 3. 测试层级

| 层级 | 说明 | 代表用例 |
|---|---|---|
| L0 静态治理 | 不执行仓库命令，只检查文件、配置、文档、registry | README、typed command catalog、registry digest、C 语言 Skill config |
| L1 快速命令 | 执行基础 CLI 命令，验证 JSON 和退出码 | bootstrap no-build、doctor、verify、`test --profile Smoke` |
| L2 功能门禁 | 执行唯一 Registry 中的功能域 gate | docsync、governance、export manifest、lifecycle plan |
| L3 并发/一致性 | 验证 ExecutionPlan 稳定摘要、并发执行只读命令或 race 检查 | runner/catalog unit tests、`go test -race`、并发 C 语言 status/templates |
| L4 发布验证 | 从固定源码构建，校验递归 gitlink，导出真实 ZIP | 手动 Release |

## 4. 测试数据

测试驱动记录以下数据：

| 字段 | 含义 |
|---|---|
| `id` | 用例编号 |
| `category` | 功能域 |
| `title` | 中文优先的人读用例名称；必须是无 `U+FFFD` 的有效 UTF-8 |
| `status` | PASS/FAIL/WARN/SKIP |
| `severity` | REQUIRED/WARN/OPTIONAL |
| `duration_ms` | 用例耗时 |
| `exit_code` | 命令退出码 |
| `timed_out` | 是否超时 |
| `command` | 实际命令 |
| `stdout_file` | stdout 保存路径 |
| `stderr_file` | stderr 保存路径 |
| `reason` | 判定原因 |
| `json_valid` | 是否成功解析 JSON 输出 |
| `profile` | smoke/full/release/manual |
| `TestCase.Node` | Registry 内部节点名；空值保守归一为 `repo`，不新增报告 schema 字段 |
| `executionMode` | `executed` 或 `reused`；不是新的结论状态 |
| `validationIdentity` | Tree、profile、plan、engine、config、toolchain、options 的内容身份 |
| `resultsDigest` | 当前 profile 选中用例的排序 `(id,status)` 摘要；Receipt 与审计逐用例核对 |
| `reusable` | 本次报告能否生成或继续引用 PASS Receipt |
| `reusableReason` | 不可复用的稳定原因，例如 dirty 或执行期间内容漂移 |

### 4.1 Smoke 和 Full 的节点 Receipt 分组

| 节点 | Registry 用例 | 输入范围与失效语义 |
|---|---|---|
| `go` | GO-001、004、005 | `*.go`、`go.mod`、`go.sum`、任意 `testdata/`；Go 输入变化即失效 |
| `docsync` | DOC-001/002/004 | 根 README/CHANGELOG、`docs/`、DocSync/Test Registry/报告/CLI 实现及 DocSync kit 配置 |
| `governance` | GIT-002…009 | Go、根文档、`.github/`、`docs/`、`config/` 与根治理文件 |
| `lifecycle-readonly` | LIFE-001…007、RC-001/002 | Go、`config/`、`CodingKit/` 与 `Taskfile.yml` |
| `repo` | 所有未标注用例 | 全部 tracked Tree entry；任何变化都失效 |

路径集合允许重叠，优先保证不出现静默假 PASS。每个可复用主体只执行一次
`git ls-tree -r -z --full-tree`，再从 mode/type/OID/path 批量派生所有节点摘要，不读取工作区文件。
dirty subject 完全禁用节点查询与发布。`--reuse off` 不查询节点，但成功执行后可发布 PASS 节点
Receipt；`--reuse auto` 可部分复用；`--verify-reuse` 始终真实执行并逐节点核对，失败节点永不缓存。

## 5. 通过标准

### 5.1 Smoke 通过标准

- ENV required 全部通过。
- Task `ensure-bin` 通过 checksum 在输入变化时生成 `bin/aicoding.exe`；BOOT-002/003 验证 CLI 与静态前置条件且不重复构建。
- 本地配置、CLI、文档和治理检查通过；`doctor --all`、`doctor perf` 的机器状态诊断按需执行。
- `test --profile Smoke --json` 成功。
- C 语言 status/templates 成功；C Kit 编译和行为验证由 Full 执行。
- README/COMMANDS/C 语言 文档存在且包含必要入口。
- Git hooks/repo-text 至少可执行或给出明确失败原因。

### 5.2 Full 通过标准

- `MOTOR-001` 执行有界工程解析、PWM/ADC/Shadow、采样拓扑与反馈年龄的Go回归。
- `MOTOR-002` 用主机GCC在O0/O2编译唯一C99模块，与独立Golden/离散对象交叉验证；
  包含单/双/三电阻、无效样本、参数变化和组合限压恢复。两项均为 Full 必需项，
  不操作设备，不能产生目标构建或实机WCET通过声明。

- Smoke 全部通过。
- `go test ./...` 成功。
- GO-005 Staticcheck 零告警。
- DocSync 全仓校验成功，只执行一次。
- lifecycle install/update/uninstall plan 成功。
- EXP-002 export manifest 静态验证成功，且 Full 不创建 ZIP。
- FRESH-003 fresh-clone 契约静态验证成功，且 Full 不复制仓库。
- governance lint/tag audit 成功。
- PowerShell budget 检查通过或输出可解释 WARN。
- Go 并发只读测试通过。

### 5.3 Release 通过标准

1. FRESH-001 核对所选源码树、发布入口、递归子模块的 gitlink、实际 HEAD 和工作区状态。
2. GIT-004 校验发布说明结构。
3. 前两项通过后，EXP-001 生成 ZIP、逐文件清单与归档 SHA-256。重新发布会重新生成三件套。

### 5.4 独立审计

每周审计对交付包运行 race 与完整 vet，对两个 Go 入口运行可达漏洞扫描。手动发布时也可选择上传后运行审计。具体命令见 [CI](../../COMMANDS.md#ci)。`doctor perf` 与 `fresh-clone` 保留为按需诊断。

## 6. 风险与边界

| 风险 | 处理 |
|---|---|
| 本机未安装 Task | Task 为可选短路由；自动 profile 不检查或安装，不产生警告 |
| `go test -race` 受 CGO/系统工具链影响 | 审计步骤报告失败，并保留工具链日志 |
| Release 的递归子模块缺失、HEAD 错误或有工作区改动 | FRESH-001 失败并给出子模块路径和原因 |
| 显式/周期性 fresh-clone 需要网络 | 公共命令报告失败并保留登记后的 `aicoding-fresh-clone-*` 现场；不把网络成本绑回 Release Registry |
| lifecycle install/update/uninstall 可能改用户状态 | 默认只执行 plan |
| `.exe` 仅 Windows | Linux/macOS 自动查找 `bin/aicoding` |
| 子模块未初始化 | bootstrap/governance/docsync 可能失败，报告中保留证据 |
| 本地测试报告持续累积 | 用 `cache clean --scope test-results --dry-run` 查看过期报告。保留最近 5 份、最近 3 份完整 FAIL、24 小时内的 FAIL，以及未完成和已跟踪 Markdown 引用的报告。 |
| 系统临时目录持续累积 | `doctor.cache-bloat` 对严格小写 `aicoding-*` 超过 20 个或 100MB 只告警；历史孤儿必须先 `cache clean --scope temp --dry-run --adopt` 审计，再显式回收 |

## 7. 用户检查重点

测试后请优先查看：

1. `report.md` 顶部摘要：失败/告警数量。
2. `C_LANGUAGE_SKILL` 区域：是否能证明 C/H 风格检查可重复执行。
3. `DOCSYNC` 区域：README 与文档同步是否真正通过。
4. `LIFECYCLE` 区域：外部 skill/kit plan 是否能稳定输出 JSON。
5. Full 报告中的 `GO` 区域记录单测和并发只读命令。race 结果见 Actions 审计日志。
6. `PWSH_BOUNDARY` 区域：PowerShell 是否仍超出专项边界。

## 8. README / leaf skill 文档边界

README.md 只作为顶层入口文档，测试只要求它索引稳定 hub 文档，例如 `docs/COMMANDS.md`。具体 leaf skill 文档，例如 `docs/guides/C_LANGUAGE_SKILL.md`，由 `DOCS-005` 和 `docs/COMMANDS.md` 覆盖，不要求 README 逐个列出。
