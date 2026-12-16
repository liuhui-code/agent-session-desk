# 普通 shell 的历史建议与补全

普通 Windows PowerShell／pwsh 新会话使用 PSReadLine 提供原生建议和补全。功能随 Alpha 8 发布，读行器回退随 Alpha 9 发布。最新源码增加读行器可用性检查，旧模块有菜单能力时仍启用 Tab。Windows **Agent Session Desk v2 Status Test** demo 目前仍为 `aa0ee27d`。升级后请新建普通终端，已有 Run 保留原读行器。

输入命令前缀后，shell 在行尾显示历史建议。历史来自 PSReadLine 自己的记录；新账户／空历史需先执行一些普通命令。只接受建议不会自动执行。

| 按键 | 操作 |
| --- | --- |
| → | 在行末接受整条建议；编辑行中仍向右移动 |
| Tab | 补全命令、参数或路径；多候选显示原生菜单 |
| ↑／↓ | 按已输入的前缀浏览历史；菜单内按原生规则选择 |
| Ctrl+R | 搜索命令历史 |
| Esc | 退出原生补全菜单 |
| Enter | 先按原生菜单规则接受候选；回到编辑行后再提交执行 |

F2 保持工作台重命名。Agent CLI 运行时，上述按键仍交给它自己处理；工作台不把 shell 建议覆盖到 Agent 的输入框上。cmd、bash、zsh 等保持各自原生能力，本轮未接入统一建议。

固定 PSReadLine 随程序提供，首次新建普通 PowerShell 时离线展开到用户缓存 `AgentSessionDesk/shell-completion`，后续校验复用。不会修改 PowerShell profile、全局模块／环境、执行策略或历史保存规则。命令历史继续遵循 shell 本身的保存和过滤设置；这不是工作台的 Session／Run 历史。

在启动工作台的环境，或对应 Launch 的 Env 中设置 `ASD_SHELL_COMPLETION=0`，可让新会话使用原来的 shell 启动方式。已运行的会话保持其当前设置。复杂自定义 PowerShell 参数、脚本文件、非交互命令不会被改写。

本地真实 PowerShell PTY 与 Windows 实体操作分别验收，见[验证报告](testing/results/2026-12-15-shell-history-completion.md)。


系统 PowerShell 5.1 若仍显示 PSReadLine 2.0.0，且 PredictionSource 无值，表示当前还是旧读行器。启用补全后，支持 MenuComplete 的旧模块仍可使用 Tab。灰色历史建议需要成功加载支持 History／InlineView 的新读行器。

使用已安装的 PowerShell 7 时，可在 [启动模板](LAUNCH_CONFIG.md)中将普通 shell 的 `executable` 配置为 `pwsh.exe` 的完整路径，参数使用 `["-NoLogo", "-NoProfile", "-NoExit"]`。也可用 CLI 显式新建，例如在安装目录执行 `asd.exe start -- pwsh.exe -NoProfile -NoExit`，前提是 pwsh.exe 在 PATH。新建后先执行一条普通命令，再输入它的前缀观察建议。

Windows PowerShell 有效策略为 Restricted 时保留系统读行器。其他模块加载或初始化失败也可回退。工作台遵循当前策略与文件信任设置。[现场证据和本地回归](testing/results/2026-12-17-shell-completion-follow-up.md)。
