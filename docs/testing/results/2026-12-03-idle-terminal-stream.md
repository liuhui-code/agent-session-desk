# 默认终端闲置后 stream limit：固定发布源码与真实本机后端诊断

2026-12-03，基线 `69dc2bf`，已完成的 updater 修复 `5ae9e3b`／`704d77c` 及文档祖先全部保留。本轮只诊断，不修改产品、上限、重连策略或用户安装／会话，不连接 Windows、不推送或发布。新增 STAB-018；**与 Installation not ready 的 STAB-017 以及 HTTP 502 的 STAB-016 分开**。

用户补充：默认 Terminal 启动后一直不进入 Agent，闲置后仍变为不可交互，转述错误 `Terminal not interactive: terminal frame exceeds stream limit`；过去缓解只延后，不计为已解决。用户实际 exe revision、限额数字、viewport、复制状态及等待时长未知。

**结论：已确认该新文案的分支并用真实同源后端复现一条合法大复制帧超限，尚未闭合 Windows 纯默认 PowerShell 闲置的现场根因。** 普通 shell 的本机实际闲置 180 秒未复现；不能把复制模式对照或 POSIX 阴性当现场答案，也不能从这条错误认定终端进程退出。

## 固定前后端与上次改变

[provenance.json](2026-12-03-idle-terminal-stream-evidence/provenance.json)保存 Alpha 3／4／5／6 与本地基线的 revision、关键前端成员摘要、公开 runtime 摘要、后端源及本机二进制指纹。

- Alpha 3 `3835d84` 在 ADR-0081 前，Scanner.Err 用旧通用 `terminal stream read failed or exceeded frame limit`。Alpha 4 `827b42a`、Alpha 5 `a42d6ef`、Alpha 6 `7b5d4fd` 含 ADR-0081；`psmux.go`、`stream_error.go` 等关键流路径与当前本地相同。若现场来自这些原包，新特定文案只在 ErrTooLong 分支出现，不是把 timeout 任意翻译成超限。
- Alpha 6 公共 manifest 的 runtime：psmux.exe `ff9d8893…7b16b`、conpty.dll `e971856f…f492`、OpenConsole.exe `b17e48b0…a775`；发布流程明确复用 Alpha 3 runtime，Alpha 4／5／6 没有新的后端流修复。实际用户包是否完全相同仍未知。
- 公开 [psmux-source.zip](https://github.com/liuhui-code/agent-session-desk/releases/download/v0.1.0-alpha.6/psmux-source.zip)，SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`。它是发布所携带的派生源集合，不冒充未修改的上游 tag。108 个源成员原样提取，`cargo build --offline --locked --bin psmux` 在 macOS 成功；构建后全成员无变化。本轮没有运行 Windows exe／ConPTY。
- `5e91d28`／ADR-0081 只细分错误、要求 LF；`MaxFrameBytes=2*1024*1024` 从 ADR-0015 引入后没有增加，也没引入空闲期限。本地新 updater context 修复不触碰终端路径。ADR-0084 的 View／鼠标合并也没有修复帧格式。**仓库没有足够证据把用户“只延后”对应到某次精确部署及因果机制**；此前报告已明确现场冻结未修复，不能改写成缓解成功。减少事件／帧率可能延迟某个条件被观察，但本轮没有这种现场 A/B，不能用它解释时间差。

## 从默认 shell 到 UI 的路径

下列后端行号均指上述 SHA256 固定 ZIP 的 `psmux-alpha.1/` 成员，指纹在 provenance；前端指当前本地，与对应发布源的差异由该清单核验。

| 阶段 | 源码与确定行为 |
| --- | --- |
| 默认启动 | [default_terminal.go:10](../../../internal/session/default_terminal.go#L10) Windows 内层为 `powershell.exe -NoLogo -NoProfile -NoExit`，外层 Windows Terminal 是宿主；本机等价默认为 sh。不能把 sh 测量直接称 Windows 默认 shell 测量 |
| PTY 读／解析 | `src/pane.rs:4170` 读 ConPTY／本机 PTY 原字节入 staging；`:4440` parser.process，`:4498` 标脏。ASD 不直接把 PTY 文本当 JSON 帧，也不解析 shell／Agent 输出中的换行作记录边界 |
| 构造完整快照 | `src/layout.rs:1001` 从可见格构造 rows_v2；`:1084,1211` active copy-mode 另生成 legacy 每格 content；不发送全部滚动历史。`:802` JSON 转义控制字符、`:1253` 写 rows_v2；屏幕文字 LF 被转义，不充当传输 LF |
| 周期／缓存 | `src/server/mod.rs:3730` 状态／数据版本不变时返回 NC；`:3757,8350` 在构建前 clear combined_buf，`:3906,8500` 替换 cache，非累加历史。状态格式／时钟／元数据仍可触发正常帧；不等同于 shell 有输出或工作中 |
| 后端写帧 | `src/types.rs:4391` 最新帧槽替换旧屏幕；`src/server/connection.rs:1352–1393` 对响应／推送统一 `write!("{}\\n", text)`，writer 五秒预算；`ReplyStream:139` 将格式一次组装后 write_all。没有 JSON 长度前缀／声明长度，只有 LF；失败可能关闭连接留下部分帧，不应据此假定完整帧总长 |
| 传输与 Go 读 | [psmux.go:43](../../../internal/terminal/psmux.go#L43) Scanner 2 MiB（含 LF）上限，split 要求 LF，成功握手后清 deadline；readLoop 独立 goroutine、单最新 Screen。Next 的调用 context 不给 socket 添加空闲超时；[input.go:50](../../../internal/terminal/input.go#L50) 只设置写期限 |
| 具体失败分支 | [stream_error.go:25](../../../internal/terminal/stream_error.go#L25)：ErrTooLong → `terminal frame exceeds 2097152-byte stream limit; Run state is unknown`。指 **当前未完成线记录在找到 LF 前填满 2 MiB**，既可能真实大帧，也可能粘连／缺分隔；不是累积连接流量上限 |
| 解码与 UI | [psmux_screen.go:11](../../../internal/terminal/psmux_screen.go#L11) 只在完整记录后 JSON 解码、身份／格／控制字符校验。超限发生在这些验证之前。readLoop fail 关闭该客户端；[workspace.go:402](../../../internal/ui/workspace.go#L402) 先验 generation，再 failWorkspace；[workspace_failure.go:5](../../../internal/ui/workspace_failure.go#L5) 失去输入权限／原画面只读；[workspace_view.go:31](../../../internal/ui/workspace_view.go#L31) 加 Terminal not interactive 前缀。没有据此 Stop shell、Run 或后端 |

宿主 stdout／外层 ConPTY 属于 Bubble Tea 绘制链，与此 TCP JSON reader 不同。宿主写阻塞可间接造成调度／取帧迟缓，但 **不会自行删除 TCP 数据中的 LF**。若后端 writer 五秒超时关闭，在完整小记录前提下应见 EOF／mid-frame／I/O 类；只有此前已积累无 LF 的大前缀才可能先命中当前超限。没有 Windows 栈／写出观察时，不把宿主作为根因。

更正历史 [TUI 延迟报告](2026-12-01-tui-input-latency.md)一句“双方原有 2 MiB”：固定 `src/client.rs:2722–2746` 原生 Rust client 用 String/read_line，64 KiB 是初始 capacity，**没有 ASD 这条 2 MiB 上限**；本次同时修正文句，不撤销当时 Go 合成解码数据。

## 优先基线：真实本机 shell，无 Agent

使用上述固定源本机二进制＋真实 POSIX PTY `/bin/sh -i`＋实际 OpenPSMux／Next／Refresh／SendText／SendKey。唯一临时 HOME、registry、namespace `asd_idle_probe`，配置空、warm 禁止、无用户 profile／历史，scope 全程不变。连接 session=`isolated_shell`、pane=1、原 shell PID=38145；这是直接后端探针，**没有 ASD 逻辑 Session／Run，未伪造 RunID**。不操作用户日常会话。

120×32 窗口，先等待启动帧并通过受控 printf 验证自己的 $$；随后前 15 秒严格不发刷新，其后每秒 dump-state 至 180 秒，不注入任何 Agent／输入，再发送受控命令验证原 shell 响应。只记录结构元数据：

| 时点 | 实际累计读取字节 | 完整记录数（含 AUTH OK） | JSON／NC 数 | 最大完整线记录（含 LF） | 未完整前缀 | 原 shell |
| --- | ---: | ---: | --- | ---: | ---: | --- |
| 开始 | 72,188 | 7 | 6／0 | 12,049 | 0 | alive |
| 15.001 秒 | 84,210 | 8 | 7／0 | 12,049 | 0 | alive |
| 60.001 秒 | 120,408 | 55 | 10／44 | 12,049 | 0 | alive |
| 120.007 秒 | 168,732 | 119 | 14／104 | 12,050 | 0 | alive |
| 180.006 秒 | 217,000 | 183 | 18／164 | 12,050 | 0 | alive |
| 再次输入后 180.023 秒 | 277,114 | 188 | 23／164 | 12,050 | 0 | 同 PID／pane、命令回显成功 |

首次错误：**未发生**。没有人为缩短／加速实际 180 秒；也没有宣称这覆盖未知的现场等待时长或 PowerShell／PSReadLine／ConPTY。因优先纯闲置未复现，没有再启动新 Agent 退出场景来替代它；仅重跑原有旧场景协议／UI 合成回归。

### 独立有证据的根因：合法复制帧预算失配

另创建自有 shell（首次 PID38182／后端38181，精确计时复验 PID38359／后端38358），**不等闲置**，先确认 120×32 可输入，再 Resize(191,69)、明确 EnterCopyMode。均无 Agent。复验从进入复制到首错 **44.017 ms**：

- 原 persistent reader 在该记录 LF 前正好读到 **2,097,152 字节**；累计读 2,289,898、已完成 14 条，当前未完整前缀 2,097,152，实际抛 ErrTooLong。它尚未取得该记录尾部，不能将这 2 MiB 当作生产者声明总长。
- 失败后，同一 pane／复制模式独立一次完整 dump-state 是合法 JSON、带 LF，**2,238,384 字节**，`layout.content` **2,214,213**、`rows_v2` **18,357**。协议不声明长度，因此 declared_wire_length=null；这是后续同形帧的实测长度，**不是补捕原 TCP 出错帧尾部**。
- 根因链可重复：active copy-mode → `need_content` → 按 13,179 个格重复序列化样式布尔字段 → ASD 不使用但仍须读过的 legacy content 约 2.21 MB → 超过其线记录预算 → 客户端关闭／不可交互。不是缺 LF、读超时、Agent 模式残留或全部历史变大。
- 出错时后端／shell 都 alive；独立 list-panes 保持原身份；关闭的是 Go 视图客户端。首次与精确计时复验均通过。事后仅 Stop 自有测试会话，最终对应进程／本轮构建路径无存活匹配。

**此处复制模式是显式干预，不能用来证明用户纯闲置期间进入过复制模式。** 没有该状态证据时，只能把它登记为另一个已证实缺陷和修复范围。

### 其余对照与假设界线

| 假设 | 可执行／源码证据 | 当前判定 |
| --- | --- | --- |
| 累积读满 2 MiB 自动断开 | 4000 个合法小帧累计 **5,336,000 字节**，实际适配器继续交互；消费者迟取 Next，后台仍读取 | 本地排除“累计总量就是上限”及仅 UI 不及时 Next 会必然触发限额；不是任意 Windows 负载证明 |
| 缺少边界导致小帧粘成大行 | 309 字节 JSON 重复、无 LF，构成 2,097,493 字节记录，稳定得到相同错误 | 可复现同文案，现场无 LF 证据；固定正常 writer 已附 LF，不能先改 split 或吞掉尾部 |
| 超时／EOF／reset 被误判超限 | 现有七顶层／14 含子测试 ordinary、race 各通过；含实际 TCP reset、模拟 timeout／EOF、最大 LF／CRLF、旧代次 | 固定分支能区分；不是 Windows 原生 errno／后端 writer 超时实测 |
| 周期 dump 累加屏幕／旧历史 | clear／replace／NC 源路径，实际 180 秒最大帧稳定约 12 KB | 没看到增长；特定 PowerShell 输出／扩展元数据或复制状态仍需现场长度 |
| 宿主写阻塞／高负载 | 主循环／独立 reader 源码与独立小帧消费对照 | 可间接迟缓，但不能据此解释无 LF 前缀或大帧来源；需实机调度与 writer 证据 |
| Agent 退出状态未恢复 | 新基线没启动 Agent；旧恢复协议／UI回归保持 | 不再作为新现场的必要前提，也未复测真实 Agent／Windows |

## 最小修复范围与下一步证据

已证实复制分支的优先方案：**按客户端协商紧凑快照**，让 ASD 的 producer 不发送它不消费的 legacy content，保留 rows_v2／选区／copy cursor／highlight／prompt／原 Session/pane，其他原生客户端仍获得原完整 copy 数据。当前固定协议没有此协商参数，不能假定已有；需后端、Go 适配器、原生复制／搜索／多个客户端、资源门禁和分发 runtime 哈希／更新合同一并验证。旧 runtime 的仅程序更新无法凭空获得此能力。此处仅评估修复范围，未改产品或宣布接受新协议。

纯 Windows 闲置的根因仍需最小元数据：实际 exe revision／runtime 摘要、视口和 CopyMode／offset，首次错误时间、原 Session/Run/pane 和连接代次；失败记录序号／类别、读到的无 LF 前缀长度、生产 writer 同 client 的待写／已写长度及 push／response、关闭原因；原后端／shell 的 PID＋创建身份和存活。**不收集终端正文、提示词、密钥、端点、剪贴板或完整 JSON。** 可用有界近期记录元数据计数，并只在错误时输出，不能记录原帧片段／文本摘要代替保护。

据此再决定：真实大帧则缩减对应字段源，缺 LF 则修写出／组帧，writer 失败则保留正确 I/O 分类与原身份。不能只抬高上限、忽略 Scanner 终止、周期重连或自动恢复输入来掩盖。用户“此前仅延后”不能作为已解决证据；本轮也不声称纯闲置问题已解决。

## 证据、前置失败与验证范围

[目录](2026-12-03-idle-terminal-stream-evidence/)保存原始结构回执、完整定向 JSONL、源／产物指纹及 SHA256 索引。[公开探针](../../../tools/experiments/terminal-stream/README.md)用 Go overlay，不加入产品构建；基线编译时源码展示另存 idle-baseline-probe.go.txt（去除行尾空白；原字节摘要／位置见 probe-source-provenance.json），后续可选 copy 对照源码另列，未将其追认为重新执行三分钟。

首次本机原后端在普通沙箱下启动失败，回环能力使用批准的本机隔离执行后成功；不把它归为现场故障。首轮 idle 探针误要求该平台不提供的 pane_pid 形状，0.35 秒就失败且正常清理；随后只在自己的 shell 中以 $$ 核实数字身份，再得到有效 180 秒基线。原日志保留。复制首次与计时复验为同条件重复，不叠加成更多独立场景。cargo 的七个原有警告完整留存，没有修改源码消警或放松门禁。

本轮没有修改生产 Go 文件，未为文档重复全量或 Windows 交叉构建：实际新证据是 **真实本机后端 idle 1 场景、copy 1 对照（重复核验）、两个合成边界检查**；原有回归 ordinary／race 各 **7 顶层／14 含子项 pass、零 fail／skip**。source-limit／catalog 检查另保存；339 catalog designed／not_run 基线不提升。所有这些都不等于 Windows Terminal／ConPTY／PowerShell 实机通过，当前用户会话存活情况也未被读取。
