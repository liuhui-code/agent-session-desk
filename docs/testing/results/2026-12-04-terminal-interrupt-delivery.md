# v2原中断路由与单次ETX的有序执行

2026-12-04，基线`9d7fc71`，继续[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)全部A～D；本轮为第4.12节。Windows离线，不连接、不操作用户会话／安装／剪贴板，不推送发布。正常v2入口及base能力保持关闭，不改变默认runtime。

## 源码缺口与修复

固定psmux的single C-c和`input_operation::Keys`先在Main执行`send_ctrl_c_event`，再将ETX排入原pane-writer；路由可包含进程快照、console全局锁、Attach／mode API及5ms停留，既能阻塞Main，也能越过先前仍在写的byte／paste。原bool false同时包括raw TUI／bridge的刻意跳过、attach失败和Generate失败，不能统一解释为已完成或没有副作用。

v2预付范围新增原队列上的Interrupt作业，后端原分支提供PID，客户端不传PID／raw Win32记录。原writer在FIFO位置运行原路由，然后按明确结果决定是否开始一次ETX写入／flush；整个作业queued_items=1，经原fence／退休信用确认。沿已有Reporter对局部ConsoleControl锁存，不污染下一操作的正常pipe；pipe真正失败保持原共享首因。生产函数零捕获，不新增线程、每键task或native等待通道，128 B及实际Tracked metadata在Main交接前已预付。

可复核入口：[作业及结果类型](../../../tools/experiments/psmux-transport-v2/native_interrupt.rs)、[plural dispatcher](../../../tools/experiments/psmux-transport-v2/input_operation.rs)、[原pane／platform累计patch](../../../tools/experiments/psmux-transport-v2/candidate.patch)、[回执分型](../../../tools/experiments/psmux-transport-v2/transport_input_rpc.rs)、[Go安全白名单](../../../internal/terminal/wirev2/endpoint_failure.go)、[原队列回归](../../../tools/experiments/psmux-transport-v2/native_interrupt_contract_tests.rs)及[原函数差分checker](../../../tools/experiments/psmux-transport-v2/check_console_interrupt.py)。固定实际源文件指纹见最终source manifest，不能把临时harness当生产完整后端。

| observed结果 | 后续 |
| --- | --- |
| 明确raw TUI／bridge／private-console跳过，所需mode／detach成功 | 原worker写ETX一次，原fence后确认 |
| 原路由选中Generate，准备／保护、API及恢复成功 | 保留原策略的Generate一次＋ETX一次，不新增重试 |
| attach／query／mode／保护／Generate／恢复已知失败 | `control-uncertain`，不补ETX或换通道重试 |
| 保护注册失败 | 不执行新的Generate，清理后不确定 |
| observed detach失败 | 不移除仍附着server的临时保护，不确定；不承诺已取消原API |
| 路由开始后原pane关闭 | 凭据／payload继续持有额度，结果不恢复权限，返回后不再开始ETX |

未知进程快照仍保留原分类回退；没有把classify判断升级为Windows前台身份确证。其他同步mode query、直接legacy路径及原全局console锁仍存在，不能声称Main／所有pane完全隔离。

## 官方机制与兼容边界

Context7 resolve Win32 Console后查询GenerateConsoleCtrlEvent，实际返回winsvc服务handler资料，未当作console API依据。核查日2026-12-04，实际依据：

- [GenerateConsoleCtrlEvent](https://learn.microsoft.com/en-us/windows/console/generateconsolectrlevent)：group 0作用于共享调用方console的进程；CTRL_C不能按非零group定向，API成功不证明目标应用处理。
- [SetConsoleCtrlHandler](https://learn.microsoft.com/en-us/windows/console/setconsolectrlhandler)：Attach／Free会重置调用进程handler，NULL／TRUE改变本进程忽略Ctrl+C的属性；返回状态需检查。
- [SetConsoleMode](https://learn.microsoft.com/en-us/windows/console/setconsolemode)：PROCESSED_INPUT决定Ctrl+C被系统处理还是作为输入；raw／cooked与前台程序行为不可用Unix PTY类推。

沿用原policy不代表它已通过最终Windows门禁。原shell路由的Generate＋ETX在某些真实mode下可能产生复合／重复效果；本轮证明调用次数与队列顺序，没有证明“一个按键恰好一个OS信号”。完整能力启用前，须在Windows记录同一原pane／前台身份、mode、实际信号／ETX处理计数，判断是否需要另改选择规则。用户已纠正当前Ctrl+C可用、失效为Ctrl+V，不把此阶段当现场Ctrl+C修复。

legacy未预付路径保持原wrapper、原API调用及bool解释；同pane混合client仍可能直接插入旧路由，不能宣称全部FIFO。Ctrl+Break不在现有Go／Rust canonical key白名单中，本轮未虚构可交付入口或新增广播。其旧辅助入口保持原样。

固定psmux Alpha 6 ZIP和MIT notice沿前轮；原函数片段在harness中保留notice。主流终端固定参考沿ADR第11节，本轮独立实现，不复制iTerm2源码、不更换依赖。

## RED／GREEN与实际验证

- 原queue缺少新route factory／dispatch入口的编译RED后，首个FIFO合同通过：前序B停滞时路由未调用／回执未完成，释放后B→router→ETX→A，router及ETX各一次。
- 新关闭用例在初版确实RED：`closed pane received late ETX`（76 pass／1 fail）；复核native closed状态后GREEN，关闭期间owner／至少128 B仍保留，迟到结果保持ClosedUncertain。独立pane的pipe同时前进，但不是Windows全局console锁公平性证明。
- 最终原queue／remainder及policy合同78项通过，包含五种路由结果、local失败后正常pipe、scope外不接管、单次ETX和关闭回收；含自有Unix PTY，不执行Windows API。
- 原platform函数、真实mode/handler流程与固定基线函数共同编译，以惰性Win32／process snapshot替身驱动。6项通过（含1项共享policy）：raw TUI、raw／cooked shell、bridge／private-console各skip、准备／Generate／恢复失败、detach不解除保护；legacy调用序列／mode及bool逐场景等于原函数。没有实际PID、物理键、ConPTY或Agent信号证据，不与78项相加。
- Go安全失败白名单`input/control-uncertain`先RED再GREEN，任意peer文本仍脱敏。最初错测试filter的`no tests to run`单独保留，不计RED或通过证据。

最终九角色均构建通过，冻结源186文件（fault为187），77个owned模块逐项一致。固定ZIP SHA256为`536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，累计patch为`4a66b0e7f468318057683b66253d1e672a63c9dadb305165d7e9aa1b5192c6f4`。初次queue来源／late-ETX RED来源与最终verified来源分别保留。

Windows Go与psmux交叉构建成功；psmux release构建实际7m31s。ASD 27,096,064 B，SHA256 `d130e01d15cbe0f0096688157d442c44411b1781daa8880d0d7a10bd8fb64aa3`；psmux 9,794,560 B，SHA256 `99aa573ec12ebbf097056cc388c9357c4e65b970d74ca8a98ed71fa13df9a5a7`。正常runtime未注册v2，未执行／安装，不是完整便携包、更新／回退或原生验收。

最终Go ordinary 2787 pass／2条件skip（187.257s），race同为2787／2（187.448s），各23个package通过、4个无测试。两项skip为Windows PATH／PATHEXT条件测试，不计Windows执行。vet（1.733s）、go mod verify（3.322s）通过。821份仓库Go源码／根模块输入前后逐项一致，含归档参考源，不是821个产品编译单元。输入schema合同51项、原KEY_EVENT函数替身7项也通过，与78／6项中共享模块不相加。

生产源码500行、catalog及空白检查通过；owned Rust共98文件，最长473行。Catalog仍为339 cases／217 ready／122 needs_decision，不提升designed／not_run。原始文本与JSONL日志gzip原样归档、逐项解压与原件比对，见[证据目录](2026-12-04-terminal-interrupt-evidence/README.md)。全部已知作业终态后，精确任务路径及编译器审计无匹配，不操作用户进程。

## 未完成范围

仍缺其余同步mode query迁移、完整输入／copy／pointer／release、UI本地Run／删除／焦点和排空、yank／host、A2全池与实际资源、共同饱和／公平性、自动view推送、行delta和D全部门禁。8小时默认shell闲置、Agent退出及Windows Terminal最右侧宿主滚动条未运行，不因本地有序作业关闭timeout／freeze现场问题。当前仍有可本地推进工作，目标保持active。
