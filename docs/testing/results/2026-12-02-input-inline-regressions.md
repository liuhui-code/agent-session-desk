# 2026-12-02：Ctrl+V、Enter 与行内 Markdown 回归

本轮已完成代码修复和本地自动化，不连接 Windows、不读取用户剪贴板/会话，不部署/推送/发布。保留桌宠主动检测提交 `6bf3fc382e5994a7d5b991fb42beb4f41ff8e92a`；设计见 [ADR-0087](../../adr/0087-host-paste-logical-controls-and-inline-documents.md)。以下“确认”均是代码/本地探针确认，**不是 Windows 现场根因全部确认**。

## 基线、来源及证据等级

已发布基线沿上一轮核验的 Alpha 4 `827b42aa7bcbdb154acd9c690e22154444f99fd0`。用户实际 exe/宿主版本及 hash 本轮没有读取。原 Ctrl+V、键盘 codec 与链接识别相关路径在该版本和本轮父提交中的指纹见 [sources.json](2026-12-02-input-inline-regressions-evidence/sources.json)，桌宠增量保留。

固定参考为 WezTerm `5046fc225992db6ba2ef8812743fadfdfe4b184a`，Windows Terminal `v1.25.3131.0`／`f88b209f1e57e1d8ca35977260c3cddacccaeb31`，Bubble Tea 2.1.2 + Ultraviolet `6b8d4baf91b4` 及已发布 psmux 成员 `input.rs` SHA256 `34590d90d373831716a9b6d37b8f04dc25587f022f5fd2823ec8948b53602ecd`。官方固定链接、API 和许可在 ADR；没有跟随上游 master、启用新协议或更新依赖。

[证据目录](2026-12-02-input-inline-regressions-evidence/)全部是公开合成输入、独立临时文件或自有测试 CLI。真实 stdout 指受控子进程实际输出，不是已安装的用户 Agent；合成 psmux peer 不能等同 Windows ConPTY。

## ① Ctrl+V

当前链路有两条，必须区分：

| 段落 | 源码 | 确认行为 |
| --- | --- | --- |
| 宿主 paste action | 固定 WT `ControlCore.cpp:1471`；包内 `tools/release/terminal_profile.py:13` | 宿主 paste action 处理剪贴板文本，按外层 2004 包装后 SendInput；产品 profile 未覆盖 paste action。用户实际绑定未观察 |
| 外层解码 | UV `terminal_reader.go:287,358`；Tea `input.go:36`、`cursed_renderer.go:390` | 固定 reader 聚合 bracketed paste，映射为 PasteMsg；View 默认启用外层 2004。不能由此保证用户外层 ConPTY 没有改写/丢失 |
| 应用粘贴 | `internal/ui/workspace.go:301`、`workspace_input.go:84`；`internal/terminal/input.go:82` | 原 PasteMsg 已有焦点/导航守卫、原 FIFO、一次 send-paste(base64)；无额外 Enter。这条正常路径的本地控制组原本可用 |
| 原始 C-v | `workspace_input.go:153` | **旧版收到的若是原始 Ctrl+V，只变成命名 C-v，根本不读取剪贴板。** 原 RED 是 reads=0，实际写 `C-v, Enter`，不是 paste |
| 内层 pane | 固定 psmux `connection.rs:2475`、`server/mod.rs:4017`、`input.rs:3370` | pane 当时的 parser mode 决定 2004；Windows 再按 build、VT reader、supplied host、forced 设置选 Pipe/Inject。执行时 CopyMode 仍由后端消费，不由 UI 猜测 |

已新增 Windows 显式文本剪贴板 provider：`internal/hostclipboard/read_windows.go:26`。原始 Ctrl+V 经应用绑定/焦点后在已有 FIFO writer 中读取、校验、Paste，后续 Enter 不越过它。CF_UNICODETEXT、NUL/UTF-16、64KiB UTF-8 边界，有界复制、原生上下文前后取消检查；按宿主规则删除除 HT/CR/LF 外的 C0/C1，防把数据当作中断/转义。不写剪贴板、不支持图片/文件对象新转换、不做轮询或自动重试。非 Windows provider=nil 保留旧行为。

宿主已经生成 PasteMsg 时不会读剪贴板；不对多个独立用户粘贴按内容去重。不假设任何宿主会同时发送 C-v 与自身 paste payload，也不靠延时/猜测消除这种未知行为。原始 C-v 的 repeat/keyup 不重复读取，管理/模态不读，自定义已有应用绑定可先消费。

读取/校验失败仅是本地“未发送”，保留原连接；`workspace_clipboard_paste.go:35` 的结果区分避免断连，也继续完成已有 pending 排空。初版增加 fallback 后暴露“读取失败恰逢切会话会卡在 drain”的本地 RED，已回归修复。真实运输失败仍保持旧不确定结果/不重放屏障，绝不再补 C-v 或 Enter。

**现场边界**：若用户收到的是正常 PasteMsg，以上原始 C-v 分支不能解释其失败；若宿主消费后外层丢了 marker/payload，应用没有可恢复的事件。若内层 ConPTY/Agent 读取方式使 psmux 的 native route 无效，也尚未实机确认，本轮没有盲改注入、console mode 或前台进程路由。

## ② Enter 与 unsupported 提示

准确触发点是 `internal/ui/workspace_input.go:167` 附近的 EncodeKey 排队前检查；底层 `internal/terminal/keyboard.go:52,56` 也使用同一 codec。它不是 Agent 的错误文本。

[固定解码器基线记录](2026-12-02-input-inline-regressions-evidence/host-characterization.log.txt)：

| 宿主合成输入 | 旧版结果 | 本轮处理 |
| --- | --- | --- |
| 单 CR `0d` | Enter，可发送 | 保持一条命名 Enter |
| Win32 `VK_RETURN`、含增强/锁定位 | Enter，可发送 | 保持，不能据此声称这类原事件已坏 |
| `CSI 13;1;13u` / repeat | Code=Enter，Text=CR，被普通 Text 控制字符检查拒绝 | 已知逻辑控制键优先，仅接受自身规范 C0 associated text，编码一次命名 Enter |
| keypad Enter `CSI 57414u` | Code=KeyKpEnter，未映射，拒绝 | 在现有 legacy 能力内映射 Enter；不宣称保留 application-keypad 身份 |
| 独立 Ctrl down | 未知特殊键，错误提示 | 不转发独立修饰键；后续实际键仍携带修饰 |
| 先有旧 unsupported、再按合法 Enter | 原提示残留，即使本次可发送 | 接纳用户输入后清旧提示，后台 refresh 不清 |

`internal/terminal/key_text.go:5` 同时覆盖 Enter/Tab/Backspace/Escape 的规范 C0 text，不把任意 `evil\rcommand` 当 Enter。BTab、锁定位、Ctrl/Alt/Shift、release/repeat、Ctrl+J、原绑定/焦点继续原合同；未开启 Kitty/CSI-u 或原始 Win32 record 模式，CSI-u 只是固定解码器能接收的本地对照输入，不是对用户实际宿主协议的断言。

另有一个连接两项现象的成立条件：原样 C-v 对 readline 类 CLI 是 literal-next，下一次 Enter 可以成为正文而不提交。自有临时 HOME/无 profile/bash PTY 的[可执行脚本](2026-12-02-input-inline-regressions-evidence/readline-pty-probe.py.txt)与[结果](2026-12-02-input-inline-regressions-evidence/readline-pty-result.json)确认：普通 Enter 执行；C-v+Enter 不执行；取消后普通 Enter 恢复。它不是用户 Agent，也不是 Windows；只能解释“原始 C-v 到了会这样处理它的 CLI”这一条件。

后端普通命名 Enter 在固定 `server/mod.rs:4348` 写 CR，原 mode/pane 路由仍保留；WezTerm 固定 `termwiz/src/input.rs:347` 同样先确定逻辑键，再结合修饰/模式编码，本项目复用该原则而不写两份 CR/Enter。[原固定探针](2026-12-01-wezterm-keyboard-comparison.md)与此轮 code/wire 证据都不能证明 ConPTY 最终递送给用户 Agent 的字节。

**仍未确定**现场高概率失败究竟是 associated text、键盘区、修饰/旧提示、C-v 的后效，还是正常 Enter 下游不接受。没有把普通 CR/正常 Win32 的已通过控制组写成“现场根因已确定”。下一次只需记录失败键的 Code/Mod、Text 长度及是否 C0、事件类型/模式，不需要采集用户输入正文；并对照宿主菜单 Paste 与 Ctrl+V。

## ③ 与正文同一行的 Markdown

旧路径不是“所有行内都不支持”：普通 `See docs/plan.md now`、标准 `[label](path)` 已有通过测试，原编辑器分支并非全部失效。已复现两个具体拒绝分支：

1. `说明：docs/plan.md，请查看。` 的全角冒号/逗号没有作为边界；前文的 `实现/测试` 还可能把整行都标为不确定路径前缀，故引用识别失败，根本没进入文件解析/编辑器打开。
2. `See [one](docs/one.md), then docs/two.md now` 点击第二个裸路径，旧版仅因整行含 `](` 就拒绝；不支持的复杂 Markdown 在另一位置时也有同样问题。

修复位于 `internal/document/links.go:42,65` 和 `syntax.go`：声明的中文句读分隔裸引用，明确分句重置歧义；逗号/冒号不能把已有含空格/不完整路径的后缀变成另一个相对文件。一次线性标记完整/未闭合 Markdown 与引号范围，只保护其自身语法，范围外可识别独立引用。复杂语法内部 `plan.md` 后缀继续拒绝。含空格或可与句读混淆的文件名仍要求 Markdown/ASCII 引号。

后续格命中、OSC 8 明确目标优先/无效不回退、隐藏/满宽/续行、焦点及 mouse mode、同 Session/Run/旧页保护均沿旧路径。`workspace_document.go:35,85` → Manager.ResolveMarkdown → `document/resolve.go:70` 验证本地普通 .md 文件和原 pane cwd → 既有编辑器策略，没有启动额外 shell 或改变系统默认关联。

`TestRealCLIOutputInlineAndStandaloneResolveAndOpenOnce` 使用**受控子进程真实 stdout**，覆盖独占一行、中文前后文裸路径、行内 Markdown、带空格的引号路径；输出经合成 psmux peer 的真实 OpenPSMux 解码、Model.Update、Ctrl+单击、临时文件实际 Resolve 到编辑器替身。原 pane 声明 WantsMouse=true，点击优先文档路径；每次一次打开请求、零终端输入。它没有执行真实 Windows Terminal/Agent/编辑器，不能冒充现场端到端通过。

## 回归、门禁与剩余实机项

[RED Enter/行内](2026-12-02-input-inline-regressions-evidence/red-enter-inline.log.txt) · [RED clipboard](2026-12-02-input-inline-regressions-evidence/red-clipboard.log.txt) · [局部读取失败/排空 RED](2026-12-02-input-inline-regressions-evidence/red-local-paste-drain.log.txt) · [歧义后缀 RED](2026-12-02-input-inline-regressions-evidence/red-ambiguous-inline-suffix.log.txt) · [原生控制过滤 RED](2026-12-02-input-inline-regressions-evidence/red-native-control-filter.log.txt)。

额外 Windows-target vet 首轮发现 uintptr→Go pointer 的问题；未跳过 vet 或关闭检查，改成对锁定对象做有界 self ReadProcessMemory 复制，见 [失败](2026-12-02-input-inline-regressions-evidence/red-windows-vet.log.txt)及最终 Windows-target vet 记录。此为静态/交叉构建证据，native Clipboard API 仍没有执行。

| 检查 | 结果 |
| --- | --- |
| Go 定向与完整、race、vet、module verify | 最终日志与源码指纹见证据补记；包括桌宠 6bf3fc3 的已有回归，不复用旧 Windows 现场通过结论 |
| 真实解码器 → 原输入 FIFO → 实际控制连接 | [e2e-local](2026-12-02-input-inline-regressions-evidence/e2e-local.log.txt)：host PasteMsg 和 raw C-v 各一条 send-paste，后接一条 Enter；没有两路同时发送/追加提交 |
| 固定 psmux 纯源码 | [paste probe](2026-12-02-input-inline-regressions-evidence/psmux-paste-result.txt)：72 组 route、包装/normalize 开关和跨64KiB分片 CRLF；不执行 native injection，不代表 Windows 接受 |
| clipboard 输入边界 | 严格 UTF-16、NUL、64KiB、Unicode/HT/CR/LF、C0/C1 过滤；焦点、repeat/keyup、绑定、读失败继续输入、切换/取消不串 Run；不访问真实剪贴板 |
| 链接守卫 | 正常/行内、句读/样式、复杂语法后缀、真实临时文件/编辑器替身、旧页/Run、显式 bad URI；既有安全/一次打开回归保留 |
| 文档 catalog / source limits | 339 个 TC ID 不变，TRM-005/007 补设计；catalog designed/not_run 不提升。产品物理总行数 ≤500 |

本轮没有 Windows 实体桌面、系统剪贴板、目标 Agent 的真实键和 native console mode 对照；没有点击真实外部编辑器，没有改日常安装。下次最小验收：同一 Agent 启动方式下的直跑/应用内、普通 shell/Agent、终端/管理焦点，短文本/Unicode/多行 Ctrl+V/宿主菜单 Paste、主 Enter/键盘区/重复，以及正文内/独占行 Markdown。核对实际宿主/ASD hash、inner mode 与每次接收次数；仅需脱敏结构/事件属性，不读取用户对话或表单。

若上述正常 PasteMsg 或 CR 控制组在 Windows 仍失败，应继续针对外层 ConPTY/后端 Pipe/Inject/Agent input mode 采证，不通过补发、按程序名猜测、改 Ctrl+C 或发送新中断信号掩盖。当前未将此轮本地修复宣称为三项现场已全部解决。

## 最终验证补记

本报告所在本地提交的父提交是 6bf3fc3；未修改旧提交、未推送/发布。[validation.json](2026-12-02-input-inline-regressions-evidence/validation.json)保存编译目标/退出码和测试 exe 摘要，该 exe 没有部署。Windows native Clipboard、实际 Agent/编辑器均未执行。

- `go test ./...` 通过：[日志](2026-12-02-input-inline-regressions-evidence/accepted-all.log.txt)。
- `go test -race ./...` 通过：[日志](2026-12-02-input-inline-regressions-evidence/accepted-race.log.txt)。末轮含未变化包的缓存命中，前轮当前 UI/document 等非缓存验证也已通过；不叠加为 Windows 测试。
- `go vet ./...`、`go mod verify` 通过；额外 `GOOS=windows go vet ./internal/hostclipboard` 和 Windows amd64 CGO=0 build 通过。对应 accepted-vet / modules / windows-vet / build 日志保留，空文件代表该命令无错误输出。
- `check_source_limits.py`、catalog `check --generated`、`git diff --check` 通过；原门禁未降低，339 个设计 ID 不变。TC-TRM-005/007 的真实原生整体执行状态仍待验。
- 专项本地：[完整定向回归](2026-12-02-input-inline-regressions-evidence/final-focused.log.txt)、[clipboard 文本及 C0/C1](2026-12-02-input-inline-regressions-evidence/clipboard-text-final.log.txt)、[真实 stdout/实际 codec/替身编辑器](2026-12-02-input-inline-regressions-evidence/e2e-local.log.txt)。

完整源码/行数和固定源摘要见 sources.json；本次最大修改生产文件 workspace.go=496、model.go=487。没有新依赖、数据库迁移、UI token 或 host profile 改动。新可见行为在工作台退出后不常驻；剪贴板读取只由明确粘贴动作触发。

证据格式说明：终端帧 RED 的右侧填充和 Rust 输出末尾空行不适合直接通过 diff 空白检查；三份可读日志仅裁去行尾空白，原始逐字节内容及 SHA256 完整保存在 [raw-log-bytes.json](2026-12-02-input-inline-regressions-evidence/raw-log-bytes.json) 的 base64 字段，可无损还原。未改断言、结果或过滤编译/测试错误；没有用 git 配置忽略检查。Rust 诊断 wrapper 的 private-interface 警告保留，编译/3 个纯函数测试退出 0，不是产品/native 构建警告。
