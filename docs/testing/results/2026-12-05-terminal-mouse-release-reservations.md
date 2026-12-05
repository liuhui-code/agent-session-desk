# ADR-0097：鼠标释放的全链准入前置

2026-12-05；父提交 `3b3d16539d45d08f5ec4f2db434aca95ca1328fd`。保留 updater、删除会话、紧凑帧及既有输入／复制／viewport 成果。不连接 Windows，不操作用户会话、安装或剪贴板，不推送或发布。

## 根因边界与决定

代码审查发现：仅预留协议输入队列两项，不能保证已经接管的真实 release 通过后续阶段；原生 payload、模式查询、完成凭据或普通 Main 的四项准入仍可能先耗尽。这是新鼠标协议启用前的容量缺口，**不是已发布 Windows 纯闲置 timeout／FREE→LINK 的现场根因复现**。

采用 [ADR-0097 §4.20](../../adr/0097-bounded-terminal-transport-and-independent-health.md#420-释放预留必须覆盖后续准入层) 和[手势合同](../../TERMINAL_TRANSPORT_GESTURES.md)：press 前整体取得同一 writer／epoch／scope 的未来 release 资源；取得失败不发 press。真实 release 到达才查询原控制台模式，激活时才取输入 prefix；资源 owner 不替代当前 Client、Session/Run、删除代次及几何授权。没有自动松开、回答或批准。

实际实现增加：

- `Tracker.reserve` 提前持有原 32 完成槽之一，`start` 才捕获前缀；普通 `begin` 复用它。中途完成的其他输入不计入 release。
- `native_mouse_release::Reservation` 整体持有两份原生 payload、共享工作区、一个惰性模式查询、完成凭据和未来协议 buffer／metadata；不足整体回滚，已开始查询的额度跟随实际调用至返回。
- 原普通 Main 准入仍全局共享四项；独立原子计数最多八个不可复制的 release token。它们尚未由真实 RPC release 构造消费，不能声称忙 Main 已经保证进展。
- 固定 4 KiB buffer＋4 KiB metadata 计共同 32 MiB 配额，编译期校验当前 Request／Input／Submission 尺寸；这不是 parser／socket／channel 全部隐式分配或实际 RSS 已闭合的证据。
- 原 PaneInputSink 增加 reserve／query／begin 三步。未闭合的输入 scope 拒绝 query 且不消耗预付 Job；错误 writer／epoch／scope、重复取用、关闭及过期拒绝。已知 tracker／native 首因优先于通用 stale-mode。

原生 API 目前只守全局八项；每 binding 两手势、Go outbox 两项／8 KiB、receiver 使用预付 buffer、专用 Main RPC、完整 mouse schema／模式编码、copy release／yank 可靠事件及 UI 身份仍未接通。没有广播 mouse feature，生产 v2 selector 仍关闭；本轮是完整方案的原生前置。

## RED／GREEN 与饱和测试

初始 receipt.reserve 与新模块/API 不存在分别编译 RED，最小实现后 GREEN。不能把编译失败说成 Windows 用户复现。

随后运行真实原 pane-writer 的负向合同：预付查询最初可插入尚未构造完成的输入 scope，100 pass／1 fail；在移动 Job 前补互斥守卫后通过。关闭 tracker 与模式过期并存时曾返回 Unavailable，101 pass／1 fail；保留原 tracker 首因并优先检查后通过。原始失败与复验都保留。

最终 104 项原队列／owned Unix PTY 合同通过（串行执行，共享全局预算）；既有 10 项精确提取 helper 的惰性 Win32 API 替身检查通过。真实 Windows API、控制台模式、PID 生命周期与全局锁未执行。

饱和测试在同一 writer 上先预留未来 release 的三个 native 项（两 payload＋query），阻塞一个前序 pipe 项，再接管 30 次各两项 pipe／mouse 操作：64 native 项、32 完成凭据占满；另持有全部四个普通 Main token。普通新操作拒绝；预付 query 仍沿原 FIFO 排入，解除前序阻塞后激活预付回执并完成一次 release，结果 queued_items=1，而不是把中途已完成输入算入本次。

此处实际运行了原队列与共享准入计数，**没有运行真实 release Main RPC／Go mouse wire／UI**。补充验证错误 scope／writer、重复取用、全局第九项拒绝、配额中途失败整体归还、关闭 unused 不注入、stale 不自动重查，以及调用开始后 drop 只保留实际在途查询成本直至返回。

## 构建环境与检查

最终普通检查 2874 pass／2 skip（199.569s），race 2874 pass／2 skip（191.199s）；均无失败，23个测试package通过、4个无测试package单列。`go vet ./...`（0.676s）及`go mod verify`（1.907s）通过。两项skip是Windows专属Command／PATHEXT，未原生执行。

macOS26.6.2（25G83）、Go1.27.4 darwin/amd64、Rust1.95.0。本轮不修改Go产品或测试源，最终检查前后857份Go／模块输入逐一相同；91个候选模块、16套源码／产物及25项fixture变量按实际来源逐一核对。fixture的故障／延迟注入单独记录，不冒充正常源；原handshake／codec／legacy控制沿既有固定来源。全部116个自有Rust文件≤500行，生产源码限制、catalog和diff检查通过；8份文档1126个相对链接目标存在。339目录仍designed/not_run（217 ready／122 needs_decision）。固定ZIP摘要 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，Cargo.lock／依赖不变。

Windows仅交叉构建且没有执行，没有完整ConPTY bundle或更新／回退验收：

| 产物 | 字节 | SHA256 |
| --- | ---: | --- |
| cli-windows.test.exe | 28,247,040 | `c2128994f90f02166383518c6022f75069e93faafd5a95ce0e2be7256ec9a5a8` |
| asd.exe | 27,102,720 | `1261d2ec121645d684c3fc71bf81e92e62f5d905273accdab5b0c9a1805f4399` |
| terminal-windows.test.exe | 8,325,632 | `cdeb0bfe503447c584104925b98c3fe9b6d37a8c1e637f08a11c5a8015403faf` |
| ui-windows.test.exe | 26,936,320 | `f80faefd3a1606ce0671e0bbdff454a75bad0feba43d357ce59022a6bb65bfc7` |
| psmux-windows.exe | 9,831,936 | `dc163717993e53f55306268ef56dde6d91adf3badcaaceeb9b6326b161ec81a8` |


[原始证据](2026-12-05-terminal-mouse-release-evidence/README.md)保存各次RED／GREEN、最终104项队列合同（2.20s）、10项API替身、完整Go及构建日志与源／产物摘要；可执行文件不入归档。442份原始项／443份存储摘要项共1,720,926 B，逐项解压／存储摘要及无可执行payload检查通过。原生执行范围和Windows待验分开，本地成果随本轮提交保存，不推送／发布。

构建中自有临时产物耗尽磁盘，native 第六个角色在准备源码时退出 120。保存失败日志与不完整源码结构清单；只删除七个已归档、未被当前环境引用的旧实验 bin 目录（2,694,835,120 B），保留源码、日志、摘要、夹具状态及本轮产物。前五个成功角色逐个核对大小／SHA 后保留，续建其余角色，不把磁盘失败归为产品故障或盲重跑全套。

## 仍待验证

原生预留未闭合完整 A～D；完整鼠标链、可靠 yank／宿主单次副作用、全部 owner 与实际资源、自动画面／delta、完整 Connection／UI 接管以及固定 Windows runtime／ConPTY 更新回退仍有门禁。正常 shell 纯闲置、真实 Agent、Windows Terminal 输入／渲染与最右侧宿主滚动条、八小时 idle 均未本轮实测；不宣称 timeout／freeze 已修复。339 条设计目录保留原执行状态，本轮实际证据单列。
