# 逻辑键事件、固定后端操作选择与快捷键回归

2026-12-01。基于 `5fb5f13`，完整保留删除 `58d0a78`、BackTab `e693066`、流分型 `5e91d28` 和 WezTerm 研究提交。仅本机源码与可执行检查，**没有连接 Windows、执行真实 Agent、推送或发布**。设计见 [ADR-0082](../../adr/0082-typed-terminal-keyboard-routing.md)，使用范围与后续接入见[兼容矩阵](../../TERMINAL_KEYBOARD.md)。

产品与回归保存在本地提交 `e7f1850`；后续仅对文档证据的同字节重复副本去重，保留不同执行的日志／失败，补齐全部 43 份证据的索引，产品指纹保持。

## 结论与本轮实现

未消费的终端按键现在以逻辑事件通过原 FIFO 到终端适配器，而不是在 UI 把所有修饰键直接拼接。普通 Tab／BTab、绑定与模式优先级、原 Session／Run、单连接和不重放保持。已修复的是代码层能证明的选择错误；**普通 Ctrl+C 的 Windows 现场故障仍未确认或宣称修复**。

| 位置 | 变化与边界 |
| --- | --- |
| [workspace_keyboard.go](../../../internal/ui/workspace_keyboard.go) | 将固定 Tea 的 Text／Code／ShiftedCode／BaseCode／修饰／repeat 变为内部事件；Code 只转逻辑名称，BaseCode 不当 VK。Super／Hyper／Meta 分开保留并在适配时拒绝。 |
| [workspace_input.go](../../../internal/ui/workspace_input.go) | 排队前验证，事件沿既有 64 项 FIFO 和连接中缓冲走到 SendKeyEvent；仍以原 generation／ctx 收回执，失败不转投。无新按键历史、定时器或常驻进程。 |
| [keyboard.go](../../../internal/terminal/keyboard.go) | 统一选择 UTF-8 字节、原命名键或已有单键入口，一次只写一种；当前 DECCKM／复制模式／console 适配仍归 psmux，不从旧屏幕猜模式。 |
| [connection.go](../../../internal/terminal/connection.go) | Go 内部 Connection 新增 SendKeyEvent；产品与测试替身适配。外部 CLI／Agent 协议、配置、数据库、后端二进制／SDK 和 Go 模块未变。 |
| [input.go](../../../internal/terminal/input.go) | 安全 token 白名单补 Space 与规定标点；不放开换行／分号／任意控制命令。旧低层 SendKey／SendText／Paste 仍保留，新 UI 键盘走逻辑事件入口。 |

按键选择的具体证据如下：

- **Ctrl+Shift 字母**：固定 plural `server/mod.rs:4443` 的通用 Ctrl 分支取第三字符，C-S-c 取到 S，得到 13。新路径用已有 `send-key C-S-c`，`input.rs:4252` 的专用分支选择 c，得到 03。该分支仍折叠 Shift，不宣称完整增强协议；未给普通 C-c 加信号。
- **Ctrl+Space**：plural 先把键名大写，混合大小写 C-Space 分支不能匹配，会误取 S。单键 `input.rs:4329` 可选 NUL／原 record-reader 分支。本轮只在宿主执行非 Windows 字节分支，Windows API gate 未执行。
- **Alt+Shift 字符**：M-S-b 的 M- 分支取到 S。新选择器使用观察到的 shifted 字符（或确定的字母大写）得到 M-B，不猜数字键布局；Ctrl+Alt+Shift 字符等不能正确表达时明确拒绝。
- **Alt+Escape**：旧 plural 的 M- 分支取到 E；新单键入口用 `input.rs:3887/4228` 的 is_meta_escape_name 分支写 ESC ESC。Ctrl／Shift 等其他修饰 Escape 暂拒绝，避免退化成字母。
- **Ctrl+标点**：补安全表达，仍让固定 ctrl 映射处理 C-/→1f、C-\\→1c、C-?→7f，不另造 `&31` 算法。Caps／Num／Scroll Lock 只在选择时忽略，不吞掉 Super 等其他修饰。

## WezTerm 对照与未采用的方向

官方 reference 仍固定 release `20240203-110809-5046fc22`／commit `5046fc225992db6ba2ef8812743fadfdfe4b184a`，不是“当前最新版本”。[GUI keyevent.rs:599](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-gui/src/termwindow/keyevent.rs#L599) 先绑定／消费者，再按 pane 模式选择编码；[keyboard.rs](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/term/src/terminalstate/keyboard.rs#L7) 在终端模型中编码并写 PTY。本轮借鉴职责边界，不移植完整 Rust 编码器；此前 34 文件摘要、官方链接、MIT 许可与 8 项原片段结果保留在[研究记录](2026-12-01-wezterm-keyboard-comparison.md)，不重新计为本轮执行。

Context7 本轮查询了 Bubble Tea，返回 beta.6 文档；实际 API 以本机锁定 **charm.land/bubbletea/v2 2.1.2** 的 key.go／mod.go／input.go 为准，没有升级。它提供逻辑文本、布局 hint、mod／repeat／release，但没有 WezTerm 同款原始 VK／scan／win32_uni_char。故没有在 Go UI 硬造 Win32 记录、全局打开 9001／Kitty／CSI-u，也没有把宿主协商状态当内层 Agent 状态。

固定 psmux 为 Alpha 3 附带源归档 SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`；[原成员摘要](2026-12-01-keyboard-fix-evidence/fixed-source.json)保持。新单键命令的 target 也由 connection.rs 的通用 -t 解析／TargetedSender 验证，再入 SendKey；未添加先切焦点再重发的两步 UI 操作。普通命名键仍使用原 plural 入口，避免扩大修改面。`send-key` 的 Windows／默认官方 3.4.0 兼容仍需单独验，不以当前源归档代替其他产物。

## TDD、局部证据与仪器失败

关键行为按 RED→GREEN 推进，原始日志随证据目录保留：

1. Ctrl+/：UI 排队前拒绝 → 实际控制连接收到 C-/。
2. Ctrl+Shift+C：实际 wire 仍是 plural → 改为单键专用入口。
3. Alt+Shift：得到 M-S-b → 得到 M-B；无法确定布局和不支持组合拒绝。
4. Ctrl+Space：得到旧 plural 选择 → 得到单键 C-Space。
5. Shift+数字无文本／hint：静默写出裸数字 → 明确拒绝；有观察文本仍保真。
6. 修饰 Escape：进入通用字母路径 → Alt+Escape 单键，其余不支持组合拒绝。
7. 非法 UTF-8 逻辑键：原先可能变成替换字符 → 排队前／适配器拒绝，避免悄悄改写。

首轮 Shift+Ctrl 测试忘记分配观察通道，只能超时；修正 fixture 后保留了真正检查到 plural 错误的行为 RED。绑定隔离首轮误填了不存在的 action ID，修正为 workspace.toggle_sidebar；随后异步清理暴露测试服务把 OpenPSMux 的 nil 指针装进 interface，已在**测试服务**错误返回处解包，没有改产品 Close／启动语义。新增 Rust probe 首轮 wrapper 缺 Result 返回／crate::input／可变引用，编译失败；只修 wrapper，原 arms 摘要保持。Escape 修改首轮缺 nil 返回导致 Go 编译失败，修正后才 GREEN。这些仪器／编辑失败与产品行为失败分列，不改成首次全绿。

## 最终验证与证据范围

- [应用模型与真实适配器／控制连接](../../../internal/ui/workspace_keyboard_event_test.go)：保留字段到 FIFO，原绑定消费、终端焦点、观察 copy 状态、keyup 无重复、未知修饰不泄漏／不撤销原 Run；旧 BTab、管理 Tab／Ctrl+C、输入上限／排空／切换等回归保持。对端为 net.Pipe 合成服务器，不能证明 psmux 或 Agent 收到。
- [终端兼容表与单次写入](../../../internal/terminal/keyboard_test.go)：Unicode、hint、锁定位、各类修饰、拒绝项、重复／release、取消后无重放；每个事件只产生一个控制命令，最终 Enter／Tab 作为顺序屏障。
- 新 [probe_control_handlers.py](../../../tools/experiments/keyboard-routing/probe_control_handlers.py)：**7 项通过**。固定原 match arms、Ctrl 映射、DECCKM 及 meta-escape 判词原样提取；测试 DECCKM false→true→false 和 modified cursor 不变、copy cancel arm。宿主使用 cfg(not(windows)) 与明确 API double，**没有执行完整 parser／server／copy loop 或 Windows 分支**，也没有模拟信号成功。
- 原固定 pane 探针本轮重跑：**14 项通过**，Go BTab／Tab／C-c 夹具重建比对成功。它的模式／scan／进程树仍为合成数据，信号路由未执行；不和 7 项或 Go 结果合并成原生端到端通过率。
- 最终 `go test -count=1 -timeout=5m ./...`、`go test -race -count=1 -timeout=5m ./...`、`go vet ./...`、`go mod verify` 均 exit 0，见[检查记录](2026-12-01-typed-keyboard-evidence/final-checks.json)。定向为终端 **8 顶层／25 含子项**、UI **10／10**，零 fail／skip，见[汇总](2026-12-01-typed-keyboard-evidence/targeted-summary.json)；最终源码指纹前后复核。第一轮包测试中的本地 TCP bind 被沙箱拒绝，允许本地回环后复验，未连接 Windows／外网。旧输入长度文案回归失败也保留，恢复原文案后复验。
- [行数／catalog 检查](2026-12-01-typed-keyboard-evidence/document-checks.json)只证明源文件约束与资料结构；339 用例的 designed/not_run 不提升。只对 TC-TRM-018 补充本次矩阵与 ADR 引用，编号保持。

另外 Windows amd64 `go build ./...` 交叉构建 exit 0，仅补编译合同，不计 Windows 测试。五个新增／修改产品文件分别为 keyboard.go 162、connection.go 23、input.go 115、workspace_input.go 146、workspace_keyboard.go 46 物理行，均在 500 行内。

原始／归档文件摘要、源文件行数、运行版本及复现命令见[证据索引](2026-12-01-typed-keyboard-evidence/archive-index.json)。原 MIT 许可随诊断提取保存；产品逻辑为独立 Go 适配，无新运行依赖。没有新无界队列／缓存，事件只增加每项固定字段；未测 Windows RSS／长期输入资源，不把结构有界等同内存预算接受。

## Ctrl+C 下一步与 Windows 待验

大写逻辑 Ctrl 字母也做了规范化，但这不证明用户现场来自大写 Code：固定 UV `v0.0.0-20261008173134-6b8d4baf91b4` 的 decoder.go:2032–2067 对 Win32 ETX 仍使用小写 BaseCode（Text 空时不改大小写）。归一回归不能替代现场输入记录。

普通 Ctrl+C 仍是一条 `send-keys ... C-c`。固定 psmux 的 router 可能先显式广播、调整模式再写 03；“一条应用命令”**不等于**“后端只存在一个中断来源”。本轮没有额外 ETX／广播／强杀／重试或 UI 模式修改，也没有以焦点／复制模式替代用户提供的直跑可用线索。

Windows 后续按同 Agent、相同 exe／argv／合成 cwd/env，区分 shell 内启动和直接启动。保留原 root／Agent PID＋FILETIME、console 成员、mode、9001 请求、选中 leaf、router 分支／返回、pipe 字节及 Agent 实收记录。先确认 ADR-0081 的 stream 仍可交互，分别验证终端／管理／自定义绑定／复制模式。A 现有 C-c、B 单次 ETX、C 合成 Win32 诊断每条使用独立专用 pane，不污染原会话或 latch；不得叠加递送。检查其他 pane／shell／应用未被误中断。

本轮所有新单键类别、真正 Shift+Tab、Ctrl+Space、Alt+Escape、F 键／修饰方向键及 IME，仍需实际宿主与目标模式逐项接受；退出 Agent 后原 shell／Escape／空闲继续输入和原 Run 身份也须验证。完整 release／左右 Ctrl/Alt／AltGr／Kitty／CSI-u 与完整模式能力合同为剩余限制，未用宿主纯函数结果填补。
