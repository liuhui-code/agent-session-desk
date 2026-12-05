# ADR-0097：可靠宿主事件与实际输出边界

基线 `ed10ac3`（其父系保留 `886e811` 及 updater、删除修复）。本轮继续实施第4.24节，默认 v2／生产 profile 保持关闭；不推送、发布、部署或连接 Windows。本文的“宿主”验证均为隔离 Writer，不访问真实剪贴板。

## 已实现

- `HostClipboardSource` 单 reader／单 pending owner；从已验证连接绑定本地 Session、Run、View generation、删除代次。未 claim 的事件归 Connection 管理，撤权立即回收；`Claim` 原子复核、只授予原请求一次宿主尝试。已 claim 的存储等真实尝试结束才释放。
- UI 不经过 legacy latest-string clipboard 通道；可靠事件独立于可替换画面。全工作台一项宿主副作用在途；与原 visible-copy／legacy 路径串行，等待写出不在 Model.Update 执行 I/O。不安装可观测 output 的嵌入 UI 不订阅／执行可靠请求。
- CLI 的唯一原始 output 安装 fence，保留真实 Fd，不虚构非终端描述符。不新增输出 executor、后台轮询、无界队列或重放；只输出 ASD 生成的有限 OSC52。
- fence 跨 Write 分段匹配，并在含最后字节的原始 Write 返回后才完成。短写／写失败／关闭采用固定安全错误；真实在途 Write 未退出时关闭不提前归还 owner。`request_sent` 不证明宿主已修改剪贴板。
- 可靠事件发起前预付生成序列、框架副本及 metadata 的保守额度；完成使用既有消费回执及原 Write fence，旧目标不转投新会话。Program 退出后撤权、关闭 fence、收尾尚未执行的 UI 命令，包括已 claim 但输出准入失败的分支。

入口：[权限 owner](../../../internal/terminal/host_intent.go)、[Connection source](../../../internal/terminal/v2_connection_host.go)、[唯一输出 fence](../../../internal/hostclipboard/output.go)、[UI 接入](../../../internal/ui/workspace_host_output.go)、[CLI output](../../../internal/cli/workbench.go)。

## 设计依据与 RED／GREEN

Context7 官方包索引对 Sequence／WithOutput／Raw 的查询仍返回 **v2.0.0-beta.6** 通用条目，不能当作依赖升级或固定版本证据。实际依据为仓库依赖 Bubble Tea **v2.1.2**：`clipboard.go:30`、`tea.go:848–849/940–964/1323–1359`，以及 `tty_windows.go:36`、`raw.go`；框架 Sequence 只保证消息顺序，`execute` 缓冲后由 `flush` 才执行 Writer.Write。相同版本源码及哈希沿 evidence 清单核查，独立实现，没有复制框架或 iTerm2 产品代码。

| 原始记录 | 结果及边界 |
| --- | --- |
| 01／02 | 无本地 intent API 的 RED；撤销未 claim 请求及额度归零 GREEN |
| 03／04 | 无输出 fence 的 RED；分段、慢返回、短写、写错和关闭 GREEN |
| 05 | Session/Run/generation/删除代次、重复 claim／completion、已 claim 关闭与保留 owner 回归 |
| 06／07 | UI 无实际输出屏障的 RED；接入后 pending 不提前完成，普通窗口 Update 可继续；旧 clipboard／visible-copy 回归 |
| 08／09 | 实际 Go wire＋真实 Tea 程序：重复源事件只生成一次完整 OSC52，消费回执到达。首轮仅立即检查异步退出的预算，观察到 3374 B 尚在退出；改为等原 owner 退出的有界断言后归零，不把未退出等同泄漏或提前减账 |
| 10／11／13 | 原生夹具先被严格拒绝：只读 View 缺 input-receipt、直接订阅越过异步 applied ACK；改用真正 Connection 所需能力和原输入 ACK fence 后，通过真实 Unix PTY 的 live parser→事件→Connection→替身 Writer→消费；原 shell PID/token 保留 |
| 12 | 表驱动输出失败、实际 UI 去重、退出前命令未执行／准入拒绝、Fd 保留通过；没有 OS clipboard 调用 |

## 门禁

冻结源码后完整普通与 race 各 **2,928 pass／2 Windows skip**，1,235个顶层通过；23个测试package通过、4个无测试package，零失败。普通192.827s、race201.551s、vet2.100s、module1.988s；检查前后897份Go／模块输入完全一致。产品500行与 catalog generated 检查通过，339 designed/not_run 保持。Windows Go主程序及CLI／terminal／UI三测试二进制交叉构建通过（大小／摘要见清单），没有Windows执行。原始日志及源码指纹见[证据清单](2026-12-05-terminal-reliable-host-output-evidence/README.md)。Windows 交叉构建不计 Windows 执行；339 catalog designed/not_run 不提升。

## 剩余完成条件

本轮接通的是程序 OSC52 可靠宿主链。用户 yank／pointer-copy 的原始来源与同操作后端 OS clipboard 抑制、全部 copy 键／prompt、慢消费者共同饱和、公平性／整体资源／RSS、自动 view 同步及行 delta 继续推进；不能把本轮副作用租约当作全池门禁完成。特别地，Bubble Tea stdout 写阻塞／Windows Terminal 实体响应仍是独立边界，未宣称修复普通 Windows 纯闲置 freeze 或宿主滚动条。

Windows 待验：实际终端模式与 Fd 保存／恢复、OSC52 策略与真实剪贴板、快速切会话／删除时宿主调用、慢宿主写出／退出、原生 shell／Agent／IME，以及 ADR-0097 D 的完整候选包和8小时闲置。未操作用户安装或会话。
