# 2026-12-02：提醒鲜度与原流健康分层修复

本轮在 `cbc7493` 上实施用户批准的 iTerm2 参考方案，决定见 [ADR-0089](../../adr/0089-bounded-attention-freshness-and-stream-health.md)。保留已有桌宠表单、会话删除、键盘、Markdown、流与 TUI 提交；没有连接 Windows、操作日常会话／剪贴板／真实 Agent，未部署／推送／发布。

## 根因与实际改动

上一轮[固定源码及诊断](2026-12-02-iterm2-status.md)已证明：原终端连接仍正常时，一次 Workspace 失败会发布 known=false，导致 FREE→LINK→FREE；任一不可达 pending 也会覆盖其他有效提醒。该 bool 同时承载观察是否可用、连接健康与提醒投影，且没有最后成功读取时刻。不能据此认定 Windows 现场是哪一步刷新失败。

本轮改成有界 `AttentionSnapshot`：Items、读取完成时间、fresh/stale/unavailable、原 Session/Run/BackendID 的 stream 健康分开保存。任务证据仍来自原显式事项／有边界的表单推断，输出活动仍是独立信号，不拿静默／程序名猜 Agent 内部任务状态。

| 条件 | 现在的行为 |
| --- | --- |
| fresh，无到期提醒 | FREE，保持“无待提醒事项”的原义 |
| 一次短暂刷新失败，无到期提醒 | 保留最后观察，窗口内 FREE?，不立即装作原终端断开 |
| 已有 pending，但观察过期／目标不可达／本来就是推断 | WAIT? 与最后观察数量，不自动清除、不遮盖其他可达事项 |
| 没有成功基线／超过 15 秒观察窗口，无 pending | LINK，避免无限显示旧 FREE |
| 确定原终端流失败，无 pending | 立即按原目标发布故障并显示 LINK，不等下一次发现 |
| 过期／不可达事项的点击 | 只恢复原工作台；键盘／直接导航提示刷新，仍不能回答或批准 |

15 秒是本轮显示与导航鲜度预算，不是 Agent idle 阈值或 Windows 响应保证。只有接纳的成功读取可以推进时间；worker 完成时间随回执携带，Update 延迟、form poll、重绘、稍后／查看和重新发布不能延长窗口。即使打开动作开始时新鲜，迟到 OpenAttention 回执也再次检查。

桌宠复用现有动画／paint 路径纯计算老化，不加 timer 或轮询；显示期限受原动画周期影响。隐藏后点击直接以当前时间检查，恢复显示时老化。新鲜同值快照仅更新期限，保持眨眼相位且不多 paint。末帧／历史与用户输入路径未改。

## 可核对的代码

- `internal/session/attention_observation.go:7,33,40,63`：15 秒窗口、分层快照、有界 Clone、当前时间／原目标的导航条件。
- `internal/ui/model.go:262,427,430`、`attention_observation.go:8`：仅接纳当前 generation 的完成时间，独立投影当前原流；失败保留时刻，重复发布不续期。
- `internal/ui/workspace_failure.go:24`：实际失败立即发布；`attention.go`、`attention_companion.go`、`form_inference.go` 的入口／回执统一检查，仍经 Manager.OpenAttention 与原 FIFO／Run/version 守卫。
- `internal/pet/live.go:31,93`、`model.go:40,61`：同一 typed 快照传递／投影，不可达项标不确定而非全局覆盖；过期只改表现／导航，不改 pending。
- `internal/pet/window_windows.go`：原生唤醒采用同一投影，paint 老化；相同可见状态不刷新画面／重置 blink。代码交叉编译，未在 Windows 执行。

最终源成员、父提交指纹及交叉构建产物 hash 见 [sources.json](2026-12-02-observation-status-evidence/sources.json)。iTerm2 固定来源和 GPL 许可说明沿 ADR／上一轮 manifest，本轮无上游产品代码移植或新增依赖。

## TDD 与回归证据

[证据目录](2026-12-02-observation-status-evidence/)均为公开合成会话／错误／时间，不含用户表单或普通输出。

| 一条行为 | RED | GREEN／最终回归 |
| --- | --- | --- |
| 可达待办不被另一不可达项遮盖 | `red-partial.log.txt`：原投影 unknown／LINK | `green-partial.log.txt`：保留审批、数量与 WAIT? |
| 时间不可由重复发布续期 | `red-freshness.log.txt`：新合同尚未定义，API 编译 RED | `green-freshness.log.txt`：fresh→stale→过期、未来时间与重发边界 |
| 短暂失败不是连接丢失 | `red-transient.log.txt`：stale 仍被投为 LINK | `green-transient.log.txt`：FREE?；typed observer 迁移中一个旧测试字段编译错误另存 `observer-api-migration.log.txt`，不当作运行故障 |
| 实际流故障及时发布 | `red-stream.log.txt`：观察者没有收到故障 | `green-stream.log.txt`：收到原目标 StreamFailed |
| 过期键盘／桌宠入口不导航 | `red-navigation.log.txt`：两个入口都获得旧权限 | `green-navigation.log.txt`：保留原 tab，复用既有刷新 |
| 迟到成功不是新观察 | `red-delayed-receipt.log.txt`：接收时间重置鲜度 | `green-delayed-receipt.log.txt`：保留完成时间、判不可用 |
| 迟到 OpenAttention 不越过过期边界 | `red-late-open.log.txt`：已切到另一 tab | `green-late-open.log.txt`：原 active 保持 |

最后[定向 race](2026-12-02-observation-status-evidence/final-targeted-race.log.txt)有 15 项顶层／17 含子项通过，覆盖上述行为、原 stream 保持可输入、精确 Session/Run/pane 故障范围、长期失败／UI 停顿老化、已有 pending 不被解决、陈旧点击只恢复、同值新读续期但不重绘／重置 blink、四种 DPI 的 FREE?／WAIT? caption 边界。

原显式／推断表单、去重／清除／Run 更换、snooze、点击重核验及输入计数由完整回归覆盖。旧研究日志保持原义；诊断测试已更新成新合同期望，测试专用的 knownObservation helper 只构造 fresh 或“无基线未知”，不充当产品兼容分支。

## 完整检查、资源与兼容

Go 1.27.4，macOS。本轮 `go test ./...`、`go test -race ./...`、`go vet ./...`、`go mod verify` 通过；日志分别见同名文件。显示 cached 的包明确沿用 Go 缓存。完整检查后仅补两条测试断言（刷新失败后原终端输入与 caption 设计边界），最后定向 race 已执行；产品代码没有在完整检查后再改动。

Windows amd64 产品交叉构建、pet／UI 的 Windows 测试二进制编译通过；产物仅位于 `/private/tmp`，没有安装或执行。重新编译已包含最后两条测试；交叉编译不等于原生 Windows 或实体桌面验收。

产品源文件物理行数检查通过，仍全部 ≤500 行，model.go 489／workspace.go 496。339 项测试目录检查通过，TC-ATTN-018 增加 ADR-0089 引用，设计状态保持 designed/not_run；派生索引按工具生成，不将本地局部执行写成完整 catalog 验收。

新增一个读取时间与标量健康信息，Items 上限仍 256，原唤醒保持合并；没有新增输入／输出队列、长期历史、表单正文存储、轮询、每会话驻留或每事件 goroutine。现有双边界有界快照复制次数不增加。256 项纯投影[三轮基准](2026-12-02-observation-status-evidence/projection-benchmark.log.txt)为 8,811／9,202／9,943 ns/op，均 0 B/op、0 allocs/op；这是本机微基准，不是 Windows RSS／私有内存、原生通知资源或用户反馈延迟实测。

SQLite v12／TOML／便携包与后端版本不变；内部 Go AttentionObserver／Companion.Publish 改为一个 AttentionSnapshot，Windows 替身和适配说明同步。颜色、尺寸、字形与四姿态素材沿现有 design tokens／资源，未引入新样式或角色缓存。

## 剩余范围

本轮修复的是已证实的 LINK 误跳、全局遮盖和观察时效／导航边界；尚未确认用户 Windows 的具体 List／SQLite／超时来源，真实 Agent、睡眠／最小化／恢复与多会话实机仍待验。需要用不含正文的错误类别／耗时、原流是否可输入及 scoped 身份对照，不能从 LINK 标签倒推错误层。

OSC 7501／21337、完整 shell 生命周期、准确原输出序号尚未接入固定后端；host_progress 本身也不足以证明 task running/done/waiting，本轮没有添加未使用字段或应答未支持能力。任意自定义 Agent 的内部状态仍可能未知；保留当前表单推断并明确来源，不因“没有 pending／没有输出”宣称任务空闲／完成。Ctrl+V、Enter、Markdown、会话删除与其他 Windows 待验项沿前序记录，不因本轮本地通过而关闭。
