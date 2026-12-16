# M0 源码复用清单

2026-12-15 ADR-0114：仅通过 Context7 阅读 iTerm2 Profiles General 与 Menu Items 公开文档，参考选择命名配置后用命令／目录新建 Tab 的行为。未复制 iTerm2 产品源码、添加第三方依赖或迁移其许可证；产品实现独立使用既有 TOML／Bubbles／Bubble Tea／Lip Gloss API。来源与范围见 [ADR](adr/0114-terminal-profiles.md)。

2026-12-03 ADR-0081 续查：原样构建 Alpha 6 携带的固定 psmux-source.zip（108 成员 SHA256 均未改）仅作本机诊断，不迁入 Rust 产品代码／二进制或更新依赖。Go overlay 探针独立编写，不编入产品，原 psmux MIT 许可保持；来源／构建哈希／字节与 Windows 边界见[报告](testing/results/2026-12-03-idle-terminal-stream.md)。

2026-12-03 ADR-0094：下载修复只使用已固定 Go 1.27.4 的 net/http、context、time、sync 等标准 API；测试增加标准 testing/synctest。核对固定本机标准库源与官方文档、RFC 9110 Retry-After，独立实现，不复制第三方更新库或产品源码、无新模块依赖；Go 标准库原有许可范围保持。来源与边界见[ADR](adr/0094-bounded-update-retries-and-progress-deadlines.md)及[验证报告](testing/results/2026-12-03-updater-resilient-downloads.md)。

2026-12-03 ADR-0093：仅研究 iTerm2 固定 `c9b64756bb9968d2e6404961153e9f26634c8c70` 的通知／活动／触发器／Agent hooks（COPYING 指明实际 GPL v3），以及 Codex `rust-v0.173.0`／`fcff6f6317b59220fa4a928b10c8f75cc706960d` 的表单／通知源码（Apache-2.0）。未复制其产品源码、添加依赖或修改用户 hook。Go 签名独立实现；夹具来自真实 CLI 的无凭据受控运行，原输入／路径被置空。固定 psmux MIT parser 仅在本地 probe 复用，12 个源成员及 capture/live_parser 相关文件与已公开 source ZIP 匹配。版本、许可、成员 SHA256 与执行边界见[报告及来源](testing/results/2026-12-03-codex-form-reminders.md)。

2026-12-01 ADR-0083：只阅读固定 WezTerm `b65608c35ff43c8cc746945b48f1f6d96472e116` 的 OSC 8 recipe／open-uri 文档与 VS Code 1.106.3 `bf9252a2fb45be6893dd8870c0bf37e2e1766d61` 的链接 adapter／local detector，借鉴目标、识别、格范围与打开职责分离。本地 Go 适配独立实现，未复制 Lua／TypeScript 产品源码、增加依赖或修改 psmux。两仓库 MIT，来源／SHA256／完整许可见[证据](testing/results/2026-12-01-markdown-click-fix-evidence/upstream.json)，实现与边界见[报告](testing/results/2026-12-01-markdown-click-fix.md)。

日期：2026-11-21。范围：首批选择性迁入，**不是完整 fork，也不是 M0 全部验收完成**。

这次已将五个派生源码文件接入可构建的产品代码。路径、固定提交、上游原始文件 SHA-256 和原文许可校验值另存于[机器可读清单](../third_party/reuse-manifest.json)。实际验证见[迁入报告](testing/results/2026-11-21-m0-source-migration.md)，运行方式见[开发指南](M0_DEVELOPMENT.md)。

## 1. 上游快照与许可

| 来源 | 固定提交 | 保留材料 |
| --- | --- | --- |
| [Agent Deck](https://github.com/asheshgoplani/agent-deck/tree/80494e527393b7ead00da30018e6ee7e60e9d7a0) | `80494e527393b7ead00da30018e6ee7e60e9d7a0` | [MIT LICENSE 原文](../third_party/agent-deck/LICENSE)，Copyright (c) 2025 Ashesh Goplani |
| [Agent Manager](https://github.com/wainmann/agent-manager/tree/cc88464dfb6de59933ad3ff7246d987472e14beb) | `cc88464dfb6de59933ad3ff7246d987472e14beb` | [Apache-2.0 原文](../third_party/agent-manager/LICENSE)与 [NOTICE 原文](../third_party/agent-manager/NOTICE)，Copyright 2026 Yoan Wai and the agent-manager contributors |

原始 LICENSE / NOTICE 按字节复制并核对。派生文件头包含来源、固定提交、版权、许可位置与修改说明；[第三方归属声明](../THIRD_PARTY_NOTICES.md)集中列出这些信息。项目原创部分的整体许可证仍由 O-010 跟踪；没有擅自把整个仓库改为某个上游的许可证。

## 2. 实际迁入文件

| 本项目文件 | 上游文件／函数 | 保留与改造 |
| --- | --- | --- |
| [internal/ui/styles.go](../internal/ui/styles.go) | Agent Deck 同名文件；`darkColors`、`initStyles` 的适用子集、`MenuKey` | 保留 Tokyo Night 主色、选中行、标题与紧凑键位提示；改为 Lip Gloss v2 和局部主题对象，去除品牌、账户与工具状态耦合 |
| [internal/ui/home_view_frame.go](../internal/ui/home_view_frame.go) | Agent Deck 同名文件；`renderPanelTitle`、精确宽高 helper、双栏／上下／单列布局 | 保留自适应空间分配和对齐思路；连接独立模型，迁移 `View() tea.View` / `AltScreen`，移除旧 renderer 控制、系统信息面板和内嵌终端；短窗口重新约束高度 |
| [internal/ui/home_view_list.go](../internal/ui/home_view_list.go) | Agent Deck 同名文件；`renderSessionList` 的可视范围与上下数量提示 | 保留有界列表渲染、string builder 和溢出提示；改为扁平 Session/Run 行，不继承分组树、远程、品牌注册和忙闲推测 |
| [internal/ui/cellwidth.go](../internal/ui/cellwidth.go) | Agent Deck 同名文件；`cellTruncate` | 迁入 keycap emoji 测量／截断修复，使行宽计算与实际截断使用相同口径；只保留需要的函数 |
| [internal/backend/psmux_contract.go](../internal/backend/psmux_contract.go) | Agent Manager `internal/tmux/platform_windows.go`；`parsePsmuxVersion`、`splitVersion`、`sessionRoute`、`startSession` 的 argv 部分、`commandEnv` | 保留 psmux 自身版本行解析、按 session 路由、直接启动与 no-warm 思路；改为严格 3.4.0 开发合同、独立配置／目录和通用 executable/args，移除品牌与常驻 PowerShell 包装 |

源码是从上述函数**选择性改编**，不是把整个上游文件原样复制后宣布可运行。UI 表单、分组、搜索、主题切换、鼠标、远程、worktree、账户、模型配置、成本统计与编排系统没有随之迁入。

上游完整文件永久链接：

- Agent Deck：[styles.go](https://github.com/asheshgoplani/agent-deck/blob/80494e527393b7ead00da30018e6ee7e60e9d7a0/internal/ui/styles.go)、[home_view_frame.go](https://github.com/asheshgoplani/agent-deck/blob/80494e527393b7ead00da30018e6ee7e60e9d7a0/internal/ui/home_view_frame.go)、[home_view_list.go](https://github.com/asheshgoplani/agent-deck/blob/80494e527393b7ead00da30018e6ee7e60e9d7a0/internal/ui/home_view_list.go)、[cellwidth.go](https://github.com/asheshgoplani/agent-deck/blob/80494e527393b7ead00da30018e6ee7e60e9d7a0/internal/ui/cellwidth.go)。
- Agent Manager：[platform_windows.go](https://github.com/wainmann/agent-manager/blob/cc88464dfb6de59933ad3ff7246d987472e14beb/internal/tmux/platform_windows.go)。

## 3. 新写的连接代码

| 位置 | 责任 |
| --- | --- |
| [internal/session](../internal/session/) | 独立 Session / Run / backend 身份，启动参数合同，目标 cwd/PATH 解析；不依赖任何 agent 品牌 |
| [internal/cli](../internal/cli/) 与 [cmd/asd](../cmd/asd/) | 开发入口、显式参数边界、命令用法、按完整 ID 寻址、结构化屏幕快照输出 |
| [internal/ui/model.go](../internal/ui/model.go) 与 [text.go](../internal/ui/text.go) | v2 事件、异步列表／选中预览、取消、迟到结果拦截、全屏交接、控制序列清理；不把预览作为 VT 仿真器 |
| [internal/backend](../internal/backend/) 中其他文件 | 私有配置、命令执行、元数据／pane 身份重验、有界输出与错误、预览、attach、精确停止／失败清理、已知参数改写拒绝 |
| [cmd/asd-fixture](../cmd/asd-fixture/) 与各包测试 | 可控参数／cwd／指定测试环境值／输入回显；单元和假后端子进程合同测试 |

ASMGR 与 AoE 本轮没有迁入源码。psmux / tmux 作为外部程序，完整源码、发行二进制没有包含在本仓库中。2026-11-23 新增下述 psmux 实验补丁片段，不应用于产品依赖。

## 4. v1 → v2 已做的工作

- 编译依赖锁定 Go 1.27.4、Bubble Tea 2.1.2、Lip Gloss 2.1.1 与 x/ansi 0.11.9；完整传递依赖见 [go.mod](../go.mod) / [go.sum](../go.sum)。
- `View()` 返回 `tea.View`，通过 `AltScreen` 声明管理画面，不复制上游 v1 手动终端控制和 renderer。
- 只用 v2 `KeyPressMsg` 处理管理按键；`KeyReleaseMsg` 和粘贴内容不重复触发操作。
- 使用 `tea.ExecProcess` 交接前台终端，返回后继续管理；外部结束调用 `Model.Close()` 取消读取。
- 颜色改为 v2 可用的 `color.Color`；宽字符和 emoji 的布局与截断有边界回归。
- Bubbles 本切片没有用到，因此没有引入。不存在靠继续运行整套 Charm v1 来绕过迁移的依赖。

这些改动有局部自动化和构建证据，不能代替 Windows 输入法、真实字体、全屏交接、终端恢复或视觉接受。

## 5. 后续维护

保留这里的初次迁入提交和上游哈希；后续修复说明它影响哪一个派生函数与回归场景。需要从上游回迁时，先比较固定快照与新提交，再把相关改动移到本项目模型，不同步无关应用功能。更新来源或新增派生文件时同步文件头、机器清单、归属声明和 Feature Ledger。

2026-11-21 的原生 Windows 复跑修正了派生函数 `parsePsmuxVersion`：识别稳定发行版附带的括号构建来源，仍固定自身版本 3.4.0，并保留 CRLF／预发布／仅兼容版本行的回归。上游来源及原文件哈希没有改变；本地修复与真实执行见[原生 Windows 报告](testing/results/2026-11-21-m0-native-windows.md)。后端 pane 定位和 fixture 故障构造的修正也在该报告逐项说明。

本清单不代替发行物 SBOM 或全部 Go 依赖许可审计。实际打包时还需按发行物收集直接／间接依赖的许可证，解决原创整体许可证，并完成 Windows 与发布验证。

2026-11-22：派生调色板从 styles.go 移到 [design_tokens.go](../internal/ui/design_tokens.go)，新增文件头及机器清单条目保留相同上游快照和 source SHA。响应式尺寸、间距与标记集中管理，styles.go 组合角色样式；默认值不构成新视觉方案接受。Go 后端命令 helper 与资源采集脚本 process helper 仅拆文件以满足 500 行限制，无行为扩展；见 [本轮报告](testing/results/2026-11-22-m1-config-tokens.md)。

2026-11-22：派生 home_view_frame.go 增加历史视图路由、历史计数、h 帮助提示；历史状态／详情是本地连接代码，继续复用既有 token 和角色样式，不引入新上游源或依赖。尺寸／宽字符回归与 Windows 局部检查见[历史 UI 报告](testing/results/2026-11-22-m1-history-ui.md)。

2026-11-23：按 ADR-0016 新增选择性改编：`workspace_view.go` 取自固定 Agent Deck `home_view_frame.go` 的圆角终端框与精确尺寸思路，以及 `split_config.go` 的 35%／18%／8 列默认几何；`launch_dialog.go`、`launch_dialog_view.go` 取自同提交 `newdialog.go` 的居中宽度、表单焦点与圆角覆盖布局。原始 SHA-256 已写入机器清单。Tab / Session / Run 绑定、串行输入、连接取消和通用 CLI 字段属于本项目连接代码；没有迁入上游 agent／worktree 业务。此前“未迁入表单”的表述描述首轮切片，当前只新增本段列出的通用表单子集。比例拖动、列表密度和分组搜索仍未迁入。

Bubbles 2.2.2 textinput 通过模块使用，未复制组件源码。v2 表单使用真实光标并将样式覆盖到 design tokens；runewidth、uniseg 及 clipboard 的传递依赖变化见 TECH_STACK。上游只作为固定来源，不使用其 v1 依赖，也不以这次迁入声明完整视觉还原。

2026-11-23：`workspace_split.go` 从相同固定提交的 `split_config.go` 选择性改编百分比夹取、5% 调整、鼠标 X 到比例的向下取整、2 列抓取容差与短暂反馈。数值经 design_tokens.go，v2 事件串接和单一提示计时器为本地改造；仅管理焦点截获比例键，终端操作符保持原样。比例只存当前 UI 内存，未迁入上游隐式写 config.toml；这是与原体验的明确差异，延续本项目当前配置只读边界。原始哈希和新目标文件已加入机器清单。

2026-11-23：`workspace_view.go` 继续从已记账的同一 `home_view_frame.go`／`split_config.go` 改编上下与单列管理布局、百分比与列表高度下限；Tab 终端焦点保持展开，原生框额外保留 3 行内容。断点与尺寸全部经 design tokens；没有新增来源或依赖，未声称迁入所有内嵌状态分支。见[实际报告](testing/results/2026-11-23-workspace-responsive.md)。

2026-11-23：`workspace_mouse.go` 从固定 `home.go`／`handleMouse` 选择性改编单击选择、同条目双击激活和分隔符优先，500ms 阈值进入 design_tokens.go。完整 Session/Run、共享扁平列表窗口、v2 鼠标消息及 Tab 打开为产品适配；不复制 group／agent 业务。新增来源哈希和目标文件见机器清单，实际双 shell 证据见[报告](testing/results/2026-11-23-workspace-list-mouse.md)。

2026-11-23：`workspace_scroll.go` 从固定 `home.go` 的区域滚轮路由选择性改编，沿用 MIT／版权及相同原始 SHA；新增目标已记入机器清单。后端改用固定 psmux 的语义 pane-scroll 与原生历史而非复制本地历史，v2 事件／产品几何／有界 FIFO 为本地适配；Rust 源码仅核对内部协议，未复制实现。见[实际报告](testing/results/2026-11-23-workspace-scroll.md)。

### 2026-11-23 默认侧栏卡片

继续从固定 Agent Deck `80494e527393b7ead00da30018e6ee7e60e9d7a0` 的 `internal/ui/embedded_sidebar.go`（MIT）适配默认 compact 卡片、28 列退化、`▶`／`┃` 标记、surface 高亮与共享行高测量；目标为 `workspace_sidebar.go`、`home_view_list.go`、`workspace_mouse.go`、`design_tokens.go` 和 `styles.go`。默认 compact 的依据另核对 `internal/session/userconfig.go`；精确 SHA-256／Git blob 见[实际报告](testing/results/2026-11-23-workspace-sidebar-cards.md)。仅保留本产品 Session/Run、终端观察与程序文件名；未迁入分组、品牌、agent 状态猜测、其他密度设置或配置写入。逐文件登记在 `third_party/reuse-manifest.json`。

### 2026-11-23 四种侧栏密度与设置

固定 Agent Deck `80494e527393b7ead00da30018e6ee7e60e9d7a0`（MIT）的 `embedded_sidebar.go` 继续适配 full／compact／minimal／auto、元信息有界换行和共享测量；`settings_panel.go`、`hotkeys.go` 适配密度顺序、radio 标记／下划线、设置圆角／配色、S、左右／h/l、Space 即时调整和 Esc/S 返回，全部经 tokens。目标文件包括 `sidebar_settings.go`、`workspace_sidebar.go`、`workspace_keys.go`、`styles.go` 和 `design_tokens.go`；JSON 逐文件清单已更新。独立 ui.toml 格式／有界临时文件发布与异步串行保存为本产品实现，不搬用上游整个配置写入或其他业务设置。来源 Git blob／SHA-256 与本轮 Windows 证据见[报告](testing/results/2026-11-23-sidebar-density-preferences.md)。

## 实际帧几何对照补充（2026-11-23）

继续使用相同固定 Agent Deck 来源和 MIT 许可，没有新增源或依赖。`workspace_view.go`／`design_tokens.go` 对齐实际 `home_view_frame.go` 的终端框与页脚行带；设置外宽改为 66，新建外宽改为 86，以适配 v1／稳定 v2 的 Width 语义差异。`launch_dialog.go`／`launch_dialog_view.go` 保留 `newdialog.go` 的普通／首次上下 padding 2／1，并在打开时固定首次状态。窄窗帮助选择为产品有界适配，继续保留 F6 和通用终端输入归属。原 source SHA 未改变；机器清单更新修改点，实际原始单元格、失败和 Windows 前后图见[报告](testing/results/2026-11-23-upstream-visual-comparison.md)。不将上游 v1 构建作为产品依赖，也不宣称完整视觉接受。

2026-11-23 Tab 排序：`workspace_order.go` 与 `workspace_tabs.go` 的 View ID 顺序调整、固定可见槽位与输入归属保护为本产品实现；固定上游没有该 Tab 栏，不新增第三方来源或依赖。已有派生 `workspace_mouse.go`／`home_view_frame.go` 只接入产品导航与帮助，原始 source SHA 不变，见[排序报告](testing/results/2026-11-23-tab-order.md)。

2026-11-23 原生复制／搜索：核对固定 Agent Deck `embedded_terminal.go` 的 OSC52、容量／最新待处理语义，以及固定 psmux 3.4.0 来源 `20aa1d7254ee93f64dafa059ef89341d9767470a` 的 copy-mode、布局选区／光标／命中／提示与 clipboard_osc52 协议。Go 适配、渲染和跨 Tab 事件桥自行实现；没有复制 Rust、引入上游 VT 或新的 Go 依赖。既有派生 `design_tokens.go`／`styles.go`／`home_view_frame.go` 增加角色与帮助；原文件哈希／归属不变，来源核验与必要差异见[报告](testing/results/2026-11-23-native-copy-search.md)。

2026-11-23 缩高历史诊断：新增[实验补丁及公开 parser 用例](../tools/experiments/psmux-resize-history/)，基于 psmux `20aa1d7254ee93f64dafa059ef89341d9767470a` 的 `crates/vt100-psmux/src/grid.rs`；唯一源修改、原始 1604 个文件指纹和构建证据见[报告](testing/results/2026-11-23-resize-history.md)。补丁上下文归属 psmux／vt100，原样 MIT 及版权已收集，机器清单列为 diagnostic_artifacts。完整源码／二进制未迁入，产品／安装依赖未应用该补丁；不得将其当作官方 3.4.0 发行物。

2026-11-23 本地会话搜索：从固定 Agent Deck 的 `internal/ui/search.go` 和 `internal/session/discovery.go` 选择性迁入本地弹窗、结果窗口和 Unicode 子串容错排序；目标为 `session_search.go`、`session_search_view.go`、`session_search_match.go` 与 design tokens。保留 MIT／版权、原文件 SHA 与 Git blob，按稳定 v2 适配真实光标和 total-width 语义；不迁入 Recall／全局搜索、分组／cwd 或推断 agent 状态。当前作用域 Session/Run、输入排空及发现替换时清除选择属于本产品连接规则。上游 v1 Bubbles 默认 placeholder 240 仅作为样式参考，生产仍使用 v2.2.2。来源、必要差异与原生证据见[本地搜索报告](testing/results/2026-11-23-session-search.md)和 ADR-0020。

2026-11-23 重命名：选择性改编同提交 `internal/ui/group_dialog.go`（SHA-256 `0951f9efb6ed7d2cb6cf940fc476bb457f934cfb95bcc45f80c5e9cd6a003676`）的预填、CursorEnd、Enter／Esc 与居中六行内容，`styles.go` 的紫色／surface／padding；`home.go` 管理 r 是键位参考。目标为 `session_rename.go`、`session_rename_view.go`、tokens 和 styles；v2 的 total-width、真实光标、中文文案、长度和窄窗裁切是明确适配。SQL 显示名／版本、旧 Run 拒绝、输入排空和异步发现处理属于本产品逻辑。未修改上游组件的合成帧实测为 120／63／49 列窗口下 46／46／41 列外宽、10 行高；不把来源在 27×10 的溢出迁入产品。精确来源 blob／哈希、沙箱范围与实际证据见[重命名报告](testing/results/2026-11-23-session-rename.md)。

2026-11-23 默认分组导航：按 ADR-0022 继续选择性适配固定 Agent Deck 的 home.go／home_flatitems.go 导航与 home_view_list.go renderGroupItem、embedded_sidebar.go 完整／紧凑 gutter、styles.go 的组角色；目标为 sidebar_navigation.go、sidebar_group_view.go、workspace_sidebar.go 及 tokens/styles。机器清单记录逐文件 SHA，原 MIT 版权延续。只迁入一个隐式默认组，不迁入上游持久组树、远程或 agent 状态。独立 ui.toml v2、串行快照保存与混合行高窗口是本产品连接逻辑。实际来源渲染、本机／Windows 模型及新桌面缺口见[报告](testing/results/2026-11-23-sidebar-navigation.md)。

2026-11-23 大写 S 诊断：既有 Ultraviolet 固定依赖的控制台读取文件仅通过临时精确副本／modfile／overlay 插入一处日志调用，主模块、缓存与产品输入逻辑均未修改。该诊断源码和 MIT 许可独立登记，不计入 UI 新迁入功能或发布依赖变更，见[报告](testing/results/2026-11-23-uppercase-s-diagnosis.md)。

2026-11-23 持久自定义组：ADR-0023 从同固定 Agent Deck 提交选择性改编 `internal/session/groups.go` 的名称清理，以及 `group_dialog.go`／`home.go` 的 g 上下文、根组／子组、名称／默认目录字段、Tab／↑↓ 和 M 选择目标组。目标为 `internal/session/group.go`、`internal/ui/group_dialog.go`、`group_dialog_view.go`，既有组标题／导航／卡片延伸为嵌套树。14 单元格标签、响应式字段、紫色框、accent 模式／选项和灰色占位均经 v2／tokens 适配。稳定 ID、SQLite v4、成员 CAS、事务快照、ui.toml v3 和输入排空是本产品连接规则；来源的路径补全／最近目录下拉、远程／worktree、组改名／删除／重排未随本切片迁入。来源 SHA／Git blob 见[报告](testing/results/2026-11-23-custom-groups.md)及机器清单；MIT 与原版权保持。

分组来源复验：通过最小 TestMain／overlay 在隔离环境实际调用同固定 GroupDialog，保留 15 来源帧及源码 SHA；未迁入该 helper 或上游原 TestMain 清理。产品 v2 中文占位显示适配仅移除空 View 的生成 NUL，不改依赖或输入。来源／产品必要差异和实际 Windows 界面见[后续报告](testing/results/2026-11-23-groups-desktop.md)。

2026-11-23 组重命名：继续适配同固定 group_dialog.go 的 ShowRename／GroupDialogRename（仅名称、预填和 CursorEnd，重置隐藏目录焦点）及 home.go 的组标题 r；group_dialog.go／group_dialog_view.go 接入，与 session_rename_view.go 共用六行内容与 tokens。稳定 ID 使祖先展示路径动态更新，不迁入上游基于路径改写所有成员／子组／折叠键的存储方式。完整组快照／版本 CAS 与回执合并为本产品逻辑；来源哈希、三帧几何和实际验证见[报告](testing/results/2026-11-23-group-rename.md)。无新依赖，MIT 声明保留。

2026-11-23 同级组排序：从相同固定 Agent Deck 提交适配 home.go 的八种管理别名、组身份选择与显式保存语义，以及 session/groups.go 的 moveGroupAmongSiblings 同父过滤、ordinal 归一化与交换。目标为 ui/group_order.go 及 store/group_order.go；组 ID／SQLite CAS、默认组保留首位、版本和异步退出／错误屏障为本产品规则。来源实际执行与必要差异见[报告](testing/results/2026-11-23-group-order.md)，MIT 头和机器清单同步；来源 Session／remote 排序不随此切片迁入。

2026-11-23 删除组：同固定提交的 confirm_dialog.go／home_keys_dialogs.go 的默认 Cancel、红框／黄警告、按钮和 d/y/n/方向键，以及 home.go／session/groups.go 的默认组保护、子树删除和成员收纳语义，选择性适配到 ui/group_removal*.go、store/group_removal.go 与 tokens/styles。九对实际来源／产品组件帧保留外宽及来源留白，中文换行造成一至两行高度差；完整作用域预览印记、离线逻辑成员、SQLite 事务及偏好保存屏障为产品规则。来源 SHA／blob、MIT 和实际范围见[报告](testing/results/2026-11-23-group-removal.md)及机器清单；没有迁入来源路径身份或终端停止行为。

2026-11-23 帮助还原：从同固定 Agent Deck 提交的 help.go 选择性迁入五键／全部、分区键列、滚动／关闭与首尾页布局，cellwidth.go 的宽度规则转为 v2 外宽。目标为 help_overlay.go／help_overlay_view.go 和 tokens/styles；通用 CLI／Tab 命令说明为本产品范围，未显示不支持的 agent／账户／远程入口。中文按单元格换行、来源末页空行和每个内部背景单元格实际复验；原生、前后桌面与必要差异见[报告](testing/results/2026-11-23-help-parity.md)。固定 SHA、MIT 与机器清单同步，完整体验及事件矩阵仍开放。

2026-11-23 底栏／粘贴：从同固定提交的 home_view_frame.go／insert_mode.go 选择性适配默认 full、宽度分级、键／说明角色、右侧退出锚点及黄色模式／活动目标；目标为 workspace_footer.go 与既有 tokens/styles。固定 help.go 的 Paste 标记按键实际关闭帮助，v2 PasteMsg 对应整段消费并关闭。保留 F6／Tab 和通用终端文案适配；不引入 v1 依赖。作者 #7aa2f7 保持不变，实际 v1／v2 红通道 121／122 序列化差异单独记录。来源 SHA、MIT、精确目标和[来源／原生／桌面报告](testing/results/2026-11-23-footer-input-parity.md)同步；整体体验仍未接受。

2026-11-23 主界面角色：同固定 embedded_sidebar.go 的选中／活动卡片将嵌套缩进纳入整行 surface，home_view_frame.go 的终端蓝色、悬停／拖动蓝色粗线迁到既有 workspace_*、tokens。产品稳定组、F6 焦点及 transient hover 为明确适配，不迁入来源 group 数据或 v1 依赖。27 组卡片／四种分隔符的实际组件和 72 个产品状态帧见[报告](testing/results/2026-11-23-main-screen-parity.md)；桌面驱动受阻与来源测试隔离警告／审批拒绝均保留，没有整体接受结论。

2026-11-24 长字段适配：既有固定 Agent Deck `80494e527393b7ead00da30018e6ee7e60e9d7a0`／MIT 的 newdialog.go、group_dialog.go、search.go 派生视图改用共享输入尺寸／光标入口；`input_view.go` 的重算和 keycap 显示投影是本项目稳定 v2 适配，没有新增上游源码或依赖。原来源哈希／版权不变，实际范围见[报告](testing/results/2026-11-24-long-fields.md)。

2026-11-24 Session 排序：从同固定 Agent Deck `80494e527393b7ead00da30018e6ee7e60e9d7a0`／MIT 的 home.go 键分派和 groups.go MoveSessionUp/Down 的同组交换／归一化选择性改编至 `internal/ui/session_order.go`／`internal/store/session_order.go`；无父子 Session 或归档业务迁入。SQLite v5、CAS 摘要／版本、平铺槽位与异步退出屏障是本产品适配。来源哈希与六状态实测见[报告](testing/results/2026-11-24-session-order.md)，无生产依赖变化。

2026-11-24 显式停止：ADR-0026 从同固定 Agent Deck `80494e527393b7ead00da30018e6ee7e60e9d7a0` 的 `internal/ui/confirm_dialog.go` 选择性改编默认取消、左右按钮／h/l/Tab、红框与警告布局至 `session_stop.go`／`session_stop_view.go`；MIT 原版权保持。产品停止保留历史、核对完整原 Run、输入排空、单次回执与窄窗审阅门槛独立实现。固定来源五导航状态与平台证据见[报告](testing/results/2026-11-24-session-stop.md)；不迁入上游删除注册、容器／worktree 或 v1 依赖。

2026-11-24 比例持久化：ADR-0027 继续改编同固定 Agent Deck `80494e527393b7ead00da30018e6ee7e60e9d7a0` 的 split_config.go，并选择性适配 home_keys_main.go 的拖动结束、无按钮松开／移动收尾；目标 workspace_split.go 保留 MIT 原版权。来源写 preview_pct 到主配置，产品用互补 sidebar_percent 和独立 ui.toml v4，沿既有串行快照／失败可见合同。不迁入 source 主配置模型或 Charm v1。来源精确 SHA、七状态及本地范围见[报告](testing/results/2026-11-24-split-preferences.md)。

2026-11-24 长卡片修正：同固定 Agent Deck `80494e527393b7ead00da30018e6ee7e60e9d7a0` 的 embedded_sidebar.go／cellwidth.go 已登记 MIT 来源继续适用；workspace_sidebar.go 恢复首行 fitCellWidth 的空尾裁切与元信息独立末行省略。源组件与裁切／换行八状态见[报告](testing/results/2026-11-24-long-cards.md)；产品冲突身份后缀、背景末格填齐、通用程序标签为明确适配。session_title.go 仅增加内部尾符参数保留既有其他标签策略，路径标签修正不迁入源码品牌／agent 状态或新依赖。

2026-11-24 可见页复制：ADR-0028 选择性改编同固定 Agent Deck `80494e527393b7ead00da30018e6ee7e60e9d7a0`／MIT 的 pane_copy.go 规范化和所选会话复制意图，home.go／hotkeys.go 的 V 为键位参考，tmux_capture.go 仅核对新鲜捕获参数。目标 workspace_visible_copy.go 保留原版权。Manager 原 pane 核对、编码／字节边界、取消和串行请求令牌为本产品实现，不迁入源 native clipboard fallback 或 v1 依赖。十组规范化／注入回调与实际 Tea 输出分别见[报告](testing/results/2026-11-24-visible-copy.md)。

2026-11-24 ADR-0029：固定 psmux `20aa1d7254ee93f64dafa059ef89341d9767470a`／MIT 的 server/connection.rs、server/mod.rs、window_ops.rs、client.rs 仅为 pane-mouse 协议／原生选择语义核对；Go pointer.go 和 workspace_copy_pointer.go 独立编写，未复制 Rust。精确源哈希与范围见[报告](testing/results/2026-11-24-copy-pointer.md)。无新增复用许可证或依赖。

2026-11-24 ADR-0030：固定 psmux `20aa1d7254ee93f64dafa059ef89341d9767470a`／MIT 的 copy-drag-begin 解析／交接和 copy_mode.rs 仅为协议与原生冻结模式参考。Go direct_drag.go 与 UI 起始状态独立实现，不复制 Rust、不迁入本地 VT／历史；六份精确来源哈希见[报告](testing/results/2026-11-24-direct-drag.md)，无新许可证或依赖。

2026-11-24 ADR-0031：继续以固定 psmux `20aa1d7254ee93f64dafa059ef89341d9767470a`／MIT 的 pane-mouse 和 window_ops.rs 模式／注入为协议参考；workspace_program_pointer.go 的 UI 归属、队列保留与主动释放独立编写，无 Rust 复制或新依赖。六份固定来源哈希与[本地报告](testing/results/2026-11-24-program-mouse.md)单列，不宣称原生注入兼容。

2026-11-24 ADR-0032：同固定 Agent Deck `80494e527393b7ead00da30018e6ee7e60e9d7a0`／MIT 的 styles.go 暗／亮十个已用颜色角色进入 design_tokens.go；settings_panel.go 的主题／密度顺序、radio 与行焦点改编至 sidebar_settings*.go。ui.toml v5、模型局部样式和成功后应用为独立适配，不迁入全局 theme watcher、完整用户配置或业务设置。精确源 SHA、实际 InitTheme 20 色对照与范围见[报告](testing/results/2026-11-24-themes.md)。

2026-11-24 ADR-0033：固定 Agent Deck `80494e527393b7ead00da30018e6ee7e60e9d7a0`／MIT 的 ResolveTheme 终端声明优先意图及 theme_watcher.go 事件观察模式选择性适配；严格 0–15 解析、持续声明优先和单 Model 阶段屏障为产品差异。Windows HKCU 应用主题读取／注册表事件生命周期选择性改编自 dark-mode-go `v0.0.2`，提交 `cfb25c8db9bff8e2e1f993e90f26326d4e68ed44`／MIT（Copyright 2025 Thiago Kenji Okada），完整许可在 third_party/dark-mode-go/LICENSE。固定四字节 DWORD、线程无关的一次注册／事件后重注册、最新观测和取消回调完成后关句柄为独立适配。不增加该模块依赖，沿既有 x/sys v0.49.0。精确 SHA／实际本地范围见[报告](testing/results/2026-11-24-system-theme.md)；未执行来源 UI 或原生 Windows，不构成整机检测／清理接受。

2026-11-24 ADR-0034：同固定 Agent Deck `80494e527393b7ead00da30018e6ee7e60e9d7a0`／MIT 的 userconfig.go GetFooter 与 home_view_frame.go 页脚路由、curatedHint／fitCuratedHints／三项上限，选择性适配至 ui_footer.go、workspace_footer*.go 与 tokens/styles。ui.toml v7、通用动作、中文文本及终端焦点提示不随管理模式变化为产品适配。未增加模块。精确源指纹、隔离实际 helper、144＋144 参考状态及未消除的 RGB 差异见[报告](testing/results/2026-11-24-footer-modes.md)。

2026-11-24 ADR-0035：固定 Agent Deck `80494e527393b7ead00da30018e6ee7e60e9d7a0`／MIT 主题的实际 TrueColor 输出被测量为 20 角色；两个与作者值不同的显示数据在 design_tokens.go 中显式记录，作者配色与原终端属性不改。Lip Gloss v1.1.0／termenv v0.16.0／go-colorful v1.4.1 的锁定转换链与 MIT 许可只作诊断参考，没有复制其转换实现或新增模块。来源 SHA、许可证指纹、实际 helper、失败及精确角色对照见[报告](testing/results/2026-11-24-source-colors.md)；16／256 色和平台接受另验。

2026-11-24 ADR-0036：同固定 Agent Deck `80494e527393b7ead00da30018e6ee7e60e9d7a0`／MIT 的 20 主题角色及索引 240／241，按真实 v1 渲染器测量 ANSI／ANSI256 索引，作为 design_tokens.go 的固定显示数据；不是复制旧库转换器。来源与产品四能力各 30 项比较、正常退出及默认色包输出见[报告](testing/results/2026-11-24-color-profiles.md)。已有 MIT colorprofile v0.4.3 改为直接声明，版本／模块集合及 go.sum 不变；真实终端与平台接受另记。

## ADR-0037 目录选择与建议缓存

固定 Agent Deck 同一 MIT 提交的 pathfuzzy.go、session/utils.go、group_dialog.go、newdialog.go 选择性适配至 internal/pathsuggest 与 internal/ui/path_picker*.go，保留原版权。来源实际 helper 的 48 个合成状态、产品 128 帧及 80 项候选文字样式见[报告](testing/results/2026-11-24-directory-pickers.md)。单扫描／新旧查询与弹窗身份、按 scope 缓存和小视口恢复编辑为产品适配；来源同尺寸布局、Windows 和完整应用未接受。新增模块 sahilm/fuzzy v0.1.3（MIT，`8aadc77d46cf09f5dc529d41358a94a24516c0b6`），只通过模块使用，许可原样在 third_party/sahilm-fuzzy/LICENSE；不复制其匹配器或迁入旧 Charm UI。精确源 SHA、模块校验和及许可见机器清单和报告证据。

## ADR-0038 程序鼠标输入扩展

本轮新增 Go Mouse 能力、UI 三按钮／修饰及有界悬停是本项目实现，没有迁入新 Rust 或 UI 源码。仅核对固定 psmux `20aa1d7254ee93f64dafa059ef89341d9767470a` 的 pane-mouse 解析／派发／注入和锁定 Bubble Tea 2.1.2／Ultraviolet 事件类型；现有 MIT 归属保持。两份独立本地快照的六份协议源文件哈希、框架指纹和实际边界见[报告](testing/results/2026-11-24-program-mouse-buttons.md)，不将 source review 算作原生执行。

## ADR-0039 新建环境覆盖

既有固定 Agent Deck／MIT 派生 launch_dialog*.go 增加通用 Env JSON 行，仍使用既有 v2 textinput／tokens／视口算法；字段解析与安全错误摘要是本项目适配，没有新增来源复制或依赖。五字段与源品牌表单的差异明确保留，当前[本地报告](testing/results/2026-11-24-launch-environment.md)不声明整帧一致或完整原生接受；原 source SHA／版权保持。

## ADR-0040 单通道鼠标候选

固定 psmux 同一 MIT 提交 20aa1d7254ee93f64dafa059ef89341d9767470a 保留 resize-history 补丁，新增 mouse_routing.rs 并在 main.rs／window_ops.rs 选择显式实际目录的单一 SGR 通道；上游 Cargo.lock 和依赖不变。完整来源清单、补丁及产物哈希见 tools/experiments/psmux-mouse-routing/candidate-manifest.json，MIT 原文仍为 third_party/psmux/LICENSE。产品不复制完整 Rust 源码或自动下载该产物；只更新显式开发 profile 的固定哈希／环境策略。实际授权、独立原生序列和限制见[复验报告](testing/results/2026-11-25-single-mouse-channel.md)，不以局部实机通过代替发行许可或整体兼容接受。

## ADR-0041 用户外观调整

沿既有 MIT 派生 UI 实现单一侧栏、无框工作区及悬浮提示；删除可视 Tab 条与其拖动状态，未增加来源复制或依赖。Dark 颜色以用户本机 iTerm Default 的公开视觉参数为新输入，保留 Light 的既有来源及其他许可；参考配置仅含字体名／颜色，不含 iTerm 连接配置。用户个人 Meslo 字体只在其两台机器间复制和当前用户安装，未纳入 Git 或 Alpha ZIP，不能当作发行物许可审计完成。实际当前可用字体为Consolas10，同款Meslo未验收，见[报告](testing/results/2026-11-25-minimal-workspace.md)。

2026-11-28 ADR-0072：发行候选新增微软官方 Windows Terminal v1.25.3131.0 x64 portable ZIP，SHA256 `273d6f1502eca1b5bd95c43f5d4d7ec72cc503df340102f8659717e5bead3437`，实际下载与 GitHub API digest 一致。完整二进制分发目录及原 NOTICE.html 随包保留，固定 tag 的 MIT 原文保存在 third_party/windows-terminal/LICENSE；没有将其源码迁入 Go 或安装其附带字体。继续沿用已有修改版 psmux／ConPTY 字节及相应源码／许可，其他 Go 模块集合由打包器比对实际构建信息，不因打包选择自动升级依赖。

2026-12-01 ADR-0079：session_deletion.go／session_deletion_view.go 沿用既有 session_stop 派生的确认交互／布局，来源仍为 Agent Deck 80494e527393b7ead00da30018e6ee7e60e9d7a0 的 confirm_dialog.go（MIT）；新文件保留版权／来源，改为整 Session 审阅、默认取消、只读预览和停止／逻辑删除分阶段结果。未新增依赖或复制其他 Agent 实现；样式及提示分隔复用既有 design tokens。

同日 `tools/experiments/keyboard-routing/` 仅作诊断，从 Alpha 3 固定源码归档逐字提取 psmux 七个纯函数及四个常量；未纳入产品运行时代码。MIT 版权沿用 third_party/psmux/LICENSE，归档／成员／函数摘要和行号保存于提取记录，见该目录 README。选择 Windows 纯编码分支不代表执行 Windows API 或接受后端更新。

2026-12-01 ADR-0080：同一固定 psmux MIT 诊断提取扩至十个函数、纯 proc_tree 模块及两条分发字面量，成员／函数摘要随报告保存。probe_environment.rs.txt 是本项目诊断 double；未迁入产品，也未替换已发布后端。微软 v1.25.3131.0 对照仅阅读并链接源码，未复制到产品或声称与 SDK DLL 函数逐字等同。

2026-12-01 ADR-0081：tools/experiments/terminal-stream/probe_backend_idle.py 从同一摘要固定的 Alpha 3 源码提取 is_read_retry（MIT）执行纯谓词，不运行后端循环；成员／函数摘要与原行号保留。POSIX PTY 合成子程序脚本为本项目独立诊断，不纳入产品或 Windows 兼容实现。

2026-12-01 WezTerm 快捷键研究：官方 MIT release `20240203-110809-5046fc22`／commit `5046fc225992db6ba2ef8812743fadfdfe4b184a` 的选定归一／编码／GUI gate 函数及 match arms 原样提取到文档证据探针；API／类型 double 独立注明，原版权和完整 LICENSE 随存。34 个选读文件的不可变链接与 SHA256、逐片段位置及摘要见[研究证据](testing/results/2026-12-01-wezterm-keyboard-evidence/source-manifest.json)。没有迁入产品、完整终端运行时或新构建依赖，亦不据此接受 WezTerm 后端；方案与验证边界见[排查记录](testing/results/2026-12-01-wezterm-keyboard-comparison.md)。

2026-12-01 ADR-0082：Go 逻辑键事件／操作选择为本项目独立适配，只参考上述 WezTerm 的职责边界，未移植其 Rust 编码器或新增依赖。`probe_control_handlers.py` 从同一固定 psmux MIT 归档原样提取命名分发 arms、Ctrl 映射和 DECCKM 函数；来源、片段 SHA／行号与完整许可见[实际报告](testing/results/2026-12-01-typed-terminal-keyboard.md)。宿主 wrapper／writer／mode 为 double，Windows cfg 分支未执行，不等同原生后端验证或接受更新。

2026-12-01 Markdown 诊断：同一 Alpha 3 固定源归档的 vt100-psmux 解析库在临时目录原样编译，layout serializer／colour helper／类型原片段只进入文档诊断证据；MIT 许可与片段摘要随存。Windows 词法另提取 Go 1.27.4 的 BSD 纯路径函数，namespace／GOOS 适配明确标注，原 Go LICENSE 随存；不执行 Windows 文件系统或 API。没有迁入产品、后端更新或新运行依赖。来源与边界见[排查记录](testing/results/2026-12-01-markdown-click-diagnosis.md)。

2026-12-01／02 性能诊断：同一固定 Alpha 3 MIT 归档的 vt100 parser 原 crate 与 rows serializer／colour helpers 仅用于独立 Rust 组件探针，历史循环为明确适配；原库／片段 SHA256 与完整许可证保存于[诊断证据](testing/results/2026-12-01-tui-input-latency-evidence/REPLAY.md)。Go 八份隔离测试为本项目诊断夹具，没有迁入产品。微软 Terminal v1.25.3131.0／commit f88b209f1e57e1d8ca35977260c3cddacccaeb31 的十源文件仅阅读并保存不可变链接／摘要；Bubble Tea v2.1.2 与固定 UV 源码同样只对照。没有新增运行依赖、复制微软源码到产品或采用新后端。

2026-12-02 ADR-0084：工作区 presentation／copy-motion 队列为本项目独立 Go 适配，未移植 xterm.js 或 WezTerm 代码。只读取 xterm.js 7f598a36753f4d950ee63dc91bd6a92290f7e037 的 MIT WriteBuffer／LICENSE，以及 WezTerm 7caaf136e49c7f1785be69403c54a734a6ce6f27 的 MIT mux／config／LICENSE；固定 URL、许可和摘要见[本轮证据](testing/results/2026-12-02-tui-latency-fix-evidence/REPLAY.md)。原 UI 视图／输入的既有版权与许可头保持，Go 模块、psmux 与微软宿主字节未更新；没有新增运行依赖。

2026-12-03 ADR-0081 研究续记：iTerm2 固定 c9b64756bb9968d2e6404961153e9f26634c8c70 的 29 个成员（Git blob 独立核验）只读分析，COPYING 说明有效 GPL v3；tmux 3.3a 固定 0b355ae8114511e1ff6359272b164f1cdf718e80 的 9 个成员按文件顶部 ISC 风格许可阅读。没有迁入上游实现、分发源码／二进制或改变依赖；本机 tmux probe 为独立 Python 标准库脚本，源、实测／待验及提议见[研究报告](testing/results/2026-12-03-iterm-stream-and-tmux-comparison.md)。不把架构借鉴当原生兼容接受。

2026-12-03 ADR-0095：固定发布 psmux-source.zip（SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，继承既有 20aa1d…＋resize/mouse 适配）增加[紧凑协议胶合补丁](../tools/experiments/psmux-compact-view/candidate.patch)及独立 MIT `compact_view.rs`。补丁上下文归 psmux／MIT，保留原版权与许可；模块／Go 协商和结构计数由本项目独立实现，不复制 iTerm2／tmux 代码或升级 Cargo.lock。上游已有大文件未迁入仓库；源成员前后摘要见[实际报告](testing/results/2026-12-03-negotiated-compact-views.md) evidence。新 runtime 仅在隔离候选目录验证／交叉构建，没有覆盖用户安装、推送或发布。

## ADR-0097 后续独立模块

`tools/experiments/psmux-transport-v2/transport_memory.rs`／`capture_text.rs`及测试为ASD独立MIT实现，仅借鉴已固定的一手机制，没有复制iTerm2产品代码。固定psmux archive／源及原许可证沿ADR-0095，Cargo.lock未改；patch按prepare重建并记录各源文件摘要。实际共享容量／编码保护证据见[本地记录](testing/results/2026-12-04-terminal-shared-memory.md)，未改变默认runtime或交付许可证。

`snapshot.rs`从固定psmux `layout.rs` 的cells投影适配（原源由 `6ce283e` 对应122成员manifest固定），保留Godwin Sam Josh的2025 MIT版权与完整许可；新的 `snapshot_memory.rs` 容量算法为ASD独立实现。仅投影复用、无依赖升级／iTerm2代码复制；源archive、被适配文件及license摘要另在[本轮证据](testing/results/2026-12-04-terminal-snapshot-budget.md)记录。

ADR-0097 `frame_json.rs`／`frame_text.rs`为ASD独立MIT适配器：调用固定serde API、兼容既有JSON转义拼写；psmux append helpers在固定MIT源补丁中泛型化，原版权／许可保留。无依赖升级或iTerm2代码复制，见[metadata证据](testing/results/2026-12-04-terminal-metadata-buffers.md)。

ADR-0097 `view_slot.rs`为ASD独立MIT实现：一个共享记录槽及单向producer拒绝状态，复用现有有界SharedText／短写发送器；固定psmux注册／writer／reader胶合保存在累计MIT补丁，不迁入上游大文件或iTerm2代码、不改Cargo.lock。实际源132成员及回归范围见[拒绝槽证据](testing/results/2026-12-04-terminal-failure-slots.md)。

ADR-0097 reply／push首因协调继续独立MIT实现；只用Rust标准库OnceLock／Weak及既有pool／slot，未引入上游实现或依赖升级。固定psmux连接胶合仍以原MIT累计patch复现，见[终止协调证据](testing/results/2026-12-04-terminal-outcome-arbitration.md)。

ADR-0097 JSON guard／lexeme及stdio peer为ASD独立MIT实现，只借用固定Rust／Go标准库，未引入serde／其他parser依赖或复制IETF ABNF、iTerm2代码。RFC8259仅作互操作／限额依据；更严格的canonical键与结构报价为项目协议选择。来源、源hash及未注册runtime边界见[报告](testing/results/2026-12-04-terminal-json-preflight.md)。

ADR-0097 Go typed view／容量租约与独立Rust `view_probe.rs`由ASD独立MIT实现，复用本仓库已固定的信封及JSON词法模块，无iTerm2／tmux代码复制或依赖升级。std-only Rust peer只生成公开合成fixture，不是runtime生产encoder；所有新Go／Rust源及构建范围见[typed报告](testing/results/2026-12-04-terminal-typed-views.md)。

ADR-0097 `transport_capability.rs`／`transport_bind.rs`及Go能力／绑定核心由ASD独立MIT实现，借用反序列化调用原固定Serde1.0.229（MIT OR Apache-2.0）／serde_json1.0.151（MIT OR Apache-2.0），不复制库实现／iTerm2代码。隔离peer的11个注册依赖name/version/checksum与原Alpha6 Cargo.lock逐项相同，产品Cargo.lock、runtime profile不改。Context7仅核对通用借用／deny_unknown_fields API，无版本索引升级依据；实际固定源码与编译为准。见[证据](testing/results/2026-12-04-terminal-capability-binding.md)。

ADR-0097 `transport_capture_meta.rs`的native选区／搜索坐标投影适配同一固定psmux `layout.rs`／`copy_mode.rs`，保留Godwin Sam Josh的2025完整MIT版权／许可；有界捕获胶合、借用式checkpoint encoder、租约转移与诊断桥为ASD独立实现。没有复制iTerm2／tmux代码或升级VT／Serde依赖；累计patch与短模块可从原Alpha6 archive重建，来源／构建与隔离真实PTY证据见[生成链报告](testing/results/2026-12-04-terminal-native-checkpoint-producer.md)。默认runtime／许可证不变。

ADR-0097 `delivery_ledger.rs`及夹具由ASD独立MIT实现；在同一固定MIT `pane.rs`／`input.rs`的累计patch加入原生完成fence及粘贴回退flush失败处理。`check_native_delivery.py`仅在隔离临时目录抽取实际队列／回退函数作测试，保留来源指纹，不将原上游大文件复制进仓库。真实Unix PTY harness使用固定portable-pty-psmux0.9.8，解析出的26个registry依赖name/version/checksum均须匹配原Cargo.lock；产品锁文件／依赖／runtime profile不变。见[报告](testing/results/2026-12-04-terminal-native-input-receipts.md)，没有iTerm2／tmux代码移植或Windows原生完成声明。

ADR-0097 `transport_copy_authority.rs`及新回归为ASD独立MIT实现；在同一固定MIT psmux的copy／input／mouse／prompt变更入口加入单调代次，保留上游版权／许可，不复制iTerm2／tmux代码、不改Cargo.lock。测试通过include复用原window_ops的proxy-pane／parser fixture，fixture本身不迁入仓库；发行archive缺少的测试module与Unix test-only Stub适配只在显式隔离overlay内记录，不进入runtime patch或当作上游全套测试。固定来源、overlay清单与实际原生PTY范围见[authority证据](testing/results/2026-12-05-terminal-copy-authority.md)。

ADR-0097 copy gesture资源、Go接收／control子预算和桥接为ASD独立MIT实现，调用同一固定psmux的原copy helper；累计MIT patch仅增加模块胶合，不迁入上游大文件、iTerm2／tmux实现或新依赖。fixed archive SHA256及Cargo.lock延续，新增源／fixture差异及构建清单见[手势证据](testing/results/2026-12-05-terminal-copy-pointer.md)；逻辑池压力、公开合成选区和内存host sink不算Windows执行或真实剪贴板接受。

2026-12-05 copy-pointer取消后续仍为ASD独立MIT实现：仅原binding/G资源退休，不照搬iTerm2或tmux代码；固定psmux ZIP、MIT归属、依赖锁不变。测试脚本新增执行前Context逻辑额度压力，只用于新隔离副本，非Windows／RSS证据。见ADR-0097 §4.33和[报告](testing/results/2026-12-05-terminal-copy-cancel.md)。

2026-12-05 wheel-v1为ASD独立MIT语义协议／类型结果／权限实现。原copy滚轮与mouse encoder/native fence继续调用已固定psmux MIT实现，未复制iTerm2 GPL代码、未引入新依赖或改变Cargo.lock。借鉴机制与固定上游链接沿ADR-0097 §11；执行范围见[报告](testing/results/2026-12-05-terminal-semantic-wheel.md)。

2026-12-05 clipboard-off策略分离、负订阅观察与authority撤权是ASD独立MIT实现；沿固定psmux原copy引擎保留本地缓冲，不复制iTerm2代码、不增加依赖或改锁。实际源／构建／负控及故障门禁见[报告](testing/results/2026-12-05-terminal-copy-policy.md)，不声明Windows验收。

2026-12-07 ADR-0097：固定 psmux MIT 提交 `20aa1d7254ee93f64dafa059ef89341d9767470a` 的官方归档用于补回发布 ZIP 未收录的原始 tests-rs／fixture；完整来源与两个归档 SHA256 见[实际记录](testing/results/2026-12-07-terminal-resource-runtime-acceptance.md)。准备器先核对原 108 文件的关系，不覆盖产品固定源／Cargo.lock；可选六文件测试适配 patch 留原归属与 manifest，仅 cfg(test) 原 stub 补 Unix 接口，测试按 ASD 实际 API 调用，原计时门槛保持。测试源只在隔离副本恢复，未整份迁入仓库，无 iTerm2 GPL 实现复用或生产依赖升级。固定完整候选仍显式选择，正式 runtime／默认 v2 门禁不变。

2026-12-07 ADR-0097 §6.4：固定FIFO／按需编码线程／Main发布重验及合成延迟准备器为ASD独立MIT实现。仅调用既有固定psmux编码、native scope和MIT AppState测试fixture，原ZIP／官方commit／Cargo.lock不变；原大文件只增加模块入口、同一Box转交和cfg(test) include。不复制iTerm2／tmux实现，不把参考机制转成GPL代码复用；实际验证与被拒候选见[编码隔离记录](testing/results/2026-12-07-terminal-encoder-isolation.md)。

2026-12-07 ADR-0097 §6.5 实施输入：`charm.land/bubbletea/v2 v2.1.2` 固定 module ZIP SHA256 `234d50d77b43e87b1629c43295be45799352b1d088871eddf292a9bf950e1627`、Go H1 `vB3XAcHhLB2gR3HOHpwO3lHB3nbvaowIgL3e5x/DUZo=`，MIT／Copyright (c) 2020–2026 Charmbracelet, Inc.，原 LICENSE 已核对并随副本保存。[renderer](https://github.com/charmbracelet/bubbletea/blob/v2.1.2/cursed_renderer.go)／[Program](https://github.com/charmbracelet/bubbletea/blob/v2.1.2/tea.go) 也是本轮核对的一手来源。只对原输出锁边界作本地补丁，不升级版本、不引入 GPL；源／patch／生成文件分别留摘要，Go 顶层声明分片保持500行门槛，保留原测试。仅准备器或交叉构建通过不等于默认推广、Windows或完整输出接受。

2026-12-07 CONTROL 队列计费：参考同一固定 psmux `20aa1d7254ee93f64dafa059ef89341d9767470a` 的 `src/control.rs::format_notification`／`escape_output`（MIT，Copyright (c) 2025 Godwin Sam Josh）。线格式保持原样，借用格式器直接写入预付 CaptureText，避免原始字符串与逐客户端 Clone；原实现保留为测试对照。许可同 `third_party/psmux/LICENSE`，新模块保留版权头。只此改动不代表命令回复／状态图或同步 native 调用全部验收。

2026-12-07 CONTROL 格式生产：`format-budget.patch`适配同一固定MIT源的`src/format.rs`和`src/server/{mod,connection}.rs`，保留原求值语义、原测试及许可证；新`format_budget`／`format_text`／`control_format_result`及容量／命令代次接口为ASD独立实现。测试扩展既有test-only allocator观察，不在产品替换allocator；没有复制iTerm2实现、引入GPL或更换依赖。源、补丁和实际运行角色见[记录](testing/results/2026-12-07-terminal-format-production.md)，完整格式／native公平性及默认推广门槛继续保留。

2026-12-07／08 legacy输入：`legacy-admission.patch`适配同一psmux MIT固定源的`src/pane.rs`／`src/input.rs`，保留原规范化、注入余段和native FIFO；`native_legacy_paste`／`native_byte_batch`为ASD独立实现，没有复制iTerm2或改变依赖。完整原始上游输入仍由固定归档恢复，没有删改无界大paste测试来制造通过；原始失败、后来修复及门禁差异见[实际记录](testing/results/2026-12-07-terminal-legacy-input-admission.md)。

2026-12-07 ADR-0097 §6.6：CONTROL 完整记录、命令 owner／动态保留状态、认证前原 reader 准入及 Main 批次模块为 ASD 独立 MIT 实现。固定 psmux 发布 ZIP、官方 `20aa1d7254ee93f64dafa059ef89341d9767470a` 测试输入及 Cargo.lock 均不变；原复杂格式与命令语义保留，未复制 iTerm2／tmux 实现。新增原 connection-loop TCP 测试仅由 `prepare_upstream_tests.py --adapt-for-asd` 注册到隔离 cfg(test) 树，不写入生产 source manifest。原 MIT LICENSE／版权保留。见[实际记录](testing/results/2026-12-07-terminal-control-admission.md)，剩余资源与 Windows 门槛不豁免。

2026-12-07 ADR-0097 §6.7：`native-resize.patch`在相同固定 psmux／portable-pty MIT 源上增加窄 ResizeHandle，Windows共享原 ConPTY、Unix复制同一控制 FD；原许可头和 Cargo.lock 不变。作业／计划／延后捕获模块为 ASD 原创 MIT，不复制 iTerm2 实现，不新增依赖；复用的上游长文件仍按固定来源补丁管理，自有 Rust 模块最大475行。新正常／候选253成员指纹、真实测试树对照、新PE及执行边界见[报告](testing/results/2026-12-07-terminal-main-operations.md)。显式验收 pin 改为新候选，普通产品 runtime／默认仍不变。

2026-12-08 ADR-0097 §6.10：`format-operators.patch`适配同一固定psmux MIT源，`format_replace`／`format_trim`／`format_lock`及回归为ASD独立MIT实现。参考固定regex 1.13.1公开replacement语法，commit `2b527599eb9eea0dcc288c704584f242f26a5c61`来自crate VCS元数据；原MIT／Apache-2.0许可、Cargo.lock及psmux版权不变。未复制regex、iTerm2或tmux源码，没有依赖升级；固定来源和差分测试见[记录](testing/results/2026-12-08-terminal-format-operators.md)。

2026-12-08 ADR-0097 §6.11：`format-context.patch`及`format_context_local`适配固定psmux MIT `20aa1d7254ee93f64dafa059ef89341d9767470a`原格式求值／shorthand／搜索代码，保留Copyright (c) 2025 Godwin Sam Josh和原LICENSE；Context trait、求值Frame与新合同为ASD独立MIT。未复制iTerm2／tmux代码、克隆AppState或更换依赖。详见[源码及完整回归记录](testing/results/2026-12-08-terminal-format-context.md)，worker／RPC和普通默认尚未接入。

2026-12-08 ADR-0097 §6.12：`format-tasks.patch`继续适配MIT固定psmux `20aa1d7254ee93f64dafa059ef89341d9767470a`，C搜索保持原语义并保留上游版权；调度／RPC／身份与辅助进程封装为独立ASD MIT实现。Windows API依据windows-sys 0.61.2及微软官方Job／Thread／Pipe文档；Unix新增对锁中已有libc 0.2.190的直接依赖边，Cargo.lock根dependency列表变化，包版本／checksum未变。未复制iTerm2 GPL代码。具体源码、锁与构建摘要见[记录](testing/results/2026-12-08-terminal-format-jobs.md)。

2026-12-08 ADR-0097 §6.13：`format-expansion.patch`适配MIT固定psmux `20aa1d7254ee93f64dafa059ef89341d9767470a`内部展开／CLI交接，`format_expansion`及typed错误流为ASD独立MIT。保留原LICENSE，未复制iTerm2代码或变更依赖。新增上游test适配仅改test_set_option_control.rs的内部请求匹配和Ok包装，原断言保持；源及失败集合见[实际记录](testing/results/2026-12-08-terminal-checked-expansion.md)。

2026-12-08 ADR-0097 §6.14：`legacy-format-owner.patch`继续适配MIT固定psmux `20aa1d7254ee93f64dafa059ef89341d9767470a`的TargetedSender／原生格式消费者；client family、request-local owner及合同为独立ASD MIT。原LICENSE保持，依赖／lock无变化，未复制iTerm2代码或改上游测试断言。源／完整失败差异及实际原生证据见[记录](testing/results/2026-12-08-terminal-legacy-format-owner.md)。

2026-12-13 ADR-0103：原生 Observer、有限v2标量与Go UI聚合状态链路为ASD独立MIT实现，公开OSC协议仅作参考；未复制iTerm2 GPL源码。固定已交付源码ZIP及恢复官方固定commit的Windows图标分别验SHA256，原psmux／vt100版权与Cargo.lock保留，详见[准备器来源及字段合同](../tools/experiments/psmux-program-observation/README.md)和[实际报告](testing/results/2026-12-13-program-observation.md)。真实Codex0.173.0仅作隔离测试输入，未新增产品依赖或修改用户hooks。

2026-12-13 ADR-0107：固定 Ultraviolet `v0.0.0-20261008173134-6b8d4baf91b4`／commit `6b8d4baf91b4c933e6613b0eefc8f180f6eda002`，MIT／Copyright (c) 2025 Charmbracelet, Inc.；ZIP SHA256 `87eb57acb5fec6e392f7b3d0a1b2766161637d426c72288b2912752bdaa55796`、Go H1 `hISLzUbwcvJbGoNR6A3L/TpguRRnACBmZOee8LcHLJw=`。保留完整原测试与 LICENSE；本地只补 Windows 输入包所有权及有界 SGR 鼠标片段，沿既有 Go AST 分片；原／补丁／生成指纹见 third_party/ultraviolet/ASD_SOURCE.json，准备器 tools/experiments/ultraviolet-input。根 replace 选固定副本，无版本升级；Context7 未提供该精确版本，以固定源及实际回归为准。
实际范围见[鼠标输入报告](testing/results/2026-12-13-mouse-input.md)。

2026-12-13 ADR-0109：只读参考iTerm2固定 `c9b64756bb9968d2e6404961153e9f26634c8c70` 的 `PTYSession`／`PTYTextView`／`PTYScrollView` 与 `iTermTextDrawingHelper`，来源及四个Git blob SHA1见光标生命周期证据。COPYING沿既有GPL v3核验；未迁入上游实现或新增依赖，ASD独立实现当前终端帧＋视图拥有的光标角色。实际范围见[报告](testing/results/2026-12-13-cursor-lifecycle.md)。

2026-12-15：普通 PowerShell 历史建议采用官方 PSReadLine 2.4.5 包，固定标签提交 `98d5610f7210924b79f553d982e10a9bd64dd52f`，Gallery nupkg SHA256 `cb9390e9733208456c234a7971d1ec4a917886c239502aab68f4b71aa4bba235`。包与模块文件原样保留，无上游修改；[BSD-2-Clause 原文](../third_party/psreadline/LICENSE.txt)与[成员指纹](../third_party/psreadline/source.json)先记录后复用。原包保持原样；读行桥接从同版本 PSConsoleHostReadLine 适配并保留 BSD 归属，显式绑定实际导入程序集，避免旧版本类型缓存。其余启动／配置代码独立实现；不复制 iTerm2 产品代码。

2026-12-16 ADR-0124：DevEco formwatch 识别器为 ASD 独立 Go 实现，只参考第三方镜像 CarSmallGuo/deveco-code 的 0.1.0-TD.4 分支可见 UI 文字与结构，未复制 Solid／OpenTUI 实现或新增依赖。官方 @deveco/deveco-code@0.3.1-stable 启动包装的 MIT LICENSE 为 Copyright (c) 2025 opencode；镜像／stable 对应关系未证明。两份参考源摘要及人工合同夹具性质见 [testdata 来源](../internal/formwatch/testdata/README.md)，不能把源码参考称真实 CLI／Windows 实测。

2026-12-17 ADR-0126：原 PSReadLine 2.4.5 包、SHA256、BSD-2-Clause 及上游 bridge 归属不变；ASD 反射桥接的第三参数改为与实际包一致的 Nullable[bool]。没有修改模块成员、升级依赖或新复制上游实现；实际程序集严格匹配回归与平台边界见[记录](testing/results/2026-12-17-shell-reader-signature.md)。
