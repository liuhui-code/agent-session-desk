# ADR-0092：Command 参数与 Windows 批处理入口的内部适配

- 日期：2026-12-03
- 状态：已接受／实现；隔离 Windows 合成通过，用户 Windows Terminal／真实 Agent 待验
- 关联：FL-001/003/012/018，补充 ADR-0007，替代 ADR-0090 的单 executable 字段限制

## 问题与确定的分支

Alpha 5 在 Windows 的 ResolveLaunch 先按目标 PATH/PATHEXT 查找，然后统一拒绝 .cmd/.bat/.ps1，提示显式 cmd.exe /c。它在创建后端 Session 前发生；“找到 npm shim”不能被等同于“程序未安装”。Windows Terminal 是外层宿主，不决定本应用是否允许这个入口。

隔离 Windows run 47014354790 在相同受控 PATH 下比较普通系统 cmd、已发布 Alpha 5 与固定官方 psmux/ConPTY：普通终端可运行自建 codex.cmd → fixture，Alpha 5 确实返回该拒绝，真实后端实验能保持包含空参数、空格、中文、引号、反斜线和元字符的参数。模拟 shim 不是安装／调用真实 Codex，不算用户 Terminal GUI 实测。原始与后续验证见[专项报告](../testing/results/2026-12-03-command-launch.md)。

## 用户入口

继续只显示 Name＋Command，不恢复 shell／环境／参数选择。Command 支持程序＋参数，双引号分组与反斜线在引号前的行为采用 Windows CRT argv 约定；单引号是普通字符，不作为 PowerShell 表达式解析，不做变量、管道、重定向或命令列表展开。已有完整可执行路径先按原样匹配，保留无引号但实际存在的带空格路径；有参数的带空格程序路径应加双引号。空 Command 使用原默认配置，空参数保持，坏引号给出无正文的具体错误。

显式 Command 清除旧 shell Args/Env，组 cwd 保留；恢复快照未改命令仍保留原结构化参数。配置／CLI 的独立 executable＋args 不重新拆分。不存在命令明确报当前工作台 PATH/PATHEXT 查找失败，安装后环境未刷新需重开工作台，不改注册表／全局 PATH、不猜另一个程序、不自动重试。

## Windows 物理启动

PATH/PATHEXT 顺序保持；找到 .exe 走原直接 argv。允许 .cmd/.bat 成为逻辑启动项，.ps1 继续要求明确 PowerShell -File。Session.Command、SaveLaunch、最近配置都保留已解析的 Agent 路径及原 Args；不将内部 cmd 写成用户 Agent 配置。

仅在 backend 创建的物理命令副本上适配：使用 Windows GetSystemDirectory 下真实 cmd.exe，/d 禁止 AutoRun、/v:off 禁止 delayed expansion，/c 执行后退出。不从 PATH 或 ComSpec 选择解释器。固定 cmd 尾项只有 `%ASD_INTERNAL_BATCH%`；将始终用双引号包围的已解析脚本路径及按 stdlib EscapeArg 编码的 argv 放入该 pane 的单个临时环境值。Windows 合法文件名不含双引号；路径中的 &／括号即使不含空格也必须引用，不能用 CRT 的“含空格才引号”规则代替。固定尾项没有空格／引号，避免 psmux portable-pty 的 CRT encoder 再次改写 cmd 的整个命令体；环境展开不递归插值参数中的 `%PATH%`，不把用户字段当 shell 命令列表。

该间接路径必须由真实系统 cmd 和产品实际 psmux 版本验证参数回执及不执行元字符的 canary，不能仅凭编码字符串一致认定安全。保留原逻辑 payload 的后端拒绝规则，并检查物理副本，不能借环境编码绕开 -x=value／分号等已知传输守卫。预留内部环境名，用户显式冲突时报错；内部值不持久化、不记录普通输出，不改变父进程环境。

run 47016708747 的最小化控制确认：普通空格路径、百分号／感叹号路径及强引号参数保持；未引用的无空格 &／括号路径准确复现 `was unexpected at this time`，强制路径引用后成功，canary 未创建。该 run 整体仍为失败：产品尚未强制路径引号，另有 `.exe`／`.EXE` 大小写的测试断言错误；两者分开修正，不降低失败案例。最终同提交原生复验见专项报告。

遵守 cmd 的有界长度与单行限制，过长／无法保真的输入在创建前准确拒绝，不静默截断、降级、重新解释或双发。额外长期进程只有 batch 本来需要的 cmd；不用 PowerShell 辅助层、每会话 Go broker 或常驻 launcher。保留当前 pane 身份、失败／不确定结果和精确目标清理。

## 验证与兼容

逐行为 RED→GREEN：已发布拒绝、UI 双引号参数、实际 exe／cmd shim、同一逻辑启动快照、默认 shell、未安装／PATH 不含、PATHEXT 顺序、空参数／Unicode／引号／尾斜线、元字符 canary、系统 cmd 身份与冲突／长度拒绝。比较固定官方后端与已发布便携 bundle，后者不可用时不以官方后端代替接受。

SQLite v12、TOML、更新协议和运行库不变，无新依赖。只保存在独立修复分支，不部署、不移动 Alpha 5 标签、不发布；本机自动化、Windows Server 2025 原生合成、用户 Windows Terminal／真实 Agent 分列。

最终 b1bf359 的 [Windows run 47017728544](https://github.com/liuhui-code/agent-session-desk/actions/runs/47017728544)专项 11 顶层／24 含子测试通过、无失败或跳过；包括无参数 `codex`、真正求值后的默认 shell 输出、官方及已发布便携后端、参数 canary 和逻辑快照。完整本地普通／race／vet／模块／catalog／行数复验通过；尚未在用户 Tab3、真实 Codex npm shim 或实体 Windows Terminal 上验收，Alpha 5 原包不包含修复。

## 一手依据

- [Go Command](https://pkg.go.dev/os/exec#Command)：CRT quoting 不适用于 cmd/batch；实现参考本仓库 Go 1.27.4 的 syscall.EscapeArg，不复制第三方代码。
- [Microsoft cmd](https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/cmd)：/d、/v、/c 及引号处理；本方案不以 Unix 引用或 PowerShell 插值替代。
- [cmd 长度边界](https://learn.microsoft.com/en-us/troubleshoot/windows-client/shell-experience/command-line-string-limitation)。
- 固定 psmux 3.4.0 源提交／官方哈希见 tools/ci/windows-dependencies.json；实际便携 bundle ff9d8893… 的 source ZIP SHA256 为 536b372a…，portable-pty `src/cmdbuilder.rs::cmdline/append_quoted` 用 CRT 编码，不能直接套用 cmd tail 双引号。

2026-12-03 发布补验：经用户明确授权，原修复及 48a508e 以祖先保留并合入 main，进入 Alpha 6（产品 7b5d4fd）。同提交命令专项 47041274531 为 12 顶层／27 含子项零失败零跳过，包含新增两后端 live-grid 检查；完整 Verify／portable 门禁也通过。具体构建与附件见 [发布报告](../testing/results/2026-12-03-alpha6-release.md)。用户 Tab3、真实 npm shim 和实体 Windows Terminal 仍待验；不改动 Alpha 5 原包或用户安装。

2026-12-13 后续：[ADR-0106](0106-new-terminal-first-command.md)替代常规新建表单第二字段的直接程序／argv语义，改为普通终端的首条shell命令，失败后保留交互窗口。本文原配置／CLI及明确恢复原快照的结构化合同保留。
