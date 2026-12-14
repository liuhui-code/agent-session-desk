# 项目技术选型

选型日期与维护核验日期：**2026-11-21**。状态：**M0 首批源码迁入与构建切片已实现，完整功能与 Windows 实机验收未完成**。

当前选择为：**Go 模块化单体 + Charm v2 TUI，选择性复用 Agent Deck 界面代码；Windows 使用 psmux，macOS/Linux 后续适配 tmux；自定义 agent 通过 CLI 接入。**

界面按 [ADR-0014](adr/0014-upstream-ui-tabs-and-general-terminals.md) 尽可能还原固定上游的布局比例、交互和配色，以 Tab 管理 agent 与普通终端，使用终端原生输入；全屏 attach 为显式辅助路径。ADR-0016 已接入 psmux Tab、原生输入与通用创建表单；完整还原和验收仍开放。详细取舍见 [ADR 索引](adr/README.md)，功能范围与实际进展见 [Feature Ledger](FEATURE_LEDGER.md)。

## 1. 技术栈与目标版本

以下保留已接受的**目标版本快照**。本轮已建立产品 [go.mod](../go.mod) / [go.sum](../go.sum)，使用 Go 1.27.4、Bubble Tea 2.1.2、Lip Gloss 2.1.1 与 x/ansi 0.11.9；2026-11-23 的 Tab 创建表单按需引入 Bubbles 2.2.2 textinput。外部终端程序、存储库和后续功能的状态分别记录，不能把模块锁定视为 Windows 兼容验收。实际验证分别见[源码迁入报告](testing/results/2026-11-21-m0-source-migration.md)和[Windows 执行报告](testing/results/2026-11-21-m0-native-windows.md)。

| 层次 | 选择 / 目标基线 | 用途与边界 |
| --- | --- | --- |
| 语言与构建 | **Go 1.27.4** | TUI、管理 CLI 和共享业务核心；保持官方支持的版本线 |
| TUI 框架 | **Bubble Tea 2.1.2** | 事件、状态更新、绘制与终端交接；`charm.land/bubbletea/v2` |
| 样式与布局 | **Lip Gloss 2.1.1** | 主题、布局、文字样式；`charm.land/lipgloss/v2` |
| 辅助 UI 组件 | **Bubbles 2.2.2，已按需引入 textinput** | 创建表单输入使用；`charm.land/bubbles/v2` |
| 界面代码来源 | Agent Deck 固定源码快照 | 已选择性迁入样式、布局、通用表单、密度、搜索、重命名及默认分组导航；另已接入持久嵌套组与创建／移动；完整组编辑与视觉接受仍未完成，逐文件范围见复用清单 |
| Windows 适配来源 | Agent Manager 固定源码快照 | 已选择性迁入 psmux 平台、目标定位及参数处理；部分原生后端场景已有记录，完整兼容验收待完成 |
| Windows 终端后台 | **psmux 3.4.0 正式发布** | 持有终端、会话与子进程；默认后端方向已接受，M0 验证决定能否进入实现基线 |
| Windows 底层终端能力 | **ConPTY，经 psmux 使用** | 首版不重复开发自己的 ConPTY 宿主 |
| macOS/Linux 后台 | **tmux 3.8** 对照基线 | 后续适配与验收；不是 Windows 安装前提 |
| 本地状态与消息 | **SQLite 3.54.1，最小元数据已实现** | modernc.org/sqlite v1.62.0、libc v1.80.1；Session/Run、独立 history、[v2 pane 观测](adr/0010-pane-exit-observations.md)及 [v3 显示名／版本](adr/0021-persistent-session-display-names.md)；后续 [v4 持久组／成员版本](adr/0023-persistent-groups-and-membership.md)、[v5 同组会话排序／完整摘要 CAS](adr/0025-persistent-session-order.md)、v1–v4→v5 事务迁移及离线检查／非覆盖快照恢复已接入，队列、回执与完整升级恢复待做 |
| 配置 | **TOML，首个只读启动切片已实现** | BurntSushi/toml v1.6.0、TOML 1.1.0、schema_version=1；[ADR-0007](adr/0007-explicit-launch-configuration.md)。独立侧栏偏好见 [ADR-0017](adr/0017-sidebar-density-preferences.md)，启动模板保存／迁移及主题文件仍待做 |
| 输出保存 | **有界文件记录 + 内存尾部缓存** | 已有显式屏幕记录文件与按 Run／全库数量轮转（ADR-0013），仍有选中预览缓存；分页、连续全流日志和完整资源预算未完成 |
| 终端／Agent 接入 | **CLI-first** | agent、普通交互 shell 和 CLI 共用 executable、args、cwd、env 与终端原生输入；专用协议是可选增强 |
| 人工介入与提醒 | **共享核心事件与可替换平台通知出口** | UI 标记、待处理入口与可选 Windows 通知；Go API/注册/激活、事件接口与预算待 M2–M4 验证，不预先引入 .NET 运行时依赖 |

精确发布来源：[Go](https://go.dev/doc/devel/release)、[Bubble Tea](https://github.com/charmbracelet/bubbletea/releases/tag/v2.1.2)、[Lip Gloss](https://github.com/charmbracelet/lipgloss/releases/tag/v2.1.1)、[Bubbles](https://github.com/charmbracelet/bubbles/releases/tag/v2.2.2)、[psmux](https://github.com/psmux/psmux/releases/tag/v3.4.0)、[tmux](https://github.com/tmux/tmux/releases/tag/3.8)。版本依据官方发布记录；框架与终端后台的最新正式版本另经官方 GitHub Release API 核对，排除了 draft/prerelease。

## 2. 是否存在被淘汰的技术

**本次未发现所选技术已被官方整体弃用、归档或停止维护的依据，无需因此推翻这条路线。需要修正的是参考代码的依赖代际。**

| 核验项 | 结论 | 项目处理 |
| --- | --- | --- |
| Go | 当前仍有稳定发布和明确支持政策 | 使用 1.27.4 目标工具链；不继承参考项目较旧的 Go 工具链要求作为长期基线 |
| Bubble Tea / Lip Gloss / Bubbles | v2 已正式发布且继续维护；未找到 v1 的明确通用 EOL 公告 | 将 v1 称为旧主版本；迁入代码时升级到稳定 v2，不把“旧”直接称为“淘汰” |
| psmux | 有正式发布与持续维护 | 固定稳定 tag、对应 commit 与实际二进制哈希；Windows 兼容另行实测 |
| ConPTY | Microsoft 当前终端路线包含 VT 与 pseudoconsole | 通过后台使用；API 存在不等于本产品支持所有旧 Windows 版本 |
| tmux | 官方仍发布稳定版本 | 作为 Unix 后端，不用于补足原生 Windows 支持 |
| SQLite | 官方发布年表持续更新 | 最小驱动与事务已由 ADR-0009 固定，完整恢复及资源成本继续验证 |
| TOML | 官方当前规范为 v1.1.0 | 配置格式可以继续采用；规范版本与 Go 解析库版本分别记录 |

官方依据：[Charm v2 正式发布说明](https://charm.land/blog/v2/)、[Go 支持政策](https://go.dev/doc/devel/release)、[Microsoft 终端路线](https://learn.microsoft.com/en-us/windows/console/ecosystem-roadmap)、[SQLite 发布年表](https://www.sqlite.org/chronology.html)、[TOML v1.1.0](https://toml.io/en/v1.1.0)。维护活跃不等于本项目已经稳定、省内存或支持 Windows。

## 3. 复用源码与产品依赖分开记录

| 参考来源 | 固定提交 | 采用方式 |
| --- | --- | --- |
| [Agent Deck](https://github.com/asheshgoplani/agent-deck/tree/80494e527393b7ead00da30018e6ee7e60e9d7a0) | `80494e527393b7ead00da30018e6ee7e60e9d7a0` | 主要 UI 来源；保留来源信息，选择性迁入与适配 |
| [Agent Manager](https://github.com/wainmann/agent-manager/tree/cc88464dfb6de59933ad3ff7246d987472e14beb) | `cc88464dfb6de59933ad3ff7246d987472e14beb` | Windows psmux 平台层、参数处理与测试参考 |
| [ASMGR](https://github.com/izll/agent-session-manager/tree/e8a3be8edfcd7eb0ad76e3be4cde4d30c03f53ed) | `e8a3be8edfcd7eb0ad76e3be4cde4d30c03f53ed` | attach 后返回管理界面的流程参考 |
| [Agent of Empires](https://github.com/agent-of-empires/agent-of-empires/tree/cfca1cac89a30b32a822342b4a07ce949a73f623) | `cfca1cac89a30b32a822342b4a07ce949a73f623` | 空间分配、交互及替代方案参考；不采用完整应用作为底座 |

上游快照的 Bubble Tea/Lip Gloss/Bubbles v1 用于理解原始代码，不是本产品最终依赖表。v2 迁移涉及 import path、视图返回值、键鼠/粘贴事件、颜色与 renderer 等接口；需要可运行切片和 Windows 回归，不能只修改 `go.mod`。

首批 Agent Deck UI 与 Agent Manager 平台代码已选择性迁入，逐文件来源、固定提交、哈希与修改点见[复用清单](REUSE_MANIFEST.md)，保留的 MIT / Apache-2.0 原文与 NOTICE 见[第三方归属](../THIRD_PARTY_NOTICES.md)。ASMGR 与 AoE 继续作为流程/视觉参考，本轮未迁入其源码。未引入参考项目的账户、Web、远程、worktree 或编排系统，也没有承诺未经统计的复用比例。

UI 已使用 v2 的 `View() tea.View`、`KeyPressMsg`、颜色类型与 `ExecProcess`；选中预览有取消和过期 Session/Run 结果检查。创建入口暂为 `asd start`，管理器 `?` / `n` 提供使用说明。源码迁入、可编译和局部单元测试分别留证，真实 Windows 视觉、IME 与 attach 恢复仍需完成，详见 [M0 开发说明](M0_DEVELOPMENT.md)。

## 4. psmux 稳定版本边界

本轮选择 [psmux v3.4.0](https://github.com/psmux/psmux/releases/tag/v3.4.0)，对应源码提交 **`20aa1d7254ee93f64dafa059ef89341d9767470a`**。研究过的 master `781117af27bc6164af79ae50de47bbc49a0e1bb0` 虽仍有相同 Cargo 版本字符串，其功能不能归入正式发行版。

初始按一个产品 Session 对应一个后端 session，计入每个后台 server 的资源成本。共享 server 仅作后续实验，不成为首版依赖。产品使用私有 namespace、数据目录和配置，以 `PSMUX_NO_WARM=1` 与 `warm off` 关闭非必要预热；不改变用户全局设置。命令和进程树以实测为准，见 [ADR-0002](adr/0002-terminal-backends-and-attach.md)、[ADR-0003](adr/0003-bounded-resources-and-background-work.md)。

本轮适配对稳定版参数解析会改写的特定输入显式拒绝，防止把错误 argv 当作成功启动；当前边界包括 `-x=value` 一类形状、独立分号/转义分号及会被裁剪的环境变量尾部空白，具体规则与复现见 [M0 开发说明](M0_DEVELOPMENT.md)。这属于当前实现限制，不意味着通用 CLI 参数合同已经完成。

Windows 自动化通过[依赖锁定记录](../tools/ci/windows-dependencies.json)分别核对官方归档和 `psmux.exe` 的 SHA-256。官方 `-V` 输出包含 `psmux 3.4.0 (20aa1d7 2026-10-13)`；解析器已支持稳定源码定义的构建来源后缀，并保持精确 `3.4.0` 发布号校验。版本探测只解析后端报告的版本，不能单独认证发行物来源。指定 Windows Server 2025 runner 的五项可控后端场景已通过，完整提交、此前失败与修复见[Windows 执行报告](testing/results/2026-11-21-m0-native-windows.md)。

首轮 Linux 环境没有执行 psmux；tmux 3.8 的真实启动尝试受容器 AF_UNIX 权限限制，仍没有 Unix 终端闭环通过结论。Windows hosted runner 另已执行[0/1/5/10 会话短资源实验](testing/results/2026-11-21-m0-windows-resources.md)，分别记录 TUI、后台、已归属辅助进程与 fixture，driver/sampler 单列。局部原生结果仍不代替桌面交互、最低系统矩阵、完整进程生命周期计量或长期资源预算。

## 5. 进程、界面与存储约束

- **一个模块化应用代码库**：TUI 与管理 CLI 共享业务核心；逻辑分层不变成多套常驻服务。
- **Tab 工作区与输入焦点**：Tab 是主要会话入口，活动 Tab 使用目标终端原生输入；列表／搜索辅助组织，表单按需打开。尽可能还原上游体验；已有 ADR-0015/0016 的原生屏幕、输入和 resize 切片；完整验收仍按 ADR-0014 执行。
- **M0–M2 按需运行自有界面/命令**：psmux/tmux 负责退出界面后的终端托管。没有消费者运行时，落盘消息等待后续处理。
- **M3 引入自动协作所需的共享 Host**：实现可靠 ready 信号下的后台自动投递与输入仲裁，并按 ADR-0006 复用为后台人工介入事件与提醒消费者；FR-08 保留。Host 不重复创建 ConPTY。
- **低内存依靠有界工作量**：仅刷新当前预览、限制缓存与事件队列、长期输出轮转落盘、关闭闲置预热。语言选择本身不构成性能保证。
- **会话通信按实际证据显示状态**：Session/Run/View 分离；队列写入、终端写入、agent 接收和完成分别记录，不能互相替代。
- **人工介入独立记录**：明确事项与已读/稍后、信号新鲜度、系统通知结果分离；attach 中不抢终端画面/输入，无消费者不保证 UI 退出后监测，见 [ADR-0006](adr/0006-human-attention-and-notifications.md)。

架构拓扑与输入语义见 [ARCHITECTURE.md](ARCHITECTURE.md)。此前 [v0.1 UI 图稿](UI_DESIGN.md)保留为未采纳的探索记录。

首批 M0 只把少量 Session/Run 标识写入后端 user options，用于发现仍存活的托管终端。这不是产品历史、SQLite 元数据仓库或模型上下文恢复，后台丢失后不承诺保留这些记录。已有预览/子进程输出防御性上限、取消机制和 Windows 短资源观察，但尚无完整进程生命周期计量、已接受的性能预算或长稳结论；M1 最小 SQLite 元数据已另按 ADR-0009 落地；消息、日志、完整恢复与 Host 方向保持不变。2026-11-22 的 M1 已增加独立 SQLite 元数据，见 ADR-0009；上述 M0 发现标签的职责未改变。

## 6. 尚未固定的实现细节

以下不阻止接受总体方向，但必须在相应实现前关闭：

- SQLite 消息、升级迁移、磁盘保留与完整恢复合同；最小驱动、嵌入版本和事务策略见 ADR-0009。
- TOML 启动配置已按 ADR-0007 固定解析器、语法及首版只读 schema；独立侧栏偏好由 ADR-0017 接入，启动模板保存／迁移与主题文件仍待实现。
- M3 Host 的本机 IPC、启动/退出方式、单实例与恢复机制。
- Windows 最低构建、CPU 架构、Windows Terminal、shell 与 agent 支持矩阵。
- 最终快捷键、默认日志保留与缓存限额、可量化内存/响应预算。
- 人工介入事件的可信绑定与排序对账、提醒策略和记录保留；Go 的 Windows 通知/激活接入及 BEL 经 psmux 的能力验证。官方 .NET 通知示例仅作平台参考，不是本项目已选实现。
- 产品名称与项目自身许可证（O-010）；已迁入第三方部分保留各自许可，不代表原创部分的项目许可证已经决定。

## 7. M0 接受门槛与升级规则

M0 已有“列表/预览 → 自定义命令 → 全屏 attach → 返回”的局部切片；新验收按 ADR-0014 增补上游体验对照、Tab 工作区与普通终端输入，单 Tab 在 M1、多 Tab 在 M2 交付。完成旧 UI 代码向 v2 的必要迁移；旧路径结果不替代新路径验证。Windows 必测输入法、中文/宽字符、空格与引号路径、多行粘贴、全屏 TUI、resize、分离与重连；同时核对真实命令、退出证据和资源进程树。

建立 0、1、5、10 会话的空闲与输出负载基线，分开报告产品、终端后台、shell/控制台和 agent，并与直接运行同一 agent 比较。通过后制定数值预算；当前没有内存数值承诺。

实现时锁定 Go 模块和外部程序版本，发布前复查维护与兼容情况。主要方向改变通过新 ADR，补丁升级按受影响功能回归并更新台账。完整版本维护规则见 [ADR-0005](adr/0005-dependency-lifecycle-and-upgrades.md)。

2026-11-22 补充：UI 样式统一由类型化 design tokens 管理，当前默认值与组件角色入口见 [ADR-0008](adr/0008-ui-design-tokens.md)。

2026-11-23 依赖变化：Bubbles 2.2.2 为正式发布，但其模块要求使 MVS 选中 `github.com/mattn/go-runewidth v0.0.31`、`github.com/rivo/uniseg v0.4.8-0.20261110175422-3a370411ca06`，并加入 `github.com/atotto/clipboard v0.1.4`。uniseg 是精确锁定的预发布提交，不能称为稳定发行；不据此更改主框架稳定版本策略。表单使用真实光标并覆盖组件样式至 design tokens；应用本身不主动读取剪贴板，接收外层终端的粘贴事件。实际测试见[Tab 工作区报告](testing/results/2026-11-23-tab-workspaces.md)。

2026-11-23 原生复制／搜索：[ADR-0018](adr/0018-native-copy-search-and-host-clipboard.md) 沿用已锁定的 v2 SetClipboard／Sequence 和 x/ansi grapheme 渲染，解析固定 psmux 的受限复制元数据；没有新增或升级生产依赖，也不直接执行原始 VT。OSC52 已发与实际保存分开，应用不主动读取用户剪贴板。

2026-11-23 缩高历史门槛：固定官方 psmux 3.4.0 会丢失缩高移出的历史行，独立补丁候选已有限定验证，但本文件的版本基线与安装哈希未改变。接纳候选须另行记录来源／版本／构建决定，并补齐桌面及资源回归，见[实际报告](testing/results/2026-11-23-resize-history.md)。

2026-11-23 显式终端开发配置：[ADR-0019](adr/0019-explicit-windows-terminal-bundle.md) 允许 `--terminal-bundle` 固定补丁后端＋Microsoft SDK，并在创建／接入时验证实际宿主，保留官方默认路径和失败边界。x/sys v0.49.0 从已有间接依赖改为直接使用，没有升级版本。参见[实际接入报告](testing/results/2026-11-23-terminal-bundle.md)；不宣称跨权限、完整 Windows 或发布通过。

2026-11-23 组重命名切片：沿 ADR-0023 接入组标题 r 的来源弹窗与持久名称／版本，保持 SQLite v4、ui.toml v3 及原 Group/Session/Run 身份；没有依赖或终端所有权变化。实际结果见[报告](testing/results/2026-11-23-group-rename.md)，删除／排序、完整界面接受及发布仍待完成。

2026-11-23 同级组排序：ADR-0023 增补完整兄弟快照／版本核对、归一化交换及异步保存／退出屏障；SQLite v4 与 ui.toml v3 不变，没有依赖或终端所有权变化。[实际报告](testing/results/2026-11-23-group-order.md)单列，Session 手动排序、组删除和整体接受仍未完成。

2026-11-23 删除组切片：[ADR-0024](adr/0024-group-removal-and-member-preservation.md) 细化来源默认取消、默认组保护、包含历史成员的只读影响预览和完整组树／成员版本印记。单事务收纳到默认组后删除子树结构，Session/Run/输出和终端不删；偏好仅清理实际删除 ID，不与数据库宣称原子。SQLite v4、ui.toml v3 和依赖不变，实际范围见[报告](testing/results/2026-11-23-group-removal.md)。后续优先逐屏梳理上游差异、补会话手动排序与完整日常终端流程，最终视觉／真实 agent／资源和发布门槛继续开放。

2026-11-24 会话排序：[ADR-0025](adr/0025-persistent-session-order.md) 接入同组会话的 Shift/Ctrl+↑↓、K/J、+/-，SQLite v5 独立位置／版本及按组流式快照摘要，保留 Tab／原 Run 和输入。旧 v1–v4 事务迁移、只读检查／快照恢复与异步退出屏障单独验证；ui.toml 仍 v3。实际范围见[报告](testing/results/2026-11-24-session-order.md)，整体上游接受、真实 agent、输入／资源及发布门槛不提升。

2026-11-24：[ADR-0026](adr/0026-explicit-session-stop.md) 增加管理 Session 行 `d` 的停止确认，复用固定来源确认样式并默认取消；确认前重新发现并核对原 Session／Run／名称，单次提交，未知结果不自动重放。后端停止和元数据停止确认仍非原子事务；Tab x／UI 退出继续保留进程，显式停止保留逻辑身份／历史。schema v5、ui.toml v3、依赖与 tokens 不变。实现和平台证据见[报告](testing/results/2026-11-24-session-stop.md)，完整接受仍开放。

2026-11-24：[ADR-0027](adr/0027-persistent-workspace-split.md) 将工作区比例纳入 ui.toml v4：0 自动，10–90 手动，键即时保存，拖动中仅预览、结束时保存，丢失松开沿固定来源收尾。与密度／导航／折叠共用串行快照，旧回执不覆盖较新选择；保存失败可见回滚并取消等待退出。v1–v3 不因读取改写，启动模板／SQLite v5／模块依赖／design tokens 不变。[本地／固定来源证据](testing/results/2026-11-24-split-preferences.md)与未执行的 Windows 门槛分开，完整还原和发布仍开放。

2026-11-24：[ADR-0028](adr/0028-explicit-visible-pane-copy.md) 新增管理 V 复制所选原 pane 的新鲜可见页。直接只读捕获不带历史／缓存，原目标前后复核；Manager 委派不读写元数据。显式复制与原生选区事件共享串行 OSC52、独立完成令牌与有界待提交内容，未发送的旧代次取消；只提示发出请求，不声称系统剪贴板保存。依赖／tokens／SQLite v5／ui.toml v4 不变。[本地及固定源证据](testing/results/2026-11-24-visible-copy.md)与 Windows／桌面未执行分别记录，完整体验和发布开放。

2026-11-24：[ADR-0029](adr/0029-native-copy-pointer-gestures.md) 接入原生复制模式内的无修饰左键按下／拖动／释放，经既有 FIFO 使用原 pane 内容坐标；跨控件不转管理手势，模式／尺寸／视图失效取消且不合成释放。协议由固定后端解释，CopyMode 观察不是模式锁；普通终端直接拖选、目标程序鼠标及完整鼠标接受继续开放。[本地证据](testing/results/2026-11-24-copy-pointer.md)与 Windows／实体鼠标未执行分开记账，依赖／tokens／存储不变。

2026-11-24：[ADR-0030](adr/0030-direct-terminal-drag-selection.md) 将未声明 WantsMouse 的实时终端左拖选接入原 pane 的 copy-drag-begin；单击／同格微动不发输入，首次实际运动才交接，仍由后端保存选区与历史。延迟模式帧及观察退出、原锚点、原 FIFO 和可选能力沿[本地报告](testing/results/2026-11-24-direct-drag.md)记账；首次运动即冻结是平台适配，Windows／实体鼠标、程序鼠标和完整体验继续开放，存储／tokens／依赖不变。

2026-11-24：[ADR-0031](adr/0031-program-left-mouse-routing.md) 接入声明 WantsMouse 的实时程序左键路径；原 pane 内容坐标、原 FIFO、跨控件夹取和一个保留释放位置，主动键／粘贴／滚轮／导航／缩放先释放原程序，原生选区仍不合成复制。外部模式／尺寸失效保留未知，不转投；[本地报告](testing/results/2026-11-24-program-mouse.md)不代表 VT／Win32、实体鼠标或完整程序接受，其他按钮／修饰／悬停继续开放，存储／tokens／依赖不变。

2026-11-24：[ADR-0032](adr/0032-persisted-dark-light-ui-themes.md) 接固定 Tokyo Night Dark／Light、主题首行／密度次行和 ui.toml v5 可选 theme；v1–v4 只读载入，显式保存升级，旧读写路径拒绝 v5。整份偏好串行、成功后应用、失败保留旧配色，原 Session/Run 与显式终端属性不变。[本地 20 色／120 帧与旧源码证据](testing/results/2026-11-24-themes.md)单列；System／完整面板、Windows 视觉和发布继续开放，SQLite v5／依赖不变。

2026-11-24：[ADR-0033](adr/0033-observed-system-ui-theme.md) 扩展 System 与 ui.toml v6。合法 COLORFGBG 优先；Windows 无声明时只读当前用户应用主题及事件通知，一个最新观测、一个读取，关闭完成才重建。显示变化不写偏好或终端输入；未知保留上次配色／首次 Dark，设置 r 重试。沿既有 x/sys，不增模块依赖。[本地验证](testing/results/2026-11-24-system-theme.md)与原生通知／桌面未执行分列；完整面板、视觉和发布继续开放。

2026-11-24：[ADR-0034](adr/0034-configured-footer-modes.md) 将来源配置 footer 四模式接入独立 ui.toml v7；旧 v1–v6 只读载入，显式保存升级，零值省略且有效显示为 full，未知值沿来源回退 full。管理焦点采用所选样式，原终端焦点保留黄色模式与 F6。新增显示 tokens，无新进程／依赖／数据库 schema。[本地及固定来源验证](testing/results/2026-11-24-footer-modes.md)单列，精确 RGB 差异、Windows 和完整面板接受开放。

2026-11-24：[ADR-0035](adr/0035-pinned-source-display-colors.md) 在 stable v2 的 styles 组合入口使用 token 显示副本，固定 Dark accent 与 Light dim 两个已测 TrueColor 输出，作者 20 色不改。不增加／降级模块，也不复制 termenv 转换代码；锁定模块的转换链只用于诊断。[20 角色＋6 组合精确对照](testing/results/2026-11-24-source-colors.md)已通过，16／256 色降级、Windows 实机／恢复和整帧视觉继续开放。

2026-11-24：[ADR-0036](adr/0036-framework-color-profile-display.md) 将已有 colorprofile v0.4.3 提升为直接依赖以接框架能力事件，模块版本／集合和 go.sum 不变，不新增检测器、轮询或旧库转换代码。TrueColor／ANSI256／ANSI／ASCII 的[真实 v1/v2 渲染器内存输出](testing/results/2026-11-24-color-profiles.md)共 120 项固定角色精确一致；有限模式不发 RGB 默认色请求。ui.toml v7／SQLite v5 不变，真实 Windows 调色板／恢复、完整交互和发布仍开放。

2026-11-24：[ADR-0037](adr/0037-directory-pickers-and-bounded-recents.md) 新增纯 Go 目录匹配模块 [sahilm/fuzzy v0.1.3](https://github.com/sahilm/fuzzy/releases/tag/v0.1.3)，固定提交 `8aadc77d46cf09f5dc529d41358a94a24516c0b6`／MIT。稳定排序沿来源，锁定校验和与原样许可；没有升级既有模块或引入旧 Charm 依赖。新增 go.sum 中 godebug v1.1.0 仅为该库测试依赖校验；最近目录使用既有 TOML，独立缓存 v1 不改变 ui.toml v7／SQLite v5。实际范围见[报告](testing/results/2026-11-24-directory-pickers.md)。

2026-11-24：[ADR-0038](adr/0038-program-mouse-buttons-and-motion.md) 沿锁定 Bubble Tea 2.1.2 事件和固定 psmux pane-mouse 增加程序按钮／修饰；不升级模块或复制 Rust。独立 Mouse 能力和既有选区 Pointer 分开，悬停至多一个已接受／一个最新位置，无定时器。固定后台修饰悬停 gate／旧宿主 record bypass 的限制见[本地报告](testing/results/2026-11-24-program-mouse-buttons.md)；原生程序处理仍待验，tokens／schema 不变。

2026-11-24：[ADR-0039](adr/0039-launch-dialog-environment-overrides.md) 通过既有 textinput／JSON／Launch.Validate 接入临时 Env 数组，不引入库 API 或依赖；五字段布局复用原 tokens。ResolveLaunch／平台环境继承及解析守卫不改，TOML 模板只读、ui.toml v7／SQLite v5／配置 v1 均不变。[本地 UI／布局证据](testing/results/2026-11-24-launch-environment.md)与真实子进程／原生兼容分别记账。

2026-11-25 单通道鼠标：[ADR-0040](adr/0040-verified-conpty-single-mouse-channel.md)仅更新显式开发 bundle 的 psmux 固定哈希及该选择的环境策略，SDK／Cargo／Go模块版本不变。Win32、VT、wheel与原生后端测试见[实际复验](testing/results/2026-11-25-single-mouse-channel.md)；默认系统宿主旧错误、实体硬件、混合读取器、资源与发布仍开放。

2026-11-26 显式协作切片按 [ADR-0045](adr/0045-explicit-message-outbox-and-owned-paste.md)采用既有 SQLite 事务 outbox、条件领取与原生粘贴／UI FIFO，无新增模块、进程或外部代码复用。metadata.sqlite3 升级 v6 并沿用 DELETE/FULL；ui.toml 保持 v7。多客户端全局仲裁、自动消费和完整阶段接受继续开放。

2026-11-26 通信边界进一步按 [ADR-0046](adr/0046-backend-only-message-delivery.md)明确为后端／CLI：撤销前端 m 确认及 UI writer 耦合，复用认证 one-shot send-paste 与原生控制队列屏障。原有库、SQLite v6、ui.toml v7 不变，TUI 不参与协议建单或投递确认。

2026-11-26 后端回复：沿用既有 Go／SQLite 依赖，按 [ADR-0047](adr/0047-run-bound-inbox-and-structured-replies.md)事务升级 metadata schema v7，新增随机 capability 摘要和单份关联结果；不新增网络协议服务、Host、SDK 或 UI 依赖。凭据文件不在数据库备份中；实际验证另见[报告](testing/results/2026-11-26-structured-replies.md)。

2026-11-26 领取基础：按 [ADR-0048](adr/0048-exclusive-processing-claims-and-uncertain-recovery.md)沿用 SQLite 立即写事务、唯一约束和现有私有文件发布逻辑，升级 metadata v8；没有新增库、中间件、Host 或前端依赖。租约到期保留不确定，不套用通用自动重投策略，证据见[报告](testing/results/2026-11-26-task-claims.md)。

2026-11-27 工作台入口按 [ADR-0055](adr/0055-scoped-workbench-instance-and-owned-window.md)使用现有 x/sys/windows 和 Win32 命名 mutex／message-only 窗口；仅传递窗口恢复信号，不增加依赖、常驻进程或数据库迁移。它与 M3 后台任务通信、消费仲裁分别接受。

2026-11-27：[ADR-0062](adr/0062-bounded-warm-session-switch.md) 允许 UI 进程内四个原 Run／512 KiB 总保守计费的末帧，独立复制且不写盘；仍只有一个活动终端连接。缓存先显示只读旧观察，控制身份必须重新核验。连接优先于可选采样／轮询，未新增依赖或数据库。计费边界不是完整 RSS 预算。

2026-11-27 可选原生恢复：[ADR-0064](adr/0064-explicit-agent-recovery-execution.md) 使用现有 Go／SQLite／后端依赖接通 v1 声明与显式新 Run，无 SDK、服务或新增模块。SQLite 当前 v11，事务迁移旧每 Session 启动名称／程序至每 Run 快照；每 Session 最近完整启动描述、恢复声明与当前尝试分别有界，历史正文仍由 Agent 管理。实际范围见[专项报告](testing/results/2026-11-27-agent-recovery-execution.md)。

2026-12-01，[ADR-0079](adr/0079-reviewed-session-deletion.md)在现有 Go／SQLite 上新增 Session 逻辑删除，不引入依赖、服务或后台缓存。main metadata v12，v1–v11 事务迁移；删除标记、凭据撤销及待办失效同事务，后端停止另行复验。普通历史／输出保留，只从当前列表和恢复移除；Alpha 3 仍为 v11，更新合同拒绝跨格式程序互换。实际证据见[报告](testing/results/2026-12-01-session-deletion.md)，Windows／Agent 原生验证尚未执行。


2026-12-13：普通构建与 `transportv2runtime` 共同选择固定 v2 runtime，详见 [ADR-0098](adr/0098-default-v2-terminal-runtime.md)。跨 runtime 仍需完整包，不绕过仅程序更新／回退检查。未新增或升级依赖。

2026-12-14：[ADR-0112](adr/0112-retained-terminal-views.md)按流畅性优先取消 UI 末帧 512 KiB 总计费，默认 v2 最多十个后台持久客户端加当前活动客户端；后台降低取屏频率，UI 输入仍只属于活动 Session。协议和连接内防护不变，无新依赖／数据迁移；完整内存与 Windows 资源成本另测。

2026-12-15：[ADR-0113](adr/0113-native-shell-history-completion.md)新增随 exe 原样嵌入的 PSReadLine 2.4.5 官方包（BSD-2-Clause，234360 字节，固定 SHA256 见复用清单），用于新建普通 PowerShell 的原生编辑。Go 模块、psmux pin 和数据格式不变；首次按版本离线展开到用户缓存，不新增常驻进程，不重复保存命令历史。
