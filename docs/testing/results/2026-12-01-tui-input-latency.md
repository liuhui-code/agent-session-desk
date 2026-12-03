# TUI 输入反馈延迟：Alpha 3 与 main 的本地定位

初测 2026-12-01；2026-12-02 根据用户补充继续核对宿主路径，未重复性能测量。**只诊断：产品源码、依赖、配置、既有提交和发布物不变；没有连接 Windows、操作用户会话或启动真实 Agent。** 本轮在隔离源码快照运行合成输出／输入；文档与证据保存为本地提交，不推送／发布。

## 结论与边界

已经找到并重复执行了一条足以产生秒级迟缓的具体链路：**完整鼠标移动仍逐条派发；即使 Model 没有可见变化，每条消息之后仍构建整屏 View。样式密集时单次 View 达几十毫秒，鼠标流与输出帧争用主循环，后续输入排在它们后面。** 这不是“TUI 必然慢”的结论，也没有证明用户现场一定命中这条链。

同一探针在 Alpha 3／main 都能放大到约 9.3 秒；关闭持续推送后，密集样式画面加鼠标突发仍可达约 4.48 秒。慢样本的主体在“诊断 Reader 已读到输入 → 进入 Update 之前”，Update 本身通常只需微秒到几十微秒，快速输出 sink 没有秒级阻塞。本地应用重命名输入框约 16–20 ms；终端输入依赖下游回显，二者分开计时。用户已明确现场两类输入框都慢，**本地负载尚未复现这一共同症状**，不能用这个负向对照否认现场报告。

Windows 实体操作、真实 Agent 的原生输入／鼠标模式、实际 psmux server 锁竞争与 ConPTY／宿主渲染仍未测。**下列反馈终点是实际 Bubble Tea 输出 Write 返回，属于可见反馈链路的本地边界，不是屏幕像素呈现时间。**

用户补充后的共同迟缓路径、固定微软源码和区分优先级见 [12 月 2 日宿主链路续查](2026-12-02-tui-host-output-latency.md)。宿主滚动条不走 Model，但可与输出解析争锁，或被宿主 UI 线程上的输入写等待间接阻塞；这些条件尚未实机验证。

## 固定版本与方法

- 已知交付对照：Alpha 3 `3835d8427d876b80212a1c5ec4fc931888dba36b`，发布记录见[原报告](2026-11-29-alpha3-public-release.md)。离线机器的实际 exe／启动参数没有重取，不断言它现在仍是该哈希。
- main：`0f2d06baeb981507a79ac708e3b5f47f7a29b374`。Session 删除、BTab、流修复、键盘路由和 Markdown 修复完整保留。
- 两份 Git 归档的所有原始文件均逐字节不变，仅在临时 internal/ui 加八份诊断测试。见[快照完整性](2026-12-01-tui-input-latency-evidence/snapshot-integrity.json)、[25 条关键源码对照](2026-12-01-tui-input-latency-evidence/source-comparison.json)。
- Go 1.27.4 darwin/amd64，macOS 26.6.2，默认运行时调度／GC；Rust 1.95.0 release。本机系统查询物理 CPU 信息被沙箱拒绝，未补造硬件型号。不是 Windows 测量。
- Bubble Tea **2.1.2**、Ultraviolet `6b8d4baf91b4` 均来自原 go.mod／go.sum。Context7 返回 beta.6 的概览，因此准确行为以本机固定模块源码为准，没有据索引升级依赖。psmux 是 Alpha 3 随包固定源码归档 SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，不是任意 master。

主反馈探针使用真实 **os.Pipe 输入 → 原解码器 → Tea Program → 原 Model／View／renderer → 计时 sink**，终端侧是实际 OpenPSMux／net.Pipe 与合成控制端。没有加入 sleep 来制造普通慢样本；只有 `slow-sink-controlled` 明确注入 100 ms 作为灵敏度对照。程序输入以唯一、可见 Unicode 字符关联各阶段，拖选／滚轮用真实 SGR 序列及合成 backend 的对应状态帧确认。文件、终端身份和画面全部为 fixture。

“合成 Agent”在这里是**输出帧／模式负载**，不是已经在 Windows 会话中启动了某个 CLI。另有一组同连接六阶段控制：shell 空闲 → 同画面 Agent 空闲 → 样式空闲 → 连续／突发输出 → shell 返回，固定同一 logical Session／Run／generation 与连接。它控制了连接重建变量，不能代替真实子进程生命周期测试。

## 输入、反馈与排队位置

```text
注入原始输入 → Reader 返回 → 解码／同步派发等待 → Filter → Model.Update
                                                        ↓
终端：原 FIFO → socket 写入 → 合成后端收到 → 状态／回显帧 → readScreen → Frame Update
应用表单：textinput 本地 Value 更新 ──────────────────────────────┐
                                                              ↓
                         Model.View → renderer 提交／节拍／diff → sink.Write 返回
```

记录 `input_to_read`、`read_to_filter`、`filter_to_update`、`update`、`input_to_peer`、`input_to_eligible_view`、`input_to_sink`。`read_to_filter` **包含解码和同步通道派发等待，不冒充纯解码时间**；后端收到至 eligible View 包含合成处理、JSON／传输、取帧和 View，不冒充纯 Agent 时间。另测完整 SGR 的解码组件、实际适配器 wire→Next、Model 成本与固定解析库，帮助区分它们。

窗口依次为 120×32、160×50、240×70，对应 pane 93×31、125×49、191×69。`runs_requested=8` 经生成器整除实际通常是 **9 runs／行**；逐格样式实际为 pane 列数，原始记录保留请求值，规范汇总已给出实际值。终端输入后最后一行改为回显行。Go UI 不持有 2000 行历史；合成 peer 只模拟滚动状态，历史算法由独立 Rust 组件测量。

每个反馈条件 **30 次**。分位数采用原探针排序后 floor((n−1)×q) 的经验序位，保留最大值；不同估计器的小样本分位会不同。鼠标突发条件只在第 0／10／20 次暴露负载：3 次突发、27 次普通探针，全部分布和暴露子集分别保存，不能把 p50 当作突发延迟。下表 p95／max 为全部 30 次的描述性统计；n=30、突发 n=3 不支持稳定的生产 p99 推断。纯 Model 每条件 120 次，适配器每有效帧形状 60 次，完整 SGR 每种 1000 次，Rust 每形状每操作 30 次。

## 反馈结果（毫秒）

| 条件 | main p50／p95／max | Alpha 3 p50／p95／max |
| --- | --- | --- |
| 120×32 shell 空闲 | 16.56／18.50／18.94 | 16.48／17.86／18.06 |
| 120×32 同画面合成 Agent 空闲 | 16.45／18.55／18.67 | 16.67／18.49／19.76 |
| 160×50 样式空闲 | 16.26／18.56／19.27 | 16.58／17.06／17.21 |
| 160×50 约 9 runs／行，60 fps 请求推送 | 18.28／33.51／33.87 | 16.68／17.73／18.30 |
| 160×50 逐格样式，60 fps 请求推送 | 83.15／85.43／117.03 | 83.69／99.90／100.69 |
| 240×70 约 9 runs／行 + 160 个移动突发 | 33.54／1398.23／1463.89 | 33.34／1398.31／1466.69 |
| 240×70 逐格样式，**无持续推送** + 160 移动突发 | 97.99／4335.53／4481.77 | 95.81／4316.76／4480.96 |
| 240×70 逐格样式，60 fps + 160 移动突发 | 166.65／9082.22／9288.96 | 151.12／9000.15／9307.95 |
| 同上，移动按约 8 ms 间隔注入，末尾按键 | 167.36／7640.72／7896.07 | 166.39／7733.76／8509.13 |
| 应用重命名输入框（从 Agent 负载进入后） | 16.51／18.23／18.53 | 16.48／18.36／19.16 |

表格从各 family 的原始 summary 生成，避免同名 shell-idle 的独立 Program／同连接阶段互相覆盖。最终精确值以[原始分布及分阶段汇总](2026-12-01-tui-input-latency-evidence/analysis.json)为准；表内只作两位小数舍入。小条件首次／复测存在亚毫秒到几毫秒漂移，不能从单次顺序认定 main 回归；重条件的秒级放大在两版都成立。

main 最慢一次 9288.96 ms：Reader 读到输入仅 0.056 ms，Reader→Filter **9176.84 ms**，Filter→Update 约 0.001 ms，Update 约 0.014 ms，eligible View 在 9280.08 ms，sink 在 9288.96 ms 返回。解码组件的完整 SGR p95 约 0.0001 ms，不能解释这个差距。按 8 ms 注入的三个移动段实际耗时约 1.41 秒，**表内按键延迟从这段结束、写入按键时重新计时**，没有把注入时长算作后续按键排队。

另一个**同连接、160×50、无鼠标积压**的六阶段控制中，main 的 shell 空闲／同画面合成 Agent 空闲／样式空闲／连续输出／32 帧请求突发／返回 shell 的反馈 p95 依次为 **18.34／18.88／18.90／19.85／34.48／19.18 ms**，各 30 次；返回 shell 有 91.43 ms 最大离群值，未删去。Alpha 3 对应 p95 为 **18.56／18.25／18.92／19.80／34.01／18.15 ms**。同逻辑身份／连接没有单凭“Agent 阶段”出现秒级；这只是帧 fixture 控制，不证明真实 Agent 启动／退出无影响。

### 拖选、滚轮与输入框分开

| 路径 | main p50／p95／max | 解释 |
| --- | --- | --- |
| shell 历史复制选择 | 17.59／19.44／24.07 | 30 次重选；初始已在复制模式 |
| 160×50 样式推送下复制选择 | 24.49／31.61／32.93 | 30 次，合成选择状态经过真实 Go 适配器 |
| 240×70 逐格复制选择 + 80 移动突发 | 206.79／7270.62／7828.25 | 3 次突发；Reader→Filter max 7607.91 ms |
| shell 普通 wheel | 16.45／18.28／19.01 | wheel 经原 FIFO，不按上下键模拟 |
| 160×50 样式推送下 wheel | 16.57／20.01／32.30 | 此条件没有复现秒级 wheel 延迟 |
| 应用重命名文本输入 | 约 16–20 | 值在本地更新；导航排空后连接已按产品规则断开 |
| 显式慢 sink 100 ms | 116.66／118.52／119.66 | 灵敏度对照，不是现场原因证据 |

live-drag 场景的**首次**由实时画面进入复制模式只有 n=1，后续 29 次是复制模式重选；不能把这组 30 次称为 30 次冷进入。分拆值在 analysis.json。合成复制 peer 仍可推送变化画面，不等于固定 psmux 默认冻结／自动刷新的全部语义。

**用户已确认滚动条是 Windows Terminal 窗口最右侧的宿主控件。** 当前 Go 工作区没有专用 scrollbar thumb；本轮 wheel 数据不代表该宿主滚动条。其 ValueChanged 在宿主内处理，不进入应用 Model.Update；必须另查下文的共享状态锁、输出压力和 UI 线程输入写入。Agent 开鼠标报告时，普通拖动会走程序鼠标；本轮未运行那个真实 Agent，不能把复制选择数据当作其内部控件延迟。

## 可归因的源码与栈

1. 固定 [Ultraviolet terminal_reader.go:139](https://github.com/charmbracelet/ultraviolet/blob/6b8d4baf91b4/terminal_reader.go#L139) 从读缓冲逐事件发送；Bubble Tea [tea.go:628/783/910/926](https://github.com/charmbracelet/bubbletea/blob/v2.1.2/tea.go#L910) 使用同步 msgs 派发，Update 后调用 `render(model)`，**其中先执行 Model.View**。默认约 60 fps 限制的是 flush，**单改 WithFPS 不限制每消息 View 的构建次数**。
2. [home_view_frame.go:116](../../../internal/ui/home_view_frame.go#L116) 请求 AllMotion；[workspace.go:269](../../../internal/ui/workspace.go#L269) 将 movement 路由到手势／分隔条。普通内容区域的无效移动仍返回给框架，再进入 View。[workspace_program_hover.go:40](../../../internal/ui/workspace_program_hover.go#L40) 已合并的是**下游 hover 写入**，不是宿主事件派发与 View；[workspace_copy_pointer.go:90](../../../internal/ui/workspace_copy_pointer.go#L90)／program pointer 对按住拖动仍逐条处理。
3. [workspace_view.go:34](../../../internal/ui/workspace_view.go#L34)、[terminal/render.go:25](../../../internal/terminal/render.go#L25)、[copy_render.go:63](../../../internal/terminal/copy_render.go#L63)、[home_view_frame.go:213](../../../internal/ui/home_view_frame.go#L213) 反复生成 SGR、截断／量宽和组合完整画面。纯 Model 的逐格 191×69 View p50 约 25.35 ms，单次 Update+View 分配约 **13.78 MB**；普通 93×31 约 0.87 ms／122 KB。它们是组件成本，**不是用户反馈或常驻 RSS**。鼠标突发时这些成本在同步事件路径累积。
4. main CPU profile 中 `Program.eventLoop → Program.render → Model.View → renderWorkspace` 累计约 37.9 CPU 秒；整组墙钟 83.1 秒、总 CPU 样本 141.2 秒，包含合成 peer 和运行时，不能把百分比全算作产品。采到 ANSI／Lip Gloss 与 GC／调度成本。block profile 中读流、Next、WaitGroup 的长时间等待有大量正常空闲，**不是死锁证据**。见[CPU](2026-12-01-tui-input-latency-evidence/main/cpu-cumulative.txt)、[阻塞](2026-12-01-tui-input-latency-evidence/main/block-top.txt)和[互斥](2026-12-01-tui-input-latency-evidence/main/mutex-top.txt)原始摘要及 pprof。
5. 固定 [cursed_renderer.go:302/660](https://github.com/charmbracelet/bubbletea/blob/v2.1.2/cursed_renderer.go#L302) 的 flush 与 render 共用 mutex；flush 在锁内做渲染／输出写入。因此真实慢宿主也能让主循环等待。本轮普通慢样本 sink.Write 最大只约微秒量级，**秒级复现不需要慢宿主**；100 ms sink 对照只证明这条附加传播路径成立。

## 后端、帧与共享连接

- [workspace_input.go:33/79](../../../internal/ui/workspace_input.go#L33) 非阻塞进入容量 64 的原 pane FIFO，独立 writer goroutine 调用终端方法。[terminal/input.go:35](../../../internal/terminal/input.go#L35) 用写锁串行、3 秒 write deadline；成功只表示 TCP 写入，不等下游消费。[psmux.go:129](../../../internal/terminal/psmux.go#L129) 独立读循环，最新解码屏幕只留一份；**不是 Update 同步等取屏／滚动 RPC**。
- 每个 wheel／pointer／copy-drag 都在同一命令连接加 `dump-state`，见 [input.go:106](../../../internal/terminal/input.go#L106)、[pointer.go:17](../../../internal/terminal/pointer.go#L17)、[direct_drag.go:15](../../../internal/terminal/direct_drag.go#L15)。真实 server 请求仍在共享主循环处理；帧、响应和输入可以竞争，不能因 Go 分 goroutine 就排除它。
- 固定 psmux `src/server/mod.rs:2984` 在 batch 内把输入排在 dump 前；`:3710` 同步复制快照，`:3754` 走 **dump_layout_json_fast**。`src/types.rs:4324/4391` 的 push slot 只保留最新帧，锁外写 socket；`src/server/connection.rs:1349/1359` 的 writer 也服务响应队列，单响应等待上限 5 秒。源码注释不是本轮性能结果；本轮没有执行这个 Windows server，不认定现场发生了 5 秒等待。
- `src/types.rs:428` 的复制 snapshot 在进入时创建，已有 live_term 则跳过；不是每次普通拖动都 clone 全历史。`copy_mode.rs:1310` 的全历史遍历用于搜索等路径。固定 parser 的 2000 行组件：snapshot p95 ≤0.065 ms、set_scrollback 约 0.0001 ms 内、rows serializer+JSON p95 ≤0.49 ms；适配的历史遍历循环 p95 3.36–6.21 ms。5000 行遍历 p95 8.45–15.31 ms。**原 parser／public serializer 实际执行；历史 loop 为适配调用，不是整个 server／fast serializer 的执行时间**。
- 实际 Go 适配器、60 次／形状：125×49 约 9 runs／行的 rows_v2-only 帧 34,436 B，wire→Next p95 0.52 ms；带 legacy copy content 的同形状帧 1,106,420 B，p95 3.78 ms。125×49 逐格 + legacy 为 1,458,458 B，p95 7.67 ms。191×69 逐格 rows_v2-only 为 831,721 B，p95 9.48 ms、约 3.19 MB 分配／帧。首组有约 29.74 ms 调度／分配离群值，未删掉。
- `layout.rs:1084/1208` 复制模式仍生成 legacy `content`，Go 忽略其内容却仍扫描其 JSON。合成合法字段形状在 191×69 可到 2.36–3.14 MB，超过 Go 客户端原有 2 MiB 限制（2026-12-03 固定原生 Rust client 复核无该上限，原“双方”表述更正；见[续查](2026-12-03-idle-terminal-stream.md)），记录为 **above_frame_limit，未当正常帧计时**。这会走异常拒绝，不是本轮秒级反馈根因；实际 Windows 字节需取证，不建议先放宽安全上限。

应用表单另看 [workspace_navigation.go:9](../../../internal/ui/workspace_navigation.go#L9)：导航等待已接受输入排空，随后断开 view，再打开表单；[session_rename.go:110](../../../internal/ui/session_rename.go#L110) 的字符值本地更新。后端写阻塞时，**打开表单的等待**与**已经打开后的打字迟缓**是两种条件。本轮后者没有复现秒级，不应删除排空屏障或加入伪终端本地回显掩盖问题。

## 发布版差异与修复顺序（建议，未实施）

Alpha 3 和 main 的鼠标／复制 pointer、hover、wheel、UI workspace 渲染、导航、后端连接和写入基本路径相同。main 的 typed key 分派、流错误分型及受限 Markdown 元数据是实际差异；Markdown 格命中只在 Ctrl 文档点击守卫通过后运行，普通移动／拖选不走该昂贵分支。两版同负载都复现，因此不能把这些未发布修改当作 Alpha 3 现场原因。

1. **P0：先控制无效／过期移动触发的整屏构建。** 让鼠标最新位置与关键 down/up、模式切换、原 Run 身份分开处理；将可见状态更新与昂贵 View 构建解耦，或按 dirty／帧节拍复用有界当前视图。不能只降低 flush FPS，不能丢 down/up、最后释放位置或重放输入。先对本报告的 9 秒／4.5 秒场景做同机 A/B。
2. **P1：减少样式密集 View 的 SGR／量宽／整屏重复组合与分配。** 用单个有界当前屏幕／行缓存或样式编码复用评估；记录缓存字节、失效条件和 GC。不要复制完整历史、增加常驻服务或用无界缓存换响应。
3. **P1／待原生证据：采样真实 psmux 排队、snapshot／fast dump、copy legacy、socket 和 ConPTY。** 当前 60 fps 是请求值，实际 peer／Model 帧数与实际发送率在汇总中，不假称原生吞吐。若这些阶段实机突出，再考虑协商仅发 rows_v2 或去除冗余 dump；保留原身份校验／2 MiB 安全边界，不直接丢弃未验证的旧帧。
4. **P0／待原生证据：并行核对共同迟缓的宿主边界。** 用户已确认两类输入框与宿主滚动条都慢，宿主路径不能降为 P2。先按下节的区分矩阵抓取延迟区间及线程栈；输出／输入背压、宿主状态锁和系统调度分别归因，再决定应用减压或宿主兼容方向。不能直接升级终端、换渲染器或取消输入屏障作为修复。

## 可复测的验收指标（建议值，尚未接受）

固定同一 Session／Run，120×32、160×50、240×70；真实 shell 与合成 CLI 启动／退出、空闲、单格 spinner、约 9 runs／行和逐格上限负载；历史 0／2000，另以 5000 为非默认扩展。60 fps 请求和实测字节率均记录；每条件 3 轮、每轮至少 200 个反馈样本；移动按 125 Hz 连续 2 秒及 160 事件突发分别测试。

- 应用表单从完整解码事件到本地绘制提交：p95 ≤50 ms、p99 ≤100 ms；sink／实体像素另记。
- 原生选区、wheel、Agent 鼠标状态从输入到可见响应：p95 ≤100 ms、p99 ≤200 ms；最大 ≤500 ms，停止负载后最后位置／释放及尾部按键 ≤250 ms 清空积压。若目标 Agent 有额外处理时间，另列，不从前端指标里静默删掉。
- 终端输入分开记录“宿主→pane 写入”“pane／Agent 回显→可见”，不声称 socket 写完即 Agent 接受。禁止串 Run、重复输入、丢失释放、跳过模式／尺寸验证。
- 同时记录 frame rate、原始字节、视图构建次数、丢弃／合并数量、队列年龄与峰值、分配／GC 和常驻内存；保持既有有界输入／帧／快照规则。不得仅用高吞吐或微基准达标关闭此项。

Windows 待验清单：实际 exe 与 psmux／ConPTY 哈希、窗口与历史大小、原始 Agent 输出和鼠标模式、物理输入到 ReadConsoleInput／解码时间、Model／View／flush／宿主呈现、已确认宿主 scrollbar 的独立响应、普通与 Agent 输入框的分别对照、启动／退出后原 shell 连续性。用户已答复：两类输入框均慢，滚动条为 Windows Terminal 最右侧；不再等待这项信息。

本轮不改产品／接受架构决定，不新增 ADR；沿用 ADR-0016／0038／0040 等原输入身份与资源边界。原始日志、失败尝试、重放步骤、依赖来源与校验索引见[证据说明](2026-12-01-tui-input-latency-evidence/REPLAY.md)。没有用这些结果关闭 Windows、真实 Agent、完整输入或资源接受门槛。

12-02 仅复核归档分布／表格、固定源码与文档：不重复 12-01 的测量，不重跑无产品改动的全量 Go 测试。源码 500 行检查和 catalog 结构／派生检查单列为工具校验，不当产品执行证据；具体收据见证据目录的 checks.json。
