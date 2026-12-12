# tree／bindings 与 prefix 元数据的预算及完整记录

从`008cecc4`接续，[ADR-0097 §6.31](../../adr/0097-bounded-terminal-transport-and-independent-health.md)。隔离Unix PTY／公开合成数据／固定源码，不连接Windows、不操作用户日常会话或安装，不推送发布。普通无标签默认仍false。

固定release archive SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`、MIT upstream `20aa1d7254ee93f64dafa059ef89341d9767470a`、lock `858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e`不变。按原ADR原理独立适配，保留psmux原命令与键名formatter，不复制iTerm2源码。

## 已确认断点与修改

旧Main metadata rebuild及独立ListTree仍先克隆所有pane title／window name，bindings先format_action／join再拼JSON，均在fast-layout预算之外。01/02实跑原producer／AppState：9MiB公开title最大单次分配18874492B且返回成功；仅剩16384B池，131072B title／action最大分配262268／262226B。不是Windows现场闲置／timeout根因的证明。

03/04同入口GREEN：上述三个拒绝路径最大单次分配均0。原大源字段已在fixture／native AppState中存在，0不代表其长期源内存或OS RSS为0。Tree只借字段直接输出原JSON schema，有限拓扑预检和工作预算在序列化前完成，不再生成复制图。binding保留原formatter，调用前付临时容量，直到序列化完成才释放；后项失败退掉整份部分输出，不能成功返回缺项数组。Main所有相应缓存及ListTree回复独立持容量额度；资源失败不退出Main。

Tree保留原顺序／display index／active／pane id、浮动标题override／fallback；bindings保留原21项Action样例、全部原生键名和修饰／引号／chain语义，131072B合法长命令仍可表达。标准JSON对BS／FF可用\b／\f等义短转义，测试比较完整解码值；未声称原字节形式完全相同。title／table／command不执行格式求值或shell动作，不记录内容。

09/10又确认真实Main编码缺陷：同一个旧固定runtime，合法引号prefix令完整dump-state在9530/16009字节处JSON失败；11唯一改回C-b的同条件fixture正常完成20输入／state／tree／控制。最终prefix／prefix2沿原native formatter变为各自完整JSON字符串，envelope直接嵌入已编码字段；None为空字符串。它是编码修复，键位／焦点／物理输入路由不改。

## 过程与定向验收

已有旧目录`asd-v2-metadata-20261212`使首次mkdir拒绝，set-e在编辑前终止；改用全新tree-bindings目录，未复用或覆盖旧工作。初版新patch局部变量同名会覆盖metadata-observation的manifest摘要字段（source_files仍准确），GREEN前更名并以63对新旧两个patch字段分别复核。06一个测试误设原window id为7，实际为0；深树拒绝本身通过，改为保留真实原id，无产品迎合。原始失败保留。

08已有14项metadata＋56项相邻capture/copy通过；加入prefix后13最终71项通过（metadata15、fast7、state11、legacy11、preview7、typed11、mouse-up2、release4、copy3）。覆盖受控池、正常／失败容量寿命、late失败完整退费、空chain元素预算、深树、浮动id／标题、唯一native popup转移、超时／EOF及Main真实使用的稳定优先级。没有0测试filter计绿色。

首份07中间完整Rust5005pass／95fail／1ignore，与上一节95逐名相同；仍缺prefix修复，不作为最终runtime。12含prefix的中间完整Rust5006pass／95原fail／1ignore；其真实26项三轮159含subtest、兼容9／profile78、Windows Main／child no-run编译通过，仍缺随后确认的failed-cache NC修复，全部prefix-*单列，不当最终产物。

15/16生产链接的原NC策略在dirty已清、仍有旧frame／version时对failed metadata回答NC，RED。18/19具名Cache统一刷新／绘制／NC的完整可用性：五个JSON字段不能未初始化／failed，literal style可合法为空。17 metadata＋56相邻最终73项通过；恢复后允许完整重建，不将旧缓存说成无变化。此处是代码条件回归，不宣称Windows用户现场同因。

首轮Go unit仅一项旧compact observer失败：两份正确连接日志以view→probe顺序异步完成，测试却把完成顺序当dial顺序；race／其他检查通过不掩盖该次失败。只改测试为记录call id并验证每条原协议，显式反序及两个真实构造路径race各100次（共300）通过。没有放宽单连接命令序列或改产品来迎合。18/32/33最终完整Rust5008pass／95fail／1ignore，逐名与上一节95相同，无新增／移除；不是全量绿色。最终73定向与该完整suite源一致。62 final/fresh逐项同源：328生产成员／219 owned模块／1738恢复测试；63分别核验metadata-observation和tree metadata两个独立patch摘要。冻结release无fault hook／clipboard spy；普通default未启用。

| artifact | 大小 B | SHA256 |
| --- | ---: | --- |
| 本地无fault psmux | 7678032 | `858ebae1bd70da1f4d653e2c96ff38096c72d7a7765cf94643eaaef677bc6ee5` |
| Windows psmux.exe | 10833408 | `01ade282a672892af884eeff26fe497d91b6c9b70b5e0eb8d02ba982b5e3c202` |
| conpty.dll（未变） | 119608 | `e971856f89748dc3b458125e9afdd79b5e9574a7c937676116d3cbbd3b71f492` |
| OpenConsole.exe（未变） | 1089336 | `b17e48b07ef153b420f0a6e178bacd31fb4c3390e21ae746586213fc0719a775` |

74最终历史／当前Go与新旧runtime三轮9通过，75显式普通OpenTerminal profile78通过；76/77 Windows Main／child测试仅编译no-run。73最终无fault PTY矩阵26个top-level三遍159含subtest通过；38新增metadata探针race三遍亦通过。120×32外窗口／分屏两pane，1119B公开literal binding、有限后台producer最多10000行／每行199B；先从实际rows_v2确认stdout。每轮20个计时样本外另有setup／readiness校验，不宣称producer已全部输出或测得固定输出速率。

普通三轮max输入411–575µs、完整state＋辅助tree往返17068–18644µs、独立控制12867–17084µs；race分别1423–1450／5221–15645／12706–12776µs。计时包括实际本地请求与解码，不是单纯Main函数微基准，更不是Windows物理显示或Agent回显。累计120次原输入／state／tree／控制，原shell计数20和checkpoint Scope保持，无重送。原source属性、长命令／引号及quoted prefix完整出现在解码字段；正文不记录。

70最终Go普通／race各2940pass／240 opt-in或环境skip／0fail；新probe的默认skip由73／38显式真实执行补证。vet、mod verify、500行、339 catalog generated check和12 prepare tests均通过。此前prefix-*含observer失败的完整run单列，不把其余通过覆盖失败。80–82在其他owned构建／功能工作终态后单独执行原五轮，23项通过；预算及8／16MiB帽不变。正常10000输入p99 241–298µs／max265–581µs，kernel TCP慢消费者5000输入p99 263–514µs／max425–741µs。五会话120×32 backend RSS增量3088384–3162112B<8MiB；密集500×200增量14028800–14213120B<16MiB；全部View关闭、shell仍活时Go quote五轮均0，OS RSS增量13799424–13987840B，未归零。与上一节同窗口／样式／输入／慢消费者条件，无原门槛回归；quote不是RSS或多进程总体上限，保留原分位数、heap／goroutine／wire数据。

83/84/86 原191×69实际ASD form／Tea、正常／100ms慢sink各五轮／每轮1000输入，11项通过／10份结构样本。正常p99 4743–5049µs／max 16244–18005µs，慢sink分别4682–5224／16841–21971µs；是本地写出链路，不是Windows实体显示。87–89从准确源release fresh命中且摘要与冻结artifact相同。

## 剩余边界

资源全局32MiB、graph／输出8MiB、视图线上完整记录2MiB不变，没有截断JSON／标题／命令或重发输入。原AppState长期options/env/native overlay／snapshot、console路径还需独立闭合；借用原字段不表示已将源状态纳入传输池。Window／Session／Run身份、复制及终端输入既有保护不改。

Windows完整便携包升级回退、实体shell／Agent、键鼠／剪贴板／IME／慢宿主、8小时普通shell闲置未执行；不以交叉编译或Unix PTY代证，也不宣称用户freeze已修。适用门禁完整通过前不切普通默认。

## 本地交付与证据

产品提交`4f75e2908ef0751cb16c4509117ed3b54f749b75`。92 ordinary／acceptance各四Windows Go EXE均来自该干净提交，vcs.modified=false；93与三runtime、328成员确定性source ZIP／manifest／MIT组成14份本地材料，逐项大小／SHA256与ZIP内容复核，目录`build/transport-v2-tree-bindings-4f75e290-20261212`。不是portable发布包或Windows原生升级回退验收，不混搭两角色，不替换用户安装。

[证据说明](2026-12-12-terminal-tree-bindings-evidence/README.md)与[index](2026-12-12-terminal-tree-bindings-evidence/index.json)归档218份gzip约1.67MB，原文／压缩两层大小、SHA256及精确文件集合全部复核；包括失败、旧observer／policy、最终源码指纹及可复跑驱动。69只读审计12个精确私有image零匹配（含旧控制runtime），不冒称完整shell树审计。未推送发布。
