# ADR-0081：终端流错误分型与完整记录边界

2026-12-01，按用户要求接受。关联 FL-005/012/016/018、TC-TRM-013/021 与 TC-LIFE-007；细化 ADR-0015/0016，不改变后端的进程所有权、失败后只读／显式重试和未发送输入不重放的约定。

用户报告 Agent 退出回原 shell 后，空闲一段时间发生 `terminal stream read failed or exceeded frame limit`。该旧文案来自 Scanner.Err 非空分支；它混合超时、实际 token 超限、连接重置等原因。正常 EOF 另有分支，正常静默与 NC 本来不会报错。现有信息不能证明现场是哪一种，也不能从断流推断 shell／Agent／Run 已退出。

已证实的两个缺陷分别修复：按 ErrTooLong、EOF、timeout、关闭及数值 OS 错误分型；只记录分类／固定限额／OS 编号，不输出底层错误正文、端点、密钥或终端内容。另为 Scanner 设置协议 split：LF 才完成记录，允许 CRLF；EOF 前未以 LF 结束的 JSON 不能建立交互权限。保留既有 2 MiB 线记录上限（含分隔符）、身份／屏幕／控制字符验证和单最新画面缓存，不通过增大限额消除错误。

连接初始化成功后不设置新空闲计时器。独立 Next 的 context 超时不撤销整个连接；真实读取错误仍关闭该视图的输入权限，保留原 Session/Run/Tab 与已观察画面，显式重试重新核对原目标，不自动重启／重连／重放。不将所有 timeout 当成正常空闲忽略；Scanner 错误终止后也不能直接继续 Scan 假装恢复。

本轮不改 psmux、ConPTY 或 Agent 退出序列，不主动发送 reset／Ctrl+C／退出命令来猜修现场问题。固定后端超时判定、本地协议连接、真实回环 TCP、UI 代次和独立 POSIX PTY 证据分别记录；它们不组合宣称一次 Windows 端到端执行。

**现场断流根因及症状修复仍待确认**：Windows 未启动，本轮无连接；后续需在同一原 pane 捕获实际错误分类、限额／帧大小、时间与后端 reader/writer 退出原因，并验证真实 Agent 退出后原 shell 的读写。不得将本次错误分型、EOF 边界修复或本地通过写成已修复 Windows 现场冻结。实际证据见[报告](../testing/results/2026-12-01-terminal-stream-after-agent.md)。

## 2026-12-03 纯默认终端闲置新报告的诊断补记

用户明确未进入 Agent，也在闲置后收到 `Terminal not interactive: terminal frame exceeds stream limit`；此前仅延后出现，不作为解决。与更新器 `Installation not ready: context deadline exceeded`／STAB-017 分开，终端新项登记 STAB-018。

固定 Alpha 4／5／6 的流分型与 2 MiB 行上限相同。该特定文案只说明 Scanner 在 LF 前达到行上限；既可能完整 JSON 太大，也可能缺 LF 粘连，不能凭文案断定正常 EOF／timeout／Run 退出。ADR-0081 原修改只细分原因与拒绝未完整记录，**未改上限／空闲预算、未修复现场冻结**；无法凭用户“延后”倒推出某个未固定的运行构建改变了什么。

公开 Alpha 6 携带的 psmux-source.zip（SHA256 536b372a…）108 个成员原样离线构建，在本机 POSIX PTY＋真实 `/bin/sh`＋实际 Go 适配器上：120×32、180 秒无 Agent、静默／周期 dump-state、同原 shell 闲置后命令均正常，最大线记录约 12 KB。没有复现 Windows PowerShell 纯闲置故障，不能把本机阴性当现场排除。

独立明确进入复制模式的 191×69 对照，原后端合法 JSON 帧 2,238,384 字节（含 LF），冗余 legacy content 2,214,213 字节、rows_v2 18,357 字节；实际 Go 流在 LF 前读满 2,097,152 字节失败，原 shell／后端仍活。**这是已证实的合法帧与客户端预算不匹配，只证明该条件路径，不证明现场纯闲置就是复制模式。** 完整长度来自失败后同 pane 同模式的独立 dump，并非补获原失败 TCP 记录尾部。固定原生 Rust client 以 String/read_line 读取，没有本项目的 2 MiB 行限制；历史“双方原有 2 MiB”表述在本次记录更正。

后续修复范围建议为协商到单一客户端的紧凑快照：保留 rows_v2／原复制元数据及 Session/pane，不向不需要 legacy content 的 ASD 发送它；不能全局删除其他原生客户端仍使用的字段。当前协议没有该能力，须明确后端／兼容合同及资源门禁，不能只发布 Go 程序或加大上限。纯闲置路径先补同一连接的结构计数／边界／模式和生产写入长度；若证实缺 LF 则修 writer 边界，若实际字段增长则针对来源。保持异常只读、不重放、不重连掩盖、原进程所有权。

本轮只诊断／保存可复查探针，不改产品行为或部署。完整路径、排除边界、数据、前置失败和实机缺口见[专项报告](../testing/results/2026-12-03-idle-terminal-stream.md)。

## 2026-12-03 iTerm2／原生 tmux 对照（提议，未改变产品合同）

[固定来源研究](../testing/results/2026-12-03-iterm-stream-and-tmux-comparison.md)核对 iTerm2 c9b64756… 与 tmux 3.3a／0b355ae…：本地 shell 是 PTY 字节＋本地 parser；tmux integration 是有转义的增量 output，attach／unpause 另取历史、模式和 pending。上游有暂停／落后退出／控制串限额、队列反压及历史预算，也有相似冻结的公开案例，但没有 ASD 同样的每帧重复 legacy content／2 MiB 整屏 JSON 路径；不从缺报告推导永不失效。

研究支持优先提议**向后兼容、单连接协商的 compact-view**，在首帧／push 前选择且从 producer 不生成不用的 content；旧客户端保持 legacy，保留实际 copy_mode／原身份／限额。原 copy 帧算术减去 content 后约 24 KB 仅为估算，未实现或验证该协议。capability 查询、混合客户端表示、峰值资源、新 runtime 完整包／同哈希 updater 边界和回退是落地前提。

长期可评估后端解析后的有序行／模式增量＋checkpoint；原始字节、增量与可替换快照的丢弃语义不同，不复制 iTerm2 GPL 产品代码、不新增第二份无界终端历史。当前不接受替换 VT 引擎／修改协议或发布依赖；STAB-018 的 Windows 纯闲置根因继续开放，本机原生 tmux 小实验不冒充 iTerm2／Windows GUI 验收。

2026-12-03 用户随后明确授权实施：[ADR-0095](0095-negotiated-compact-terminal-views.md)接受独立能力查询、首帧前 ACK、按连接生成 compact、兼容 legacy 及有界结构诊断。前文研究与未实现状态为历史，不追改旧证据；新的实际验证单列，Windows 纯闲置仍不据此关闭。
