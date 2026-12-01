# Shift+Tab 修复与 Ctrl+C 差异路径复核

2026-12-01。基于本地 main `58d0a78`，完整保留上一轮会话删除提交。用户授权修复 Shift+Tab，补充“同场景普通终端 Ctrl+C 可用，应用内拉起本地 Agent 后反复按也无效”。本轮只分析代码、执行本机检查，**没有 SSH／远端连接、Windows／真实 Agent 执行、推送或发布**。决策见 [ADR-0080](../../adr/0080-terminal-backtab-and-interrupt-evidence.md)。

## Shift+Tab：最小修复和验证链

唯一产品行为改动在 [workspace_input.go:132](../../../internal/ui/workspace_input.go#L132)：已完成焦点和有效快捷键绑定决策后，纯 Shift+Tab（忽略 Caps/Num/Scroll Lock 状态位）发送 **BTab**。普通 Tab 仍发送 Tab；Ctrl+Shift+Tab、Alt+Shift+Tab 等组合继续原路径，不扩大别名；管理焦点和模态不经过此映射。后端、ConPTY、配置和数据 schema 均不变，删除功能仍为 v12 开发代码、尚未发布。

TDD：先将实际 Model/FIFO 测试的期望改为 BTab，运行得到 `shift+tab key:S-Tab` 的[行为 RED](2026-12-01-keyboard-fix-evidence/backtab-red.txt)；加 5 行局部映射后，[同一测试 GREEN](2026-12-01-keyboard-fix-evidence/backtab-green.txt)。另保留普通 Tab、带锁定位的 Shift+Tab、Ctrl+Shift+Tab，以及管理焦点 Tab/Shift+Tab 不写终端、Ctrl+C 等待输入排空后退出的回归。

[组合边界测试](../../../internal/ui/workspace_backtab_test.go)使用真实 Model→FIFO→PSMux 控制写入，对端仅为 net.Pipe 合成服务器。实际写出的 `send-keys -t %7 BTab`，再使用由发布后端原函数生成的编码夹具交给固定 UV 解码器：

| 应用实际控制名 | 固定后端路径／字节 | 固定 UV 结果 |
| --- | --- | --- |
| BTab | server/mod.rs:4350 的原分发字面量 ESC[Z；pane 非 VT 读取分支原样写出 | shift+tab |
| BTab | input.rs:2449,2570,2610，VT 读取分支生成 VK_TAB=9、UChar=9、Shift=16 的 down/up 记录 | key-down 为 shift+tab |
| Tab | server/mod.rs:4349，原 09；两种分支均保留 | tab |
| C-c，连续三次 | 应用每次仅一条 C-c 控制行；原 pane 写函数最终字节均为 03 | ctrl+c；不代表实际信号／Agent 接收 |

Win32 分支的模式查询和扫描码查询使用显式 double，Tab 扫描码 15 为合成参考；**没有执行 ConPTY／Windows API**。测试读取的 [JSON 夹具](../../../internal/ui/testdata/psmux-key-encodings.json)与固定后端源提取运行逐对象比对，非手写后端编码器。每段检查证明自己的边界，不冒充一条真实 Windows 端到端执行。

固定后端仍使用 Alpha 3 附件归档 SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`。原 `S-Tab` 的 UnknownCsiEvent 负对照保留，不通过修改固定解码器使其变绿。[前轮报告](2026-12-01-keyboard-routing-diagnosis.md)是修复前的历史代码分析，本轮映射取代其中“应用仍发送 S-Tab”的当前行为。

## Ctrl+C：以用户对照线索更新判断

直跑可用显著降低“Agent 本来没有 Ctrl+C 功能”的可能性，将排查重点放在新增的中间输入层和启动环境。它没有提供现场原始事件／控制台模式，因此仍不能直接断言哪一个分支实际执行。管理焦点、宿主选区和复制模式只保留为对照变量，不作为本次“无论怎么按都无效”的原因。

### 启动与归属差异

- 普通 Terminal：宿主将键盘表达交给直接相连的控制台／ConPTY，Agent 可由其 shell 启动。未掌握用户实际 exe/argv/env，不能声称两个环境完全一致。
- 应用：Windows 缺省快速启动在 [quick_launch.go:39](../../../internal/cli/quick_launch.go#L39) 选择 `powershell.exe -NoLogo -NoProfile -NoExit`，后续沿上次配置。用户在该 shell 输入 Agent 命令时，pane child PID 仍为 shell，Agent 为其后代；若配置直接运行 Agent，root 才是 Agent。
- [backend.go:235](../../../internal/backend/backend.go#L235) StartRun、[psmux_contract.go:79](../../../internal/backend/psmux_contract.go#L79) 传 `new-session ... -- executable args`，不自动加 PowerShell `-Command` 包装。既有 `TestStartPreservesCommandBoundaryAndPrivateMetadata` 本轮重新执行，实际 OS 子进程收到原 argv；这是本机替身控制命令证据，不是真实 Windows 启动。
- 固定 psmux `src/pane.rs:1670,3347` 经 create_window_raw/build_raw_command、portable-pty openpty/spawn_command 创建独立 pane ConPTY；`crates/portable-pty-psmux/src/win/psuedocon.rs:458,523` 用 pseudoconsole 属性及 EXTENDED_STARTUPINFO_PRESENT／UNICODE_ENVIRONMENT，fallback 的额外 flag 是 CREATE_SUSPENDED，所读创建路径没有 CREATE_NEW_PROCESS_GROUP。不能据此给 Agent 猜测一个信号组号。
- 应用 [command.go:18](../../../internal/backend/command.go#L18) 选择摘要固定的开发 bundle；命令环境清理继承 PSMUX 路由并设置无 warm 进程，当前 mouse-only 策略不增加 Ctrl+C 发送。固定 psmux `pane.rs:2183` 还给 child 设置 TERM/COLORTERM/TMUX/TMUX_PANE/PSMUX 等环境及部分兼容变量；Agent 可能据此选择不同输入路径，当前没有其实现证据，不修改这些全局环境猜修。

### 从 C-c 到 pane 的确定行为

1. 真实 Model 和控制连接在终端焦点下连续三次各写一条 C-c；不会退出 UI、注入双份字符、重启 Run 或转成管理动作。全局绑定自定义覆盖仍是独立条件。
2. `src/server/mod.rs:4443–4476` 的普通命名键分支识别 C-c，先调用 `send_ctrl_c_event(root_pid,false)`，**不使用它的 bool 返回值决定重试**，随后调用 send_text_to_active(03)。[source provenance](2026-12-01-keyboard-fix-evidence/fixed-source.json)保存原文件身份。
3. `src/input.rs:2570,2610` 对 03 不做 named-key 记录转换，只有 lone Escape 有 latch 特判。提取原函数执行，VT=false/true × latch=false/true 四种 API double 组合均写出**恰好一个 03**，没有丢弃或重发。不能推断 pipe 写入最终完成：生产函数忽略 writer/flush 错误，控制层写成功也不是 Agent 收到的确认。
4. 普通 Terminal 直跑没有新增的 psmux `AttachConsole → 进程分类 → 模式修改／广播` 逻辑；这才是当前最值得区分的路径。

### 前台身份和处理模式：原源码与可执行反例

原 `src/platform.rs:3147` 的纯 proc_tree 模块、is_shell_exe/is_system_exe、broadcast_can_reach_foreground 逐字提取运行；未调用 Toolhelp／真实进程 API。

| 原函数检查及合成场景 | 本地已确定的结果 | 对现场解释的限制 |
| --- | --- | --- |
| powershell→cmd→node，创建时间可读 | 沿真正后代走到 node，判非 shell | 不能因为 pane root 是 PowerShell 就认定永远误判 |
| shell 同时有 Agent 和更高 PID 的 shell 后代，即使 Agent 更新 | 按最高 PID 选择 shell 后代；不是按真实前台或最新创建时间 | 稳定存在这种树时可稳定归错；本轮没有现场树，不能认定用户有该 helper |
| Agent 创建时间未知 | 边不可信，不跟随，调用方可能回退 root shell | 不清除 PID/FILETIME 守卫来猜修；未知原因未观测 |
| 回收父 PID 指向更老的无关进程 | 拒绝旧后代 | 不扩大广播／误认其他会话 |
| 被选 leaf 不在 root 的控制台成员中 | broadcast_can_reach_foreground=false | 仅说明该控制台广播到不了它；03 能否由中间宿主继续递送未测 |

`foreground_is_shell(:4763)` 和 `foreground_leaf_pid(:4780)` 分别请求新快照，虽调用处注释说同一时刻，代码没有共用单次快照；因此还有分类／PID 跨快照变化窗口。它更能解释竞争性异常，**不能单独解释稳定反复失败**，本轮不修改归属判断。

原路由的主要分支为：

- 桥接／控制台成员保护条件成立：不广播，部分路径清除 PROCESSED_INPUT，后续依赖 03；childless 的系统 bridge 时间窗为固定源码的 **10 秒**，不是无限期条件。仅该短窗不能自然解释长时间稳定失败。
- root console 上的非 shell 且 PROCESSED_INPUT=0：跳过信号，03 作为输入交给 TUI；这是安全避免绕过 Agent 自己取消处理的分支。
- shell 且 PROCESSED_INPUT=0：临时启用该位，广播后恢复；PROCESSED_INPUT=1：可直接广播。GenerateConsoleCtrlEvent(CTRL_C_EVENT,0) 作用于附着的整个控制台，不是“向 Agent PID 单独发送”；调用成败仍需实际结果。
- 信号自保护在 `:2656` 启用忽略 Ctrl+C，`:2687` 已在 FreeConsole 后恢复；spawn 与 console dance 有共享锁。本轮没有证据证明 Agent 无条件继承“永久忽略 Ctrl+C”，不将其当确定原因。

`foreground_is_shell` 与 `foreground_leaf_pid` 各自经 Duration::ZERO 重新取快照（:4763,4780,4827），并非同一原子快照；进程创建／退出间可能判词和 leaf 不一致，本地固定表探针不能证明现场发生过这种竞争。另一个最近系统桥接守卫的 BRIDGE_BOOT_WINDOW 为 10 秒（:4926）；单次启动窗口不足以解释持续无效，除非还满足持续新建桥接等额外条件，当前没有这类证据。

现有路由在部分分支先显式广播再写 03；若该字节又被 SDK 按处理模式转成事件，可能产生多个中断来源。没有实际模式／接收记录时，本轮不再额外发送信号，也不将现有广播返回成功当成 Agent 已取消。

### 对 03 的重要反证与版本界线

Context7 获取规范后，另核对与便携宿主版本相同的微软 [v1.25.3131.0 InputStateMachineEngine.cpp](https://github.com/microsoft/terminal/blob/v1.25.3131.0/src/terminal/parser/InputStateMachineEngine.cpp#L147)：_DoControlCharacter 对 ETX 明确合成 VK_C＋Ctrl 的 down/up，并调用 WriteCtrlKey。该 tag 的 [InteractDispatch.cpp](https://github.com/microsoft/terminal/blob/v1.25.3131.0/src/terminal/adapter/InteractDispatch.cpp#L55) 将其交给宿主控制键处理；[input.cpp](https://github.com/microsoft/terminal/blob/v1.25.3131.0/src/host/input.cpp#L107) 按 PROCESSED_INPUT 决定处理为中断或继续进入缓冲区。

因此，**“psmux 最后只有 03，故 VK/Ctrl 一定丢失”不成立**。这次是阅读对应 Terminal tag 的源代码，未编译上述 C++、未执行 Windows API，且固定 SDK DLL 为 `1.25.261109001`，其摘要与来源另见 ADR-0019；没有证明该 SDK DLL 的每个函数等同于这个宿主 tag。实际 SDK 对该输入的解释、mode 与 Agent 最终读取仍是缺口。

### 当前结论和下一次最小辨别

最有价值的条件性嫌疑是**psmux 特有的前台归属／模式／中断递送组合**。本地已证明其中归属启发式有可执行反例，但它是否在现场出现、是否足以让正常 03 也无效，仍缺证据。原始 03 对固定 UV 是正确输入，普通无额外 helper 的进程链也能找到 Agent；不能据此安全选择“强制广播”或“再补发一次按键”。本轮 **Ctrl+C 产品代码保持原样**。

Windows 后续只需先补一个受控对照：同 Agent 相同 argv/cwd/env 的直跑与应用内，记录 original root/Agent PID＋FILETIME/console membership；按 Ctrl+C 前后 mode、被选 leaf／shell 分类、router 返回及信号系统结果、一次 pane 字节与 Agent 解码结果。直接启动 Agent和“先 shell 再输入命令”分列。若正确非 shell raw 路由、单个 03 已到达 Agent仍不动作，转查 Agent／SDK 模式解析；若字节未到或归属不符，再在对应层修。管理模式、复制／选区状态作控制组，不代替这一矩阵。

## 执行结果与边界

- 本机 Go 1.27.4 darwin/amd64，定向 5 个顶层检查全部通过，包含实际 Model/FIFO/控制连接、固定解码器及 OS argv 合同；[输出](2026-12-01-keyboard-fix-evidence/targeted.txt)。其中 net.Pipe 端是假服务器，不是 psmux。
- rustc 1.95.0 的固定源码探针 **14 pass／0 fail／0 ignored**；[结果](2026-12-01-keyboard-fix-evidence/pure-result.txt)与[提取来源](2026-12-01-keyboard-fix-evidence/pure-provenance.json)。十个原函数、一个原纯 proc_tree 模块、四常量和两条分发字面量保持来源摘要；writer 的模式／扫描码／日志接口为 double，信号路由没有执行。夹具重建比对成功。
- `go test -timeout=5m ./...`、`go test -race -timeout=5m ./...`、`go vet ./...`、`go mod verify` 均 exit 0，检查前后代码指纹一致，见[检查记录](2026-12-01-keyboard-fix-evidence/checks.json)。检查后仅探针 README 补说明，差异独立记录于 [post-check-docs.json](2026-12-01-keyboard-fix-evidence/post-check-docs.json)，运行代码／测试／探针代码均保持。此轮不做替代性 Windows 交叉编译，也不将旧跨编译重标为新执行。
- 产品源文件均小于 500 物理行；本轮唯一改动的产品文件 workspace_input.go 为 173 行。catalog 只验证设计目录，339 项 designed/not_run 基线不提升；原生删除验收仍保留。

源码／原始与归档摘要见[证据索引](2026-12-01-keyboard-fix-evidence/archive-index.json)。新 probe_environment.rs.txt 是诊断 API double；生成的完整 probe 为证据文件，不作为产品或 Windows 构建依赖。没有改发布附件、更新用户安装或迁移真实数据库。
