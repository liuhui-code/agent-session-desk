# 行增量与完整画面：C 阶段合同

沿 [ADR-0097 §5](adr/0097-bounded-terminal-transport-and-independent-health.md#5-一致视图行增量与缺口恢复)。当前显式候选已接后端编码基线、正常更新接收和 Connection／Backend；正常 runtime 注册与默认选择器不变。独立协商的有界 resync 已接显式候选，完整资源／Windows 门禁仍开放。

| 环节 | 当前状态 |
| --- | --- |
| 严格 checkpoint／delta schema 与有限物理行索引 | 已有 wire decoder，保持严格身份、尺寸、行号与字节限制 |
| `wirev2.ApplyLineDelta(base, delta)` | 已实现，返回独立完整 DecodedView，原输入 owner 不变 |
| 真实后端已 ACK 基线、delta／checkpoint 成本选择 | 显式候选已接；一份有预算的完整编码、固定行索引，非历史或重复终端 |
| 主接收正常更新、协商／ACK、Connection／Backend | 已接显式候选；UI仍接完整Screen，旧无能力路径保持完整checkpoint |
| 有限 resync、旧／重复 seq恢复矩阵 | 已接显式能力；合法缺口有界重建，硬错误仍只读失败，无重连／重放 |
| Windows 原生、运行时全包与生产默认 | 未验收／未启用，不公布 line-delta-v1 |

## 独立组装 API

调用者须已经验证实际协商、binding 生命周期与原本地 Session/Run／删除权限。函数再次核对 typed scope、同一预算、epoch、准确 base_seq、seq 单调性及 cols／rows／alternate／copy／页原点。任何跨坐标空间变化都需要原合同中的 checkpoint，不让组装器猜测或自动重连。

合法 delta 按物理行号替换整行，允许未按行号排列的 changes；未改变行保留，所有 metadata 来自本次消息，缺省 selection／prompt／highlight 清除。返回值是 `Delta=false, BaseSeq=0` 的完整画面、带最新 seq；不意味着调用者可以跳过 ACK 或绕过基线状态机。

组装错误本身不是可恢复性标记，尤其不能只凭 `delta-baseline` 启动 resync。后续状态机须先硬拒身份／非法类型／损坏，再独立确认同一有效 binding 的正常基线缺口，才允许按 ADR 执行有限恢复。

调用期间临时 Retain 两个输入；先报价固定 parser／索引工作区，再计量完整组合 JSON，付款后分配独立 wire owner，并复用严格完整 decoder 报价／生成 typed arena。旧 UI 和输入 owner 同时占用原预算。失败仅返回结构化原因、不返回部分画面、不消费原 owner、不得补发输入；caller 可继续保留旧完整画面。

不保留 parent／delta 链。原始字段仅在 Retain 期间只读借用，完成后新画面的文字、状态和链接均由自己的 raw／typed 存储保持。内部临时只读字节别名不得写入或逃逸。

## 限额与链接

- 完整组合的实际 JSON 仍最多 2MiB，原 decoded 总预算仍为 8MiB；单个 delta 合法不保证组合合法。限额失败拒绝，不截断、不抬限。
- 有效链接合计沿原 64KiB。原 typed 画面中 HasLink=true 但目标为空的标记原样保留；合成时将对应 raw 目标规范成显式空目标，阻止旧预算掩码被其他行的变化意外解除，也阻止退回显示文本。
- 组合后的有效链接超限拒绝整次更新，原画面不变。其他字符串／颜色／宽度／装饰继续经原 decoder 完整校验。

此实现重组并校验完整 JSON，仍有完整扫描与分配；它证明安全的原子接管，不是零复制或性能优化成果。后端真实 delta 流量、checkpoint 回退、恢复和 UI 反馈必须在后续真实链路分别计量，不能把合成消息大小当现场吞吐。

后续接入必须在固定接收／组装 worker 内完成，不能放到 Model.Update 或在业务锁内整屏重建，也不能逐条新建 goroutine。只有完整 owner 校验及状态机接管后才能推进 ACK；组装函数成功本身不代表这些步骤已发生。

本地 RED/GREEN、1001 次 owner 退休、大视口／分片／半帧及预算验证见[报告](testing/results/2026-12-05-terminal-line-image-assembly.md)。无 Windows 执行、推送或发布。

## 显式候选的真实更新链

只有实际协商 `line-delta-v1`（既有bit32）才启用。普通runtime不注册／广播v2；私有fixture需显式`--line-delta`，Go只有 `OpenPSMuxV2LineDelta` 和明确的Backend候选入口可选择。旧runtime走原明确路径，不把新能力名的存在当作支持。

`checkpoint`仍强制完整；`view_update`另携带已ACK基线。结果种类不能互换，消息均沿同一原认证连接、request FIFO、信用与完整记录边界：

```json
{"schema":1,"type":"view_update","request_id":7,"binding":"01010101010101010101010101010101","view_epoch":1,"seq":4}
```

```json
{"schema":1,"type":"view_update_result","request_id":7,"binding":"01010101010101010101010101010101","view_epoch":1,"seq":5}
```

其后是一条完整 `checkpoint` 或 `delta`，均先完整计量、逻辑JSON≤2MiB；物理记录上限64KiB不变。delta metadata保持完整，changes按物理行替换。显式checkpoint、首次画面、尺寸／copy等mutation重建继续用完整画面及原epoch合同；不跨坐标空间猜拼。

原Main生成一份完整规范编码及固定200行索引；只对已确认的本连接编码按字节精确比较，不用hash，也不扫描旧历史。delta精确计量，仅较完整编码更小时才分配／发送，全部行改变可在同epoch回完整帧。此阶段仍构造完整编码，不声称减少后端整屏CPU。

保留的一份完整编码与发送owner共享原有内存。新完整／delta按测量长度一次预付，不用几何扩容；原32MiB发送池及Go8MiB接收预算不抬高，旧UI和新owner同时计费。完整A/B临时对象／物理资源及每client总成本仍须独立验收，不能用这里的有界buffer宣告所有资源门禁关闭。

ACK只标记准确序号；一份更新未确认前不能再刷新。固定reader在Core锁外组装并校验完整owner，再更新当前传输基线；Connection仍独立复核本地Session/Run／View／删除代次并保持原UI呈现授权。核心基线在原worker和操作owner退休后释放，不保留祖先链、不增加线程或timer。`ViewTransferStats`只记录接收的完整／增量逻辑JSON字节与计数，不含终端正文；不等同TCP／物理header／宿主呈现量。

真实191×69单行Unicode／OSC8、强制完整对照、500×200重建、copy转换、双client和拒绝路径见[接入报告](testing/results/2026-12-06-terminal-line-update-chain.md)。后端不支持或未选择时仍用原路径。有限缺口恢复随后在下节接通；完整C资源验收、Windows实机／portable／默认启用保持开放。

## 有界基线恢复（显式候选）

2026-12-06 后续沿 ADR-0097 §5.5 接通 `view-resync-v1`。它是 `line-delta-v1` 之外的独立可选能力；仅正常更新的完整合法 delta 在同一 scope、epoch、坐标空间中有 base 缺口／本地基线丢失时可申请。损坏、身份错误、超限、未来画面及几何矛盾仍硬失败，不自动换协议、连接或 Run。

```json
{"schema":1,"type":"view_resync","request_id":8,"binding":"01010101010101010101010101010101","view_epoch":1,"seq":5}
```

服务端对准确的当前已提供画面，在原连接上回复 `view_resync_result`，随后交付更大 epoch／seq 的完整 checkpoint。客户端原更新 owner 等待这份完整结果；恢复子操作使用原 ACK 进展槽，不占第 61 个普通槽。原更新与恢复 Write 都结束后才交付成功，不提前归还额度、不补发终端输入。

一次缺口只申请一次重建；连续预算最多两次。恢复 checkpoint 和其 ACK 不清零预算，只有之后正常更新成功且 ACK 实际写完才清零。恢复失败直接终止；第三次连续缺口报 `view-resync/attempt-limit`。服务端另有限额，不信任客户端自限。原请求的 30 秒总期限不续期；完整合法旧画面不能清除原 5 秒首帧期限。物理记录和逻辑消息的既有进度／总期限仍分别监督。

合法旧／重复逻辑画面经严格 typed 验证后忽略，最多回送一份已有累计 ACK；不 ACK 弃用的缺口帧、不推进当前序号或健康证据。服务端只在已协商恢复能力时把旧累计 ACK 视为幂等，无权释放新画面的信用。物理 ID 重用仍拒绝。最多两项固定弃用身份，无历史或重放队列。

恢复期间最后完整 Screen 仍可只读显示；旧格不授权 Markdown 点击或表单识别。`FrameSynchronizationConnection` 精确复核当前完整 frame，文档异步解析另核对原 epoch。`SynchronizationPendingConnection` 将已有一秒观察投影为独立 SYNC，暂停原目标导航、隐藏旧输入光标；已有 pending 保留为 WAIT?，不清除／批准。恢复完的新 Screen 仍须按原本地 Session／Run／View／删除代次 Apply，才能恢复交互。

新 Go 对无该能力的 line runtime 保持原硬失败合同；发布过的旧默认客户端继续旧 compact／legacy 协议。严格 feature parser 不承诺任意历史实验版 v2 客户端能读未来能力字符串。同 pane 混合 wire 子集与 legacy 的本地验证、实际原生恢复／故障及剩余门禁见[报告](testing/results/2026-12-06-terminal-bounded-resynchronization.md)。正常注册／默认选择器、固定 runtime profile、更新兼容边界及 Windows 待验状态不变。

新准入暂停仅限真正 resync；普通复制变更后的完整基线重建仍保留原接收／排空语义。已有松开／取消可走原队列，未接受的移动不能改写已接受的copy合并槽。未进入native输入的View等待超时／取消标明NotSent并保留context原因；不能将它伪装为流故障，也不能在仍有原松开义务时用NotSent掩盖不确定性。
