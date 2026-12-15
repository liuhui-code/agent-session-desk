# 2026-12-15：Alpha 7 与 main 的 d → Alt+J 精确路径

用户补充现场：已发布 v0.1.0-alpha.7，正常管理模式按 d（用户视为删除）后按 Alt+J，返回原会话并显示无法连接。本轮按此路径重新定位，产品代码／既有测试均未改。

## 结论与版本

**两份源码均复现：d 实际执行 Stop，不提交 Session 删除；被停止的 Run 仍按旧合同保留为可导航的只读视图，但 Alt 激活该视图后错误地执行 live OpenTerminal，因原后端目标已不存在而报连接失败。** 现场的新信息排除了上一轮复现所必需的“外部删除已提交＋本窗口枚举失败”：本轮 tombstone=0、枚举错误=nil，仍复现。因此不能用上一轮的最小修复来宣称解决该现场。

| 来源 | 准确身份 | 本轮结果 |
| --- | --- | --- |
| 发布 tag v0.1.0-alpha.7 | 注释 tag 对象 `33090f123187224d9d7825a544dff3ca2fbf383b`，指向提交 `07a81c0b7c30f1e791025f16692813d1fade4a1e` | 从 tag 原样导出 cmd/internal/third_party/go.mod/go.sum，运行同一 overlay 探针，复现 |
| 本地 main 基线 | `674a96e2dbe3bd5844c280d4c9e3dc323cf960ae` | 同一探针复现 |

session_stop.go 与 workspace_shortcut_targets.go 在两版本的完整 SHA256 相同，证明停止语义／候选特例未变。main 的 activateWorkspaceNow 移到 workspace_switch.go 并增加 warm 转移；Alpha 7 在 workspace.go，但未命中复用时两者都直接 connectWorkspace。9 个关键 tag 导出源文件与 Git blob 原字节逐一一致，见 evidence sources.json.gz。测试的是发布标签源码，不是本轮在 Windows 启动发布 exe。

## 精确调用链

1. [workspace_keys.go:137](../../../internal/ui/workspace_keys.go#L137)：管理焦点的 Session 行 d→beginSessionStop；Delete→beginSessionDeletion。组标题的 d 另为移除组。与 [ADR-0026](../../adr/0026-explicit-session-stop.md) 一致，目标是**所选 Session，而非必然当前活动终端**。
2. sessionStopDialog 确认→submitSessionStop→Manager.StopReviewed，重新核对 SessionID／RunID／BackendID／Command／显示名修订后 Stop，成功记录停止确认时间。它不调用 Manager.DeleteSession 或 Store.DeleteSession，实际没有 tombstone。
3. [session_stop.go:78](../../../internal/ui/session_stop.go#L78)：成功回执将该原 Run 对应的 Tab 设置 `live=false, TerminalState=Exited`，**保留 Tab**，但从 m.sessions 活动列表移除。当前被停才立即 failWorkspace；无关活动会话仍恢复连接。
4. [workspace_shortcut_targets.go:16](../../../internal/ui/workspace_shortcut_targets.go#L16)：对 TerminalExited **直接返回 true**，绕过末尾 live／Available 检查。这是 `fdbf463a`／[ADR-0099](../../adr/0099-interactive-navigation-resize-and-host-zoom.md) 刻意保留明确停止后的只读导航，不是漏看 live=false。
5. Alt+J→workspaceCycleShortcut(+1)→activateWorkspace→activateWorkspaceNow。Alpha 7 workspace.go:448、[main workspace_switch.go:29](../../../internal/ui/workspace_switch.go#L29) 都进入 connectWorkspace；该函数未给已停止只读目标分流，调用 Manager.OpenTerminal。
6. 此时 Manager 的 CheckSessionNotDeleted 正常通过，因为 d 未删除 Session；调用到 backend 的是**同一个已经 Stop 的 Session／Run／BackendID**。真实 backend 会再次核验原记录／pane，不能重新得到已结束的原目标；探针后端按停止后的原身份缺席拒绝，准确记录错误来自这次额外打开。没有新建 Run、没有同名身份替换，也不是读错缓存画面。

## 精确复现结果

探针使用真实 UI.Update／Manager／临时 SQLite，枚举／终端流／Stop 为受控后端。后端 OpenTerminal 额外校验 Stop 后的原身份缺席，避免旧 double 无条件返回一条“成功连接”。两份源运行完全相同的测试文件。

初态 A／B／C，当前活动终端 A，管理列表选中 B：

| 观察 | tag 与 main 相同 |
| --- | --- |
| d→y | Stop=1，Start=0，B tombstone=0；历史仍有 B 且 StopConfirmedAt 非空、Deleted=false |
| 后端与列表 | 受控 backend.List、UI 活动列表各只剩 A／C；枚举无错，保留视图仍 3 个 |
| B 的快捷键资格 | live=false、TerminalState=Exited，workspaceShortcutTarget(1)=true |
| **一次 Alt+J** | 直接选中 B；从未打开过 B 时后端 Open 次数 0→1，曾打开过时 1→2；两者均因停止后目标缺席失败 |
| 身份 | B Session=`333…333`（32 个 3），Run=`444…444`（32 个 4），BackendID=`backend_B`，从 Stop 到额外 Open 完全一致 |

另做活动会话对照：若 d 停止的就是当前 A，则三会话中第一个 Alt+J 到 B、第二个到 C、第三个才返回 A 并尝试重连。因此“一次 Alt+J”取决于所选项／活动项及顺序；管理选择与当前终端独立的现有设计可以解释现场一次跳回，不应把所有情形描述成按一次都返回。

已有画面与从未查看过的 B 都复现，tag 还没有 ADR-0112 的 warm 连接机制；该机制不是这条现场路径的必要原因。

## 为什么旧修复和测试没有挡住

- `93ed3909`／ADR-0096 修的是明确 **Delete tombstone** 的全链路撤销。这里不写 tombstone，不能拿该 helper 的正确清理证明 d 的行为也正确。
- `fdbf463a`／ADR-0099 为 Alt 跳过未知缺席视图新增过滤，同时明确保留 Exited 的可达性。旧报告还记录了第一次过滤排除停止视图导致回归失败，随后恢复该特例。这解释了目标为何仍在候选中。
- [TestStopRemainsDistinctFromDeleteAndKeepsReadOnlyView](../../../internal/ui/session_deletion_matrix_test.go#L190) 只断言 Tab 仍在、Alt+1 的活动 ID 和历史没有 Deleted。它**没有等待连接结果，也没有断言不调用 backend.OpenTerminal**。
- 该 helper 的 persistentDeletionBackend.List 会移除停止对象，但继承的 workspaceFixture.OpenTerminal 并不检查 stopped 集合，仍能为已停止对象制造成功连接。因此即使延长等待，原 double 也可能掩盖错误重连。本轮探针补了这个检查，两个版本都出现 RED。

## 与上一轮是否同根

| 项目 | 上轮外部删除＋枚举失败 | 本轮 d→Alt+J |
| --- | --- | --- |
| 持久删除标记 | 有 | **无，只有停止确认** |
| 枚举错误 | 有，导致撤销查询被跳过 | **无** |
| 视图为何保留 | 明确撤销没有传播到 Model | **停止合同主动保留** |
| Alt 为何可达 | 旧 live=true 残留 | **Exited 特例主动允许** |
| 拒绝发生处 | Manager.CheckSessionNotDeleted，尚未调用 backend.Open | **通过 tombstone 检查后进入后端，原目标缺席** |
| 修复位置 | 独立撤销查询／应用确认撤销 | **停止只读视图与 live 连接激活分流** |

二者共用“从 Alt 选目标到连接”的下游，但不是同一根因；上一轮结论是有条件缺口，现有现场证据明确落在本轮路径。

## 最小修复建议，未实施

**优先保持已接受的 Stop／Delete 区分，修复只读激活路径。** 对明确停止的原 Run，激活时转入不具有连接／输入权限的只读状态，不调用 OpenTerminal；已有末帧可显示，无末帧则明确显示已停止，不能伪造历史。停止后不得因 Alt／返回／resize／刷新／retry 再次打开旧 Run。其他活 Run 的导航与原输入保持。这是阻止错误后端调用，不是吞掉错误文字。

正式回归至少断言：d 不写 tombstone；停止项是否可达符合声明合同；只读激活后 backend Open 调用数不增加、无连接／写入能力；空末帧／有末帧、停止当前／非当前、数字／Alt+J/K/P 及后续活会话导航正常。后端 double 必须在 Stop 后拒绝原身份。

若产品真正希望“d 后列表消失，Alt 也跳过它”，可改 Alt 循环候选不包含明确停止视图；这会改变 ADR-0099 的保留可达合同，应明确记录新的产品决定。若希望 d 实际删除整个 Session，应复用现有 Delete 审阅／tombstone 流程，属于另一项键位语义变更；不能在此次定位中静默替换 Stop。

## 实际检查与范围

| 检查 | Alpha 7 源码 | main 源码 |
| --- | --- | --- |
| 精确路径／当前活动项对照，2 顶层＋2 子场景 | exit 0，复现成立 | exit 0，复现成立 |
| 同探针 race 连续 5 轮 | exit 0，无 race | exit 0，无 race |
| “停止只读导航不得额外 Open”不变量 | **RED，exit 1** | **RED，exit 1** |
| 既有 TestSessionStop*／StopRemainsDistinct／AltNavigationSkips 定向 | exit 0 | exit 0 |

pass 表示条件复现或旧测试仍绿，不代表缺陷已修复。没有本轮全仓／发布包 exe／Windows 实体输入执行；实际后端错误文字可与合成错误不同，但 Stop 后重开调用和完整目标身份由探针直接观察。所有目标均为合成 ID，不接触用户数据。

证据与跨版本重放见 [evidence/REPLAY.md](2026-12-15-d-stop-altj-evidence/REPLAY.md)，原始日志／源码摘要见 [index.json](2026-12-15-d-stop-altj-evidence/index.json)。只读历史复核委派被 CodexSaver 的 deploy 词保护路由为 needs_codex（0 API calls），无 worker 补丁或测试；Codex 完成全部核查、探针和实际运行。没有产品改动、部署、推送或发布。
