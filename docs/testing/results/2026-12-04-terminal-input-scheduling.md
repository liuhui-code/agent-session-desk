# v2输入Main交接、画面写出隔离与准备通知

2026-12-04，基线`bb1ac98`；继续[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)全部A～D，第4.14节。本轮Windows离线，不连接、不操作用户会话／安装／剪贴板，不推送或发布。正常服务不注册v2，Go默认Dial／UI、base与runtime profile保持关闭。

## 已确认的两个等待分支

基线的reader可在完整view字节到达后收到合法ACK和输入，但原Main descriptor仅由writer在active view为空时派发。若原view Write调用尚未返回，输入不会进入Main。原pane仍可工作不证明该dispatch已经执行，control与native输入的进展也必须分开。

第二处分支是query结果通知早于Main发回Preparing Box。Box保留原Request与WakeOnDrop，query的wake发生时接收者只能看到空channel；稍后Box交接没有自己的通知，因而可能等到原3s期限才继续。不是query慢，也不靠增加等待期限解决。

独立首因探针还确认：Pending物理slot在退休后复用，按slot遍历可能先取得较晚输入的query错误；原writer的pipe失败不能被这个后果替换。这里是可复现代码路径，不是用户Windows纯闲置timeout的现场闭环。

## 修改与所有权

[原supervisor](../../../tools/experiments/psmux-transport-v2/transport_endpoint_watch.rs)成为唯一Main descriptor派发者；每轮最多8项，单项后检查2ms让步预算（不可抢占当前调用），短State锁中poll、仲裁期限与取走请求，锁外发原Main channel。每批后重新观察期限与实际可派发状态，避免依据交接前旧计时快照入睡。没有每事件任务、新线程、新channel或额外输入副本；仍受原Main pending permit约束，不能由此推断旧legacy全channel容量已经闭合。

[调度器](../../../tools/experiments/psmux-transport-v2/transport_input_runtime.rs)保留输入组装屏障、request顺序与准备交接屏障。capture仍等前一view wire owner释放，不并行建立下一整屏；最早capture受阻时后继descriptor不能越过。普通输入和不分配view的subscription不需要等待该owner。InputStart仍须Idle（有效完整基线已ACK）；Main仍在实际执行前重验closed、scope、原writer与期限。writer只负责wire结果，不把supervisor-only descriptor当自己的忙循环条件。此处在可交接descriptor中选择；只读capture可在native准备尚未完成时观察较早状态，不作为input完成屏障。未来resize／copy等有序修改的全链路仍未完成。

[Preparing交接](../../../tools/experiments/psmux-transport-v2/transport_input_rpc.rs)成功send后显式pulse；同一个Box／payload／Main permit移动，不重置3s。原native mode Ticket能查询同writer已锁存的pipe首因；Pending使用固定32项栈索引按input_seq汇合，物理slot复用不再改变检查顺序。这个顺序是本连接观察顺序，不承诺未观察OS错误的墙钟全序，也不把操作局部console失败毒化到其他pane。

socket原Write仍不能抢占，回执／pong／view可能一起受阻。实际native已接收而Go缺回执时仍uncertain，不能补发、改投其他pane或提前归还未完成owner。原shell身份与终态／删除撤权合同保持。

## RED／GREEN与可重复探针

| 探针 | 旧固定源RED | 新候选结果及边界 |
| --- | --- | --- |
| query 0ms、Main交回Box前150ms停顿 | 真实AUTH／Main／Go输入得到`input-result: timeout`，而非written | Tab原reader收到一次，约152ms Written＋credit；准备通知闭合。Unix强制fixture，API结果仍为原平台None，不作Windows模式验证 |
| 完整view末次Write返回前900ms停顿 | 同一原pane reader在500ms内没有收到输入，失败`native input waited for complete view Write return` | 公开reader约56ms见一次Z；原回执约906ms才到。保留原shell PID。注入在完整字节后，**不是实际慢socket或宿主显示时延** |
| 同一返回点4000ms停顿 | 同上等待分支；未重复运行相同RED | 原reader约85ms见一次Z，Go约3001ms返回uncertain／`input-result: timeout`，不Written、不重放；原shell PID仍在 |
| 不ACK首屏但提交输入 | 原基线权限为既有合同 | 原服务拒绝`input-baseline`，原shell变量未改变；独立派发不能绕过基线授权 |
| 原固定队列BrokenPipe→后续query→关闭 | getter缺失编译RED单列，不称运行故障 | 原queue query不调用API，关闭前后保留PipeWrite／BrokenPipe；85项queue／fence／budget／policy／PTY合同通过，与下列独立模型不相加 |
| 复用slot含seq29/30/31/32 | 原poll返回较晚`later-query`，调用次序错误；另MAX／空洞次序失败 | 原poll方法两项通过，较早`original-console`先返回；惰性Pending结果，不模拟真实并发native时间 |
| descriptor所有权／顺序 | 已有wire等待RED是实际Main反馈环 | 原选择／take函数四项通过：busy view输入／订阅可派发、只take一次、早capture与后继保持、未组装输入屏障；惰性布局不作AUTH／PTY证据 |

以上时点是受控单次采样，窗口120×32、公开合成reader、无输出负载；包含50ms额外字节检查及独立legacy capture观察，不是输入到实体显示、Windows或p50/p95性能接受。最终ordinary／race同一fixture另报原始值，不能拼成统计分位。

原监督／Socket回归另验证10s输入物理期限、blocked sink撤权先于Write返回、旧ACK／capture timer退休及Notify两个等待者。原State／pool实际布局保留，RPC/input明确占位；该probe不验证新dispatcher执行。pool回基线只证明被测租约释放，不能充作整个进程RSS归零。

## 兼容矩阵

| 组合／模式 | 本轮合同与验证范围 |
| --- | --- |
| 显式新v2候选＋新Go Input API | 首屏ACK、单次输入、准备交接与Written／credit；900/4000ms写出停滞分别核对执行和回执 |
| 未选择输入feature或只读factory | 不获得输入权限；完整Go既有拒绝回归继续 |
| 正常未注册v2的候选／legacy与compact-v1 | 原线格式、原console query／bool策略保持；正常入口拒绝v2的回归继续，未切换runtime profile |
| 同pane旧／新client | 原生队列与parser权威保持；不能由单连接dispatcher推定混合入口全部FIFO或Windows全局console锁公平 |
| 旧实验v2 | 未发布内部候选须配套相同源码；不对超时输入自动fallback／重放 |
| Windows构建与实体路径 | 交叉构建另列，未执行；无Windows Terminal／ConPTY阻塞或Agent实机结论 |

参考沿ADR第11节固定iTerm2消费预算、tmux每client公平与WezTerm后端模式权威；独立实现，未复制iTerm2代码、引入新依赖或改变许可证。原MIT notice与固定依赖锁保留。

## 完整检查与原始材料

固定ZIP SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`，累计patch仍为`1d1a93c36ba37264a48fd0e34a63aa607a188194987993220bf3992da88503f5`，本轮仅修改独立模块及隔离fixture／检查器。最终80模块与仓库逐项匹配；20份新旧／GREEN／最终source tree全部重验，早期GREEN与最终normal源完全一致。最终14角色全部构建成功：正常源和12个非fault fixture各189文件，fault为190。owned Rust 102文件，最长473行；生产Go/Python/PowerShell 500行检查通过。

Windows ASD交叉构建27,096,064 B，SHA256 `b5947bd23374af629114c9f1307d436786e8d37a875c75ef29a2e6d198459849`；psmux release交叉构建实际8m27s，9,804,288 B，SHA256 `f458ac3503be06b4c3d8bda52aa449146958acf5bfa606f1a3810e3b09f28b81`。原固定依赖锁保持，两个产物均未执行／安装，不是runtime全包／更新回退或Windows原生通过。

完整ordinary：2795 pass／2条件skip（209.429s），23个package通过、4个无测试；两个skip仍为Windows PATH／PATHEXT条件用例，不记Windows执行。race同为2795 pass／2条件skip（210.381s），23个package通过、4个无测试；vet（1.474s）、go mod verify（3.256s）通过。824份仓库Go／根模块输入前后完全一致，含归档参考源，不等于产品编译单元数。catalog保留339 cases／217 ready／122 needs_decision及designed／not_run基线，不提升Windows执行状态。原始RED、GREEN、构建日志、结构时点及source manifest保存于[证据目录](2026-12-04-terminal-input-scheduling-evidence/README.md)，文本／JSONL gzip逐份解压核对原字节。全部已知作业已终态，精确本轮映像／编译路径审计无匹配；不是用户进程或全部孤儿shell普查，没有对用户进程采取动作。

| 最终受控单次时点 | ordinary | race |
| --- | --- | --- |
| query 0ms、Box交回前150ms，输入完成 | 157ms | 161ms |
| view返回停滞900ms，native公开标记／最终回执 | 75／909ms | 64／905ms |
| view返回停滞4000ms，native公开标记／前端uncertain | 72／3001ms | 58／3001ms |

这些是独立单次合成执行，没有Windows实体、慢网络或统计分位结论；条件和测量边界沿上表，不由回执Written推导Agent已处理。

## 仍未完成

此次不证明真实慢socket下控制回执可达，不消除单连接内核队头阻塞。原Main其他鼠标／滚动console query、PID/FILETIME生存期、全局console锁、parser锁、UI／host、copy／pointer／release完整顺序与饱和公平仍须继续。排序与原supervisor没有每项分配，不等于全部mpsc metadata／OS资源计量已闭合。

A2全池及工作集、自动视图推送、行delta、完整固定Windows runtime包与更新／回退、Windows Terminal原生快捷键／真实Agent／IME／最右侧宿主滚动条、8小时默认shell纯闲置继续待验。STAB-018现场纯闲置timeout／freeze未复现，不据此宣称已修；完整A～D目标保持，Windows离线不阻止剩余本地工作，也不据此标整体完成或阻塞。
