# 内部格式 helper 的共享调度与缓存预算（2026-12-12）

从干净本地`71b55ea5`继续ADR-0097 §6.23。上一轮默认列表是实际进展，本轮继续内部status/tab的资源生产；Windows离线，不连接或修改用户安装／会话，不推送发布。普通默认尚未切换，目标未完成。

## 固定原路径与 RED

固定生产源`src/format.rs::run_shell_command`在AsyncFormatGuard内用Mutex::lock读cache、为每个过期命令std::thread::spawn并Command::output，无stdout／cache／完成channel帽；一条慢命令虽不挡Main，也不能由此签收所有生产预算。`04`原解释器／原Mutex占锁500ms，Main读505710µs；`10`try-lock后13µs。该夹具证明一个同步锁等待路径，不冒称已经复现Windows用户的实际争用来源。

`12`三个公开60KB echo键产生cache capacity180045B，超过本轮128KiB合同；`19`同条件保留120030B，只接纳两项。`23`新限额首次仍令64个过期键永久拒绝新命令，TTL回收后`28`实际printf及容量检查通过。`34`总池满后禁用cache仍分配80B owner，`39`改为先准入Option owner后为0B。这些失败及修正均保留。

`27`上一轮正常无fault runtime的真实status/tab渲染启动3个700ms helper（started=3/finished=0）；不是故障钩子。`35`初步无fault候选三轮只启动2项，其间200行后台输出下，前台checkpoint2273–3291µs、input774–947µs、一次性前台#()格式23185–24635µs，全部在两项压力结束前完成；第三项容量释放后恰好执行一次，原scope／shell保持。正式release产物的复验与这些中间debug证据分开，不生成三样本分位数。

## 实现与语义

`format_background.rs`复用原4 worker／总gate，后台仅在总占用<2时准入；每App最多2 pending，给前台留2位置，不新增线程。job／结果768KiB lease和permit保持到实际Main消费，原结果channel改容量2，Main每tick最多2项。helper复用已有owned PGID／Win32 Job、null stdin/stderr和完整64KiB stdout／字符串帽；3s绝对期限，不截断，不杀pane或shell。普通非0退出沿旧合同为空；超限／期限／取消的新结果不覆写旧值，原native未返回不能提前退款或起替身。

所有生产cache写入统一pre-copy／try-lock，512KiB生命周期quote保留到map及真实任务退休；项数64／table128、key+value capacity总128KiB、单key/value64KiB。额度不足禁用且无heap owner；过期无pending的其他键回收，保留当前旧值。完整status表达式／最终多字段字符串、长期options/env另待计费，不能由这512KiB签收。

内部来源是原AppState owner／Session及原compact active window／pane、weak version／writer epoch／cached PID／dead，或严格无window的原session-only上下文；不建伪CONTROL。更新前复验，Run替换／退出／active上下文变化撤权；取消不提前退额度。一次性新结果取消同key原ticket，晚回复不改新value／at／running。缓存保持原同命令TTL共享语义，只是装饰值，不能当Agent任务状态。

普通CONTROL／legacy一次性求值仍返回实际输出、使用原有界前台格式路径；无来源内部同步#()和原生变量入口仍待处理。没有改快捷键、输入、复制或Agent授权语义。

## 测试适配与源码关系

`15`初次patch误匹配run_shell同型tuple字段，编译13项类型错误；`16–18`改为精确format_job字段，run_shell CLI保持原合同。保留失败，不把它当Windows问题。原MIT测试仅两处channel构造及一处drain改为真实typed队列／生产drain，计数保留；没有删断言或放宽时间门槛。准备器记录新增patch SHA和准确两个变更文件。

`46`封版8个新增定向及原shell-cache7／render-path9通过。覆盖：占锁、键容量、过期回收、池满零分配、晚结果与新值时间不变、换Run拒绝后同命令恢复、未消费Reply持续占后台额度且两个真实前台格式job通过、真实超限和3s超时不交付PUBLIC_PARTIAL。后两项用原Unix process实现，失败原因静态字段在cfg(test)访问，不记录输出正文，不是Windows API执行。手动驱动的Main query／complete单测与`35`真实AUTH／PTY证据分开。

## 完整套件新增失败的处理

`50/59`首次完整Rust为4913／101／1，比上轮4911／95／1多6失败；全部新增的8项后台回归通过。6项是owned full-pool／退休测试：原来假定进程全局池为0，直接take32MiB或最终断言0。本轮格式cache测试会更早初始化原有四worker，其永久stacks／scheduler quote为**2637824B**，与新日志剩余值完全相同；真实server此前已在启动时初始化，不能把这部分当cache泄漏，也不能让永久保留代替被测64KiB。

`52–55`用真实已初始化worker、等待实际gate退休的fixture，冷启动单独逐项确定复现全部6失败；没有重复碰运气。修复只改变test基线：填满剩余额度后仍**断言global.used==原32MiB LIMIT**再验证拒绝，释放回原基线；opaque native调用未返回前改为至少baseline+64KiB，真实返回后严格等于baseline。没有重置计数、扩大LIMIT或忽略失败。quiescence只在cfg(test)执行，最多5s且检查实际in-flight permit，不影响产品调度。`60`六项以及8个后台／7+9原语义均通过；`66/68`完整复验为4919通过／95失败／1忽略，95项名称与上一轮完全相同，无新增或消失。初次101、六项固定warm RED与修正后证据都保留。

## 完整门禁与交付

`73`最终无fault release：18个top-level各3轮，含subtest共135通过／0 fail／skip。`74`新旧Go×当前／Alpha5 runtime9通过。`75`显式profile backend78通过，含准确三文件、普通OpenTerminal、wheel／copy／pointer的私有Unix PTY；不当Windows实机。`79`普通profile仍拒绝新候选，旧bundle在新显式pin下预期失败；不是实际安装／回退。

`70`普通Go／race各2939通过／231跳过／0失败（新增native opt-in未设env时跳过），vet／mod verify／源500行／catalog339结构／12准备器通过；源500及catalog在fixture修正后再核对，不改case设计／执行状态。`63/64`最终Unix／Windows release，`76/77`Main及portable-pty lib Windows no-run交叉构建通过，Windows未运行。

`78/90`核对303生产成员／1713恢复测试成员／194 owned模块及固定lock SHA `858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e`。fixed MIT upstream20aa1d7254ee93f64dafa059ef89341d9767470a、发布源536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767保持。`62`fresh源与sealed逐项等价，仅采用上述owned test fixture／cfg(test) visibility修正；无source／input记录换库。初期debug35和初次51的Windows产物均非封版。

`67/72`最终Unix7464704B／SHA256 `dbf35e8a7172b6e29737373f57462cd9b3d78cb497defe6ca713f03521235af2`，Windows10607616B／`bb1efde56313a4d827384de6002a5e6f5bfbf352afcabdeca977858e771e7a80`；对准确源再次Cargo为fresh=true且摘要与冻存一致。ConPTY119608B／`e971856f89748dc3b458125e9afdd79b5e9574a7c937676116d3cbbd3b71f492`、OpenConsole1089336B／`b17e48b07ef153b420f0a6e178bacd31fb4c3390e21ae746586213fc0719a775`不变。只更新显式profile pin，普通默认保持关闭。`80–82`在其他本轮owned构建／测试全部终态后，原3项／五轮／20场景含top-level共23通过／0 fail／skip。10000普通输入各轮p99为342–399µs、max415–1297µs；5000停读TCP输入p99为293–359µs、max376–529µs。5个120×32 view的backend RSS增量3182592–3325952B（原8MiB内），一个dense500×200为14077952–14360576B（原16MiB内）；全部view关闭后Go quote五轮均0，OS RSS仍较零view多13815808–14143488B，不标0或完整回收。32MiB显式池不是多进程RSS／helper进程总帽，cache512KiB预留也不是分配同量物理页。

`83/86`原正常／100ms慢sink五轮，共11通过／10样本，无fail／skip；是受控Go renderer及本地form，不是Windows Terminal最右侧滚动条或实际paint。`69`精确私有image只读检查无剩余匹配，不含argv／env／信号，也不是完整shell树审计。本地实现／ADR／证据提交为`a19ace2cdf1bedf2b89dfc85aacba5d9beba28d7`。在该干净提交交叉构建ordinary／transportv2runtime各四个Windows Go程序（asd／asd-launch／asd-fixture／asd-pet）；八份buildinfo均为准确revision、vcs.modified=false。`build/transport-v2-background-format-a19ace2c-20261212`保存八程序、三文件runtime、303成员确定性source ZIP／manifest及MIT LICENSE共14份，逐项大小／SHA在`92/93`。ordinary与candidate的runtime合同不同，这些是配套复验材料，不能当普通默认便携包或Windows安装／回退验收。不推送发布，不替用户启动或更新安装。

剩余本地项是完整内部status求值／最终投影预算、其他无来源同步格式、mouse原生归属与console查询、DumpState自动命名、mixed legacy多pane捕获及长期option/env。Windows整包升级回退、真实shell／Agent交互／IME／剪贴板／会话切换、慢宿主和8小时原shell闲置未执行，不能被本地fixture或交叉构建替代。

最终release三回合对应取屏／输入／前台格式µs范围：`{"checkpoint_us": [815, 979], "input_us": [403, 454], "foreground_format_us": [23492, 25032]}`，均在700ms后台压力结束前完成。仅三样本范围，不当Windows实体反馈或所有卡顿已解决。

[完整可复跑证据索引](2026-12-12-terminal-background-format-budget-evidence/README.md)保存源码对应、所有RED与两层摘要。

下一处已核对入口：固定`src/window_ops.rs::console_mode_is_libuv_raw`调用`src/platform.rs:1723 query_console_input_mode`，后者持`portable_pty::console_state_lock`、执行FreeConsole／AttachConsole及CONIN$读取／恢复；`foreground_is_shell/foreground_leaf_pid`也仍可由Main调用。这个process-global console状态与native输入共享，不能仅搬线程便宣称其他pane实际输入不再受其影响。下一轮须沿真实native管线和原身份／release保护继续，不能凭Unix stub或忽略失败推进默认。
