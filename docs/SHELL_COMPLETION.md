# 普通 shell 的历史建议与补全

普通 Windows PowerShell／pwsh 新会话的增强已随 Alpha 8 发布；Windows **Agent Session Desk v2 Status Test** demo 现为 `aa0ee27d`，保留初始化失败回退修复并新增阿尼亚写作业动画，见[交付记录](testing/results/2026-12-15-new-session-autonomous-prompt.md#windows-demo-后续交付)。已有运行中的 shell 不会被自动写入初始化命令，请新建普通终端使用。下面建议按键适用于初始化成功的环境；旧运行时不兼容时恢复原生输入，可能不具备新建议能力。此回退修复尚未公开发布。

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

若新建 shell 仍为 PSReadLine 2.0.0、没有 PredictionSource，不应视为补全已启用。2026-12-17 真实 Windows SSH 检查发现有效 Restricted 策略及固定格式文件签名证书的 CurrentUser\Disallowed 拒绝，PS7 的 RemoteSigned 对照也失败；此次 demo 未更新。工作台不会自动更改策略、取消证书拒绝或确认信任；应先核实具体导入错误和签名状态。不要使用 Bypass、删除签名或盲目清空不信任库。[现场证据与下一步边界](testing/results/2026-12-17-shell-reader-signature.md#windows-10-ssh-后续已复现交付被模块信任阻断)。
