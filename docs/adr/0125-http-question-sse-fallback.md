# ADR-0125：SSE 建连失败时继续校准 HTTP question 待办

- 日期：2026-12-16
- 状态：按用户“按照模拟修复”实施；本地模拟验证，真实 CodeAgent／Windows 待验
- 关联：FL-020、FR-14、TC-ATTN-002；扩展 ADR-0117

调研模拟确认：旧监听器只有成功建立 SSE 后才 GET 完整 question 列表。事件入口返回 401、404、503，或 200 application/json 时，即使待办 GET 正常且已有请求，也只会重连，不产生事项。此为代码层可复现缺口，未证明它是用户现场的唯一根因。DevEco 视觉适配不作为本 HTTP 链路修复证据。

保留原单 worker、串行校准和显式原 Session/Run 绑定。一次 SSE 建连失败返回后，若父上下文仍有效且 fallback 到期，则读取原配置的完整待办 URL。首次失败可立即校准；每次 fallback 完成（含失败）后至少等待现有 refresh 间隔，正式值为 10 秒。SSE 重连仍用原 1 秒间隔，实际 fallback 时间受连接尝试、GET 和调度影响，不承诺精确 10 秒发现或瞬时提醒。没有新 timer、goroutine 或并发数据库写入。

fallback 成功只代表 GET 列表可读，事件流健康仍为 false，沿用来源降级及 UI／宠物 WAIT?。已有事项可继续显示；成功完整快照发现新请求或把缺项记为 withdrawn，不能据此称已回答或已批准。失败、非法或不完整 GET 保留已有待办。HTTP 请求超时、容量限制、退出取消、无 POST／输入、字段映射、未绑定 Session 的拒绝和同请求去重保持。

正常 SSE 成功路径继续先订阅、缓冲，再校准 GET；恢复连接后按原流程工作。此次修复仅覆盖建连失败后的补漏，不提供鉴权配置、自动发现端点／原生 Session、未知事件转换或后台常驻 Host，也不解除显式身份绑定。连接仍在尝试时不并发启动 fallback。

RED→GREEN、限频、GET 失败保留、清除、SSE 恢复、取消和 SQLite→Manager→UI→Companion 投影见[实际记录](../testing/results/2026-12-16-http-question-sse-fallback.md)。本地模拟及 Windows 交叉构建与实机分别记账；当前 Alpha 9 发布物不因本地源码提交而改变。
