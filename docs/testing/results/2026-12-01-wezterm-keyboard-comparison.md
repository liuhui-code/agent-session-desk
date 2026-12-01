# WezTerm 输入链路对照：BackTab 与 Windows Ctrl+C

2026-12-01。本轮只有官方文档／固定源码研究和本地验证，**未改产品代码、配置、依赖或终端库，未连接 Windows**。研究基线为本项目 `5e91d28`，保留删除 `58d0a78`、BackTab `e693066` 和流分型 `5e91d28` 的本地提交。本记录是方案评估，不接受新架构、不替代 ADR-0080/0081，也不宣称用户的 Ctrl+C 现场问题已确认或修复。

结论：**保持现有 Shift+Tab→BTab 修法；Ctrl+C 下一步优先做单次、隔离的递送路径对照，暂不全局改 ETX 或补发中断。** WezTerm 值得借鉴的是按 pane 协商模式选择编码后写入 PTY，而非按进程名称猜测快捷键含义。Windows 的正常键输入可能写 Win32 key record 序列，也可能走 ETX／其他终端编码；不能归纳为“永远写 03”或“由 WezTerm 总是发送控制事件”。

## 1. 固定参考与复查方法

选择官方已发布标签 [20240203-110809-5046fc22](https://github.com/wezterm/wezterm/releases/tag/20240203-110809-5046fc22)，经 `git ls-remote --tags` 核对完整 commit：**5046fc225992db6ba2ef8812743fadfdfe4b184a**。这是可复现参考，不声称它是当前最新版本。旧 `wez/wezterm` 地址重定向到官方 `wezterm/wezterm`。

Context7 查询 `/wezterm/wezterm`，并查阅官方在线[键盘概念](https://wezterm.org/config/keyboard-concepts.html)、[绑定](https://wezterm.org/config/keys.html)、[编码](https://wezterm.org/config/key-encoding.html)和 [allow_win32_input_mode](https://wezterm.org/config/lua/config/allow_win32_input_mode.html)。在线资料可能继续更新；下面的行为判断以该 commit 的源码和仓库内文档为准，例如[固定版编码文档](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/docs/config/key-encoding.md)。

34 个选读文件的官方链接、大小和 SHA256 见[source-manifest.json](2026-12-01-wezterm-keyboard-evidence/source-manifest.json)。这是选读清单，**不是全仓库审计**。报告中的行号来自按 commit 下载的原始文件；网页渲染可能折叠空行，文件摘要可用于复核。

## 2. 真正的输入链路

范围为 WezTerm GUI 的本地普通 pane／ConPTY；SSH、远程 mux、tmux domain 和程序化动作另论。

| 阶段 | 固定源码与已确认行为 |
| --- | --- |
| Windows 原始事件 | [window.rs:2449](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/window/src/os/windows/window.rs#L2449) 从 WM_KEY*/WM_CHAR 等得到按下／松开、重复、扫描码、VK、左右修饰键和 LED。phys 标签在这里通过 vkey_to_phys 生成，不应把它当作跨布局的原始扫描码承诺。IME／dead key 有独立路径。 |
| 归一与双份信息 | [input-types:1431](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-input-types/src/lib.rs#L1431) 提供 ASCII Shift 大写和 Ctrl 控制字符归一。Windows [window.rs:2747](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/window/src/os/windows/window.rs#L2747) 先保留带 Ctrl 的 Unicode 结果，再清 Ctrl 做逻辑字符翻译；KeyEvent 同时保留 RawKeyEvent／win32_uni_char。不是只留一个字符串再反推所有物理信息。 |
| 原始绑定优先 | [keyevent.rs:430](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/termwindow/keyevent.rs#L430) 先尝试 phys／raw／mapped 的绑定，处于 OnlyKeyBindings 阶段；已处理的 raw 事件在 [window.rs:2610](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/window/src/os/windows/window.rs#L2610) 停止后续翻译，避免同一物理事件重复进入普通输入。 |
| 默认／自定义键 | [config.rs:1213](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/config/src/config.rs#L1213) 先构建用户映射，归一后入表；[inputmap.rs:50](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/inputmap.rs#L50) 仅补没有用户条目的默认键。disable_default_key_bindings 和 DisableDefaultAssignment 可阻止默认项；后者最终被移除以允许通常回退，Nop 则可明确消费。lookup 时移除左右位置位用于匹配，不等于丢弃原事件所有信息。 |
| 谁消费 | [process_key:239](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/termwindow/keyevent.rs#L239) 检查 leader、modal、overlay／活动 key table、默认表；动作返回 Handled 才按已消费停止，错误也消费。leader 活跃时未绑定非修饰键可被吞；表的 prevent_fallback 可用 Nop 阻止普通发送。不是“匹配任意条目后永远照样发给 Agent”。 |
| 焦点与目标 | Windows [FocusChanged](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/window/src/os/windows/window.rs#L1553) 到 [termwindow:514](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/termwindow/mod.rs#L514) 更新窗口／pane 焦点；[get_active_pane_or_overlay:3246](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/termwindow/mod.rs#L3246) 优先返回 tab／pane overlay，否则是活动 pane。OS 焦点、活动 pane 和复制／搜索消费者是不同状态；没有本项目同名的“管理焦点”概念可直接照搬。 |
| 未消费的键 | [key_event_impl:599–709](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/termwindow/keyevent.rs#L599) 尝试允许且协商生效的 Win32 编码，其后是已启用的 Kitty 路径，否则 pane.key_down/up。普通 pane 经 [localpane:395](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/mux/src/localpane.rs#L395) 到 TerminalState。 |
| 模式编码与写入 | [keyboard.rs:7–55](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/term/src/terminalstate/keyboard.rs#L7) 使用屏幕 keyboard stack／默认 encoding、modifyOtherKeys、DECCKM、newline 等状态，调用 termwiz 编码，最后 write_all／flush。终端模式来自 parser 的状态，不是前台 Agent 进程名。 |

默认绑定的具体区别也需要保留：[commands.rs:647](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/commands.rs#L647) 的 Copy 配合 [permute_keys:126](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/commands.rs#L126) 产生 Ctrl+Shift+C，**不是默认抢走普通 Ctrl+C**；默认 Ctrl+Shift+Tab 则切 Tab，[源码](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/commands.rs#L1191)。因此下文编码表都以“没有先被绑定／overlay 消费”为前提。

## 3. 复制模式不是前台 Agent

[copy.rs:645](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/overlay/copy.rs#L645) 激活 copy_mode 或 search_mode 表。普通 copy_mode 默认 [Ctrl+C→Close](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/overlay/copy.rs#L1577)，由 CopyOverlay 的 perform_assignment 处理；未作为动作处理的键也可到 overlay 的 key_down，而非 Agent。search_mode 是另一张表，不能笼统说每个搜索状态 Ctrl+C 都做同一个动作。

普通选区本身不等于“Ctrl+C 必然复制”。若用户把 Ctrl+C 自定义为 CopyTo，固定版 [perform_key_assignment:2565](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/termwindow/mod.rs#L2565) 会执行 CopyTo 并返回已处理，不能类推 Windows Terminal 的“无选区时自动回退 Ctrl+C”策略。用户配置／模式要独立核查，但没有证据把它们当成本项目现场“始终不能用”的原因。

## 4. Shift+Tab 与 Ctrl+C 的精确编码

固定 [termwiz/input.rs:310,366–383](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/termwiz/src/input.rs#L310) 和 [csi_u_encode:599](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/termwiz/src/input.rs#L599) 的条件如下。本轮提取原函数／match arms 在本机执行，不把重写的手工编码器当作 WezTerm 本体。

| 输入／条件 | 原函数结果或源码行为 |
| --- | --- |
| 普通 Tab，legacy | `09` |
| 纯 Shift+Tab，legacy，未启用 modifyOtherKeys | `1b 5b 5a`，即 ESC[Z／BackTab |
| Ctrl+Tab／Ctrl+Shift+Tab，若未先被绑定消费 | 分别 ESC[9;5u／ESC[1;5Z；不是统一增加 S- 前缀 |
| Shift+Tab，modifyOtherKeys=2 | ESC[27;2;9~；说明扩展模式不能一律固定成 BackTab |
| 逻辑小写 c＋Ctrl，legacy | `03`，即 ETX；Alt 还可产生前置 ESC |
| 同样 c＋Ctrl，modifyOtherKeys=1／2 | mode 1 保留 ETX；mode 2 为 ESC[27;5;99~ |
| 已允许／协商 Win32 且有 native raw 信息 | [encode_win32_input_mode:1575](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-input-types/src/lib.rs#L1575) 输出 CSI Vk;Sc;Uc;Kd;Cs;Rc _，可包含按下／松开、左右 Ctrl/Alt 与 repeat。右 Ctrl 是 4、左 Ctrl 是 8。LED 等并非所有原始字段都逐字复制。 |
| legacy key-up | 普通 KeyCode::encode 返回空串；Win32 raw key-up 则可发送记录。 |

本地标准 US 合成示例：Ctrl+C down=`ESC[67;46;3;1;8;1_`、up=`ESC[67;46;3;0;8;1_`；Shift+Tab down=`ESC[9;15;9;1;16;1_`。扫描码／Unicode 为探针输入，不是本轮实际 Windows 记录。Kitty 编码还受其 flags 控制，本轮不宣称穷尽该协议。

## 5. Windows：到底是写 ETX 还是主动发控制事件

**该固定版本所跟踪的普通本地键路径是选择编码并写入 PTY，没有再按 Agent PID 额外调用 GenerateConsoleCtrlEvent。** 这是调用链结论，不是“全仓库永远没有该符号”的搜索声明。

- [GUI Win32 gate:191](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/termwindow/keyevent.rs#L191) 同时要求 allow_win32_input_mode、pane encoding=Win32 和可用的 raw 事件。配置默认 [true](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/config/src/config.rs#L804)，终端 parser 收到 [DECSET/DECRST 9001](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/term/src/terminalstate/mod.rs#L1445) 更新 keyboard encoding；9001 的枚举值见 [csi.rs:862](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/termwiz/src/escape/csi.rs#L862)。权限打开不等于所有事件都强行使用 Win32 编码。
- [domain.rs:604](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/mux/src/domain.rs#L604) 把 master.take_writer 同时接到终端模型和 LocalPane；Windows [conpty.rs:13,99](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/pty/src/win/conpty.rs#L13) 的 writer 就是 ConPTY 输入 pipe 的 FileDescriptor。编成 ETX 或 key-record 后，都走此通路。
- [psuedocon.rs:79](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/pty/src/win/psuedocon.rs#L79) 创建标志为 RESIZE_QUIRK(2) | WIN32_INPUT_MODE(4)；支持旁加载 conpty.dll，否则使用系统实现。**本项目固定 psmux 的 base_flags 同样含 2|4**，不能把缺少该标志当成原因；psmux 还可能按系统版本使用 passthrough。没有下载／执行 WezTerm Windows 包，不能确认两边具体 DLL 一致。
- [程序化 SendKey／SendString](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/termwindow/mod.rs#L2614) 与真实 KeyEvent 路径不同：前者没有同一份 native raw 记录，SendKey 调 pane.key_down，SendString 直接写给定字节。不能用“动作 SendKey 产生 03”证明 Windows 物理 Ctrl+C 也总是 03。

这里要区分三种不同状态：

| 状态 | 含义与控制者 |
| --- | --- |
| DECSET 9001／Win32 input protocol | 终端与 ConPTY／程序间的键盘传输协商；WezTerm 按它选择序列。 |
| ENABLE_VIRTUAL_TERMINAL_INPUT=0x0200 | Windows console 输入缓冲区如何向应用提供 VT 输入；不是 9001 的同义词。 |
| ENABLE_PROCESSED_INPUT=0x0001 | 系统是否处理 Ctrl+C，使其不进入普通输入缓冲区；前台程序可改变。 |

后两者依据微软 [SetConsoleMode](https://learn.microsoft.com/en-us/windows/console/setconsolemode)。因此，“WezTerm 不额外广播”不代表“Windows 不会产生 Ctrl+C 控制事件”；ConPTY／控制台可按模式重新解释输入，Agent 自己也可处理或忽略取消。Unix PTY 的 ETX→SIGINT 还依赖 line discipline／前台进程组，不能拿来证明 Windows 的最终行为。

微软 [GenerateConsoleCtrlEvent](https://learn.microsoft.com/en-us/windows/console/generateconsolectrlevent) 也明确：CTRL_C_EVENT 不能用一个非零进程组参数来可靠地缩成“只取消 Agent”；参数 0 涉及同控制台成员。不能借鉴为按一次键再广播一次的补救。

## 6. 对照本项目当前路径

本项目实际是 **Windows Terminal→外层 ConPTY→Bubble Tea/UV→焦点／绑定→FIFO→psmux 命名键控制协议→内层 ConPTY→Agent**。WezTerm GUI 本地输入没有中间这次 TUI 解码／命名键再编码。不能把 GUI 的物理事件代码直接粘到 Go TUI 层。

后端对照使用 Alpha 3 附带源码归档，SHA256 为 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`；其成员摘要和提取位置见[既有固定来源](2026-12-01-keyboard-fix-evidence/fixed-source.json)及[本轮探针来源](2026-12-01-wezterm-keyboard-evidence/psmux-provenance.json)。它是当前发布包的修改版 psmux，不能与官方 3.4.0 或最新 master 混为一谈。

- [workspace_input.go:132](../../../internal/ui/workspace_input.go#L132) 在已完成绑定／焦点判定后将纯 Shift+Tab 送 BTab；固定后端 `src/server/mod.rs:4350` 输出 ESC[Z，`input.rs:2449,2570` 可转 Tab+Shift 记录。这与 WezTerm legacy BackTab 相符。[ADR-0080](../../adr/0080-terminal-backtab-and-interrupt-evidence.md)无需改变；也不应扩展成把 Ctrl/Alt/Kitty 等所有 Tab 组合都折叠为 BTab。
- Ctrl+C 仍送 C-c；psmux `server/mod.rs:4443–4476` 先调用 send_ctrl_c_event，再写 03。`platform.rs:2320,2573,2619,2658` 依赖前台分类、控制台归属与处理模式选择是否广播／临时改模式；WezTerm 此输入链没有这套进程名启发式。这是值得区分的差异，**不是已证实现场根因**。
- Bubble Tea 2.1.2 的 Key 含 Code/Text/Mod/ShiftedCode/BaseCode，但不携带 WezTerm 同款完整 VK／扫描码／win32_uni_char；当前 Screen 也没有完整键盘协议协商字段。不能在 UI 凭空恢复所有物理按键，也不能只根据“在 Windows”就强行构造 Win32 记录。
- “普通终端 Ctrl+C 可用、应用内本地 Agent 始终无效”优先指向新增中间路径／启动环境差异。当前仍没有用户 Agent 的 console mode、实收事件或 psmux router 结果，不能改称焦点／选区／复制模式必然导致。
- 若已发生 ADR-0081 的 terminal stream failure，则输入权限本来就被撤销；这种状态下所有键失败不能用来比较 Ctrl+C 编码。下一轮对照必须先确认原 Run 流仍交互可用。

启动路径也不能只对比 Agent 名字：本项目 [quick_launch.go:39](../../../internal/cli/quick_launch.go#L39) 的首次 Windows 默认是 `powershell.exe -NoLogo -NoProfile -NoExit`，之后沿用配置；在 shell 内启动 Agent 时 root PID 仍是 shell，直接配置 Agent 则不同。[psmux_contract.go:79](../../../internal/backend/psmux_contract.go#L79) 用 `new-session ... -- executable args`，不另加 shell 命令包装。固定 `pane.rs:1670,2183,3347` 创建 pane PTY 并设置 TERM/COLORTERM/TMUX/TMUX_PANE/PSMUX；`crates/portable-pty-psmux/src/win/psuedocon.rs:458,523` 使用 ConPTY 属性及 Unicode／extended startup，所读路径没有 CREATE_NEW_PROCESS_GROUP。WezTerm 固定 [spawn_command:130](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/pty/src/win/psuedocon.rs#L130) 同样使用该属性，不自动把 Agent PID 变成可定向的 Ctrl+C 组。用户普通终端的实际 profile、Agent env／handler 未知；前述[既有启动分析](2026-12-01-backtab-fix-and-ctrl-c.md)仍适用，尚不能宣称两条启动环境相同。

## 7. 可借鉴的最小方案与取舍（建议，未实施）

1. **保持 BTab 修复与现有作用域绑定。** 已有本地证据充分，改动边界最小。WezTerm 支持该方向，但不把它升级成 Windows 真机接受。
2. **先做隔离的单路 Ctrl+C 对照，再决定后端修复。** 当前接口已能做诊断：A 为现有 SendKey(C-c)；B 为单个字节 03 的 SendText（-H→SendBytes→pane writer，避开命名 C-c 的显式 router）；C 为标准合成 Win32 down/up 序列经字节通路。三者都先证明写入目标及后端模式，不能把写出当接收。C 是“去掉额外信号、保留关键键字段”的验证候选，不是现在的产品修法。
3. **每条路线使用独立、可清理的测试 pane／新进程。** 原 Agent 会话保持不动；测试作用域仅一个 pane、关闭同步输入并复验目标身份。固定 psmux 的 Win32 输入有 latch，手工写记录可能让内层 ConPTY 改变后续 Escape 解释，而 SendBytes 不一定同步其 win32_input_latched 标记；不能在日常会话里顺次注入 A/B/C 并宣称只变了一个变量。
4. 若 B 成功而 A 失败，优先查额外广播／模式修改／身份启发式，考虑在受证实场景**择一递送**；若 C 成功而 B 失败，才考虑后端为可证明的模式提供规范键记录，并补该模式的 Escape／切换恢复。两条路线都不应在旧 signal+03 后再追加一次动作。若 A/B/C 都到达正确 Agent 而无反应，继续查 Agent／SDK 解码，不能继续加信号。
5. 后续若需要完整模式协议／keyup／左右修饰键支持，须扩展应用与后端的输入合同及能力声明，再由 backend 持有模式编码；成本高于本次映射。直接引入完整 WezTerm 作为新后端会增加构建、分发和兼容验证范围，本轮没有资源实测，不能承诺更省内存。当前不建议为这两个键替换终端架构。

## 8. 本轮已执行与未来回归

本机结果分别保存，不合并为一个端到端通过率：

| 检查 | 实际结果及边界 |
| --- | --- |
| WezTerm 固定原函数／match arms | **8 pass，0 fail／ignored**；原 Shift/Ctrl 归一、Win32 方法和 GUI gate、Tab/Ctrl 字符分支。宿主 rustc 1.95.0，314 行探针；少量类型／bitflags／pane/config 为 double，未运行完整 GUI、PTY 或 Windows API。见[result](2026-12-01-wezterm-keyboard-evidence/wezterm-result.txt)、[provenance](2026-12-01-wezterm-keyboard-evidence/wezterm-provenance.json)。 |
| 现有应用回归（count=1） | **4 顶层／4 项通过**：Model/FIFO、实际 PSMux 控制行、固定 UV 解码及 BackTab 组合边界；管理 Ctrl+C 退出和普通 Tab 语义保持。见[汇总](2026-12-01-wezterm-keyboard-evidence/app-summary.json)。没有实体键或 Windows Agent。 |
| 固定 psmux 原函数探针 | **14 pass，0 fail／ignored**，当前 Go 编码夹具重建比对成功；原 pane 写函数／进程树仍使用明确 API double。见[result](2026-12-01-wezterm-keyboard-evidence/psmux-result.txt)。 |

首轮 WezTerm 提取器把字符字面量中的大括号误计为代码块而中止，未编译／执行；修正词法跳过后才取得上述结果。这是诊断脚本失败，不是 WezTerm 或产品缺陷。本轮没有产品变更，因此未为文档研究重跑全量产品测试或新建 Windows 兼容声明。

34 个原始选读文件与清单／复现下载器的预期 SHA256 逐一相符；源文件行数门禁和 `test_catalog.py check --generated` 均 exit 0，见[检查记录](2026-12-01-wezterm-keyboard-evidence/checks.json)。归档文件与原始字节摘要见[证据索引](2026-12-01-wezterm-keyboard-evidence/archive-index.json)。这些资料检查不提升用例目录的执行状态。

可复现工具与来源见证据目录：把 [fetch-pinned.py.txt](2026-12-01-wezterm-keyboard-evidence/fetch-pinned.py.txt) 和 [probe.py.txt](2026-12-01-wezterm-keyboard-evidence/probe.py.txt) 保存为本地 Python 文件，用 Python 3 执行（扩展名不影响解释器）。前者仅下载带 SHA 校验的官方选读文件到全新临时目录，后者提取函数并用本机 rustc 编译宿主探针：

```sh
python3 -B fetch-pinned.py.txt /tmp/asd-wezterm-review-new
python3 -B probe.py.txt /tmp/asd-wezterm-review-new
```

源码为 MIT；探针保留 Wez Furlong 版权与 [LICENSE](2026-12-01-wezterm-keyboard-evidence/LICENSE.txt)，未迁入产品。提取器只针对这些固定片段，不是通用 Rust 解析器。归档字节摘要见[archive-index.json](2026-12-01-wezterm-keyboard-evidence/archive-index.json)。未来本机可补的回归为：模式切换后重算编码、keyup 与 raw 缺失回退、左右 Ctrl、key table 明确消费／禁用默认／透传，以及同目标单次递送无重放；后两项目前主要是源码确认和现有应用测试，未运行完整 WezTerm key table。

Windows 仍待：同一 Agent exe／版本／参数／合成 cwd/env 的直跑与应用内比较；先 shell 再启动 Agent 与直接启动分列，确认焦点／复制模式是控制组；记录 root/Agent PID＋FILETIME、实际 mode／协议请求、控制台成员、route 与实收按键／信号。每次只按一次，核对 shell／其他 pane／应用未被误中断，并验证退出 Agent 后原 shell／Escape／空闲输入。当前 SDK DLL 与 WezTerm 的旁加载 DLL 分别留版本和摘要，不能以纯编码探针替代现场。

**下一步仍是缩小 Ctrl+C 的实际递送差异；现有 BTab 修法保持，不接受无证据的全局 ETX 或双发信号改动。**
