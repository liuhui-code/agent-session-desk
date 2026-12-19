# 只读 HTTP question 监听

Alpha 8 提供此功能，默认关闭、需显式配置。本轮没有真实 CLI 环境，示例是协议合同，不是任何品牌的默认端点。

Alpha 11 按 [ADR-0133](adr/0133-forwarded-attention-events.md) 撤除定时 HTTP 待办 GET。接收终端画面时筛选事件无需此配置。旧版行为见 [Alpha 10 的配置文档](https://github.com/liuhui-code/agent-session-desk/blob/v0.1.0-alpha.10/docs/ATTENTION_HTTP.md)。

把 `attention-http.json` 放在当前作用域 `metadata.sqlite3` 的同一目录，重开工作台生效。文件不存在则关闭功能；格式错误会使本次工作台启动返回配置错误。一个文件对应一个现有 Agent HTTP server，不会代你启动 server。URL 必须指向当前 CLI 实际使用的实例。

```json
{
  "schema_version": 1,
  "instance": "my-local-agent-server-stable-id",
  "events_url": "http://127.0.0.1:4096/events",
  "pending_url": "http://127.0.0.1:4096/question",
  "complete_snapshot": true,
  "fields": {
    "event_type": "/type",
    "event_data": "/properties",
    "request_id": "/id",
    "end_request_id": "/requestID",
    "session_id": "/sessionID",
    "pending_items": ""
  },
  "bindings": [
    {
      "agent_session": "native-agent-session-id",
      "credential_file": "bindings/original-run.json"
    }
  ]
}
```

`credential_file` 是按[已有 agent-bind 流程](AGENT_API.md)产生的私有原 Run 凭据文件，绝不能提交。相对路径相对于本配置目录。不会自动创建凭据；最多 128 个 Agent session 绑定。更换 Run 要显式更新绑定；不会按标题、cwd 或复用后的 session 名猜测。多个工作台作用域应使用各自映射，不能共用其他 scope 的凭据。实例名应跨端口变化稳定，但不能用于另一个服务器身份；服务器若重用 request ID，必须更换实例代次并先核实旧请求状态。

示例 SSE（`Content-Type: text/event-stream`）：

```text
data: {"type":"question.asked","properties":{"id":"q1","sessionID":"native-agent-session-id"}}

data: {"type":"question.replied","properties":{"requestID":"q1","sessionID":"native-agent-session-id"}}

data: {"type":"question.rejected","properties":{"requestID":"q2","sessionID":"native-agent-session-id"}}

```

原生 session／request ID 必须是 1–256 UTF-8 字节、无控制字符的字符串，在当前服务器实例内稳定；同一请求结束后不能用旧 request ID 表示新交互。

事件名固定为以上三个；`event_type` 留空时用 SSE `event:` 名称。JSON pointer 相对于事件根、payload 或 GET 根，`~0`／`~1` 分别表示 `~`／`/`，支持数组下标。`event_data` 留空表示事件 JSON 本身。`request_id` 用于 asked／GET 每项，`end_request_id` 用于 replied／rejected；`session_id` 三种事件及每个 GET 项都必须有。若真实接口字段不同，调整这些路径；无法通过路径表达的协议需要另加适配，不猜测缺失身份。

GET 示例：

```json
[{"id":"q1","sessionID":"native-agent-session-id"}]
```

包装为 `{"data":[...]}` 时配置 `pending_items: "/data"`。`complete_snapshot: true` 是操作者对“此 URL 一次返回其范围内全部待处理问题”的明确声明。该范围必须覆盖所有已配置绑定；不能用于部分分页、缓存旧列表或增量结果。本轮不实现分页。成功完整列表中的缺项只记为 withdrawn（结束原因未知）；GET 失败不会清除。

监听器只发 GET，不调用 POST question／permission、回答或批准。只有 POST permission 时，不能发现新审批。当前也不支持需额外鉴权 header 的服务、WebSocket 或游标重放；凭据文件只用于本地 Run 绑定，不会发送到 HTTP server。不要把认证秘密放进 URL。

成功建立 SSE 时读取一次完整待办，真实断开后的重连也如此。每条已绑定的 question 事件后做一次校准，GET 失败或非法响应保留旧事项。完整快照中的缺项记为 withdrawn。SSE 无法订阅时尝试重连，待办查询等待订阅建立。健康空闲的连接没有定时 GET 或定时断开。

UI 每秒独立读持久待办并沿用宠物提醒。连接或读取失败保留事项并显示不确定，查看／稍后仍不解决；继续在原 CLI 中回答。工作台退出即停止监听，没有退出后的共享 Host 监测保证。存储仍累计最多 256 项，包含已结束墓碑；满额会标为监听不可用，不会静默清理。

配置假设、竞态和容量边界见 [ADR-0117](adr/0117-readonly-http-question-attention.md)。当前定时行为及独立终端内容筛选见[本轮报告](testing/results/2026-12-18-forwarded-attention-events.md)。
