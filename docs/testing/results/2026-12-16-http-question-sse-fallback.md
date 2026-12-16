# HTTP question：SSE 失败补漏修复记录

日期：2026-12-16。基线 `bf308667`，关联 ADR-0125、FL-020／FR-14、TC-ATTN-002。用户明确要求“按照模拟修复”。本轮只修复已复现的 HTTP 调度缺口，不以表单画面、CLI 品牌或推测字段替代真实接口合同。

## 根因与改动

旧 `Listener.connected` 在 SSE GET／Content-Type 校验失败时直接返回，后面的 `calibrate` 不执行。正常的 GET question 即使有待办也无机会写入本地事项，UI 和宠物同时没有提醒。401、404、503 和 200 普通 JSON 的模拟均能复现；不据此认定用户现场已命中这条路径。

生产修改仅在 `internal/attentionhttp/listener.go`：connected 返回是否建立过有效订阅；Run 在建连失败、上下文有效且 fallback 到期时串行 GET 完整待办。每次 fallback 完成后（含失败）至少等待原 refresh，正式 10 秒；原 SSE 1 秒重连保持。使用原 worker，没有新增 timer、goroutine 或并行数据库写入。连接尝试／请求耗时会延后下一次 GET，不承诺精确 10 秒或在途建连时并行补漏。

fallback 不把事件流标为健康；原 UI 降级／WAIT? 继续呈现已知事项。失败／非法 GET 保留原待办；完整空列表撤销为 withdrawn，不能写 resolved。原 Session/Run/pane、字段映射、显式绑定、去重、无 POST／终端输入和退出取消保持。正常 SSE 恢复后仍先订阅、缓冲，再校准，既有生命周期处理保持。

## RED → GREEN

先新增 fallback_test.go，再执行 `go test ./internal/attentionhttp -run 'Test(FailedSSE|FallbackRepeats|CancelStopsInflightFallback)' -count=1 -json`。旧代码退出 1：3 顶层／7 含子项失败，原因均为预期的 fallback GET／事项未出现；日志 `/tmp/asd-http-fallback-red.jsonl`。四个状态子项确认建连失败后的漏报；另两项停在重复校准和在途 GET 从未开始。

生产修复后，HTTP 包全量定向 `go test ./internal/attentionhttp -count=1 -json` 14 含子项通过；跨 HTTP／pet／UI／CLI 的定向组合 12 含子项通过，均退出 0。

- 四种 SSE 失败仍取得一项原 Run pending，四次以上快速重连仅一次 fallback GET（将 refresh 设为一小时以检验限频），不报告 healthy、不发 POST。
- 持续故障时重复校准不推进同请求版本；GET 500／非法列表保留原项；完整空列表将其版本推进一次并记 withdrawn；恢复 SSE 后恢复正常健康状态。
- 取消真正的在途 fallback HTTP GET，服务端请求上下文结束，listener 回收且不继续重连。
- pet 集成沿用原 5 秒期限，模拟 SSE 与终端枚举同时失败，实际 SQLite→Manager→Model 独立待办读取→Companion 显示原 Run 的 Question／WAIT?，不是画面推断。恢复 SSE 后由 GET 完整缺项撤销；零终端输入。原 SSE／枚举失败路径同跑。

## 最终检查

最终普通／race 各 1434 顶层／3297 含子项通过，191 顶层／248 含子项显式环境跳过，0 失败；27 测试包、6 无测试包，两条命令退出均为 0。vet、module verify、源码／catalog／diff 检查和两个 Windows 测试程序交叉构建通过。

命令、计数、退出码和 Windows 交叉构建摘要见[检查记录](2026-12-16-http-question-sse-fallback-checks.json)。覆盖完整普通／race、vet、module verify、500 行、catalog 和 diff 检查。前次服务重启后，原完整两轮 JSON 均有 27 测试包 pass、6 无测试包且零 fail，但进程退出句柄丢失；为捕获确切退出码，又运行最终两轮，并把退出码保存到独立文件。没有把被中断的句柄当作已取得退出码。

Windows attentionhttp／pet 测试程序只交叉构建，未在 Windows 执行。catalog 的 339 个设计用例仍为 designed/not_run，生成器成功不算产品测试。

## 范围与交付

本地模拟与组件链路验证不能代表真实 Huawei CodeAgent HTTP 实例或 Windows 实机已联调。仍需配置真实 URL、字段与原 Run 绑定；鉴权、未知事件／未绑定 Session 的接入状态没有由此自动解决。本轮不添加 POST、自动回答／批准、画面识别、自动猜测 Session 身份，也未更新 demo、推送或发布。

同步 ADR-0125、ADR-0117 后续说明、ATTENTION_HTTP、Feature Ledger、Decision 与 TC-ATTN-002／派生目录。尝试将两个说明文件委派给 CodexSaver bounded_impl；路由器 protected-domain production 返回 needs_codex，0 API 调用、无 worker 补丁或检查。主模型接手全部实现、文档、审查与验证，没有绕过重试。仓库 Git 提交为本报告及实现的同一提交，具体 hash 可由该文件的 Git 历史核验。
