# Changelog

## [Unreleased]

- **build(skills)**：将 Codex-Skills 依赖固定到 `26d3c5e`，`full` 配置同步 Matt Pocock Skills `v1.3.2` 的 27 个正式技能，新增 `implement-spec`、`pr`、`retro`，移除 `resolving-merge-conflicts` 的注册和运行入口。 / Pin Codex-Skills to 26d3c5e and align the full profile with all 27 promoted Matt Pocock Skills in v1.3.2, adding implement-spec, pr and retro and retiring resolving-merge-conflicts.

- **feat(skills)**：`full` 配置从 Codex-Skills 提交 `d995a11` 注册独立需求发现技能，调用名为 `$dfe`。 / Register the standalone DFE requirements discovery skill in the full runtime profile.

- **perf(ci)**：Full 和手动 Release 完成递归检出后只构建一次 CLI。每周 Go 审计只检出主仓和固定版本的 Skills，部署密钥仅用于检出 Skills。 / Build the CLI once for Full and Release, limit the weekly checkout to its inputs, and scope the deploy key to the private checkout.

- **fix(plugin)**：AiCoding 插件跟随 Codex-Skills 提交 `454b191`。更新命令将旧安装迁移到 Codex 的 `local` 目录，按源码提交和内容摘要检查安装结果。 / Follow the pinned Codex-Skills commit and migrate existing installs to the unversioned Codex cache slot.

- **perf(release)**：普通 Release 依次核对源码和递归子模块、验证发布说明、生成 ZIP、清单及 SHA-256。已有收据仍可供 main 和标签推送核对，每次发布都重新出包。Go、C、电机与安装行为由 Full 验证，race、vet 和可达漏洞扫描由每周或手动审计执行。 / Build each release package from verified sources, keep exact-tree push receipts, and run behavioral and security checks separately.

- **perf(ci)**：手动发布在一台 runner 上从源码构建、校验、打包并上传。每周或手动勾选时追加收据审计与性能检查。Release 交付回归与其他检查并行，大包并行压缩后按原顺序写入 ZIP。 / Run cold delivery and optional audits on one runner, overlap delivery checks and preserve ZIP contents with parallel compression.

- **perf(release)**：将 Release 收敛到随包组件、安装计划、源码与产物检查。打包、安装、发布门禁和收据在同一轮单测中执行 race 和 vet，直接验证 Git 树与递归子模块。检出目录错配时报告两侧路径。发布 ZIP 流式生成。CI 复用干净检出，缓存清理为历史失败报告设定保留期限。 / Test the delivery packages with race detection and vet, scan shipped CLI entry points, verify pinned source trees in place, stream ZIP exports and bound retention of generated failure reports.

- **build(skills)**：将 `CodingKit/agents/skills` 固定到 Codex-Skills `v2026.12.07`（`842f554`）。通过 Marketplace 更新后，可创建配对的 C 源文件和头文件、同步公开接口索引并检查导出声明。 / Pin the Marketplace plugin to Codex-Skills `v2026.12.07` for C file scaffolding, public API indexes and export checks.

- **fix(skills)**：将 Codex-Skills 固定到 `9f84509`，通过 AiCoding Marketplace 安装或重装即可获得修复后的 C# 文件头索引与 XML 注释检查。 / Pin Codex-Skills at `9f84509` so Marketplace installs and reinstalls use the corrected C# file header index and XML documentation checks.

- **feat(skills)**：将 Codex-Skills 固定到 `4483b6b`，通过 Marketplace 提供 WPF 离线 HTML 原型模板及锁稿后转译为 XAML 的工作流。 / Pins Codex-Skills at `4483b6b` to deliver offline WPF prototyping and the approved HTML-to-XAML workflow through Marketplace.

- **feat(skills)**: 更新 Codex-Skills 子模块至 `706c54f`，发布 C# 仓库初始化、EditorConfig 和 AGENTS.md 规则块维护。 / Refreshes the packaged C# Skill with repository initialization and managed AGENTS.md rules.

- **feat(skills)**: 将 Codex-Skills 子模块更新至 `f280428`，通过 AiCoding Marketplace 分发 C# 文件头与公开成员索引 Skill，以及更新后的 C 命名规范。 / Pins the verified plugin with C# file headers and public member indexing, plus the updated C naming rules.

- **feat(simulink)**: 将离散域直接数字设计写入工程规范，更新离散 PID 对比测试、独立 I/f 电流与频率给定和 MIT 支路采样，按功能归档 PMSM 源库、测试台及受保护模型并同步接口和参数文档。 / Documents direct digital design, updates the discrete PID, I/f and MIT models, and organizes the PMSM libraries and distribution artifacts.

## [1.4.0] - 2026-11-12

- **fix(toolchain)**: 将 Go 构建工具链更新至 1.26.11 安全补丁，修复 Release 扫描命中的 `GO-2026-6859`，同步 CI、README 和治理配置。 / Updates the pinned Go toolchain to 1.26.11 to address GO-2026-6859.

- **feat(matlab)**: 新增五参数 MIT Mode 单关节仿真与五段式、七段式 SVPWM 库；拆分 Clarke/Park 源库并保留兼容入口，同步速度环与位置环路径及受保护模型索引。 / Adds joint MIT Mode and both SVPWM variants, and reorganizes the transform and motion libraries.

- **docs(motor)**: 简化 `McMotor.version` 的字段说明并保留非零约束。 / Simplifies the motor parameter version comment and retains the nonzero requirement.

- **feat(matlab)**: 为25份Simulink库发布42份受保护模型，记录端口契约、固定配置、原库链接对照和SHA-256；库目录按中文功能名归档，观测器集中维护，工程文档重新分组；验证离散并联PID回算与参考模型的等效关系。 / Adds protected Simulink library distribution, documents interface contracts and verifies equivalent PID back calculation.

- **feat(matlab)**: 新增凸极无位置SensorlessFieldWeakeningFOC App，EEMF、MTPA/弱磁、SVPWM和物理桥共用真实母线，低EMF互锁处理旋转复位/禁能/方向事件；7项核心＋9项边界检查含2项明确反例。新增17份本地M、29组Scope、六组日志、运行/波形/LaTeX推导；M重建及正式路径默认六组逐点一致，原359份M/SLX保持未变。总计26个功能模块/72份工程模型；MRAS/EKF/UKF/sigmoid物理App共40项通过，代表性MRAS状态更新double/single MEX与double SIL通过，完整App SIL/C2000未执行。目录统一simulink与app_models，本地参数M、两份公式docs、符号/SI映射、路径及清理脚本同步。 / Adds reproducible salient sensorless field weakening with physical bus, restart interlock, 16 checks and exact formal replay.

- **fix(mcp)**: 配置清单与探针支持 Codex MCP 配置中的小数秒超时。 / Accepts fractional timeout seconds in configured MCP inventory and probes.

- **perf(ci)**: 将常规 Full 限定在 PR 和 push。每周与手动触发继续执行 Release 冷验证与复用审计、独立克隆回归和 Doctor 性能检查。 / Runs the regular Full job on PRs and pushes and keeps scheduled and manual validation coverage.

- **fix(test)**: 移除自动测试中的可选 Task 可用性探针及 Release CI 的 Task 安装步骤；缺少 Task 不再产生警告，Taskfile 仍保留为可选命令短路由。 / Removes optional Task probing and CI installation so native CLI validation stays warning-free when Task is absent.

- **fix(ci)**: 为私有 Codex-Skills 配置单仓库只读 Deploy Key 与 Actions Secret，按 gitlink 检出并初始化递归依赖；四个 CI job 复用同一检出步骤，保留 Full/Release 验证入口和 SSH 凭据自动清理。 / Restores private dependency checkout with repository-scoped read-only access and exact source pins.

- **perf(test)**: 精简默认测试分工：test 默认 Smoke，开发树可直接验证；Full 保留单测、Staticcheck 和领域回归，race、vet 与漏洞扫描集中在 Release，性能探针改为按需；合并重复 DocSync，补齐 Agent Patch Kit 临时目录与禁止暂存规则。 / Streamlines development validation while retaining release evidence and focused diagnostics.

- **fix(skills)**: 将 C 语言 Skill 的平台 CLI、配置、schema、Taskfile、测试分类及文档统一到 `C语言编程规范`；锁定已推送并验证的 Codex-Skills `8f27fdf` 正式插件包，通过 Marketplace 刷新安装；C Kit schema 迁入通用目录，保留 C99 语言标准与历史验证记录。 / Aligns platform C Skill identities and references, pins the verified source and Release package, and refreshes the installed plugin through Marketplace.

- **docs(matlab)**: 将主参考书符号表写入UserDocs，采用用户修订的最新稿并逐字节核对；rules第13节将其设为工程符号依据，README/索引同步，程序标识和工程单位在模块parameter中映射。 / Establishes the user-maintained symbol table as the project's notation reference.

- **feat(matlab)**: 新增FlyingFluxFOC物理带速App，关断观察磁链、准备电流PI积分后同向接通PWM；13项物理MIL与8组纯M通过，含正反转、旋转中复位/禁能再捕获、失锁续流、明确拒绝及高速被动整流。保存13份本地M、8处共享链接、7组Scope和34/19/29列日志，当前M重建/正式路径默认逐值一致，331份原M/SLX保持不变；SIL与目标验证继续。 / Adds physical flying capture with explicit refusal and passive rectification evidence.

- **feat(matlab)**: 在pmsm_plant增加桥耦合PMSM库/Test，区分平均PWM、全门极关断二极管与主动短路；15项模型检查及18组纯M通过，包含480点独立电路条件核对、能量恒等式和步长收敛。保存13个本地M入口、7组Scope/33列、三组波形与LaTeX推导，当前M源重建/正式路径默认逐值一致，311份原M/SLX保持不变。区间等效电压与当前电流分开记录，旧App关断及带速捕获尚未接入；补正App文档规定字段。 / Adds a reproducible PMSM/bridge plant with passive rectification, 15 model checks and 18 numerical checks as a foundation for physical flying capture.

- **feat(matlab)**: sensorless_foc新增EEMF/Flux两份无位置闭环App，各8项SPMSM物理MIL；共用启动、控制和执行链，分别维护电流残差与磁链幅值等效残差。补齐本地M参数、5组Observer Scope、过程/运行/波形和LaTeX推导，当前M源重建及正式目录默认四组日志逐值一致，301份原M/SLX来源保持不变。失效场景明确仅验证控制退出，保留0V平均模型故障后约15.89A电流的限制；凸极组合、SIL和C2000验证继续。 / Adds reproducible EEMF and flux sensorless FOC applications with 16 physical MIL scenarios and explicit power-stage shutdown limits.

- **feat(matlab)**: 在observer_smo并列新增sigmoid库/Test、本地M参数和6组Scope；22项MIL包含11正常、10拒绝/故障及1项原10mA噪声资格限制，门限不放宽，另有10项纯M、实例隔离和6次匹配对照。独立M源重建与正式目录默认24列一致，旧基础模型不变，保存3组波形和31份源/产物校验值；补齐当前25个lib/App功能模块的两份docs及LaTeX推导，覆盖60份模型。 / Adds a paired sigmoid SMO library and validation model with explicit noise limits, reproducible parameters and complete derivations for all current functional modules.

- **feat(matlab)**: 新增可复用四状态UKF及Test模型，通过共享校正链接和9点/圆周统计完成29项独立MIL、21项数值、实例隔离及25同输入对照；M源重建与正式路径50列一致，保存参数M、10组Scope和4组波形。记录本机公开参考对象的中央权重差异，以公开公式和闭式矩核对；新增模块docs/README及LaTeX公式推导，并补齐当前25个lib/App功能模块的原理、公式、状态和参数对应，模块docs只保留README与公式推导两份Markdown。 / Adds a reproducible UKF, numerical and MIL evidence, shared correction, and module-level LaTeX derivation documentation.

- **chore(matlab)**: 固定lib库模型无Test后缀、验证模型以Test结尾、App无Test的命名规则，允许按功能保留多组；MTPA/FW App更名MTPAFWMotor，端口/代码生成验证更名CurrentPIProbeTest。两处默认记录输出逐点一致，原28个lib Test文件保持字节一致，入口、通道说明、链接和统计同步；保存原始验证指纹及独立命名变更记录。 / Aligns library, validation and application model names with exact numerical replay and synchronized references.

- **feat(matlab)**: 按主参考书12.4实现四状态SPMSM EKF及共用过程/测量M函数，25项独立MIL、完整P、合成相反速度分支及并行实例检查通过；M源重建和正式路径默认50列一致。补齐本地参数、10组Scope及搭建/运行/波形资料，窗口用后关闭。 / Adds a reusable four-state EKF with 25 MIL scenarios, shared process equations and reproducible configuration and covariance evidence.

- **feat(matlab)**: 按主要参考书12.2.2新增SPMSM一步电流模型MRAS库和测试台，24项独立MIL及并行实例检查通过；动态复核将PI设计频率20→30 Hz并补入加速段持续资格断言，保留前后数据。补齐21状态、16输出/26列、8组Scope、本地M参数、搭建/运行及波形资料，重新搭建与正式路径默认输出逐点相同，窗口用后关闭。 / Adds a reusable current-model MRAS with 24 independent MIL scenarios, isolated concurrent instances and reproducible local configuration and waveform documentation.

- **feat(matlab)**: 新增HFI↔EEMF物理混合FOC装配，18项MIL通过，覆盖双向资格、π分支重接、注入撤除/恢复、跨零反转、缺样及锁存退出；在保留窗口和门限的条件下修正重启速度超调。补齐本地M参数、12份日志/15组Scope、搭建与运行说明、五组波形，重新组装及正式目录默认工况核对通过，旧启动/低速FOC及融合库证据未变。 / Adds physical HFI/EEMF hybrid control with 18 MIL scenarios, reproducible assembly and complete local configuration and waveform documentation.

- **feat(matlab)**: 在切换lib追加HFI↔基波双向位置融合积木及独立测试台，30项MIL通过，覆盖π分支重接、注入迟滞、缺样/突跳和故障复位；原单向接管19项在重新搭建及正式目录逐点回放一致。补齐模块M参数、20状态/27列与6组Scope、波形和操作说明，模型/图窗用后关闭；物理融合App继续实施。 / Adds qualified two-tracker fusion with 30 standalone MIL scenarios and exact replay of 19 legacy handover traces, including local parameters and complete model documentation.

- **feat(matlab)**: 新增HFI低速FOC装配及24项物理MIL；共用可复位SpeedProfile新增8项测试，原运动环3项在B回归通过。修正半执行电压下的回算残差与禁能重启给定状态，保存M参数、9组Scope/9份50 μs日志、修正前后数据、搭建与运行说明；空白重建及正式路径默认结果一致，结束后关闭本工程模型/图窗。 / Adds HFI low-speed FOC with 24 physical MIL cases and a resettable shared speed profile with eight tests, verifying rebuilds and three legacy motion regressions.

- **feat(matlab)**: 接入HFI实测平均逆电感，完成双脉冲极性lib与位置启动App；轴线30项及组合22项物理MIL通过，原24项前37列完全一致。保存M参数、实际伏秒/峰值与9组App Scope、6份日志及操作/波形说明，批量模型后台运行后关闭。 / Adds calibrated HFI and measured-dose polarity startup with 30 axis and 22 physical integration MIL cases.

- **feat(matlab)**: 新增正交增量逆电感探针及27项物理MIL，独立拒绝圆转子/低激励/采样错配，记录快照和交叉电感边界；补齐参数M文件与7组Scope。同步限制Agent模型窗口，保存关闭已完成窗口并清理新增的哈希匹配版本备份。 / Adds measured-tensor saliency qualification with 27 physical MIL cases and keeps completed Simulink windows closed.

- **feat(matlab)**: 按主参考书实现HFI轴线库、物理测试台和24项正式路径MIL，补双角向量低通、ADC开关对照、采样年龄/实际电压及π歧义和参数失配反例；物理PMSM测量改为状态输出并重跑14项回归，维护本模块M参数、9组Scope及操作/波形文档。 / Adds a book-guided HFI axis library with 24 physical-response MIL cases and verifies causal plant sensor outputs in 14 regressions.

- **feat(matlab)**: 在pmsm_plant补充高频/饱和物理PMSM库与独立测试台，按磁链Jacobian统一电压、电流和转矩；R2026b正式路径14项MIL及51个工作点检查通过，保存参数M文件、6组Scope、13列日志和自由位移结果，供后续HFI/极性辨识使用。 / Adds a nonlinear physical PMSM foundation for HFI with 14 MIL scenarios and module-local parameter and waveform documentation.

- **feat(matlab)**: 按本地《永磁同步电机无位置传感器控制》核对关键方程与组合流程，新增章节/页码到lib/App的设计对应表及模块引用；完成SPMSM磁链库、独立测试台和24项MIL，保存积分初值、漂移与滤波相位反例、参数M文件、7组Scope及操作记录。 / Maps the primary sensorless-control book to reusable observers and application composition, and verifies a flux observer with 24 MIL scenarios.

- **feat(matlab)**: 新增线性反电势/EEMF复用库与两个独立测试台，正式路径32项MIL通过，保存四状态方程、参数M文件、6组Scope/22列及波形；参数整理后的95项原有回归全部通过，MotorExperiment本地参数组合与默认运行核对通过。 / Adds SPMSM/IPMSM EMF observers with 32 MIL scenarios and verifies the existing 95 scenarios after parameter-interface updates.

- **feat(matlab)**: 新增SensorlessFOC装配，复用lib完成SPMSM无位置速度闭环及8项PMSM MIL，保存参数、搭建方法、16组Scope和四组日志；补齐已有模块的默认工况M文件及MTPA/FW App参数入口，13个测试台重新加载/默认运行核对通过。清理9个本次生成且哈希匹配的旧格式自动备份。 / Adds observer-controlled FOC with eight MIL scenarios and executable module-local parameter interfaces verified by thirteen default bench runs.

- **feat(matlab)**: math共用库增加同坐标参考混合BlendDQ及src内测试模型，两个场景/513向量通过，原13项变换回归通过；补齐输入输出、参数、Scope和物理向量对照。 / Adds shared frame-aware reference blending with compiled vector validation and transform regression.

- **feat(matlab)**: 新增Sensor/observer_compare装配，通过SMO/PLL库链接完成8项PMSM MIL，保存28列观测与52列控制数据、参数/Scope和波形。逐点核对反馈年龄；观测器Rs变化及禁能/复位不影响原控制输出。 / Adds a sensor-controlled observer comparison with aligned physical samples and independent observer verification.

- **feat(matlab)**: 电流库新增坐标跟踪PI与独立测试台，显式保存I/E/P/FF并保留切换期间比例响应，10项MIL及原电流环6项回归通过；补齐模块内搭建、参数/Scope和波形资料。复查R2026a目录、exe与卸载登记均不存在。 / Adds coordinate-aware PI state transfer with standalone verification and confirms removal of the old installation.

- **feat(matlab)**: 新增R2026b无位置启动与切换复用库及独立测试台，4个SLX均在模块src；完成10+19项MIL，记录软件场角、持续资格、平滑包角、失效预测和锁存退出，保存参数、Scope、原始波形和操作方法。电机闭环与PI状态衔接继续实施。 / Adds reusable startup and handover models with 29 standalone MIL scenarios and complete module records.

- **chore(matlab)**: 在R2026b完成原清单47项产品安装、121项基线MIL及Skill/MCP检查；完成R2026a官方卸载并登记残留，B补齐Simulink Coder和MinGW14.2，CurrentPIProbe已生成GRT/C源码。PLL新增实例配置Mask与3项隔离验证，原PLL12/SMO14项重跑通过；尚未执行SIL或目标验证。 / Validates R2026b tooling, removes the old release, generates probe C source and verifies independent PLL instances.

- **feat(matlab)**: 在simulink的model/lib增加R2026b相位PLL与基础SPMSM滑模观测器，4个源/测试SLX、26项独立MIL及模块级参数、过程、Scope和波形资料；同步建设计划和R2026b环境安装/MCP切换记录。 / Adds reusable R2026b PLL and SPMSM SMO libraries with standalone MIL evidence and module documentation.

- **fix(skills)**: 将Codex-Skills锁定到已推送的 `eb51a8d`，统一MathWorks独立Skill的默认发现目录，纳入旧注册迁移、回退清单及内容保护回归。 / Pins canonical MathWorks registration, verified legacy migration, rollback records and preservation regressions.

- **docs(matlab)**: 补充无位置传感器观测器lib与App建设计划，明确SMO、EMF/EEMF、磁链、HFI及MRAS/EKF/UKF的分批顺序和共用边界；仅维护计划与索引，未创建模型。 / Plans reusable sensorless observer libraries and staged application validation without creating model placeholders.

- **fix(skills)**: 将Codex-Skills依赖锁定到已推送的 `ecc77e7` 干净插件包，随包提供规则3.2/3.3/3.5命名检查器及固定解析依赖，修复Hook解释器展开、原生工具事件和锁重试；插件继续通过正式Marketplace流程刷新并保留启用状态。 / Pins the clean executable C99 checker and Hook fixes, retaining managed Marketplace refresh and enabled-state preservation.

- **refactor(matlab)**: 按转子位置反馈将现有整机App归入Sensor，Sensorless作为后续估算角度/速度App入口；保留共用lib并同步加载回调、验证脚本和文档链接。 / Organizes assembled models by rotor-position feedback while retaining shared libraries.

- **refactor(matlab)**: 将复用积木及组件测试归model/lib，两个整机算法归model/app_models；迁移公共测试脚本并同步回调、README和运行示例，完成24个模型加载与14个仿真入口验证。 / Separates reusable Simulink modules from assembled applications and validates relocated entry points.

- **feat(matlab)**: 在 simulink 的 model/lib/mtpa_fw及model/app_models/Sensor/mtpa_fw增加MTPA、有界积分弱磁与转矩PI整机入口，模型统一放src；补齐搭建、参数/Scope、运行和25项MIL波形资料，保留原06–14模型行为。 / Adds modular MTPA and field weakening models with reproducible MIL evidence and usage documentation.

- **fix(skills)**: 将Codex-Skills锁定到已推送的 `0982c6b` 正式插件包，收录68条原编号强制规则，移除旧编号及兼容锚点，修正全局/静态对象命名、规则加载与缩进；纳入边界迁移和测试隔离验收，安装更新继续通过正式Marketplace流程。 / Pins the verified rules and architecture corrections with original identities, enforced naming/routing, and boundary acceptance; refreshes remain managed through Marketplace.

- **feat(skills)**: 将 Codex-Skills 锁定到已发布的 `v2026.11.06`（`4bbdfa0`），纳入 `C语言编程规范` 的 16 项内部指南、独立规则分发、可用模板和四列 Tab 对齐；依赖治理以精确名称声明接受该入口，继续拒绝其他未声明的非前缀名称，并同步移除 MVP planning 的现行说明。 / Pins the released C coding kit and explicitly declares its runtime name without weakening the default plugin namespace policy.

- **feat(skills)**: 将 Codex-Skills 锁定到已推送的 `02b8c65`，纳入单入口、八项内部指南的嵌入式架构套件，统一主题定义及规则归属，并提供从功能框图和资源信息到工程接入验证的具体流程；依赖包由干净源码构建，插件更新沿用正式 Marketplace 流程。 / Pins the released architecture kit with eight routed guides, concrete module-design steps and clean package metadata; local refresh uses the managed Marketplace workflow.

- **perf(visio-mcp)**: 将仅服务端使用的 MCP 协议栈导入延后到 server 子命令，消除每次 doctor 重复加载 HTTP/OAuth、传输及模型依赖的启动成本；保留必需包缺失时失败、全部 renderer/Visio COM 与样式诊断。增加独立子进程回归，原命令等级、性能预算、采样和 Release 推送规则保持不变。 / Defers server-only protocol imports while preserving diagnostics and dependency failures, without relaxing latency or publication gates.

- **feat(telemetry-kit)**: 在 CodingKit/modules/common/vofa+/vofa_recoder_cmd_kit 收纳 VOFA、recorder、command 六文件源码资产，保留 send/parse/capture 与链接绑定执行接口；示例业务区和独立严格 C99 回放覆盖精确整数、状态、双块及异步借用，recorder 不携带 SDK/共享屏障头。包内 README 说明移植位置、所有权、来源与支持边界。 / Adds a portable telemetry/command source kit with explicit bindings, ownership documentation and standalone host tests.

- **refactor(if)**: 将 IF 收敛为电频率积分和相位环绕两个独立函数，仅由调用方保存一个 double 相位；
  float 频率和周期直接从 RAM 传入。定位、斜坡、电流 PI 与 SVPWM 仅以醒目注释标示接入位置，
  移除完整 IF 对象及其配置、输入输出结构；共享 FOC/PID 保持不变。 /
  Reduces IF to two phase-generation functions with one caller-owned double accumulator,
  leaving startup, ramps and current control to their respective owners.

- **fix(skills)**: 将 Codex-Skills 依赖锁定到 `e147c43`，Stop 改用显式启用的 `working-tree` 内容检查，
  旧仓库仅检查治理配置和日志格式；日志更新与暂存要求留在 Git 提交门禁，不因部分暂存阻塞回复。
  通过正式 Marketplace 流程刷新插件并保留启用状态。 /
  Pins working-tree Stop checks and preserves Git commit gates through managed plugin refresh.

- **fix(skills)**: 将 Codex-Skills 依赖锁定到 `b7e1616`，同步仓库策略感知的 Git Stop 检查器；
  优先沿用仓库 lint，只在 `unreleased` 模式要求对应标题，保留带 scope 的类型标签。
  已通过正式 Marketplace 流程刷新本地插件并保留启用状态。 /
  Pins the repository-aware Git Stop checker and refreshes the enabled plugin through Marketplace.

- **chore(skills)**: 将 Codex-Skills 依赖锁定到已推送的 `ee9d653`，同步 C99 单入口下的十个专题、
  规则题干导航及辅助 Hook，并纳入创建器的强制使用与精简写作规则；安装更新沿用正式 Marketplace
  流程及原启用状态，新增 Hook 定义通过 `/hooks` 审阅。 /
  Pins the verified C99 kit and mandatory Skill creator package with managed plugin refresh.

- **feat(c99-contract)**: 增加显式启用的 `portable-c99` overlay，使函数、类型、参数、局部变量及状态命名配置实际参与 Lint；
  文件和公共接口使用普通中文块注释合同，复杂度阈值作为 warning，保留旧 DEMO 配置与黄金样例。
  平台格式统一为 120 列、函数括号独行、控制语句括号同行并保留注释布局；文档明确真实候选的 lint/verify 范围，
  默认 DEMO 验证不作为业务代码或目标板证据。
  / Adds portable naming, plain Chinese interface contracts and consistent formatting with scoped candidate validation.

- **chore(skills)**: 将 Codex-Skills 依赖锁定到已推送的 `ae26adb`，同步 14 个运行时入口；
  对象模型与数据模型改由架构入口内部指南路由，模块化、平台适配和解耦必须加载架构 Skill；
  通过正式 Marketplace 流程刷新本地插件，保留启用状态并核对安装包与依赖包一致。 /
  Pins the single-entry architecture package and refreshes the enabled local plugin through Marketplace.

- **chore(skills)**: 将 Codex-Skills 依赖锁定到已推送的 `c919ac3`，同步 16 个运行时入口、
  架构/对象/数据模型能力、通用 DSP 和电机单入口下的 21 个内部专题；
  更新当前文档中的开发辅助技能边界，保留按项目选择流程及 App 资产沉淀要求；
  通过正式 Marketplace 流程刷新已安装插件并保留启用状态。 /
  Pins the verified focused skill package, aligns platform guidance and refreshes the enabled plugin through Marketplace.

## [1.3.0] - 2026-10-26

- **fix(validation-tags)**: pre-push 从实际推送对象递归解析 commit 后核验其 Release Receipt，
  修复附注与嵌套 Tag 被错误拒绝；保留原始对象 ID 审计，拒绝非 commit 目标，不以 HEAD 或可变 ref 代替目标。 /
  Peels the pushed tag object to its exact commit alias without weakening fail-closed validation.

- **feat(motor-engineering)**: 复用Common Control Kit，增加27个C99电机Primitive与独立Golden/离散组合回归；
  增加只读Go工程检查、PWM/ADC/Shadow预算、编码器年龄和单/双/三电阻可观测性检查。
  唯一test engine登记MOTOR-001/002 Full/Release必需项；Skills依赖锁定到已推送验证的`2772637`（39项技能，其中22项电机控制）；安装刷新和板测另行验收。 /
  Adds reusable motor primitives, independent numeric references and read-only timing/sampling analysis.

- **feat(motor-evidence-rules)**: 对照本地TI文章、离散频域资料和ODrive/ODRI/STM32工程，
  增加SysConfig实例→硬件base解析与显式误差口径的一阶RC采样窗计算；
  复用现有Butterworth LPF并记录其与notch递推的数值/状态边界。 /
  Adds source-backed hardware identity and ADC-settling rules without another workflow engine.

- **fix(plugin-layout)**: 将安装流程生成的`plugins/`兼容目录登记为临时生成状态并禁止暂存，
  避免Windows无法创建便利链接后留下的空目录误阻塞发布检查。 /
  Classifies the installer's convenience directory as transient generated state without admitting source copies.

- **build(motor-skillkit)**: 依赖锁定到Codex-Skills `5336622`，通过正式生命周期刷新已安装插件；
  Codex实际发现全部21个电机技能，C99简易注释规范与完整资源同步，保留既有插件启用状态。 /
  Locks the verified skill package and refreshes all 21 motor-control entries through the supported lifecycle.

- **feat(signal-generator)**: 一个`SIGNAL_GEN_REAL_TYPE`宏切换幅值、频率及输出的float/double类型，
  默认float；C99泛型数学自动匹配函数，相位和计时保留double，保持11个波形函数与原调用方式。
  模块检查覆盖两种精度与O0/O2；目标编译与宿主数值结果分别记录，未运行Hook或发布流程。 /
  Adds a single compile-time numeric type setting while preserving double phase/time accumulation.

- **fix(c-kit-comments)**: 默认模板使用简易中文块注释，允许星号分区和重点标记；检查器识别普通说明，
  默认不要求Doxygen标签，显式旧标签配置保持兼容，继续拒绝缺失和空说明。 /
  Uses plain comments by default while preserving meaningful documentation checks and opt-in tag rules.


- **refactor(signal-generator)**: 11类波形各用一个计算函数，统一入口只选择调用；
  各函数用直白中文说明参数单位、当前输出和相位/随机数更新，共用已有启停、计时和幅值处理。 /
  Separates eleven waveform calculations behind a selection-only entry point.



- **refactor(signal-generator)**: 参照直接选择波形并返回输出的调用方式，周期函数直接返回
  波形值，删除Sample出参、每拍整对象备份、魔数检查和额外相位误差数组；字段说明改为
  用途、单位和填写例子，并同步模块示例及激励技能接入说明。 /
  Simplifies the generator interface and state, with field-level usage explanations.


- **feat(signal-generator)**: 新增独立C99、多实例激励发生器，统一11类波形、有限时长、
  渐入渐出、PRBS/噪声重放和最多16音copy-in多正弦；附最小CSV示例、独立CMake与定向
  数值检查。配置/暂停/复位语义显式化；本轮不运行Hook、全仓或发布流程。 /
  Adds a portable eleven-waveform excitation source with deterministic state and focused host checks.

- **feat(servo-example)**: 新增三条可编译 C99 宿主纵向案例，覆盖参数辨识到 PI/解耦、
  jerk 受限参考到三环前馈、死区补偿到最终 SVPWM 约束与积分回算；复用共享原语，
  输出量化 JSON/CSV，保持硬件、公共 CLI 与已有控制器行为不变。 / Adds compiled synthetic
  servo validation cases with measured thresholds and independent plant models; preserves shared APIs.

- **feat(if)**: 以已验证的 ZK I-f 控制方法简化独立控制器，内置 D 轴电流缓升与保持、
  单周期零电压交接、按电流符号补偿 90° 软件角度及启动频率爬升；保留 float、物理单位
  和硬件解耦。共享 PID 增加独立的先积分 PI 与矢量限幅跟踪，原 PID/FOC 接口及示例
  保持兼容；README 收敛为启动、参数、调用和验证说明，删除原分阶段规划。 /
  Simplifies the standalone I-f controller around the verified ZK method with D-axis alignment,
  a one-cycle neutral handoff, phase compensation and frequency ramping; adds a small shared PI
  primitive while preserving legacy PID/FOC behavior and replacing the staged plan with usage docs.

- **fix(toolchain)**: 将 Go 构建工具链从 1.26.5 更新到 1.26.10 安全补丁，修复
  GO-006 报告的可达标准库漏洞；同步 CI 四处固定版本、三份 README badge、依赖治理
  锚点及契约检查，保留 Go 1.22 语言最低版本和原有漏洞阻塞策略。 / Updates the
  pinned Go toolchain to the 1.26.10 security patch, synchronizes CI, README badges and
  governance checks, and preserves the language baseline and required vulnerability gate.

- **feat(if)**: 完成 S3 独立 C99 I-f 控制链，复用共享 PI、变换和 SVPWM，提供固定方向激励、
  软件电角度、两轴电流闭环、矢量限压及最终 duty 电压回算；接入合同要求的基础参考与
  生命周期行为。新增真实 C 入口、12,960 组调制及独立 R-L 闭环测试，验证降母线、饱和和恢复，
  保持原 FOC/PID 及示例源码兼容；同步 IF 实现、证据和剩余阶段计划。 / Implements the
  standalone I-f current-control chain with shared primitives, software electrical phase, two-axis PI,
  vector voltage limits and final-duty tracking, with compiled entry-point, modulation and independent
  R-L regressions while preserving existing FOC/PID behavior and documenting remaining stages.

- **feat(controller)**: 完成 IF S2 共享基础：拆出唯一 PID、数学与 SVPWM 链接目标，
  新增不改变原结构布局的 PID 评估/最终输出跟踪接口，保留原 PID/FOC 入口及行为；建立
  修改前实际 C 固定状态参考、六个原示例独立宿主和 64,800 组调制归一化验证，同步
  IF/PID/FOC 文档、构建入口及示例迁移基线。 / Completes shared controller primitives,
  adds transactional PID evaluation and final-output tracking without changing existing layouts,
  and preserves legacy behavior with compiled baselines, isolated example hosts and SVPWM checks.

- **docs(if)**: 建立独立 I-f 控制器的完整分阶段计划，明确完整电流闭环、共享基础组件、
  应用层校准边界及开源参考；完成 S1 的 API/字段、物理单位、离散时序、矢量限幅、
  最终 duty 电压回算、启停与故障恢复合同，给出 12 组算例、相位精度及 R-L 闭环验收指标；
  补齐六个现有示例的整理、迁移和编译链接、多周期、引用同步要求；不安排平台移植。 /
  Documents the standalone I-f roadmap and S1 contracts for interfaces, units, discrete timing,
  vector limits, final-duty anti-windup, lifecycle and recovery, with 12 reference cases, phase and
  R-L acceptance criteria, source references, and existing-example migration requirements; no code
  changes or platform work.

- **feat(skills)**: 将 `full` profile 中的 Matt Pocock Skill 从 11 个扩展到正式发布的全部
  25 个，通过现有 Codex-Skills 稳定版绑定和 runtime-skill lifecycle 创建独立 junction；
  保留其他 standalone Skill，排除上游 `misc` / `in-progress` 目录。 /
  Enables all 25 published Matt Pocock Skills through the existing pinned source mappings and
  managed runtime lifecycle, preserving other standalone selections and excluding unpublished Skills.

- **refactor(skills)**: 将 `CodingKit/agents/skills` 推进到已推送并验证的 `ec02dfa`，把本地通用
  Skill 收敛到 `standalone/`，注册完整的 external/local source catalog，并将 `full` profile
  缩为明确白名单，同时从 Kit catalog 移除已停止打包的总入口；profile 收敛会清除两个用户
  Skill 根中已注册但未被选择的旧路径，避免 25 个 Matt 来源重新全部暴露到运行时。 /
  Advances the verified skills submodule, removes the retired umbrella from the Kit catalog, separates
  the complete standalone source catalog from the runtime allowlist, and removes registered but
  unselected paths during profile convergence.

- **fix(mcp-doctor)**: `doctor --all` 对已安装 MCP components 的只读 manifest 诊断改为复用
  `internal/runner` 有界并发执行（上限 4），同时按 registry 索引稳定写回结果；本机两个已安装
  Office components 的 `doctor.mcp` 从串行 4574ms 降至 2848ms，`doctor perf` 中位数
  2698.305ms、由 FAIL 降为环境差异容忍范围内的 WARN，未削减任何诊断内容。 / Runs installed
  MCP component doctors through the existing bounded runner while preserving registry order, removing
  serial external-process latency without weakening product diagnostics.

- **chore(skills)**: 将 `CodingKit/agents/skills` 从 `cd826eb` 推进到已推送的 `78f61f6`，
  纳入架构 Skill 可机器验证的门禁规则/人工反馈确认章节，以及从干净 `2a4a67c` canonical
  源树生成的官方 AiCoding Plugin（`BUILDINFO.json` 为 `dirtySource=false`）。 / Advances the
  skills submodule to the pushed, verified package commit with machine-checkable architecture gates
  and clean official plugin build metadata.

- **refactor(modules)**: 将 VOFA+ 通用模块收敛为 `heavy/` 与 `lightweight/` 两个明确变体，
  删除与 `heavy/` 逐字节重复的根目录 6 个旧文件，并纳入 100 行 `modules/` 通用代码设计理念；
  保留重协议能力与轻量移植路径，按 C99 staged gate 机械格式化两变体的 10 个 C/H 文件，
  避免同一实现存在两个权威位置。 / Splits the VOFA+ common
  module into explicit heavy and lightweight variants, removes the six byte-identical legacy root files,
  adds the 100-line reusable-module design guide, and applies the repository C99 formatter so each
  implementation has one authoritative, gate-compliant path.

- **chore(skills)**: 将 `CodingKit/agents/skills` 子模块推进到 `cd826eb`，纳入 11 个上游提交及嵌入式架构 skill 的重建：以 ID 引用的规范体系（`AP-*` 原则、`SL-*` 语义角色、`DR-*`/`GATE-*` 规则门禁、`AM-*` 方法、`PAT-*` 模式、`SYN-*` 成熟度、`SIG-*` 泄漏信号）、自校验的文档拓扑、与具体项目解耦的分层检查器，以及在判断输入不完整时拒绝给出结论而非静默报 0 的门禁行为。 / Advances the skills submodule to pick up upstream work plus the embedded architecture skill rebuild: an ID-referenced rule set with a self-validating document topology, a project-decoupled layering checker, and a checker that refuses to conclude on incomplete judgement inputs.

- **feat(c-kit)**: 将首方 C99 工具资产从 `c-userstyle-kit` 统一更名为 `c-kit`，同步目录、manifest/
  registry ID、Go module、`ckit` CLI、JSON schema、平台适配、三语 README 和架构文档；同时把
  C-FILAS F01—F07 落为 `CSTYLE-COMMENT-FLOW-001` 的稳定 `reviewTriggerIds`，补齐函数合同按需
  Doxygen 标签、补充资料冲突矩阵和机器/人工评审边界。历史 Changelog、已归档计划和原始验证
  证据保留旧名称以维持审计真实性。 / Renames the active first-party C99 asset to `c-kit` across
  its path, registry identity, module, CLI, schemas, platform bindings, READMEs, and architecture docs,
  while adding stable F01-F07 review triggers and conflict-governed function-comment guidance; historical
  records retain the former name.

- **feat(c-userstyle)**: 将 C 注释规则收敛为可读、可检索且可验证的合同：纯单标签 Doxygen 默认使用 `/** @brief ... */`，简单对象式宏、结构体成员和枚举项默认使用同行 `/**< ... */`；新增稳定规则 `CSTYLE-COMMENT-FLOW-001`，由配置登记华为来源条款与人类检查入口，对复杂函数执行最低函数体意图注释门禁，并以同一 ID 保留语义完整性人工复核。同步 schema、模板、snippets、规则目录证据、正反例和 C99 Skill 文档。 / Makes the C commenting policy readable, searchable, and verifiable with compact single-brief Doxygen, trailing declaration comments, and the stable `CSTYLE-COMMENT-FLOW-001` contract linking Huawei clauses, human guidance, a conservative complex-function lint gate, and explicit semantic review.

- **docs(architecture)**: 完成 TODO 0046：逐条真跑并记录 Roadmap 七项地基证据，确认 typed catalog 与八动词、三档 profile、schemaVersion=1 报告、Taskfile 纯路由、PowerShell 六类棘轮和已移除入口防复活全部由现有精确门禁覆盖；据此宣布架构阶段结束，后续默认归类为功能扩展或模块内部优化，解冻仍必须同时具备 ADR、现实问题、稳定变化点和两个真实消费者。 / Closes the architecture stage after recording executable evidence for all seven groundwork contracts, classifies subsequent work as feature expansion or module-internal optimization, and preserves the four-part ADR thaw rule.

- **docs(validation)**: 完成 TODO 0045：把 `VALIDATION_EVIDENCE_BUDGET` 原 §9–11 的第三至第五期过程样本逐字归档到 evidence 目录，主文档只保留已承接结论与链接；搬运块 SHA-256 前后一致，§12 至文件末尾的工具链限制解决记录、晋级计数、数据库裁决及 ADR 0014 默认值翻转记录保持逐字不变，可继续沿 Git 历史追溯。 / Archives the byte-identical phase-three-through-five process evidence from the validation budget, leaves only conclusions and a link in the main document, and preserves every byte from section 12 through the ADR 0014 default-promotion record with Git-traceable history.

- **ci(toolchain)**: 完成 TODO 0044：从五个官方仓库实时解析 latest release、tag ref 与 annotated-tag peel，把 checkout/setup-go/upload-artifact/github-script/setup-task 分别固定到当前 node24 release 的完整 commit SHA；所有 `uses:` 仍保持 `owner/action@<40位SHA> # vN`，workflow 触发条件、job、并发、permissions 及 release-gate 的显式 off seed/audit 命令均未改变。setup-task 的唯一规格锚点同步为 v2.1.0 commit，并以错误 SHA 真实负例证明仍会 fail-closed；main 的 CI 四 job 与 issue-governance 适用 job 远端 dispatch 全绿，两条完整日志的 Node 20/deprecation 匹配数均为零。 / Migrates every workflow action to the current official Node 24 release with verified commit-SHA pins, preserves workflow structure and explicit Release seed/audit commands, proves the exact setup-task anchor fails on a wrong SHA, and completes successful main dispatches with zero Node 20 deprecation matches across both full logs.

- **fix(test)**: 完成 TODO 0043 的实现与负例：在晋升前真跑 Staticcheck v0.7.0 为 exit 0/零 finding 后，将 GO-005 从 WarnOnly 晋升为 Required 并删除已兑现 Note；唯一规格锚点继续精确锁定 Severity、空 Note 与命令，第三种 Severity 真实失败。临时 SA4018 探针使 Full/Release 的 GO-005 均以 REQUIRED/exit 1 失败，随后按 SHA-256 原字节还原；GO-002、其他 WarnOnly leaf 与工具版本 pin 不变。 / Promotes GO-005 to Required after a clean pinned Staticcheck run, removes the fulfilled note, keeps an exact policy anchor with a wrong-severity negative, and proves a temporary SA4018 finding blocks both Full and Release before byte-exact restoration without changing GO-002 or any tool pin.

- **feat(validation)**: 依据 `toolchainDigest.v2` 在三棵不同 main Tree 上的远端 Release seed/audit 3/3 证据，以 ADR 0014 将 `test --profile ...` 默认复用从 `off` 晋级为 `auto`；完整 identity 与 Receipt/报告完整性仍是命中前提，损坏 store 改为非零 fail-closed。显式 off/force/audit 与 CI 两条 release-gate 命令保持不变，两个唯一默认值规格锚点仍对 `auto` 做精确相等判断；同一 staged Tree 的首次 Release 冷/热实测为 217,369ms / 344ms、ratio 0 / 1、结论均为 73/73 PASS。 / Promotes test reuse from off to auto under ADR 0014 after three independent-main-tree v2 seed/audit proofs, preserves exact identity and report integrity requirements, makes corrupt-store auto checks fail closed with a nonzero exit, leaves explicit off/force/audit plus CI commands unchanged, and records a 217,369ms cold Release followed by a 344ms exact-Receipt hit with identical 73/73 conclusions.

- **docs(release)**: 以同一 Tree 的 73 行 leaf 直接对照证明 Release 选中 73 项、Full 选中 69 项且不存在 Full-only leaf；全部 Severity 相同，69 个共同执行 Command 逐字相同，GO-002 均为 ADR 0013 的六包 raceScope。发布维护流程因此只运行 Release，Full 命令继续保留为独立开发迭代入口。 / Proves at leaf level that Release strictly supersets Full with identical severities and shared commands, then removes only the redundant Full step from publication while preserving Full as an independent development profile.

- **perf(testengine)**: 完成 TODO 0040 与 ADR 0013：Release 的 GO-002 与 Full 共用 `impact-policy.json` 六包 raceScope，GO-007 继续以 Required 扫描全仓并发标记并阻断漏登；同一 0039 树、两个独立空 `GOCACHE` 的全仓/scoped race 为 78.523s/59.750s，节省 18.773s（23.9%）。接受不再 instrument 未登记非并发包的严格度变化，不新增 Registry、治理面或 Primitive，全仓 race 保留为显式诊断。 / Completes TODO 0040 and ADR 0013 by projecting the same six-package race scope into Full and Release while retaining required whole-repository concurrency registration, reducing isolated cold race time by 18.773 seconds without adding a registry, governance surface, or Primitive.

- **perf(test)**: 完成 TODO 0039：四个重包以 TestMain 一次构建 CLI、一次初始化只读 Git 模板并向各自 temp dir 复制；仅将无 chdir、环境写入或包级注入依赖的测试并行化。四包 PASS 计数逐项不变，局部墙钟由 46.486/31.737/28.417/28.887s 降至 25.918/20.186/10.480/23.927s，连续三次全仓测试稳定在 34.155–35.651s；未减少断言、删除用例或改变产品行为。 / Completes TODO 0039 by reusing one CLI build and immutable Git template per heavy test package, selectively parallelizing only isolated temp-dir tests, preserving every PASS count and assertion while reducing package and whole-suite execution time without product changes.

- **docs(architecture)**: 完成 TODO 0038：在核心架构领域边界中登记延后拆分观察项与触发条件；实测 `internal/cstyle` 仅由 CLI 消费，`internal/kit` 为 5839 source LOC 且有五类生产消费者，Test Registry 有 39 个 command leaf。只在出现第二语言 Kit、两个消费者独立复用同一子域或跨文件循环依赖时重评拆分；体量本身不是理由，静态检查命令保持 Primitive、Registry 保持组合器。 / Completes TODO 0038 by documenting measured deferred-split triggers for cstyle, kit, and the 39 command-leaf Test Registry without moving packages, merging static-check commands, adding a Primitive, or treating size alone as a split reason.

- **fix(mcpcontrol)**: 完成 TODO 0037：以真实 state 目录阻塞负例证明 install/update 在 `writeInstallState` 失败后遗留已写入的 Codex managed block，随后仅在该失败分支复用既有 config backup 恢复；入口级 write/status/verify 测试使九个 0% 目标函数全部获得真实覆盖，包语句覆盖率由 46.3% 提升至 67.3%，test/source 比例由 20.0% 提升至 42.0%。 / Completes TODO 0037 by reproducing and minimally repairing the asymmetric config rollback after an install-state write failure, then exercising all nine previously uncovered lifecycle/status/verify functions through real entry points while raising package statement coverage from 46.3% to 67.3% and the test/source ratio from 20.0% to 42.0%.

- **fix(cli)**: 完成 TODO 0036 与 ADR 0012：将 `--profile` 收敛为唯一产品词汇 Smoke/Full/Release，C99 host 验证改用 `--depth fast|full`，Kit 管理验证改用 `--level smoke|lifecycle`，并把 `kit test` 正式登记为无 profile 子命令；旧参数在限期兼容窗口内继续成功并输出 deprecation warning。Typed command catalog 现唯一登记递归子命令/alias，并向 routing、help 与 pluginview quickstart 投影；FREEZE-008/009 阻断 catalog 外路由、独立 profile help 和第四档词汇。 / Completes TODO 0036 and ADR 0012 by reserving `--profile` for Smoke/Full/Release, moving C99 host depth and Kit management level to orthogonal flags, formally registering profile-free `kit test`, retaining warned legacy forms for a bounded window, and extending the typed catalog plus FREEZE-008/009 across routing, help, and plugin quickstarts.

## [1.2.0] - 2026-07-23

- **docs(readme)**: 将三份仓库入口 README 的图像契约收敛为 SVG-only：用 Microsoft Visio 绘制并导出“一张图看懂”的 light/dark SVG，以 GitHub `#gh-light-mode-only` / `#gh-dark-mode-only` 自动切换；Banner 延续同一主题写法，外部 raster 图降为普通链接。徽章颜色改为技术/产品公认品牌色或 CI 状态语义色，依赖治理新增 raster、Mermaid、错误主题 marker 与隐式默认 badge 色的 fail-closed 校验。 / Makes the three repository READMEs SVG-only, replaces the Mermaid overview with Visio-exported light/dark SVGs using GitHub theme markers, preserves the themed banner pattern, removes raster embeds, and enforces brand/status badge colors without implicit defaults.

- **docs(validation)**: 将新 main Tree `878cae97795ac7e62b21f4deee215d76d1ffb420` 的 workflow dispatch run `29922476097` 落账为 `toolchainDigest.v2` 晋级证据 3/3：固定 Task `3.52.0` 后 ENV-004 在冷种子与审计中均转为 PASS，两段均为 `70 PASS / 1 WARN`，唯一 WARN 是设计内 FRESH-004；审计命中同一 Receipt，四个 jobs 全绿。三次独立 Tree 的前置计数已满足，但默认 `--reuse off` 不变，翻转仍须另开独立评审。 / Records independent-tree run 29922476097 as v2 promotion proof 3/3 after Task 3.52.0 turns ENV-004 into PASS in both seed and audit, leaving only the designed FRESH-004 advisory; all jobs pass and default reuse remains off pending a separate review.

- **fix(ci)**: 将官方 `go-task/setup-task` 以完整 action SHA 固定在 main `release-gate` job，并锁定 Task `3.52.0`，使下一次晋级运行的 ENV-004 从 advisory 转为 PASS；testengine 契约测试阻止安装步骤漂移到无关 job。同期将不同 Tree 的 workflow dispatch run `29921228586` 落账为 `toolchainDigest.v2` 晋级证据 2/3：冷种子与审计同 Receipt 双绿；FRESH-004 继续保持设计内 advisory，`--reuse` 默认值仍为 `off`。 / Pins the official Task setup action and Task 3.52.0 to the main release-gate job, locks its scope with a testengine contract, and records independent-tree run 29921228586 as v2 promotion proof 2/3 while preserving the FRESH-004 advisory and default-off reuse.

- **feat(governance)**: 完成 TODO 0035 的 config/schema 双向闭合：实测 35 个非 schema JSON 全部进入唯一 binding table，29 个 schema 全部由 binding 或 standalone 反向登记；`governance dependencies` 复用既有单次 inventory，阻断 rogue 配置、幽灵 schema、幽灵排除与除目录 `/**` 外的模糊通配。九项既有无 schema 配置与 exclusion 表补齐 strict schema，动态键扩展均用 `$comment` 留理由；五项真实破坏探针精确非零并在还原后双门禁转绿。配置继续以 Git + JSON + schema 为权威，Receipt 继续内容寻址文件存储，数据库只在量化退化或三仓聚合需求触发时重评。 / Completes bidirectional closure for all 35 checked-in configuration JSON files and all 29 schemas using one binding authority and the existing single dependency inventory, with strict new schemas, reasoned extension maps, precise rogue/ghost/wildcard failures, five real negative probes, and an explicit evidence-based no-database decision.

- **docs(plan)**: 在 clean main tree 上批准 TODO 0035 的 `config-schema-closure` 计划并绑定 `approvedTree=b25979f874f8dadeceb5c2bbc1673d9af329319b`；后续实现只能在登记的 config、DocSync、dependencies、证据与同步文档范围内产生漂移。 / Approves the bounded config-schema-closure plan on a clean main tree and binds implementation to the registered config, DocSync, dependency-governance, evidence, and synchronized-documentation scope.

- **docs(plan)**: 为 TODO 0035 建立窄范围 config schema 闭合计划：全部 checked-in 配置由唯一 binding table 或有理由的精确排除覆盖，全部 schema 由 binding/standalone 反向登记；`governance dependencies` 复用既有 inventory，数据库、第三方 validator、集中加载器与消费方解码变更均排除。 / Adds a bounded plan for bidirectional config/schema closure using the existing dependency inventory, one binding authority, and reasoned exact exclusions while ruling out databases, third-party validators, centralized loading, and consumer-decoder changes.

- **docs(todolist)**: 登记 TODO 0035 的 config schema 闭合工作：以实测 34 个非 schema 配置与 19 个既有 schema 为基线，保留现有专门校验并补齐严格 schema、唯一 binding table、standalone 反向登记及 `governance dependencies` 完备性检查；数据库与集中式加载框架明确不在范围内。 / Registers TODO 0035 to close the measured configuration/schema surface with strict schemas, one binding table, explicit standalone reverse registration, and dependency-governance completeness while preserving specialized validators and excluding databases or a centralized loader.

- **docs(validation)**: 将 `main@41eefac7a67ac1473a5b9cf7cfc6548ca7372027` 的正式 workflow dispatch run `29916523297` 记为 `toolchainDigest.v2` 晋级证据 1/3；release-gate 的 `--reuse off` 冷种子与 `--verify-reuse` 审计均成功，审计命中同一 Receipt，默认复用仍保持 `off`。 / Records workflow-dispatch run 29916523297 on main as the first of three toolchainDigest.v2 promotion proofs after both the cold seed and audited Receipt reuse succeed, without changing the default reuse mode.

- **test(validation)**: A/B/C 归档后的同一 staged tree 以显式 `--reuse off` 完成 v2 首轮冷 Full 与 Release，固定 summary 为 `test-results/0032-final-full/summary.json`（`71/67/0/0/4 PASS`）和 `test-results/0032-final-release/summary.json`（`71/71/0/0/0 PASS`）；该本地验收不进入远端 main 的 0/3 晋级计数。 / Records the first cold v2 Full and Release validations for the shared A/B/C closure tree, with fixed summary paths and no effect on the remote main promotion count.

- **feat(validation)**: 将 Validation Evidence 的工具链身份换域为 `toolchainDigest.v2`：语义 digest 只含显式 domain/version、规范化 Go/Git 版本输出与平台/架构；绝对路径、size、mtime 仅作为本地 probe cache 键，变化时强制重探而不污染语义身份。v1/损坏 cache 不提供身份，probe 失败或不可解析输出 fail-closed；七项真跑矩阵包含同 tree v1→v2 普通 miss，以及 PowerShell `cmd\git.exe` 与 Git Bash `mingw64\bin\git.exe` 等版本跨 shell 首次双向命中。Fingerprint 字段、唯一 Receipt 类型与默认 `--reuse off` 均不变。 / Moves validation toolchain identity to a domain-separated v2 semantic digest while keeping executable metadata local to the probe cache, rejecting failed or malformed probes, and proving ordinary v1 misses plus bidirectional cross-shell hits while preserving the Fingerprint shape, single Receipt authority, and default-off reuse.

- **docs(validation)**: 修订 ADR 0007 的复用晋级条款：普通工具版本变化不重置计数，fingerprint 算法契约变化必须换域归零；BUDGET 保留 run 29900035150 为 v1 历史证据但不计入 v2，并把 v2 晋级轨道明确重置为 0/3。 / Revises ADR 0007 so ordinary tool upgrades preserve promotion history while fingerprint-contract changes reset it, retaining the prior run as v1 history and restarting v2 at zero of three.

- **docs(plan)**: 在 clean main tree 上批准 TODO 0032 的 `toolchain-semantic-identity` 计划并绑定 `approvedTree=f2778dface7d2c0fde1f01de7cb43ff981f51812`；实现仅可修改登记的 Validation Evidence、单个 testengine 回归、ADR/BUDGET、原始矩阵证据与 TODO/CHANGELOG。 / Approves the bounded TODO 0032 toolchain semantic identity plan on a clean main tree and binds its exact implementation scope to the recorded Git tree.

- **docs(plan)**: 为 TODO 0032 建立窄范围 `toolchainDigest.v2` 计划，只允许将 Go/Git 路径、size、mtime 降为本地 probe cache 键，把版本输出与平台/架构保留为带域分隔的 Receipt 语义身份；同批锁定 ADR 计数换域、七项真跑矩阵、默认 `--reuse off` 与 Fingerprint/Receipt 权威不漂移。 / Adds a bounded toolchainDigest.v2 plan that separates local probe-cache keys from semantic tool versions and platform identity while locking the ADR reset, seven real probes, default-off reuse, and unchanged Fingerprint/Receipt authorities.

- **feat(repohealth)**: 在既有 PWSH-002 上增加配置化 PowerShell 棘轮：以 A 退役后 `f56c17e` 的原始 `doctor pwsh` 输出证明 `remainingScripts=19 / unspecified=0`，并冻结 19 条顶层路径；当前集合必须完全相等，后续基线只能追加严格子集，新增、同数替换、删除未同步下调、基线上调或 candidate 缺标记均 fail-closed 并指出文件。PWSH-001 继续只报告，deprecated/thinShell 不新增规则；三类真实负例精确红，独立 Full 为 `71/67/0/0/4 PASS`。 / Adds a measured strict-subset PowerShell script ratchet to the existing PWSH-002 gate while preserving PWSH-001 report-only semantics and avoiding new deprecated/thin-shell policy, with three real negative probes and a passing independent Full profile.

- **docs(plan)**: 在 clean main tree 上批准 PWSH-002 棘轮计划并绑定 `approvedTree=de2db8a74ddef6ff9507a95f4c5181a11fdc0138`；实现只能在登记的 repohealth、配置/schema、现有报告契约、PowerShell 边界、证据与 TODO 范围内产生漂移。 / Approves the bounded PWSH-002 ratchet plan on a clean main tree and binds its exact implementation scope.

- **docs(plan)**: 为 TODO 0034 建立窄范围 PWSH-002 棘轮计划，绑定 A 落地后 `f56c17e` 的实测脚本集合、原始 doctor 证据、严格子集基线历史、既有 CLI data schema 与冻结 PowerShell 边界；PWSH-001 继续只报告，deprecated/thinShell 不新增规则。 / Adds a bounded plan for the existing PWSH-002 ratchet using the measured post-retirement script set and strict-subset history while preserving PWSH-001 report-only semantics.

- **docs(retirement)**: 将 `verify-codex-kit` Phase 2 的实现提交 `ff4948148f9d28b9a42873cbe46179e383f76853` 精确回填到 Retirement Plan 与已归档 TODO，补全“发布窗口 → 删除提交 → Full 证据”的可追溯链；使用后续证据提交避免实现 commit 自引用哈希悖论。 / Records the exact Phase 2 implementation commit in the retirement plan and archived todo, completing traceability without an impossible self-referential commit hash.

- **chore(powershell)**: 完成 `verify-codex-kit.ps1` 退役计划 Phase 2：在 Phase 1 已跨过正式稳定版 `v1.1.0` 后删除不再拥有语义的 Full 兼容包装，并移除当前测试说明与 `aicoding-platform` export manifest 中仅匹配该脚本的活跃引用；历史证据与只读 Codex-Skills 上游记录保持不动，正式入口仍唯一为 `bin/aicoding.exe test --profile Full --json`。 / Completes Phase 2 of the verify-codex-kit retirement after one stable release, removing only the obsolete Full wrapper and its active profile/export references while preserving historical and upstream evidence.

- **docs(todolist)**: 登记 TODO 0032–0034：0033 严格执行 `verify-codex-kit` Phase 2 删除，0034 在其落地后的实测 PowerShell 数量上复用 PWSH-002 建立只降不升棘轮，0032 将 toolchain 身份换域为版本语义并同步重置复用晋级计数；固定执行顺序 `0033 → 0034 → 0032`，不翻转 reuse 默认值、不触碰 TODO 0019 或只读 Skill 子模块。 / Registers TODO 0032–0034 for bounded wrapper retirement, a measured one-way PowerShell budget ratchet, and toolchain semantic identity v2 with promotion-count reset, preserving the required execution order and all stated exclusions.

- **ci(validation)**: 完成 TODO 0031：schedule-equivalent 远端运行已验证 `doctor perf` 与 `doctor-perf-evidence`，main `9890b667bfdc54ef5fafe49d27c736210ad13732` 的正式 release-gate 以 `--reuse off` 冷种子和 `--verify-reuse` 全量审计双绿，晋级计数显式落账为 1/3；默认复用继续保持 `off`，后续 2/3、3/3 与独立晋级评审不在本项内。 / Completes TODO 0031 with passing remote doctor-performance evidence and the first qualifying main release-gate seed/audit run, records promotion count 1/3, and deliberately keeps reuse defaulted to off.

- **fix(kit)**: 修复 GitHub Windows runner 上 pinned cache 发布后的确定性长路径失败：短 staging fetch 后，64-hex 最终目录使 loose object 路径越过旧 `MAX_PATH`，`rev-parse <ref>^{commit}` 因而无法复核。bare cache 现写入 repo-local `core.longpaths=true`，保留同一 ref/commit/tree fail-closed 校验与 import 零网络边界；同版 Git for Windows 2.55 回归在 272 字符 loose-object 路径完成 prefetch 与 materialization，kit test/race/vet 全绿。 / Fixes deterministic pinned-cache verification on Windows runners by enabling repo-local long-path handling before the short staging repository is renamed into its 64-hex cache identity, with a Git 2.55 long-path regression that preserves all fail-closed and zero-network semantics.

- **ci(perf)**: 为 `aicoding-ci.yml` 的 weekly schedule 与显式 schedule-equivalent dispatch 新增独立 `doctor perf --json` job，并始终上传 `doctor-perf-evidence`；PR/push 事件不会选择该 job，契约测试同步锁定第四个 setup-go/toolchain probe、唯一 perf 命令与 artifact。Validation Evidence 预算同时记录跨 shell 的 toolchain 身份偏严限制：当前路径/mtime 会阻止等版本工具的 Receipt 互认，候选改进只登记、不在本轮改实现；默认复用仍为 `off`。 / Adds a scheduled and explicitly dispatchable doctor-performance job with evidence upload, excludes PR/push selection, locks its toolchain and artifact contract in tests, and records the known cross-shell toolchain identity limitation without changing reuse behavior.

- **feat(freeze)**: 完成 TODO 0030：严格按清单将 Loop Engineering、Plan Mode、Validation Evidence 核心 Receipt 契约与 Kit pinned `source` 语义晋升到冻结边界，复利知识继续保持 Draft、capability schema 不晋升；新增 FREEZE-004..007 四条全 profile 静态断言。计划绑定 `approvedTree=c316c1b148fe2eeb7ef49e9cd4ec4edbe118d832`；临时 `work run` 与 `Decide` 第五参数两条真实负例分别精确红后零 diff 还原，Full `71 total / 67 pass / 0 fail / 0 warn / 4 skip`。 / Completes TODO 0030 with the exact four promoted freeze surfaces, four all-profile static assertions, two passing negative probes, and a clean Full profile while leaving Draft and newly introduced schema surfaces unfrozen.

- **docs(plan)**: 在 clean `feature/convergence` tree 上批准 `freeze-promotion`，将 TODO 0030 的精确架构/静态断言范围绑定到 Git Tree `c316c1b148fe2eeb7ef49e9cd4ec4edbe118d832`；后续冻结晋升只能在该 scope 内实施。 / Approves the bounded TODO 0030 freeze-promotion plan on a clean tree and binds its exact architecture and static-assertion scope to Git Tree `c316c1b148fe2eeb7ef49e9cd4ec4edbe118d832`.

- **docs(plan)**: 为 TODO 0030 建立窄范围 `freeze-promotion` 计划，仅覆盖裁决清单中的两份架构 Status、冻结边界/索引、FREEZE-004..007 静态断言与两条临时负例；明确不晋升复利 Draft 或 capability registry schema，并要求 clean tree 审批绑定后才实现。 / Adds a bounded TODO 0030 freeze-promotion plan for the exact architecture statuses, boundary/index updates, four static assertions, and two temporary negative probes while excluding the compounding Draft and capability schema.

- **feat(repohealth)**: 完成 TODO 0029：先以真实嵌套探针确认 todolist Primitive 只读顶层，再用 `git mv` 将 27 个既有 Done 项移入 `docs/todolist/done/` 并保留历史；`doctor pwsh` 从脚本头部 `RETIRE-AFTER` 标记报告四个薄壳/退役候选的 `retirementTrigger`，缺标记时只计入 `unspecified` 而不设门禁。真实负例在临时删标记后仍以 `exit=0` 返回 `unspecified=1`，还原快照为 `remainingScripts=20 / thinShells=2 / deprecated=2 / unspecified=0`，Smoke `67 total / 45 pass / 0 fail / 0 warn / 22 skip`。 / Completes TODO 0029 by archiving completed queue items with Git history intact and exposing count-only PowerShell retirement triggers, including a real missing-marker probe and a passing Smoke profile.

- **docs(plan)**: 在 clean `feature/convergence` tree 上批准 `backlog-archival-hygiene`，将 TODO 0029 的 doctor PowerShell data 字段、冻结 CLI report schema、四个退役标记与文档同步范围绑定到 Git Tree `883dff773fd0bf97afb430a35a593d2607c2ffbf`。 / Approves the bounded TODO 0029 retirement-visibility plan on a clean tree and binds its repohealth, frozen report-schema, wrapper-marker, and documentation scope to Git Tree `883dff773fd0bf97afb430a35a593d2607c2ffbf`.

- **docs(plan)**: 为 TODO 0029 剩余的 `doctor pwsh` 退役窗口显性化建立窄 Plan，覆盖 repohealth、冻结 CLI report schema、typed HelpForm 回归、COMMANDS/报告契约、四个已知兼容壳头标记与 todo 自归档；保持既有 20/2/2 计数且 unspecified 只报告不设门禁。 / Adds a bounded plan for TODO 0029's remaining PowerShell retirement visibility across repohealth, the frozen CLI report schema, typed-help regression, command/report docs, four known wrapper markers, and final todo self-archival while preserving count-only semantics.

- **docs(todolist)**: 执行 TODO 0029 的队列归档阶段：先以真实 nested probe 证明 `internal/todolist` 只读顶层，再用 `git mv` 将 27 个 Done 文件移入 `docs/todolist/done/`；活跃视图由 `31 total / 27 Done / 4 Planned` 收敛为 `4 total / 4 Planned`，文件正文与 Git 历史保留，layout/DocSync 无需新增白名单。 / Archives 27 completed todo files with Git history preserved after a real non-recursive queue probe, reducing the active view from 31 items to four planned items without changing the todolist primitive or broadening layout policy.

- **refactor(pathpolicy)**: 完成 TODO 0028：新增仅依赖 stdlib、只有 `Compile/Match/Validate` 三个公开函数的确定性路径 Primitive，Plan、TestEngine change impact 与 Validation Evidence 改走同一冻结 glob 方言；六份 policy 配置以 checked-in schema 形成 6/6 闭合，DocSync 与 dependency governance 对未知字段共同 fail-closed。配置文件与既有裁决语义不变，重构前后固定 staged 输入的 `plan check` / `change verify` JSON 将以剔除时长字段后的字节相等作为最终硬判据。 / Completes TODO 0028 with one stdlib-only three-function path-policy primitive shared by Plan, TestEngine impact selection, and Validation Evidence, plus six-of-six checked-in policy schemas enforced by DocSync and dependency governance while preserving existing configuration and decision semantics.

- **docs(plan)**: 在 clean `feature/convergence` tree 上批准 `pathpolicy-consolidation`，将 TODO 0028 的冻结 schema、三消费方、Primitive/ADR 与 DocSync 实现范围绑定到 Git Tree `cd05a49e32c019d47e348e426809c160916b70a4`。 / Approves the bounded TODO 0028 path-policy plan on a clean tree and binds its frozen-schema, consumer, primitive/ADR, and DocSync scope to Git Tree `cd05a49e32c019d47e348e426809c160916b70a4`.

- **docs(plan)**: 为 TODO 0028 建立窄范围 `pathpolicy-consolidation` 计划，覆盖标准库 Primitive、Plan/change/validation 三消费方、六面 policy schema 与 DocSync、依赖/能力登记及 ADR §12 自评；冻结 schema 写入前必须在 clean tree 绑定批准。 / Adds a bounded TODO 0028 plan for the stdlib-only path-policy primitive, three consumers, six policy schemas, DocSync enforcement, dependency/capability registration, and ADR self-review before frozen-schema changes.

- **docs(todolist)**: 从外部 staging 原样导入 TODO 0028–0031，登记 pathpolicy 解析收敛、Done backlog 归档与 PowerShell 退役窗口、冻结面晋升，以及 CI 防回退与 Receipt 复用晋级轨道；保持四项为 Planned，并按 `0028 → 0029 → 0030 → 0031` 顺序执行。 / Imports TODO 0028–0031 verbatim from external staging for path-policy consolidation, backlog archival, freeze promotion, and the CI/reuse-promotion track while preserving Planned status and the required execution order.

- **docs(architecture)**: 将 staging 的复利知识方向原文落为 `docs/architecture/COMPOUNDING_KNOWLEDGE.md` 并接入架构阅读索引，保持 `Status: Draft`；只固定外部 Obsidian vault、pinned reference 与未来 promotion-ledger 的方向边界，不实现账本、自动晋升、RAG 或任何开放问题。 / Lands the compounding-knowledge direction from staging, indexes it as a Draft, and preserves its explicit no-implementation boundary around an external Obsidian vault, pinned references, and a future promotion ledger.

- **feat(kit)**: 完成 TODO 0026：Kit manifest v2 向后兼容地增加可选 content-pinned `source`，`kit register` 只登记仓库内 manifest 与依赖 binding、可在注册阶段后台 prefetch，`lifecycle install|update` 仅从 Git common-dir 内容寻址 cache 本地物化且网络调用为 0；完整 40-hex commit/content digest、已解析 pin 路径校验、`evidence-missing` requiredAction、install state 内容身份与 pins 第六 cache scope 共同保持 fail-closed。真实 Git 正例为 register 10ms、list 最大 3ms、import 约 0.5s，六条负例全部命中，最终 Full `67 total / 63 pass / 0 fail / 0 warn / 4 skip`。 / Completes TODO 0026 with backward-compatible content-pinned Kit sources, metadata-only registration, registration-time prefetch, zero-network local lifecycle materialization, bounded path verification, content-bound state, a registry-protected sixth cache scope, six passing negative cases, and a clean Full profile.

- **docs(architecture)**: ADR 0010 接受 Kit manifest 的可选 content-pinned `source`，固定 register/prefetch 与零网络 import 的两阶段边界、Git common-dir 内容寻址 cache、registry 引用保护及旧 manifest 兼容；论证 manifest 输入与可重建制品不把用户定制写入 §6 禁止的 owned 资产。 / Accepts ADR 0010 for optional content-pinned Kit sources, separating registration-time prefetch from zero-network import, protecting referenced content-addressed pins, preserving old manifests, and aligning resolved artifacts with the Plugin SDK input doctrine.

- **docs(plan)**: 在 clean worktree 上批准 TODO 0026 内容钉死引用注册计划，并绑定 Git Tree `53cd5653570d13d5fbecca346359c7f1fec0c0ae`；同一批准范围仅允许最后落位 `Status: Draft` 的复利方向文档，不授权实现其 promotion-ledger 开放问题。 / Approves the TODO 0026 pinned-reference plan on a clean worktree, binds it to Git Tree `53cd5653570d13d5fbecca346359c7f1fec0c0ae`, and permits only placement of the Draft compounding direction without implementing its open promotion-ledger design.

- **docs(plan)**: 为 TODO 0026 建立带显式空 `approvedTree` 的独立 Plan Mode 范围，覆盖冻结 Kit manifest schema、pinned source 校验与本地物化、Git common-dir 第六 cache scope、既有 Kit CLI/HelpForm、ADR 0010 和复利方向草稿；实现必须保持 import 零网络、旧 manifest 兼容与 Receipt 内容身份纪律。 / Adds a bounded draft Plan Mode scope with an explicit empty approved tree for TODO 0026 across the frozen Kit schema, pinned-source resolution and local materialization, the sixth cache scope, existing Kit CLI discovery, ADR 0010, and placement of the Draft compounding direction while preserving zero-network imports and content identity.

- **feat(capability)**: 完成 TODO 0027：capability registry 向后兼容地增加可选 `quickstart`/`activation`，22 个公共能力全部形成“是什么、架构、怎么用、怎么进 Agent、怎么验证、当前状态”闭环；Loop Engineering 明确为 typed CLI 已可用且无需 install，并提供三步可执行示例。README/`docs/CAPABILITIES.md` 继续确定性生成，Loop 文档补两张 ≤20 节点 Mermaid，DOCS-006 逐图校验命令。缺 quickstart、不存在 Mermaid 命令、手改生成区三条真实负例均被阻断；链接审计 350/350，Full `67 total / 63 pass / 0 fail / 4 skip`。 / Completes TODO 0027 with registry-backed quickstart and activation for all public capabilities, executable Loop Engineering guidance, generated deep links, two governed Mermaid diagrams, three fail-closed negative cases, clean links, and a passing Full profile.

- **docs(plan)**: 在 clean worktree 上批准 TODO 0027 的能力使用闭环计划，并绑定 Git Tree `46ed2ff852a078beedebd23b34df8ac70afa0a57`；实现只允许在登记 scope 内产生漂移，Full Receipt 仍由既有 Validation Evidence 权威签发。 / Approves the TODO 0027 capability-usage plan on a clean worktree and binds its bounded implementation scope to Git Tree `46ed2ff852a078beedebd23b34df8ac70afa0a57`.

- **docs(plan)**: 为 TODO 0027 建立独立 Plan Mode 范围，覆盖 capability registry/schema、describe 与生成投影、Loop Engineering 双 Mermaid、DOCS-006 和 Full 门禁；低风险标签不绕过冻结 schema、测试引擎与架构文档的既有敏感路径纪律。 / Adds a bounded Plan Mode scope for TODO 0027 across the capability registry, generated usage projection, Loop Engineering diagrams, DOCS-006, and the Full gate.

- **docs(todolist)**: 从外部 staging 仅导入 TODO 0026（内容钉死的 pinned 引用注册）与 TODO 0027（能力使用闭环），保持 Planned，并固定本批执行顺序为 `0027 → 0026 → 复利方向草稿`；`FORWARD_PLAN` 与草稿均未作为 todo 入仓。 / Imports only TODO 0026 and 0027 from external staging, keeps both Planned, records the required execution order, and excludes the forward plan and compounding draft from the todo directory.

- **docs(governance)**: 完成 TODO 0019 的 AiCoding 侧准备：把 0012 已验证的双主题 banner、技术栈 badge 投影、30 秒/3 分钟/persona、Mermaid 节点预算、能力橱窗、四象限与无凭据 Star History 边界整理为 Codex-Skills 上游 PR 的规则/模板/lint/兼容负例清单；同时定位本仓版本硬编码与 `required_sections` 尚未泛化的真实落点。未修改只读子模块、未前移 pin，0019 保持 Planned，待独立上游 PR 合并后继续。 / Prepares the AiCoding side of TODO 0019 with an evidence-backed upstream rule, template, lint, compatibility, and adoption checklist while leaving the read-only submodule and pin untouched and the cross-repository item Planned.

- **docs(powershell)**: 完成 TODO 0002 的重新评估：22 个 `tools/specialty/**/*.ps1` 全部归入已冻结的 tag、release overlay、PowerShell quality、Plan Mode helper、external Skill、硬件安全类别，或处于已有 ADR/Retirement Plan 的兼容退役窗口；默认 profile 继续由 PWSH-003 保证直达 Go CLI。接受 `remainingScripts=20 / thinShells=2 / deprecated=2` 为只读退役快照，不为脚本数归零重写合法专项流程，专项面继续只减不增。 / Completes TODO 0002 by classifying the entire frozen PowerShell surface, preserving only explicit specialty responsibilities and governed compatibility windows, and rejecting a count-driven rewrite while Go-native default routes remain required.

- **feat(authoring)**: 完成 TODO 0020：新增 fail-closed 的 `skill init` 与 `mcp init`，复用既有 CLI/report 与编译期模板机制。Skill 默认仅预览，显式写入也必须位于 AiCoding 仓库外，符号链接解析后落入只读 Skill 子模块同样拒绝；生成草稿零编辑通过 Codex-Skills 结构门禁。MCP 只生成冻结 manifest 与 disabled registry entry 建议，不改 registry、不生成 runtime、不拥有工作流 prompt。新增中文优先创作指引，明确 Skill/Kit/MCP/Hook 的唯一权威和跨仓 pin 流程，且不提供 `hook init`。 / Completes TODO 0020 with safe external Skill drafting and MCP manifest scaffolding, strict no-overwrite and ownership boundaries, schema-aligned outputs, no automatic registration or enablement, and one authoring guide for all four asset classes.

- **feat(change-verify)**: 完成 TODO 0021：统一 `report.Result` 增加必需的封闭 `category`/`retryable` 与失败恢复 `nextAction`，非法组合 fail-closed；新增 `change verify`，复用 Git 状态、Plan pattern、Validation Evidence 与唯一 TestEngine，将变更检测、影响面选择、Receipt 检查和测试执行压成一条可观测 meta-tool。`--staged`/`--since` 均执行严格主体检查，未知路径保守选择 Full；Receipt 命中零用例执行。 / Completes TODO 0021 with closed machine-decidable Result fields and a deterministic, observable change-verification meta-tool built exclusively from existing Git, Plan, evidence, and test-engine authorities.

- **feat(kit)**: 完成 TODO 0018 的 Release Hermetic 物化：FRESH-001 以当前验证 Tree 和本地递归 gitlink 执行 `git archive`，由 Go 标准库读取 tar 流，在无 `.git`、无 worktree-only 文件的源码树中重建 CLI 并运行 `release verify`；中文路径回归与路径越界 fail-closed 门禁避免平台 tar 解码漂移。最终 `Release --reuse off` 67/67 PASS，FRESH-001 物化 1809 个文件/3 个递归 gitlink，用时 `16184 ms`，较旧同 leaf `66956 ms` 下降 75.8%。报告以 `sourceMode=materialized` 与公共真 clone 的 `sourceMode=cloned` 区分；显式/每周真 clone 能力保留，并由 FRESH-004 对传输敏感路径变化给出非阻断提示。 / Completes TODO 0018 Release hermetic materialization from the validation Tree and recursive local gitlinks using Git archive plus the Go standard library tar reader, cuts the comparable leaf by 75.8%, preserves explicit and scheduled true-clone coverage, distinguishes both evidence modes, and adds path-safety and warning-only transport-drift gates.

- **feat(validationevidence)**: 完成 TODO 0017：在唯一 Test Registry 内以 `go`、`docsync`、`governance`、`lifecycle-readonly` 四个粗粒度节点和保守 `repo` 默认域实现私有节点 Receipt；单次 `git ls-tree` 从 tracked OID 派生输入，不读工作区文件。整树 Receipt 仍是 alias/push gate/报告的唯一外部凭证，默认复用仍为 off；README-only 探针复用 15/63 个 Full 用例，墙钟由 `244897 ms` 降到 `12853 ms`（94.8%），Go-only 反向失效与手工篡改审计均通过。 / Completes TODO 0017 with four coarse private node Receipts plus a conservative repo fallback, one tracked-tree listing, unchanged whole-Receipt authority and reuse-off default, a 94.8% README-only Full reduction, correct Go invalidation, and fail-closed tamper auditing.

- **docs(architecture)**: 完成 TODO 0025：以 README 五层总图和 Primitive、Domain Capability、Kit、Product Workflow 四张分层 Mermaid 图替换重复/线性表达；新增 DOCS-006，从既有 typed command catalog AST 校验图内命令并强制每个载体恰好一图、节点不超过 20。五图由 Mermaid CLI 真实渲染，链接审计 286/286 通过；同时修正两条既有 TODO 相对链接，并将已返回 500 的无凭据 Star History 图片降为仍可达的页面入口。 / Completes TODO 0025 with one five-layer overview and four bounded Mermaid views, a typed-catalog-backed DOCS-006 command and node-budget gate, real rendering evidence, a clean link audit, and removal of the broken anonymous Star History image embed while preserving its page link.

- **feat(capability)**: 完成 TODO 0023：以 `config/internal-capabilities.json` 唯一登记 28 个 `internal/` 一级包，新增只读 `capability list/describe` 与受限 `index --write`，从 typed HelpForm 校验公共入口；`governance capabilities` 阻断孤儿包、缺文档和 stable 无验证，DocSync 阻断 README/`docs/CAPABILITIES.md` 确定性生成区漂移，并由 CAP-001 纳入唯一测试引擎。 / Completes TODO 0023 with one internal-capability registry, typed-catalog-backed discovery, deterministic whitespace-clean index generation, orphan and documentation governance, DocSync drift detection, and the CAP-001 global gate.

- **docs(plan)**: 在 clean worktree 上重新批准 Loop Engineering backlog plan，将扩展后的 scope 绑定到 tree `6cedb32a413b59c1764424bf21f2db6f24840d4b`，后续 capability 实现重新受内容绑定约束。 / Reapproves the expanded backlog plan on a clean worktree and binds subsequent capability work to tree `6cedb32a413b59c1764424bf21f2db6f24840d4b`.

- **docs(plan)**: 将已实际使用的 `internal/platform/**` 与 TODO 0023 明确新增的 `internal/capability/**` 补入 Loop Engineering backlog plan scope，并回到 draft 以执行 clean-tree 重新批准；不借 Plan Mode 非敏感路径空档接受越界实现。 / Expands the backlog plan scope for the implemented platform and capability domains and returns it to draft for a clean-tree reapproval instead of accepting out-of-scope work.

- **feat(cache)**: 完成 TODO 0024：`internal/platform` 以 Git common-dir 追加式 ledger 登记 `aicoding-*` 临时目录生命周期，fresh-clone 成功即释放、失败或显式保留均留下可审计 outcome；既有 `cache` 增加第五个 `temp` scope、24h/最近 3 个失败/`investigating` 保留规则，以及显式 `--adopt` / `--all-repos` 边界。`doctor --all` 增加 temp bloat warning 与 Windows 孤儿进程只读报告，严格不匹配大小写错误前缀、不清 work/plan 审计轨迹、不 kill 进程。 / Completes TODO 0024 with an append-only temporary-resource ledger, bounded fresh-clone teardown, a fifth cache scope with explicit orphan and cross-worktree controls, warning-only bloat diagnostics, and report-only Windows orphan-process inspection.

- **docs(todolist)**: 从外部 staging 仅导入 TODO 0023（能力可发现性）、0024（临时资源收尾）与 0025（五张分层架构图），保持 Planned 并登记后续执行顺序 `0024 → 0023 → 0025`；staging 的 README 与模式笔记不入仓。 / Imports only TODO 0023, 0024, and 0025 from staging, preserving Planned status and the required 0024-to-0023-to-0025 execution order.

- **perf(control-plane)**: 合并完成 TODO 0022 与 0014：未配置 runtime Skill 的聚合查询零 PowerShell spawn；Full race 按 `impact-policy.json` 并发包收敛且由 GO-007 防漏，Release/每周 CI 仍全仓 race；dependency governance 合并为单次 WalkDir；工具发现与 doctor/verify 聚合复用既有 runner 有界并发；`doctor pwsh` 报告退役计数；typed command catalog 登记 fast/standard/work 延迟等级，`doctor perf` 以 3 次中位数执行 1.5× Warn / 3× Fail 门禁；provision 在本仓 `.git/config` 写入 `fetch.parallel=0`、`submodule.fetchJobs=4`、`core.fscache=true`。owner 依据同缓存 scoped/global race 对照接受 `45.564s`（约 24%）真实收益，不为追规划期 `≥60s` 估算而扩张包边界或提前侵入 0017；全部正确性门禁保持不变。 / Completes TODO 0022 and 0014 with typed latency budgets, local Git transport settings, and an evidence-based 45.564-second scoped-race threshold decision while preserving Release and weekly full-race coverage.

- **fix(kit-init)**: 将外部边界卡的源码模板由 `.tmpl.md` 改为非文档扩展名 `.tmpl`，生成的 `docs/reference/kits/*-BOUNDARY.md` 不变；避免已跟踪模板被文档布局门禁误判，且不放宽 layout 规则。 / Renames the external boundary-card source template to the non-document `.tmpl` extension while preserving generated Markdown output, so tracked scaffolding passes the existing documentation-placement gate without weakening it.

- **docs(todolist)**: 入仓 TODO 0021–0022，分别登记结构化结论与 `change verify` meta-tool、以及命令延迟分级和六项低风险性能优化；本轮实现范围严格限定为 0022，0017/0018 与 0021 不提前启动。 / Imports TODO 0021–0022 for deterministic agent decisions and Git-class command latency while limiting this implementation batch to 0022.

- **fix(readme-banner)**: 补回明暗两版 README 工程图中遗漏的 `RECEIPT` 节点与矩形，使 `PLAN → CHECK → PROOF → RECEIPT → REUSE` 证据闭环完整，并同步无障碍描述。 / Restores the missing `RECEIPT` node in both README banner themes so the evidence loop and accessible description are complete.

- **feat(kit-init)**: 新增 `aicoding kit init <id> [--external] [--dry-run]` 合规脚手架，从 `config/templates/kit/` 确定性生成 schema v2 manifest、disabled registry entry 与 workspec 示例；外部变体附四栏边界卡并固定 third-party/pinned 锚点。命令校验 ID 与保留命名空间、目标存在时绝不覆盖，dry-run 仅报告路径/摘要；同时为当前空实现登记 capability、platform-agnostic、无依赖的保守 binding，使生成物零编辑通过 Lifecycle 与 dependency coverage，正式 enable 前再按真实边界修正，且不自动 enable、写 Skill 或虚构外部依赖。 / Adds a deterministic, fail-closed Kit scaffold with dry-run evidence, an external-wrapper boundary variant, and a conservative empty capability binding so zero-edit output passes Lifecycle and dependency coverage without inventing enablement, Skills, or upstream dependencies.

- **feat(kit-management)**: 建立 Kit 快速入门、使用与维护的三面九问唯一标准；`kit describe` 从既有 description、首个 read command 与 Skill 描述确定性派生 Quickstart，并由文本报告即时呈现；既有 plugin projection 门禁新增 enabled Kit 的用户结果描述、read command、升级策略与第三方边界卡检查，Smoke 告警、Lifecycle/Full/Release 阻断，不新增 manifest 字段或 QUICKSTART 文件。 / Establishes the single Kit management standard, deterministically projects Quickstart from existing manifest and Skill facts, renders it through the existing report path, and adds severity-aware management checks without a new schema field or parallel quickstart file.

- **docs(readme)**: 将 README 三件套重写为 30 秒价值说明、三行 clean-clone 快速开始、角色分流、网状证据闭环、与 enabled kit 注册表一致的能力橱窗及可追溯复利叙事；明/暗 banner 与 Mermaid 采用 `gia-workflow.svg` 同源的黑白灰 Visio 工程图语言，非官方徽章收敛为中性色，徽章标题首字母大写由配置登记、测试与治理门禁强制；Star History 使用无凭据公开端点，避免过期凭据和手工维护漂移。 / Reframes the README trio as a product entry with an executable three-line quick start, persona routes, graph-first evidence loop, registry-aligned kit showcase, and traceable compounding story; adopts the restrained monochrome Visio language of `gia-workflow.svg`, machine-enforces capitalized badge labels, and embeds Star History through its credential-free public endpoint to avoid expiry and manual drift.

- **feat(provision)**: `aicoding provision` 现从 `config/templates/provision` 放置最小 SDD 文档骨架（hub/architecture/decisions/spec/todolist），每个既有路径严格 kept、绝不覆盖；报告新增 `docsSkeleton` 与逐资源 created/kept action，本地 marker schema 升至 2 并加入 `aicoding.docsSkeleton=1`。二次执行不重写 Git config 或骨架内容。 / Extends provision with an embedded, non-overwriting SDD documentation skeleton, explicit created/kept actions, and a git-native docs-skeleton marker while preserving byte-stable idempotence.

- **feat(cache)**: 将 `cache status|clean` 扩展为 fast-path、test-results、validation-reports 与 work-state 四类本地生成物的统一观测面；`clean` 支持 scope/keep/dry-run，默认保留最近 5 份测试结果及全部 FAIL、仅删除无 Receipt/alias 引用的验证报告，并拒绝清理审计型 work-state。成功测试写入后自动执行保留策略，失败运行不清理；`doctor --all` 在测试结果超过 20 份或 50MB 时只告警、不自动删除。 / Expands cache status and retention across four registered local-artifact scopes, preserves failed and referenced evidence, applies keep-last-five only after successful tests, and adds a warning-only doctor bloat check.

- **docs(validation-evidence)**: 修正 TODO 0015 的 CI 证据解释：`Setup go version spec 1.22` 后的 `go version go1.26.5` 证明 toolchain 指令已在运行时自动下载并切换，显式 `go-version: '1.26.5'` 的目的则是让 setup-go `Found in cache`、消除每轮下载；同时把 warm Full/Release 标为继承种子耗时与 Top5 的 Receipt 复用视图，并在固定同一 GOCACHE、先 Full 预热后串行重测 cold-full/docs-only/one-go-file，报告耗时为 `149675/191053/198870 ms`，原 docs-only `425435 ms` 不再作为 0017 依据。 / Corrects the CI toolchain interpretation, labels warm rows as inherited Receipt views rather than independent executions, and replaces the three comparable Full rows after a controlled shared-cache warm-up.

- **feat(validation-observability)**: 为每个实际执行用例增加 queue/setup/execute/persist 四段耗时与确定性 Top5，summary 暴露整体 `cache_hit_ratio` 和 Receipt miss 原因，fresh-clone 逐步暴露 `elapsed_ms`；新增只读 `validation explain`，精确命中时返回当前 fingerprint，miss 时才按 Receipt 文件 mtime 选择最新同 profile 完整性校验参考并逐字段对比，保持 `validation check` O(1) 精确路径不扫描。修正后的可比三行外部墙钟为 cold-full `150837 ms`、docs-only `192278 ms`、one-go-file `200072 ms`，三者在同一 GOCACHE 中先预热再串行执行；warm Full `424 ms` 与 warm Release `453 ms` 是 Receipt 命中视图，报告耗时和 Top5 继承各自原种子，不是第二次执行。保留未归一旧样本 lifecycle-change `428270 ms`、cold Release `490689 ms` 与 standalone fresh-clone Release `56633 ms`；docs-only explain 仍只指认 `subjectTreeOID`，但 0017 仅采用修正后的 `191053 ms` Full 报告成本，standalone clone `40991/56496 ms` 继续作为 0018 输入。 / Adds per-case phase timing, deterministic Top5 and cache/miss summaries, step-level fresh-clone timing, and read-only field-level validation explanation; records the corrected shared-Go-cache comparison and distinguishes Receipt projections from executions.

- **ci(toolchain-evidence)**: feature 分支首次 workflow_dispatch #29798713550 输出 `Setup go version spec 1.22` 后又输出 `go version go1.26.5 windows/amd64`，证明 setup-go 选择器只解析 `go 1.22`，但 Go 自身正确读取 `toolchain go1.26.5` 并在运行时下载切换；改为显式版本后的 #29798985041 输出 `Setup go version spec 1.26.5`、`Found in cache` 与同一有效 Go 版本，消除了运行时下载。两次分支 dispatch 都只用于 TODO 0015 工具链实证，不计入 ADR 0007 §5 所要求的 main `release-gate` 三次连续绿灯。 / Records that the toolchain directive was effective in the first run but missed setup-go caching, proves the explicit selector restores the cached toolchain, and excludes both feature dispatches from the main release-gate count.

- **build(toolchain)**: 保留 `go 1.22` 最低语言兼容承诺，并以 `toolchain go1.26.5` 修复 GO-2026-5856；Full/Release 新增固定版本 Staticcheck/govulncheck，清零存量静态分析告警，四个 Action 全部钉 full SHA。`go-version-file: go.mod` 让 setup-go 只按 `go 1.22` 查找缓存，但 Go 命令随后正确按 toolchain 指令自动下载并切换至 1.26.5；CI 三处改为显式 `go-version: '1.26.5'` 是为了直接命中 setup-go 缓存、消除这次运行时下载，不是修复“跑在 1.22”。已知欠账仍是 go.mod/CI 双处维护。有效 Go 工具链由 go1.26.4 变为 go1.26.5，因此旧 Receipt 全量 MISS 是 `toolchainDigest` 身份输入变化导致的正确失效，不是回归。 / Keeps the Go 1.22 language floor, selects go1.26.5, adds pinned analysis and vulnerability gates, clarifies that explicit CI selection removes runtime toolchain download rather than correcting an ineffective toolchain directive, and intentionally invalidates old Receipts through the changed effective-toolchain identity.

- **docs(todolist)**: 登记 TODO 0009–0020 的后续工程队列，覆盖 Kit 管理、初始化/文档骨架、仓库卫生、性能预算、工具链、验证观测与后续 Receipt/物化治理；本轮实施范围仍严格限定为 0015–0016。 / Registers the TODO 0009-0020 engineering queue while keeping this implementation batch strictly scoped to 0015-0016.

- **docs(architecture)**: 补齐 C UserStyle Kit 1.2.0 的平台侧架构权威与 AI Debug Kit 准入边界卡，登记现有命令/门禁/数据合同、外部工具链指纹缺口及上游 gitlink 同步纪律。 / Adds the platform architecture authority for C UserStyle Kit 1.2.0 and an admission boundary card for AI Debug Kit, documenting existing commands, gates, data contracts, the external-toolchain fingerprint gap, and upstream gitlink discipline.

- **feat(docsync)**: 新增架构文档分层阅读入口与 `Status:` 强制检查，明确 MCP 单一权威，并把冻结 schema、唯一 Result、唯一 Receipt 三项声明登记为 `FREEZE-001..003` 静态门禁。 / Adds a layered architecture reading path, enforced status headers, explicit MCP authority, and three executable freeze assertions for schemas, Result, and Receipt.

- **docs(plan)**: 为架构文档治理阶段登记独立 approved scope 与 Full gate。 / Registers the approved scope and Full gate for the architecture-document governance stage.

- **feat(plan)**: 新增 clean-tree `plan approve`、Git Tree 内容绑定、scope 漂移/越界裁决与 approved plan 敏感路径覆盖检查，pre-commit 升级为强制门禁，并以 ADR 0009 和唯一架构文档固化边界；验证证据仍只引用既有 Receipt。 / Adds clean-tree plan approval, Git-tree drift adjudication, approved-plan coverage, enforced pre-commit gating, ADR 0009, and one architecture authority while retaining validation evidence as the sole Receipt authority.

- **docs(plan)**: 为 Plan Mode 内容绑定阶段登记独立的 per-plan scope 与 Full gate，作为后续 clean-tree `plan approve` 的自举契约。 / Registers the bounded per-plan scope and Full gate used to bootstrap clean-tree approval for the Plan Mode content-binding stage.

- **feat(plan)**: 将 Plan Mode 产物收敛到 `docs/spec/<id>/`，新增严格 frontmatter schema、确定性 `plan verify/status`，迁移并归档两套历史会话，同时把 registry 与兼容脚本改到 per-plan 路径。 / Standardizes Plan Mode artifacts under per-plan directories, adds strict deterministic verification/status views, archives both historical sessions, and updates registry and compatibility scripts.

- **feat(plan)**: 新增严格 `plan-policy.json`、纯路径裁决包与 `plan check --staged|--paths`，将架构敏感触发接入 pre-commit 告警；旧 Plan Mode PowerShell 门禁降为 Go CLI 兼容薄壳。 / Adds a strict plan trigger policy, pure path adjudication, and the `plan check` CLI, with warning-only pre-commit integration and a compatibility-only PowerShell shell.

- **feat(cli)**: 新增 `work validate/next/status/record` 四条 Loop Engineering 命令；前三条只读并复用 validationevidence check，`record` 仅追加不可变尝试日志并刷新 worktree-local 状态投影，权限越界以检测式 `stop-violation` 裁决。 / Adds four Loop Engineering commands with read-only validation/status/decision paths, validationevidence-backed gates, append-only attempt records, and detection-based scope violations.

- **feat(loopkit)**: 以 schema v2 manifest 将 Loop Engineering Kit 登记为默认禁用的 Go capability，补齐反向依赖禁令、接受 ADR 0008 与唯一架构权威，并移除来源包中已失效的重复架构/ADR/命令指南。 / Registers the disabled-by-default Loop Engineering capability with a valid schema-v2 manifest, dependency guards, ADR 0008, and one architecture authority while retiring obsolete duplicate source-package documents.

- **refactor(loopkit)**: 将 Loop Engineering 合同重切为正交的 trigger/stop/authority 三轴，删除第二 Receipt 模型，改为仅持 validationevidence 字符串引用，并以纯函数 `Decide` 实现五个具名终止态、预算、失速与上下文压力裁决。 / Recasts Loop Engineering around orthogonal trigger, stop, and authority axes, removes the duplicate Receipt model in favor of validationevidence references, and implements deterministic bounded-work decisions.

- **chore(loopkit)**: 导入 Loop Engineering Kit 来源骨架、模板与初始契约，排除只读 Skill 子模块和打包元数据，并将 TODO 0003 转为进行中。 / Imports the initial Loop Engineering Kit skeleton, templates, and contracts while excluding read-only Skill and packaging metadata, and marks TODO 0003 in progress.

- **docs(todolist)**: 登记 TODO 0003–0008：Loop Engineering Kit 落地（裁决者契约）、Plan Mode 重构三部曲（触发机器化/产物标准化/批准绑定内容）、架构文档治理与 Kit 架构文档还债；同时提交 `docs/architecture/LOOP_ENGINEERING_ARCHITECTURE.md`（Status: Proposed）。 / Registers TODO 0003-0008 covering the loop-engineering kit landing plan, the three-stage Plan Mode rework, architecture-doc governance, and kit architecture debt, plus the proposed loop-engineering architecture document.

- **fix(validationevidence)**: 在没有远端 CI 连续绿灯证据时把默认复用退回 `--reuse off`，规定 main 的 Release seed/audit 连续 3 次成功后方可独立晋级；新增显式 `validation check --target HEAD --bind-alias`，只为同 Tree 的 metadata-only 重写 tip 修复 alias，Tree 变化仍必须重跑。 / Restores reuse-off by default until three consecutive remote Release audits pass, and adds an explicit same-tree tip-alias recovery path without weakening tree-change misses.

- **docs(perf)**: 回填第二期实测：已有 main 的单 ref 快进 pre-push 端到端中位数 `213.784 ms`（5/5 允许），显式 Release 自动复用中位数 `397.799 ms`；两条路径均使用预构建 CLI，Hook 不运行构建或测试。 / Records Phase 2 measurements for the exact-object pre-push gate and explicit Release reuse, both through the prebuilt CLI with no build or test in hooks.

- **feat(hooks)**: 接入预构建 Go CLI 的 `.githooks/pre-push`，按 policy 对 Git stdin 的 exact `local_oid` 执行 Context Gate；post-commit 同步补 profile/commit alias，hook registry、repohealth、governance 与 Agent 规则一并登记。所有仓库 hook 移除 `go run` 构建回退，禁止在 hook 内测试、构建或改写工作区。 / Wires the exact-object pre-push gate and post-commit aliases into governed, prebuilt-CLI-only hooks with no in-hook build or test fallback.

- **feat(testengine)**: Receipt schema v2 逐用例审计加固后仍保持 `test --profile` 默认 `--reuse off`；每周/手动 Release CI 固定先以 off 生成种子，再以 `--verify-reuse` 完整重跑审计，只有 main 连续三次绿灯并由独立评审提交引用运行 URL 后才允许晋级默认值。Smoke 与 `release-gate` 始终上传 `test-results/` artifact，确保远端失败可诊断。 / Keeps fresh execution as the default, gates any future auto-reuse promotion on three cited green main runs, and preserves CI test evidence artifacts for diagnostics.

- **feat(validationevidence)**: 新增严格解析的 `validation-policy.json`、profile 分区 commit alias 与 Context Gate；受治理 ref 只接受 stdin 实际 `local_oid` tree 对应的完整 Release Receipt，main 非快进/删除、tag 删除与 alias/report 篡改均 fail-closed，未匹配 feature ref 明确旁路。 / Adds strict push policy, profile-scoped commit aliases, and an exact-local-object Context Gate with fail-closed protected-ref rules.

- **feat(gitx)**: 新增 Git pre-push 四字段协议解析与祖先关系查询；实际推送对象的 Tree 继续复用既有通用 `TreeOID(repo, rev)`，不再为 `RefTreeOID` 复制一份相同实现。 / Adds pre-push protocol parsing and ancestry queries while reusing the existing general TreeOID primitive for pushed refs.

- **docs(perf)**: 将 Release 复用收益改按既有可比基线 `74.867 s → 392.763 ms`（下降 99.5%）表述，并明确 `171.026 s` 是新 worktree 冷缓存/负载验收样本，不是 Validation Evidence 回归。 / Uses the comparable pre-feature Release baseline for the reuse headline and labels the slower acceptance seed as a cold-worktree/load sample rather than a regression.

- **fix(validationevidence)**: Receipt schema v2 新增当前 profile 逐用例 `(id,status)` 的确定性 `resultsDigest`；留存报告复用与 `--verify-reuse` 均重新计算核对，整体同为 PASS 时的单用例 `PASS → WARN` 也会 fail-closed。 / Adds a deterministic per-case status digest to Receipt schema v2 so reuse and audits detect status drift even when the normalized conclusion remains PASS.

- **fix(validationevidence)**: 同一 Repository 的并发 `Put` 在进入 Windows 临时文件/rename 发布路径前串行化，消除同 identity 写入后立即读取的 sharing violation；回归扩展为 8 个并发 writer。 / Serializes concurrent writes on one Repository handle before atomic publication, preventing Windows sharing violations while preserving cross-process convergence.

- **refactor(gitx)**: 将 `.git` 文件、`gitdir:` 与 `commondir` 的快速解析全部收回 `gitx.CommonDir`，保留异常布局的 Git 进程回退，并规范化 Windows 8.3/长路径与符号链接别名；Windows runner 回归覆盖主仓、linked worktree 与子目录回退，`validationevidence` 只消费公共 Primitive，不再复制 Git 磁盘布局知识，性能收益不变。 / Makes gitx the sole owner of common-dir layout knowledge, canonicalizes filesystem aliases, and covers Windows runner path forms without losing the fast path.

- **perf(validationevidence)**: `validation check --target HEAD` 并发执行唯一一次 status 与 TreeOID；常规 worktree/linked-worktree 热路径直接解析 `.git`/`commondir`，异常布局仍回退 `git rev-parse --git-common-dir`；toolchain cache 在 PATH 未变时直接校验已缓存可执行文件的 size/mtime，移除 SLA 之外的第三个 Git 进程与重复 PATH 搜索。 / Runs the two required HEAD probes concurrently and removes the extra common-dir Git process and repeated executable lookup while retaining fail-safe fallbacks.

- **feat(cli)**: 新增 `validation status|check|list|clean` 四个内容证据子命令，并把 `test --reuse auto|off`（默认 `off`）、`--force`、`--allow-dirty`、`--verify-reuse` 接入唯一 test engine；CLI fingerprint 绑定 typed command catalog，报告外壳同步暴露 execution/Receipt/identity/reusable 字段。 / Adds the four Validation Evidence commands and explicit test reuse controls without changing the default execution path.

- **feat(testengine)**: 唯一 Test Registry 现以 start/end Git 内容主体、规范化 plan、Catalog/Registry/实现版本语义、相关 config、缓存化 toolchain 与 options 生成 Validation Identity；默认 `--reuse off`，显式 `auto` 可短路，`--force` 强制执行，`--verify-reuse` 用完整执行抓取 PASS Receipt 与实际 FAIL 的污染，FAIL/漂移/意外 SKIP 均不生成 Receipt。 / Integrates opt-in, audited content-based reuse into the single test engine while preserving the existing execution path by default.

- **feat(validationevidence)**: 新增内容寻址 Validation Evidence Primitive：以 Git common-dir、Tree OID 和验证语义摘要计算 identity，按精确路径原子保存 PASS Receipt 与报告 digest；amend/linked worktree 保持有效，跨仓隔离，脏主体与任何篡改 fail-closed，并显式声明 ignored files 不在证明范围。 / Adds content-addressed PASS Receipts with semantic identities, integrity-bound reports, linked-worktree reuse, repository isolation, and an explicit ignored-file boundary.

- **feat(gitx)**: 新增 5 个 Git 内容身份 Primitive：HEAD commit、任意 ref tree、index write-tree、worktree 共用 common-dir，以及单次 porcelain-v2 status 解析；子模块 gitlink 继续由 Tree OID 覆盖，子模块工作区脏状态不再触发递归查询。 / Adds the five Git content-identity primitives with one status process and no recursive submodule probe.

- **docs(perf)**: 实测 Validation Evidence 的 Windows Git 性能地板并回填最终外部墙钟：带子模块脏检测的 `git status` 中位数为 186.153ms，`HEAD^{tree}` 为 69.480ms；warm-cache HEAD miss/hit 中位数分别为 262.284ms/285.355ms，均通过原定 300ms SLA，INDEX hit 300.286ms 仅作独立参考。 / Records both the pre-implementation Git floor and final miss/hit wall-clock evidence without raising the original HEAD SLA.

- **test(bootstrap)**: 为新用户 `task setup` 所走的默认 `bootstrap` 构建路径增加临时 Go module 回归，真实执行 `Options{Build:true}` 并断言二进制落盘；不把真实构建重新加入 Smoke/Full/Release profile。 / Covers the default bootstrap build path with an isolated temporary module without restoring a real build to any test profile.

- **fix(testengine)**: 校正 Full 性能表述：阶段一去重复构建实测仅约 1.7%，阶段二主要是合法删除重复 `go test ./...` 并重划 Full/Release 成本边界；基于高方差基线按约 78%–84% 范围报告，并新增每周/手动 clean-clone Full CI 执行真实 `go test ./...`。 / Reframes the measured result as a Full cost-boundary reduction with a conservative observed range and restores real clean-clone Full testing in scheduled/manual CI.

- **fix(governance)**: 将 Task checksum 运行目录 `.task` 同步登记到 repository navigation root allowlist，并增加 layout/navigation 一致性回归。 / Keeps the Task runtime directory aligned across repository layout and navigation configuration.

- **refactor(testengine)**: Full 将真实 ZIP 与 hermetic fresh clone 移交 Release，并以 EXP-002/FRESH-003 低成本静态门禁保留 manifest include/outputName、gitmodules、skills gitlink 和三个 profile 分支覆盖；Full 热中位数由 90.715s 降至 17.924s，但这是以阶段二成本边界重划为主的墙钟变化，非底层工作普遍加速；Release 74.867s 且 58/58 PASS。 / Moves real ZIP and hermetic clone evidence to Release while preserving static Full coverage; the wall-time reduction primarily reflects the deliberate profile boundary change rather than a uniform speedup.

- **fix(kit)**: fresh clone 保留 `git.submodule` 步骤名，但在 `clone --recurse-submodules` 后只执行递归 submodule status 校验，不再重复 `submodule update --init --recursive`。 / Removes redundant submodule initialization after a recursive clone while retaining a read-only recursive status verification step.

- **perf(taskfile,testengine)**: `ensure-bin` 改为 Task checksum 驱动的单次 `go build`，并将 `.task/` 明确登记为忽略的 runtime-state；删除重复构建的 BOOT-001，BOOT-002 改为 `bootstrap --no-build`，并以进程内 BOOT-003 保留 repo/Go/Git/go.mod/bin 前置条件覆盖。 / Makes CLI construction checksum-incremental, governs Task metadata as runtime state, and removes duplicate bootstrap builds while preserving CLI and prerequisite coverage.

- **docs(perf)**: 建立 `task full` 权威性能基线，记录冷/热各三次墙钟与引擎耗时、最慢 15 用例、环境和 cache 口径；六次实测中 FRESH/BOOT 占比为 66.3%–81.8%，满足继续优化的 40% 硬门禁。 / Establishes the authoritative Full performance baseline with six measured runs, environment and cache methodology, slowest-case evidence, and the measured cost-model gate.

- **feat(kit)**: 新增消费者侧只读 `kit describe --kit <id>|--all [--with-state] --json` Plugin View——复用 detached Kit catalog、`CatalogKitViews`、manifest Skill 解析、Typed Command Catalog、Static Adapter Catalog 与 `report.Result`，区分 per-kit operations 和 scope 级 lifecycle actions；默认不读 state，显式 state 摘要剔除时间戳且不进入 inputDigest。Lifecycle 结构门禁新增 `plugin view projection`，Smoke 降级 warning，并修复 `aicoding-platform` manifest 已移除的 `status --all` 路由。 / Adds the read-only Kit Plugin View with deterministic catalog/adapter-derived identity, operations, workflows, optional timestamp-free state, and projection governance; also repairs the removed status route advertised by the platform manifest.

- **feat(testengine)**: 落地 todolist 0001 / ADR 0006——新增 `internal/adrreview` Primitive（零仓库扫描：只读 `docs/decisions/*.md` 顶层，逐文件单遍、条件命中即停，`BenchmarkCheck` 度量），并在唯一测试 Registry 登记静态用例 `ADR-001`（三档全跑、Required）：声明 `PrimitiveReview: required` 的 ADR 必含 `## §12 Checklist 自评` 节，缺失即门禁红并指明具体文件；只查存在性，质量判断留给人（不做 theater）。0003/0004/0005/0006 已标注该头；历史 ADR 无头则忽略，可 `n/a` 显式豁免。守卫 `TestRegistryHasPrimitiveChecklistGate`；GLOBAL_TEST_CASES 补登记 RC-001/RC-002/ADR-001；todolist 0001 转 Done。 / Lands the ADR checklist gate: the adrreview primitive plus registry case ADR-001 enforce that new-primitive ADRs carry the §12 self-review section (existence only), with opt-in headers, a regression guard, and test-case docs updated.

- **feat(repohealth)**: `doctor --all` 增加 `doctor.provisioned`——复用 `repoinit.Status` 读 `.git/config` 的 `aicoding.*` 标记，零扫描判断仓库是否已 `provision`；未初始化报 warning 并给出修复命令，属每-clone 环境状态不失败 doctor。这是"provision 写标记、后续命令用标记快速判断"闭环的第一个消费者。 / doctor --all gains doctor.provisioned: an instant zero-scan check of the aicoding.* git-config markers, warning with the fix command when the clone was never provisioned.

- **feat(provision)**: 新增 `aicoding provision` 与 `internal/repoinit`（ADR 0005）——对标 `git init`：确保 git 仓库、接线 `core.hooksPath=.githooks`、把 AI-coding 标记写进 **git 自己的 `.git/config`（`aicoding.*` 命名空间，本地/per-clone/不提交）**、确保 `.aicoding` 根；幂等。后续命令可用 `git config --get aicoding.*`（`repoinit.Status`）瞬时判断是否已初始化、零工作树扫描。命令名用 `provision` 而非 `init`（`init` 是 git porcelain 保留动词，被 Git-reuse-boundary 禁止；内部仍经 gitx 跑 `git init`，如 `fresh-clone` 内部跑 `git clone`）；`repoinit` 加入 `gitProcessBoundary.allowedImporters`；组合 gitx+platform，不建二进制（`bootstrap` 的职责），内核零改动。 / Adds `aicoding provision` and internal/repoinit: a git-native local environment setup that stores AI-coding markers in .git/config's aicoding.* namespace for fast later state checks, composed from existing primitives with zero kernel change.

- **feat(cli)**: `bootstrap` 输出在检测到仓库 `.githooks` 未接线时提示接线命令（fresh clone 引导）——在 workflow 层（`runBootstrap`）组合复用 `repohealth.HooksWired` Primitive（`bootstrap` 包本身不是 git 调用方，按边界不直接调 git），未接线加 warning、接线后自动静默；warning 不影响 `bootstrap` 成功。 / bootstrap now nudges a fresh clone to wire .githooks when core.hooksPath is unset, composed at the CLI layer by reusing the HooksWired primitive; self-silences once wired.

- **feat(repohealth)**: `doctor --all` 增加 `doctor.hooks-wired`——用 git 自带的 `core.hooksPath` 检测仓库 `.githooks` 是否真的激活（此前仅 `verify.hooks` 检查文件存在，`core.hooksPath` 未设时 hook 静默不触发、commit 门禁被绕过而无人察觉）。属每-clone 环境状态，报 warning（CI/fresh clone 可不接线；kit 安装会接线）。利用 git 机制而非重造 hook 发现逻辑；repohealth 是 git-process-boundary 允许的 gitx 调用方。 / Adds a git-native doctor.hooks-wired check that detects whether core.hooksPath actually activates the repo .githooks (warning-level), closing the silent "hooks exist but never fire" gap.

- **docs(plan)**: 记录 PowerShell 专项脚本收敛计划（todolist 0002，Planned）——识别两处可收敛结构：每 kit 的 status/test/verify 三件套（并行外围节点 → 收进 Go 单一测试引擎的 leaf gate）与 1192 行的万能 `aicoding-skill.ps1`（拆分 + helper 上移到 lib 模块去重）；分阶段、逐脚本遵守 `POWERSHELL_BOUNDARY` 第 45 条"单独计划+验证"，**明确排除 ai-debug-repair-kit（jtag/ccsdebug/DSS/XDS）安全链**。内核评估结论：已在收敛下限，进一步合并即 God Core（拒绝），故不动内核。 / Records the PowerShell specialty convergence plan (excluding the jtag/ccsdebug safety toolchain) and the assessment that the kernel is already at its convergence floor and must not be over-merged.

- **feat(governance)**: 按 Graph First 补齐新领域节点的强制边——将 `internal/repocontext` 域按 `kit`/`mcpcontrol` 同构接入 `config/dependency-governance.json` 的 `goPackageBoundaries`（领域互相隔离、不向上依赖 cli/lifecycle/repohealth/testengine；原语层 registry/runner/report 与 gitx 也不得反向依赖它），并把 `internal/todolist` 纳入 gitx 零-internal-依赖枚举。此前两个新节点加入 Graph 后其边未被机器强制（可被误改成 `repocontext → lifecycle` 的环而无人拦）；现 `governance dependencies` 会明确拒绝此类越界（已用注入-验证-回滚证明）。 / Wires the repocontext domain's edges into enforced package boundaries (mirroring kit/mcpcontrol) so the new graph nodes' structure is machine-guaranteed, not accidental.

- **docs(architecture)**: 新增 `docs/architecture/GRAPH_FIRST.md`——把 Graph First / 网状思维固化为设计法最上层：设计顺序（Graph→Primitive→Workflow→Implementation）、AiCoding 的真实节点/边地图（读自强制的 `goPackageBoundaries`）、中心节点冻结理由、Network Thinking 七步与收敛 Checklist，并向下交叉引用 PRIMITIVE_CONSTITUTION / 核心架构 / 扩展契约 / 依赖治理而不重复；登记进架构手册 §8。含两个 worked 例子（补齐缺失边的正例、不做过早收敛的克制例）。 / Adds the Graph First design law with AiCoding's real node/edge map read from the enforced boundaries, positioned atop the existing constitution docs.

- **docs(plan)**: 批准 `loop-engineering-backlog` Plan Mode，绑定 owner 已决策的 TODO 0022/0014、0024/0023/0025、0017/0018、0021/0020/0002 与 0019 仅准备边界，并声明 Full/Release 门禁。 / Approves the scoped Plan Mode contract for the remaining loop-engineering backlog and its Full/Release gates.

## [1.1.0] - 2026-07-19

- **feat(todolist)**: 新增 `todolist` Primitive 与 `docs/todolist/` 待实现工作清单（ADR 0004）——`internal/todolist.List` 只读 `docs/todolist/*.md` 头部、汇报每项 Planned/In-Progress/Done 状态与汇总，零仓库扫描、确定性、可独立测试与 `BenchmarkList`；CLI `aicoding todolist --json` 只读暴露。首个待办 `0001` 放入"测试引擎登记新-Primitive-ADR-必含-§12-自评门禁"的完整实现计划（Status: Planned，后续实现后转 Done 绿灯）。按宪法 dogfood：本 Primitive 自带 §12 自评。 / Adds the todolist primitive and docs/todolist/ queue: a single-responsibility, zero-scan reader of planned work items with a CLI surface; seeds item 0001 with the test-engine ADR-checklist-gate plan.

- **docs(architecture)**: 将 Primitive 宪法（Architecture Constitution）固化为仓库权威文档 `docs/architecture/PRIMITIVE_CONSTITUTION.md`——12 条设计约束（Primitive First / 单一职责 / Execution Cost First / Fast Path First / Do One Thing Well / 最小输入输出 / 确定性 / 接口稳定 / Composition First / 可独立测试 / 可观测 + 评审 Checklist）+ 每条挂接到仓库既有机制（`adapters[].elapsedMs`、digest 恒等、冻结面等），与既有契约文档交叉引用而不重复；约定每个新 Primitive/新领域 ADR 必须含"§12 Checklist 自评"。同步在 ADR 0003 补上 repo-context 的逐项自评作为范式，并登记进架构手册 §8 文档地图。 / Lands the Primitive Constitution as a canonical doc (12 design constraints + review checklist), wires each to a concrete repo mechanism, and adds a worked §12 self-review to ADR 0003 as the template.

- **feat(lifecycle)**: 让每个领域 Primitive 的执行成本可观测（Execution Cost First / Observable）——`lifecycle ... --json` 的每个 `adapters[]` 现在带回 `elapsedMs`（runner 早已测量、此前被丢弃）。至此成本三层可见：命令级 `report.elapsedMs` → 领域 Primitive 级 `adapters[].elapsedMs` → 热点级 `Benchmark*`；`kit`/`mcp`/`runtime-skill`/`repo-context` 一致受益。耗时只进非确定性信封、不进 deterministic 领域 payload，相同输入的 `data` 仍完全一致。 / Makes each domain primitive's execution cost observable: lifecycle adapter results now carry the per-adapter elapsedMs the runner already measured, without touching the deterministic payload.

- **docs(architecture)**: 在 ADR 0003 记录 repo-context 的执行成本档案（实测 `Scan` ~2ms/全仓、`reconcile` 收敛态 ~0.27ms）与"先测量后决定"的取舍——`Scan` 已足够快，故 `Sync` 采用"全仓扫描 + 增量写"而不引入 facts 缓存（省 2ms 不值持久化+失效复杂度），增量只做在写层；后续加缓存须先出示瓶颈证据。 / Records the measured execution-cost profile and the evidence-based decision to keep a simple full scan (no facts cache) since it is already cheaper than git status.

- **perf(repo-context)**: 按架构宪法（单一职责 / Performance First / 避免全仓扫描）把 `doctor` 收敛为纯完整性检查、`verify` 收敛为纯结构检查，两者**不再扫描仓库**——新鲜度对账归 `status` 单一职责 + post-commit hook 自愈。`doctor --all`/`verify --profile` 是高频门禁，此前为一个由 hook 自愈的瞬时 drift 各付一次全仓 `WalkDir`；现聚合门禁对 repo-context 零扫描，只在真实完整性破坏（owned 文件缺失/被篡改）时 error。新增 `BenchmarkScan`/`BenchmarkReconcileNoOp` 使核心 Primitive 成本可独立度量，及守卫 `TestRepoContextDoctorAndVerifyDoNotScanWhenNotInstalled`。 / Narrows doctor to integrity-only and verify to structure-only so neither scans the repository (freshness is Status's sole responsibility, auto-healed by the post-commit hook); adds benchmarks and a no-scan regression guard.

- **perf(repo-context)**: 消除 repo-context 每个 lifecycle 动作的重复全仓扫描——adapter 不再先 `FactsDigest`（扫一次）再调动作（又扫一次），改为动作自身扫描并在 Report 带回 `factsDigest`、adapter 复用其作 InputDigest；`uninstall` 从"多扫一次无关事实"降为**只读 manifest、零扫描**。每个动作至多扫描一次，遵循「Do One Thing Well」单一职责与确定性。移除因此不再使用的投机导出 `repocontext.FactsDigest`；新增回归守卫 `TestRepoContextUninstallReadsManifestWithoutScanning`。 / Removes the redundant per-action repo scan (double-scan in the adapter) so each action scans at most once and uninstall scans zero, honoring single-responsibility and determinism; drops the now-unused FactsDigest export.

- **docs(architecture)**: 将 ADR 0003 从叙述式改写为具体的架构指导文档——新增"与设计哲学对齐"的 Primitive 复用/新增对照表、包与文件地图、`Facts`/`Manifest` 数据结构与 JSON 示例、动作语义表、owned-asset 三条铁律、门禁严重级矩阵、"如何扩展（加一门语言=一行）/如何删除（可删清单）"配方，使开发者与后续贡献者一目了然；并显式留下"若再出现第二个生成文本域应把 reconcile 抽为共享 Primitive"的路标。 / Rewrites ADR 0003 into a concrete engineering guide (primitive-composition table, data shapes, action-semantics and gate-severity tables, extend/delete recipes).

- **refactor(repo-context)**: 移除未被任何调用方使用的投机导出 `repocontext.Snapshot`（与 `Scan`/`FactsDigest` 重复），遵循 YAGNI 收敛领域 API 表面。 / Removes the unused speculative `repocontext.Snapshot` export (duplicated Scan/FactsDigest).

- **feat(repo-context)**: 把 repo-context 新鲜度与完整性挂入官方门禁（ADR 0003 阶段 4）——聚合 `doctor --all` 增加 `doctor.repo-context`、`verify --profile` 增加 `verify.repo-context`（经 lifecycle 适配器调用，与 kit/runtime-skill 同构），唯一测试 Registry 登记 `RC-001`（结构验证）与 `RC-002`（生成计划）leaf gate；对账语义：owned 文件缺失或被篡改报 error 会失败门禁，仅新鲜度漂移报 warning（由 post-commit hook 自愈），未安装时全部空操作，fresh clone/CI 不受影响。至此 repo-context 领域阶段 0–4 全部落地，内核六模块零改动。 / Wires repo-context freshness and integrity into the aggregate doctor/verify gates and the test registry (RC-001/RC-002): integrity breaks fail, drift only warns, uninstalled repos are a no-op; ADR 0003 stages 0-4 complete with zero kernel changes.

- **feat(repo-context)**: 落地 repo-context 提交后增量同步（ADR 0003 阶段 3）——新增 `hook post-commit`（由 `.githooks/post-commit` 触发）读取 HEAD 变更文件、映射受影响顶层域，并把生成写入收敛为**只写内容真正变化的文件**（install/update/sync 共用 `reconcile`），未受影响的域字节不变、mtime 不动；未安装 repo-context 时静默空操作。`sync` 作为 `update` 的内部增量步骤实现，不新增动词；新增 `gitx.CommitFiles` 读取单次提交变更。 / Adds post-commit incremental sync for repo-context (ADR 0003 stage 3): a post-commit hook reconciles only the files whose content actually changed, leaving unaffected domains byte-identical, implemented as update's internal step without a new verb.

- **feat(repo-context)**: 落地 repo-context 新领域 adapter（ADR 0003 阶段 1–2）——`internal/repocontext` 确定性扫描器把仓库事实（名称、语言构成、工具链、顶层域）规范化为稳定 digest 快照（复用 `internal/registry`），并生成受管的小粒度 scoped context 文件到 `.aicoding/repo-context/`；经 `lifecycle --scope repo-context` 复用 install/update/uninstall/status/doctor/verify 六动作，manifest + 内容 digest 保证只删自己生成的文件、对账新鲜度、发现篡改，用户手写内容永不被覆盖；内核六模块零修改（catalog 增一个 descriptor）。 / Lands the repo-context domain adapter (ADR 0003 stages 1-2): a deterministic Go scanner producing a stable facts snapshot and generating managed scoped-context files under lifecycle's eight verbs, with owned-asset digest discipline and zero kernel changes.

- **docs(plan)**: 起草 repo-context 新领域立项 ADR 0003（descriptor 草案 + 三条件论证 + 六步准入应答 + 阶段验收），并把生态对照项目清单与"四象限×可沉淀知识资产"映射沉淀进 00/07 架构篇（含预留出口表新增 Skill 自进化与会话记忆采集两项）。 / Drafts ADR 0003 proposing the repo-context domain adapter and sediments the verified ecosystem reference list plus the quadrant knowledge-asset mapping into the architecture series.

- **docs(architecture)**: 新增 00–07 编号平台架构系列——八层系统总图与层职责、Context/Skill/Workflow/Governance 体系、扩展规范与四象限演进路线；内核命令面以直白功能清单固化为地基，repo-context（参照 `aspenkit/aspens` 与 `Bollwerkio/werkstatt`，均 MIT）列为分阶段扩展主线。 / Adds the numbered platform architecture series 00-07 covering the layered system view, context/skill/workflow/governance architecture, the extension SDK, and the quadrant-based roadmap that freezes the concrete core-command baseline and stages the repo-context capability plan.

- **feat(skills)**: 将经三重门禁验证（`aicoding-skill.ps1 verify`、`quick_validate`、`skill_gate`）与架构审计（八动词编排、命令真实性实测、分域 rollback、获取/激活分离）的用户 Skill `aicoding-upgrade-train`（升级列车）与 `aicoding-environment-rebuild`（环境重建）从 Draft 安装进 RepoLocal（`.agents/skills/`），进入版本管理并可被 agent 发现；adopt 进 Kit 留待真实试用反馈。 / Installs the gate-verified and architecture-audited user skills aicoding-upgrade-train and aicoding-environment-rebuild from draft into the version-controlled repo-local runtime path; Kit adoption is deferred pending real usage.

- **docs(architecture)**: 废弃从未进入运行时且已不可恢复的 `aicoding-external-integration` 草稿，修正架构手册 §7.3 与冻结边界文档 §3.2 的两处悬空引用，改指现存 RepoLocal 工作流 Skill 与既有获取侧四步流程；不改动任何契约条款。 / Deprecates the never-activated, unrecoverable external-integration draft and repairs the two dangling documentation references without touching any frozen contract clause.

- **docs(architecture)**: PowerShell 专项命令面声明停止增长——不新增专项脚本、不新增保留类别，新能力一律进入 Go 控制面（verify-codex-kit 退役先例的一般化）。 / Declares the PowerShell specialty command surface frozen: no new specialty scripts or categories; new capabilities land in the Go control plane.

- **docs(architecture)**: 记录契约冻结与获取/激活边界的独立 Phase 0–5 验收证据，将架构文档状态收敛为 `Accepted and Frozen`，并将实施计划标记为已批准。 / Records the independent Phase 0–5 acceptance evidence for the contract-freeze and acquisition/activation boundary, freezes the accepted architecture contract, and marks the implementation plan approved.

- **feat(governance)**: 新增契约冻结与获取/激活分离边界，通过 `activation manifests URL-free` 和 `cloneable sources registry` 两条依赖治理检查阻断激活 manifest URL 与越界可克隆源。 / Adds the contract-freeze and acquisition/activation boundary with two dependency gates for activation URLs and cloneable-source ownership.

- **fix(testengine)**: 在执行与写报告前拒绝无效 UTF-8 或含 `U+FFFD` 的 Registry `title`，并以 JSON 往返回归锁定“仓库根目录识别”“Go 版本”等中文标题，防止不可读文本进入所有测试报告消费者。 / Rejects unreadable registry titles before execution and locks Chinese title preservation through the JSON report contract.

- **docs(maintenance)**: 完成 `verify-codex-kit.ps1` 退役 Phase 1，将 `AGENTS.md`、`CodingKit/README.md` 与仓库内 Agent Patch Kit 的活跃门禁引用迁移到正式 `test --profile Full --json` 入口；只读 Codex-Skills 子模块中的旧引用保留为上游升级事项。 / Completes retirement Phase 1 by migrating repository-owned gate references to the canonical Full profile while leaving read-only submodule references for an upstream upgrade.

- **fix(specialty)**: `tools/specialty/verify-codex-kit.ps1` 从 v1.0.0 已移除的 `full` 兼容命令改为正式 `test --profile Full --json` 入口，并按 JSON `ok`/`errorKind` 契约判读退出码（ok→0、usage→2、其余→1）；按 PowerShell 边界"单独计划和验证"规则新增 [退役计划](docs/decisions/verify-codex-kit-retirement/RETIREMENT_PLAN.md)，并修正 KIT_LIFECYCLE_TEST_PROFILES 中该脚本仍是 Smoke 默认门禁的过时描述。 / Repairs the broken wrapper onto the canonical Full test entry with JSON-contract exit codes, adds the boundary-mandated retirement plan instead of deleting, and corrects stale profile-policy claims.

## [1.0.0] - 2026-07-18

- **refactor(cli)**: 移除已到期的 `smoke`、`ci`、`full`、位置参数 test、`kit lifecycle`、MCP lifecycle 动词与 `status --all` 兼容路由；正式测试统一使用 `test --profile`，lifecycle 调用必须显式声明 `--scope`。 / Removes the expired compatibility routes and requires canonical test profiles plus explicit lifecycle scopes.

- **docs(architecture)**: 将 Git MOC、12 个索引和 Orthogonal Architecture Design Kit 落为“snapshot 事实、plan 意图、runner 调度、adapter 翻译、report 证据、state 领域所有”的正交深模块架构；固化仓库 lifecycle 与 Agent CLI/JSON 边界、Skill/MCP 生命周期、局部测试半径、C/native 采用条件及闭环后的架构冻结规则，删除 speculative capability graph/global journal 无限迁移表。
- **feat(core)**: 将 runner plan 提升为可验证、不可变选择、可 snapshot/digest 的 `ExecutionPlan`；增加通用 Registry Snapshot + Digest 并迁移 Kit/MCP loader；建立 Typed Command Catalog 统一 CLI handler routing、alias、namespace contract 与全局 help；`aicoding version` 改从构建或 manifest 元数据读取，不再硬编码实现代际标签。
- **feat(catalog)**: 增加通用内容树 `CatalogSnapshot`，将规范化 registry digest 与有序 referenced manifest digest 组合；Kit/MCP catalog 在单次命令中只解析 manifest 一次，并让 list、plan/apply、status、doctor、verify 消费 detached snapshot values。
- **refactor(lifecycle)**: 用静态 Adapter Catalog 替换 Kit/MCP/runtime Skill scope switch，明确 input kind、state owner、entrypoint 与 read/write effect；lifecycle 将 adapter selection 转为 `ExecutionPlan` 串行执行，成为第二个真实消费者，同时保留各领域独立 state/rollback 语义。
- **feat(evidence)**: CLI report 增加可选 `inputDigest`/`planDigest`，lifecycle report 增加 adapter `catalogDigest`、`planDigest` 和每领域 `inputDigest`；MCP inventory 保留 `registryDigest` 并增加包含 referenced manifests 的 `catalogDigest`。
- **feat(governance)**: 在现有 dependency gate 增加 production Go package boundary 检查，机器阻断 snapshot/runner/report 反向依赖领域、Kit/MCP 互相依赖及领域反向依赖 CLI/repohealth/testengine，使正交模块和局部测试边界可执行。
- **feat(git-boundary)**: 固化 Git 事实层复用边界，将生产 Git 进程统一收编到零 internal 依赖的 `internal/gitx` 薄封装，并以进程所有权、importer 白名单和 CLI porcelain 动词禁用三条门禁阻断重复实现 Git 能力。
- **docs(architecture)**: 记录 Git 复用边界 Phase 0–5 独立验收证据并将契约冻结，同时补全 Agent 知识面的进入点、生命周期与新功能知识检查。
- **feat(mcp)**: 将 MIT 许可的 PowerPoint COM MCP 源码收养为仓库私有维护的 `ppt-mcp` canonical component，补齐 provenance、隔离依赖、doctor、Smoke/Full/Release 与受管 lifecycle 登记，不保留上游 VCS 或自动更新关系。
- **fix(validation)**: 将仓库级 Markdown link audit 限定为 AiCoding 所有内容，由各自源仓库验证只读 Skill 与外部 fixture submodule；同时跟踪声明的 examples/platforms 稳定根，消除 fresh worktree 的虚假链接与缺失资产 warning。
- **fix(identity)**: 将 Fast Path cache 从 versioned 实现路径迁移到稳定的 `.aicoding/cache/fast-path` identity；旧 cache 仅为可删除临时数据，不再参与当前 status/clean。
- **docs(architecture)**: checkpoint CLI/MCP control-plane 与 Extension Adapter 草稿，作为本轮 Git 原理学习和有限架构闭环的可追溯输入；草稿状态不代表最终 Accepted 契约。

## [0.10.0] - 2026-07-17

- **docs(validation)**: 刷新产品收敛后的 Smoke/Full/Release、Kit、Skill、MCP、DocSync、Git Hook、Governance、Dependency 与 Markdown link 最终验收记录。
- **fix(test)**: Full/Release 的 rollback 用例改为只读 `lifecycle rollback --help` 契约检查，禁止测试 profile 在存在 snapshot 时意外应用仓库状态。
- **docs(control-plane)**: README 三件套、COMMANDS、Architecture、Maintenance、AGENTS、Taskfile 与测试文档统一指向 lifecycle/doctor/verify/test/release 正式入口；旧 CLI 只保留在一个版本兼容表或历史决策中，并扩展 DocSync 对 Go CLI、test engine、Taskfile、CI 与 report schema 的语义绑定。
- **feat(verify)**: 新增带总超时的正式 `doctor --all` 与 `verify --profile Smoke|Full|Release` 产品边界；doctor 将未安装的 worktree-local MCP 作为可操作 warning，verify 只运行确定性静态/结构检查，不递归调用 test engine 或启动 Release 可见工具；未知 JSON 命令保持 stdout-only、`errorKind=usage` 和退出码 `2`。
- **feat(report)**: 为 `report.Result` 增加兼容的 `errorKind`/validation error 契约，为 `StandardReport`/共享 check 增加 schemaVersion、PASS_WITH_WARNINGS 与统一汇总，并发布 `config/schemas/cli-report.schema.json`。
- **refactor(cli)**: 正式 `lifecycle` 命名空间新增 `kit|mcp|runtime-skill|all` scope 与 status/doctor/verify，旧 `kit lifecycle` 和 MCP lifecycle 动词路由到同一 adapter 并输出 `CLI_DEPRECATED`；兼容期内未指定 scope 的 `--all` 保持 Kit 语义。
- **refactor(lifecycle)**: 新增唯一 `internal/lifecycle` 静态编排层，将 Kit、MCP 与 runtime Skill 的 plan/apply/status/doctor/verify 接入同一报告；runtime Skill install/update 必须显式指定 profile，并能从 Git common repository root 安全解析 worktree 外的 Codex-Skills source。
- **refactor(test)**: 兼容 `smoke`、`ci`、`full` 与 `release gate` 直接映射到唯一 `test --profile` 引擎，删除 CLI aggregate plan 和测试注册表中的 `FULL-001`/`REL-001` 自调用；fresh-clone 改为 leaf probe，CI/Taskfile 直接使用正式 profile，消除 Full→Full、Release→Release 与 CI→Smoke 聚合链。
- **refactor(test)**: 将 global tester 的 Config/Profile/Registry/Timeout/Result/Summary/Report/ExitCode 内聚到唯一 `internal/testengine`，正式 CLI 改为进程内调用并复用同一报告存储；`tools/aicoding-global-tester` 退化为兼容薄壳，不再拥有测试实现。
- **feat(cli)**: 新增可测试的 CLI 执行契约，统一全局/命令帮助、参数错误退出码 `2`、执行失败退出码 `1`、严格 JSON stdout 和文本 warning；正式支持 `test --profile Smoke|Full|Release`，旧 `smoke`、`ci`、`full` 与位置参数测试入口输出 `CLI_DEPRECATED`。
- **docs(plan)**: 选择兼容优先的产品闭环收敛路线，定义唯一 CLI/Test/Report/Lifecycle/Release 权威面、一个版本的 `CLI_DEPRECATED` 兼容边界及分阶段验证/回滚计划；selects the compatibility-first product convergence plan and phased gates.

## [0.9.1] - 2026-07-16

- **fix(test)**: FOC no-compile 报告不再版本化墙钟耗时和本机 Python 绝对路径，改为记录确定性迭代数/checksum，并统一生成文件末尾换行；removes machine-dependent timing/path drift from versioned FOC validation reports.
- **fix(cstyle)**: 仓库级 C 文件头模板删除 `@version`/`version` 变量，并由模板 validator 阻断源码头重新暴露资产版本；keeps reusable C source headers version-opaque.
- **fix(plugin-lifecycle)**：`lifecycle install|update` 现在比较源码包与 installed cache 的 `BUILDINFO.json`，仅通过 Codex 官方 `plugin remove/add` 刷新漂移包，并在 CLI 不可用、插件禁用或刷新后仍漂移时阻止写入虚假的 install state；refreshes stale plugin caches through the supported Codex plugin lifecycle instead of editing cache files.
- **fix(skill-runtime)**：runtime audit 改为直接枚举两个 user Skill root 的 junction，默认只核验 AiCoding active cache，并校验精确 profile、source target 与 package digest；profile 切换可显式备份 unmanaged/mismatched 注册路径后统一到 `.agents\skills`，同时生成 rollback manifest。 / Makes Windows junction discovery, profile matching, migration and rollback evidence deterministic.
- **build(codex-kit)**：推进 `CodingKit/agents/skills` gitlink 到已验证的 deterministic plugin metadata 修复提交。 / Advances the released Skill dependency used by plugin drift comparison.

## [0.9.0] - 2026-07-16

- **feat(governance)**: 新增仓库级依赖方向与稳定身份门禁，统一约束 Kit、Skill、MCP、模块命名、registry binding、下层平台无感、MCP/Skill 职责和资产版本不可观察；adds an executable higher-to-lower dependency contract.
- **refactor(visio-runtime)**: 将 Visio leaf Python/environment 配置改由 MCP component manifest 注入，package/module/service/schema/example/test 保持平台无感；moves platform binding out of the reusable capability.
- **refactor(control)**: FOC/PID 的 CMake target、Simulink model、header guard 和源码注释移除 `aicoding`/版本身份，并删除 `PID_VERSION_*` 代码宏；keeps common controllers reusable and version-opaque.
- **refactor(cstyle)**: C UserStyle Kit 源码头不再承载资产 `@version`，版本仅由 manifest、资产文档、CHANGELOG 与 Tag/Release 权威面管理；removes release identity from generated and example source headers.
- **docs(readme)**: README 版本仅通过三语一致 badge 展示；Go、PowerShell、Python 与 clang-format 绑定准确上游版本页，本地 C UserStyle Kit badge 绑定权威本地说明并与 manifest 校验。 / Makes version badges authority-bound and machine-checked.
- **feat(mcp)**: 新增一等 MCP registry 与 `aicoding mcp` Go 控制面，统一 inventory、status、doctor、Smoke/Full/Release、受管安装更新卸载及当前 Codex MCP 的只读兼容性回归。 / Adds a first-class MCP registry and Go lifecycle/compatibility control plane.
- **feat(visio)**: 集成平台无感的通用 `visio-mcp` capability，并将已发布的 standalone `visio-diagram` Skill 登记到 full runtime profile；MCP 仅提供 tools 和 Diagram IR resource，不注册 workflow prompts。 / Integrates the reusable Visio capability and binds the released standalone workflow through the full runtime profile.
- **fix(visio-layout)**: 默认统一矩形框宽高，增加同层中心、主行/主列与层间距对齐检测和有限 repair，并覆盖 VSDX/PNG/SVG/PDF 导出质量。 / Makes diagram sizing and alignment consistent across editable and exported artifacts.
- **fix(visio-connectors)**: Diagram IR 增加确定性侧边端口、多端口归一化位置和正交/直线路由；真实 Visio 回归验证端点误差、双端 glue、路径穿框和路由样式。 / Adds deterministic side and port-lane geometry with live connector regression.
- **fix(visio-text)**: 连接线标签改用独立坐标并强制离线放置；结构与实际路径检查阻断文字覆盖连接线、框线或其他文字。 / Prevents connector labels from sitting on lines and adds coordinate-based collision gates.
- **fix(visio-text)**: 连接线文字新增相对位置锚点与有界漂移，节点新增上下/左右外部标题绑定；无法在中点附近满足净空时阻断而不是将文字推离所属框线。 / Adds bounded connector-label anchors and shape-bound external captions.
- **fix(visio-typography)**: 节点、外部标题和连接线文字同时设置 profile 请求的 Latin/Asian 字体，并以 80% 文本块安全区（菱形 70%）进行真实 COM 检查。 / Enforces requested Latin/Asian fonts and measured text-block safe-area ratios.
- **feat(visio-style)**: 新增精简可替换 JSON style profile，仅控制字体组、默认字号、80% 文字安全区、共享线宽和圆角；默认恢复宋体 10 pt、0.75 pt 黑线和 0.12 in 小圆角，并支持真实 COM 字体/线宽/圆角回归。 / Adds a restrained JSON style profile that preserves the compact visual baseline and verifies fonts, line weights, and corner radius in live Visio.
- **feat(visio-contract)**: 新增 renderer-effective Diagram IR 字段资源，Skill 回归只把真实影响布局、文字或拓扑且产生 PNG 变化的迭代视为有效改进。 / Exposes renderer-effective fields and rejects metadata-only visual claims.
- **fix(visio-sizing)**: 节点文字块显式水平/垂直居中，`sizeClass` 约束同角色框体尺寸，并以统一 80% 内容安全区和显式架构理由限制放大。 / Standardizes centered text, role-based size families, and one bounded 80% content envelope.
- **fix(visio-sizing)**: 尺寸门禁改为按宽高分别计算文字、同侧端口密度和容器成员包围盒；同轴节点能安全共享的维度必须一致，`sizeReason=multiport` 不再绕过过大检测。 / Makes each box dimension measurable and bounded.
- **fix(visio-arrows)**: 固定箭头样式、尺寸与线宽，检查 connector 首尾外向性、终端净空和箭头包围盒，阻断箭头或线尾穿入节点。 / Prevents arrowheads and tails from entering node boundaries.
- **fix(visio-compactness)**: 增加紧凑布局的页面利用率、同轴框间距、总线长和折点指标，并将工程回归样例收敛到语义主链、前馈带和反馈带。 / Adds compactness gates and a converged engineering layout.
- **fix(visio-spacing)**: 同一主轴、同一尺寸族的连续节点改用页面绝对边界计算框间距，结构规划和真实 Visio 页面均阻断超过 `0.03 in` 的组内间距差。 / Enforces equal absolute frame gaps for comparable same-axis peers.
- **test(visio)**: 新增脱敏双环执行器控制框图，以主链、前馈、反馈和多端口车道模拟复杂工程样例，并纳入真实 Visio Release 回归。 / Adds a de-identified engineering control simulation to the Release profile.
- **test(visio)**: Release 输出补齐 `quality.json` 与 `inspection.json`，真实 COM 回归同时验证箭头几何、文字居中、绝对端口和无孤立 `VISIO.EXE`。 / Persists machine-readable live regression evidence.
- **fix(mcp-lifecycle)**: fresh install 显式安装 component package；uninstall 先原子暂存受管 `.venv`，活跃进程锁定时不会先删 Codex 配置，避免半卸载状态。 / Makes fresh installs runnable and prevents partial MCP uninstalls.
- **feat(governance)**: 将 Issue 创建、分类、状态流转、重开和关闭证据纳入 AiCoding 仓库级 Git governance policy，新增结构化 Issue Forms、label 同步/归一化 workflow 和 Go governance lint；adds managed repository Issue lifecycle governance without adding or modifying a runtime skill.
- **feat(report)**: 新增 `codex usage parse|run` Go CLI 与可复用 `internal/report/tokenusage` 子模块，统一解析 App Server 和 `codex exec --json` Token 事件；adds a reusable Codex Token report path.
- **fix(report)**: 按官方 App Server schema 确定性区分累计 `total` 与上下文 `last`，并支持 `cacheWriteInputTokens`，避免随机选择快照和上下文比例超过 100%；separates cumulative and context usage deterministically.
- **feat(external-skill)**: 支持 `AiCoding -> Codex-Skills -> GitHub Skill` 嵌套 submodule 链，并通过 `standaloneSkillRegistry.sourcePaths` 将 `drawio-skill` 映射到上游真实 Skill 子目录；supports URL-bound external standalone Skills without copied source.
- **build(governance)**: 规定后续所有 GitHub 来源 Skill 必须由 Codex-Skills 声明外部子模块并锁定 gitlink，AiCoding 仅维护运行时名称到 Skill 子路径的映射；standardizes chained URL binding for future GitHub Skills.
- **feat(external-skill)**: runtime profile 支持按注册名称安全删除目标完全匹配的 standalone junction；外部 Skill 更新采用最新稳定 SemVer tag，仓库移除同步清理 URL binding 和 gitlink。 / Adds ownership-checked unlink and stable-tag lifecycle rules.

## [0.8.0] - 2026-07-15

- **feat(cstyle)**: 将 C UserStyle Kit 1.2.0 作为 `CodingKit/tools` 自包含 Go module 纳入平台，保留唯一 `skill c99-standard-c` 用户入口，并新增 `fast`/`full` 结构化验证。 / Integrates C UserStyle Kit 1.2.0 through the existing C99 Skill route with structured fast/full verification.

- **test(governance)**: 将真实 C Kit 快速验证加入 Kit registry、Taskfile、全局 Smoke/Full/Release 测试和源码事实检查，同时保持 skills submodule、插件与缓存不变。 / Adds C Kit verification to repository governance without modifying the skills submodule or plugin runtime.

- **fix(pwsh)**: 修复专项脚本从 `tools/specialty` 定位仓库根的旧路径错误，使 Codex Kit 与 runtime Skill 审计可在当前目录架构中真实执行。 / Fixes repository-root discovery for specialty Codex Kit and runtime Skill audits.

- **docs(reference)**: 随 C Kit 发布完整 PDF、规范化 Markdown、raw 转换件、139 条规则目录、黄金 demo、高级可见样例和用户可编辑 VS Code 风格 snippets；以上参考资产按用户明确授权允许公开分发。 / Publishes the complete reference and customization assets under explicit user authorization.

## [0.7.0] - 2026-07-10

- **feat(governance)**: 新增可复用模块登记与证据门禁；以 Go CLI 接入 Skill Verify、hook、CI、DocSync 和 lifecycle，首轮仅采用可回滚的原生实现。 / Adds a reusable-module evidence gate integrated with the Go control plane.

- **ci**: 修复 Windows GitHub Actions 的相对 CLI 路径，避免 `cmd` 将 `bin/aicoding.exe` 解析为命令加参数。 / Fixes Go CLI invocation from Windows CI.

## [0.6.0] - 2026-07-10

- **refactor(layout)**: 收敛文档分类、Plan Mode 产物路径与工具路径，新增 IA 导航配置和生成的目录导航 hub。

- **feat(test)**: 新增全局测试器，并提供 `test full`、`test release` 与 `test latest` 的结构化验证和报告。

- **docs(readme)**: README 只保留平台/kit/plugin/skill 母级架构入口，具体 leaf skill 命令下沉到命令文档；补充 clang-format 17.0.2 badge 和 README 可见性规则。
- **refactor(cli)**: 默认用户入口统一为 `bin/aicoding.exe smoke|ci|full|release gate` 和 `skill c99-standard-c ...`。
- **feat(runner)**: 新增 `internal/runner` 并发 Plan，支持按任务 ID 快速新增、移除和组合只读验证任务。
- **docs**: README、命令文档、架构文档、PowerShell 边界文档、Tag policy 和 Release policy 只描述当前 main 的可观测标准。
- **chore(pwsh)**: Go 默认控制面之外只保留 PowerShell 专项质量、安全、Plan Mode、外部 skill、tag planning / overlay compatibility 和硬件/工具链边界脚本。

[Unreleased]: https://github.com/JiaxI2/AiCoding/compare/v1.4.0...HEAD
[1.4.0]: https://github.com/JiaxI2/AiCoding/compare/v1.3.0...v1.4.0
[1.3.0]: https://github.com/JiaxI2/AiCoding/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/JiaxI2/AiCoding/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/JiaxI2/AiCoding/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/JiaxI2/AiCoding/compare/v0.10.0...v1.0.0
[0.10.0]: https://github.com/JiaxI2/AiCoding/compare/v0.9.1...v0.10.0
[0.9.1]: https://github.com/JiaxI2/AiCoding/compare/v0.9.0...v0.9.1
[0.9.0]: https://github.com/JiaxI2/AiCoding/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/JiaxI2/AiCoding/compare/v0.7.0...v0.8.0
