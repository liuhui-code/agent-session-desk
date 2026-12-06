# v2 能力、绑定与首屏合同

细化[ADR-0097](adr/0097-bounded-terminal-transport-and-independent-health.md)；信封、JSON与视图分别见[传输](TERMINAL_TRANSPORT.md)、[结构预检](TERMINAL_TRANSPORT_JSON.md)、[view schema](TERMINAL_TRANSPORT_VIEW.md)。当前包含严格合同、Go只读查询／连接API、绑定状态核心及Rust借用schema；[实际服务候选](testing/results/2026-12-04-terminal-stateful-binding-service.md)已在测试构建的原AUTH入口验证绑定／checkpoint。**正常runtime不注册该入口，不公布base能力；input／event／health／全部credit与默认切换仍未完成。**

## 能力发现及兼容

`terminal.ProbePSMuxTransport(ctx,dial,opts)`仅用于发现，不attach、resize、写PTY或创建Run。目前`DialPSMux`仍直接使用旧compact探测，不调用这个新API。App依赖图因terminal包引用而包含wirev2，也不代表已启用v2。

1. 已由Manager验证的原端点上新建临时连接，设置最多3秒总预算并受caller context约束；AUTH请求含LF≤512B，完成精确`OK\n`后才发查询。无效options／过长AUTH在dial前拒绝。
2. 发`ASD-TRANSPORT-CAPABILITIES ; display-message -p ASD-TRANSPORT-UNSUPPORTED\n`；完整回复含LF≤512B。只接受精确前缀`ASD-TRANSPORT-CAPABILITIES 2 2097152 65536 `和规范features；不接受CRLF、版本／限额变化、重复、未知或乱序feature。
3. features规范顺序为`bounded-control-v1,checkpoint-v1,event-v1,health-v1,input-receipt-v1,line-delta-v1,viewport-v1,copy-state-v1`；前四项全部必需，input-receipt／line-delta独立可选，viewport／copy-state要求input-receipt。客户端最终选择必须是已offer集合的有效子集；服务端仍须重新验证，不能以客户端自报代替实际实现。[viewport](TERMINAL_TRANSPORT_VIEWPORT.md)／[copy-state合同](TERMINAL_TRANSPORT_COPY.md)仅显式候选，正常入口仍不公布base。
4. **仅完整一条`ERROR: unknown command: ASD-TRANSPORT-CAPABILITIES\n`允许回退。** 关闭查询连接，另建认证连接走原compact query；它也仅精确unknown-command允许legacy。超时、取消、鉴权、畸形、半记录、资源拒绝均不猜fallback；`ASD-TRANSPORT-UNSUPPORTED`文本不是许可。
5. 所有查询连接退出即关闭；不在失败连接上重试／转binary。失败返回Unavailable零值及error，不能把零值误当合法legacy offer。成功offer只证明对端声明，不授予View／输入或证明Agent存活。

真实端点最终仍需AUTH后发`PERSISTENT ASD-TRANSPORT-2\n`，收到精确`ASD-TRANSPORT 2 2097152 65536\n`才切换binary decoder。`OpenPSMuxV2View`和服务候选已实现此收发，**服务端注册仅由隔离测试构建注入；正常prepare不接受该selector**。capability formatter及fixture中bind的base位只用于格式／互通验证，不证明整套base已交付；不能据此公布能力或让默认Dial选择它。

Go解析与Rust `transport_capability.rs`使用同一白名单／顺序／限额。相关模块现已编译进prepared源，但formatter仍不作为正常runtime的capability回应；它不是运行期功能可用性检查器。独立协议peer与测试服务注册分别记录，不相互替代。

## 小控制 schema 1

二者都走kind=control、完整单片≤8KiB；沿原canonical keys、UTF8、无重复、深度／字段检查，根字段白名单、必填及精确类型在typed层再次验证。只复制／借用≤256B的合法目标键，不构建DOM。以下JSON没有尾随LF，边界由24B信封给出。

schema API接收的是payload；实际endpoint必须先验证信封kind=control及当前阶段，再调用它，不能将别的kind中的`type=bound`当回执。相同规则适用于后续输入／事件分发，当前还没有完整分发器。

| 字段 | bind请求 | bound回执 |
| --- | --- | --- |
| `schema,type` | 整数1、字面`bind` | 整数1、字面`bound` |
| `request_id` | 非零u64 | 必须匹配原请求；不同于信封message ID、输入seq及事件seq |
| `features` | 规范字符串、有效base及已offer子集 | 与所选集合精确相同，不擅自加减或启用delta |
| `session_name,pane_id` | 原后端稳定键与u64 pane ID（0可合法） | 必须精确匹配原目标，不是显示标题／ASD逻辑Session、Run或Agent自报身份 |
| `cols,rows` | 请求client尺寸，整数1..500／1..200 | **后端已处理请求后的有效pane尺寸**，同上界；不保证等于client请求尺寸 |
| `binding,backend_epoch,pane_epoch` | 禁止 | 各32个小写hex、非零16B身份，必须由实际认证runtime产生；不能从pane数字／显示名称猜生存期 |

目标键非空≤256B、无控制字符的原文UTF8；所有本层字符串拒绝转义别名。当前产品后端键沿`backend.go`的`asd_<32hex Session>_<32hex Run>`白名单，不因本协议允许UTF8就放开发现范围。用户修改显示标题不修改此键。

有效尺寸之所以独立，是因为native窗口策略、同pane多client和分屏均由后端负责。隔离真实`largest`实验中，A请求200×60，B请求120×32，B实际仍得到200×60。将回执当作请求尺寸的无条件echo会误拒合法连接。新客户端不为了通过门禁强改别的client／窗口策略；超出ASD视图上界应明确拒绝，不截断为合法小画面。

服务端须在处理bind及client-size后，一致捕获目标身份、有效几何、模式和首个checkpoint，先回bound，再发送同一捕获的首屏；不能ACK旧尺寸再拼另一时刻的行。实际服务候选已将原client注册／尺寸策略、scope和首屏接在一次Main请求中，完整编码成功后才发布bound。若需要新的几何／基线变更，按ADR的epoch及有界恢复合同处理，不覆盖在途首屏或丢native PTY字节；当前仍无自动推送、delta或完整resync端点。

真实身份来源已有[native候选](testing/results/2026-12-04-terminal-runtime-identities.md)：`transport_identity`在原connection worker取得OS随机binding／backend实例epoch；`transport_native_scope`将pane epoch绑定实际QueuedPaneWriter，copy／resize／View关闭／delivery detach不替换，respawn／heal换writer才替换。默认Sink不能声明native所有权；ScopeCell先计费、完整编码后发布，熵源失败不退回fixture或PID。正式端点仍须复用并核对这些身份，不能把opt-in probe或native epoch本身当成bound、liveness、Session/Run／删除校验或输入许可。

## 状态、代次与权限

Go `NewBinding(request,offered)`先验证请求／能力子集；`Begin`只产生有界bind payload，**不代表socket已写出或server已执行**。串行endpoint负责发送、期限和失败关闭；核心不新起I/O或goroutine。

```text
new → requested → bound → baseline
任一非法顺序／目标或回执不符／关闭 → failed（不可重新开放）
```

- bound前没有可用scope；合法bound后可用scope只供typed视图校验，`BaselineReady`仍false。
- 首个视图必须完整checkpoint、与bound的三个身份／目标／有效尺寸一致；delta或旧请求尺寸画面不能抢先建立baseline。保留未知Agent状态，不推导ready／idle。
- malformed、wrong request ID、错目标／feature、重复Begin／bound、关闭后迟到回调均封闭；失败typed解析返回全零结果，不发布部分身份。
- 核心由单个endpoint loop串行拥有，不是线程安全共享对象。`AcceptInitialView`仅借用owner，调用者在成功／失败都须正确Release；核心不持有或消耗输入／事件额度。
- `BaselineReady`只说明首屏基础校验，**不是InputReady**。认证来源、Manager的Session/Run／backend/runtime/namespace/state、删除代次、焦点／几何generation、输入排空、credit、实际liveness与健康仍须实际endpoint／UI联合守卫；当前没有把这些接入本核心。
- 同一连接必须保留同一record decoder的最高message ID与组装状态；不能读完bound后换全新decoder，借机接受旧ID。测试的实际ACK→checkpoint链复用同一个decoder。

若已发出的bind／resize在断连时结果不确定，不能重放输入、杀原shell或用另一个目标补偿。独立query的超时不证明Run退出；Scope.Close仅撤销当前核心的权限，原进程由既有后端合同管理。

## Stateful checkpoint服务候选

此部分是待接入完整dispatcher的实际代码，当前只通过`prepare_endpoint_fixture.py`在测试副本的原AUTH成功后注册；不新增产品环境开关、不替换服务／VT／认证、不接用户会话。正常runtime query仍回compact，直接v2 selector被拒。`OpenPSMuxV2View`不是passive preview：绑定会登记一个native View并参与原尺寸策略，但没有终端输入、Agent readiness或本地Session/Run／删除授权。

同一socket和原BufReader贯穿AUTH、文本ACK及binary记录，保留预读字节；同一decoder保留全部message ID历史。Rust固定8KiB控制buffer先计费，先验header kind／ID再读body，不按未允许的kind分配payload。Go bound阶段的`NextControl`采用相同的先拒绝原则。控制与view写出分别守物理／逻辑期限，半帧失败不追加假定界；正常ACK后的无输出没有screen静默read deadline。

新增小控制均schema=1、根字段白名单、绑定32小写hex、request_id非零且严格增长（不同于信封ID）：

| type | 其他必需字段 | 不允许字段／处置 |
| --- | --- | --- |
| `view_ack` | `request_id,binding,view_epoch,seq` | 必须是当前完整view的epoch／seq；整数，不接受null；只归还单个view额度，不代表宿主显示或Agent接受 |
| `checkpoint` | `request_id,binding` | 不允许view_epoch／seq，包括显式null；当前view未ACK则终止原连接，不再生产下一帧 |
| `checkpoint_result` | `request_id,binding,view_epoch,seq` | 与请求及随后完整checkpoint关联；geometry／alternate／copy／offset变化由同次Main捕获决定新epoch |
| `failed` | `phase,reason,declared,read` | 终止记录，只含结构类别和数字；Go将已知对映映射为本地常量，未知label保留通用拒绝，绝不回显peer字段 |

上述request均含schema/type；ACK／checkpoint含binding，result/failure不授予新scope。服务只有一个在途完整view；发送完成后才起5s ACK预算，ACK后不重复发旧帧。Go必须由消费者显式ACK，重复本地ACK不重复发送；仍存活的旧owner独立保留，Close只禁止新owner。取消在最后字节到达／typed解码期间发生时，停止取消回调后再次验context，不能交付成功连接或新画面。

View准入与legacy共用4个额度；错误写出及socket shutdown结束前保留owner，已有Main请求／关闭未回收时也不提前释放。关闭先撤销owner，再结束原socket及原client登记，不调用destroy-unattached、不杀shell；正常文本到binary切换前的资源拒绝仍用完整固定文本记录，不能发出半个协议。

限制：当前服务请求式完整checkpoint、不含input／event／health服务和可靠event credit；同一连接worker同步等有界Main响应，不是公平三通道调度完成。仅支持当前活动原pane；目标不同先拒绝，不临时换焦点破坏另一pane的全局copy状态。完整off-focus／共享copy、UI owner／本地删除代次及周期推送仍须完成。6s Unix闲置／原shell连续不等于Windows默认shell8h、真实Agent或实体反馈通过。

## 诊断、实现及验证边界

新查询阶段区分connect、deadline、AUTH写／读、query写、reply读／解析及compact fallback。错误仅固定phase/reason及数字，typed底层cause私有且默认／debug／JSON均不格式化；`errors.Is/As`仍可沿Unwrap分类。取消与context期限保留原sentinel及阶段。

LF回复没有长度声明，`Declared=0`；`Read`是该次行读取已消耗的字节，含LF／部分行，不是bufio可能预读的全部socket字节。512是协议line上限，不能冒充对端声明。完整capability库解析只返回固定分类，不回显feature／peer原文、密钥或端点。

Rust借用解码沿固定Serde1.0.229／serde_json1.0.151，无新runtime依赖；通用JSON guard先限8KiB／字段／深度，拒绝转义后才进行typed borrowed反序列化，不先构建任意Value。原服务端auth读取、其他队列等A2仍须整体计费，不能因新API有界就关闭全局预算门禁。

[早期报告](testing/results/2026-12-04-terminal-capability-binding.md)分别记录三种真实旧后端回退、共享几何和schema pipe；[stateful后续](testing/results/2026-12-04-terminal-stateful-binding-service.md)记录原AUTH／Main／native捕获／同连接ACK与checkpoint及正常入口关闭。仍没有完整生产v2端点、Windows执行、事件可靠性、input_written、整体credit／独立健康或ACKed delta完成证据；不宣布解决现场timeout／freeze或推广新runtime。

## 控制／画面调度后续候选

`ping`／`pong`均含`schema=1,type,request_id,binding,nonce`；request与nonce为非零整数，binding为本连接非零canonical hex。pong必须逐项匹配请求；不把旧回应、任意字节或view当成功，不给view credit、不更新metadata／输入结果。variant禁止字段包括null均拒绝。未发布checkpoint_result现也必须包含binding，不能因request序号相同接受另一目标结果。

同连接实际reader／固定writer分离，异步等待Main，物理view片间最多8条／2ms小control后给view一次机会。64固定control槽耗尽明确失败，只失败原连接。正常已消费idle无屏幕deadline；未消费view的5s不因ping续期。Go只读API的显式`Probe`仍串行，不是完整独立监督器，能力广播／默认Dial继续关闭。实际证据与剩余门禁见[调度报告](testing/results/2026-12-04-terminal-control-view-scheduling.md)。

## Go独立dispatcher候选

只读`PSMuxV2View`的ACK／Checkpoint／Probe通过有界FIFO交给固定writer，固定reader保留同decoder并按已开始的request及binding关联。Probe可穿过checkpoint等待／半view；最多单个在途probe，已有probe返回暂时probe-pending。63普通＋1保留health owner，回应／原Write返回／消费分别完成后回收；已开始取消不重放，未开始取消可明确拒绝原请求。

`ControlHealth`为控制证据与binding终止首因，ReceivedViewSeq是已收到序列，不是应用／宿主已显示；ready不是输入或Agent readiness。`HealthChanges`只合并状态变化，不逐pong重绘／续metadata。10s／5s／两次失败、独立write／view时钟及旧owner合同见[报告](testing/results/2026-12-04-terminal-client-dispatcher.md)。完整base及默认Dial仍关闭；后端、input/event/credit和UI代次门禁不因此关闭。

2026-12-06 能力追加：规范顺序继续含 `program-mouse-v1,copy-interaction-v1,copy-pointer-v1,wheel-v1,view-notify-v1,view-resync-v1`，精确位与依赖以 `wirev2/capability.go` 及对应固定 Rust 合同为准。最后一项 bit8192 要求 line-delta-v1，未选时不发送恢复控制或改变重复 ACK 合同；正常 runtime 不宣告这些实验能力。严格 parser 不接受未知未来名字，旧已发布默认协议不受该实验能力列表升级影响。恢复及其门禁见[行增量合同](TERMINAL_TRANSPORT_DELTA.md)。
