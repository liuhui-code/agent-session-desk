# ADR-0097：复制键盘、prompt 与原操作可靠 yank

基线 `1b3bd54`，保留其父系 `ed10ac3`、`886e811` 以及 updater／会话删除成果。继续第4.25节的 **B 局部键盘切片**；不是全目标完成。默认 v2、生产 profile、正式服务注册保持关闭，未推送／发布／部署、未连接 Windows 或操作用户会话。下面的真实原生证据均为本机隔离 psmux／Unix PTY，宿主仅用替身 Writer。

## 实现与边界

新增独立 `copy-interaction-v1`／512，依赖 InputReceipt＋CopyState；沿既有同序输入／applied-ACK／mutation 屏障，将 CopyMode／CopySearch／CopyGoto 文本、paste、canonical key 交给原引擎。路由在原 Connection gate 内读取已应用模式；先于 Apply 排队的操作不能用陈旧 flag，更不能落到 shell。状态结果不是 PTY-written、Agent 接受或宿主完成。

用户 yank 在同次 Main 操作内取得 binding／request／pane epoch 和 source event ID，只发原 client。有限配置 `send[-keys] -X [-N count]` binding 同步调用原 handler，避免异步 SendKeysX 队列丢失操作作用域。两处原 yank 出口均拦截：同次新协议操作只走可靠 host，不再调用后端 OS clipboard 或根 legacy OSC52。原 legacy 操作不变，不新增外部命令执行器。

copy_result 对交互动作明确带 `yank_event_id`（含0）；事件 `source=user_yank`／`audience=origin_binding` 带原 request。Go 最多64个 origin：事件先到只接管不交 host，结果先到保留来源 owner，必须双向一致；未知／坏 ID 撤权。确认但未到事件30s独立超时，无关 pong／view 不续期。非yank、拒绝、未发送取消退休，重复记录不重复副作用。

选择预检先访问真实格与 offset，再付临时文本容量，失败恢复 parser 原 scrollback。UTF8文本／临时行64KiB、访问65,536格、count≤200／总步数65,536，超限明确拒绝、不截断。原 paste buffer／register 属引擎状态，其资源不能借临时租约归零宣称已计清。当前 clipboard policy off、external copy-command、任意命令 binding 和不适用模式在副作用前 mode-refused；**包括非yank导航／prompt的保守限制尚须收窄**，不是完整复制体验。

另注册 `copy-pointer-v1`／1024 的 schema／依赖，但不广播、不选择、不运行；未来 release／手势身份尚未闭合。仅编译 native pointer helper 不构成 Connection／UI 指针可用。原12项 CopyState 命令、原终端 input／程序mouse 和旧 runtime 兼容规则保持。完整兼容矩阵见 [ADR-0097 §4.25](../../adr/0097-bounded-terminal-transport-and-independent-health.md#425-原生复制交互与原请求-yank实施中)。

## 接入中补齐的 RED／GREEN

1. 首个 copy key 可早于异步 host reader 订阅。现在 UI 在创建 read 命令时同步启用 **当前本地 target** 的 consumer，原输入 gate／ACK 后确认订阅再执行。consumer 只接管，真正 host 权限仍由 Claim／原 Write。无可观察 output 时不订阅／不发输入，返回已知本地拒绝保留连接。策略关闭后仅明确输入触发重试，成功完成消息只恢复空闲 reader；无每帧扫描或新增轮询。
2. 真正 Tea user-yank 退出暴露1,461 B未应用 Screen owner：Next返回后的消息可被程序退出丢弃。增加单槽交接，Close／切代释放未取 Screen、迟到publish直接释放、Update在**全部原观察者之前**取走。相同回归还抓到只在workspaceEvent拆包会漏诊断，已前移并保护普通表单观察。无逐帧清理 goroutine／finalizer，已应用 cache 仍显式 Retain／Release。

3. 已拒绝的wire mutation仍消费后端旧view信用；原Connection只在applied时唤醒Next，copy key／进入copy／resize三条路径均会等待无关周期Refresh。隔离overlay先固定三项RED／GREEN，不改变正在验收的源码；再接入共用requireStateCapture。实际回归不调用Refresh，确认新checkpoint／ACK后下一真实输入获得新seq、只送一次、没有重播拒绝项；本地无wire拒绝不新增画面。

入口：[Connection路由](../../../internal/terminal/v2_connection_copy_input.go)、[origin确认](../../../internal/terminal/v2_yank_origin.go)、[host订阅](../../../internal/terminal/v2_connection_host.go)、[UI单槽交接](../../../internal/ui/workspace_delivery.go)、[原生绑定](../../../tools/experiments/psmux-transport-v2/transport_copy_interaction.rs)、[同操作出口](../../../tools/experiments/psmux-transport-v2/transport_copy_effect.rs)、[选择预检](../../../tools/experiments/psmux-transport-v2/transport_copy_capture.rs)。

## 可复查证据

| 原始记录 | 实际结果／解释 |
| --- | --- |
| 01–07 | Go／Rust schema RED→GREEN；03错误exact过滤运行0项不算RED。06并行共享全局计数断言失败，07按既有串行合同65项通过，不更改产品并发规则 |
| 08–13、37 | origin、双向结果匹配、缺失事件独立期限 RED→GREEN；错误origin、64槽及非yank退休回归 |
| 15／16 | 早期冻结源原生 cargo check、实际 event codec／slot 合同通过；不是原生 host 调用 |
| 22–28 | fixture先因LANG=C的raw Unicode readline、无target CLI／resize失败；保留日志。改用ASCII命令输出精确Unicode、明确 -t 和实际 v2 ResizeViewport 后，191×69原引擎搜索／选择／内建及配置binding yank通过；这些是夹具修复，不标Windows产品修复 |
| effect-bypass／binding-bypass | 冻结source-2的隔离负控分别绕过原出口作用域／同步binding hook，必须且实际因系统出口计数增加／原事件丢失失败；剪贴板替身由legacy控制先证明调用1次，新yank始终保持1，无OS clipboard |
| 29–34 | 初始Go测试用了无效旧别名后修正canonical Identity；真实RED确认文本／paste／Enter／BTab逃逸copy路由，GREEN接原UI及Backend；Backend漏选512亦有RED→GREEN |
| 35／36 | 512不能授予未预付的1024 pointer release；在wire之前拒绝 |
| 38–40、45／46 | 首键订阅时序及无consumer不应断开RED→GREEN，四类输入等applied ACK后仅送copy，原shell路由不变 |
| 41／42、52／53 | 实际Tea用户yank退出owner泄漏RED→GREEN；原Write只一次、消费回执到达、最终预算归零；拆包位置漏诊断RED→GREEN，正常form observer保持 |
| 62／63 | 首次Open完成但消息未Update即Close，连接与首帧残留RED→GREEN；迟到消息不能复活workspace |
| 43／44 | copy选择／工作／作用域失败保留固定安全phase/reason，未知label仍脱敏 |
| 70–75 | 原wire拒绝消耗view信用后等待周期刷新，三类overlay RED→GREEN及正式源码GREEN；后继输入仍按当前copy／shell路由单次递送 |
| 50／51、54／55、59 | 最终冻结源：65项schema、真实event codec／credit、实际Backend＋原生191×69 yank、原队列合同及10项惰性Win32 mouse helper测试通过；原shell PID/token仍可输入；均不是Windows实机 |

源码版本及许可证沿 ADR-0097 固定 psmux 来源／compact patch，不引入 iTerm2 代码。固定ZIP SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`；owned Rust模块102份，源集合／角色／二进制摘要按证据清单复查。source-1/2与最终source-final分开，负控不冒称最终正常二进制。日志仅结构或公开fixture标记，不保存用户终端、选择或剪贴板正文。

## 完整检查

首次完整普通门禁抓到旧capability测试仍将1023（现在已分配的组合）当未知位，已保留原失败并改用真正未分配的1<<15；新增512／1024合法组合round-trip。随后冻结909份Go输入，普通／race均2,976 pass、vet和module通过；发现上述拒绝后屏障缺口后再次修复并对最终源码重跑，不以旧检查替代新源码。

最终源码普通／race 各 **2,980 pass／2 Windows skip**，1,253个顶层通过；23个测试package通过、4个无测试package，零失败。普通191.833s、race200.647s、vet1.283s、module1.803s；910份Go／模块输入前后完全一致。22个隔离native角色重建并逐文件核对源／patch／102份owned模块，127份owned Rust文件≤500行。65项串行schema、105项原队列合同、10项惰性Win32 mouse helper及event codec通过；替身不计原生Windows。

Windows Go主程序及CLI／terminal／UI三个测试二进制、最终未注册v2的psmux均交叉构建通过；没有Windows执行。catalog generated检查通过，339 designed/not_run保持。实际最终源的Go Win产物／psmux大小及SHA256、22角色与原始门禁日志见[证据清单](2026-12-05-terminal-copy-interaction-evidence/README.md)。早期构建、失败、旧冻结门禁及最终门禁分开，不累加执行数量。

## 继续完成条件

下一切片仍须接通复制pointer手势／signed边缘滚动／真实release预付、普通wheel／zoom及其UI；收窄当前policy／binding限制，补齐整个core／metadata／native buffer／OS资源账和公平性。自动view同步／C行delta尚未接通。B全项通过后才进入C，A–D全部通过前不开放生产默认。

Windows待验单列：真实输入模式／Win32记录／ConPTY、IME／Ctrl+V／Enter、程序及复制鼠标、OSC52 host策略和实体剪贴板、慢宿主／右侧宿主滚动条、切Tab／删除／退出、完整runtime与更新回退包、默认shell从不进入Agent的8小时闲置及Agent退出回原shell。未将本轮局部结果说成Windows timeout／FREE→LINK已修。
