# 终端 v2：展开失败与副作用边界

从本地`776cc571`接续ADR-0097 §6.13。上一轮的真实CONTROL格式作业是实际进展；本轮接通此前遗漏的配置／条件展开，保留updater、删除会话、键盘、流、resize／capture与有界作业成果。**仍未完成普通默认v2目标**，没有推送、发布、连接Windows或修改用户安装／会话。

代码、ADR及第一批证据已提交本地 `fe9cf0a5fe3eb6b9ce0f68a5f2d4bf5378c07320`。随后在该干净提交交叉构建普通／验收两个profile的asd、asd-launch、asd-fixture、asd-pet共8程序，逐个核对同revision和vcs.modified=false。配对材料保存在本地 `build/transport-v2-checked-fe9cf0a5-20261208`：8程序、新psmux／原ConPTY／OpenConsole、283成员逐字节验证的确定性source ZIP、source manifest与MIT许可证，共14文件。43／44保存全部大小和SHA256。它是本地审查材料，不是已通过Windows原生升级／回退或可发布的完整便携包。

[证据及复跑](2026-12-08-terminal-checked-expansion-evidence/README.md)区分中间／最终源、纯合同、原生Unix PTY、历史client与Windows交叉构建；不是Windows实体反馈结论。

## 根因与实际入口

原`server/connection.rs`的`expand_set_option_value`／`expand_shell_command`发送`ExpandFormat`，等待失败后以`unwrap_or(value／cmd)`返回原文本。配置、环境或shell执行调用点无法区分“展开成功”和“展开没有完成”。`if-shell -F`另有两条路径：server把String回复直接当真假；CLI自行发display查询，以`unwrap_or_default`把失败当空值，或把非空错误文字当真，然后选择分支。CONTROL没有实现if-shell分派，不能用它来验证实际条件分支。

CLI的格式相关run-shell／if-shell交接失败后还会本地执行未展开命令。在全新私有registry、没有server的隔离复现中，两个旧入口均写出了“不应执行”的公开标记；if-shell即使最后exit1也已经发生副作用。不能以最终exit-code证明没有执行，也不能认为失败前一定尚未把命令交给server。

可复现的最小格式是`#{p9000:session_name}`：仅产生约9KiB，在不变8KiB结果门槛之外。旧CONTROL set-option -gF仍回`%end`，旧CLI if-shell -F未报告展开错误；新路径明确拒绝，原值保持，两个分支均不执行。最初1MiB精度样例的01／06还伴随fixture清理失败，没有保留到可归因的Main退出证据；本轮不据此断言崩溃根因。最终结论依据缩小后的12、代码数据流及29回归。

## 修改与边界

| 位置 | 实际变化 | 仍有界线 |
| --- | --- | --- |
| `format-expansion.patch`／types | 内部ExpandFormat改成ExpandChecked，携带untimed、client与`Result<String, Error>` | 不是宣布raw legacy线协议拥有typed结果 |
| `format_expansion.rs` | 收发失败、超时、预算错误保留为类型；合法空串和看似旧sentinel文字仍是Ok | 不扫描正文猜失败 |
| `format_task.rs` | CONTROL-owned checked展开接同4项固定worker／Main FIFO；失败不发后续setter，结果仍8KiB | 无owner的旧路径仍在Main；其完整异步、owner／保留容量未闭合 |
| connection的10个旧调用点及条件路径 | 在选项、环境、shell body／条件及branch之前检查typed结果；失败停止当前命令，不回原文本／空值 | 不宣称setter新增数据库事务或全部mutation已完整计费 |
| CLI main | -F整个条件／分支交给原server，移除本地String真假路径；格式交接失败后不本地重放 | 无server且需要格式状态时现在明确失败，是有意的兼容改变 |
| `bundle_profile_v2.go` | 显式验收pin更新到本轮实际Windows产物 | 普通无标签profile仍legacy／v2=false，未推广 |

CONTROL-owned checked展开沿上一轮的原连接／命令generation、Session／native pane incarnation／epoch、3s绝对任务期、8KiB结果和同pane辅助调用slot；并未新建每事件线程或增加无界队列。成功才发原setter，结果只执行／提交一次。数据值恰含旧错误sentinel不会变成错误；接入错误只输出固定类别，不记录格式、正文、环境值、命令或OS错误原文。

旧非CONTROL路径新增Scope／结果大小检查和typed失败，阻止失败后副作用，但仍使用原AppState provider在Main求值。其同步`#()`／native getter和结果保留租约尚未关闭；不能把CONTROL的身份／期限证明泛化到全部raw入口。legacy原始命令回复依旧可能以错误文字配合exit0返回；本轮没有基于任意branch输出猜新退出码。原生条件测试分别检查明确错误文字、两个分支未执行及原值；CONTROL测试则检查完整`%error`。

## 验证

29最终优化构建：10个顶层测试×5轮=50个顶层通过，另2个no-server子场景×5=10，总60个通过事件，0fail／skip。

- 9KiB结果拒绝和3s实际helper超时不修改原选项，原连接继续使用；环境-F失败保持原值，后继合法展开成功。
- CLI条件失败不选任一分支，正常0／1仍选原分支；合法set-option-F保留原target／值。
- 缺server时run-shell／if-shell均返回失败且公开标记未写入，不本地重放。
- 新checked慢展开及旧display慢格式均在700ms辅助脚本等待期间验证兄弟pane capture／输入／独立control、原shell与scope、脚本恰执行一次；checked配置随后成功提交实际值。
- 原懒求值／两occurrence／字面输出、输出上限／超时、同pane busy、目标删除、后继generation及旧sentinel回归继续通过。

五轮慢checked展开的兄弟capture为655–998µs、输入回执340–439µs、独立控制10761–12160µs；旧display对应602–718µs、307–366µs、10647–12429µs。250ms门槛未改。它们是原生协议阶段延迟，不是TUI宿主显示、Agent回显或Windows反馈，也不替代资源探针的1000输入分位数。

30最终Go及race各2939通过／213skip／0fail，vet、mod verify、500物理行、339目录结构、10准备器合同均通过。新增opt-in项目在基础套件skip，实际native执行另列，不把skip算通过；21是增加no-replay测试前的中间检查，正式依据30。验收profile另外用34跑完整backend包与真实candidate／OpenTerminal，通过；这只强制Unix adapter／endpoint，不能当Windows或普通默认已启用。

26完整固定Rust：4851通过／96失败／1忽略；前轮4848／96／1，31精确失败集合新增0、消失0。新增3项为typed receive／断开与timeout／错误文字／预算合同。原上游set-option fixture仅改请求匹配和Ok包装，断言不变。原92环境／历史失败及4项大于既有paste合同的差异仍保留，不跳过、豁免或称全Rust通过。11／09及green2均为中间源；最终以18–27和final-fixed为准。

36–38在所有构建／功能／基础检查结束后，复用原20场景、1／5会话、120×32／500×200、2 run／行及密集100 run／行、5轮和原8MiB／16MiB门槛。10,000输入回执p99=251–312µs、max=282–481µs；真实TCP停读另5,000输入，p99=263–356µs、max=494–759µs。五会话view启动RSS增量3,207,168–3,276,800B，加入密集视图13,840,384–14,299,136B，均低于原门槛。关闭后Go quote均0，原shell／history保持，OS RSS仍高13,651,968–14,110,720B，不能填0或承诺立即回到基线。baseline包含server预启动的固定worker，view增量不能证明该固定成本为零或全系统预算闭合；不是30分钟输出、TUI、Windows working set或宿主反馈验收。

## 固定产物、互通与验收profile

| 产物 | 字节 | SHA256 | 性质 |
| --- | ---: | --- | --- |
| native optimized psmux | 7398984 | `aaf6794a75fada959c4af0f1188deb65f48b375d750027218aaf314f1c44bf80` | 实际Unix PTY／CONTROL／旧client探针 |
| Windows optimized psmux.exe | 10500608 | `a8cac0f0b8b4cb2e311a46f05fa199d25adc2e3bd2e73b3f588311ca01715fc0` | 完整x86_64-pc-windows-msvc交叉构建，未执行 |

固定MIT上游仍`20aa1d7254ee93f64dafa059ef89341d9767470a`，源archive及上游测试archive、libc0.2.190／windows-sys0.61.2和Cargo.lock SHA `858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e`均沿前轮。新增typed错误流与作业适配为ASD独立MIT，原LICENSE保持，未复制iTerm2 GPL代码。

32实际新／Alpha5 runtime及历史／当前Go client各3轮通过：新runtime协商16383，v2连接保持时依次与当前v1／历史client共存；Alpha5正确不报v2，两个client按原协议回退，原pane／shell保留。不是同时三client或Windows整包执行。

33先证明旧pin拒绝新Windows exe；随后只更新`transportv2runtime`验收profile，34核对新exe与原ConPTY／OpenConsole全三文件摘要，通过。45反向用旧runtime目录确认新profile拒绝错配，是预期负例而非通过的安装执行。普通profile的accepted runtime和v2=false不变，用户安装未替换；旧profile材料也不会被冒充包含本次修复。

## 仍需完成

本地：非CONTROL格式的原owner／结果保留与异步作业、内部直接AppState求值、动态订阅／status cache、native getter预复制／调用、其他regex和copy／search／冻结退出的普遍公平性，以及完整资源长期门禁。raw CLI回复类型与错误exit-code能力保持明确界线，不能从本轮typed内部消息推断为已升级其线协议。

Windows：新固定runtime整包实际启动、升级／回退、旧runtime共存、普通shell／Agent键鼠／IME／clipboard、慢宿主和右侧滚动条、8小时原shell闲置后继续输入均未执行。交叉构建与文件指纹检查不替代这些门禁；普通默认仍未切换，goal未完成。不推送、发布或操作用户日常环境。
