# 终端 v2：原生格式观察与有界期限回复

从`6781806d`接续ADR-0097 §6.19。保留updater、删除、输入、链接和传输改动；本轮不推送发布、连接Windows或操作用户安装／会话。普通默认尚未切换，目标未完成。

代码／ADR／首批证据已保存本地`b192a1aa559da69cf50fb418b36235284d471ceb`。92／93从干净提交构建普通／显式transportv2runtime两个profile的asd、asd-launch、asd-fixture、asd-pet共8个Windows程序，逐项核对相同revision及vcs.modified=false。`build/transport-v2-native-format-b192a1aa-20261212`共14文件：8程序、三个runtime文件、297成员逐字节验证的确定性源ZIP、manifest及MIT许可证；大小／SHA256均记录。这是审查材料，普通程序与candidate runtime仍有不同合同，不是可发布portable或Windows原生升级／回退验收。

## 复现与修复

current-command/path虽然通过format worker求值，变量的Main RPC仍直接调用进程树／PEB／registry。07在真实私有PTY、AUTH、CONTROL与v2 checkpoint路径上，用后台原PID定向700ms边界复现兄弟checkpoint **709392µs**；原scope和shell未改变。03／04分别是夹具目标解析及非Windows原child_pid为空的失败，不能算产品RED；最终夹具只在隔离源把原child.process_id启用为缓存PID、延迟原非Windowsstub，不替换PTY／Main／输入，也不代表Windows API耗时。

Main现仅取得有界OSC／title／hint快照，原生fallback在既有4个worker和same-pane permit内执行。OSC command保留优先级，路径保留bridge公告、真实目录、warm hint及公告／server cwd顺序。前后核对原进程引用，回Main再核对Session／pane版本／epoch／dead／cached PID和精确hint对象；worker不提交latch。无新的每事件线程、轮询器或无界队列。

Windows增加只读ProcessObserver：Main只克隆原OwnedHandle的Arc，不锁proc、不DuplicateHandle或调用Win32；worker用原handle核对PID与零等待存活。原Mutex poison恢复及pane job关闭政策保留，observer不持有job，不kill、发控制事件或写终端。API失败保留未知语义。新增实际Windows-only owned-child tests覆盖poison、不误报退出及handle寿命；执行／编译状态单列，不能用非Windows替身代证。

16另复现worker原生函数等待3500ms时，调用方仍等 **3508.715ms**，超出原3s job预算。Main现在按原期限或撤权一次回复失败，迟到Complete不能重复回复、改status或执行后继副作用；实际worker／pane permit／容量仍保留到函数真实返回。同pane新观察及时busy，兄弟输入／控制继续。3s CONTROL job及更短legacy来源期限未延长，不把回复超时描述成原生函数已取消。

## 资源及格式边界

沿2MiB格式临时预算，在其中一次预付1.5MiB native workspace，顺序变量复用；32MiB总池、8KiB结果、64KiB字符串、worker／队列数不变。表最多512完整行，保留名称最多1024B；表／名称／creation memo／树与有限单行scratch在1MiB包络，目录／registry转换另512KiB。超限或中途枚举错误整次拒绝，不截断／发布半表，不写render全局cache或启动后台刷新线程。这是容量包络，不是kernel或进程RSS硬帽；超多系统进程触及512行会明确拒绝该格式查询，不能冒称全系统规模无限兼容。

40用真实模块建立合法260 UTF16单元名称的RED：512B限制误拒绝780B UTF8。修正前先限定原生字段宽度，使用有界投影并压紧保留容量。51实际生产函数片段另复现逐char lowercase与原whole-string规则不同（公开Greek sigma例子），52恢复std整串规则；片段的active/check/refuse是测试stub，只证明字符串含义。最终完整模块还验证原生字段宽度、坏UTF16、Unicode扩展、所有Rust有效scalar的字节上界、容量和原规则，不把片段当内存或Windows证据。

PEB的奇数字节Length在分配／读取前拒绝，避免旧floor除2分配后读取多一字节。原native getter／动态status中的其他调用尚未全部异步化或全量计费，本轮不借局部修复宣称全部Main原生路径闭合。

## 实际验证

[证据索引与复跑](2026-12-12-terminal-native-format-observation-evidence/README.md)保留所有中间失败、源manifest与最终角色。`final`／`sealed`命名的早期目录是中间源；**实际最终源是complete／complete-fixed／complete-tests，故障源complete-fault独立**，不混用binary。

61最终冻结Main binary的定向组20项通过，含本轮15项新增行为；62四项真实Main／PTY加定向native等待的回归各3轮通过，覆盖700ms公平性、3500ms调用方期限、same-pane额度保留、删除撤权、迟到结果及多变量预算／顺序。最终700ms probe中兄弟checkpoint **2000–2408µs**、输入 **769–864µs**、独立control **14191–16652µs**；3500ms native调用方在 **3007–3027ms**收到原3s期限失败，期间原pane新native查询busy而非另起调用。删除后撤权 **51365–57274µs**，迟到结果不污染下一命令、不复活pane；原shell保留。这些是3轮定向边界样本，不是Windows或实体TUI延迟分位数。

63完整恢复Rust套件 **4895通过／95失败／1忽略**；77相对前轮4880／95／1新增15通过，95失败名称完全一致，无新增或消失。四项原有大paste合同冲突与其他环境／历史失败未跳过、放宽或称为全绿。70普通Go／race各 **2939通过／225skip／0失败**，原生opt-in与实际执行分开；vet、mod verify、500行、339目录结构与10准备器通过。

66正常优化runtime的原有14顶层×3轮及54子场景共 **96通过、0失败／skip**；67新／历史Go客户端配新／Alpha5 runtime三轮互通9项通过；68显式tag完整backend包78项通过，含真正owned Unix PTY普通OpenTerminal／wheel／copy／pointer。80以要求当前精确pin的测试只读核对旧bundle，按预期拒绝；没有apply。58／59最终优化native／Windows构建通过，64完整Windows Main测试目标及65 portable-pty独立lib测试目标no-run通过；后者确实编译了新增两项Windows owned-child测试，**都没有Windows执行**。

69在构建和其他测试退出后，按同20场景／5轮、1和5会话、120×32与500×200、2／100 style run／行及真实TCP停读复测。10,000输入p99 **262–367µs**、max358–1332µs；5000慢接收者场景p99 **265–353µs**、max461–518µs。五normal view RSS增量 **3112960–3235840B**，dense增量 **13950976–14548992B**，保留原8MiB／16MiB门槛且通过。关闭views后Go quote均0，但OS RSS仍高13721600–14319616B，不填0或称完整生命周期；Native quote为各backend进程观测之和，32MiB池是每backend进程边界，不是跨所有进程RSS上限。派生脚本按Test重组Go JSON拆开的Output，首版未重组的统计失败不作为产品失败。此基线不代证Windows native表／OS kernel峰值或8小时验收。

| 最终产物 | 字节 | SHA256 |
| --- | ---: | --- |
| native optimized psmux | 7431840 | `9ddf51421e56f4aace716b3e9fbd352e1a471730dbfb8855f8f8a72f84871b0b` |
| Windows optimized psmux.exe | 10552832 | `35cab97e4696b0ce1da02a85aa92a0b0b003c66e1ef6efd685c041e10d15958e` |
| conpty.dll／OpenConsole.exe | 原pin | 78保存完整摘要，未更换 |

仅显式transportv2runtime pin对应此Windows产物；普通profile保持。配对构建材料见92／93；85对九个精确私有镜像路径零匹配，不读参数／环境、不发送信号，不扩称整个进程树审计。

固定Alpha6 ZIP仍SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`；固定MIT上游`20aa1d7254ee93f64dafa059ef89341d9767470a`及测试tar SHA256 `1eec5930cf878ee543488400c4038becded815cee3f7c63b47528b34b9805844`。最终297生产源成员、1707恢复测试成员，Cargo.lock与前轮相同。upstream hint fixture仅将原AtomicBool装进Arc，不删除断言；Windows原poison测试保留。

35记录Context7核对的官方[GetProcessId](https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getprocessid)、[WaitForSingleObject](https://learn.microsoft.com/en-us/windows/win32/api/synchapi/nf-synchapi-waitforsingleobject)及[对象寿命](https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-terminateprocess)条件；零等待、访问权、失败与signaled区分按文档实现。沿已有filedescriptor 0.8.3的OwnedHandle Send／Sync，无新增依赖或iTerm2代码复制。

## 剩余完成条件

内部AppState／动态status／订阅的原生调用与最终长期状态预算仍须收尾；任意raw run-shell正文输出、四项旧大paste合同冲突及完整故障／资源门槛仍分别核对。Windows整包真实升级／回退、普通shell／真实Agent键鼠IME剪贴板、慢宿主／最右滚动条和8小时普通shell闲置恢复仍未实机验收。本轮合成等待不能证明Windows纯闲置／freeze→LINK现场根因；普通无标签默认与匹配runtime须在ADR适用门槛后一起切换并实际复验。
