# ADR-0097：真实pane checkpoint生成链

基线 `698f12b`（上轮方案收口）；保留基于 `762b7ab` 的未提交Rust生成候选，本轮补齐并验证。[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)全部A–D仍为目标；**本轮交付是B的生成链候选，不是完整v2端点、用户现场修复或发布**。Windows离线，不连接、不操作用户会话／安装、不推送发布。

## 实际接通的路径

固定Alpha6源码archive SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767` → compact累计patch → 本候选patch／短模块 → 真实psmux AppState／VT／native copy → 有界typed snapshot与metadata → 借用式完整schema encoder → 物理View记录 → 实际TCP → Go Decoder／DecodeView。

- [transport_capture](../../../tools/experiments/psmux-transport-v2/transport_capture.rs)先校验当前原pane，再同步原copy冻结状态；在parser锁内捕获行／真实模式，锁外编码和I/O。保留尺寸、palette、Unicode格宽、OSC8、光标、复制选区／搜索／提示符；squelch期间生成有界空白页，避免泄露尚应隐藏的启动画面。
- [transport_view](../../../tools/experiments/psmux-transport-v2/transport_view.rs)只投影已消费字段，不生成legacy content／窗口树／bindings后再删。先精确计完整JSON长度，超过2MiB在分配编码buffer、发送首片之前拒绝，不能截断。
- 行和metadata共用同一8MiB snapshot owner租约并计入共同32MiB池；metadata字段先析构，承载租约的Snapshot最后释放。encoder buffer完成后连同原租约移动到SharedText，只补固定Arc／Text开销，不为入队再复制全帧；物理writer逐片借用原payload。
- v2 capture只在复制前对每个OSC8目标4096B、累计64KiB检查；不允许的／耗尽的目标保留Some(empty)，防止显式标题被回退当路径。旧Snapshot.capture及legacy表示保持原行为。

验证桥 [transport_capture_probe](../../../tools/experiments/psmux-transport-v2/transport_capture_probe.rs)仅由测试自有backend进程的`ASD_TRANSPORT_PROBE=1`启用，仍先AUTH；每次只捕获请求的当前pane。4个未完成探针额度随排队Request保留，producer等3s；socket写5s无进展／30s总限，完成后关闭。使用全字节1/2/3的公开fixture epochs，**不授予输入权限、不接受输入、不持续推送、不广播能力**。默认关闭已用真实backend验证；不是把诊断桥冒充实际v2服务。

## 真实接入发现的schema缺口与RED／GREEN

1. 最初只有手工Metadata的VT投影测试可过，真实pane被`view-encode bounds`拒绝。分出静态cursor-shape原因，固定源`src/pane.rs:13–18`确认`CURSOR_SHAPE_UNSET=255`代表尚未收到子程序DECSCUSR；旧Go路径保留255，新schema只允许0..6。
2. Go保留255的回归先RED（number拒绝），Rust保留255回归先RED（cursor-shape拒绝），原始日志保留。新schema明确0..6或255；7..254及>255继续拒绝。Go／Rust均原样保留255，不归一为显式default=0或发送宿主覆盖。真实pane随之通过。
3. 原encoder空对象stub的VT投影RED、入队复制需第二份64KiB预算的RED、物理body复制出原buffer范围的RED、重复4096B链接消耗typed预算的RED均保留。相应GREEN分别验证完整schema、move lease、借用片段、复制前URI限额。这些是合成／模块证据，不是Windows操作结果。

[隔离真实Go夹具](../../../internal/terminal/producer_backend_test.go)与旧compact客户端同时观察原pane，对照每行text、run分组／宽度／flags／link、cursor、scroll、选区、copy cursor、搜索高亮坐标／kind与UTF8提示符偏移。测试自有shell的`$$`身份比较及非export变量保持；返回shell后再次输入得到原变量。只记录结构与公开fixture断言，不导出终端正文。

## 本机实际线上字节

darwin/amd64，Go1.27.4，Rust1.95.0；独立`/bin/sh -i`、临时HOME／registry／空配置。下面是本轮有限合成文本，**不是历史191×69的2,238,384B负载，不能拿数字直接宣称同条件收益**。

| 场景 | 几何 | 完整逻辑payload B |
| --- | --- | ---: |
| native Unicode／OSC8普通画面 | 120×32 | 6,810 |
| 原native拖选 | 120×32 | 6,921 |
| 搜索提示符 | 120×32 | 6,972 |
| 搜索命中 | 120×32 | 6,944 |
| copy缩放后 | 191×69 | 19,058 |
| 大视口copy | 500×200 | 115,705 |
| 退出copy后原shell输入 | 500×200 | 115,465 |

500×200消息经实际物理分片、Go完整组装并typed解码，随后校验与compact语义一致；不是只对JSON字符串跑解析器。另用固定真实VT parser生成100×500交替样式密集页，精确编码长度**3,051,549 B**，超过2,097,152B后拒绝，编码输出保留0B；这是encoder限额证据，不是同尺寸实际Windows TCP超限复现或RSS测量。

## 构建与回归

最终源由prepare从原archive在全新目录生成，**141个文件摘要全部匹配，Cargo.lock未改**。主程序／server等原上游大文件只以累计patch复现，未迁入仓库；新独立Rust模块及产品Go／Python文件均不超过500物理行。来源与MIT适配见[REUSE_MANIFEST](../../REUSE_MANIFEST.md)。

原始证据及最终检查摘要保存于[证据目录](2026-12-04-terminal-native-producer-evidence/README.md)。独立prepared-source内存harness **57项通过**；本轮新增native producer两项顶层／两个opt-in子项通过；其余完整Go、race、工具和Windows交叉构建的最终统计以该目录checks.json为准。交叉构建不算Windows执行。

最终Go普通／race各**2,608项通过、2项Windows专用测试跳过**，23个测试包通过，另4包无测试；不是把2,608当独立顶层数量。vet、mod verify、产品及48个owned Rust模块的长度检查、339设计目录检查通过。809个源输入指纹在最终回归前后未变，最终Windows psmux和Go均为x64 PE交叉构建，未执行：

| 产物 | B | SHA256 |
| --- | ---: | --- |
| native psmux | 23,428,528 | `1bd23cdd44e6616d727b4928fdeef7780b8c9ac1c419643f19c12eacf0c6bdcb` |
| Windows psmux | 9,641,984 | `6cefd212f0516fef8f95b086de4360a461c2f231f1d3dd9ee7c5c1b283a4ba5b` |
| Windows Go ASD | 27,094,528 | `4ac655cee708dda41a91445dd6c2b62cccf94be02b0f72584daf5e3de718585d` |

Windows psmux沿固定3.4.0依赖及ConPTY边界构建，没有把archive目录`psmux-alpha.1`解释为新上游版本；本轮未生成／接受新的runtime profile或便携发行包。

首次新target build和随后增量build均曾因临时磁盘不足失败；保留日志，确认相关句柄终止后仅清理本任务已有的可再生成incremental缓存，源码／证据／原产物保留。禁用本次incremental、复用依赖后继续构建，没有将磁盘失败归为产品缺陷。旧Windows产物在重建前独立复制并核对摘要。最初Go探针遗漏AUTH的OK回执，以及默认未启用命令可能直接EOF的假设已修正，失败记录未删除。

## 剩余完整目标与Windows边界

- 实际PERSISTENT v2、认证绑定及真实随机epochs、输入／其他control schema、精确单次native投递、可靠事件、消费credit、公平调度／独立健康监督仍待接入。不得广播基础能力或切换默认Dial。该捕获函数目前只服务当前原pane，不是任意后台pane绑定实现。
- 行delta及ACK基线、epoch reset／缺口恢复、UI owner接入和完整全池／主循环／原生阻塞写入隔离仍未闭合；有界fragment writer本身不实现调度／ACK。
- 本轮没有测稳态流量、用户可见延迟、RSS或8小时；57模块通过及线上字节不能替代这些门禁。squelch、坏URI、预算等部分为模块回归，不称真实Windows覆盖。
- Windows默认shell纯闲置、Agent退出、ConPTY、IME／实体按键、Windows Terminal右侧宿主滚动条、慢宿主写出、完整便携包／runtime升级回退仍须独立执行；未验证或未复现者保留开放。现有updater、会话删除和键盘修复保持。

下一项是接实际v2绑定／输入／事件与credit，而非继续增加诊断入口；完整目标仍活动。
