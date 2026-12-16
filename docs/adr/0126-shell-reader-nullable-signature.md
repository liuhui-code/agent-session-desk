# ADR-0126：按固定 PSReadLine 的精确可空参数绑定 ReadLine

- 日期：2026-12-17
- 状态：局部实现；Windows SSH 实测被模块信任阻断，demo 未更新
- 关联：ADR-0113／0119、FL-001／002／018、FR-01／02／11、TC-LCH-001

用户在 demo 中确认 PSReadLine 为 2.0.0，PredictionSource／PredictionViewStyle 没有值。这确认当前会话未得到预期的新预测读行器，不能据“曾更新 exe”声称功能可用；它本身不证明导入失败的准确阶段。

读取固定 2.4.5 包的实际程序集，三参数 ReadLine 的第三个参数是 System.Nullable<System.Boolean>，当前桥接却以 System.Boolean 请求 GetMethod。本机 .NET 运行时接受这种转换，因此旧真实 PTY 测试通过不能保证精确参数合同正确。新增实际程序集＋严格参数匹配代理回归，旧代码得到 Native shell reader unavailable；此代理是可移植合同测试，不冒充 Windows 默认 Binder 或用户现场异常的捕获。

reader.ps1 只把反射参数类型改为 Nullable[bool]，精确匹配固定包。原程序集来源、方法调用、原生缓冲／历史／补全与键位均沿用；保留初始化失败的完整恢复，不重试、不注入 Enter、不放宽执行策略或更改 profile。首命令仍只在新 Run 执行一次，重连不重放。

Windows 默认 shell 的原生回归随之提高成功条件：补全启用时，包括初始仅系统旧模块路径的场景，都必须得到 2.4.5 和有效桥接；不能把回到 2.0.0 作为功能通过。禁用路径及真正部分导入失败的独立恢复回归保留。未执行 Windows 原生用例，不能声称该门槛已通过。

本地真实 PowerShell PTY、签名 RED→GREEN、全部检查和剩余项见[报告](../testing/results/2026-12-17-shell-reader-signature.md)。已有 Run 不热替换读行器；本地提交不会自动更新 Windows demo。此次匹配修正是可核验的代码缺陷修复，用户机器是否还有旧程序集、宿主能力或策略等阻碍仍须真实 Windows 验证。

2026-12-17 Windows 后续：经用户指定 SSH 连接实际执行，系统 PS5.1 的有效 Restricted 与固定格式文件签名证书在 CurrentUser\Disallowed 的拒绝均有证据；PS7 RemoteSigned 对照仍被拒绝。真实原生回归整体失败，三个系统 shell 开启补全仍为 2.0.0／无桥接。精确签名修正不足以解决该机器加载限制；不更改证书／策略、不切换 demo。详见[现场回执与范围](../testing/results/2026-12-17-shell-reader-signature.md#windows-10-ssh-后续已复现交付被模块信任阻断)。

后续 [ADR-0127](0127-shell-reader-health-and-tab-fallback.md)记录证书授权复验，以及候选类型初始化失败时的回退和旧模块 Tab 菜单。
