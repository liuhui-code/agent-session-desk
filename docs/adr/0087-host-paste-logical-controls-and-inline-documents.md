# ADR-0087：宿主粘贴、逻辑控制键与局部行内文档识别

- 日期：2026-12-02
- 状态：已接受／本地实现，Windows 与真实 Agent 待验
- 关联：FL-012/018，FR-11；补充 ADR-0016/0052/0082/0083，不改变桌宠 ADR-0086

## 输入决定

用户报告公开 Alpha 4 上 Ctrl+V、普通 Enter 及行内 Markdown 回归。基线 `827b42a`，本轮父提交 `6bf3fc3` 保留。先对真实固定解码器作对照：CR 与 VK_RETURN 的合成 Win32 事件旧版可正常发送 Enter；携带 associated text 的 Enter、keypad Enter 以及独立 Ctrl keydown 触发拒绝。不能把这些合成变体直接认定为现场按键形态。

1. 保留宿主实际键字段，按应用绑定/焦点/模态消费后，已知逻辑 Enter/Tab/Backspace/Escape 优先按控制键编码。仅允许它们自己的规范 C0 associated text，拒绝伪装成 Enter 的任意正文；键盘区 Enter 在 legacy 能力范围内归一到 Enter。未知扩展与非法修饰继续拒绝，不开启 Kitty/CSI-u，不虚构 Win32 原始记录。
2. 独立左右修饰键及锁定键没有可交付的 legacy 键序列；不发内容，也不报“组合键不支持”。后续实际键的修饰字段保留。成功接纳用户输入后清除旧的 unsupported/clipboard 提示；不是由后台 refresh 清提示。
3. Windows Terminal 已消费 Ctrl+V 的路径继续收一个 PasteMsg，完整经原 FIFO 的 Paste→send-paste，不拆成键、不追加 Enter、不再次读剪贴板。宿主已经消费/丢失的输入无法由工作台凭空恢复。
4. Windows 工作台若实际收到原始 Ctrl+V（无 Alt/Shift），增加显式文本剪贴板动作；原生 CF_UNICODETEXT 只在该操作读取，非 Windows provider 为 nil 保留旧行为。既有自定义应用绑定优先；管理/模态不读，keyup/repeat 不重复执行。它是本次 Windows 粘贴手势语义，不是重新定义任意 Agent 的其他控制键。
5. 读取作为原输入 FIFO 中的一个有界动作，在已有 writer 内执行，后面的 Enter/切换不能抢先；不在 Update 同步读，不为每键建 goroutine。原生文本按宿主策略过滤 C0/C1（保留 HT/CR/LF），不把剪贴板控制字节当中断/转义。UTF-16/NUL/64KiB UTF-8 校验失败仅报告本地未发送，不断连，也必须完成 pending 排空和既有导航。实际 Paste 运输失败仍是原不确定结果屏障，不发 C-v 或重试作兜底。
6. 原生读只用当前进程中 Clipboard handle 的 GlobalSize/GlobalLock 生命周期；通过 ReadProcessMemory(CurrentProcess) 有界复制至多 65537 个 UTF-16 单元，避免将存储的 uintptr 直接变成 Go 指针。它不读取 Agent/其他进程内存，不记录剪贴板。单次 Open，无轮询/修改/自动重试；GetClipboardData 的 native 调用不能被 Go context 硬中止，取消在前后检查，迟到结果不投递新 Run。损坏/锁定/非文本/超限失败由用户再次操作，图片/文件对象未新增适配。

外层 ASD 的 bracketed paste 与内层 pane 协商独立：固定 Bubble Tea renderer 默认启用外层 2004；内层仍让固定 psmux 根据执行时 parser/console mode/build 选择包装及 Pipe/Inject。UI 不拿缓存的屏幕或 Agent 名猜模式，不修改宿主设置或后端注入策略。普通 CR、Ctrl+J、BTab、Ctrl+C、输入上限/排空/Run 屏障保持，未宣称解决旧 Ctrl+C 现场故障。

## 行内文档决定

保留 OSC 8 明确目标优先、显示格命中及原 Session/Run 校验、路径白名单/常规文件检查/外部编辑器策略。识别问题修在 Reference 层：可见中文句读成为裸路径的边界；有歧义的路径前缀不因逗号/冒号突然变成另一个相对文件，明确分句分隔才重置。复杂文件名含空格/句读应使用 Markdown 或 ASCII 引号，不能通过猜拼恢复。

移除“整行只要有 `](` 就禁掉其他裸路径”的规则；一次线性标记完整或未闭合 Markdown/引号范围，保护该局部内的片段，其他独立候选可用。完整链接/ASCII 引号仍先解析，拒绝把不支持的复杂目标内部后缀当成独立文件。保留满宽/续行、隐藏格、复制页/旧 Run、重复点击等守卫。只在 Ctrl+单击解析，维持原 64KiB 行限，无每帧新扫描；不改变终端/管理焦点边界。

## 固定依据与许可

- [WezTerm 5046fc22，termwiz 输入编码](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/termwiz/src/input.rs#L347) 将逻辑 Enter 结合修饰/协商编码，普通路径为 CR；[pane 键盘编码入口](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/term/src/terminalstate/keyboard.rs#L25)按当前模式写一次 PTY。复用原则，不换默认键位、不移植它的完整 Win32/Kitty 支持。
- [Windows Terminal f88b209f／v1.25.3131.0 PasteText](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/cascadia/TerminalControl/ControlCore.cpp#L1471)：宿主粘贴不是向应用发 C-v，而是处理剪贴板文本，并按外层 2004 包装。实际用户宿主版本/绑定仍未核对。现有发布 profile 不覆盖 paste action。
- Context7 查 Windows Terminal 与 Bubble Tea；后者返回 beta.6 索引，不能代替本仓库固定 Bubble Tea 2.1.2、Ultraviolet `6b8d4baf91b4` 的本地源码/解码测试。
- 原生 API 依据：[GetClipboardData](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getclipboarddata)、[ReadProcessMemory](https://learn.microsoft.com/en-us/windows/win32/api/memoryapi/nf-memoryapi-readprocessmemory)。保护 Clipboard handle 生命周期与范围，不释放所有者的对象。
- psmux Alpha 已发布 input.rs SHA256 `34590d90d373831716a9b6d37b8f04dc25587f022f5fd2823ec8948b53602ecd`，诊断探针逐字提取两个纯函数验证包装/换行与 72 组模式选择。MIT／Copyright 2025 Godwin Sam Josh，沿既有 third_party/psmux/LICENSE；不复用进产品、不执行 native API。无新依赖。

执行、失败、修复和剩余 Windows 范围见[报告](../testing/results/2026-12-02-input-inline-regressions.md)。现有桌宠主动检测及全部本地提交保留，本轮不部署/推送/发布。
