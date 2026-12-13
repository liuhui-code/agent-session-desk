# ADR-0102：鼠标选区保留与普通复制粘贴

状态：接受（2026-12-13，用户明确要求）。取代 [ADR-0101](0101-copy-notice-keeps-live-input-visible.md) 第5项的松开自动复制／下一次快捷键拦截策略。

用户要求：拖选后保持选中态，松开鼠标不复制；Ctrl+C 只复制，复制后也保留高亮；Ctrl+V 正常粘贴。没有选区时 Ctrl+C 正常中断。

## 决定

1. 删除 UI 的 pending/held“下一次 Ctrl+C”状态。每次按键进入原有有界 FIFO。
2. v2 Pointer up 使用既有原始 owner cancellation 收回预留的 gesture/release/event 资源，不调用会自动 yank 的原生 mouse-up。当前 pinned 源码中拖选没有驻留按住的计时器：边缘滚动由客户端每次 drag 驱动；保留原生 copy_anchor/copy_pos，停止客户端手势即停止滚动，不用伪造高亮或缓存另一份历史。旧 wire pointer-up 及非 v2 适配器契约保留。
3. 经过原 Session/Run 验证后，仅在将要打开的产品私有 psmux server 安装 copy-mode 和 copy-mode-vi 的 C-c → send-keys -X copy-selection-no-clear。使用显式前置 -t 原 backend ID，不依赖“最近 server”。使用现有原生有限 binding、copy effect、可靠 user_yank 与宿主 output fence；不改 runtime、wire 协议、用户全局配置或终端进程。
4. Ctrl+V 在已应用画面及 ACK fence 后先执行有限 CopyExit；仅确认成功并重新捕获、应用、ACK 后，向仍为实时模式的同一连接投递一次 paste。退出被拒绝、不确定或再次进入 copy 时不得误投递或重试。无选区的 Ctrl+C 同样先退出浏览，再沿既有单 ETX 路径中断；copy 搜索提示保留原生取消行为。
5. 选区/提示信息附属于连接当前已应用 Screen，不作为几何 epoch 的新条件。重连、关闭、删除的 owner/身份检查不变。

## 验证与范围

[实际报告](../testing/results/2026-12-13-selection-retain.md)分别记录 RED、模型/协议 peer、Windows 真后端、真实桌面与 demo 交付。保持339目录 designed/not_run，不将有界 PowerShell 场景提升为所有 Agent、IME、子 TUI 或发布验收。旧报告与上轮剪贴板恢复事故保留。
