# 2026-12-02：iTerm2 状态机制与 ASD 的 FREE／LINK 跳变定位

2026-12-03 补核：同一固定源码还存在 Codex 的 `--agent codex`、`tests/codex-hooks.json` 与手动安装 wrapper。下述 Agent 专用段落不应解读为“iTerm2 只支持 Claude”；这些 Codex 路径仍要求 hooks 配置，非通用 PTY 表单识别。真实 Codex 表单及本地修复见[新报告](2026-12-03-codex-form-reminders.md)，不改变本报告历史诊断的执行范围。

用户报告状态不准确、间歇 LINK，要求参考 iTerm2。本轮只做官方源码对照与隔离诊断，未修改产品行为、部署、推送或发布，未连接 Windows、操作日常会话／用户 Agent、读取表单正文。前序键盘提交 `8a6b301` 与全部本地成果保留；Ctrl+C 可用、Ctrl+V 才是当前键盘问题的澄清不变。

## 结论

目前 ASD 桌宠不是完整的 Agent 任务状态机：FREE 表示没有待提醒事项，LINK 表示提醒观察未知，WAIT／WAIT? 表示显式／推断待办。连接、观察鲜度和任务语义挤在一个投影中，用户容易把它们当成 Agent 的空闲／工作状态。侧栏转圈／蓝点又来自另一条屏幕摘要采样链。

本地已确定能产生跳变的具体路径：**即使原活动终端连接与 Session/Run 均保持，一次 Workspace 刷新错误仍直接发布 known=false，桌宠显示 LINK；下一次成功回 FREE。** 这是可执行复现的触发条件，不是已确认的 Windows 现场错误来源。另一个不可达待办也能覆盖其他可达待办的 WAIT。不能把 LINK 解释为 Agent 正在运行、阻塞或任务恢复。

iTerm2 的可借鉴之处是分开观察信号：输出活动／静默、shell 命令生命周期、程序报告的工作状态与规则推断。**它也不能仅凭无输出准确识别任意 CLI 正在计算、等待网络还是等待用户。** 对无需修改 Agent 的场景，应优先观察 Agent 已有的标准控制序列；没有结构化信号时，仍只能有边界地推断真实表单。

## 固定来源与许可

- 官方仓库 `gnachman/iTerm2`，固定 `c9b64756bb9968d2e6404961153e9f26634c8c70`，提交时间 `2026-12-01T22:01:45Z`。获取时为 master；**本报告不是其所有已发布稳定版本的特性承诺**。GitHub API 固定提交与树核对完成，源成员 SHA256 在 [sources.json](2026-12-02-iterm2-status-evidence/sources.json)。网页为 2026-12-02 查阅的当前文档，协议实现以固定源码为准。
- Context7 先 resolve iTerm2，再查询 `/gnachman/iterm2`。返回包括研究笔记和 Python 例子，不能只凭笔记认定实现；以下逐段核查实际源码。
- 官方 [Appearance](https://iterm2.com/documentation-preferences-appearance.html)、[Shell Integration](https://iterm2.com/documentation-shell-integration.html)、[Session Status](https://iterm2.com/documentation-session-status.html)、[Triggers](https://iterm2.com/documentation-triggers.html)、[Claude Integration](https://iterm2.com/claude-code-integration.html) 用于交叉核对。
- 官方 COPYING 为 GPL v2 or later，因依赖实际 GPL v3。本轮不复制上游实现进产品，只复用机制与边界。网络沙箱 DNS 拒绝／web 无法打开 GitHub 固定页后，使用只读公开源码下载；三个旧目录路径 404，按固定树更正为 PTYSession／VT100 子目录，失败及成功清单均保留。

## iTerm2 实际如何区分状态

| 信号 | 固定源码位置 | 能确认的语义与边界 |
| --- | --- | --- |
| 活动与静默 | [PTYSession.m:7453](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/PTYSession/PTYSession.m#L7453)、[22200](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/PTYSession/PTYSession.m#L22200) | 最近符合条件的输出更新时间驱动 processing；idle 阈值比 processing 多一秒，留滞回区间。排除 in-band signaling，近期 resize／jiggle 有抑制。不是比较整屏文字 hash，也不是 Agent CPU／任务语义 |
| 静默事件 | [iTermEventTriggerEvaluator.swift:507](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/Triggers/iTermEventTriggerEvaluator.swift#L507)、[749](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/Triggers/iTermEventTriggerEvaluator.swift#L749) | 收输出重置 idle timer；静默超过配置阈值触发一次，再有输出触发 activity-after-idle。该处默认 30 秒，和 tab processing 阈值不同。静默不等于待回答／已完成 |
| 未读指示 | 官方 Appearance 的 activity／new-output 两项 | 非选中 tab 的新输出／未读，与任务语义不同；蓝点不能直接当 Agent 空闲。这与 ASD 用户选择的静默蓝点是产品差异，ADR-0057 已记 |
| shell 生命周期 | [zsh 集成:40](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/Resources/shell_integration/iterm2_shell_integration.zsh#L40)、[117](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/Resources/shell_integration/iterm2_shell_integration.zsh#L117)、[VT100Terminal.m:5229](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/VT100Terminal.m#L5229) | shell 在 prompt／preexec／precmd 发 OSC 133 A/B/C/D，携带命令边界／结束信息。能知道“外层 claude 命令还没结束”，无法知道长期 Agent 的某个 turn 是否卡在 form；需要 shell 集成或配置的 prompt 识别 |
| 通用 tab 状态 | [VT100Terminal.m:4865](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/VT100Terminal.m#L4865) 与 Session Status 文档 | OSC 21337／it2 API 设置状态；也可用有针对性的输出触发器设置。状态由程序或规则产生，不是自动理解任意终端画面 |
| 结构化任务状态 | [iTermProgramStatus.swift:7](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/iTermProgramStatus.swift#L7)、[VT100Terminal.m:4845](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/VT100Terminal.m#L4845) | OSC 7501：idle／working／blocked／done／error／clear，blocked 可分 permission／question／auth。解析限 4096 字节，按 id 有界保存 256 条。明确 query 才作固定能力回复；不能只为引导 Agent 发状态就谎报支持 |
| 汇总与清除 | [iTermProgramStatus.swift:439](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/iTermProgramStatus.swift#L439)、[828](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/iTermProgramStatus.swift#L828) | blocked 优先于 error／done／working／idle；命令结束清相应瞬态记录。serial 边界保护较新记录不被迟到 prompt 清除；用户按键将已看到的 done/error 转 idle，不拿按键直接解除 blocked |
| Agent 专用集成 | [AgentHookEvent.swift:389](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/it2cli/Sources/it2core/AgentHook/AgentHookEvent.swift#L389)、[ClaudeCodeStatusOverlay.swift:49](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/ClaudeCode/ClaudeCodeStatusOverlay.swift#L49) | UserPromptSubmit／工具事件→working，PermissionRequest→waiting，Stop／idle_prompt 等按 turn／后台任务事实合成；原生 OSC 7501 报告与 hook 分开收集、由纯函数合并，blocked/error 不被后台工作掩盖。官方安装会改 Claude hooks，不能要求 ASD 自定义 Agent 都照做 |

固定源码还有 Claude 交互检测的 argv／进程树／TTY raw/canonical 策略（`sources/ClaudeCode/ClaudeInteractivity.swift:141`），其用途是是否推荐集成，**不能把“进程是交互式”当“正在等待回答”**。macOS 进程／termios 也不能直接套到 Windows ConPTY。

## ASD：已发布 Alpha 4 与 main

基线为发布源码 `827b42aa7bcbdb154acd9c690e22154444f99fd0`、本地 `8a6b301`。相关文件指纹见 sources.json；未读取用户实际 exe，所以不额外断言安装字节。以下 LINK 关键分支在两个基线均存在；main 增加 form 推断与 WAIT?，没有消除这个耦合。

| 段落 | 本地源码 | 已确认行为 |
| --- | --- | --- |
| Workspace 读取 | `internal/ui/model.go:412`、`internal/manager/groups.go:14` | 五秒上下文覆盖 List、发现保存、Workspace、PendingAttention。任何一步错误都会使整个刷新失败；活终端 stream 可以同时正常，不应由此推断进程断开 |
| 发布未知 | `internal/ui/model.go:252`、`attention_companion.go:23` | 一次错误即 publishAttention(false)，保留已有事项；成功直接 publishAttention(true)。没有 last-good 时间／连续失败滞回／错误类别维度。辅助 attach 也显式发布 false（model.go:463） |
| 桌宠投影 | `internal/pet/live.go:99`、`model.go:33` | known=false 强制 Unknown→LINK；任一当前到期待办 TerminalAvailable=false 同样令整体 Unknown。没有待办且 known=true→FREE，与 Agent 是否计算无关 |
| 侧栏活动 | `internal/ui/activity.go:12,22,98,169` | 有界 Preview 文本 hash 变化后三秒内转圈，15 秒鲜度内静默蓝点。画面没变的网络／CPU 等待会静默，TUI 动画却能维持转圈；不是任务完成／readiness 信号 |
| 新增表单观察 | `internal/ui/form_inference.go:14`、`internal/formwatch/detect.go:20` | main 仅从已校验当前 pane 帧，按既有一秒 poll 识别窄格式，标 WAIT?；复制／历史／不完整观察不会当消失。Alpha 4 没有这项推断。它仍不是全格式 Agent 任务协议 |

**LINK 不是窗口激活失败的专门文案，也不是“Agent 当前工作中”。** 点击／唤起失败另有 UI 提示；本轮没有证据把最小化／重显本身定为当前 LINK 的起因。可能的 List／SQLite／超时来源仍需错误类别证据，不能从标签反推是哪一项失败。

## 已有可用信号与断点

固定 psmux 源成员沿 Alpha 的已归档源码，在 sources.json 逐文件记 hash，未使用 master 冒充发布依赖：

1. `crates/vt100-psmux/src/perform.rs:270` 接收 OSC 9;4，`screen.rs:971` 留进度；`src/server/mod.rs:3892,8472` 在 dump-state 发顶层 `host_progress="state;value"`。**ASD `psmux_screen.go:17` 没解该字段，Screen 也无对应观察。** 合成同屏有无 `host_progress=3;0` 得到完全相同 Screen。可在不要求 Agent 改动的条件下复用已有进度，但前提是它本来就发；进度中／隐藏／警告不等于任务 running／done／waiting，不能据此授予 pending 权限。
2. `perform.rs:357` 接收部分 OSC 133，1337 WEZTERM_PROG／633E 可留 command identity；裸 133C 本身不建立完整运行状态，133A/D 清身份。`screen.rs:1128` 与 `src/format.rs:1843` 主要用于 pane_current_command。**身份为空也可能是没有 shell 集成，不能认定空闲。** 当前 Go Screen 没有 shell 生命周期事件。
3. 固定 parser 未实现 OSC 7501／21337：落入 `perform.rs:424` unhandled_osc，默认 `callbacks.rs:66` 无操作；pane 创建使用默认 Parser。ASD 上层只见已渲染的 rows_v2／样式／有限模式，不能再从可见文本恢复被消费掉的 OSC。iTerm2 能读此信号不代表 ASD 已能读。未来要补后端有界事件／状态字段及能力应答，不应从标题或终端转义原文重新注入宿主。

外部 Agent 不需主动调用 ASD attention report；若它已经输出某种可用状态序列，工作台可以观察。若它既无结构化事件又无可辨认表单，无法保证把内部静默计算和待输入区分开，这不是加快轮询能解决的。

## 本地可执行证据

[普通诊断](2026-12-02-iterm2-status-evidence/local-diagnostic.log.txt)与[最终 11 项顶层定向 race](2026-12-02-iterm2-status-evidence/local-diagnostic-race.log.txt)均通过。使用固定合成 Session/Run，未启动真实 Agent 或编辑器。

- `TestAttentionStatusDiagnosticSingleFailedRefreshChangesKnownWithoutStreamFailure`：Model 收到成功→合成失败→成功，观察发布 true→false→true，原 conn、Session/Run/pane 标识、活动 tab 和 stream 错误状态不变。
- `TestPetStatusDiagnosticLinkIsObservationNotAgentState`：相同空事项集合仅切 known，即 FREE→LINK→FREE；一个不可达 pending 使仍有两个 pending 的投影为 LINK。
- `TestPSMuxStatusDiagnosticHostProgressIsNotExposedByScreen`：实际 Go readScreen 处理固定后端真实字段形状，同屏有／无 host_progress 均成功且 Screen 完全相等。没有执行 Rust parser、Windows ConPTY 或证明用户 Agent 实际发过该字段。
- 重跑现有 Activity、LivePet 与推断提醒投影定向用例；不是新跑全量实现／资源／Windows 测试。三个新增测试均明确是**当前行为诊断**，不把跳变接受为目标合同；后续修正投影时应改这些期望。

## 建议方案与修复顺序（待实施）

| 优先级 | 方向 | 可复测验收 |
| --- | --- | --- |
| P0 | 先拆连接健康、提醒观察鲜度、任务状态。一次 List／待办错误保留最后可信观察并标过期；LINK 只表达连接／观察不可用的相应维度，不覆盖全部可达待办。保留原重校验，过期事项仍不能授权／自动投递 | 同样的成功→失败→成功不冒充任务跳变；真断流及时降级；不把长期失败装 FREE，不丢 pending，点击仍重新核验。短暂容错时限单独决定，不延长旧事项权限 |
| P1 | 像 iTerm2 一样用 pane 原输出序号／时间作终端活动证据，排除本应用 refresh／resize／copy 重绘；继续与任务状态分离。优先评估现有 host_progress，不能直接将 warning 当 waiting | 静默长计算与网络等待不被报完成；动画输出不被报任务繁忙；没有新 I/O 的刷新／回切不造活动。当前后端缺少准确输出计数，需扩合同而非 UI 猜测 |
| P2 | 支持 Agent 原本就发的结构化状态（包括评估 OSC 7501）、shell 生命周期；无信号回退既有稳定帧表单推断，保留显式事项优先。每条保留来源／置信度／鲜度／Session/Run/pane／序号，按身份去重清除 | blocked 不被持续输出或后台 working 覆盖；迟到结束／旧 Run 不能清新表单；进程退出、clear 与断连不混同；未知格式保持 unknown，不要求用户改 Agent、不生成自动批准权 |

不建议以进程存在、低 CPU、ReadConsole／read 阻塞或几秒无输出直接判 Agent idle/waiting。也不建议泛扫历史／每帧全文识别／每会话驻留探针。方案应复用现有流与有界快照，保持 500 行限制和资源边界，不保存输出／表单正文。上述分层需要补充／替代 ADR-0051/0057/0065/0086 的相关表现合同；本轮只记录提案，没有把它写成已实现或已接受的新行为。

Windows 后续只需先收集不含终端内容的最小事件：LINK 前后的刷新成功／错误类别与耗时、原 stream 是否仍可输入、pending 目标可达性、Session/Run/pane 与序号／鲜度；再判断现场命中哪个分支。对同一 Agent 用普通 shell 空闲、无输出计算、连续输出、真实 form、退出回 shell、切换／最小化和短暂观察失败分组验证。当前 Windows 离线，本轮没有现场结果。
