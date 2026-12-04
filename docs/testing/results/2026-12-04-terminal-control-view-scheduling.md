# ADR-0097：控制与画面调度候选

基线`ca51b60`。上一轮是同连接同步等待Main的stateful view服务，本轮继续完整A～D目标，接通实际原AUTH后的独立读取／写出和异步capture完成。正常runtime仍不注册v2 selector、不公布完整base、不切默认Dial或安装；不连接Windows、不操作用户终端、剪贴板或安装，不推送发布。沿既有固定psmux3.4.0／MIT源码及ADR-0097上游来源独立实现，无新依赖或许可证变更。

## 变化与证据边界

- 原连接／BufReader仍是唯一输入入口，[借用控制schema](../../../tools/experiments/psmux-transport-v2/transport_endpoint_control.rs)先验schema／binding／递增request，再处理ACK、checkpoint与ping。variant禁止字段包括null仍拒绝，整数nonce必须非零。
- [实际服务调度](../../../tools/experiments/psmux-transport-v2/transport_endpoint_runtime.rs)沿同一socket增加一个固定writer（512KiB请求栈），不为消息建线程。原reader不再等每次Main结果；capture只有一个待处理描述和有界结果，Main完成／请求析构通过同一合并wake唤醒writer，没有高频轮询或每完成项新任务。wake有独立容量owner；迟到Main引用比连接状态活得更久时仍保留额度，最后引用销毁才归还。
- reader保留原24B header、8KiB固定控制buffer与单次native绑定。writer每轮至多8个小control、2ms调度工作后让一个view片段前进；每片至多64KiB，已开始片段不插字节。一个view在途与显式ACK保持；ACK若与最后Write返回竞态，下一capture先保留描述，旧wire owner释放后才发Main，避免重编码与原消息交叠。
- 控制固定64槽，不按peer length扩队列；共同池计入槽／状态／wake／writer临时编码空间。实际OS栈／socket不冒充capacity池，完整RSS／其他消息整体credit仍待验。pong只是控制结果，不释放view credit、不更新metadata、不授予输入或Agent readiness。
- writer等Main最多3s，完整view发送仍有30s逻辑／10s单record／5s无进度期限；ACK5s从最后片写完开始。正常已ACK idle不设screen期限。持续ping不能延长未ACK期限。慢OS write仍可能阻塞同连接control到当前片期限，不能以本轮Main解耦冒充消除TCP队头阻塞。
- 首因由连接状态单向锁存，撤权在错误输出之前；不持状态锁做socket I/O，原socket shutdown后才结束writer／View所有权。Main尚未回收的请求／client继续持准入，不因reader返回提前放行新连接。Close不停止原shell、不重放输入。
- [Go显式Probe](../../../internal/terminal/v2_view_health.go)验证request、binding与nonce，保留取消末body检查。它仍与只读API串行，**不是**生产独立监督器；自动10s／两次失败策略、Go接收dispatcher和UI接入仍须实施。base的health-v1未因一个pong就宣告完成。
- 审查发现前一候选`checkpoint_result`缺binding；按原ADR绑定后payload合同补齐并由Go严格验证。不接受无scope结果。该改动只影响未发布候选；legacy／compact及已发布键位、updater、删除合同保持。

## RED／GREEN与误判排除

| 检查 | 证据与结论 |
| --- | --- |
| 未ACK时ping | 前一实际service返回failed，RED为`pending view credit prevented correlated health response`；新服务返回精确pong，随后ACK及下一checkpoint正常 |
| Go Probe／结果身份 | 新API先编译RED；缺binding检查先行为RED（旧decoder接受无scope结果），修复后strict schema、普通checkpoint与Probe实际互通通过 |
| 实际Main慢capture | 测试工具只在实际Main第二次capture入口注入900ms等待，不替换VT／scope或服务；pong约0.145ms，checkpoint_result约905ms，同binding完整view随后到达。单个样本不当性能分位数或Windows反馈 |
| 心跳不掩盖画面未消费 | 同连接25次pong后，未ACK view约5.040s明确consumer-stalled，原shell随后仍可输入；不把控制活跃升级为画面前进／Agent工作正常 |
| 混合largest几何 | 原测试把resize完成前的legacy首帧120×32当最终尺寸；诊断实得bound200×60。修正测试等待明确200×60后再比较，未改变产品native尺寸策略 |
| 迟到完成通知的容量 | 实际Shared／Notify／全局池生命周期探针先RED：连接状态销毁却有迟到wake引用时额度提前归还；修复为Notify独立Lease，GREEN保留72B至最后引用后归零。探针只用占位RPC布局消除AppState依赖，不是native bind／Main运行替身，也不当总RSS证明 |
| 原合同 | 首屏同捕获、同decoder预读、4View拒绝、ACK／第二checkpoint、6s已消费idle、旧scope respawn拒绝、null拒绝、半header分型、坏target及原shell保持回归继续执行 |

首次Rust构建有缺Instant import与跨scoped closure借用错误，日志保留，不当行为RED。wake生命周期探针首次少引入wire_record模块也是夹具编译错误；补齐后在冻结旧模块重放真正RED，修复后独立GREEN。一次测试夹具复制与package clean被错误并行，导致缺失binary；保留失败日志，改为构建终态后串行复制、清理、构建，且隔离实际入口正反对照，不以重跑掩盖它。

## 验证结果与尚未完成

首次完整检查与Windows构建重叠时任务磁盘耗尽，原Go普通／race临时目录、链接与SQLite写入失败均保留；它们不当通过，也不根据预期SQLITE_BUSY测试日志猜新产品缺陷。完成产物保存、检查无打开句柄后仅移除任务自有可再生缓存，再限制包并行并串行执行完整普通／race，断言／目录范围不变。组合静态命令另有一次非零且Go build日志为空，无法仅凭空日志断定其阶段原因；独立Go Windows构建、vet／模块校验随后各自取退出证据。

最终冻结856份源码／构建输入，完整普通／race检查前后摘要一致；各2650项通过、2项Windows条件跳过，23个包通过、4个包无测试。两项skip分别是Windows启动环境／脚本边界及PATHEXT顺序；Windows build-tag未纳入的native测试也未执行。vet、模块校验、源码限制和目录检查通过；目录仍339项设计基线，217 ready／122 needs_decision，工具不执行产品测试。74份owned Rust最大473行，其他新增／改动产品源同样≤500物理行。

正常prepared169成员逐一匹配；service169只变原connection入口，Main-delay169另变RPC测试等待，input-fault170沿既有三个上游注入点及fixture模块。各自manifest、Cargo.lock保持及冻结核对见[结构证据](2026-12-04-terminal-control-view-evidence/README.md)。四份本机程序独立构建／复制后用于最终完整回归，role摘要互不相同；正常包仍未注册v2。最终正常psmux Windows MSVC交叉构建通过，Go Windows交叉构建也通过；后者Go源在wake修复前后未变。版本输出`tmux 3.4.0 / psmux 3.4.0 (unknown commit)`不是源码／产物认证替代。

| 最终产物（仅保留任务目录，不提交二进制） | 字节 | SHA256 |
| --- | ---: | --- |
| 本机normal | 23,794,728 | `3c07a89b9cac955d84128249cccc75d27ff425633e2c2a7ce12cfede521c75e4` |
| 本机service fixture | 24,086,056 | `eb31820b4149aaa06e3d844063ec7321df6f9820510fc3bc69ddcc92c8504068` |
| 本机Main-delay fixture | 24,087,552 | `e614d1e8c7316872127e4151615233aadcf845269472a77037d00f507e439d04` |
| 本机input-fault fixture | 23,796,688 | `598aa7d6eba060608e48ddb3fefdafd8136a2efac815d58e45734f39c2aec743` |
| Windows正常psmux | 9,700,352 | `a7625bc51d9795807703b9b015afcf9f74cfd50ab6ae34782d85c50e36d2b593` |
| Windows Go ASD | 27,095,040 | `d95ad9bb07f07174af5b32a9492b8d4558a2dbb44ff197301f82b327533d5895` |

98份结构归档共1,055,753字节，大小／SHA256清单核对无差异；正文／认证与签名URL模式检查无命中。清单不含README及自身。初始失败、修复前完整通过和最终修复后通过分别保留，不累加为独立覆盖。没有真实Windows／ConPTY／Agent执行证据，不把cross-build当Windows通过；全包更新／回退与原生验收仍开放。

完整目标仍缺：生产入口／完整base、真正异步Go dispatcher及主动健康监督、输入／release／native强结果／whole-operation额度、可靠event及消费credit、三通道完整公平性、自动view推送、UI Session/Run／删除代次、off-focus／共享copy、行delta及Windows全包／8h／资源／实体门禁。当前只证明控制与native capture等待解耦；大画面慢reader、持续control／event竞争、native阻塞与慢stdout须分别补齐。源码审查另见：view绝对deadline在其片写出时检查，插入的control目前有自己的5s写限；所有插入控制占用的时间是否严格受同一逻辑view／ACK绝对deadline约束，尚须受控慢sink验证并闭合，不能把单片有界升级为完整多路总限已验收。Windows纯闲置现场问题保持开放，不能由pong或少量Unix idle样本关闭。
