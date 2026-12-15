# 2026-12-15：只读 HTTP question 监听本地验证

## 范围与版本

- 基线：main `bb7e021f`；本轮新增 ADR-0117，提交记录随代码保存，不推送或发布。
- 平台：本机 macOS；复用隔离的 Go 1.27.4 工具链、临时缓存／数据库和 httptest 回环端口。未访问真实 CLI HTTP、私人会话或日常终端。
- 本轮仅实现通用可配置 question 协议，不声明 OpenCode、Claude、Codex 或任何品牌兼容。URL、SSE 包装／字段和完整 GET 范围均须配置确认。

## RED 与修复记录

1. 先加入生命周期、会话隔离、GET 失败及重启校准测试；新包无实现时出现 `undefined: Listener / Config / Fields / New / Binding`。
2. 独立 UI 刷新回归先出现 `loadAttention / invalidateAttentionRead undefined`，再加入 Manager 只读查询和独立读取／调度。
3. 初始 Go 不在 PATH、默认缓存目录不可写；改用此前隔离工具链和 `/tmp` 编译缓存。沙箱禁止 httptest 绑定临时端口，随后仅为本地模拟检查使用获准的沙箱外执行，没有访问真实 Agent。
4. 测试夹具修复单独留界：重启用例必须为两个 URL 设置相同 origin；CLI fixture namespace 改为仓库要求的 `asd-` 前缀；UI harness 在异步 health 引发读取后等待完成，避免对 nil command 调用。不是产品错误被吞掉。
5. 首轮全量在 CLI 链接时出现 `mapping output file failed: no space left on device`，不能计通过。删除本轮新建临时编译缓存并复用旧缓存后，中间版本完整普通测试通过；最终检查前清理可再生成的临时 Go 缓存，释放约 2 GiB，保留工具链与模块缓存。

## 模拟覆盖

| 行为 | 自动化证据 |
| --- | --- |
| asked 建立、replied 结束、rejected 撤销；结束先到及迟到 asked | attentionhttp 生命周期测试，真实 SQLite |
| 同事件／GET 重复不推进版本；结束墓碑不复活 | 生命周期、重连测试 |
| 同 request ID 跨绑定会话、原 Run 区分；未知 Agent session 忽略；停止 Run 拒绝 | 同 ID 隔离和生命周期测试 |
| 启动 GET 补已有请求；SSE 断线期间请求新增／结束，重连补漏 | httptest SSE／GET＋SQLite |
| GET 500／非法数组不清除 pending；重开 listener 后仍可关联旧项并校准缺项 | snapshot 测试 |
| 可配置 JSON 包装／字段、SSE event 名、多行；超大帧失败关闭 | decode／SSE 测试 |
| listener 只发 GET，未知 permission 事件不建立审批；无 POST／终端输入 | HTTP handlers 检查、UI／宠物集成 |
| 终端枚举失败／忙、view 正在连接也独立刷新；旧 Workspace 不能盖回旧待办；读取失败保留 | UI 独立刷新、Manager 查询测试 |
| 删除／稍后提醒前旧回执不能复活；attach 模型仍接收显式读取；关闭模型拒绝新任务 | UI 代次与关闭测试；不等于原生 full-screen attach 验收 |
| HTTP→真实 Store→Manager→UI→Companion→宠物问题数量，再关闭归零；终端枚举持续失败 | pet HTTP 集成测试，无实际窗口／用户输入 |
| 可选配置关闭、格式拒绝、相对私有凭据路径、原 Run 绑定、取消关闭连接 | CLI 配置／生命周期测试，后端路径故意不可执行 |

每个 GET 的全部条目先校验，再修改状态；缺项只撤销本适配器、实例及明确绑定的原 Run 请求，不影响其他合作式待办。关联存于 origin 元数据；UI 只显示回原终端回答的说明，不写入问题正文。

## 最终检查

- `go test -p 1 ./...`：最终源码普通全量通过，见 [原始输出](2026-12-15-http-question-attention-evidence/go-test.txt)。
- 本轮 13 项新增顶层行为／2 个子场景的 `-race -count=1 -v`：全部通过，见 [专项输出](2026-12-15-http-question-attention-evidence/targeted-race.txt)；子场景不另算独立顶层测试。
- `go test -race -p 1 ./...`：通过，无数据竞争报告，见 [原始输出](2026-12-15-http-question-attention-evidence/go-race.txt)。
- `go vet -p 1 ./...`：通过。
- `go mod verify`：`all modules verified`。
- `python3 -B tools/ci/check_source_limits.py`、`python3 -B tools/test_catalog.py check --generated`、`git diff --check`：通过。catalog 仍为 339 个 designed/not_run，仅校验设计文档。
- [本轮 Go 文件及模块指纹](2026-12-15-http-question-attention-evidence/source-sha256.json)。生产文件均不超过 500 物理行，未新增第三方依赖。

实现前通过 Context7 核对 Go 标准库 HTTP 请求取消、流读取、响应关闭与重定向合同；实际编译和测试使用上述固定 Go 1.27.4。

## 能力边界与未来实机

GET 必须是当前、完整且覆盖已配置绑定范围的权威待办快照，不能把第一页或增量结果声明为完整。SSE 与 GET 无共同序列／原子快照，事件后及定时 GET 只校准当前状态；短于断线缺口、已结束的请求不保证恢复，也不承诺完整历史或瞬时零误差。缺项为 withdrawn，不能猜测批准／回答结果。

本轮不实现 POST permission 的发现能力、不调用 POST question／permission、不实现鉴权 header、WebSocket、分页或 UI 退出后的 Host。保留 256 项含墓碑容量；满额显式失败且状态不丢。来源读取失败／终端枚举不确定保守显示最后观察和不确定，不能靠 UI 刷新伪造 HTTP 来源健康。

未来实机须补实际 CLI 版本、server 实例共用关系、URL／JSON 路径、session/request 稳定身份及关闭字段、完整列表范围、断线／自动拒绝／取消／Run 退出、Windows UI／宠物点击和真实资源成本。本轮不提升完整 FL-020、339 个 designed/not_run 目录用例或发布接受。

## 委派与复核

按 AGENTS.md 尝试把只读 UI 刷新调查交给 CodexSaver；路由在调用模型前返回 `needs_codex`（保护范围命中），无 DeepSeek 模型调用、无 worker 补丁采用。Codex 接手全部实现、文档、最终 diff 审查和验证。未因路由拒绝改写任务或绕过保护检查。
