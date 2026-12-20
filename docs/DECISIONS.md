# 决策记录

2026-12-19 按 [ADR-0137 侧栏层级](adr/0137-workspace-quiet-mode-feedback.md#侧栏层级)强调 WORKSPACE，并在分组中让会话名与元信息缩进相对于父组文字。

2026-12-19 按 [ADR-0137](adr/0137-workspace-quiet-mode-feedback.md)移除两侧顶部标题，将物理末行用于模式反馈和实际提示。

2026-12-19 按 [ADR-0136](adr/0136-workspace-compact-headers-and-divider.md)将两侧标题压成一行，使用独立底色并加强分栏，堆叠时为标题单独分配空间。

2026-12-19 按 [ADR-0135](adr/0135-workspace-heading-bands.md)统一工作区标题带底色，竖线连续覆盖正文并对齐留白边界。

2026-12-18 按 [ADR-0134](adr/0134-workspace-bottom-notices.md)把工作区临时状态与待办提示移到底部，共用一行并保留底边空隙，维持切换画面、原生末行与帮助快捷键合同。

2026-12-18 按 [ADR-0133](adr/0133-forwarded-attention-events.md)在收到已核验的终端画面时筛选人工介入记录，并撤除定时读取 HTTP 待办的旧路径。[实际验证](testing/results/2026-12-18-forwarded-attention-events.md)。

2026-12-18 按 [ADR-0132](adr/0132-session-discovery-timeout.md)实现会话发现有界并发、端口登记核对、查询退避和独立的终端连接存续判断。[实际记录](testing/results/2026-12-18-session-discovery-timeout.md)分别保留状态查询、原生视图和启动器的执行证据。

2026-12-18：按 [ADR-0130](adr/0130-powershell-51-native-completion.md)复用 Windows PowerShell 5.1 已加载且可用的预测读行器，并使 Tab 菜单降级到原生顺序补全。按 [ADR-0131](adr/0131-workspace-without-status-footer.md)移除工作区常驻底栏，快捷键查阅集中到 Help。

2026-12-18：按 [ADR-0128 补记](adr/0128-graphite-workspace.md#2026-12-18-侧栏与焦点细化)调整侧栏标题、分隔线留白和输入焦点显示。同行待办标记优先占位，快捷键和原生输入继续走原路径。

2026-12-17：按 [ADR-0129](adr/0129-resident-pet-topmost.md)在启动、恢复与前台切换时以不激活方式维持桌宠置顶，隐藏保持由用户控制。

2026-12-17：用户认可英文设计稿。按 [ADR-0128](adr/0128-graphite-workspace.md)实装工作台的石墨灰分栏、同排状态符号、快捷键底栏和窄窗布局。

2026-12-17：按 [ADR-0127](adr/0127-shell-reader-health-and-tab-fallback.md)在安装 PSReadLine 桥接前执行实际模块选项查询，Restricted 跳过替换，失败恢复原读行器。Tab 从已加载模块独立配置。

2026-12-17：用户确认 demo 实际 PSReadLine 2.0.0 且无预测选项，按 [ADR-0126](adr/0126-shell-reader-nullable-signature.md)修正固定包 ReadLine 的 Nullable[bool] 签名。保留完整失败恢复，提高旧模块环境启用补全的原生成功条件；本地签名／PTY 合同不代替 Windows 实测或 demo 更新。

2026-12-16：按用户“按照模拟修复”，接受 [ADR-0125](adr/0125-http-question-sse-fallback.md)：SSE 建连失败后仍有界 GET question 待办，来源保持降级；原身份绑定、GET 失败保留和只读合同保持，真实 CodeAgent／Windows 待验。

2026-12-16：针对 Alpha 9／DevEco Code 提问审批均漏报，按 [ADR-0124](adr/0124-deveco-terminal-form-attention.md)补独立终端表单识别，前后台共用原有界扫描／稳定观察，经列表和宠物显示推断提醒。不将 opt-in HTTP 误称默认 CLI 适配，不要求用户再次提供版本作为修复前提；源码合同验证和真实 DevEco／Windows 分列。

2026-12-16：按用户集中配置与安全迁移要求接受 [ADR-0123](adr/0123-single-file-profiles-config.md)：沿用已有 terminal-profiles.toml／schema 1，不建立第二套或重建 ID；UI／CLI 共用，离线显式按 ID 导入，版本／类型／冲突拒绝保护原文件，跨目录相对 cwd 不悄悄改变含义。

2026-12-16：用户确认 Windows 实机不可用，明确授权普通推送 main 并按正式 CI 发布已完成部分。Alpha 9 保留实机未验证及原生 + 未交付边界；不跳过既有门禁、不用替代按钮宣称完成，见[发布记录](testing/results/2026-12-16-alpha9-release.md)。

2026-12-16：用户澄清 + 指原生终端 Tab 栏已有按钮。按 [ADR-0121](adr/0121-native-host-plus-session-intent.md)撤除误加侧栏 +，更正 ADR-0115 入口；原生宿主接入未实现，P 保持现有行为。

2026-12-15：按用户明确确认接受 [ADR-0116](adr/0116-management-d-session-deletion.md)：管理 Session 行 d 复用 Delete 持久删除并撤销全部视图／Alt 引用，独立 s 只停止；组标题 d 仍移除组，原生终端按键保持。

2026-12-15：按用户明确范围接受 [ADR-0115](adr/0115-sidebar-add-session-button.md)：会话列表 + 走现有表单，成功只加入／选中 Session，后续从列表明确打开，不自动新建独立 Tab 或系统窗口。P 保留预置新 Tab 行为。

2026-12-15：按用户选择接受 [ADR-0114](adr/0114-terminal-profiles.md)，管理 P 选择可编辑预置配置，在当前工作台新建 Tab 并执行一次首条命令；配置库独立于只读作者模板，保存／删除不操作已有 Run。

2026-12-13：用户选择右键直接引用选中文字；按 [ADR-0111](adr/0111-native-selection-to-chat.md)加入当前原生输入区，不增加说明表单／聊天 composer，不额外发送 Enter；来源、输入与实际验证分开。

2026-12-13：按用户要求接受 [ADR-0110](adr/0110-ten-inactive-screen-snapshots.md)，后台末帧上限四份改十份，512 KiB 总计费与单活动连接保持；实际检查见[报告](testing/results/2026-12-13-ten-screen-cache.md)。

2026-12-13：按用户要求参考iTerm2，接受 [ADR-0109](adr/0109-view-owned-cursor-roles.md) 的视图光标角色模型，替代连接级wheelBrowsing；普通输入按最新终端帧，明确复制导航归属Tab／Session／Run，切换重连不丢失，原生与交付按[报告](testing/results/2026-12-13-cursor-lifecycle.md)记账。

2026-12-13：接受 [ADR-0108](adr/0108-scrollback-input-cursor.md)：普通历史滚轮浏览隐藏误占原输入位置的复制光标，实时页恢复本帧输入光标；显式选择／导航／搜索保留原生光标，准入失败不改临时意图。[实际报告](testing/results/2026-12-13-scroll-cursor.md)。

2026-12-13：接受 [ADR-0107](adr/0107-host-mouse-input-boundary.md)：修复主终端 SGR 鼠标拆包超时及 Windows 输入包缓冲区所有权；固定 UV 源本地补丁，不按普通文字特征过滤。实际证据见[报告](testing/results/2026-12-13-mouse-input.md)。

2026-12-13：按用户纠正接受 [ADR-0106](adr/0106-new-terminal-first-command.md)：常规新建第二字段为普通交互终端启动后执行的第一条命令；执行失败仍保留shell，原Run重连不重放，直接CLI／配置与明确恢复原快照保持。

2026-12-13：用户明确桌宠同步全部 Session：任一到期待人工优先 WAIT，全部空闲才 FREE，其余 RUN；freeze 经用户确认指 FREE。按 [ADR-0105](adr/0105-pet-session-activity-aggregation.md)替代无待办即空闲的投影，保留来源／鲜度与原点击授权。

2026-12-13：用户明确要求普通启动默认 v2 并进行 Windows 真实点击。按 [ADR-0098](adr/0098-default-v2-terminal-runtime.md) 同时切换普通协议与配套固定 runtime；[本轮结果](testing/results/2026-12-13-default-v2-windows-click.md) 的本地／原生模型通过与桌面部分失败分别保留，不等于整体接受或发布。

2026-12-03：[ADR-0094](adr/0094-bounded-update-retries-and-progress-deadlines.md)在 436ea22 诊断后采用阶段脱敏、有界 GET 状态退避及总限／无进度分离，取代下载路径的旧固定两分钟限制。安装／回退合同、发布资产与用户安装不变；仅源码修复，未发布，Windows／现场范围单列。

2026-12-01：[ADR-0083](adr/0083-preserve-explicit-document-links-and-visible-ranges.md)采用有界 OSC 8 目标保留、独立文件校验／打开与基于重绘格子的单行范围命中，替代 ADR-0052 的整行满宽拒绝。没有可靠 wrap map 时仍不拼接跨行；编辑器和文件范围保持。源码对照、RED→GREEN、本地检查与 Windows 待验分别见[实际报告](testing/results/2026-12-01-markdown-click-fix.md)。

2026-11-26：用户确认优先单实例启动与可靠窗口定位。按 [ADR-0055](adr/0055-scoped-workbench-instance-and-owned-window.md)采用 Windows 命名互斥、随 UI 存活的窗口唤起端点及首次 WT 的明确窗口标识；不新增常驻进程或任务传输。重复启动不创建第二工作台，异常释放不保留锁文件；实际执行另记。

2026-11-26：按 [ADR-0052](adr/0052-open-external-markdown-documents.md)从终端 Ctrl+单击本地 Markdown，复用 Windows 默认文件关联与原 pane 报告目录；不内嵌阅读器，默认阅读器桌面接受另验。

2026-11-26：用户明确桌宠应联动上一轮已有阻塞提示。按 [ADR-0051](adr/0051-pet-existing-blocking-reminders.md)复用现有事项和导航，不新增 Agent 接入；独立 Demo 只保留外观诊断。

2026-11-26：用户将任务列表、取消和 unknown 人工处置后置，优先 [ADR-0049](adr/0049-native-agent-decision-attention.md) 的原生 Agent 授权／选择提醒。沿用原 CLI 表单，只显示待处理并显式导航，不另建批准 UI、不代发按键；事件与 viewed 分离，旧 Run／乱序／墓碑与自动输入守卫持久化。接口见 [ATTENTION.md](ATTENTION.md)，[Windows 模拟菜单验证](testing/results/2026-11-26-native-decision-attention.md)不替代真实 Agent、桌面通知或完整 FL-020 接受。

创建日期：2026-11-20。更新日期：2026-11-22。状态分为“已确定方向”“建议默认”“待验证/待决定”。

已确定方向来自产品需求及本轮记录选型的授权；建议默认可在原型体验后调整。技术决定的完整依据移至 [ADR](adr/README.md)，当前汇总见 [TECH_STACK.md](TECH_STACK.md)，功能实现与验收见 [FEATURE_LEDGER.md](FEATURE_LEDGER.md)。决定已接受不表示软件已完成。

## 已确定方向

| 编号 | 决定 | 原因 |
| --- | --- | --- |
| D-001 | Windows 原生作为主要目标 | 核心流程不能依赖 WSL |
| D-002 | 本地 agent、普通 shell 与 CLI 通过通用启动入口接入 | ADR-0014 扩展普通终端范围，共用终端原生输入 |
| D-003 | 专用 agent 协议不是基础接入前提 | 结构化接口作为可选增强 |
| D-004 | 尽可能还原固定 Agent Deck 的界面体验 | ADR-0014：布局比例、交互、颜色、间距等逐项核对，必要差异明确记录 |
| D-005 | 支持跨会话读取与发送 | 既支持用户操作，也为 agent 主动协作提供控制入口 |
| D-006 | 项目计划放在独立公开 GitHub 仓库 | 便于持续协作与记录 |
| D-007 | 采用 Go 模块化单体与 Charm 稳定 v2 | [ADR-0001](adr/0001-architecture-and-reuse.md)、[ADR-0005](adr/0005-dependency-lifecycle-and-upgrades.md)；保持代码复用路径与受维护依赖 |
| D-008 | 选择性迁入 Agent Deck UI，参考 Agent Manager Windows 平台代码 | 首批已迁入并保留 MIT/Apache-2.0 声明；[逐文件复用范围](REUSE_MANIFEST.md)，其余按阶段验证 |
| D-009 | 以 Tab 为主要会话工作区，在 Tab 内使用原生终端输入 | ADR-0014 替代旧列表主导航与默认全屏交接；全屏 attach 可保留为显式辅助模式 |
| D-010 | Windows 默认 psmux，Unix 后续 tmux | 平台接口分离；psmux 稳定版仍须通过 M0 实测 |
| D-011 | TOML 配置、SQLite 状态与消息、有界文件日志 | [ADR-0003](adr/0003-bounded-resources-and-background-work.md)；具体库与限额待实施 |
| D-012 | M0–M2 不要求自有常驻 Host，M3 自动协作引入共享 Host | 终端后台托管与消息后台消费分开；FR-08 保留；ADR-0006 补充复用同一 Host 持续接收人工介入事件与提醒 |
| D-013 | 原 v0.1 UI 图稿不作为实现基线 | 用户认为信息过多；保留探索历史，按简约方向实施 |
| D-014 | Session/Run/View 分离，消息状态必须有对应证据 | [ADR-0004](adr/0004-cli-agents-and-session-messaging.md)；避免错投与虚假回执 |
| D-015 | 人工介入独立记录，已查看、已解决与系统通知结果分离 | [ADR-0006](adr/0006-human-attention-and-notifications.md)；可靠事件标记待批准/待回答/待检查，未知或疑似状态不升级为确定事实 |
| D-016 | 分层提醒保持简约，持续后台提醒复用共享 Host | 会话标记与统一待处理入口；全屏 attach 不插字、不抢输入，点击只定位；桌面通知、声音与完成通知默认关闭，无消费者不承诺持续监测 |

| D-017 | 显式只读 TOML 启动模板，严格 schema 并允许显式 CLI 覆盖 | [ADR-0007](adr/0007-explicit-launch-configuration.md)，M1 首个切片；完整存储仍待做 |
| D-018 | UI 样式选择全部通过设计 tokens 管理 | 用户明确要求，见 [ADR-0008](adr/0008-ui-design-tokens.md) |

## 建议默认

| 编号 | 建议 | 调整前需要明确的问题 |
| --- | --- | --- |
| P-001 | 首版面向单用户、本机工作 | 是否存在必须首发支持的远程或团队场景 |
| P-002 | Tab 与 Session/Run 生命周期分离，已由 D-014 接受 | 关闭、停止、归档各自的入口继续细化 |
| P-003 | 后台托管，退出 TUI 不结束 agent，已由 D-010/D-012 具体化 | 初期由 psmux/tmux 持有终端；后台退出、升级和故障需验证 |
| P-004 | 消息默认可排队，按可靠状态自动投递 | 未知 CLI 的显式投递入口；何时允许中断 |
| P-005 | 通用 CLI 能力与增强能力分开声明 | 真实 CLI 作为运行验收样本，可选增强能力另行定义 |
| P-006 | 初版优先项目内协作 | 全局读取/发送是否存在必要场景 |
| P-007 | 中文产品文档先行 | 是否需要同步英文文档 |

## 待验证或待决定

| 编号 | 问题 | 候选与验证依据 |
| --- | --- | --- |
| O-001 | 最终产品名称 | 暂定 Agent Session Desk；仓库名 agent-session-desk |
| O-002 | UI 来源方向已关闭，迁入范围待验证 | 首批样式、响应式布局、列表与 cellTruncate 已迁入；[复用清单](REUSE_MANIFEST.md)，新建表单及 Windows 视觉验收仍待做 |
| O-003 | 实现语言选择已关闭 | Go；见 D-007 / ADR-0001，后续改变通过新 ADR |
| O-004 | Windows 后台方向已关闭，兼容验收待做 | psmux 3.4.0 正式版；实测创建、输入、attach、resize、持久托管和重连 |
| O-005 | 最低系统版本与发布架构 | 用真实 Windows/终端/agent 组合验证后声明 |
| O-006 | 首批目标 agent | 由实际使用命令确定；不把品牌注册表作为通用接入门槛 |
| O-007 | 输出保存方向已定，具体预算待定 | 有界缓存与文件轮转；采集连续性、保留上限、清理、导出和索引待验证 |
| O-008 | 存储方向已定，库与 IPC 待定 | SQLite/TOML/文件职责已选；TOML 只读启动合同见 ADR-0007，SQLite 最小 Session/Run 驱动／事务见 ADR-0009；保存迁移、消息和 M3 Host IPC 待实施 |
| O-009 | Tab 内原生终端输入已定，技术路径与键位待验证 | ADR-0014：agent／普通终端共用原生输入；焦点与管理快捷键冲突、屏幕模型、输入和尺寸传递需验证 |
| O-010 | 许可证 | 原创部分的整体许可仍待决定；首批第三方源码已逐项保留 MIT、Apache-2.0 与 NOTICE，见[归属声明](../THIRD_PARTY_NOTICES.md) |
| O-011 | 工作目录隔离 | 初版手动选择 cwd；自动 worktree 与整合流程后置评估 |
| O-012 | 可量化性能目标 | M0 测得基线后给出会话数量、输出负载与响应目标 |
| O-013 | 人工介入事件与通知实施合同 | 方向按 ADR-0006 已接受；事件 schema/可信绑定/排序对账、提醒节流/稍后/保留、Go Windows 通知与激活路径、数字预算见测试 TBD，M2–M4 分阶段固定 |

原有 D/P/O 编号继续保留；部分问题的方向已经关闭，不删除其历史记录。未关闭的实施细节不意味着重新开放全部选型。

## 记录新决定

架构决定复制 [ADR 模板](adr/template.md)，连续编号，注明日期、状态、关联 FR、背景、取舍、验证与重新评估条件。核心选择改变时新增 ADR 并建立替代关系；同步本索引、技术选型、架构与台账。普通验收进度记入 Feature Ledger，不以新 ADR 代替运行证据。

## 2026-11-20：建立规划基线

整理产品方向、首版范围、架构候选、参考项目与阶段验收。当时没有完成 Windows 实机原型、没有选择 fork 底座、没有发布可执行软件；后续变化按日期记录。

## 2026-11-21：接受选型并建立 ADR / Feature Ledger

依据用户的简约、复用、Windows 和低内存要求，接受 Go/Charm v2、选择性 UI 复用、psmux 后台与分阶段消息 Host。官方维护状态核查没有发现整体弃用技术；参考快照使用的 Charm v1 为旧主版本，迁入目标更新为稳定 v2。精确版本和官方证据见 TECH_STACK 与 ADR-0005。

建立 ADR-0001 至 ADR-0005，以及 FL-001 至 FL-019，完整映射 FR-01 至 FR-13。原 UI 图稿标记为未采纳探索。该文档基线建立时仍没有产品实现、Windows 实机验收或性能基线，项目许可证尚未确定。

## 2026-11-21：补充人工介入提醒

用户确认将提醒方案纳入项目记录和相关测试。新增 FR-14、FL-020 与 ADR-0006，补充既有 attach、按能力状态与共享 Host 方向，不替换 ADR-0002/0003/0004。事项、已读/稍后、信号新鲜度与通知结果分别记录；通知只定位，不执行批准。当前所有新增能力仍为计划，测试为 designed/not_run；具体接口、系统集成与预算继续通过 O-013 和登记的 TBD 追踪。

## 2026-11-21：开始 M0 源码迁入

按用户“原始代码搬迁复用，开始执行”的要求落实既有 ADR，首批迁入五个派生源码文件；固定版本、完整许可及修改点见[复用清单](REUSE_MANIFEST.md)。这一切片未改变语言、UI 主版本、终端后台或后续存储方向，因此补充既有 ADR 的实施证据，没有另立替代决定。

M0 使用后端 user option 做存活终端的发现，不建立临时 JSON 文件数据库，也不声称具有 SQLite 历史。直接 argv 模式不自动选择 shell；脚本通过用户显式选择 shell 启动。根据稳定源码发现的参数改写明确拒绝，支持边界见[开发指南](M0_DEVELOPMENT.md)。`q` 只退出管理器，`stop SESSION_ID` 明确结束目标后端会话；归档、删除、复原同一 Session 等剩余语义继续待定。

### 2026-11-22：M1 配置与 UI tokens

完成显式配置启动首个切片和当前 UI 样式集中，执行记录见[实际报告](testing/results/2026-11-22-m1-config-tokens.md)。保持 M0/M1 未完成和 TBD-CONFIG 部分未决状态。

### 2026-11-22：基础 agent 接入范围澄清

用户确认通过自定义 CLI 命令直接拉起，沿用通用 executable/args/cwd/env 及 TOML 模板，不新增逐品牌适配开发阶段。补充 ADR-0004 与 FL-001，下一实现切片推进 M1 最小元数据存储；真实 CLI 验收和 Windows 门槛继续保留。

### 2026-11-22：M1 最小元数据

[ADR-0009](adr/0009-session-run-metadata.md) 固定 SQLite 驱动与最小两表事务、作用域和 history 合同。启动／停止与数据库非原子，保留后端已产生副作用时的准确身份和错误；数据库记录不成为在线证据，不自动启动 agent。实际状态见 [FL-005/011/013](FEATURE_LEDGER.md) 与[执行报告](testing/results/2026-11-22-m1-metadata.md)。

### 2026-11-22：pane 退出观测

[ADR-0010](adr/0010-pane-exit-observations.md) 固定仅记录原 pane 的退出观测，时间属于产品观测，exit_code 为 null；psmux 3.4.0 的状态码格式常量不得误作成功。SQLite v2 追加首次观测、事务性升级 v1；shell／agent／任务结果继续分离。

### 2026-11-22：上游体验、Tab 与普通终端

用户明确要求尽可能还原原项目的布局比例、交互与颜色，以 Tab 页面管理 Session，agent 借助 terminal 自身输入区，普通命令行也纳入管理。[ADR-0014](adr/0014-upstream-ui-tabs-and-general-terminals.md) 部分替代 0001/0002 并扩展 0004；FL-018 纳入首版计划。终端托管与身份、消息证据、tokens 和资源规则保留；ADR-0016 已实现首个 psmux Tab 工作区，实际结果另记，仍不代表完整体验已验收。

2026-11-23 界面偏好实施补充：[ADR-0017](adr/0017-sidebar-density-preferences.md) 沿用上游四种侧栏密度与即时保存交互，使用独立 `ui.toml`，启动模板仍只读；此实现不提升完整视觉、真实 agent 或发布状态。

2026-11-23 原生复制／搜索实施补充：[ADR-0018](adr/0018-native-copy-search-and-host-clipboard.md) 委托固定后端维护选择与搜索，以受限元数据渲染提示／选区并通过外层终端 OSC52 转发复制；不读取用户剪贴板或新增历史副本，不把发送请求当作已保存。

2026-11-23 终端历史验证更新：官方 psmux 3.4.0 缩高会丢行，新增独立候选验证但未改变依赖决定／安装哈希；冻结复制页与实时 capture 分别核对，不由产品补写历史。若接纳带补丁发行物须另立来源／版本决定。见[实际报告](testing/results/2026-11-23-resize-history.md)，ADR-0015/0018 与 FL-002/016/018/019 保留未完成门槛。

2026-11-23：[ADR-0019](adr/0019-explicit-windows-terminal-bundle.md) 接入显式 Windows x64 开发终端 bundle；原生宿主／补丁组合和实际进程核验独立于官方默认发行物，详见执行报告，不提升完整验收。

2026-11-23：[ADR-0021](adr/0021-persistent-session-display-names.md) 在原启动快照之外追加 SQLite v3 当前显示名和版本；重命名按完整原 Session/Run 重验及预期版本提交。管理 r 沿上游编辑名称，Ctrl+R 刷新，同名／截断碰撞显示短身份。v1/v2 事务升级与当前名字的历史展示语义明确，完整创建名称合同、桌面体验及发布仍以实际门槛为准。

2026-11-23：[ADR-0022](adr/0022-default-group-sidebar-navigation.md) 恢复默认组导航、Alt+V 平铺切换与混合行高命中，扩展独立 ui.toml v2 并串行保存整份偏好。SQLite 仍 v3，自定义组／新桌面仍待实现验证。

2026-11-23：[ADR-0023](adr/0023-persistent-groups-and-membership.md) 增加稳定 Group ID 和逻辑 Session 成员版本，SQLite v4 与 ui.toml v3；g／M 和默认目录沿固定来源适配。组名／目录不作终端寻址，移动只改元数据，组内启动的 Run／成员在一个元数据事务提交；临时揭示不排队保存。实现与 Windows／桌面证据分开记录，完整组编辑和上游体验继续开放。

2026-11-23 组重命名切片：沿 ADR-0023 接入组标题 r 的来源弹窗与持久名称／版本，保持 SQLite v4、ui.toml v3 及原 Group/Session/Run 身份；没有依赖或终端所有权变化。实际结果见[报告](testing/results/2026-11-23-group-rename.md)，删除／排序、完整界面接受及发布仍待完成。

2026-11-23 同级组排序：ADR-0023 增补完整兄弟快照／版本核对、归一化交换及异步保存／退出屏障；SQLite v4 与 ui.toml v3 不变，没有依赖或终端所有权变化。[实际报告](testing/results/2026-11-23-group-order.md)单列，Session 手动排序、组删除和整体接受仍未完成。

2026-11-23 删除组切片：[ADR-0024](adr/0024-group-removal-and-member-preservation.md) 细化来源默认取消、默认组保护、包含历史成员的只读影响预览和完整组树／成员版本印记。单事务收纳到默认组后删除子树结构，Session/Run/输出和终端不删；偏好仅清理实际删除 ID，不与数据库宣称原子。SQLite v4、ui.toml v3 和依赖不变，实际范围见[报告](testing/results/2026-11-23-group-removal.md)。后续优先逐屏梳理上游差异、补会话手动排序与完整日常终端流程，最终视觉／真实 agent／资源和发布门槛继续开放。

2026-11-23 帮助还原：沿 ADR-0014/0016 的既有授权迁入固定 help.go 的五键／全部、滚动与关闭语义，通用 CLI／Tab 键明确适配；没有新的依赖、终端所有权或存储决定。布局／色层、来源差异、原生和桌面证据见[报告](testing/results/2026-11-23-help-parity.md)，整体范围按[差异清单](design/UI_PARITY_AUDIT.md)继续追踪。

2026-11-23 底栏与粘贴：ADR-0016 补充实际默认 full、键／说明／模式角色及粘贴消费整段后关闭；极窄窗不显示局部身份尾缀。保留作者 tokens 与稳定 v2，明确记录来源 v1 红通道 121／产品 122 的精确差异；没有依赖、存储或终端所有权变更。[实际报告](testing/results/2026-11-23-footer-input-parity.md)区分完整输入流程和最终标签修复构建；下一步同尺寸主界面及剩余差异，整体接受仍开放。

2026-11-23 主界面核对：ADR-0016 继续恢复嵌套卡片整行背景与分隔符终端／悬停／拖动角色；27 组来源卡片、四种分隔符、72 个产品状态帧和原生 UI 173／365 独立记账。[报告](testing/results/2026-11-23-main-screen-parity.md)保留桌面前台阻断及剪贴板备份失败，未将原生模型套件当作真实桌面通过。无新依赖、存储或终端所有权决定。

2026-11-24 后续证据：最终工作区 AllMotion 声明经实际 SendInput 移动验证，恢复正式构建后完成限定 269 回执／16 capture 桌面，不用模型或诊断版替代产品。源代码边界不变，测试控制器修正、旧失败、非脚本正文剔除及首次剪贴板未知仍保留；完整视觉、其他输入／资源和发布未接受。

2026-11-24 长字段：新建四字段、会话／组改名、分组名称／目录和搜索共用尺寸重算；为真实光标预留一格，固定 Bubbles 2.2.2 的 SetWidth 不刷新滚动窗口问题由保留逻辑位置的重算适配。keycap 显示使用整 grapheme 与 x/ansi 单元格宽度，光标仍对应原 rune 插入位置，不改 Value、业务验证、终端输入或依赖。实际模型／Windows 原生及隔离 ConPTY 结果见[报告](testing/results/2026-11-24-long-fields.md)；本轮没有新的 Windows Terminal 桌面／IME 或整体视觉接受，U16/U19 等仍开放。

2026-11-24 会话排序：[ADR-0025](adr/0025-persistent-session-order.md) 接入同组会话的 Shift/Ctrl+↑↓、K/J、+/-，SQLite v5 独立位置／版本及按组流式快照摘要，保留 Tab／原 Run 和输入。旧 v1–v4 事务迁移、只读检查／快照恢复与异步退出屏障单独验证；ui.toml 仍 v3。实际范围见[报告](testing/results/2026-11-24-session-order.md)，整体上游接受、真实 agent、输入／资源及发布门槛不提升。

2026-11-24：[ADR-0026](adr/0026-explicit-session-stop.md) 增加管理 Session 行 `d` 的停止确认，复用固定来源确认样式并默认取消；确认前重新发现并核对原 Session／Run／名称，单次提交，未知结果不自动重放。后端停止和元数据停止确认仍非原子事务；Tab x／UI 退出继续保留进程，显式停止保留逻辑身份／历史。schema v5、ui.toml v3、依赖与 tokens 不变。实现和平台证据见[报告](testing/results/2026-11-24-session-stop.md)，完整接受仍开放。

2026-11-24：[ADR-0027](adr/0027-persistent-workspace-split.md) 将工作区比例纳入 ui.toml v4：0 自动，10–90 手动，键即时保存，拖动中仅预览、结束时保存，丢失松开沿固定来源收尾。与密度／导航／折叠共用串行快照，旧回执不覆盖较新选择；保存失败可见回滚并取消等待退出。v1–v3 不因读取改写，启动模板／SQLite v5／模块依赖／design tokens 不变。[本地／固定来源证据](testing/results/2026-11-24-split-preferences.md)与未执行的 Windows 门槛分开，完整还原和发布仍开放。

2026-11-24：[ADR-0028](adr/0028-explicit-visible-pane-copy.md) 新增管理 V 复制所选原 pane 的新鲜可见页。直接只读捕获不带历史／缓存，原目标前后复核；Manager 委派不读写元数据。显式复制与原生选区事件共享串行 OSC52、独立完成令牌与有界待提交内容，未发送的旧代次取消；只提示发出请求，不声称系统剪贴板保存。依赖／tokens／SQLite v5／ui.toml v4 不变。[本地及固定源证据](testing/results/2026-11-24-visible-copy.md)与 Windows／桌面未执行分别记录，完整体验和发布开放。

2026-11-24：[ADR-0029](adr/0029-native-copy-pointer-gestures.md) 接入原生复制模式内的无修饰左键按下／拖动／释放，经既有 FIFO 使用原 pane 内容坐标；跨控件不转管理手势，模式／尺寸／视图失效取消且不合成释放。协议由固定后端解释，CopyMode 观察不是模式锁；普通终端直接拖选、目标程序鼠标及完整鼠标接受继续开放。[本地证据](testing/results/2026-11-24-copy-pointer.md)与 Windows／实体鼠标未执行分开记账，依赖／tokens／存储不变。

2026-11-24：[ADR-0030](adr/0030-direct-terminal-drag-selection.md) 将未声明 WantsMouse 的实时终端左拖选接入原 pane 的 copy-drag-begin；单击／同格微动不发输入，首次实际运动才交接，仍由后端保存选区与历史。延迟模式帧及观察退出、原锚点、原 FIFO 和可选能力沿[本地报告](testing/results/2026-11-24-direct-drag.md)记账；首次运动即冻结是平台适配，Windows／实体鼠标、程序鼠标和完整体验继续开放，存储／tokens／依赖不变。

2026-11-24：[ADR-0031](adr/0031-program-left-mouse-routing.md) 接入声明 WantsMouse 的实时程序左键路径；原 pane 内容坐标、原 FIFO、跨控件夹取和一个保留释放位置，主动键／粘贴／滚轮／导航／缩放先释放原程序，原生选区仍不合成复制。外部模式／尺寸失效保留未知，不转投；[本地报告](testing/results/2026-11-24-program-mouse.md)不代表 VT／Win32、实体鼠标或完整程序接受，其他按钮／修饰／悬停继续开放，存储／tokens／依赖不变。

2026-11-24：[ADR-0032](adr/0032-persisted-dark-light-ui-themes.md) 接固定 Tokyo Night Dark／Light、主题首行／密度次行和 ui.toml v5 可选 theme；v1–v4 只读载入，显式保存升级，旧读写路径拒绝 v5。整份偏好串行、成功后应用、失败保留旧配色，原 Session/Run 与显式终端属性不变。[本地 20 色／120 帧与旧源码证据](testing/results/2026-11-24-themes.md)单列；System／完整面板、Windows 视觉和发布继续开放，SQLite v5／依赖不变。

2026-11-24：[ADR-0033](adr/0033-observed-system-ui-theme.md) 接受有界 System 主题观察与显示配色分离；ui.toml v6 保存选择，Windows 只读通知，不查询终端背景、不写 OS 设置。Dark/Light 停止旧阶段；上下文退出清理，关闭完成后重建。实现证据见[报告](testing/results/2026-11-24-system-theme.md)，原生 Windows／完整体验与发布仍开放。

2026-11-24：[ADR-0034](adr/0034-configured-footer-modes.md) 接配置页脚四模式与 ui.toml v7；来源本来仅配置入口，不添加虚构面板行。curated 只列支持的三个上下文动作及最后设置／帮助，终端焦点提示不随管理页脚模式隐藏。实现与剩余 RGB／平台门槛见[报告](testing/results/2026-11-24-footer-modes.md)；[40 项设置盘点](design/SETTINGS_PARITY_AUDIT.md)保留待接入项，不等于完整面板已还原。

2026-11-24：[ADR-0035](adr/0035-pinned-source-display-colors.md) 选择记录固定来源的两个实际 TrueColor 显示值，保留作者色值，不用 RGB 容差或旧 v1 依赖关闭差异。显示副本只用于管理样式；原终端 RGB／索引属性不映射。实际范围见[报告](testing/results/2026-11-24-source-colors.md)，整体视觉／平台接受不提升。

2026-11-24：[ADR-0036](adr/0036-framework-color-profile-display.md) 采用框架报告的颜色能力与固定来源索引数据，无色模式去管理样式属性；原终端屏幕属性不重写。默认色请求限于已知 TrueColor，其他能力不猜测 RGB 默认色；实际恢复另验。[本地 120 角色与包输出](testing/results/2026-11-24-color-profiles.md)不替代真实终端或 Windows。

2026-11-24：[ADR-0037](adr/0037-directory-pickers-and-bounded-recents.md) 还原新建／分组各自目录选择语义，单扫描、有界候选及独立最近目录建议缓存；不更改 Session/Run 历史和终端输入。明确成功启动后异步记提示，失败不重启；[来源组件与本地证据](testing/results/2026-11-24-directory-pickers.md)不替代 Windows 或完整接受。

2026-11-24：[ADR-0038](adr/0038-program-mouse-buttons-and-motion.md) 扩展声明 WantsMouse 的程序输入至三按钮与 Shift／Alt／Ctrl，并以一个已接受／一个最新位置合并无修饰悬停；复制选区保留既有左键规则。固定后台修饰悬停 gate 和旧宿主 record bypass 限制明确保留，不以[Go 协议／模型](testing/results/2026-11-24-program-mouse-buttons.md)冒充程序处理或原生兼容。

2026-11-24：[ADR-0039](adr/0039-launch-dialog-environment-overrides.md) 补齐通用新建表单的临时 Launch.Env，JSON KEY=value 数组、空白继承、字面值与既有后端守卫，原 TOML 只读。带覆盖的失败仅保留静态字段定位／通用摘要，不原文展示 stderr，未知 Session/Run 仍核对且不重试。[本地证据](testing/results/2026-11-24-launch-environment.md)不替代真实子进程／Windows 或整体接受。

2026-11-27：[ADR-0056](adr/0056-bounded-attention-center-and-snooze.md) 复用有界快照，提供待办中心；SQLite v10 保存单项暂停及独立修订，无每项定时器。

2026-12-01 用户要求会话删除和 Windows Agent 原生快捷键根因定位。删除按 [ADR-0079](adr/0079-reviewed-session-deletion.md)接受作用域内逻辑删除、默认取消、明确停止影响和只读历史／外部文件保留；metadata v12／兼容更新拒绝跨格式。停止与 SQL 不宣称原子，不确定结果先刷新、不得重放。[删除验证](testing/results/2026-12-01-session-deletion.md)与[快捷键定位](testing/results/2026-12-01-keyboard-routing-diagnosis.md)分别记录；快捷键尚未完成实机对照，不预先实施重绑或后端修复。

2026-12-01：按 [ADR-0080](adr/0080-terminal-backtab-and-interrupt-evidence.md)在终端输入边界把纯 Shift+Tab 命名为 BTab，沿既有 FIFO／psmux 路径，不占用管理 Tab、不改其他修饰组合。Ctrl+C 依据用户“直跑可用、应用内始终无效”的新线索继续追踪原进程／模式；当前证据不能安全选择信号修复，保持原逻辑，不补发广播或替代为停止。

2026-12-01：按 [ADR-0081](adr/0081-terminal-stream-failures-and-record-boundaries.md)分开持久流读取失败、正常 EOF、真实超限与超时，诊断不泄露端点／正文；拒绝 EOF 前未完成 LF 定界的帧。保留 2 MiB 上限、输入失败屏障与原 Session/Run，既不以空闲推断进程退出，也不猜修自动重连。[实际报告](testing/results/2026-12-01-terminal-stream-after-agent.md)明确 Windows 现场原因尚未确认。

### 2026-12-02：STAB-014 有界绘制与复制移动

按用户授权接受 [ADR-0084](adr/0084-bounded-workspace-presentation-and-copy-motion.md)：只复用无可见变化事件的当前画面，同手势严格内部复制端点可合并，保留边缘／程序轨迹／输入屏障，并以有限取屏让步控制连续绘制成本。固定 xterm.js／WezTerm 只参考处理原则，不复制实现或改宿主设置。本地 A/B、失败与复验见[报告](testing/results/2026-12-02-tui-latency-fix.md)；现场共同迟缓和 Windows 验收保持开放。

2026-12-02：用户要求无 Agent 上报的主动提醒。按 [ADR-0086](adr/0086-bounded-inferred-terminal-forms.md) 复用活动 pane 的既有屏幕，在一秒轮询上确认窄格式表单，显示推断而不创建可信审批、持久正文或输入权限。离屏首现与真实 Agent 格式仍待验，补充 ADR-0051 的边界。

2026-12-02：[ADR-0087](adr/0087-host-paste-logical-controls-and-inline-documents.md) 将宿主粘贴、Windows 原始 Ctrl+V 手势与逻辑控制键分开，在原 writer 中保持剪贴板/Enter 顺序；行内引用只保护其自身语法范围。固定终端模式和用户源场景证据分列，不以合成路径断言实际宿主/Agent根因。

2026-12-02：按 [ADR-0088](adr/0088-semantic-keyboard-policy-per-endpoint.md) 将键盘收敛为通用语义分类与每连接输入策略，宿主别名／应用动作／psmux 编码分层；不以逐键 UI 特判扩充。保留原逻辑观察字段，keypad 在 legacy 中有据归一，不能表达的类别明确拒绝。连接前缓存和连接后本地拒绝继续原排空与身份保护，实际运输失败不重试；Ctrl+C 不新发信号。本地矩阵不等于 Windows 现场修复。

2026-12-02 用户纠正当前症状：Ctrl+C 可用，失效的是 Ctrl+V。当前文档／验收按此修正；历史中断调查保留，不继续视作现场缺陷。统一键盘策略保留 C-c 原路，粘贴作为应用动作独立于键编码，Windows 实测仍待验。

2026-12-02：用户授权参考 iTerm2 分层机制解决 LINK 跳变，接受 [ADR-0089](adr/0089-bounded-attention-freshness-and-stream-health.md)。使用带完成时间的快照，区分观察鲜度与原 stream 故障；窗口内 stale 明示问号，长期不可用／真实流错误仍暴露，pending 不被清除或全局遮盖。15 秒为显示／导航观察预算，不是 Agent 任务结束阈值；不新增轮询、自动权限或未支持的状态协议。

2026-12-03：按用户决定接受 [ADR-0090](adr/0090-simple-session-creation-and-chronological-defaults.md)。新建只显示名称与可选命令，Windows Terminal 继续作外层宿主，必要 shell 不作为选择项；高级启动细节保留配置／CLI。UI 名称默认 tab_N，默认排序用现有元数据的首次记录时间，保留手动排序与稳定身份。SQLite 仍 v12，无数据迁移／批量改名；Windows 实机与交付另验。

2026-12-03：用户授权记录并实施原地更新，接受 [ADR-0091](adr/0091-workbench-portable-update-and-restart.md)。复用版本槽／入口切换，在工作台正常退出与资源释放之后安装并有限重启；保留现有兼容拒绝、备份和显式修复／回退，无常驻进程或跨 schema 自动迁移。

2026-12-03 用户授权短期落地：接受 [ADR-0095](adr/0095-negotiated-compact-terminal-views.md)，独立能力查询＋首帧／推送前确认按连接 compact-view，生成端不构造未消费的 legacy content；旧协议、身份与 2 MiB 保持。未接受 raw control 增量替换或宣称 STAB-018 Windows 纯闲置已修；updater 及原安装保护不变。

2026-12-03：[ADR-0096](adr/0096-deletion-revokes-workbench-references.md)补齐删除全链路的明确撤销与迟到回执屏障，保持 ADR-0079 历史保留和停止语义；SQLite v12、updater 与紧凑帧协议不变。

2026-12-03 用户授权确定完整传输方案：[ADR-0097](adr/0097-bounded-terminal-transport-and-independent-health.md)接受后端唯一VT/history权威、协商v2的单连接有界逻辑通道、独立可靠事件、行delta＋checkpoint、消费credit、分阶段期限和transport/画面/metadata/Agent状态分层。先做兼容成本与诊断、再v2稳定基础和行delta，Windows全包／长时闲置／资源门禁独立；不是已经实施或现场timeout修复。旧runtime、updater与删除撤销保护保持，不部署／推送／发布。

2026-12-04 用户“完成目标吧”后继续实施：[阶段记录](testing/results/2026-12-03-terminal-transport-implementation.md)已有A1本地PTY优化、仅真实流失败用LINK的投影、Go/Rust信封基础互通及异常清理回归；完整writer预算／v2连接／事件／credit／delta／Windows门禁仍待推进。没有将部分候选替代完整目标或把原生缺口记为通过。

2026-12-04 ADR-0097 A2继续：[回复子系统证据](testing/results/2026-12-04-terminal-writer-budgets.md)固定32MiB保留回复池／4client份额、64capture租约与每批8条／2ms调度；静默不走producer超时，native一次性资源拒绝终止原命令链。只实现局部计费，不宣称全局额外内存预算或Windows故障闭合；完整目标继续。

2026-12-04 ADR-0097 A2细化：[共享保留与layout构建](testing/results/2026-12-04-terminal-shared-memory.md)把已租赁对象统一到32MiB池，Arc payload只计一次；layout编码增长需旧／新buffer同时有额度，失败拒绝完整capture、仅legacy超额不拖垮compact或原Run。legacy编码上限来自原8MiB客户端份额并留4KiB余量，不改2MiB wire上限。完整生产临时对象／队列池仍待闭合，目标不缩减。

2026-12-04 ADR-0097 [typed快照保护](testing/results/2026-12-04-terminal-snapshot-budget.md)细化：fast-layout数据投影适配固定psmux MIT代码并保留许可；分配前向共同池取得容量，临时owner以8MiB为候选上限，保留原生宽格／样式／链接与锁内一致性。选择单owner租约、普通Vec/String，避免每格Arc／独立计费对象；不把clone后再检查当生产端预算。

2026-12-04 ADR-0097 [metadata生成](testing/results/2026-12-04-terminal-metadata-buffers.md)选择借用转义＋有界serde writer，避免先创建无预算JSON／转义副本。无消费者的完整serialized cache删为布尔来源标记；scratch活动期间复用、无View释放。保留NC的每client首帧与version条件，来源标记不是checkpoint ACK；非法UTF8／资源拒绝不发布前缀。

2026-12-04 ADR-0097方案复核：补充症状到故障阶段的对应关系、正确性→v2基础→行delta→完整runtime验收顺序，以及首个终止原因锁存／有界写出后仅关闭该连接的合同。设计完整性不等于实现完成；不改产品行为，不将纯闲置Windows问题关闭。见[复核记录](testing/results/2026-12-04-terminal-transport-design-review.md)。

2026-12-04 ADR-0097 A2选择短小有状态slot替代混装Option：正常画面latest合并，producer拒绝单向锁存；writer在记录边界优先有限写出再关闭该连接，取出不重新开放。保留原输入排空／native不确定边界、其他视图和原shell；不以该修补冒充可靠事件FIFO或v2端点。见[RED/GREEN](testing/results/2026-12-04-terminal-failure-slots.md)。

2026-12-04 ADR-0097 [PERSISTENT终止协调](testing/results/2026-12-04-terminal-outcome-arbitration.md)：reply／push／writer队列拒绝使用同一首因slot，发布先于唤醒及通用资源标记；保留合法frame-limit原因和普通请求ERROR边界。Allowance只绑定一次Weak View，绑定丢失保持closed，避免旧capture重获权限；不改变单次native输入、updater或删除保护，不宣称v2／Windows完成。

2026-12-04 ADR-0097 [JSON预检](TERMINAL_TRANSPORT_JSON.md)选择固定深度／字段span、canonical ASCII键和不成对代理项拒绝，先借用扫描与重对象白名单／报价，不先创建DOM。完整schema／绑定及实际typed容量仍需后续验证；密集模型提前触及保守报价已公开，校准前不推广v2。当前模块不注册到psmux或旧v1，不把语法过检当权限或Windows验收。

2026-12-04 ADR-0097设计冻结复核：第2.2节明确安全／活性／容量／兼容／诊断五项交付判据，控制响应不替native输入或宿主显示作证；密集结构报价须按实际typed容量校准。发布仍要求全部阶段门禁与独立Windows闲置验证，仅文档完善，不增加实现完成度。见[复核记录](testing/results/2026-12-04-terminal-transport-design-review.md)。

2026-12-04 ADR-0097 [typed view合同](TERMINAL_TRANSPORT_VIEW.md)：完整view schema匹配经认证端点提供的预期身份，packed颜色／flat run数组及共享wire／转义arena按实际目标结构大小预付容量，新旧owner共同受8MiB限额。Go只在私有typed入口替代通用DOM报价，公开guard及2MiB／深度／集合上限不变；尚无实际端点／UI引用接入，不公布v2。独立实现，无unsafe字符串别名／新依赖，证据见[报告](testing/results/2026-12-04-terminal-typed-views.md)。

2026-12-04 ADR-0097 [协商／绑定合同](TERMINAL_TRANSPORT_BINDING.md)：完整base feature集合与选中子集、精确unknown另连接fallback、失败Unavailable和无部分身份；bound报告native有效pane几何，首屏匹配回执而非强制请求尺寸，源于真实largest 120×32→200×60证据。baseline不等于输入授权；默认Dial／真实v2端点及事件／credit不切换。Rust借用schema沿原Serde1.0.229／JSON1.0.151，不升级依赖或复制上游实现，见[报告](testing/results/2026-12-04-terminal-capability-binding.md)。

2026-12-04 ADR-0097第2.5节确定统一交互准入与独立状态轴：认证／真实binding／完整基线／当前代次／非终止／无输入不确定／有额度同时成立才接管输入。一次probe未回不等于终止，metadata过期不等于断线，pong不能清除native输入失败；九类转换作为实际dispatcher与故障注入共同判据。仅方案收口，不增加实现或Windows通过状态。

2026-12-04 ADR-0097运行身份：epoch属于原backend进程／实际QueuedPaneWriter，不属于parser地址、pane数字、显示名或delivery tracking范围。OS随机在原connection worker取，Main只接管与验证；默认Sink不能声明native所有权，熵源失败不降级。Windows沿固定windows-sys0.61.2启用Crypto feature，prepare明确区分锁未改与配置变化；probe身份不授予输入，正式端点及本地代次／额度仍待接通，见[报告](testing/results/2026-12-04-terminal-runtime-identities.md)。

2026-12-04 ADR-0097第4.3节：native在途payload额度属于原writer与buffer，不属于Ticket或tracking范围；tracked复制／接管先付容量，coalesce失败保序分开写，拒绝后封闭本范围fallback。native首因移到原writer共享slot，与更晚admission拒绝串行发布。额外64 owner／256KiB不是协议32 request／release额度；旧handler仍会传播I/O错误，正式dispatcher需origin隔离与whole-operation预留后才允许启用，见[证据](testing/results/2026-12-04-terminal-native-payload-budget.md)。

2026-12-04 ADR-0097方案确认补第4.4节：同步返回、旧路径忽略的enqueue／flush及异步native错误分别取证，以原输入owner隔离失败；已知native首因不被后续容量拒绝覆盖。不确定输入不重投，原shell与其他client的存活／交互须同时验证；未提交候选不提升完成度。沿[设计复核](testing/results/2026-12-04-terminal-transport-design-review.md)，仅文档，不关闭Windows纯闲置问题。

2026-12-04 ADR-0097 [原连接同步输入隔离](testing/results/2026-12-04-terminal-input-origin-isolation.md)：五类旧请求经同一dispatcher与固定TLS观察槽；保留原键盘编码，PERSISTENT owner／TempTarget／准入跟随到执行。预留静态错误，首因不随View替换或writer关闭消失，不用`?`结束backend；正常v1排空与硬失败撤权分开。仅legacy同步入口局部候选，64节点／8MiB非v2 credit，异步native／Win32、whole-operation／release及实际v2端点仍待完成。

2026-12-04 ADR-0097第3.3节：[stateful绑定／checkpoint服务候选](testing/results/2026-12-04-terminal-stateful-binding-service.md)选择在原认证连接和Main完成native绑定、有效几何与同捕获首屏；同decoder、显式view ACK、一个在途checkpoint和有界控制buffer。Go交付owner前停止取消回调并重验context；准入跨错误写出／socket shutdown／Main回收。正常入口及base能力继续关闭，测试构建只注入注册，不替换实际服务；不是input/event/health／整体credit／delta或Windows验收完成。

2026-12-04 ADR-0097 [控制与view调度候选](testing/results/2026-12-04-terminal-control-view-scheduling.md)使用同socket原reader＋固定writer、异步Main描述／合并wake与物理片轮转；pong关联binding／nonce，不能延长view ACK或metadata。前候选checkpoint_result补binding，不影响已发布legacy。独立Go监督／输入／可靠event及整体credit未完成，仍不注册生产入口或宣告base；Windows与现场纯闲置故障保持开放。

2026-12-04 ADR-0097 [Go独立dispatcher](testing/results/2026-12-04-terminal-client-dispatcher.md)采用三个固定循环、63＋1有界owner、原Write／回应／消费独立完成与独立时钟；10s控制静默才单ping、两次5s回应失败才终止。匹配计数不借paint／metadata续期，未发送及旧身份不接管回应。实际Unix与合成peer证明范围分开；生产入口／完整base／input/event/credit及Windows未完成，不推送发布。

2026-12-04 ADR-0097第7.4节收口期限活性：监督不依赖空队列／Main／Write返回，按操作代次仲裁到期与完成；到期撤权、writer有限报告和真实I/O／资源回收分别证明。增加持续control、ACK／capture竞态、半记录与退出门禁；单连接队头阻塞及Windows现场根因保持开放，仅完善方案，不更改未提交产品候选或发布状态。见[复核记录](testing/results/2026-12-04-terminal-transport-design-review.md)。

2026-12-04 ADR-0097[后端绝对期限局部候选](testing/results/2026-12-04-terminal-backend-deadlines.md)采用固定监督／唯一writer、State内接管真实Reply并保留原租约；Cell元数据不是完成凭据，不将可退休ACK期限夹入原Write。单个在途ping交接的实际RED→GREEN、Main／publication超时与正常idle分别验证；2s loopback不替代全部30s边界，首因并发／整体input/event/credit／delta及Windows完整门禁仍待完成。正常入口不注册，不推送发布。

2026-12-04 ADR-0097第7.5节[终态提交候选](testing/results/2026-12-04-terminal-endpoint-first-cause.md)：状态错误与closed须在观察的同一临界区提交，正常EOF不补造失败，外部清理不能抢先覆盖已知原因。reader／writer／supervisor共用transition，普通请求拒绝仍是结果值；按首个状态锁提交而非不可证明的OS墙钟排序。两项真实竞争RED→GREEN，全部input/event/credit／delta及Windows仍未完成，生产入口保持关闭。

2026-12-04 ADR-0097第4.5节：可靠事件从原语义来源取得，程序OSC52不再依赖可替换Screen；源ID与delivery分开，接管／消费／原Write分别持有额度，策略与生命周期绑定原writer。候选及实际证据见[报告](testing/results/2026-12-04-terminal-program-event-source.md)；Go生产消费、显式yank／Win32副作用去重与完整base未完成，不切runtime或发布。

2026-12-04 ADR-0097第4.6节：Go程序意图的owner生命周期、明确本地消费结果与连续回执前缀分离，和view共用原8MiB预算；64项身份窗口无正文摘要，60＋4本地控制准入及未开始累计回执合并。peer／监督终态同锁提交，UI／host／yank与完整base仍待接入，实际范围见[报告](testing/results/2026-12-04-terminal-event-client.md)。

2026-12-04 ADR-0097第2.6节确认完整方案与当前差额：以1a58c3b为实现核对点，程序事件Go消费已属隔离候选，但完整输入、yank／host、整体预算／公平性、delta及Windows仍有门禁。checkpoint-only须先完成全部基础合同，生产切换要求完整Windows验收；仅精确unsupported可在协商前兼容回退，不以只读API、pong或流量下降宣告现场修复。本轮仅文档，见[复核](testing/results/2026-12-04-terminal-transport-design-review.md)。

2026-12-04 ADR-0097第4.7节：[v2实际text输入](TERMINAL_TRANSPORT_INPUT.md)保留原目标、Main路由、整操作预付与native fence；InputStart不重启原物理／逻辑时钟，控制可插片但后继有序capture不越过输入。received、written和原Write退休分开，完整sender信用及统一输入／UI仍未闭合。实际Unix／模块RED/GREEN与Windows交叉构建分列，见[报告](testing/results/2026-12-04-terminal-native-input-dispatch.md)，正常入口及发布不变。

2026-12-04 ADR-0097第4.8节：[独立退休信用](TERMINAL_TRANSPORT_INPUT.md)在最终结果原Write返回后才发布连续input_seq与累计实际线上字节。Go原Write／peer信用／调用消费分别完成，排队取消不花输入序号，written证据与后续错误分开；96项固定FIFO保留64 control＋32 Input边界。时间片后仍有结果／信用须继续调度。仅显式text候选，不启用生产，见[实际报告](testing/results/2026-12-04-terminal-input-credit-client.md)。

2026-12-04 ADR-0097第4.9节：[通用按键](TERMINAL_TRANSPORT_INPUT.md)复用ADR-0088语义policy，名称按键按原single／plural handler在后端live模式编码；不重发关联文字、不伪造keyup／Win32记录。与text共享原目标、FIFO、预算、native fence及信用；API直达缺证仍uncertain，不补发其他通道。实际Unix及合成范围沿[报告](testing/results/2026-12-04-terminal-key-dispatch.md)，完整paste／UI／host、全池／delta与Windows门禁继续开放，默认入口不变。

2026-12-04 ADR-0097第4.10节：[整次paste](TERMINAL_TRANSPORT_INPUT.md)在原Main执行前预付source_bytes+12、至多两块native payload及共享64KiB工作区，任何一块拒绝则不发开始标记；不提高单块／总池或借release槽。复用原live route／normalizer／partial inject fallback，工作区与在途工作同寿命；known input失败只映射固定诊断常量，不反射任意peer文本。ABI预算断言置于原记录定义旁，不增SDK feature；[实际记录](testing/results/2026-12-04-terminal-paste-dispatch.md)分开Unix、受控注入及交叉构建，完整Windows／UI／host／delta门禁不缩减。

2026-12-04 ADR-0097第4.11节：[KEY_EVENT作业](testing/results/2026-12-04-terminal-console-key-delivery.md)沿原后端handler提供逻辑键／fallback，接原pane-writer与fence；API成功有进展才推进记录offset，最多两次，不重发down。known-empty才fallback，未知／部分停滞报告console-uncertain，local Reporter不毒化正常pipe；legacy bool与控制事件／ETX未改。原函数API替身／原队列／交叉构建分别取证，不增wire／依赖／执行线程，不把局部完成当全部Win32或Windows验收。

2026-12-04 ADR-0097第4.12节：[中断作业](testing/results/2026-12-04-terminal-interrupt-delivery.md)将原router及单次ETX接回原pane FIFO，不新增执行器／信号；API或准备／恢复失败不补ETX，迟到router不能在closed后开始写入，owner持续保留。legacy原调用与bool不改；原Generate＋ETX的最终OS信号计数仍待Windows，不把本轮当现场Ctrl+C修复或base验收。

2026-12-04 ADR-0097第4.13节：[输入mode准备](testing/results/2026-12-04-terminal-mode-preparation.md)沿原pane-writer做必要console query，原Request跨阶段移动、不重置3s或提前退信用；同连接后继输入不得越过未交接准备。Main复核原scope／PID／期限，scope快照避免二次同步query，None及旧2s策略保持，晚到结果不回退更新cache。Go本地与后端总体期限分开验证；legacy和默认v2 gate保持，Windows不据此通过。

2026-12-04 ADR-0097第4.14节：[输入Main调度](testing/results/2026-12-04-terminal-input-scheduling.md)复用固定supervisor，不再等待view writer才能派发已授权输入；capture继续等待原wire owner并守请求次序。Preparing交接显式通知，固定slot按input_seq汇合已知native首因。真实Main／PTY与惰性模型分列，回执受阻仍uncertain，不补发；Windows与完整A～D继续未验，默认入口不变。

2026-12-04 ADR-0097第4.15节：[输入排空观察](testing/results/2026-12-04-terminal-input-drain.md)固定调用时原owner快照、单观察者、原最终结果／credit／Write完成；取消只影响观察，不取消或重发原输入。明确未开始与safe rejection可终结，失联保留首因及已证实written；UI仍须停止新接管并重验本地身份，完整命令／UI／A2／delta／D未完成。

2026-12-04 ADR-0097第4.16节：[UI回执屏障](testing/results/2026-12-04-ui-native-input-drain.md)复用原workspace writer／pending／generation，有能力连接先排空再回执；不新增执行器。新接管与原buffer执行分开，避免导航冻结丢弃已接管输入。排空不确定优先于可恢复键拒绝，typed cause与安全格式分开；legacy原合同、完整v2适配／有序命令和Windows门禁保持。

2026-12-04 ADR-0097第4.16节补初始化进展容量：64项已接管buffer＋resize在consumer暂停时须同时容纳。只增加一个固定进展格，普通新输入仍64，原鼠标63项／释放规则不变；该决定依据隔离实际queue RED，整体metadata／RSS仍沿A2验证，不以放大普通队列解决卡顿。

2026-12-14：按用户流畅性优先要求接受 [ADR-0112](adr/0112-retained-terminal-views.md)：取消末帧 512 KiB 总限制，默认 v2 保留十个后台客户端并降低后台读取频率，每次激活重新分配 UI 代次；旧轮询 adapter 保持原路径。实际结果与 Windows／资源边界见[报告](testing/results/2026-12-14-retained-terminal-views.md)。

2026-12-15：[ADR-0113](adr/0113-native-shell-history-completion.md)按用户限定在普通 PowerShell 中启用原生历史建议与补全；固定 PSReadLine 离线包，不新增工作台命令历史／聊天框，不改变 Agent 输入。原始 Launch 与派生有效参数分开；[实际验证](testing/results/2026-12-15-shell-history-completion.md)单列平台门槛。
