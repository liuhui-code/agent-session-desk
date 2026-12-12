# typed WindowDump 预算与 Main 路径（2026-12-12）

从`4ebb2ad1`接续，见[ADR-0097 §6.28](../../adr/0097-bounded-terminal-transport-and-independent-health.md)。Windows离线，不改用户会话／安装，不推送发布；普通无标签默认仍false。

固定release archive `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`、MIT upstream `20aa1d7254ee93f64dafa059ef89341d9767470a`及lock `858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e`保持。复用ASD既有snapshot Budget，独立适配，不复制iTerm2代码。

## RED／GREEN

`01/02`真实原typed producer，9MiB公开标题最大单次分配9437184B、未报错。`03/04`新Scope owner及原builder分配适配后，拒绝前最大分配512B；原preview七项、原schema五项仍通过。`05/06`池余16384B仍复制32783B OSC 8 URI且成功，确认原路径漏计；`07/08`URI复制接同一Budget后拒绝，最大分配88B。

`09/10`首版工作策略拒绝真实500×200／100000格、300000B组合字符的正常VT画面，debug62285µs。依据固定VT源码MAX_CELL_BYTES=32校准至4MiB累计工作后，`11/12`接受同图，debug78725µs。保留8MiB typed graph／输出、32MiB总池、2MiB线上记录及100000格帽；不是以扩大帧限制解决传输故障。debug采集时间不等同于release或Windows反馈。

## 变更范围

原WindowDump所有受控Vec／字符串复制、链接及图结构都在分配前计费，Typed Owned持原owner至全部字段退休后；输出SharedText独立付费。Main不持图的未计费深复制，也没有新worker、驻留进程、输入或焦点动作。原global copy字段（包括目标窗口特殊content）及样式／URI／光标／身份语义保留。

其他旧layout API不在该scope内，不能称其全部有界／异步。原Main batch仍可连续处理多份同步preview；内存额度不是延迟公平性证明，release实际大画面与背景窗格的输入／控制须另测。Windows整包升级回退、真实交互／慢宿主及8小时原shell闲置单列未验，默认晋级门槛保持。

`13/14`11项新增typed回归、原preview7／schema5、内部25通过。旧191×69辅助copy布局2232972B逐字节相同（不是原跨流2238384B那条记录，不能混称）；颜色、OSC 8、Unicode及全局copy特殊字段保持。Typed字段退休前不能退款，输出独立持quote；嵌套逃逸子Owned、失败锁存、pool满前置拒绝及panic恢复均通过。固定colour formatter256个index和代表RGB边界均符合预付32B结果／64B信封，未以事后检查替代计费。

真实探针初始两次均在压力前被现有保护拒绝：`15`尝试后台pane的v2绑定，固定源码只允许当前活动pane，返回peer-bind/target-mismatch；`16`resize后未ACK新baseline，返回input/view-credit。修正隔离夹具为已有活动binding、先checkpoint／ACK后输入；没有放松身份／credit、改输入协议或把这两次当产品性能RED。


## 真实协议压力与夹具校正

`18/20`四个预览请求并发时，第五个独立控制返回31B、约260µs；固定`reply_flow::MAX_QUERIES=4`，一条一次性连接持有query permit至退出。不能将主动资源拒绝当作Main耗时或靠提高并发帽变绿。最终夹具保留三个预览worker，为独立控制留一项；并发耗尽是独立的准入边界，不承诺该情况下所有one-shot控制均成功。

`21`压力输入／控制已通过，最后旧capture CLI命令非0（64B诊断未采集正文），尚未据此确定该CLI失败原因；改用原v2 checkpoint/ACK检验最终输出，避免把辅助命令失败当作输入未执行。`25`两pane共99800格，三个worker完成24份完整split JSON，20次输入与20次控制全部成功，同一原Scope；最大输入11320µs、控制33332µs。不是Windows反馈测量，也不是跨平台时限保证；完整三轮结果另列。

Go全量的首轮在受限sandbox中遇到`127.0.0.1:0 bind: operation not permitted`（stream_tcp_test的真实loopback回归），保留该次完整日志；属于运行权限，不吞掉或改为skip，改在已授权隔离本地TCP环境执行后再签收。


`26`只作用于测试编译的overlay恢复四worker，同条件准确匹配`ERROR: terminal resource limit`，31B／421µs；没有改变产品文件或将该预期失败计为绿色。`73`最终正常夹具23个top-level各三遍，含subtest 150通过／零fail／零skip。新增大画面三轮输入最大11291–20535µs，控制最大33178–59679µs，均完成24份完整布局、20次输入／控制和原Scope最终画面核对。这个有界同步负载未暴露250ms门禁失败，不据此声称最坏同步批次已时间隔离。

`74`历史Go／当前Go、新／Alpha5 runtime兼容三轮9项通过；`75`显式profile通过78项，原生PTY普通OpenTerminal和候选入口、旧runtime回退和硬错误均实际执行。它们是Unix PTY证据，不是Windows实体交互。普通无标签默认仍false，只有显式profile固定hash更新。

完整Rust `17/19` 4962 pass／95 fail／1 ignored，95个失败名称与前一基线一致，新增／消失均0；不能称Rust全量通过。`76/77` Windows主／child Rust测试仅编译成功(no-run)。`62` fresh与sealed生产317文件／208拥有模块一致，restored测试1727文件；`87/88`同源release fresh命中且artifact摘要一致。


## 固定产物与检查

| artifact | 大小 B | SHA256 |
| --- | ---: | --- |
| 本地无fault psmux | 7567256 | `e3c645b0b74e654a0fd56383e16e6294817f134b3e6da298a4e392664534a035` |
| Windows psmux.exe | 10729472 | `008cbb2dc493d54debd877f7c268ee6df1207cb63268685b850780b05ad9c678` |
| conpty.dll（未变） | 119608 | `e971856f89748dc3b458125e9afdd79b5e9574a7c937676116d3cbbd3b71f492` |
| OpenConsole.exe（未变） | 1089336 | `b17e48b07ef153b420f0a6e178bacd31fb4c3390e21ae746586213fc0719a775` |

受限失败原日志移至`71-restricted-*`；`70`最终在已授权loopback环境运行：普通Go与race各2939通过／237环境或opt-in skip／0失败，vet、mod verify、source limits、339 catalog generated check、12 prepare tests均通过。真实native另由`73`显式环境执行，不能把普通skip当成Windows通过。

`65/67`记录最终冻结产物，`89`重新编译命中fresh且与冻结摘要相同；`90`保留生产／fixed／恢复测试及fresh manifest，`91`保留八个RED/GREEN测试binary指纹。它们是可追溯的本地与Windows交叉构建材料，不等于Windows便携包运行／原地更新验收。


## 同条件资源与公平性

`80–82`在其他私有构建／测试结束后单独运行，原五轮／23个含subtest全通过，无skip；不放宽原8MiB／16MiB门槛。

| 指标 | 本轮范围 |
| --- | --- |
| 正常输入（累计10000次）p99／max | 247–356µs／269–565µs |
| kernel TCP慢消费者（累计5000次）p99／max | 317–544µs／502–768µs |
| 五会话120×32 owned backend RSS增量 | 3096576–3162112B，<8MiB |
| 一个密集500×200视图 RSS增量 | 13762560–14102528B，<16MiB |
| 关闭全部View、shell仍活着 | 五轮Go quote均0；OS RSS增量13541376–13881344B，**没有归零** |

原测量保留p50/p95/p99/max、steady wire、各阶段Go heap/goroutine／计费和各backend总量；不能以quote替代OS常驻或将五进程quote和误写成单池32MiB上限。与§6.27同条件基线相比未出现预算回归；微秒分位数是本机原生输入递送，不是Agent回显或Windows实体反馈。新的typed burst与该quiet五轮分开，不以其并发构建期间的max值替代quiet基线。


`83/84/86`191×69真实ASD form/Tea输出，正常与100ms慢sink各五轮／每轮1000输入，11项通过、10份完整结构记录。表单本地p50/p95/p99/max和实际write次数／字节分开保留；慢sink不等于Windows Terminal渲染。`69`只读核对9个实际使用的精确私有runtime／test image路径，零匹配；不扩大为完整shell树或用户进程审计。

## 剩余完成条件

当前实现只补WindowDump typed生产图及寿命预算；原同步构建在上述有界压力未超过250ms，但未证明所有Main路径严格时间隔离。其他旧layout/tree/bindings、长期options/env和原process-global native console路径仍需核查；不能用当前通过覆盖这些入口。Windows完整便携包升级／回退、真实普通shell／Agent交互（键盘／鼠标／粘贴／复制／IME／宿主滚动条）、慢宿主与8小时原shell闲置恢复仍未验。没有以交叉构建或本地材料代证，普通构建默认不切换；不推送、发布或替换用户安装。


## 本地交付

产品提交`1185d23b4ae81f19b8032df3f7f61df1bc847c1b`。`92/93`从干净准确提交交叉构建ordinary／acceptance各四个Windows Go程序，全部`vcs.modified=false`；匹配三文件runtime、317成员source ZIP／manifest／MIT共14份本地材料，位于`build/transport-v2-typed-layout-1185d23b-20261212`，各大小／SHA见93。不是正式portable安装包或原生升级回退通过。

正常sink表单五轮p95 4429–4463µs／p99 4694–5160µs／max15679–19712µs，100ms sink分别4427–4691／4832–5875／16640–22318µs；源84保留p50与write计数，不能称物理呈现。162份可复跑[证据与两层摘要](2026-12-12-terminal-typed-layout-evidence/README.md)包含所有RED、夹具失败与GREEN，不删除失败日志。最终无推送发布，工作树状态另以本地Git记录为准。
