# 终端传输 v2 实施合同

2026-12-06 当前接入：[正常行增量及有界基线恢复](TERMINAL_TRANSPORT_DELTA.md)已接显式候选与 Connection/UI。正常 runtime 注册和默认选择器保持关闭；完整资源／公平性、固定整包和 Windows 门禁未通过。下文日期较早的“尚未接入”属于对应阶段的历史记录。

2026-12-05后续：[自动checkpoint与接管ACK](TERMINAL_TRANSPORT_SYNC.md)已在显式候选接通有界变化通知、同一次capture的来源修订、metadata到期及原Connection/UI身份屏障。仍是完整checkpoint，不是行delta。下文早期阶段边界保留为历史；完整A/B资源公平性、C/D和默认启用尚未通过。

权威设计为 [ADR-0097](adr/0097-bounded-terminal-transport-and-independent-health.md)。本文集中固定首批 wire 合同；当前实现信封／分片、[JSON结构预检](TERMINAL_TRANSPORT_JSON.md)及[Go typed view候选](TERMINAL_TRANSPORT_VIEW.md)，后续[stateful服务](testing/results/2026-12-04-terminal-stateful-binding-service.md)在测试注册入口接通实际AUTH／Main／native checkpoint。**完整base未完成，正常端点不注册或宣告v2，默认仍用旧PERSISTENT／compact-v1。** 不要仅凭二进制含codec、导出的只读API或目录名就启用v2。

[能力／绑定合同](TERMINAL_TRANSPORT_BINDING.md)新增严格capability、bind／bound schema、首屏状态核心和独立Go只读查询API；真实旧后端回退及共享几何已隔离验证。默认Dial未调用新API，实际PERSISTENT v2、认证runtime bind、input/event/credit／健康仍未接入，不能因App依赖图含wirev2就称默认启用。

[真实pane生成候选](testing/results/2026-12-04-terminal-native-checkpoint-producer.md)后续通过显式环境开关的隔离one-shot探针连接AppState／native VT／copy、bounded encoder、物理View与Go typed。保留native cursor-shape未设置值255，行／metadata共用8MiB owner，完整长度确认后才写首片；fixture epochs不是runtime身份，不公布基础v2能力或改变默认Dial。

[native输入完成凭据](testing/results/2026-12-04-terminal-native-input-receipts.md)随后接原pane-writer的同序fence，区分入队、实际消费、无queued证据及失败／关闭；按需attach／有序detach，未使用时不常驻新tracker。直接Win32API及backend消费须另有证据，原mpsc payload和完整输入／release额度仍未闭合；尚无实际协议dispatcher或input-receipt能力广播。

## 完成的层与调用边界

Go [wirev2](../internal/terminal/wirev2/) 和 Rust [wire_record](../tools/experiments/psmux-transport-v2/wire_record.rs)／[wire_message](../tools/experiments/psmux-transport-v2/wire_message.rs) 独立实现相同信封。`ReadRecord`／`read_record` 只接收完整物理记录，`Decoder` 在固定槽内组装完整逻辑消息；未完成消息不发布。codec 本身不授予 pane 输入权限、不处理剪贴板、不推断 Agent 状态。

实际端点的认证身份／epoch、control／input／event schema、运行时 deadline、队列／池记账、ACK／credit、capability／bind 和完整 screen 应用仍是待实施门禁，不能把二进制边界有效当成 JSON 或身份有效。codec 的 `io.Reader/Read` 没有自行起 timer；接到连接前必须由上层实现 ADR 的无静默deadline、记录进展／总限和逻辑总限。基础测试不构成慢socket／宿主延迟验收。

`InspectJSON`及`JSONDecoder`的通用结构报价、canonical字段／Row/Run白名单与失败封闭合同见[集中规范](TERMINAL_TRANSPORT_JSON.md)。Go `DecodeView/ViewDecoder`另按[view schema 1](TERMINAL_TRANSPORT_VIEW.md)验证视图必填／类型、匹配预期绑定并预付具体typed容量；其余消息schema、真实绑定来源及产品UI owner接入仍未完成。密集模型的具体容量校准已有本地候选，不作为完整资源或Windows验收。没有在旧v1接收路径调用它。

## 24 字节物理头

网络字节序（大端），无压缩；所有长度以 byte 计，不以 Unicode 字符或终端格计。

| offset | 类型 | 含义 |
| --- | --- | --- |
| 0 | u32 | record_bytes，包含24B头，必须25..65536 |
| 4 | u8 | version，必须2 |
| 5 | u8 | kind：control=1、ordered input/mutation=2、reliable event=3、view=4 |
| 6 | u16 | flags，仅first=1、last=2；单片=3 |
| 8 | u64 | 本方向 message_id，非零；新消息起始严格递增 |
| 16 | u32 | offset，片段在逻辑消息中的 byte 偏移 |
| 20 | u32 | logical_bytes，整条逻辑消息总长度 |

最大物理payload=65,512 B，所有片段必须非空。first当且仅当offset=0；last当且仅当offset+payload=logical_bytes；计算使用至少64位，不允许溢出回绕。continuation须原kind/id/total及准确的下一offset；已经开始的低ID continuation可跨越更高ID的小control记录，但不能再开始旧ID消息。

逻辑限额：control≤8,192 B且不分片；input/event≤98,304 B；view≤2,097,152 B。base64、UTF8和JSON预算由上层另外验证，不因这些限额允许任意原生写入。2MiB视图最多33片，信封开销792 B；v1原含LF／CRLF的2MiB限制不改。

头完全读入并校验后才分配该物理payload；逻辑组装最多一个view槽和一个input/event共用槽，后者不同kind也不能并行绕过。小control可以在两槽占用期间完成，但不能分片；新完整单片view也不能绕过已占用view槽。第一次first即检查ID，不按所有未见ID建map。逻辑错误清空组装并把decoder置为不可继续使用，需上层关闭原View，不自动重放输入。

独立golden：kind=view、id=7、offset=0、total=2、payload=`{}`、flags=3：

```text
0000001a 02 04 0003 0000000000000007 00000000 00000002 7b7d
```

Go hex和Rust手工数组测试均对照该字节布局。Go→实际Rust pipe peer→Go及Rust→Go另外验证Unicode跨片、control插入和畸形报文拒绝；这是实际跨语言进程，不是两个mock互相验证。

## 错误与作用域

边界处正常EOF与header/body中途EOF区分；已有未完成逻辑消息遇EOF是incomplete-message。Go结构错误保存安全phase/reason/declared/read，底层cause仅通过Unwrap用于类型判定，保持私有且不进入JSON／debug formatter；不能只保护Error()而让结构化日志泄漏。Rust仅保存底层ErrorKind，不保存／格式化原OS错误字符串。局部write失败分别标header-write／body-write，已写部分不从头重试。

错误结构不包含endpoint、密钥、原输入、链接、剪贴板或终端正文／内容hash。整数是传输字节与序号，不可当Agent接收／任务完成回执。有限无效输入探针直接断言无完整输出；真实可靠事件、错误优先调度和连接关闭语义仍待v2连接层验收。

## 复测

```sh
rustc --edition 2021 --test tools/experiments/psmux-transport-v2/wire_tests.rs \
  -o /isolated/wire-tests
/isolated/wire-tests
rustc --edition 2021 tools/experiments/psmux-transport-v2/wire_probe.rs \
  -o /isolated/wire-probe
ASD_V2_CODEC_BINARY=/isolated/wire-probe \
  go test ./internal/terminal/wirev2 -count=1 -v
go test ./internal/terminal/wirev2 -run '^$' \
  -fuzz '^FuzzPhysicalRecordBounds$' -fuzztime=2s -parallel=2
```

pipe peer只读写合成stdin/stdout，不使用socket、用户文件、终端、剪贴板。默认Go测试未提供路径时明确skip跨语言子项，不能因此声称已互通。本机实际结果另见[实施报告](testing/results/2026-12-03-terminal-transport-implementation.md)。

## 兼容writer局部预算

[A2候选](testing/results/2026-12-04-terminal-writer-budgets.md)仍不宣告v2。legacy／compact资源不足使用完整`ASD-VIEW-ERROR resource-limit`，有限producer等待／producer结束分别为`reply-timeout`／`reply-ended`；Go只接受固定记录，不传播任意后缀。one-shot使用native ERROR并终止剩余链，CONTROL沿原error sentinel。4视图／4查询、64capture、32MiB回复保留池只是兼容回复子系统；全池和v2控制256KiB额度不能由此推导为通过。

[A2后续](testing/results/2026-12-04-terminal-shared-memory.md)统一已接入的共享payload／cache／signature／reply及layout buffer容量，lease随最后owner保留；编码上限在原客户端份额内，不改变wire边界。尚未计入的typed snapshot／metadata／queue等保持明确缺口，仍未宣告v2。

[fast-layout typed副本](testing/results/2026-12-04-terminal-snapshot-budget.md)随后纳入同池，单owner8MiB、扩容前预留旧新空间；缓存已有rows且无legacy content时不建立副本。overlay／metadata与其他队列仍未闭合，不能据此宣告完整A2或v2端点可用。

[组合／metadata编码](testing/results/2026-12-04-terminal-metadata-buffers.md)后续移除无用完整cache、将scratch／serde输出计费并在无View时归还。旧NC来源布尔／seen-full条件不等同v2 ACK；原线格式／2MiB上限保持，源格式展开／cache／overlay及其他队列仍未全计费。

[push拒绝槽](testing/results/2026-12-04-terminal-failure-slots.md)将producer终止错误从普通latest替换语义中分开：首因锁存、记录边界优先写出、仅关闭失败client；取出后仍封闭。旧clipboard混装、reply其他终止类型与跨来源首因仲裁仍待推进；不是v2事件ACK／credit，也没有能力广播。

[后续终止协调](testing/results/2026-12-04-terminal-outcome-arbitration.md)补齐PERSISTENT reply的canonical终止类型：与push及writer队列错误共用首因，在唤醒前发布，writer只写一条后关闭。Allowance Weak只绑定一次，原owner失效保持closed；v1拒绝预留8KiB含LF，超额／多行不复制。普通native请求ERROR及one-shot／CONTROL不改；仍无v2能力、事件FIFO或消费credit。

Go后续[独立只读dispatcher](testing/results/2026-12-04-terminal-client-dispatcher.md)把原网络读取、FIFO发送和健康监督分开，保留同decoder／严格关联及取消／owner生命周期。正常runtime／完整base仍未启用；输入、事件、整体credit、行delta与Windows门禁保持开放。

后端[绝对期限候选](testing/results/2026-12-04-terminal-backend-deadlines.md)增加固定监督，ACK／capture／逻辑发送不依赖队列空或Write返回。完整结果通道接管才退休capture期限，Cell元数据不作完成证明；唯一writer负责记录边界及有限错误输出，撤权与实际I/O／资源回收分开。受控loopback／Unix证据不是30s全部发送门禁、完整base或Windows验收，不改变默认入口。

[终态提交后续](testing/results/2026-12-04-terminal-endpoint-first-cause.md)把状态操作的终止Err和closed放在同一临界区，先发布再清理，阻止已知native／协议拒绝被后续channel关闭／超时覆盖。正常EOF、迟到工作及非终止请求值不混用；仲裁是首个锁内提交，不按尚未观察的OS事件排序。没有新wire／能力声明，可靠事件和完整输入仍待接通。

后续[Go事件消费候选](testing/results/2026-12-04-terminal-event-client.md)在实际认证服务订阅后接严格程序Event、独立有限pending及累计接管／消费回执，typed对象与view共享既有8MiB。正常入口未注册；UI／host／yank／输入与整体credit、delta和Windows门禁继续开放。

[首条实际输入候选](TERMINAL_TRANSPORT_INPUT.md)随后以显式隔离服务接通text／native完成fence及严格序号；统一键盘／paste／copy／release／UI仍待接，正常入口不注册。received、native完成与实际回执Write分别持owner；分片控制交接不重置原记录／逻辑时钟。

## 显式 Connection／程序鼠标候选（2026-12-05）

[ADR-0097 §4.21～4.23](adr/0097-bounded-terminal-transport-and-independent-health.md)接入可管理的`Connection/Screen`、本地Session/Run／删除代次、非阻塞applied ACK和`program-mouse-v1`（位256，依赖input-receipt）。规范feature名称顺序追加在copy-state之后；未选择mouse的bind和旧legacy表示不改变。正常runtime不注册、不广播v2，默认选择仍关闭。

Screen的统一行访问使用`RowCount/RowAt/RunCount/RunAt`，managed native画面不保证填充legacy `Rows`字段；持有者须Retain／Release，遍历借用不延长生命周期。渲染与copy overlay保留packed颜色；快照深拷贝且不携带实时frame身份。稀疏delta须C重建后才能成为Screen，不能直接投影。此为internal包合同，没有新的终端正文／原始输入日志。

当前能力、实际Go／Rust／UI／PTY范围及Windows限制见[逐项记录](testing/results/2026-12-05-terminal-connection-and-mouse.md)，不得将完整Connection接口或交叉构建当作所有交互、可靠host事件、自动推送、delta或生产启用已完成。

## 可靠宿主权限与输出 fence（2026-12-05）

[ADR-0097 §4.24](adr/0097-bounded-terminal-transport-and-independent-health.md#424-可靠宿主请求的本地权限与物理输出完成实施中)接通程序 OSC52 的独立事件与工作台唯一 output；`NextHostClipboard` 不授予 host 权限，`Claim` 须匹配本地目标，`Complete` 不重放。`Model.ObserveHostOutput` 必须在 Program.Run 前安装，Run 返回后 Close；保留原 Fd 与终端模式。只把 Write 返回称为 request_sent，不查询剪贴板／宣称已接受。实际范围及未完成门禁见[本地记录](testing/results/2026-12-05-terminal-reliable-host-output.md)。


2026-12-07普通入口状态（ADR-0097 §6.5）：显式 `transportv2runtime` 验收构建已由普通 `Backend.OpenTerminal` 选择协商v2；UI只调用原Service接口，Manager在实际绑定后复核删除／取消并先撤权后Close。生产／compact profile仍关闭v2选择。unsupported旧runtime允许v1；无效offer、必需能力不足及绑定失败不隐藏回退。已确认v1表示只再认证并打开一次view，不二次probe。实际证据与尚未闭合的CONTROL／同步native及Windows门槛见[记录](testing/results/2026-12-07-terminal-default-rollout.md)，不将接线或交叉构建写成默认交付。

2026-12-07命令/调度续作（ADR-0097 §6.6）：候选runtime在AUTH之前支付并限制原连接reader；AUTH/selector、CONTROL、后续legacy命令必须完整LF，半行/坏UTF-8/超限不投递，读超时保留部分记录；画面2MiB合同不变。CONTROL解析owner和最多64个未完成Main请求、动态订阅/窗口保留状态、完整响应block有相应额度；Main每轮最多64项，view观察不等待忙parser。详见[实际证据及未关闭边界](testing/results/2026-12-07-terminal-control-admission.md)。普通无标签profile仍须完整验收后推广，不把资源子项或Windows交叉构建当默认可用。

2026-12-07 Main 操作续作（ADR-0097 §6.7）：候选 capture 只锁原目标一次，parser忙保留同Box／身份／原期限，固定五槽延后回原Main队列；native resize 经原pane writer FIFO，OS＋parser完成且句柄真实退休后Main才报告有效尺寸。一个pane在途一个作业、backend最多16个句柄；旧输入不跨越resize、不重放。源码／双pane原生延迟／基线失败对照见[报告](testing/results/2026-12-07-terminal-main-operations.md)。此不宣称任意copy／legacy路径、完整CONTROL结果producer、普通默认或Windows整包门禁已完成。
