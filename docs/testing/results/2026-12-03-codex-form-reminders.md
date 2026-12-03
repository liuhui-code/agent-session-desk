# 真实 Codex 表单漏报：发布核对、iTerm2 对照与修复

2026-12-03。基线 main `9baddbd`／公开 Alpha 5 `a42d6ef`，本轮从命令启动修复 `48a508e` 建立 `fix/codex-form-observation`；原分支与提交保留，未动日常 Windows、Tab3、Agent 配置／历史，未部署、推送或发布。证据目录为 [codex-form-reminders-evidence](2026-12-03-codex-form-reminders-evidence/)，其中只有公开源码元数据和受控合成数据，没有用户表单、输入或真实项目输出。

两个后台失败日志包含终端 View 的 ANSI／行尾填充；可读 txt 仅去控制序列和行尾填充，原始字节保存在同名 `.raw.b64` 并验证可逆。变换与原／可读 SHA256 见 log-normalization.json，总校验见 EVIDENCE_SHA256SUMS；没有把归档格式调整当作产品修复或丢弃失败证据。

## 结论和发布包

最新公开 prerelease 仍是 [v0.1.0-alpha.5](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.5)，source `a42d6ef47a1e03bbcbe5753c03bc4367193ac2e8`。`6bf3fc382e5994a7d5b991fb42beb4f41ff8e92a` 是 Alpha 5 祖先，不是 Alpha 4 祖先。公开 exe SHA256 `373fe12b3cbf17c25ddca1a4197278c96732ee44be6f1da58cef177d79e03ee6`；原提交、Alpha 5 与前序修复分支的 detect.go SHA256 都为 `b65349ca…`。详见 [release-inclusion.json](2026-12-03-codex-form-reminders-evidence/release-inclusion.json)。**没有核对用户机器实际 exe**，不能仅凭“最新版”断言安装字节相同。

即使使用真正 Alpha 5，它也会漏掉本轮真实 Codex 表单：旧检测先拒绝隐藏光标，随后只支持 inline `[y/N]`。工具授权和 Plan 选择题均隐藏光标、使用编号选项及独立页脚；旧规则在生成 AttentionItem 之前就返回未知。取消后的普通 Codex composer 还有光标下方状态栏，旧规则也不提供可靠消失观察。首次在其他会话出现的表单则完全没有采集输入。这三个确定的分支分别修复，不能把它们都归因宠物窗口或 Agent 没主动上报。

## iTerm2：信号从哪里来

沿用固定官方源码 `c9b64756bb9968d2e6404961153e9f26634c8c70`（2026-12-01，获取时的 master；**不是某个稳定发布版本的验收**），重新校验旧缓存成员与 SHA256，并补读 Codex hooks 示例。官方文档本轮重新查阅；固定源码位置与许可在 [upstream-sources.json](2026-12-03-codex-form-reminders-evidence/upstream-sources.json)。未复制 iTerm2 产品代码（COPYING 指明实际 GPL v3），本地识别为独立 Go 实现。

| 机制 | 一手证据 | 能表达的事实及限制 |
| --- | --- | --- |
| Shell integration | [官方说明](https://iterm2.com/documentation-shell-integration.html)；[zsh:40/117/146](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/Resources/shell_integration/iterm2_shell_integration.zsh#L40)，[VT100Terminal:5229](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/VT100Terminal.m#L5229) | shell 脚本发 OSC 133 命令／prompt 边界；需要 shell 配置、自动加载或规则替代。能知道外层命令开始／结束，不能由长期 Agent 命令未结束推断其内部是否有 form |
| 活动／静默 | [事件文档](https://iterm2.com/documentation-triggers.html)；[PTYSession:7453](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/PTYSession/PTYSession.m#L7453)，[输出重置:507／计时:749](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/Triggers/iTermEventTriggerEvaluator.swift#L507) | 最近输出时间、阈值和滞回；事件默认静默阈值 30s。是通用输出观测，**不是语义空闲、阻塞或死锁检测**；CPU 计算、网络等待与正常安静都可能无输出 |
| Regex triggers | [官方规则说明](https://iterm2.com/documentation-triggers.html)；[PTYTriggerEvaluator:144](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/Triggers/PTYTriggerEvaluator.m#L144) | 收到的可见行按用户配置匹配，支持即时／有界行范围及通知／状态动作。无需 Agent 改源码，但要有针对格式的规则，不是内置理解任意 TUI；示例、重绘或格式变化仍有局限 |
| 程序通知 | [OSC 文档](https://iterm2.com/documentation-escape-codes.html)；[VT100Terminal:3117/4753](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/VT100Terminal.m#L3117) | 程序发 OSC 9 等序列，终端处理通知；BEL 来自程序响铃。PTY 只是载体，扩展需双方支持；消息不自动带请求身份、回答或清除生命周期，响铃不等于授权表单 |
| 状态协议／API | [Session Status](https://iterm2.com/documentation-session-status.html)；[VT100Terminal:4845/4865](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/VT100Terminal.m#L4845)、[iTermProgramStatus](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/iTermProgramStatus.swift#L7) | OSC 21337 与源码中的 7501、it2/API 或规则显式设置状态。不是基础 PTY 自带的 blocked 位；没有生产者时不存在该语义。7501 不能仅凭当前网页未描述就说已在全部稳定版提供 |
| Claude 官方集成 | [官方安装说明](https://iterm2.com/claude-code-integration.html)；[AgentHookEvent:401](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/it2cli/Sources/it2core/AgentHook/AgentHookEvent.swift#L401) | 安装器启用 API、改 Claude hooks；PermissionRequest 等事件驱动 waiting。它依赖 Agent 事件／配置，不是无上报的屏幕扫描 |
| Codex 适配源码／示例 | [HandleAgentHookCommand:4](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/it2cli/Sources/it2core/Commands/HandleAgentHookCommand.swift#L4)、[tests/codex-hooks.json](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/tests/codex-hooks.json)、[测试 wrapper](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/tests/cc-status-codex) | 固定源码已存在 `--agent codex` 路径与 hooks.json 安装示例；不能说只有 Claude。仍需配置并调用 hook，非通用 PTY；当前 Claude 文档也不等于 Codex 一键安装／所有版本的承诺 |

补核 Codex 自身：固定同版本源码 [chatwidget/notifications.rs:6/71](https://github.com/openai/codex/blob/fcff6f6317b59220fa4a928b10c8f75cc706960d/codex-rs/tui/src/chatwidget/notifications.rs#L6) 由内部事件生成通知，[tui.rs:1119](https://github.com/openai/codex/blob/fcff6f6317b59220fa4a928b10c8f75cc706960d/codex-rs/tui/src/tui.rs#L1119)检查焦点条件，[notifications/mod.rs:59](https://github.com/openai/codex/blob/fcff6f6317b59220fa4a928b10c8f75cc706960d/codex-rs/tui/src/notifications/mod.rs#L59)选择支持 OSC 9 的终端，否则 BEL；显式模式还可用 OSC 777。官方[高级配置](https://learn.chatgpt.com/docs/config-file/config-advanced#notify-vs-tuinotifications)区分 notify hook、TUI 事件与 unfocused/always。本轮不修改用户 Codex 配置、不伪装 iTerm2，也不依赖上述通知一定发生。

固定 psmux 接收部分进度／shell 身份，但没有在 ASD 帧中暴露可用于 form 生命周期的结构化阻塞事件；7501/21337 不会成为 Go Screen 中可靠 waiting。只有画面时，无法从已消费的转义序列重建事件。选择有边界的真实格式推断，而不是把静默强转 pending。

## 真实 CLI 反馈环与逐段断点

本机二进制实际报告 `codex-cli 0.173.0`，SHA256 `e520b31380cd74fbe0b1cc5d353955fd5b42de274963833dbd9fccea7cdd2c1e`。同版本官方 tag 的源码 commit 为 `fcff6f6317b59220fa4a928b10c8f75cc706960d`；未宣称本机可执行文件由本轮重建。Codex 源码 Apache-2.0，只研究渲染／通知，未复制 Rust 产品代码。

独立 120×32 PTY、全新 CODEX_HOME、file 凭据存储、无密钥、无日常配置、临时项目、history=none、`--no-daemon`。loopback 假模型只返回公开 exec_command／request_user_input 事件，**不访问云模型**。这是真实 CLI 渲染的交互表单，不是手写一个相似 TUI；模型输入事件受控，不能称为线上 Agent 任务实测。

- 工具授权：真实编号选择器、隐藏光标，受控命令仅取消；没有批准用户命令。
- Plan 选择题：真实 request_user_input 选择器；分别取消和在**本测试内**提交固定 First，真实返回画面显示已回答并恢复 composer。
- 初始隔离启动曾被 sandbox 的 ps 权限阻断，后用 `--no-daemon`；旧 untrusted 配置在本版本明确拒绝，改成受支持的 on-request。第一次把文本与 CR 同批写入被 CLI 当粘贴，改为 bracketed paste 后独立 Enter。原始失败摘要保留；未把这些 harness 问题冒充 ASD 根因。首次报出的 owned 子进程 PID 73288 已核对不存在，其余探针精确终止自身子进程，未操作日常 daemon。

VT 经固定 vt100-psmux 转换；12 个 Rust 源成员与 Alpha 5 psmux-source.zip 字节匹配。只保留可见格／光标／坐标，合并行 run，颜色不在本轮转换证明范围。raw VT 不提交，输入行、临时路径及提示广告在夹具中置等宽空格，不改变表单坐标。指纹在 [provenance.json](2026-12-03-codex-form-reminders-evidence/provenance.json)，夹具在 [internal/formwatch/testdata](../../../internal/formwatch/testdata/README.md)，测试脚本以证据文本保存。

| 链路 | 确定的行为／本轮修复 |
| --- | --- |
| 真实 PTY → parser | 授权 cursor hidden=true、row=26、col=120；Plan hidden=true、row=21。选项／页脚存在，未因不可见光标而消失 |
| Go psmux 解码 | `internal/terminal/psmux_screen.go:46/79` 校验 Session/pane 并将 hide_cursor 转 Visible=false；边缘 col==width 被有意夹到最后格。重放证明表单内容仍在，未把颜色或标题当事件 |
| 活动流采样 | `internal/ui/form_inference.go:14` 已有当前源／代次校验；旧版在这里调用检测，非未订阅 Agent hook。缓存／历史仍不用作输入 |
| 识别 | [Alpha 5 detect.go:21](https://github.com/liuhui-code/agent-session-desk/blob/a42d6ef47a1e03bbcbe5753c03bc4367193ac2e8/internal/formwatch/detect.go#L21) 的旧可见光标门禁直接拒绝；只解除它仍不足以支持编号表单。新增 `internal/formwatch/codex_picker.go:44` 的完整结构签名，排除上方动画与选择装饰；`detect.go:60` 的普通 composer 允许有效消失 |
| Tracker／Attention | 原代码无候选，所以没有 pending 可投递；现在仍是两次稳定观察、同 Run/pane 摘要去重、双观察清除、内存推断。显式事项及 snooze/suppress 保持优先 |
| 工作台 → Companion → 宠物投影 | `internal/pet/live.go:31/96`；实际 decoder／Model.Update／poll／Companion.Publish 测试得到 WAIT?→FREE，授权／选择题各约 4s 含出现和清除，零 send-keys。原生 HWND 的可见显示与用户安装仍待 Windows，不能只凭模型投影声称现场窗口通过 |
| 其他会话／后台 | 旧版首现无采集。`internal/ui/form_background.go:34/86` 增加单 worker、每 poll 两 pane／两秒／16KiB；Manager 不落库，`internal/backend/form_observation.go:19` 只读完整 live-grid。UI 继续运行时，不受侧栏折叠／未打开 Tab 限制。切换或旧 Run 的迟到回执丢弃，不影响原输入焦点 |

后台没有使用 dump-state：固定 `src/server/mod.rs:3910` 会 drain clipboard_osc52／bell，不能作为无副作用的监视器。也不用会 attach／resize 的 OpenTerminal 或持久记录的 ReadRange。固定 `src/types.rs:459` 的 live_parser 与 `src/copy_mode.rs:2130` 正坐标路径只读真实 live grid；新增方法前后核对记录、pane、存活、几何，读 `-S 0 -E height-1` 并要求完整行数，缺行／超限／变化视为未知。这些源文件与公开 archive 完全匹配；本轮实际新增后台方法只有本地 subprocess contract，没有新的原生 Windows 执行。

完整行数还沿 CLI 路径核对：固定 `src/server/connection.rs:2420` 将正坐标请求交给 CapturePaneRange 并原样写 payload；`src/session.rs:2714/2731` 半关闭请求，以 EOF 完成并拒绝读超时，只移除 AUTH 前缀；`src/main.rs:2929` 原样 print，不裁掉末尾空行。该三文件也与公开 source ZIP 匹配，不能凭 fake helper 的换行行为推断真实后端。

## 回归与预算

| 行为 | 可复查结果 |
| --- | --- |
| 原真实授权漏报 | `TestRealCodexApprovalBecomesStableInferredItem` RED→GREEN，旧路径 items=0；[RED](2026-12-03-codex-form-reminders-evidence/red-real-approval.txt)／[GREEN](2026-12-03-codex-form-reminders-evidence/green-real-approval.txt) |
| 回答后清除 | 真实取消后 composer 的旧光标下方门禁产生第二条 RED；真实取消／First 回答帧现在都不再被判未知，pet replay 清除。原失效输出保留于 recognizer-tests.txt |
| 去重、普通输出、示例 | 100 次观察及选择变更保持同 ID；普通真实 idle／after／answered、静默、Working、问号、JSON 不生成阻塞；引用／围栏／Example、缩进、无选中、复制／历史／截断不生成新事项 |
| 真实帧到宠物 | `TestRecordedRealCodexFramesReachPetAndClearWithoutAnyAnswer` 两子例通过；是实际 Go 解码＋主循环／桥接的重放，不是原生 ConPTY。无 Agent 上报、零观察链输入 |
| 后台首现／清除 | `TestUnopenedBackgroundCodexFormIsObservedWithoutSwitchingOrInput` 约4s通过；首版把 sampler 放在自动 refresh 入队之后，被自身 pending 守卫拒绝，已修次序，保留失败日志。原 active conn／焦点未变 |
| 公平／旧回执 | 同时最多一个 worker、两个读取；五会话首槽轮转覆盖四 peer。输入与辅助 attach 优先；旧视图／Run、过期、重复完成不推进稳定性。真实帧 A→B→A 和旧代次通过 |
| 后端观察 | 五个只读 control 调用、精确 qualified pane、正坐标范围；超字节／行数、缺行、原 Run/pane 变化、尺寸变化、后端失败均拒绝。短回复原先误当完整页的 RED 和修复后 contract 日志均保留；nil Store 的 Manager 回归证明未调用记录路径 |
| 显式共存 | 全量旧 Inferred lifecycle／显式 pending/snooze/suppress 回归通过，未改变可信 attention CLI、scope 或数据库 |
| 本地完整检查 | `go test -count=1 ./...`、`go test -race -count=1 ./...`、vet、mod verify、Windows amd64 build、source limits、catalog generated 校验通过。交叉构建不是 Windows 执行；catalog 仍339条 designed/not_run |

同旧预算样本：160×50、1921 runs、每轮1000次，三轮 p50 **54.344/54.667/55.269µs**，p99 **308.775/202.976/171.066µs**，max **719.822/398.646/288.019µs**，每次 **320 分配**；保持既有10ms/512宽松回归门槛。初版普通行页脚归一化曾为418分配，缩小到可能页脚后恢复320。[budget.txt](2026-12-03-codex-form-reminders-evidence/budget.txt)是本机隔离算法观测，不是 Windows 用户反馈或工作集。32个 tracker inline总21,248 bytes；后台只回传两个摘要，瞬态文本≤16KiB，不留原文／历史。新增 psmux control 调用的实际 Windows CPU／短时子进程峰值与长稳仍待量测，不声称资源接受完成。

## 覆盖边界和后续实机最小证据

目前明确支持此次真实 Codex 的默认英文授权／编号选择形态及旧活动 pane inline 确认。窄屏裁掉页眉／页脚、改绑提示、无选项自由输入、长选项滚动／任意多选、其他语言或自定义 Agent 的不同外观仍不承诺。后台没有光标元数据，不推断 inline 输入边缘；视觉完全相同且未标引用的示例仍可能被推断，始终 WAIT?，没有可信审批权。

活动 pane 正在复制／滚动历史时保留原“未知”守卫，也不为同一当前连接重复采样；该目标在浏览期间新出现的底层表单要等退出浏览，或切为其他会话后获得新的 live-grid 观察。其他非活动 pane 的后台 capture 使用 live_parser，不把它的复制历史当检测页。此边界不能由已有“复制不误报”回归提升为“所有复制状态持续监测”。

静默只代表没有观测到新输出；无 pending 的 FREE 只代表没有到期提醒，不代表 Agent 空闲／完成；任务卡死无法由此证明。UI 退出／停止 poll 后不会持续监视，终端存活并不提供后台 Host。UI 运行但 Windows 最小化、宿主输出背压、隐藏宠物／托盘、多个 Terminal Tab 以及原生 WAIT? 的实体表现都仍待验。

现场最小核对项：ASD 版本与 exe SHA／source revision、Agent 版本、是否原 live Run、是否活动／复制历史／其他会话、工作台是否仍运行。只需确认表单属于已声明结构，不收集用户正文或答案。随后在隔离 Windows 检查原始 ConPTY→psmux cell／hide_cursor→当前／后台观察→pending→原生宠物，以及允许／拒绝／选择后清除；最后重跑资源预算。未知 Agent 的内部等待／无输出／卡死继续保持未知，不用计时猜审批。

关键决策见 [ADR-0093](../../adr/0093-observed-codex-selectors-and-background-forms.md)。本地成果保留在独立分支，既有命令启动分支仍为 48a508e；新功能不在已公开 Alpha 5 字节中。
