# 2026-12-02：通用键盘策略与端点能力收敛

本轮从本地 `b48b9c1` 继续，保留此前全部提交；按用户“不要头痛医头”要求实施通用分类与端点策略。[ADR-0088](../../adr/0088-semantic-keyboard-policy-per-endpoint.md)、[兼容矩阵](../../TERMINAL_KEYBOARD.md)与[适配说明](../../AGENT_ADAPTATION.md)同步更新。只执行本机合成／回归；没有连接 Windows、读取用户输入／剪贴板、操作日常会话、部署、推送或发布。

用户最新纠正：**Ctrl+C 并未失效，当前失效的是 Ctrl+V**。本轮保留 C-c 原行为；此前中断调查记录保持历史语境，不能继续当作当前症状。当前现场回归重点为粘贴与 Enter。

## 原因与此次范围

此前已经有 KeyEvent 和共用 EncodeKey，但仍有三个结构性缺口：宿主转换含 psmux 名称；UI 对所有 Connection 使用固定 psmux codec 预检；独立修饰与剪贴板应用动作混入终端编码入口。修好 keypad Enter 并不会自动覆盖同类 keypad 导航／数字键。因此，继续对具体报错键加 UI if 分支无法形成稳定合同。

此次把语义分类、应用消费和后端选择分开，统一到当前连接声明的纯策略。1,200 组键类别／修饰／锁位／事件类型用例同时比较 typed 与旧门面，另走真实 Model→FIFO→OpenPSMux 控制连接，防止“codec 单测过了，实际调用没有用”的问题。它不能弥补宿主已经截获的输入，也不能让当前固定 psmux 获得不存在的原始协议能力。

## 最小复现、RED 与复验

证据目录：[keyboard-policy-evidence](2026-12-02-keyboard-policy-evidence/)。测试只使用公开字符和独立合成会话。

1. 在 `b48b9c1` 上加入 `TestHostKeypadCategoryUsesSharedLogicalSemantics`，向实际 Model 送 keypad Enter 与十个 keypad 导航符号。Enter 原本通过；十个导航均触发 unsupported，未进入 writer。[RED](2026-12-02-keyboard-policy-evidence/red-category.log.txt)。这不是用户物理键捕获，也不是 Windows 现场复现。
2. 改用通用身份／位置、固定后端适配后，该类别通过。[初次策略回归](2026-12-02-keyboard-policy-evidence/first-policy.log.txt)仅旧事件整值断言未包含新 Identity／SourceCode；补上精确原字段断言后，[分类 GREEN](2026-12-02-keyboard-policy-evidence/green-categories.log.txt)通过。
3. [第一轮矩阵](2026-12-02-keyboard-policy-evidence/first-matrix.log.txt)暴露测试观察范围错误：真实 close drain 会正常发 resize，测试把它误计为用户键输入；仅过滤 size 后继续核对用户输入严格为一条 Enter。[第二轮](2026-12-02-keyboard-policy-evidence/second-matrix.log.txt)中人为组合“无 Shift 但实际 ShiftedCode=B”却期待 b；固定 UV 的 ShiftedCode 是实际字符提示，原 codec 使用 B 正确。矩阵去掉矛盾的 hint，保留单独 hint／Text 语义测试；未因此修改产品选择规则。
4. [分类与调用链 GREEN](2026-12-02-keyboard-policy-evidence/policy-matrix.log.txt)通过。最后增加旧字符串门面与 typed 的逐组合等价断言，用[最终 race 分类回归](2026-12-02-keyboard-policy-evidence/final-policy-matrix.log.txt)验证。

## 可核对的实施位置

| 段落 | 位置 | 本轮确认的行为 |
| --- | --- | --- |
| 宿主别名 | `internal/ui/workspace_keyboard.go:12,49,118` | 只映射通用 Identity／Location；SourceCode 与 Text／ShiftedCode／BaseCode／Mod／repeat 保留，不生成 psmux token。F1～63 可被识别，不等于均可投递 |
| 通用语义 | `internal/terminal/key_identity.go:12,59,110` | 六类事件、控制 associated text 白名单、UTF-8／长度／字符形状；未知键明确拒绝，不从 BaseCode 猜 VK |
| 端点合同 | `internal/terminal/connection.go:8`、`key_policy.go:5,20,57` | 强制声明纯 InputPolicy；能力上界与具体 Plan 分开，返回类别、处置、可能损失与唯一编码 |
| UI 预检 | `internal/ui/workspace_input_policy.go:5` | 使用实际连接策略；连接前仅规范事件并沿原 64 项缓存，不假装知道未来协议 |
| 应用消费 | `internal/ui/workspace_keys.go:100` | 原绑定／焦点／模态优先，剪贴板是应用动作，codec 不读剪贴板；原始 Ctrl+V repeat 不重复读 |
| 固定适配 | `internal/terminal/keyboard_psmux.go:11,25,42` | 旧字符串别名／psmux 名称及专用入口兼容集中在一个边界，BTab／C-Space／Ctrl+Shift 字母原修复保持 |
| 单次写与错误 | `internal/terminal/keyboard.go:63`、`internal/ui/workspace_input.go:81,142,152`、`workspace_clipboard_paste.go:35` | 预检无写；只有原 writer 发送；明确 unsupported 不写、不重试、不致命，真实 I/O 失败仍不确定并保持原屏障 |

行号以本轮源文件为准，[sources.json](2026-12-02-keyboard-policy-evidence/sources.json)保存父提交／当前产品源与固定引用指纹。

## 覆盖与证据等级

| 自动化范围 | 实际覆盖 | 没有证明的内容 |
| --- | --- | --- |
| 1,200 组分类矩阵 | Enter／Tab／Backspace、十类导航、F1～12 × 八种 Ctrl/Alt/Shift × 有无全锁位 × press/repeat/release；typed／旧门面等价、原字段保留、操作唯一 | 1,200 组不是全部 Windows 实收组合；命名 token 不等于目标程序最终字节已验证 |
| 其他语义与能力 | 八种字符修饰、Unicode／IME 已提交 Text、布局提示、关联 C0、错误形状；F1～63 上界判断；九类独立修饰／锁键 × 四位置 × 三阶段无写 | IME 候选／AltGr 来源／完整物理键／repeat_count；F13+ 并未加入 psmux |
| keypad 类别 | 十个导航、Enter、18 个数字／运算符别名，位置及 SourceCode 保存、legacy 折叠标记 | 独立 application-keypad 模式；Begin／Find／Select 当前固定 transport 仍不支持 |
| 39 组实际控制连接用例 | 13 类输入 × 终端／观察 CopyMode／管理焦点，经真实 Model、FIFO、OpenPSMux、net.Pipe；命令字节精确检查，后续 F12 作不重复／不乱序屏障 | peer 是合成的，CopyMode 是 UI 观察值；不是实际 psmux 消费／Windows ConPTY／Agent |
| 可替换端点 | 合成策略接纳 F13，UI 无需改键表，收到原字段且只一次；真实 psmux 策略仍拒绝 | 未新增第二个产品后端或增强协议协商 |
| 连接与生命周期 | 打开期间缓存 F13 与 Enter，端点拒绝 F13 后 Enter 仍投原 Run、close drain 完成；原绑定／旧键透传／帮助／剪贴板失败／切 Run 回归保持 | 不确定写不会被当本地拒绝；不证明真实 Agent 接受 |
| 既有固定后端回归 | BackTab／普通 Tab／C-c 实际应用控制命令与固定源码提取 fixture 的 VT/VT-input 解码；Ctrl+Shift／Space／Escape 专用选择、取消／不重放保持 | native record gate、控制事件到达对象与 Windows handler 不在本机执行 |

策略仅有静态分类表／纯计算，沿用一条 writer、64 项 FIFO／缓存与输入上限，无新轮询、每键 goroutine 或输入正文日志。本轮没有做资源／反馈延迟实测，不能把此结构变化称为测得的内存或性能改善。没有改 SQLite/TOML、宿主设置、后端版本或 UI 样式。

## 回归执行

Go 1.27.4，macOS。本轮完整 `go test ./...`、`go test -race ./...`、`go vet ./...`、`go mod verify` 通过；完整运行中明确显示 cached 的包沿用 Go 缓存，定向矩阵以 `-count=1` 执行。Windows amd64 交叉构建通过，产物只在 `/private/tmp`，未安装／执行。产品源物理行数检查及 339 项测试目录结构检查通过；目录工具没有执行 Windows 或产品测试。

新增 ADR-0088 后目录检查曾提示派生 COVERAGE.md 过期；已按工具重新生成，仅 ADR 计数 87→88 和索引增加一行，339 项用例设计状态不变，最终检查通过。命令及日志摘要另存 `verification.json`。

原始日志为 `go-test.log.txt`、`go-race.log.txt`、`go-vet.log.txt`、`mod-verify.log.txt`、`windows-build.log.txt`、`source-limits.log.txt`、`catalog.log.txt`。首轮默认沙箱全测有两个 loopback listener 被 OS 拒绝，记录在 `sandbox-test-attempt.log.txt`；允许隔离本地 listener 后通过，未改产品／测试以规避该拒绝。变更测试中最后的旧门面等价断言另经 final-policy-matrix race 通过；完整执行与此补充执行区分保留。

## Windows／真实 Agent 待验与下一步

统一策略已实现；“任意宿主＋任意 Agent 的所有键完全保真”尚不成立。受宿主截获、Go 观察字段和固定 backend 协议共同限制；需要新能力时先扩端点并证明，再声明支持，不能回到 UI 加临时发送路径。

- 同 Agent exe／argv／cwd/env：普通终端、ASD 内 shell 再 Agent、直接 Agent 三组。检查普通 Enter／associated text／keypad、Ctrl+V 宿主 PasteMsg 与原始手势、IME、单次／长按、导航组合、管理／帮助／复制焦点和原 Run。
- Ctrl+V：实机区分宿主已处理而产生 PasteMsg，还是应用收到原始 C-v；前者不读剪贴板，后者作为应用粘贴动作经原 FIFO 读取。两条路线均只送一次 send-paste，不追加 Enter、不退回 C-v。若正常 PasteMsg 在内层仍无效，再检查实际 bracketed paste／ConPTY 选择与 Agent 实收；当前不能宣称已完成 Windows 实测修复。Ctrl+C 用户已确认可用，作为原行为控制组，不新增中断投递或单列失效诊断。
- 完整 key-up、raw Win32、CSI-u／Kitty、AltGr 左右来源与独立 keypad 需现有宿主／后端增加真实能力；不从 SourceCode／BaseCode 合成，不因 UI 识别到 F13 就开空头支持。
- 原桌宠真实表单、行内 Markdown 编辑器启动、Agent 退出后 shell／空闲恢复、Windows 宿主滚动条共同迟缓，以及会话删除验收继续按原记录待验。
