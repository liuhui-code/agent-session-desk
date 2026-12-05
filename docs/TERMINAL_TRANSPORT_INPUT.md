# 终端传输 v2 输入：文本、通用按键与整次粘贴候选

有序复制原语见[copy-state合同](TERMINAL_TRANSPORT_COPY.md)，不包含键绑定／yank／通用滚轮。有序resize另见[viewport合同](TERMINAL_TRANSPORT_VIEWPORT.md)：共用本输入序号／信用，但applied与written分开，结果后须重建基线；不因它宣告其他终端命令已支持。

权威为[ADR-0097](adr/0097-bounded-terminal-transport-and-independent-health.md)，公共信封沿[传输合同](TERMINAL_TRANSPORT.md)。本文固定 `text`、通用按键与整次粘贴实际输入链，不缩减 ADR 的完整键盘／粘贴／鼠标目标。**生产入口、默认 Go Dial 和能力广播仍关闭；Go显式查看API仍只选择base；显式 `OpenPSMuxV2Input`／`SubmitText`／`SubmitKey`／`SubmitPaste`候选选择输入feature。** 隔离注册服务可选择 `input-receipt-v1` 验证原 Main／pane-writer，不能据此发布完整能力。

## 输入信封与准入

方向 client→backend，kind=2，逻辑 JSON ≤98,304 B，可按原64KiB物理记录分片。字段不得重复／多余；UTF8／canonical键规则沿通用结构预检。

```json
{"schema":1,"type":"input","request_id":3,"binding":"01010101010101010101010101010101","input_seq":1,"operation":"text","payload_b64":"YWJjDQ=="}
```

- request ID 参与该连接所有请求的严格单调顺序；与方向上的物理 message ID 是不同命名空间，不要求二者相等。
- input_seq 从1严格递增；合法接管的操作即使后来明确拒绝，也消耗此序号。重复、缺口、错误binding、非法schema均终止原binding；绝不再次写入。
- payload 为规范 padded base64，解码1..65,536 B的合法UTF8。允许文本本身包含NUL、ETX、Tab、CR与ESC，不套用禁止NUL的剪贴板规则；文本不重新解释为应用快捷键，不制造原始宿主键记录。
- 必须已协商输入回执且首屏已ACK。真实 Session／pane／backend／writer epoch 与原binding在 Main 执行前再次校验；当前候选尚不代替UI的Run／删除代次守卫。
- 固定32个未完成owner，编码合计256KiB；普通text最多30项、248KiB。其余2项／8KiB留给已接管手势的release/cancel；该路径尚未实现，普通text不能借用。超额发送违反接收credit并失败该binding，不增加补发队列。

当前接受的执行分支是原pane处于Passthrough、允许输入且未结束；复制／其他后端交互模式、floating focus或sync-input明确拒绝，不偷偷消费复制动作、改投浮窗或广播。后续copy/pointer及Win32按键完成分支沿ADR-0088接入，完成各自真实模式及写入证据后才扩展支持范围。

## 通用按键与能力边界

`SubmitKey`复用[ADR-0088](adr/0088-semantic-keyboard-policy-per-endpoint.md)的`PlanKey`／`PSMuxInputPolicy`，不维护第二张快捷键映射表，不改变应用绑定、焦点或宿主输入适配。先规范化宿主实际事件，再选择以下一个原后端操作；只投递一次，使用与text完全相同的FIFO、期限、native fence及累计信用。原始宿主逻辑信息只供既有policy使用，不声称payload包含Win32物理键记录或新增了扩展键盘协商。

| policy结果 | operation／payload | 后端权威与限制 |
| --- | --- | --- |
| 普通／Unicode／IME提交文字 | text／原UTF8 | 原Text路由；不重新解释为快捷键 |
| 名称键、Ctrl／Alt／Shift及可表达组合、F1..F12 | keys／canonical名称 | 原单token `Keys(...,false)`；方向键等由live pane模式编码，前端不从旧Screen预编码VT |
| policy明确要求single handler | key／canonical名称 | 原Key路由；保留Ctrl+Shift字母、Ctrl+Space、Alt+Escape等既有适配差异，不新设特判 |
| release／单独modifier | 不发送 | 返回not-sent、nil；无request／input序号，无伪造keyup |
| policy不支持的键／修饰／事件 | 不发送 | 原ErrUnsupportedKey；不降级猜文字 |

两种名称操作共用原Input信封，payload仍为规范base64；解码只允许1..64 B的有限ASCII token。C-／M-／S-只按顺序各出现至多一次，基础名为既有可表达字符或Space／Enter／BSpace／Tab／BTab／Escape／方向／导航／F1..F12。拒绝空格分词、换行命令、多余／倒序prefix和无效UTF8。Go与Rust各自准入；不经CLI字符串重新解析，keys只创建一个已计费token容器。

普通Tab保留HT，Shift+Tab保留e693066的BTab／ESC[Z；Enter关联CR／LF／CRLF沿原policy归一为单次Enter，不把关联Text再次发送。repeat仅表示宿主已经交付的一次重复事件，不在本层计时合成。keypad等不可表达信息沿原PossibleLoss标示；F13+、独立keyup、Kitty／CSI-u／原始Win32及宿主已截获的快捷键未因此获得支持。

Ctrl+V键事件是原C-v操作，与Windows Terminal接管后交付的PasteMsg分开；这里没有读取剪贴板或将其当作Paste。paste的实际入口见下节；KEY_EVENT部分后续接入原native worker，见下文。不能把无queued evidence当written，也不能在未知API结果后补发ETX／Win32记录。普通／应用光标模式下的实际Unix PTY字节对照，不代替Windows ConPTY、Agent或实体IME证据。详见[按键实施报告](testing/results/2026-12-04-terminal-key-dispatch.md)。

## 整次粘贴与原生预算

`SubmitPaste`使用同一Input信封，operation=paste、payload为1..65,536 B的原UTF8，源CR／LF／CRLF及C0不在Go改写。空字符串不发送／不花身份；非法UTF8／超长在本地拒绝。服务从同一paid assembly接通原Main的Paste处理器：live pane决定是否加ESC[200~／ESC[201~，原normalizer把CRLF／LF变为CR，不追加Enter。FIFO、回执、退休信用及取消语义与text/key一致，不读取系统剪贴板。UI PasteMsg接入尚未因此完成。

Main执行前通过原writer预付`source_bytes+12`的最坏payload：一或两份Hold，每块仍≤65,536 B，同时保留64KiB工作区及固定metadata。两份必须全部取得才开始操作；第2份拒绝会回滚第1份及工作区，返回native-capacity，不发送开始标记。未启用bracket／归一后变短的多余预留在Main结束归还，不将实际未写的字节计入native结果。2个release槽是后续pointer的协议额度，不拿来补粘贴结尾；本次粘贴自己的结尾早已预付。

该工作区按固定源的最大pipe scratch计费，也覆盖注入器的2048份u16／usize offset／控制台记录；原注入函数内用其实际KEY_INPUT_RECORD结构作编译期容量断言，无新SDK feature或依赖。pipe与inject互斥，inject数组在fallback前析构；工作区由Main预留和各在途native Hold共同引用，直到最后使用者结束才释放。它是容量准入，不是测得的RSS。64KiB单块、256KiB原writer在途额度及32MiB总池均不提高。

Windows继续原`choose_paste_route`：根据live console模式、宿主build／既有显式设置选择pipe或queued InjectPaste。注入仍在原pane-writer内执行，部分消费只按原UTF8 payload offset补未消费后缀，不重放已注入内容；资源拒绝或writer关闭不能再走未计费fallback。结果fence证明整个既有队列操作的native完成，不能把入队当写完。该平台路由本轮只源码／受控injector验证，Windows真实控制台未执行。

旧单次text预付无法承载64KiB正文＋12 B标记，实际隔离服务曾只递送65,536／65,548 B并报uncertain；新的整次准入与same-pane raw reader形成对照，见[粘贴实施报告](testing/results/2026-12-04-terminal-paste-dispatch.md)。原paste debug正文预览移除，仅保留结构长度；本轮未启用原PTY原始trace。直接Win32按键成功凭据、UI剪贴板权限／PasteMsg路由、copy／pointer与完整公平性仍须后续接通，不以本地粘贴结果宣称用户Windows Ctrl+V或纯闲置故障已修。

## 控制台KEY_EVENT作业

原single-key handler中字符／Enter的控制台写入，在v2预付范围内接为原pane-writer上的作业；原handler供应PID、逻辑字符／修饰及既有fallback，客户端没有raw Win32记录入口。KEY_EVENT作业与bytes／paste同FIFO，用128 B及实际类型大小取得容量；成功交接只算queued，原worker调用API并处理结果后原fence才算完成。生产callback是零捕获函数，不新增线程、每键task或回执通道。旧legacy未预付路径沿原调用，不能因此声称混合客户端全部有序。

每个原helper构造两条down／up记录。新observed入口仅在API成功、实际条数有进展时推进剩余offset，最多两次调用；2条都完成才成功。API尚未调用或首次成功0条可用原fallback；失败、非法计数、部分写后零进展均不从头补发、不猜发其他记录。API失败没有零副作用保证，按不确定处理。原legacy bool入口维持一次调用及原有解释，wire schema／InputResult字段均不变。

ConsoleWrite失败由本操作的Reporter锁存，不把可用pipe标坏或污染其他操作；实际pipe失败仍走原共享故障。原queued_items包括该native作业，KEY_EVENT完成为1，不是“伪造一条pipe写”。关闭／期限到达不证明API已退出，原payload／完成owner继续保留到真实调用结束。已确认结果不因后续故障降级，不确定结果不自动重放。

这些覆盖原按键记录API路径；Ctrl+C的后续队列化见下节。其他同步mode query和legacy直达仍未整体隔离；完整有序性／公平性、Win32实际进程身份、Agent读入、UI／host及OS输入缓冲资源仍须验收。Windows离线，原函数＋惰性API替身、原队列和交叉构建分列，见[KEY_EVENT记录](testing/results/2026-12-04-terminal-console-key-delivery.md)，不能据此开启默认v2。

## 原中断路由作业

v2预付范围内，原single-key与plural-keys的C-c分支将原console router和它之后的ETX作为一个原pane-writer作业；同FIFO、预付128 B及实际Tracked metadata、queued_items=1，经原fence确认，不在Main等待路由。客户端不增加PID、raw记录或信号类型。scope外返回unsupported，保留原legacy直接调用；拒绝不能绕回旧通道。

observed helper区分原策略刻意byte-only、Generate成功与API／mode／保护／detach恢复不确定。已确认原路由才允许同worker开始一次ETX／flush；准备或恢复失败不补发ETX，不重试API／输入。保护注册失败不发Generate，detach失败不解除仍附着server的临时保护。失败沿本操作ConsoleControl Reporter及安全常量`input/control-uncertain`，正常pipe不被局部API失败毒化；真正pipe失败保持原首因合同。

路由开始后关闭不能取消API，owner／额度继续持有；原pane关闭后的返回不恢复权限，ETX开始前再次复核native closed。已经开始的调用可能完成，不承诺原子撤销。原shell分支仍保留一次Generate＋一次ETX，不能由调用次数推断Windows只有一次信号；raw TUI／bridge仍沿原skip逻辑。完整Windows模式／信号计数、PID生存期、全局console锁、混合client及其他同步query门禁继续开放。[实际记录与固定API依据](testing/results/2026-12-04-terminal-interrupt-delivery.md)区分源码替身与实机。

## 输入mode准备

Windows候选的mode相关键／paste与已识别named-key文本先沿原2s cache准备；过期时将原console查询排在原pane-writer，Main不等待它。普通Unicode／IME文字不新增query。一个request跨准备和native交接移动同一Box／原payload，沿原3s总体期限；query本身不算received／written、不归还输入信用。原Main permit只跟随仍活跃的请求，API job独立持有native slot与metadata直到结束。

准备结果回Main后重验binding／原writer、PID、模式、input-off与期限。超过2s或PID不匹配明确拒绝`mode-stale`，不自动重查；较旧结果不能覆盖更新有效cache。None仍表示原未知策略。一次原handler执行使用可嵌套且unwind恢复的快照，避免执行中再次同步query；它不是OS模式租约，worker和legacy不受scope覆盖。相同连接的后续输入在该request完成Main交接前不得越过；不同client仍按实际native交接顺序进入原FIFO，不承诺网络到达全序。

连接关闭／owner丢弃可跳过未开始query，不能取消已开始API；晚到结果不能重新授权或自动重放。单次API context取消继续原uncertain语义，并不等于远端取消。Go总体3s可能先报`input-result: timeout`；后端准备3s独立报`input-mode-timeout`，不能混同或重置期限。[实际Main／PTY与原队列证据](testing/results/2026-12-04-terminal-mode-preparation.md)另列Windows API／实体门禁。

| 路径 | 兼容范围 |
| --- | --- |
| 显式新v2 Windows候选 | 原query worker准备＋Main重验＋原输入fence；未启用默认入口 |
| Unix生产候选 | 准备gate关闭，保留原PTY路径；测试fixture明确强制准备以验证实际Main状态机 |
| legacy／旧发布前端 | 不进入新准备器，原query／cache及线格式保持，混合client不因此全有序 |
| 旧实验v2消费者 | 未发布协议的`mode-stale`新常量可能导致旧decoder安全拒绝；不降级重放，须配套源码，不冒充已发布兼容门禁 |

## 分片期间的顺序与时钟

物理header确认Input后建立唯一paid assembly，再通知状态机记录首片前的request下界；完整payload验证前不执行native操作。分片间可完成control：ping／ACK可前进，后继checkpoint／订阅保留为有界描述，待输入完整后按request ID进入原Main。

完整输入的request ID必须高于首片前的下界、低于分片间第一条control的request ID；不能用control更新后的全局last_request错误拒绝早已开始的输入，也不能让后继capture越过它。原Main的稳定批次排序将这些v2输入及捕获置于同一顺序级别；不改变legacy输入自己的合同。

物理记录首字节启动5s无进展／10s累计时钟，`InputStart`只交接同一记录，不重置起点。逻辑输入30s截止点继承原首字节，reader和独立supervisor共用，插入control不续期。记录读入后，原操作3s覆盖排队／Main／native等待；分别报 `input-assembly-timeout`、`input-queue-timeout`、`input-main-timeout`、`input-native-timeout`。这些候选期限不证明Windows控制台API必然可取消。

## 实际投递与回执

Main在原有mode-aware文本路由前，预留一次完整native写所需的容量：`max(text_bytes,128)`（原Windows named-key／lone-ESC转换的空间），单块≤64KiB。该预付owner直接移交原queued payload，不重复收费；没有预付owner的第二次写被拒绝，不默默降级为另一次分配／投递。输入String和native副本同时存在时各自计费。

沿原 `input_operation::Text/Key/Keys` 和同步错误观察调用，不另建writer、直接中断旁路或每输入任务。原pane-writer按FIFO处理payload及完成fence；Main通过单个结果通道交接Ticket，不等native I/O。完成凭据用固定通知唤醒既有连接writer／supervisor，不为每项创建等待线程。两种名称操作同样先取得max(payload_bytes,128)原生容量；原处理器若没有产生可证实队列写入，仍不能宣告written。

Control回执均带原binding、request_id及input_seq：

| type | 语义 |
| --- | --- |
| received | Main已取得完整预付与原native队列接管凭据；不表示实际写完、Agent接受或可退回未完成credit |
| input_written | 原fence观察到实际原生作业完成及queued_items，包括pipe、queued paste、KEY_EVENT或已选中断路由／ETX作业；不表示Agent处理或屏幕显示 |
| input_rejected | 未投递用户文本的明确拒绝，reason为mode-refused、input-disabled、native-capacity、native-unsupported、resource-refused或expired；不等于传输断开 |

当前回执含queued_items（非written时为0）及reason（成功阶段为空）。输入owner须在最终拒绝／写入结果的原socket Write真正返回后才退休；received不退额度。native失败、无法证明的完成、同步handler错误或等待超时终止原binding并保留不确定结果，不允许后续输入从pong恢复权限。统一failed记录按既有脱敏格式报告阶段；调用方仍须保留原pending操作身份，不从缺失回执推导“没有发送”。

## 累计信用与Go发送端

服务端仅在最终结果的原 `Output.control` 调用返回后退休该Input owner；按input_seq连续前缀释放编码额度，先有结果再有信用。独立控制通知为：

```json
{"schema":1,"type":"input_credit","binding":"01010101010101010101010101010101","through_input_seq":1,"released_bytes":163}
```

released_bytes是本binding从序号1到through_input_seq已经退休的完整逻辑Input JSON累计实际字节，不含物理头，不是容量估计。计算溢出终止binding；不回绕。信用只在退休后才可发送，信用通知本身的早到不会让未退休Input获得权限。同一通知可累计／合并；连续结果不越过尚未完成的早先Input。

唯一writer每轮至多2条pong、4条input结果／credit，另最多2条原capture／subscription结果，保留原事件／view片段轮转及2ms让步预算。待发送credit和可继续的队头结果必须进入工作就绪判定，不能因本轮达到时间片就睡到下一次外部事件。IO不可抢占限制与绝对期限保持。

Go选择输入feature后，用32个独立Input owner配合原64个控制owner；共用一个96项有界FIFO、原reader／writer／supervisor，没有每项任务。普通text最多30项／248KiB预留编码容量，其余2项／8KiB仍只留待后续release/cancel。60个普通control及4个进展保留槽不被text占用。

`SubmitText`先验证／预付编码owner（含保守的转换暂存）到原view/event同一个8MiB预算，再入队。序号到唯一writer开始发送时才分配，未开始就取消不消耗序号；request ID允许间隙。Go不自动重试、不跨binding重放。收到精确累计credit前不完成输入等待；本地原Write未退出、调用方未消费时也不释放owner。累计credit须同scope、对应已开始且已收到最终结果的连续操作，并且字节和完全一致。相同累计值幂等且不伪造新control证据；旧值、未来值或错字节拒绝。

`InputResult`区分not-sent／written／rejected／uncertain，并报告request／input序号、queued_items、reason与CreditReturned。已验证written／rejected证据在后续取消或传输错误时保留；error不授权重试，received也不能当written。输入操作3s与原Write监督独立；最终结果后另有5s信用等待，不能把缺信用说成Agent未接收。只读factory不会因新增方法获得输入权限。

这些是text候选的实际合同。队列／UI metadata等全部A2计费与资源计量、真实native共同饱和、release整个手势预付和完整公平性尚须验收；局部准入模型不替代它们。未发布的旧隔离候选可能只有结果没有credit，不与新输入API混用；不得超时后自动降级重放。已发布legacy／compact路径不改变。

## 取消、兼容与尚未完成

读半帧、错误身份、旧序号均不得获得native权限。关闭后尚未执行的Main请求重验closed／scope，不再执行；已经进入原native队列的工作可能迟到完成，实际payload／fence继续持有额度，不能因View退出或3s到期提前释放、重放或杀原shell。一个binding结束不撤销同pane其他连接。

普通legacy／compact路径不改线格式；未选择输入feature的v2连接在Input header拒绝。正常入口仍不注册v2，旧runtime更新／回退合同不变。新增预付字段在原writer中有固定metadata成本，完整资源计量仍需覆盖它，不把保留池归零称为整个进程归零。

剩余完整目标包括Go输入与UI整合、真实慢socket与整体调度公平性、鼠标等其他同步Win32路径、中断实际模式／信号计数、KEY_EVENT原生验收、copy／pointer／release预留、UI身份与取消／排空、yank／host事件、公平饱和、A2全池、自动视图推送、行delta、整包及Windows原生门禁。当前通用按键／paste沿已支持的原生模式执行，不宣称全部宿主类别或扩展协议已经实现。代码层或Unix PTY成功不证明用户Windows纯闲置／宿主冻结已经修复；不发布能力，不部署用户安装。


## Main交接与画面写出独立

[ADR-0097 §4.14](adr/0097-bounded-terminal-transport-and-independent-health.md)复用原固定supervisor，单独poll／取走Main descriptor，每轮至多8项／2ms，锁外发送原channel；writer只负责线上记录。原InputStart仍须Idle（完整首帧已校验且ACK），不因独立dispatch获得新权限。输入与不分配view的订阅可在旧view Write尚未返回时交接；capture仍等原wire owner释放。最早请求若为受阻capture，后续descriptor不越过它；未组装完输入的屏障仍保留。这里在当前可交接descriptor中排序；只读capture仍可在native准备期取得较早画面，不是输入完成屏障；未来resize／copy有序修改另守完整合同。

Main把Preparing Box发回后须显式通知，query先完成时不能依赖那次早到wake或尚未Drop的Box。supervisor每批发送后重新读期限／可交接状态；writer不把supervisor-only工作当自己的忙循环条件。输入Pending按原input_seq轮询，固定32项栈排序，无每项任务或新增队列；同writer已知pipe失败不改写成后续query不可用。

受控900ms完整view写出返回停滞时，native输入与回执可分别前进；4s停滞时，即使公开raw reader已见一次输入，Go仍按原3s等待返回uncertain，不能重放或提前退未完成owner。该注入位于完整view字节写出后，尚非真实慢socket／ConPTY／宿主显示验证。[实际RED／GREEN](testing/results/2026-12-04-terminal-input-scheduling.md)与兼容矩阵分列；生产v2默认入口／base继续关闭。


## 输入排空观察

`PSMuxV2View.DrainInputs(ctx)`只供已协商输入的显式候选：状态锁中捕获调用时已接管的至多32项输入，复用原done广播等待。一个连接同时至多一个排空观察者，并发调用返回安全常量input-drain/pending。没有wire请求、输入副本或新的per-input任务，不花request／input序号，不消费或改写原Submit结果。

捕获项须已明确未开始而终结，或已取得最终native结果／明确拒绝、精确累计credit及原本地Write退出。仅received、仅written或credit早于Write返回都不够。输入safe rejection允许排空成功，原InputResult仍是rejected；连接失败／缺credit不成功，已经证实written的原结果也不被降成not-sent。观察者取消／超时只结束自己的等待，不关闭、取消、补发原输入；其原操作期限／不确定性规则保持。

后续新输入不扩大本次快照；调用方切View／Run前仍必须在自己的Session／Run／删除generation guard停止新接管。此API不原子冻结Admission、不为resize／copy建立跨client全序，不授予交互／Agent readiness或恢复权限。旧legacy／compact／只读factory保持，未开放默认Dial／UI。真实原pane的900ms返回停滞与观察者60ms期限分别验证，见[报告及兼容矩阵](testing/results/2026-12-04-terminal-input-drain.md)。完整UI切换／排空、原生命令与Windows仍待接通验收。


## UI回执与原目标屏障

完整终端适配器可显式实现`InputDrainConnection`。workspace固定writer在每个成功操作后调用DrainInputs再回传原generation的InputDone，UI既有pending屏障才前进；失败方法不自动排空／重发，无能力legacy不升级原合同。Go局部v2核心已在编译时核对接口签名，完整Connection和typed Screen适配仍未注册到默认路径。

排空失败优先作为终止性完成不确定，即使其typed cause也匹配普通可恢复按键／clipboard错误。fmt／UI只输出安全常量，Unwrap保留typed cause；不把它误报为not-sent、继续队列或切换目标。正常Switch保留下一目标有界缓冲，其他导航冻结新终端输入及clipboard读取；已在连接前接管的原目标buffer由匹配generation的成功Open通过共同执行入口排空，不经新接管的冻结规则。关闭／删除／硬失败的旧回执不能改变新代次。

[UI实际模型回归与边界](testing/results/2026-12-04-ui-native-input-drain.md)不等于真实v2完整命令、host、Windows或生产能力验收。没有新增wire、队列、goroutine或Agent就绪推断；原有序resize／copy／pointer与release及完整A2／C／D继续推进。


初始化进展另留一格：UI连接缓冲64项在成功Open时可能还须排一条resize，原64格channel在consumer暂停时会拒绝最后一项。固定channel为64普通＋1进展，新普通输入仍最多64项；原鼠标队列63项＋释放规则不变。该格只解决已经接管batch与初始化进展的资源同时存在，不增加每条文本／native信用／帧上限，也不代表全部UI完成metadata／工作集已闭合；暂停consumer与普通输入不能借格的回归另列。


## 程序鼠标的原生前置候选

原pane-writer新增有限mouse作业及整次双路预付，原Win32 helper的BOOL／actual written分别观察；legacy解释保持。有序入口保留已接管移动，不用原全局16ms节流伪造完成；失败／部分结果不换路重发。详见[ADR-0097第4.19节](adr/0097-bounded-terminal-transport-and-independent-health.md#419-原生鼠标调用先取得同序完成证据)与[证据范围](testing/results/2026-12-05-terminal-native-mouse-delivery.md)。

没有新增wire mouse能力；本机队列／惰性API替身不等于Windows实际记录、完整button／modifier、同binding手势、release保留、模式准备、copy释放／yank或UI已完成。默认v2入口继续关闭，不能回退legacy补发同一次失败操作。


完整mouse wire接入前须先满足[释放预留合同](TERMINAL_TRANSPORT_GESTURES.md)：原32个完成凭据、模式查询、native payload及Main专用额度不能在release到达时再竞争。原生资源owner及4096 B未来帧buffer不等于receiver／Go outbox已接通，也不授予输入／Agent就绪权限；未公布mouse feature。
