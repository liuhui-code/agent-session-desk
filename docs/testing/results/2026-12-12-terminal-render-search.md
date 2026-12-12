# 内部格式搜索预算与 Main 隔离（2026-12-12）

从`0ffc0229`接续，见[ADR-0097 §6.27](../../adr/0097-bounded-terminal-transport-and-independent-health.md)。Windows离线，不操作用户会话／安装，不推送发布；普通无标签默认仍未切。

固定release archive `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`、MIT upstream `20aa1d7254ee93f64dafa059ef89341d9767470a`及lock `858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e`沿上轮，不换master或依赖。独立适配既有机制，不复制iTerm2代码。

## 已观察的 RED／GREEN

`01/02`实际AppState内部search provider，公开32768B模式导致2097152B最大单次分配且未报预算失败，确定RED。`03/04`共用原有界search producer后，复制／编译前完整拒绝，最大单次分配0B、scope失败。`04`另两条错误测试filter被零测试guard报125，不能算通过；后续须用实际`format_context::tests`过滤器补验。

`05/06`仅测试编译、Unix公开模式的真实搜索producer加入400ms延迟，原status helper等待408208µs；不是Windows CPU／API或用户现场。`07/08`接入共用观察owner后Main164µs，原内部13项＋新2项、provider6及原preview5项通过。`09/10`新增真实scrollback变化的RED：无新输出但匹配行0→1，旧cache仍返回0；`11/12`绑定实际scrollback／完成视口并使用非阻塞采样后通过，原16项内部回归保持。

`13/14`真实vt100宽字符／组合字符fixture证明旧producer把wide continuation当空格，`界🙂é`未匹配；`15/16`跳过占位格文本而仍计实际格数后四项搜索通过。`18/19-work-red`耗尽work后原搜索仍先分配1448B再拒绝；`20/21`复制key／编译前计步后，sync／async两入口最大单次分配均0B。原1KiB pattern、Regex64KiB compiled／DFA与32嵌套、1MiB workspace、100000格上界及2MiB／65536 work保持；这些帽并不承诺每个100000格表达式都能在工作额度内完成。

`21`11新增＋13原内部回归、provider6／preview5／preview budget7均通过。测试覆盖literal／regex／case／无效表达式／空值／Unicode，busy／cancelled非成功无匹配，20次重复读只一个原作业、七类画面／Run／Session变更不发布旧结果，3s到期与owner关闭不退款仍执行的3.5s作业。两项延迟400ms的搜索真实占据原两个后台slot时，两项原前台格式RPC合计259µs完成，搜索尚未结束；是实际worker和手动Main Query／Complete，不是Windows实体PTY／输入到屏幕延迟。

## 实现范围与未验边界

AsyncFormatGuard内部C使用与native装饰共用的原owner／四worker／两项后台准入，不增池／通道／上限。完整模式及regex／case flag作cache key，观察绑定Session、window id、pane weak version／writer epoch／PID／dead及parser对象／行列／输出代数／scrollback。结果经Main再次定位及try-lock视口验证；poll不读parser锁，避免worker扫描反而卡住Main。缓存只保留有界模式和行号，不采集、持久化或打印终端内容。

普通同步provider与前台RPC共用完整有界producer；前台每次返回本次结果，不改成异步缓存。Scope错误继续沿原CONTROL／checked失败合同，输入不重发，不能因装饰结果推断Agent readiness、任务阻塞或连接健康。内部完成沿已有changed→meta_dirty同时刷新status／Tab。非Async的其余tree／legacy调用、typed LayoutJson及其他native／长期状态预算仍须继续闭合，不能由这一观察owner代证全部Main路径。

## 实际投递发现的候选回归

首版`20`源完整Rust4950／95／1，逐名与上轮同95；初版无fault runtime的三轮147项真实后端也通过，但新Go probe当时只验证0→1。继续增加“匹配消失”后，`25`实际原shell清屏且无marker，status已空0B、一个window的Tab仍1B，完整2s等待后失败；不能将之前147通过当本项通过。`26/27`独立cache producer复现：缓存已清，drain返回(0,false)，没有让Main退休旧Tab metadata的通知。

根因是read／poll失效清空text没有发布changed；后续已知无匹配的空结果与缓存空值相等，原完成事件也无法补发dirty。`28`在原owner加一次性dirty位，source失效或淘汰真实非空值时锁存；原有drain即使没有新完成Reply也消费该位，Main同时置state_dirty／meta_dirty。重复空读不反复dirty，不新建事件通道或增加每tick扫描／drain次数。此为本轮候选新增观察链路中发现并修的投递缺口，不宣称Alpha6现场曾有这一C缓存路径。

## 最终源与完整回归

`28/29`最终12项新增＋13项原内部、provider6／preview5／preview budget7通过；Main搜索122µs，两个400ms搜索占用下两项真实前台格式RPC合计138µs。`62`最终315生产成员／206 owned模块逐项SHA与编译源相同，恢复测试1725成员，固定lock不变。`17/19`最终完整Rust4951通过／95失败／1忽略，与上一轮最终源逐名同95，零新增／移除；不是完整Rust绿色。初版完整结果、源码／manifest及runtime构建单列initial，不代替最终。

Go unit／race各2939通过／236跳过／0失败；显式native探针未启用的skip不计通过。vet、mod verify、500行、339 catalog和12个prepare测试通过。Window runtime及后续真实协议结果独立记录，不用交叉编译代证原生Windows。

`23/24/67`最终无fault Unix7550840B／`c1e29155bf77fa54158aa65c803c8eacb822a55d77e57563a1aa378920d51296`；Windows10710528B／`ab91b6ac9204643b373271d8b6a2ae2cc9eefa1ce209529dd30b41504b7d5206`。ConPTY119608B／`e971856f89748dc3b458125e9afdd79b5e9574a7c937676116d3cbbd3b71f492`、OpenConsole1089336B／`b17e48b07ef153b420f0a6e178bacd31fb4c3390e21ae746586213fc0719a775`不变。只更新显式验收profile pin，不改变ordinary／compact的默认selector。`76/77`Windows Main及portable-pty lib测试no-run通过，只是编译，没有Windows执行。

`74`历史／当前Go×新旧runtime9通过；`75`显式profile backend78通过，含匹配三文件runtime、普通OpenTerminal、wheel/copy/pointer及私有Unix PTY。它不等价于untagged默认或Windows实体键鼠。最终真实search probe首次完整装饰投递约1.02s，不能把Main调用122µs或前台RPC138µs扩大为所有可见元数据都在该时间内更新；装饰TTL／竞争的具体贡献未单独采样。输入、checkpoint和原PID／scope另由实际动作验证。

`73-native-final`最终22项top-level各三轮，含子项147通过／0失败／0跳过。真实marker出现0、移至1、消失后status和Tab全部一致；原v2 SubmitText只投递一次到原PID，checkpoint scope不变。首值三轮1023885／1043079／1037013µs；这不是键盘到屏幕延迟。`87–89`准确最终源Cargo fresh=true、摘要与冻存一致。两个Windows release及测试no-run均通过，不当Windows执行证据。

## 同条件资源与响应

本轮其他owned构建／功能验证全终态后，沿上轮同一5轮、120×32普通／500×200密集样式画面及私有慢TCP消费者。`80–82`23通过：10000次普通实际native输入，按轮p99 246–348µs、max277–553µs；5000次慢消费者输入p99 255–524µs、max360–775µs。上轮普通p99 293–405µs、max342–16907µs；本轮尾值更低，但没有据此断言C改动带来因果性能收益，也不删上轮尾值。

五普通pane启动RSSΔ3039232–3112960B，低于原8MiB；一密集500×200 Δ14012416–14180352B，低于原16MiB。五轮关闭全部view后的Go quote均0，OS RSSΔ仍13762560–13934592B，不能写为归零或无保留。此普通基线未配置C搜索，C压力另由25项内部原worker／RPC定向场景覆盖，不能混称全量组合性能矩阵。`69`14个精确私有runtime／test image路径零匹配，仅只读comm检查，不是完整shell树／用户环境审计。

Windows整包升级回退、真实shell／Agent键鼠／IME／剪贴板／切会话、外层ConPTY及宿主慢写出、8小时原shell闲置均单列未验。typed layout、其他非Async tree／legacy／native及长期状态预算仍开放，普通默认目标尚未完成，不以本地交叉构建代证这些门槛。

`83/86`实际ASD表单／Tea写出、191×69、每组5轮×1000输入、正常与100ms慢sink，11项通过／10条样本。正常p99 4856–5393µs、max16524–18948µs；慢sink p99 4889–5950µs、max16599–20894µs。输入保序、最终画面有效；慢sink尾值高于上轮，不归因为本次C源码或删去该轮。它不是Windows Terminal物理显示、外层ConPTY或宿主右侧滚动条的测量。

复跑使用固定Go1.27.4、Rust1.95、上列archives与lock；本轮脚本保留准备器、实际cargo命令／freeze、逐名完整基线、真实Go协议、资源和host探针。更换临时路径／toolchain路径须保持私有HOME和registry，不能改用日常runtime或提高上限。原脚本零测试filter失败和初版真实投递失败均保留，不能以最后绿色覆盖。

## 本地交付

产品提交`8b03d30b24bd2094a0ff83865c328f90cba61011`。干净HEAD交叉构建ordinary／transportv2runtime各四个Windows Go程序，八份buildinfo均精确revision、`vcs.modified=false`。`build/transport-v2-render-search-8b03d30b-20261212`含三文件runtime、315成员确定性source ZIP／manifest、MIT及八个程序，共14份材料；逐项字节／SHA见`93`。它不是正式portable、已执行的Windows升级／回退或默认可用声明；ordinary仍false，不可把验收runtime复制到普通安装冒充升级。

[211份可复跑证据与索引](2026-12-12-terminal-render-search-evidence/README.md)均验证原文／gzip字节及SHA两层。已保存本地成果，未推送、发布、连接Windows、替换安装或操作用户会话。§6.27完成有界搜索、Main观察隔离和真实缓存清除；v2默认目标保持未完成，继续typed layout及其余本地缺口，Windows门槛单列。
