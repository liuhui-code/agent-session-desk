# ADR-0082：保留逻辑键事件，由固定终端适配器单路递送

2026-12-01，按用户要求接受。关联 FL-002/012/015/018、TC-TRM-005/017/018 和 TC-FOC-001/005；细化 ADR-0015/0016，部分替代 ADR-0080 关于映射位于 workspaceTerminalKey 的位置约定，纯 Shift+Tab→BTab 行为保持。不更换后端、依赖、数据库或宿主设置。接受实现方向不等于 Windows／真实 Agent 验收。

参考官方 WezTerm release `20240203-110809-5046fc22`／commit `5046fc225992db6ba2ef8812743fadfdfe4b184a` 的[绑定与递送](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/termwindow/keyevent.rs#L599)、[原始事件与 Win32 编码](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-input-types/src/lib.rs#L1575)和[终端模式编码](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/term/src/terminalstate/keyboard.rs#L7)。取其先决定消费者、后由终端持有者编码的边界；不把 GUI raw VK／扫描码假装成 Bubble Tea 逻辑键，也不把外层协议等同于内层 Agent 模式。上游 MIT，完整来源／许可见复用清单；产品为独立适配，未复制完整终端实现。

## 决策

1. 应用默认／自定义绑定、焦点、模态优先；只有未消费的终端按键变为 `terminal.KeyEvent`。保留观察到的文本、逻辑键、ShiftedCode／BaseCode、修饰键和 press／repeat，经过原有有界 FIFO 到 `Connection.SendKeyEvent`。布局 hint 不是 VK。缺失信息保持缺失，Super／Hyper／Meta 等不静默删位。
2. `terminal.EncodeKey` 是固定 psmux 适配的唯一操作选择器。普通文本仍用 UTF-8 十六进制输入，特殊键用命名键；当前 DECCKM／控制台模式、copy/search 消费由 psmux 处理时决定，不依赖可能过期的 Screen.CopyMode。不增加模式轮询、daemon 或输出 parser。
3. 保留纯 Shift+Tab→BTab（含锁定位）与普通 Tab；映射位置从 UI 内部集中到终端适配器，ADR-0080 的行为和焦点边界不变。扩展 Tab、Enter 的固定后端限制明确列入矩阵，不强开 CSI-u、Kitty 或 9001。
4. 固定 Alpha 3 源码 `server/mod.rs:4443` 的 `send-keys C-S-c` 会取到 S；`C-Space` 混合大小写分支位于大写匹配中，也会落入该 Ctrl 分支。这些已证实的类别改用已有 **send-key** 单键入口，走 `input.rs:4252/4329` 专用分支。Alt+Escape 也用单键入口的 `is_meta_escape_name` 分支，避免 M- 通用分支误取 E。Ctrl+标点补齐安全 token；Alt+Shift 字符先使用实际 shifted 字符表达，不能确定布局或不支持的组合明确拒绝，不能发成 Alt+S／普通字符。
5. 普通 Ctrl+C 保持一条原 C-c 请求。现有 psmux 路由仍可能先广播再写 03；本轮不改变该信号／模式逻辑，不新增广播、ETX 补发、杀进程、超时重放或按 Agent 名称特判。修复 Ctrl+Shift+C 误发 Ctrl+S不等于修复用户普通 Ctrl+C 的现场故障。
6. 固定协议没有真实 key-up／左右修饰键／完整扩展协议透传合同；keyup 不触发绑定、不伪装成 press，不请求新的全局 release 模式。未来完整能力需原始事件、后端模式和递送结果合同，另行决策。公开低层 SendKey／SendText／Paste 的既有语义保持，UI 键盘使用新的逻辑事件入口。

## 资源、失败与兼容

输入仍为 64 项 FIFO／连接中缓冲、64 KiB 单项文本，一个活动连接；仅每项增加固定大小逻辑键值，不保存按键历史或创建新常驻工作。拒绝发生在排队前，不将不支持的键变成断流。写入失败或取消仍不自动重试，旧代次回调不恢复输入，切换不转投原队列。成功只证明控制连接写完，不证明 Agent 接收或取消。

Go 内部 Connection 实现须补 `SendKeyEvent`；CLI／外部 Agent 协议、配置与持久格式不变。固定 psmux 源归档 SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，不把 upstream master 行为当本包能力。单键入口的 Windows 分支与真实目标身份／模式仍须实机确认；不因本地 double 提升发布接受。

兼容范围见[矩阵](../TERMINAL_KEYBOARD.md)，RED→GREEN、固定源探针、失败及剩余门槛见[实际报告](../testing/results/2026-12-01-typed-terminal-keyboard.md)。原删除、BackTab、流分型及研究提交完整保留，本轮不连接 Windows、不推送或发布。
