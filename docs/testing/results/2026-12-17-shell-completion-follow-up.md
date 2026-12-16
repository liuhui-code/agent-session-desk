# PowerShell 补全与读行器回退复验

2026-12-17，关联 ADR-0127／0126／0119／0113 与 TC-LCH-001。最新源码已本地通过，Windows 已关机，最终代码未在该机执行或替换 demo。

## 上轮 Windows 实测

用户授权后，按指纹备份并移除 `CurrentUser\Disallowed` 中这一条证书拒绝记录。备份保存在 Windows 隔离暂存目录，SHA256 `90e78625bd66ab45b9d7846f8d00ad42c0b73e36920dd98b9eea502c954e9cc8`。固定格式文件签名从 NotTrusted 变为 Valid，拒绝条目已移除，该操作前后执行策略和受信任发布者库一致。首条复合 SSH 命令超过 Windows 命令长度，未执行。拆分备份和移除后分别得到退出 0。[证书回执](2026-12-17-shell-reader-windows-evidence/authorized-certificate-result.json)。

系统 PowerShell 5.1 未改变策略的对照仍为 Restricted，Import-Module 失败。在用户授权的隔离进程级 RemoteSigned 下，实际固定包签名合同测试通过。候选 `44f81d6d` 的 8 项原生子测试中，3 个系统 shell 的补全开启路径失败，显示 TypeInitializationException，禁用的 3 项以及 PowerShell 7 开关各一项通过。PowerShell 7 开启路径实际加载 2.4.5 和桥接，首命令、无输入保持、明确输入和重连由对应原生测试验证。较短且隔离用户目录的 5.1 合成诊断可以查询模块选项。两种设置存在多个差异，不能确定长路径是剩余异常的根因。用户关机后没有再发起 Windows 连接。[实际进程回执](2026-12-17-shell-reader-windows-evidence/authorized-process-verification.json) · [原生测试摘录](2026-12-17-shell-reader-windows-evidence/authorized-native-outcome.txt)。

## 代码与验证

先在真实 PowerShell 进程中用合成模块模拟导入后类型初始化失败。旧代码未发起实际读行器检查，RED 为 Candidate health check did not run。修复后先查询刚导入模块的选项，再安装桥接。检查失败时恢复原读行函数，并通过现有模块的导出命令设置 Tab。中间一版用 Get-Command 查找 Tab，原恢复测试捕获它触发了 PSReadLine 自动导入。改为只看已加载模块的导出表后，原恢复用例与新回归一同通过。Restricted 时在移除旧模块前结束替换。

- macOS PowerShell 7.5.4 真实 PTY 的七个阶段通过。用读行器自身的 InlinePredictionColor 核对实际转义属性和新出现的历史后缀。用独立文件验证右方向键或接受 Tab 菜单候选均未执行，明确 Enter 后只执行一次。另验证 Esc／Ctrl+C 取消、前缀／反向历史及中文路径补全。
- Go 普通与 race 各通过 1439 顶层／3306 含子项，188 顶层／245 含子项按环境跳过，无失败。27 测试包通过，6 包无测试。vet、mod verify、生产文件行数、catalog 和 diff 检查通过。
- 新增真实 Windows 后端回归 TestWindowsShellCompletionNative，使用显式 shell 与固定运行库，在隔离历史中检查真实终端帧的样式、两条补全候选、接受后的光标及独立输出计数，并重连原 Run。backend 与 shellintegration Windows amd64 测试程序均交叉构建成功。该用例及最终 Windows Terminal 外层显示均待实机执行。
- DeepSeek 路由配置为 deepseek-v4-pro。首次委派只运行了已有包的交叉编译，未返回补丁。修正了第二次工作包的预检条件，但中断后工具单元不可用，未取得可验收回执。未应用委派补丁。

完整 Windows 复验需用已有启动模板显式选择允许加载官方固定模块的普通 PowerShell。系统 Restricted 的路径单独确认 Tab 和原生输入。两种路径都需验证新建、明确提交以及重连，现有 demo 仍为 `aa0ee27d`。
