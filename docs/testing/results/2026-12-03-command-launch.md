# Windows Command 字段启动诊断与修复

基线：已发布 Alpha 5 `a42d6ef`，当前 main `9baddbd`（仅后补文档），独立修复分支 fix/windows-command-entry。主工作树初始干净；不触碰用户 Tab3、日常安装或会话，不改已发布字节／标签。

## 反馈环与假设

1. PATH/PATHEXT 找到 codex.cmd，然后 ResolveLaunch 的脚本守卫主动拒绝。预测：普通终端可运行受控 shim，Alpha 5 相同 PATH 的 CLI 返回 script entry requires an explicit shell，后端未创建 Session。
2. Command 输入含参数时，ADR-0090 的整个字段被当 executable。预测：单个真实程序成功，追加参数后查找整个字符串失败。
3. ASD 与普通 shell 的继承 PATH 不同。预测：同一 scope 指定相同受控 PATH 后差异消失；若仍为显式脚本拒绝则不能归因 PATH 找不到。
4. 后端传输／ConPTY 改写命令行引号。预测：绕开原始脚本拒绝后的真实 psmux 与独立 fixture argv 回执出现差异。

源码已找到完全吻合的错误：internal/session/launch.go ResolveLaunch 在 Windows 将 .cmd/.bat/.ps1 拒绝并提示显式 cmd.exe /c 或 pwsh.exe -File；Manager.Start 先调用它，再执行 Start，因而该提示不是 Windows Terminal 要求用户选择 cmd，也不是用户必须配置一个额外 shell 的产品决定。

## 隔离 native 探针

保留原 windows-gates 默认资源诊断，新增显式 command_entry 模式，只在独立分支手动触发。校验最终源提交、固定官方 psmux 与 Alpha 5 exe 摘要，使用自建 codex.cmd → asd-fixture 的受控链；比较普通 cmd 与真实 psmux/ConPTY 的参数回执。它不是已安装 Codex，也不是用户 Windows Terminal GUI 实测；若将来调用 runner，结果独立追加。

初始探针刻意覆盖空参数、空格、中文、引号、反斜线及 shell 元字符，先确定现有终端库的实际能力。不会仅删除脚本守卫并猜测引用规则。合成参数／fixture 允许记录，用户命令、环境秘密和真实终端输出不读取或持久化。

官方依据：[Go os/exec](https://pkg.go.dev/os/exec#Command) 明确 Windows 的常规 quoting 不适用于 cmd.exe／batch；[Microsoft cmd](https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/cmd) 定义 /d、/s、/v 与引号规则。Context7 已核对 Go 文档，最终实现须以固定后端和真实参数探针为准，不从 PowerShell／Unix 的命令行语义推断 Windows 批处理。

实际 RED/GREEN、修改、ADR 与现场待验在完成后追加。
