# Windows 便携预发布（Alpha 13）

Windows x64 版本使用原生终端会话。Alpha 13 的托管 ACP 会话和灰字预测入口限定为 macOS。

本版沿用 Alpha 12 将输入模式和临时提示放在工作区末行。返回已访问会话时，有效后台连接直接复用。需要重连且同一 Run 的末帧可用时，先显示该画面并标为只读，核验新首帧后再恢复交互。首次访问仍可能显示连接提示。导航焦点按 `?` 查看 Help，`Tab` 展开全部快捷键。

Alpha 12 的 Windows 10 隔离候选已用普通 PowerShell 做实体工作台对照，覆盖关闭帮助后的回切、12 会话轮转、草稿保留及单独的删除资源复验。证据对应报告里的候选程序指纹。真实 Agent、IME 矩阵及长时间资源趋势仍待验证。[重连对照](https://github.com/liuhui-code/agent-session-desk/blob/v0.1.0-alpha.12/docs/testing/results/2026-12-20-reconnect-desktop-ab.md) · [删除资源](https://github.com/liuhui-code/agent-session-desk/blob/v0.1.0-alpha.12/docs/testing/results/2026-12-20-session-deletion-resources.md)。

Alpha 13 沿用 Alpha 7 的固定 v2 终端运行库。终端选区右键 **Add to chat** 将引用加入原 Agent 的原生输入，保留草稿，发送由用户在原终端操作。普通 shell 对多行粘贴可能自行执行，请按目标程序理解其原生行为。

管理模式选中 Session 后按 `d`／Delete，确认后持久删除 Session，并撤销列表、已打开视图和全部 Alt 导航目标；管理 `s` 是独立停止入口，组标题 `d` 仍为删除组。Alpha 9 已撤除误加的侧栏 `+`。管理 `n`／`N` 继续新建，`P` 预置入口选择配置后打开当前工作台 Tab。普通 PowerShell 支持历史行内建议和原生补全，Agent CLI 保持原生输入。

工作台在接收并核验终端画面时筛选可见的结构化提问和审批事件，无需 HTTP 配置。可选 HTTP SSE 默认关闭，需显式配置。成功订阅后或收到已绑定事件时才发起待办校准，订阅失败时只重试订阅。回答和审批仍由用户在原终端提交。[HTTP 配置合同](https://github.com/liuhui-code/agent-session-desk/blob/v0.1.0-alpha.12/docs/ATTENTION_HTTP.md)。

Alpha 13 的 metadata 为 **v12**、UI 偏好 v7，其余格式 v1，继续使用 Alpha 7 同一运行库。推荐完整 ZIP 新目录。旧于 Alpha 7 的版本需要使用完整包升级运行库。Alpha 7 起的受管理安装也须满足完整更新合同、原作用域及相关 UI 正常退出。保留原安装及有效备份，不会自动搬迁 data、活 Run 或 Agent 对话。

旧 Alpha 3 的 `update download/apply` 不支持跨状态格式升级，不能将两个版本的 exe 直接互换或用旧程序回退已经迁移的数据库。首次体验请完整解压到新目录，保留原安装和有效元数据备份；没有自动搬迁旧 data／后台会话。明确迁移旧数据前，须核对原 backend/runtime/namespace/state 作用域，并使用 `metadata backup/check/restore` 的显式流程；不要手改数据库版本、清库或覆盖项目／Agent 历史。

Alpha 6 修复 Command 直接填写 `codex` 等 PATH 命令：`.exe` 原直接启动，`.cmd/.bat` 内部使用系统 cmd，保留逻辑 Agent 和参数；支持双引号分组及空参数，未安装／当前 PATH 不含入口准确报错。参数不作 shell 表达式展开，`.ps1` 仍需显式 PowerShell `-File`。新命令不继承旧 shell 的参数／环境；默认 shell 保持。

桌宠新增已验证的 Codex 英文授权／Plan 编号选择器，隐藏光标不再直接漏报；回答或取消后经有效双观察清除，选项移动去重。后台每 poll 最多两 pane、单 worker／两秒／16KiB 的完整 live-grid 观察，不读取历史、不写输入、不记录正文。仍为 WAIT? 推断，显式事项优先，静默不等于阻塞／卡死；工作台必须继续运行。当前复制／历史视图、裁切／改绑／其他语言或未声明表单有覆盖限制。

验证分层：Windows CI 的受控 shell／shim／后端取屏与资源门禁、隔离真实 Codex 0.173.0 的 PTY＋本地模型替身及帧重放分别记录；用户 Windows Terminal、真实安装 shim、表单准确率、原生宠物和升级交接仍需实机验证，不把 CI／替身称为现场修复。详见仓库 docs/testing/results/2026-12-03-alpha6-release.md、ADR-0092/0093。

此版补 Windows Ctrl+V 的有界粘贴、逻辑 Enter／通用键盘路由和正文中的行内 Markdown 点击；默认新建改为 tab_N 编号、名称＋可选命令，默认按首次记录时间排序并保留手动顺序。桌宠对已支持的当前 pane 稳定确认表单显示 WAIT? 推断提醒，只导航、不代答；观察鲜度与终端健康分开，不把一次短暂取屏失败直接当 LINK。不是任意 Agent 表单识别器。

会话删除、Shift+Tab、明确链接目标、终端流分型与 TUI 减压等 Alpha 4 能力保留。Ctrl+C 沿用原路径；真实 Agent 的 Ctrl+V／Enter、行内点击、表单准确率、退出 Agent 后冻结及宿主滚动条仍需实体 Windows 对照，不据本地／CI 结果宣称已现场修复。

完整解压新 ZIP 到一个可写的新目录，双击 **Start.cmd**。包内已附独立 Windows Terminal 与固定终端后台，不需要 WSL、Go、PowerShell 7 或单独安装 psmux；本轮实际环境和限制以发行验证报告为准。不要覆盖正在使用的旧安装目录。

首次打开是英文空工作区，管理模式按 `n` 新建普通系统 PowerShell；之后新建沿用最近成功配置，`N` 只编辑名称和一个可选命令，例如 codex、deveco、codeagent，留空使用默认终端配置；组默认目录隐式生效，高级 Args／Dir／Env 留在配置／CLI。默认新名为 tab_1、tab_2…，不批量改旧名称。`Alt+J/K` 切换会话，`Alt+1～9` 按当前已打开视图的位置直达，`F6` 切换管理／终端焦点，`Ctrl+S` 显隐侧栏。宿主自带“＋”打开英文标题 `Terminal` 的普通 PowerShell，它不会登记为工作台 Session。

关闭工作台保留后台 Run；再次双击 Start.cmd 接回同一安装目录的会话。电脑重启或 Agent 已退出后，恢复会话配置与恢复 Agent 对话是不同操作；对话恢复需 Agent 声明和明确恢复操作。

## 文件与命令

- `Start.cmd`：双击打开；启动失败时保留错误窗口。
- `asd.cmd`：在 PowerShell 中调用管理 CLI，例如 `.\asd.cmd version`、`.\asd.cmd list --json`。
- `asd-launch.exe`：固定启动入口，按 alpha.json 当前入口选择已校验的程序；更新后不用重新制作快捷方式。
- `alpha.json`：当前程序入口、哈希和便携 namespace；不要手改来绕过失败。
- `terminal-host`：本包独立的 Terminal 和初始英文配置；不会写系统安装的 Terminal 设置。字体使用 Consolas 10，不安装字体。
- `terminal-runtime`：固定修改版 psmux 与 ConPTY 运行库；不要单独替换其中任一文件。
- `data`：首次使用后生成，保存元数据、偏好和运行目录。不得随问题报告公开其中的私人内容。

示例（在解压目录中）：

```powershell
.\asd.cmd version
.\asd.cmd list --json
.\asd.cmd --pet
```

本包 Start.cmd 默认显示 Anya 桌宠，四帧为微笑睁眼、闭眼眨眼、举手提醒、歪头疑问；右键 Character: Cat／Anya 可临时切换角色。`asd.cmd` 继续原样转发 CLI 参数，直接运行它时桌宠默认关闭；显式 `.\asd.cmd --pet --pet-style anya` 开启 Anya，省略角色则为小猫。重复启动只定位原工作台，若要改变启动参数先正常退出 UI 再重开。退出 UI 不等于停止 Agent；停止只对已确认的目标操作。

## 新增快捷操作与范围读取

`F7` 打开指令片段库，先预览再粘贴，不自动追加 Enter。文件配置和原终端提交边界见仓库 docs/SNIPPETS.md。`Alt+1～9` 与 F7 均可通过 metadata.sqlite3 同目录的 keybindings.toml 重绑／禁用；新增的 workspace.tab_1～tab_9 参与原冲突检查，已有自定义 Alt+数字冲突时须明确改绑或禁用对应动作。

CLI 支持读取其他会话的当前屏幕与有界回滚范围：

```powershell
.\asd.cmd read --start-line -200 --end-line 20 SESSION_ID
```

替换为 list 返回的完整 Session ID；起止同时必填，两端包含，屏幕顶部为 0，负数为已保留历史。单次最多 2000 行／64 KiB；范围由当前屏幕决定，不是增量游标。无新输出时仍能读取已有文本，原默认 read --lines N 保持兼容。完整字段和范围／快照内部行号的区别见仓库 docs/AGENT_API.md。

## 更新与回退

管理模式 `U` 打开 Updates：`R` 检查、`D` 下载、`Esc` 返回终端继续使用、`C` 取消、`X` 丢弃。已校验候选按 `Enter` 审阅，默认取消；`Space` 声明其他工作台已关闭，`Tab` 选重启升级，再确认。正常退出后备份并切换入口，打开新 Terminal 窗口，保留后台 Run；无常驻更新服务，跨格式／终端库更新仍拒绝。

本包也保留显式同状态格式 update CLI。先 `.\asd.cmd update status`，选择真实已发布且带更新合同的 tag 下载；历史 Alpha 1 缺少合同会被拒绝。下载后正常关闭使用该安装目录的工作台，再 apply。当前数据保持，回退仅换程序；完整操作见仓库 `docs/UPDATES.md`，运行 `asd.exe help` 查看入口。

新 ZIP 包和仅程序更新的范围不同：CLI 更新不会替换固定 launcher／Terminal／外观设置。新机器首次安装用完整 ZIP；从旧 Alpha 1 转换需在保留原目录与数据的前提下按单独迁移说明操作，不把解压新包当作旧会话自动迁移。运行中的安装目录不要移动；移动一个全新未使用目录已纳入验证，存活 backend 的 runtime 身份不能靠搬目录恢复。

## 校验与边界

下载后用 `Get-FileHash -Algorithm SHA256` 比较 SHA256SUMS；manifest.json 覆盖初始包负载。运行后 data／宿主设置等会变化，更新后的当前版本以 `.\asd.cmd version` 和 alpha.json 为准，初始发行清单不跟随用户数据重写。

此包未签名，为实验性预发布，不能据此声称所有 Windows 10／11、字体／DPI／IME、鼠标或真实 Agent 已通过。附第三方许可、官方 Terminal NOTICE 和修改版 psmux 源码附件；整体发行许可审计及稳定版接受继续开放。首次启动失败请保留原目录，提供程序版本、校验值和可脱敏的错误，不要删库反复重试或公开会话内容。
