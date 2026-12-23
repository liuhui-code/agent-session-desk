# Feature Ledger

2026-12-23 FL-001／FL-002／FL-018：按 [ADR-0143](adr/0143-managed-acp-terminal.md)新增显式 macOS 托管 ACP 会话。Intel 预发行包通过真实 Codex 和 DeepSeek 的自动灰字、输入撤回及同窗格草稿提交验收。Claude 模型路径保留回环证据。Windows 本轮跳过。[版本与现场验收](testing/results/2026-12-23-acp-macos-release.md)。

2026-12-20 [Alpha 12 已公开](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.12)，产品固定 `b2772a39`。三个同源门禁及六件公开附件校验通过。[发布记录](testing/results/2026-12-20-alpha12-release.md)。

2026-12-20 FL-004／FL-015／FL-018：五次真实 Windows Terminal 会话删除后，观察到目标 PowerShell、专属 psmux 和控制台宿主退出，监听和活连接清空。共享工作台的线程／句柄短测基线及范围见[资源回收实测](testing/results/2026-12-20-session-deletion-resources.md)。

2026-12-20 FL-018／FL-015：热连接退出后独立保留已访问会话的同源只读末帧，覆盖后台断流、连接淘汰、管理模态及重试失败。健康热连接仍直接复用，重连首帧核验和终端进程保持原合同。[回归与验证](testing/results/2026-12-20-reconnect-screen-retention.md) · [Windows Terminal 实体重连对照](testing/results/2026-12-20-reconnect-desktop-ab.md)。

2026-12-20 FL-012／FL-016／FL-018：终端 Markdown 使用统一命中和解析，Ctrl 悬浮标记可打开文件，点击重新查询原会话目录。补齐行内文本、引号和括号，修复新受管 PowerShell 在 `cd` 后的相对路径。本地固定解析器及 Windows 10 原生 PowerShell 5.1／7 通过，已纳入当日 Windows demo。[复现与验证](testing/results/2026-12-20-markdown-terminal-links.md) · [交付记录](testing/results/2026-12-20-windows-demo.md)。

2026-12-20 FL-020／FL-018：增加华为 `codeagent` 编号提问面板的疑似提醒，修正宽高网格补白和同步流暂缺发现条目时的漏报。Windows 10 原生合成提问通过，已纳入当日 Windows demo。[复现与验证](testing/results/2026-12-20-codeagent-question-reminder.md) · [交付记录](testing/results/2026-12-20-windows-demo.md)。

2026-12-19 FL-002／FL-018：右侧终端鼠标选区不再显示输入光标，底行标明复制模式，返回实时页恢复真实输入位置。Windows 隔离原生回归通过，demo 已更新。[复现与验证](testing/results/2026-12-19-terminal-pointer-caret.md)。

2026-12-19 FL-001／FL-003：Profiles 编辑字段接入 Windows Ctrl+V 单行粘贴，迟到的剪贴板结果随字段或编辑器切换失效。Windows demo 已更新，37 个选定回归通过，桌面按键待手动确认。[实现与实际验证](testing/results/2026-12-19-profile-clipboard.md)。

2026-12-19 FL-003／FL-018 日常侧栏增强 WORKSPACE 的视觉层级，分组成员显示为子级，窄栏优先保住名称和待办。[侧栏与预览验证](testing/results/2026-12-19-workspace-group-hierarchy.md)。

2026-12-19 FL-003／FL-018／FL-020 按 [ADR-0137](adr/0137-workspace-quiet-mode-feedback.md)使用无常驻标题的工作区和一行模式反馈。会话切换底行稳定，待办仍可点按。[本地回归](testing/results/2026-12-19-workspace-mode-feedback.md)。

2026-12-19 [Alpha 11 已公开](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.11)，产品固定 `6cb205d7`。Windows Server 2025 同源门禁与六件公开附件核验通过。用户桌面及原六会话恢复超时仍待复查。[发布记录](testing/results/2026-12-19-alpha11-release.md)。

2026-12-19 FL-003／FL-018 按 [ADR-0136](adr/0136-workspace-compact-headers-and-divider.md)收紧 Sessions 到 Workspace 的距离，加强标题与分栏的视觉区分。堆叠保留当前第二会话与介入提示，缓存画面在同一行标题内标只读。[本地回归](testing/results/2026-12-19-workspace-hierarchy.md)。

2026-12-19 FL-003／FL-018 按 [ADR-0135](adr/0135-workspace-heading-bands.md)统一 Sessions 与终端标题带底色，分栏线与正文边界对齐。[回归与 Windows demo 记录](testing/results/2026-12-19-workspace-heading-bands.md)。

2026-12-18：[Alpha 10 已公开](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.10)，产物固定 `b6c538d8`。Windows Server 2025 同源原生、短资源、命令入口和便携迁移门禁通过，六件公开附件已逐字节核验。用户桌面、PowerShell 5.1 专项与六会话恢复超时待实机验证。[发布记录](testing/results/2026-12-18-alpha10-release.md)。

2026-12-18 FL-018／FL-020 按 [ADR-0133](adr/0133-forwarded-attention-events.md)在已验证的现有终端帧上观察配对事件，撤除定时 HTTP 待办 GET。可见画面仅提供推断，实际覆盖见[验证记录](testing/results/2026-12-18-forwarded-attention-events.md)。

2026-12-18 FL-003／FL-018／FL-020 按 [ADR-0134](adr/0134-workspace-bottom-notices.md)移动工作区临时提示与待办。保留底边空隙，消息变化不触发终端 resize。[布局与输入回归](testing/results/2026-12-18-workspace-bottom-notices.md)。

2026-12-18 FL-003／FL-004／FL-006／FL-018 按 [ADR-0132](adr/0132-session-discovery-timeout.md)在原期限内减少发现等待，冷启动区分正在查询、查询失败和已确认空列表，暂时未知保留经验证的原终端，重试和原生画面各自计时。[测试结果与现场边界](testing/results/2026-12-18-session-discovery-timeout.md)。

2026-12-18：FL-001／FL-002／FL-018 按 [ADR-0130](adr/0130-powershell-51-native-completion.md)适配 Windows PowerShell 5.1 的原生读行器与 Tab 降级。FL-003／FL-018 按 [ADR-0131](adr/0131-workspace-without-status-footer.md)移除工作区常驻底栏，切换时末行留给终端，快捷键在 Help。[实际验证与实机边界](testing/results/2026-12-18-ps51-quiet-workspace.md)。

2026-12-18：FL-003／FL-018 按 [ADR-0128 补记](adr/0128-graphite-workspace.md#2026-12-18-侧栏与焦点细化)更新石墨灰侧栏和焦点提示。[对照证据](testing/results/2026-12-18-workspace-focus.md)记录实际 View、窄窗、输入与分栏验证。

2026-12-17：FL-020 按 [ADR-0129](adr/0129-resident-pet-topmost.md)显式维护桌宠的非激活置顶；与用户点击后的工作台导航分离。[证据](testing/results/2026-12-17-resident-pet-topmost.md)分别记录本地参数回归、交叉构建与 Windows 实机待验。

2026-12-17：FL-003／FL-018 按 [ADR-0128](adr/0128-graphite-workspace.md)实现英文石墨灰工作台，保留原生输入与导航。实际 View 的宽窗、管理、堆叠与窄窗对照、测试及 Windows 实测边界见[报告](testing/results/2026-12-17-graphite-workspace.md)。

2026-12-17：FL-001／FL-002／FL-018 按 [ADR-0127](adr/0127-shell-reader-health-and-tab-fallback.md)核对读行器实际可用性后安装桥接，失败还原原读行器，支持菜单的旧模块保留 Tab 补全。真实 PowerShell PTY 历史样式、键和单次执行通过，Windows 新原生用例交叉构建，尚未更新 demo。见[验证记录](testing/results/2026-12-17-shell-completion-follow-up.md)。

2026-12-17 FL-001／FL-002／FL-018：用户指定 SSH 后真实 Windows 回归复现固定 PSReadLine 加载被拒绝：系统 PS5.1 为 Restricted；格式文件签名证书还在当前用户 Disallowed，PS7 RemoteSigned 对照同样失败。原生默认 shell 检查整体失败、三个开启路径仍回退 2.0.0。[实际证据](testing/results/2026-12-17-shell-reader-signature.md#windows-10-ssh-后续已复现交付被模块信任阻断)与 ADR-0126 保留，未更改策略／证书、未更新 demo，不将代码签名合同修正算作现场功能恢复。

2026-12-16 FL-001／FL-003／FL-018：按 [ADR-0123](adr/0123-single-file-profiles-config.md)复用原 terminal-profiles.toml／schema 1／位置为唯一编辑库，UI 与离线 path／check／import 共用路径及存储；原地升级不重写、迁移按 ID 去重保留字段与顺序、冲突／无效／未来版本整次拒绝，跨目录相对 cwd 拒绝重解释。新增[完整字段、Windows 转义与迁移说明](TERMINAL_PROFILES.md)、真实解析器样例和[实际迁移／读写回归](testing/results/2026-12-16-profiles-config.md)。P／首命令一次／不重放保持；Windows 仅交叉构建，新 CLI 未发布或部署 demo。

2026-12-16 FL-001／FL-003／FL-018：按 [ADR-0122](adr/0122-profiles-layout-and-feedback.md)修复 Profiles 搜索三行被按一行裁切、光标落入结果行；统一实际行／命中几何、成对字段滚动和固定操作区，长详情省略，校验聚焦／失败保留草稿、删除进度与成功反馈、主题输入同步。保留 P 原生边界、新 Tab、首命令一次与重连不重放。[同数据真实 View 对照及本地验证](testing/results/2026-12-16-profiles-layout.md)单列；Windows 仅交叉构建，实体字体／IME 未验证，未部署 demo 或发布。

2026-12-16：[Alpha 9 已公开](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.9)，产品／注释标签固定 bb3fa6c1，包含确认输入、读行器恢复、Anya RUN 动画及误加侧栏 + 撤除，P 保持。原生标签栏 + 改绑仍未交付，用户实机未验证；同源 CI、首轮等待超时与原源复验、附件核验及剩余资源／真实 CLI 边界见[发布报告](testing/results/2026-12-16-alpha9-release.md)。


2026-12-16 FL-001／FL-003／FL-018：用户澄清 + 是原生终端 Tab 栏已有按钮，按 [ADR-0121](adr/0121-native-host-plus-session-intent.md)撤除误加侧栏控件，保留内部 listOnly 合同和 P 行为。原生宿主点击尚未接入；磁盘清理后已补跑本地撤除／输入回归，修正遗漏的旧按钮断言；固定官方宿主无配置改绑入口，定制宿主交付方案与 Windows 连接阻塞见[实际报告](testing/results/2026-12-16-native-host-plus.md)，不能计为原生 + 需求完成。


2026-12-16 FL-015／FL-018／FL-020：按 [ADR-0120](adr/0120-anya-homework-animation.md)，Anya RUN 改为四帧伏案写作业；同状态观察不重置相位、WAIT 优先，猫和原空闲／提醒保持。当前 Anya 最多八张栅格，既有 timer 180ms，隐藏停；[实际预览与检查](testing/results/2026-12-15-anya-homework.md)区分生成素材、Go 渲染与 Windows 合成窗口，不提升真实 Agent 或完整资源接受。Windows demo 已更新 clean `aa0ee27d`，原 launcher／快捷方式核验通过，data 读写 0。
2026-12-15 FL-001／FL-002／FL-018：按 [ADR-0118](adr/0118-confirmation-enter-input-ownership.md)修复 Enter 确认在新建／打开成功后，显式 repeat 事件被转发到终端的归属缺口；普通 Enter 与终端内长按保持。[实际复现与验证](testing/results/2026-12-15-new-session-prompt-input.md)分别记录模型真实写入、PowerShell PTY 和 Windows 对照。用户现已确认 Alpha 8、+／n／N、无操作仍持续新增；此现场由 [ADR-0119](adr/0119-shell-reader-initialization-rollback.md) 独立复现并实现补全初始化失败回退；系统旧 reader 下不能遗留全局半安装函数，Windows 10 实体宿主仍待复验。[无输入追查](testing/results/2026-12-15-new-session-autonomous-prompt.md)记录默认 shell 与原生 Console 对照；修复尚未公开发布；Windows **v2 Status Test** demo 已更新 clean `680b5b1f`，原快捷方式解析通过，data 读写 0；Windows 10 模型／非交互回退通过，实体 shell／窗口仍另验。

2026-12-15：[Alpha 8 已公开](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.8)，产品／注释标签固定 a1741d4e，包含 d 持久删除、可配置 HTTP question 只读监听、十后台 v2 连接、PowerShell 补全、P 预置和侧栏 +。正式同源门禁、草稿及公开匿名六附件回下载均通过，[发布报告](testing/results/2026-12-15-alpha8-release.md)保留首次失败、跳过和观察缺口。HTTP 监听默认关闭，真实 CLI 联调及整体资源／桌面接受仍开放。

2026-12-15 FL-004／FL-018：按 [ADR-0116](adr/0116-management-d-session-deletion.md)将管理 d 改为持久删除 Session，独立 s 停止；[本地实际报告](testing/results/2026-12-15-management-d-deletion.md)验证 tombstone、视图／全部 Alt 撤销与零后台重连，历史 Alpha 7 未更新。

2026-12-15 FL-004／FL-018 现场澄清：Alpha 7 与 main 的管理 d 均为 Stop，Exited 视图按 ADR-0099 仍可 Alt 到达，但激活误走 live OpenTerminal。[同源双版本复现](testing/results/2026-12-15-d-stop-altj.md)均有明确 RED；与外部删除＋枚举失败缺口不同，产品未修改。

2026-12-15 FL-004／FL-018 删除导航只读诊断：旧成功回执／成功刷新回归仍通过；[新条件复现](testing/results/2026-12-15-deletion-alt-diagnosis.md)确认“外部删除已提交＋本窗口枚举失败”跳过持久撤销，旧 live 仍可被 Alt 选中，Manager 正确拒绝旧身份。普通／warm 均复现，建议解耦撤销查询；产品未修改，尚未认定现场唯一原因。

2026-12-15 FL-001／FL-003／FL-018：按 [ADR-0115](adr/0115-sidebar-add-session-button.md)新增侧栏 + 的 Session 表单入口与仅列表回执，当前活动 Run 保持，P 不变。[本轮回归](testing/results/2026-12-15-add-session-button.md)区分本地与 Windows 实机；源码未发布。

2026-12-15 FL-001／FL-003／FL-018：按 [ADR-0114](adr/0114-terminal-profiles.md)实现管理 P 的预置配置选择、新增／编辑／删除与新 Tab 启动，原终端输入不注入。[实际检查](testing/results/2026-12-15-terminal-profiles.md)区分本地模型／真实 Unix shell、Windows 编译与未执行门槛；未发布。

2026-12-14 FL-002／FL-015／FL-016／FL-018：[Alpha 7 已公开](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.7)，产品／注释标签固定 07a81c0b；同源 Verify、完整便携候选及命令专项全部成功，两个七场景资源流程正常清理，六附件草稿回下载匹配。[发布证据](testing/results/2026-12-14-alpha7-release.md)保留全部失败、编码对照、跳过和观察缺口；跨 runtime 升级须完整 ZIP，不提升整体接受。

2026-12-14 FL-015／FL-018：独立 Verify 的退出修复与完整资源复验已通过；发布 v2 专项保留受控 ReadLine 的 Unicode RED，新增同 Run 的 CP437／UTF-8 对照，normal／alternate 原文字断言不放宽。分发输入补齐固定 Go／Rust notices，完整许可审计仍开放；[实际发布记录](testing/results/2026-12-14-alpha7-release.md)区分每个源、失败与最终候选。

2026-12-14 FL-015／FL-018：Alpha 7 的 Windows 资源门禁因管理 q 非零退出而失败；RED 复现内部退出提前关闭宿主输出，按 ADR-0097 分开模型撤销与 Program.Run 返回后的输出关闭。保留错误与可靠复制结果，[实际失败及复验](testing/results/2026-12-14-alpha7-release.md)单列，较早未知退出不追认为通过。

2026-12-14 FL-002／FL-015／FL-016／FL-018：用户授权 main 合并／推送并发布 Alpha 7；默认 v2 与 ADR-0110／0111 纳入候选，沿 ADR-0072 核对配套 runtime／源码／许可与六附件。[发布记录](testing/results/2026-12-14-alpha7-release.md)单列门禁和公开状态，跨 runtime 仅程序更新仍拒绝，不提升整体 Windows／真实 Agent／资源接受。

2026-12-13 FL-002／FL-015／FL-018：按 [ADR-0111](adr/0111-native-selection-to-chat.md)接入选区右键 Add to chat，按原请求识别 native user_yank，引用后仅向原 Run Paste，不额外发送 Enter；取消／错目标／超界不重放。[本轮实际证据](testing/results/2026-12-13-selection-quote.md)区分模型、原生与完整体验／发布门槛。 最终本地 Go／race 各 3,081 含子项通过；Windows 第五轮 11 顶层／19 含子项通过，实际 Codex 保留草稿、显式 Enter 后才出现引用提交、宿主 OSC52=0；前四轮失败单列，实体宿主与整体接受不提升。 Demo 已交付干净源码 `68d2fbf4`，原快捷方式解析新程序、后台 runtime 精确身份 4/4 保持；后续文档不改产品字节。

2026-12-13 FL-015／FL-018：按 [ADR-0110](adr/0110-ten-inactive-screen-snapshots.md)将源码后台末帧数量上限从四份改为十份，当前画面另算；512 KiB 总计费、按身份取回、只读与单活动连接保持。[实际检查](testing/results/2026-12-13-ten-screen-cache.md)区分模型 RED→GREEN 与后续检查，不提升 Windows／资源／发布接受。 后续用户确认的 demo 更新已完成：源码 `95c53f89`，Windows 五项缓存模型通过，原入口解析新构建，后台 runtime 精确身份 4/4 保持；真实多 shell／桌面与完整接受仍另验。

2026-12-13 FL-018：光标显示按 [ADR-0109](adr/0109-view-owned-cursor-roles.md)改为当前帧＋视图角色，移除连接级滚轮位；补A-B-A／重连／排序／新Run／关闭重开不变量。源`2cd8e6dd`已更新原Windows demo；最终原生564／1,489通过、13跳过，后台4/4精确身份保留。[实际记录](testing/results/2026-12-13-cursor-lifecycle.md)分别列RED、一次夹具失败、复验、完整Go检查与交付，未宣布全平台／发布接受。

2026-12-13 FL-018：按 [ADR-0108](adr/0108-scrollback-input-cursor.md)区分滚轮历史浏览与原生复制操作，避免输入光标停在旧行；返回实时页投影本帧光标，选区／搜索／键盘导航保持。模型race各10次、完整Go/race各3051通过，Windows最终558/1483通过（13 skip），真实shell历史／显式复制／实时草稿通过；原demo已更新到clean a80dbcb8，4/4后台runtime身份保持，用户data读写0。完整证据见[报告](testing/results/2026-12-13-scroll-cursor.md)，不提升完整桌面／发布接受。

2026-12-13 FL-018：按 [ADR-0107](adr/0107-host-mouse-input-boundary.md)修复主终端鼠标报告尾部进入 shell 命令行：Windows 发布独占输入包、已识别 SGR 跨超时保留有界协议状态；普通相似文字／粘贴保持。固定依赖本地补丁、原测试与许可证保留；Windows native6 UI551/1472通过（13 skip）、原始依赖Windows RED对照；用户退出后原v2 Status Test demo已切到clean765c1341，3/3后台runtime身份保持、用户data读写0，原快捷方式与旧版本保留。实际原生范围／驱动失败／demo状态见[报告](testing/results/2026-12-13-mouse-input.md)，不提升完整桌面或发布接受。

2026-12-13 FL-001/003/012/018：按 [ADR-0106](adr/0106-new-terminal-first-command.md)，常规新建第二字段改为普通交互shell的首条命令，失败仍保留终端；目录／环境、原身份与不重放边界保持，配置／CLI不改。[实际报告](testing/results/2026-12-13-initial-command.md)记录Go/race各3039通过、最终Windows UI548/1469（12 skip）、五种真实shell首条命令及原身份／无重放通过；原v2 Status Test demo已切到clean329a7b3b，2/2后台runtime身份保持、data读写0，前两轮驱动绑定失败保留，不提升完整实体／真实Agent或整体接受。

2026-12-13 空闲圆点：[ADR-0104](adr/0104-quiet-terminal-neutral-marker.md)按用户纠正将健康静默的State0终端显示圆点，原始程序状态保持unknown；[实际记录](testing/results/2026-12-13-quiet-dot.md)记录d249768c模型、真实普通PowerShell和Windows UI543/1449通过（12条件跳过），完整Go3010/race3010及其余检查通过；用户关闭后原v2 Status Test入口已切到d249768c，2/2后台runtime身份保持，data读写0。缺失／过期／不完整仍问号，不授予Agent ready或自动投递权。

2026-12-13 原生状态链路：用户授权按 [ADR-0103](adr/0103-native-program-observation.md)接通真实输出活动、程序状态与会话提醒；[实际报告](testing/results/2026-12-13-program-observation.md)`afefe4c3`已贯通原生scalar→v2→UI，修复桌面发现的后台poll饥饿；Windows UI540/1446（12条件跳过）、真实PowerShell／Codex0.173.0及4点击／5截图／正常重开通过，新“Agent Session Desk v2 Status Test”完整包已交付，旧3个runtime身份及入口保持。系统ConPTY和前轮失败保留，无信号CLI保持unknown，长期资源与整体接受仍独立。

2026-12-13 用户纠正复制交互：[ADR-0102](adr/0102-native-selection-keeps-highlight.md) 删除自动复制／吞键策略，保留真实高亮并使用原生 no-clear yank；[新报告](testing/results/2026-12-13-selection-retain.md)记录最终 Windows UI 530/1436、原生3次及真实桌面45回执/5截图；demo 已切到 `f9b54dde`，复制后高亮保持，原3个后台runtime身份不变。完整接受仍开放。

2026-12-13 选择后输入（FL-002/012/016/018/019）：[ADR-0101](adr/0101-copy-notice-keeps-live-input-visible.md) 保留实时末行/光标，选区首次Ctrl+C仅复制，后续独立Ctrl+C恢复中断；[实际记录](testing/results/2026-12-13-copy-input.md) 中2a6b91f3原生三遍、实体运行中ping的复制/中断及真实Ctrl+V/Enter/继续输入通过，Windows UI531/1440（12 skip）。首轮测试异常恢复漏掉尾空白变体，原剪贴板未恢复且已告知；第二轮仅恢复该轮开始状态。用户关闭旧界面后，原demo入口已原子切换2a6b91f3，3/3后台runtime身份保持；前述受阻尝试与事故保留，不提升整体接受。

2026-12-13 Ctrl+C 严重问题（FL-002/011/016/018）：[ADR-0100](adr/0100-single-ctrl-c-and-readonly-input.md) 将 v2 正常 Ctrl+C 改为同 FIFO 单次 ETX，复制模式保留原取消；失败只读连续 Ctrl+C 不再退出管理器。[实际报告](testing/results/2026-12-13-ctrl-c.md)分开记录旧 Windows cooked 单键两信号 RED、未复现普通 shell、退出1和驱动失败；clean fed9fa6b 的Windows UI527/1433（11 skip）、显式原生3场景与真实cmd连续整流通过；PowerShell普通交互通过，前景守卫中止后按原身份补只读30次及q退出0，保留首轮failed。demo入口已原子更新、3/3后台身份保持；用户具体首次只读仍未完整复现，不提升整体接受。

2026-12-13 四项后续：FL-002/003/004/012/016/018 按 [ADR-0099](adr/0099-interactive-navigation-resize-and-host-zoom.md) 合并未发连续尺寸、快捷键跳过未知缺席旧视图、复用空出 tab 名及纯 Ctrl+wheel 私有宿主字号；[分项证据](testing/results/2026-12-13-ui-followup.md)区分真实删除通过与残留视图 RED。clean fdbf463a 的Windows普通UI 526/1430（10 skip）及实际拖动/字体/Delete/Alt/新tab_2流程通过，原demo已更新、后台3/3身份保持。人工伪HOME宿主重载失败与过早缓存就绪导致的驱动超时保留；不关闭旧失败或整体接受。

2026-12-13 Windows 布局修复：完整输出文件合同缺失导致真实 Console 模式未初始化；[RED→GREEN 记录](testing/results/2026-12-13-ui-terminal-file-contract.md)关联 FL-002/015/016/018。四个真实原生最终屏幕一致；实际三会话17个布局检查和原入口更新完成，后台两终端身份保持。第二次退出1，整条桌面流仍failed；1个无窗口测试宿主强制结束单列，前轮失败不抹除。

2026-12-13：按用户决定，[ADR-0098](adr/0098-default-v2-terminal-runtime.md) 将普通构建及固定 runtime 默认切为 v2，FL-002/005/015/016/017/018 的[实际结果](testing/results/2026-12-13-default-v2-windows-click.md) 单列；旧 8h 验收构建通过不归给新二进制，不提升整体或发布接受。本轮 Windows 后端 7/13、便携 CLI 1、补夹具后的 UI 520/1424（9 skip）通过；实际点击仅局部通过，保留残影、原生 Tab 配置与退出观察不足。

更新时间：2026-11-24。用途：持续记录用户能力的范围、实现状态与验收证据。

2026-11-26 执行安排：按用户要求，稳定性专项[登记后暂缓](testing/DEFERRED_STABILITY.md)，保留 STAB-001～005 与既有未通过／未测边界；各 FL 实现、接受与发布状态不因此提升。后续功能切片建议见路线图，尚未实施。

**已有首批 M0 源码迁入及 Linux／Windows 局部自动化证据；五项可控原生后端场景在指定 Windows Server 2025 runner 通过，尚无已验收/已发布功能。** 列表、预览、CLI 启动、终端适配与身份边界保持实现中，已有受控短资源实验，完整 Windows 交互、资源预算、长稳与验收未完成。设计资料、代码存在、交叉编译和实际执行分别记录，范围及历史失败见[源码迁入报告](testing/results/2026-11-21-m0-source-migration.md)和[Windows 执行报告](testing/results/2026-11-21-m0-native-windows.md)。

产品意图与需求原文见[产品计划](PRODUCT_PLAN.md)，阶段安排见[路线图](ROADMAP.md)，架构理由见下列 ADR，测试设计见[用例库](testing/README.md)与[覆盖表](testing/COVERAGE.md)。本台账负责回答“能力做到哪里、凭什么认定做到”，不重复替代这些文档。

## 1. 状态与记录规则

| 状态 | 使用条件 |
| --- | --- |
| 计划 | 范围已记录，尚无完整实现 |
| 实现中 | 已有对应代码变更，仍缺实现或验收 |
| 待验收 | 实现可运行，等待指定环境与场景验证 |
| 已验收 | 验收条件全部通过，并链接可复现证据及适用版本 |
| 后置 | 当前阶段不实施，保留重新评估条件 |
| 取消 | 明确撤销范围，保留原因及历史，不删除编号 |

“已验收”不自动意味着已发布；发布版本单独记录。Windows 能力必须有 Windows 实机结果，不能以 Linux 构建、浏览器交互稿或上游 README 代替。本文不使用缺乏证据的完成百分比。

每个条目的验收记录至少包含：产品提交或版本、适用操作系统和终端、依赖及 agent 版本、复现步骤、期望与实际结果、测试或录屏链接、未通过项。没有真实结果时明确填写“未提供”，不能用设计文档链接充当验收报告。

下列测试设计链接的“仅设计，未执行”指 339 项完整 catalog 场景的 `designed/not_run` 基线；独立实现测试的局部运行另行归档，不等同整条设计用例通过，也不自动提升功能状态。

## 2. 当前设计边界

- 主界面尽可能还原固定 Agent Deck 上游的布局、比例、交互、颜色、间距与状态样式；通过 design tokens 和可追溯源码迁移实现，必要差异逐项说明。现有 [v0.1 四屏设计](UI_DESIGN.md)保留为探索记录，用户已反馈过于杂乱，**不作为实现基线**。
- 首版以产品内 Tab 为主要会话入口，活动 Tab 直接操作终端，操作时保留 Tab 导航；列表／分组／搜索辅助组织。现有全屏 attach 可作显式辅助模式，不满足默认 Tab 体验。FL-018 从后置纳入首版；ADR-0016 已接入首个 psmux Tab UI，完整还原与验收仍开放。
- Windows 终端托管优先采用 psmux；其版本、实际命令能力和输入行为必须通过 M0 验证。UI、核心和终端后端保持可替换边界。
- 自定义 agent、普通交互 shell 和普通 CLI 均属于管理范围，共用 executable/args/cwd/env 启动与终端原生输入；不增加独立聊天框作为日常输入入口。专用协议与增强适配不构成基础接入门槛。
- 人工介入提醒按可信事件显示待批准、待回答或待检查；已查看不等于已解决。全屏 attach 中的通知不改写终端画面或输入，UI 退出后的持续监测必须有明确运行的消费者，见 FL-020。
- M0–M2 自有核心随 TUI 或管理命令运行，终端后台承担持续托管。消息落盘；没有自有消费者运行时，不承诺队列自动推进。M3 后台自动投递引入共享 Host，在 FL-009 中单独验收。
- Bubble Tea / Lip Gloss 的旧 v1 代码是上游来源快照和迁移参考；本项目新实现面向已核验的稳定 v2 系列。迁入后的行为与 Windows 回归属于 M0 门槛，精确版本及升级规则见 ADR-0005。

相关决定：

- [ADR-0001：架构与代码复用](adr/0001-architecture-and-reuse.md)
- [ADR-0002：终端后端与 attach 交互](adr/0002-terminal-backends-and-attach.md)
- [ADR-0003：有界资源与后台工作](adr/0003-bounded-resources-and-background-work.md)
- [ADR-0004：CLI agent 与会话通信](adr/0004-cli-agents-and-session-messaging.md)
- [ADR-0005：依赖生命周期与升级](adr/0005-dependency-lifecycle-and-upgrades.md)
- [ADR-0006：人工介入状态与分层提醒](adr/0006-human-attention-and-notifications.md)
- [ADR-0014：上游体验、Tab 与通用终端](adr/0014-upstream-ui-tabs-and-general-terminals.md)（部分替代旧界面约束）

**2026-11-22 范围变更：**下列 FL-001/002/003/004/012 的现有局部代码继续记为实现中，但 Tab 工作区、上游体验完整还原及普通 shell 工作流尚无通过证据。ADR-0014 文档更新时 FL-018 为计划；其后的 ADR-0015 后端切片使其进入实现中；ADR-0016 再接入活动 Tab、终端输入／光标和创建表单，仍不是完整验收。既有报告只证明当时被测列表／attach 路径；新要求详见 ADR-0014。

## 3. 能力总表

以下阶段是计划归属，不是已经达到的里程碑。M0 的 Windows 验证是发布阻断条件；后续阶段还需补齐各能力自己的验收。

| ID | 能力与用户价值 | 关联需求 | 计划阶段 | 当前状态 | 验收证据 / 发布版本 |
| --- | --- | --- | --- | --- | --- |
| FL-001 | 自定义 CLI 启动：接入 agent、普通 shell 与 CLI | FR-01 | M0 预验证、M1 | 实现中 | [M0 局部证据](testing/results/2026-11-21-m0-source-migration.md)、[Windows 执行记录](testing/results/2026-11-21-m0-native-windows.md)；[显式终端 bundle](testing/results/2026-11-23-terminal-bundle.md)；[持久组／创建移动](testing/results/2026-11-23-custom-groups.md)；[分组来源／实机](testing/results/2026-11-23-groups-desktop.md)；[长字段／光标复验](testing/results/2026-11-24-long-fields.md)；[目录选择／本地](testing/results/2026-11-24-directory-pickers.md)；[新建环境覆盖／本地](testing/results/2026-11-24-launch-environment.md) / 未发布 |
| FL-002 | 原生终端交互：在 Tab 中输入并操作原有 CLI | FR-02、FR-11 | M0、M1 | 实现中 | [M0 局部证据](testing/results/2026-11-21-m0-source-migration.md)、[Windows 执行记录](testing/results/2026-11-21-m0-native-windows.md)；[显式终端 bundle](testing/results/2026-11-23-terminal-bundle.md)；[底栏／输入归属](testing/results/2026-11-23-footer-input-parity.md) ；[比例持久化／本地](testing/results/2026-11-24-split-preferences.md) ；[可见页复制／本地](testing/results/2026-11-24-visible-copy.md)；[复制鼠标／本地](testing/results/2026-11-24-copy-pointer.md)；[直接拖选／本地](testing/results/2026-11-24-direct-drag.md)；[程序左键／本地](testing/results/2026-11-24-program-mouse.md)；[目录选择／本地](testing/results/2026-11-24-directory-pickers.md)；[程序三按钮／本地](testing/results/2026-11-24-program-mouse-buttons.md)；[新建环境覆盖／本地](testing/results/2026-11-24-launch-environment.md) / 未发布 |
| FL-003 | 上游体验还原与代码复用：保留布局比例、交互和配色 | FR-03、FR-11 | M0、M1、M2 | 实现中 | [M0 局部证据](testing/results/2026-11-21-m0-source-migration.md)、[短资源实验](testing/results/2026-11-21-m0-windows-resources.md)、[只读历史 UI](testing/results/2026-11-22-m1-history-ui.md)；[默认侧栏卡片](testing/results/2026-11-23-workspace-sidebar-cards.md)／[四种密度与偏好](testing/results/2026-11-23-sidebar-density-preferences.md)；[Tab 资源失败](testing/results/2026-11-23-tab-resources.md)／[显式宿主短复测](testing/results/2026-11-23-tab-resource-host.md)；[本地会话搜索](testing/results/2026-11-23-session-search.md) ；[持久显示名／重命名](testing/results/2026-11-23-session-rename.md)；[默认组导航／模型](testing/results/2026-11-23-sidebar-navigation.md)／[限定桌面及键位未决](testing/results/2026-11-23-sidebar-navigation-desktop.md)；[持久组／创建移动](testing/results/2026-11-23-custom-groups.md)；[分组来源／实机](testing/results/2026-11-23-groups-desktop.md)；[组重命名](testing/results/2026-11-23-group-rename.md)；[同级组排序](testing/results/2026-11-23-group-order.md)；[删除组／成员保留](testing/results/2026-11-23-group-removal.md)；[帮助还原／差异审计](testing/results/2026-11-23-help-parity.md)；[底栏／输入归属](testing/results/2026-11-23-footer-input-parity.md)；[主界面角色审计](testing/results/2026-11-23-main-screen-parity.md)；[长字段／光标复验](testing/results/2026-11-24-long-fields.md)；[持久会话排序](testing/results/2026-11-24-session-order.md) ；[比例持久化／本地](testing/results/2026-11-24-split-preferences.md) ；[长卡片／本地源码对照](testing/results/2026-11-24-long-cards.md) ；[可见页复制／本地](testing/results/2026-11-24-visible-copy.md)；[复制鼠标／本地](testing/results/2026-11-24-copy-pointer.md)；[直接拖选／本地](testing/results/2026-11-24-direct-drag.md)；[程序左键／本地](testing/results/2026-11-24-program-mouse.md)；[暗／亮主题／本地](testing/results/2026-11-24-themes.md)；[System／本地](testing/results/2026-11-24-system-theme.md)；[页脚模式／本地](testing/results/2026-11-24-footer-modes.md)；[显示色值／本地](testing/results/2026-11-24-source-colors.md)；[颜色能力／本地](testing/results/2026-11-24-color-profiles.md)；[目录选择／本地](testing/results/2026-11-24-directory-pickers.md)；[程序三按钮／本地](testing/results/2026-11-24-program-mouse-buttons.md)；[新建环境覆盖／本地](testing/results/2026-11-24-launch-environment.md) / 未发布 |
| FL-004 | Tab 多会话组织：查找、切换、停止和归档 | FR-03 | M2 | 实现中 | [M0 局部证据](testing/results/2026-11-21-m0-source-migration.md)、[Windows 执行记录](testing/results/2026-11-21-m0-native-windows.md)；[本地会话搜索](testing/results/2026-11-23-session-search.md) ；[持久显示名／重命名](testing/results/2026-11-23-session-rename.md)；[默认组导航／模型](testing/results/2026-11-23-sidebar-navigation.md)／[限定桌面及键位未决](testing/results/2026-11-23-sidebar-navigation-desktop.md)；[持久组／创建移动](testing/results/2026-11-23-custom-groups.md)；[分组来源／实机](testing/results/2026-11-23-groups-desktop.md)；[组重命名](testing/results/2026-11-23-group-rename.md)；[同级组排序](testing/results/2026-11-23-group-order.md)；[删除组／成员保留](testing/results/2026-11-23-group-removal.md)；[持久会话排序](testing/results/2026-11-24-session-order.md) ；[长卡片／本地源码对照](testing/results/2026-11-24-long-cards.md) / 未发布 |
| FL-005 | 稳定身份：重命名、排序后仍控制正确对象 | FR-04 | M1、M2 | 实现中 | [M0 局部证据](testing/results/2026-11-21-m0-source-migration.md)、[Windows 执行记录](testing/results/2026-11-21-m0-native-windows.md)；[显式终端 bundle](testing/results/2026-11-23-terminal-bundle.md)；[本地会话搜索](testing/results/2026-11-23-session-search.md) ；[持久显示名／重命名](testing/results/2026-11-23-session-rename.md)；[持久组／创建移动](testing/results/2026-11-23-custom-groups.md)；[分组来源／实机](testing/results/2026-11-23-groups-desktop.md)；[组重命名](testing/results/2026-11-23-group-rename.md)；[同级组排序](testing/results/2026-11-23-group-order.md)；[删除组／成员保留](testing/results/2026-11-23-group-removal.md)；[底栏／输入归属](testing/results/2026-11-23-footer-input-parity.md)；[持久会话排序](testing/results/2026-11-24-session-order.md) ；[长卡片／本地源码对照](testing/results/2026-11-24-long-cards.md) ；[可见页复制／本地](testing/results/2026-11-24-visible-copy.md)；[复制鼠标／本地](testing/results/2026-11-24-copy-pointer.md)；[直接拖选／本地](testing/results/2026-11-24-direct-drag.md)；[程序左键／本地](testing/results/2026-11-24-program-mouse.md)；[程序三按钮／本地](testing/results/2026-11-24-program-mouse-buttons.md)；[2026-11-27 稳定性复验／剩余门槛](testing/results/2026-11-27-stability.md) / 未发布 |
| FL-006 | 后台托管与重新连接：关闭界面后任务继续 | FR-05 | M2 | 实现中 | [M0 局部证据](testing/results/2026-11-21-m0-source-migration.md)、[Windows 执行记录](testing/results/2026-11-21-m0-native-windows.md)、[短资源实验](testing/results/2026-11-21-m0-windows-resources.md)；[Tab 资源失败](testing/results/2026-11-23-tab-resources.md)／[显式宿主短复测](testing/results/2026-11-23-tab-resource-host.md)；[显式终端 bundle](testing/results/2026-11-23-terminal-bundle.md)；[2026-11-27 稳定性复验／剩余门槛](testing/results/2026-11-27-stability.md) / 未发布 |
| FL-007 | 带来源的输出读取：交接内容可追溯 | FR-06 | M3 | 实现中 | [显式快照／来源行区间与消息副本](testing/results/2026-11-26-explicit-messaging.md)；完整输出流／游标及整体验收开放；[2026-11-27 稳定性复验／剩余门槛](testing/results/2026-11-27-stability.md) / 未发布 |
| FL-008 | 跨会话显式投递：把指令交给明确目标 | FR-07 | M3 | 实现中 | [后端 CLI 显式投递](testing/results/2026-11-26-headless-messaging.md)；未知不重放，agent 回执／多客户端仲裁开放；[2026-11-27 稳定性复验／剩余门槛](testing/results/2026-11-27-stability.md) / 未发布 |
| FL-009 | 按能力排队与自动投递：避免向未知状态盲目注入 | FR-08 | M3 | 计划 | 未提供 / 未发布 |
| FL-010 | Agent 控制 CLI：让有工具能力的 agent 主动协作 | FR-09 | M3 | 实现中 | [后端接口](AGENT_API.md)与[绑定请求／回复](testing/results/2026-11-26-structured-replies.md)；真实 agent 与完整工具能力待验；[2026-11-27 稳定性复验／剩余门槛](testing/results/2026-11-27-stability.md) / 未发布 |
| FL-011 | 历史与恢复边界：知道接回、重启与续聊的区别 | FR-10 | M1、M2 | 实现中 | [最小元数据证据](testing/results/2026-11-22-m1-metadata.md)、[只读历史 UI](testing/results/2026-11-22-m1-history-ui.md) ；[持久显示名／重命名](testing/results/2026-11-23-session-rename.md)；[持久组／创建移动](testing/results/2026-11-23-custom-groups.md)；[分组来源／实机](testing/results/2026-11-23-groups-desktop.md)；[组重命名](testing/results/2026-11-23-group-rename.md)；[同级组排序](testing/results/2026-11-23-group-order.md)；[删除组／成员保留](testing/results/2026-11-23-group-removal.md)；[持久会话排序](testing/results/2026-11-24-session-order.md)；[2026-11-27 稳定性复验／剩余门槛](testing/results/2026-11-27-stability.md) / 未发布 |
| FL-012 | 焦点与草稿：输入不串用，切换不丢失管理器草稿 | FR-11 | M1、M2 | 实现中 | [M0 局部证据](testing/results/2026-11-21-m0-source-migration.md)；[显式终端 bundle](testing/results/2026-11-23-terminal-bundle.md)；[本地会话搜索](testing/results/2026-11-23-session-search.md) ；[持久显示名／重命名](testing/results/2026-11-23-session-rename.md)；[默认组导航／模型](testing/results/2026-11-23-sidebar-navigation.md)／[限定桌面及键位未决](testing/results/2026-11-23-sidebar-navigation-desktop.md)；[持久组／创建移动](testing/results/2026-11-23-custom-groups.md)；[分组来源／实机](testing/results/2026-11-23-groups-desktop.md)；[组重命名](testing/results/2026-11-23-group-rename.md)；[同级组排序](testing/results/2026-11-23-group-order.md)；[删除组／成员保留](testing/results/2026-11-23-group-removal.md)；[帮助还原／差异审计](testing/results/2026-11-23-help-parity.md)；[底栏／输入归属](testing/results/2026-11-23-footer-input-parity.md)；[主界面角色审计](testing/results/2026-11-23-main-screen-parity.md)；[长字段／光标复验](testing/results/2026-11-24-long-fields.md)；[持久会话排序](testing/results/2026-11-24-session-order.md) ；[比例持久化／本地](testing/results/2026-11-24-split-preferences.md) ；[长卡片／本地源码对照](testing/results/2026-11-24-long-cards.md) ；[可见页复制／本地](testing/results/2026-11-24-visible-copy.md)；[复制鼠标／本地](testing/results/2026-11-24-copy-pointer.md)；[直接拖选／本地](testing/results/2026-11-24-direct-drag.md)；[程序左键／本地](testing/results/2026-11-24-program-mouse.md)；[暗／亮主题／本地](testing/results/2026-11-24-themes.md)；[System／本地](testing/results/2026-11-24-system-theme.md)；[页脚模式／本地](testing/results/2026-11-24-footer-modes.md)；[显示色值／本地](testing/results/2026-11-24-source-colors.md)；[颜色能力／本地](testing/results/2026-11-24-color-profiles.md)；[目录选择／本地](testing/results/2026-11-24-directory-pickers.md)；[程序三按钮／本地](testing/results/2026-11-24-program-mouse-buttons.md)；[新建环境覆盖／本地](testing/results/2026-11-24-launch-environment.md)；[2026-11-27 稳定性复验／剩余门槛](testing/results/2026-11-27-stability.md) / 未发布 |
| FL-013 | 异常、重试和运行变化：保留不确定性并避免误投 | FR-12 | M1 至 M3 | 实现中 | [M0 局部证据](testing/results/2026-11-21-m0-source-migration.md)、[Windows 执行记录](testing/results/2026-11-21-m0-native-windows.md) ；[持久显示名／重命名](testing/results/2026-11-23-session-rename.md)；[持久组／创建移动](testing/results/2026-11-23-custom-groups.md)；[分组来源／实机](testing/results/2026-11-23-groups-desktop.md)；[组重命名](testing/results/2026-11-23-group-rename.md)；[同级组排序](testing/results/2026-11-23-group-order.md)；[删除组／成员保留](testing/results/2026-11-23-group-removal.md)；[持久会话排序](testing/results/2026-11-24-session-order.md) ；[比例持久化／本地](testing/results/2026-11-24-split-preferences.md) ；[可见页复制／本地](testing/results/2026-11-24-visible-copy.md)；[复制鼠标／本地](testing/results/2026-11-24-copy-pointer.md)；[直接拖选／本地](testing/results/2026-11-24-direct-drag.md)；[程序左键／本地](testing/results/2026-11-24-program-mouse.md)；[暗／亮主题／本地](testing/results/2026-11-24-themes.md)；[System／本地](testing/results/2026-11-24-system-theme.md)；[页脚模式／本地](testing/results/2026-11-24-footer-modes.md)；[目录选择／本地](testing/results/2026-11-24-directory-pickers.md)；[程序三按钮／本地](testing/results/2026-11-24-program-mouse-buttons.md)；[新建环境覆盖／本地](testing/results/2026-11-24-launch-environment.md) / 未发布 |
| FL-014 | 请求与回复关联：按消息查询合作结果 | FR-13 | M3 | 实现中 | [原 Run 绑定／单份关联回复](testing/results/2026-11-26-structured-replies.md)；真实 agent、进度与完整接受开放 / 未发布 |
| FL-015 | 有界资源：多会话和持续输出下内存可控 | 产品质量标准 | M0 基线、M1 至 M4 | 实现中 | [M0 局部证据](testing/results/2026-11-21-m0-source-migration.md)、[短资源实验](testing/results/2026-11-21-m0-windows-resources.md)；[Tab 资源失败](testing/results/2026-11-23-tab-resources.md)／[显式宿主短复测](testing/results/2026-11-23-tab-resource-host.md)；[显式终端 bundle](testing/results/2026-11-23-terminal-bundle.md)；[主界面鼠标声明与未测成本](testing/results/2026-11-23-main-screen-parity.md)；[目录选择／本地](testing/results/2026-11-24-directory-pickers.md)；[程序三按钮／本地](testing/results/2026-11-24-program-mouse-buttons.md)；[2026-11-27 稳定性复验／8 小时与剩余门槛](testing/results/2026-11-27-stability.md) / 未发布 |
| FL-016 | Windows 兼容门槛：核心流程原生运行 | FR-01、FR-02、FR-05、FR-07、FR-11 | M0、M4 | 实现中 | [M0 局部证据](testing/results/2026-11-21-m0-source-migration.md)、[Windows 执行记录](testing/results/2026-11-21-m0-native-windows.md)、[短资源实验](testing/results/2026-11-21-m0-windows-resources.md)；[Tab 资源失败](testing/results/2026-11-23-tab-resources.md)／[显式宿主短复测](testing/results/2026-11-23-tab-resource-host.md)；[显式终端 bundle](testing/results/2026-11-23-terminal-bundle.md)；[底栏／输入归属](testing/results/2026-11-23-footer-input-parity.md)；[主界面角色审计](testing/results/2026-11-23-main-screen-parity.md)；[长字段／光标复验](testing/results/2026-11-24-long-fields.md)；[持久会话排序](testing/results/2026-11-24-session-order.md) ；[长卡片／本地源码对照](testing/results/2026-11-24-long-cards.md) ；[可见页复制／本地](testing/results/2026-11-24-visible-copy.md)；[复制鼠标／本地](testing/results/2026-11-24-copy-pointer.md)；[直接拖选／本地](testing/results/2026-11-24-direct-drag.md)；[程序左键／本地](testing/results/2026-11-24-program-mouse.md)；[暗／亮主题／本地](testing/results/2026-11-24-themes.md)；[System／本地](testing/results/2026-11-24-system-theme.md)；[页脚模式／本地](testing/results/2026-11-24-footer-modes.md)；[显示色值／本地](testing/results/2026-11-24-source-colors.md)；[颜色能力／本地](testing/results/2026-11-24-color-profiles.md)；[目录选择／本地](testing/results/2026-11-24-directory-pickers.md)；[程序三按钮／本地](testing/results/2026-11-24-program-mouse-buttons.md)；[新建环境覆盖／本地](testing/results/2026-11-24-launch-environment.md) / 未发布 |
| FL-017 | 可安装预览版：用户可独立完成完整流程 | 全部首版需求 | M4 | 计划 | 未提供 / 未发布 |
| FL-018 | Tab 内完整终端：操作 agent 与普通命令行时保留 Tab 导航 | FR-02、FR-11 | M1 单 Tab、M2 多 Tab（首版） | 实现中 | [终端传输局部证据](testing/results/2026-11-22-native-terminal-transport.md)；[Tab UI 局部证据](testing/results/2026-11-23-tab-workspaces.md)，仍待完整验收；[Tab 资源失败](testing/results/2026-11-23-tab-resources.md)／[显式宿主短复测](testing/results/2026-11-23-tab-resource-host.md)；[显式终端 bundle](testing/results/2026-11-23-terminal-bundle.md)；[本地会话搜索](testing/results/2026-11-23-session-search.md) ；[持久显示名／重命名](testing/results/2026-11-23-session-rename.md)；[默认组导航／模型](testing/results/2026-11-23-sidebar-navigation.md)／[限定桌面及键位未决](testing/results/2026-11-23-sidebar-navigation-desktop.md)；[持久组／创建移动](testing/results/2026-11-23-custom-groups.md)；[分组来源／实机](testing/results/2026-11-23-groups-desktop.md)；[组重命名](testing/results/2026-11-23-group-rename.md)；[同级组排序](testing/results/2026-11-23-group-order.md)；[删除组／成员保留](testing/results/2026-11-23-group-removal.md)；[帮助还原／差异审计](testing/results/2026-11-23-help-parity.md)；[底栏／输入归属](testing/results/2026-11-23-footer-input-parity.md)；[主界面角色审计](testing/results/2026-11-23-main-screen-parity.md)；[长字段／光标复验](testing/results/2026-11-24-long-fields.md)；[持久会话排序](testing/results/2026-11-24-session-order.md) ；[比例持久化／本地](testing/results/2026-11-24-split-preferences.md) ；[长卡片／本地源码对照](testing/results/2026-11-24-long-cards.md) ；[可见页复制／本地](testing/results/2026-11-24-visible-copy.md)；[复制鼠标／本地](testing/results/2026-11-24-copy-pointer.md)；[直接拖选／本地](testing/results/2026-11-24-direct-drag.md)；[程序左键／本地](testing/results/2026-11-24-program-mouse.md)；[暗／亮主题／本地](testing/results/2026-11-24-themes.md)；[System／本地](testing/results/2026-11-24-system-theme.md)；[页脚模式／本地](testing/results/2026-11-24-footer-modes.md)；[显示色值／本地](testing/results/2026-11-24-source-colors.md)；[颜色能力／本地](testing/results/2026-11-24-color-profiles.md)；[目录选择／本地](testing/results/2026-11-24-directory-pickers.md)；[程序三按钮／本地](testing/results/2026-11-24-program-mouse-buttons.md)；[新建环境覆盖／本地](testing/results/2026-11-24-launch-environment.md)；[2026-11-27 稳定性复验／剩余门槛](testing/results/2026-11-27-stability.md) / 未发布 |
| FL-019 | 依赖与复用可追溯：持续获得可维护的实现基线 | 架构与发布质量 | M0 至 M4 | 实现中 | [M0 局部证据](testing/results/2026-11-21-m0-source-migration.md)、[Windows 执行记录](testing/results/2026-11-21-m0-native-windows.md)；[显式终端 bundle](testing/results/2026-11-23-terminal-bundle.md)；[本地会话搜索](testing/results/2026-11-23-session-search.md) ；[持久显示名／重命名](testing/results/2026-11-23-session-rename.md)；[默认组导航／模型](testing/results/2026-11-23-sidebar-navigation.md)／[限定桌面及键位未决](testing/results/2026-11-23-sidebar-navigation-desktop.md)；[持久组／创建移动](testing/results/2026-11-23-custom-groups.md)；[分组来源／实机](testing/results/2026-11-23-groups-desktop.md)；[组重命名](testing/results/2026-11-23-group-rename.md)；[同级组排序](testing/results/2026-11-23-group-order.md)；[删除组／成员保留](testing/results/2026-11-23-group-removal.md)；[帮助还原／差异审计](testing/results/2026-11-23-help-parity.md)；[底栏／输入归属](testing/results/2026-11-23-footer-input-parity.md)；[主界面角色审计](testing/results/2026-11-23-main-screen-parity.md)；[长字段／光标复验](testing/results/2026-11-24-long-fields.md)；[持久会话排序](testing/results/2026-11-24-session-order.md) ；[比例持久化／本地](testing/results/2026-11-24-split-preferences.md) ；[长卡片／本地源码对照](testing/results/2026-11-24-long-cards.md) ；[可见页复制／本地](testing/results/2026-11-24-visible-copy.md)；[复制鼠标／本地](testing/results/2026-11-24-copy-pointer.md)；[直接拖选／本地](testing/results/2026-11-24-direct-drag.md)；[程序左键／本地](testing/results/2026-11-24-program-mouse.md)；[暗／亮主题／本地](testing/results/2026-11-24-themes.md)；[System／本地](testing/results/2026-11-24-system-theme.md)；[页脚模式／本地](testing/results/2026-11-24-footer-modes.md)；[显示色值／本地](testing/results/2026-11-24-source-colors.md)；[颜色能力／本地](testing/results/2026-11-24-color-profiles.md)；[目录选择／本地](testing/results/2026-11-24-directory-pickers.md)；[程序三按钮／本地](testing/results/2026-11-24-program-mouse-buttons.md)；[新建环境覆盖／本地](testing/results/2026-11-24-launch-environment.md) / 未发布 |
| FL-020 | 人工介入提醒：及时发现并定位待批准、待回答与待检查事项 | FR-14；关联 FR-04、FR-08、FR-11、FR-12 | M2 界面与 attach、M3 后台、M4 发布复验 | 局部已发布，待完整验收 | [Alpha 8 发布](testing/results/2026-12-15-alpha8-release.md)；[HTTP 模拟切片](testing/results/2026-12-15-http-question-attention.md)，真实 CLI 联调待验 |

2026-11-23 持久分组：FL-001/003/004/005/011/012/013/018/019 增加 [ADR-0023](adr/0023-persistent-groups-and-membership.md) 的稳定组树、成员版本 CAS、SQLite v4、g／M、组内新建目录和 ui.toml v3。移动不重启或写终端，空组／当前逻辑归属可重开恢复，旧迁移与快照保留原 Run 证据。实际本机／Windows 模型和桌面范围见[报告](testing/results/2026-11-23-custom-groups.md)；组重命名／删除／重排、来源画面对照、真实 agent 与完整接受仍开放，各项保持实现中／未发布，339 项设计基线不提升。

2026-11-23 分组桌面：上述 FL 增加固定来源 15 对弹窗帧、v2 中文占位 NUL 修复、131 顶层／305 含子测试原生 UI，以及三 shell 174 回执／18 完整 capture／8 元数据和 8 偏好快照。组内实际 cwd、原 Run／PID／草稿、120／63／49 列、备份／重开和六原进程清理按[报告](testing/results/2026-11-23-groups-desktop.md)分别记账；预检编码和第95回执观察器作用域失败均保留。组重命名／删除／重排、完整视觉／物理键／IME、真实 agent、资源和发布仍开放，状态不提升。

## 4. 范围与验收条件

2026-11-23 主界面角色：FL-003/012/016/018/019 增加[27 组来源卡片、四种分隔符与 72 个产品状态帧](testing/results/2026-11-23-main-screen-parity.md)。嵌套缩进纳入整行高亮，108 个原背景缺口修复为 0；终端蓝色与悬停／拖动粗线经 tokens，悬停不改选择、输入或比例。全仓检查及 Windows UI 173 顶层／365 含子测试通过，但桌面驱动先在剪贴板备份处失败、无剪贴板替代驱动再被前台保护拒绝，零已执行 UI 动作，无桌面通过声明。首次驱动缺少剪贴板还原证据，后轮零剪贴板 API 不能回填该缺口。整体同尺寸视觉接受、真实鼠标／缩放和其他原有门槛保持开放，状态继续实现中／未发布。

同轮声明修正：最终工作区 View 从 CellMotion 改为 AllMotion，解决模型直接注入可通过、真实无按钮悬停却未被请求的入口缺口；新增声明级 RED→GREEN，完整 Go 检查与最终原生 UI 173／365 重新执行。最终三文件差异、两套哈希独立记录，旧桌面尝试不能归到最终二进制。FL-015 保留 AllMotion 移动时开销未测及既有资源门槛，不把旧资源结果升级为此构建的结论。

用户解锁后的后轮桌面：正式 f743 构建完成 269 回执、16 原生 capture、嵌套选择／活动、原生鼠标悬停／按住／移出、120／160／63／49 列及 12 行、重开和原 PID 显式提交。三张核看 PNG 公开；早期 SetCursorPos 探针不能交付无按钮移动，经 mouse-only 诊断和 SendInput 对照修正控制器后恢复正式构建。保留焦点／页脚／启动标记观察器失败、控制器期限及安全续接，未重放已接受变更。脚本外正文已删除，不作完全受控输入或无干扰声明；首次剪贴板未知不回填。七个登记原进程结束，产品强制结束 0，设置恢复。完整视觉、真实 agent、其他键鼠和资源仍开放，FL 状态不提升。

2026-11-23 底栏／帮助粘贴：FL-002/003/005/012/016/018/019 增加[固定来源、模型及 Windows 证据](testing/results/2026-11-23-footer-input-parity.md)。实际默认 full、蓝色键块／说明层级、紫色上下文、黄色终端模式／真实目标和右侧退出锚点已接入 tokens；短／全帮助十种粘贴均整段消费并关闭，不解释载荷。完整流程为 193 回执、12 个完整原生 capture、17 PNG；最后 49 列身份尾缀修复只有两个 Go 文件变化，最终 UI 原生 171／355 和独立 52 回执、9 capture、5 PNG 分别记账。两轮均保留原 Session/Run/PID/草稿并各清理五个原进程；第一轮两次明确折叠会保存偏好，不能笼统宣称全程零写入。保留观察器失败／安全续接及精确 RGB 序列化差异，339 项 designed/not_run 基线不提升。完整主界面／其他输入／真实 agent、资源、用户视觉接受和发布仍开放，各项继续实现中／未发布。

### FL-001：自定义 CLI 启动

测试设计：[FL-001 用例与映射](testing/COVERAGE.md#fl-001)；目录保留 designed/not_run 基线，局部执行见下方实际证据。

- **范围与边界：**名称、可执行入口、参数、cwd、env 和显式 shell 模式；内部保留明确参数边界。品牌列表、模型账号或 ACP 注册不是创建前置条件。用户自定义 agent、普通交互 shell 与 CLI 均通过通用启动入口拉起，使用终端自身输入区；普通 shell 不需要 agent 协议。真实 agent 是运行验收样本，不新增逐品牌接入开发阶段。可执行文件、脚本、命令别名的支持范围以实测结果声明。
- **验收：**至少一个可控测试 CLI、一个普通交互 shell 和一个真实目标 agent 通过配置启动；普通 shell 连续执行命令、返回提示符后再次输入仍属同一 Run；含空格路径、中文路径、引号、工作目录与环境变量按约定生效；命令或目录无效时显示可定位错误。
- **依据：**[FR-01](PRODUCT_PLAN.md)、[ADR-0004](adr/0004-cli-agents-and-session-messaging.md)、[ADR-0014](adr/0014-upstream-ui-tabs-and-general-terminals.md)。
- **实现与验收证据：**[启动模型与参数解析](../internal/session/launch.go)、[CLI 入口](../internal/cli/cli.go)和可控 fixture 已实现；直接 executable/argv/cwd/env 保持分开，已知后端改写形式明确拒绝。指定 Windows runner 已独立记录 fixture 实际收到的空格／中文路径、选定 argv、cwd 与环境覆盖。显式只读 TOML 命名模板与 CLI 覆盖已实现，见 [ADR-0007](adr/0007-explicit-launch-configuration.md) 和 [2026-11-22 实际证据](testing/results/2026-11-22-m1-config-tokens.md)。新建表单、配置保存／迁移、更多参数／脚本组合和真实 agent 验收仍待做。见[源码局部证据](testing/results/2026-11-21-m0-source-migration.md)与[Windows 样本及结果](testing/results/2026-11-21-m0-native-windows.md)。

- **M1 元数据恢复进展（2026-11-22）：**离线检查、全部作用域快照和非覆盖恢复已实现；校验后发布，保留原身份／时间，不从恢复记录启动进程。真实 SQLite 写事务强杀、v1 只读检查与原生 Windows 合同见 [ADR-0012](adr/0012-metadata-checkpoint-recovery.md) 和[执行报告](testing/results/2026-11-22-m1-metadata-recovery.md)。本轮使用自定义命令／目录的受控 CLI；实际 agent 当前不可用，物理断电及完整阶段验收仍待做。

- **M1 输出记录进展（2026-11-22）：**record 显式保存重验目标的屏幕快照，output 按原 Run 离线读回；每作用域／Run 2 份、同库 32 份，正文 64 KiB／文件 512 KiB 为工程硬边界，不是性能预算。固定 complete=false，不冒充完整流或对话；并发轮转、未知文件／NTFS junction 拒绝和停止后读取见 [ADR-0013](adr/0013-bounded-screen-output-records.md) 与[实际报告](testing/results/2026-11-22-m1-output-records.md)。连续日志、完整磁盘故障与实际 agent 兼容仍待做。

### FL-002：原生终端交互（保留 attach 辅助路径）

ADR-0026 局部进展：[显式停止原 Run](testing/results/2026-11-24-session-stop.md)；默认取消、原目标复核、保留历史，实际平台范围另记。

测试设计：[FL-002 用例与映射](testing/COVERAGE.md#fl-002)；当前仅设计，未执行。

- **范围与边界：**活动 Tab 内完整操作 agent、普通 shell 和 CLI，保留 Tab 导航，输入交给目标程序自身的行编辑／提示符；全屏 attach 仅作为显式辅助路径。被动预览不持续改写正在使用的终端尺寸。实现方案与 Windows 合同按 ADR-0014 验证。
- **验收：**Windows 实机验证中文输入、Unicode、颜色、光标、窗口缩放、多行粘贴、滚动、Ctrl+C 和交互式 TUI；正常分离及异常退出后恢复管理器终端状态，按键不发错对象。
- **依据：**[FR-02 / FR-11](PRODUCT_PLAN.md)、[ADR-0002](adr/0002-terminal-backends-and-attach.md)、[ADR-0014](adr/0014-upstream-ui-tabs-and-general-terminals.md)。
- **实现与验收证据：**[后端](../internal/backend/backend.go)与 [v2 UI 模型](../internal/ui/model.go)已实现只读快照、原始 pane 核对、全屏 ExecProcess 交接及返回路径；退出 pane 只读查看。指定 Windows runner 已检查被动预览前后尺寸一致、Attach 命令准备及对退出、缺失或非活动原 pane 的拒绝；未执行交互式 attach 客户端。真实 attach/detach、IME、用户输入交接、主动 resize 与终端恢复仍未验收。见[源码局部证据](testing/results/2026-11-21-m0-source-migration.md)与[Windows 执行记录](testing/results/2026-11-21-m0-native-windows.md)。

- **M1 输出记录进展（2026-11-22）：**record 显式保存重验目标的屏幕快照，output 按原 Run 离线读回；每作用域／Run 2 份、同库 32 份，正文 64 KiB／文件 512 KiB 为工程硬边界，不是性能预算。固定 complete=false，不冒充完整流或对话；并发轮转、未知文件／NTFS junction 拒绝和停止后读取见 [ADR-0013](adr/0013-bounded-screen-output-records.md) 与[实际报告](testing/results/2026-11-22-m1-output-records.md)。连续日志、完整磁盘故障与实际 agent 兼容仍待做。

- **原生选择／搜索进展（2026-11-23）：**管理 v 经原 pane 进入后端复制模式，显示原生选区／命中／复制光标及 UTF-8 提示光标；有界剪贴板事件独立于屏幕合并，跨 Tab 串行发往外层终端。"已发送"不推定系统已保存；无额外历史、查询或消息状态。见 [复制／搜索报告](testing/results/2026-11-23-native-copy-search.md) 与 [ADR-0018](adr/0018-native-copy-search-and-host-clipboard.md)，仍实现中／未发布。

- **历史缩高阻断与候选（2026-11-23）：**官方 psmux 3.4.0 首次缩高会丢原生历史，直接后端和 parser 均已复现；冻结页连续不证明实时历史完整。独立补丁候选五轮／20 次实时 capture 及七个原生后端顶层／13 个含子测试通过，仍未纳入产品／安装依赖。失败、来源、最终清理和适用范围见[报告](testing/results/2026-11-23-resize-history.md)；本能力保持实现中／未发布，默认依赖的完整历史门槛未通过。

### FL-003：上游体验还原与代码复用

测试设计：[FL-003 用例与映射](testing/COVERAGE.md#fl-003)；目录保留 designed/not_run 基线，局部执行见下方实际证据。

- **范围与边界：**尽可能还原固定 Agent Deck 的布局结构、区域比例、颜色、间距、边框、选中／焦点、弹窗及键鼠交互，以 Tab 为主导航。新建、通信和设置按需进入。必要的平台与产品适配逐项说明；所有样式经 design tokens 管理，实际源码来源仍由复用清单记账。
- **验收：**列明来源文件、固定提交和实际保留/适配范围；完成 v1 来源代码向稳定 v2 依赖的必要适配；在相同尺寸、字体、主题与合成数据下对照固定上游与真实 Windows 构建，记录布局比例、配色、交互和必要差异；验证宽字符、布局缩放、焦点与快捷键，界面由用户评审。不能把复制目录、静态图或编译通过视为完成。
- **依据：**[FR-03 / FR-11](PRODUCT_PLAN.md)、[ADR-0001](adr/0001-architecture-and-reuse.md)、[ADR-0005](adr/0005-dependency-lifecycle-and-upgrades.md)、[ADR-0014](adr/0014-upstream-ui-tabs-and-general-terminals.md)。
- **实现与验收证据：**[Agent Deck 派生文件与来源](REUSE_MANIFEST.md)已迁入 Charm v2；包含响应式列表/预览、短提示、keycap 宽度修复及局部回归。当前颜色、间距、尺寸、断点、样式标记统一通过 [设计 tokens](../internal/ui/design_tokens.go) 管理，见 [ADR-0008](adr/0008-ui-design-tokens.md) 与[局部渲染回归](testing/results/2026-11-22-m1-config-tokens.md)。首个 [Tab 创建表单](testing/results/2026-11-23-tab-workspaces.md)已有名称、executable、cwd 和 JSON args；env 编辑、TOML 保存、运行时主题切换与完整 Windows 视觉对照仍待做。[早期验证范围](testing/results/2026-11-21-m0-source-migration.md)不代替当前 Tab 验收。

- **TUI 历史局部进展（2026-11-22）：**h 按需读取最近 100 条，Enter 只读详情，独立选择与刷新按 Run ID 保留；关闭取消、迟到结果丢弃、错误及窄窗口边界有回归。历史不 attach、不重启、不推定当前状态；详见 [ADR-0011](adr/0011-read-only-tui-history.md) 和[实际报告](testing/results/2026-11-22-m1-history-ui.md)。完整历史、归档／恢复和发布仍待做。

- **默认侧栏还原（2026-11-23）：**固定上游的 compact 默认值对应两行卡片，28 列以下退到单行；标题、观察到的终端状态／程序文件名分层，活动 Run 与管理选择分开标记，选中／活动使用 surface 背景。渲染、滚动窗口和鼠标按同一行高计算，元信息行选择所属 Session，不切换或提交输入。实际源码与本轮结果见[报告](testing/results/2026-11-23-workspace-sidebar-cards.md)。四种密度设置与独立偏好随后由 [ADR-0017](adr/0017-sidebar-density-preferences.md) 接入，见[后续报告](testing/results/2026-11-23-sidebar-density-preferences.md)；完整同尺寸上游对照及用户视觉接受仍未完成，不提升发布状态。


- **实际画面对照跟进（2026-11-23）：**固定上游实际帧与 Windows 前后产品对照，修正框／页脚行带、66／86 列外宽和首次／普通留白；82 个原生 UI 顶层／235 个含子测试通过，A→B→A 保留输入与两条原 Session/Run。六个参考帧逐行一致，两个 49 列末格缺口保留；详见[实际画面对照](testing/results/2026-11-23-upstream-visual-comparison.md)。保持实现中／未发布，用户视觉接受、真实 agent、完整交互与资源门槛不提升。

- **Tab 排序进展（2026-11-23）：**标题拖动与管理模式 `[`／`]` 调整当前 UI 的 Tab 顺序；活动 View、Session/Run 和排空中的输入目标保持身份，终端字符不截获。可见槽位固定，其他输入／缩放／释放结束手势；不自动滚到隐藏项或持久保存顺序。[行为与原生证据](testing/results/2026-11-23-tab-order.md)单独记录，仍实现中／未发布。

- **原生选择／搜索进展（2026-11-23）：**管理 v 经原 pane 进入后端复制模式，显示原生选区／命中／复制光标及 UTF-8 提示光标；有界剪贴板事件独立于屏幕合并，跨 Tab 串行发往外层终端。"已发送"不推定系统已保存；无额外历史、查询或消息状态。见 [复制／搜索报告](testing/results/2026-11-23-native-copy-search.md) 与 [ADR-0018](adr/0018-native-copy-search-and-host-clipboard.md)，仍实现中／未发布。

- **默认组导航局部进展（2026-11-23）：**[ADR-0022](adr/0022-default-group-sidebar-navigation.md) 恢复隐式默认组、折叠、Alt+V 平铺切换和混合行高命中，ui.toml v2 将密度／模式／折叠交给同一串行写入队列。本机与 Windows 原生模型结果见[首轮报告](testing/results/2026-11-23-sidebar-navigation.md)；原产品随后完成双 shell 的[限定桌面流程](testing/results/2026-11-23-sidebar-navigation-desktop.md)，大写键后续[边界诊断](testing/results/2026-11-23-uppercase-s-diagnosis.md)已核对实际收到 S 的动作及原终端隔离，Caps 关闭的输入前端和一张截图／UIA差异保留。自定义组、完整视觉／键盘与发布仍开放，保持实现中，不提升设计目录状态。

### FL-004：多会话组织

ADR-0026 局部进展：[显式停止原 Run](testing/results/2026-11-24-session-stop.md)；默认取消、原目标复核、保留历史，实际平台范围另记。

测试设计：[FL-004 用例与映射](testing/COVERAGE.md#fl-004)；当前仅设计，未执行。

- **范围与边界：**新建、命名、分组、搜索、切换、停止、归档；停止运行、关闭视图和收纳记录分别操作。默认以 Tab 承担创建、选择、切换和重开入口，列表／分组／搜索辅助组织；Tab 不承担寻址身份，关闭 Tab 不停止 Run。
- **验收：**agent 与普通终端的 A→B→A Tab 切换保留未提交输入、终端状态和原 Run，不重启目标或发送额外输入；允许按需启动 attach 客户端进程。搜索与分组后能进入正确会话；停止与归档的对象、运行处置和记录保留符合已记录规则。
- **依据：**[FR-03](PRODUCT_PLAN.md)、[ADR-0001](adr/0001-architecture-and-reuse.md)、[ADR-0004](adr/0004-cli-agents-and-session-messaging.md)、[ADR-0014](adr/0014-upstream-ui-tabs-and-general-terminals.md)。
- **实现与验收证据：**首批列表选择、保持当前稳定身份、显式按 ID 停止入口已实现。Windows 可控场景中，两个真实会话及另一私有 runtime／namespace 组合并存，停止指定会话后其余会话仍可观测；这不代替任意用户配置或 UI 切换验收。命名编辑、分组和归档仍待实现；本地搜索的后续切片见 ADR-0020 与本条后续进展。见[源码局部证据](testing/results/2026-11-21-m0-source-migration.md)与[Windows 隔离场景](testing/results/2026-11-21-m0-native-windows.md)。

- **Tab 排序进展（2026-11-23）：**标题拖动与管理模式 `[`／`]` 调整当前 UI 的 Tab 顺序；活动 View、Session/Run 和排空中的输入目标保持身份，终端字符不截获。可见槽位固定，其他输入／缩放／释放结束手势；不自动滚到隐藏项或持久保存顺序。[行为与原生证据](testing/results/2026-11-23-tab-order.md)单独记录，仍实现中／未发布。

- **默认组导航局部进展（2026-11-23）：**[ADR-0022](adr/0022-default-group-sidebar-navigation.md) 恢复隐式默认组、折叠、Alt+V 平铺切换和混合行高命中，ui.toml v2 将密度／模式／折叠交给同一串行写入队列。本机与 Windows 原生模型结果见[首轮报告](testing/results/2026-11-23-sidebar-navigation.md)；原产品随后完成双 shell 的[限定桌面流程](testing/results/2026-11-23-sidebar-navigation-desktop.md)，大写键后续[边界诊断](testing/results/2026-11-23-uppercase-s-diagnosis.md)已核对实际收到 S 的动作及原终端隔离，Caps 关闭的输入前端和一张截图／UIA差异保留。自定义组、完整视觉／键盘与发布仍开放，保持实现中，不提升设计目录状态。

### FL-005：稳定身份

ADR-0026 局部进展：[显式停止原 Run](testing/results/2026-11-24-session-stop.md)；默认取消、原目标复核、保留历史，实际平台范围另记。

测试设计：[FL-005 用例与映射](testing/COVERAGE.md#fl-005)；目录保留 designed/not_run 基线，局部执行见实际报告。

- **范围与边界：**分离 Session、Run、视图与后台 session/pane 标识；名称和排序可变，消息用稳定 ID 寻址。终端后台存活、shell 存活与 agent 的实际生命周期分别判断。
- **验收：**重命名、排序、关闭再打开视图后，读取和投递仍定位原 Session；重新启动生成新 Run；旧消息仍绑定原 Run，不能因底层编号复用而转投。
- **依据：**[FR-04](PRODUCT_PLAN.md)、[ADR-0004](adr/0004-cli-agents-and-session-messaging.md)。
- **实现与验收证据：**[独立 Session/Run DTO](../internal/session/session.go)与随机 ID、后端元数据和初始 pane 绑定已实现；预览/attach/stop 前重新核对目标。Windows 可控场景已核对新 Backend／独立产品进程重新发现同一 Session/Run，以及错误 Run 的访问拒绝。原 pane 非活动时仍读取原 pane；删除其所在窗口后，另一 pane 继续接收测试输入，产品 Preview/Attach 拒绝原目标。实现采用单个完整 pane 目标，捕获后无法确认原 pane 时丢弃快照；这些证据不构成后端原子快照保证。持久记录、重启同一 Session 和消息绑定仍待做。见[源码局部证据](testing/results/2026-11-21-m0-source-migration.md)及[Windows 修复与运行记录](testing/results/2026-11-21-m0-native-windows.md)。
- **M1 元数据局部证据（2026-11-22）：**SQLite Session/Run 两表事务、跨作用域隔离、重复发现保留原身份、独立 `history`、显式停止确认已实现；历史不提供在线／任务状态，不参与自动启动。数据库与后台副作用分离，提交失败保留准确 ID 和不确定性。见 [ADR-0009](adr/0009-session-run-metadata.md)、[实际报告](testing/results/2026-11-22-m1-metadata.md)。完整恢复、重命名／归档、原对话 resume、迁移与故障矩阵仍待做。


- **pane 退出观测局部进展（2026-11-22）：**实际核对原 pane 后保存首次退出观测、来源和时间；exit_code 保持 null，历史与当前状态分开。v1→v2 追加迁移保留原身份，shell 存活不推定子 agent 状态。见 [ADR-0010](adr/0010-pane-exit-observations.md) 与[实际报告](testing/results/2026-11-22-m1-pane-exit.md)。

- **M1 恢复局部进展（2026-11-22）：**离线 metadata check／backup／restore、完整临时快照后非覆盖发布、v1 保留及正常恢复升级已实现；真实 SQLite 写事务强杀和 Windows 原生回归通过。命令覆盖全部存储作用域，不恢复活进程或对话，不代表完整故障矩阵。见 [ADR-0012](adr/0012-metadata-checkpoint-recovery.md) 与[实际报告](testing/results/2026-11-22-m1-metadata-recovery.md)。


- **M1 元数据恢复进展（2026-11-22）：**离线检查、全部作用域快照和非覆盖恢复已实现；校验后发布，保留原身份／时间，不从恢复记录启动进程。真实 SQLite 写事务强杀、v1 只读检查与原生 Windows 合同见 [ADR-0012](adr/0012-metadata-checkpoint-recovery.md) 和[执行报告](testing/results/2026-11-22-m1-metadata-recovery.md)。本轮使用自定义命令／目录的受控 CLI；实际 agent 当前不可用，物理断电及完整阶段验收仍待做。

### FL-006：后台托管与重新连接

ADR-0026 局部进展：[显式停止原 Run](testing/results/2026-11-24-session-stop.md)；默认取消、原目标复核、保留历史，实际平台范围另记。

测试设计：[FL-006 用例与映射](testing/COVERAGE.md#fl-006)；目录保留 designed/not_run 基线，局部实际执行见下方证据。

- **范围与边界：**psmux/tmux 承担终端持久托管，TUI 分离不结束目标 Run。后台存活期间可重新连接；机器重启、后台退出或 agent 结束后不声称原进程仍可接回。
- **验收：**关闭 TUI 后验证实际任务继续，重新打开接回同一 Run；分别模拟 agent 退出且 shell 留存、后台退出和客户端断开，界面不误报 agent 仍在工作。
- **依据：**[FR-05](PRODUCT_PLAN.md)、[ADR-0002](adr/0002-terminal-backends-and-attach.md)、[ADR-0003](adr/0003-bounded-resources-and-background-work.md)。
- **实现与验收证据：**活后端 user option 可重新发现同一 Session/Run；退出 UI 不调用 Stop。Windows 场景已观察独立 `asd start` 命令进程结束后，fixture 的精确进程 handle 仍存活，新 `list/preview` 进程识别原 Run，显式 stop 后该 fixture 退出。它不代替 SQLite 历史或任意 agent 进程树保证；另在 Windows Server 的独立测试 ConPTY 中完成 0/1/5/10 档位的真实 TUI 关闭／重开，16 个受控 Session/Run 与 fixture 身份保持，见[短资源实验](testing/results/2026-11-21-m0-windows-resources.md)。Windows Terminal 下的交互分离、真实 agent 和更多故障恢复仍待验证。见[源码局部证据](testing/results/2026-11-21-m0-source-migration.md)与[Windows 独立进程场景](testing/results/2026-11-21-m0-native-windows.md)。

### FL-007：带来源的输出读取

测试设计：[FL-007 用例与映射](testing/COVERAGE.md#fl-007)；当前仅设计，未执行。

- **范围与边界：**读取有限范围的当前屏幕或已保存输出，携带 Session、Run、快照时点及游标/范围；区分屏幕快照、终端记录和可选结构化消息。终端后台存活不保证应用日志持续采集；没有消费者时按后端已保留范围读取并标记缺口。终端记录不等于完整模型上下文。
- **验收：**按明确目标和范围读取，结果包含来源；读取不向目标发送按键；引用消息保留提交时的实际文本；历史已轮转或存在缺口时明确返回边界。
- **依据：**[FR-06](PRODUCT_PLAN.md)、[ADR-0004](adr/0004-cli-agents-and-session-messaging.md)。
- **实现与验收证据：**未提供。

- **原生选择／搜索进展（2026-11-23）：**管理 v 经原 pane 进入后端复制模式，显示原生选区／命中／复制光标及 UTF-8 提示光标；有界剪贴板事件独立于屏幕合并，跨 Tab 串行发往外层终端。"已发送"不推定系统已保存；无额外历史、查询或消息状态。见 [复制／搜索报告](testing/results/2026-11-23-native-copy-search.md) 与 [ADR-0018](adr/0018-native-copy-search-and-host-clipboard.md)，仍实现中／未发布。

### FL-008：跨会话显式投递

测试设计：[FL-008 用例与映射](testing/COVERAGE.md#fl-008)；当前仅设计，未执行。

- **范围与边界：**创建消息编号，锁定目标 Session/Run、指令与引用快照；区分粘贴和提交。中文、多行与特殊字符使用明确的输入传输路径，不把正文拼入多层 shell。
- **验收：**发送目标不随之后的界面切换改变；目标收到预期文本；回执只升级到能够证明的阶段；缺乏 agent 接收和完成证据时保留“输入已写入”等较弱状态。
- **依据：**[FR-07](PRODUCT_PLAN.md)、[ADR-0004](adr/0004-cli-agents-and-session-messaging.md)。
- **实现与验收证据：**未提供。

### FL-009：按能力排队与自动投递

测试设计：[FL-009 用例与映射](testing/COVERAGE.md#fl-009)；当前仅设计，未执行。

- **范围与边界：**未知 CLI 提供落盘队列与显式投递。自动等候和提交只对有可靠就绪信号的接入启用；M3 按 ADR-0003 引入并验收一个共享轻量 Host，使 UI 关闭后仍有明确运行的消费者。该 Host 管理消息策略，不再创建第二套 ConPTY；attach 占用输入时默认暂缓自动投递，直到明确交接。
- **验收：**未知状态不被无输出时间误判为就绪；可控接入提供 ready/busy 信号后，消息仅在允许时投递；多个发送者有序，不与用户占用的输入交错；无消费者时重开后队列仍在且未假称已投递。后台自动消费必须另有关闭 UI 后的验证结果。
- **依据：**[FR-08](PRODUCT_PLAN.md)、[ADR-0003](adr/0003-bounded-resources-and-background-work.md)、[ADR-0004](adr/0004-cli-agents-and-session-messaging.md)。
- **实现与验收证据：**未提供。

### FL-010：Agent 控制 CLI

测试设计：[FL-010 用例与映射](testing/COVERAGE.md#fl-010)；目录保留 designed/not_run，局部实现与实际执行另见下方报告。

- **范围与边界：**以同一核心提供 list/read/send/deliver/status 及 agent-bind/inbox/reply/replies 等管理命令，返回稳定身份与明确状态；只有具备执行工具、访问条件和说明的 agent 才能主动调用。运行中的任意 CLI 不会因此自动获得工具能力。
- **验收：**测试 agent 实际调用命令并取得结果，输出进入其工具上下文；目标缺失、运行变化和错误状态可机器识别；不以“把命令文字粘进终端”代替工具调用验证。
- **依据：**[FR-09](PRODUCT_PLAN.md)、[ADR-0004](adr/0004-cli-agents-and-session-messaging.md)。
- **实现与验收证据：**[ADR-0047](adr/0047-run-bound-inbox-and-structured-replies.md)与[结构化回复报告](testing/results/2026-11-26-structured-replies.md)记录绑定凭据、请求查询、单份关联结果及两个独立模拟进程的实际工具闭环；真实模型 agent、完成声明与整体验收未完成。

### FL-011：历史与恢复边界

ADR-0026 局部进展：[显式停止原 Run](testing/results/2026-11-24-session-stop.md)；默认取消、原目标复核、保留历史，实际平台范围另记。

测试设计：[FL-011 用例与映射](testing/COVERAGE.md#fl-011)；目录保留 designed/not_run 基线，局部执行见实际报告。

- **范围与边界：**保存会话和运行记录，分别提供查看历史、接回活 Run、启动新 Run。原生对话恢复只有具备经过验证的适配能力时出现，不作为通用 CLI 保证。
- **验收：**已退出会话没有活跃输入假象；查看记录不会启动 agent；重启生成新 Run；没有 resume 能力时不宣称续接原模型上下文。
- **依据：**[FR-10](PRODUCT_PLAN.md)、[ADR-0002](adr/0002-terminal-backends-and-attach.md)、[ADR-0004](adr/0004-cli-agents-and-session-messaging.md)。
- **实现与验收证据：**未提供。
- **M1 元数据局部证据（2026-11-22）：**SQLite Session/Run 两表事务、跨作用域隔离、重复发现保留原身份、独立 `history`、显式停止确认已实现；历史不提供在线／任务状态，不参与自动启动。数据库与后台副作用分离，提交失败保留准确 ID 和不确定性。见 [ADR-0009](adr/0009-session-run-metadata.md)、[实际报告](testing/results/2026-11-22-m1-metadata.md)。完整恢复、重命名／归档、原对话 resume、迁移与故障矩阵仍待做。


- **pane 退出观测局部进展（2026-11-22）：**实际核对原 pane 后保存首次退出观测、来源和时间；exit_code 保持 null，历史与当前状态分开。v1→v2 追加迁移保留原身份，shell 存活不推定子 agent 状态。见 [ADR-0010](adr/0010-pane-exit-observations.md) 与[实际报告](testing/results/2026-11-22-m1-pane-exit.md)。

- **TUI 历史局部进展（2026-11-22）：**h 按需读取最近 100 条，Enter 只读详情，独立选择与刷新按 Run ID 保留；关闭取消、迟到结果丢弃、错误及窄窗口边界有回归。历史不 attach、不重启、不推定当前状态；详见 [ADR-0011](adr/0011-read-only-tui-history.md) 和[实际报告](testing/results/2026-11-22-m1-history-ui.md)。完整历史、归档／恢复和发布仍待做。

- **M1 恢复局部进展（2026-11-22）：**离线 metadata check／backup／restore、完整临时快照后非覆盖发布、v1 保留及正常恢复升级已实现；真实 SQLite 写事务强杀和 Windows 原生回归通过。命令覆盖全部存储作用域，不恢复活进程或对话，不代表完整故障矩阵。见 [ADR-0012](adr/0012-metadata-checkpoint-recovery.md) 与[实际报告](testing/results/2026-11-22-m1-metadata-recovery.md)。


- **M1 元数据恢复进展（2026-11-22）：**离线检查、全部作用域快照和非覆盖恢复已实现；校验后发布，保留原身份／时间，不从恢复记录启动进程。真实 SQLite 写事务强杀、v1 只读检查与原生 Windows 合同见 [ADR-0012](adr/0012-metadata-checkpoint-recovery.md) 和[执行报告](testing/results/2026-11-22-m1-metadata-recovery.md)。本轮使用自定义命令／目录的受控 CLI；实际 agent 当前不可用，物理断电及完整阶段验收仍待做。

- **M1 输出记录进展（2026-11-22）：**record 显式保存重验目标的屏幕快照，output 按原 Run 离线读回；每作用域／Run 2 份、同库 32 份，正文 64 KiB／文件 512 KiB 为工程硬边界，不是性能预算。固定 complete=false，不冒充完整流或对话；并发轮转、未知文件／NTFS junction 拒绝和停止后读取见 [ADR-0013](adr/0013-bounded-screen-output-records.md) 与[实际报告](testing/results/2026-11-22-m1-output-records.md)。连续日志、完整磁盘故障与实际 agent 兼容仍待做。

### FL-012：焦点与草稿

ADR-0026 局部进展：[显式停止原 Run](testing/results/2026-11-24-session-stop.md)；默认取消、原目标复核、保留历史，实际平台范围另记。

测试设计：[FL-012 用例与映射](testing/COVERAGE.md#fl-012)；目录保留 designed/not_run 基线，局部执行见实际报告。

- **范围与边界：**明确 Tab 导航、管理表单与活动终端的焦点，辅助全屏 attach 单独交接；表单、通信草稿按 Session 保留，agent 与普通 shell／CLI 的实时输入由子终端原程序管理，不新增日常聊天输入框。Tab 切换必须保留子终端未提交输入。最终按键绑定依据 Windows/输入法/agent 冲突验证，不沿用概念图中的未确认键位。
- **验收：**编辑表单、切换会话、进入/退出 attach 和处理弹窗时，普通输入与快捷键各自只作用于预期对象；管理器草稿不会串会话，也不会覆盖子终端未提交输入。
- **依据：**[FR-11](PRODUCT_PLAN.md)、[ADR-0002](adr/0002-terminal-backends-and-attach.md)、[ADR-0004](adr/0004-cli-agents-and-session-messaging.md)、[ADR-0014](adr/0014-upstream-ui-tabs-and-general-terminals.md)。
- **实现与验收证据：**管理键盘与 attach 的代码路径已分离，粘贴不解释为管理快捷键、重复 Enter 不重复接入；完整新建/通信草稿、IME 与原生焦点交接尚未验收。 [实际验证范围与未通过门槛](testing/results/2026-11-21-m0-source-migration.md)。

- **TUI 历史局部进展（2026-11-22）：**h 按需读取最近 100 条，Enter 只读详情，独立选择与刷新按 Run ID 保留；关闭取消、迟到结果丢弃、错误及窄窗口边界有回归。历史不 attach、不重启、不推定当前状态；详见 [ADR-0011](adr/0011-read-only-tui-history.md) 和[实际报告](testing/results/2026-11-22-m1-history-ui.md)。完整历史、归档／恢复和发布仍待做。


- **实际画面对照跟进（2026-11-23）：**固定上游实际帧与 Windows 前后产品对照，修正框／页脚行带、66／86 列外宽和首次／普通留白；82 个原生 UI 顶层／235 个含子测试通过，A→B→A 保留输入与两条原 Session/Run。六个参考帧逐行一致，两个 49 列末格缺口保留；详见[实际画面对照](testing/results/2026-11-23-upstream-visual-comparison.md)。保持实现中／未发布，用户视觉接受、真实 agent、完整交互与资源门槛不提升。

- **Tab 排序进展（2026-11-23）：**标题拖动与管理模式 `[`／`]` 调整当前 UI 的 Tab 顺序；活动 View、Session/Run 和排空中的输入目标保持身份，终端字符不截获。可见槽位固定，其他输入／缩放／释放结束手势；不自动滚到隐藏项或持久保存顺序。[行为与原生证据](testing/results/2026-11-23-tab-order.md)单独记录，仍实现中／未发布。

- **原生选择／搜索进展（2026-11-23）：**管理 v 经原 pane 进入后端复制模式，显示原生选区／命中／复制光标及 UTF-8 提示光标；有界剪贴板事件独立于屏幕合并，跨 Tab 串行发往外层终端。"已发送"不推定系统已保存；无额外历史、查询或消息状态。见 [复制／搜索报告](testing/results/2026-11-23-native-copy-search.md) 与 [ADR-0018](adr/0018-native-copy-search-and-host-clipboard.md)，仍实现中／未发布。

- **默认组导航局部进展（2026-11-23）：**[ADR-0022](adr/0022-default-group-sidebar-navigation.md) 恢复隐式默认组、折叠、Alt+V 平铺切换和混合行高命中，ui.toml v2 将密度／模式／折叠交给同一串行写入队列。本机与 Windows 原生模型结果见[首轮报告](testing/results/2026-11-23-sidebar-navigation.md)；原产品随后完成双 shell 的[限定桌面流程](testing/results/2026-11-23-sidebar-navigation-desktop.md)，大写键后续[边界诊断](testing/results/2026-11-23-uppercase-s-diagnosis.md)已核对实际收到 S 的动作及原终端隔离，Caps 关闭的输入前端和一张截图／UIA差异保留。自定义组、完整视觉／键盘与发布仍开放，保持实现中，不提升设计目录状态。

### FL-013：异常、重试和运行变化

ADR-0026 局部进展：[显式停止原 Run](testing/results/2026-11-24-session-stop.md)；默认取消、原目标复核、保留历史，实际平台范围另记。

测试设计：[FL-013 用例与映射](testing/COVERAGE.md#fl-013)；目录保留 designed/not_run 基线，局部执行见实际报告。

- **范围与边界：**呈现启动失败、agent 退出、后台断开、写入结果不确定；请求建立有幂等键，投递保留目标 Run。管理器去重不等于任意 agent 的 exactly-once 执行。
- **验收：**同一请求重试不重复建立收件项；写入后失连保留不确定状态且不自动重放。覆盖 Host 在终端写入后、回执落盘前崩溃的恢复场景，无法证明未写入的尝试保留 unknown，不因数据库仍显示旧状态而自动重放。目标 Run 改变后旧消息暂停；显式重绑不会伪造接收/完成回执。
- **依据：**[FR-12](PRODUCT_PLAN.md)、[ADR-0004](adr/0004-cli-agents-and-session-messaging.md)。
- **实现与验收证据：**启动前验证、明确超时、部分创建失败后的精确清理、清理结果未知和目标变化拒绝已有实现与子进程合同测试。Windows 场景已覆盖选定非法启动输入、错误 Run 拒绝及快速非零退出后保留屏幕；退出码来自 fixture 独立记录，不声称产品已提供准确 agent 退出码。消息重试、幂等与 Host 崩溃窗口尚未实现。见[源码局部证据](testing/results/2026-11-21-m0-source-migration.md)与[Windows 执行记录](testing/results/2026-11-21-m0-native-windows.md)。
- **M1 元数据局部证据（2026-11-22）：**SQLite Session/Run 两表事务、跨作用域隔离、重复发现保留原身份、独立 `history`、显式停止确认已实现；历史不提供在线／任务状态，不参与自动启动。数据库与后台副作用分离，提交失败保留准确 ID 和不确定性。见 [ADR-0009](adr/0009-session-run-metadata.md)、[实际报告](testing/results/2026-11-22-m1-metadata.md)。完整恢复、重命名／归档、原对话 resume、迁移与故障矩阵仍待做。


- **pane 退出观测局部进展（2026-11-22）：**实际核对原 pane 后保存首次退出观测、来源和时间；exit_code 保持 null，历史与当前状态分开。v1→v2 追加迁移保留原身份，shell 存活不推定子 agent 状态。见 [ADR-0010](adr/0010-pane-exit-observations.md) 与[实际报告](testing/results/2026-11-22-m1-pane-exit.md)。

- **TUI 历史局部进展（2026-11-22）：**h 按需读取最近 100 条，Enter 只读详情，独立选择与刷新按 Run ID 保留；关闭取消、迟到结果丢弃、错误及窄窗口边界有回归。历史不 attach、不重启、不推定当前状态；详见 [ADR-0011](adr/0011-read-only-tui-history.md) 和[实际报告](testing/results/2026-11-22-m1-history-ui.md)。完整历史、归档／恢复和发布仍待做。

- **M1 恢复局部进展（2026-11-22）：**离线 metadata check／backup／restore、完整临时快照后非覆盖发布、v1 保留及正常恢复升级已实现；真实 SQLite 写事务强杀和 Windows 原生回归通过。命令覆盖全部存储作用域，不恢复活进程或对话，不代表完整故障矩阵。见 [ADR-0012](adr/0012-metadata-checkpoint-recovery.md) 与[实际报告](testing/results/2026-11-22-m1-metadata-recovery.md)。


- **M1 元数据恢复进展（2026-11-22）：**离线检查、全部作用域快照和非覆盖恢复已实现；校验后发布，保留原身份／时间，不从恢复记录启动进程。真实 SQLite 写事务强杀、v1 只读检查与原生 Windows 合同见 [ADR-0012](adr/0012-metadata-checkpoint-recovery.md) 和[执行报告](testing/results/2026-11-22-m1-metadata-recovery.md)。本轮使用自定义命令／目录的受控 CLI；实际 agent 当前不可用，物理断电及完整阶段验收仍待做。

- **M1 输出记录进展（2026-11-22）：**record 显式保存重验目标的屏幕快照，output 按原 Run 离线读回；每作用域／Run 2 份、同库 32 份，正文 64 KiB／文件 512 KiB 为工程硬边界，不是性能预算。固定 complete=false，不冒充完整流或对话；并发轮转、未知文件／NTFS junction 拒绝和停止后读取见 [ADR-0013](adr/0013-bounded-screen-output-records.md) 与[实际报告](testing/results/2026-11-22-m1-output-records.md)。连续日志、完整磁盘故障与实际 agent 兼容仍待做。

### FL-014：请求与回复关联

测试设计：[FL-014 用例与映射](testing/COVERAGE.md#fl-014)；目录保留 designed/not_run，局部实现与实际执行另见下方报告。

- **范围与边界：**回复携带 message_id/reply_to 和来源，保留请求、回复与证据阶段。收到回复、agent 声称完成和用户验收通过分别表达。
- **验收：**合作式 agent A 请求 B，B 返回关联回复；A 能按消息编号查询正确结果；无关输出或错误 Run 的回复不被误挂到原任务。
- **依据：**[FR-13](PRODUCT_PLAN.md)、[ADR-0004](adr/0004-cli-agents-and-session-messaging.md)。
- **实现与验收证据：**[ADR-0047](adr/0047-run-bound-inbox-and-structured-replies.md)与[结构化回复报告](testing/results/2026-11-26-structured-replies.md)记录绑定凭据、请求查询、单份关联结果及两个独立模拟进程的实际工具闭环；真实模型 agent、完成声明与整体验收未完成。

### FL-015：有界资源

测试设计：[FL-015 用例与映射](testing/COVERAGE.md#fl-015)；目录保留 designed/not_run 基线，局部实际执行见下方证据。

- **范围与边界：**关闭本产品后台的非必要预热；当前预览按需刷新，内存缓存、历史与队列设定清理边界；长期输出落盘并轮转。共享后台映射等优化需单独验证，不能以实验功能作为首版必需基础。
- **验收：**在 0、1、5、10 个会话、空闲与持续输出场景记录基线，长时间输出后内存不无界增长；分别报告 TUI、产品 Host（若有）、psmux、控制台/shell 与 agent 开销；确认退出 UI 释放其缓存，无隐藏备用进程。数值预算在 M0 实测后记录。
- **依据：**[产品质量标准](PRODUCT_PLAN.md)、[ADR-0003](adr/0003-bounded-resources-and-background-work.md)。
- **实现与验收证据：**仅当前可见预览捕获、有界尾部缓存/控制响应、取消和命令时限已实现；私有 psmux no-warm 配置已生成。已实施并执行原生 Windows 0/1/5/10 托管会话及 1/5/10 直接程序对照，记录真实 TUI、后台、控制台辅助进程、fixture 与测量工具的私有字节、工作集、句柄、线程和可见 CPU；含输出、回落、UI 重开及正常清理。失败、路径身份修复、实际数值和采样缺口见[资源执行报告](testing/results/2026-11-21-m0-windows-resources.md)。每阶段约 12 秒，仅属短基线；当前防御限额不是已接受预算，完整时长与长稳未完成。

- **M1 输出记录进展（2026-11-22）：**record 显式保存重验目标的屏幕快照，output 按原 Run 离线读回；每作用域／Run 2 份、同库 32 份，正文 64 KiB／文件 512 KiB 为工程硬边界，不是性能预算。固定 complete=false，不冒充完整流或对话；并发轮转、未知文件／NTFS junction 拒绝和停止后读取见 [ADR-0013](adr/0013-bounded-screen-output-records.md) 与[实际报告](testing/results/2026-11-22-m1-output-records.md)。连续日志、完整磁盘故障与实际 agent 兼容仍待做。

### FL-016：Windows 兼容门槛

测试设计：[FL-016 用例与映射](testing/COVERAGE.md#fl-016)；目录保留 designed/not_run 基线，局部实际执行见下方证据。

- **范围与边界：**在明确的 Windows、Windows Terminal、字体、IME、shell、psmux 二进制和 agent 组合上验证核心操作；版本来源、发布 tag/commit 与实际二进制信息可追溯。
- **验收：**无需 WSL 完成启动、输入、resize、attach/detach、读取、发送、退出和重连；含中文、多字节字符、空格路径、引号与长文本。源码支持声明、Linux 交叉编译和概念图均不能替代结果。M0 未通过时不得宣称 Windows 已支持，M4 发布前必须复验适用组合。
- **依据：**[路线图 M0 / M4](ROADMAP.md)、[ADR-0002](adr/0002-terminal-backends-and-attach.md)、[ADR-0005](adr/0005-dependency-lifecycle-and-upgrades.md)。
- **实现与验收证据：**提交 `b6f2cd2a` 在指定 Windows Server 2025 runner 的常规 Go 测试、race、vet、目录校验与构建通过；专门原生步骤五项真实后端测试和六项非法启动子测试通过，零失败、零跳过。完整提交、系统 build、发行物哈希、此前失败及修复复验见[Windows 执行报告](testing/results/2026-11-21-m0-native-windows.md)。本条仍为实现中，不构成 Windows 支持声明；交互式 attach/detach、IME、资源、无 WSL 安装环境和发布验收未完成。

- **M1 恢复局部进展（2026-11-22）：**离线 metadata check／backup／restore、完整临时快照后非覆盖发布、v1 保留及正常恢复升级已实现；真实 SQLite 写事务强杀和 Windows 原生回归通过。命令覆盖全部存储作用域，不恢复活进程或对话，不代表完整故障矩阵。见 [ADR-0012](adr/0012-metadata-checkpoint-recovery.md) 与[实际报告](testing/results/2026-11-22-m1-metadata-recovery.md)。


- **M1 元数据恢复进展（2026-11-22）：**离线检查、全部作用域快照和非覆盖恢复已实现；校验后发布，保留原身份／时间，不从恢复记录启动进程。真实 SQLite 写事务强杀、v1 只读检查与原生 Windows 合同见 [ADR-0012](adr/0012-metadata-checkpoint-recovery.md) 和[执行报告](testing/results/2026-11-22-m1-metadata-recovery.md)。本轮使用自定义命令／目录的受控 CLI；实际 agent 当前不可用，物理断电及完整阶段验收仍待做。

- **原生候选回归：**[缩高历史报告](testing/results/2026-11-23-resize-history.md)的七个后端顶层场景在独立补丁候选执行，0 FAIL／SKIP；没有新桌面、IME、资源或发布结论。官方依赖仍失败，不提升 Windows 整条验收。

### FL-017：可安装预览版

测试设计：[FL-017 用例与映射](testing/COVERAGE.md#fl-017)；当前仅设计，未执行。

- **范围与边界：**打包已验收能力，提供安装、配置、升级/回退说明、兼容矩阵和已知限制；保留依赖许可证、来源与必要归属信息。
- **验收：**从干净的受支持 Windows 环境，用发布包完成配置、两会话切换、跨会话通信和重连；发行物可对应源码与依赖版本；逐条说明已支持、实验性与不支持的能力。
- **依据：**[路线图 M4](ROADMAP.md)、全部首版需求及 ADR-0001 至 ADR-0005。
- **实现与验收证据：**未提供；当前没有可安装版本。

### FL-018：Tab 内完整终端与持续导航

ADR-0026 局部进展：[显式停止原 Run](testing/results/2026-11-24-session-stop.md)；默认取消、原目标复核、保留历史，实际平台范围另记。

测试设计：[FL-018 用例与映射](testing/COVERAGE.md#fl-018)；目录保留 designed/not_run 基线，局部实际执行见下方证据。

- **范围与边界：**首版计划能力，活动 Tab 直接显示并操作对应终端，保留 Tab 导航；agent、普通交互 shell 与 CLI 共用终端原生输入。侧栏布局按上游体验与 Tab 主导航适配，不强制额外常驻重复列表。全屏 attach 可辅助使用，不能代替本能力。
- **验收：**Windows 实机验证 A→B→A、输入／光标／终端状态保留、IME、鼠标、alternate screen、resize 与 Ctrl+C；切换不向后台会话写入。关闭／重开 Tab 接回存活 Run，显式停止另行操作。屏幕模型、输入路径与资源成本独立留证，具体终端集成方案实施前验证。
- **依据：**[ADR-0014](adr/0014-upstream-ui-tabs-and-general-terminals.md)；替代 ADR-0002 的后置约束。
- **实现与验收证据：**[原生终端传输切片](testing/results/2026-11-22-native-terminal-transport.md)已实现并有两项限定 Windows 后端结果，支持当前屏幕／光标、字面输入、粘贴与回车分离、resize、断开重连。[ADR-0016 的首个 Tab UI](testing/results/2026-11-23-tab-workspaces.md)已接入活动终端、真实光标、串行输入、切换／关闭／重开与通用创建表单，并有普通 shell 桌面局部证据。后续已有 [Microsoft 拼音组合](testing/results/2026-11-23-ime-composition.md)和[基础历史滚轮](testing/results/2026-11-23-workspace-scroll.md)的限定实测；其他 IME／焦点组合、子程序鼠标、鼠标选择、复制／搜索完整矩阵、上游视觉接受、Tab 顺序持久化与资源预算仍开放，不构成整条验收。

- **实际画面对照跟进（2026-11-23）：**固定上游实际帧与 Windows 前后产品对照，修正框／页脚行带、66／86 列外宽和首次／普通留白；82 个原生 UI 顶层／235 个含子测试通过，A→B→A 保留输入与两条原 Session/Run。六个参考帧逐行一致，两个 49 列末格缺口保留；详见[实际画面对照](testing/results/2026-11-23-upstream-visual-comparison.md)。保持实现中／未发布，用户视觉接受、真实 agent、完整交互与资源门槛不提升。

- **Tab 排序进展（2026-11-23）：**标题拖动与管理模式 `[`／`]` 调整当前 UI 的 Tab 顺序；活动 View、Session/Run 和排空中的输入目标保持身份，终端字符不截获。可见槽位固定，其他输入／缩放／释放结束手势；不自动滚到隐藏项或持久保存顺序。[行为与原生证据](testing/results/2026-11-23-tab-order.md)单独记录，仍实现中／未发布。

- **原生选择／搜索进展（2026-11-23）：**管理 v 经原 pane 进入后端复制模式，显示原生选区／命中／复制光标及 UTF-8 提示光标；有界剪贴板事件独立于屏幕合并，跨 Tab 串行发往外层终端。"已发送"不推定系统已保存；无额外历史、查询或消息状态。见 [复制／搜索报告](testing/results/2026-11-23-native-copy-search.md) 与 [ADR-0018](adr/0018-native-copy-search-and-host-clipboard.md)，仍实现中／未发布。

- **历史缩高阻断与候选（2026-11-23）：**官方 psmux 3.4.0 首次缩高会丢原生历史，直接后端和 parser 均已复现；冻结页连续不证明实时历史完整。独立补丁候选五轮／20 次实时 capture 及七个原生后端顶层／13 个含子测试通过，仍未纳入产品／安装依赖。失败、来源、最终清理和适用范围见[报告](testing/results/2026-11-23-resize-history.md)；本能力保持实现中／未发布，默认依赖的完整历史门槛未通过。

- **默认组导航局部进展（2026-11-23）：**[ADR-0022](adr/0022-default-group-sidebar-navigation.md) 恢复隐式默认组、折叠、Alt+V 平铺切换和混合行高命中，ui.toml v2 将密度／模式／折叠交给同一串行写入队列。本机与 Windows 原生模型结果见[首轮报告](testing/results/2026-11-23-sidebar-navigation.md)；原产品随后完成双 shell 的[限定桌面流程](testing/results/2026-11-23-sidebar-navigation-desktop.md)，大写键后续[边界诊断](testing/results/2026-11-23-uppercase-s-diagnosis.md)已核对实际收到 S 的动作及原终端隔离，Caps 关闭的输入前端和一张截图／UIA差异保留。自定义组、完整视觉／键盘与发布仍开放，保持实现中，不提升设计目录状态。

### FL-019：依赖升级与复用来源

ADR-0026 局部进展：[显式停止原 Run](testing/results/2026-11-24-session-stop.md)；默认取消、原目标复核、保留历史，实际平台范围另记。

测试设计：[FL-019 用例与映射](testing/COVERAGE.md#fl-019)；当前仅设计，未执行。

- **范围与边界：**记录直接依赖、上游迁入文件、固定版本/提交、许可证、改动和升级策略。上游 v1 UI 仅作迁移来源，本项目面向稳定 v2 系列；精确版本以 ADR-0005 及后续依赖锁定文件为准。
- **验收：**能从实现文件追溯到引用源及许可；构建依赖锁定，旧 major 的临时使用有退出条件；v1→v2 适配验证输入、布局、终端状态恢复和 Windows 行为；升级后复跑对应能力的回归场景，不凭版本号自动认定兼容。
- **依据：**[ADR-0001](adr/0001-architecture-and-reuse.md)、[ADR-0005](adr/0005-dependency-lifecycle-and-upgrades.md)。
- **实现与验收证据：**[go.mod](../go.mod)/[go.sum](../go.sum)、[逐文件复用清单](REUSE_MANIFEST.md)、[原始许可和 NOTICE](../THIRD_PARTY_NOTICES.md)已落地；已有稳定 v2 构建与 Windows 常规检查记录。原生工作流固定官方 psmux 归档及 exe 哈希，记录被测提交和源码前后指纹；版本探测的横幅解析与发行物来源认证分别处理。发行物许可收集、原创整体许可、完整 Windows UI 回归及后续升级验收仍待做。见[首批迁入证据](testing/results/2026-11-21-m0-source-migration.md)与[Windows 执行报告](testing/results/2026-11-21-m0-native-windows.md)。

- **实际画面对照跟进（2026-11-23）：**固定上游实际帧与 Windows 前后产品对照，修正框／页脚行带、66／86 列外宽和首次／普通留白；82 个原生 UI 顶层／235 个含子测试通过，A→B→A 保留输入与两条原 Session/Run。六个参考帧逐行一致，两个 49 列末格缺口保留；详见[实际画面对照](testing/results/2026-11-23-upstream-visual-comparison.md)。保持实现中／未发布，用户视觉接受、真实 agent、完整交互与资源门槛不提升。

- **原生选择／搜索进展（2026-11-23）：**管理 v 经原 pane 进入后端复制模式，显示原生选区／命中／复制光标及 UTF-8 提示光标；有界剪贴板事件独立于屏幕合并，跨 Tab 串行发往外层终端。"已发送"不推定系统已保存；无额外历史、查询或消息状态。见 [复制／搜索报告](testing/results/2026-11-23-native-copy-search.md) 与 [ADR-0018](adr/0018-native-copy-search-and-host-clipboard.md)，仍实现中／未发布。

- **实验补丁归属：**固定 psmux 来源、唯一改动、原样 MIT／版权及源／产物哈希见[缩高历史报告](testing/results/2026-11-23-resize-history.md)和复用清单；不包含完整后端源码或二进制，不自动应用到安装依赖。候选接纳、版本与发行来源政策仍待单列决定。

- **默认组导航局部进展（2026-11-23）：**[ADR-0022](adr/0022-default-group-sidebar-navigation.md) 恢复隐式默认组、折叠、Alt+V 平铺切换和混合行高命中，ui.toml v2 将密度／模式／折叠交给同一串行写入队列。本机与 Windows 原生模型结果见[首轮报告](testing/results/2026-11-23-sidebar-navigation.md)；原产品随后完成双 shell 的[限定桌面流程](testing/results/2026-11-23-sidebar-navigation-desktop.md)，大写键后续[边界诊断](testing/results/2026-11-23-uppercase-s-diagnosis.md)已核对实际收到 S 的动作及原终端隔离，Caps 关闭的输入前端和一张截图／UIA差异保留。自定义组、完整视觉／键盘与发布仍开放，保持实现中，不提升设计目录状态。

### FL-020：人工介入提醒

2026-12-15：[ADR-0117](adr/0117-readonly-http-question-attention.md) 加入显式配置的只读 HTTP question SSE／GET 适配，原 Run／request 去重及独立 metadata 待办刷新，沿用 UI／宠物，已随 [Alpha 8](testing/results/2026-12-15-alpha8-release.md) 发布。仅 POST permission 仍不能发现新审批；[本地及 CI 模拟证据](testing/results/2026-12-15-http-question-attention.md)不替代真实 CLI 联调、Windows 实体交互或全量设计验收。[配置合同](ATTENTION_HTTP.md)。

2026-11-26 桌宠方向：用户授权 [ADR-0050](adr/0050-native-windows-pet-demo.md) 的原生橘白猫样机，先验证外观、窗口交互与资源。独立 Demo 命令固定显示 DEMO，不读取或改变真实事项、不批准或发送终端输入；[局部实际报告](testing/results/2026-11-26-pet-demo.md)不提升真实提醒、桌面通知／导航或完整 FL-020 接受。所有新增代码、测试与驱动文件均不超过 500 物理行，生产代码继续执行全仓库既有门禁。

测试设计：[FL-020 用例与映射](testing/COVERAGE.md#fl-020)、[人工介入与通知套件](testing/generated/05-attention-notifications.md)；catalog 保留 designed/not_run，实际局部执行单列于下方。

- **用户价值：**用户在其他会话工作时及时发现哪个 agent 需要批准、回答或检查，减少逐个会话巡查，并能定位正确工作现场。
- **范围与边界：**可信的 agent 事件、已验证 hook 或合作式上报形成明确待处理事项；终端文本识别只能标为疑似，静默、低 CPU 或 shell 存活不作为确定依据。状态未知的 CLI 仍可正常使用基础终端功能，不承诺全部自定义 CLI 都能准确识别人工介入。
- **交互：**会话行显示原因，统一“待处理”入口按需展开；桌面通知、声音与完成信息通知可选且默认关闭。进入全屏 attach 后仍由独立于绘制的接收逻辑处理事件，不向原终端插入通知文字、不抢输入焦点；通知点击只定位并重新核对目标，不自动批准、提交回车、重启或发送队列消息。
- **状态与恢复：**事项绑定 Session、Run 和独立请求身份，事件有可核对的版本/顺序；同一事件重送去重，不同请求即使同文也分别保留。已查看、关闭横幅和稍后提醒不等于已解决。断连保留未知与待核实；真实 Run 退出使旧审批/问答失效，异常退出待检查事项可继续关联结束的 Run。显式“标记已检查”仅记录人工检查，不伪造 agent 已接收决定或任务成功。
- **后台与资源：**M2 验证 UI 进程存在时的标记、定位、attach 提醒；M3 持续后台提醒复用一个共享 Host。只有已启用且实际运行的消费者或经过验证的 hook 路径才能承诺 UI 退出后监测，无消费者时显示该限制。事件、事项保留和通知重试有界，不增加每会话常驻服务；数字预算待测。
- **验收：**在 A 输入时 B 请求批准，A 的焦点与输入不变，B 可被正确定位；看过但未处理时仍保留待处理。验证重复/乱序/迟到、旧 Run、多个独立请求、点击与退出竞争、审批阻止普通队列、通知禁用/失败、Host 重启和 UI 关闭的不同路径。系统接收通知不表示人已看到，应用内已持久化事项不因系统通知失败消失；M4 从真实 Windows 发布物复验通知注册、激活与已声明降级能力。
- **依据：**[FR-14](PRODUCT_PLAN.md)、[ADR-0006](adr/0006-human-attention-and-notifications.md)，补充 [ADR-0002](adr/0002-terminal-backends-and-attach.md)、[ADR-0003](adr/0003-bounded-resources-and-background-work.md)、[ADR-0004](adr/0004-cli-agents-and-session-messaging.md)。
- **实现与验收证据：**[ADR-0049](adr/0049-native-agent-decision-attention.md) 已实现绑定来源事件、版本去重／墓碑、viewed 分离、Run 退出失效及 pending 自动输入守卫；psmux Tab 顶部留白／会话标记、Alt+N／点击只定位原生表单。接口见 [ATTENTION.md](ATTENTION.md)，[实际局部报告](testing/results/2026-11-26-native-decision-attention.md)含 Windows 模拟菜单；不关闭 58 个完整设计用例。容量为同库 256 个含墓碑事项、无自动清理。真实 Agent／hook、inspection／snooze、桌面声音通知、aux attach 可见提醒、后台 Host、长期维护和完整容量/时延预算继续按[待决合同](testing/BUDGETS_AND_DECISIONS.md)推进。

## 5. 已存在的设计证据

| 记录 | 当前用途 | 不代表什么 |
| --- | --- | --- |
| [产品计划](PRODUCT_PLAN.md)与[路线图](ROADMAP.md) | 定义用户场景、FR 与阶段门槛 | 不代表功能已实现 |
| [参考项目](REFERENCES.md)与[架构说明](ARCHITECTURE.md) | 记录来源、技术边界和实现方向 | 不代表本项目通过 Windows 运行测试 |
| [ADR 索引](adr/README.md) | 保留选型理由、取舍和待验证条件 | 决策接受不等于功能验收 |
| [v0.1 UI 探索稿](UI_DESIGN.md)及[设计源文件](design/) | 保留首次探索及用户反馈 | 不作为最终视觉基线；不是原生应用截图 |

首批源码与局部自动化证据见[M0 迁入报告](testing/results/2026-11-21-m0-source-migration.md)及[复用清单](REUSE_MANIFEST.md)。指定 runner 的 Windows 检查、原生场景失败与后续复验见[Windows 执行报告](testing/results/2026-11-21-m0-native-windows.md)；桌面交互、性能基线及发布包验收仍未提供。新增实现不提升尚无代码的通信、队列和提醒功能状态。

## 6. 维护方式

1. 功能变更同时更新本台账对应条目，至少注明范围、状态、证据和适用版本；仅增加文档或设计图不提高软件功能状态。
2. Feature ID 永久稳定。拆分时保留原条目并链接新编号；合并、取消或后置时记录去向，不重用旧编号。
3. 产品范围变化关联原 FR。架构或交互取舍变化链接新增/替代 ADR；不覆盖旧决定以抹掉历史。
4. 缺陷与回归使原验收结论失效时，把条目退回“待验收”或“实现中”，注明受影响版本和复验项。
5. 对可选适配分别记录支持矩阵；某个合作式 agent 通过验收，不能推广为所有自定义 CLI 都已支持。
6. 完成态必须附实际证据。PR、提交、测试报告和运行录屏应链接到具体版本；截图不单独证明后台、资源或投递语义。
7. 发布时列明本版本包含的 FL 编号、仍后置的能力和未通过的环境。首版发布须通过 FL-016 的 Windows 门槛及其他适用验收。

## 7. 变更记录

2026-11-23 大写 S：不改产品键处理，补充控制台／解码边界和原产品 Caps 开启状态的原生按键复验。实际 S 可进入管理设置或原终端；Caps 关闭 Shift 输入未见记录、旧轮缺少 Caps／原生采样及一张截图呈现差异均保留，见[报告](testing/results/2026-11-23-uppercase-s-diagnosis.md)。各 FL、339 设计基线和发布状态不提升。

2026-11-23：FL-003/004/012/018/019 补充默认分组导航的限定桌面证据，产品源码不变。283 回执包含 198 次只读轮询；13 次原生完整 capture、17 次偏好快照与五原身份清理通过。SendKeys 大写 S 未决，Unicode 替代路径不作该键通过；状态与设计基线不提升。

2026-11-23：FL-003/004/012/018/019 增加 ADR-0022 默认组导航与 ui.toml v2 的局部实现、模型／文件测试证据。自定义组和新桌面仍待做；全部条目继续实现中／未发布。

2026-11-23 持久显示名：FL-003/004/005/011/012/013/018/019 增加 [ADR-0021](adr/0021-persistent-session-display-names.md) 的独立名称／版本、SQLite v3 迁移、原 Session/Run 绑定和上游重命名弹窗。管理 r 改名、Ctrl+R 刷新、失败 r 重试；同名／截断碰撞显示短身份。实际本机／Windows 模型和桌面范围分别见[报告](testing/results/2026-11-23-session-rename.md)，保持实现中／未发布，不提升完整视觉、真实 agent 或资源门槛，339 项设计基线保持不变。

| 日期 | 变更 | 依据 |
| --- | --- | --- |
| 2026-11-21 | 建立 FL-001 至 FL-019，映射 FR-01 至 FR-13；所有产品功能按真实进展记为计划或后置 | [产品计划](PRODUCT_PLAN.md)、[路线图](ROADMAP.md) |
| 2026-11-21 | 记录极简 UI、选择性代码复用、全屏 attach 和有界资源方向；v0.1 图稿不作为实现基线 | 用户对界面杂乱的反馈、ADR-0001 至 ADR-0003 |
| 2026-11-21 | 将旧 v1 来源代码迁入稳定 v2 及 Windows 回归列入 M0；保持依赖来源与发行版本分离 | [ADR-0005](adr/0005-dependency-lifecycle-and-upgrades.md) |
| 2026-11-21 | 新增 FL-020 / FR-14 人工介入提醒，记录可信状态、已读与解决分离、attach 通知及后台监测边界；补充测试设计，既有功能状态不提升 | 用户确认补充需求、[ADR-0006](adr/0006-human-attention-and-notifications.md) |

测试基线补充（2026-11-21）：已根据本台账建立机器可读用例、可读场景、覆盖表、环境/夹具与故障合同；所有产品用例保持 designed/not_run。用例设计不改变本台账中的功能实现或验收状态。

实施补充（2026-11-21）：迁入首批 UI / Windows 平台源码及独立核心，11 项有相应局部代码的能力转为“实现中”；没有条目标为已验收。339 项设计用例及既有编号保持原样，Go 自动化局部证据单独记录。

原生执行补充（2026-11-21）：固定官方发行物的 Windows 自动化已通过五项可控后端场景，包含独立 fixture 记录与原 pane 缺失回归；完整运行及此前失败见执行报告。不改变 339 项设计状态、各 FL 当前状态或 M0 验收门槛。

资源执行补充（2026-11-21）：新增受控负载夹具、身份可核验的 Windows 采样与统计工具，归档短资源实验及失败/修复；FL-003/006/015/016 增加局部证据，仍为实现中，339 项设计状态与 M0 完整门槛不变。

SSH 局部执行补充（2026-11-22）：Windows 10 build 19045 上使用实际测试预览完成双会话创建、SSH PTY attach/detach、输入隔离、退出重开及精确停止；[报告及原始合成证据](testing/results/2026-11-22-windows-ssh-acceptance.md)记录适用 FL-002/003/006/012/016、测试脚本修正和桌面阻断。中文字符传输不证明 IME 通过；各能力状态和 339 项设计基线不变。

桌面局部执行补充（2026-11-22）：已恢复 SSH/InteractiveToken 图形通道，在 Windows 10 + 固定 Terminal/PowerShell/psmux 组合实际验证列表/预览、窗口变化、中文拼音组合提交取消、合成原生 Unicode 粘贴、A→B→A、Ctrl+C、退出重开和精确停止。FL-002/003/006/012/016 增加[桌面报告与截图](testing/results/2026-11-22-windows-desktop-acceptance.md)；物理分离输入仍待定位，系统缩放与其他 IME 未执行，PowerShell 读取对照保留失败。状态仍为实现中，不关闭 M0，也不改变 339 项 catalog 基线。

桌面局部执行补充（2026-11-22）：已恢复 SSH→InteractiveToken 桌面通道，在 Windows 10 build 19045 上实际执行官方便携 Windows Terminal / PowerShell 组合。FL-002/003/006/012/016 增加 [桌面报告与合成证据](testing/results/2026-11-22-windows-desktop-acceptance.md)：IME、布局、粘贴、会话隔离、Ctrl+C、重开身份及清理有局部结果；物理分离键事件路径及完整显示缩放/IME 组合仍待验证。保留 PowerShell Unicode 和驱动失败样本，各能力未转为已验收，339 项 catalog 基线不变。

分离诊断补充（2026-11-22）：FL-002/012/016 的[分离键诊断](testing/results/2026-11-22-windows-detach-diagnosis.md)证明中文 IME 在后端前截留 d；明确取消候选/切英文前提，并更新 TUI/CLI 提示。固定 psmux、原 ASD、提示修正版在 Windows Terminal 中各有三轮物理虚拟键回归，Session/Run 不变。仅关闭该组合的 WIN-UI-05 未决项，其他 IME/显示缩放及完整 M0 仍待验收，各 FL 实现状态和 catalog 基线不变。

配置与样式补充（2026-11-22）：FL-001 增加显式 TOML 模板／CLI 覆盖，FL-003 集中 UI design tokens；均保持实现中、未发布。[实际报告](testing/results/2026-11-22-m1-config-tokens.md)关联 ADR-0007/0008。

接入范围澄清（2026-11-22）：用户确认基础接入即自定义 CLI 命令拉起，沿用已实现的直接启动／TOML 模板。FL-001 实现和验收状态不变；真实 CLI 样本验证保留，下一实现切片推进 M1 最小会话元数据存储。

元数据局部实现补充（2026-11-22）：FL-005/011/013 增加 SQLite 与原生 Windows 局部证据，FL-011 进入实现中；339 项设计状态和完整 M0/M1 门槛保持不变。

pane 退出观测补充（2026-11-22）：FL-005/011/013 增加有来源的 pane 退出、未知退出码、重复观测去重与 schema v2 证据；各项保持实现中和未发布。

只读历史补充（2026-11-22）：FL-003/011/012/013 增加历史视图、控制与观察边界的局部证据；保持实现中、未发布，339 项设计状态不变。

M1 恢复补充（2026-11-22）：新增离线检查、完整快照和非覆盖恢复及实际进程强杀回归，FL-005/011/013/016 保持实现中。用户当前没有真实 agent，接入继续按自定义命令和工作目录配置化，真实 agent 兼容性不宣称已验证。

M1 恢复补充（2026-11-22）：按用户继续完成 M1 的授权实现 metadata check／backup／restore；用户当前没有真实 agent，通用命令与目录配置化作为当前实施重点，真实兼容性保留待测。各 FL 保持实现中，目录用例状态不变。

输出记录补充（2026-11-22）：通用 CLI 增加显式 record／离线 output，保存有限屏幕而非连续历史流；不添加 UI 常驻记录器或 Host，FL 状态与 339 项基线不变。

2026-11-22 产品方向更新：用户明确上游体验尽可能还原、Tab 主导航、agent 与普通 shell／CLI 共用终端输入。ADR-0014 部分替代 0001/0002 并扩展 0004；FL-018 从后置改为首版计划，其余相关条目保留实际实现状态。FR/FL/TC 编号保持稳定；测试预期更新但仍 designed/not_run。本次仅文档核验，见[变更报告](testing/results/2026-11-22-tab-terminal-direction.md)，不新增产品或 Windows 通过结论。

2026-11-22 终端传输切片：ADR-0015 固定 psmux 3.4.0 原生持久客户端适配，取得带样式／光标屏幕并支持指定 pane 输入、显式粘贴／提交、resize 与断开重连。FL-018 转为实现中，仅指后端代码；FL-001/002/005/006/012/015/016 保留实现中。两项限定 Windows 原生测试验证 fixture 和普通 PowerShell 的连续命令、未提交输入恢复；首轮样式段宽度失败与后续复验见[实际报告](testing/results/2026-11-22-native-terminal-transport.md)。TUI Tab、上游界面还原、焦点／IME／鼠标、A→B→A 和资源仍未完成，旧界面未改变，真实 agent 仍待测。

2026-11-23 Tab 工作区切片：ADR-0016 接入一个活动 psmux 客户端，恢复真实终端输入／光标和可见 Tab，增加焦点、串行写入与切换排空、关闭／重开、JSON 参数创建表单。普通 shell 的桌面 A→B→A、中文粘贴与显式 Enter、连续命令、UI 退出／重开及创建有局部证据；首次 Ctrl+V 驱动假设、尺寸观测路径错误、真实右边界帧拒绝和复验均保留。FL-001/002/003/004/005/006/012/015/016/018/019 仍为实现中；完整上游体验、IME、子程序鼠标、滚动、排序、资源和真实 agent 门槛未关闭。详见[执行报告](testing/results/2026-11-23-tab-workspaces.md)，339 项设计用例不改为通过，未发布。

2026-11-23 界面跟进：修复新建终端弹窗标签／提示行尾部背景穿透，沿用既有 surface token。43 个 Windows 顶层 UI 测试通过并有未编辑实机画面；FL-003/018/019 继续实现中，完整视觉对照、交互和资源门槛未关闭，见[局部修复报告](testing/results/2026-11-23-dialog-surface.md)。

2026-11-23 Tab 入口跟进：增加可点击新建／关闭及有界长标题，Windows 实际鼠标关闭后台／当前视图后原两条 Run 不变，列表重开恢复草稿，新建按钮只打开表单。46 项顶层原生 UI 测试和限定桌面流程见[报告](testing/results/2026-11-23-tab-controls.md)。FL-003/018/019 继续实现中；不扩成子程序鼠标、排序、IME 或资源验收。

2026-11-23 生命周期跟进：修复旧发现覆盖新创建 Run、发现早于启动结果造成重复视图两种时序；空工作区和失败视图使用管理焦点，断开后保留上次屏幕只读，不重放输入。51 个顶层 Windows UI 测试与限定真实 shell 流程见[报告](testing/results/2026-11-23-workspace-reconciliation.md)。FL-001/003/005/006/018 继续实现中；内存屏幕缓存不提升持久输出／对话恢复状态。

2026-11-23 布局交互跟进：恢复管理模式 5% 比例键、10%–90% 夹取及分隔符拖动，终端操作符原样传递；实际 shell 分别观测到 67／55／94 列，见[报告](testing/results/2026-11-23-workspace-split.md)。比例仅当前 UI 有效，未自动保存配置。FL-003/018/019 继续实现中；窄屏辅助布局、其他原体验与资源门槛仍开放。

2026-11-23 响应式跟进：管理焦点恢复上下／单列列表，返回终端展开原输入区域；隐藏时不主动刷新，切换期间暂缓焦点变化以保留目标输入。57 项 Windows 顶层 UI 测试及真实 63／49 列 shell 草稿恢复见[报告](testing/results/2026-11-23-workspace-responsive.md)。FL-003/018/019 继续实现中，完整视觉对照、IME、资源与发布门槛仍开放。

2026-11-23 列表鼠标跟进：宽屏／上下／单列列表共用渲染窗口命中，支持单击选择、Enter 和稳定 Session/Run 双击打开，防止连接拒绝后误交输入焦点。62 个 Windows 顶层 UI 测试及两条普通 shell 的真实鼠标、不同 PID 和草稿核对见[报告](testing/results/2026-11-23-workspace-list-mouse.md)。FL-003/018/019 继续实现中；列表密度、搜索、子程序鼠标／滚动和完整验收仍开放。

2026-11-23 基础 IME 跟进：当前 Tab 终端与新建表单取得 Microsoft 拼音真实候选／确认／取消证据，后端屏幕与独立输出证明预编辑、确认、命令显式提交的边界；直接 PowerShell 对照成功，产品代码未改。见[报告](testing/results/2026-11-23-ime-composition.md)。FL-002/003/012/016/018 继续实现中；其他 IME、语言切换键、候选中焦点切换、辅助 attach 与完整矩阵仍未验收，339 项设计状态不提升。

2026-11-23 滚动跟进：Tab 接入指定 pane 的原生滚轮／复制模式，显示历史偏移和原生提示、隐藏实时光标；列表滚轮独立导航，产品不另存历史。67 个 Windows 顶层 UI 测试、两轮实际滚轮和原 shell PID／草稿核对见[报告](testing/results/2026-11-23-workspace-scroll.md)。FL-002/003/012/015/016/018/019 保持实现中；完整搜索／选择复制、目标鼠标协议、资源预算和发布仍待验证，339 项目录状态不提升。

2026-11-23 资源复测：FL-003/006/015/016/018 增加新 Tab 的局部失败证据，仍为实现中、未发布。脚手架已按终端／管理焦点核验就绪与退出，UTC JSON 时间二次解析的 RED→GREEN 已完成；原生 run3 完成 5 个登记阶段／65 次快照后，因测量 ConPTY 中 F6 未确认管理焦点而失败，未发送 q。七次短探针保留特殊键丢失边界，根因尚未关闭；没有 5／10 会话或直接对照的新结果，不提升资源预算或验收状态。36 条精确映像路径清理审计及三项任务删除见[报告](testing/results/2026-11-23-tab-resources.md)。339 项设计状态不变。

2026-11-23 宿主分界与资源跟进：独立原始读取器定位本机系统 ConPTY／psmux 在 VT 模式丢 F6；仅为 measurement driver 显式选择固定 SDK 后，同一正式产品完成 7 场景、22 阶段、280 快照和 7 次正常清理。FL-003/006/015/016/018 增加[局部证据](testing/results/2026-11-23-tab-resource-host.md)，仍实现中、未发布。managed-5 idle 完整观察覆盖 0/12、managed-10 all-output 5/12 等缺口保留；SDK 不成为产品依赖，Windows 10／目标 agent、视觉、预算与长稳门槛不提升。117 项指纹前后一致，旧失败和 339 项 designed/not_run 状态保持。

2026-11-23 实际上游对照：FL-003/012/018/019 增加真实来源帧、Windows 前后构建、四组 RED→GREEN 与 82 项原生 UI 顶层结果；框／页脚行带和 v1→v2 外宽差异已修复。编码失败、缩放／连接拒绝及 49 列末格缺口全部保留，完整视觉接受仍开放。见[实际画面对照](testing/results/2026-11-23-upstream-visual-comparison.md)。

2026-11-23 Tab 排序：FL-003/004/012/018 增加本产品 Tab 拖动／键盘顺序调整及原目标输入隔离；不改变上游来源、终端托管或发布状态，见[报告](testing/results/2026-11-23-tab-order.md)。

2026-11-23 原生选择／搜索：FL-002/003/007/012/018/019 补充原 pane 语义入口、受限复制 UI 元数据、OSC52 与跨 Tab 串行事件；实际结果和剩余矩阵见[复制／搜索报告](testing/results/2026-11-23-native-copy-search.md)，339 项目录状态与发布门槛不提升。

2026-11-23 VT／宿主分界：FL-002/012/016/018/019 补充[实际桌面失败与原生对照](testing/results/2026-11-23-vt-host-boundary.md)。历史候选＋系统宿主的实际 Tab 全流程失败（缺四行及 α→NUL）；生命周期另记原身份与残存状态，不冒充完整通过。固定 SDK＋候选的直接严格探针通过，尚非产品接入或发布基线；各 FL 保持实现中／未发布，339 项设计状态不变。

2026-11-23 产品终端接入：FL-001/002/005/006/012/015/016/018/019 增加 [ADR-0019](adr/0019-explicit-windows-terminal-bundle.md) 的显式 Windows x64 固定开发 bundle、实际 server／DLL／宿主核验和失败拒绝。实际 Windows 10 上 10 个后端顶层＋6 子测试＋1 CLI 通过，同权限双 shell 桌面完成 86 动作／15 观测／13 次完整历史 capture，原身份、草稿、精确 Unicode 与重开通过；SSH→普通桌面的权限拒绝保留为兼容限制。详见[产品接入报告](testing/results/2026-11-23-terminal-bundle.md)。官方默认路径、完整视觉／真实 agent／新宿主资源及发布门槛不提升。

2026-11-23 本地搜索：FL-003/004/005/012/018/019 增加 [ADR-0020](adr/0020-local-session-search.md) 的管理 `/` 弹窗、固定上游布局／配色与 Unicode 容错排序；查询不进终端，发现重排保留选择，Run 替换清除选择后再明确重选。Windows 最终 101 顶层／268 含子测试通过；三条普通 shell 的 102 动作完整流程与最终样式 27 动作分别留证，原身份／草稿、120／63／49 列和精确 Enter 边界均核对，见[报告](testing/results/2026-11-23-session-search.md)。保持实现中／未发布，完整视觉、分组／重命名、真实 agent 与资源门槛不提升。

2026-11-23 组重命名跟进：ADR-0023 补充沿来源的组标题 r／名称预填／末尾光标，SQLite v4 不变。改名保留 Group ID、父组／顺序／目录、子组和成员版本，默认组可改显示名；完整组快照与版本拒绝同级冲突／ABA，回执按版本合并。实际本机、Windows 原生和桌面结果分别见[报告](testing/results/2026-11-23-group-rename.md)；删除／重排、完整体验与发布仍开放，相关 FL 保持实现中。

2026-11-23 同级组排序：沿 ADR-0023 的来源 Shift/Ctrl+↑↓、K/J、+/- 调整组标题顺序并保存，跳过展开子树，默认组固定根首位。完整兄弟快照 CAS、有限 ordinal 归一化、稳定选择／折叠和异步退出屏障接入；失败不重放。实际本机、Windows 原生与双 shell 结果见[报告](testing/results/2026-11-23-group-order.md)。会话行手动排序、组删除／收纳及完整上游／发布仍开放，相关 FL 保持实现中。

2026-11-23 删除组：FL-003/004/005/011/012/013/018/019 按 [ADR-0024](adr/0024-group-removal-and-member-preservation.md) 接入组标题 d 的来源确认、默认取消／默认组保护、只读完整影响预览与事务成员收纳。包含历史逻辑成员，组树／成员变化拒绝旧预览，保留原 Tab、Run、终端和输出；仅清理已删组折叠。真实事务、Windows 原生及双 shell 桌面结果见[报告](testing/results/2026-11-23-group-removal.md)。会话手动排序、完整上游接受、真实 agent 和发布仍开放，相关 FL 保持实现中；339 项设计目录状态不提升。

2026-11-23 整体还原跟进：FL-003/012/018/019 增加[22 项差异清单](design/UI_PARITY_AUDIT.md)，按来源／产品／证据／缺口分别记账。帮助从不可滚动整页改为固定来源五键／全部居中框、真实行滚动与只消费一次的关闭键；来源末页多行与实际截图背景穿透分别经 RED→GREEN 修正。原生和双 shell 桌面、修复前后原图及未决范围见[报告](testing/results/2026-11-23-help-parity.md)。没有新依赖／元数据结构或终端所有权变化；整体视觉、其他清单项、真实 agent 与发布继续开放，各 FL 保持实现中／未发布，339 项设计状态不提升。

2026-11-24 长字段：新建四字段、会话／组改名、分组名称／目录和搜索共用尺寸重算；为真实光标预留一格，固定 Bubbles 2.2.2 的 SetWidth 不刷新滚动窗口问题由保留逻辑位置的重算适配。keycap 显示使用整 grapheme 与 x/ansi 单元格宽度，光标仍对应原 rune 插入位置，不改 Value、业务验证、终端输入或依赖。实际模型／Windows 原生及隔离 ConPTY 结果见[报告](testing/results/2026-11-24-long-fields.md)；本轮没有新的 Windows Terminal 桌面／IME 或整体视觉接受，U16/U19 等仍开放。各 FL 保持实现中／未发布，339 项设计基线不因本轮局部结果升级。

2026-11-24 会话排序：[ADR-0025](adr/0025-persistent-session-order.md) 接入同组会话的 Shift/Ctrl+↑↓、K/J、+/-，SQLite v5 独立位置／版本及按组流式快照摘要，保留 Tab／原 Run 和输入。旧 v1–v4 事务迁移、只读检查／快照恢复与异步退出屏障单独验证；ui.toml 仍 v3。实际范围见[报告](testing/results/2026-11-24-session-order.md)，整体上游接受、真实 agent、输入／资源及发布门槛不提升。各 FL 保持实现中／未发布；339 个 catalog 用例保留设计基线。

2026-11-24 显式停止：FL-002/004/005/006/011/012/013/018/019 按 [ADR-0026](adr/0026-explicit-session-stop.md) 接入 Session 行 d、默认取消、输入排空、原目标／名称复核、单次提交与结果不确定提示，保留 Tab 和历史；来源确认框与产品模型实际证据见[报告](testing/results/2026-11-24-session-stop.md)。原生复验授权和执行状态单列，全部能力仍实现中／未发布，不升级为完整停止策略或目标 agent 验收。

2026-11-24 比例持久化：FL-002/003/012/013/018/019 按 [ADR-0027](adr/0027-persistent-workspace-split.md) 接入 ui.toml v4 自动（0）／手动（10–90）占比，键即时保存、拖动结束一次保存；丢失松开后沿固定来源收尾，不把运动预览夹带进其他偏好。新旧回执／整份串行写入、失败回滚与退出等待、跨加载及旧版拒读的本地证据见[报告](testing/results/2026-11-24-split-preferences.md)。Windows／完整桌面／真实 agent／资源及发布仍开放，所有功能状态维持实现中。

2026-11-24 长卡片：FL-003/004/005/012/016/018/019 按 ADR-0014/0016 修正卡片标题空尾裁切、元信息独立省略号及实际 executable 文件名，保留其他标签／冲突身份提示与原路径。固定源八组文字裁切／换行合同、180 张 Unicode 卡片背景／宽度及四密度缩放点击的本地结果见[报告](testing/results/2026-11-24-long-cards.md)；归一化文本不是原始全帧或 RGB 一致，Windows 本轮仍未执行。状态仍实现中／未发布，完整体验、真实 agent 和资源门槛继续开放。

2026-11-24 可见页复制：FL-002/003/005/007/012/013/016/018/019 按 [ADR-0028](adr/0028-explicit-visible-pane-copy.md) 接入管理 V 的所选原 pane 新鲜只读捕获、来源规范化及既有 OSC52 提交通道；不使用 UI 缓存或历史，不写子程序／元数据。2 MiB 原捕获／64 KiB payload 防御上限、目标后验与排队重核、C1 兼容、独立完成令牌和单次有界串行复制的实际局部证据见[报告](testing/results/2026-11-24-visible-copy.md)。真实 Tea 输出不是系统剪贴板已保存，Windows 本轮未执行，各项既有状态保持，均未发布。

2026-11-24 原生复制鼠标：FL-002/003/005/012/013/016/018/019 按 [ADR-0029](adr/0029-native-copy-pointer-gestures.md) 接入原生模式左按／拖／释放、原 pane 内容坐标及有界 FIFO，跨控件手势归属与失效取消沿[报告](testing/results/2026-11-24-copy-pointer.md)记账；尺寸恢复不重启旧手势，模式帧不视为锁。Windows、实体鼠标、系统剪贴板、正常终端直接拖选与程序鼠标仍开放，状态保持实现中／未发布。

2026-11-24 直接拖选：FL-002/003/005/012/013/016/018/019 按 [ADR-0030](adr/0030-direct-terminal-drag-selection.md) 接入实时终端原锚点与首次运动交接、原生复制和 FIFO；单击不进入原生模式，模式观察和队列写入分别记账。实际本地合同／模型见[报告](testing/results/2026-11-24-direct-drag.md)，首次运动冻结与来源客户端不同，程序鼠标尚未接入，实体鼠标、原生后端与系统剪贴板未执行，状态仍实现中／未发布。

2026-11-24 程序左键：FL-002/003/005/012/013/016/018/019 按 [ADR-0031](adr/0031-program-left-mouse-routing.md) 接入实时程序鼠标左键、原目标有界释放和队列保留位；原生选择／直接拖选保持。原模式／几何失效不合成释放并显示未知，实际证据见[报告](testing/results/2026-11-24-program-mouse.md)。真实程序、VT／Win32、其他按钮／修饰／悬停、实体鼠标和完整接受开放，状态仍实现中／未发布。

2026-11-24 暗／亮主题：FL-003/012/013/016/018/019 按 [ADR-0032](adr/0032-persisted-dark-light-ui-themes.md) 接主题／密度两行设置、固定暗／亮配色、ui.toml v5 和串行成功后应用。v1–v4 只读及旧源码拒读、实际 20 色／120 模型帧和竞争／失败证据见[报告](testing/results/2026-11-24-themes.md)；保持原终端属性与身份。System、完整设置／来源帧、Windows 视觉恢复及完整接受开放，状态仍实现中／未发布。

2026-11-24 System：FL-003/012/013/015/016/018/019 按 [ADR-0033](adr/0033-observed-system-ui-theme.md) 接合法终端声明优先与 Windows 应用主题只读事件观察、ui.toml v6 保存选择、未知保留／首次 Dark、设置 r 重试。旧 v1–v5 只读／显式升级与旧源码拒绝 v6、观察阶段串行关闭、旧／重复回执、输入上下文及 180 合成帧见[实际报告](testing/results/2026-11-24-system-theme.md)。原生 Windows 通知／清理与桌面视觉未执行，完整设置、真实 agent、全部还原和发布不提升；339 catalog 仍 designed/not_run。

2026-11-24 页脚模式：FL-003/012/013/016/018/019 按 [ADR-0034](adr/0034-configured-footer-modes.md) 接配置 full／compact／minimal／curated，默认 full 保留宽度分级，其他模式保持通用终端提示边界。ui.toml v7 的 footer 经 CLI／整份保存保留；旧读写拒绝、112 个合成帧、来源及产品各 144 个参考状态、7 个归一化样本和 6 组精确样式对照见[报告](testing/results/2026-11-24-footer-modes.md)。3 组 RGB 输出差异保留；40 项来源设置盘点见[审计](design/SETTINGS_PARITY_AUDIT.md)。Windows 原生／桌面与完整源体验不提升，状态仍实现中／未发布。

2026-11-24 显示配色：FL-003/012/016/018/019 按 [ADR-0035](adr/0035-pinned-source-display-colors.md) 用 token 局部显示副本恢复固定来源的两个不同 TrueColor 角色，作者 20 色、Session/Run 与原终端 RGB／索引颜色不变。前轮 3 组差异已由[本轮 20 配色／6 组合精确对照](testing/results/2026-11-24-source-colors.md)局部关闭，无 RGB 容差；前轮失败档案保留。Go 检查通过与 Windows 交叉构建分列，真实 Windows／16／256 色／完整视觉及发布不提升。

2026-11-24 颜色能力：FL-003/012/016/018/019 按 [ADR-0036](adr/0036-framework-color-profile-display.md) 接框架能力与有限显示副本，TrueColor／256／16／无色的[120 固定角色与真实渲染器输出](testing/results/2026-11-24-color-profiles.md)全部匹配；前轮 23/30、11/30、0/30 的有限模式差异分别保留。作者 tokens／原终端属性／Run 和输入不改，初始有限模式不请求 RGB 默认色，复位包不当作实际恢复。仅已有 colorprofile v0.4.3 改直接声明；版本／go.sum 不变。Windows 与完整体验／发布状态不提升。

2026-11-24 目录建议：FL-001/FL-002/FL-003/FL-012/FL-013/FL-015/FL-016/FL-018/FL-019 按 [ADR-0037](adr/0037-directory-pickers-and-bounded-recents.md) 接入新建／创建分组的独立选择语义、显式 Tab 完成、异步单扫描及按 backend scope 隔离的 recent-dirs TOML v1（20 条）。只在明确成功启动后写提示，坏文件拒绝覆盖，缓存失败不改变启动回执。固定上游 48 组件状态、产品 128 个模型帧及 80 项候选文字样式对照见[报告](testing/results/2026-11-24-directory-pickers.md)；Windows 原生、实体输入／UNC／IME／字体、完整上游及用户视觉接受仍未执行。ui.toml v7／SQLite v5 不变，所有相关 FL 保持实现中／未发布，339 项 designed/not_run 不提升。

2026-11-24 程序鼠标扩展：FL-002/FL-003/FL-005/FL-012/FL-013/FL-015/FL-016/FL-018/FL-019 按 [ADR-0038](adr/0038-program-mouse-buttons-and-motion.md) 增加三按钮／Shift-Alt-Ctrl、锁定状态归一化、原手势单次释放和有界无修饰悬停。73 个有效 wire 事件／12 个拒绝项、24 个 UI 组合、原 Run／压力／旧回执与复制选区回归见[报告](testing/results/2026-11-24-program-mouse-buttons.md)；这是 Go 内存流及模型，不是原生后端或实体鼠标。修饰悬停、多按钮和弦、固定后台 Win32 record bypass、实际程序／agent／IME／视觉和发布门槛保持开放。依赖／tokens／存储不变，所有相关 FL 保持实现中／未发布，339 项设计执行状态不提升。

2026-11-24 新建环境覆盖：FL-001/FL-002/FL-003/FL-012/FL-013/FL-016/FL-018/FL-019 按 [ADR-0039](adr/0039-launch-dialog-environment-overrides.md) 将已有 executable/args/cwd/env 合同补齐到通用新建表单，新增临时 JSON 环境数组，取消／重开不记忆；空白继承、值保持字面，父环境／偏好／模板不改。错误摘要不回显覆盖值，保留已知字段定位及未知 Session/Run 的不重试规则。两轮行为／字段定位 RED→GREEN、64 个模型帧、长字段和全量检查见[报告](testing/results/2026-11-24-launch-environment.md)；真实子进程及 Windows／agent／完整视觉仍待验。ui.toml v7／SQLite v5／配置 v1 与依赖／tokens 不变，各 FL 保持实现中／未发布，339 项目录状态不提升。

2026-11-24 当前产物核对：只读 SSH 对六个明确任务文件名取存在性／哈希，当前产品及 UI／Session 测试不存在，现存 asd.exe 与候选哈希不同；完整[观察记录](testing/results/2026-11-24-current-windows-inventory.md)和[待授权复验包](testing/WINDOWS_CURRENT_UI_REVIEW.md)单列。没有上传、产品／测试或桌面执行，各 FL 和 339 项设计状态不变；来源同尺寸视觉、原生输入／真实 agent 仍待验。


2026-11-24 授权后原生复验：FL-001/002/003/004/005/006/012/013/015/016/018/019 增加[当前构建实际报告](testing/results/2026-11-24-current-ui-native.md)。无效 Windows 目录测试前置修正，异步 exact Tab 丢后续 argv／Env／创建的产品 bug 经 RED→GREEN 修复；原生 run2 的 288 UI／9 Session 顶层测试无失败／skip。隔离 ConPTY run6 的三 shell、五字段环境、Tab 草稿隔离、停止／历史重开通过；45 事件／16 帧、7 原进程正常结束。此前五次脚本失败及停止并发只读发现错误保留，真实桌面／完整视觉另验，所有 FL 保持实现中／未发布，339 项 designed/not_run 不提升。


2026-11-24 当前桌面补充：同一修复构建完成 [Windows Terminal 实际复验](testing/results/2026-11-24-current-ui-desktop.md)，60 事件／15 画面，双 shell 原 Run／PID／FILETIME 与未提交草稿在 UI 退出重开后保留，显式命令各一次并有连续中文输出；Dark／Light／System、五字段及宽／上下管理布局留原图。8 原身份结束、0 强制结束、三任务精确清理。真实五字段环境在[隔离终端](testing/results/2026-11-24-current-ui-native.md)由独立子进程证明；前序失败保留，不扩大为完整来源视觉、System 动态通知、鼠标／IME／真实 agent 或发布接受，状态仍实现中／未发布。


2026-11-24 当前管理／输入跟进：FL-002/003/004/005/012/013/015/016/018/019 的[实际报告](testing/results/2026-11-24-current-ui-followup.md)记录改名后旧顺序的 RED→GREEN 修复、289 UI原生顶层结果、45事件改名／排序／关重开及38事件真实中文IME。程序VT九组正确；Shift为宿主保留，Win32原始序列严格0/9，存在性脚本passed已撤回接受解释。直接对照与测试观察器42GiB孤儿进程的精确回收分别留证，不计为产品预算。单通道候选按提议ADR-0040仅本地准备，新增后端待授权／原生实测；实体硬件、真实agent与完整源视觉／发布仍开放，339设计状态和各FL实现中／未发布不提升。

2026-11-25 单通道鼠标：FL-002/003/005/012/015/016/018/019 按已接受开发候选 ADR-0040，采用显式目录 profile 的新固定哈希与单通道变量。[实际原生复验](testing/results/2026-11-25-single-mouse-channel.md)有 Win32 严格9/9、VT严格9/9及hover、wheel单次方向2/2和4项Windows后端PASS／0FAIL／0SKIP；旧系统宿主错误及首轮脚手架失败保留。默认后端／安装器不改，旧远端产物保留。实体硬件、混合读取器、真实agent、资源及完整兼容／发布仍开放，各FL实现中／未发布与339设计状态不提升。

2026-11-25 本机体验交付：FL-001/002/012/016/018/019 的已测开发产物整理到Windows桌面，附固定runtime、启动入口、使用说明与校验ZIP；最终解压目录有两个真实PowerShell和实际就绪画面。见[交付记录](testing/results/2026-11-25-personal-alpha-handoff.md)。仅本机已有宿主组合，数据隔离、窗口和会话主动留给用户，未公开发布；完整发行物许可、真实agent、资源及兼容门槛不提升。

2026-11-25 用户样式反馈：FL-003/012/016/018 按 [ADR-0041](adr/0041-minimal-workspace-and-iterm-appearance.md)移除重复可视Tab条／顶部标题／内容框和常驻底栏，侧栏唯一可见导航、逻辑Tab及输入身份保留；Dark 黑底灰字，提示按底边hover显示且不resize。4项边界／鼠标测试、Windows UI 293 PASS／0FAIL／0SKIP及同窗实际hover/leave、3原Run与2原shell身份保持见[报告](testing/results/2026-11-25-minimal-workspace.md)。当前专属profile使用Consolas10，同款Meslo未生效且系统安装待答复；真实agent、完整输入／DPI／资源／发布不提升，339设计状态不改。

2026-11-25 Alpha 实验性预发布：用户明确授权将当前样式版上传 GitHub Release；沿用 7691a2b 已测 Go 产物，便携包排除本机宿主路径／profile／个人字体／运行数据，带固定实验运行库与中文说明。独立 Windows 中文空格目录解压、237 负载哈希、真实 shell 启动／预览／显式停止通过，未重跑前轮 293 UI 测试。v0.1.0-alpha.1 已于 02:58:24 UTC 公开，四附件匿名下载哈希一致；实际发布链接与附件核对见[Alpha 报告](testing/results/2026-11-25-alpha-release.md)；实验性预发布不提升各 FL 整体验收、catalog 或稳定版状态。

2026-11-25 分割线弱化：FL-003/012/018 按 ADR-0041 用户补充决定取消工作区焦点／悬停／拖动的高亮颜色，统一 border 灰度，上下各空两行。保留分隔列宽、终端几何、原输入和拖动命中，极短窗不绘制线条。局部 RED→GREEN 与本机验证见[报告](testing/results/2026-11-25-quiet-divider.md)；未更新公开 exe，Windows 实机视觉及既有切换退出问题均未验证，整体验收和 339 项设计状态不提升。

2026-11-26 导航外观：FL-003/012/018 按 ADR-0041 去掉工作区顶部总标题，导航与内容首行对齐；选中三角改为行背景色，活动内容所属会话使用独立蓝灰底。点击／滚轮同步取消标题偏移。仅相关模型／渲染检查，见[报告](testing/results/2026-11-26-navigation-appearance.md)；Windows 视觉与公开 exe 未更新，各 FL 与 catalog 状态不提升。

2026-11-26 导航第二轮：FL-003/012/018 按 ADR-0041 统一固定文案英文、去组序号与焦点缩进跳动，增加组／卡片留白及字重颜色层级，移除普通 hover 提示和示例 shell 启动介绍。仅[相关局部检查](testing/results/2026-11-26-navigation-refinement.md)，Windows 交付另记；用户名称与终端正文保持原文，339 目录状态不提升。

2026-11-26 默认宿主／直接新建：FL-001/002/003/012/013/016/018 按 ADR-0042 增加 Windows Terminal 默认交接、独立最近成功配置与 n 直接创建、Ctrl+S 侧栏显隐及明确管理选中反馈。默认模板只读、失败／不确定不重试，原身份／输入保持。实际[局部执行与交付报告](testing/results/2026-11-26-direct-create-focus.md)分别记录，不提升完整验收或 339 目录状态。

2026-11-26 留白／快捷键：FL-003/004/012/016/018 按 ADR-0043 统一两侧／顶部留白与所有输入坐标，管理底栏固定一行，F2 绑定活动／选中目标，Alt+J/K 复用原视图切换与 FIFO。[相关局部检查与 Windows 交付](testing/results/2026-11-26-workspace-spacing-controls.md)记录最终原生 14 项通过和有界 A/B/A、F2 取消、共享留白／管理底栏实机验证，保留观察器失败与安全恢复；旧退出问题未复现不称已修复，339 目录状态保持。

2026-11-26 改名模式恢复：FL-003/004/012/016/018 按 ADR-0044 在改名排空输入前保留原焦点／侧栏状态，保存成功或取消后恢复。Alt+J/K 保持原模式，避免继承 F2 遗留管理焦点；[局部复现及交付](testing/results/2026-11-26-shortcut-focus.md)分别记录，其他断连／输入及整体验收保持开放。

2026-11-26 后端通信边界修正：按用户澄清与 ADR-0046，撤销前端 m／确认窗和 UI 消息动作，大写 M 仍是 Move；CLI 增加 deliver 与 send --deliver，复用原生 one-shot send-paste 和处理屏障，无 TUI 依赖、尺寸变化或自动 Enter。[执行报告](testing/results/2026-11-26-headless-messaging.md)单列；稳定性专项继续暂缓。

2026-11-26 消息接口验证：用户授权在没有真实 agent 时先做模拟，FL-008/010/013 增加可控 CLI、16 消费者／同一请求单次写入、数据库写锁、五个实际工作进程中断点及认证／回执超时的[局部证据](testing/results/2026-11-26-messaging-contract.md)。复用既有 fixture 与 SQLite，生产接口／前端不变；不将模拟日志作为 agent 接收／完成依据，也不提升整项实现或发布接受状态。

2026-11-26 Agent 接入资料：新增[CLI 接口参考](AGENT_API.md)，逐项对照当前参数、JSON、作用域、退出码、幂等与超时恢复，并提供 PowerShell 示例；reply／reply_to 标记未实现，后续随接口补齐。此为文档交付，不增加功能或原生执行通过数。

2026-11-26 结构化回复：按 ADR-0047 增加 agent-bind、inbox、reply、replies，原 Run 委派凭据、来源重验与单结果幂等，SQLite v7。既有投递状态不变；inbox 不领取或执行任务。实现及两个独立模拟进程的证据见[报告](testing/results/2026-11-26-structured-replies.md)，接口参数与示例见[接入参考](AGENT_API.md)；真实 agent、完成声明、自动消费及整体验收保持开放。

2026-11-26 处理归属：按 ADR-0048 增加 claim／renew／claim-status 和私有领取密钥；inbox 收窄为未领取的 queued，新 reply 必须带 --claim-file，领取和保存结果原子封存。恢复回执不再次授权执行，租约不确定不自动接管；终端投递与结构化领取同库互斥。当前 SQLite v8，实际竞争／终止及迁移证据见[领取报告](testing/results/2026-11-26-task-claims.md)，参数与开发版接入调整见[接口参考](AGENT_API.md)。这是 FL-009 自动消费的基础，不宣布自动消费者／Host、真实 agent 或完整接受完成。

2026-11-26 桌宠阻塞联动：FL-020 按用户澄清与 [ADR-0051](adr/0051-pet-existing-blocking-reminders.md)，显式 --pet 消费既有工作台快照；WAIT 数量／LINK 未知、原 ID／版本导航、查看仍 pending、隐藏更新与 UI 退出取消，不新增 Agent 接入或数据库。实际范围见[局部报告](testing/results/2026-11-26-pet-blocking.md)；Windows Terminal 精确前台选择、实体鼠标／多屏、资源与完整接受仍开放。

2026-11-26 外置 Markdown：FL-012/016/018 按 [ADR-0052](adr/0052-open-external-markdown-documents.md)加入终端 Ctrl+单击本地文件引用、单元格坐标、原 pane 目录查询与 Windows 默认关联；不注入终端输入。实现和[实际报告](testing/results/2026-11-26-external-markdown.md)分别记录，动态 shell 目录、实体鼠标／默认阅读器桌面和完整接受仍开放，339 项设计执行状态不提升。

2026-11-26 Windows 集成：FL-012/016/018/020 按 [ADR-0053](adr/0053-windows-workflow-and-explicit-system-editor.md)，新增每工作台 --document-app system-notepad，保持默认关联；[R5 实际桌面与日常交付](testing/results/2026-11-26-integrated-desktop.md)通过原表单／点猫／真实文档／切回原窗／显式选择／UI 关闭重开及外部编辑器存活。日常快捷方式已更新；首次安装超时后的数据库恢复竞争造成四条分组修订缺失，留存原件、独立修复后六条原历史与 Run 一致，不将原失败改记成功。自动升级回退、真实 Agent、多 Tab、资源及完整接受保持开放。

2026-11-26 桌宠交互修复：FL-016/020 按 [ADR-0054](adr/0054-pet-workbench-restore-and-blink-anchor.md)补齐空闲／未知／不可达时仅恢复原窗口，待办仍严格重验；修复闭眼素材横向偏移，保留眨眼。23 项 Windows 定向检查与独立记事本／最小化／原草稿桌面通过，准确交付范围见[报告](testing/results/2026-11-26-pet-interaction.md)，不关闭多 Tab／实体输入／资源／发布门槛。

2026-11-26 桌宠碎片修正：同 ADR-0054，在两张蜷卧缓存中清除主体之外分离的图像行段，移除猫与名字之间随眨眼跳动的小点；主体位置、眨眼和点击路径保持。四档 DPI／race 与六项 Windows 原生定向检查见[补充报告](testing/results/2026-11-26-pet-fragment.md)，日常入口与实际进程替换分别记账。

2026-11-27 工作台入口：FL-001/006/016/020 按 [ADR-0055](adr/0055-scoped-workbench-instance-and-owned-window.md)加入当前用户／登录会话／数据作用域单实例、专属 Terminal 标识绑定及有界恢复消息。16 项最终原生定向检查、共用同一 Terminal 进程的两个隔离窗口与正常／受控崩溃重开流程通过；实际桌面与交付范围见[报告](testing/results/2026-11-26-workbench-instance.md)，M3 Host／额外原生 Tab／资源与完整发布不在此接受。

2026-11-27 有界待办中心：FL-020/012/015/016 按 [ADR-0056](adr/0056-bounded-attention-center-and-snooze.md)复用至多 256 条快照，增加 Alt+A／管理 t、All/Due/Snoozed；s/S 暂停 10/30 分钟与 u 恢复。SQLite v10 独立提醒修订，暂停仍 pending，阻止自动投递／新领取。见[报告](testing/results/2026-11-27-attention-center.md)；真实 Agent、全局免打扰、后台提醒与整体资源仍开放。各项保持实现中／未发布，339 项设计状态不提升。

2026-11-27 FL-020补模拟：[故障报告](testing/results/2026-11-27-simulated-attention.md)，含重复/旧事件、注入断连、重开与异常退出；不是品牌或整体验收。

FL-012/015/018：ADR-0057 有界页变化标识，静默不代表 ready；见[验证](testing/results/2026-11-27-activity.md)。资源/桌面另验。

2026-11-27 FL-012/015/018：快捷键配置v1及导航复验见[报告](testing/results/2026-11-27-keybindings.md)，固定模态键/整体资源与发布仍开放。

2026-11-27 FL-012/018：卡片改观测程序名，启动Command保持；见[报告](testing/results/2026-11-27-program-label.md)。

2026-11-27 FL-012/015/018：按 ADR-0057 修复选中组标题偏移、活动颜色及布局重排误判；[局部验证](testing/results/2026-11-27-selection-activity.md)保留原生观察器失败和最终通过，不提升完整接受。

2026-11-27 FL-012/015/018：ADR-0057 补空闲指示抗瞬时采样失败、十五秒鲜度及轮换首目标，改用单格实心圆／点状动画；[定向报告](testing/results/2026-11-27-idle-flicker.md)记录六项原生通过与受控字形对照，不提升整体接受。

2026-11-27 FL-012/015/018：按 [ADR-0062](adr/0062-bounded-warm-session-switch.md)加入四份／512 KiB 总计费有界末帧、连接优先与首屏原子提交，合并重复 attach 查询且保留控制身份检查；[实际报告](testing/results/2026-11-27-warm-session-switch.md)记录证据，不提升整体资源或发布接受。

2026-11-27 FL-001/002/012/018：[旧示例清理](testing/results/2026-11-27-example-session-cleanup.md)移除另一旧测试作用域中的三条 fixture，会话列表归零、两个活动 fixture 退出，日常身份集合保持。当前产品不内置这些名称；此次为运行数据维护，不提升功能／发布接受。

2026-11-27 FL-001/002/012/016：新增[配置与 Agent 接入说明](CONFIGURATION.md)及 docs/examples，统一 README、接手索引与 API 入口。说明实际 scope／文件版本／默认和最近配置优先，以及批量读取器兼容缺口；只更新文档，验证见[记录](testing/results/2026-11-27-configuration-guide.md)，不计新功能或发布接受。

2026-11-27 FL-001/002/011/013：按 [ADR-0063](adr/0063-agent-recovery-declaration-v1.md)定义 Agent 自报原生对话 ID 与恢复启动描述的可选 v1 JSON 合同，附 Schema、填写说明与示例；[离线验证](testing/results/2026-11-27-agent-recovery-contract.md)仅核对文件合同。配置导入、逐 Session 持久化、新 Run 执行和真实历史恢复仍未实现，不提升功能或发布接受。

2026-11-27 FL-001/002/011/013：按 [ADR-0064](adr/0064-explicit-agent-recovery-execution.md)接通可选 v1 声明登记／查询、显式恢复与回执 CLI。SQLite v11 每 Run 启动快照与同 Session 新 Run、独立凭据、修订／未知启动屏障；[局部执行报告](testing/results/2026-11-27-agent-recovery-execution.md)分别记录本机、Windows 合成 Agent 与失败轮。真实 Agent、电脑重启、管理 UI 恢复、资源与整体接受继续开放，不把配置或 Agent 自报当作上下文完整证明。

2026-11-27 FL-020：按 [ADR-0065](adr/0065-pet-free-label-and-no-unknown-badge.md)将桌宠空闲文案改为 FREE，LINK 去掉右上角减号／底色角标，保留 !／? 与内部提醒状态。[定向验证](testing/results/2026-11-27-pet-free-label.md)与本机预览单列，不计真实 Windows 桌面或整体验收。

2026-11-27 FL-001/012/015/018/020：按 [ADR-0066](adr/0066-revalidate-incomplete-terminal-discovery.md)处理 psmux 成功枚举临时漏列：有界原身份补查，列表缺席不切断健康原连接。[实际报告](testing/results/2026-11-27-idle-discovery.md)区分 Windows 真实漏列、模型错误注入和仪器变体；完整用户现场／真实 Agent、长期资源与发布仍开放。

2026-11-27 FL-012/015/018：按 [ADR-0067](adr/0067-five-session-warm-return-and-partial-activity.md)修复五会话先保存导致目标末帧被淘汰及全批 epoch 丢弃有效 peer 样本；[模型与原生后端回归](testing/results/2026-11-27-five-session-switch.md)独立记录，保留原缓存／采样边界，不提升整体验收。

2026-11-28 FL-012/015/018：ADR-0067 的正式 Windows 日常镜像已切换至 5f5e6d3；[交付复核](testing/results/2026-11-27-five-session-switch.md)保留首次等待超时、后续已有窗口核验、严格状态统计和清理。原六条元数据身份保留，前后 live／配置哈希未完整落盘的限制明确保留，不提升长期资源或整体验收。

2026-11-28 FL-012/013/015/016/017：按 [ADR-0068](adr/0068-bounded-workbench-diagnostics.md)接入管理 D 诊断、连接／发现耗时和失败分类、四槽主动导出；128 条内存观察与固定字段白名单，不存正文／原始错误／命令／凭据。[实际报告](testing/results/2026-11-28-diagnostics.md)记录局部测试与原生范围，保持完整接受／发布门槛。

2026-11-28 FL-001/002/011/013/018：按 [ADR-0069](adr/0069-explicit-recovery-center.md)加入管理 R 恢复中心，独立接回原终端／复用完整启动新建 Session／显式 Agent 恢复。默认取消、旧 Run 已结束确认、修订与身份复核、不确定结果不重试，最多 32 个独立私有交接目录；[实际证据](testing/results/2026-11-28-recovery-center.md)与真实 Agent／实体桌面／资源验收分列。

2026-11-28 FL-012/013/015/018：正式源码 44aa154、modified=false 的 Windows 日常镜像已交付；最终原生 CLI 2／UI 13 顶层通过，两个临时任务清理，6 条身份投影和配置哈希前后相等。单次 manager 工作集约 42 MiB／私有约 61 MiB，不计完整进程树或长期预算。[交付及未验证边界](testing/results/2026-11-28-diagnostics.md#最终正式镜像与日常交付)保持与模型／合成 Agent 证据分列。

2026-11-28 FL-016/017/018：按 [ADR-0070](adr/0070-explicit-portable-update-and-rollback.md)实施同状态格式／固定运行库的显式便携 update CLI：下载双重校验、三程序槽、固定捕获与轮转备份、入口切换／程序回退和中断 repair。无常驻更新进程，不自动关闭 UI／启动程序／恢复数据库或发布资产；[操作与发布合同](UPDATES.md)区分历史包和真实验证范围。

2026-11-28 FL-016/017/018：ADR-0070 源码 db63c5a 的 clean Windows 镜像已交付日常入口；原生更新包 17／实例门禁 1／CLI 3 顶层通过，覆盖实际 v11 备份、切换／数据保留回退及一个刻意结束 updater 的修复。HTTP 提供方受控、实体桌面和公网发布仍分开；日常本轮七条身份与配置哈希保持，单次 manager 私有约 61 MiB。[正式执行／交付](testing/results/2026-11-28-portable-update.md#正式-windows-执行与首版交付)保留限制和清理，不提升完整发布接受。

2026-11-28 FL-016/018：按 [ADR-0071](adr/0071-native-terminal-default-profile.md)将日常便携宿主原生“＋”默认项从旧测试启动页改为普通英文 Terminal，保留原产品 profile 与窗口按钮。[原生新建验证](testing/results/2026-11-28-native-terminal-default.md)观察到实际 Terminal Tab 与普通 shell，输入时间戳变化后保留新标签，未宣称关闭流程通过；原 manager 身份保持。只维护本机宿主设置，不计产品／安装器／公开包新功能或完整接受。

2026-11-28 FL-001/016/017/018/019：按 [ADR-0072](adr/0072-reproducible-windows-portable-delivery.md)准备可重建便携包，加入固定 launcher、相对宿主路径与统一 CLI 缺省作用域，英文空工作区不自动创建示例。离线打包器校验干净构建／模块许可／runtime／官方宿主并附 update 合同；实现、实际 Windows 和公开发布状态见[交付报告](testing/results/2026-11-28-windows-portable-delivery.md)，完整发布接受不提升。

2026-11-28 同轮最终候选沿用 clean f89444c Go 字节，纯打包修正完整宿主色表。Windows updater 19／CLI 4 顶层通过，实际英文空首开、默认系统 shell、两夹具输入与 Alt+J/K、原 Run 重开、原生“＋”打开／关闭通过；32 阶段安全续跑与原失败分别保留。一次 list 失败与一个空 OpenConsole 残留为 STAB-008／009，后者精确回收单列；不提升完整资源或发布接受。

2026-11-28 发现发布边界：FL-001/004/005/013/018 按 [ADR-0073](adr/0073-live-discovery-publication-boundary.md)区分未发布的新后端目标与非空损坏记录，保留旧身份丢失及所有目标操作守卫，不增加重试／Host／新存储。Windows 五次新建／三十次并发读取从三次失败到零失败，真实发布边界 RED→GREEN；[实际证据](testing/results/2026-11-28-release-blockers.md)区分诊断字节与尚未替换的 Alpha 2 草稿。STAB-009 宿主生命周期独立留存，各 FL 实现／接受状态不提升。

2026-11-28 指令片段：FL-002/012/015/018 按 [ADR-0074](adr/0074-bounded-instruction-snippets.md)增加 F7 可配置入口、全局／当前 pane 目录的项目 TOML、来源区分和两步预览／原 FIFO 粘贴。只读、每文件 64 项／256 KiB、正文 4096 字节、单加载在途，关闭释放；不自动展开或添加 Enter。模型／原生／资源范围见[实际报告](testing/results/2026-11-28-instruction-snippets.md)，各 FL 仍实现中，完整 Agent／Windows／发布接受不提升。

2026-11-28 片段补验：FL-002/004/005/012/015/018 的 clean c2ac2c0 完成三组双夹具 57 次 CLI 和一次真实 Terminal 双 Run F7 主路径；128 项库二十次取消后 Go UI 私有约 61.08 MiB，点样本最大 62.77 MiB，未观察到持续上涨。本机入口已更新，原 live 身份与配置摘要保持；九任务及私有镜像已回收。[实际结果及边界](testing/results/2026-11-28-snippets-windows-validation.md)保留仪器失败／安全续跑和 STAB-010 未复现状态，不提升完整资源、真实 Agent 或公开发布接受。

2026-11-28 编号直达：FL-004/005/012/015/018 按 [ADR-0075](adr/0075-numbered-open-tab-shortcuts.md)增加 Alt+1～9 与 workspace.tab_1～tab_9；当前 Tab 顺序与稳定身份分开，缺失位置不循环，复用原输入排空／单连接及临时揭示，不加常驻状态。[实际报告](testing/results/2026-11-28-numbered-tabs.md)记录本机检查、原生模型、三夹具实际 Windows Terminal 数字键／草稿验证及剩余门槛，各项完整接受状态不提升。

2026-11-28 有界范围：FL-005/007/012/015 按 [ADR-0076](adr/0076-bounded-screen-range-read.md)增加 CLI read 双端屏幕／回滚范围，保留默认快照与局部来源行号；单次 2000 行／64 KiB，捕获前后原身份复验，不加后台状态。[实际验证](testing/results/2026-11-28-bounded-range-read.md)分别记录 TDD、本机与 Windows，完整输出流／游标、真实 Agent 与整体接受仍开放。

2026-11-28 Alpha 2 发布推进：用户明确授权 main push 与公开可用预发布，按 ADR-0072 重建包含指令片段、编号直达和有界范围读取的 Windows 包。[正式发布报告](testing/results/2026-11-28-alpha2-public-release.md)初始为准备记录，发布／原生／公网状态分别追加，不复用旧草稿字节或提升完整接受。

Alpha 2 CI 跟进：ADR-0009 既有一秒锁预算与并发结果测试对齐，仅允许 typed SQLITE_BUSY 并在解锁后核验原记录；生产策略不变。f3ae8a4 的原生门禁通过，旧资源 UI 测量前置失败登记 STAB-011；完整资源状态不提升，失败与后续复验见正式发布报告。

2026-11-28 用户底栏反馈：FL-003/012/018 按 [ADR-0077](adr/0077-remove-group-fold-footer-hints.md)移除所有底栏模式的 Expand／Collapse 组状态提示，不添加替代提示或修改原分组交互。[快速 UI 结果](testing/results/2026-11-28-footer-fold-hints.md)单列，并纳入本次 Alpha 2 发布候选。

2026-11-28 Alpha 2 已公开：最终 tag 固定 b7a97d7，包含 ADR-0077 底栏调整；程序与 launcher 同一干净提交。六个公开附件的 API 摘要、大小与匿名下载字节一致，真实包空首开及先前同产品源码的双终端操作分别记录；[发布报告](testing/results/2026-11-28-alpha2-public-release.md)保留各构建、CI／驱动失败和后续更新证据。各 FL 的完整 Windows／真实 Agent／资源／稳定版接受状态不提升。

Alpha 2 公网更新补验保留失败：Windows 产品流在既有两分钟上限超时，旧入口／原 Run／输入未改动，未进入 apply／rollback；记 STAB-012。公开六附件匿名可下载与受控原生更新通过不替代本机公网更新接受。最终八个私有测试任务均不存在、五个候选根无剩余进程，日常安装未替换。

2026-11-29 FL-015/016/020：按 [ADR-0078](adr/0078-bounded-selectable-pet-characters.md)新增 Anya 内置桌宠，保留默认猫；--pet-style／独立 Demo --style 与临时 Character 菜单，原窗口／四帧缓存／提醒与输入路径保持。素材来源、TDD、原生与资源范围见[实际报告](testing/results/2026-11-29-anya-pet.md)，不修改已公开 Alpha 2 或提升整体接受。

2026-11-29 Anya 收尾：a9c1e2a 干净 Windows 构建完成 pet 16／CLI 3／原生窗口 2／两角色真实后端审批 2 顶层定向检查，均零 fail／skip；四个交叉顺序 asd pet-demo 进程共 48 早期内存样本、退出 0。逐像素颜色对象优化保持 32 份缓存完全一致，四帧与单窗口有界；私有提交约 60 MiB、工作集约 21 MiB。旧托盘等待、初始化观察器和 GUI-only 入口 STAB-013 分开记录，十三任务与私有镜像回收。[实际报告](testing/results/2026-11-29-anya-pet.md)保留构建／入口／测试层次，不更新公开 Alpha 2 或提升整体接受。

2026-11-29 Anya 低分配最终构建 a9c1e2a：原生 core 16／CLI 3／窗口 2／两角色审批 2 顶层通过，共 23／36 含子项且零 skip；前轮父脚本的资源失败保留，不改成全绿。Windows 四个交叉顺序控制台进程、48 样本与退出 0，私有提交中位约 59.7～59.9 MiB、工作集约 21.3～21.6 MiB。32 份缓存逐字节一致、无逐像素对象；实际范围及 GUI-only STAB-013 见[报告](testing/results/2026-11-29-anya-pet.md)，各 FL 完整接受状态不提升。

2026-11-29 FL-015/016/020 本机交付：按用户要求将 Windows 日常入口更新为同一 a9c1e2a 字节，快捷方式固定选择 Anya。现有更新引擎定向执行通过，元数据兼容快照、旧程序回退记录保留；新工作台与其可见桌宠实际就绪，原配置摘要一致。首轮 PowerShell 参数解析失败及无事务状态、续跑结果和两个控制任务清理均见[实际交付报告](testing/results/2026-11-29-anya-daily.md)。当时 live list 为空，不据此扩展多会话验收；未替换公开 Alpha 2。

2026-11-29 FL-015/016/017/020：用户授权发布 Alpha 3，完整 ZIP 的 Start.cmd 明确默认 Anya，CLI 转发及旧程序更新范围保持；版本标识更新为 0.1.0-alpha.3。准备、最终字节、实机和公开附件状态见[发布报告](testing/results/2026-11-29-alpha3-public-release.md)，不以构建或文档代替原生／整体接受。

2026-11-29 Alpha 3 已公开：tag／产品提交 3835d84，六附件 API 与回下载／匿名下载字节一致；完整包 298 份负载校验和两次默认 Anya 空首开／退出 0 通过，Windows 定向 23／36 零 fail／skip，三控制任务与私有实例清理。CI 46223966735 的 Linux 与 Windows 原生阶段（官方后端 9 门禁）通过，后续旧资源驱动未等到 Tab 就绪，整体 failure／STAB-011 保留。精确边界见[报告](testing/results/2026-11-29-alpha3-public-release.md)，不提升长期资源、真实 Agent 或整体接受。

2026-12-01 FL-003/004/011/012/013/018：按 [ADR-0079](adr/0079-reviewed-session-deletion.md)增加管理／历史 Delete、只读审阅与默认取消、运行目标 Stop and delete、身份／投影／Run 集合复验及 SQLite v12 tombstone。列表／Tab／恢复移除，凭据撤销及待办失效；原应用历史／输出保留并标 Deleted，不动项目／Agent 历史，失败不重放。TC-SESSION-013 仅规格转 ready，设计／执行基线不提升。实际本地测试与 Windows 未执行范围见[报告](testing/results/2026-12-01-session-deletion.md)，尚未发布。

同日快捷键定位按用户最新要求完成代码分析：固定 UI／控制行、发布后端纯函数和 UV 解码探针分别验证，确认 S-Tab 编码兼容差异及普通 C-S-c 选择错误；Ctrl+C 按焦点／复制模式／信号路由给出条件性判断。不改变 Shift+Tab／Ctrl+C 的产品行为。[定位报告](testing/results/2026-12-01-keyboard-routing-diagnosis.md)保留 Windows 同 Agent 对照与删除原生验收为后续门槛，本轮不再等待测试机／Agent 命令，不能宣称现场确认或修复。

2026-12-01 FL-012/018 按 [ADR-0080](adr/0080-terminal-backtab-and-interrupt-evidence.md)修复终端 Shift+Tab→BTab，普通 Tab／管理焦点／其他修饰键回归保持；真实 Model/FIFO/控制连接与固定后端源生成夹具／UV 解码逐边界验证。Ctrl+C 连续控制写入与 pane 单字节、本地进程树反例见[报告](testing/results/2026-12-01-backtab-fix-and-ctrl-c.md)，不据合成反例推断现场；没有修改中断信号路径。Windows 未启动，本轮无连接／实机／发布，保留原生 Agent 及删除验收，339 目录执行基线不提升。

2026-12-01 FL-002/004/012/016/018：按 [ADR-0081](adr/0081-terminal-stream-failures-and-record-boundaries.md)新增安全错误分型和严格 LF 帧边界，原上限／身份验证／失败后只读保持；本地 Agent 状态帧→shell→静默／NC／输入、真实回环 reset、旧代次隔离及独立 POSIX shell 探针见[报告](testing/results/2026-12-01-terminal-stream-after-agent.md)。Windows 未启动，现场断流根因及症状修复均未确认；仅修复已复现的诊断混淆和缺尾帧接受，保留删除／BackTab 既有提交，未推送／发布，设计目录执行状态不提升。

同日 FL-012/018 快捷键研究固定 WezTerm 官方 release `20240203-110809-5046fc22`／commit `5046fc225992db6ba2ef8812743fadfdfe4b184a`，逐层对照绑定／焦点／模式编码到 ConPTY，见[排查记录](testing/results/2026-12-01-wezterm-keyboard-comparison.md)。本机 WezTerm 原片段 8 项、应用定向 4 项和固定 psmux 原片段 14 项分别通过，不合并成真实端到端证据。保持 ADR-0080 BTab；Ctrl+C 隔离单路对照仍为建议，没有改变产品／配置／依赖、接受新 ADR 或连接 Windows，现场根因及原生验收继续开放。

2026-12-01 FL-002/012/015/018：按 [ADR-0082](adr/0082-typed-terminal-keyboard-routing.md)将未消费终端键携原观察字段经原 FIFO 交给适配器，集中选择一个固定 psmux 操作；补齐 Ctrl+标点／Space 并修复 Ctrl+Shift 字母与 Alt+Shift 的已证实选择错误。不改普通 Ctrl+C 信号路径或宿主模式，兼容范围见[矩阵](TERMINAL_KEYBOARD.md)，TDD、本地模型／控制连接／固定源探针及待验见[实际报告](testing/results/2026-12-01-typed-terminal-keyboard.md)。未连接 Windows、推送或发布，原生／真实 Agent／资源及完整接受状态不提升，339 项 designed/not_run 仍保持。

同日 FL-012/016/018 Markdown Ctrl+点击仅做[代码定位](testing/results/2026-12-01-markdown-click-diagnosis.md)：固定 Alpha 3／main 的 13 个核心文件相同；原 parser／serializer 保留 OSC 8 link，Go Run 解码后丢失，另复现满宽装饰／上一行满宽守卫拒绝。两版各 12／47 定向 characterization 通过，正向普通路径／基本 Markdown／鼠标请求／复制浏览对照保持。无产品修改、Windows／真实编辑器执行或发布，未宣称用户现场根因确认；ADR-0052 与目录接受状态不变。

同日后续 FL-012/015/016/018：按 [ADR-0083](adr/0083-preserve-explicit-document-links-and-visible-ranges.md)审视固定 WezTerm／VS Code 后实现有界 OSC 8 目标保留、按 Go 重绘格命中和单行明确边界；原文件校验／编辑器／Run 语义保持，复制翻页拒绝旧解析，快照 URI 计费及独立复制。定向 20／72、完整普通／race 各 815／1998 通过，1 个非 Windows 跳过；首次沙箱回环监听失败、复验及交叉构建分别留证于[报告](testing/results/2026-12-01-markdown-click-fix.md)。不改后端、不猜多行、不推送／发布，缺 wrap map 的左边缘裸引用与复制 native／Go 宽度不一致继续拒绝；Windows／真实 Agent／实体鼠标和整体接受开放。

2026-12-01／02 FL-012/015/018 只做[输入反馈诊断](testing/results/2026-12-01-tui-input-latency.md)：两固定版本隔离执行的 14 次 Go 探针保留逐阶段数据／pprof，密集 View 加鼠标排队最高约 9.3 秒，无持续输出仍约 4.48 秒；这不是 Windows 像素反馈。用户确认应用／Agent 输入框均慢且为宿主最右侧滚动条，续查固定微软源码的[输出／外层 ConPTY／宿主链路](testing/results/2026-12-02-tui-host-output-latency.md)，区分已证实应用缺陷与待实机验证的共同背压／状态锁／呈现条件。产品行为、依赖及既有提交不变，无 Windows／真实 Agent／修复／发布接受；STAB-014 保持开放，339 项 designed/not_run 不提升。

2026-12-02 FL-002/005/012/015/016/018：按 [ADR-0084](adr/0084-bounded-workspace-presentation-and-copy-motion.md)实现单幅工作区 View 复用、同复制手势严格内部未提交端点合并、复制 release 槽位与可取消的完整快照消费让步。沿用输入 FIFO／身份／流安全边界，程序拖动和边缘不新增丢弃；固定主流来源仅参考原则。同条件本地最慢移动突发 9288.96→200.23 ms、复制 7828.25→240.39 ms；普通／race 各 820／2005 通过，非 Windows 跳过 1，详细代价和资源口径见[实际报告](testing/results/2026-12-02-tui-latency-fix.md)。宿主共同迟缓、Windows 实体输入／原生 scrollbar／RSS 仍待验，STAB-014 整体开放；未推送或发布，339 项设计执行基线不变。

2026-12-02 FL-016/017/018：用户授权发布下一 Alpha，十个本地提交已普通快进推送至 73f3255；Alpha 4 版本与 portable 候选 workflow 准备按 ADR-0072 留证。首轮 Verify Linux／Windows 原生合同阶段通过，资源阶段仍 failure，未绕过或公开 Release。metadata v11→v12 升级边界、候选工具回归、后续实际状态见[发布准备报告](testing/results/2026-12-02-alpha4-public-release.md)，不提升 Windows 实机／资源／整体接受。

Alpha 4 门禁终态：准备提交 f87ab13 已推送；Verify 46840269977 的 Linux／Windows 原生阶段通过，资源阶段仍失败。独立 portable 46840352325 在并发 Open 得 SQLITE_BUSY，登记 STAB-015；未执行六附件打包和真实旧程序迁移 fixture。未创建 Alpha 4 tag／Release，匿名核对公开最新仍为 Alpha 3；[报告与原始证据](testing/results/2026-12-02-alpha4-public-release.md)明确两次独立结果与恢复发布所需门禁，全部既有产品提交保留。

2026-12-02 用户恢复 Alpha 4 发布：按 ADR-0085 分离数据库初始化／提交竞争，并以真实隔离 Terminal＋attached psmux 诊断当前工作区启动。原门禁、owner 保护、资源采样和发布条件保持；[修复记录](testing/results/2026-12-02-alpha4-gate-repair.md)逐轮追加，不以探针存在或局部通过关闭 STAB-011／015。

2026-12-02 Alpha 4 已公开：产品／launcher／tag 固定 827b42a；最终 Verify 46859295445 和 portable 46859301461 全部通过。原生资源七场景、22 阶段、280 快照、七正常清理零强制；原程序字节与发布 exe 一致。v11→v12 保留真实旧版受控 Session/Run 与 15 张旧表、备份及反向拒绝验证通过。六附件上传、回下载与匿名下载的大小／SHA256 一致，[发布核验](testing/results/2026-12-02-alpha4-public-release.md)记录精确范围。FL-003/004/011/012/013/015/016/017/018 的相应切片进入 Alpha 4；真实 Agent、Ctrl+C／退出冻结／宿主 scrollbar 现场结论、完整 Windows／长稳和整体接受状态不提升，339 项目录执行基线保持。

2026-12-02 FL-020／FR-14：新增无显式上报的活动 pane 确认表单推断（[ADR-0086](adr/0086-bounded-inferred-terminal-forms.md)）。稳定采样、WAIT?／来源标记、会话身份去重/消失清除和显式事项优先；不持久正文，不更改可信事件、审批或自动投递权限。仅本地最小实现、尚未发布；[实际报告](testing/results/2026-12-02-terminal-form-inference.md)包含性能和离屏／Windows 待验，整体接受不提升。

2026-12-02 FL-012/018：按 [ADR-0087](adr/0087-host-paste-logical-controls-and-inline-documents.md) 修复 associated-text/keypad Enter、独立修饰键旧提示，补 Windows 原始 Ctrl+V 的只读有界剪贴板 FIFO；宿主 PasteMsg 保持单次下发。行内 Markdown 的中文句读及整行误拒绝修为局部范围，保留路径/身份/编辑器守卫。见[本地回归及实机边界](testing/results/2026-12-02-input-inline-regressions.md)；未部署/发布，真实用户场景尚待 Windows 对照。

2026-12-02 FL-012/018 通用键盘策略：在 `b48b9c1` 之上按 [ADR-0088](adr/0088-semantic-keyboard-policy-per-endpoint.md) 收敛宿主语义、应用消费与连接能力／编码；保留位置／原键提示并覆盖 keypad 同类键，分开本地未发送与不确定运输错误。1,200 组分类矩阵、39 组焦点／观察模式实际控制连接用例及原绑定／单次投递回归见[报告](testing/results/2026-12-02-keyboard-policy.md)。未部署／发布；用户最新确认 Ctrl+C 可用，当前 Ctrl+V／Enter 及真实 Agent 效果仍待实机对照，原 FL 完整接受状态不提升。

2026-12-02 FL-012/020 状态监听诊断：固定 iTerm2 `c9b64756` 对照输出静默、shell 生命周期与程序状态；本地复现原终端保持时一次刷新错误就令 FREE→LINK→FREE，以及未解 host_progress 的断点。见[源码／定向 race 证据与分层建议](testing/results/2026-12-02-iterm2-status.md)。仅研究与诊断测试，未改状态行为、未发布；LINK 不代表任务运行／阻塞，Windows 现场触发错误仍待确认。

2026-12-02 FL-012/020：按 [ADR-0089](adr/0089-bounded-attention-freshness-and-stream-health.md)实现有时间的提醒快照与独立原流健康。短暂读取失败保留 FREE?／WAIT?，一个目标不可达不再覆盖全部待办；只有成功读取推进鲜度，迟到／过期／旧 Run 不获得导航权，真断流及时发布。原输出活动与任务语义继续分离，不声称支持任意 Agent 的内部 running/idle。[RED→GREEN、完整本地及交叉构建范围](testing/results/2026-12-02-observation-status.md)独立记账，Windows 尚未执行，未发布，完整接受状态不提升。

2026-12-03 FL-001/003/012/018：按 [ADR-0090](adr/0090-simple-session-creation-and-chronological-defaults.md)将编辑新建改为名称＋可选单个命令，移除新建目录／参数／环境字段，保留配置／CLI 与原快建入口。默认 tab_N 编号参考同 scope 的原名／现名元数据，默认按首次记录时间升序，显式手动排序优先；不批量改旧名称，不以名字作地址。对旧创建界面测试按新决定替换，分组目录异步守卫保留；[实际回归与 Windows 待验](testing/results/2026-12-02-simple-session.md)分列，未发布，完整接受状态不提升。

2026-12-03 FL-016/017/018：按 [ADR-0091](adr/0091-workbench-portable-update-and-restart.md)接入管理 U 更新面板、单下载 worker、候选审阅与默认取消的重启确认。仅当前受管理便携作用域，排空后退出 UI／释放数据库和实例，再绑定计划 apply，成功仅启动一次有限外层 WT；无常驻更新服务、跨格式放行或自动输入。备份／回退保持当前数据，失败明确 status/repair 路径；[本地回归及 Windows 待验](testing/results/2026-12-03-workbench-update.md)分别记录，未推送／发布，完整接受状态不提升。

2026-12-03 Alpha 5 发布准备：将原本地七提交与版本标识提交按普通快进推送 main，再从精确 clean revision 执行原 Verify／Windows portable 全门禁。FL-001/003/012/016/017/018/020 的局部实现与 CI／实体 Windows 接受保持分离；[本次报告](testing/results/2026-12-03-alpha5-release.md)保存状态及六附件独立核验，未通过前不宣称公开或完整兼容。

2026-12-03 Alpha 5 公开完成：tag 固定 `a42d6ef47a1e03bbcbe5753c03bc4367193ac2e8`，Verify 46930147599 与 portable 46930156665 全 success，公开 prerelease 六附件已匿名下载核验；详见[最终报告](testing/results/2026-12-03-alpha5-release.md)。Windows 原生 ordinary 913 顶层／2108 含子测试通过、40 环境／helper 等跳过，独立 psmux 9／15 通过零跳过；资源 22 阶段／280 快照／七次正常清理，保持缺口。发布源与实际资源程序摘要相同；这是局部发布证据，不升级真实 Agent、实体桌面／公网原地更新或稳定版接受。后续仅补文档／证据到 main，不移动 tag。

2026-12-03 FL-001/003/012/018：按 [ADR-0092](adr/0092-direct-command-arguments-and-windows-batch-entry.md)修复找到 Windows `.cmd/.bat` 后仍要求用户输入 cmd 的创建拒绝，并为两字段 Command 加直接 argv 语法。只在物理启动副本使用系统 cmd，原 Agent／参数快照、默认 shell、身份与已知传输守卫保持。隔离 Windows 官方／已发布 bundle 已完成参数回执、元字符 canary 和逻辑快照验证；初始路径引用失败与测试大小写错误完整保留于[实际报告](testing/results/2026-12-03-command-launch.md)。用户 Tab3／实体 Windows Terminal／真实 Codex 安装仍待验；仅独立修复分支，不推 main、不部署、不发布，Alpha 5 原包未改变。

2026-12-03 FL-020／FR-14：按 [ADR-0093](adr/0093-observed-codex-selectors-and-background-forms.md)修复真实 Codex 授权／Plan 选择器的隐藏光标漏报与 composer 清除，增加单 worker／有界后台完整 live-grid 观察，保留 WAIT?、显式优先与零自动输入。Alpha 5 已含旧 6bf3fc3，但没有这些格式与后台采集；本机真实 0.173.0 CLI＋无凭据本地模型替身、固定 parser／Go decoder／工作台到宠物投影及完整本地回归独立记账，见[证据](testing/results/2026-12-03-codex-form-reminders.md)。iTerm2 的 shell／触发器／静默／程序通知／Claude 与 Codex hooks 分开核查，未复制 GPL 源码或安装用户 hook。保留 48a508e 命令启动分支；Windows 原生新增观察路径、实体宠物、资源／任意格式仍待验，未部署／推送／发布，完整接受状态不提升。

2026-12-03 Alpha 6 发布准备：以 c695f8f 保留 ADR-0092 命令启动与 ADR-0093 Codex 选择器／有界后台观察提交，通过正常 main 合入及现有全门禁发布；版本 RED→GREEN，并补原生受控 live-grid 出现／清除探针。[发布记录](testing/results/2026-12-03-alpha6-release.md)将分别记录 Windows CI、本机真实 Codex 帧与实体 Windows 待验，未通过前不宣称公开，不触碰日常安装。

2026-12-03 Alpha 6 已公开：tag／产品固定 7b5d4fd，Verify 47041273372、portable 47041280349、命令专项 47041274531 全 success。两套 Windows ordinary 各 938／2158 pass、54 skip，独立原生各 10／16 零 skip，专项 12／27 零 skip；各七场景／22 阶段／280 快照与七次正常清理保持原缺口。六附件服务端、草稿回下载及公开匿名下载大小／摘要全一致，原生产品等于资源实测字节；同格式 Alpha 4／5 更新合同不变。受控 PowerShell 编码失败与恢复完整保留，见[最终报告](testing/results/2026-12-03-alpha6-release.md)。FL-001/003/012/016/017/018/020 的这两个修复切片进入预发布，不升级实体 Windows／任意表单／真实 npm Agent 或完整接受，未部署用户安装。

2026-12-03 FL-016/017/018 只做更新 502 定位：固定 Alpha 5/main 原传输代码相同，三阶段共享错误且无 HTTP 502 重试；隔离 502／CONNECT／200 后 EOF/超时安全回归通过。本机真实 Go/curl 公网元数据与清单正常、exe 两分钟未完成，不把诊断探针 pass 当下载成功，也未复现现场 502。见[报告](testing/results/2026-12-03-update-502.md)与 ADR-0070 补记，STAB-016 新登记、STAB-012 保持；产品／代理／TLS／用户安装不改，无推送／发布，接受状态不提升。

2026-12-03 用户重试仍失败后，FL-016/017/018 按 [ADR-0094](adr/0094-bounded-update-retries-and-progress-deadlines.md)完成源码修复：三阶段脱敏诊断、502/503/504 最多三次规范 GET 退避、10 分钟总限与 30 秒无进度分离，U／CLI 同期限制与独立 Inspect。普通／race 各 928／2179 pass、两项非 Windows skip，固定旧／新慢流、TLS／取消／校验／旧版前版数据不变均有证据；本机真实公开包在隔离 Alpha 5 副本暂存校验通过。Windows 构建与现场范围见[实际报告](testing/results/2026-12-03-updater-resilient-downloads.md)，不关闭 STAB-012/016 的 Windows 现场项，不修改公开 Alpha 6 或用户安装；未推送／发布，完整接受与 339 项设计执行基线不提升。

2026-12-03 FL-016/017/018：补充 `Installation not ready: context deadline exceeded` 的固定 Alpha 5／6 对照，确认为结束 Inspect 槽位；D 共享过期 context 与 UI 覆盖原错均可隔离复现，非阻塞锁争用另为 ErrBusy。按 ADR-0094 补记增加五秒前检查、分别显示两步结果、超时／busy 未知状态与取消后无 Review 授权；旧程序／previous／数据安全断言保持。普通／race 各 940／2194 pass、两项非 Windows skip，具体 RED→GREEN、构建与现场缺口见[专项报告](testing/results/2026-12-03-updater-inspection-context.md)。STAB-017 与 HTTP 502 的 STAB-016 分开；公开包未改变，未操作用户安装、推送或发布，完整接受／catalog 执行基线不提升。

2026-12-03 FL-005/012/016/018：按 ADR-0081 补记，只诊断无 Agent 的默认终端闲置超限新报告（STAB-018），与 updater STAB-017 分开。固定发布前端／后端、180 秒本机真实隔离 shell＋同源后端＋Go 适配器、5.3 MB 累计小帧和缺 LF 分别留证；纯闲置未复现。独立大视口复制模式产生 2,238,384 字节完整帧、legacy content 占 2,214,213 字节，证实一条预算失配路径且原进程存活，不能冒充纯闲置现场根因。定向普通／race 各 7／14 通过，实际范围与待验见[报告](testing/results/2026-12-03-idle-terminal-stream.md)。本轮没有改产品行为、抬限额、重连、用户安装或发布；完整接受／catalog 基线不提升，已完成更新器提交保留。

2026-12-03 FL-005/012/016/018：仅做 [iTerm2／原生 tmux 研究](testing/results/2026-12-03-iterm-stream-and-tmux-comparison.md)，固定官方源码和协议，区分本地 PTY／bootstrap 历史／增量输出／反压／copy 与 ASD 大帧；独立本机 tmux 3.3a 控制实验记录两百万字节输出分段、大视口 copy、短静默及部分 escape 的真实边界，未运行 iTerm2 GUI 或 Windows。ADR-0081 补充 compact 协商优先／后端增量后续的提议，未改产品或提升实现／发布状态，STAB-018 纯闲置现场仍开放；updater 修复保持，无日常会话／配置操作或发布。

2026-12-03 FL-002/005/012/016/018：按 [ADR-0095](adr/0095-negotiated-compact-terminal-views.md)实现按连接 capability／ACK 的 compact-v1；producer 不生成 ASD 不消费的 legacy content，旧格式／混合客户端保留，2 MiB／LF／Session/pane／只读失败守卫不变，真正超限发完整拒绝。191×69 实际复制帧 2,238,384→24,197 字节，同 pane 选区、Unicode/OSC8、搜索、500×200 和损坏边界回归见[报告](testing/results/2026-12-03-negotiated-compact-views.md)。新增有界结构诊断与严格双 runtime profile；Windows 后端／Go 交叉构建不算原生执行，纯默认终端闲置 STAB-018 仍开放；既有 updater 修复保留，未推送／发布，设计目录状态不提升。

2026-12-03 FL-002/005/012/015/016/018：[复制转发审查](testing/results/2026-12-03-copy-frame-forwarding-review.md)固定对照 iTerm2／tmux／WezTerm 本地与 mux 路径；实际私有 macOS PTY/TCP 证明同 pane 共享复制状态、一次 yank 在 response/push 重复记录，实际 slot 函数证明一次性字段／错误可被覆盖。紧凑全量在冻结copy仍约2MB/s，500×200单行更新约5.6MB/s；有限慢读／命令队列与NC分开记录，不宣称Windows反馈或无限积压已复现。ADR-0095 补边界与待修项，本轮只新增诊断／文档，updater与删除修复保留，未提升实现／原生／发布状态。

2026-12-03 FL-002/005/007/012/015/016/018/020：用户接受[ADR-0097目标方案](adr/0097-bounded-terminal-transport-and-independent-health.md)：单一后端VT权威、有界协商传输、可靠事件、消费credit与行delta/checkpoint、独立健康及分阶段验收。仅完成设计和[设计核查](testing/results/2026-12-03-terminal-transport-design.md)，不是产品实现、实测收益或Windows修复；339目录执行基线不提升。保持现有updater、删除和紧凑帧提交，不推送／发布。2026-12-04再次确认方案并补输入失败owner／首因隔离合同，见[复核](testing/results/2026-12-04-terminal-transport-design-review.md)；仅文档，不增加实现或Windows通过状态。

2026-12-04 FL-007/015/018：[原连接输入隔离候选](testing/results/2026-12-04-terminal-input-origin-isolation.md)把五类输入dispatcher的同步错误关联原owner，保留原TempTarget及准入容量，硬失败不执行旧owner后续工作，正常v1关闭保留排空；静态错误不被正常画面／reader关闭吞掉。受控实际Unix backend与mixed compact／legacy client验证原shell身份，不是Windows或Agent已接收证明；异步native完成／Win32、v2 input／credit／release及A～D完整验收未完成，不切runtime、不发布。

2026-12-04 FL-007/015/018：[stateful绑定／checkpoint服务候选](testing/results/2026-12-04-terminal-stateful-binding-service.md)在测试构建的原AUTH入口接通实际Main／native scope／同捕获bound+首屏、同连接ACK与后续checkpoint，Go只读连接API不默认启用。真实Unix shell／mixed legacy geometry／6s闲置与关闭／respawn／半帧等本地证据单列；不是v2输入或Windows实机。生产入口／base广播、event／health／整体credit与delta仍未完成，完整A～D目标不缩减。

2026-12-03 后续实施：ADR-0097 A1 隔离候选按实际 parser revision 缓存可见行／抑制 compact 重复推送；191×69 冻结 copy 约3秒277帧／6.69MB→0重复帧，行构建计数不增加，关闭后缓存归零、原 shell 保留；本地 native PTY 兼容语义通过，见[实施证据](testing/results/2026-12-03-terminal-transport-implementation.md)。完整 writer 预算、v2、delta 和 Windows 门禁未完成，不发布、不提升339设计目录状态。

2026-12-04 FL-012/020 健康投影切片：metadata无基线／过期由LINK改为SYNC，真实StreamFailed仍LINK；pending、15秒导航权限和真实读取时间不改。投影／paint老化／字形边界RED→GREEN，未添加轮询或心跳假续期；完整v2健康监督仍待实施，Windows待验，见[记录](testing/results/2026-12-03-terminal-transport-implementation.md)。

2026-12-04 FL-007/015/018 传输基础：Go/Rust按ADR-0097完成24B信封／固定组装槽，真实pipe peer验证双向Unicode分片、小control插入、完整上限和畸形拒绝；[集中合同](TERMINAL_TRANSPORT.md)明确JSON／身份／deadline／credit尚属连接层门禁。未接入端点、未宣告v2能力、不把codec通过记作Windows传输完成。A1还补poison slot剪枝释放的实际函数RED/GREEN，所有既有runtime/update保护保留。

2026-12-03 FL-003/004/011/012/013/018/020：按 [ADR-0096](adr/0096-deletion-revokes-workbench-references.md)修复删除经刷新传播时保留 Alt 候选、显式 pending／桌宠／导航缓存未清、恢复候选漏滤及迟到创建／恢复／提醒回执。Manager OpenTerminal/Attach 增加持久撤销复核；只查询当前持有引用，不新增 tombstone 历史缓存或轮询。17 项新增顶层回归、原失败／重启矩阵、普通／race 与 Windows 交叉编译见[报告](testing/results/2026-12-03-session-deletion-lifecycle.md)。应用审计历史及外部 Agent 文件保留，Windows 原生／实际进程线程退出待验，未推送／发布；339 项设计目录状态不提升。

2026-12-04 FL-007/015/018：ADR-0097 [A2回复子系统](testing/results/2026-12-04-terminal-writer-budgets.md)局部实现：新旧共用4视图、4短查询准入，64未完成capture、capacity租约、非阻塞FIFO／有限批次和原生拒绝命令链停止；实际PTY与确定性队列／短写回归分别记录。全局producer／push／缓存池、v2实际端点／事件／credit／delta仍未完成，Windows原生／长闲置待验；不切runtime profile，不提升设计目录状态。

2026-12-04 FL-007/015/018：ADR-0097 [A2共享保留／layout缓冲](testing/results/2026-12-04-terminal-shared-memory.md)继续实现，回复／画面／行cache／签名共用capacity池，回复不复制共享画面；编码增长前收费，8,384,512B layout构建上限实际触发拒绝，compact和原shell保持。typed snapshot／组合metadata／其他临时对象与主循环预算仍未闭合，不能称全局32MiB或Windows验收；v2实际端点／可靠事件／credit／delta未完成。

2026-12-04 FL-007/015/018：ADR-0097 [fast-layout typed snapshot](testing/results/2026-12-04-terminal-snapshot-budget.md)加入8MiB单owner及共同32MiB池，Vec／String增长先预留旧＋新容量，完整析构后归还。真实backend长URI重复run触发typed拒绝，原shell PID及后续新输入保持；仅owned夹具明确清屏／重开，不增加产品自动恢复。overlay／metadata／其他队列预算、完整v2／delta／Windows门禁仍待完成。

2026-12-04 FL-007/015/018：ADR-0097 [组合缓冲与metadata编码](testing/results/2026-12-04-terminal-metadata-buffers.md)纳入共同池，转义借用写入；移除只用于布尔判断的完整画面副本，无View归还scratch。既有生命周期probe先RED保留13,280B、后GREEN归还；新raw观察者在旧观察者NC后仍得完整原pane首帧。源格式展开／cache、overlay及队列／工作预算仍未闭合，v2／delta／Windows门禁不提升。

2026-12-04 FL-007/015/018：[ADR-0097方案复核](testing/results/2026-12-04-terminal-transport-design-review.md)补全症状归因、阶段依赖及首个终止原因锁存合同；仅文档设计，不增加产品实现或Windows验证状态，339目录执行基线保持。

2026-12-04 FL-007/015/018：[A2 push终止拒绝](testing/results/2026-12-04-terminal-failure-slots.md)先RED复现好帧覆盖错误及raw peer连续4条错误却不EOF，后锁存producer首因／记录边界单次写出并关闭该client。实际500×200 legacy独有拒绝时compact copy／退出／原shell新输入保持；仅局部兼容合同，v2事件／credit／delta与Windows状态不提升。

2026-12-04 FL-007/015/018：[PERSISTENT终止协调](testing/results/2026-12-04-terminal-outcome-arbitration.md)补齐首个reply真实2,297,253B超限后未EOF的RED；新候选将reply／push／writer拒绝共享首因，先锁存再唤醒、单次完整发送后关闭原client，原shell和新输入保持。45内存合同及实际backend回归独立记证据；全池、v2端点／事件／delta与Windows门禁未完成，339目录状态不提升。

2026-12-04 FL-007/015/018：[v2 JSON结构预检候选](testing/results/2026-12-04-terminal-json-preflight.md)补借用扫描、16深度／固定字段span、集合及Row/Run白名单、报价与错误封闭。44模型经实际Rust stdio对照，独立Unicode计费golden／零分配及失败回收单列；完整schema、typed容量／密集校准、端点／事件／delta和Windows仍未完成，不提升339设计目录执行状态。

2026-12-04 FL-007/015/018：[ADR-0097设计冻结复核](testing/results/2026-12-04-terminal-transport-design-review.md)明确五项完整交付判据及容量校准／Windows独立验收要求；仅文档完善，不变更功能实现、发布状态或339设计目录执行状态。

2026-12-04 FL-007/015/018：[ADR-0097第2.4节](adr/0097-bounded-terminal-transport-and-independent-health.md)补全端到端故障域、交互准入／终态撤权和native阻塞隔离门禁。固定worker及pong不构成pane可输入／宿主已显示的证明；不可取消调用超时仍保留未完成额度，不重放。仅方案收口，已有未提交实现保持，Windows闲置根因及完整协议／资源验收仍开放，见[本轮记录](testing/results/2026-12-04-terminal-transport-design-review.md)。

2026-12-04 FL-007/015/018：ADR-0097 [native checkpoint生成链候选](testing/results/2026-12-04-terminal-native-checkpoint-producer.md)将实际AppState／VT／copy经有界编码及分片送到Go typed decoder，真实原shell、Unicode／OSC8、选区／搜索与500×200语义对照通过；真实接入发现并保留native unset cursor=255，Go／Rust先RED后GREEN。仅显式隔离probe，不是实际PERSISTENT v2／输入／事件／credit已完成；Windows现场、行delta及完整资源／runtime门禁仍开放，不提升发布或339设计目录执行状态。

2026-12-04 FL-007/015/018：[native输入完成凭据](testing/results/2026-12-04-terminal-native-input-receipts.md)在原pane-writer加入有界元数据、同序fence与首因保护，受控阻塞／错误、部分注入及真实Unix PTY验证；修复paste回退flush错误误成功。原无视图零保留检查捕获128B常驻tracker后改为按需attach／有序detach，未削弱门禁。未由v2 dispatcher调用，不把旧write的入队Ok升级为input_written；Windows直达API、完整credit／队列预算／绑定与实际端点仍待完成，发布及设计目录执行状态不提升。

2026-12-04 FL-007/015/018：[typed view候选](testing/results/2026-12-04-terminal-typed-views.md)补Go完整视图schema、原绑定匹配及新旧owner具体容量租约，密集模型从通用报价拒绝到typed解码；独立Rust合成schema经实际信封／分片验证，不等于psmux已实现producer。真实端点、其他消息schema／credit／delta应用及Windows仍未完成，不提升339设计目录执行状态。

2026-12-04 FL-007/015/018：[能力／绑定候选](testing/results/2026-12-04-terminal-capability-binding.md)新增只读AUTH/query／精确fallback、Go/Rust小控制schema及首屏基线状态，三种真实本机旧后端保留原shell／尺寸，native共享几何决定ACK有效尺寸。默认入口／实际v2服务及input/event/credit／Windows仍未完成，339设计执行状态不提升。

2026-12-04 FL-007/015/018：按用户要求收口[ADR-0097第2.5节](adr/0097-bounded-terminal-transport-and-independent-health.md)，固定独立健康／基线／输入／观察状态轴及统一交互准入、九类状态转换。补核官方消费反压与固定tmux／WezTerm来源；本次仅设计与静态一致性检查，保留已有identity／scope候选，未运行产品或Windows测试，不提升完整v2、现场修复或发布状态。见[复核记录](testing/results/2026-12-04-terminal-transport-design-review.md)。

2026-12-04 FL-007/015/018：完善ADR-0097第7.4节的独立期限监督、原操作代次仲裁和唯一writer终止合同；六类验收区分撤权、报告与实际回收。基线bd8695b代码仍有忙control绕过ACK检查的候选缺口，不等于Windows现场根因；保留未提交实现，未执行产品／Windows测试，不提升339目录或发布状态，见[设计复核](testing/results/2026-12-04-terminal-transport-design-review.md)。

2026-12-04 FL-007/015/018：[后端绝对期限候选](testing/results/2026-12-04-terminal-backend-deadlines.md)在实际认证服务添加固定监督，不让control交接／阻塞Write饿死capture／ACK／逻辑期限；完整Reply接管才退休capture，唯一writer报告。实际Unix、原shell／同pane peer与loopback证据分开；完整普通／race各2668 pass、2 Windows条件skip，Go／Rust Windows交叉构建通过，无Windows执行。TC-TRM-021补步骤但339目录执行状态保持；完整base／input/event/credit／delta／资源及原生仍未完成，正常runtime不注册，不发布。

2026-12-04 FL-007/015/018：[首因交接候选](testing/results/2026-12-04-terminal-endpoint-first-cause.md)以同一状态锁提交终止错误／closed，修复真实native拒绝被通道关闭、协议拒绝被capture超时覆盖的两项RED；EOF、迟到工作和非终止结果独立回归。普通／race各2670 pass、2 Windows条件skip，Go／Rust交叉构建通过，未执行Windows；设计目录状态不提升，完整v2／资源／原生门禁继续，不启用或发布。

2026-12-04 FL-007/015/018：[运行身份候选](testing/results/2026-12-04-terminal-runtime-identities.md)以OS随机backend／binding epoch与原native writer的pane生命周期取代fixture身份，copy／resize／View／delivery detach保持、respawn／换backend失效；同认证连接独立scope再验typed view。只扩展原opt-in桥，默认Sink拒绝，容量先计费；已有windows-sys仅开Crypto feature、锁未改。实际v2 bind/input/event/credit/health／delta与Windows原生仍未完成，不提升发布、现场修复或339目录执行状态。

2026-12-04 FL-007/015/018：[native payload预算候选](testing/results/2026-12-04-terminal-native-payload-budget.md)在已启用delivery tracking的原queue接管前计费，queued／native在途同owner，旧新范围共享256KiB／64 payload防御包络；合并支付峰值、String不克隆、关闭不提前返还，资源拒绝不fallback重发。受控真实queue还修复新范围QueueAdmission掩盖旧PipeWrite的首因交错；旧未追踪mpsc／whole-operation及release、origin失败隔离和完整端点仍开放，不提升v2／Windows或发布状态。

2026-12-04 FL-007/015/018：[控制／view调度候选](testing/results/2026-12-04-terminal-control-view-scheduling.md)在真实认证连接异步等待Main，固定控制槽／按片轮转；Main900ms注入时pong先行，持续pong未掩盖未ACK5s失败。Go显式Probe只验控制关联，不是生产监督或Agent可用证明；缺binding结果先RED后拒绝。完整v2／Windows门禁与339设计执行状态不提升，不推送发布。

2026-12-04 FL-007/015/018：[Go控制／view dispatcher候选](testing/results/2026-12-04-terminal-client-dispatcher.md)使Probe穿过实际Main等待与未完成view；10s真实idle不重新取屏，合成20s两次无回应分suspect／failed。回应／原Write／消费的额度与交付独立，早结果／完整view不能抹掉write期限；关闭丢弃半帧但保留原owner只读。完整v2／Windows现场／发布状态与339设计目录执行基线不提升。

2026-12-04 FL-007/015/018：按用户要求定案[ADR-0097第6.1节](adr/0097-bounded-terminal-transport-and-independent-health.md)，控制owner守64项／256KiB且普通最多60项，为view进展、event接管／消费、health分别留槽；累计前缀、原Write退出与host消费分别判定，饱和也不重排用户操作。仅设计及静态核验，保留14份已有候选，不提升完整实现、339目录执行或Windows现场状态，见[本次复核](testing/results/2026-12-04-terminal-transport-design-review.md)。

2026-12-04 FL-007/015/018：[程序事件来源候选](testing/results/2026-12-04-terminal-program-event-source.md)在原live OSC52语义点接有界source与每binding可靠FIFO／消费额度，冻结copy的64项、64KiB分片、策略／parser／writer生命周期和快慢双client分开验证。仅隔离入口，Go生产消费、显式yank／Win32去重、整体credit／输入／delta／Windows仍未完成，不提升完整base、发布或339目录执行状态。

2026-12-04 FL-007/015/018：[Go事件消费候选](testing/results/2026-12-04-terminal-event-client.md)接实际原pane程序意图、严格typed owner／有界pending、接管／消费及原Write归属；重复漏回执、source/delivery错配、Go终态提交RED→GREEN。普通／race各2723 pass、2 Windows条件skip，807 Go输入冻结，Windows只交叉构建；UI host／origin yank／整体输入与credit／delta／原生门禁仍开放，不注册或发布。

2026-12-04 FL-007/015/018：收口[ADR-0097第2.6节](adr/0097-bounded-terminal-transport-and-independent-health.md#26-交付裁决与当前实现差额基线1a58c3b)的设计／实现差额与启用裁决；已有事件收发候选和未完成的完整输入／host／公平性／delta／Windows逐项分开。仅文档确认，不增加功能实现、339目录执行或Windows通过状态，不推送发布。

2026-12-04 FL-007/015/018：ADR-0097[原生输入dispatcher候选](testing/results/2026-12-04-terminal-native-input-dispatch.md)把显式隔离服务text接到原Main／pane-writer fence，预付／重复／模式拒绝／native等待及分片时钟回归分别验证；完整Go sender credit、统一key／paste／pointer／release、UI／host／delta和Windows仍未完成。默认Dial／正常注册关闭，不提升339目录或Windows现场状态。

2026-12-04 FL-007/015/018：ADR-0097[Go文本发送与退休信用](testing/results/2026-12-04-terminal-input-credit-client.md)连接真实AUTH／原Main／native fence和精确累计credit，原Write／取消／本地预算／只读边界分别回归；慢返回信用调度RED/GREEN、合成30输入满载与原生reader7字节范围分开。完整key／paste／release／UI／host／A2／delta及Windows仍开放，不提升339目录执行或默认v2／发布状态。

2026-12-04 FL-002/007/015/018：[通用按键候选](testing/results/2026-12-04-terminal-key-dispatch.md)连接既有PlanKey与原pane live模式，27类公开逻辑输入在普通／应用光标两组真实Unix PTY对照，Input identity／native fence／credit及只读／copy拒绝分列。Windows控制台API完成、paste／UI／host、整体资源／共同饱和、delta与完整阶段D未完成；不启用正常v2、不提升339目录或现场修复状态。

2026-12-04 FL-002/007/015/018：[整次paste候选](testing/results/2026-12-04-terminal-paste-dispatch.md)复用原native route／fence／信用，整次预付两块和共享工作区，64KiB加标记真实断点及原shell连续性、部分注入／关闭／额度回滚分别回归。移除paste正文预览，已知输入失败保留安全分型；Windows实际递送、按键直达、UI／host／copy／pointer、全池／delta及D门禁继续开放，旧发布包与339目录状态不提升。

2026-12-04 FL-002/007/015/018：[KEY_EVENT候选](testing/results/2026-12-04-terminal-console-key-delivery.md)将原控制台记录写接原FIFO／fence，预付固定作业；完整pair、部分续写up、未知不补发、关闭／局部失败与独立pipe进展分别验证。函数／API替身与原队列有范围差异，Windows实际VK／console、控制事件／ETX、UI／host／全池／delta与D门禁仍开放，不启用正常v2或改变339目录执行状态。

2026-12-04 FL-002/007/015/018继续[ADR-0097中断隔离](testing/results/2026-12-04-terminal-interrupt-delivery.md)：原C-c router与ETX成为同一原worker作业，已确认路由才开始一次ETX；控制API不确定保持局部失败，closed后不新增写入、未结束owner不退费。78项原队列合同与6项原函数API替身分别取证，不证明Windows实际模式／信号计数或所有Win32路径；UI／host、全池、公平、delta及D继续未完成，默认v2关闭。

2026-12-04 FL-002/007/015/018继续[ADR-0097 mode准备](testing/results/2026-12-04-terminal-mode-preparation.md)：必要查询接原worker，准备与native交接沿同一Box／payload及3s期限，原队列84项和三个实际Main／PTY探针分别验证。旧选择规则已确实复现后继文本越过原键，新同连接交接屏障修正；查询不冒充received／written，关闭保留实际API owner，scope／PID／鲜度重验。普通Unicode／IME不加无关查询，legacy保留；Windows mode／全局锁、active view调度、UI／host、A2／delta及D继续未验。

2026-12-04 FL-002/007/015/018继续[ADR-0097输入Main调度](testing/results/2026-12-04-terminal-input-scheduling.md)：修复已证实的view Write返回前输入descriptor等待和query早wake／Box晚交接；原固定supervisor每轮8项／2ms、无新执行器。首屏ACK／capture owner／输入屏障保持，原pipe首因与slot序号汇合另验。900/4000ms返回停滞分别记录native与回执，不宣称真实慢socket／Windows现场已修；UI／host、完整公平性／A2／delta及D仍待验。

2026-12-04 FL-002/007/015/018继续[ADR-0097 Go排空观察](testing/results/2026-12-04-terminal-input-drain.md)：显式输入API新增DrainInputs，原固定owner／done信号、至多一个观察者；不新增wire、序号、副本或per-input任务。已确认本地排空取消不污染原输入、后来输入不延伸边界、信用／Write屏障及原shell身份；UI切换／本地generation、完整有序命令、A2／delta及Windows继续待验，不启用默认v2。

2026-12-04 FL-002/007/015/018继续[ADR-0097 UI回执屏障](testing/results/2026-12-04-ui-native-input-drain.md)：原固定writer成功操作后可选排空，原generation回执与pending保护切换／关闭／退出；12类Model动作及旧删除回执独立验证。新导航冻结不丢原有界buffer，排空错误不按普通unsupported恢复。完整Connection／Screen、native命令／host、A2／delta及Windows继续待验，不开放默认v2。

2026-12-04同轮容量收口：暂停consumer时复现64项已接管buffer与初始化resize争一格，固定64普通＋1初始化进展包络；新普通不能借格，原鼠标63项／释放数量保持。见同份UI排空报告，完整检查按容量修改后的冻结源码重新执行，不提高帧／native额度或宣称A2全部资源完成。

2026-12-05 FL-002/007/015/018：按用户要求在[ADR-0097第2.7节](adr/0097-bounded-terminal-transport-and-independent-health.md#27-完整方案的实施合同与启用清单)定案完整实施合同：输入与有序状态操作、可靠宿主副作用、原身份生命周期及共享copy边界逐项验收；保持A→B→C→D、整体资源与Windows门禁。基线57e65f1的UI排空候选不等于完整产品接入；仅文档及静态检查，不新增实现、339目录执行或现场修复结论，见[定案记录](testing/results/2026-12-05-terminal-transport-solution-contract.md)。

2026-12-05 FL-002/007/015/018：ADR-0097[有序viewport候选](testing/results/2026-12-05-terminal-viewport-ordering.md)加入独立能力与原输入信用、applied有效尺寸及新基线屏障；1500ms原native写停滞明确复现并修复尺寸修改越过前序完成。真实Unix原shell、manual策略、500×200／Unicode／OSC8与合成拒绝／Write owner分别验证。正常v2入口关闭，完整UI／命令、native resize阻塞隔离、host、整体资源、delta及Windows继续待验；不提升339目录执行或现场freeze结论。

2026-12-05 FL-002/007/015/018：ADR-0097[复制状态候选](testing/results/2026-12-05-terminal-copy-state.md)接12类原copy引擎原语，统一viewport／copy的序号、结果、信用及重建屏障；共享legacy观察／退出、排队取消、500×200 copy resize及Unicode／OSC8分别验证。copy屏障负控RED／原逻辑GREEN与真实Unix分列，不称为发布版现场复现；普通wheel／mouse、copy键／prompt、yank／host、完整UI、A2／C／D保持开放，默认v2不启用，339设计目录执行基线不变。

2026-12-05 FL-002/007/015/018：补齐[ADR-0097第2.7节](adr/0097-bounded-terminal-transport-and-independent-health.md#27-完整方案的实施合同与启用清单)的启用与失败裁决：A／B未过保持关闭、C收益不足保留经D验收的checkpoint基础、native未退出继续计费、单连接瓶颈需证据再作隔离决定、活runtime升级／回退保持原Run。仅设计复核，既有产品候选保持；Windows默认shell纯闲置与Agent退出场景分开验收，不提升实现、339目录执行或发布状态，见[记录](testing/results/2026-12-05-terminal-transport-solution-contract.md)。

2026-12-05 FL-002/007/015/018：按[ADR-0097第4.19节](adr/0097-bounded-terminal-transport-and-independent-health.md#419-原生鼠标调用先取得同序完成证据)新增原生mouse job及双路共同预付，原helper严格观察记录条数，原FIFO／fence与局部不确定性保持；scope外legacy BOOL／节流保持。仅完整鼠标链的原生前置，无新wire／feature／UI入口；手势release、mode、button／modifier、yank／host、A2／C／D仍开放。原CLI门禁夹具改为ready／release因果验证，原500ms／总5s保持，首次失败及原因缺口保留。受控队列、API替身及构建范围见[记录](testing/results/2026-12-05-terminal-native-mouse-delivery.md)，不提升339目录执行或Windows现场状态。

2026-12-05 FL-002/007/015/018：按[ADR-0097 §4.20](adr/0097-bounded-terminal-transport-and-independent-health.md#420-释放预留必须覆盖后续准入层)实现原生释放预留：完成回执激活时取prefix、query／两部分payload／Main专用额度及小帧metadata共同持有；满native／tracker／普通Main时准入与原fence分别验证，首因不被stale覆盖。只是原生层前置，wire／每binding手势、Go outbox／parser、UI／host、A2／C／D仍未完成；[实际记录](testing/results/2026-12-05-terminal-mouse-release-reservations.md)不提升339目录执行、Windows现场或默认v2状态。

2026-12-05 FL-007/015/018：[显式Connection／程序鼠标候选](testing/results/2026-12-05-terminal-connection-and-mouse.md)接Manager／Backend／UI身份复核、删除中途开连接拒绝、packed Screen所有权及applied ACK；严格程序鼠标经原Main／pane writer，真实up使用预付编码／Input容量／专用Main与native fence。密集双画面保持原8MiB准入；Go满额、Unix真实PTY与UI协议链独立记账，未升级为Windows实机或完整基础通过。copy／yank／可靠host、整体资源与公平性、自动同步／delta及D仍开放；正常runtime不注册，339设计状态不提升，不推送发布。

2026-12-05上述Connection／程序鼠标候选最终门禁：普通／race各2913 pass／2 Windows条件skip，vet／mod verify通过，887份Go输入检查前后一致；实际20套源码／产物、99模块、69输入／105原队列合同及Windows交叉构建分别留证。真实松开拒绝不重新授权、非手势空报告不误断、外来坐标空间变化撤权已回归。完整A～D仍未关闭，正常v2入口不注册，无Windows执行或发布声明。

2026-12-05 ADR-0097 [可靠宿主请求／真实输出 fence](testing/results/2026-12-05-terminal-reliable-host-output.md)：绑定本地 Session/Run／删除代次、单次 claim、原 Write 返回及累计消费回执；旧目标撤权和实际 UI 去重／退出 owner 分别验证。默认 v2 关闭；用户 yank／全部 copy 交互、整体资源公平性、自动同步／行 delta 和 Windows D 继续开放，不提升发布或339目录执行状态。

2026-12-05 FL-002/007/015/018：ADR-0097 [copy键盘／原请求yank](testing/results/2026-12-05-terminal-copy-interaction.md)新增独立512候选，原prompt／绑定同步执行、结果与事件原ID关联、订阅时序及UI消息owner回归；程序OSC52与用户yank共用真实Write消费边界。copy指针1024仍禁用，策略关闭／外部copy-command等保守限制明确；整体A2／B公平性／C行delta／D Windows门禁和默认关闭状态保持，不提升339目录执行或发布状态。

2026-12-05 FL-007/015/018：ADR-0097 [Go接收装配预算](testing/results/2026-12-05-terminal-receive-budget.md)在header后／body前付费，保留唯一数组转交typed view，固定control进展容量及真实reader退休；同一合法500×200编码probe量化分配，不提升为TUI／RSS／Windows验收。wire／102份Rust模块未变，复用f904942冻结角色并分列当前Go执行；完整A2、copy指针／B公平性、自动同步／C／D及默认启用仍开放。

2026-12-05 FL-007/015/018：ADR-0097 [Core描述符预付](testing/results/2026-12-05-terminal-core-descriptor-budget.md)补常驻结构／binding／reader报价，在原worker和未消费操作全部退休后归还；父版本对照与原Write停滞回归分别保留。仍不等于全部operation／outbox／native／OS资源或A2／B公平性／C／D通过，默认v2保持关闭。

2026-12-05 FL-007/015/018：ADR-0097 [操作owner预算](testing/results/2026-12-05-terminal-operation-budget.md)补控制／输入descriptor、完成信号和有界控制替换，以及固定queue／event信号容量；真实release继续按下时预付，早到结果／排队取消不提前归还。默认v2仍关闭，物理资源、完整公平性／C／D和Windows实机仍单列。

2026-12-05 FL-007/015/018：ADR-0097 [真实90-owner饱和](testing/results/2026-12-05-terminal-native-saturation.md)补60个普通控制＋30个输入已完成未消费时的真实ACK／事件回执／自动health及同pane peer；5个独立夹具race通过，四类保留槽负控与原shell／owner退休分别核对。只新增测试，不把该组合升级为完整公平性、资源、C／D或Windows验收。

2026-12-05 FL-007/015/018：ADR-0097 [复制手势合同](testing/results/2026-12-05-terminal-copy-gesture-contract.md)补两端原gesture关联和Go未来up帧；缺失／未来／串到键盘的ID拒绝，满额编码不临时抢quota。1024仍未启用，native Main／可靠yank预留及共享状态撤权、Connection／UI和完整B／C／D继续，不能以schema通过宣告指针可用。

2026-12-05 FL-007/015/018：ADR-0097 [未来复制事件预付](testing/results/2026-12-05-terminal-prepaid-copy-events.md)补原池分拆、同binding opaque未来事件额度、无State重入取消、预付文本／规范frame与writer消费；容量预留失败作为请求值而非终止流。真实press生成入口／Main提取和origin、完整pointer／资源／公平性／C／D仍未完成，1024／生产base关闭。

2026-12-05 FL-007/015/018：ADR-0097 [原生copy authority](testing/results/2026-12-05-terminal-copy-authority.md)保护当前v2 copy状态／键盘入口，拒绝共享上下文的peer ABA及旧CONTROL变更后的旧view，已知拒绝后checkpoint可恢复，冻结view读取／live输出不误撤权。未改变wire或legacy表示；真实pointer owner／Connection／UI、完整资源／公平性／C／D继续，1024／生产base关闭。

2026-12-05 FL-007/015/018：ADR-0097 [copy pointer候选链路](testing/results/2026-12-05-terminal-copy-pointer.md)接原Main未来yank／提取／Main预付、Go未来origin、显式Backend／Connection／UI，真实新checkpoint不恢复peer替换的旧gesture；64事件满时按下前拒绝，原shell与单次host替身Write保持。补原8MiB内的1MiB可靠接收窗口与16KiB四类control进展额度，32MiB／8MiB逻辑双满及负控分列。正常1024／base仍关闭；显式cancel／wheel／policy收尾、物理资源／完整公平性／C／D与Windows待验不提升为通过。

2026-12-05 ADR-0097 B后续（FL-007／FL-015／FL-018）：显式候选的copy-pointer取消沿原FIFO和未来owner退休，保留共享选区、不合成up；切Run先排空，原Connection／删除代次保护不变。copy键／文本Context执行前满池改为明确拒绝，执行后的不确定结果不放宽。[实际证据](testing/results/2026-12-05-terminal-copy-cancel.md)。未发布1024与默认v2关闭；A完整资源、公平性、其余B、C和Windows D继续待验，不更新为完整交付。

2026-12-05 ADR-0097（FL-007／FL-015／FL-018）语义wheel候选：真实Main分别返回历史状态与native fence，UI保留修饰键、旧页／alternate格拒绝，原Run／删除代次与FIFO保持。本地未准入后继命令不再先丢copy原owner。见[合同／兼容矩阵](TERMINAL_TRANSPORT_WHEEL.md)和[实际证据](testing/results/2026-12-05-terminal-semantic-wheel.md)。新增能力2048正常runtime／默认v2仍关闭；完整A/B、C和Windows D未完成，不把本轮当全部传输交付。

2026-12-05 ADR-0097 §4.35（FL-007／FL-015／FL-018）：clipboard-off的本地复制导航／搜索／手势与host投递分开，负订阅不等于无host权限检查；策略变化撤销旧copy stamp，防off/on ABA。原生替身验证无宿主yank／系统调用、原Run撤权及owner退休，见[报告](testing/results/2026-12-05-terminal-copy-policy.md)。其余绑定、外部命令、A/B资源公平性与自动同步、C/D仍未完成；默认v2及正常1024/2048保持关闭。

2026-12-05 ADR-0097 §4.36（FL-007／FL-015／FL-018）：显式候选接通[checkpoint自动同步](TERMINAL_TRANSPORT_SYNC.md)，transport接管ACK与UI呈现授权分离；原Main有界通知覆盖可见parser与metadata，不扫描冻结历史、不因慢UI构建中间画面。191×69真实Unix PTY、状态到期、快慢peer、原Run与重复关闭证据见[报告](testing/results/2026-12-05-terminal-automatic-checkpoints.md)。不是行delta或Windows现场修复；完整A/B、C/D及生产默认门禁保持，不提高catalog执行或发布状态。

2026-12-05 ADR-0097 §4.37（FL-007／FL-015／FL-018）：候选按[复制动作效果](TERMINAL_TRANSPORT_COPY_POLICY.md)收窄非空copy-command的整体拒绝，保留本地导航／搜索，外部yank与隐藏hook仍先拒绝；补原池Command clone准入、copy-command ABA撤权和S-复制token真实路由。真实引擎RED/GREEN与来源见[报告](testing/results/2026-12-05-terminal-copy-effect-admission.md)。复杂绑定／其他hook、完整A/B资源公平性、C行delta和D Windows门禁继续开放；正常runtime／默认v2仍关闭，不提高339目录执行或发布状态。

2026-12-05 ADR-0097 §5.3（FL-007／FL-015／FL-018）：[行增量独立组装构件](TERMINAL_TRANSPORT_DELTA.md)复用原严格 decoder，精确基线／scope／坐标／预算检查，生成不持有祖先链的完整 owner；已屏蔽显式链接不因其他行变化重新启用。见[局部及完整回归记录](testing/results/2026-12-05-terminal-line-image-assembly.md)。尚未接真实后端 delta、主接收状态机／有限resync／Connection／UI，不公布能力或称C完成；A/B及D门禁与默认关闭状态保持，不提升339目录执行或发布状态。

2026-12-06 ADR-0097 §5.4（FL-007／FL-015／FL-018）：[真实行增量正常链](testing/results/2026-12-06-terminal-line-update-chain.md)在显式候选接原AUTH／Main编码基线、独立view_update、ACK信用、锁外完整组装与Backend／Connection；191×69单行Unicode／OSC8实际JSON825B对照完整18910B，成本回退、500×200、copy转换与双client保持。基线与新编码沿原池预付，无新增worker或历史；仍构造完整编码，非CPU／RSS接受。有限resync、完整C／A/B资源公平性和Windows D未完，正常runtime／默认入口保持关闭；无catalog执行状态或发布提升。


2026-12-06 ADR-0097 §5.5（FL-007／FL-015／FL-018）：显式候选新增独立协商的有界基线恢复，保留原连接／pane及本地Session/Run／删除代次；合法旧画面退休、原首帧／总期限、恢复父子Write及末帧owner保护，最多两次连续恢复，正常更新ACK才清零。Connection/UI暂停旧格链接／表单授权和导航，保留pending为WAIT?、显示独立SYNC。实际PTY恢复、服务端旧ACK／限额、合成故障、1/5会话资源与Windows可执行验收入口见[记录](testing/results/2026-12-06-terminal-bounded-resynchronization.md)。本地证据不提升为Windows纯闲置已修或全C/D通过，固定runtime／默认v2继续关闭；没有推送或发布。


2026-12-07 ADR-0097 §6.3（FL-007／FL-015／FL-018）：补单回复槽、Allowance／已交付 Reply 描述符和请求栈容量计费；真实停读 TCP 的同 pane 快 client、五 Session 从零 view 的资源、实际线程／TCP FD 回收，以及固定无 spy runtime、历史 Alpha 5 Go 对照和独立验收 profile 见[记录](testing/results/2026-12-07-terminal-resource-runtime-acceptance.md)。普通／compact profile、默认 selector、program-only 跨 runtime 拒绝及发布状态保持；最终普通／race 各 3174 通过，五 Session 受控慢 native 与 30 分钟长测单列；恢复原始 Rust 测试后完整 Main 仍未标绿。Windows 原生整包／资源／8h、完整计费及 Main／原生调用公平性仍不得用本地部分证据签收。

2026-12-07 FL-007/015/018：ADR-0097 §6.4 [Main编码隔离](testing/results/2026-12-07-terminal-encoder-isolation.md)实施 Main 捕获→按需单编码线程→Main 身份/期限发布重验；固定排队＋执行四项，栈和描述符先付费，最后连接原 join 退休。原 Main 阻塞／writer-reuse 控制倒退均保留 RED；原 PTY 字节、同连接 pong、慢 writer、公平性及关闭回收分别验证。它不是生产默认启用、同步resize／off-focus／完整旧CONTROL账目闭合或Windows接受；完整记录保留资源、固定新runtime兼容和门禁结果，不变339设计状态、不推送发布。


2026-12-07 ADR-0097 普通入口续作：FL-013/015/018/019 增加 [实际记录](testing/results/2026-12-07-terminal-default-rollout.md)。显式验收 runtime 通过普通 `OpenTerminal` 协商 v2；旧 runtime fallback、硬失败不回退、post-bind删除／取消撤权、overlay及CONTROL通知预付和原 join、原宿主 Write期间表单前进已落地。固定 Bubble Tea 2.1.2小补丁、MIT原文／原测试／500行分片有独立验证；未升级版本。生产普通 profile 仍 v1：完整CONTROL命令／动态状态预算、同步resize／capture锁、公平性、Rust既有失败和Windows整包／实体门槛未闭合。未推送／发布，不能标记目标完整或 Windows已修复。

2026-12-07 ADR-0097 §6.6（FL-007／FL-015／FL-018）：从573bdd6c补原reader在AUTH前的有限接纳及原join计费，完整LF/半UTF-8跨超时命令、CONTROL解析与迟到Main owner、动态保留状态和轮转、Main64项批次、非阻塞view观察。实际RED/GREEN及兼容/资源/构建记录见[本轮记录](testing/results/2026-12-07-terminal-control-admission.md)。原结果/格式producer、同步native/capture与off-focus、本轮固定整包/Windows门禁仍须逐项核对；不因这些子项通过改变339设计catalog或宣称生产默认完整完成。未推送、发布或操作用户安装。

2026-12-07 ADR-0097 §6.7（FL-007／FL-015／FL-018）：单目标 v2 capture 改为非阻塞 parser 捕获、原 owner 延后回同一 Main FIFO；viewport／首帧／关闭尺寸政策通过原 pane writer 的有界 native resize 作业完成。双 pane 原 native 调用 900ms＋有限后台输出时，五轮前台取屏／控制／精确输入继续前进；取消、失败、句柄真实退休和旧 parser 身份有回归。[实际报告](testing/results/2026-12-07-terminal-main-operations.md)保留 Rust 原 92 失败集合、全 Go／定向 PTY 与新固定候选 runtime 证据。复杂格式／CONTROL producer、原生 copy 和一般后台 pane 的本地缺口、Windows 整包／升级回退／8h 门槛均未关闭；普通 v2 仍未默认，不推送或发布。

2026-12-07 ADR-0097 §6.8（FL-007／FL-015／FL-018）：[CONTROL格式生产](testing/results/2026-12-07-terminal-format-production.md)增加Root／join／modifier扩张的预付预算、递归／部分扫描与glob工作步、同步read-only结果的原writer容量所有权及失败代次。实际精度panic／原Main退出、过大中间值、递归和join、临时额度过度保留均有RED／GREEN；正常格式、独立订阅和原shell输入复验。同步`#()`、其他getter／regex／结果producer、legacy及一般后台公平性仍有本地事项，Windows D另列；保持普通默认关闭，不提高设计catalog或发布状态。

2026-12-07／08 ADR-0097 §6.9（FL-007／FL-015／FL-018）：[legacy输入准入](testing/results/2026-12-07-terminal-legacy-input-admission.md)补无tracker的数据／注入计费、实际Main整次paste预付及未接管连续字节的有界合并，原64项／256KiB／32MiB不放宽；原100KB压力和注入FIFO均复验。新注册6项旧native合同，不回填历史执行。同步格式子进程双pane仍有约706ms真实RED，原无界大paste接受门禁冲突明确保留；本地余项、完整Rust和Windows D未签收，普通默认继续关闭，不推送发布。

2026-12-08 ADR-0097 §6.10（FL-007／FL-015／FL-018）：候选格式捕获替换先算完整大小再生产，极值／Unicode裁剪去掉未计费rune数组，16处scoped parser读取不再等待繁忙pane。动态订阅保留旧值及原节奏，一次性busy只返回原命令的一个错误，不重放／关闭原连接。RED／GREEN、固定源、原始Rust对照及actual CONTROL证据见[记录](testing/results/2026-12-08-terminal-format-operators.md)。同步`#()`、完整格式／native资源公平性和Windows门槛未完成，普通默认不提升，没有推送发布。

2026-12-08 ADR-0097 §6.11（FL-007／FL-015／FL-018辅助收尾）：原格式解释器接只读Context，AppState adapter保持旧语义；求值Frame与无原生状态provider合同验证懒分支／每occurrence顺序、旧借用调用和标志恢复。见[记录](testing/results/2026-12-08-terminal-format-context.md)。这是worker前的源码边界重构；Main RPC／实际有界脚本作业未接通，同步`#()`仍阻塞Main。未改runtime pin／普通默认，未提升Windows或catalog执行状态，没有推送发布。

2026-12-08 ADR-0097 §6.12：FL-018／终端v2候选接通CONTROL-owned只读格式的4项固定作业与同Main FIFO观察，真实慢`#()`不再阻塞兄弟pane；原输入／控制回归、完整Rust差异、资源及Windows交叉构建见[实际记录](testing/results/2026-12-08-terminal-format-jobs.md)。这不是全部CONTROL／动态格式计费完成，也未启用普通默认或完成Windows实机门禁；没有推送／发布。

2026-12-08 ADR-0097 §6.13：FL-018候选将格式展开结果改为typed成功／失败，失败不会写入选项／环境或选择if-shell分支；CONTROL-owned复用固定作业，原生CLI的-F条件回原server且格式交接失败不本地重放。实际9KiB RED／GREEN、正常分支、超时／慢展开及完整对照见[记录](testing/results/2026-12-08-terminal-checked-expansion.md)。legacy owner／动态格式预算、Windows和默认启用仍待完成，不推送／发布。

2026-12-08 ADR-0097 §6.14：FL-018候选将真实AUTH后的legacy只读格式接原请求owner及固定作业，已复现的普通CLI慢格式不再堵住Main；独立8项来源／2s期限、结果保留、4个CONTROL共存及旧64KiB paste回归见[实际记录](testing/results/2026-12-08-terminal-legacy-format-owner.md)。CLI列表前端、raw checked／动态格式／原生getter及Windows仍有明确剩余，普通默认未推广；不推送／发布。

2026-12-08 ADR-0097 §6.15：FL-018候选补普通列表CLI完整回复／EOF、绝对期限与有界缓冲，修复慢格式被500ms读错误变成空成功；真实后端与受控CLI证据分开见[记录](testing/results/2026-12-08-terminal-listing-response.md)。普通默认、剩余原生／动态预算及Windows门槛保持，没有推送发布。

2026-12-08 ADR-0097 §6.16：FL-018候选给真实raw checked展开独立阶段owner，后继值以额度Hold随原Main请求退休，避免短格式deadline影响后续长正文。实际raw双pane RED及失败／正文／条件生命周期见[记录](testing/results/2026-12-08-terminal-legacy-checked-owner.md)。内部getter／动态状态、Windows及默认推广仍开放，不推送发布。

2026-12-08 ADR-0097 §6.17：FL-018候选在同步输出未释放前缀时移交已有buffer，消除大容量空Vec的逐批重复生产；原4MiB容量／1s超时／字节语义保持。[记录](testing/results/2026-12-08-terminal-sync-gate.md)区分生产函数片段、实际PTY、完整Rust及Windows交叉构建。普通默认及其余预算／实体门槛未因该局部修复提升，不推送发布。

2026-12-12 ADR-0097 §6.18：FL-018候选补漏掉的pane_current_path scoped parser锁和OSC元数据首次复制准入，真实解释器RED／GREEN见[记录](testing/results/2026-12-12-terminal-format-observation.md)。内部原生getter／动态状态及Windows整包、真实交互、8小时闲置仍开放，普通无标签默认尚未推广，不推送发布。

2026-12-12 ADR-0097 §6.19：FL-018候选将格式作业中的current-command/path原生fallback交给既有有界worker，Main只取快照并复核原Run／hint身份；期限／撤权一次回复，额度保留至迟到native真实退休。700ms Main阻塞、超期3500ms及Unicode名称边界的RED／GREEN见[记录](testing/results/2026-12-12-terminal-native-format-observation.md)。内部动态／长期状态与Windows门槛仍开放，普通默认未切换，不推送发布。

2026-12-12 ADR-0097 §6.20：FL-018候选将CONTROL定时订阅接原固定格式池／Main FIFO，后台最多2项并保留2项前台容量；订阅代次、原pane／Run和正常EOF在发布前重验，取消不提前退原生占用。真实700ms阻塞及通知／ABA回归见[记录](testing/results/2026-12-12-terminal-control-subscriptions.md)。内部status／长期状态、完整Rust与Windows门槛继续分别核对；普通默认未切换，不推送发布。

§6.20本地实现提交`8122e152`：订阅700ms时兄弟checkpoint从713423µs降至700–862µs；封版Rust4900／95／1与原失败名称一致，Go／race各2939通过，普通／慢TCP共15000输入及原RSS门槛复验通过。准确source／Windows runtime及干净八Go程序仅为本地材料，实机与普通默认门槛未提升。

2026-12-12 ADR-0097 §6.21（FL-018／FL-015）：继续Main非阻塞观察，定位数据tick鼠标归属与housekeeping OSC52会等待后台parser，标题／进度同类入口也有实际RED。模式及alternate在同次快照读取，忙时保持授权／旧标题／原one-shot；命名pane的alternate格式沿真实target读取。范围、逐步失败及复验见[记录](testing/results/2026-12-12-terminal-main-metadata-observation.md)。内部status／长期预算及Windows／普通默认门槛未提升，未推送发布。

§6.21本地代码`ffdeff1d`：后台900ms原parser暂停的前台checkpoint从757381µs降至2132–2807µs，原one-shot／scope／shell及命名pane的mode恢复通过。完整Rust4906／95／1无新失败，Go／race各2939通过，固定runtime／八Go程序及原资源门槛分别留证。内部native／status／其他Main producer和Windows／普通默认仍开放，不推送发布。

2026-12-12 ADR-0097 §6.22（FL-018／FL-015）：默认ListPanes／AllPanes复用原有界格式worker及真实来源预算，关闭带-F与默认路径的Main差异；逐目标history、完整拒绝、默认CLI错误与-F数据边界及-a完整回复见[记录](testing/results/2026-12-12-terminal-default-listing-fairness.md)。实际900ms双pane压力与正常源码／fault分开；内部native／status／长期预算及Windows／普通默认门槛仍开放，不推送发布。


§6.22本地代码`cf772f1a`：900ms后台原parser暂停下，默认列表使checkpoint905934µs的RED降至2520–3513µs；AUTH／CONTROL／CLI完整拒绝与原身份恢复通过。完整Rust4911／95／1无新失败，Go／race各2939通过，原资源门槛与准确runtime／八Go程序分别留证。普通默认及内部native／status／长期状态、Windows整包／真实交互／8小时闲置仍未签收。

2026-12-12 ADR-0097 §6.23（FL-018／FL-015）：内部status/tab的#()刷新接原四worker与后台保留门槛，补有界stdout、typed结果持有、cache寿命／TTL容量与原Run撤权；晚结果不覆写同步新值。原Mutex／键预算／真实三个并行helper的RED、旧语义及后续门禁分别见[记录](testing/results/2026-12-12-terminal-background-format-budget.md)。完整内部求值／长期状态、Windows和普通默认尚未签收，不推送发布。


§6.23本地代码`a19ace2c`：真实status/tab从3项并行helper收敛为最多2项，在700ms慢helper／后台输出下前台可用；旧TTL、完整结果、Run撤权与额度保留通过。完整Rust4919／95／1，无新增失败（6项冷池假设有确定warm RED及严格修正），Go／race各2939通过；正常native135、兼容9、显式backend78与原资源门槛通过。Windows只交叉构建，普通默认／全status预算／进程级console锁等仍待闭合，无推送发布。

2026-12-12 ADR-0097 §6.24（FL-018／FL-015）：内部status／Tab求值接原完整producer预算，状态字段持有到frame组装，Tab缓存直接有界序列化；拒绝装饰仍保留窗口身份／合法字宽，资源失败不结束Main。原1MiB padding的status／Tab最大单分配1048576／2097330B降为224／256B。实际回归与剩余范围见[记录](testing/results/2026-12-12-terminal-render-format-budget.md)，不把局部通过当普通默认或Windows验收。
§6.24实际：六项新Rust＋原9项异步格式通过；完整4925／95／1与基线同95失败。真实native138、兼容9、显式backend78、资源23与host11通过；Go／race各2939通过／232 opt-in跳过。配套Windows runtime只构建／no-run，不签收实体交互。原8／16MiB资源门槛未放宽，普通默认与剩余Main native／长期状态仍开放。

2026-12-12 ADR-0097 §6.25（FL-018／FL-015）：内部pane_current_command/path改用绑定原Run的有界观察，复用原格式worker、native策略及两项前台保留，OSC优先；3s过期／关闭不退款仍未返回的调用。受控400ms Main等待RED及生命周期、工作预算、公平性证据见[记录](testing/results/2026-12-12-terminal-render-native-observation.md)。普通默认与Windows实体／其他Main查询、长期状态仍开放。
§6.25实际：新增native7项、原内部6项／policy4／render9通过，完整Rust4932／95／1与基线同95失败；Go/race各2939通过。真实PTY先复现status更新但Tab空，修正结果changed→meta_dirty后20项三轮141通过，兼容9／显式backend78／资源23／host11通过。正常输入尾部较上一轮升高但仍在原门槛内，逐轮保留，不归因或重跑抹去；Windows仅构建／no-run，默认及其他Main/长期预算继续开放。

2026-12-12 ADR-0097 §6.26（FL-018／FL-015）：辅助WindowDump装饰接原预算，最终JSON直接计费并持至socket；parser busy在本次scope拒绝整份预览，不发空白成功，普通layout API边界保留。1MiB padding与400ms parser锁RED／GREEN及余项见[记录](testing/results/2026-12-12-terminal-preview-budget.md)。原typed layout/其他Main调用和Windows仍待闭合，普通默认未启用。

2026-12-12 ADR-0097 §6.27（FL-018／FL-015）：内部Async C搜索与native共用原有界观察owner及前台保留slot；所有C provider共用pattern／Regex／格数／work预算，wide continuation不插假空格，缓存绑定实际画面及scrollback。预算／Main／scrollback／Unicode／work及真实PTY失效通知RED／GREEN，身份／寿命／双pane公平性见[记录](testing/results/2026-12-12-terminal-render-search.md)。普通默认仍未切，typed layout、其他legacy／native和Windows门禁保持开放。

2026-12-12 ADR-0097 §6.28（FL-018／FL-015）：辅助WindowDump typed graph接原8MiB snapshot Budget／全局32MiB，预付Vec／文字／颜色／标题／OSC 8，Owned持至序列化后字段退休；结构及工作限额、Unicode正常尺寸兼容见[记录](testing/results/2026-12-12-terminal-typed-layout.md)。同步构建／批次公平性和其余legacy／长期状态及Windows仍需验证，普通默认不提前切换。

§6.28补验：11项typed单测；真实PTY 23个top-level三遍150含subtest、兼容9、显式profile78通过。500×200三并发preview下原输入／控制成功，四query饱和整条资源拒绝；这不是无界查询或同步Main时间隔离保证。Rust95基线失败不变，Windows只有构建，完整预算及默认门槛仍开放。

2026-12-12 ADR-0097 §6.29（FL-018／FL-015）：旧DumpLayout受控parser锁405905µs RED，命令入口复用typed预付预算／SharedText owner，有限freeze journal先全量try-lock后同步，明确busy/resource/invalid且不退出Main；完整编码成功后才发布copy端点。persistent native popup唯一owner移动，不克隆；native核心长期预算另列。[证据](testing/results/2026-12-12-terminal-legacy-layout.md)区分夹具／驱动错误、Unix真实协议和Windows构建；旧自动fast-layout、其他长期状态与默认门槛仍开放。

§6.29实证补充：11新增定向通过；Rust4973pass／95继承fail无新增。真实stdout确认后的120输入／控制、100完整布局／20busy均保持原scope；旧24项三轮153含subtest及强化夹具普通／race各3遍、兼容9／显式profile78通过。原五轮资源门槛通过，Windows只构建，默认未晋级；初版夹具及失败均单列保留。

2026-12-12 ADR-0097 §6.30（FL-018／FL-015）：旧自动fast view／dump-state纳入非阻塞parser观察及有限生产预算，纯画面busy按原身份／期限／reply及CONTROL owner有界FIFO等待，跨客户端轮转；自动copy refresh保留dirty，完整legacy frame后提交endpoint。CONTROL正文先付费，timeout／EOF不再空成功，终态首因及排序／临时target恢复受回归保护。[实际记录](testing/results/2026-12-12-terminal-fast-view.md)单列RED／夹具错误、定向56项、本地PTY及后续门禁。普通默认、Windows升级回退／实体交互／8小时闲置仍按原门槛，不推送发布。

§6.30实证：Rust4991pass／95原fail无新增，真实25项三轮156含subtest、race探针3遍、兼容9／profile78通过；五轮原资源23及host11通过，RSS仍在8／16MiB原帽。Go普通／race各2939pass／239显式环境skip，500行等门禁通过；Windows仅交叉构建，tree／bindings等外层预算和实体门禁尚未闭合，未切默认。

2026-12-12 ADR-0097 §6.31（FL-018／FL-015）：Tree借用原字段直接有界JSON，bindings保留原formatter并在调用前预付；元数据缓存／ListTree回复持容量至真实退休，失败整条拒绝，纯capture不越过input。真实Main合法引号prefix生成坏JSON的RED已有C-b对照，prefix／prefix2完整编码后嵌入，键位不改。[记录](testing/results/2026-12-12-terminal-tree-bindings.md)含三个分配RED、定向73项及最终构建／门禁。普通默认与Windows实体／整包／8小时门槛保留，不推送发布。

§6.31实证：最终Rust5008pass／95同名原fail／1ignore，无新增；17 metadata＋56相邻回归、真实26项三遍159含subtest、race probe3遍、兼容9／profile78、五轮资源23／host11均通过。Go普通／race各2940pass／240显式环境skip，旧compact日志观察器竞态已按连接身份修正、反序与原路径race共300通过。Windows仅交叉构建；原AppState／native长期预算和§9实体门槛仍开放，未切普通默认。

2026-12-12 ADR-0097 §6.32（FL-018／FL-015）：native popup独有String连同原lease保持到Mode实际退休，plain/title／history按生产容量计费；Main popup及floating overlay的parser观察接原有界busy延期，保留请求／CONTROL owner及原target，完整失败而非空白成功。实际400ms持锁407877µs RED→42µs busy，浮动23µs；菜单原始key坏JSON改通用转义，18项定向通过。[实际记录](testing/results/2026-12-12-terminal-popup-storage.md)保留原RED及fixture／零测试错误，完整门禁后续追加。原run-shell生产端／native创建等与Windows实体／整包／8小时门槛保持，不切普通默认、不推送发布。

§6.32实证：Rust5026pass／95同名继承fail／1ignore，无新增；最终28项native三遍165含subtest、popup＋raw race6、兼容9／profile78、五轮资源23及host11通过。raw2473B exact SHA256与原Scope另验；原默认line editor快速burst差额在直接PTY也出现，未把written当接受，计数oracle明确私有关闭line editing。最终Go普通／race各2940pass／242显式环境skip，其余门禁通过，Windows只有构建；长期生产端／实体门槛仍未闭合，不切普通默认。

§6.32本地交付：产品`164e3442`干净树构建ordinary／acceptance共8份Windows EXE，332-member源ZIP／manifest／MIT与runtime3文件共14材料逐项摘要通过；后续证据提交另列。未安装、执行Windows或签收portable升级／回退，普通默认仍false。

2026-12-12 ADR-0097 §6.33（FL-018／FL-015／FL-005）：捕获型 `run-shell` 三入口共用原固定 worker、单个实际未退休作业、共同池预付／前台 headroom及256KiB合并输出帽；开始和完成核对原Session／pane／连接，关闭／超时不重放或提前退款。补PERSISTENT监视器发送接线、正常CONTROL关闭与target首次复制前拒绝。9项native、4项collector及1项headroom定向已有通过；真实7项PTY三遍27含subtest及两项race三遍6通过。[实际报告](testing/results/2026-12-12-terminal-run-shell.md)保留初轮完整套件新增7失败与原断言不减的测试适配，最终完整对照单列。只推进显式验收profile摘要，普通默认、长期原生边界及Windows实体／整包／8小时门槛保持，未发布。

§6.33最终：Rust5040pass／95逐名相同继承fail／1ignore，新增失败0；38项定向、原生PTY27含subtest／race6、兼容9、profile78及默认边界2通过。产品`a06c55f8`干净树构建ordinary／acceptance共8份Windows程序，连同固定runtime及源码／许可14材料逐项校验；只为本地验收准备，不是Windows执行、安装、发布或全v2接受。详情及原102失败见上节报告。

2026-12-12 Windows v2首轮（FL-018／FL-015／FL-016）：固定6cabe8e3候选在Win10 19045实际10s普通OpenTerminal／原shell与Session/Run／resize恢复1pass零skip；五项共同原生合同4pass、CLI helper遗漏bundle失败，最小测试修正与复验分开。[Windows记录](testing/results/2026-12-12-windows-terminal-v2.md)保留原失败；8h、桌面、整包升级回退和整体v2仍未通过。

Windows后续：仅测试helper修正`3653de99`后同五项原生合同5顶层＋6拒绝子测试全部pass、零skip，CLI原进程／重开／显式stop通过，产品/runtime字节不变。固定bundle的8h原shell测试于北京时间2026-12-13 00:00:24实际启动，独立任务仍running；原shell身份与ConPTY实际加载摘要已有只读证据，预计08:00左右结束，尚无最终结果。保留初轮失败，Windows整体／实体／整包及普通默认状态不提升。

2026-12-13 FL-018/020、FR-11/14：按用户澄清与 [ADR-0105](adr/0105-pet-session-activity-aggregation.md)，桌宠从全部当前 Session 聚合：到期待人工优先 WAIT，全部有有效空闲观察才 FREE，其余 RUN。后台与未开 Tab 同算，缺失／过期不误报空闲；原 pending／snooze／点击身份与输入授权保持。增加三个临时标量，不新增后端采样／进程。[本地 RED→GREEN 与检查](testing/results/2026-12-13-pet-session-activity.md)单列，后续 clean `2c88c26b` 的 Windows UI546/1462（12 skip）、pet39/62（1 skip）通过，原 v2 Status Test demo 已更新，2/2后台runtime身份保持、data读写0；新桌宠真实多会话实体流程仍待验，不提升完整接受。

2026-12-14 FL-015／FL-018、FR-11／FR-12：[ADR-0112](adr/0112-retained-terminal-views.md)取消末帧 512 KiB 总限制，默认 v2 最多保留十个后台连接和最新帧，250ms 后台读取，切回原连接；UI 代次与绑定分开，旧输入回执失效。淘汰／关闭／删除／断线／退出释放原 owner。[本地检查](testing/results/2026-12-14-retained-terminal-views.md)与尚未执行的 Windows 实体、资源和发布分别记录。

2026-12-15 FL-001／FL-002／FL-018、FR-01／FR-02／FR-11：[ADR-0113](adr/0113-native-shell-history-completion.md)为新建普通 PowerShell 提供 History 行内建议、RightArrow 接受、Tab 候选／路径补全、Ctrl+R 与前缀历史；原生 PSReadLine 2.4.5 固定包与明确程序集读行桥接，Agent／其他 shell 原生输入保持。用户原 Launch 不持久化派生脚本，缓存校验／禁用及复杂参数排除有回归。[检查与未完成门槛](testing/results/2026-12-15-shell-history-completion.md)分别记录，不提升整体 Windows 接受或发布。

2026-12-16 FL-020／FL-018、FR-14／FR-11：[ADR-0124](adr/0124-deveco-terminal-form-attention.md)补 DevEco 原生提问／审批面板识别，前台与后台 live-grid 共用有界规则，approval／question 经既有列表／宠物显示 WAIT?；不要求 HTTP 配置，不提交答案或批准。源码派生合同覆盖窄窗、无分隔侧栏、去重、原身份、旧帧与清除；[本地证据](testing/results/2026-12-16-deveco-attention.md)和真实 DevEco／Windows／发布边界分开。

2026-12-16 FL-020／FR-14：[ADR-0125](adr/0125-http-question-sse-fallback.md)修复 SSE 建连失败阻止 GET question 补漏；原单 worker 串行校准、10 秒 fallback 下限、来源降级、失败保留与撤销语义保持。HTTP／存储／UI／宠物的[本地模拟证据](testing/results/2026-12-16-http-question-sse-fallback.md)与真实 CodeAgent／Windows 及发布分列。

2026-12-17 FL-001／002／018、FR-01／02／11：[ADR-0126](adr/0126-shell-reader-nullable-signature.md)按 PSReadLine 2.4.5 实际 ABI 绑定 Nullable[bool]；严格程序集匹配回归与真实本地 PTY 验证通过，安全回退与首命令一次／重连不重放保持。Windows 旧模块环境启用补全不得以退回 2.0.0 验收；[本轮证据](testing/results/2026-12-17-shell-reader-signature.md)与 Windows／demo 门槛分列。
