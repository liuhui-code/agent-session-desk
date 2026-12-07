# ADR-0097：Main 编码隔离与独立控制（2026-12-07）

从 `d1ea165a` 继续，保留 updater、删除会话及既有 transport 提交。不连接 Windows，不操作用户会话，不推送或发布。普通 prepare 不注册 v2，Go 默认开关不变。

## 边界与实现

`transport_endpoint_rpc::handle` 原先在 Main 同步构建完整 JSON／索引／行增量；同一个 backend 的输入请求也须经 Main。现在 Main 捕获、单编码执行器编码、Main 发布重验三段复用原 Box；只移动 CPU 编码，原 parser/copy 捕获和同步 resize 不变。每 backend 一条按需线程、512KiB 请求栈；固定 FIFO 排队＋执行最多四项。先计费，最后连接 reader 原 join 后退休；Main 不 join、不等待编码 baseline 锁。关闭／身份变化／超时不能获得迟到回复权。

参考沿 ADR-0097 固定版本机制独立实现，未复制 iTerm2 GPL 源码，无依赖变更；固定 psmux 源及上游恢复测试输入保持原 MIT 来源。

## RED、被拒候选和修正

- 原 Main 编码注入 900ms（只 seq=2、原编码仍执行）：同 pane 第二 client 的1000次输入直到约1.057s才结束，回归失败。
- 复用 reader／writer 的候选使输入通过，但同连接 pong 等待超过250ms；原 Main 版本同条件约196µs。拒绝该候选，未作为固定 runtime 交付。
- 原 writer 尚在 pong Write 时占全局编码队首的版本，使其他 client 画面等待约912ms，拒绝。
- 初始 shell 算术计数 probe 把 InputWritten 当作 shell 接受：旧路径 cooked echo1000写回执但计数996；同旧版 echo-off和raw-line均1000。保留失败，不把它作为编码修复证据；正式回归改用原 PTY raw reader核对5000字节的1000个唯一片段、顺序与无额外字节。
- 原完整 View 的 Write 已对端可见但函数未返回时，不能开始下一 capture；最初期待成功的探针在旧新两版均因3s producer-timeout失败。检查 `transport_input_runtime::next_dispatch` 确认原 `view_until` fence，改为保护此合同，未放宽期限。
- 回收探针初始期待查询时绝对0，实际开任何v2前与退出后均129B；`server/connection.rs` 在结构查询前已创建 `Allowance`，描述符仍由该查询持有。改为与同夹具开View前基线精确相等；Rust无查询生命周期测试另断言完整池归原值。保留原失败与基线，不用容差吞泄漏。

## 本地执行证据

执行日志和最终摘要在 [terminal-encoder-isolation-evidence/](terminal-encoder-isolation-evidence/)。所有 AUTH/PTY 使用隔离配置、数据目录和公开合成内容。只有结构计数、延迟、测试状态和摘要入库；不保存用户终端正文、凭据或运行数据。

- `83`：同一最终因果断言在旧 Main 版本仍 RED，首输入约908ms后才返回；没有因 race 改断言而丢失负控。
- `84`／`106`：普通与 race 各五轮、各25个顶层执行通过。每轮1000个唯一片段由实际 raw PTY reader核对5000字节和无重复；首条必须早于原900ms暂停结束，并保持原 p95≤50ms／p99≤100ms／max≤250ms。race累计1000次可超过暂停，不等于首条被阻塞；原测试把两者混合的失败保留在`80`，未降低逐条延迟门槛。同连接pong受原250ms回归限制，另一client原pong Write返回暂停时本client完整View+ACK必须先完成。最后连接关闭期间Main仍推进；两次原join后额度精确回到129B查询基线，原shell不变。原View Write fence单独通过。
- `76`：实际固定AppState／parser／native sink的7项发布身份与关闭测试、3项实际FIFO测试、1项真实按需线程启动／共享／失败拒绝／原join回收测试通过。该单元夹具使用原proxy fixture加受控native sink，无AUTH／真实PTY／Windows；与上项分列。
- `86`：既有500×200／1与5 Session资源探针各五轮、五轮真TCP不读消费者，以及五轮从无View到5个120×32再到一个500×200后关闭View通过。真TCP压力下1000次写回执的五轮p99为260–527µs、最大1,300µs。每backend high保持≤32MiB；密集画面仍由完整编码重组，不能当零分配。
- 五会话启动的native RSS增量3,198,976–3,313,664B；一个密集500×200后增量14,192,640–14,381,056B。关闭后Go quote=0、goroutine18→3；native quote采样773B含查询／退出保留项，RSS未回基线，未把lease归还当OS内存回收。`90`实际OS线程25→45→25，TCP fd5→20→5；比旧候选多5条按需编码线程，关闭全部退休。旧15线程增量断言的RED也保留。
- `87`／`88`：实际10s物理记录期限、真正阻塞sink下独立撤权、原wake／弱引用分配退休通过；明确RPC/input布局替身，与完整native类型回归分列。
- `78`／`94`：恢复固定上游输入后的Main套件4,756 pass／92 fail／1 ignored，较前轮4,745 pass增加11项；92个失败ID逐项相同。完整套件仍FAIL，沿原91项基线共有失败与旧新均不稳定的原500ms flood计时项记录，不降低门槛或声明全Rust通过。
- `102`：同一原shell中，真实Alpha5 Go客户端、当前默认fallback、显式新v2可共存；新Go对真实Alpha5 runtime走旧协议。它是本地Unix源码构建，不是Windows历史二进制执行。
- `93`／`96`／`97`：真实新PE及固定DLL通过显式tagged backend合同和隔离updater模型Stage/Apply/Rollback，普通／compact profile拒绝新bundle；模型保持runtime与用户工作元数据，不等于原生更新合同。

`99` 的首次跨Session探针误用debug／900ms，故不能对照前轮release／1500ms；失败保留。恢复相同release／1500ms后，`108`普通五轮通过；`109`race四轮通过、一轮总测量跨越原1.5s暂停（该轮各会话p99约2.6–2.8ms，最大15.147ms），压力完成门槛没有降低。同当前本机负载加入前轮冻结旧runtime控制`113`再对照本轮`114`，两者race各五轮通过；它们是新的对照记录，不能抹去`109`的调度波动，也不证明Windows/API或宿主公平性。

首次完整Go回归`go-final`的两项输入失败来自诊断角色误配：原900ms View-return误指向新4000ms fence夹具，原3s输入期限正确触发；不是通过降低超时使测试变绿。逐项比对原故障manifest时还发现四个复用角色多宣告capability，遂按原参数重新构建。`120-exact-parameter-audit`逐项核对18个历史endpoint故障角色的所有delay与布尔选项，另两项为input-fault及完整spy；正常/精简/显式候选、旧对照与codec各自冻结。修正后完整Go结果和前后源/角色摘要另记，不把首次失败覆盖。

## 最终门禁与资源记录

`go-exact`：普通／race各3,173项含子项、1,373顶层／23个有测试包通过，零fail；用时291.057／298.589s。各10个测试skip分别为2个Windows、2个真实三文件材料、1个host预算、5个显式资源／长测；三文件、资源／长测在上述独立入口实际执行，host原100ms慢sink结果沿前轮，不冒称本轮重跑。4个无测试包另列，不算测试skip。vet1.72s、go mod verify2.21s通过。998份Go／module与39个native角色前后摘要一致。计数与前轮不同是显式跨Session五子项此次在独立入口执行，不是删用例；新5个编码测试已在全量中启用。

`91`／`126`：新无故障runtime完成1,800.45s连续输出，177,350份接管画面／177,349 delta、JSON183930652B、resync与ignored均0；31次采样都有RSS，goroutine恒5，native quote最高4,131,274B、高水位4,427,607B，采样RSS最大16,068,608B。原shell保留且可继续输入，Close后Go owner=0。公开producer148,903次，约82.7Hz；名义100Hz不作为实测。Go累计分配仍约30GB，完整重组成本仍在，不宣称零分配或全CPU接受。分钟采样不覆盖瞬时峰值／完整TUI及Windows8h场景。

source-limit／catalog／准备器8项及Python CI／release模型测试通过，具体数量见日志。catalog依然339 designed/not_run，没有被本轮脚本执行。

## 固定构建与兼容范围

固定来源沿前轮：发布ZIP SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，上游commit `20aa1d7254ee93f64dafa059ef89341d9767470a`／官方tar SHA256 `1eec5930cf878ee543488400c4038becded815cee3f7c63b47528b34b9805844`；Cargo.lock仍 `36d4f0b7c3a141c1baab7b9d1a1810a654d2438a7d084e4ff28a9657a97b6164`。

新无spy完整候选Windows psmux.exe为10,203,648B、SHA256 `4edd1a30969c006ee9545a62e019e5dd547f01b964d3da4412b9855a7dfb2831`；ConPTY／OpenConsole沿既有摘要。`transportv2runtime`仅更新显式验收合同，不打开默认v2；前轮bf105f候选仍是独立旧bundle，program-only U/R不能跨摘要，即使二者都叫v2候选。旧runtime与新runtime的协议兼容不等于安装兼容。

`77` Windows runtime和`103`恢复后的Windows Rust测试目标均交叉编译通过，未执行。初次Go构建误列不存在的cmd/asd-control（`104`，保留），改成真实四入口后`107`成功，dirty元数据如实保留；clean提交构建和原生contract另记，不复用历史native contract认证新字节。

## 限制及剩余门禁

本地 macOS PTY不代表Windows ConPTY；Windows当前未启动。完整原生三文件模块加载、便携包原生update contract、升级回退、Windows Terminal物理按键／IME／宿主滚动条与8h普通shell闲置均未执行。固定源码恢复的完整Rust套件已有原发布源码共有失败，必须逐项对照，不能称全套通过。同步resize／parser锁、off-focus pane、慢宿主renderer锁及旧CONTROL／overlay账目仍有本地实现范围，不归为Windows离线。默认v2／发布接受保持关闭。

## 本地提交、干净构建与交付状态

实现与首批完整证据保存为本地 `17ed7ca93699642ba57786c9d859656e7d917a64`。从该准确干净提交重新以 `transportv2runtime` 构建四个Go Windows目标，逐个核对完整revision、`vcs.modified=false`及Windows/amd64；backend测试目标也交叉编译通过。asd.exe为27,559,424B／SHA256 `d574afbfe97b2c3d19c70f46dbc4ce26b12a311bca9e941a96b48276a32ea6a4`，全部原始build-info与摘要见`133`。`136`～`138`从同提交重新准备正常／固定源码，各229文件与实际被测源码逐字摘要相同，生成source ZIP成员也完全一致。

`build/transport-v2-encoder-20261207`保留独立的三文件runtime、固定源ZIP／manifest及`clean-program-17ed`；没有update-contract，不替代既有正式packager的原生Probe／Check／Backup／Stage／Apply／Rollback与整包门禁。旧材料、旧runtime和用户安装均未覆盖。最后只读检查38个去重后的精确登记映像路径，0匹配；只读取PID/可执行文件，未保留参数或无关进程，不称完整OS子树／Windows清理证明。

本轮关闭Main编码隔离这一局部实现／验收边界。完整ADR-0097仍有本地旧CONTROL／metadata cache和overlay账目、同步native resize／capture锁及慢host renderer公平性等具体工作，另有原Rust失败与Windows原生／实体门禁；不能只因Windows离线把其余实现项都列为外部阻塞。默认v2／正常注册继续关闭，未推送、未发布。
