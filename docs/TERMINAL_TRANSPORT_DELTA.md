# 行增量与完整画面：C 阶段合同

沿 [ADR-0097 §5](adr/0097-bounded-terminal-transport-and-independent-health.md#5-一致视图行增量与缺口恢复)。当前显式候选已接后端编码基线、正常更新接收和 Connection／Backend；正常 runtime 注册与默认选择器不变。有限 resync 尚未接通。

| 环节 | 当前状态 |
| --- | --- |
| 严格 checkpoint／delta schema 与有限物理行索引 | 已有 wire decoder，保持严格身份、尺寸、行号与字节限制 |
| `wirev2.ApplyLineDelta(base, delta)` | 已实现，返回独立完整 DecodedView，原输入 owner 不变 |
| 真实后端已 ACK 基线、delta／checkpoint 成本选择 | 显式候选已接；一份有预算的完整编码、固定行索引，非历史或重复终端 |
| 主接收正常更新、协商／ACK、Connection／Backend | 已接显式候选；UI仍接完整Screen，旧无能力路径保持完整checkpoint |
| 有限 resync、旧／重复 seq恢复矩阵 | 未接通；错误基线仍硬失败只读，不自动重连或重放 |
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

真实191×69单行Unicode／OSC8、强制完整对照、500×200重建、copy转换、双client和拒绝路径见[接入报告](testing/results/2026-12-06-terminal-line-update-chain.md)。后端不支持或未选择时仍用原路径。有限缺口恢复与完整C验收、Windows实机／portable／默认启用保持开放。
