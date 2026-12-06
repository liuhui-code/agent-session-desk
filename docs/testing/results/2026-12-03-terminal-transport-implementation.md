# ADR-0097 传输实施记录

2026-12-06 当前进度补记：显式候选已接通[正常行增量](2026-12-06-terminal-line-update-chain.md)及[有界基线恢复／本地后续验收](2026-12-06-terminal-bounded-resynchronization.md)，含 Connection/UI 旧格权限和独立 SYNC 投影。下表及后文的“未开始／未接入”是对应早期切片的历史状态，不代表当前源码。正常注册／默认启用仍关闭，完整资源公平性、固定整包与 Windows 门禁尚未通过。

起点 `a7654f4`，目标保持 [ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md) 全部阶段。下表于2026-12-04按`be366d9`及本轮mode准备候选更新；后文保留各次历史来源和结果。已有A1／A2局部及实际v2绑定／控制／事件／text、key与paste候选；**完整UI／输入／host、A2整体预算、公平性、自动推送、行delta、Windows门禁尚未完成**。不是完整目标验收，不推送／发布，不操作用户安装或会话。

| ADR门禁 | 当前实际状态 | 下一项可验证工作 |
| --- | --- | --- |
| A1 可见工作 | 本地实际PTY／短模块／异常slot清理已通过；首次提交a5adb58，后补prune另有源manifest | 最终候选构建摘要及语义保持归档 |
| A2 兼容writer预算 | [回复](2026-12-04-terminal-writer-budgets.md)与[共享保留／layout缓冲](2026-12-04-terminal-shared-memory.md)及[fast-layout typed](2026-12-04-terminal-snapshot-budget.md)局部实现；32MiB共同capacity池，4视图／4查询、64capture及有限writer批次；[push锁存](2026-12-04-terminal-failure-slots.md)和[reply／writer终止协调](2026-12-04-terminal-outcome-arbitration.md)已实现，全池未闭合 | [fast-layout typed及组合／metadata编码](2026-12-04-terminal-metadata-buffers.md)已接入；继续源格式展开／metadata cache／overlay／其他临时副本与队列／工作预算，实际峰值和慢client隔离 |
| B 信封／组装 | Go/Rust信封、结构预检、typed view容量及[真实生成](2026-12-04-terminal-native-checkpoint-producer.md)已有证据；[stateful服务](2026-12-04-terminal-stateful-binding-service.md)接原AUTH／Main／实际首屏及同连接checkpoint | UI owner／本地Run及删除代次接入、自动推送、全部消息与资源共同饱和；不能把隔离端点等同生产启用 |
| B 协商／绑定／输入 | [能力与旧runtime回退](2026-12-04-terminal-capability-binding.md)、原writer身份及完成fence已有候选；[text与退休信用](2026-12-04-terminal-input-credit-client.md)接实际Main／queued writer；[通用按键](2026-12-04-terminal-key-dispatch.md)复用PlanKey；[整次paste](2026-12-04-terminal-paste-dispatch.md)及[KEY_EVENT作业](2026-12-04-terminal-console-key-delivery.md)沿原worker／fence；[原router／ETX](2026-12-04-terminal-interrupt-delivery.md)有序作业；[必要mode query](2026-12-04-terminal-mode-preparation.md)先经原worker准备再Main交接 | active view输入dispatch／baseline许可、中断实际模式／OS信号计数与鼠标等同步Win32路径，KEY_EVENT Windows原生及混合client语义；UI焦点／Run／删除守卫与排空、pointer／copy有序修改与release预留；共同饱和／其他pane隔离；生产入口关闭 |
| B 可靠事件／credit | [原live程序来源](2026-12-04-terminal-program-event-source.md)及[Go typed消费／回执](2026-12-04-terminal-event-client.md)已接真实OSC52，有界source／delivery与消费前缀；v1混装限制仍在 | origin yank／鼠标释放、host串行副作用与Win32重复抑制、UI权限及生命周期、快慢client共同饱和 |
| B 健康 | metadata与LINK投影分离；[Go独立监督](2026-12-04-terminal-client-dispatcher.md)、[后端期限](2026-12-04-terminal-backend-deadlines.md)及[同锁首因](2026-12-04-terminal-endpoint-first-cause.md)已有实际候选 | 完整共同负载下所有阶段／回收和UI呈现接入；控制pong不替native／view／宿主成功，原生Windows另验 |
| C 行delta | 未开始；A1仍是完整compact画面 | ACK基线／epoch／整行替换、checkpoint对照、缺口恢复及性能资源门槛 |
| D 完整Windows | 本地PTY及Go／psmux交叉构建，原生未执行 | 最终全包、完整四组合、默认shell8h闲置／Agent返回／实体输入／资源／更新回退 |

下一步继续active view输入dispatch／baseline许可、鼠标等同步query和有序命令，保留Windows实际mode／中断计数待验，接通UI／host、copy／pointer／release，并闭合A2与B共同预算和公平性，再进入行delta，不以局部中断／KEY_EVENT、输入或事件替代完整三通道协议。只有独立Windows资源／时长门禁真实执行后，才可声称全目标完成；当前仍有不依赖Windows的实现工作，不能把Windows离线当作整体阻塞。

## A1：可见行缓存与重复推送

固定输入为 Alpha 6 源 archive SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，先应用 ADR-0095，再应用本目录独立 patch 和短模块。新源由 [prepare.py](../../../tools/experiments/psmux-transport-v2/prepare.py) 可重复生成；112 源文件与实际构建目录一致，Cargo.lock 未改变。原 compact 源／二进制不修改。

macOS darwin/amd64，Rust 1.95.0，真实本地 PTY、独立 `/bin/sh -i`，空配置／临时 registry/HOME／namespace。191×69，有限单行 nominal 100Hz（Python sleep10ms，并非精确100Hz）；后台输出期间进入冻结 copy，再观察约3秒。只保留结构计数，没有用户正文、剪贴板内容或凭据。未使用用户剪贴板或 Windows。

| 同条件探针 | 旧 compact／RED | A1 最终候选／GREEN |
| --- | --- | --- |
| 冻结复制，可见行变化 | 0 | 0 |
| 约3秒接收 | 277帧，6,692,348 B | 0帧，0 B，3.014s |
| 实际 rows_v2 构建 | 旧源无此计数，不倒填 | 42→42；缓存命中6→276 |
| 重复 push 抑制 | 旧源无计数 | 3→274 |
| 关闭视图 | 仍沿原 teardown | 缓存36,728→0 B，view client 1→0 |
| 原 shell/backend | 非本轮旧侧专项 | 关视图后 list-panes 可用，最后只清理 owned session，端点确认关闭 |

上述 Cow 候选 native debug executable SHA256 `4e0f226eaae1bcc3a522a374cb657c6148d834f8b7f95f0c1d3a67b518954744`；其后poison剪枝补丁及最终重建另列，不能混用源码／产物指纹。这些是小样本重复工作与线上字节证据，不是 Windows 延迟、RSS或8小时稳定性结果；缓存仍需布局／metadata 字符串比较，不能宣称所有构建消失。

TDD 闭环：

1. 原候选冻结 copy 超过3帧，RED；先按 parser 身份／修订号／几何缓存并抑制重复画面。
2. 仅网络少帧仍每轮重建：诊断看到 rows-builds 增长。原因是取 clipboard／bell／squelch 通知也调用 `screen_mut`；新增无画面修改的通知排空 API，3个真实 parser integration tests GREEN。
3. 关闭缓存未释放：新 client 计数只接入一个移除入口，既有 `shutdown_client_stream` 另一路直接移除 slot。统一调用原 deregister 入口后通过。**原 teardown 已关闭连接与 writer，这不是发现原有孤儿线程泄漏。**
4. 转义搜索提示的合法 JSON 不能借用 `&str`，缓存签名解析失败；新增实际转义用例 RED，改 Cow 保留解码语义后5个缓存／投影测试通过。
5. 后续收尾走查发现 `push_frame` 自动剪除poisoned slot也绕过计数。用[内存探针](../../../tools/experiments/psmux-transport-v2/check_slot_cleanup.py)抽取实际slot函数，链接真实compact／cache／parser，RED显示slot已移除但view-clients=1、cached-bytes=2；在该移除分支归还计数后GREEN，迟到deregister仍幂等。没有socket／OS剪贴板，不冒充完整原生panic故障注入；需要重新固定本候选源与两平台构建。

另以最终 executable 执行 `TestCompactActualBackend`，PASS：混合旧 client、Unicode、OSC8、复制选区、搜索、500×200、真实高密度 producer 拒绝超限和原 shell 后续输入。macOS PTY 不等于 ConPTY；不能称 Windows 已验证。

poison修正后的最终native executable SHA256 `79476a1aad0924e4e8ca81488dbb1918f8ef03171e60378c05017c5e43c52d0b`；同探针再次通过：3.002s／0B／0重复帧、rows-builds40→40、关闭缓存归零、原shell保留，实际backend语义回归再次通过。旧Cow试次不被覆盖，两套源manifest及产物指纹分开。

## 健康投影：观察静默与连接失败分开

2026-12-04 本地兼容切片：原 `pet.Model.Age` 在15秒期限到达且无pending时直接把 Kind 改成Unknown，`Label` 映射为LINK；`projectObservation` 也把没有metadata基线／过期与实际StreamFailed并入一个分支。这个代码路径足以确定“仅未刷新观察也会LINK”，**不能确定现场所有freeze均由它导致**。

新增投影矩阵先RED：从未观察、stream仍connected但metadata过期、短暂stale的paint老化均错误LINK；实际StreamFailed本来正确。改为独立Sync kind／SYNC标签，原流实际失败仍LINK；pending继续WAIT/WAIT?并保持原版本、15秒导航权限及原目标验证。paint不更新ObservedAt；无额外轮询，Sync不启动alert动画，字形及几何沿既有token。没有因此把传输恢复ready或放宽任何输入权限。

这只是健康投影，不是v2心跳／输入回执／画面新鲜度监督已经接入；现有StreamConnected不被升级为Agent存活／空闲证据。旧Alpha字节及其显示行为未改。

## 证据与失败保留

原始结构记录、RED/GREEN、源 manifest 与摘要见 [evidence](2026-12-03-terminal-transport-implementation-evidence/README.md)。保留第一次 `cargo test --lib` 因 archive 缺上游 test 文件失败、错误 harness 入口、probe 参数错误与全量 Go 链接 ENOSPC；这些是探针／环境失败，不计产品回归。Go 串行包构建后原检查通过，未清理历史证据或降低产品检查。

2026-12-04 新全量race在 `TestOutputWritersShareTheDatabaseLockAndRetainScopedOrder` 返回Open/init SQLITE_BUSY（1.18s），其他阶段继续执行，没有中断／用绿日志覆盖该轮。它仍要求四个Open与其他连接输出写入竞争必须全部成功，与已接受ADR-0085的有界Open拒绝合同不符；该探针遗漏了原修正。将四个Open前置，依旧四连接并发Save和全部24次RecordOutput，保留scope隔离／两份保留／全局序号唯一／9文件断言。真正并发Open及v0/v11/v12持锁拒绝与解锁恢复不改，三项含子项race定向复验通过。生产锁预算／迁移／重试不改；没有锁持有者采样，不猜测唯一调度原因。

## v2 信封与有界组装基础

Go `internal/terminal/wirev2` 与Rust `wire_record.rs`／`wire_message.rs` 独立实现24B大端头、kind分预算、逐片发送、固定两组装槽、小control越过未完成view、单调新消息ID及不可继续使用的失败decoder。完整预检后才出首片，头校验后才分配该物理payload，半逻辑消息不发布。修正并保存“完整单片新view绕过已占用槽”真实RED；部分write的header/body阶段分别记录，cause不进入错误正文。

独立手工golden与实际合成Rust进程（stdin/stdout，无PTY／用户文件）对照：Go→Rust→Go、Rust→Go的Unicode跨片／control插入正确；全kind准确逻辑上限往返不截断；畸形header／逻辑长度／offset／flags／半header／半body／未完成消息／第二view槽拒绝。最终Rust codec 6项通过，Go含互通的wire包先43项含子项通过、0fail/skip；补诊断隐私回归后44项race通过、0skip。2秒fuzz执行158,094次，PASS（不是稳定性时长验收）。

诊断隐私再补一项真实RED：Error()虽安全，导出的Cause可被JSON或debug格式化暴露。将cause私有、仅Unwrap保留类型判定，并为所有debug格式提供结构化安全文本后GREEN；不是通过丢弃底层错误来脱敏。

这些模块仍未接入DialPSMux／backend端点，也不由A1 prepare注册。集中[协议实施合同](../../TERMINAL_TRANSPORT.md)明确它们尚不验证JSON schema／结构预算／身份／epoch，不做记录总限、credit或屏幕应用；不能把codec测试当实际v2能力／健康监督完成。后续必须继续完整协议能力协商、身份绑定、输入单次写入、可靠事件／消费credit、公平预算与行delta，再做原生Windows完整候选。

## 构建边界

Cow候选固定源的Windows x64 MSVC release交叉构建通过，psmux.exe为9,558,528 B、SHA256 `519d79e7668ef5e8206aeadf1b4d18c3cea5d6688728b97009f1fdce4b0525ba`；poison剪枝后重新构建的日志／摘要另列。健康投影Go Windows x64交叉构建为27,034,624 B。产物摘要与编译日志独立归档。**没有执行Windows程序、生成已认证新bundle/profile、切换默认runtime或调用用户updater。** Go程序构建不含未导入的v2 wire包，不能据其字节宣称v2已接入。

最终poison剪枝候选Windows release再次通过：9,559,552 B，SHA256 `3fda9db0e625eef23beff028091271719793b8f8250114af9458f318404abfe9`；与最终native同属 `a1-prune-source-manifest.json` 的112源文件。较早Cow二进制／源摘要保留，不能混为同一次构建。仍非原生运行或完整新runtime bundle验收。

完整普通Go轮2292项含子项通过、3个明确skip；完整race首次保留唯一Open探针失败，修正后完整race2293项通过、3个skip。两轮源差异包括新增测试，不能相加；最终wire新增上限／隐私测试再独立执行含真实Rust peer的race44项通过。完整套件skip为两个Windows命令测试及未设置独立backend的实际PTY测试；后者已用最终候选单独执行通过，两个Windows测试仍待原生运行。vet／go mod verify／source limits／catalog通过；所有修改产品源文件≤500物理行，Rust独立模块也逐个检查。旧全量／fuzz日志不倒填为之后新增测试的通过依据。

最终源再次执行完整普通Go检查：2299项含子项通过、3skip；它包含所有最终wire测试与探针修正。最终完整race与最后wire独立race的范围差异保留在 `final-checks.json`，不把两轮计数拼成一轮。所有本轮作业已确认终态，原失败日志保留；没有Windows实机执行。

## Windows 与产品限制

当前固定 Go/runtime profile 与 updater 合同未切换；没有新能力广播、SQLite/TOML迁移或部署。旧协议仍有 clipboard／错误混在可替换画面和 response 排队的缺口，A1 未对此作强保证。

STAB-018 纯默认 shell 长时闲置 timeout 根因仍未复现。Windows 默认 shell 无 Agent、Agent 退出回 shell、实体输入／IME／粘贴、最右侧宿主滚动条、慢 host、资源／8小时闲置，以及完整 runtime 的更新／回退均待验。不因本地流量下降关闭现场问题；既有 updater 和删除撤销提交保留。

B调度后续：[实际控制／view候选](2026-12-04-terminal-control-view-scheduling.md)把原AUTH连接reader、固定writer与Main capture异步完成接通；单次Probe、binding结果严格校验及未ACK期限独立性已有局部证据。自动监督／input/event/整体credit及完整三通道、生产入口和A～D全部门禁不缩减。

B Go后续：[独立收发／监督](2026-12-04-terminal-client-dispatcher.md)候选已接原认证及native首屏，固定三个循环、控制回应穿过Main／view等待、有限失联与owner生命周期均有局部证据；实际后端复用37bd6d7。后端多路绝对期限、input/event／整体credit、UI本地代次、delta与D门禁继续，不把局部模块当完整交付。

2026-12-04继续阶段B：[原live程序事件来源与独立信用候选](2026-12-04-terminal-program-event-source.md)，不缩减A～D目标。隔离认证服务取得真实OSC52，保留burst／copy、64KiB分片与逐binding消费额度；严格Go事件消费／UI／origin yank／60＋4与整体base仍未完成，生产入口关闭，Windows纯闲置和完整资源／runtime门禁仍开放。

2026-12-04继续阶段B：[Go严格事件消费与独立回执](2026-12-04-terminal-event-client.md)已实际接程序OSC52、严格schema及有界typed pending；60＋4是本地准入证据，完整输入饱和仍未验。UI host／origin yank／全部credit／公平性、全池／delta及D原生门禁继续，完整base与默认入口不切换。

2026-12-04继续阶段B：[输入Main调度](2026-12-04-terminal-input-scheduling.md)使已授权输入交接独立于view writer，Preparing交接显式通知；capture owner／ACK授权、原请求次序与uncertain不重放保持。真实Main／PTY停滞探针和序号汇合模型分开记录，不替代整体公平性、UI／host、A2、delta和Windows原生门禁；A～D完整目标继续。

2026-12-04继续阶段B：[Go输入排空观察](2026-12-04-terminal-input-drain.md)补调用时快照与单观察者，等原native最终结果／credit及本地Write退出，原输入取消和观察者取消分开；真实Main／PTY使用9d881fa固定runtime复验。不是原子有序命令或UI接管开关，完整UI／host／A2／delta／D继续推进，默认入口关闭。

2026-12-04继续阶段B：[UI native排空回执屏障](2026-12-04-ui-native-input-drain.md)复用原writer／队列／pending／generation，接管新输入与排空已有buffer分开。排空失败固定安全文本且优先终止，旧删除回执拒绝；完整Connection／typed Screen、native有序命令、A2／host／delta与D继续，正常入口关闭。

2026-12-05继续阶段B：[Connection／程序鼠标](2026-12-05-terminal-connection-and-mouse.md)和[可靠宿主输出](2026-12-05-terminal-reliable-host-output.md)已接显式入口、UI本地代次、packed Screen和单次host请求／物理Write fence；详细原生／替身／完整Go检查分别记录。copy键／prompt、origin yank、整体资源公平性、自动同步、C和D仍未完成，生产启用保持关闭；当前仍有不依赖Windows的实施工作。

2026-12-05后续状态：显式候选已继续接通[copy交互](2026-12-05-terminal-copy-interaction.md)、[pointer／origin yank](2026-12-05-terminal-copy-pointer.md)、[取消](2026-12-05-terminal-copy-cancel.md)、[语义wheel](2026-12-05-terminal-semantic-wheel.md)、[clipboard-off策略](2026-12-05-terminal-copy-policy.md)和[自动checkpoint](2026-12-05-terminal-automatic-checkpoints.md)；本轮再补[配置复制动作效果准入](2026-12-05-terminal-copy-effect-admission.md)，保留有限绑定／策略撤权／预算边界。以上替代前段相应“未接通”的当前状态，不改旧测试的历史范围。完整A/B资源与公平性、C真实行delta／resync、D Windows／portable及生产默认门禁仍未完成。

C接收端前置：[独立完整画面组装](2026-12-05-terminal-line-image-assembly.md)已补精确基线／scope／坐标／预算检查及无祖先链的完整owner，保留显式链接掩码；500×200分片与半帧为合成数据层验证。尚未接真实delta发送、主接收状态机／有限resync／Connection／UI，不公布能力，不把构件通过提升为C或生产完整交付。

2026-12-06 C正常链继续：[实际后端增量接入](2026-12-06-terminal-line-update-chain.md)已接显式候选的原AUTH、已ACK编码基线、独立刷新／成本选择、主接收组装及Backend／Connection完整Screen。当前表格与兼容合同见[TERMINAL_TRANSPORT_DELTA](../../TERMINAL_TRANSPORT_DELTA.md)。这更新前段“未接真实发送／正常接收”的当前状态，不改变旧轮次证据；有限resync、完整C／A/B资源公平性、D原生／portable及生产默认门禁仍未完成。
