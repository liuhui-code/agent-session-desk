# 终端 Markdown 链接悬浮、目录与行内识别

2026-12-20，TC-TRM-020，补充 ADR-0052／0083／0087。基线为 Alpha 11 和当前本地工作区。

- 修复前三条路径分别失败：Ctrl 悬浮未安排解析；目标 PowerShell 已改变会话目录但后端仍选有效的旧进程目录；先出现非 Markdown 路径后，旧的裸文件名歧义标志阻断了后续独立引用。另对中文引号、全角括号和包含连接词的未加引号长路径保存了失败对照。
- 悬浮和点击共用当前有权会话图像的 grapheme 格映射、显式 OSC 8 或文本目标和文件解析。悬浮校验只保留一个请求，同一范围内移鼠标不重复查询，确认后只给目标格加下划线；点击仍重新解析。Ctrl+hover 本地用固定输入解码器的 SGR 无按钮移动回放。对照验证了图像切换、Ctrl 放开、颜色跨 run、宽字、迟到回执和普通程序鼠标。
- 新建的受管交互 PowerShell 把会话自己的文件系统位置随提示符报告。后端对匹配的 PowerShell 使用 parser 的报告，不使用进程目录冒充 runspace 位置。旧提示符无报告时拒绝相对解析。切到非文件系统 provider 会撤销前一目录。其他程序仍走固定后端原生查询，并保留该后端的回退语义。相对路径以点击时的目录为准。
- 真实本机 PowerShell 7.5.4 经过 Alpha 11 固定 vt100 解析器，核对两个含中文、空格及分号的位置变更、原提示符和非文件系统标记。Shell 进程和工作目录为隔离夹具。原命令退出状态另经本机复核。后端模型核对原 Session／Run／pane 身份，Windows 原生测试设计为两个真实 PowerShell Run 各 `cd` 到不同目录，并用同名文件核对结果。
- 行内回归覆盖前后正文、多个独立路径、带引号的 Windows 文件名、ASCII／全角括号、中文句读、基本 Markdown 和明确 OSC 8。必须引用含歧义空格或括号的文件名。点击路径仍走已有本地 Markdown 常规文件检查与系统编辑器策略。

Windows 诊断 SSH 两次连接超时。Windows 产物和独立测试已交叉构建，本轮没有 Windows 原生执行、实体鼠标／渲染或编辑器打开记录。Windows Terminal 的 SGR 鼠标移动模式可报告带 Ctrl 的位置变化，部分宿主不会报告指针静止时单独按放 Ctrl。新受管 PowerShell 提示符报告需要在新版下启动该 shell，旧 shell 不会被注入命令或替换。没有更新 demo、提交或发布。

Windows 候选产物 SHA-256 为 `85d9cc4b1c0d6f408bbf1bb536808d88b160ebcea6fdcf7e848df6e4ff3d4237`，源码清单 SHA-256 为 `6fccf1d0378d27286b4f51c8f0262448781607c19fcbafc2abb0a6c0ba8c2ce2`。

最终全量 `go test`、`go test -race`、`go vet`、模块校验、用例目录、源文件行数和差异检查均通过。

原生 cwd 证据由 Loom mapper 和 builder 分工追踪与验证。CodexSaver 的行内解析工作包未调用模型、未返回补丁，Codex 完成实现。独立 critic 补充了中文标点、未引用绝对路径歧义、取消与 Windows 目录回退的测试边界。

## Windows demo 后续

随后在 Windows 10 build 19045 用上述候选程序完成启动探测，并用同源测试程序通过原生 PowerShell 5.1 和 PowerShell 7 的目录变更用例。两者均验证两个独立 Run 下的同名文件解析、非文件系统位置和错误 Run 的拒绝。程序已部署至 **Agent Session Desk v2 Status Test**。实体鼠标和编辑器打开仍待验证。[实际交付](2026-12-20-windows-demo.md)。
