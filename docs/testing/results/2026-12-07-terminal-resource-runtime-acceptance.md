# 终端 v2：资源账目、慢消费者和固定 runtime 验收材料

日期 2026-12-07；从 `faf98bb2` 继续 ADR-0097。保留 updater、删除、输入、紧凑帧、行增量与恢复提交。只运行隔离本地夹具，没有连接 Windows、访问日常会话／安装、推送或发布。**完整 ADR-0097 尚未签收，默认 v2 不启用。**

## 本轮实现

`reply_payload.rs`／`reply_cell.rs`：连接描述符和单回复槽在分配前进入同一 32MiB 池；额度不足不派发新的 Main 工作。原 `sent` 已限制每请求一条回复，本轮不声称此前可无限塞入正文；改成固定槽以使布局、生命周期和账目可核对。保留 Empty／Timeout／Disconnected、接收者取消、单次投递、终态首因与完整拒绝记录。交付后的 Reply 仍保留 local pool；其 Charge 因此持有同一描述符租约，直到最后实际 owner 退出。

`transport_worker_memory.rs`／`transport_endpoint_runtime.rs`／`io.rs` 和连接入口：显式 reader 2MiB、watch 256KiB、writer 512KiB；v2 reader 请求栈进入 Socket 账目，两个 scoped worker 先预留并保留到原 join 完成。它们是请求容量，不能当作已提交 RSS 或 kernel socket memory。原生诊断只增加固定 `v2-write-active/completed/max-us`，不含 payload、地址、代理或认证数据。

`prepare_candidate_runtime.py`：固定原源码／模块 manifest 后只改原 AUTH 后的注册和能力白名单两处，能力 16383；保留真实 native／clipboard 实现，无 spy／延迟／bypass，锁文件不变。普通 prepare 不注册 v2，Go 默认 selector 不变。`transportv2runtime` 仅选择独立固定 runtime／updater 身份，不会自动启用 v2；普通／compact 构建拒绝新候选三文件 bundle。实际 Windows 验收入口现在可显式传 `-RuntimeDirectory`，核对完整能力、固定文件和实际加载 DLL／PID／FILETIME，system-ConPTY 另列。

## RED／GREEN 与原失败

[原始证据目录](2026-12-07-terminal-resource-runtime-acceptance-evidence/README.md)保存失败、修正及最终结果；每一类运行保留准确源码／二进制指纹。

- 02→06：连接／回复槽描述符未入池，先失败；补分配前准入与最后 owner 回收。旧测试在 payload 释放后要求全池立即归零，实际还有活的 sender／receiver；改为先销毁这些实际 owner 后核对归零，保留原失败 04。
- 33→35：初版补账还漏了“交付 Reply 比连接活得久”的 local pool 描述符；失败数值 101 对 230，Charge 继承原共享租约后通过。不是通过提前关闭 reader 来掩盖 owner。
- 08／16／40：线程容量原先只配置 stack_size 而不计费；补 stack 准入／析构测试和实际模块验证，未声称覆盖 OS 的全部栈管理开销。
- 17→22→25→63：20 run／row 的初版 TCP 负载全部进入本机 send buffer，未建立阻塞，因此明确失败，不计作慢消费者证据；同样 500×200 改为 100 run／row 后有原 Write 持续未返回，随后五轮并用最终固定无 spy runtime 再五轮。
- 59／65→66／67→68：完整普通测试发现两个消费者在 `DONE` 后取到不同合法画面；加结构诊断定位 row 0，帧数与公开源计数都未饥饿。原探针在子进程退出／shell 提示符继续变化时就比较“最终”画面。现由受控子进程等待输入，两个消费者比较后才释放，并验证原 shell PID 变量；原帧数／计数／80% 收益门槛未降低。十轮通过，另补真实 PTY 回归证明结束标记并非终端 revision／freeze。原失败不标作产品损坏或 Windows 现场结论。
- 53→54／58／72：验收 tag 原先仍暴露旧 runtime 合同；补独立摘要后，候选 tag 接受准确三文件、普通构建拒绝，组合 tag 也保持唯一 profile。
- 74／77→79／80→81／85：Darwin `ps -M` 忽略 `-o` 并省略续行 USER／TT。先保留两次失败和全部正常清理，再用自有进程确认固定列、补 parser RED／GREEN；`-c` 只保留程序名，TCP 用 `lsof -Fft` 仅取 PID／FD／类型，拒绝缺测或越界 PID，不能把缺测填零。

## 同条件真实 TCP／资源测量

以下取最终 63：同一冻结无 spy runtime，500×200、每行 100 个样式 run，共 20,000 run。停读者使用真实 loopback TCP 和 1KiB 请求接收缓冲，不读 bound／首屏；结构计数确认原 socket Write 持续至少 100ms 未返回，再在同一 native backend／同一 pane 的另一 binding 完成每轮 1,000 次 `:\r`。五轮均通过，关闭慢连接后原 shell 仍可输入，Go owner 归零。

| 原生输入到 written receipt，五轮范围 | 微秒 |
| --- | ---: |
| p50 | 144–169 |
| p95 | 164–491 |
| p99 | 200–557 |
| 各轮最大值 | 531–1,102 |

这是同 pane 快慢 client，**不是**任意同后端 split pane、Model.Update、Agent 接受或 Windows 显示延迟。写计数覆盖原调用持续期，不能把有界结果回执当 OS／Agent 已处理。

资源另从已经启动的五个普通 shell、**零 view** 开始，五轮；每个 Session 有自己的产品专用 backend。先开五个 120×32 view，再把其中一个改为相同 500×200 密集压力，最后关闭 view 并验证原 shell 可继续输入。

| 五轮结构采样 | 五个普通 view | 一个密集 view（其余四个普通） | 全部关闭，shell 留存 |
| --- | ---: | ---: | ---: |
| backend RSS 相对零 view 的增量 B | 2,822,144–3,129,344 | 13,754,368–14,598,144 | 13,570,048–14,422,016 |
| Go GC 后 live heap B | 655,144–692,496 | 815,320–850,272 | 635,840–671,544 |
| Go 已计费 B | 340,065 | 463,368–464,370 | 0 |
| native 已计费总和 B | 17,428,320 | 17,537,207–17,537,209 | 773 |
| Go goroutine | 18 | 18 | 3（原基线） |

所有单 backend high 均不超过 32MiB。native 总和含多个后端的请求栈容量，所以可以高于采样 RSS 增量；关闭时 773B 还包括结构查询当时自身及原 writer／scope 的保留项，不称整个后台进程归零。密集画面扩展原 VT／history 和 allocator，RSS 没立即回落；不能把归还 lease 解释成 OS 已回收内存，也没有把 Go heap 当 Go RSS。

85 另实际观察五个原生 backend：线程总数 25→40→25；TCP FD 5→20→5，三次采样均相同、五个原 Session 清理 exit 0，无 forced helper cleanup。一个连接有多个 socket handle，20 FD 不是 20 条连接。它证明本机固定 worker／handle 回收，不证明 Windows thread／OpenConsole 进程图或 kernel buffer 字节上限。

## 本地表单、慢宿主与 Main 边界

29：真实 ASD 创建表单＋固定 Bubble Tea 2.1.2 Program／原输出观察器，191×69，每组五轮×1,000 次输入，额外断言 1,000 字符不丢不重。普通 sink 输入→Update p95 5.115–6.745ms、p99 5.607–7.749ms、max 16.673–29.805ms，符合原正常 sink 门槛。100ms 慢 sink 单列：p95 4.684–6.243ms、p99 105.513–106.912ms、max 109.992–120.074ms；它的物理吞吐不能混入正常门槛。

源码核对：[Bubble Tea v2.1.2 `cursed_renderer.go`](https://github.com/charmbracelet/bubbletea/blob/v2.1.2/cursed_renderer.go#L302) 的 flush 持 mutex，最终写出仍在锁内；`render` 也取同一把锁。[`tea.go` 的 Update 后 render](https://github.com/charmbracelet/bubbletea/blob/v2.1.2/tea.go#L910)因此会受慢 Write 牵连。Context7 本轮索引只返回 beta.6 通用页，不作为 2.1.2 的实现依据；依据是 go.sum 验证过的实际 2.1.2 源文件。没有引入无界 stdout 队列、提前完成 OSC52 receipt 或丢弃不可重放字节。

113／114 另对产品现有的五 Session／五 backend 拓扑执行普通及 race 各五轮：在一个原 native Write 入口暂停公开单字节 Z 1,500ms，原 write／flush 保留，检查进入／结束结构标记。其余四个 Session 同时各写 1,000 次（每套共 20,000），普通输入→written p50 256–289µs、p95 340–374µs、p99 402–465µs、各组最大 616–1,159µs；四组在约 270–295ms 完成时，原 native 调用仍未退出。之后 Z 只收一次、五个原 shell PID 变量及继续输入均验证。116 以正常无延迟 runtime 作负控，因原调用停顿未建立而明确失败；不把未建立压力的运行计入通过。此为真实 AUTH／Main／原 native owner 加受控延迟，不是阻塞的 Windows API／控制台全局锁；也不是任意 split pane 的证明。

这仍不是同时渲染密集 Agent 画面／鼠标突发的所有组合，也不是屏幕已显示。`transport_viewport.rs` 仍同步走原 native resize；`transport_endpoint_rpc.rs` 仍在 Main 做 capture／编码；`transport_native_scope.rs`／`transport_capture.rs` 仍以准确 active pane 为边界。任意 off-focus 原生 pane 不能凭相同数字重定向。**完整慢原生／Main 工作及宿主公平性尚不能签收，不能只把这些写成 Windows 待验。**

## 固定 runtime、历史客户端、升级／回退

固定 Windows psmux 10,159,616B，SHA256 `bf105f049f28cce146ff755e3289ab3eec01ef89956c99fc47e94071679f162b`；ConPTY DLL `e971856f89748dc3b458125e9afdd79b5e9574a7c937676116d3cbbd3b71f492`、OpenConsole `b17e48b07ef153b420f0a6e178bacd31fb4c3390e21ae746586213fc0719a775`。真实 native API／剪贴板实现保留，MSVC release 交叉构建，不是 Windows 执行。

对应 macOS 固定候选 SHA256 `5029f0c4aa2b938b1ea510e8f7c44bd74e121a238d7a33ee04974ddefe8de433`。Alpha 5 对照来自准确 tag `9e4db4f5e848ca17a07573f74b14662ac842d20d` 的 Go 源码，附加一个只用历史 `OpenPSMux` 的 stdin 私有管道探针；不是用当前客户端选择旧 feature 来冒充历史 binary。旧 native 来自原摘要固定源，其 Windows 资产没有在 macOS 执行。

57 实际完成旧／新 Go ×旧源码／新候选 runtime 四组合的普通 shell 路径；新候选内另有 v2 binding 与两个旧协议客户端共存，原 pane／shell 保留。小视图正常互通不改变旧 legacy 2MiB／大复制帧限制，未宣称旧客户端获得 v2 功能。

56 用准确三文件 PE／DLL 字节验证同 profile 模拟安装的 Stage→Apply→保留新 metadata 的 Rollback，runtime 字节不变；Probe／Check／Backup／offline predicate 是明确替身，不能称 Windows 原生事务。legacy／compact／v2 六个跨 runtime 方向均在安装变更前拒绝，失败不留 pending、不覆盖旧程序／数据。

本地 `build/transport-v2-acceptance` 是验收材料：固定三文件、manifest、完整候选源 ZIP 和通知，不是已通过原生门禁的便携发布包。候选源 224 文件，原依赖锁不变；四个 Go Windows 目标及 tagged backend 测试可执行文件已交叉构建。当前 build-info 如实标记 dirty，不能代替 clean/native update contract。现有正式 packager 的原生合同、完整模块许可、Windows 资源和完整 ZIP 验证不绕过；不覆盖运行中的旧 runtime，不支持 U/R 跨 profile。

## 完整检查与剩余门禁

68 中间完整普通／race 各 3,168 项（含子项）通过、1,368 顶层通过、23 个有测试包，无失败；各 9 skip 中两项为 Windows 条件，其余为显式资源／长测／实际三文件材料门禁，分别按上述独立日志执行；原 1/5 资源探针已有前轮证据，不把它当本轮又执行。993 份 Go／module 输入、35 个原生角色前后摘要一致；vet、go mod verify 成功。Rust 实际 owned 模块 96 个内存合同、46 个 codec/view/control、112 个 native queue／受控 sink／一个 Unix PTY 合同通过；有明确 event/RPC 布局替身的监督／首因／wake 探针另列，不等于完整 native 类型布局。工具／catalog 检查只保留其实际范围，339 设计用例状态不变。

115 最终包含跨 Session 探针的完整普通／race 各 **3,174 项（含子项）、1,369 顶层通过**，无失败；各 9 skip 的范围及独立执行如上。普通 294.276s、race 306.769s、vet 0.868s、go mod verify 1.848s；**994 份 Go／module 与 36 个 native 角色前后摘要不变**，没有把旧全量结果冒充最终源码。117／118 每文件大小和 catalog 检查通过，119 准备器／parser 六项通过。120～122 从固定归档在新目录重建：224 份正常源、224 份无 spy 候选源及 1,633 份恢复测试源分别与被测源逐字摘要相同，两个 Windows module 空目录同时存在。

69 最终无 spy runtime 的连续输出长测实际 1,800.34s：184,514 份完整接管画面、184,513 delta，逻辑 JSON 累计 187,980,947B，无 resync／ignored；31 次分钟级采样均有 RSS，native RSS 最大／末次 16,240,640B。原 shell 仍可输入，Close 后 Go owner 为 0。Go GC live 666,104→760,224B、goroutine 恒 5；native quote 3,594,552→3,606,618B、高水位 3,902,471B。Go 累计分配 31,155,634,792B，仍有全画面重组分配，不能称零分配／CPU 已优化。公开源最后计数 147,818，约 82.1Hz，不能把名义 100Hz 写成已达到；采样不会覆盖所有瞬时峰值。它是 core 更新循环，不是完整 TUI／Windows 8h 长测。

## 固定上游测试输入恢复与真实失败

从 [psmux 官方 commit 20aa1d7254ee93f64dafa059ef89341d9767470a](https://github.com/psmux/psmux/tree/20aa1d7254ee93f64dafa059ef89341d9767470a) 恢复被发布 ZIP 省略的 tests-rs／测试 fixture。官方 tar SHA256 `1eec5930cf878ee543488400c4038becded815cee3f7c63b47528b34b9805844`；发布 ZIP SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`。原 108 文件中 104 与官方相同，3 份已有产品差异、1 份 ASD 新文件；关系逐一冻结，未用上游 production 覆盖本地。恢复 1,409 测试输入，10 份已存在测试逐字相同；原准备源码 224 文件在恢复阶段不变，锁文件 SHA256 `36d4f0b7c3a141c1baab7b9d1a1810a654d2438a7d084e4ff28a9657a97b6164` 不变。上游 MIT 来源和原 LICENSE 保留；未复制 iTerm2 实现。

`prepare_upstream_tests.py --adapt-for-asd` 显式记录六文件的测试适配：原 cfg(test) StubMasterPty／Child 增加 Unix 必需接口；测试使用真实 CaptureText／Frames／模式注册和 ready 合同；原 Main `?` 数量断言不再成立，改为检查全部实际 `?` 的原分类表、关键入口与无 Result 的真实 handler 签名，另注入未分类 native IO `?` 证明仍拒绝。没有新增 AppState／RPC layout 替身、删除失败用例或调高性能门槛。仅 cfg(test) util 位于 src，完整 source manifest 显式区分恢复前与适配后摘要。

92 原始恢复后的 Main：4,740 pass／96 fail／1 ignored。95 在准确原发布源码上恢复同一测试、仅添加 Unix cfg(test) stub 可编译接口后：4,591 pass／91 fail／1 ignored。全部 91 原失败也在 current，没有 baseline-only。新增五项中四项为上述旧 API／注册／Main 错误形状测试，适配并定向通过；另一项是 4MiB 调试处理 500ms 门槛。旧新各五次配对分别 413.060–557.605ms／411.709–555.383ms，两者都有失败；门槛保留，不拿重跑偶然通过抵消失败。

106 最终适配后完整 Main **4,745 pass／92 fail／1 ignored**，共享原 91 失败集合，新增仅上述计时；**完整 Rust 门禁未通过**。原失败含 Windows 路径／AltGr／WinSock／cmd.exe、warm 默认／环境和 source 断言等，不能一律声称“全是 Windows 原因”或产品无缺陷。结构记录保留测试名／panic 位置、完整私有日志摘要；不归档可能打印主机默认值的断言正文。

106 VT lib 68 项通过；123／124 继续编译并执行全部 12 个 unit／integration target，共 198 项通过（含既有 ASD revision 回归），覆盖 Unicode／emoji、宽字符缩放、alternate attrs、OSC7／palette、scrollback compaction。PTY 裸执行先因缺 Cargo 正常传入的 CARGO_PKG_AUTHORS 失败；112 按固定 Cargo.toml 的作者字段传入后，三个原测试全部通过，不改断言。99／102 Windows Rust 测试编译先发现 inline module 的 `../` 需要归档未保留的空目录；100→101 恢复器回归后补 src/platform/process_kill、process_info 空目录，103 **真实 Windows 测试目标编译通过，未执行**。不再把“缺失 Rust 测试文件”当不可恢复的外部阻塞。

本轮仅恢复固定源和 dev 测试输入／锁定依赖；生产与候选依赖版本均未升级。中途临时缓存被系统清理后重新取得同摘要 ZIP 与原 Go modules；原失败／缓存及指纹校验日志保留。

Windows 仍未运行：固定 DLL 实际加载、system／bundle 两路径、完整原生包合同和更新回退、Windows Terminal／IME／鼠标／真实 Agent、kernel／子进程资源、8h 普通 shell 闲置。同步 Main resize／编码、off-focus pane 与旧 overlay／CONTROL 等完整计费仍须按其具体代码边界实施或验收，不能把所有本地缺口归因于平台离线。默认启用门槛保持。


## 交付裁决与未关闭项

本轮交付的是资源闭合和固定验收材料切片，**不是 ADR-0097 全部完成**；没有越过原 A→B→C→D 门禁。新旧正常协议／显式 v2 共存、单回复槽准入／退休、同 pane 真 TCP 背压、产品五 Session 的慢原生调用隔离及跨 profile 安装拒绝有本地证据；以下条件仍须分别闭合：

| 项目 | 具体边界／完成条件 |
| --- | --- |
| 完整 A2／32MiB 账目 | 已计费 reply／共享文本／typed snapshot／组合 envelope／v2 控制与事件／请求栈；原 `candidate.patch` 对应 `server/mod.rs` 的 windows/tree/bindings cache、overlay 展开及旧 CONTROL 仍有未闭合账目。不得只用 lease high≤32MiB 代表全部用户态／OS 内存。是仍需实现的本地边界，不归成 Windows 离线。 |
| Main／原生调用公平性 | `transport_endpoint_rpc.rs::handle` 同步 capture／编码，`transport_viewport.rs::apply` 同步原 resize；`transport_native_scope` 拒绝 off-focus pane。现有真实单 pane／五 Session 测量只证明其组合；全局 console 锁、不能取消的 Windows API 与任意 split pane 不由受控 callback 推论。原调用未退出前继续持有额度，不补发／杀 shell。 |
| 慢宿主与实际反馈 | pinned renderer 同一锁覆盖 flush／render，100ms sink 实测如上；不可重放 host 字节和 OSC52 不得用无界异步队列绕开。密集 Agent／鼠标共同负载及 Windows Terminal 右滚动条的实体反馈仍需测量；宿主滚动条不经 Model.Update。 |
| 恢复的 Rust 门禁 | 缺测试输入已解决；完整套件 92 失败的真实清单／原发布对照已保存。91 项不能在没有逐条原因或 Windows 执行时自动豁免，原 500ms 调试门槛不降。Windows 测试目标只交叉编译通过。 |
| Windows 完整包与回退 | 显式全能力、固定三文件及四个 Go 目标已准备；完整 native Probe／Check／Backup/offline、签名／模块实际加载、原生 Stage/Apply/Rollback 数据边界及完整 ZIP 门禁仍须真正 Windows 执行。不生成虚假 update-contract，不让 U/R 跨 runtime profile。 |
| Windows 实体与长时 | bundle/system-ConPTY 分别执行，8h 从启动就不进 Agent 的 shell、Agent 退出回 shell、Ctrl+V/Enter/IME／复制链接与实体反馈，保留同 Session/Run/PID。现有纯闲置 freeze 根因仍未现场复现，不能宣称已修。 |

默认 v2／正常注册及发布状态保持。当前无可用 Windows／PowerShell 执行环境；未为验收连接日常机器或对现有会话做 repair／restart。所有本地成果和失败证据保存，不以交叉构建、替身或单个负控替代完整验收。

本轮实现与首批证据保存为本地 `bf48d5c95fd595155908515aa1218bcfdb2897a7`。随后从该准确干净提交重新以 `transportv2runtime` 交叉构建四个 Go Windows 目标，均核对 build-info 中完整 revision 与 modified=false；asd.exe 27,485,184B，SHA256 `6c8321008e87a8c0fb69f3a61a98af87cd6b23db910675c1426909ae6af1442e`，其余见 clean-go-builds。backend Windows 测试目标也编译成功。994 份 Go／module 指纹与最终完整测试仍相同；先前 dirty 产物及证据未覆盖。材料的 clean-program-bf48 仍不含原生 update contract，不提升 Windows／整包／默认启用门禁。

最后只读审计本轮31个去重后的精确临时映像路径，0匹配；没有读取进程参数或追加终止动作，不是全OS／Windows清理证明。证据目录校验摘要逐项通过。
