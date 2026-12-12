# 旧 fast view 的 Main 锁等待与有界 FIFO

从`31cbc889`接续，[ADR-0097 §6.30](../../adr/0097-bounded-terminal-transport-and-independent-health.md)。隔离Unix PTY／固定源码／公开合成输出；Windows离线，不连接或修改用户环境，不推送发布，普通无标签默认仍false。

固定release archive SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`、MIT upstream `20aa1d7254ee93f64dafa059ef89341d9767470a`和lock `858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e`不换。沿ADR有限Main／独立控制原则自行实现，不复制iTerm2源码。

## 复现及修改

原`dump-state`与自动push仍调用fast-layout，绕过前一节typed WindowDump／dump-layout保护。02在真实原producer、原AppState、400ms parser持锁下：当前409651µs、后台408220µs、copy408723µs才成功。不是HTTP timeout，也不证明Windows用户纯闲置现场同因。最终31定向使用同一入口／窗口原对象，三者分别18／20／33µs整份非阻塞拒绝，释放后原pane可再读；没有空白JSON成功。

原成功normal／compact、copy、Unicode／组合字符、样式与OSC 8字节对照保持。非法百万sizes在扫描／分配前拒绝，9MiB标题失败保留上次copy endpoint。live parser繁忙不替换copy parser、推进authority或refresh version；自动push等待后再生成，不清掉唯一dirty信号。

等待器只处理纯画面：原reply／CONTROL／format owner与3s首次期限，8客户端×既有64 pending，原32MiB池计费；同客户端ring FIFO＋在途guard、跨客户端round-robin、每turn最多1项。迟到／关闭／删除／换原生Session或pane对象不能重绑。新到followers也先排队，防止抢在busy head之前成功；64请求和超出64整条拒绝、关闭在途后followers恢复、其他客户端不被占住均有回归。

14 CONTROL原131072B正文在仅剩16384B池时仍发生131072B最大单次分配；16改为先付费，source保留直到write／batch退休。20原CONTROL等待timeout／EOF没有完整error body；31两者明确区分，资源失败及首因终态亦保持。原Targeted wrapper没被排序peek看穿的18 RED已修复，捕获不跑到后面的input之前。

09固定Rust1.95同步分配探针：Mutex首次64B、Condvar首次notify48B，第二次均0；08满池错误路径因此失败。同步descriptor先计费、发布前初始化，31满池终态探针最大单次分配0、timeout首因不被resource覆盖。不是OS RSS归零或Windows成本已验。

## 驱动与夹具失败

03缺Instant import、05括号错误均编译拒绝；12生成脚本转义错误，shell又继续用了旧patch，编译未通过，不计绿色；后续依赖步骤使用set-e。24部分猜测filter命中0，被125拒绝；31改用实际名称。23首次full Rust多出一项新inflight测试失败：夹具假定registry已有round-robin cursor回到0，实际不是；先单独派发原head再加入followers／另一客户端，27复验通过。原始失败仍保留，最终suite另列。

30真实探针误用普通Go `Screen`去接分屏布局，被原Session/pane单leaf校验拒绝；34改为认证后直接观察真实compact-v1完整记录（不改产品validator），v2客户端仍用正式Go路径。中间runtime不作为最终交付证据；最终冻结runtime须另验。

## 验证结果与边界

31最终定向56项通过：fast7、state11、legacy-layout11、preview7、typed11、mouse-up2、release4、copy3，无0测试。它们包括受控慢锁和真实VT语义；不等于Windows屏幕反馈。

32/33完整Rust4991通过／95失败／1忽略；逐名与上一节95相同，无新增／移除，不是全量绿色。74历史／当前Go与新旧runtime三轮9项、75显式OpenTerminal profile78项通过。76/77 Windows Main／child测试仅编译no-run，不计Windows执行。

62 fresh对照326生产成员／217 owned模块同源；最终runtime没有fault hook或clipboard spy。Windows pin只更新显式profile，普通default不变。

| artifact | 大小 B | SHA256 |
| --- | ---: | --- |
| 本地无fault psmux | 7641136 | `68bda95cdb0c30acc32a721693b77b04a238724c6af437727f20c54bfbb3910b` |
| Windows psmux.exe | 10829824 | `0318135b03ae44871cba91bc79c7baa46802169c6d6b2d9ed2831237639ecc80` |
| conpty.dll（未变） | 119608 | `e971856f89748dc3b458125e9afdd79b5e9574a7c937676116d3cbbd3b71f492` |
| OpenConsole.exe（未变） | 1089336 | `b17e48b07ef153b420f0a6e178bacd31fb4c3390e21ae746586213fc0719a775` |

73最终真实无fault矩阵25个top-level三遍156含subtest通过；38新增混合探针race三遍亦通过。120×32外窗口、分屏两pane、有限producer最多30000行／每行199B，先从真实rows_v2确认后台stdout再开始计时；不是宣称全部已输出或测得固定输出速率。普通三轮max输入398–441µs、完整state17484–31814µs、控制11921–13585µs；race分别1488–1517／15787–20263／13142–13312µs。每轮20样本，不冒称分位数或Windows实体显示。普通defer／restore各2–9次、push busy14–21；race各1–2／26–27，queue high均1，无expired/refused增长。累计120次原输入／state／控制，实际最终compact push含计数20、checkpoint同原Scope，未重送；未将观察到busy等同于故障或重连。

70 Go普通／race各2939通过／239 opt-in或环境skip／0失败；新增显式后端探针在普通suite保持skip，由73／38真实执行。vet、mod verify、500行、339 catalog generated check及12 prepare tests均通过。Windows只编译与上述Unix测试分开。

80–82所有owned构建及功能工作终态后，原五轮23项资源／慢客户端门禁通过，8／16MiB帽不变：正常10000输入p99 253–377µs／max279–764µs；kernel TCP慢消费者5000输入p99 251–360µs／max416–685µs。五会话120×32 backend RSS增量3039232–3088384B<8MiB；密集500×200增量13873152–14225408B<16MiB；关闭全部View、shell仍活时Go quote五轮均0，OS RSS增量13664256–14020608B，未归零。与上一节同窗口／样式／输入／慢消费者条件，无门槛回归；保留原p50/p95/p99/max、wire／heap／goroutine／quote原始结构数据，不把quote等同RSS或输入递送等同Agent回显。

83/84/86 原191×69真实ASD form／Tea输出、普通与100ms慢sink各五轮／每轮1000输入，11项通过、10份结构样本。正常本地p99 4727–5287µs／max 16284–21637µs；慢sink分别4633–4931／16304–22209µs。保留p50／p95和write次数／字节；它是实际本地写出链路，不是Windows物理显示。

本轮56项定向、25个真实PTY top-level三轮、普通／race、兼容、profile、资源及host适用门禁均通过；完整Rust仍有95项继承失败，不隐去。87–89原release源fresh命中，摘要与冻结artifact相同。Windows完整便携包升级回退、真实键盘／鼠标／剪贴板／IME／Agent、慢宿主和8小时原shell闲置未执行。其他Main tree／bindings、长期options/env/native overlay／snapshot与全局console路径尚未全闭合；不宣称v2已默认启用或用户freeze已解决。

## 下一项仍可本地解决的缺口

固定prepared源码`server/mod.rs:3808/8135`的metadata rebuild仍调用`util.rs:490 list_tree_json`，递归克隆所有pane title／window name并serde成String；`server/helpers.rs:83 serialize_bindings_json`逐binding造key／action／table临时String。它们在fast-layout本体作用域之外，不能由本轮有限格子／节点和输出quote自动签收。`ListTree`辅助入口还单独调用同一producer。下一片应先用公开大title／长action和受控剩余额度建立RED，再以保留原schema／完整拒绝／owner寿命的有限producer接入这些入口，而不是直接调大池或默认启用。这里只记录源码观察，尚无该缺口新的运行根因结论。

## 本地交付与证据

产品提交`97f32c942caf24bcf0d1cfabd5cce1f60c4054aa`。92普通／acceptance各四Windows Go EXE均来自该干净提交，vcs.modified=false；93将它们与三runtime、326成员确定性source ZIP／manifest／MIT组成14份本地材料，逐项大小／SHA256及source内容验证，目录`build/transport-v2-fast-view-97f32c94-20261212`。普通与acceptance角色不混搭，不是发布包或Windows原生升级／回退证明；未替换用户安装。

[可复跑证据](2026-12-12-terminal-fast-view-evidence/README.md)归档246份gzip（约1.25MB）；[index](2026-12-12-terminal-fast-view-evidence/index.json)记录原文及压缩两层大小／SHA256，全部复核。69对16个精确私有image只读审计零匹配，不是完整shell树审计。固定源码、测试binary指纹、失败夹具、阶段结果和驱动均保留；不收集用户终端正文。
