# iTerm2／tmux 输入流与 ASD 超限的对照研究

2026-12-03，ASD 基线 `b913536`。本轮只研究、保存可复查探针与建议，不改产品、runtime、用户会话／配置，不发布或推送。updater 修复 `5ae9e3b`／`704d77c` 保留；更新检查 deadline 与本报告无关。ASD 原证据见[闲置／大帧诊断](2026-12-03-idle-terminal-stream.md)，STAB-018 的 Windows 纯闲置根因仍未闭合。

**结论：iTerm2 有类似“终端不再接受交互”的公开案例和明确的积压／暂停机制，但没有 ASD 这种“每次取屏传整条 LF JSON，并附重复逐格 content，撞单条 2 MiB”的同一架构路径。** 这不是绝不失效的保证。短期优先向后兼容的紧凑视图协商；长期值得评估可校验的增量屏幕事件，暂不把本地 VT 解析器迁入 Go。

## 来源、版本与许可

- iTerm2 官方仓库固定 **`c9b64756bb9968d2e6404961153e9f26634c8c70`**，2026-12-01 的 master 快照，沿用前轮已固定来源；不是某一稳定版已验收声明。本轮获取／复核 29 个成员，Git blob SHA1 与同提交 tree 独立相符。
- 原生 tmux 官方 **3.3a** 固定 **`0b355ae8114511e1ff6359272b164f1cdf718e80`**，核对 9 个源成员。它与本机 tmux 报告版本相符，但本机已安装二进制的构建 commit 未独立认证，不能把下述实验当成这份源码的自建可重现产物。
- Context7 先 resolve 再查询 `/gnachman/iterm2`、`/tmux/tmux`；返回含 master／现行网页的索引，**版本专有行为以固定源码为准**。例如当前 master 手册的新 capture flags，不自动归给 3.3a。
- iTerm2 [COPYING](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/COPYING)说明因依赖实际为 GPL v3；tmux [COPYING](https://github.com/tmux/tmux/blob/0b355ae8114511e1ff6359272b164f1cdf718e80/COPYING)要求按文件顶部许可，多为 ISC 风格。本轮只读／归纳，不复制上游实现到 ASD，也不分发它们的源码或二进制；Python 探针独立编写。

完整 URL、成员 SHA256／Git blob、文档访问日期、实测二进制摘要在[证据目录](2026-12-03-iterm-stream-comparison-evidence/)。

## 是否有“同类问题”

必须把症状相似与根因相同分开：

- [官方讨论组 3.6.11 案例](https://groups.google.com/g/iterm2-discuss/c/T7ixyD-vrso)：报告长时间、多会话、高输出后所有终端 I/O 停住，栈指向共享 TaskNotifier 等 token 预算而执行队列停在暂停区；维护者提供记录暂停来源的诊断构建，仍需定位哪个 pause 未释放。这是队列／同步方面的公开证据，**不是普通 shell 纯闲置的可靠复现，也不是 JSON 超限**；不能仅据报告者的 lost-wakeup 推断便称维护者已证实唯一根因或当前版未修。
- 官方 issue [#9133](https://gitlab.com/gnachman/iterm2/-/issues/9133)记录旧 3.4.0beta6／tmux 3.2-rc2 长期重连后反复 `%pause`，看似键盘无效；[#1933](https://gitlab.com/gnachman/iterm2/-/issues/1933)是更早的大输出积压交互迟缓。都是历史不同条件，不提升为本轮版本的测试结论。
- [官方 tmux 设置](https://iterm2.com/documentation-preferences-general.html#tmux)直接说明：慢 integration client 与快 text client 并存可积压；达到追赶时间阈值会暂停，恢复也不能保证找回所有中间数据。[集成文档](https://iterm2.com/documentation-tmux-integration.html)另描述 gateway 无响应／客户端崩溃的处理入口。因此不能说 iTerm2 没有失效；也不能从未找到精确同条件报告推出它永远不会闲置后冻结。

## 普通本地 shell：字节流在本地变成画面

路径是 **PTY → 有界一轮读取 → VT parser → token 执行 → 本地 grid／LineBuffer → 绘制／选择**。shell 不需要生成一个完整画面 JSON 才能继续交互。

| 环节 | 固定源码、边界与限制 |
| --- | --- |
| 读字节 | [PTYTask.m:516](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/Tasks/PTYTask.m#L516) 一轮最多 4×1024 字节后让出；`:555` 真 EOF 或硬错走 broken pipe，EAGAIN／EINTR 本轮停止读而非当 EOF。小读取块是调度单位，不是完整终端画面大小上限 |
| 静默 | [TaskNotifier.m:590](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/Tasks/TaskNotifier.m#L590) 传统循环以 select 等可读，没有给普通“无新输出”设置画面超时。新 TaskIOMonitor 路径是另一个分支，不能把传统单线程结构说成所有安装都相同 |
| 增量解析 | [VT100ScreenMutableState.m:6665](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100Screen/VT100ScreenMutableState.m#L6665) 向 parser 追加实际字节，再取 tokens；[VT100Parser.m:125](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/VT100Parser.m#L125) 保存部分序列状态，WAIT 不作为完整 token 执行。UTF-8／escape 可跨读取块，不要求先收到 LF 或整屏 |
| token 反压 | [TokenExecutor.swift:236](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/TokenExecutor.swift#L236) 普通读取先 acquire 预算；[TokenBudget.swift:29](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/TokenBudget.swift#L29) 满时等、执行／丢弃后 release；[设置:543](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/Settings/iTermAdvancedSettingsModel.m#L543) bufferDepth 默认 40。限制的是待执行数组／批次，**不是严格 40 KiB 总内存或单画面线限额**，特殊高优先级另走路径 |
| parser 缓冲 | [VT100ByteStream.h:65](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/VT100ByteStream.h#L65) 消费后 reset 会释放过大的流缓存；append 有整数溢出保护，不能解释为无限容量安全。部分控制串另有语义预算，例如 [VT100DCSParser.m:29,435](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/VT100DCSParser.m#L29) 对一般 passthrough `_data.length` 设 1,048,576 阈值并生成 binary-garbage 分类；这是 NSString 长度／该种控制串的防护，含文件传输例外，tmux hook 也另走路径，**不是全 PTY 字节／画面 1 MiB 限制** |
| 历史与复制 | [LineBuffer.m:320](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/LineBuffer/LineBuffer.m#L320) 按配置历史行数淘汰，-1 表示不限；实现内部物理保留可能多于暴露行数。[官方 scrollback 设置](https://iterm2.com/documentation-preferences-profiles-terminal.html)明确 unlimited 可能耗尽内存。选区／copy mode 操作本地屏幕和历史，[PTYSession.m:25954](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/PTYSession/PTYSession.m#L25954)，不请求 shell 序列化一份重复旧字段 |

读完一小块后保留解析状态，与“发现传输 EOF 后接受不完整消息”不是一回事。静默可继续等，真实 broken pipe 仍结束；缺失控制串 terminator 可能暂时影响后续显示语义，不能当 shell 已退出。不能把上游的某种控制串恢复策略直接套到 ASD JSON 传输层。

## tmux integration：初始恢复与持续输出分开

[官方 control-mode 说明](https://github.com/tmux/tmux/wiki/Control-Mode)的核心是独立 pane ID 加增量输出。它也使用 LF 记录，但每条不是整屏逐格 JSON。

| 阶段 | 固定 iTerm2 行为 |
| --- | --- |
| 进入 | 外层 PTY 接收 tmux -CC 的 DCS 1000p hook，再进入专用 tmux 行解析。`-C`／`-CC` 的外层 tty 设置有区别；本轮实验用可脚本化的 -C，不宣称实际 -CC GUI attach 测试 |
| 初次 attach／新 pane | [TmuxWindowOpener.m:231](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxWindowOpener.m#L231) 批次分别请求普通／alternate history、状态、pending output；[`:329`](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxWindowOpener.m#L329) 使用 capture-pane 的 -p/e/q/J、支持版本加 N，-S 限定历史行数；alternate 用 -a。不是每次输出重取历史 |
| 状态／部分 escape | [`:314`](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxWindowOpener.m#L314) list-panes -F 获取光标／屏幕／鼠标等模式；[`:290`](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxWindowOpener.m#L290) capture-pane -p -P -C 获取尚未完成的 escape 字节。新模式字段按 tmux 版本提供，例如 pane_key_mode 要求 3.5；3.3a 不凭空拥有当前 master 手册的新能力 |
| 应用 bootstrap | [TmuxHistoryParser.m:102](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxHistoryParser.m#L102) 将捕获的 VT 样式文本变成本地历史格；[PTYSession.m:12448](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/PTYSession/PTYSession.m#L12448) 恢复 history／alt history／terminal state。打开期间另跟踪被丢输出中的部分 deferred tokens，[WindowOpener:521](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxWindowOpener.m#L521)；不是只取一个文本屏幕就解决所有状态与竞态 |
| 稳态 | [TmuxGateway.m:188,271](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxGateway.m#L188) 解码 %output／%extended-output 的八进制字节，再 [PTYSession.m:12306](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/PTYSession/PTYSession.m#L12306) 路由到 pane 本地解析。增量 VT 不能任意丢弃／重排来省绘制 |
| resize | [TmuxController.m:1765](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxController.m#L1765) 按服务端能力选择 refresh-client -C／resize-window，接收 layout 通知并更新本地布局；已有 pane 的普通 layout 更新不重新取全部历史，[WindowOpener:160](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxWindowOpener.m#L160)。恢复未知新 pane 等分支仍会 bootstrap。较新 JSON layout 是结构元数据，不能与 ASD 的整屏 JSON 混为一谈 |
| 滚动／复制 | iTerm2 通常使用已经恢复并持续更新的本地历史／选区；原生 tmux control %output 不输出 tmux 自己画的 copy／choose UI，见官方 wiki。不会因为本地进入选择而再附一套 legacy 每格布尔字段。原生 tmux copy mode 仍可能影响 pane 输入；[Controller:2374](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxController.m#L2374) 有针对启动配置错误的 exitCopyMode 兼容处理，不意味着 ASD 可以无证据自动发 q／Esc 退出用户复制 |
| 暂停恢复 | [Controller:1936](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxController.m#L1936) unpause 重新取有界历史／状态／pending 后继续，替换本地 screen；暂停期间可能丢失的中间字节不保证恢复。复制／历史恢复受配置行数约束，而非每条统一 2 MiB |

### 它的限额、记录边界与异常处理

1. **tmux 记录不是随意按 stdout LF 拆分。** 固定 [control.c:609](https://github.com/tmux/tmux/blob/0b355ae8114511e1ff6359272b164f1cdf718e80/control.c#L609) 将 payload 中 `<32` 和反斜杠转义为 `\ooo`，最后追加传输 LF；真实输出 LF 与协议 LF 区分。命令回复由 `%begin` 与匹配 `%end`／`%error` 包住，可包含很多行；不能把整批捕获当一条单屏记录。tmux 3.3a 的 capture -J 也可能产生很长的逻辑行。
2. **反压水位不是总内存上限。** 固定 [control.c:131](https://github.com/tmux/tmux/blob/0b355ae8114511e1ff6359272b164f1cdf718e80/control.c#L131) 有低水位 512、高水位 8192、最小 pane 输出配额 32；[`:722`](https://github.com/tmux/tmux/blob/0b355ae8114511e1ff6359272b164f1cdf718e80/control.c#L722) 按可用空间分配 pane 增量。转义膨胀／header／其他命令回复和 pane backlog 另算，**8192 不是所有协议行或进程内存的严格上限**。[server-client.c:2193](https://github.com/tmux/tmux/blob/0b355ae8114511e1ff6359272b164f1cdf718e80/server-client.c#L2193) 按消费者 offset 回收；仅有不能接收的 control clients 时可停止读 pane。
3. **落后会暂停，也会退出。** [control.c:433](https://github.com/tmux/tmux/blob/0b355ae8114511e1ff6359272b164f1cdf718e80/control.c#L433) 仅在存在待输出旧 block 时算 age；pause-after 到阈值发 %pause 并丢该 pane backlog；没启用 pause 的分支达到 300,000 ms 设 CLIENT_EXIT／too far behind。这是“消费者落后五分钟”，**不是普通无输出闲置五分钟**。iTerm2 [Controller:1894](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxController.m#L1894) 对已知支持的 3.2+ 启用 pause-after 和用户阈值。
4. **iTerm2 的 LF 行缓冲也有风险。** [VT100TmuxParser.m:56](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/VT100TmuxParser.m#L56) 没找到 LF 时把片段追加 `_line` 并 WAIT；这里没有 ASD 那条 2 MiB 检查。[Gateway:947](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxGateway.m#L947) 还把多行命令回复聚合到 String/Data；所查路径没统一回复字节硬限，不能称完全有界或缺 LF 永远安全。错误／异常退出有 abort 路径和旧版本特殊 guard 兼容；[Gateway:1333](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxGateway.m#L1333) 的五秒是特定未回复命令的提示／脱离判断，不是所有静默连接的读超时。
5. **新旧读取机制不同。** 传统分支让 pipe／token 预算反压，不能用任意 GCD 队列无限缓存。新 [TaskInputQueue.swift:40](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/Tasks/TaskInputQueue.swift#L40) 与 [ByteBudget.swift:47](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/Tasks/ByteBudget.swift#L47) 统计未消费 bytes；[PTYSession:11379](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/PTYSession/PTYSession.m#L11379) gateway 容量 1 MiB，释放约 16 KiB 即可恢复读。take 可越过容量，是读许可／软反压，非每行硬截断。此分支在固定快照中按 beta／1% staged rollout 开启，[设置:336](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/Settings/iTermAdvancedSettingsModel.m#L336)，不能默认所有用户都运行它。
6. **解析控制串还有别的限额。** tmux [input.c:95,743,1178](https://github.com/tmux/tmux/blob/0b355ae8114511e1ff6359272b164f1cdf718e80/input.c#L743) 有 1 MiB 收集串预算，以及特定 DCS／OSC 等等待 terminator 的五秒 reset。它是 VT 语义恢复，与 control-mode 记录边界不同，也不保证 capture -P 缓存立即变空。

真实截断时，未遇 LF 的 tmux 片段尚未成为完整 token；PTY EOF／硬错走 [PTYTask.m:469](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/Tasks/PTYTask.m#L469) 的 broken-pipe 通知。gateway 确认断开后，[TmuxGateway.m:557](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxGateway.m#L557) 清队列并通知要求失败回调的未回答命令，不把半回复变成成功。原生旧 1.8 的缺 end guard 特殊兼容不能视为现代协议允许截断；相关语义仅源码确认，本轮没有实际切断 iTerm2 GUI 的上游。

上游有界批次／预算、可恢复 checkpoint 和增量稳态值得学；无统一行／回复总限、unlimited 历史、暂停丢数据、共享线程被阻塞等取舍不应照搬到低内存 ASD。

## 小型可重复实验：原生 tmux，不冒充 iTerm2 实机

[探针](../../../tools/experiments/terminal-stream/iterm-control/probe_tmux.py) 只用 Python 标准库、自有临时 socket／HOME、空配置和 /bin/sh；不连接默认 tmux、不装 shell integration、不运行 Agent。输出只留长度／类别／PID／布尔状态；8 MiB 行／回复和八秒命令等待是**诊断探针自己的防护**，不是上游产品限额。

最终本机二进制 tmux 3.3a SHA256 `f10a82588f1e1ea128f0632c6cce3faea7d845b7b4ce943d0f2c15a536ccf238`。见 [tmux-probe-final.json](2026-12-03-iterm-stream-comparison-evidence/tmux-probe-final.json)：

| 对照 | 结果及证据边界 |
| --- | --- |
| 同 191×69 大视口、普通／明确 tmux copy mode | capture -peJN -S -2000 的正文都是 **80 字节**，字节相同；没有逐格 JSON。是自有近空 shell，不代表任何样式／历史都只需 80 字节，也不是 ASD／iTerm2 像素相同的性能 A/B |
| resize 到 300×100 | 文本捕获正文 **111 字节**，随后回到 191×69；确认窗口尺寸不自动制造成倍重复字段 |
| 静默后询问 | 实际 **6.160 秒**静默后 control command 正常；同原 pane／shell PID。只是短协议存活控制，不取代 b913536 的 180 秒本机基线，更不排除 Windows 更久的现场问题 |
| 有限突发输出 | 合成程序发 **2,238,384 字节**，接收 decoded output **2,252,469**（含 PTY 换行变换／shell 回显等）；1855 个 output 记录，最大 wire record **3051 字节**，累计控制流约 **2.52 MB**，LF 内无原始控制字节，82,971 个八进制转义。证实本次增量分段，不把 3051 推广为所有命令回复／所有运行的上限 |
| 不完整 OSC 停顿 | capture -pPC 初始 **18 字节**，超过五秒且 shell 输出恢复后仍 **18**；再由自有 shell 发完整 SGR 后变 **0**。与 input_reset 不直接清 since_ground 缓存相符，说明 pending 恢复不能只假设“过五秒就全清了” |
| 身份／清理 | pane=%0、shell=97246、server=97245，全程相同；自有 kill-server 完成，control exit 0，自有 socket 不再接受连接。没有触碰任何用户终端 |

首轮误把 kill-server 后 socket 路径仍存在当作活进程而失败，保存 initial.json/txt；修正为是否接受连接后通过。第一次完整通过和补充完整序列的最终通过分开保存，重复不累加为更多独立场景。本轮未执行实际 iTerm2 Cocoa／Metal／PTYTask、未做上游单元测试／Windows／GUI，也未运行 pause-after 的慢消费者故障矩阵，相关结论是固定源码／官方文档证据。

## ASD 可落地建议与兼容矩阵（提议，未实现）

### 短期：先解决有证据的表示冗余，保留原限额

b913536 已证实完整 copy 帧 **2,238,384** 字节，其中 legacy content **2,214,213** 字节；Go 实际使用 rows_v2 及原复制装饰。若只将该 content 值改为空数组，按原帧算术投影为 **24,173 字节**，约减少 **98.9%**；这是同形帧估算，**不是新编码已经实现／实测**。

建议按单个连接显式协商 compact-view v1，表示名只是提案，不宣称当前 psmux 已支持：

1. 启动前／独立短连接做只读能力查询，不把未知命令写入现有 persistent JSON 流。旧后端／未知能力在取得输入权限前选择原 legacy 路径；不凭 `psmux 3.4.0` 字符串推断功能。
2. 表示选择和确认必须在注册推送／首帧／attach 之前生效，防止第一条 legacy 大帧先把连接杀掉。新 producer 的命令回复与主动 push 都按此连接表示输出。
3. 紧凑模式从生成源就不构造 legacy content，保留 rows_v2／link／选区／copy cursor／highlight／prompt／offset／尺寸／原 Session/pane。**不能通过关闭 copy_mode 来减少字段**；现有 need_content 与 pane_in_copy 有耦合，须分开表示预算与终端状态。
4. 现有全局 push_frame 的同一字符串广播不能简单改成所有人 compact。旧客户端仍收原格式；同服务有旧／新客户端时最多保留必要的两种共享表示，避免每客户端再复制完整历史或先生成大 JSON 再删字段。
5. 保留 Go 2 MiB／LF／身份验证、失败只读与输入不重放；producer 发出前检查实际编码预算，不能发半条记录再 close 冒充合法缩减。compact 不保证 500×200 全格各异样式／超长链接必定小于 2 MiB；这些仍要明确拒绝或另做协商分片，不能静默裁掉关键状态或无条件增大上限。
6. 同步增加有界结构计数，记录表示／记录序号／字节／LF／模式／身份与 writer 结果；不保存终端正文。继续追踪 **Windows 无 Agent 纯闲置**，它不是这次冗余表示已证明的现场触发条件。

| 组合／失败 | 建议行为与回退边界 |
| --- | --- |
| 旧前端＋新后端 | 缺省原协议／legacy 格式，旧行为须回归；不能全局去字段 |
| 新前端＋旧后端／无 capability | 输入授权前采用 legacy，显式保留其大复制帧限制；不是宣称 fallback 已修复超限 |
| 新前端＋新后端 | 双方确认后 compact，完整身份／复制语义不变 |
| capability 声称支持但首帧格式错／超限／缺 LF | 失败只读，记录安全原因；不在未知边界中偷偷切格式、丢帧或自动重连重放 |
| 两种客户端共存 | 各连接只用自己协商表示；同 pane 与旧客户端画面／复制必须一致 |
| 撤回紧凑表示 | 新连接可显式选择 legacy；活连接不可在未确认帧边界时切换。程序／runtime 回退仍走现有摘要／格式规则，不绕过 updater 守卫 |

新 psmux 字节意味着 runtime 哈希改变。现有 updater 仅允许**同 runtime 合同**的程序更新，旧 Alpha 6 不会通过更新 Go exe 自动拥有能力：须完整便携包、固定新后端源／binary／许可与 ConPTY 组合，以及独立原生发布门禁。**不覆盖正在承载旧 Run 的 runtime**。存活旧服务继续按其真实能力 legacy；若当前单 profile 无法安全并存两版，那就是升级门槛，不能承诺热迁移或强制重启用户 Run。仅代码／资源回退也须保留原目录、配置、数据和对应 runtime，不能把旧版本不兼容合同当可以忽略的阻碍。

### 长期：增量值得做，但优先保留一个 VT 状态权威

当前后端已拥有 parser／scrollback／native 输入，短期新增第二份 Go VT parser，会引入 Unicode 格宽、重流、alternate screen、光标、鼠标／键盘协商、IME、部分控制串及历史双份占用。iTerm2 的本地 parser 是其既有完整终端引擎，不能把它的 tmux gateway 单独摘出来当廉价替换。

还须区分 **原生 tmux** 与当前 psmux 的同名控制协议。固定 Alpha 6 source ZIP（沿 b913536 的 `536b372a…`）已经有 CONTROL／CONTROL_NOECHO 和 `%output`，所以不是“完全没有增量接口”；但源码显示：

| 当前 psmux 路径 | 与长期增量所需合同的差距 |
| --- | --- |
| `src/pane.rs:4244`，MAX_RING=65536，满时 drain 最旧字节 | 在 reader 比 server drain 更快时会丢原始字节；最新屏幕可从 parser 重新快照，但不能把该环当无损 VT 事件日志 |
| `src/server/mod.rs:2726`，每次 drain 的 bytes 用 String::from_utf8_lossy 转字符串 | 非 UTF-8 或跨 drain 的多字节片段可能被替换；不符合原生 tmux `%output` 保留原字节的语义。当前 ASD rows_v2 路径不等于在用它，因此不据此归因现有超限 |
| `:2745–2753`，pause-after 比较 now 与上一次发送时间，并更新 last，而非原生 tmux 最旧未消费 block age；`:2758` 等 try_send 结果被忽略 | 间隔很久才有新输出也可能进入 pause 分支；拥塞时通知拒绝需另定义缺口检测／恢复。不能直接照抄 iTerm2 的 pause-after 参数就认定有相同反压效果 |

这些是**源码可确定的条件路径，未做 Windows 控制模式实验**，也不是 PERSISTENT JSON 超限的现场根因。长期若选现有 raw-control 入口，必须先修正／证明字节保真、序号、缺口、消费回压与 checkpoint 协同；不是仅换一个连接首行。来源位置／SHA256 另存 psmux-control-reference.json。

更适合 ASD 的下一步是**后端解析后的行／格／模式增量**：稳定 pane／Run epoch，单调序号和基线号，有界批次／队列；attach、resize、检测缺口与明确恢复时用有界 checkpoint，历史按范围另取。模式变化／输入回执按序保留，旧代次拒绝。完全替换型快照可以合并；依赖基线的 delta 必须先合并成新基线，不能直接丢中间事件；原始 PTY 字节更不能当“只留最后一段”处理。

增量能减少稳定大画面重复编码，但不能自行修复 Windows 纯闲置断流；需要 checkpoint／delta 对齐、过期和重同步、消费者预算及慢 pane 隔离。只有在紧凑表示＋原负载 profile 仍表明编码／传输成本显著时才推进，不因上游采用它就立刻重写后端。

### 必须补的验证与发布边界

- 原 191×69 fixture 同条件 RED→GREEN：旧 legacy 仍可复现 2,238,384；新 compact 原字段／格／copy 语义对齐且低于原限额。补 120×32、191×69、500×200、样式密集、Unicode、OSC 8、长字段、copy/search/resize；不以算术投影代替实际帧字节。
- 能力旧／新四组合、同服务混合客户端、首帧与 push、未知能力、格式变更失败、最大合法 LF／CRLF、分段／截断／慢 writer／静默、身份和旧代次；确认未发送输入不回放、原 shell 与 Run 不被重启。
- 固定 Windows bundle／ConPTY，真实默认 PowerShell **从启动起无 Agent**，覆盖用户原等待窗口并检查旧 shell 活着且能再次输入；再独立测 Agent 返回旧场景。producer／reader 只采结构元数据，不操作日常会话作测试。
- 同基线资源与输入延迟复测；计共享表示、峰值分配、慢 sink、公平性、关闭／恢复。历史与队列保持有界，不照搬 unlimited／10M 行取值或不受限回复累计。
- 新 runtime 的完整包、同格式 updater 拒绝／适用边界、回退和既有原生门禁分别验收。没有 Windows 原生证据前，不发“现场已修复”的结论。

本轮没有实现上述能力或修改 updater。ADR-0081 只增加研究边界与提议引用；Feature Ledger 不提升实现／发布／Windows 接受状态。
