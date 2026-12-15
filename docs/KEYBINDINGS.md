# 快捷键配置

main 开发版，重启生效。文件为 `metadata.sqlite3` 同目录的 `keybindings.toml`（一般 `--state-dir`）；不是 launch.toml，也不是 ui.toml。缺文件／缺项沿用默认，空串禁用整个动作及其别名。程序只读，不自动覆盖。

```toml
schema_version = 1
[global]
wake = "ctrl+alt+f9"
[workspace]
next = "alt+x"
previous = "alt+z"
toggle_sidebar = "ctrl+s"
[management]
open_project = "f8"
```

global 是 Windows 注册键；只允许 Ctrl/Alt 加字母、数字、F1–F11或Space。冲突不抢占。workspace 在终端输入时也有效；management 只在管理焦点。两作用域不能抢同一键。无 watcher／新进程；只保留小映射。

名字用 ctrl/alt/shift，顺序可调；字母大小写区分，Shift+w 归一成 W。F12不支持。未知动作／版本、重复修饰、冲突或超64KiB使启动失败；修正或移走文件恢复默认，不会改原文件。IME／宿主截获的键不能靠配置强制送达。

## 动作

| 作用域 | ID |
|---|---|
| global | wake |
| workspace | tab_1～tab_9, snippets, previous, next, back, attention, next_attention, toggle_sidebar, rename, toggle_focus |
| management | open_project, check_release, attention, copy_visible, delete, delete_session, stop, move_up, move_down, copy_mode, tab_left, tab_right, quit, up, down, group, first, last, move_group, open, rename, refresh, attach, history, diagnostics, recovery, new, new_dialog, help, settings, search, group_mode |

权威默认表为 `internal/keybindings/keys.go`。弹窗字段、Esc/Enter、复制模式内部键、组数字跳转／折叠、拖动不属 v1；不做任意终端重映射。已改旧键不再触发该动作，终端焦点交原终端；切换中仍被输入屏障消费。

帮助有覆盖时显示实际表；缺省仍保留原帮助。删除／改键不会修改会话、后端、配置模板或数据库。

管理默认 D 为诊断、R 为恢复中心；对应 management.diagnostics／management.recovery。中心内部 E 导出、a 接回／n 新建／r 恢复及确认表单键保持固定，不属 v1 任意重映射。

main 的 `management.delete` 默认 `d`：管理模式 Session 行现在进入与 Delete 同一已审阅持久 Session 删除流程；组标题行仍只删除组结构。`management.delete_session` 仍是 Session 删除的 Delete 别名，默认 `Delete`；`management.stop` 新增默认小写 `s`，只做独立停止确认，CLI 的 stop 不变。确认框默认 Cancel，终端焦点下 `d`／`s`／Delete 继续传给原程序。这些动作均可空串禁用或改绑，`schema_version` 不变，程序不自动重写。对象、保留范围和 v12 迁移见[删除说明](SESSION_DELETION.md)，本次变更与 Alpha7 的 d 仅停止的差异见 [ADR-0116](adr/0116-management-d-session-deletion.md)。旧公开程序不认识新增配置项，回退时保留原配置副本。

workspace.snippets 默认 F7，打开指令片段库；固定两次 Enter 分别预览／粘贴，确认键不提交终端。见[配置](SNIPPETS.md)。

## 按编号直达视图

默认 **Alt+1～9** 进入当前已打开 Tab 的第 1～9 个视图，与侧栏分组／持久 Session 排序无关。管理 `[`／`]` 调整视图位置，关闭视图后编号随当前顺序变化；重开 UI 不保证复用上次 Tab 顺序。缺失编号只提示，不循环／新建／传给终端；Alt+0 保持原行为。普通数字仍用于原终端或管理根组跳转。

```toml
schema_version = 1
[workspace]
tab_2 = "alt+f2" # 第二个已打开视图
tab_9 = ""       # 禁用第九个位置
```

重启生效；九个动作独立配置。沿既有规则，改键／禁用后原键会返回已聚焦的终端，切换／输入排空屏障及模态消费保持优先。管理／终端焦点与侧栏显隐不因直达而改变；折叠组临时揭示不写偏好。

新增默认键仍参与冲突检查。若原配置已将 Alt+1 用于其他动作，显式设置 `tab_1 = ""` 或改绑它，再保留原动作；不会静默覆盖。旧程序不认识 tab_1～tab_9，回退前先移除新增字段。宿主／输入法截获的键仍不能靠配置强制送达。决定及实际范围见 [ADR-0075](adr/0075-numbered-open-tab-shortcuts.md)。

终端焦点的 Shift+Tab 在当前 main 通过 BTab 传给固定 psmux，普通 Tab 和管理焦点语义保持；只处理纯 Shift（忽略锁定键状态），不合并 Ctrl/Alt 等其他修饰组合。Ctrl+C 没有新增全局绑定或双发信号；当前差异定位与待实机项见[报告](testing/results/2026-12-01-backtab-fix-and-ctrl-c.md)。该修复尚未进入公开 Alpha 3。

禁用 `management.delete` 只禁用 d，Delete 别名需另禁用 `management.delete_session`；反之亦然。`management.stop` 默认 s 与已有自定义键冲突时，仍按严格冲突校验拒绝，不会自动覆盖用户绑定。大写 S 仍为设置。

新建表单／预置选择及管理导航中的 Enter 仅用于该确认：宿主明确标记为 repeat 的后续 Enter 不会在异步创建／打开成功后变成 shell 输入。新的 Enter、正常终端内的 Enter 长按仍保持原生语义；不报告 repeat/release 的宿主不按时间猜测或吞键。当前为未发布修复，复现和能力边界见 [ADR-0118](adr/0118-confirmation-enter-input-ownership.md)。

普通 PowerShell 的建议初始化若失败，会提示并恢复原输入；旧运行时可能没有行内历史建议。此回退不模拟 Enter，也不重放首命令，见 [ADR-0119](adr/0119-shell-reader-initialization-rollback.md)。此修复首次交付 `680b5b1f`，当前 Windows v2 Status Test demo 为 `aa0ee27d`（新增阿尼亚写作业动画），公开发行尚未更新。
