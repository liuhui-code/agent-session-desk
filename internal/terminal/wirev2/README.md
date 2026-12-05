# ADR-0097 wire 基础

[集中合同](../../../docs/TERMINAL_TRANSPORT.md)与[实施证据](../../../docs/testing/results/2026-12-03-terminal-transport-implementation.md)。目前此包未接入 DialPSMux／UI，不公布新能力，不改变已发布协议。

`Record` 校验物理头后才分配payload；`Fragments` 先验证完整逻辑总长，再逐片借用调用者的不可变payload；`Decoder` 只保留两个有限槽，小control可越过未完成view。半消息不发布，协议损坏后decoder拒绝继续读。

原始记录API不做JSON；另有`InspectJSON`／`JSONDecoder`实现[结构预检候选](../../../docs/TERMINAL_TRANSPORT_JSON.md)：固定字段span／集合和重对象白名单、报价、错误封闭，但完整schema、类型、身份及实际typed分配仍待实现。记录进展／总限、credit、socket调度或屏幕应用也未接入；不能把任一层过检当可写PTY权限。旧v1不调用本包，密集报价校准及Windows门槛仍开放。


接收所有权（ADR-0097 §4.26）：产品 v2 候选从 binary bound 前启用 `Decoder.Owned(budget)`，保持同一 message-ID 历史；只能使用 owned reader API。完整声明 body 在分配／读取前支付，view 从单一数组转交 immutable typed owner；`DecodeView` 对任意外部字节仍复制。`OwnedMessage.Borrow()` 只读，到 Release／View 转交即结束；control借用不可跨下一项，不能保留或修改slice。`ViewDecoder` 必须在读入结束后 Close；其非view返回值只借用到下一次Next／Close。控制进展的8KiB固定容量独立预付，未释放不接管下一项；关闭不等于所有外部view／event owner退休。此API不改变线协议，也不代表行delta已应用或生产默认已启用。
