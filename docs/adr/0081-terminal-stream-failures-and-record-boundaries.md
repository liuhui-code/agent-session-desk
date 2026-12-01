# ADR-0081：终端流错误分型与完整记录边界

2026-12-01，按用户要求接受。关联 FL-005/012/016/018、TC-TRM-013/021 与 TC-LIFE-007；细化 ADR-0015/0016，不改变后端的进程所有权、失败后只读／显式重试和未发送输入不重放的约定。

用户报告 Agent 退出回原 shell 后，空闲一段时间发生 `terminal stream read failed or exceeded frame limit`。该旧文案来自 Scanner.Err 非空分支；它混合超时、实际 token 超限、连接重置等原因。正常 EOF 另有分支，正常静默与 NC 本来不会报错。现有信息不能证明现场是哪一种，也不能从断流推断 shell／Agent／Run 已退出。

已证实的两个缺陷分别修复：按 ErrTooLong、EOF、timeout、关闭及数值 OS 错误分型；只记录分类／固定限额／OS 编号，不输出底层错误正文、端点、密钥或终端内容。另为 Scanner 设置协议 split：LF 才完成记录，允许 CRLF；EOF 前未以 LF 结束的 JSON 不能建立交互权限。保留既有 2 MiB 线记录上限（含分隔符）、身份／屏幕／控制字符验证和单最新画面缓存，不通过增大限额消除错误。

连接初始化成功后不设置新空闲计时器。独立 Next 的 context 超时不撤销整个连接；真实读取错误仍关闭该视图的输入权限，保留原 Session/Run/Tab 与已观察画面，显式重试重新核对原目标，不自动重启／重连／重放。不将所有 timeout 当成正常空闲忽略；Scanner 错误终止后也不能直接继续 Scan 假装恢复。

本轮不改 psmux、ConPTY 或 Agent 退出序列，不主动发送 reset／Ctrl+C／退出命令来猜修现场问题。固定后端超时判定、本地协议连接、真实回环 TCP、UI 代次和独立 POSIX PTY 证据分别记录；它们不组合宣称一次 Windows 端到端执行。

**现场断流根因及症状修复仍待确认**：Windows 未启动，本轮无连接；后续需在同一原 pane 捕获实际错误分类、限额／帧大小、时间与后端 reader/writer 退出原因，并验证真实 Agent 退出后原 shell 的读写。不得将本次错误分型、EOF 边界修复或本地通过写成已修复 Windows 现场冻结。实际证据见[报告](../testing/results/2026-12-01-terminal-stream-after-agent.md)。
