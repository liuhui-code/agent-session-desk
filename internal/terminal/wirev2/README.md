# ADR-0097 wire 基础

[集中合同](../../../docs/TERMINAL_TRANSPORT.md)与[实施证据](../../../docs/testing/results/2026-12-03-terminal-transport-implementation.md)。目前此包未接入 DialPSMux／UI，不公布新能力，不改变已发布协议。

`Record` 校验物理头后才分配payload；`Fragments` 先验证完整逻辑总长，再逐片借用调用者的不可变payload；`Decoder` 只保留两个有限槽，小control可越过未完成view。半消息不发布，协议损坏后decoder拒绝继续读。

这些API不做JSON/schema/身份授权、记录进展／总限、credit、socket调度或屏幕应用；这些必须在连接层补齐后才能用于产品端点。不要把codec的安全信封当成可写PTY的权限。
