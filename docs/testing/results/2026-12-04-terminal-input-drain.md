# v2输入排空观察与原操作终态

2026-12-04，基线`9d881fa`；继续[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)全部A～D，第4.15节。Windows离线，不连接、不操作用户会话／安装／剪贴板，不推送或发布。正常v2入口／base、默认Dial／UI和runtime profile保持关闭。

## 当前缺口与修改

先前Go显式输入API有原request、received、native最终结果、累计credit和本地Write退出，但缺少统一观察前序输入终态的API。View关闭或后续有序操作不能凭已提交、收到received或控制pong就推断输入排空。本轮实现[DrainInputs](../../../internal/terminal/v2_input_drain.go)，不将它误称为已经接通全部UI／resize／copy。

同一个状态锁边界捕获调用时仍被接管的至多32个原Input owner，复用它们已有的done广播等待；一个连接同时至多一个观察者，后来的观察明确拒绝pending。固定指针表、原输入期限和原终态仲裁，没有新wire、序号、channel、per-input goroutine或输入副本，不消费／改写原Submit结果。

排空成功条件：捕获项已明确未开始而终结，或最终native结果／safe rejection、累计credit及原本地Write退出均已验证。safe rejection仍向原Submit返回rejected；成功不证明所有输入written、Agent接受或宿主显示。原连接失败直接保留首因，缺credit不成功；已经证明written的原结果继续保留written，尚未证明则uncertain，不变成安全重试。

观察者取消／deadline只停止自己的等待并归还单观察者位置，原输入继续沿原身份／期限执行，禁止补发。新输入不扩大原快照，也不被它完成或取消。明确未开始的输入可在另一个control Write仍未返回时排空，不必等待无关control；原writer之后仍跳过该已取消输入，不花input_seq。

这个API不冻结Admission、不建立跨client全序，也不是原子resize／copy命令。UI切换前仍须沿Session／Run／删除generation关新接管；完整有序修改须在同一接管点绑定前序native完成与geometry。排空的固定指针可延长有限operation／done metadata生存期，仍须纳入A2堆／栈／OS实际计量；无新channel不等于整个进程零分配或资源门禁完成。

## RED／GREEN与安全回归

最初public行为测试调用尚不存在的DrainInputs，编译RED为undefined method，原始日志保留；不把它称为用户Windows故障复现。实现后同一公开API测试逐段通过，后续沿已确定合同添加独立行为回归，不伪造每条都是旧产品运行RED。

| 反馈环 | 已执行结果与范围 |
| --- | --- |
| received→written→credit→本地Write返回 | 公开net.Pipe协议／真实Go decoder及sender；前三个阶段各确认仍等待，最后原Write退出才成功。Submit保留Written＋credit，排空不接管原结果 |
| 前序快照与有限观察者 | 在捕获后再接管另一Input；第一次排空可在后者未完成时返回，后者仍保持独立。并发第二观察者立即pending，结束后观察者位置可复用 |
| 观察者取消 | 已received输入保留，取消排空只返回context.Canceled；第二次排空、原Submit完成与后续关联Probe均成功，未关闭或重发输入 |
| 断连／缺credit | 分别只有received与已经written时关闭peer；排空报告与原Submit相同首因。前者结果uncertain，后者保留written；均没有伪造credit或排空成功 |
| safe rejection | 明确input-disabled＋精确credit允许排空终结；原Submit仍为InputRejected，不冒充written |
| 空输入／只读factory | 输入factory空排空本地成功，只读拒绝unavailable；已取消观察context返回cancel。后续ping仍为原request ID 3，证明不发wire／不占序号 |
| 明确未开始而取消 | 无关Probe的原Write受控未返回时，已接管但尚未发送的输入取消；排空可完成，原Submit为NotSent且Sequence=0。解除Probe后，下一实际wire仍是原ping，未出现输入或乱序 |
| 真实原pane与deadline | 沿9d881fa固定认证服务、Main／pane-writer／Unix PTY，完整view末次Write返回停顿900ms。原reader约71ms见一次Z；60ms排空deadline不结束原输入，第二次排空约905ms完成；原shell PID保持。注入位于完整字节后，不是实际慢socket、ConPTY或Windows显示 |

公开peer是协议替身，不是伪造AUTH／ConPTY的产品原生验收；最后一行才到实际固定后端。样本是120×32公开raw reader的一次受控执行，包含50ms额外字节检查和独立legacy观察，不给p50/p95、Windows或实体反馈结论。最终完整ordinary／race的时点另列。

## 兼容与来源

| 路径 | 合同 |
| --- | --- |
| 显式Go Input factory | 新增本地观察API，仍依赖原InputReceipt／final／credit；无新协商字段或服务端操作 |
| 只读factory | 排空unavailable，不因新增方法获得输入权限 |
| legacy／compact与同pane其他client | wire／行为保持；此观察者不覆盖别的client，也不授予全序 |
| 旧内部v2候选 | 仍须配套能发送原累计credit的构建，不在超时后fallback重放 |
| UI／host／Windows | 本轮尚未接默认UI／本地generation或原生Windows，不据此开放base |

Rust／固定依赖／累计patch均未修改。本轮真实服务复用9d881fa的最终14个隔离角色与原source manifest，逐项验证仍匹配当前80个owned模块、189文件正常源和190文件fault源。Windows psmux复用9d881fa交叉产物，不重建／运行／替换用户runtime；与本轮Go交叉构建分别记录摘要。原源MIT notice与ADR第11节固定主流实现机制参考保留，不复制iTerm2代码、不新增依赖。

## 完整检查与证据

完整ordinary 2807 pass／2条件skip（189.766s），race同为2807／2（204.223s）；各23个package通过、4个无测试。两个skip仍为Windows PATH／PATHEXT条件用例，不记Windows执行。vet（1.979s）、go mod verify（2.306s）通过。828份仓库Go源码／根模块输入前后完全一致，含归档参考源，不等于产品编译单元数。

最终实际原pane单次采样：ordinary native公开标记68ms／排空901ms，race为76／905ms；两者都先独立经历60ms观察期限，随后沿原操作完成。该结果不是实体显示或Windows分位性能接受。

本轮Windows交叉构建ASD 27,096,576 B、SHA256 `adda0ddc3377fe7604de060dc324d78e3fbd40ac31bdb96f1c7df075cc4bf54a`；终端测试二进制8,224,768 B、SHA256 `e2148ef39dfed307c83c28337781c69b6d996f0e99edc33d845f104e6d1bc3de`。两个产物均未执行，测试二进制编译不记为测试运行。psmux沿上述已核对9d881fa构建，未新构建／执行，不是整包、安装、升级或回退接受。

生产Go/Python/PowerShell 500行检查通过；本轮Go产品文件77行及原短模块一字段变更，Rust源码不变。catalog保留339 cases／217 ready／122 needs_decision及designed／not_run基线，检查不提升Windows执行状态。原始API编译RED、分阶段GREEN、完整检查、冻结输入及复用runtime指纹保存于[证据目录](2026-12-04-terminal-input-drain-evidence/README.md)，文本／JSONL gzip逐份核对原字节。全部已知作业终态后，精确任务及复用fixture映像审计无匹配，不是全部孤儿shell／用户进程普查，也未对用户进程采取动作。

文档更新最初一次内联脚本在执行前因stdin源编码解析失败；该工具失败单独记录，不计产品RED或通过。改为带明确UTF-8编码的保留脚本成功，产品Go冻结输入未因此改变，后续catalog重新生成并核对，不用后面命令的成功掩盖前一脚本失败。

## 仍未完成的完整目标

UI接管／Session/Run／删除generation与排空的原子边界、有序resize／copy／scroll／search／pointer及release预留、可靠yank／host串行与副作用去重仍须接通。原mode／native全局锁与PID生存期、A2全池／堆／RSS／OS资源、公平饱和、自动视图推送及行delta继续推进。

固定Go＋psmux／ConPTY全包、旧runtime更新／回退、Windows Terminal真实Agent／IME／最右侧宿主滚动条和8小时默认shell闲置仍待验。STAB-018纯闲置timeout／freeze未闭环，不由本地排空成功宣称现场已修。完整A～D目标保持，当前仍有可独立推进的本地工作，不因Windows离线标整体完成或阻塞。
