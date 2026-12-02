# TUI 共同迟缓：外层 ConPTY 与 Windows Terminal 边界

2026-12-02，续[12 月 1 日定位与原始测量](2026-12-01-tui-input-latency.md)。只诊断；没有重跑性能负载、改产品代码、连接 Windows、操作原会话、推送或发布。

用户已确认：**应用自己的输入框和 Agent 输入框都慢；滚动条是 Windows Terminal 窗口最右侧。** 因此，本地已复现的逐消息 View／输入积压是独立缺陷，尚不能单独作为全部现场症状的根因。另一方面，“宿主滚动条不经过 Model.Update”也不能排除应用造成的间接背压。

## 固定来源与两层终端

产品仍固定 main `0f2d06baeb981507a79ac708e3b5f47f7a29b374`、Alpha 3 `3835d8427d876b80212a1c5ec4fc931888dba36b`。本轮读取两版入口／输出初始化，保留此前的 View／鼠标／输入／帧对照；没有把 main 未发布变更归给 Alpha 3。

Windows Terminal 参考随包宿主的官方 tag **v1.25.3131.0**，解析 annotated tag 后固定 commit **`f88b209f1e57e1d8ca35977260c3cddacccaeb31`**。10 个官方源文件逐个核验 tag 与 commit 下载 SHA256 一致；[来源及摘要](2026-12-01-tui-input-latency-evidence/host/sources.json)、[tag 对象](2026-12-01-tui-input-latency-evidence/host/tag-object.json)可复查。仅阅读，没有将微软源码迁入产品。Context7 文档索引提供滚动／输出概览；下面锁、I/O 与超时结论以固定源码为准。

```text
Agent → 内层 ConPTY → psmux parser／copy／rows_v2 → 控制连接
                                                    ↓
                                         Go Model → View → renderer
                                                    ↓ stdout／控制台输出
                           外层 ConPTY → WT 输出读取 → WT VT 解析／状态 → 渲染／呈现
                                                    ↑
                                WT 自己的滚动条 ──────┘

键鼠：WT UI 事件 → WT 输入连接 → 外层 ConPTY → Go Reader／解码／同步派发 → Model
```

`cmd/asd/main.go:13` 将 os.Stdin／Stdout 传给 CLI；[workbench.go:59](../../../internal/cli/workbench.go#L59) 将同一 input／output 交给 Bubble Tea。此处输出是应用重绘，**不是把 Agent 原始输出直接透传给宿主**。`terminal_host_windows.go:15`／`:26` 依启动上下文选择本地便携宿主或 wt.exe；现场宿主、外层 OpenConsole／conpty.dll 的实际路径和哈希尚未取得。参考版本不等于已证明离线机器运行它。

内层 psmux 的开发 bundle 使用另行固定的 ConPTY DLL／OpenConsole，并有 `internal/backend/bundle_windows.go:24/27` 的加载／子进程检查。**内层 SDK 身份不能代替外层宿主身份**；下面微软源码的 I/O 机制也不是对每个系统 ConPTY 二进制的逐字证明。

## 能确定的传播路径

### 1. 输出变慢可以反过来拖慢应用输入

固定 Bubble Tea v2.1.2 [cursed_renderer.go:302](https://github.com/charmbracelet/bubbletea/blob/v2.1.2/cursed_renderer.go#L302) 的 flush 持 renderer mutex；[`:640–648`](https://github.com/charmbracelet/bubbletea/blob/v2.1.2/cursed_renderer.go#L640) 在这个锁内执行 `io.Copy(s.w, &buf)`。主循环 Update 后先构建 View，再在 [render:660](https://github.com/charmbracelet/bubbletea/blob/v2.1.2/cursed_renderer.go#L660) 取同一个锁。因此 stdout／控制台写入若慢，**应用表单也能卡在下一次 render，后续输入不能及时进入 Update**。这条路径不依赖 Agent 本身回显。

既有 `slow-sink-controlled` 的唯一故障注入为 Write 内等待 100 ms，main 30 次反馈 p50／p95／max 为 **116.66／118.52／119.66 ms**，证明传播方向有效。它没有模拟外层 ConPTY、WT 状态锁或物理显示；普通秒级慢样本的 sink 很快，不能把这条正向对照改写成现场已经输出阻塞。

固定微软 [VtIo.cpp:474–499](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/host/VtIo.cpp#L474) 在下一次 flush 处理未完成写，[:539](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/host/VtIo.cpp#L539) 向宿主通道 WriteFile。WT [ConptyConnection.cpp:756–814](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/cascadia/TerminalConnection/ConptyConnection.cpp#L756) 的输出线程先挂下一次读取，再同步发出上一块 `TerminalOutput`。重叠 I/O 有助于流水化，**不代表后续解析没有代价或不会背压**；也不能由“输出管道满”直接推出宿主滚动条必定卡顿。

### 2. 宿主滚动条与输出解析确实会相遇

WT [TermControl.xaml:1341](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/cascadia/TerminalControl/TermControl.xaml#L1341) 的 ScrollBar 绑定 `_ScrollbarChangeHandler`；[TermControl.cpp:2239](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/cascadia/TerminalControl/TermControl.cpp#L2239) → [ControlInteractivity.cpp:668](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/cascadia/TerminalControl/ControlInteractivity.cpp#L668) → [ControlCore.cpp:738](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/cascadia/TerminalControl/ControlCore.cpp#L738) 直接更新宿主 viewport，并取得 terminal writing lock；没有发送 pane-scroll 或进入 Go Model。

同一 core 的[输出处理 :2272](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/cascadia/TerminalControl/ControlCore.cpp#L2272) 取得该锁后调用 Terminal::Write／VT parser。Terminal [LockForReading／Writing:989/1001](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/cascadia/TerminalCore/Terminal.cpp#L989) 都是同一 recursive ticket lock。若输出处理持锁区间变长，滚动 viewport、输入编码前的状态读取就可能等待。**成立条件是实际长持锁／频繁争用，源码只确认存在共享边界，未测得现场秒数。**

另有已确认的模式边界：产品 [home_view_frame.go:114](../../../internal/ui/home_view_frame.go#L114) 使用 `AltScreen=true`。固定 WT [Terminal::UserScrollViewport:1106](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/cascadia/TerminalCore/Terminal.cpp#L1106) 在 alt buffer 直接返回，不滚动宿主历史；[TermControl.cpp:2529](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/cascadia/TerminalControl/TermControl.cpp#L2529) 按 bufferSize−viewHeight 更新 scrollbar 范围。因此**看见最右侧控件不表示当前有宿主历史可滚**。验延迟前先取实际 alt-screen 状态、Minimum／Maximum／Value；范围为零／alt buffer 下无历史响应不是几秒卡顿的证明。这也不能解释两类输入框变慢，更不能据此否认用户迟缓报告；现场还需确认用户看到的是控件按压反馈晚、thumb 晚动，还是内容不滚。

渲染器 [renderer.cpp:399–461](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/renderer/base/renderer.cpp#L399) 绘制缓冲／选区时持 console lock，随后**解锁再 Present**。不能把 GPU／Present 的所有等待都算作该锁的持有时间；“值已更新而画面晚呈现”与“UI／viewport 回调本身晚执行”需分别测。宿主 scrollbar 更新另有 8 ms 合并，不足以自行解释几秒迟缓。

### 3. 另一条共同卡顿候选：输入背压堵住宿主 UI 线程

WT [PointerMovedHandler:2029](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/cascadia/TerminalControl/TermControl.cpp#L2029) 同步进入 Interactivity，启用目标鼠标模式时经 [ControlCore::SendMouseEvent:719](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/cascadia/TerminalControl/ControlCore.cpp#L719)／SendInput 调用连接 WriteInput。固定 [ConptyConnection.cpp:553–598](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/cascadia/TerminalConnection/ConptyConnection.cpp#L553) 在前一写仍 pending 时用 `GetOverlappedResult(..., TRUE)` 等待，然后发下一写。

固定 UV [terminal_reader_windows.go:21–70](https://github.com/charmbracelet/ultraviolet/blob/6b8d4baf91b4/terminal_reader_windows.go#L21) 在原生路径读一批 Win32 records 后同步送 readc；通用 [StreamEvents／sendEvents:139/231](https://github.com/charmbracelet/ultraviolet/blob/6b8d4baf91b4/terminal_reader.go#L139) 也有同步派发边界。积压可沿读端回传；Win32 路径轮询的 10 ms 等待是另一固定开销，单独不足以说明数秒。

由此存在条件链：**Go 派发积压 → 继续读输入变慢 → 外层输入缓冲最终不能及时排空 → WT 的后续输入写等待落在 UI 事件调用栈 → 同窗口 scrollbar 回调也延后。** 读端迟缓不保证管道立即满：外层 ConPTY 输入缓冲、事件大小、速率、模式与实际宿主实现共同决定。已有 os.Pipe 探针没有 WT UI 线程、Win32 队列或真实管道容量，**没有验证该条件链在 Windows 成立**。不能声称此前 160 个事件足以填满真实输入管道，也不能直接判为死锁。

[微软 ConPTY 指南](https://learn.microsoft.com/en-us/windows/console/creating-a-pseudoconsole-session#preparing-the-communication-channels)要求分别服务输入／输出通道，避免缓冲满后相互阻塞。这支持检查背压的必要性，不证明产品或当前 WT 已违反要求；本项目 Go 下游 writer／reader 本就分开。

### 4. 未证实的状态／资源条件

Bubble Tea [tea.go:823](https://github.com/charmbracelet/bubbletea/blob/v2.1.2/tea.go#L823) 仅在收到对应 mode report 后启用同步输出，flush 配对写 DECSET／DECRST 2026；不是因为进了 Agent 就无条件启用。固定 WT [renderer.cpp:539–606](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/renderer/base/renderer.cpp#L539) 的同步输出等待释放锁，且有 **100 ms** 保护超时。单个缺失结束符不足以据此解释几秒；若怀疑反复触发，必须取到真实外层序列／模式及连续栈。

密集整屏 View 的分配／GC 和持续输出可增加整机 CPU／调度压力，可能间接影响宿主。之前约 13.78 MB／View 是合成组件分配，不是常驻内存增长或 Windows CPU 证据。内层 Agent 请求的鼠标／alt-screen／控制序列经 parser 和 Go 重绘后，不能假定原样作用于外层宿主；核对的是 **renderer 实际输出流**。

## 下一次 Windows 的区分顺序（未执行）

先固定用户实际 exe、宿主／外层 ConPTY／内层 bundle 的路径、哈希、PID／创建时间及同一 Session／Run。仅用新建隔离会话和合成标记，抓取栈与计数，避免原项目／Agent 文本进入日志。先确认 scrollbar 的模式／可滚范围；有效时同时记录**回调到达、viewport 状态改变、像素变化**三段。没有可滚历史时，另用同窗口独立 chrome 的按压／菜单反馈检查 UI 线程，不能以滚不动给延迟计时；只看拖动视频无法分出这些情况。

| 优先级／候选 | 成立时应见到的证据 | 单变量区分／反证 |
| --- | --- | --- |
| P0：应用整屏 View 积压（已本地证实） | Go 在 View／ANSI／GC，Reader→Update 队列年龄增加；普通 stdout 写很快 | 同尺寸／样式保持，停止移动或在诊断构建合并无效移动；若仅应用响应恢复而宿主仍慢，另有宿主问题。不能据此关闭整体现象 |
| P0：输出背压与宿主状态锁 | 应用 stdout Write 长尾及 renderer mutex 等待；外层输出线程解析／持锁或等待；WT UI 线程等同一 terminal lock | 保持进程、窗口、鼠标模式不变，仅冻结合成输出变化；比较相同字节率、不同 SGR／控制序列复杂度。两者影响不同则查解析／样式；全局资源另看 CPU 调度 |
| P0：输入管道背压堵住 WT UI | WT UI 栈为 PointerMoved／WriteInput／GetOverlappedResult；Go Reader 排空率下降，外层输入写 pending | 保持输出负载，先停移动、再用已知原始事件探针及时读输入做对照；只有 UI 栈和等待区间匹配才能归因，不向原 pane 注入控制信号或多发输入 |
| P1：宿主绘制／GPU／系统调度 | viewport 和应用值已及时变，像素晚；Present／DWM／调度栈长尾，或同窗口 chrome 也迟缓 | 在隔离配置中逐一切换单个渲染选项／窗口尺寸；相邻同配置空闲 shell 窗口作独立对照。另窗正常不能排除单 content 的锁／管道 |
| P1：内层 psmux／Agent 回显 | pane 投递或回显慢，应用本地表单与宿主控件时间正常 | 只把内层 Agent 换成同模式合成 CLI；若两类输入框／宿主仍慢，就不以 Agent 单独处理慢解释全部症状 |

应用表单再分“请求打开到出现”和“已出现后逐字输入”：其正常导航会排空已接受输入、断开 view。记录最后一次旧连接回调、实际活动连接数及帧计数，确认是否仍存在全局 tick／无效移动／输出写入。保留身份、排空和旧代次屏障；不为试验移除安全保护。

各候选至少做空闲 shell、合成 CLI 空闲、持续／突发输出；复用原报告尺寸／历史／采样方案，同时测 **应用写出字节率与外层 ConPTY 输出字节率**，不要拿 rows_v2 JSON 大小当宿主输出量。输出变少不一定等于 View 成本变小：相同画面也可能反复构建、最终 diff 为零。栈采样和耗时区间需对齐同一单调时钟／同步标记；不能把聚合 block profile 的正常空闲当等待根因。

## 本轮收口

当前能确认：旧版和 main 共有的应用排队／整屏构建缺陷；慢写出阻塞应用反馈的实际锁路径；宿主 scrollbar 的独立入口，以及与输出处理／输入 UI 写入相交的具体条件。**共同现场根因仍未闭合，不能宣称 Windows Terminal、ConPTY 或 Agent 已被证实有错。** 最优先是同一迟缓区间同步取得 Go 写出／主循环与 WT UI／输出／渲染线程证据，再决定修复边界。

本轮没有接受新架构／实现方案，不新增 ADR；原有 ADR 输入身份、有界队列和资源限制保持。STAB-014 跟踪实际根因、修复 A/B 与原生验收；不提升 Feature Ledger、目录执行或发布状态。
