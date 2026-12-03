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

## 可核查的断点

固定 Alpha 5 源码：

- [simple_launch.go:33](https://github.com/liuhui-code/agent-session-desk/blob/a42d6ef47a1e03bbcbe5753c03bc4367193ac2e8/internal/ui/simple_launch.go#L33)把整个 Command 当成一个 executable，主动清除旧 shell 参数／环境。
- [Manager.Start:38](https://github.com/liuhui-code/agent-session-desk/blob/a42d6ef47a1e03bbcbe5753c03bc4367193ac2e8/internal/manager/manager.go#L38)先 ResolveLaunch，再调用 Terminal.Start；[ResolveLaunch:38–46](https://github.com/liuhui-code/agent-session-desk/blob/a42d6ef47a1e03bbcbe5753c03bc4367193ac2e8/internal/session/launch.go#L38)先查找，然后拒绝 .cmd/.bat/.ps1。提示中的 cmd 不是创建字段要求、Windows Terminal 的检查或后端启动错误。
- 同一文件 resolveExecutable 使用目标 cwd／有效 PATH/PATHEXT；不隐式搜索当前目录。找不到入口是另一条错误，不会返回“显式 shell”。用户现场未读取 where/Get-Command 或文件，因此不能仅凭反馈断言其安装路径、脚本格式或真实版本。
- backend.StartRun 仍二次 Resolve 与校验原始传输；新的适配只作用物理命令副本，liveRecord.Command 和 Manager.SaveLaunch 保留 Agent，不能把 cmd 替代为恢复命令。

## 证据与迭代

| 阶段 | 源码／执行 | 结果与范围 |
| --- | --- | --- |
| UI RED | [red-ui-arguments.txt](2026-12-03-command-launch-evidence/red-ui-arguments.txt) | 原代码把带参数 Command 整体当 executable |
| UI GREEN | [green-ui-arguments.txt](2026-12-03-command-launch-evidence/green-ui-arguments.txt) | 直接 argv 保持双引号分组／空参数，清除旧 Args/Env |
| 初始 Windows | d68947a，[run 47014354790](https://github.com/liuhui-code/agent-session-desk/actions/runs/47014354790)，job 143939976085 | 原生 Server 2025／官方 psmux：3 个子用例通过。相同受控 shim 普通 cmd 可运行，公开 Alpha 5 准确复现拒绝；实验传输参数回执一致。[原始日志](2026-12-03-command-launch-evidence/windows-run47014354790-baseline.txt) |
| 强边界 Windows RED | be16fad，[run 47016040206](https://github.com/liuhui-code/agent-session-desk/actions/runs/47016040206)，job 143945669117 | 普通路径的修复后 CLI／未安装诊断在官方及实际便携后端均通过；混合特殊路径＋强参数的 4 例无 fixture 启动，整套失败，不作为接受。[原始日志](2026-12-03-command-launch-evidence/windows-run47016040206-failed-boundary.txt) |
| 路径最小化 | 5f92ae2，[run 47016708747](https://github.com/liuhui-code/agent-session-desk/actions/runs/47016708747)，job 143947871767 | 整体失败保留。pane 实际错误 `\\codex.CMD was unexpected at this time`；12 个普通 cmd 控制中，仅未引用 &／括号目录的 2 例失败，其余实际 argv 相同、canary 未创建。Windows argv 196 组合、PATHEXT 与 .ps1 边界通过。默认 shell 已运行；exe 启动参数正确，仅大小写敏感的路径断言失败。[原始日志](2026-12-03-command-launch-evidence/windows-run47016708747-isolation.txt) |
| 修正后 Windows GREEN | b8a49cd，[run 47017359942](https://github.com/liuhui-code/agent-session-desk/actions/runs/47017359942)，job 143950096019 | 官方／便携 `.cmd/.bat` 的强参数／逻辑快照、当前 CLI、未安装、系统 cmd／长度／预留环境与原传输守卫、默认 shell／exe 均通过；原失败组合未删除。[原始日志](2026-12-03-command-launch-evidence/windows-run47017359942-green.txt) |
| 最终 Windows | b1bf359bbfd44c82baaa0bdc218531b592b79bbd，[run 47017728544](https://github.com/liuhui-code/agent-session-desk/actions/runs/47017728544)，job 143951357570 | **11 顶层／24 含子测试通过，0 失败／跳过**；保留全部前述矩阵，再加官方／便携的无参数 `codex`，默认 shell 等待拼接求值输出而非命令回显。[原始日志](2026-12-03-command-launch-evidence/windows-run47017728544-final.txt)及[摘要](2026-12-03-command-launch-evidence/windows-final-summary.json) |

第一轮 Windows 镜像 windows-2025；第二轮 Windows Server 2025 10.0.26100，runner image windows-2025-vs2026/20261123.321.1，Go 1.27.4。官方后端 SHA256 bbe825a30f7cddc91b043084049143a381aba5f7e9e36e4d0bb587e296d262ca；便携 bundle 由已发布 Alpha 5 ZIP 的 80a2e595… 摘要及 Backend.New 的内部运行库摘要共同核验，psmux 为 ff9d8893…；没有把较新源码当现场发布二进制。

失败后增加独立的脚本路径／强引号参数控制矩阵、canary 和合成 pane 错误快照；保留原失败案例。确认 cmd 不能沿用“无空格就不引用”的 CRT 文件名规则：产品只对脚本路径始终加引号，参数维持已验证的单次环境展开传输；不移除特殊路径或吞错误。exe 路径按 Windows 大小写语义修正断言，没有改产品查找顺序。最终 run 整体 success，原默认资源 probe job 因选择 command_entry 模式明确跳过，不能把本专项称为全量资源／发布门禁。

最终原生后端包耗时 11.085s，session 包 0.209s；196 个 stdlib Windows argv 组合属于后一包的同一个测试，不把它算作 196 次独立 Agent 运行。最终 artifact 15677661981，1,893 bytes，GitHub 摘要 `sha256:b5f87d83c5c3af50b0ac26688dc61d539035721b15e8fe1b34e19670edeb86a8`。下载日志本地归档，文件校验见同目录 EVIDENCE_SHA256SUMS；该摘要是 GitHub artifact archive，不混同为原始 probes.txt 摘要。

## 实现与兼容矩阵

| 输入／入口 | 结果及回归 |
| --- | --- |
| 空 Command | 保留 default 模板或原普通 shell；不恢复高级选择字段 |
| `codex` 解析到 `.exe` | 原直接 executable＋argv，按有效 PATH/PATHEXT 选择，不加 cmd |
| `codex` 解析到 `.cmd/.bat` | `internal/session/launch.go` 不再拒绝 batch；`internal/backend/batch_launch_windows.go` 仅适配物理启动，系统 cmd `/d /v:off /c`＋单个临时环境值；不从 ComSpec/PATH 选择 cmd，无额外 ASD broker/helper |
| `codeagent --model "with spaces" ""` | `internal/session/command_line.go` 生成直接 argv；`internal/ui/simple_launch.go` 及实际表单回归保护参数边界、清除旧 shell Args/Env。单引号为普通字符，不执行 shell 展开 |
| 带空格程序路径 | 已存在的完整路径先原样匹配；带参数程序路径用双引号。结构化配置／CLI args 不重新拆分 |
| 未安装／当前 ASD PATH 不含 | ResolveLaunch 在后端创建前报当前 PATH/PATHEXT 查找失败并提示环境刷新；无 Session 遗留，不再误提示必须填 cmd |
| 不完整双引号 | 表单提交前准确报错，不回显参数正文、不调用 Start，不改草稿／最近配置 |
| `.ps1` | 保留明确 PowerShell `-File` 要求；不是 batch 自动适配范围 |
| `-x=value`／独立分号等已知传输风险 | 在编码前按原逻辑 payload 拒绝，未绕过 psmux 守卫；内部环境冲突、CR/LF、cmd 长度超限也在 Probe／创建／身份确认前拒绝 |
| 逻辑会话／恢复／快建 | Manager.SaveLaunch 与 Session.Command 仍是 resolved Agent 路径及原 argv，独立 SQL 观察确认临时环境不进入快照；未改 SQLite v12、配置结构、Run 或原失败／不确定清理语义 |

没有读取用户文档／表单或真实 Agent 输出。脚本自身若主动执行参数，仍属于脚本语义；本修复没有把任意 `.cmd` 内容或任意用户自选 shell 标为安全沙箱。实际受控 `%*` shim 的参数与 canary 证明的是本适配层，在已测 Windows／两后端组合下的传输行为。

## 本地验证与现场界线

本机 darwin/amd64、Go 1.27.4：最终产品源码上重新执行完整 `go test -count=1 ./...`、`go test -race -count=1 ./...`、`go vet ./...`、`go mod verify`、source limit 和 `test_catalog.py check --generated`，均通过；另完成 Windows amd64 交叉构建与 Windows 两包测试编译。产品源文件均小于 500 物理行。首次受限运行的后端握手测试因沙箱禁止 loopback bind 失败，获准隔离 loopback 后完整复验通过，没有改测试预期。最终日志见证据目录 final-local-*；Windows 交叉构建单独记账，不替代上面真实原生执行。

Windows CI 只访问隔离临时目录、随机私有 namespace 和独立 fixture，按原 Session/Run 精确清理，不连接用户 Windows、不触碰 Tab3 或日常数据库。它不是 Windows Terminal GUI、真实 Codex npm 安装、认证、输入法、快捷键或用户项目的验收。后续实测需记录同一个 ASD 进程环境下实际解析到的 exe/cmd 路径，分别验证普通终端与创建表单，不能以新开 Terminal 的更新 PATH 代表旧 ASD 已刷新。

## 保存状态

独立分支 fix/windows-command-entry；产品最终修改在 b8a49cd，b1bf359 只补无参／实际 shell 输出回归及 Ledger，后续提交仅整理文档与证据。原 main `9baddbd`、Alpha 5 tag／六附件未改，未部署、未发布、未合 main。为完成原生验证仅推该隔离分支并手动触发现有 windows-gates，没有操作用户安装、原会话、项目或 Agent 历史。
