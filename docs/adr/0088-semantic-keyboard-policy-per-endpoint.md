# ADR-0088：统一逻辑键分类与连接输入策略

- 日期：2026-12-02
- 状态：已接受／本地实现，Windows 与真实 Agent 待验
- 关联：FL-012/018，FR-11；收敛 ADR-0080/0082/0087，不更换既有应用绑定

## 问题与证据

用户要求停止逐键修补。父提交 `b48b9c1` 虽已有 typed KeyEvent 与共用 EncodeKey，UI 仍生成 psmux 名称、硬编码用 psmux 判断所有连接、单独排除修饰键；剪贴板应用动作也在终端键入口内。keypad Enter 的修复没有覆盖同类 keypad 导航／数字／运算符。实际 Model→FIFO 回归先复现整类 keypad 导航被拒绝，见[本轮报告](../testing/results/2026-12-02-keyboard-policy.md)。这证明了分类与能力边界的不足，不能证明所有 Windows 现场故障同源。

## 决定

链路固定为：宿主观察事件 → 应用绑定／焦点／模态消费 → 主机无关 KeyEvent／NormalizeKey → 当前 Connection.InputPolicy.Plan → 原有 FIFO → 同一连接 SendKeyEvent → psmux 兼容适配器 → 原 pane。输入策略为纯函数，不读屏、不查进程、不做 I/O；预检不会发送，只有 writer 调用连接执行一次。复制／搜索的实际消费者仍为后端，不能用旧画面的 CopyMode 选编码或改写 C-c。

1. 以 `KeyIdentity` 与 `KeyClass` 表达文本、字符、控制、导航、功能、修饰六类；统一校验相关文本与形状。已知控制键只接受自身的规范 associated C0，原始 Text 仍留在事件内。UTF-8／64KiB／非法控制数据边界不放松。与 psmux 的 `BSpace/PPage/BTab` 无关的规范身份在 terminal 包定义，UI 只翻译固定宿主实际提供的别名。
2. 保存 SourceCode、Location（标准／keypad／左右）、Text、Key、ShiftedCode、BaseCode、修饰与 press/repeat；宿主 release 在既有应用入口无动作，连接策略也明确 release 不生成第二次 press。SourceCode 是不透明逻辑符号，不是 VK/scan；独立修饰与锁键按类别处理，无新队列／提示。
3. Connection 必须实现 `InputPolicy() KeyboardPolicy`，其 Capabilities 声明传输的能力上界，Plan 是具体组合的最终判断。UI 不再调用固定 psmux codec 检查所有连接；nil 策略拒绝，不能静默按普通文本退化。现有连接／替身需适配接口；一个合成替代策略的 F13 用例验证此边界，不代表产品 psmux 已支持 F13。
4. 连接建立前只校验语义、沿用 64 项缓存；新端点再判断能否交付。明确 `ErrUnsupportedKey` 只表示本地未发送，writer 继续排空后续已接受输入及导航，结果不使原 Run 断连。此错误不得用于部分写入或不确定的 I/O：运输失败仍按既有屏障处理、不自动重放。延迟拒绝用真实连接打开／关闭流程回归。
5. psmux 名称、plural/single 选择、BTab、Ctrl+Space、Ctrl+Shift 字母等固定兼容规则集中在 `keyboard_psmux.go`；旧 EncodeKey 字符串门面仅在该边界翻译旧别名，不污染通用分类。语义事件的原字段不因编码被改写。当前固定模式能力依然由 psmux 在消费时决定，未新宣告 Win32 raw／CSI-u／Kitty／key-up。
6. keypad 导航及可确认字符统一归到相应逻辑键，保留原 Location，并用 `PossibleLoss` 表示 legacy 无法保留 keypad 身份；Ctrl+Shift 字符也只标可能损失，不能忽略 native record gate 而断言所有分支均丢 Shift。未能表示的组合明确拒绝，不猜键盘布局、AltGr 或 scan code。
7. 粘贴属于应用动作：宿主 PasteMsg 与显式 Windows Ctrl+V 继续各自单次进入原 FIFO；绑定优先，管理／模态／repeat 不新读剪贴板。终端 codec 不承担读取剪贴板，不额外发 Enter／C-v。复制／切换／旧代次等已有守卫原样保留。

## 成熟方案与固定依据

- [WezTerm `5046fc225992db6ba2ef8812743fadfdfe4b184a`，termwiz 逻辑编码](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/termwiz/src/input.rs#L347) 与 [terminalstate 键盘入口](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/term/src/terminalstate/keyboard.rs#L25)：复用逻辑事件、消费与端点模式分层原则，不照搬默认绑定或宣称具备完整 raw 协议。既有[固定对照报告](../testing/results/2026-12-01-wezterm-keyboard-comparison.md)继续有效。
- 固定 Ultraviolet `6b8d4baf91b4`：[Key 的观察字段](https://github.com/charmbracelet/ultraviolet/blob/6b8d4baf91b4/key.go#L265)、[keypad 的逻辑名称](https://github.com/charmbracelet/ultraviolet/blob/6b8d4baf91b4/key.go#L479)。ShiftedCode 是实际 shifted 字符提示，不能把它一律当无效备用 US 字母。固定 Bubble Tea 2.1.2，未更新依赖。
- psmux 为 Alpha 4 已固定源码／补丁产物，`input.rs` SHA256 `34590d90d373831716a9b6d37b8f04dc25587f022f5fd2823ec8948b53602ecd`；旧 native gate／控制事件路径不在本轮修改。MIT，Copyright 2025 Godwin Sam Josh，沿用 `third_party/psmux/LICENSE`。只参考上游原则，本轮无新增上游代码移植或依赖。

## 取舍与验收边界

这是所有当前可表达键类别的统一处理合同，不是任何物理键都可透传的保证。全局热键／宿主保留键、已丢失的物理记录／repeat_count、AltGr 来源，以及 psmux 不支持的 F13+、独立 keypad、完整 release 和增强协议，需要相应端点实际能力再扩展。不能在 UI 依据 Agent 名或外层协议推测内层模式。

用户最新澄清 Ctrl+C 可用，失效的是 Ctrl+V；当前缺陷与验收重点据此更正。Ctrl+C 仅作为兼容回归，保持一个观察 press/repeat 对应一条 C-c，不新加信号、广播或双发。此前中断路径探针属于历史证据，不继续将其列为当前现场故障，也不宣称本轮对 Windows 中断做了修复。粘贴／Enter 的最终用户效果仍待 Windows 实机验证。

不改 SQLite／TOML、UI 样式、后端版本、宿主设置；无每键 goroutine、无新事件历史。现有会话删除、桌宠主动表单、Markdown 和流修复保留。测试、失败记录、兼容矩阵与实机待验见[报告](../testing/results/2026-12-02-keyboard-policy.md)。本轮只保存本地成果，不部署／推送／发布。
