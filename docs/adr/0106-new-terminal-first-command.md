# ADR-0106：新建普通终端后执行首条命令

日期：2026-12-13。状态：接受／已实现，Windows局部原生验证与demo更新完成；完整实体桌面／真实Agent另验。关联 FL-001/003/012/018、FR-01/11。替代 ADR-0090/0092 中常规新建表单第二字段的直接 executable／argv 语义；配置、CLI 与明确恢复原启动快照的合同保持。

## 用户决定

第二字段是普通交互终端启动后执行的第一条命令。命令不存在、返回失败或 shell 语法错误，都应在终端中显示结果并保留可继续输入的窗口，不能在创建前把它当可执行文件查找，也不把命令退出误作整个终端结束。

常规 `N` 仍只有 Name 与 First command 两字段，留空沿用原 default 配置。非空使用内部普通 shell，继承默认模板的目录／环境和选定组目录，不继承原程序的参数；第一条命令按该 shell 的语法执行，包括变量、单引号、内置命令、管道和重定向。界面不增加 shell 选择或聊天输入区。显式 `exit` 仍执行 shell 自身的退出语义。

## 启动方式与持久性

Windows 继续使用普通 PowerShell `-NoLogo -NoProfile -NoExit`，首条命令经 UTF-16LE／Base64 放入 `-EncodedCommand`。这只是启动参数编码，不解析或改写用户的 shell 表达式。`-NoExit` 保留同一 PowerShell 的输入循环、变量与目录，命令失败由 shell 自己输出；不启用 `-NonInteractive`。不通过界面连接后自动输入，不猜 Agent ready，也没有重连补发／后台自动消费队列。

Unix 开发路径以交互 `sh -i -c` 的固定 wrapper 对位置参数 eval，随后 exec 普通交互 sh。用户文本不拼入 wrapper；当前目录和导出环境沿用，未导出局部变量／函数不承诺跨 exec 保留。该 Unix 路径是本机进程回归范围，不扩大为 tmux／Unix 完整交互接受。

仍只保存原有 Launch 的 executable／args／cwd／env。最近成功快照保存 shell 与启动参数，下一次快速 `n` 是新的 Session/Run，会再次执行该启动命令；关闭／重开同一 Tab、重连和 UI 重启只接原 Run，不重放。metadata v12、launch.toml／last-launch.toml v1 与 ui.toml v7 均不迁移，运行库不变；旧直接程序快照不自动改写。

恢复中心“按原配置新建”明确使用用户已审阅的原结构化快照：未编辑其原程序字段时继续原 executable／args／env，清空使用 default，改为新命令才走上述普通终端首条命令语义。声明恢复与 CLI／模板直接启动保持原合同，不改变历史恢复授权或参数边界。

## 边界与验证

在创建前仅校验单行、合法UTF-8／无NUL及原64KiB字段上界；Windows 编码后参数还需在30,000字符的保守上界内，为真实 shell 路径与参数留出 CreateProcess 空间。错误不回显命令正文。现有后端环境／目标／传输守卫保持，不以 Base64 绕过用户 argv 的原守卫；这里明确传输的是 shell 启动程序而非直接 Agent argv。

沿用原一次 Start、元数据提交、未知结果禁止重试与最近配置保存顺序。命令是否成功不是创建成功条件；观察到写入或终端存在也不声称 Agent 已接受／完成。

[专项报告](../testing/results/2026-12-13-initial-command.md)记录 RED→GREEN、shell状态、失败后输入、重连身份与不重放、完整Go检查、Windows原生与demo交付的实际范围；不以交叉构建替代Windows执行，也不提升真实Agent、实体桌面、IME或完整接受。

## 一手依据

Context7 `/microsoftdocs/powershell-docs` 返回官方 `about_Pwsh` 7.7 的 `-NoExit`、`-EncodedCommand` 和 UTF-16LE 示例；不能据此升级当前使用的 Windows PowerShell 或把文档当成本轮原生结果：[Microsoft 文档](https://github.com/microsoftdocs/powershell-docs/blob/main/reference/7.7/Microsoft.PowerShell.Core/About/about_Pwsh.md)。现有普通 PowerShell 原生测试已经使用同样的固定启动开关，本轮另以用户字段的成功／错误场景验证。Context7 未找到合适 POSIX sh 条目，Open Group 页面读取失败；Unix仅以实际本机进程证据列示，不声称已核验完整规范。
