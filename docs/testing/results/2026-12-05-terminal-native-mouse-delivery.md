# ADR-0097：原生鼠标作业与完成边界

2026-12-05；父提交`412123aff71589f6b578d8b51ffa866c3323db74`，初始工作树干净。继续完整A～D目标，保留既有updater／删除／copy-state／viewport提交。Windows离线，不访问用户会话、安装、文件或剪贴板，不推送／发布。

## 决定及实际接入

[ADR-0097第4.19节](../../adr/0097-bounded-terminal-transport-and-independent-health.md#419-原生鼠标调用先取得同序完成证据)增加原生前置：原`window_ops::inject_mouse`／`inject_sgr_mouse`在明确mouse delivery范围内，将原已选择的MOUSE_EVENT或SGR→KEY_EVENT作业交给原pane-writer。作用域外保留固定原legacy直接调用；不是把所有日常会话静默切到新路由。

`begin_mouse_delivery`在操作开始前共同预付两份128 B payload、实际Tracked metadata和共享2 KiB工作区。可覆盖原pipe＋record两部分或bridge单一sequence；第二份失败回滚第一份，不让第一路先发生。未使用部分在Main结束释放，已开始调用的Hold／workspace一直跟到原worker调用结束。64项／256 KiB native上限和32 MiB额外池不提高；这些是准入，不是已测RSS。

原helper新增观察入口，保留是否调用、API BOOL及actual written。一条MOUSE_EVENT须报告1条，SGR须报告全部原字节对应的KEY_EVENT数，才是原调用的记录完成证据。API失败、零／部分／过量、未调用均不补发、不续写、不换pipe或猜发release。原legacy只解释BOOL的公开合同保持。严格有序观察入口不使用原全局16ms drag丢弃门槛，避免把已经接管的移动当成功忽略；legacy节流保持。

新job复用原FIFO／tracker／fence、原worker及局部ConsoleWrite失败。原pipe失败仍走共享首因，局部API不确定不毒化其他操作的正常pipe。关闭／ticket丢弃不能取消已开始API；结果只归属原writer／PID，不迁到新pane。API报告接管不是Agent读取、模式恢复或宿主显示证明。

## RED／GREEN与本地证据

- 第一条有限job／完整记录计数测试先因不存在native_mouse模块而编译RED，最小实现后2项GREEN；不把编译RED说成Windows现场复现。
- 原队列／owned Unix PTY合同最终93项通过，包括本轮6项mouse队列行为和2项有限job／记录计数检查。受控native callback验证前序pipe→同次pipe／mouse→后继文本，原fence等待；开始后关闭保留workspace，另一pane普通输入可前进；API不确定不重试且后继正常pipe仍可用；第二份预付失败整次回滚；scope外只调用一次legacy。
- 精确提取原platform helper，仅用惰性Win32替身替换extern声明，最终10项通过（含4项mouse API行为及既有key／job合同）。确认原API请求条数、BOOL与written分别传播，legacy保持BOOL解释，严格观察绕开legacy节流，以及attach失败无记录证据。这不是Windows API实际执行、模式／PID或全局console锁公平性证明。
- 明确负控只把临时副本的完成判定退回legacy BOOL：8 pass／2 fail，0／部分记录被误判的两项失败；原API bodies及冻结产品源不变。正常完整计数版本GREEN，负控不进入native服务或最终全量环境，不是已发布用户故障的复现。
- 初次Windows构建命令误选未安装GNU目标，离线缺winapi目标依赖，在产品编译前失败；保留日志。随后改用已有离线MSVC xwin／固定lock，不下载、改锁或降低检查。

- 首次新版后端定向检查在受限沙箱下创建夹具失败；同轮完整Go出现明确`127.0.0.1`／`::1 bind: operation not permitted`，HTTP测试服务panic、native启动夹具10s超时。保留全部原始输出，未把它归为mouse故障；完整检查在已确认环境错误后停止，退出143，属于incomplete，不伪称完成全量。确认精确runner及其子进程后终止，不按观察超时重启，不操作用户进程。随后只修正测试执行权限、允许自有回环服务，产品源码／门槛不变，再定向及完整复验。

## CLI交接门禁的独立夹具问题

修正沙箱权限后的第一轮完整普通检查2874 pass／2 skip（192.182s），race为2873 pass／1 fail／2 skip（195.897s），仅`TestTerminalHandoffDoesNotWaitForHostWindowLifetime`报自有helper未完成；终端包通过。该轮到失败结束前的857份Go／模块源码不变，原完整日志和准确夹具另存，未把它并入mouse根因。

旧夹具忽略helper写文件错误、不捕获子进程输出，并在产品start／release返回错误时仍先等待5s。三次独立helper直接执行均正常（3.752／1.839／1.841s，含启动和进程退出），原父测试连续三次亦通过。这说明没有复现首次完整race的具体子进程失败；不凭耗时波动认定唯一根因，也不把一次重试通过当结案。

只改测试夹具，以ready→等待显式release→done建立实际生命周期因果，捕获最多8KiB诊断并检查所有文件／启动错误。返回仍须<500ms，父级总预算仍从启动前起算5s，两个阶段共用同一deadline；没有扩成两份5s。旧800ms计时helper在新因果协议下先RED，完成协议后race定向连续5次GREEN。变化清单仅`internal/cli/terminal_handoff_test.go`，产品交接函数及Rust源均未改；新Windows CLI test仅交叉编译。首次具体原因仍为证据缺口，新夹具用于防止再把它混称产品等待宿主窗口。

## 全量、构建与归档

最终普通检查2874 pass／2 skip（186.659s），race为2874 pass／2 skip（198.270s）；`go vet ./...`（1.407s）与`go mod verify`（2.311s）通过。23个测试package通过、4个无测试package另列；两项skip为Windows专属Command/PATHEXT，不是原生执行。Go产品源码不改，唯一额外Go修改是上述自有CLI夹具。

本机环境macOS26.6.2（25G83）、Go1.27.4 darwin/amd64、Rust1.95.0。最终检查前后857份Go／模块输入逐一相同，包含仓库历史参考输入，不代表产品文件数。89个自有Rust模块、16套源码及对应16个native产物、最终25项fixture变量逐一核对；旧handshake peer／codec／legacy控制继续沿原固定来源，不将它们冒充本轮native mouse执行。psmux源ZIP SHA256保持`536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，Cargo.lock与依赖未改。

Windows全部为交叉构建，均未执行，没有安装或完整ConPTY bundle验收：

| 产物 | 字节 | SHA256 |
| --- | ---: | --- |
| asd.exe | 27,102,720 | `760c8aec069edd2f14cb190e6860caf94ad73264d5609e9b549a8e9c025d2eb8` |
| cli-windows.test.exe | 28,247,040 | `c2128994f90f02166383518c6022f75069e93faafd5a95ce0e2be7256ec9a5a8` |
| terminal-windows.test.exe | 8,325,632 | `cdeb0bfe503447c584104925b98c3fe9b6d37a8c1e637f08a11c5a8015403faf` |
| ui-windows.test.exe | 26,936,320 | `f80faefd3a1606ce0671e0bbdff454a75bad0feba43d357ce59022a6bb65bfc7` |
| psmux-windows.exe | 9,823,232 | `e049c29a05898c31904b140e2735b0984a708c535855e69e3bf2c7298afb9d8d` |

[原始证据](2026-12-05-terminal-native-mouse-evidence/README.md)含213份原始项／214份摘要索引产物，合计1,772,005 B（不含README／SHA清单）；不归档可执行文件。保存初始缺模块RED、BOOL负控RED、所有最终GREEN、选错GNU目标、沙箱失败及有意停止的incomplete检查、第一次完整race失败、准确旧CLI夹具／诊断及新因果RED／GREEN，没有用最后成功覆盖失败。精确本任务可执行路径审计0匹配，不推断全系统或所有shell清理。

213份原始项解压摘要、214份存储摘要和无可执行payload检查通过；六份相关文档1074个相对链接目标存在。源码500物理行检查、全部自有Rust≤500、catalog `check --generated`与`git diff --check`通过。339目录仍designed/not_run（217 ready／122 needs_decision）；本轮执行证据单列，不提升Windows或完整v2接受状态。实现及证据由本地提交保存，不推送／发布。

## 完整目标仍缺少什么

本轮没有新mouse wire schema、feature公布或UI入口。完整同binding手势身份、release两项／8KiB预留、mode准备、button／modifier全映射、程序wheel、copy释放／yank可靠事件及宿主单次调用仍须接通；不要把这个原生前置当完整鼠标实现。原helper的模式设置／恢复返回值、ensure_vti／foreground同步查询、Windows PID生存期及全局控制台锁仍沿后续门禁。固定源的mouse-record helper可能设置输入模式，其此段并未恢复；sequence helper有自己的恢复分支。此次只观察原WriteConsoleInputW计数，不把两者说成已经完成相同的模式恢复合同，也不在缺实机证据时改原策略。

保留原路由不等于证明Win32与pipe双渠道无重复，也未证明原MOUSE_EVENT的button／modifier符合全部宿主类别；当前作业保存原路由给它的字段，完整策略尚待本轮后续阶段。另pane普通pipe进展不证明两个console API可绕过全局锁并发，不能拿独立pong代替它。

完整Connection／Screen及UI Session/Run／删除代次、yank／host、全池／实际堆RSS、公平调度、自动画面／行delta和Windows整包仍未验收。普通默认shell纯闲置freeze、真实Agent、ConPTY实际记录、宿主滚动条及8小时Windows门禁没有本轮现场结论。生产selector／base关闭，runtime profile保持。
