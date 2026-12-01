# Agent 退出后终端断流：分支定位与本地修复

2026-12-01，基线 `e693066`，保留 `58d0a78` 会话删除和 `e693066` Shift+Tab 提交。本轮无 Windows／SSH 连接、无推送／发布／日常安装更新。用户现场顺序为：会话内启动本地 Agent → 退出回原 shell → 等待 → `terminal not interactive: terminal stream read failed or exceeded frame limit`。

**结论：已定位这句错误的确切代码分支，并修复错误原因混淆及未完整定界帧被接受的问题；没有复现或确认 Windows 现场断流根因，不能宣称现场冻结已修复。** 本地静默、NC、画面状态恢复和旧流回调未复现同类断流；实际回环连接重置能触发同一旧分支。决策见 [ADR-0081](../../adr/0081-terminal-stream-failures-and-record-boundaries.md)。

## 原错误到底说明什么

基线 `internal/terminal/psmux_screen.go:80–84`：循环退出后若 `c.scanner.Err()!=nil`，直接返回上述合并错误。故它只能证明 **Scanner 读取／分词失败**，不证明实际帧超限。

| 候选 | 固定代码／本地结果 | 是否能解释现场 |
| --- | --- | --- |
| 正常 EOF | 固定 Go 1.27.4 Scanner.Err 将 EOF 过滤为 nil；旧产品返回另一个 disconnected 错误 | 单纯正常 EOF 不走用户所报旧分支；实际连接关闭也可能表现为 reset／读错误 |
| 正常空闲／NC | [psmux.go:57,73](../../../internal/terminal/psmux.go#L57) 握手 3 秒期限成功后清零；后续 [input.go:50](../../../internal/terminal/input.go#L50) 仅设置 WriteDeadline。readScreen 忽略 NC／空行；Next 调用自身 context 超时不会终止后台读取 | 本地静默超过 3 秒仍可输入，不能认定产品存在固定“空闲超时” |
| 真正超限 | Scanner.Buffer 固定 2 MiB；ErrTooLong 原来与读错误同文案。本轮注入 >2 MiB 行，稳定触发；最大合法 LF／CRLF 记录仍通过 | 现场帧字节数未知，没有以窗口大小／猜测认定超限，也未增大限额 |
| 连接 reset／读错误 | 本机真实回环 TCP 空闲后仍可发键；SetLinger(0) 关闭对端导致 macOS ECONNRESET=54，命中旧同一通用分支。Windows 10054 仅注入数值检查 | 是与报错相容的路径；不是 Windows 实际 reset 证据 |
| 控制序列／画面状态 | 原始 VT 由后端 parser 处理，应用只读 JSON。非法 JSON、控制字符、身份或尺寸不符有独立错误，不直接走合并读取错误 | 可能间接影响后端／大小，但当前没有这种因果链证据 |
| 过期回调 | [workspace.go:401–406](../../../internal/ui/workspace.go#L401) 先比连接代次，再处理错误；旧读／写回调均被拒 | 本地复验不影响恢复的原视图，不能据此声称现场一定有旧回调 |

Go 源码依据为本地固定工具链 `src/bufio/scan.go:98–102,200–202`，不是最新 master。Context7 对 `/golang/go` 的 deadline 解释用于核对概念；最终以实际固定实现与探针为准。扫描器错误后的终止是粘性的，不能不分原因继续 Scan 或只吞掉超时。

## 固定后端的空闲读写

研究 Alpha 3 已发布源码归档 SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，成员及函数摘要见[来源记录](2026-12-01-terminal-stream-evidence/backend-provenance.json)与[后端成员摘要](2026-12-01-terminal-stream-evidence/backend-reference.json)。没有运行该 Windows 后端镜像。

- `src/server/connection.rs:1251–1274` 的 PERSISTENT 模式有独立 writer、受限最新帧槽和 5 秒 socket 写入预算；不是每隔 5 秒必然关闭。
- `:1890,1928–1958` batching reader 使用 10ms read timeout；persistent 且 is_read_retry 为 true 时继续等。`:1149` 原判定函数对 WouldBlock／TimedOut／Interrupted，以及 Windows 原始码 997／10004／10060 接受重试。本机逐字提取执行 **2 项测试通过**，真正 reset／broken-pipe 等不重试；纯谓词测试不证明实际 Windows 错误形态。
- `:1928–1943` 的 Ok(0) 仍作为 EOF 拆除连接；源码注释提及部分 Windows 栈的超时形态，但本轮没有实际返回记录，不能把真实 EOF 一概当空闲忽略。
- `:1359–1380` 等待 dump-state 响应超出 5 秒、响应通道断开或真实写失败会退出 writer；`:1309–1326` Guard 关闭 socket 并通知 detach。这可使客户端看到 EOF 或读错误，但需要后端退出原因才能与现场关联，不能把服务端预算称作客户端正常空闲过期。
- `src/layout.rs:986–997` alternate-screen hint 含末行非空启发式，不能作为 Agent 活着的证据；mouse hint 源于 parser 声明。`:1001–1114,1252` 序列化可见 rows_v2，copy-mode 还可含 content；不据此凭空推算现场帧字节数。Agent 是否正确撤销输入模式须真实记录，应用不通过重启 shell 来“恢复”。

## 已修复的两个确定缺陷

1. [stream_error.go:25](../../../internal/terminal/stream_error.go#L25) 将读取错误分为明确文案：EOF、timeout、stream closed、超过 2097152 字节限额、I/O 数值 OS 错误或其他读失败。错误正文／端点／frame payload 不进入新诊断。对 Windows 10054 的数字分类是本地合成验证；不能当 Windows 原生测试。
2. [stream_error.go:16](../../../internal/terminal/stream_error.go#L16) 与 [psmux.go:45](../../../internal/terminal/psmux.go#L45) 要求完整换行记录。默认 bufio.ScanLines 会把 EOF 前无 LF 的有效 JSON 当末尾 token；本地 RED 证明它原来能让构造器返回可交互连接。新 split 拒绝该未完整记录，返回 `terminal stream ended mid-frame`。LF／CRLF、分段到达、空行／NC 和原帧验证保持。

超限／EOF／timeout／reset 后仍失去输入权限，不把“网络断流”改写成“Run 已结束”。[failWorkspace](../../../internal/ui/workspace_failure.go) 保留原 Tab/Session/Run 及已观察画面，清未发送输入；显式 r 重试同原目标，旧代次不能使它再次失败，没有自动重启、自动输入重放或安全语义放宽。元数据／配置格式、依赖和后端二进制不变。

## 本地验证：分层记录

- **协议／读写**：[stream_diagnostic_test.go](../../../internal/terminal/stream_diagnostic_test.go) 使用真实 PSMux＋net.Pipe，peer 为协议夹具。先 Agent alternate/mouse/cursor frame，再原 shell frame；无输出超过握手期限并夹杂 NC，最后相同 `asd_test/%7` 的 text＋Enter 精确各一次，后续 shell frame可读。没有真实 Agent 或 ConPTY。
- **异常／上限**：[stream_failure_test.go](../../../internal/terminal/stream_failure_test.go) 注入 EOF、真实限额、timeout、数值 errno 和含私密正文的异常，核对分类、拒绝后续写入、完整 LF 边界及合法最大帧。分型 RED→GREEN 和无 LF 构造授权 RED→GREEN 分开归档；测试驱动误差不当作产品故障。
- **真实 TCP**：[stream_tcp_test.go](../../../internal/terminal/stream_tcp_test.go) 仅本机 127.0.0.1 临时端口，真实读取／写入／reset；原始结果见[tcp-reset.txt](2026-12-01-terminal-stream-evidence/tcp-reset.txt)。未连接任何外部机器。
- **UI／代次**：[workspace_agent_return_test.go](../../../internal/ui/workspace_agent_return_test.go) 真实 Model/FIFO＋Connection double：Agent flags→shell、refresh、旧读／写错误不改变原 Session/Run/Tab/连接；真正当前流错误只读，显式原目标重试，无重放且拒绝迟到旧失败。
- **实际进程补充**：[POSIX PTY 探针](../../../tools/experiments/terminal-stream/probe_shell_return.py) 在隔离 HOME/cwd 的真实 `/bin/sh -i` 启动合成 Python 子程序。子程序发出进入／退出 alternate、鼠标和光标序列，退出后原 shell PID 不变；静默 3.208 秒后原 shell 接受命令并输出唯一标记，正常 exit 0。[结果](2026-12-01-terminal-stream-evidence/posix-shell.json)。本次有效运行通过；没有验证控制台 raw／processed 模式或作业控制恢复。该探针没有连产品／psmux／ConPTY，不能与前几层拼成一次端到端实机通过。

最终定向 **8 顶层／22 含子项通过、0 fail／skip**；Go 全部测试、race、vet、mod verify 均 exit 0，检查前后指纹一致；后续仅修正探针 README 的报告链接，摘要独立保存于 [post-check-docs.json](2026-12-01-terminal-stream-evidence/post-check-docs.json)，运行代码／测试／探针代码不变。源码指纹与物理行数门禁分别保存于[检查记录](2026-12-01-terminal-stream-evidence/checks.json)和[定向汇总](2026-12-01-terminal-stream-evidence/targeted-summary.json)。Windows amd64 的 terminal／UI 测试交叉编译通过，记录于 [cross-build.json](2026-12-01-terminal-stream-evidence/cross-build.json)，来自未提交工作树，未在 Windows 执行。源码审阅发现 Go 的 Windows 兼容 ECONNRESET 哨兵不同于原生 Winsock 10054，修正 TCP 探针的 Windows 预期后重新跑过最终检查；不将前轮测试预期当 Windows 结论。

生产单文件均不超过 500 行；当前改动三个产品文件为 150／98／47 行，无新增常驻进程、重连计时器或无限缓存。339 设计目录执行基线保持 designed/not_run，catalog 仅结构验证。

## 剩余缺口与待实机项

现场仍缺少：旧错误的底层错误种类／Windows errno 或实际超限字节、原 pane 的后端 reader/writer 退出时刻与原因、Agent 退出前后 console mode／VT 声明、原 shell 身份及实际 Agent 配置。当前只能排除本地确定模型中的正常空闲／状态更新／旧回调会必然断流，不能排除它们在特定后端条件下间接触发失败。

Windows 可用后，固定同一 Session/Run/pane 与原 shell PID/FILETIME；记录 Agent 退出恢复帧、无输入空闲、NC／刷新、再次输入与新错误分类，并关联后端退出日志。超限时只留长度／字段体积摘要，不保存终端正文；I/O 时保留数值码和时间，不收端点／密钥。验证真正故障仍只读、显式同身份重试、不复活删除会话、不回放旧输入。已有会话删除和 Shift+Tab 的 Windows 门槛仍未关闭。

本轮可确认的是两个相关代码缺陷已修复；**导致这次用户现场“退出 Agent 后终端冻结”的具体原因仍未证实，症状是否消失必须留给真实 Windows 对照**。
