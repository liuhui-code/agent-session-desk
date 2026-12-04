# ADR-0097：Go严格事件消费与独立回执候选

基线`6206b30`。继续原完整A～D目标，保留updater、删除、键盘／链接及既有传输提交；不连接Windows、不操作用户安装／会话／clipboard、不推送发布。沿固定psmux3.4.0及ADR-0097来源独立实现，本轮无新依赖／许可证变化、无Rust或runtime profile改动。不是完整base或现场freeze验收。

## 接通的实际链路

上一轮只有真实原live OSC52来源／后端FIFO与原始Go decoder测试，生产Go候选仍在header拒绝Event。本轮接`PSMuxV2View.SubscribeProgramClipboard`、`NextEvent`、`ConsumeEvent`：同一原AUTH／binding／checkpoint后确认实际订阅，严格schema、三个epoch、source/audience/request、selector、规范base64／UTF8／NUL及序号校验后才接管。未订阅Event及所有服务端Input仍在header拒绝，不先分配正文。只支持已接通的program_osc52，明确拒绝user_yank等未实现来源。

队列固定64项／编码256KiB。不可变typed owner与view共用原8MiB预算，先付wire容量、decode buffer、不可变文本及对象费用，不再建另一份8MiB；调用方Retain/Release与消费分别处理。NextEvent为一个有序消费者，取消空读不撤权；ConsumeEvent只报告request_sent／rejected／failed／cancelled结果并等累计消费回执原Write退出，不执行任何host API，也不代表OS接受。后项先完成不越过未完成前项，等待超时不撤销已经接管的本地结果、不授权重复host动作。

接管／消费各占独立控制槽；64 owner中60普通＋view进展／received／consumed／health四类保留。尚未开始的累计回执可合并，已开始记录不可变，原writer FIFO维持request ID顺序；没有新增每事件goroutine或无界map。身份去重只保留最近64个delivery/source序号对，更旧前缀按最早已知source顺序判断，不保存正文摘要。received与consumed需求各有标量代次，原Write完成才退休，写出中出现的重复需求不会漏回执。

Go peer校验、已观察的监督期限和已开始请求取消在同一状态锁提交终止原因／closed，外层worker清理只负责关闭连接，不能先覆盖首因。合法本地拒绝仍是request结果，不扩大为流失败。完整规范见[事件合同](../../TERMINAL_TRANSPORT_EVENTS.md)及[ADR第4.6节](../../adr/0097-bounded-terminal-transport-and-independent-health.md)。

## RED → GREEN与回归范围

| 反馈环 | 初始证据与最终行为 |
| --- | --- |
| 实际Go API→原pane | 初始编译RED为缺少三项API／disposition，不冒称运行故障；接通后原shell实际Unicode OSC52经typed owner交付，替身明确拒绝，view／control和原PID／非导出token保持 |
| 重复交付 | 接收端未重复交付，却漏补累计回执的真实合成RED；需求代次后只补received／consumed，不再给host第二个owner |
| source/delivery错配 | seq1错误配到seq2的source ID原被当作重复，等待超时RED；固定64项身份窗口后准确撤权，保留event/sequence首因 |
| 原子终态 | acceptEvent观察seq缺口却返回时尚未closed的RED；统一failStateLocked后返回前已提交，后续worker错误不能覆盖。control/view/watch与已开始取消同样沿此合同 |
| 原Write归属 | 分别在received／consumed的实际net.Conn.Write已送达对端但未返回处暂停；消费API不提前成功，原Write退出后再归还额度，外部只读owner仍有效 |
| 连续消费前缀 | 第二项先完成并等到caller超时，不发consumed；第一项完成后一次推进至2，先前本地结果保持，同结果重等不重执行host |
| 队列容量 | 合成peer的第65小项或第6个32KiB文本明确event/capacity；不因TCP接管就释放额度，失败后调用方仍持有的只读owner可读 |
| 本地控制准入 | 在实际owner准入层占满60个已完成未消费普通owner，四类进展槽仍可准入，线上ID保持FIFO；这是内部准入证据，不是尚未接通的完整输入饱和／慢socket端到端通过 |
| 分片与独立control | 在同一decoder的64KiB Event两个物理片中间，Probe/Pong正常往返，随后原事件完整交付，未覆盖action组装；不冒充实际30s总限／全部慢sink验收 |

真实私有Unix后端还验证64项双Go订阅者：slow只接管、fast明确拒绝消费；第65项仅slow得到native event/capacity，fast继续收取／Probe、原shell身份与非导出token保持。64KiB实际原shell输出经Go重组，初始set-clipboard off后可在同binding on并重试。所有内容为公开合成fixture，没有clipboard／编辑器／自动应答调用。

旧`TestV2UnsentRequestCannotAcquireResponseEvidence`原断言op必须保持未结束；终止拒绝改为同锁提交后，它应当失败结束但继续保留未退休owner。保留“无response计数、无expected seq、无value”断言，并加强closed／firstErr／op.err及owner仍存活，不将其伪装为成功。最初沙箱下原生启动失败与获准私有PTY／loopback执行分别归档，不算产品RED或Windows证据。

## 容量校准与边界

独立模块使用本轮真实公开decoder和预算，无host、socket或用户数据；Go1.27.4／darwin amd64：

| 文本B | 逻辑wire B | typed owner收费B | 最后释放后预算B |
| --- | --- | --- | --- |
| 0 | 304 | 545 | 0 |
| 16 | 328 | 601 | 0 |
| 32,768 | 43,996 | 109,773 | 0 |
| 65,536 | 87,688 | 219,001 | 0 |

收费保留wire与两份解码／不可变文本及typed对象；关闭和部分Release不提前退额，最后owner才退。不是heap/RSS，也不含固定队列／channel metadata、decoder物理记录／assembly全部暂存、其他控制节点及所有Go原生资源。完整A2池与正常5会话工作集／压力峰值不能因此关闭。

## 最终检查与证据

807份Go源码／模块输入在完整检查前后相同。普通／race各2723项通过、2项Windows条件skip，23包通过／4包无测试；vet、go mod verify、源码500行、catalog check --generated通过。两项skip仍是Windows启动环境／脚本边界与PATHEXT，Windows build-tag范围同样未执行；339条目录保持designed/not_run及217 ready／122 needs_decision。

Windows只有Go交叉构建：27,095,040B，SHA256 `968cdabc65545eb7a494061643c57f802cd2771e3d6b8b51eeb6036a61dacb10`。本轮Rust未改，没有重复构建；实际测试复用6206b30九角色私有产物，源码及二进制逐项摘要重验一致，native／fixture证明范围沿[上一轮](2026-12-04-terminal-program-event-source.md)。没有Windows执行、全包／更新／回退或用户部署。

磁盘空间不足1GiB时先确认cargo／rustc／xwin／clang-cl／lld-link进程均为0，只回收245,495,275B私有旧native incremental缓存；保留全部源码／产物／日志，未碰活动Go cache。全部任务终态后归档[原始失败、检查与结构证据](2026-12-04-terminal-event-client-evidence/README.md)；不记录用户正文／输入／clipboard或其摘要。

## 完整目标继续

UI串行host写入器及Session/Run／删除／焦点代次、实际host结果、显式yank／鼠标释放origin及同次Win32副作用去重未接通。完整v2输入／whole-operation／release额度、真实60普通输入满载、公平性及所有慢sink／逻辑期限、自动view推送、A2全池和C行delta仍未完成。Go显式API可接程序Event，不等于正常Dial或runtime注册已经启用；完整base继续关闭。

D的固定Windows runtime全包、Windows Terminal实体输入／宿主滚动条／IME／clipboard、8小时默认shell闲置、Agent退出回原shell、资源与升级回退仍待验。现场纯闲置timeout、LINK／freeze及宿主渲染根因未闭环，不因本轮API和合成回归通过就称现场已修。继续沿原A～D完成，不缩减目标，不推送发布。
