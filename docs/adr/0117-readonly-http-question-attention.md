# ADR-0117：可配置的只读 HTTP question 监听

- 日期：2026-12-15
- 状态：已接受／源码实现；本地模拟与未来真实 CLI 联调分别记账
- 关联：FR-14、FL-020；细化 ADR-0006/0089，扩展 ADR-0049 的合作式来源边界
- 授权：用户要求不依赖 CLI 品牌，按已知 question 生命周期及 GET 待办实现；未知协议留在配置边界

## 决定

工作台可选择加载 metadata.sqlite3 同目录的 `attention-http.json`，一个工作台一个服务器订阅，所有绑定共用一个读取 worker；没有配置时不启用。只向配置的同源 HTTP(S) URL 发 GET，不跟随重定向、不使用环境代理、不读取 Agent 配置、不创建新的 Agent server。没有 POST、回答、批准、键盘注入或统一聊天框。工作台正常退出取消读取并关闭连接，UI 退出后的持续监听仍未实现。

SSE 只处理 `question.asked`、`question.replied`、`question.rejected`，分别归一为 question 的 pending、resolved、withdrawn。其他事件不触发额外 GET。POST question 不是监听入口；仅有 POST permission 仍无法发现新审批，本轮没有 permission 监听支持。拒绝／已回答只代表交互结束，不代表任务成功或批准。

URL、JSON pointer 字段路径、事件 payload 包装及根待办数组路径全部显式配置，无品牌路径默认值。当前协议假设见 [配置合同](../ATTENTION_HTTP.md)：SSE JSON 或 SSE event 名称，生命周期按请求有序，稳定且不重用的 request ID，关闭事件含原 session ID，GET 返回指定范围全部待处理问题。分页／增量列表不能声明为 complete_snapshot；当前不实现分页。鉴权 header、WebSocket、SSE 游标重放和任意脚本转换不在此切片。

## 身份与幂等

配置的稳定服务器实例名＋Agent session ID 明确映射到已有 `agent-bind` 凭据，凭据固定原 ASD Session/Run。远端字段不能选择／替换 Run。Store 每次上报仍验证原绑定、停止／删除状态；HTTP 适配不调用终端枚举认证，不将终端暂时断连误判为请求结束。提醒导航继续经 Manager.OpenAttention 验证实际后端原身份。

事项 ID 由协议命名空间、服务器实例、完整 ASD Session/Run、Agent session 和 request ID 的确定性 SHA-256 截取 128 位生成；完整结构来源在 AttentionEvent 的可选 `origin` 元数据中重验，冲突拒绝。origin 四个字段各 1–256 UTF-8 字节、无控制字符，纳入既有 fingerprint／总正文限额；旧事件省略该字段仍可读取。UI 的 Detail 只显示回原终端回答的说明，不暴露协议 JSON，也不保存问题正文或回答。同状态重送不推进 version／重置稍后；结束墓碑不复活，新交互必须新 request ID。沿用已有数据库 schema 与总计 256 条（含墓碑）容量，满额明确失败，不丢弃证据。本轮没有新增表或迁移。

## 启动、重连与校准

先建立 SSE 并用有界 reader 缓冲，再 GET 完整待办；连接结束后按 1 秒间隔重连并重新 GET，不依赖服务端重放。连接最多 60 秒后轮换，此外每 10 秒及每个已识别 question 事件后校准。GET 超时 5 秒、正文 1 MiB、最多 256 条；SSE 单帧／单行 32 KiB、队列 64 项，溢出结束连接并重新校准。reader 和 worker 一起取消回收。

HTTP 错误、超时、非法／过大／重复身份列表不会作为空列表，保留最后已知 pending 并发布来源不确定状态。只有完整且全部验证通过的 GET 才按已绑定来源核对缺项；缺项写 withdrawn，明确“不再待处理，结束原因未知”，不能写成已回答／已批准。重开工作台通过持久来源恢复这种关联。存储提交失败也标监听不可用，重试保持同一 ID。

事件与快照没有共同 sequence／原子游标，不能声称完整事件历史、exactly-once 或瞬时零误差。初始 GET 期间排队的旧 asked 通过事件后的 GET 再校准；短于观察缺口、且已结束的交互可能不可恢复。本地模拟验证当前待处理补漏，不替代服务端时序合同。

## UI、宠物与鲜度

Manager 提供只读 PendingAttention；UI 独立单读取、1 秒调度，不等待 Workspace／Terminal.List、不受 view 正在连接影响。成功仅替换显式待办；失败保留旧项并标不确定。旧 Workspace 结果不能覆盖独立结果；删除／稍后提醒推进读取代次并取消旧任务，关闭模型后忽略迟到结果。读取完成时间才推进待办观察时间。

HTTP 来源不可用、metadata 读取失败及后端枚举不确定分别保留其含义；保守沿用整体 stale 导航约束，不伪造目标可达。显式事项沿用同 Run 屏幕推断压制、已查看／稍后不解决、现有 UI 标记和 AttentionSnapshot→Companion.Publish。无独立宠物监听器。未打开／后台会话同样由 HTTP 来源覆盖，但必须先有显式原 Run 绑定。

## 验证与开放项

见 [本轮报告](../testing/results/2026-12-15-http-question-attention.md)。本地 httptest／SQLite／UI／宠物投影不代表真实 Agent、Windows 桌面或发布接受。未来须核实实际 URL／字段、完整列表范围、session/request 身份、自动拒绝／取消／退出的关闭行为、鉴权与服务器重启后的 ID 规则；未验证前不宣称任何品牌兼容。资源数字是防御上限，不是实测长稳或延迟承诺。

2026-12-15：本 ADR 的已实现切片已随 [Alpha 8](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.8) 发布，准确产品源 a1741d4e。正式 CI、草稿及公开匿名六附件验证见[发布报告](../testing/results/2026-12-15-alpha8-release.md)；不提升本 ADR 其余开放门槛，真实 CLI／Windows 实体交互与完整资源接受仍按各自证据记账。

## 后续：SSE 建连失败的 GET 补漏

2026-12-16，用户授权按模拟修复，见 [ADR-0125](0125-http-question-sse-fallback.md)。旧连接失败直接返回、未读待办的历史行为和证据保留。当前源码在建连失败后进行串行、有界的 GET 校准，每次 fallback 完成（含失败）后至少间隔原 refresh（正式 10 秒），不受 1 秒 SSE 重连放大；成功不标事件流健康。GET 失败保留状态，完整列表缺项仅 withdrawn，取消一并结束请求；正常连接继续先订阅再 GET，显式原 Run 绑定保持。新[本地模拟记录](../testing/results/2026-12-16-http-question-sse-fallback.md)不能替代真实 CodeAgent／Windows 验证；本轮未发布。
