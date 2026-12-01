# Agent 快捷键：固定版本代码路径定位

2026-12-01。按用户最新答复，Windows 测试机未启动，本轮明确限定为**代码分析和本地合成验证**，不再连接、不等待 Agent 命令。此前四次超时及[最后连接记录](2026-12-01-session-deletion-evidence/windows-connect-final.json)仅为历史环境证据；没有远端测试执行。本轮完成代码层定位，Windows 同一 Agent 原生直跑／应用内对照和会话删除原生验收另列后续。

结论：**Shift+Tab 的命名键转换存在已证明的编码兼容差异，是终端焦点下的首要嫌疑；Ctrl+C 未发现默认 UI 无条件拦截，它有独立的 psmux 中断路由，不能据此确认现场根因。** 管理焦点 Ctrl+C 本来就退出管理程序。另确认普通后端命名键分支会把 C-S-c 选成 Ctrl+S，Windows S-Enter/M-Enter 共用编码；这些不是用户现场的实测结果。本轮没有修复按键映射、替换后端或 ConPTY。

## 版本与证据边界

- 产品基线：main `dc34a90`；公开 Alpha 3 产品提交 `3835d8427d876b80212a1c5ec4fc931888dba36b`，见[已发布版本](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.3)。本地比对该提交的 workspace_input.go、terminal/input.go、backend/terminal.go 与当前工作树无差异；本轮 UI 新增删除入口，不改所测按键转发。
- 实际读取模块：Bubble Tea 2.1.2、Ultraviolet `v0.0.0-20261008173134-6b8d4baf91b4`，不是 Context7 返回的 beta.6 文档。版本及原文件摘要可核对[固定源码摘要](2026-12-01-session-deletion-evidence/keyboard-pinned-sources.json)、go.mod 与[Go 检查记录](2026-12-01-session-deletion-evidence/checks-final5.json)；模块缓存不纳入产品源码指纹。
- psmux：研究 Alpha 3 附件 `psmux-source.zip`，SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，源码包根目录 `psmux-alpha.1`，固定基线 `20aa1d7254ee93f64dafa059ef89341d9767470a` 加已记录补丁。发布后端 exe 清单 SHA256 `ff9d8893ecc53ac5caca3bae0146d75ebcaf2cf7edc4abf9d87578469fb7b16b`。本轮没有执行该 exe、重新识别用户安装镜像或把最新 master 当发布版。
- 后端成员摘要见[来源索引](2026-12-01-session-deletion-evidence/keyboard-reference-source.json)和[纯函数提取记录](2026-12-01-session-deletion-evidence/pure-probe-provenance.json)。以下 psmux 行号均为该归档原始成员，不是提取后文件行号。
- 发布方案采用 Microsoft.Windows.Console.ConPTY `1.25.261109001`（ADR-0019），便携 Terminal 基线 `1.25.3131.0`；历史 F6 模式证据见[原报告](2026-11-23-tab-resource-host.md)。旧 F6 现象不能证明本次 Shift+Tab/Ctrl+C 在相同位置丢失。

## 从宿主到 Agent 的链路

```text
Windows Terminal 绑定／选区 → 外层 ConPTY／控制台输入记录
 → Bubble Tea + Ultraviolet 解码 → Model 焦点／绑定／模态
 → workspaceTerminalKey → FIFO → PSMux.SendKey 控制连接
 → psmux SendKeys 分支 → 字节／Win32 记录／Ctrl+C 中断路由
 → 内层 ConPTY → Agent 输入解析与自身动作
```

这条链路重新解释再编码按键，不能当成原始宿主字节透明转发。

| 层与具体源码位置 | 可确定的行为 | 本轮未证明的部分 |
| --- | --- | --- |
| 固定 Bubble Tea `tty_windows.go:13–30`、`tty.go` readLoop；UV `cancelreader_windows.go` prepareConsole、`terminal_reader_windows.go:29,78–103` | MakeRaw 后启用 VIRTUAL_TERMINAL_INPUT；UV 在该模式读控制台记录时取 key-down UnicodeChar 并继续解码 VT 序列。不是将每个宿主 VK/修饰键原样传入产品 | 实际宿主配置／IME／选区产生了什么记录、是否先消费 |
| [model.go:213](../../../internal/ui/model.go#L213)、[workspace.go:311](../../../internal/ui/workspace.go#L311)、[keybindings.go:42](../../../internal/ui/keybindings.go#L42)、[workspace_keys.go:9](../../../internal/ui/workspace_keys.go#L9) | workspace 优先于旧全局退出逻辑；按焦点选择 workspace/management 绑定。默认全局／终端绑定不保留 Shift+Tab 或 Ctrl+C；自定义覆盖、模态、切换屏障可改变路径 | 用户当时实际焦点、覆盖配置或模态状态 |
| [workspace_keys.go:100](../../../internal/ui/workspace_keys.go#L100)、同文件 :162 | 终端焦点先送 terminal key；管理焦点 Ctrl+C 退出，Shift+Tab 在当前 flat 列表不送终端；退出等已接受输入排空 | 管理行为不是 Agent 取消；不能据此推断终端模式也被吞 |
| [workspace_input.go:132](../../../internal/ui/workspace_input.go#L132)、同文件 FIFO writer :60–91 | 重新生成命名键：S-Tab、C-c 等；FIFO 写向已选择 Connection | 成功入队／写出不等于 Agent 已收到或执行 |
| [terminal/input.go:72](../../../internal/terminal/input.go#L72)、[backend/terminal.go:23](../../../internal/backend/terminal.go#L23)、[manager/terminal.go:25](../../../internal/manager/terminal.go#L25) | 验证 Run/pane 后打开原终端；SendKey 写 `send-keys -t %P NAME`，不会替换成另一 Agent | 控制连接成功不证明底层控制台已交付 |
| psmux `src/server/connection.rs:2691,2839` → `src/server/mod.rs:4283` | 控制命令进入 CtrlReq::SendKeys；复制模式分流，普通模式按键名编码 | 本轮没有运行完整后端循环 |
| psmux `src/input.rs:2570,2610`；`src/window_ops.rs:667` | 已识别特殊序列可按 pane 的 VT 读取模式转换为 Win32 key record；否则写原字节，已有 Win32 latch 会影响后续 Escape 表达 | 目标进程当时的实际模式、ConPTY 是否重解释和最终记录 |
| Agent | 决定自身快捷键含义、原始字节／输入记录的解析及取消策略 | 未指定、未运行真实 Agent，不假定使用本仓库同款解码器 |

Context7 核对过微软上游 main 的 [copy handler](https://github.com/microsoft/terminal/blob/main/src/cascadia/TerminalApp/AppActionHandlers.cpp) 和 [selection handling](https://github.com/microsoft/terminal/blob/main/src/cascadia/TerminalControl/ControlInteractivity.cpp)：复制成功时消费输入，无选区可继续转发 Ctrl+C。这支持把宿主选区／自定义绑定列为对照变量，**不是固定 1.25 或用户现场的代码执行证据**。不据此认定 Windows Terminal 默认吞掉 Shift+Tab。

## Shift+Tab：已收窄到命名键兼容差异

1. 固定 UV EventDecoder 对标准 `ESC[Z` 产生 `shift+tab`，Ctrl+C 字节 03 产生 `ctrl+c`。注入同样的 KeyPressMsg 后，实际 Model/FIFO 分别调用 SendKey(S-Tab)、SendKey(C-c)，net.Pipe 观察到原控制行。
2. psmux `src/server/mod.rs:4379` 调 `src/input.rs:1941` 的 parse_modified_special_key：S-Tab 固定生成 **`ESC[9;2~`**。同服务端 :4350 的 BTab/BackTab 路径生成 **`ESC[Z`**，二者不同。
3. `src/input.rs:2449` 的 named_key_record 识别 `ESC[Z` 为 `(VK_TAB=9, UChar=9, SHIFT=16)`；tilde_vk 不含 9，故不识别 `ESC[9;2~`。:2570 转记录的入口先依赖这个识别结果，S-Tab 不会经它变成 Tab+Shift 记录，:2610 继续原字节路径。
4. 对固定 UV 解码器实际输入该字节得到 **UnknownCsiEvent**，而标准 BackTab 和合成 Win32 Shift+Tab key-down 均得到 shift+tab。纯函数探针同时验证了第 2、3 步。

因此，在**终端焦点、默认绑定、普通非复制模式 SendKeys 分支，Agent 仅接受标准 BackTab／使用类似本次固定 UV 解析器，且 ConPTY 将该序列原样交付**时，这条路径足以解释 Shift+Tab 无效。已证明的是应用与后端生成不兼容编码、指定解析器不能识别；没有证明现场 ConPTY 原样交付、现场 Agent 用同一解析器或所有 Agent 都失败。

优先建议后续在最窄映射边界核对 S-Tab→BackTab（及原生记录）的等价性，保留其他修饰键；先做同 pane 的 S-Tab/BTab 对照，再选择应用映射还是后端修正。本轮按要求只定位，没有先修。

## Ctrl+C：不同路径，尚无唯一现场归因

- 默认终端焦点：本地已证明 C-c 进入控制连接，不会执行管理退出。管理焦点：退出是确定的设计行为；自定义全局绑定或模态另论。
- psmux 复制模式：`src/server/mod.rs:4283` 分流到 send_key_to_active；`src/input.rs:4194` 的 C-c 退出复制模式而不进入 Agent，搜索／跳转模式亦有自己的取消分支。这能解释“先滚屏／搜索后第一次 Ctrl+C 不取消任务”，成立条件是仍在对应后端模式。
- 普通路径：`src/server/mod.rs:4443–4476` 为 Ctrl+C 特判，先调用 `platform::mouse_inject::send_ctrl_c_event(pid,false)`，再发送 **0x03**。其他 Ctrl 字母多采用显式 VK/扫描码/Ctrl Win32 记录；C-c 没有同样的记录转换，named_key_record(03) 返回 None。
- `src/platform.rs:2320–2329` 查询前台子进程是否 shell／leaf；未知 shell 判断回退 true。:2573 校验 console membership／leaf 可达性；:2619–2634 在 **非 shell 且 PROCESSED_INPUT 清除**时不广播，依赖原字节；shell raw 分支临时改模式，:2658 调 GenerateConsoleCtrlEvent(CTRL_C_EVENT,0) 再恢复。部分桥接／身份守卫也只走原字节。API 返回 false 不会阻止调用方写 03。
- raw VT 字节读取者接受 03 时，这一字节本身正确；固定解码探针证实它可产生 ctrl+c。因此“Ctrl+C 必然被错误编码”不成立。若 Agent 依赖 VK/修饰键记录、子进程／桥接使前台判定不准、模式切换或广播目标不合预期，才可能在此与直跑出现差异；这些条件本轮没有 Windows 观测。

最可能原因按**条件**排序：管理／模态焦点和复制模式可直接解释相应状态；若确认终端焦点、无复制／宿主选区且控制行正确，则优先查 psmux 特有的中断路由、实际前台 Agent 身份和输入模式。当前证据不足以在后者内部唯一归因，不把源码注释当失败记录，也不建议盲目增加一次信号或重复发送。

## 抽查其他组合键

| 键 | Model / 控制行 | 固定后端纯函数或源码结论 |
| --- | --- | --- |
| Ctrl+Left | C-Left | ESC[1;5D，可识别为 VK_LEFT + Ctrl + Enhanced |
| Alt+B | M-b | 默认应用不占用，控制行保留；复制模式可改为移动词，Agent 接收未测 |
| Shift+Enter | S-Enter | Windows 编码 ESC CR，与 M-Enter 相同；固定 UV 解成 alt+enter，不能保留两种意图 |
| Ctrl+Shift+C | C-S-c | parse_modified_special_key 返回 None；server/mod.rs:4444 通用 C- 分支取第三字符 S，生成 Ctrl+S（13），不是 Ctrl+Shift+C。Windows 非字母 C-S- 特判不覆盖此例 |

C-S-c 结论限定于该普通命名键分支：若宿主把 Ctrl+Shift+C 用作复制，或外层解码已将其折叠，根本不会以该名字到达后端。Rust 测试只重复服务端选择表达式并调用原纯函数，未执行整段服务端循环。

## 本地验证与复现方法

- [UI 刻画](../../../internal/ui/keyboard_routing_diagnostic_test.go)：实际 Model→FIFO，6 种组合，管理／终端焦点分开；[控制连接](../../../internal/terminal/keyboard_routing_diagnostic_test.go)：真实 OpenPSMux/SendKey＋net.Pipe，逐行观察。最初 UI 断言忽略输入排空而失败，修正观察器后通过，产品未为此改动，原失败／复验已归档。
- [固定解码器测试](../../../internal/ui/keyboard_decoder_diagnostic_test.go)：实际固定 UV Decode，不伪造解码器。8 种输入，包含未知序列和 Win32 记录正对照；[输出](2026-12-01-session-deletion-evidence/fixed-decoder-characterization.txt)。这不等于实体按键／ReadConsoleInput 完整调用。
- [纯函数提取器与说明](../../../tools/experiments/keyboard-routing/README.md)：从摘要固定的发布源码逐字提取七函数／四常量，本机 rustc 1.95.0、仅选择 Windows 纯编码分支，**8 测试通过、0 失败／忽略，无 Windows API**。见[结果](2026-12-01-session-deletion-evidence/pure-probe-result.txt)、[生成源码](2026-12-01-session-deletion-evidence/pure-probe.rs.txt)及提取记录。首次提取因带缩进函数未匹配而停止，修正提取器正则后在新目录执行，没有修改原函数。

```sh
go test ./internal/ui -run 'Test(KeyboardFocusRouting|FixedInputDecoder)Characterization' -count=1 -v
go test ./internal/terminal -run TestNamedKeyboardControlWireCharacterization -count=1 -v
python3 -B tools/experiments/keyboard-routing/extract_and_probe.py \
  --archive /path/to/psmux-source.zip --output /tmp/asd-key-probe-new
```

## 后续 Windows 验收，不是本轮继续条件

1. 同一真实 Agent／版本／参数／环境／cwd，原生 Terminal 直跑与应用内独立合成 Session 各执行上述六种组合；记录窗口尺寸、IME/Caps、宿主选区／绑定。每次仅一键，不代答授权。
2. 应用内先确认原 Session/Run/pane/PID 和终端焦点，再重复；F6 管理焦点单列，管理退出不记为 Agent 取消。记录复制／搜索模式。
3. 只捕获测试控制键：宿主记录／UV 事件／焦点／命名控制行，再同 pane 对照 S-Tab/BTab/C-c，观察实际 ConPTY 输入模式、前台／console membership、信号结果及 Agent 接收。私有诊断构建与正式产品字节分开，不记录普通正文。
4. 直跑也失败则先查宿主／Agent；绕过 UI 成功则查宿主→Model；S-Tab 失败 BTab 成功则验证命名转换；C-c 控制行正确但取消失败则验证中断路由。每轮只变一项。
5. 会话删除补原生停止、取消／故障、列表与 UI 重开及原项目／Agent 历史不变的验收，见[删除报告](2026-12-01-session-deletion.md)。

本轮不要求用户启动机器或提供具体 Agent。影响范围仅到固定源码分支及合成输入边界；没有把代码推演、darwin 探针或 Windows 交叉编译写成 Windows 现场根因确认、已修复或发布接受。

## 后续修复与新增用户线索

同日用户补充“普通终端 Ctrl+C 可用，应用内拉起本地 Agent 后反复按也无效”，并授权 Shift+Tab 修复。本报告保留为修复前证据；当前 main 已按 ADR-0080 把纯终端 Shift+Tab 改为 BTab，Ctrl+C 路由未改。新增原函数 pane 写入／进程树探针、真实 Model→控制连接及固定编码／解码对照，结论与具体缺口见[后续报告](2026-12-01-backtab-fix-and-ctrl-c.md)。不再把焦点、选区或复制模式列作该现场现象的已确认解释。
