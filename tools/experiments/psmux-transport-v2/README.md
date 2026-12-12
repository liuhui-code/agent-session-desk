# ADR-0097 隔离传输候选

2026-12-12 最新切片：[捕获型 run-shell 的有界生产与原来源](../../../docs/testing/results/2026-12-12-terminal-run-shell.md)。非`-b`三入口复用四个固定worker、一个实际未退休捕获作业、共同池headroom和256KiB合并输出限制；关闭／超时不重放，原stdout/stderr和长任务语义有实际PTY回归。恢复上游测试的独立适配保留原断言。仅显式验收profile pin推进，普通默认和Windows实体／整包／8小时门槛仍开放。

2026-12-12 最新切片：[native popup／floating overlay](../../../docs/testing/results/2026-12-12-terminal-popup-storage.md)。`popup-storage.patch`让原Main两条画面路径用有界非阻塞观察，原String及lease一起保持到Mode退休；18项定向与完整Rust逐名基线对照已有证据。`ASD_POPUP_CAPTURE_BACKEND`只为独立真实PTY回归指定最终无fault runtime；普通默认及Windows实体门槛保持，完整结果见记录。

2026-12-12 最新切片：[原生格式观察](../../../docs/testing/results/2026-12-12-terminal-native-format-observation.md)。`format-native.patch`与短模块将CONTROL／legacy格式变量的原生fallback交给原worker，保持原进程引用、hint身份、预算及单次期限回复。`prepare_getter_fault.py`只为私有非Windows源启用原PID缓存和定向stub等待；不作为runtime或Windows实机证据。内部AppState／动态status、完整预算与普通默认门槛仍保持。

2026-12-12 最新切片：[格式元数据的锁与首次复制](../../../docs/testing/results/2026-12-12-terminal-format-observation.md)。`format-observation.patch`补漏掉的current-path scoped锁，路径／command借用值在首次复制前准入。完整原生getter隔离、动态预算、Windows及普通默认仍待完成。

2026-12-08 最新切片：[legacy只读格式owner](../../../docs/testing/results/2026-12-08-terminal-legacy-format-owner.md)。真实AUTH后的原生只读格式现在带独立8项来源／2s期限并复用固定worker，保留结果租约、4个真实CONTROL共存及64KiB paste。显式验收pin推进，普通默认仍关闭；CLI列表前端、raw checked／内部native／动态格式与Windows仍待闭合。

前轮：[typed展开与副作用边界](../../../docs/testing/results/2026-12-08-terminal-checked-expansion.md)。`format-expansion.patch`在设置选项／环境、shell展开和条件分支前检查typed结果；CONTROL-owned复用4项作业，格式交接失败不本地重放。验收profile pin更新到当前Windows产物，普通默认仍关闭。无owner／内部AppState／动态格式及若干producer与Windows门槛仍待闭合。

前轮：[CONTROL格式作业及原生慢脚本回归](../../../docs/testing/results/2026-12-08-terminal-format-jobs.md)。`format-tasks.patch`在原解释器接4项有界作业／Main观察，不重放`#()`；真实双pane probe验证慢脚本期间其他pane继续capture／input／control。

2026-12-07 最新切片：[Main capture／native resize记录](../../../docs/testing/results/2026-12-07-terminal-main-operations.md)。`prepare.py`包含固定补丁及新增短模块；候选首帧／viewport／关闭政策使用原pane writer异步resize，捕获忙时延后同一原owner。正常无标签默认仍关闭。`prepare_resize_fault.py`只生成独立测试源，原native调用前延迟900ms；同Session实际发现的后台pane由私有arm文件指定。用该产物设置`ASD_V2_RESIZE_FAIR_BACKEND`，运行`TestV2SlowBackgroundResizeKeepsSiblingCaptureAndInputResponsive`；不用它作为runtime或资源RSS基线。原生copy键／复杂格式／CONTROL完整producer计费与Windows仍有明确门槛。

2026-12-05后续：[自动checkpoint／接管ACK合同](../../../docs/TERMINAL_TRANSPORT_SYNC.md)及[实际记录](../../../docs/testing/results/2026-12-05-terminal-automatic-checkpoints.md)接通可选4096 `view-notify-v1`、metadata到期与无回显输入的取屏边界。正常入口仍不注册；下文历史切片的“当时未接通”保留，不把本轮当完整base／行delta／Windows验收。

`prepare_endpoint_fixture.py --view-notify`要求`--capabilities`，仅私有注册构建才公布该位。对应本机回归使用`ASD_V2_NOTIFY_BACKEND`指向私有产物，运行`TestNativeViewNotification*`／`TestNativeNotifiedNoEchoInput*`。本轮候选使用clipboard spy，未触碰系统剪贴板。

正常source与私有注册fixture必须使用**不同Cargo target目录**并分别冻结产物，不能在两棵mtime不同的相同package源之间共用debug target后直接复制同名psmux。已有一次缓存返回候选产物，被正常入口门禁拒绝；独立重建后验证不广播、不注册v2。旧故障角色保留冻结来源，不能覆盖为一个新产物后称所有故障注入仍有效。

本目录传输／容量模块为ASD独立MIT实现；snapshot.rs适配固定psmux投影并保留原MIT版权与许可。固定psmux源及许可证沿 [compact-v1](../psmux-compact-view/README.md)。不复制 iTerm2 源码，不改变依赖版本或用户正在使用的 runtime；运行身份候选仅为已有windows-sys启用Cryptography编译feature，Cargo.lock保持。

**当前阶段 A1 已实现**：按实际 parser 身份／保守修订号／尺寸缓存 rows_v2；复制冻结不受背后 live 输出修订影响；非可见通知排空不使格数据失效；compact 接收者按完整可见投影抑制重复推送。旧 legacy 表示、完整错误及 clipboard 不参与重复抑制。仍有 metadata／layout 字符串工作，A2回复子系统已有准入／计费／有限writer批次，完整全池、可靠事件、v2协商与行增量尚未接入，不能因目录名称宣告新协议可用。

准备全新目录：

```sh
python3 -B tools/experiments/psmux-transport-v2/prepare.py \
  --archive /isolated/psmux-source.zip --destination /isolated/new-source
cargo build --manifest-path /isolated/new-source/psmux-alpha.1/Cargo.toml \
  --locked --offline --bin psmux
cargo test --manifest-path /isolated/new-source/psmux-alpha.1/Cargo.toml \
  --locked --offline -p vt100-psmux --test asd_view_revision
```

`source-manifest.json` 记录 archive、两个 patch、模块、完整源文件及未改 Cargo.lock 的摘要。不要对已有源目录覆盖应用。固定 archive 缺少部分上游 cfg(test) 文件，因此不以 `cargo test --lib` 作为该 archive 的门禁；独立 integration target 与下述正常依赖 harness 均使用真实固定 parser。

缓存／可见投影测试可在另一个新临时目录建立 Cargo.toml（绝对路径换为实际候选）：

```toml
[package]
name = "asd-view-work-contract"
version = "0.0.0"
edition = "2021"
[lib]
path = "/isolated/new-source/psmux-alpha.1/src/view_work.rs"
[dependencies]
serde = { version = "=1.0.229", features = ["derive"] }
serde_json = "=1.0.151"
vt100 = { package = "vt100-psmux", path = "/isolated/new-source/psmux-alpha.1/crates/vt100-psmux" }
```

然后 `cargo test --offline --manifest-path /isolated/harness/Cargo.toml`。冻结／关闭实际 PTY 探针与兼容语义：

```sh
python3 -B tools/experiments/copy-frame-review/probe.py \
  --binary /isolated/new-source/psmux-alpha.1/target/debug/psmux \
  --frozen-only --output /isolated/frozen.json
ASD_COMPACT_BACKEND=/isolated/new-source/psmux-alpha.1/target/debug/psmux \
ASD_COMPACT_DENSE=1 go test ./internal/terminal -run '^TestCompactActualBackend$' -count=1 -v
```

`ASD-VIEW-WORK ; display-message -p ASD-WORK-UNSUPPORTED` 是认证后的只读短连接诊断；只含计数与已缓存字节，不 attach／输入／采集正文。视图全部移除时释放缓存；原 backend/shell 保留。缓存最多 4 项／8 MiB，每项最多 2 MiB，Weak parser 身份拒绝地址复用，饱和修订号不命中。完整发送池门禁仍属阶段 A2/B。

异常slot剪枝还须归还计数；以下抽取候选实际slot函数，链接真实compact/cache/parser模块，在内存中注入poison而不打开socket／剪贴板。必须使用新destination；不会修改候选源：

```sh
python3 -B tools/experiments/psmux-transport-v2/check_slot_cleanup.py \
  --source /isolated/new-source/psmux-alpha.1 \
  --destination /isolated/new-slot-check \
  --target-dir /isolated/cargo-target
```

实际 RED/GREEN、环境失败及原生 Windows 缺口见[实现记录](../../../docs/testing/results/2026-12-03-terminal-transport-implementation.md)。本候选未进入固定 bundle 或发布流程，不改变 updater 的跨 runtime 拒绝／回退边界。

## v2 codec 基础（未接入端点）

本目录 `wire_record.rs`／`wire_message.rs` 是独立的24B信封／有界分片模块；`wire_tests.rs` 可直接rustc测试，`wire_probe.rs`为Go互通的合成pipe peer。后续prepare已复制／注册`wire_record`供显式隔离producer探针使用，`wire_message`仍为独立合同模块；不构成v2协商、可靠事件或delta已实现。集中合同及复测命令见[TERMINAL_TRANSPORT](../../../docs/TERMINAL_TRANSPORT.md)。只有连接层全部门禁通过才应公布能力。

## B native checkpoint生成候选（实际v2服务未接通）

`transport_capture`直接捕获当前真实pane的VT／native copy，`transport_view`只编码Go已消费的schema字段，不先构建legacy layout再剥离。行／metadata共用8MiB owner额度；精确计数后才生成≤2MiB消息，buffer租约转移后逐物理记录借用写出。原VT/history仍为唯一权威，未增加本地parser、输入旁路或自动恢复。

只有隔离backend进程显式设置`ASD_TRANSPORT_PROBE=1`，认证后才处理`ASD-TRANSPORT-SNAPSHOT-PROBE 1 <pane_id>`。它拒绝非当前原pane；成功返回标识行及一条分片View后关闭，不推送／接收输入。fixture binding/backend/pane epochs固定为全字节1/2/3，不能用于真实绑定；该命令不是capability、PERSISTENT v2或默认产品入口。writer有5s无进展／30s总写出限制，producer等待3s、4个未完成探针上限；仍不等于v2公平调度／监督已实现。

```sh
ASD_V2_PRODUCER_BACKEND=/isolated/cargo-target/debug/psmux \
  go test ./internal/terminal -run '^TestProducer(ActualPane|Bridge)' -count=1 -v
```

Go夹具只为自己的临时backend设置开关，原shell PID与非export变量用于检验身份连续；无用户会话／编辑器／剪贴板操作。实际证据、完整build边界及Windows待验见[生成链报告](../../../docs/testing/results/2026-12-04-terminal-native-checkpoint-producer.md)。

### B 真实运行身份（服务仍未接通）

同一个opt-in桥支持`ASD-TRANSPORT-SNAPSHOT-PROBE 2 <pane_id>`：OS随机生成binding与backend实例epoch，pane epoch懒绑定原QueuedPaneWriter。copy冻结、resize、View关闭和delivery tracker detach不更换它；respawn／heal换writer才换生存期。候选值在原connection worker生成，不在server主循环调用随机API，也不在普通v1启动时创建新tracker／线程。默认Sink不能声明native身份。

返回固定长度标识行，带三个canonical非零epoch，再送同scope完整View。ScopeCell共用pool、先计费后分配，只有完整编码后才发布；Go从已认证header取得预期身份，不从终端JSON自身学习身份。版本1桥保持原fixture字节；两者都不授予输入权限，不是PERSISTENT v2、base能力或Session/Run／删除校验已完成。

Windows沿已有windows-sys0.61.2直接调用BCryptGenRandom系统provider；Unix本机探针用`/dev/urandom`。失败静态拒绝，不降级时间／PID／固定ID；不把Linux早期启动随机源条件或Windows API调用视为本轮已实测。新prepare manifest分别记录锁未改和新增Windows feature，避免把编译配置变化说成完全没变。

```sh
ASD_V2_PRODUCER_BACKEND=/isolated/cargo-target/debug/psmux \
  go test ./internal/terminal -run '^TestProducerNativeRuntimeEpochs' -count=1 -v
```

真实Unix夹具因固定upstream的string-command respawn走Windows shell查找，使用明确`session:.%pane`、empty→配置default-shell重生路径；不补丁修改该启动器，不把此路径称为Windows respawn验证。身份、旧格式／资源及剩余门禁见[运行身份报告](../../../docs/testing/results/2026-12-04-terminal-runtime-identities.md)。

## A2 回复子系统（全局预算未闭合）

实际runtime补丁注册`reply_flow`／`reply_payload`／`reply_line`：混合新旧4视图、4未结束短查询，每client 64 capture；回复按String.capacity加对象计费，保留池32MiB／每client 8MiB；写出结束前不归还。writer不阻塞等待producer，每批最多8条／约2ms后检查push；阻塞OS write仍可超过该调度预算。旧表示／LF保持，失败不截断。native one-shot失败停止剩余链，CONTROL沿原error sentinel，CLI dump-state拒绝非零退出。

```sh
rustc --edition 2021 --test tools/experiments/psmux-transport-v2/reply_tests.rs -o /isolated/reply-tests
/isolated/reply-tests --test-threads=1
ASD_WRITER_BACKEND=/isolated/cargo-target/debug/psmux \
  go test -race ./internal/terminal -run '^TestWriterBackend' -count=1 -v
```

`ASD-REPLY-WORK ; display-message -p ASD-REPLY-UNSUPPORTED`只给认证后的有界结构计数。producer构建、共享push、cache、directive、旧CONTROL临时副本还未统一计费；不能称全传输池32MiB或RSS门禁通过。v2模块尚未注册。具体RED／GREEN和错误探针前提见[A2报告](../../../docs/testing/results/2026-12-04-terminal-writer-budgets.md)。

`candidate.patch`保留固定上游删除／context字节（含原有行末空格）；窄`.gitattributes`规则只排除此patch数据的blank-at-eol误报，`prepare.py`独立拒绝每条新增源行的尾随空白，再检查补丁、依赖和短模块。不得用此规则豁免新增产品源。

## A2 共同保留池／layout编码（全池仍未闭合）

`transport_memory`将reply／共享frame／row cache／去重signature及layout编码buffer纳入同一32MiB capacity池；Arc payload只计一次，reply传共享引用。`capture_text`增长前同时收费旧／新buffer，layout至多8MiB减4KiB，finish失败不发布prefix／不缓存partial rows。此为legacy producer内存边界，不提高2MiB记录限制；只有legacy超额则只拒绝legacy表示，typed资源错误不退出原backend。

只读 `ASD-MEMORY-WORK ; display-message -p ASD-MEMORY-UNSUPPORTED` 提供有界结构计数。snapshot临时Vec／String、组合metadata、其他临时副本／队列节点／directive及主循环capture工作预算仍未闭合；32MiB计费不等于进程RSS或完整目标通过。见[新证据](../../../docs/testing/results/2026-12-04-terminal-shared-memory.md)。122文件manifest与早期118／112文件证据分别保留。

公共纯内存回归（须新destination；使用prepare产出的固定source，串行测试避免全局池测试互相干扰）：

```sh
python3 -B tools/experiments/psmux-transport-v2/check_memory.py \
  --source /isolated/new-source/psmux-alpha.1 \
  --destination /isolated/new-memory-check --target-dir /isolated/cargo-target
```

harness链接实际prepared模块／parser，固定依赖并使用locked offline测试；sources.json记录产品模块与fixture摘要。包含共享池压力／最后owner归还、reply不复制画面、有界capture与旧cache／compact／reply合同，不采终端内容，不构成Windows或RSS验收。

## A2 fast-layout typed副本

`snapshot.rs`保留真实parser锁内一致投影、palette／原生格宽／链接／copy语义。`snapshot_memory`以一个可变租约为普通Vec／String收费，单owner8MiB并纳入共同32MiB池；扩容先预留旧＋新，失败不返回partial，所有数据先析构再归还。cached rows且不需content时零typed副本，不新增线程／任务／轮询。metadata诊断仅增snapshot容量计数。

上述`check_memory.py`现在包含typed合同；实际backend新增长URI repeated-run拒绝／原PID后续输入测试。126源成员与旧122／118／112证据分开；完整A2、v2与Windows仍未完成。见[本轮报告](../../../docs/testing/results/2026-12-04-terminal-snapshot-budget.md)。

## A2 组合／metadata编码

`frame_text`提供兼容String及leased buffer的append接口和借用式转义；`frame_json`将serde输出直接写入有界buffer，固定4B UTF8桥接保证分割／坏字符／半字符不会发布前缀。组合scratch活动期间复用，无View下一tick释放；不消费的完整cache只保留来源布尔，仍须seen-full及version验证。

既有公共memory工具已含这些合同；130源成员与旧126／122／118证据分开。源格式展开／metadata cache／overlay及其他队列／主循环预算仍待闭合，未宣告v2。见[本轮报告](../../../docs/testing/results/2026-12-04-terminal-metadata-buffers.md)。

## A2 push拒绝锁存

`view_slot`保留正常latest快照合并，但首个source-controlled producer终止拒绝不可被好帧或其他拒绝覆盖；取出后仍封闭。实际writer在记录边界优先写出拒绝后关闭该客户端，I/O不持slot锁；reader停止后续新命令，不撤销或重放已进入native的工作。没有新线程、轮询或队列，旧clipboard仍不是可靠事件。

`check_slot_cleanup.py`现在也运行实际函数的错误覆盖、1000快照混合表示／单次wake及poison释放回归；`check_memory.py`包含封闭／正文文字不冒充记录／短写及锁外I/O合同。132成员源／native拒绝EOF及500×200 healthy compact隔离见[本轮证据](../../../docs/testing/results/2026-12-04-terminal-failure-slots.md)。reply其他终止类型／全来源首因仲裁、完整A2及v2仍待完成，默认runtime／updater不变。

PERSISTENT [后续终止协调](../../../docs/testing/results/2026-12-04-terminal-outcome-arbitration.md)将reply／push／writer队列拒绝汇入同一首因，Allowance一次Weak绑定／丢失后closed；保留frame-limit与资源拒绝区分，8KiB单行预留含LF。实际无push首帧时的2297253B frame-limit会发一次后EOF；旧请求ERROR、one-shot／CONTROL不扩大。全池／v2事件／credit／delta／Windows仍未完成；Rust共享池合同须串行执行。

## v2 JSON结构预检（仍未接端点）

`wire_json`／`wire_json_text`借用扫描完整payload，不构造DOM／Row／Run／解码字符串；`JsonDecoder`在JSON错误后释放两组装槽并封闭。独立`json_probe`默认逐次inspect合成输入，`--records`才验证真实24B信封／失败关闭；都无PTY／host I/O，不由prepare注册，不是已发布runtime。完整schema／typed容量和密集报价校准仍待完成，合同见[TERMINAL_TRANSPORT_JSON](../../../docs/TERMINAL_TRANSPORT_JSON.md)。

```sh
rustc --edition 2021 --test tools/experiments/psmux-transport-v2/json_tests.rs -o /isolated/json-tests
/isolated/json-tests --test-threads=1
rustc --edition 2021 tools/experiments/psmux-transport-v2/json_probe.rs -o /isolated/json-peer
ASD_V2_JSON_BINARY=/isolated/json-peer go test ./internal/terminal/wirev2 -run '^TestJSON' -count=1 -v
```

test-only全局allocator统计要求串行；不是产品unsafe allocator或新依赖。来源／实际结果见[本轮报告](../../../docs/testing/results/2026-12-04-terminal-json-preflight.md)。

## typed视图合成producer

`view_probe.rs`仅独立生成公开完整view schema fixture并调用实际信封／分片模块，运行无PTY／socket／用户I/O；不是psmux生产encoder，也未由prepare注册。Go严格typed schema／容量租约及owner合同见[集中规范](../../../docs/TERMINAL_TRANSPORT_VIEW.md)，实际源／构建／未验收范围见[报告](../../../docs/testing/results/2026-12-04-terminal-typed-views.md)。

```sh
rustc --edition 2021 --test tools/experiments/psmux-transport-v2/view_probe.rs -o /isolated/view-tests
/isolated/view-tests
rustc --edition 2021 -O tools/experiments/psmux-transport-v2/view_probe.rs -o /isolated/view-peer
ASD_V2_VIEW_BINARY=/isolated/view-peer go test ./internal/terminal/wirev2 -run '^TestViewRust' -count=1 -v
```

native编译与Windows交叉构建均不建立新runtime能力；输入／事件schema、消费credit和delta应用仍须接入实际端点验证。

## capability／bind合同候选

`transport_capability.rs`固定feature白名单及完整base；`transport_bind.rs`借用式typed小控制schema沿固定Serde1.0.229／JSON1.0.151，`handshake_probe.rs`只作stdio合成peer。未由prepare注册到psmux，无AUTH服务／PTY或新能力广播；不能把formatter输出当runtime已实现。Go只读probe也未接默认Dial。

独立crate须复制这些源、wire_record/message/json及对应text／tests模块，并按原Cargo.lock的版本校验依赖；本次冻结Cargo.toml／lock和完整命令范围见[报告及证据](../../../docs/testing/results/2026-12-04-terminal-capability-binding.md)。`ASD_V2_HANDSHAKE_BINARY`启用Go真实进程互通；Rust tests含allocator统计，使用`--test-threads=1`。规范沿[绑定合同](../../../docs/TERMINAL_TRANSPORT_BINDING.md)，不是新bundle或Windows验收。

## Native writer完成凭据（未由v2 dispatcher调用）

`delivery_ledger`只证明原pane writer消费位置和native结果。`PaneInputSink.begin_delivery`预留凭据，结束同一串行操作时`finish_delivery`在原队列放fence；零queued item不冒充Win32直达成功。每跟踪范围32项，慢消费者及尚未消费的fence都保留额度；超时不重放或取消native调用。原主循环只可非阻塞读取ticket结果，不能同步等待或每键起任务。

Tracker首次使用才创建；`end_delivery_tracking`仅由最后一个跟踪使用者调用，撤销旧guard并有序detach。后续范围在原FIFO排空后沿同一inner继续，native真实错误不会被清空。旧客户端不为未使用的回执常驻新tracker；原mpsc payload／完整credit预算仍未闭合，不能宣告input-receipt能力。

```sh
python3 -B tools/experiments/psmux-transport-v2/check_native_delivery.py \
  --source /isolated/new-source/psmux-alpha.1 \
  --destination /isolated/new-delivery-check --target-dir /isolated/cargo-target
```

该测试工具会在Unix创建一个测试自有`/bin/sh -i` PTY，持续排空输出、验证原PID／非export变量和正常退出；另用受控sink／injector驱动实际队列及paste回退函数。不是Windows API／实体终端证据，不操作用户会话。harness registry依赖须逐个匹配固定Cargo.lock，产品依赖不改。初次退出／空间失败、强制清理及最终通过分别保留，见[报告](../../../docs/testing/results/2026-12-04-terminal-native-input-receipts.md)。

### 跟踪范围的native payload容量

`native_payload`在原queue的delivery tracking启用时，为字节副本／移交String预付全局池容量；含queued与实际native调用，原writer共享64 payload owner／256KiB防御包络。Box与buffer一同保留，旧／新范围不能重复使用尚在native调用中的额度；coalesce先付峰值，失败保序分开写。拒绝后封闭本范围fallback，新范围必须显式建立，不自动重发。原native首因存在同writer共享slot，较晚的QueueAdmission不能掩盖它。

仍用上述memory／native工具，包含blocked write、paste与fallback、scope更替、另一writer进展、关闭／丢ticket及真实Unix PTY。它不是实际v2请求credit或release保留；未追踪legacy、channel／上游分配与原handler I/O错误隔离仍待完成。原closed allocation扩展固定metadata，有增加的常驻字节，不能因pool归零宣称整个Run归零。见[本轮证据及上线门禁](../../../docs/testing/results/2026-12-04-terminal-native-payload-budget.md)；不启用服务／默认入口或发布。

## 原连接同步输入隔离候选

`input_operation`沿固定psmux MIT路径整理五类输入，不改键编码；`input_observation`只记录当前dispatch的静态同步首因；`input_origin/request`按原PERSISTENT owner保留目标与准入。64节点／3s／原8MiB共享份额只是legacy ingress防御，不是v2 credit或native完成。正常关闭保留旧排空，硬失败锁存撤权；只读取屏的资源拒绝也必须先发布再关闭。

正常prepare不含故障开关。只在测试自有source／backend里用以下工具复制、校验全部源成员，并注入单次真实mpsc SendError或受控handler BrokenPipe；它不替换原native writer，不进入runtime profile，不能对用户会话运行。

```sh
python3 -B tools/experiments/psmux-transport-v2/prepare_input_fault.py \
  --source /isolated/prepared/psmux-alpha.1 --destination /isolated/new-input-fault
# 在新目录按固定lock离线构建psmux；然后仅供测试环境启用：
ASD_INPUT_FAULT_BACKEND=/isolated/fault-target/debug/psmux \
  go test ./internal/terminal -run '^TestInputOriginFailureIsVisibleAndKeepsOriginalShell$' -count=1 -v
```

memory／native工具覆盖owner满池、expiry、旧View终止及已知native首因；真实Go测试覆盖五类请求／六种入口×两种同步错误及mixed legacy peer／原shell身份。异步native投递、Win32记录、whole-operation／release、实际v2 input/event/credit仍未接通，不把这些测试当Windows现场验证。见[证据与限制](../../../docs/testing/results/2026-12-04-terminal-input-origin-isolation.md)。

## Stateful绑定／checkpoint服务候选

`transport_endpoint{,_io,_rpc}`在原连接worker和Main上实现有状态native绑定／同捕获首屏、显式ACK与下一checkpoint。正常prepared只编译模块，不接受PERSISTENT v2或公布base；`prepare_endpoint_fixture.py`仅在新测试副本的原AUTH成功后注入注册，不替换任何服务逻辑。Go `OpenPSMuxV2View`未接默认Dial／UI，没有input／Agent readiness／本地Run授权。

```sh
python3 -B tools/experiments/psmux-transport-v2/prepare_endpoint_fixture.py \
  --source /isolated/prepared/psmux-alpha.1 --destination /isolated/new-service-fixture
# 正常与fixture使用不同target；复用相同包的target曾得到错误缓存产物。
cargo build --offline --locked --bin psmux \
  --manifest-path /isolated/prepared/psmux-alpha.1/Cargo.toml --target-dir /isolated/normal-target
cargo build --offline --locked --bin psmux \
  --manifest-path /isolated/new-service-fixture/psmux-alpha.1/Cargo.toml --target-dir /isolated/service-target
ASD_V2_NORMAL_BACKEND=/isolated/normal-target/debug/psmux \
ASD_V2_SESSION_BACKEND=/isolated/service-target/debug/psmux \
  go test ./internal/terminal -run '^TestEndpoint|^TestV2ViewCancellation' -count=1 -v
```

必须运行正常包不注册／不宣告和fixture实际bind两个对照，不能只看cargo exit 0／source manifest。当前服务只按请求发完整checkpoint、活动原pane及有界Main等待；control／健康监督已有局部候选，input/event、完整credit／公平调度与自动推送／delta仍未接通。6s实际Unix idle只验证候选路径，不关闭Windows纯闲置；完整证据和兼容边界见[报告](../../../docs/testing/results/2026-12-04-terminal-stateful-binding-service.md)。

### B 控制／画面实际调度（仍不注册生产入口）

`transport_endpoint_runtime`在原认证socket保留reader并启动一个固定writer，异步等待原Main的capture结果；64固定小控制槽与单个view按物理片轮转。新`ping/pong`验证binding／request／nonce，不归还view额度或延长ACK；checkpoint_result必须含binding。Go已有固定收发及控制监督候选；正常base／selector仍关闭。

测试工具可额外指定`--capture-delay-ms 900`（0..5000），只在fixture的实际Main后续capture入口注入等待。它不替换VT／服务／scope、不开产品环境开关；必须保存source manifest并与无延迟service／正常包分别构建。先等待构建终态，复制完成再清理package；有依赖的复制／clean不得并行。可复用依赖缓存但不同fixture必须明确clean psmux package，保持可执行文件basename `psmux`。

```sh
ASD_V2_SESSION_BACKEND=/isolated/service/psmux \
ASD_V2_CAPTURE_DELAY_BACKEND=/isolated/delay/psmux \
  go test ./internal/terminal -run '^TestEndpoint' -count=1 -v
```

原样本／分阶段范围见[调度报告](../../../docs/testing/results/2026-12-04-terminal-control-view-scheduling.md)。它证明Main等待不堵住控制，不证明慢socket无队头阻塞、全部input/event公平性或Windows原生稳定。

`check_endpoint_wake.py --source /isolated/prepared/psmux-alpha.1 --destination /isolated/fresh-wake-check`仅链接实际state/wake、pool与wire模块，检查迟到通知引用的额度生命周期；RPC布局是明确占位，不测试原认证／VT／RPC。早期旧state可复现RED，修复版最后通知引用销毁才归还额度，不用连接关闭冒充释放完毕。

### B 后端绝对期限（仍不注册生产入口）

`transport_endpoint_watch`为每活动候选连接增加一个固定监督任务，ACK／capture／逻辑view期限不等待空control队列或阻塞Write返回。真实结果通道的完整Reply先接管到State才退休capture期限，Cell元数据单独就绪不算完成；原Reply租约转移，不复制整帧。所有socket输出仍由原writer执行，按记录边界尽力报告首因；撤权、对端获知、原I/O退出和资源回收分别核对。

fixture新增`--control-delay-ms 5`（0..100，原control记录完整写出后暂停）及`--publish-delay-ms 4000`（0..4000，实际Main设置Cell后、结果发送前暂停）；原`--capture-delay-ms 4000`仍只暂停实际Main捕获。没有产品环境开关、不替换原服务／AUTH／VT，各角色独立manifest与产物。设置对应`ASD_V2_CONTROL_DELAY_BACKEND`、`ASD_V2_PUBLISH_DELAY_BACKEND`、`ASD_V2_CAPTURE_TIMEOUT_BACKEND`后运行`TestEndpoint`真实后端回归。

`check_endpoint_deadlines.py --source /isolated/prepared/psmux-alpha.1 --destination /isolated/fresh-deadline-check`链接实际state/watch/IO/Cell及pool，RPC和Reply布局明确为占位；使用真实loopback Output验证阻塞时撤权／限时返回、旧ACK期限退休及所有waiter唤醒。它不是原AUTH／Main／VT或Windows测试，也不是30s完整发送／OS工作集门禁。实际链路与剩余范围见[后端期限报告](../../../docs/testing/results/2026-12-04-terminal-backend-deadlines.md)。

### B 同锁终态提交

`Shared.transition`只接管终止状态操作：在原State锁下观察错误即锁存、closed，再释放／唤醒；closure不做阻塞I/O，普通请求拒绝作为值返回。reader／writer／supervisor统一使用，锁外I/O结果先finish再清理。正常EOF与晚到结果不能覆盖已有终态；每个新view片段的准入也检查closed，已开始Write不冒称已取消。

fixture的`--finish-delay-ms`和`--watch-poll-delay-ms`均0..1000ms，仅扩大原线程交接窗口；实际pane重建／Main capture和原解析器分别产生原错误，不注入伪造错误。设置`ASD_V2_FAILURE_RACE_BACKEND`（900／300ms）与`ASD_V2_INGRESS_RACE_BACKEND`（capture4000ms、finish1000ms、watch100ms）后运行`go test ./internal/terminal -run '^TestEndpoint.*Handoff$' -count=1 -v`。原未注册runtime不含这些延迟。

同一`check_endpoint_deadlines.py`加`--probe failure`改用实际Shared的EOF／首因／迟到操作与非终止结果回归，RPC布局仍是占位，不是native证据。两条实际认证控制连接的RED／GREEN、最终全量及Windows边界见[报告](../../../docs/testing/results/2026-12-04-terminal-endpoint-first-cause.md)。

## 原live程序事件来源（完整base仍未启用）

`event_source`在原VT已完成OSC52写语义处获取有界意图，原writer持有其生存期；`event_payload`验证并规范编码，`event_slots`持64项／256KiB独立消费额度，`event_rpc`由原Main安装来源，`event_send`用同连接原writer按物理记录发送。copy snapshot不复制observer；live parser重建继承、writer替换撤权。旧legacy槽继续其原语义，不承诺跨版本全局OS恰好一次。

首屏ACK后显式订阅，只在实际安装／确认后投递；`received`不返消费额度，`consumed`及原Write返回才退休。首次策略关闭可沿同binding明确重试。不会把订阅解释成host剪贴板权限，不新增原始OSC穿透／查询。完整规范见[事件合同](../../../docs/TERMINAL_TRANSPORT_EVENTS.md)，本轮[实际证据](../../../docs/testing/results/2026-12-04-terminal-program-event-source.md)。

对冻结准备源码运行纯codec／信用探针：

```sh
python3 -B tools/experiments/psmux-transport-v2/check_event_contract.py \
  --source /isolated/new-source/psmux-alpha.1 --destination /isolated/new-event-check
```

真实Unix pane测试使用`prepare_endpoint_fixture.py`构建的私有注册版本，不能指向用户runtime：

```sh
ASD_V2_SESSION_BACKEND=/isolated/private-entry-build/psmux \
  go test ./internal/terminal -run '^TestEndpoint(ProgramClipboard|Event)' -count=1 -v
```

6206b30阶段仅通用decoder可在测试接收Event；后续Go候选已接SubscribeProgramClipboard／NextEvent／ConsumeEvent、严格typed owner和60＋4本地准入，仍不调用host剪贴板。UI代次、显式yank及Win32副作用、完整v2输入／credit／慢sink／delta与Windows门禁仍未完成，正常runtime入口继续关闭。


## 首条v2实际text投递

[协议及未完成门禁](../../../docs/TERMINAL_TRANSPORT_INPUT.md)固定paid assembly、分片控制交接、原Main／pane-writer及native fence；原首字节期限不得因InputStart重置。只在隔离注册入口选择input feature；正常能力广播与Go默认Dial仍关闭，Go现有View API只选base。完整sender credit、统一输入／UI／host／delta／Windows继续推进。

```sh
python3 -B tools/experiments/psmux-transport-v2/check_input.py \
  --source /isolated/prepared/psmux-alpha.1 \
  --destination /isolated/input-check --target-dir /isolated/cargo-target
```

checker选择固定产品Cargo.toml的base64／Serde依赖，并核对全部registry name/version/checksum；实际schema／assembly／ledger／payload用合成reader，不模拟AUTH或PTY。`check_native_delivery.py`继续抽取原队列／remainder，事件来源显式不执行（意外访问失败），不是完整runtime模拟；Go原生服务用例另沿真实AUTH／Main／VT。`check_endpoint_deadlines.py`的10s首片交接回归使用真实Socket/loopback，RPC/input布局占位不作生产尺寸或输入执行证据。

后续[Go文本发送／退休信用](../../../docs/testing/results/2026-12-04-terminal-input-credit-client.md)新增显式OpenPSMuxV2Input／SubmitText候选；只读factory仍不授权输入。新实验协议要求独立input_credit，不能与只有结果、没有退休通知的旧隔离构建混用；超时不降级重放。Source／normal入口与完整键盘、UI、release、A2、delta、Windows门禁保持。控制Write5ms延迟的实际服务与Go net.Pipe所有权／30项满载分别复测，不以小规模验证当长时性能或Windows接受。

[通用按键后续](../../../docs/testing/results/2026-12-04-terminal-key-dispatch.md)复用PlanKey，通过key／keys单token接原Main与live pane模式；共享text的有界sender／fence／信用。普通／应用光标两组公开raw reader字节对照与合成peer分列；不读取剪贴板、不合成物理Win32记录。Windows直达完成凭据、paste／UI、全池／delta及阶段D仍未完成，正常入口保持关闭。

[整次paste后续](../../../docs/testing/results/2026-12-04-terminal-paste-dispatch.md)通过原Main／Paste handler取得live mode／route，预付至多两块及共享工作区，不抬单块上限。原队列及partial inject fallback用受控替身验证，Windows记录预算在原实际结构旁断言，不新增SDK feature。Go API不读取剪贴板，UI PasteMsg／host与按键直达、全池／delta及Windows仍待接通；正常入口不注册。

[KEY_EVENT后续](../../../docs/testing/results/2026-12-04-terminal-console-key-delivery.md)把已有记录API接原worker／fence，wire不变；只对成功部分写推进未写记录，失败／未知不整键补发。`check_console_input.py --source /isolated/prepared/psmux-alpha.1 --destination /isolated/console-api-check`提取真实helper与记录构建，API／布局查询为惰性替身，不执行Windows；相邻原队列checker才验证作业／receipt。legacy bool、控制事件／ETX与Windows完整门禁单列，不宣称全部原生输入完成。

原中断router观察检查：`python3 -B tools/experiments/psmux-transport-v2/check_console_interrupt.py --source FINAL_PREPARED_SOURCE --baseline PREPARED_SOURCE_AT_9d7fc71 --destination FRESH_OUTPUT`。baseline须按该提交的固定ZIP／patch／模块另行prepare，不覆盖当前源。该工具保留原MIT notice，直接抽取原helper与observed helper，以惰性Win32／进程快照替身检查调用／模式分支、legacy差分；不是实际Windows模式、PID、console事件或Agent验证。原队列检查另覆盖路由／ETX FIFO、关闭后不开始ETX和owner回收，详见[报告](../../../docs/testing/results/2026-12-04-terminal-interrupt-delivery.md)。

[mode准备后续](../../../docs/testing/results/2026-12-04-terminal-mode-preparation.md)经原worker query、同一个Request Box回Main重验再native交接，不新增线程／socket。`prepare_endpoint_fixture.py --mode-query-delay-ms 900`或`4000`仅在隔离复制源强制准备gate并延迟原worker API，Unix仍返回原平台None；测试真实AUTH／Main／FIFO与Go期限，不模拟Windows模式／信号。正常源Windows gate只作用显式v2候选，legacy及正常注册规则不变。


[输入调度后续](../../../docs/testing/results/2026-12-04-terminal-input-scheduling.md)：原固定supervisor独立交接Main descriptor，writer不负责dispatch；capture仍等旧view owner，首屏ACK／输入屏障与同连接顺序保持。`prepare_endpoint_fixture.py --mode-query-delay-ms 0 --mode-handoff-delay-ms 150`复现早query／晚Box；`--view-return-delay-ms 900`或`4000`在完整view字节后暂停原Write调用返回，不伪装为真实socket慢写。所有注入仅限新测试副本。`check_input_poll.py`验证原方法按seq汇合；`check_input_dispatch.py`验证原选择／take函数的owner与顺序，惰性布局替身不作native或认证证据。正常服务、base及默认Go/UI不因此开放。

[Go排空观察](../../../docs/testing/results/2026-12-04-terminal-input-drain.md)不更改Rust／wire，复用9d881fa固定fixture与runtime；DrainInputs捕获原Input owner并等最终结果／credit／Write完成，不是server新命令或全局停写。观察者取消与原输入分别处理；UI先停止接管的合同及完整基础／资源／Windows门禁继续。

[UI回执屏障](../../../docs/testing/results/2026-12-04-ui-native-input-drain.md)是Go workspace的可选InputDrainConnection接点，复用原writer和generation，不改变Rust／wire或注册生产v2。Model的copy／mouse等能力替身只验证排空位置，不声称这些原生命令已实现。Go核心／原pane证据分列，完整UI runtime与Windows门禁保持。

[有序viewport后续](../../../docs/testing/results/2026-12-05-terminal-viewport-ordering.md)以独立`viewport-v1`接原client-size／native resize，同一输入seq与credit，结果为applied实际尺寸，下一新epoch checkpoint＋ACK前不接新输入。`prepare_endpoint_fixture.py --native-write-delay-ms 1500`仅在隔离复制源暂停公开Z的原write，并写无正文的开始／完成标记；设置`ASD_V2_VIEWPORT_DELAY_BACKEND`运行前序native屏障回归。无新产品环境开关，原Main同步resize／parser锁与Windows实机门禁仍开放，正常selector／base不启用。

[copy-state后续](../../../docs/testing/results/2026-12-05-terminal-copy-state.md)以独立bit128接12类原复制状态，内部feature用16位而线上仍规范字符串；共用input seq／credit及Mutation前序屏障，结果applied与PTY written分开。`prepare_endpoint_fixture.py --native-write-delay-ms 1500 --copy-prefix-bypass`仅制作明确的复制前序屏障负控；正常源及其他角色不豁免，manifest保存该标记。`ASD_V2_COPY_DELAY_BACKEND`应指向无bypass的1500ms原write夹具。通用wheel／mouse、copy键位／prompt和yank可靠host仍未完成，正常selector／base保持关闭。

原生mouse前置见[ADR-0097 §4.19](../../../docs/adr/0097-bounded-terminal-transport-and-independent-health.md#419-原生鼠标调用先取得同序完成证据)：原writer有限作业／双路预付／实际计数，不公布mouse feature。`check_native_delivery.py`运行原队列及受控native callback；`check_console_mouse.py`提取原helper并替换外部API，`--legacy-bool-completion`仅临时负控，必须失败，不改变原产品源。真实Windows模式／记录、手势release、wire和UI未由这些探针证明。

原生release预付候选见[ADR-0097 §4.20](../../../docs/adr/0097-bounded-terminal-transport-and-independent-health.md#420-释放预留必须覆盖后续准入层)与[合同](../../../docs/TERMINAL_TRANSPORT_GESTURES.md)。`check_native_delivery.py`覆盖原native队列64项、tracker32项及普通Main4项饱和时的预付查询／激活、scope／关闭／stale与rollback；它不是实际wire Main调度或Windows证明。原生owner及future 4KiB帧／4KiB metadata尚未被Go outbox／receiver／dispatcher消费，mouse feature与默认入口继续关闭。


## 固定验收 runtime 与资源闭合切片（2026-12-07）

见 [ADR-0097 §6.3](../../../docs/adr/0097-bounded-terminal-transport-and-independent-health.md#63-描述符线程栈与固定验收-runtime2026-12-07) 及[实际记录](../../../docs/testing/results/2026-12-07-terminal-resource-runtime-acceptance.md)。`prepare_candidate_runtime.py` 只接受有 manifest 的固定源，生成两处入口改动、无 spy／fault 的完整候选；不要把 `prepare_endpoint_fixture.py --clipboard-spy` 的二进制当交付 runtime。每类 source/target/二进制分别冻结。

`transportv2runtime` 在显式验收构建内选择固定 runtime／updater 摘要，并经普通 OpenTerminal 走 v2；普通无标签发行构建的默认仍不变。`tools/ci/windows-transport-v2.ps1 -RuntimeDirectory ABSOLUTE_DIR ...` 用同份三文件 bundle 与该 tag 实际运行原生身份／完整能力／原 shell 闲置入口；省略参数仍是独立 system-ConPTY 路径。Windows 未执行时只记录 cross-build，不生成或伪造 native update contract。

真实 TCP 背压／零 view 基线／本地表单可分别用 `ASD_V2_SLOW_SOCKET_ROUNDS=5`、`ASD_V2_STARTUP_ROUNDS=5`、`ASD_V2_HOST_BUDGET_ROUNDS=5` 启动对应 `TestNativeKernelBackpressureKeepsSiblingClientResponsive`、`TestNativeWholeViewStartupResourceProbe`、`TestTransportHostBudgetProbe`。`probe_native_threads.py` 只观察它新建的五个 Session，按固定源码编译 `thread_peer.go.txt` 后传入绝对 peer／backend 和摘要；它用 Darwin `ps -M -c` 与 `lsof -Fft`，不是跨平台 OS 计量。

固定源码 ZIP 不含完整 tests-rs。`prepare_upstream_tests.py` 可从官方固定 commit `20aa1d7254ee93f64dafa059ef89341d9767470a` 的摘要固定归档恢复测试输入到新副本；核对 108 份原始文件关系、224 份现有文件不变及十份已存在同字节测试，不覆盖生产代码／锁文件或修改过的测试。恢复输入不等于测试已通过；执行记录必须保留真实失败及后续结果。

`--adapt-for-asd` 另显式应用 `upstream-test-adaptation.patch`，manifest 记录六文件前后摘要；只改测试和原 cfg(test) stub 必需的 Unix 接口，Main `?` 分类回归保留且新增未分类 IO 的负控，500ms 性能门槛不变。准备器补归档不会保留的两个 Windows inline module 空目录；不添加假的测试或 AppState 布局。恢复的 Main 套件仍有原失败及计时失败，不能用 Windows 目标编译替代通过。

跨 Session 原 native Write 停顿探针：从同份固定源另建 `prepare_endpoint_fixture.py --capabilities --native-write-delay-ms 1500`，设置该二进制为 `ASD_V2_CROSS_NATIVE_BACKEND`、`ASD_V2_CROSS_NATIVE_ROUNDS=5`，运行 `TestNativeSlowCallKeepsOtherSessionInputsResponsive` 普通和 race。每轮五个新 Session，一个原 write 暂停、另外四个各 1000 次输入；核对原调用仍未完成及最后原 shell。正常 runtime 没有暂停标记必须失败，不把未建立压力记为公平性通过。没有产品延迟环境开关，原生 Windows API 及 split pane 不由此证明。

2026-12-07：Main 编码隔离（ADR-0097 §6.4）将不变 snapshot 经固定四项队列交给按需单编码线程，再回 Main 复核同一 scope／期限后回复，始终复用原 Box。连接 reader／writer 保持独立；最后 reader 原 join 退出后才退休512KiB请求栈。普通 prepare 不注册 v2，显式 runtime 的三文件／updater pin 随实际重新构建更新；旧候选不能沿 program-only 更新跨新摘要。实际证据与被拒 writer-reuse 候选见[记录](../../../docs/testing/results/2026-12-07-terminal-encoder-isolation.md)。

`prepare_encode_fixture.py --source FIXED/psmux-alpha.1 --destination FRESH --delay-ms 900` 只在新隔离副本的 seq=2 原编码前注入有界暂停；可用 `--delay-ms 0 --control-return-delay-ms 900 --ready-marker` 对照原控制 Write 和 Main handoff。原编码、AUTH、依赖锁不替换。`ASD_V2_ENCODE_DELAY_BACKEND`／`ASD_V2_ENCODE_CONTROL_BACKEND` 激活同 pane 原始字节、同连接 pong、跨 client 与原 join 回收回归；`ASD_V2_ENCODE_WIRE_RETURN_BACKEND` 使用既有4000ms View返回夹具保护原物理Write fence。探针不含产品开关，NativeWritten 不等于 Agent 接受，Windows执行另列。

2026-12-12：CONTROL定时订阅沿[ADR-0097 §6.20](../../../docs/adr/0097-bounded-terminal-transport-and-independent-health.md#620-control-定时订阅使用原作业池并为前台保留容量)使用原4项格式池，每client单在途／全局后台至多2项，保留前台名额；不是新的后台status服务。`ASD_SUBSCRIPTION_BACKEND=ABSOLUTE_CANDIDATE`运行`TestControlSubscription...`，必须使用`prepare_candidate_runtime.py`生成并构建的带AUTH v2 selector候选才能执行兄弟v2 checkpoint；普通prepared binary没有该selector，不能把入口不匹配当成延迟GREEN或产品回归。固定来源、真实通知与剩余边界见[记录](../../../docs/testing/results/2026-12-12-terminal-control-subscriptions.md)。

2026-12-12：Main元数据观察沿[ADR-0097 §6.21](../../../docs/adr/0097-bounded-terminal-transport-and-independent-health.md#621-main-观察忙-pane-时保留未知及原归属不等待-parser)不等待后台parser，原one-shot／鼠标授权与下一次观察保持；命名pane的alternate标志使用实际target。`prepare_metadata_fixture.py --source FIXED/psmux-alpha.1 --destination FRESH`仅在原reader锁内、原`parser.process`之后对公开0x1d暂停900ms，必须设置私有ready路径且命中实际后台pane。`ASD_METADATA_FAIRNESS_BACKEND=ABSOLUTE_FAULT/psmux go test ./internal/terminal -run '^TestBusyBackgroundMetadataKeepsForegroundMainAndInputResponsive$' -count=3`核对前台取屏／输入／控制在暂停结束前完成、原scope／shell、server clipboard一次交付和后台mode恢复；普通runtime不能建立压力，必须作为负控失败。fixture不接真实宿主剪贴板，不能放进bundle。实际失败、owned Main栈和完整复验见[记录](../../../docs/testing/results/2026-12-12-terminal-main-metadata-observation.md)。Windows、内部native查询／status与普通默认门槛保持。

2026-12-12：默认窗格列表沿[ADR-0097 §6.22](../../../docs/adr/0097-bounded-terminal-transport-and-independent-health.md#622-默认窗格列表复用只读作业与完整回复预算)复用原4项格式作业／Main RPC及来源预算，保留默认语法并拒绝完整失败。`ASD_DEFAULT_LISTING_BACKEND=ABSOLUTE_FAULT/psmux go test ./internal/terminal -run '^TestDefaultPaneListingCannotBlockAnotherPane$' -count=3`使用同一metadata夹具，必须在真实900ms原parser持锁及Main marker之间测量前台checkpoint／输入／CONTROL、busy单次拒绝、CLI失败及原scope／shell恢复。`ASD_LISTING_BACKEND=ABSOLUTE_CANDIDATE/psmux go test ./internal/terminal -run '^TestDefaultPaneEnumerationRequiresCompleteBoundedReplies$'`只测受控peer／CLI完整性，不是Windows。正常无fault runtime应无法建立暂停压力。精确产物、源码关系、失败和复验见[记录](../../../docs/testing/results/2026-12-12-terminal-default-listing-fairness.md)；内部native／status、长期状态和普通默认／Windows门槛仍保持。

2026-12-12：内部status/tab #()按[ADR-0097 §6.23](../../../docs/adr/0097-bounded-terminal-transport-and-independent-health.md#623-内部-status-helper-共享作业池缓存与结果持有预算)复用四format worker，后台准入留两前台位；SyncSender2、实际消费前不退job quote，cache64项／128KiB并按TTL回收。`ASD_BACKGROUND_CACHE_BACKEND=ABSOLUTE_NO_FAULT/psmux go test ./internal/terminal -run '^TestNativeBackgroundHelpersReserveForegroundCapacity$' -count=3`用真实status/tab、700ms helper、双私有PTY和200行后台输出验证前台请求、延后第三项及原身份；不需要fault hook，不运行用户配置。原cache／render测试仅适配真实typed channel/drain，完整来源、失败及门禁见[记录](../../../docs/testing/results/2026-12-12-terminal-background-format-budget.md)。其余内部native／格式／长期预算及Windows／默认门槛保持。
