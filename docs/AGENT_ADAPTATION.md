# Agent 接手与功能适配

更新：2026-12-02。本文是 main 开发版索引，不等于 Windows 日常安装包或公开 Alpha 已包含全部功能。先读仓库 AGENTS.md，再核对 `git log`、`asd version` 和实际执行报告。

首次接入先读[配置说明](CONFIGURATION.md)：固定 exe／bundle／runtime／namespace／state，再配置启动模板。示例位于 docs/examples，不会自动装入日常环境。

## 快速定位

| 功能 | 当前入口 | 源码／合同 | 状态与边界 |
| --- | --- | --- | --- |
| 配置总览 | launch／last-launch／ui／keybindings | [配置说明与示例](CONFIGURATION.md)；`internal/config` | 各文件独立版本；含最近配置优先、便携缺省与工作区读取器限制 |
| 原生对话恢复声明 | 可选 JSON v1；recovery-register／recover／recovery-result | [协议](AGENT_RECOVERY.md)／[Agent 填写说明](AGENT_RECOVERY_INSTRUCTIONS.md) | CLI 已接通；新 Run 独立凭据／attempt，原 Session 身份保持；真实 Agent 与管理 UI 入口另验 |
| 待办中心 | Alt+A；管理 t | `internal/ui/attention_center*.go`；[ADR-0056](adr/0056-bounded-attention-center-and-snooze.md) | All/Due/Snoozed；s/S 暂停10/30分钟，u恢复；Enter只定位原表单 |
| 终端表单推断 | 活动流；未发布源码增加有界后台 live-grid | `internal/formwatch`、`ui/form_inference.go`、`ui/form_background.go`；[ADR-0093](adr/0093-observed-codex-selectors-and-background-forms.md) | 无需上报，WAIT?；真实 Codex 0.173.0 授权／Plan 选择器有隔离证据，其他格式不承诺；不授予输入权限 |
| 桌宠提醒 | 启动 `--pet`；新构建 `--pet-style anya` 选角色 | [说明](DESKTOP_REMINDERS.md) | 复用待办；不批准；工作台退出即停 |
| 终端活动 | 会话名后转圈／蓝点 | `internal/ui/activity.go`；[ADR-0057](adr/0057-terminal-activity.md) | 比较有界页，不是 Agent忙闲；离屏不监控、断连不报静默 |
| 版本／发布查询 | version；check-update；管理 U | `internal/release`；[ADR-0058](adr/0058-build-and-release-check.md) | 按需联网，只显示公开发布；不下载安装 |
| 便携交付／程序更新 | Start.cmd；asd-launch.exe；update CLI | [交付说明](WINDOWS_PORTABLE.md)；[更新合同](UPDATES.md)；[发布者工具](../tools/release/README.md) | 固定 launcher 跟随入口；仅程序更新不替换 host／launcher；候选与已公开版本分开 |
| 全局唤起 | Windows Ctrl+F7pace | `internal/hotkey`；`cli/workbench.go` | 恢复原窗／核验待办；冲突提示、不抢占；实机仍待验 |
| 最近会话 | Alt+P | `internal/ui/recent.go` | 最多16个成功连接视图；跳过已关视图；不改变行序 |
| 项目工作区 | 管理 W；workspace NAME | [用法](WORKSPACES.md)；`config/workspace.go` | W为default；最多8模板，串行开新Run；重复执行会再开 |
| 跨会话范围读取 | read --start-line S --end-line E SESSION_ID | [CLI 合同](AGENT_API.md#22-读取来源read)；[ADR-0076](adr/0076-bounded-screen-range-read.md) | 双端包含、屏幕顶部为零、负数历史；最多 2000 行／64 KiB，非增量游标 |
| Windows 粘贴输入 | 宿主 PasteMsg；原始 Ctrl+V 回退 | `hostclipboard`、`ui/workspace_clipboard_paste.go`；[ADR-0087](adr/0087-host-paste-logical-controls-and-inline-documents.md) | 只读 CF_UNICODETEXT ≤64KiB；原 FIFO、取消不串 Run、不追加 Enter；native 读取待 Windows 验证 |
| 外置 Markdown | Ctrl+单击路径 | [说明](EXTERNAL_MARKDOWN.md) | 外部编辑器；不修改默认关联 |

普通／race／cross-build 与实际 Windows执行必须分开。导航三个功能的当前局限见[报告](testing/results/2026-11-27-navigation.md)；活动标识见[报告](testing/results/2026-11-27-activity.md)。不要把交叉编译记为真机通过。

新增[指令片段库](SNIPPETS.md)：F7／workspace.snippets；全局 state 同目录与项目当前 pane 目录的 `.asd/snippets.toml`，只读且按需重载。后续 Agent 按文件合同维护，正文不插值、不自动提交。

## 适配步骤

1. 按[配置说明](CONFIGURATION.md)中的 executable/args/cwd/env 配启动；项目组复用 launch.toml 模板，不添加聊天输入框。
2. 调用工具前固定 exe/bundle/runtime/namespace/state；保存完整 Session/Run。命令参数、字段、幂等与恢复规则见 [Agent API](AGENT_API.md)。
3. 基础提醒无需 Agent 修改：开发版会对活动 pane 的窄格式确认表单做[有界推断](adr/0086-bounded-inferred-terminal-forms.md)，明确标来源与不确定性，不能假定支持任意 form。若能提供可靠生命周期，再可选使用合作式 attention-event，保留原 ID、版本及结束关联；显式事项优先。查看／暂停／静默都不能变成批准、ready或completed。
4. 先跑[模拟合同](testing/MESSAGING_CONTRACT.md)，再记录目标Agent名称、版本、hook和原生表单证据。当前模拟不是品牌兼容声明。
5. 新行为先测试；UI样式只加 design tokens；生产文件不超过500行。同步ADR、Ledger和报告。

项目启动不是事务：已开的Run不因后续失败自动停止。失败／回执不明后检查实际列表，不重放整组。UI会阻止本次不确定启动的再次触发；CLI重复命令仍有真实副作用。

## 快捷键配置

已实现启动读取，见[配置合同](KEYBINDINGS.md)。放在 metadata.sqlite3 同目录；重启生效。

```toml
schema_version = 1
[global]
wake = "ctrl+alt+space"
[workspace]
previous = "alt+p"
next = "alt+j"
toggle_sidebar = "ctrl+s"
[management]
open_project = "W"
```

按 global/workspace/management 分域，缺省继承、空值禁用、冲突报错；对话框／复制模式内部键和数字分组等固定手势不属v1。

适配时先搜索 `workspace_keys.go`、各模态事件及 `hotkey_windows.go`；不要只替换一处字符串。全局事件与终端输入不同，字母大小写可能代表不同动作。配置不能绕过原输入排空、身份核验及不确定结果不重试。

连接行程序标签：CurrentProgram仅内部瞬态；Command仍为启动快照。勿从标签/消失推断就绪或完成，见[ADR-0061](adr/0061-observed-program-label.md)。

2026-12-01 main 的[会话删除](SESSION_DELETION.md)：UI/Manager 先 PreviewSessionDeletion 再 DeleteSession，审阅绑定 scope／当前投影／Run 集合，运行目标先核验停止。SQLite v12 的 tombstone 不可被发现 Save 复活；逻辑 Session 从当前列表／恢复移除，凭据撤销，待办失效；HistoryRecord 新增可选 session_deleted，保留的历史／输出不授权重新恢复。不得将删除翻译为 rm/rmdir、项目清理或 Agent 自身历史删除；没有新增 Agent 传输协议或自动删除 CLI。真实 Windows／Agent 验证范围见[报告](testing/results/2026-12-01-session-deletion.md)。

## 新建与会话顺序

新建适配见 [ADR-0090](adr/0090-simple-session-creation-and-chronological-defaults.md)：UI 只选择名称和单个可选命令，高级 Args／Dir／Env 仍属于配置／CLI／已审阅恢复快照。`Session.CreatedAt` 是 Store 的首次记录时间投影，原始后端发现必须留零；不是 Agent 启动时间。JSON 的 created_at／Workspace.last_tab_number 为附加信息，显示名 tab_N 仍不能当作 Session/Run/pane 身份或全局唯一键。

[ADR-0092](adr/0092-direct-command-arguments-and-windows-batch-entry.md)补充 Command 的直接 argv 语法及 Windows 批处理适配（源码修复，未发布）：UI 支持 `codeagent --label "with spaces"`，不作 shell 表达式解析；配置／CLI 结构化 args 不重新拆分。PATH/PATHEXT 解析到 `.cmd/.bat` 时只在 backend 的物理启动副本内部使用系统 cmd，Session.Command／恢复快照继续是 Agent 的路径和原参数，不能将内部临时环境值作为接入合同。`.ps1` 不自动适配。合成 shim 的 Windows 测试不等同真实品牌 Agent 的安装、认证、快捷键与会话历史兼容。

## 提醒观察接口

提醒观察的内部 Go 回调已按 [ADR-0089](adr/0089-bounded-attention-freshness-and-stream-health.md)改为 `Options.AttentionObserver func(session.AttentionSnapshot)`，Companion.Publish 收同一快照；它不是 Agent 必须调用的新协议。ObservedAt 来自完成的成功读取，不能由转发／重绘填当前时间。快照分开保留观察鲜度和原 Session/Run/BackendID 的 stream 健康，Items 仍限 256；只读展示最后 pending 不授予新的导航、输入或批准权限。详见[提醒合同](ATTENTION.md)。

## 终端连接的通用键盘合同

见 [TERMINAL_KEYBOARD](TERMINAL_KEYBOARD.md) 与 [ADR-0088](adr/0088-semantic-keyboard-policy-per-endpoint.md)。适配 Agent 不要求上报键盘协议：前台程序继续由当前 pane 后端按实际模式接收。内部新增 Connection 时必须实现纯函数 `InputPolicy().Plan(KeyEvent)` 与 `SendKeyEvent`，声明真实传输能力；不可仅凭外层宿主、Agent 名或旧 Screen 宣称支持 Win32 raw／CSI-u／Kitty。

宿主别名只在 UI 入口转成 Identity／Location，SourceCode／Text／ShiftedCode／BaseCode／修饰／重复标志保留。应用动作先消费，余下输入经同 Run 原 FIFO 到端点编码一次；不要在 UI 加新的 psmux key-name 特判。需要扩展键类时先补类别×修饰×焦点／模式回归与真实后端证明，不能把键值或 BaseCode 当 Win32 VK。当前 psmux 只提供已有 legacy／native gate 路径，F13+、完整 release、独立 keypad 与不明 AltGr 来源仍有限制。

剪贴板属于应用粘贴动作，PasteMsg 与实际到达的 Windows Ctrl+V 走各自单次路径，不能在键 codec 再读取或加 Enter。`ErrUnsupportedKey` 只允许表示未发送的本地拒绝；运输结果不确定仍禁止重放。用户最新确认 Ctrl+C 可用，当前失败的是 Ctrl+V；保留 C-c 原路径，不补发中断信号或改成停止会话。Windows 粘贴／Enter／真实 Agent 的最终效果仍需实机验收。

## 更新适配

管理 `U` 的原地更新见 [ADR-0091](adr/0091-workbench-portable-update-and-restart.md) 与 [UPDATES](UPDATES.md)。`ui.Options.Updates` 是宿主注入的按需查询／审阅／下载／丢弃能力；`Model.UpdateRequest()` 仅在明确确认并完成 UI 关闭后返回审阅标识，不能从按钮回调直接 apply。CLI 外层必须等 `run()` 的数据库／实例 defer 完成后才调用 `ApplyReviewed`，计划变化拒绝。新程序只走一次有限外层 WT 启动，丢弃内部窗口 token，保留用户参数；不在后台重试／广播信号／恢复数据库／复用终端输入。更新 protocol 与状态格式均不变，跨格式、真实 Windows 升级仍单独验收。

2026-12-03 删除撤销跟进：工作台服务可选 `DeletedSessions(ctx, ids)` 只读返回当前 scope 中调用方持有 ID 的明确 tombstone；生产 Manager 已实现，SQL 按 128 参数分批，不读全部删除历史。该状态在既有刷新命令内返回，不是新增 Agent 上报协议。UI 成功回执／明确撤销都清理活动引用；旧服务未提供此观察能力时不能靠列表缺席猜删除。Manager 的 OpenTerminal/Attach 在到达后端前拒绝已删 ID；历史／输出／消息审计记录不因此获得交互或恢复授权。见 [ADR-0096](adr/0096-deletion-revokes-workbench-references.md)及[验证](testing/results/2026-12-03-session-deletion-lifecycle.md)。
