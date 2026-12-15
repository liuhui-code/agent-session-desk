# 2026-12-15：删除后 Alt 仍能选中旧会话的只读定位

后续现场信息已明确为 Alpha 7 的管理 d→Alt+J。[精确跨版本复现](2026-12-15-d-stop-altj.md)确认它属于 Stop 保留视图后错误重连，与本报告的外部删除／枚举失败条件不同；本报告保留为另一个已证实缺口，不再作为该现场路径的解释。

基线 main `71be3f82`。本轮按用户要求只定位、复现、提出最小建议；没有修改产品或现有回归测试、没有部署／修改用户会话。本地 macOS／Go 1.27.4，真实 SQLite＋实际 UI/Manager，终端枚举／流／Stop 为合成受控 backend，不能替代 Windows／实际 psmux／真实进程身份现场。

**结论：当前源码存在可重复的失败组合：其他入口已提交 Session 删除，而当前工作台的 Workspace/List 刷新失败，持久撤销查询因前置错误被跳过，旧 Tab 的 live 仍为 true，Alt 继续选中它；Manager 正确以 ErrSessionDeleted 拒绝连接。** 这不是已证明的 Session 数据复活，也不能归因于缓存。此条件在保留后台连接关闭／开启时均成立。同窗口实际收到 Delete 成功回执的对照仍正确清理；目前没有现场版本／确切删除入口／具体 Alt 键，不能把条件复现认定为用户现场唯一根因。

## 以前同问题修了什么

| 提交／决定 | 已覆盖的入口与证据 | 没有证明的情况 |
| --- | --- | --- |
| `58d0a78f`／[ADR-0079](../../adr/0079-reviewed-session-deletion.md) | Delete 审阅→原身份停止→复验缺席→SQL tombstone；本窗口成功回执清 Tab；与 d 停止分开 | 跨工作台刷新传播并非即时广播 |
| `93ed3909`／[ADR-0096](../../adr/0096-deletion-revokes-workbench-references.md)、[旧报告](2026-12-03-session-deletion-lifecycle.md) | 本地成功回执与成功刷新共用 forgetDeletedSessions；列表／Tab／末帧／recent／待办及迟到创建撤销；Manager 打开／Attach 持久撤销核验。17 顶层新增回归含当前／非当前／已关视图、Alt1/2/J/K/P、Alt+N、SQLite 重开、scope、失败与迟到回执 | readSessions 从首次实现就以 Workspace/List 成功作为查 tombstone 的前提；旧失败测试只要求“撤销查询失败时不能误清”，没有区分“枚举失败但 SQLite 可成功证明删除” |
| `fdbf463a`／[ADR-0099](../../adr/0099-interactive-navigation-resize-and-host-zoom.md)、[旧报告](2026-12-13-ui-followup.md) | 数字、Alt+J/K、Ctrl+PgUp/PgDn、Alt+P 共用 workspaceShortcutTarget；跳过**成功刷新后 live=false** 的未知缺席视图；保留明确停止只读视图／健康当前连接。旧 Windows 三会话真实 Delete 测试当时通过，保留该范围 | 判断仍依赖最后一次 live；本轮错误刷新未更新 live。它也不是针对每次 Alt 读取 tombstone |
| `d5cb72da`／[ADR-0112](../../adr/0112-retained-terminal-views.md) | 新增 warm 连接，明确撤销 helper 增加按 Session 清理 warm；旧测试直接调用 helper 检查关闭准确客户端 | 旧 warm 删除测试没有走真实 Manager 删除→失败刷新组合；但本轮不保留 warm 也能复现，不能据时间相邻认定缓存改动为根因 |

关键旧测试：TestDeletedSessionLocalDeleteCannotBeReachedByAlt、TestDeletedSessionRefreshCannotLeaveAltTarget、TestDeleteCurrentOpenAndClosedTabsPreservesSurvivorAltNavigation、TestDeletionObservationFailureDoesNotPurgeUnconfirmedTargets、TestAltNavigationSkipsRetainedNoninteractiveViews、TestWorkspaceWarmRetentionEvictsAndClosesExactOwners。当前均通过相关定向运行。

## 逐层事实

| 层 | 已核查的当前路径 | 本轮观察 |
| --- | --- | --- |
| 删除完成事件 | [session_deletion.go:103](../../../internal/ui/session_deletion.go#L103) 仅接受同 dialog；err=nil 同步 forgetDeletedSession，再关闭对话和刷新 | 当前窗口收到成功回执即清理；普通／retained 两种对照皆无法 Alt 返回被删 A。外部 Manager 删除不会凭空向此 Model 注入该回执 |
| 会话列表／撤销传播 | [session_deletion_refresh.go:73](../../../internal/ui/session_deletion_refresh.go#L73) 仅在 Workspace/List 无错时查询 DeletedSessions；[model.go:236](../../../internal/ui/model.go#L236) 遇 msg.err 直接返回，未消费撤销 | 枚举失败时删除查询次数保持 1→1；SQL 已有 A tombstone，但 UI 仍两行，删除 epoch 未推进。历史实现 `93ed3909` 已有这两个门槛，本轮 +／P 没有引入它们 |
| 已打开视图 | [session_deletion_cleanup.go:12](../../../internal/ui/session_deletion_cleanup.go#L12) 在收到明确撤销时清理所有 Run 的 Tab／warm／recent，并保留幸存 viewID；workspaceSessions 正常刷新才更新 live | 上述错误返回绕过了撤销和刷新协调，因此仍有两个 Tab、A.live=true。warm EOF 会关流并移除 warm，但 [workspace_warm.go:184](../../../internal/ui/workspace_warm.go#L184) 不等于删除 Tab，也不读取 tombstone |
| Alt 候选 | [workspace_shortcut_targets.go:10](../../../internal/ui/workspace_shortcut_targets.go#L10) 允许 live＋Available＋无 PaneExit；Alt+P 在 recent.go 同样用它 | A 符合旧 live 条件，Alt+1 实际选到 A；连接失败后仍可继续满足该资格。不是屏幕上只剩一张旧图片造成的误认 |
| Manager／后端身份 | [manager/terminal.go:26](../../../internal/manager/terminal.go#L26) 在后台 Open 前查 CheckSessionNotDeleted，打开后再次查；[backend.go:224](../../../internal/backend/backend.go#L224) 由 BackendID 读记录并核对 SessionID／RunID，attachRecord 还核对原 pane | A 的 SessionID=32 个 1、RunID=32 个 2、BackendID=test_a；SQL 与受控后台缺席分别确认。Alt 返回的就是该完整旧身份。Manager 回 ErrSessionDeleted，backend 对 A 的 Open 次数仍仅初次 1 次，Start=0；没有转连同名 B 或创建新 Run。实际 psmux 的 PID／pane／进程退出未在本轮运行 |

## 复现与对照

探针使用 Go overlay 注入一个临时测试文件，未写入 internal/。完整源码和可重放方法见 [evidence/REPLAY.md](2026-12-15-deletion-alt-diagnosis-evidence/REPLAY.md)。所有 ID、命令、目录与数据均为合成夹具。

1. 建立 A／B 的真实 metadata，当前工作台先切到 B。
2. 通过同一公开 Manager.DeleteSession 在另一完成路径删除 A；直接读 Store 确认 tombstone，受控 backend.List 只返回 B。
3. 仅给后续枚举注入受控错误，SQLite 保持正常；运行真实 loadSessions。UI 仍两行／两个视图，DeletedSessions 调用数不增加，A 仍有 Alt 资格。
4. 实际 Model.Update 收 Alt+1：活动目标变 A、错误精确为 ErrSessionDeleted；再从 B 分别按 Alt+J／K／P，均选中同一旧 A 并被持久撤销拒绝。Manager 阻止再调用 backend.OpenTerminal，失败后 A 仍具 Alt 资格。
5. 恢复枚举并成功刷新：同一套旧撤销 helper 清理 A，列表／Tab 均只剩 B。对照同窗口 Delete 成功回执，即使保留后台连接，也立即清 A，Alt1/2/J/K/P 均不会返回 A。

| 检查 | 实际结果 |
| --- | --- |
| 现有 UI／Manager／Store／Backend 删除与身份定向测试 | exit 0，52 顶层／69 含子项通过，4 package，0 fail／skip；先前 8／11 UI 子集不叠加覆盖 |
| 条件复现与本地成功回执对照 | 2 顶层×各 2 子场景，普通运行 exit 0；pass 表示**复现成立或对照符合当前合同**，不是已修复 |
| 上述诊断 race 连续 10 轮 | exit 0，无 race 报告；四种子场景每轮重复验证，不按 40 项独立覆盖计 |
| 提议不变量的 RED | 真实失败 exit 1：“confirmed deleted A remains Alt candidate after failed enumeration; UI rows=2 views=2”；产品未修，因此保持 RED |
| 产品差异 | `git diff --exit-code HEAD -- internal` 为 0；没有实际产品补丁、旧测试修改或发布构建 |

原始逐项 JSON、首次复现、race、RED 和校验和见 [index.json](2026-12-15-deletion-alt-diagnosis-evidence/index.json)。没有在本轮重跑全仓／Windows，不把旧运行结果算成本轮执行。

## 最小修复建议（未实施）

1. 解耦“枚举结果”和“已持有身份的持久删除查询”。即使 Workspace/List 失败，也对当前持有的 Session 引用执行既有有界、按 scope 的 DeletedSessions；可将已持有引用查询先行，或给独立有界预算，避免枚举耗尽整个 deadline 后永远查不到撤销；只有该查询完整成功才携带可消费的撤销凭证。保留列表错误，不伪造成功或清空未知会话。
2. Model 先核对请求代次，再消费**确认成功**的明确撤销，走原 forgetDeletedSessions 清理列表、所有视图／warm／recent／输入权限；其余会话继续沿原枚举失败合同处理。不能只把 forgetDeletedSessions 粗暴移到 msg.err 判断前：现有“撤销查询本身失败不得清理”的回归必须继续通过，需要分开两个错误／成功凭证。
3. 补“枚举失败＋撤销成功”“撤销也失败”“迟到代次”“本地成功回执”“普通／warm 客户端与另一活 Run 输入保持”的正式回归。可另外考虑连接已收到明确 ErrSessionDeleted 时触发同样的身份撤销观察；不能将通用 EOF／连接失败直接视为删除，也不应只把错误界面隐藏或清空末帧。

这修复的是本轮已证实的持久观察盲区。跨窗口删除到第一次撤销观察之间仍有原 ADR 的传播窗口；若要求每次快捷键都满足即时跨窗口撤销，须另评估入口复核与时延，不在本轮偷偷加入每键 SQL 或自动重试／重启。

## 现场尚缺与委派

尚未获得现场可执行文件／构建号、删除用 Delete 还是 d、具体 Alt 键，以及是否同一工作台收到成功删除提示。若确认是当前源码**同窗口成功回执之后**仍可返回，本轮该路径未复现，应继续核对运行包、实际事件／SessionID／RunID／BackendID，而不是宣称上面的外部刷新失败就是唯一现场解释。d 是停止、Delete 才提交 tombstone，旧只读停止视图保留不能自动当成删除回归。

DeepSeek v4 Pro 只做历史覆盖的只读复核（1 API call，76.655s），未运行测试、没有产品补丁；其 warm 组合缺口是调查线索。Codex 独立审阅源码／Git、编写 overlay 探针并运行上述实际检查，根因以探针和真实 SQLite 结果为准。未报告路由器的预设节省估算。
