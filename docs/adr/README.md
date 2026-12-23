# 架构决策记录（ADR）

更新日期：2026-11-24。

ADR 保存重要选择的背景、决定、替代方案、代价和重新评估条件。[技术选型](../TECH_STACK.md)提供当前结论，[Feature Ledger](../FEATURE_LEDGER.md)记录功能及验收进度，[决策索引](../DECISIONS.md)保留原有编号和产品决定。

## 状态约定

- **提议（Proposed）**：仍在比较，尚未成为实现约束。
- **已接受（Accepted）**：已采纳为实现方向，后续工作遵循此决定。
- **已替代（Superseded）**：有后续 ADR 改变该决定，保留历史并链接替代记录。
- **已撤回（Withdrawn）**：不再推进，记录原因。

**决策状态和实现状态分别记录。** Accepted 不表示代码已实现、依赖已安装、Windows 已验收或性能已达标。ADR-0001 至 ADR-0005 依据用户核验维护状态后记录选型的授权接受；ADR-0006 依据用户确认人工介入提醒方案并要求补充台账、ADR 与测试的授权接受；ADR-0007/0008 依据用户批准配置切片和明确 UI tokens 规则。当前已有首批 M0 源码迁入、构建切片和部分 Windows 原生执行记录；完整功能、桌面交互及资源验收仍未完成。准确范围分别见[源码迁入报告](../testing/results/2026-11-21-m0-source-migration.md)和[Windows 执行报告](../testing/results/2026-11-21-m0-native-windows.md)，失败轮次同样保留。

## 当前索引

| ADR | 决定 | 状态 | 验证状态 |
| --- | --- | --- | --- |
| [0001](0001-architecture-and-reuse.md) | Go 模块化单体与 Agent Deck UI 选择性复用 | 已接受；界面约束部分由 0014 替代 | 首批 UI/平台代码已迁入；完整功能与 Windows 视觉验收待做 |
| [0002](0002-terminal-backends-and-attach.md) | Windows psmux、Unix tmux 与全屏 attach | 已接受；默认交互部分由 0014 替代 | 适配及部分原生进程／后端证据已有；完整终端交互和 Windows 恢复待验证 |
| [0003](0003-bounded-resources-and-background-work.md) | 有界资源、落盘存储和按阶段引入 Host | 已接受 | 选中预览/命令边界与 Windows 短资源基线已有；存储、Host、完整预算与长稳待做 |
| [0004](0004-cli-agents-and-session-messaging.md) | CLI-first、稳定身份与可核对的消息语义 | 已接受；0014 扩展普通终端范围 | M0 模型与部分原生 fixture 接入证据已有；真实 agent 完整验收和 M3 消息待做 |
| [0005](0005-dependency-lifecycle-and-upgrades.md) | 活跃稳定依赖与 Charm v1 → v2 迁移 | 已接受 | 模块／外部发行物已锁定，Windows 局部检查已有记录；完整迁移与桌面交互待做 |
| [0006](0006-human-attention-and-notifications.md) | 人工介入事项、可信状态与分层提醒 | 已接受 | FR-14 / FL-020 设计保留；ADR-0049 已补合作式事件／应用内提醒局部实现，完整通知与后台待实现验证 |
| [0007](0007-explicit-launch-configuration.md) | 显式 TOML 只读启动模板与严格 schema | 已接受 | CLI、局部 Go 测试与 Windows fixture 原生证据；保存／迁移及真实 agent 待做 |
| [0008](0008-ui-design-tokens.md) | 产品 UI 样式统一由设计 tokens 管理 | 已接受 | 当前样式集中、渲染和尺寸回归；新版本 Windows 视觉接受待做 |
| [0009](0009-session-run-metadata.md) | SQLite 最小 Session/Run 元数据、独立历史与非原子副作用 | 已接受 | 最小实现、Go 检查与 Windows 局部执行；完整恢复、迁移和资源门槛待做 |
| [0010](0010-pane-exit-observations.md) | 有来源的 pane 退出观测、未知退出码与 schema v2 迁移 | 已接受 | 局部 Go／原生执行单独记账；agent 退出码与完整恢复仍待做 |
| [0011](0011-read-only-tui-history.md) | 按需只读历史、独立选择与实时控制边界 | 已接受 | 局部 Go／Windows 证据见执行报告；完整恢复与发布仍待做 |
| [0012](0012-metadata-checkpoint-recovery.md) | 离线检查、完整快照与非覆盖元数据恢复 | 已接受 | TDD／原生 Windows 按实际报告记账；完整故障与断电矩阵仍待做 |
| [0013](0013-bounded-screen-output-records.md) | 显式有界屏幕记录、非覆盖发布与跨进程轮转 | 已接受 | 原生 Windows 自定义 CLI／目录、采集／离线读取与文件边界见报告；完整流日志未实现 |
| [0014](0014-upstream-ui-tabs-and-general-terminals.md) | 尽可能还原上游体验、Tab 主导航、agent 与普通终端共用原生输入 | 已接受 | ADR-0016 已进入局部实现；完整上游对照与验收仍开放 |
| [0015](0015-pinned-psmux-native-terminal-client.md) | 固定 psmux 原生持久客户端屏幕、输入与尺寸适配 | 已接受 | 后端合同及 Tab 局部证据已有；[官方缩高历史阻断](../testing/results/2026-11-23-resize-history.md)未关闭，候选不等于默认依赖 |
| [0016](0016-tab-workspaces-and-input-ownership.md) | Tab 工作区、终端输入归属与通用创建表单 | 已接受 | 首个 psmux UI 切片；实际局部结果与剩余门槛见执行报告 |
| [0017](0017-sidebar-density-preferences.md) | 上游侧栏密度、管理设置输入归属与独立 ui.toml 偏好 | 已接受 | 局部实现／验证见实际报告；完整视觉与故障门槛开放 |
| [0018](0018-native-copy-search-and-host-clipboard.md) | 原生选择／搜索、结构化剪贴板与跨 Tab 串行转发 | 已接受 | 局部实现与 Windows 结果另见报告；[缩高缺行与候选](../testing/results/2026-11-23-resize-history.md)单列，完整体验／兼容开放 |
| [0019](0019-explicit-windows-terminal-bundle.md) | 显式 Windows x64 终端开发 bundle、固定构建与实际宿主核验 | 已接受（开发候选） | 原生／桌面结果见[接入报告](../testing/results/2026-11-23-terminal-bundle.md)；跨权限、完整兼容与发布仍开放 |
| [0020](0020-local-session-search.md) | 上游本地会话搜索、原 Run 选择与输入隔离 | 已接受 | 本地／原生模型与桌面结果见[报告](../testing/results/2026-11-23-session-search.md)；分组、重命名、完整视觉与发布开放 |
| [0021](0021-persistent-session-display-names.md) | SQLite v3 会话显示名、版本冲突及上游重命名弹窗 | 已接受 | 本机／原生 Windows 与限定桌面证据见[报告](../testing/results/2026-11-23-session-rename.md)；完整视觉／IME／发布开放 |
| [0022](0022-default-group-sidebar-navigation.md) | 默认分组侧栏、混合行高命中与 ui.toml v2 串行偏好 | 已接受 | [模型](../testing/results/2026-11-23-sidebar-navigation.md)／[限定桌面](../testing/results/2026-11-23-sidebar-navigation-desktop.md)分别记账；[实际 S 路由](../testing/results/2026-11-23-uppercase-s-diagnosis.md)局部核对，Caps 关闭前端、自定义组与完整接受开放 |
| [0023](0023-persistent-groups-and-membership.md) | 稳定分组身份、嵌套创建／移动／改名／排序及 SQLite v4／ui.toml v3 | 已接受 | 已接入元数据与 Tab 侧栏；[模型](../testing/results/2026-11-23-custom-groups.md)／[来源及三 shell 桌面](../testing/results/2026-11-23-groups-desktop.md)分别记账，[组改名](../testing/results/2026-11-23-group-rename.md)与[组排序](../testing/results/2026-11-23-group-order.md)另记，删除由 ADR-0024 细化，完整体验仍开放 |
| [0024](0024-group-removal-and-member-preservation.md) | 删除组结构、保留逻辑成员与原终端 | 已接受 | 默认取消、完整影响预览与事务收纳；[实际报告](../testing/results/2026-11-23-group-removal.md)单独记录局部实现和验证，完整体验与发布仍开放 |
| [0025](0025-persistent-session-order.md) | 同组 Session 行持久排序、完整复验快照及 SQLite v5 | 已接受 | 局部实现与原生／隔离 ConPTY 证据见[报告](../testing/results/2026-11-24-session-order.md)，完整体验开放 |
| [0026](0026-explicit-session-stop.md) | Session 行显式停止、默认取消、原目标复核及单次回执 | 已接受 | 局部实现与证据见[报告](../testing/results/2026-11-24-session-stop.md)；原生复验及完整体验门槛分别记录 |
| [0027](0027-persistent-workspace-split.md) | ui.toml v4 比例选择、拖动预览与串行保存 | 已接受 | [本地／固定来源证据](../testing/results/2026-11-24-split-preferences.md)单列；原生／完整桌面接受开放 |
| [0028](0028-explicit-visible-pane-copy.md) | 所选原 pane 新鲜可见页复制、独立请求令牌与串行 OSC52 | 已接受 | [本地／固定源与实际 Tea 输出](../testing/results/2026-11-24-visible-copy.md)单列；系统剪贴板／原生接受开放 |
| [0029](0029-native-copy-pointer-gestures.md) | 原生复制模式鼠标手势、内容坐标与视图失效 | 已接受 | [本地流合同／模型](../testing/results/2026-11-24-copy-pointer.md)单列；原生／实体鼠标与完整体验开放 |
| [0030](0030-direct-terminal-drag-selection.md) | 实时终端拖选、原锚点及原生交接观察 | 已接受 | [本地流合同／模型](../testing/results/2026-11-24-direct-drag.md)单列；原生后端／实体鼠标与完整体验开放 |
| [0031](0031-program-left-mouse-routing.md) | 目标程序左键归属、有界原目标释放与未知模式 | 已接受 | [本地合同／模型](../testing/results/2026-11-24-program-mouse.md)单列；真实程序／实体鼠标和完整体验开放 |
| [0032](0032-persisted-dark-light-ui-themes.md) | 暗／亮主题、两行设置及 ui.toml v5 | 已接受 | [本地配色／模型／旧读写](../testing/results/2026-11-24-themes.md)单列；System／完整面板与平台视觉接受开放 |

ADR-0014 依据用户 2026-11-22 的明确要求接受，部分替代 0001/0002 的界面约束并扩展 0004 的管理对象。原有运行证据不升级为新路径通过。

## 维护规则

1. 新决定使用下一个连续编号，复制[模板](template.md)，已有编号不重用。
2. 每份 ADR 说明影响的 FR，提供官方资料、固定来源提交或本项目验证证据。
3. 修正文案、补充证据可以更新原记录；改变核心选择时新增 ADR，并在两份文档之间建立替代关系。
4. 同步技术选型、架构、Feature Ledger 和路线图，避免旧方案继续作为当前要求。
5. 发布兼容性和完成状态必须指向实际代码、测试、构建或发布证据，不能用 ADR 的 Accepted 状态代替。
6. 所有决定保留在版本历史中。许可证、平台能力和资源开销按具体采用版本核查。
| [0033](0033-observed-system-ui-theme.md) | System 主题、ui.toml v6 及单阶段只读观察 | 已接受 | [本地生命周期／配置](../testing/results/2026-11-24-system-theme.md)；Windows 通知／清理、桌面视觉与完整接受开放 |
| [0034](0034-configured-footer-modes.md) | 页脚四模式、通用提示及 ui.toml v7 | 已接受 | [本地及来源对照](../testing/results/2026-11-24-footer-modes.md)；精确 RGB 差异、Windows 与完整体验仍开放 |
| [0035](0035-pinned-source-display-colors.md) | 作者配色与固定来源 TrueColor 显示副本 | 已接受 | [20 角色／6 组合精确对照](../testing/results/2026-11-24-source-colors.md)；16／256 色、Windows 与完整视觉开放 |
| [0036](0036-framework-color-profile-display.md) | 框架颜色能力、来源有限索引及默认色请求 | 已接受 | [120 角色／真实渲染器内存输出](../testing/results/2026-11-24-color-profiles.md)；真实调色板／恢复、Windows 与整体视觉开放 |
| [0037](0037-directory-pickers-and-bounded-recents.md) | 目录建议、单扫描及按 scope 隔离的最近目录缓存 | 已接受 | [本地组件／文件系统复验](../testing/results/2026-11-24-directory-pickers.md)；原生路径／实体输入和完整体验仍开放 |
| [0038](0038-program-mouse-buttons-and-motion.md) | 程序三按钮／修饰和有界悬停 | 已接受 | [本地协议／模型](../testing/results/2026-11-24-program-mouse-buttons.md)；原生 VT／Win32、实体鼠标及完整体验开放 |
| [0039](0039-launch-dialog-environment-overrides.md) | 新建终端临时环境覆盖与安全错误摘要 | 已接受 | [UI 服务边界／布局](../testing/results/2026-11-24-launch-environment.md)；Windows 子进程／agent 与完整视觉仍开放 |

| [0040](0040-verified-conpty-single-mouse-channel.md) | 实际目录宿主的单通道鼠标候选 | 已接受（开发候选） | [严格原生复验及接入](../testing/results/2026-11-25-single-mouse-channel.md)；系统宿主、实体硬件、混合读取器及发布仍开放 |
| [0041](0041-minimal-workspace-and-iterm-appearance.md) | 单一侧栏、无框工作区、悬浮提示和 iTerm 外观 | 已接受（用户新方向） | [Windows 293 UI／实际 hover](../testing/results/2026-11-25-minimal-workspace.md)；当前 Consolas 10 可用，同款 Meslo 系统安装待授权，完整视觉／发布开放 |
| [0042](0042-direct-create-terminal-host-and-focus.md) | 默认 WT、最近成功配置直接新建、Ctrl+S 侧栏与明确管理焦点 | 已接受（用户决定） | [局部实现与执行](../testing/results/2026-11-26-direct-create-focus.md)；原生与完整接受分别记账 |
| [0043](0043-workspace-insets-and-alt-navigation.md) | 统一留白、F2、管理固定底栏与 Alt+J/K 会话切换 | 已接受（用户反馈） | [局部检查与实际结果](../testing/results/2026-11-26-workspace-spacing-controls.md)分别记录；其他宿主／完整接受开放 |
| [0044](0044-rename-restores-origin-focus.md) | 改名结束恢复原焦点与侧栏状态 | 已接受 | [相关局部检查](../testing/results/2026-11-26-shortcut-focus.md)；其他断连原因分开 |
| [0045](0045-explicit-message-outbox-and-owned-paste.md) | SQLite outbox、显式读取／建单与原视图确认粘贴 | 已接受 | [局部功能与迁移检查](../testing/results/2026-11-26-explicit-messaging.md)；自动消费／全局仲裁和完整接受开放 |
| [0046](0046-backend-only-message-delivery.md) | 后端／CLI 独立投递，撤销前端消息入口 | 已接受 | [局部执行](../testing/results/2026-11-26-headless-messaging.md)；M 保留 Move，稳定性专项暂缓 |
| [0047](0047-run-bound-inbox-and-structured-replies.md) | Run 绑定凭据、请求查询与单份关联回复 | 已接受 | [实际执行](../testing/results/2026-11-26-structured-replies.md)；不推断任务完成，真实 agent 与完整接受开放 |
| [0048](0048-exclusive-processing-claims-and-uncertain-recovery.md) | 独占处理领取、私有凭据和不确定恢复 | 已接受 | [领取验证](../testing/results/2026-11-26-task-claims.md)；无自动接管，不推断任务完成 |
| [0049](0049-native-agent-decision-attention.md) | 原生授权／选择事项的应用内提醒与定位 | 已接受 | [模拟原生菜单及局部验证](../testing/results/2026-11-26-native-decision-attention.md)；真实适配、桌面／后台和完整 FL-020 仍开放 |
| [0050](0050-native-windows-pet-demo.md) | 原生 Windows 橘白猫桌宠样机与 500 行文件约束 | 已接受（仅样机） | [原生窗口／焦点／短时资源](../testing/results/2026-11-26-pet-demo.md)；真实事项由 ADR-0051 跟进，实体交互与完整接受开放 |
| [0051](0051-pet-existing-blocking-reminders.md) | 桌宠复用已有阻塞快照、原事项核验与会话导航 | 已接受（开发切片） | [Windows 模拟表单与原生窗口](../testing/results/2026-11-26-pet-blocking.md)；实际 WT 前台选择、实体输入和资源接受开放 |
| [0052](0052-open-external-markdown-documents.md) | Ctrl+单击本地 Markdown，原 pane 目录与 Windows 默认关联 | 已接受（开发切片） | [原生局部报告](../testing/results/2026-11-26-external-markdown.md)；实体点击／默认阅读器及动态 shell 目录开放 |

| [0053](0053-windows-workflow-and-explicit-system-editor.md) | Windows 集成工作流、显式系统记事本与日常交付边界 | 已接受 | [实际桌面与交付](../testing/results/2026-11-26-integrated-desktop.md)；真实 Agent／多 Tab／长稳仍开放 |
| [0054](0054-pet-workbench-restore-and-blink-anchor.md) | 空闲猫恢复原工作台、保留眨眼并对齐图像锚点 | 已接受 | [局部与实际 Windows 桌面](../testing/results/2026-11-26-pet-interaction.md)；多 Tab／多屏／发布开放 |
| [0055](0055-scoped-workbench-instance-and-owned-window.md) | 按用户／登录会话／数据作用域单实例与明确窗口绑定 | 已接受 | [16 项原生及双作用域桌面](../testing/results/2026-11-26-workbench-instance.md)；M3 Host／多原生 Tab 与完整发布仍开放 |
| [0056](0056-bounded-attention-center-and-snooze.md) | 有界待办中心、SQLite v10 持久稍后与独立修订 | 已接受 | 实施与实际资源验证中；复用现有快照和刷新，无每事项调度器 |

| [0057](0057-terminal-activity.md) | 近期终端页活动 | 已接受 | 实现/资源验证中 |

| [0059](0059-navigation-workspaces.md) | 唤起、MRU、模板组 | 已接受 | 本地测试 |

| [0060](0060-configurable-keybindings.md) | 键配置v1 | 已接受 | [本地/Windows](../testing/results/2026-11-27-keybindings.md) |

| [0061](0061-observed-program-label.md) | 当前程序与启动快照分离 | 已接受 | [原生模拟](../testing/results/2026-11-27-program-label.md) |

| [0062](0062-bounded-warm-session-switch.md) | 有界末帧与回切优先级 | 已接受 | 定向实现／验证，整体接受开放 |

| [0063](0063-agent-recovery-declaration-v1.md) | Agent 自报简易恢复配置 | 已接受（文件合同） | 初始文件合同；后续 CLI 执行见 0064，真实 Agent 恢复另验 |

| [0064](0064-explicit-agent-recovery-execution.md) | 显式原生恢复、新 Run 与不重放屏障 | 已接受／CLI 实现 | SQLite v11；实际范围见专项报告 |

| [0065](0065-pet-free-label-and-no-unknown-badge.md) | 桌宠 FREE 与 LINK 无角标 | 已接受／已实现 | 桌宠定向与渲染预览；日常现已包含此代码，交付见 ADR-0067 报告，像素验收另记 |

| [0066](0066-revalidate-incomplete-terminal-discovery.md) | 漏列原目标复验、128 条身份提示与原客户端独立存活 | 已接受 | [Windows 四轮回归与失败记录](../testing/results/2026-11-27-idle-discovery.md)，完整现场／资源与发布仍开放 |

| [0067](0067-five-session-warm-return-and-partial-activity.md) | 五会话回切先取目标、未受影响的已完成采样保留 | 已接受 | [实际证据](../testing/results/2026-11-27-five-session-switch.md)，原四份／512 KiB 与八目标上限证据；缓存数量后由 ADR-0110 替代，完整接受另验 |

| [0068](0068-bounded-workbench-diagnostics.md) | 管理模式诊断、128 条白名单事件与四槽主动导出 | 已接受 | [实际报告](../testing/results/2026-11-28-diagnostics.md)，不含终端正文／原始错误，不增加常驻进程 |

| [0069](0069-explicit-recovery-center.md) | 显式恢复中心与原启动复用 | 已接受 | [局部证据](../testing/results/2026-11-28-recovery-center.md)，显式确认与不确定结果屏障，真实 Agent／发布仍开放 |

| [0070](0070-explicit-portable-update-and-rollback.md) | 显式便携更新、同状态格式与程序回退 | 已接受 | 原生证据单列；不自动发布／安装或恢复数据库 |

| [0071](0071-native-terminal-default-profile.md) | 便携宿主原生“＋”默认普通英文 Terminal | 已接受 | 日常宿主配置维护；产品 profile 保持，实际 UI 验证单列 |

| [0072](0072-reproducible-windows-portable-delivery.md) | 可重建的便携包、独立英文宿主与固定启动入口 | 已接受 | 产品／打包定向测试与最终包原生验证分别记录，未关闭完整发布门槛 |

| [0073](0073-live-discovery-publication-boundary.md) | live 发现记录的单次发布边界 | 已接受 | 构建窗口的模型／原生 RED 与复验分列，不重试或放松身份守卫 |

| [0074](0074-bounded-instruction-snippets.md) | 有界全局／项目指令片段、预览及原终端显式粘贴 | 已接受 | 只读文件、单加载与原连接 FIFO，实际验证分列，不追加 Enter |

| [0075](0075-numbered-open-tab-shortcuts.md) | Alt+1～9 按当前位置直达已打开 Tab | 已接受 | 复用原身份／输入排空与配置；实际执行范围单列 |

| [0076](0076-bounded-screen-range-read.md) | 显式有界屏幕／回滚行范围读取 | 已接受 | 默认快照兼容，原身份复验与输入不变；实际证据独立记录 |

| [0077](0077-remove-group-fold-footer-hints.md) | 移除底部导航 Expand／Collapse 提示 | 已接受 | 仅提示集合变化，分组原交互保持，快速 UI 验证单列 |
| [0078](0078-bounded-selectable-pet-characters.md) | 同一原生桌宠的有界角色选择 | 已接受 | 新增 Anya／保留猫，启动参数与临时菜单选择；[实际验证](../testing/results/2026-11-29-anya-pet.md)单列，完整资源／视觉接受开放 |
| [0079](0079-reviewed-session-deletion.md) | 审阅原 Session 后停止与持久逻辑删除 | 已接受 | 默认取消、保留只读历史与项目／Agent 文件、SQLite v12；[本地验证](../testing/results/2026-12-01-session-deletion.md)，Windows 尚未执行 |

| [0080](0080-terminal-backtab-and-interrupt-evidence.md) | 终端 BackTab 映射与中断修复证据边界 | 已接受 | 终端 Shift+Tab→BTab；Ctrl+C 保持原路由，固定源码探针与后续原生对照分列 |

| [0081](0081-terminal-stream-failures-and-record-boundaries.md) | 持久流错误分型与完整帧边界 | 已接受 | 区分 EOF／timeout／OS 码／超限，拒绝无 LF 末帧；[本地验证](../testing/results/2026-12-01-terminal-stream-after-agent.md)，现场断流根因仍未证实 |

| [0082](0082-typed-terminal-keyboard-routing.md) | 有界逻辑键事件与固定后端单路编码 | 已接受 | 保留绑定／焦点／BTab；修复 Ctrl+Shift 字母、Ctrl+Space 与 Alt+Shift 的已证实选择错误，普通 Ctrl+C 原路由及 Windows 待验保持 |

| [0083](0083-preserve-explicit-document-links-and-visible-ranges.md) | 有界保留 OSC 8 目标与可见单行范围命中 | 已接受 | 原路径／编辑器策略保持；明确边界替代整行拒绝，原帧／格坐标本地回归，Windows 待验 |

| [0084](0084-bounded-workspace-presentation-and-copy-motion.md) | 无变化工作区绘制复用、复制端点合并与取屏让步 | 已接受 | 单 View／原 FIFO 容量，保留边缘／程序轨迹与身份屏障；本地同条件 A/B 与原生待验分列 |

| [0085](0085-release-gate-probes-and-initialization-contention.md) | 真实测量宿主与 Open／Save 竞争分界 | 已接受 | 不放松窗口身份、锁预算或原资源标准；最终同提交全门禁与 Alpha 4 附件核验通过，实体 Windows／长期范围保持开放 |

| [0086](0086-bounded-inferred-terminal-forms.md) | 工作台主动观察有界终端表单、推断来源与可信事件分离 | 已接受／最小实现 | 当前 pane 采样、WAIT?、内存生命周期；本地证据与 Windows 待验分列 |

| [0087](0087-host-paste-logical-controls-and-inline-documents.md) | Windows 粘贴的有序读取、逻辑控制键与局部行内文档 | 已接受／本地实现 | 独立宿主/后端粘贴、单次编码与同 Run；Windows/真实 Agent 待验 |

| [0088](0088-semantic-keyboard-policy-per-endpoint.md) | 通用键类别、连接能力策略与单次端点编码 | 已接受／本地实现 | 类别／修饰矩阵、实际控制连接与延迟拒绝排空；Windows／真实 Agent 待验 |

| [0089](0089-bounded-attention-freshness-and-stream-health.md) | 有界观察鲜度、原终端健康与桌宠状态分层 | 已接受／本地实现 | 单次失败不再整体 LINK，最后观察／过期导航／原目标守卫；Windows 与真实 Agent 待验 |

| [0090](0090-simple-session-creation-and-chronological-defaults.md) | 两字段新建、tab 编号与默认时间顺序 | 已接受／本地实现 | 保留配置／CLI 和手动排序；原始／投影边界、本地回归与 Windows 待验分列 |

| [0091](0091-workbench-portable-update-and-restart.md) | 工作台原地更新与退出后重启 | 已接受／本地实现 | 复用有界更新／回退，审阅绑定与退出交接；本地证据与 Windows 待验分列 |

| [0092](0092-direct-command-arguments-and-windows-batch-entry.md) | Command 直接参数与 Windows 批处理入口内部适配 | 已接受／实现 | 逻辑 Agent 与物理 cmd 分离，固定后端原生参数回执；真实 Agent／Terminal GUI 待验 |

| [0093](0093-observed-codex-selectors-and-background-forms.md) | 真实选择表单与有界后台可见页观察 | 已接受／本地实现 | 真实 Codex PTY、固定解码／宠物投影，非静默判断；Windows 及非声明格式待验 |

| [0094](0094-bounded-update-retries-and-progress-deadlines.md) | 更新下载分阶段脱敏、有界 GET 退避与进度期限 | 已接受／实现 | 三阶段重试与总限／停流分离，保留安装安全；真实公网隔离暂存及 Windows 构建／现场边界单列 |

| [0095](0095-negotiated-compact-terminal-views.md) | 首帧前能力协商与紧凑终端快照 | 已接受／实施中 | 按连接表示、legacy 共存、原限额及结构诊断；新 runtime 与 Windows 门槛单列 |

- [ADR-0096：删除持久标记同步撤销工作台引用](0096-deletion-revokes-workbench-references.md) — 本地实现与验证，Windows 原生待验；保留只读历史与外部 Agent 文件。

- [ADR-0097：有界终端传输、行增量与独立健康状态](0097-bounded-terminal-transport-and-independent-health.md) — 已接受完整目标设计；从886e811继续的显式Connection／Screen、UI身份与程序鼠标见[最新执行记录](../testing/results/2026-12-05-terminal-connection-and-mouse.md)；完整copy／host、整体预算／公平性、自动同步／delta及Windows仍待完成。[实施合同](0097-bounded-terminal-transport-and-independent-health.md#27-完整方案的实施合同与启用清单)固定启用门禁。

ADR-0097第6.1节补齐可靠消费与饱和控制进展：64项内预留view／event回执及health容量，累计前缀与原Write完成分别校验；仅方案定案，未将事件候选或Windows现场提升为通过。

  B后续[能力／绑定候选](../testing/results/2026-12-04-terminal-capability-binding.md)补严格feature与旧协议回退、小控制schema、首屏有效几何；实际v2服务／默认入口／输入事件credit仍未接通，不据本机contract／cross-build关闭Windows门槛。

  B后续[native运行身份](../testing/results/2026-12-04-terminal-runtime-identities.md)以OS随机实例／连接epoch与原writer生存期提供真实scope；仅原opt-in桥验证，不等于正式认证bind、输入／事件／credit、Windows或完整v2完成。

  B后续[native payload所有权](../testing/results/2026-12-04-terminal-native-payload-budget.md)覆盖追踪路径的在途容量与旧native首因；不替代整条输入／legacy／release／事件／credit及Windows门禁，不公布v2。

  B后续[原连接同步输入隔离](../testing/results/2026-12-04-terminal-input-origin-isolation.md)统一五类handler与origin／目标／准入，保留原键盘语义和旧正常排空，静态首因与硬失败撤权；异步native、whole-operation／release及正式v2仍待接通。

  B后续[stateful服务候选](../testing/results/2026-12-04-terminal-stateful-binding-service.md)在测试注册入口串起原AUTH／Main／native bound及同连接checkpoint／ACK，Go只读API与正常不注册门禁分别验证；input/event/health、公平调度、整体credit、delta及Windows仍待完成。

ADR-0097后续[控制／画面调度候选](../testing/results/2026-12-04-terminal-control-view-scheduling.md)将同连接reader／writer及Main等待拆开，pong不替代view／native成功；独立Go监督和完整base仍待完成。

ADR-0097后续[Go独立收发／监督候选](../testing/results/2026-12-04-terminal-client-dispatcher.md)实现同连接有界control owner、持续decoder及独立write／view／health时钟；不是完整base或Windows通过，生产入口保持关闭。

ADR-0097后续[后端绝对期限候选](../testing/results/2026-12-04-terminal-backend-deadlines.md)以固定监督避免control忙队列／Write阻塞绕过期限；完整结果接管才退休capture，唯一writer有限报告。实际Unix及受控loopback与Windows交叉构建分开，完整input/event/credit／delta／资源和Windows门禁继续开放。

ADR-0097后续[同锁终态提交候选](../testing/results/2026-12-04-terminal-endpoint-first-cause.md)闭合两项真实reader／writer／supervisor首因覆盖，正常EOF、迟到工作及非终止结果分别验证；不替代可靠event、输入／credit、delta或Windows完整门禁，正常入口不注册。

ADR-0097后续[原生程序事件来源](../testing/results/2026-12-04-terminal-program-event-source.md)从原live parser取得意图，独立scope／序列与消费信用；仅隔离候选，Go／UI／yank／整体base及Windows门禁继续开放。

ADR-0097后续[Go严格事件消费](../testing/results/2026-12-04-terminal-event-client.md)接通真实程序来源的显式API、typed owner与独立回执，原Write／消费／数据保留分别验证；完整UI／host／yank／输入／credit／delta及Windows仍未完成，正常入口关闭。

ADR-0097[第2.6节](0097-bounded-terminal-transport-and-independent-health.md#26-交付裁决与当前实现差额)归并基线1a58c3b的设计／实现差额和启用裁决：完整checkpoint-only含真实输入及可靠事件，不将只读候选视为交付；正常入口与Windows门禁保持关闭／待验，仅文档收口。

ADR-0097[首条实际输入候选](../testing/results/2026-12-04-terminal-native-input-dispatch.md)接原Main／pane-writer、整text预付与native fence，分片保序并保留原首字节期限；仅text及隔离入口，完整sender credit／按键／paste／UI／Windows仍待完成，不启用正常v2。

ADR-0097[退休信用与Go文本发送端](../testing/results/2026-12-04-terminal-input-credit-client.md)接通连续退休序号／实际字节校验、共享预算typed编码、独立32 Input owner及原Write后完成；实际慢返回信用饿死RED/GREEN与Go合成满载分列。统一键盘／paste／UI、release／全池／delta与Windows仍待完成，正常入口继续关闭。

ADR-0097[通用按键候选](../testing/results/2026-12-04-terminal-key-dispatch.md)沿ADR-0088原PlanKey及live pane handler，不另建映射；text／key／keys共用原有序投递／native fence／信用。Unix前台reader的27类与两种光标模式分列验证，Windows直达完成、paste／UI、全池／delta及阶段D仍待完成，不启用正常入口。

ADR-0097[整次粘贴候选](../testing/results/2026-12-04-terminal-paste-dispatch.md)预付正文＋标记及共享工作区，保留64KiB单块／原总池，原native worker注入与未消费后缀fallback；完整原生输入fence／信用复用。实际65,536／65,548 B断点与Unix／受控注入分列，Windows按键直达／UI／host、全池／delta及阶段D仍开放，不切默认入口。

ADR-0097[KEY_EVENT作业候选](../testing/results/2026-12-04-terminal-console-key-delivery.md)将原记录API接回原worker FIFO及fence，成功部分写只续原up记录，未知／无进展不整键补发；操作Reporter隔离console失败。74项原队列与7项函数替身有重叠policy，Windows实机、控制事件／ETX、legacy混合语义、UI／host／全池／delta仍开放，正常v2保持关闭。

ADR-0097[原中断作业候选](../testing/results/2026-12-04-terminal-interrupt-delivery.md)把原router／ETX接回原worker FIFO，观察准备／Generate／恢复结果，closed后不开始迟到ETX；legacy行为保持，实际Windows信号计数／全局console锁与其余同步query仍待验。78项原队列与6项函数替身有共享policy，不相加；完整base及默认入口保持关闭。

ADR-0097[mode准备候选](../testing/results/2026-12-04-terminal-mode-preparation.md)把输入所需console query移至原pane worker，Main用经重验的scope快照继续原handler；同连接后继不能越过准备，3s期限不重置、不早退输入信用。84项原队列及三个真实Main／PTY探针通过，客户端与后端计时器分列；Windows／完整base未验，默认入口保持关闭。

ADR-0097[输入Main调度候选](../testing/results/2026-12-04-terminal-input-scheduling.md)将Main descriptor交接复用原supervisor，输入不等待旧view Write返回；capture与首屏ACK权限保持。Preparing显式通知与按序首因汇合有独立回归，实际native和回执时点分列；同方向socket阻塞及Windows／完整base未验，正常入口关闭。

ADR-0097[Go排空观察](../testing/results/2026-12-04-terminal-input-drain.md)复用原Input owner完成信号和调用时快照，等待最终结果／credit／Write退出；一个连接同时至多一个观察者，取消不取消／重发原输入。真实隔离pane与合成peer分列，UI须先停止接管；完整基础／资源／Windows门禁保持。

ADR-0097[UI回执屏障候选](../testing/results/2026-12-04-ui-native-input-drain.md)在原writer等待可选native排空后才回传原generation；接管冻结与已接管buffer执行分开，终止性完成不确定不会退为普通按键拒绝。保留首轮两项缓冲回归及修复；Model替身不算完整v2／Windows验收。

ADR-0097[第4.17节](0097-bounded-terminal-transport-and-independent-health.md#417-viewport操作与重建屏障)及[viewport合同](../TERMINAL_TRANSPORT_VIEWPORT.md)补首个有序状态操作：原输入序号／信用、前序native完成屏障、实际尺寸与applied结果、新epoch checkpoint后恢复。仅显式候选，原Main同步resize隔离／完整UI、其他命令、host、A2／C／D仍开放；[本地证据](../testing/results/2026-12-05-terminal-viewport-ordering.md)不替代Windows现场。

ADR-0097[第4.18节](0097-bounded-terminal-transport-and-independent-health.md#418-有序复制状态操作及副作用边界)加入有限`copy-state-v1`：12类原生复制状态、原输入seq／credit／前序完成及统一Mutation重建屏障；旧legacy共享观察及取消／丢信用／错误结果分别验证。不是通用wheel、键绑定或yank／host，完整UI／整体资源／delta／Windows继续待验；见[实际记录](../testing/results/2026-12-05-terminal-copy-state.md)。

ADR-0097[第4.19节](0097-bounded-terminal-transport-and-independent-health.md#419-原生鼠标调用先取得同序完成证据)补原生mouse作业及整次双路预付；原helper观察实际记录计数，fence不再冒充API完成。仅显式原生前置，完整wire／手势释放／mode／yank／UI及Windows继续待验，见[本地记录](../testing/results/2026-12-05-terminal-native-mouse-delivery.md)。

ADR-0097[第4.20节](0097-bounded-terminal-transport-and-independent-health.md#420-释放预留必须覆盖后续准入层)补完整手势接管前置：未来回执激活时取prefix，查询／native payload／Main专用额度及小帧metadata共同预付，未用释放不合成用户输入。仅原生资源候选，wire／每binding手势、UI及Windows仍待验；见[合同](../TERMINAL_TRANSPORT_GESTURES.md)与[实际记录](../testing/results/2026-12-05-terminal-mouse-release-reservations.md)。

ADR-0097后续[Connection／程序鼠标](../testing/results/2026-12-05-terminal-connection-and-mouse.md)接入显式候选、本地Session/Run与删除撤权、packed Screen owner、原writer applied ACK和有界真实release；Unix逐字节、Go协议peer、UI及跨构建分开记录。完整copy／host、整体预算公平性、自动同步／行delta和Windows仍待完成，默认v2关闭，不发布。

2026-12-05 ADR-0097 [可靠宿主请求／真实输出 fence](../testing/results/2026-12-05-terminal-reliable-host-output.md)：绑定本地 Session/Run／删除代次、单次 claim、原 Write 返回及累计消费回执；旧目标撤权和实际 UI 去重／退出 owner 分别验证。默认 v2 关闭；用户 yank／全部 copy 交互、整体资源公平性、自动同步／行 delta 和 Windows D 继续开放，不提升发布或339目录执行状态。

- [ADR-0098：普通构建默认使用 v2 终端运行包](0098-default-v2-terminal-runtime.md)：用户明确切换默认；新整包与 Windows 真实点击证据独立登记，完整接受仍开放。

- [ADR-0099：连续尺寸合并、有效导航、空号复用与私有宿主缩放](0099-interactive-navigation-resize-and-host-zoom.md)：用户四项反馈，分项原生/桌面与交付实际证据单列。

- [ADR-0100：单次 Ctrl+C 投递与只读终端退出边界](0100-single-ctrl-c-and-readonly-input.md)：原生信号计数、复制模式及失败连续按键分别验证。

- [ADR-0101：复制完成后保留可见的原生输入行](0101-copy-notice-keeps-live-input-visible.md)：区分真实copy mode与提示遮挡，验证正常Ctrl+C/Ctrl+V。

- [ADR-0102：保留原生选区的普通复制粘贴](0102-native-selection-keeps-highlight.md)：松开不复制、Ctrl+C 复制且保留高亮、Ctrl+V 经过退出确认后粘贴。

- [ADR-0103：原生程序状态贯通](0103-native-program-observation.md)：原输出与程序状态独立，接通v2／后台观察／UI，真实Windows与Agent验收单列。

- [ADR-0104：正常静默终端显示空闲圆点](0104-quiet-terminal-neutral-marker.md)（接受／Windows验证与demo更新完成）

- [ADR-0105：桌宠聚合全部会话状态](0105-pet-session-activity-aggregation.md) — 已接受／实现，WAIT 优先、全部空闲才 FREE、其余 RUN；[本轮证据](../testing/results/2026-12-13-pet-session-activity.md)含 Windows 局部原生回归与 demo 交付，完整桌面待验。

- [ADR-0106：新建普通终端后执行首条命令](0106-new-terminal-first-command.md) — 已接受／实现；命令失败仍可输入、原Run重连不重放；[本轮记录](../testing/results/2026-12-13-initial-command.md)。

- [ADR-0107：主终端鼠标输入边界与 Windows 缓冲区所有权](0107-host-mouse-input-boundary.md) — 已接受／实现；[实际记录](../testing/results/2026-12-13-mouse-input.md)。

- [ADR-0108：历史滚动与输入光标的显示边界](0108-scrollback-input-cursor.md) — 已接受／实现；[实际记录](../testing/results/2026-12-13-scroll-cursor.md)。

- [ADR-0109：视图拥有光标角色，终端帧决定输入光标](0109-view-owned-cursor-roles.md) — 取代连接级临时标记；[本轮记录](../testing/results/2026-12-13-cursor-lifecycle.md)。

| [0110](0110-ten-inactive-screen-snapshots.md) | 十份后台末帧缓存，保留 512 KiB 总计费 | 已接受／源码实现 | [本地检查](../testing/results/2026-12-13-ten-screen-cache.md)，Windows／交付另验 |

| [0111](0111-native-selection-to-chat.md) | 右键将原生选区作为引用加入当前输入 | 已接受／源码实现 | [本轮验证](../testing/results/2026-12-13-selection-quote.md)，不提升完整终端／发布接受 |

| [0112](0112-retained-terminal-views.md) | 保留十个后台 v2 连接，取消末帧 512 KiB 总限制 | 已接受／源码实现 | [本地验证](../testing/results/2026-12-14-retained-terminal-views.md)，Windows 实体与资源另验 |

| [0113](0113-native-shell-history-completion.md) | 普通 PowerShell 的历史行内建议与原生补全 | 已接受／源码实现 | [检查与平台边界](../testing/results/2026-12-15-shell-history-completion.md) |

| [0114](0114-terminal-profiles.md) | 可编辑终端预置配置，选择后新建当前工作台 Tab | 已接受／源码实现 | [实际检查](../testing/results/2026-12-15-terminal-profiles.md)，Windows／交付另验 |

| [0115](0115-sidebar-add-session-button.md) | 会话列表 + 创建 Session，不自动新建独立 Tab／系统窗口 | 已接受／源码实现 | [本轮回归](../testing/results/2026-12-15-add-session-button.md)，P 保持原行为 |

| [0116](0116-management-d-session-deletion.md) | 管理 d 持久删除 Session，s 独立停止；撤销所有视图和 Alt 引用 | 已接受／源码实现 | [本地验证](../testing/results/2026-12-15-management-d-deletion.md)，Alpha 7 保留历史行为 |

| [0117](0117-readonly-http-question-attention.md) | 通用可配置只读 HTTP question 生命周期、完整 GET 校准与独立待办刷新 | 已接受／源码实现 | [本地模拟](../testing/results/2026-12-15-http-question-attention.md)，真实 CLI／Windows 待验 |

| [0118](0118-confirmation-enter-input-ownership.md) | 确认 Enter 的显式重复事件不跨异步新建／打开边界注入终端 | 已实现定向修复 | [复现与范围](../testing/results/2026-12-15-new-session-prompt-input.md)，无操作提示符与实体宿主分别核对 |

| [0119](0119-shell-reader-initialization-rollback.md) | 补全初始化失败时撤销半安装读行器、恢复原生输入 | 已接受／源码实现 | [默认 prompt 与回退证据](../testing/results/2026-12-15-new-session-autonomous-prompt.md)，Windows 10 现场另验 |

| [0120](0120-anya-homework-animation.md) | 阿尼亚 RUN 的有界四帧写作业循环 | 已接受／源码实现 | [实际预览与 Windows 局部检查](../testing/results/2026-12-15-anya-homework.md)，长期资源／真实 Agent 另验 |

| [0121](0121-native-host-plus-session-intent.md) | 更正 + 的目标为原生终端 Tab 栏，撤除误加侧栏按钮 | 语义已确认／宿主接入未实现 | [调查、补跑与宿主交付方案](../testing/results/2026-12-16-native-host-plus.md)，原生点击未完成 |

| [0122](0122-profiles-layout-and-feedback.md) | Profiles 物理行布局、焦点成对滚动与保存／错误反馈 | 已实现／本地验证 | [实际 View 同数据对照与回归](../testing/results/2026-12-16-profiles-layout.md)，Windows 实机未执行 |

| [0123](0123-single-file-profiles-config.md) | 复用单文件 schema 1，离线查询／校验与保留身份的显式迁移 | 已实现／本地验证 | [实际迁移与 UI 读写证据](../testing/results/2026-12-16-profiles-config.md)，Windows 实机未执行 |

| [0124](0124-deveco-terminal-form-attention.md) | DevEco 提问／审批面板复用列表与宠物推断提醒 | 已实现／本地合同验证 | [实际记录](../testing/results/2026-12-16-deveco-attention.md)，真实 CLI／Windows 未验证 |

| [0125](0125-http-question-sse-fallback.md) | SSE 建连失败后有界 GET question 补漏，保持来源降级 | 已实现／本地模拟验证 | [实际记录](../testing/results/2026-12-16-http-question-sse-fallback.md)，真实 CodeAgent／Windows 待验 |

| [0126](0126-shell-reader-nullable-signature.md) | 固定 PSReadLine ReadLine 的精确可空参数匹配 | 已实现／本地验证 | [记录](../testing/results/2026-12-17-shell-reader-signature.md)，Windows／demo 待验 |

| [0127](0127-shell-reader-health-and-tab-fallback.md) | 读行器可用性检查与旧模块 Tab 补全 | 已实现／本地验证 | [检查与 Windows 边界](../testing/results/2026-12-17-shell-completion-follow-up.md) |

| [0128](0128-graphite-workspace.md) | 已认可英文稿的石墨灰工作台 | 已实现／本地验证 | [实际 View 对照与回归](../testing/results/2026-12-17-graphite-workspace.md) |

| [0129](0129-resident-pet-topmost.md) | 桌宠常驻置顶与键盘焦点分离 | 已实现／本地验证 | [定位与回归](../testing/results/2026-12-17-resident-pet-topmost.md) |

| [0130](0130-powershell-51-native-completion.md) | Windows PowerShell 5.1 原生补全 | 已实现／本地验证 | [回归与 Windows 边界](../testing/results/2026-12-18-ps51-quiet-workspace.md) |
| [0131](0131-workspace-without-status-footer.md) | 移除工作区常驻底栏 | 已实现／本地验证 | [工作区回归](../testing/results/2026-12-18-ps51-quiet-workspace.md) |
| [0132](0132-session-discovery-timeout.md) | 限时会话发现、失败退避和原终端连续性 | 已实现 | [复现与验证](../testing/results/2026-12-18-session-discovery-timeout.md) |
| [0133](0133-forwarded-attention-events.md) | 在收到终端画面时筛选介入事件 | 已实现 | [复现与验证](../testing/results/2026-12-18-forwarded-attention-events.md) |
| [0134](0134-workspace-bottom-notices.md) | 工作区临时提示与待办使用底部间距 | 已实现 | [回归](../testing/results/2026-12-18-workspace-bottom-notices.md) |
| [0135](0135-workspace-heading-bands.md) | 工作区统一标题底色并对齐分栏线 | 已实现 | [回归](../testing/results/2026-12-19-workspace-heading-bands.md) |
| [0136](0136-workspace-compact-headers-and-divider.md) | 单行标题、高对比分栏及堆叠行数 | 已实现／本地验证 | [回归](../testing/results/2026-12-19-workspace-hierarchy.md) |
| [0137](0137-workspace-quiet-mode-feedback.md) | 移除常驻顶部标题，末行用于模式反馈 | 已实现／本地验证 | [回归](../testing/results/2026-12-19-workspace-mode-feedback.md) |
| [0143](0143-managed-acp-terminal.md) | macOS 托管 ACP 会话与同窗格草稿 | 已实现／Intel 预发行验收 | [实际证据](../testing/results/2026-12-23-acp-macos-release.md) |
