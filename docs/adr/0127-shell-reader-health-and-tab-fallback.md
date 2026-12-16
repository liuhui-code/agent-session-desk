# ADR-0127：确认读行器可用后接管，保留旧模块的 Tab 补全

2026-12-17，已实现并完成本地验证。补充 ADR-0113／0119／0126，关联 FL-001／002／018 与 TC-LCH-001。

固定包导入成功、ReadLine 方法可反射时，PSConsoleReadLine 仍可能在首次实际调用时抛类型初始化异常。启用前调用刚导入模块导出的 Get-PSReadLineOption。失败沿用原模块及读行函数恢复，成功才安装精确签名桥接。Windows 有效策略为 Restricted 时直接保留原读行器，避免尝试导入会被限制的脚本格式文件。

Tab 菜单使用当前已加载 PSReadLine 的导出命令。原模块支持 MenuComplete 时，Blocked 或恢复路径仍可用 Tab。History／InlineView、右方向键及历史搜索配置只用于通过检查的新读行器。回退后不会通过限定名称查找触发自动导入。若当前读行器不支持菜单，则保留 shell 原配置。完整功能可用明确配置的普通 PowerShell 7 会话使用。

工作台不调整执行策略、信任库或历史保存规则。保留固定模块校验、Agent 原生输入、只在新 Run 初始化和首条命令仅执行一次。用户在 SSH 排障期间授予的单条证书处理和隔离进程 RemoteSigned 授权不写入产品。

[本地行为回归、上轮 Windows 证据与待实测项目](../testing/results/2026-12-17-shell-completion-follow-up.md)。
