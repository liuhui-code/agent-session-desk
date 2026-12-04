# v2 能力、绑定与首屏合同

细化[ADR-0097](adr/0097-bounded-terminal-transport-and-independent-health.md)；信封、JSON与视图分别见[传输](TERMINAL_TRANSPORT.md)、[结构预检](TERMINAL_TRANSPORT_JSON.md)、[view schema](TERMINAL_TRANSPORT_VIEW.md)。当前包含严格合同、Go只读查询API、Go绑定状态核心及Rust借用schema；**没有完成实际psmux v2端点、输入／事件／credit或默认切换**。

## 能力发现及兼容

`terminal.ProbePSMuxTransport(ctx,dial,opts)`仅用于发现，不attach、resize、写PTY或创建Run。目前`DialPSMux`仍直接使用旧compact探测，不调用这个新API。App依赖图因terminal包引用而包含wirev2，也不代表已启用v2。

1. 已由Manager验证的原端点上新建临时连接，设置最多3秒总预算并受caller context约束；AUTH请求含LF≤512B，完成精确`OK\n`后才发查询。无效options／过长AUTH在dial前拒绝。
2. 发`ASD-TRANSPORT-CAPABILITIES ; display-message -p ASD-TRANSPORT-UNSUPPORTED\n`；完整回复含LF≤512B。只接受精确前缀`ASD-TRANSPORT-CAPABILITIES 2 2097152 65536 `和规范features；不接受CRLF、版本／限额变化、重复、未知或乱序feature。
3. features规范顺序为`bounded-control-v1,checkpoint-v1,event-v1,health-v1,input-receipt-v1,line-delta-v1`；前四项全部必需，后两项独立可选。客户端最终选择必须是已offer集合的有效子集；服务端仍须重新验证，不能以客户端自报代替实际实现。
4. **仅完整一条`ERROR: unknown command: ASD-TRANSPORT-CAPABILITIES\n`允许回退。** 关闭查询连接，另建认证连接走原compact query；它也仅精确unknown-command允许legacy。超时、取消、鉴权、畸形、半记录、资源拒绝均不猜fallback；`ASD-TRANSPORT-UNSUPPORTED`文本不是许可。
5. 所有查询连接退出即关闭；不在失败连接上重试／转binary。失败返回Unavailable零值及error，不能把零值误当合法legacy offer。成功offer只证明对端声明，不授予View／输入或证明Agent存活。

真实端点最终仍需AUTH后发`PERSISTENT ASD-TRANSPORT-2\n`，收到精确`ASD-TRANSPORT 2 2097152 65536\n`才切换binary decoder。当前只固定这两个常量，**尚未实现它们的产品收发／服务端注册**；不得仅因模块可编译或capability formatter能输出base，就公布能力。

Go解析与Rust `transport_capability.rs`使用同一白名单／顺序／限额。Rust formatter／协议peer不注册到psmux prepare或实际连接；它不是运行期功能可用性检查器。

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

未来服务端须在处理bind及client-size后，一致捕获目标身份、有效几何、模式和首个checkpoint，先回bound，再发送同一捕获的首屏；不能ACK旧尺寸再拼另一时刻的行。若需要新的几何／基线变更，按ADR的epoch及有界恢复合同处理，不覆盖在途首屏或丢native PTY字节。此生产端合同尚待实际端点实现。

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

## 诊断、实现及验证边界

新查询阶段区分connect、deadline、AUTH写／读、query写、reply读／解析及compact fallback。错误仅固定phase/reason及数字，typed底层cause私有且默认／debug／JSON均不格式化；`errors.Is/As`仍可沿Unwrap分类。取消与context期限保留原sentinel及阶段。

LF回复没有长度声明，`Declared=0`；`Read`是该次行读取已消耗的字节，含LF／部分行，不是bufio可能预读的全部socket字节。512是协议line上限，不能冒充对端声明。完整capability库解析只返回固定分类，不回显feature／peer原文、密钥或端点。

Rust借用解码沿固定Serde1.0.229／serde_json1.0.151，无新runtime依赖；通用JSON guard先限8KiB／字段／深度，拒绝转义后才进行typed borrowed反序列化，不先构建任意Value。原服务端auth读取、其他队列等A2仍须整体计费，不能因新API有界就关闭全局预算门禁。

[本地报告](testing/results/2026-12-04-terminal-capability-binding.md)分别记录：三种固定真实本机后端的旧协议回退、共享几何、Go/Rust schema pipe，以及完整检查／cross-build。没有实际v2服务端、Windows执行、事件可靠性、input_written、credit／独立健康或ACKed delta完成证据；不宣布解决现场timeout／freeze或推广新runtime。
