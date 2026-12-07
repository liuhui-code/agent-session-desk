# 终端 v2：legacy输入与整次paste准入

从本地`8a07fbf7`接续[ADR-0097 §6.9](../../adr/0097-bounded-terminal-transport-and-independent-health.md)，保留此前Main resize／capture、格式预算、updater和删除会话成果。不推送、不发布、不连接Windows、不操作用户安装或会话。所有数据为私有PTY／配置中的公开合成输入。原始失败、角色及复跑方法见[证据索引](2026-12-07-terminal-legacy-input-admission-evidence/README.md)。

## 已确认和修复

原生writer的预算此前只在存在delivery tracker时启用：legacy `Bytes`／`InjectPaste`可以绕过256KiB payload限额和共享池。现在所有实际入队数据都使用原`native_payload::State`，同pane的legacy／v2共用64项、256KiB及全局32MiB池；排队和已进入native调用的值保持计费。没有新增线程、第二条输入FIFO或更强的legacy回执。

04实际执行的新合同RED为`legacy payload escaped native budget`；06修复后7项native合同通过。首次02运行了零项：仓库中既有合同文件此前没有注册进准备器。本轮补齐注册和原模块入口，驱动拒绝零项伪绿；原完整Rust记录不回填为执行过这6项既有合同。

逐片计费仍不足以保护完整paste：09从实际`input::send_paste_to_active`入口复现，在仅剩64KiB时，64KiB正文＋bracket先成功排入第一片，尾部再失败；共享池由196,800B增至262,400B，已留下未闭合前缀。新的[native_legacy_paste guard](../../../tools/experiments/psmux-transport-v2/native_legacy_paste.rs)在任何队列副本／InjectPaste字符串生产前，预留完整正文、最坏12B bracket和64KiB工作区；失败不入队前缀、不改道。原UTF-8、CRLF归一化、bracket及注入余段逻辑保持。

已有v2 reservation原样复用；legacy准入失败不污染另一个已在途的v2 ticket。源输入上限仍为ASD既有64KiB，空paste在Go入口不发送；无tracker的后继独立输入在空间恢复后可重新准入，不永久锁死原shell或重放旧操作。

20还确认直接调用`queue_inject_paste`时，只付了保留字符串和描述符4,168B，没有native注入／回退工作区。`native_paste_budget::adopt`使没有Main guard／tracker的调用也预付并持有工作区；已有reservation路径不双付。值和workspace随原native owner退休，取消／接收方离开不能提前退款。

32正式准备源码的39项定向回归通过：3项实际Main paste入口、12项native payload（含本轮新注册的6项旧合同）、2项paste reservation、10项格式预算、5项native resize、7项capture。41另补原300KiB／1MiB＋123B／1300KiB／2MiB数据量的实际Main拒绝、最大单次分配≤64KiB、零前缀／零新增保留及后继合法操作恢复；没有缩小这些负测输入。

33原始完整Rust新增5项失败，97项总失败的日志完整保留。检查后修复了把直接InjectPaste也误限64KiB的问题：36原200,000B取消／线程退休测试恢复通过，仍由原256KiB payload总限和工作区控制；ASD输入和已有v2预付上限不变。其余原测试要求在不消费的队列中一次保留超过预算的300KiB／1MiB／1300KiB完整paste，与本轮有界合同冲突。未修改这些上游测试、提高队列额度或把它们改写为通过；这些兼容性门禁差异仍须处理，不据本轮宣称全部Rust或普通默认已验收。

## 同步格式子进程：仍未解决的真实RED

本轮先按计划建立了[双pane诊断回归](../../../internal/terminal/control_shell_backend_test.go)。基线是前轮固定无故障release：本地SHA256 `92612d35f03b6a6f6c5ca691bb33947468a59f9367da437ad32d73d2a09fb8ce`，不是用户Windows发布包。

后台pane执行有限的`#(…; sleep 0.7; printf PUBLIC_SHELL_RESULT)`，同时请求原前台pane的Main checkpoint。诊断03得到713,743µs；04使用不会被命令回显伪造的计算标记复验，705,597µs，仍超过原250ms限制；实际结果完整、子命令计数为1、原scope和shell PID保持。路径是固定`src/format.rs::run_shell_command`的同步`Command::output()`，由Main read-only格式handler直接调用。它确认一种共享Main阻塞，不是所有timeout、Windows纯闲置或Agent现场冻结的根因证明。

诊断01／02误把CONTROL命令echo中的标记也计入结果次数，属于夹具错误；03改为匹配独立结果行后才确认阻塞。没有记录原始终端正文、认证或用户输入。子进程退出但后代仍持stdout、取消／停止／限额及完整可恢复求值尚未接通；不能把整个可变AppState交给线程、返回首次空缓存或回放shell命令代替完成。该回归在显式`ASD_CONTROL_SHELL_BACKEND`下仍为RED，默认明确跳过；它仍是普通v2启用前的本地待修项。

## 验证范围与剩余条件

16／18／31为中间Go结果；加入实际legacy最大paste探针后，63／64／74最终Go普通和race各2,939通过、205skip。新增同步shell诊断的跳过与真实RED单列，不称其修复。vet、module verify、500物理行、339目录结构检查和10项实验准备器测试通过。Rust自有模块最大475行，复用的固定上游长文件保留原归属。

最终正式source各263成员：普通manifest `9994f7e74c317467deb023af5a2089a32ca07614279ed1048565536cda2529f2`，显式候选`50df99fecc18748dc907807e254ddb3e2000ee304d6f303006cd04b66c9a6ed3`。原固定MIT源`20aa1d7254ee93f64dafa059ef89341d9767470a`、发布ZIP SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`和Cargo.lock `36d4f0b7c3a141c1baab7b9d1a1810a654d2438a7d084e4ff28a9657a97b6164`保持，没有依赖升级或iTerm2代码复制。手工overlay只作中间RED，最终测试使用正式准备／恢复的输入。

42完整运行又暴露一个不能归为超额输入的回归：100,000B分98次写虽低于256KiB，却可能先触及64项。50使native sink确定阻塞后复现同类100×1024B突发，仍不缩量；52生产者有界合并修复后，该回归、原100,000B字节精确压力、注入前后顺序和13项native payload均通过。Main只try_lock尚未接管的缓冲，任一非字节项清除合并入口；增长按几何容量收费，不形成逐字节二次复制。已预付text／paste仍用原路径，数据、队列描述符和弱引用控制块保持计费，worker退出撤销可用状态。没有丢键／合并可靠事件、跨fence或提高预算。

53／58最终原始完整Rust为4,830通过、96失败、1 ignored。相对原始92失败集合，剩余新增4项：三个`input::tests_paste_no_server_stall`大paste全量接受测试及`pane::tests_inject_paste_queue::queuing_an_inject_never_waits_for_the_console`。200,000B取消和100,000B突发已恢复，不再列为当前新增。原sync-output计时失败本轮再次出现，按原记录保留。未过滤、改测试输入或宣布完整Rust门禁绿；上限内的合法数据证据与超预算兼容冲突分别报告。

## 实际PTY与候选产物

70最终无钩子release的实际`OpenPSMux → PERSISTENT → Paste`五轮、带／不带bracket共10个场景通过：UTF-8输入恰为64KiB，包含CRLF和CJK／emoji，原生raw reader逐字节验证归一化、marker及无多余Enter；之后使用不能被命令回显伪造的计算标记验证原shell PID。不是Windows Terminal按键、真实Agent或ConPTY执行证据。

无故障本地psmux为7,247,040B／SHA256 `03f8387bc57a42643b792e3101af404cc95ce0dd553eddb0eb10f74fe9147144`。61／71的Windows交叉构建psmux.exe为10,284,032B／`f8113b02c9911f00219fe4a45f7bb83e7139341357583e8d3975d5306a2ff16c`，两个DLL字节不变。只接续显式验收profile的pin，普通无标签不启用该bundle；完整Rust及本地门禁差异仍未签收，不能把candidate叫作已验收runtime或发布包。

72／75／79：实际三文件bundle的显式profile backend／updater／CLI race合同251通过、2skip，普通profile明确拒绝新candidate；program-only升级／回退仍不能跨runtime摘要。73／79最终native协议矩阵179通过、17skip，包括新旧runtime和历史／当前Go客户端，未配置的故障、spy及长测项逐项记录跳过。76在显式profile中通过普通和candidate `OpenTerminal`各三轮；只强制Unix fixture的adapter选择并镜像endpoint拼写，不作Windows或普通无标签默认已启用声明。

77／78完整Rust Main及Go backend原生验收测试目标的Windows交叉编译通过，均未执行。

80／84在所有编译／功能矩阵结束后复用双pane 120×32→160×40场景：后台900ms原native resize＋409,600B有限输出，五轮前台Main取屏15.125–18.948ms，Main控制（含CLI启动）13.245–14.691ms，每轮100输入回执p99／max672–946µs；每轮原resize一次、精确收到100个`x`、scope保持。

81–83原20个资源子场景通过，保持窗口／样式／原预算：500×200两样式run／行、1／5会话各五轮共10,000输入，p99=369–708µs、max=454–30,488µs；最大值的单次尖峰完整保留。真实TCP停读五轮5,000输入，p99=282–561µs、max=385–933µs。五会话120×32 view启动RSS增量3,227,648–3,276,800B，加入一个100色run／行的密集500×200后14,409,728–14,553,088B，低于原8MiB／16MiB门槛。关闭后Go quote为0；保留原shell/history的OS RSS仍高14,135,296–14,270,464B，不填作0或承诺即时退回基线。没有把native回执、macOS RSS等同于TUI／Agent回显、Windows working set或宿主滚动条验收。

## 本地提交与干净构建

代码、ADR及首批原始记录保存在`59689baa4bdd07445864e71b646e757831a7f04a`，祖先保留`8a07fbf7`和此前全部成果。88从该准确干净提交构建ordinary／transportv2runtime两种profile的asd、asd-launch、asd-fixture、asd-pet八份Windows程序，逐份核对revision和`vcs.modified=false`。

89将这些程序、隔离candidate三文件、逐成员核对的263文件源码ZIP／manifest及psmux MIT许可保存在本地`build/transport-v2-legacy-59689baa-20261208`。材料分ordinary／candidate角色，不是已验收portable、原生更新／回退或可部署默认。90只读核对本轮精确映像为0匹配，未读参数／环境、未结束其他进程；不作完整OS子树或Windows清理证明。没有推送、发布或替换安装。

本地仍须处理同步`#()`、其他格式getter／regex／CONTROL结果producer、原生copy／search／冻结退出、一般后台／混合pane和完整元数据队列预算。Windows整包升级／回退、真实shell／Agent键鼠／clipboard／IME、慢宿主和右侧滚动条、八小时原shell闲置恢复均未执行。普通默认和goal继续未完成，不因本轮局部通过改变ADR门槛。
