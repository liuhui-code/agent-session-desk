# 辅助预览预算与 Main parser 争用（2026-12-12）

从`b583412b`接续，决策见[ADR-0097 §6.26](../../adr/0097-bounded-terminal-transport-and-independent-health.md)。本轮继续实际修复；Windows离线，不改用户会话／安装，不推送发布，普通无标签默认仍未切。

## 确定的原路径与 RED

固定release archive `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`、MIT upstream `20aa1d7254ee93f64dafa059ef89341d9767470a`及lock `858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e`保持。`server/mod.rs::CtrlReq::WindowDump`原PreviewState分支的AsyncFormatGuard不等于格式／输出预算；抽取原函数后，`02`公开`#{p1048576:x}`最大单次分配2097444B，确定RED。`03/04`接入预算后256B，原schema回归通过。

另一路是原`layout.rs::dump_layout_inner`的parser Mutex::lock。`05/06`通过实际原窗口layout producer与私有fixture将目标parser持有400ms，Main等407113µs；它是实际同步锁等待，未调用Windows API，也不声称复现用户实机。`07/08`在WindowDump专用scope try_lock后33µs返回不可用，锁释放后同一pane恢复；这与仅用替身模拟Main行为不同。

## 变更及不变边界

`preview_budget`复用原格式Scope和frame_json。literal选项优先级、空值默认、target window样式、floating focus与原LayoutJson schema不变；超预算装饰整对空样式，literal不可表达则完整拒绝。SharedText保留实际输出容量及Arc header至原socket写出／丢弃；Main不再用大String传递整屏。两种window-dump都采用此输出合同；不存在／无效preview仍`{}`，额度失败为固定`ASD-VIEW-ERROR resource-limit`，没有部分JSON或正文日志。

`preview_capture`仅包住Main WindowDump原捕获。scope内原builder两次parser获取改try_lock，busy或poison锁存为整份不可用；嵌套或后续成功不能覆盖错误，不发布原空leaf fallback。其他无scope的旧layout API保持原行为。没有改输入键位、原pane-writer、Session/Run/deletion授权、复制、进程生存期或管理焦点。

`08`七项新增回归、原preview state与13项内部格式回归通过：大padding、literal优先级及隐藏环境、超长literal复制前拒绝、SharedText最后writer引用前不退款、9MiB输出／满池整记录拒绝与恢复、400ms parser忙拒绝／恢复、嵌套错误不清除。临时字段先drop再退Scope，输出quote独立保持；未抬高8MiB／32MiB或格式预算。

## 必须保留的缺口

原typed LayoutJson构建的Vec／cell／title分配、长CPU扫描及其余legacy多pane锁还没有被这次输出租约覆盖，不能把部分producer保护写成完整layout预算。tree/bindings缓存、长期options/env及其他Main原生调用继续推进。内部`format_context_local::search`仍在Main做Regex编译、行String及全格扫描，尚未接入已有`format_task_search`的pattern／workspace／cell预算，亦不由本节装饰Scope自动签收。

Main的`window_ops::update_mouse_proto_owner`仍可经console_mode_is_libuv_raw／foreground归属查询进入native；`platform.rs::query_console_input_mode`持`portable_pty::console_state_lock`做FreeConsole/AttachConsole/CONIN$/GetConsoleMode和恢复。该process-global RwLock也保护其他native输入与ConPTY spawn，因此只移到线程不能签收其他pane实际输入公平。此为固定源码确认，未测得Windows真实锁等待／API时间，不能由Unix stub替代或引入未证明的通道重发。

Windows整包升级回退、真实普通shell／Agent键鼠／IME／剪贴板／切会话、宿主右侧滚动条／慢宿主、8小时原shell闲置仍单列未验；本轮原控件锁／序列化证据不替代它们。

## 最终源与回归（本地）

`62`重新准备后，312生产成员／203 owned模块的每个SHA与实际编译源一致；固定lock未变。`17/19`完整Rust4939通过／95失败／1忽略，与上一轮最终源逐名相同95失败，没有新增或移除；不能称完整Rust通过。`76/77`Windows Main与portable-pty测试no-run通过，只是编译。

`23/24/67`最终Unix7542640B，SHA256 `00412e05c22950826f2cb241fa3d3a45cbe5ddc768f6b68e2a86db4efaec4881`；Windows10694656B，`57bdc3e202f0f113fbed5c8d7bbb2239732c01493a508c39ef8aede729b48b01`。ConPTY119608B／`e971856f89748dc3b458125e9afdd79b5e9574a7c937676116d3cbbd3b71f492`、OpenConsole1089336B／`b17e48b07ef153b420f0a6e178bacd31fb4c3390e21ae746586213fc0719a775`保持。`87–89`准确源再次Cargo fresh=true，摘要与冻存一致；只更新显式profile pin。

### 夹具失败与输入边界

`18-initial-73`首轮141通过／3失败，失败全在新增预览测试的Unicode种子，尚未进入WindowDump。`10`及补充`11/12`对照上一轮固定runtime与本轮最终runtime：在同一LANG=C、/bin/sh私有PTY夹具中，字面Unicode经`send-keys -l`或逐字节`-H`都未观察到公开输出标记；ASCII八进制printf在两者均产生准确Unicode。它确定不是本轮预览新增回归；没有记录原始终端内容，也没有据此推断Windows或v2 SubmitText的Unicode行为。夹具改用ASCII命令生成真实Unicode，继续在实际结构化rows断言`PREVIEW_界🙂`，没有放松预览检查。该旧shell／旧CLI输入边界仍需单独归因。一次诊断脚本未带固定Go PATH而在子进程启动前失败，后续均显式使用固定toolchain；不当产品RED。

`73-native-final`21项top-level各三轮，含子项144通过／0失败／0跳过；实际辅助协议超预算样式退回、正常样式恢复、Unicode rows、missing window和原v2 checkpoint／SubmitText均通过，原Session／Run／shell PID保持。`74`新旧runtime／历史与当前Go客户端9通过；`75`显式profile backend78通过，含普通OpenTerminal、wheel/copy/pointer和匹配三文件runtime。它们与Windows现场分开。

Go unit／race各2939通过、235跳过、0失败；显式native探针未启用的跳过不计作通过。vet、mod verify、500行检查、339 catalog及12个prepare测试通过。完整Rust的95个既有失败保持原记录；本轮没有降低门槛。

## 同条件资源与公平性

最终无fault runtime、无其他本轮build/test并行，沿用上一轮同一探针、5轮、120×32普通／500×200密集画面、同样样式密度与私有慢TCP消费者。`80–82`23项通过：正常10000次实际native输入，按轮p99 293–405µs、max342–16907µs；慢消费者5000次，p99 256–380µs、max366–593µs。上一轮正常p99 312–1584µs、max432–7586µs；本轮最大尾延迟更高，不能只报较好的p99或归因为本次代码，也没有以重跑消掉该值。

五普通pane启动RSSΔ3215360–3391488B，低于原8MiB；密集500×200 Δ13926400–14753792B，低于原16MiB。关闭全部view后五轮Go quote均0；OS RSSΔ仍13709312–14557184B，不能写为归零或已证明无内存保留。原shell仍存活，未将退出view当作结束Run。上述是本机私有PTY／进程内与socket阶段，不是Windows实体输入到屏幕的延迟。

`83/86`191×69、每组5轮×1000输入、普通与100ms慢sink共11项通过／10条样本；实际ASD表单／Tea写出探针p99普通4964–5211µs、慢sink4703–5211µs，max普通16670–20056µs、慢sink16389–18515µs。每轮1000输入保序、最终画面有效；不代表外层ConPTY或Windows Terminal实体显示。`69`6个精确私有runtime／test image路径零匹配，仅read-only comm审计，不是完整子shell树审计。

复跑依赖固定Go1.27.4、Rust1.95、上列release／upstream archive和lock；证据内`phase.py`／`source_equality.py`重建生产及恢复测试源，`run_tests.py`／`compare_rust.py`复验逐名基线，`run_native_first.py`／`run_compat.py`／`run_resources.py`／`run_host.py`保留本轮命令。脚本中的临时目录与toolchain路径需按本机材料替换，不能把归档脚本里原目录不存在当产品失败。探针仅使用隔离临时HOME、registry及公开fixture，不操作日常会话。

## 本地交付

产品提交`c626f7a7425c62ac8088b7372c512316116995ac`。干净HEAD构建ordinary／transportv2runtime各四个Windows程序，八份buildinfo均精确revision、`vcs.modified=false`。`build/transport-v2-preview-budget-c626f7a7-20261212`含三文件runtime、312源成员确定性ZIP／manifest、MIT及八个Go程序，共14份材料；逐项大小／SHA在`93`。仅本地材料，不是正式portable或已执行Windows升级／回退。ordinary默认仍false，不能把验收profile的runtime复制到普通安装当升级方案。

[118份可复跑证据与索引](2026-12-12-terminal-preview-budget-evidence/README.md)均已验证原文／gzip字节和SHA两层。未推送、发布、连接Windows或替换用户安装。§6.26完成部分producer预算和parser忙拒绝；typed layout、内部搜索及其余原生／长期状态缺口继续保留，v2默认可用目标尚未完成。
