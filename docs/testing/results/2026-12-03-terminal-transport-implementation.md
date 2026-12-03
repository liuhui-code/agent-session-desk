# ADR-0097 传输实施记录

起点 `a7654f4`，目标保持 [ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md) 全部阶段。当前完成 A1 候选及下一阶段协议基础的局部验证；**A2 writer 预算、v2 连接／事件／credit／健康、行 delta、Windows 门禁尚未完成**。不是完整目标验收，不推送／发布，不操作用户安装或会话。

## A1：可见行缓存与重复推送

固定输入为 Alpha 6 源 archive SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，先应用 ADR-0095，再应用本目录独立 patch 和短模块。新源由 [prepare.py](../../../tools/experiments/psmux-transport-v2/prepare.py) 可重复生成；112 源文件与实际构建目录一致，Cargo.lock 未改变。原 compact 源／二进制不修改。

macOS darwin/amd64，Rust 1.95.0，真实本地 PTY、独立 `/bin/sh -i`，空配置／临时 registry/HOME／namespace。191×69，有限单行 nominal 100Hz（Python sleep10ms，并非精确100Hz）；后台输出期间进入冻结 copy，再观察约3秒。只保留结构计数，没有用户正文、剪贴板内容或凭据。未使用用户剪贴板或 Windows。

| 同条件探针 | 旧 compact／RED | A1 最终候选／GREEN |
| --- | --- | --- |
| 冻结复制，可见行变化 | 0 | 0 |
| 约3秒接收 | 277帧，6,692,348 B | 0帧，0 B，3.014s |
| 实际 rows_v2 构建 | 旧源无此计数，不倒填 | 42→42；缓存命中6→276 |
| 重复 push 抑制 | 旧源无计数 | 3→274 |
| 关闭视图 | 仍沿原 teardown | 缓存36,728→0 B，view client 1→0 |
| 原 shell/backend | 非本轮旧侧专项 | 关视图后 list-panes 可用，最后只清理 owned session，端点确认关闭 |

最终 native debug executable SHA256 `4e0f226eaae1bcc3a522a374cb657c6148d834f8b7f95f0c1d3a67b518954744`。这些是小样本重复工作与线上字节证据，不是 Windows 延迟、RSS或8小时稳定性结果；缓存仍需布局／metadata 字符串比较，不能宣称所有构建消失。

TDD 闭环：

1. 原候选冻结 copy 超过3帧，RED；先按 parser 身份／修订号／几何缓存并抑制重复画面。
2. 仅网络少帧仍每轮重建：诊断看到 rows-builds 增长。原因是取 clipboard／bell／squelch 通知也调用 `screen_mut`；新增无画面修改的通知排空 API，3个真实 parser integration tests GREEN。
3. 关闭缓存未释放：新 client 计数只接入一个移除入口，既有 `shutdown_client_stream` 另一路直接移除 slot。统一调用原 deregister 入口后通过。**原 teardown 已关闭连接与 writer，这不是发现原有孤儿线程泄漏。**
4. 转义搜索提示的合法 JSON 不能借用 `&str`，缓存签名解析失败；新增实际转义用例 RED，改 Cow 保留解码语义后5个缓存／投影测试通过。

另以最终 executable 执行 `TestCompactActualBackend`，PASS：混合旧 client、Unicode、OSC8、复制选区、搜索、500×200、真实高密度 producer 拒绝超限和原 shell 后续输入。macOS PTY 不等于 ConPTY；不能称 Windows 已验证。

## 证据与失败保留

原始结构记录、RED/GREEN、源 manifest 与摘要见 [evidence](2026-12-03-terminal-transport-implementation-evidence/README.md)。保留第一次 `cargo test --lib` 因 archive 缺上游 test 文件失败、错误 harness 入口、probe 参数错误与全量 Go 链接 ENOSPC；这些是探针／环境失败，不计产品回归。Go 串行包构建后原检查通过，未清理历史证据或降低产品检查。

下一阶段编解码基础会在独立提交追加；不能把孤立 codec 测试当实际 v2 端点已实现。后续必须继续完整协议能力协商、身份绑定、输入单次写入、可靠事件／消费credit、公平预算与行delta，再做原生 Windows 完整候选。

## Windows 与产品限制

当前固定 Go/runtime profile 与 updater 合同未切换；没有新能力广播、SQLite/TOML迁移或部署。旧协议仍有 clipboard／错误混在可替换画面和 response 排队的缺口，A1 未对此作强保证。

STAB-018 纯默认 shell 长时闲置 timeout 根因仍未复现。Windows 默认 shell 无 Agent、Agent 退出回 shell、实体输入／IME／粘贴、最右侧宿主滚动条、慢 host、资源／8小时闲置，以及完整 runtime 的更新／回退均待验。不因本地流量下降关闭现场问题；既有 updater 和删除撤销提交保留。
