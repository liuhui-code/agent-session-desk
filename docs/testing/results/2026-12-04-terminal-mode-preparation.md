# v2输入mode准备、原队列查询与Main重新交接

2026-12-04，基线`be366d9`，继续[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)全部A～D，第4.13节。本轮Windows离线，不连接、不操作用户会话／安装／clipboard，不推送或发布；正常v2入口、base和默认runtime保持关闭。

## 已确认路径与实现

固定psmux `window_ops::console_input_mode`沿2s cache，过期后会在调用线程执行Attach／GetConsoleMode。原named-key、Ctrl+digit／Space、paste选择会从Main走到它，因而可能等待其他线程持有的全局console锁。前轮KEY_EVENT／router排队并未移走这一步。这里是源码确认的阻塞路径，不是Windows现场卡顿的闭环复现。

新增[原生查询作业](../../../tools/experiments/psmux-transport-v2/native_mode.rs)沿现有pane-writer，使用原query helper，不新增线程、socket、轮询或Win32记录入口。Job／结果metadata先付共同池与native item slot，仍受64项包络；不把query计为queued input或input_written。结果None保留原“未知”，不是强制raw／cooked判断。

[准备器](../../../tools/experiments/psmux-transport-v2/transport_input_prepare.rs)只在mode相关键／paste以及Windows已识别的named-key文本入口准备；普通Unicode／IME文字不多做无关query。沿原2s cache，必要时异步查询；回Main核对原binding／writer身份、PID、passthrough、input-off与3s原期限，再交给原handler。过期或错PID结果明确拒绝为`mode-stale`；迟到但尚新的结果不能回退同pane更新、更鲜的cache，不自动循环重查。

[同一Request](../../../tools/experiments/psmux-transport-v2/transport_input_rpc.rs)的Box／原String与原Main permit在准备和执行之间移动；没有第二份输入或每次准备新channel。查询完成不发送received／written、不归还input credit、不重置3s总期限。真正native交接后仍经原fence及退休信用。执行作用域中的快照可嵌套、panic时恢复，worker和scope外legacy不受覆盖；避免handler执行中cache过期又同步query。快照只证明观察时点，不能保证OS模式不再变化或Agent readiness。

[输入调度](../../../tools/experiments/psmux-transport-v2/transport_input_runtime.rs)让同连接第一个未交接request挡住后继输入；准备完成重新dispatch时有工作唤醒，等待中不忙转。其他client没有按网络到达的全局顺序承诺，仍按实际native交接进入原FIFO。关闭／丢弃准备owner可释放不再使用的Box与payload，但已开始API继续保留Job／结果和native slot直至真实结束；尚未开始的query可跳过。单次API context取消不代表远端已取消，保持原uncertain语义。

`window_ops`的scope入口与原队列改动随[累计patch](../../../tools/experiments/psmux-transport-v2/candidate.patch)重建。Windows PID读取是原helper中的同一个`Child::process_id()`操作；固定portable-pty的WinChild在内部取得handle mutex并调用GetProcessId，不能称为纯字段读取或PID／FILETIME生存期证明。缺失PID时这一步仍在Main，其他调用沿现有cached PID；不据此承诺Main完全无等待。非Windows生产准备开关仍关闭。隔离fixture明确开启准备并对原worker query加900／4000ms等待，Unix返回的是原平台stub None，不能当Windows API／mode编码证明。

## RED与GREEN

| 反馈循环 | 实际证据与边界 |
| --- | --- |
| 原队列新query入口 | 初次缺少factory／API的编译RED后接通。最终84项原queue／remainder／budget／policy通过，含查询位于前序写之后、不计input_written、unknown／鲜度／PID、scope嵌套与unwind、64项拒绝、取消后不调用未开始API、已开始API关闭仍持有owner、其他pane字节进展。含自有Unix PTY，不是全局Windows console锁测试 |
| 旧候选表＋新异步准备 | 固定差分fixture只恢复旧`filter(dispatch.is_some())`选择。真实AUTH／Main／raw reader先观察到后续X、再观察到原Tab；确认RED为`public reader observed following text before original key`。新首项交接屏障后顺序恢复，两个原生written／退休credit均匹配序号 |
| 最初Unix fixture | 原Windows专用PID stub返回None，没有实际执行query；`fixture was not exercised`单独保留，不计产品RED。改用原helper在Windows本就使用的portable Child `process_id()`操作后，确实进入原worker等待，再取得上述越序RED |
| Go codec／安全失败 | `mode-stale`白名单先RED后GREEN；`mode-query-unavailable`与`input-mode-timeout`安全常量分型先RED后GREEN，任意peer文字仍不进入诊断 |
| 真实Main等待与control | 900ms受控query期间，Go Probe须≤500ms，输入必须真正等待≥700ms；同连接Tab→X，回到原shell后PID保留。该单次合成约束不是Windows反馈分位数或性能预算验收 |
| 超时与迟到观察 | 4000ms query用原3s期限；5.5s raw reader确认没有迟到输入，随后原shell PID仍在。query开始后无法取消的API保留owner，不由失去回执／连接退其native额度 |

查询的None、2s鲜度和同PID分类是当前固定后端兼容策略，没有从静默推导Agent工作或阻塞状态。不会从mode query成功推导已输入、已回显或已处理。

## 两个3s期限必须分开

首次Go端到端超时测试错误地要求peer `input-mode-timeout`先到，实际得到客户端`input-result: timeout`。前端总体期限从本地接管时开始，后端期限从远端接管时开始，不能要求同为3s的两个时钟固定以peer先报。这个失败保留为测试预期问题；没有延长期限、压制本地错误或重试输入。

最终分别验证：Go API允许上述两类已知首因，并断言未written、总等待有界及无迟到输入；原始协议消费端不用Go输入计时器，单独看到pong后得到后端`input-mode-timeout`，准备期没有received／written，且无迟到输入。三项真实Main／PTY用例通过。结构耗时由最终完整Go日志保留，不把测试含启动的总时间当Probe RTT。

## 来源、兼容与当前检查

固定ZIP SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，累计patch `1d1a93c36ba37264a48fd0e34a63aa607a188194987993220bf3992da88503f5`；80 owned模块，共11角色：正常源及9个非fault fixture各189文件，fault为190。源文件逐项匹配，旧RED／初次非执行fixture与最终verified来源分开。原源MIT及notice保留，依据沿ADR第11节与前轮固定Console官方资料；独立实现，不复制iTerm2代码、不改依赖。借鉴的是后端模式权威、主循环不等native I/O及有界单次交接原则，不把Windows原console probe说成iTerm2的PTY实现。

Go协议不增加字段或功能声明；只增加明确未执行的`mode-stale`拒绝和安全阶段常量。旧legacy仍用原查询／cache与原bool，旧runtime回退规则、e693066 BackTab、原C-c策略、删除撤权、updater和Markdown／提醒成果保留。所有新增或修改产品源文件继续500行门禁。

Windows ASD与psmux交叉构建成功，psmux release实际8m07s。ASD 27,096,064 B，SHA256 `83a12fd49f5bb8394ebbbe7789680f3bebd367c2065596052e064fc858773263`；psmux 9,803,776 B，SHA256 `62780d45864a9964ee8eaaca950aeb7115add148019d62e14b8592cbe587fd05`。均未执行／安装，不是完整便携包、profile升级、原生Windows或回退接受。

最终ordinary 2791 pass／2条件skip（182.156s），race同为2791／2（197.739s），各23个package通过、4个无测试。两个skip仍为Windows PATH／PATHEXT条件用例，不记Windows执行。vet（1.805s）、go mod verify（2.683s）通过。823份仓库Go源码／根模块输入在最终检查前后完全一致，含归档参考源，不等于产品编译单元数；修fixture前后的冻结来源分别保存。

| 最终受控单次采样 | ordinary | race |
| --- | --- | --- |
| 900ms query，原键及后继文本完成 | 906ms | 910ms |
| 同时Go Probe RTT | <1ms | <1ms |
| Go输入总体首个超时 | 3000ms，本地input-result | 3002ms，本地input-result |
| 原始协议单独观察后端mode期限 | 3010ms | 3003ms |

这些是900／4000ms受控延迟、120×32公开fixture的单次数值，没有Windows、实体反馈或p50／p95结论。输入schema合同51项、原KEY_EVENT函数替身7项和原router替身6项另行通过，与84项中共享policy不相加。所有已知作业均确认终态，精确任务路径／编译器审计无匹配，无用户进程操作。原始RED／失败完整检查、100次复现／修复及最终日志、source manifest与产物摘要保存于[证据目录](2026-12-04-terminal-mode-evidence/README.md)，文本／JSONL gzip原样归档并逐份解压比对。

500行生产源码检查通过，owned Rust共102文件、最长473行；catalog保留339 cases／217 ready／122 needs_decision与designed／not_run基线，检查不提升Windows执行状态。

### 首轮完整检查发现的既有事件fixture竞态

首轮ordinary为2790 pass／2条件skip／1 fail，尚未执行race便按门禁停止。失败`TestV2DuplicateDeliveryCannotAliasAnotherSourceEvent`在订阅完成前被后续非法事件撤权；同一用例隔离100次复现5 fail／95 pass。源码表明peer仅等自动`event_received`到2便发坏source，而这不证明Subscribe API waiter或前台NextEvent已推进；绑定失败按既有策略可先被调用者看到。

仅给该测试增加消费者完成两项后的显式rendezvous，Fatal时defer也放行清理；不靠sleep／重跑碰运气，不改产品的非法事件拒绝／撤权／首因。改后同条件100 pass。原始完整失败与复现日志保留，最终完整ordinary／race须重新通过，不能把本次失败从计数中删去。

## 未完成的完整目标

不能由本轮推出Main完全不阻塞：其他鼠标／scroll路径的console API、parser锁、实际global console锁公平性、UI／host、copy／pointer／release、A2全池及OS资源仍待闭合。现有writer仍在active view为空时才dispatch原Main请求；须以慢view／baseline ACK权限探针继续核查输入是否被整份view写出拖延，不能把此次mode隔离当全部三通道调度完成。

query Job自身的尺寸租约和64项准入不等于整条std mpsc／旧legacy／所有请求channel分配已完成容量校准。并发Pending按物理slot轮询时，旧native pipe首因与后续mode-unavailable的汇合也仍须故障注入；本轮没有证明所有native失败组合的全局首因或整体公平性，不据此公布强回执能力。

自动推送、行delta、完整runtime包与更新回退、Windows Terminal／真实Agent／实体IME、最右侧宿主滚动条及8小时默认shell闲置仍未验。未复现的STAB-018 timeout／freeze保持开放；目标仍为全部A～D，当前还有本地可推进工作，不因Windows离线标整体阻塞。
