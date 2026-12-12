# ADR-0097：Native popup 文本生存期与 Main overlay 观察

本轮从 `c9b4839c`／产品 `4f75e290` 接续，保留 updater、删除、stream及输入修复。仅隔离公开fixture；不连接Windows、不操作用户安装或会话，不推送发布。普通默认selector继续关闭，显式验收profile不等于生产默认。

## 固定来源与范围

沿前轮相同MIT固定源：upstream `20aa1d7254ee93f64dafa059ef89341d9767470a`；release ZIP SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，Cargo.lock `858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e`。适配独立实现，不复制iTerm2源码。机制及上游对照沿[ADR-0097 §6.32](../../adr/0097-bounded-terminal-transport-and-independent-health.md)和[前轮](2026-12-12-terminal-tree-bindings.md)。

本轮产品源为 `native_popup.rs`、`native_overlay.rs`、`popup-storage.patch` 及已计费文本移交；新增回归 `popup_storage_tests.rs`、`popup_capture_tests.rs`、Go `popup_capture_backend_test.go`。preparer登记模块、patch及digest；原resource帽不提高。本文只记录结构量及公共fixture标识，不收集终端正文。

## RED 与修复

`02` 两个原路径RED：131072B transport文字转原Mode后仍活着，pool持有增量0；池剩16KiB时plain131072B仍替换原Mode。`04` 对应GREEN，`06` 九项生命周期合同通过。String现在与原leases一起移交；标题／descriptor和plain实际capacity另计费，替换失败保留原Mode。历史100条直接有界格式化，不先克隆command；原结果队列每轮最多消费两份、尾部FIFO不丢。该量子没有界定上游run-shell worker的完整产出／channel。

`08` 两个实际producer RED：原Main popup parser被持有400ms，取屏407877µs后成功；原menu key双引号生成坏JSON。`09` 初次GREEN编译因新增fixture少填ConfirmMode.input失败，未执行，保留日志；补齐fixture字段后 `10` 构建成功。

`11` 最终18项popup通过。原400ms popup锁下Main 42µs整份busy，floating对应23µs，释放后完整画面／cursor／title可用。131072B移交后实际持有131339B至Mode退休。覆盖文字／title／实际capacity、低pool、替换／移动／关闭、一次退出后缀、历史、FIFO；原Main wrapper覆盖menu全部字符类别、过期与sticky状态、Unicode、PTY cursor、静态行offset及尺寸／工作上限、失败零大分配、输出quote真实退休。busy路径不产生空白成功，资源失败不改原Mode。

`11` 的最后一个filter误写为不存在的`asd_typed_layout_`，驱动以125拒绝零测试；`12` 正确typed 11项及preview回归通过，最后一个search filter同样被125拒绝。`13` 依据源码实际函数名重跑两组search通过。零测试不计通过，原错误日志保留。

## Native 探针的反例与校准（不是产品修复）

`60`／`61` 草拟Go fixture没有显式`-t owned_shell`，CLI指向默认session，创建失败；删除非公开CLI spec的`-K`本身没有解决问题。`63` 显式target后启动成功，但把原模态`mode-refused`错误当作应当written；产品原`transport_input_rpc::prepare`边界没有更改。`64`／`65` 随后依赖瞬时capture-pane标记，失败；`66` 改从原v2 checkpoint核对最终shell计数，单遍通过。上述Go草稿源码没有全部冻结，仅日志用于说明fixture修订，不当作产品RED；最终回归源码随本地提交固定。

首次`73` 的原26项三遍159 pass，新popup三遍失败；`78` race三遍却通过。没有抹去失败、延长3s或加盲目sleep。进一步`79`结构诊断实际最终计数14／17／18；同一burst**去掉popup仍为18／17／18**；上一固定runtime去掉popup也失败（一个syntax分支，另为14／17），不能归于本轮新增overlay代码。直接OS PTY初版没固定窗口，9次20；修正为同120×32且持续排空输出后，零间隔三次为18／20／20，0.3ms及2ms各三次20。不经过ASD也出现计数差额，不能把PTY write成功解释为交互shell已执行；此证据没有确定具体termios／Readline syscall原因，也不是Windows结论。

独立实际v2 raw reader三轮，每轮20份123B公开载荷＋13B查询，2473B及SHA256逐字节完全相符；不记录输入正文。只关闭私有shell的line editor，同一无popup burst三轮全为20，原native写入max391–544µs。由此将最终popup**计数oracle**明确设置为私有line editing关闭；它验证Main模态拒绝／结束／原shell连续性，不冒称默认Readline快速typeahead验收。另加入独立`pty_burst_backend_test.go`保护raw字节顺序与原Scope，输入written与shell接受保持两种证据。未改用户shell配置、增加投递等待、自动重发、猜测readiness或绕过模态保护；默认编辑器压力差额仍单列。

## 最终门禁（本地执行与构建分开）

- Rust最终18新增＋76相邻定向共94有效pass；两个125零测试filter拒绝另列。完整 `5026 pass / 95 fail / 1 ignore`，与前轮95个失败逐名相同，无新增／移除；没有把完整套件称全绿。
- `93` 最终28个真实无fault PTY top-level三遍共165含subtest通过；`95` 最终popup及raw race三遍共6通过。popup私有shell明确关闭line editing；每轮20模态refused、20恢复written、20 capture／control及原shell计数20，scope不变。普通三轮max决策429–530µs、恢复write296–357µs、capture1071–1204µs、control13874–14076µs；race分别1397–1607／1358–1533／3474–4241／15552–17011µs。每类每轮20样本，这些为最大值区间，不称分位数。raw每轮20份＋查询2473B exact SHA256，Scope重验，普通／race各三遍。原双pane后台stdout／metadata／格式／CONTROL／旧copy paste等同集合复验。
- 新旧Go／runtime组合三遍9通过；显式`transportv2runtime`后台包78通过，含普通OpenTerminal实际路径、旧runtime回退及拒绝，不等于无标签默认启用。Windows Main与portable-pty子库单测都**仅no-run交叉构建**通过。
- `94` 最终Go普通／race各2940pass／242环境skip；vet、mod verify、500行、catalog339、prepare单测12通过。最初`70`普通／race各一个loopback bind被sandbox拒绝；原日志保留，获得隔离本机网络执行后`71`、`72`及最终`94`通过，没有删除测试或换fake。`71/72`源码仍是早期Go fixture，不代替最终`94`。
- 所有owned编译／功能任务终结后运行原五轮资源：23 pass，正常10000输入p99 361–426µs、max418–620µs；慢TCP5000输入p99 269–326µs、max341–862µs。5-normal 120×32增量RSS3182592–3280896B（原8MiB帽），dense500×200为13991936–14512128B（原16MiB帽）；关闭全部view的Go quotes五轮均0，但OS仍保留13688832–14217216B，不写成RSS归零。
- 与前轮同条件记录相比，正常p99此前241–298µs，本轮361–426µs；两轮都低于原帽，不据此宣称所有吞吐／时延都提升。受控parser锁407877→42µs才是本轮阻塞分支的直接对照。
- 原host检查11 pass、10样本，191×69；正常／100ms sink各5轮1000输入。具体分位数如下，属于ASD form／Tea output而非Windows实体显示。
  - sink 0ms：p99 5640–6585µs，max 20194–24933µs。
  - sink 100ms：p99 5404–7249µs，max 21150–57973µs。
- 原MIT/lock不改；332 production source members、223 owned modules，restored测试树1742 source members。重新prepare两种生产树逐文件一致；6个RED／GREEN阶段的保存patch在前轮fixed源上重放，全部Rust源码逐字节一致。13个确切私有runtime／test image路径的只读审计0匹配；不是全部shell／子进程审计。

最终native psmux 7673952B，SHA256 `4aacfd62352d084df6f4a8c94ce928fb594a20e19ee904de493ff69b87035011`；Windows psmux.exe 10830336B，SHA256 `0a09ebcbaaba0f19b164208b20e33afc09812dc997575d4d64b47a97673b5c0d`。fresh rebuild cache产物分别同摘要；仅推进显式profile pin。ConPTY DLL119608B／SHA `e971856f89748dc3b458125e9afdd79b5e9574a7c937676116d3cbbd3b71f492`，OpenConsole1089336B／SHA `b17e48b07ef153b420f0a6e178bacd31fb4c3390e21ae746586213fc0719a775`沿原固定包。

产品提交 `164e344240c1e98d424673785b57b88cbfc24f07` 的干净工作树实际构建ordinary／acceptance各4个Windows程序，8份buildinfo全部为该revision且vcs.modified=false。`build/transport-v2-popup-storage-164e3442-20261212`的8 EXE、固定runtime3文件、332-member源码ZIP／manifest及MIT许可合计14项逐文件大小／SHA256通过；详见归档`92/93/98`。这只是本地材料，ordinary仍是旧accepted runtime contract，不将它与候选runtime任意拼成可安装portable；未做Windows安装／升级／回退验收。后续仅证据文档提交不冒充该binary的源revision。

## 未完成边界

Windows没有执行：整包安装／升级／回退、Windows Terminal与Agent物理交互、慢宿主、8小时普通shell闲置恢复均待验，不能声称现场freeze已关闭。原VT canonical历史遵循原ADR源状态边界，不冒称transport复制；长期options/env、run-shell生产端、native popup创建／console等Main调用仍须逐项核对。上述本地缺口未闭合且§9实体门禁未通过前，不切普通默认。

## 本地交付与复跑证据

产品提交见上；原始日志、6阶段可重放源码差异、最终fixture角色及脚本在[证据目录](2026-12-12-terminal-popup-storage-evidence/README.md)。索引同时给raw／gzip大小与SHA256，严格核对文件集；构建材料保留在本地build目录，不上传或部署。原默认line editor压力反例、无Windows实体条件及尚未闭合的producer按上节保持，不把局部GREEN写成整个v2完成。
