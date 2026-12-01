# Markdown Ctrl+点击：Alpha 3 与 main 的代码定位

2026-12-01。本轮仅诊断，**产品源码、行为、配置、依赖均未修改；没有连接 Windows、启动真实编辑器或读取用户文档，也没有推送／发布**。合成文件只在测试临时目录，编辑器均为计数／返回错误的替身。结论是可复现的代码条件，不把它们全部判为用户现场原因。

## 版本与执行范围

- 已知公开／此前交付版本：[v0.1.0-alpha.3](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.3)，产品提交 **3835d8427d876b80212a1c5ec4fc931888dba36b**。公开页面与本地发布记录相符，exe SHA256 `4aecf297f8b93a607c6c098baf3df633a132a646ad43927bf50f1c0022d99522`。离线机器目前的实际 exe／参数未知，不能把已知交付当现场二进制指纹。
- 本地 main 固定 [bc1084719089904f1c473a02eca37977c196afb4](https://github.com/liuhui-code/agent-session-desk/tree/bc1084719089904f1c473a02eca37977c196afb4)（本地提交可能尚未公开；Git 本地对象可复查）。删除、BTab、流分型、有界逻辑键事件等已有提交完整保留。两版的文档识别／路径解析／打开策略及点击路由等 **13 个核心文件逐字节相同**，见[源码对照](2026-12-01-markdown-click-evidence/core-source-comparison.json)。main 的屏幕读取失败分型等差异没有添加 link 字段。
- 在两个独立临时源码快照运行相同诊断测试；原始 575／598 个文件分别与 Git 归档相符，只增加三份同 SHA 的测试文件，见[完整性记录](2026-12-01-markdown-click-evidence/snapshot-integrity.json)。这些不是安装包或 Windows 执行。
- psmux 使用 Alpha 3 附件源归档 SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`。宿主源码另固定 Microsoft Terminal **v1.25.3131.0**；不将其源码等同内层 SDK DLL 的现场执行结果。

## 1. 链路与第一个确定缺口：OSC 8 的目标在 Go 解码时丢失

输出分四种，不能因为文字可见就认定链接语义仍在：

| Agent 原始输出 | 固定后端及当前 Go 工作区的实际行为 |
| --- | --- |
| 裸路径 `C:/synthetic/docs/plan.md` | 路径作为字符保留，可由文本识别器命中；仍受焦点、行边界及文件校验限制。 |
| 字面 `[文档](C:/synthetic/docs/plan.md)` | 后端把 Markdown 标记当普通字符；Go 的基本 inline 识别器提取目标，点击标题也可命中。若 Agent 已把标记渲染成纯标题，这份目标就不在显示文本里。 |
| 字面 `file:///C:/synthetic/docs/plan.md` | URI 作为字符保留，可走文本识别；宿主若另行识别为超链接，可能优先消费点击，见下一节。 |
| OSC 8：标题“查看文档”，隐藏目标为 file URI | psmux 保留 URI，但 Go Run 丢弃它；显示标题没有可识别 `.md` 时，应用不会调用解析／打开。标题本身像文件名时，应用会错误地退回“按显示文字解析”，并非使用 OSC 8 目标。 |

固定源的具体位置：`crates/vt100-psmux/src/perform.rs:304–315` 拼合 OSC 8 URI，`screen.rs:1079` 存入链接表，`parser.rs:55` 的 snapshot 克隆 screen；`src/layout.rs:50/111/171` 让链接变化分 run 并序列化 `link: Option<String>`。**不是 psmux 解析器不支持 OSC 8**。源读入线程到 parser 的路径在 `src/pane.rs:4106/4440`，本轮没有执行 Windows ConPTY，不能据合成输入判断现场 ConPTY 前后的原始字节。

本机实际运行固定 vt100 解析库与原样提取的 serializer，7 组输入的实时／snapshot 序列化结果逐对象相同，OSC 8 URI 仍在 `rows_v2.runs[].link`。随后把生成帧交给两版真正的 OpenPSMux/readScreen：

- [screen.go:56](../../../internal/terminal/screen.go#L56) 的 Run 只有 text／fg／bg／flags／width，没有 link。
- [psmux_screen.go:42](../../../internal/terminal/psmux_screen.go#L42) 普通 JSON Unmarshal 忽略未知字段，得到的 Screen 再编码已没有 URI。
- [render.go:25](../../../internal/terminal/render.go#L25) 只重绘文本与生成的 SGR，不恢复 OSC 8；[workspace_document.go:47](../../../internal/ui/workspace_document.go#L47) 也只拼接 run.Text。后续重绘／缓存不能恢复已经没有保存的 URI。

最小合成字节（这里的 `\x1b` 表示 ESC，不是让用户执行命令）：

```text
\x1b]8;;file:///C:/synthetic/docs/plan.md\x1b\查看文档\x1b]8;;\x1b\
```

生成帧含 `{"text":"查看文档","link":"file:///C:/synthetic/docs/plan.md","width":8,...}`；两版点击后 resolver=0、editor stub=0。反例：标题若是完整 `C:/synthetic/display.md`，即使 URI 指向另一文件 real.md，当前应用仍解析 display.md；因此 **“所有 OSC 8 都完全不能点”也不成立**。标题 `plan.md` 则按相对路径解析，若当前目录不存在该文件，后续会失败；本轮没有在用户目录制造或打开同名文件。

辅助全屏 attach 另论：[workspace_navigation.go:40](../../../internal/ui/workspace_navigation.go#L40)／model.go:318 交给原生 psmux 客户端，已不是这个 Go 工作区点击入口。固定 `src/client.rs:536/600/2313/9314` 会在画面后补画 OSC 8，不能将 Go Run 的缺口套到 native attach。

## 2. Ctrl、坐标与消费者：哪些条件已确定，哪些没有

宿主参考 [TermControl.cpp:1985](https://github.com/microsoft/terminal/blob/v1.25.3131.0/src/cascadia/TerminalControl/TermControl.cpp#L1985) 将修饰键和换算后的位置交给 [ControlInteractivity.cpp:248](https://github.com/microsoft/terminal/blob/v1.25.3131.0/src/cascadia/TerminalControl/ControlInteractivity.cpp#L248)。后者 **先**检查 Ctrl+左键处是否有宿主已识别的超链接，非空就处理它；否则才考虑 VT 鼠标，Shift 还会抑制 VT 鼠标。此行为是源码确认，现场是否识别到链接／是否发送事件尚无记录。宿主这条路径走它自己的 URI／文件关联策略，不走本应用的 system-notepad 选择；[TerminalPage.cpp:2843](https://github.com/microsoft/terminal/blob/v1.25.3131.0/src/cascadia/TerminalApp/TerminalPage.cpp#L2843) 有 URI 检查、可能的确认及 ShellExecuteExW。不能直接说“Windows Terminal 一定吞掉了点击”。

应用正常工作区请求 [MouseModeAllMotion](../../../internal/ui/home_view_frame.go#L116)。固定 UV `decoder.go:1593/1661` 对 SGR 鼠标解码；本地探针把真实 `ESC[<16;x;yM` 送给该解码器，再把事件交给实际 Model.Update，确认 Ctrl+左键及一基转零基坐标能进文档分支。它不证明物理 Windows 鼠标／DPI 的输入。

[workspace.go:234](../../../internal/ui/workspace.go#L234) 先处理已有文档意图的释放／移动；模态有自己的输入消费者。常规点击在 [workspace_mouse.go:39](../../../internal/ui/workspace_mouse.go#L39) **先文档、再程序鼠标、再复制手势**。文档分支用 [workspace_document.go:38](../../../internal/ui/workspace_document.go#L38) 要求：左键、仅 Ctrl（允许锁定位）、终端已聚焦、连接可交互且不切换、无已有程序／复制按住手势；坐标减当前 g.x/g.y 并取实际 frame/view 尺寸交集。复制搜索提示也会拒绝。普通 copy browsing 本身不拒绝。

实测反例：`WantsMouse=true`、无 CopyPrompt 的 `CopyMode=true`、Ctrl 加锁定位，正常引用都调用一次编辑器替身且不发送终端输入。它们不能被笼统当现场原因。管理焦点的第一次 Ctrl+点击只取得焦点，不顺带打开；Ctrl+Alt／活动手势／搜索提示／隐藏文本的守卫均能复现。前置识别失败常直接返回 false，不改状态文案，用户可能只感到“没反应”；若 Agent 正在请求鼠标，未命中的点击才可能继续进入它的鼠标路径。

宿主输入有两个边界，不应把“Ctrl 按住了”直接等同应用收到 Ctrl+点击：

- 固定 Microsoft Terminal 的 [TermControl.cpp:1985](https://github.com/microsoft/terminal/blob/v1.25.3131.0/src/cascadia/TerminalControl/TermControl.cpp#L1985) 传递像素位置和修饰键；[ControlInteractivity.cpp:248/272](https://github.com/microsoft/terminal/blob/v1.25.3131.0/src/cascadia/TerminalControl/ControlInteractivity.cpp#L248) 将像素换为终端格，**Ctrl+左键且宿主 GetHyperlink 返回非空时，先处理超链接，再考虑 VT 鼠标报告**。首次单击发起打开；Shift 会在 :683 抑制 VT 鼠标。宿主的 [TerminalPage.cpp:2843](https://github.com/microsoft/terminal/blob/v1.25.3131.0/src/cascadia/TerminalApp/TerminalPage.cpp#L2843) 另做 URI／file 转换、允许性检查和可能的确认，最终 ShellExecuteExW。这条路不经过应用的 notepad 参数；必须先证明宿主识别了目标，不能假定裸路径都会被抢走。Go 工作区重绘未保留 OSC 8，因此源 Agent 的隐藏 URI 本身不会由此重现给外层宿主；宿主可能对可见文本另作自动识别，尚未实测。
- 当前工作区 [home_view_frame.go:116](../../../internal/ui/home_view_frame.go#L116) 请求 AllMotion。固定 Ultraviolet `6b8d4baf91b4` 的 [terminal_reader_windows.go:130](https://github.com/charmbracelet/ultraviolet/blob/6b8d4baf91b4/terminal_reader_windows.go#L130) 把原生 MOUSE_EVENT 的坐标、左右 Ctrl／Alt 与 Shift 合为 SGR 鼠标；[decoder.go:1593/1662](https://github.com/charmbracelet/ultraviolet/blob/6b8d4baf91b4/decoder.go#L1593) 将 SGR 的 1-based 坐标减一，bit16 还原 Ctrl。Bubble Tea 2.1.2 的 [input.go:28](https://github.com/charmbracelet/bubbletea/blob/v2.1.2/input.go#L28) 转成 MouseClickMsg；应用 [workspace_mouse.go:39](../../../internal/ui/workspace_mouse.go#L39) 先文档、再程序鼠标、后复制选区。本轮合成 SGR 经过真实解码器进入模型，**没有执行 ReadConsoleInputW**，因此不证明现场原生记录已到达。

补充可选接口对照：真正实现 ProgramMouseConnection 的替身也证明有效引用由文档分支先消费、打开一次、下游零写入；将同一行换为无引用文本后，点击只转发一次给程序鼠标替身。UI 的文档 resolver 返回合成结果；临时文件真实解析及原 Run／cwd 校验另由 document／manager 测试覆盖，不能把分段探针合称真实端到端。

## 3. 第二个确定断点：满宽／疑似续行守卫过于宽泛

[workspace_document.go:65](../../../internal/ui/workspace_document.go#L65) 在调用 At 之前拒绝“当前行到右边界”或“上一行到右边界”。它看的是整行，不是候选路径自身，也没有 hard newline／soft wrap 来源标记。

两份源码均复现：

1. 一行 `│ C:/synthetic/plan.md ...空格... │` 正好 W 格。路径完整、边界明确，单独 At 能命中，UI 仍在 resolver 前拒绝。
2. 固定解析器输入 `X×100 + CRLF + C:/synthetic/docs/plan.md`。第二行路径完整；仍因上一行满宽拒绝。不是只有真正跨行路径才会失败。

这是原有保守策略在新输出形状上的确定限制，并非本地 main 新快捷键提交引入。不能直接删除全部边界检查、猜拼多行后打开文件；真实截断／续行路径仍需安全处理。

另观察到特定前缀 `a + U+200D + 🔥 + 空格`：固定 backend 报告 C 在列 2，Go x/ansi 对拼接文字算列 4；按 backend 列构造点击未命中。At 在 [links.go:25](../../../internal/document/links.go#L25) 重算字符宽度，并非使用每格映射。这只证明两个坐标来源不一致；**宿主重绘后 C 实际在哪一格未测，不能把该例升级为物理点击必然错位**，也不推广成所有中文／emoji 都错误。

## 4. 已进入分支后的本地路径与打开策略

[links.go:14](../../../internal/document/links.go#L14) 的识别不是完整 CommonMark：完整裸路径、引号／反引号、基本 `[标题](路径)`／角括号 href 可用；裸路径含空格会被拒绝，复杂嵌套或带 title 的 Markdown 也不自动还原。合成检查的正反对照与守卫分开计数。

[resolve.go:13](../../../internal/document/resolve.go#L13) 先提取 `.md/.markdown` 文件部分，支持 `:行[:列]` **或** `#锚点`，不支持 `:12#L12` 两种混用；它们不用于编辑器跳转。普通 Windows 绝对盘符及 `file:///C:/work%20space/plan.md` 的词法分支通过；drive-relative、root-relative、UNC／设备、`file://localhost/...`（Host 非空）、非 file URI／ADS 等被拒绝。`file:/C:/...`、编码成 `%2E` 的扩展名也过不了当前入口。环境值和 `~` 不展开。

Windows 词法探针原样提取 referencePath／NeedsDirectory，借助 Go 1.27.4 原 Windows IsAbs／FromSlash 等纯函数和显式 namespace／GOOS 适配在宿主运行；**没有执行 Windows 文件系统、EvalSymlinks 或 Windows API**。相对路径与真实存在／普通文件校验另外使用原产品函数和临时文件验证。

[Manager.ResolveMarkdown:11](../../../internal/manager/document.go#L11) 复验原 Session／Run／backend／command；相对路径才查询 [Backend.CurrentDirectory:15](../../../internal/backend/directory.go#L15)，原 pane 查询前后再验证，不用 Go 工作台 cwd。固定 psmux `src/format.rs:1883–1980` 优先查当前进程目录／shell 公告，均不可用还有 server cwd fallback；Go 只得到一个绝对目录字符串，分不清来源。它不一定等于 Agent 打印历史链接时的项目目录；这种条件下可能解析到不存在／别处文件，但现场是否命中 fallback 未知。

可选 `:12`、`:12:3` 与 `#L12` 在识别后去掉，只打开文件，**不传编辑器行列跳转参数**；混合 `:12#L12` 不是受支持形式。[links.go:14](../../../internal/document/links.go#L14) 的 fragment 匹配比单纯行号更宽，不应将接受 fragment 解释为能定位对应段落。

最终 [Resolve:58](../../../internal/document/resolve.go#L58) 对目标 EvalSymlinks、重新检查扩展名并 Stat 普通文件；文件未落盘／目录错误／权限／目标变化会在打开前失败。UI 的 [documentResolved:108](../../../internal/ui/workspace_document.go#L108) 还拒绝旧 generation／换 Run 的结果；正常也有 5 秒请求 context。本轮没有证据把这些守卫定为现场主因。

策略由 [workbench.go:40](../../../internal/cli/workbench.go#L40) 每次启动选择：缺省是用户 Windows 文件关联；显式 `--document-app system-notepad` 才走系统记事本。公开 Start.cmd 只加 pet／anya，没有强制 notepad；历史日常快捷方式的选择不等于所有公开 exe 默认行为。

- [open_windows.go:36](../../../internal/document/open_windows.go#L36)：再次 Resolve，初始化 STA COM，然后用 ShellExecuteExW 的 open、独立 lpFile、nil lpParameters 委派。缺少关联、访问错误或 COM 错误会返回状态栏；微软 [API 文档](https://learn.microsoft.com/en-us/windows/win32/api/shellapi/nf-shellapi-shellexecuteexw)列出相关失败。它不是固定某个编辑器的调用。
- [system_editor_windows.go:19](../../../internal/document/system_editor_windows.go#L19)：再次 Resolve／检查 ctx，`系统目录/notepad.exe` 加一个字面路径参数，Start 后释放句柄；不改默认关联，也不要求 editor 随 UI context 结束。
- `Could not open Markdown: ...` 表示失败发生在解析／打开阶段；`Markdown open requested...` 只表示委派返回，不证明真实窗口可见。底部没有状态变化更应先查宿主消费／识别／守卫，但也不能据此排除被覆盖的提示。

## 5. 验证证据、最小建议与现场缺口

两版各 **12 个顶层／47 含子项**定向检查通过：UI 9／33、document 2／13、manager 1／1，零 fail／skip；是成功复现能力与拒绝条件的 characterization，不代表现场故障已修复。7 组固定 parser／serializer 输入验证 live/snapshot，相同原始帧再通过真实 Go 适配器与模型；对端／文件／opener 的替身边界明确，**没有一条真实 Windows 端到端链路**。Winlex 另外一项检查记录 19 个输入与关键断言；不会和前述测试相加为原生接受。见[主版本汇总](2026-12-01-markdown-click-evidence/main-summary.json)、[发布版汇总](2026-12-01-markdown-click-evidence/alpha3-summary.json)与[完整性／复现说明](2026-12-01-markdown-click-evidence/REPLAY.md)。未改产品，所以不为研究重跑全量 Go／race 或以交叉构建代替 Windows。

建议均未实施，按确认到的实际输出选择最小项：

1. 若是 OSC 8 标题：先在 Go Run／缓存保留受限 link URI，点击优先使用对应 run 的明确 URI，再复用原 ResolveMarkdown／原 Run 审阅和 opener。URI 长度／总量计入已有帧与缓存预算；无需 Agent 专用协议或新编辑器。**不要先把 OSC 8 原样吐给宿主**，那可能让宿主抢先处理并绕过本应用打开策略。
2. 若是满宽装饰／独立下一行：把“整行满宽”与“候选确实截断／续行”分开；使用可靠的 wrap／格坐标来源后缩小拒绝范围。当前缺 wrap map，不能无条件拼接或全删守卫；可先使拒绝原因可见。列宽修复必须和最终重绘测量一起核对，不能只换一种宽度函数猜修。
3. 格式或基准问题：当前最小兼容输出是独立完整行、带引号的绝对 Windows 路径，或基本角括号 Markdown href；URI authority／特殊后缀是否扩展另行明确，不放开网络／设备／命令路径来试错。
4. 若已进入 opener：按实际启动参数和返回错误核查默认关联或 notepad；不要为“未启动”增加盲目重试，避免委派已成功却又开第二份。

现场只需后续补一段合成化原始 Agent 输出（区分裸路径／字面 Markdown／URI／OSC 8 及换行），对应 rows_v2 的 text/link/width、点击的解码 button/mod/x/y、当时 focus/copy/prompt/transition/连接状态与状态栏，以及实际 exe 指纹／启动参数／默认关联返回。若点击根本未到应用，再查宿主识别到的 URI 与处理分支。Windows 仍离线；本轮不等待这些材料，不把尚缺材料的部分写成已确定根因。
