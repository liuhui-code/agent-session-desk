# 复制帧转发审查：紧凑快照、事件与增量边界

2026-12-03。审查实现 `97e9779f963b5d76da9cb9d85b268a3f36974df1`／[ADR-0095](../../adr/0095-negotiated-compact-terminal-views.md)，工作树起点 `4b05468`。updater 与删除撤销提交均保留；本轮没有修改产品行为、runtime、用户配置／会话，没有推送／发布。脚本只创建自有 macOS PTY 和私有回环服务；Windows 未连接。

## 判断

**compact-v1 是合理的短期修复，但它是全量快照，不是增量终端协议。** 去掉未消费的逐格 legacy content，从生成端解决了已复现的表示冗余；没有新增第二套 Go VT parser，也保留旧客户端、记录边界与身份守卫。原 191×69 同条件 **2,238,384→24,197 字节**的证据沿用[实施报告](2026-12-03-negotiated-compact-views.md)，本轮不重复计为新测试。

本轮确认三个不同层次的问题：

1. **事件正确性缺陷：**剪贴板一次性字段混在可覆盖的画面槽中，能在 writer 取走前消失；命令回复与推送也能把一次复制重复投递。producer 的超限错误记录同样可能被下一张正常快照覆盖。画面槽有界不等于事件可靠。
2. **实际重复工作：**复制画面冻结、可见行完全不变时，后台输出仍触发每秒数十张完整视图。500×200 单行合成更新仍约 5.6 MB/s；Go 在丢弃旧显示帧之前已经读入并解码每张画面。共享 Arc 不等于整条链没有复制。
3. **状态归属边界：**同 pane 两个客户端共享复制／选区／滚动／搜索状态；连接只独立协商表示。实测 B 的 Escape 会退出 A 的复制模式。它与原生 tmux 的 pane mode 相近，**不是既有合同已保证的独立 View**；若希望像 GUI 终端那样独立浏览，应先改变状态合同，不能称本轮已实现。

建议顺序：先拆开可靠事件与可替换视图、明确副作用归属／去重；再减少未变行与元数据导致的全屏构建，给回复和推送设字节预算／公平性；随后做一个后端解析后的行增量＋checkpoint 原型。新数据支持评估增量，尚不足以批准直接替换协议或宣称 Windows 卡顿／纯闲置已修复。

## 来源与证据级别

| 对象 | 固定版本及可复查来源 | 本轮证据 |
| --- | --- | --- |
| ASD／psmux | 上述 Go 提交；`tools/experiments/psmux-compact-view/{candidate.patch,compact_view.rs}`；发布源 ZIP SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767` | 实际源码审查；未修改的既有 macOS 候选 binary SHA256 `a89e916eb3dbd660ad1c6bc8d94aee4f8cd91a1f42bc1de777f0798d29b924a9`，真实 PTY/TCP；Go 守卫定向复验另记 |
| iTerm2 | [`c9b64756bb9968d2e6404961153e9f26634c8c70`](https://github.com/gnachman/iTerm2/tree/c9b64756bb9968d2e6404961153e9f26634c8c70)，固定 master 快照，不称稳定发布 | 沿用前报告 29 个已核验 blob，补本地选区源码；无 GUI／上游单测执行 |
| tmux | [3.3a `0b355ae8114511e1ff6359272b164f1cdf718e80`](https://github.com/tmux/tmux/tree/0b355ae8114511e1ff6359272b164f1cdf718e80) | 固定源码；沿用前报告真实 tmux 实验，不重复执行／计数；新增 native copy 状态审查 |
| WezTerm | [发布 `20240203-110809-5046fc22`，完整 commit `5046fc225992db6ba2ef8812743fadfdfe4b184a`](https://github.com/wezterm/wezterm/tree/5046fc225992db6ba2ef8812743fadfdfe4b184a) | 21 个固定源码／文档成员与官方 Git tree blob 校验；没有运行 WezTerm GUI／mux |

官方入口：[iTerm2 tmux 集成](https://iterm2.com/documentation-tmux-integration.html)、[tmux Control Mode](https://github.com/tmux/tmux/wiki/Control-Mode)、[WezTerm multiplexing](https://wezterm.org/multiplexing.html)／[scrollback](https://wezterm.org/scrollback.html)。Context7 先查询 `/gnachman/iterm2`、`/tmux/tmux`、`/wezterm/wezterm`；其 floating/master 片段仅作索引，行为以固定源码为准，尤其不把 termwiz Surface 通用 change log 当成 WezTerm mux 的实际线上协议。

新来源摘要、实际结构计数、迭代失败与复验在 [evidence](2026-12-03-copy-frame-review-evidence/README.md)。iTerm2 COPYING 的实际 GPLv3 边界、tmux 各文件 ISC 风格许可沿前报告；WezTerm MIT。本轮不复制任何上游产品代码进 ASD；slot 探针仅在临时目录抽取固定 psmux MIT 函数并编译，没有把它变成产品依赖。

## ASD 每条路径实际传什么

以下 Go 行号以本轮起点 `4b05468` 为准：terminal 实现沿 `97e9779`，UI 保留后续删除撤销修复。psmux 行号对应上述准备后的固定源码，仓库 patch 可重建，不是任意 upstream master。

| 操作 | Go 发出／消费 | psmux 权威及回传 |
| --- | --- | --- |
| 普通画面 | `internal/terminal/compact.go:21` 双连接能力查询；`psmux.go:39` AUTH、ACK、attach、size、dump；`psmux_screen.go:12` 校验 Session/pane／尺寸／rows、链接、复制装饰后取指定 leaf | `layout.rs:791,1007,1259` 扫描整个可见 grid、生成全套 rows_v2 runs；`server/mod.rs:3618,8350` 完整 root/layout/元数据。不是 PTY 字节，也不传完整滚动历史；普通 legacy 的 content 原本也通常为空 |
| 进入复制 | `input.go:99` `copy-mode -t %pane`＋`dump-state`；管理 v 进入后赋终端焦点（`workspace_keys.go:151`） | `copy_mode.rs:24`；`types.rs:428` 把当前 parser snapshot 放到 pane.term，原 live parser 留在 live_term 继续处理输出；回传完整可见 rows、copy_mode、选区、copy cursor、highlight、prompt、offset。compact 仅不构造 legacy content |
| 滚动历史 | `input.go:109` `pane-scroll pane up/down x y`＋dump；不把 wheel 冒充上下键 | `window_ops.rs` 的 pane-scroll／copy scroll 更新后端视口，再回传完整当前页；历史保留后端。子 TUI 抢鼠标时按原协议转发，不保证必进入复制。Windows Terminal 最右侧宿主滚动条不走此路径 |
| 拖选 | `direct_drag.go:12` 一次 `copy-drag-begin`；`pointer.go:19` 后续 `pane-mouse … 32 … M`、释放 `m`，均带 dump。`workspace_copy_pointer.go:10` 的 generation／geometry 是本地手势保护 | `server/mod.rs:4158–4164`、`window_ops.rs:1948` 修改 pane/global copy 状态；`copy_mode.rs:266,302` 保存／恢复到 pane，而非 client。传回选区坐标与当前可见格，**不会把全部被选历史附入 rows_v2**；实际 yank 在后端取文本 |
| 搜索 | 终端焦点原生 `/`／输入／Enter 经 backend；管理 `/` 仍是 ASD Session 搜索，二者分开 | CopySearch 的查询／匹配在后端，快照带当前页 highlight 与有界提示状态，不是把所有历史传给 Go 做搜索。原回归已覆盖真实提示／命中；本轮未再执行全套搜索 |
| 退出复制 | 原后端复制键位 Escape/q 等；不是客户端只隐藏选区 | `copy_mode.rs:196` 清 pane.copy_state、恢复 live parser、scrollback=0；随后整张 live 页面覆盖旧复制画面。进入复制期间 shell／Agent 继续运行 |
| resize／zoom | `input.go:64` 改 client-size 后 dump；ASD 没有单独将“缩放后的差分”发送给显示端 | `server/mod.rs:4072` 记录 client 尺寸、动态窗口策略并 resize 全部 panes；`4039` ZoomPane 改布局并 dirty。`layout.rs:791` 再发全量；窗口几何／zoom 属后端，非每连接私有。前轮实际 191×69→500×200→120×32 与 copy 语义已回归；本轮只重测稀疏 500×200，未做 split/zoom 原生桌面 |
| 重连／新 View | 新连接重新 capability/ACK、attach、size、首个完整 dump；Go 旧连接失败只读，不重放未知输入（`psmux.go:115,129`） | pane 历史／copy state 不因关闭视图消失。新 client ID／表示不提供旧连接 delta 恢复；首张是当前完整状态。本轮新 raw peer 实际看到原 pane 的 0→64 选区；不是完整 UI Run 重新绑定测试 |

`rows_v2` run 保存样式与 OSC8 link；`content=[]` 不代表撤销 copy_mode。它不是整份会话／Agent 对话历史，也没有稳定逐行 ID、base sequence 或可靠 wrap map 可直接拿来做增量。现有同 Session/Run/pane、陈旧代次和 Markdown 路径守卫保留，本轮不改。

### 推送、命令回复与多客户端

`server/mod.rs:2987` 会在一次 pending batch 内把输入／修改排到 dump 前；因此多条 dump 可能在首张全量后得到 NC，**不是每个回复都保存那个命令时刻的画面**。NC 为 `NC\n` 三字节。dirty／meta_dirty／data_version／首帧等检查在 `:3727`，复制快照不变但 live data_version 仍可能变。

一次完整 DumpState 在 `:3963–3974` 同时 push 给所有已 ready 客户端，并将同一语义的帧 `.to_string()` 放进请求者 response；底部 dirty push 在 `:8337–8528` 单独构建。两路都按每连接协商的格式选择，不等于客户端只收到一张。后端共享 frame slot（`types.rs:4346–4420`）每连接至多一张，替换不持锁做 I/O，只有空→满唤醒；两种表示各生成一次再 Arc 引用。同 pane 不同 compact/legacy 表示的格／选区一致是前轮运行证据，**不是选区互相独立的证据**。

`server/connection.rs:1279,1293,1353–1404,2470` 每连接一个 writer，socket 每次 write 有五秒超时；response 的 `mpsc::channel` 无容量上限，每个 oneshot 接收者保留回复，writer 先循环 drain replies，再取一张 push。连续 replies 理论上能延迟 push；输入读线程可继续排请求。五秒是单次阻塞 write／等待回复预算，不是整个连接或积压的总期限。不能写成“所有队列都只保留一帧”或“五秒一定断开慢客户端”。

producer 超限记录在 **push 槽** 中可替换；显式 dump 的 response 仍走另一条 FIFO，不由该槽丢弃。此缺口不表示超限字节被发出或非法画面被接受，而是只依赖 push 的慢客户端可能没有观察到这次拒绝。bell 也是一次性 root 字段，但当前 Go readScreen 没有消费 bell；本轮未做响铃实验，不把它列成已复现的 ASD 漏响现场。

Go `psmux.go:142–168` 在后台连续 `readScreen`，每个完整 JSON 都解析，随后才对容量一的 `frames` 覆盖旧值。**慢 Model.Next／View 并不会让网络层少解码；慢 TCP 才触发后端槽覆盖和 socket 背压。** TUI 既有输入 FIFO／同手势合并与 1 Hz 可选 refresh（`workspace_navigation.go:83–109`）限制普通用户能制造的排队，本轮没有用 raw 突发探针冒充当前 TUI 的真实事件频率。

### 剪贴板和快捷键

键位先经过宿主和 ASD 焦点／管理绑定，再到 backend 原生 copy key table；管理 v、V、`/` 与终端内 v、y、`/` 不是同一命令。Ctrl+V 是宿主／ASD paste 路由，和后端 yank→clipboard 的出站事件不同，本轮不改键盘语义。

后端 `copy_mode.rs:1029–1127` 从自己的 frozen parser/history 取选中文本、维护共享 paste_buffers，**先调用系统剪贴板 helper**，再依 set-clipboard 暂存 `clipboard_osc52`。Windows `clipboard.rs:41` 是 Win32 系统写入；macOS `:98` 是 no-op。本轮只在该 macOS 构建上测合成 yank，raw peer 不重发 OSC52、不调用 Go `tea.SetClipboard`，没有读取／改动用户剪贴板。

`server/mod.rs:3922,3965,8503` 一次性剪贴板字段插在 JSON；显式回复分支同时把它 push 给所有客户端。Go `psmux_screen.go:23`／`clipboard.go:42` 解 base64、检查 64 KiB／UTF8／NUL 后另存容量一的最新剪贴板，`workspace_clipboard.go:36–106` 按 generation/token 串行请求宿主设置，并只声称 request sent。这保护了 **Go 解码之后的屏幕覆盖**，不能保护后端 slot 已覆盖的事件；也没有 event ID 将 response/push 去重。Windows 上还可能同时经过 backend Win32 和 ASD 宿主请求两条写入链，尚未测其实际 OS 调用次数／宿主策略。对远端程序 OSC52 广播和用户明确复制动作应分别规定接收方，不能一律按整屏广播推断用户意图。

## 上游可比维度

本地 GUI 直接读取 PTY 与 ASD 的跨进程结构快照不是同一问题；iTerm2/tmux 与 WezTerm mux 才是比较同步协议的主要路径。

| 路径 | 画面／复制状态权威 | 初始化和历史 | 后续线上内容 | 背压和缺口恢复 |
| --- | --- | --- | --- | --- |
| ASD＋psmux | 后端 VT／history；pane 共享 native copy，Go 仅呈现／手势保护 | 首次完整可见页；历史按后端视口访问；重连重新全量 | LF JSON 全量 rows_v2＋元数据；NC；compact 省冗余字段，没有 delta | 后端最新槽／Go 最新 Screen 有界；回复队列未字节限额；独立 writer。全快照可覆盖旧帧，无 delta 基线缺口，但一次性字段不适用此规则 |
| iTerm2 本地 shell | 本地 parser/grid/LineBuffer；PTYTextView 本地选区 | 从本地 PTY 连续建立；scrollback 在本地，无跨进程取屏 | PTY 原字节进入本地解析，不为每次选区序列化整张 JSON | 分轮读取／token执行节流、历史上限／可选 unlimited；保留半个控制串待续，不把无新字节当 EOF |
| iTerm2 tmux integration | tmux 为持久 pane 权威；客户端也有 parser/grid/history/GUI 选区 | bootstrap 抓 normal/alt history、模式/光标、pending escape；resize／unpause 有专门恢复 | `%output`／`%extended-output` pane 字节增量及布局通知，客户端解析；复制／滚动主要用已同步本地数据 | tmux per-client 消费偏移／pause-after；iTerm2 gateway byte budget 暂停读取；continue 前后按契约重新抓历史／状态。不是丢任意字节后继续解析 |
| 原生 tmux control | server parser／history；control 客户端自行呈现／选择；**native copy-mode 是 pane 共享 mode** | `capture-pane` 范围与 `list-panes` 状态；control attach 本身不自动发完整终端模拟器 | `%output pane escaped-bytes` 原字节增量；命令 `%begin`…`%end/%error`；通知边界独立 | per-client/per-pane block/offset、水位公平；pause-after 丢该客户端积压后 `%pause`，恢复须 capture/resync；过旧 backlog 可退出client |
| WezTerm 本地 domain | 本地 mux/terminal model；GUI selection／viewport／copy overlay 归本地 TermWindow/pane view | 本地 scrollback；行序号用于 dirty 渲染；无需远程取屏 | PTY→有限 socketpair→parser action→本地 pane，无 ASD 式整屏网络 JSON | PTY/read/parser缓冲与合并、scrollback配置；不能把它的 GUI/GPU 性能直接套到 ASD 外层 TUI |
| WezTerm mux domain | server terminal/history；每连接 PerPane 跟踪 seqno；GUI 本地 overlay/selection | pane list／dimensions；按稳定行范围 GetLines，有界本地行cache；重连重新同步 pane list | GetPaneRenderChangesResponse：dirty ranges、seqno、尺寸/光标、bonus完整行；GetLines按需完整行。不是把所有原始VT重复解析到客户端 | dirty行失效并按需取回，fetch limiter／轮询退避／stale cache；长度前缀二进制PDU、serial、可压缩。固定源码仍有 unbounded item channel，不能宣称全链天然有界 |

### 固定源码落点与限定

- **iTerm2 本地：**[PTYTask.m:516](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/Tasks/PTYTask.m#L516) 一轮最多四次 1024 字节读；`:555` 区分 EOF／硬错与 EAGAIN/EINTR。读块不是终端逻辑记录上限。[VT100Parser.m:125](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/VT100Parser.m#L125) 留存未完成序列；[PTYTextView.m:282](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/TerminalView/PTYTextView.m#L282) 创建自己的 selection，`:4221–4262` 从本地选区导出到 pasteboard。选择大段历史不等于向后端索要一张带 legacy content 的大屏幕。
- **iTerm2 tmux：**[TmuxWindowOpener.m:231](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxWindowOpener.m#L231) 依次要 normal/alt history、dump state、pending output、continue；`:296,319,336` 对应 `capture-pane -p -P -C`、list-panes modes、`capture-pane -peqJ… -S`。这不是一个不存在的“完整终端快照万能命令”。[TmuxGateway.m:188](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxGateway.m#L188) 解析转义 pane 输出，PTYSession 再送本地 parser。复制/搜索是客户端的本地能力，不要求对每个鼠标移动重新传 history。tmux 自身 native copy mode 与 GUI selection 不应混称同一个模式。
- **iTerm2 背压：**[TaskInputQueue.swift:39](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/Tasks/TaskInputQueue.swift#L39)、[ByteBudget.swift:11](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/Tasks/ByteBudget.swift#L11) 按未消费字节计费，超过 capacity 会暂停 gateway 后续读取；`take` 可暂越容量，不是绝不越界的每记录硬帽。旧 pipe／新 TaskIOMonitor 路径受配置控制；不宣称此快照所有安装都启用新路径。[TmuxController.m:1894](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxController.m#L1894) 为适用版本启 pause-after，`:1936` 用 WindowOpener unpause/bootstrap。新 `new-layouts` 可含拓扑 JSON，但它不是 ASD 每次传逐格复制页的 JSON 合同。
- **tmux 记录和 native copy：**[control.c:609](https://github.com/tmux/tmux/blob/0b355ae8114511e1ff6359272b164f1cdf718e80/control.c#L609) 八进制转义原字节，`:131,433,722` 水位／最旧 block 年龄／公平分配；[tmux.1 的 CONTROL MODE](https://github.com/tmux/tmux/blob/0b355ae8114511e1ff6359272b164f1cdf718e80/tmux.1) 规定命令回复和异步通知分开。这里没有 ASD 单张 2 MiB LF JSON 帽，但有读缓冲／历史／backlog 年龄／内存限制，不推断不会失败。[cmd-copy-mode.c:62](https://github.com/tmux/tmux/blob/0b355ae8114511e1ff6359272b164f1cdf718e80/cmd-copy-mode.c#L62) 指向 wp；[window.c:1080](https://github.com/tmux/tmux/blob/0b355ae8114511e1ff6359272b164f1cdf718e80/window.c#L1080) 把 mode 放 wp->modes，**原生 copy 也不是每 client 独立**。control `%output` 不包含 server 的 copy/choose UI。前报告的真实实验仅证明有限输出分段、capture、resize、静默／partial ESC，不包含慢消费者 pause-after 运行验证。
- **WezTerm 本地：**[mux/src/lib.rs:138](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/mux/src/lib.rs#L138) parser action 合并并处理 synchronized output，`:262–337` blocking PTY read→socketpair→parser；BUFSIZE=1 MiB，parser 默认128 KiB／合并3ms（[config.rs:1592](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/config/src/config.rs#L1592)），不是 JSON frame 限额。[selection.rs:9](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/termwindow/selection.rs#L9) 用 TermWindow 的 pane_state selection；[overlay/copy.rs:109](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/overlay/copy.rs#L109) 创建本地 CopyOverlay，带自己的 viewport／search 状态；不是命令 server 进入一份全局复制视图。
- **WezTerm mux：**[sessionhandler.rs:39–140](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-mux-server-impl/src/sessionhandler.rs#L39) 每连接 PerPane.compute_changes 以 seqno 查 dirty，携带视口改变行、光标行 bonus；`:200,222` PerPane map 在 SessionHandler，`:734,759` 分开 render-change/liveness 和 GetLines。**seqno 是 dirty 追踪，不等于一个已证明的逐 delta ACK／exactly-once日志**；该版本源码还明确总带 cursor row，以减轻远端时序不确定。
- **WezTerm 恢复／预算的实限：**[client renderable.rs:304–437](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-client/src/pane/renderable.rs#L304) 合并 dirty/bonus、无效行 stale、fetch limiter；`:25,104,590` 20ms→最长30s轮询与 scrollback 行cache；[domain.rs:473](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-client/src/domain.rs#L473) 重连 resync pane list；不是恢复丢过的任意字节序列。[codec:65–218](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/codec/src/lib.rs#L65) 长度前缀＋serial/ident、read_exact、可压缩，并非 LF/2 MiB；审查 decode_raw 未见与 ASD 相同的2 MiB防护，不能照搬其分配策略。[dispatch.rs:47](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-mux-server-impl/src/dispatch.rs#L47) 是 unbounded channel，说明“成熟终端”也须逐段查，不表示全链容量得到证明。
- **WezTerm 剪贴板：**[termwindow/clipboard.rs:10](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/termwindow/clipboard.rs#L10) GUI selection→本地 clipboard，`:26` paste→指定 pane；[dispatch.rs:128](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-mux-server-impl/src/dispatch.rs#L128) mux AssignClipboard 是独立 SetClipboard PDU，**不混进可替换渲染快照**。通知订阅仍可能广播，不据此承诺所有上游 clipboard 都只给请求者。

## 本轮实际复测

环境：macOS darwin/amd64，Python 标准库、Rust 1.95.0；未修改的既有 native compact debug executable，非 Windows release 性能。只用 `/bin/sh -i`、空配置、临时 HOME/registry、私有 namespace；没有 Agent。请求 nominal 单行100 Hz（有限 Python 循环 sleep10ms），实际帧率受 producer、CPU 与 Python reader 影响，**不是精确100Hz或Windows用户输入延迟基准**。每行 JSON 连 LF 实际计字节；仅保留计数／模式／几何和合成循环数字，不保留输出、URL、剪贴板正文或认证信息。

| 阶段 | 实际窗口／观察时间 | 接收结果 | 可得结论 |
| --- | --- | --- | --- |
| 普通严格空闲 | 191×69，3.020s，无轮询 | 0 B，0画面 | 此短本机样本无持续推屏；不能外推 Windows 长时闲置 |
| 普通空闲＋1Hz dump | 191×69，3.017s | 9 B＝3 NC，0画面 | NC 快路有效，不是每次轮询都取全屏 |
| 普通单行输出 | 191×69，3.515s，含有限输出结束余量 | 6,907,166 B，286画面，283次可见行变化 | 约1.96 MB/s；每次仍是整页，不是行增量 |
| copy静止，无轮询／1Hz dump | 191×69，各约3.02s | 分别48,320 B/2画面；24,169 B/1画面＋3 NC；可见行均0变化 | 不是永不重发：状态/元数据可触发完整帧；这些短样本不用于推断周期任务的精确来源／周期 |
| 冻结copy，背后持续单行输出 | 191×69，3.020s | 6,088,348 B，252画面，全部copy=true，**可见 rows_v2 变化0次** | 约2.02 MB/s 可被更细的可见状态 dirty 规则避免；不需要先换 raw VT |
| 大窗口空闲＋1Hz dump | 500×200，3.020s | 241,613 B，2画面＋3 NC，可见行0变化 | 稀疏页一张约120.8KB；仍有 metadata/cursor等全量更新，不是历史无限变大 |
| 大窗口单行输出 | 500×200，3.516s | 19,690,044 B，163画面，159次行变化 | 约5.60 MB/s；窗口格面积和重复表示仍有成本 |
| 大窗口输出，另一个TCP peer暂停读取 | 500×200，9.518s | fast收到53,034,245 B/439画面，全部正常；恢复slow后fast累计64,269,296 B/532画面，slow12,201,499 B/101画面 | fast继续前进、slow少收大量中间快照，支持最新槽隔离；slow无EOF/错误，**未触发五秒write失败**，不能称已验证timeout清退。内核可吸收多条完整快照，不能承诺slow恢复只收到一张 |

两组有限 reply 探针另外运行，每组64次真实 begin＋pane-mouse drag／dump，slow暂停读取、fast继续读，最终选区0→64：

- 一次突发：slow 收到 **362,632 B，3完整画面＋62 NC**，fast约51.6ms观察到最终选区；不是64张都保留。源码 batch 输入优先／NC 能显著合并工作。
- 每条间隔20ms：slow 收到 **4,953,514 B，41完整画面＋26 NC**；从第一条到fast最终选区约1683ms，**包含主动节奏发送耗时，不是输入反馈p95/最大延迟**。这里证明回复仍可保留多张完整视图；没有测出无界增长、峰值RSS、持续回复造成的push饥饿或现场卡顿。
- 两组新连接均重新看到同一 pane 选区，旧 peer 的关闭不清 pane copy；kill本轮owned session成功，端点停止接受连接。主负载组正常kill成功；后补的端点检查只在两组reply探针执行，不倒填为所有旧轮次都验证过。

一次合成 yank：请求方 **2条 clipboard_osc52**，同 pane 另一方 **1条**。这里只计线上事件，不声称实际系统剪贴板写了2次；OS写入未执行。两客户端实测共享选区、B Escape使A退出，且不是因为Session身份串错。

### 构建、合并和复制：确定到哪一层

直接抽取固定 `types.rs` 的实际 slot 函数，链接同一 `compact_view.rs`，无socket／OS剪贴板。**1001次push→一个wake／一张待发帧**，两个同表示client指向同一Arc。先push带clipboard画面、再push普通画面，writer尚未取时clipboard字段消失；把真正超限错误替换为下一张好画面，错误也消失。这是确定性实际函数探针，**不是完整Windows端到端证明**。

源码可计的工作：compact-only 每次 full build 一次 layout；有legacy接收者或one-shot legacy查询时另生成一次legacy layout（不是每client都扫描一次）。layout扫描可见格、构造row/run快照与字符串，metadata合并、缓存复制、Frames构造、response `.to_string()`、ReplyStream动态格式化各有全长工作。Arc只省slot之间拷贝，不省这些步骤。`ReplyStream::write_fmt`（`connection.rs:149`）为了让一个reply一次write_all，会先 `std::fmt::format("{}\n", text)`；全长临时buffer仍存在。

同实际 compact 模块的计数分配器小探针，metadata使用合成pad，**不是原191×69内容重编码、不是端到端分配/峰值RSS**：

| 合成线上长度（含LF） | Frames compact构造 alloc/realloc调用与申请总字节 | Arc clone | 动态发送格式化 alloc/realloc与申请总字节 |
| --- | --- | --- | --- |
| 24,195 B | 3次／96,726 B | 0分配 | 2次／72,582 B |
| 120,996 B | 3次／483,929 B | 0分配 | 2次／362,985 B |

这里的申请总量包含扩容，**不是实际 memcpy 字节数／仍存活内存**；不累加成产品RSS。没有在产品中插桩或宣称完整统计所有layout build次数；实际线上frame数也不能反推一一对应build次数（双路发送与覆盖均存在）。若继续做性能实施，下一步应仅在隔离候选记录layout/pass、两种representation、replace/write/drop计数、各段CPU/分配，并回到同负载验证。

### 探针修正与未通过的假设

保留 [initial记录](2026-12-03-copy-frame-review-evidence/README.md)：首次reader自身两秒deadline导致短空闲timeout，清掉后复验，**不是产品故障**；首次慢读阶段多发一个Escape到已退出copy的shell，污染下一条负载，未建立有效500×200持续输出，不能用该低流量宣称反压；第二轮补模式／行变化计数，最终改mode-only quit并实证输出前进。reply探针先用了空行／重复begin当移动，未形成期望选区，随后改为非空合成行、实际begin＋drag协议才通过。没有把这些探针失败删除，也不把它们列成ASD现场缺陷。

## 缺陷、取舍和下一步优先级

| 优先级 | 确定的问题／边界 | 建议的最小后续工作与验收 |
| --- | --- | --- |
| P1 正确性 | 一次性clipboard/bell与可替换snapshot混装；clipboard可丢／重复／广播；错误记录也可替换 | 独立有界、带pane/connection epoch、event ID的控制/副作用通道；明确yank请求者与程序OSC52接收策略。response与push同ID去重；容量不足明确失败／断开，不能静默丢可靠事件。普通画面继续最新槽。测试replace、慢写、回复竞争、关闭／旧代次与一次动作单次投递；不要盲目加无界事件队列或以重放剪贴板补偿 |
| P1 成本 | 冻结copy行不变仍约2MB/s；metadata和cursor变化触发全页；Go每帧全解码 | 将可见rows/copy装饰、cursor/mode和metadata dirty分层／缓存；不以live data_version直接等同可见页变化。量化真正visible变化、build／decode成本；不丢输入、release、模式变化、事件；旧runtime保持fallback。先做这个窄优化再比较delta收益 |
| P1 预算 | slot有界但response队列未字节限额／未公平调度；每次full reply有额外buffer | 给可替换view请求设有界in-flight与字节预算，保留所有不可替换命令语义；限制连续response写出批次、给push/输入公平机会。不能擅自丢输入或把所有reply改最新槽；慢读测试同时看fast pane、峰值内存、writer结果和完整记录 |
| P2 产品合同 | pane共享copy而非View独立；size也由后端窗口策略决定 | 先明确支持共享nativecopy还是每View浏览。若要独立，应选择backend per-view copy/viewport或客户端有界行cache/overlay，评估历史请求与多份内存；不要仅在Go给selection加map就假装后端状态独立 |
| P2 协议演进 | 仍是整页；原始control output有已知字节丢失问题 | 做独立可撤回的“后端解析后的行增量＋checkpoint”试验，保留唯一VT/history权威，不直接切当前psmux raw ring；attach/resize/epoch变更/缺口取有界checkpoint，历史按范围。先证明Unicode/OSC8/格宽/样式/搜索/copy语义再评估替换 |

增量设计至少要有：真实能力协商、pane/Run epoch、checkpoint baseline与单调序号、声明长度和完整记录、行坐标/重流规则、重同步原因、字节及in-flight预算；输入／模式／副作用按序独立保留。依赖旧基线的delta不可像完整快照那样随意覆盖；缺口必须撤销旧基线并明确取checkpoint。现有Go `streamMeter` 的本地诊断序号不是这种线上同步序号。压缩只能减字节，不能代替这些语义。

当前证据已支持在 **大窗口小更新／冻结copy** 上评估delta；还没有同负载优化前后CPU、峰值RSS、真实终端输入反馈或Windows数据，不能声称delta必然解决用户卡顿。推荐先按P1补正确性／可见dirty，记录同条件资源，再以delta原型对照完整compact fallback，收益不足则保留紧凑快照。

## 兼容、Windows 与明确未关闭项

首帧和混合表示源码及前轮运行证据仍成立：新Go＋新backend先独立capability查询→实际连接ACK→attach/size/dump，compact首个显式dump应答前不push；旧client＋新backend保持legacy；新client＋旧backend仅精确unsupported回落，其legacy大copy限制仍在。超时／畸形capability／ACK失败不能偷偷降级或向Agent输入协商串。连接中途不换表示；重连重新确认。本轮没有改变／重跑完整四组合矩阵，定向Go合同复验结果见evidence。

新runtime为三文件固定hash profile；用户当前Alpha的旧服务不会因为Go升级自动变紧凑。完整隔离便携候选、旧runtime共存和回退门槛沿ADR-0095；仅程序updater仍拒跨runtime切换。原包ConPTY与Windows psmux交叉构建是前轮证据，不算本轮原生运行；这次研究没有重打包／更新用户安装。

**STAB-018 Windows默认shell纯闲置故障仍未复现、根因未闭合。** 本轮短macOS空闲不是原Windows等待窗口；不能用copy大帧／重复快照解释所有纯闲置现场，也不能把slow TCP无失败写成超时排除。Windows待验独立列为：固定完整候选+旧runtime两组默认PowerShell无Agent长时闲置；前后端记录类别／LF字节／限额／writer结果／连接代次／原进程身份；再测Agent返回、共享pane双UI、500×200、滚动/搜索/复制、slow host、真实剪贴板与热键。只采结构，不记录正文。

与用户Windows Terminal最右侧滚动条的共同迟缓、外层ConPTY写阻塞、实体鼠标／IME反馈和Windows剪贴板行为均未在本轮执行。既有删除与updater修复保持；完整Go/race/Windows发布门禁未因文档审查重跑，不降低其既有状态；catalog设计执行基线不提升。
