# 终端键盘合同与兼容矩阵

2026-12-02 用户最新澄清：**Ctrl+C 可用，当前失效的是 Ctrl+V 粘贴**。旧中断排查保留为历史记录；当前修改不调整 Ctrl+C 的后端中断路径，重点验收粘贴、Enter 与输入消费边界。

2026-12-02 本地统一策略（[ADR-0088](adr/0088-semantic-keyboard-policy-per-endpoint.md)）：宿主别名只翻译为通用逻辑身份／类别和位置，保留 SourceCode 与全部观察字段；当前连接以 InputPolicy 声明能力并纯函数规划，UI 不再固定按 psmux 预检。旧 EncodeKey 仅为兼容门面，psmux 名称及编码怪异集中在适配器。整类 keypad 导航／数字／运算符统一适配；[1,200 组分类矩阵与实际控制连接证据](testing/results/2026-12-02-keyboard-policy.md)单列，不是 Windows 实机通过。

2026-12-02 main 未发布补充（[ADR-0087](adr/0087-host-paste-logical-controls-and-inline-documents.md)）：已知逻辑控制键的规范 associated C0 text 不再作为普通正文拒绝，keypad Enter 可降为 Enter；独立修饰键不发错误提示。Windows 收到原始 Ctrl+V 时只读有界文本剪贴板，经原 FIFO 粘贴；宿主 PasteMsg 不再读剪贴板、不重复、不追加 Enter。普通 CR 与合成 Win32 Enter 原本已通过，不能据此断言用户现场高概率失败的实际事件形态。详细[验证与边界](testing/results/2026-12-02-input-inline-regressions.md)。


2026-12-01 开发代码，尚未发布。决定见 [ADR-0082](adr/0082-typed-terminal-keyboard-routing.md)，实现／测试及具体待验见[实际报告](testing/results/2026-12-01-typed-terminal-keyboard.md)。此前 Ctrl+C 排查属于历史范围；用户最新确认该键可用。

## 输入与消费者

Windows Terminal → 外层 ConPTY → 固定 Bubble Tea 2.1.2／UV → 应用绑定／焦点／模态 → `workspaceKeyEvent` → `Connection.InputPolicy().Plan`（纯预检）→ 原 FIFO → `terminal.Connection.SendKeyEvent` → 同一策略选择一个 psmux 操作 → 当前 copy/search／pane 模式 → 内层 ConPTY → 前台程序。

宿主已经消费的键不会到应用；管理／模态消费的键不会到终端。保留可配置绑定的优先级与禁用旧键后的透传。前端看见 CopyMode 不代表执行时后端仍在复制模式，因此前端不根据旧画面把 C-c 变成别的字节。命名键在原 psmux 消费者中处理：复制模式 C-c 退出复制，搜索关闭提示；普通目标进入原中断／字节路径。看见写入成功不能证明这些动作已发生。

## 固定后端范围

表中“本地”指应用模型／实际控制连接与固定源码片段探针；**不是 Windows 原生或目标 Agent 接受**。固定 psmux 为 Alpha 3 附带源码／补丁产物，不随 master 升级。

| 键／情况 | 当前应用操作 | 本地证据与明确限制 |
| --- | --- | --- |
| ASCII／Unicode／IME 已提交文本 | 原 UTF-8 `send-keys -H` | 原文本不改写；实际 IME 候选过程不在本轮复验范围 |
| Tab／纯 Shift+Tab，含锁定位 | Tab／BTab | 固定 BTab 为 ESC[Z，VT 读取分支可生成 Tab＋Shift；管理焦点不发送 |
| Ctrl+Tab／Ctrl+Shift+Tab／Alt+Tab | 原命名键 | 固定后端仍为 CSI 9;m~，不是完整扩展 Tab 支持；不因主机提供增强事件宣称已打通 |
| Ctrl+C（包括重复按下） | 每个观察到的 press/repeat 一条 C-c | 应用不补发；后端仍可能广播＋03，最终 Windows 处理取决于模式／成员／handler；用户最新确认可用，本轮保留原行为 |
| Ctrl+Shift+A～Z | `send-key C-S-字母` 单键入口 | 修复旧 plural 取 S 的错误；原生 gate 可能写 Win32 记录；字节回退会折叠 Shift 与普通 Ctrl 字母的区别，PossibleLoss 表示可能损失，不等同完整 CSI-u |
| Ctrl+Space | `send-key C-Space` | 修复旧大小写匹配后误发 ^S；原后端按 record-reader gate 选 Win32 记录或 NUL；本机只执行非 Windows 片段 |
| Ctrl+`@ [ ] \ ^ _ / ? -` | 安全命名 token | 固定 ctrl 映射，例 C-/→1f、C-\\→1c、C-?→7f；不是对任意标点套 `&31` |
| Ctrl+数字 | 原命名 token | 后端 record-reader 条件分支仍存在；legacy 可能折叠为字符／C0，不保证保留原数字物理键身份 |
| Alt+ASCII 字母／数字／白名单标点 | 原 M-字符 | 仍由固定后端路径处理，不新增 UI 注入；非 ASCII Alt 组合暂拒绝 |
| 受支持的 Alt+Shift 字符 | M-实际 shifted 字符 | 修复 M-S-b 被取 S；使用 ShiftedCode 或确定的字母大写，不猜数字键布局。无 hint 的歧义情况或不在安全 token 白名单中的字符拒绝 |
| Alt+Escape | `send-key M-Escape` | 固定专用分支写 ESC ESC，避免 plural 的 M- 通用分支取 E；其他修饰 Escape 组合拒绝，不退成字母 |
| Ctrl+Alt+ASCII，未加 Shift | 原 C-M-字符 | 保留原固定 Ctrl 映射与 ESC 前缀路径；不提供左右 Alt／AltGr 保真承诺 |
| Ctrl+Alt+Shift+字符／Alt+Space 等不可表达组合 | 拒绝并提示 | 不发成 Ctrl+S／Alt+S，不断开原 Run。特殊键组合仍按原命名路径，见固定局限 |
| 方向／Home／End | 原命名键 | 后端按当前 DECCKM 转 CSI／SS3；有修饰时保留 xterm 序列，原生 pane 还可能转 Win32 记录 |
| Enter／Shift/Alt/Ctrl+Enter，Backspace、Delete、Insert、翻页、F1～F12 及其修饰 | 原命名键 | 沿原后端规则；Windows S-Enter 与 M-Enter 仍可能同为 ESC CR。不是所有组合都被目标 Agent 识别 |
| Super／Hyper／Meta／未知修饰 | 排队前拒绝 | 不删掉修饰后发送 Text，实际宿主保留键可能根本不送达 |
| keypad 导航／数字／运算符 | 按通用逻辑身份归一；保留原 host code／Location | 当前传输折叠独立 keypad 身份，PossibleLoss 明示；不猜 application-keypad 模式；keypad Begin 仍因固定白名单不支持而拒绝 |
| 独立左右修饰键／锁键 | 规范身份与位置可保留，策略无操作 | 不发成 Text／第二次按键，不报组合键错误；这不是 native 修饰键记录支持 |
| key-up | 无新命令／无绑定动作 | 固定 legacy 合同不提供 release；不转成第二次 press。repeat 保留为单个观察事件，不合成 repeat_count |
| F13+／未知特殊键／控制字符伪装 Text／非法 UTF-8／超长文本 | 拒绝 | 原 64 KiB 限额，不允许控制行注入，不将 BaseCode 当 VK |

## 后续 Agent／连接实现

`KeyEvent` 携带规范 Identity、Location，以及宿主确实提供的 SourceCode、Key、Text、ShiftedCode、BaseCode、Mod、Phase。SourceCode 是宿主逻辑符号；BaseCode 是布局 hint；都不是 VK／扫描码，不能据此合成真实 Win32 包。Connection 必须实现 `InputPolicy() KeyboardPolicy` 与 `SendKeyEvent(context.Context, KeyEvent) error`，测试替身同样适配。策略的 Capabilities 仅为传输能力上界，具体组合由纯函数 Plan 决定；UI 不直接执行 KeyPlan.Encoding，也不得另写拼前缀。预检与实际执行共用端点策略，只有后者写一次。低层 SendKey 留给现有明确命名操作；粘贴继续用 Paste，不按键拆分或追加 Enter。

没有全局开启 9001、Kitty 或 CSI-u，没有收集完整键盘原始轨迹。WezTerm 的 Win32 raw record 依赖完整 VK／scan／Unicode／keydown／左右修饰与内层模式，这些在本应用当前合同里并不齐全。[固定源码对照](testing/results/2026-12-01-wezterm-keyboard-comparison.md)给出不可直接照搬的原因及官方源码位置。

Windows 后续验收应使用同一 Agent exe／argv／cwd/env 的直跑与应用内对照，分先 shell 后 Agent／直接 Agent；记录原 PID＋FILETIME、console mode／成员／router 结果、一次输入与实收事件。复制／管理／绑定作为控制组，不先当故障原因。隔离 ETX／Win32 诊断必须每条路线新建专用 pane，避免 latch 污染；原会话、项目和 Agent 历史保持。还须验证退出 Agent 后 Escape／原 shell／空闲继续输入、切换无串投、取消／失败无重放及其他 pane 不被中断。

连接未完成时只规范事件形状，沿原 64 项上限缓存；端点确定后再校验组合。`ErrUnsupportedKey` 必须保证未写入，只报告本地拒绝并继续排空后续输入／导航；不能用于已部分写入或不确定失败。实际 I/O 错误保持原断连／不重放屏障。策略不根据缓存 CopyMode 或 Agent 名推测模式，不新增每键 goroutine。
