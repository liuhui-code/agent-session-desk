# 行增量与完整画面：C 阶段合同

沿 [ADR-0097 §5](adr/0097-bounded-terminal-transport-and-independent-health.md#5-一致视图行增量与缺口恢复)。当前只实现接收端的独立画面组装构件，不改变正常协议能力、现有 Connection 或默认选择器。

| 环节 | 当前状态 |
| --- | --- |
| 严格 checkpoint／delta schema 与有限物理行索引 | 已有 wire decoder，保持严格身份、尺寸、行号与字节限制 |
| `wirev2.ApplyLineDelta(base, delta)` | 已实现，返回独立完整 DecodedView，原输入 owner 不变 |
| 真实后端已 ACK 基线、delta／checkpoint 成本选择 | 未接通 |
| 主接收状态机协商及有限 resync、ACK 推进、Connection／UI | 未接通；既有路径继续拒绝 delta |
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
