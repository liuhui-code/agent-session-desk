# 终端 v2：raw checked 阶段与后继值生命周期

从本地`3df714a4`接续ADR-0097 §6.16，保留已提交列表完整回复、updater、删除、输入／流修复。普通默认v2仍未完成；没有推送发布、Windows连接或用户环境操作。

代码／ADR／第一批证据保存在本地`d8f8a62bbbf205d935eea03cbe054e1afff8304e`。40／41在该干净提交上交叉构建ordinary／transportv2runtime两profile的asd、asd-launch、asd-fixture、asd-pet共8程序，逐个核对相同revision、vcs.modified=false。配对目录`build/transport-v2-legacy-checked-d8f8a62b-20261208`含8程序、新psmux与原ConPTY／OpenConsole、290源成员逐字节核对的确定性ZIP、manifest及MIT许可证，共14文件；大小／SHA256完整记录。它是本地审查材料，不是可用便携包或已执行的Windows升级／回退，也不将ordinary程序与candidate runtime的不同合同混淆。

[原始证据与复跑](2026-12-08-terminal-legacy-checked-owner-evidence/README.md)区分真实AUTH raw、CLI、受控租约、完整恢复Rust及交叉构建。

## 实际断点

02真实owned server、双pane、后台raw AUTH `set-option -gF`运行公开700ms helper，兄弟pane capture **713397µs**，原250ms门槛RED，helper执行一次、scope／原shell保持。01首个CLI fixture未进入目标分支，不算RED；不能用普通CLI dispatch代替raw链路。

原raw TargetedSender只为只读格式分配owner，ExpandChecked虽已有typed失败，仍在Main同步求值。现在在真实raw checked函数发送前创建阶段scope，原4项worker执行，原Main FIFO只做有界观察／完成。CONTROL／已有scope原样沿用。12初步GREEN capture **2011µs**，0.7s helper期间兄弟输入794µs、独立CONTROL14180µs；这些是native过程回执，不是实体TUI反馈。

## 结果的保留

2s只限制展开。成功值通过Hold保留原source与实际结果额度，CURRENT在返回前恢复；后继Main请求用FormatValues携带hold、原64项permit和已预付描述符，消费结束再退休，不借格式scope决定后续变更／长命令的期限。peek保留原稳定优先级，Targeted／Session／pane身份继续走原验证。每命令最多8原legacy来源，长正文保守保留source slot，不能以过期提前退款；原32MiB／8KiB结果／64KiB格式不放宽。

新封装资源不足会sticky拒绝当前命令并输出固定raw ERROR、清空pending chain，后续独立命令可重新准入，不返回空成功或额度恢复后继续旧命令。已接受操作不广播取消。Hold只保留内存／permit，不授予执行、应答、重连或新target权限。

11中间单元树的5项values、7项legacy和既有control合同通过；最终新增quota失败及checked分离合同需按20／24最终树另核对。12／13生命周期fixture暴露初始CLI赋值／自动定位路径与raw不相同，基线未建立，不据此指认产品变更了值；14改为真实AUTH raw直接赋值、直接读回并先断言基线，完整通过：超2s展开返回ERROR且原值保留、延后文件副作用不存在、2300ms实际正文完成一次、if-shell条件0／1均选正确分支、原shell仍可输入。

交接描述符单独预付栈／堆搬移和Main keep重叠，不借原parse预留假定尚有余量。拒绝后，原owner的checked／只读格式／普通与unwrapped投递均封住当前命令；新回归覆盖额度恢复后不能由另一格式入口再次启动。完整封口后的源为sealed，前面final／closed树均保留为中间证据，不冒称最终版本。

## 最终验证与材料

61最终sealed优化runtime执行12个顶层×3轮=36顶层，另54子场景，总90个通过记录，0fail／skip。raw后台700ms helper期间capture **759–1104µs**、输入 **368–447µs**、独立CONTROL **13808–20074µs**；原250ms门槛不变。新列表、既有只读legacy、CONTROL typed失败、交接不本地重放、64KiB bracketed／非bracketed paste及新raw生命周期均实际执行。65四个关键listing／raw场景实际启用race并通过，独立于基础opt-in skip。

60最终Rust：**4874通过／96失败／1忽略**；39相对前轮4864／96／1新增10通过，失败名称集合完全相同，没有新失败。6项Values／11项legacy／9项control合同分别通过。24／33中间全套为4874／95／1，其中新增9项、另一个既有计时样例偶尔通过；不能将它当额外修复。49安静配对冻结的旧／新binary各3轮，该4MiB sync gate样例旧759.949–800.294ms、新595.762–783.525ms，**六份均exit101，原500ms门槛仍未通过**。源码未改，仍列本地遗留；collection脚本完成不代表该门槛通过，49-collection-status明确all_tests_passed=false。不降低门槛、删断言或掩盖既有大paste合同／环境失败。

26普通Go／race各2939通过、219skip、0fail；vet、module、source500、339目录结构与10准备器合同通过。两个新增native opt-in基础skip，实际证据另列。66按最终源复验source500和准备器合同。57／58完整优化native／Windows及50完整sealed Main单元Windows no-run通过；无Windows执行。19保留共享xwin cache symlink竞争；21结束后22串行成功，最终58与50也串行执行。不是产品Rust错误。

62历史／当前Go client与新／Alpha5 runtime各3轮互通，63完整验收profile的backend包78通过，实际owned Unix PTY的Candidate与普通OpenTerminal、wheel／copy／pointer路径通过，64新列表CLI＋旧Alpha5 server三轮通过。互通范围是已测普通shell／视图与回退；不扩称旧runtime已有新v2能力或所有大copy范围。51明确拒绝前轮旧bundle摘要；没有安装／repair／apply。

46–48在所有构建／检查退出后复跑相同20场景、5轮、1／5会话、120×32／500×200、2及100 style run／行，原8MiB／16MiB门槛保持。10,000普通输入p99 341–423µs、max 497–939µs；5,000真实TCP停读场景p99 359–571µs、max 667–770µs。五会话view RSS增量3,063,808–3,121,152B，密集视图13,824,000–14,331,904B，均在预算内。关闭后Go quote全0，但OS RSS仍保留13,615,104–14,082,048B，不填零。baseline包含固定worker，不据此证明终身成本或30分钟／8小时通过。延迟较前轮有波动，不宣称普遍提速；确认消除的是raw Main的713ms阻塞。

## 固定源与配对产物

35–38为最终sealed290成员／candidate与1700成员恢复测试树、前轮baseline。34核对仅增加format_values及其测试，修改control_command／legacy_format及测试、Main注册、CtrlReq、server入口／连接；Cargo.lock与上一轮相同SHA256 `858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e`。无新dependency／fault hook／clipboard spy，原MIT来源不变。

| 配对产物 | 字节 | SHA256 |
| --- | ---: | --- |
| native optimized psmux | 7415432 | `72b424a63e11dce42ccddaeb965b4f0f28c0842ae768cb9da4efdc445817b20c` |
| Windows optimized psmux.exe | 10525696 | `17630a41faf4a590e2afd59bdd20012c7397a9cee62e9f64cd9d92840acad78e` |
| conpty.dll／OpenConsole.exe | 原pin | 30完整摘要，未更换 |

显式transportv2runtime验收profile pin只对应本轮Windows产物；普通无标签profile及用户环境保持。52只读审计六个精确private镜像路径为零匹配，不读参数／环境、不发送信号，不冒称完整子树清理。

## 剩余完成条件

内部AppState原生getter／执行、动态status／订阅及最终存储的option／env等状态仍需完整预算与公平性核对；既有4MiB同步输出500ms计时门槛也仍未通过。本轮只保证展开结果与后继Main在途，不把最终AppState长期状态计费签收，也不等于整个raw前置解码预算闭合。任意run-shell正文输出的原执行／收集路径没有被本轮有限正文测试替代，不据此宣告其全部预算完成。

Windows整包实际启动／升级／回退，普通shell／真实Agent键鼠／IME／剪贴板、慢宿主／最右侧滚动条、8小时普通shell闲置恢复仍单列待验。普通无标签默认不切换；goal保持未完成。
