# ADR-0097：有界终端传输、行增量与独立健康状态

- 日期：2026-12-03
- 状态：已接受的完整目标设计；显式验收 profile 的普通入口已接协商v2，输入／mouse／wheel、可靠 host、身份／删除代次、自动 checkpoint、行 delta 和有界 resync有局部证据；overlay／CONTROL通知／慢宿主继续补齐；完整计费／同步native公平性、正式整包与 Windows 整体验收仍未签收；普通默认策略已由 ADR-0098 切为 v2
- 用户授权：先确定方案；随后“完成目标吧”继续全阶段实施；不操作用户环境、不推送／发布
- 关联：STAB-014/018/020；FR-02/03/04/11/12/14；FL-002/005/007/012/015/016/018/020
- 细化：[ADR-0003](0003-bounded-resources-and-background-work.md)、[0081](0081-terminal-stream-failures-and-record-boundaries.md)、[0084](0084-bounded-workspace-presentation-and-copy-motion.md)、[0088](0088-semantic-keyboard-policy-per-endpoint.md)
- 部分替代：新协商协议的画面／事件合同替代 [0095](0095-negotiated-compact-terminal-views.md) 的单类全量推送；新状态投影替代 [0089](0089-bounded-attention-freshness-and-stream-health.md) 中“观察不可用就 LINK”；新事件投递替代 [0018](0018-native-copy-search-and-host-clipboard.md) 的 root clipboard 字段。旧协议及其已发布行为保留
- 不改变：psmux 的终端进程所有权、Session/Run 区分、删除撤销 [0096](0096-deletion-revokes-workbench-references.md)、原键位／输入单次投递、updater 安装／回退合同

2026-12-13：普通构建的默认策略已由用户明确决定改为 v2，按 [ADR-0098](0098-default-v2-terminal-runtime.md) 部分替代本 ADR 的默认关闭政策；以下日期切片保留原时点状态，未完成验收不因此消失。

## 1. 问题、证据与非目标

[077237a 审查](../testing/results/2026-12-03-copy-frame-forwarding-review.md)固定了 Go／psmux 与 iTerm2、tmux、WezTerm 来源及实际 probe：

- compact-v1 从生成端去掉未消费的 legacy content，原191×69复制帧2,238,384→24,197 B，解决的是特定表示冗余。
- 冻结复制、可见行不变，约3秒仍传6.09 MB；500×200单行更新约5.6 MB/s。Go读入／解码后才合并Screen；producer共享Arc仍有全长构建和发送格式化。
- push最新槽有界，但其中clipboard和producer错误可被替换；一次yank在请求方出现两条clipboard记录。response通道没有字节预算，批量输入优先／NC可缓解，未证明无限增长已发生。
- 当前FREE是“没有待提醒事项”，LINK可来自原流失败，也可来自观察超过15秒未更新；均不等同Agent状态。没有把Windows纯闲置timeout／freeze复现闭合。

传输稳定性先于新功能。目标是可归因的失败、有界内存与延迟、准确的状态，以及恢复时不丢身份、不重放输入。**不承诺从PTY普遍识别Agent内部idle/running/waiting，不把静默当阻塞，不宣称本ADR已经修复现场。** 不替换VT引擎、不另存全终端历史、不增加每Session驻留进程、不更改宿主设置。原生tmux后端暂保留既有适配，不能因Windows新协议而宣告它具备相同能力。

## 2. 采用的总体方案

后端继续是唯一VT解析／历史／实际终端模式权威。ASD只保留当前视图、有界末帧缓存与事件状态。**采用一条认证、按连接协商的有界多路复用连接：控制／输入回执、可靠事件、可替换视图三种逻辑通道；目标视图协议为完整checkpoint＋按可见行替换的delta。** 不新增第二条裸输入／中断旁路。

```mermaid
flowchart LR
  H[宿主实际输入] --> B[焦点 / 绑定 / 输入策略]
  B --> Q[有界输入FIFO]
  Q --> T[已认证连接与调度]
  T --> P[后端实际模式编码 / 原pane写入]
  P --> V[唯一VT与历史权威]
  V --> C[一致视图捕获 / 可见dirty]
  C --> T
  T --> D[有界组装 / 校验 / delta应用]
  D --> U[最新完整Screen / TUI绘制]
  T --> E[独立事件 / 回执 / 健康监督]
  E --> A[观察鲜度 / 待办 / 桌宠投影]
```

新传输简称 `asd-transport-v2`，这是**待实现的本项目协议名**，不是上游既有能力。先实现事件＋有界checkpoint，再接行delta；只有双方真实实现并通过门禁的feature才公布。旧legacy／compact-v1保持原线格式和能力限制，不借新设计悄悄改旧连接。

### 2.1 方案完成边界与实施优先级

本ADR以覆盖故障链路、明确失败语义和可复测门禁作为方案完整性的标准；不以“换成增量”或“连接能pong”作为完成标准。已有局部候选不改变以下先后依赖：

1. **先保住正确性与故障证据。** 输入只投原目标一次，终止错误不可被好画面覆盖，旧代次不能重新授权；队列／分配先取得额度。旧协议兼容路径也须保留首个终止原因，不改变成功记录的线格式。
2. **再接通v2稳定基础。** 首帧前协商、身份绑定、有界checkpoint、可靠事件、消费credit、公平调度及独立健康监督作为整体通过，才公布基础能力。仅有codec或缓存优化不构成v2交付。
3. **随后加入行delta。** 在已验收checkpoint-only路径上独立协商，按ACK基线发送；收益不达标可保留checkpoint-only，不能牺牲输入／事件正确性换流量。
4. **最后完成完整runtime验收。** Go与固定psmux／ConPTY一起构建、兼容和回退验证；本机测试、Windows CI、Windows Terminal实体操作及8小时闲置分别记证据。未复现的纯闲置故障继续开放，不能因前三步完成就关闭。

| 用户可见现象 | 必须区分的证据与处置 |
| --- | --- |
| 普通shell无输出后timeout | 先分清没有记录开始、半header／body停流、累计超时和control探测失败；无输出不设屏幕静默期限，不重启原shell |
| 大画面／复制时超限 | 记录kind、声明／实收字节及限制；生成端去冗余、有界编码与分片，逻辑视图仍守2MiB；真正超限完整拒绝 |
| 画面冻结、输入或表单迟缓 | 分别采集输入排队／native写入、view构建／解码／ACK、TUI写出；control可响应不等于输入可用，也不证明宿主已显示 |
| FREE／LINK间反复切换 | 真实流失败才LINK；metadata老化、基线同步和UI落后单独表达；静默不推导Agent idle／waiting |
| 复制／错误偶发消失或重复 | 可靠事件与可替换view分开，终止原因锁存、事件身份去重；host请求完成与系统接受分开，不跨binding重放 |

取舍沿第11节固定上游来源：借鉴消费预算、每client隔离、状态同步及恢复机制，独立制定本项目的ACK／身份合同；不复制上游实现，也不把上游未验证的队列或Windows行为当本项目保证。

### 2.2 设计冻结与交付判据

本方案确定采用第2节的单连接、有界三通道与checkpoint／行delta组合，实施不再以提高帧上限、延长静默期限或自动重连代替它。以下约束同时成立才构成完整交付：

- **安全性：**原目标输入至多投递一次；错误、剪贴板等不可替换事件不随画面合并丢失；损坏／过期／删除后的身份不能重新获得交互权限。
- **活性：**正常无输出不导致断线；输出压力和慢client不能无限占住控制、输入或其他client。控制pong、native输入写入、完整画面应用、TUI写出分别验证，任一成功不能替其他阶段报成功。
- **容量：**生成、编码、线上、组装、typed解码和旧／新画面同时保留分别计费，先取得容量再分配。2MiB线上长度与8MiB保留预算不是同一限制；尺寸合法不保证任意样式／链接组合都可容纳。真正超限完整拒绝并保留原shell，不截断为貌似有效的画面。
- **兼容性：**新旧前后端及同pane混合client均有回归；fallback只承诺其实际旧协议能力。新协议必须由Go与固定Windows runtime一起交付和验证，不能只换Go程序。
- **可诊断性：**只记录有界结构元数据，能区分尚未开始的正常空闲、半帧停流、持续慢流到总限、真实超限、消费者积压及输入结果不确定；不采集用户正文。

完整schema和typed容量仍是阶段B的进入条件。当前通用JSON报价会拒绝一个线上未超限的密集结构模型；须用实际保留布局与旧／新owner同时存活的测量校准，不能把粗略报价直接变成产品支持范围，也不能只抬高8MiB掩盖它。该工作不改变已经接受的2MiB逻辑消息、身份及拒绝合同。

发布采用第9节全部门禁；任何阶段失败保留原始证据、修复后复验，不降低门槛。Windows纯闲置问题须另用原身份的默认shell长时用例确认，未复现前保持开放；即使流量目标通过，也不宣称现场timeout／freeze已解决。完整验收前不切换默认runtime、不对用户安装部署。本轮设计复核不增加实现完成度。

### 2.3 typed视图准入细化

[view schema 1](../TERMINAL_TRANSPORT_VIEW.md)固定checkpoint／delta的完整元数据、匹配已认证binding／backend／pane身份及目标、Row/Run／复制／链接语义。Go接收候选采用固定span预检、flat run数组和packed颜色；先按目标ABI结构大小、wire字符串、双份转义arena及新旧owner总保留量取得8MiB额度，再分配，不以通用DOM粗报价替代实际布局。仅Sizeof计量，无unsafe内存别名；显式引用保留至最后使用后归还。2MiB编码、深度／集合及原输入／删除合同不放宽。

原密集表示的RED在完整schema模型仍成立，typed路径已本地GREEN；阶段B实际端点及完整生产集成／兼容、其他消息schema／credit和阶段C状态应用仍未完成，不能仅凭此公布能力。运行、容量及合成Rust分片证据沿[typed报告](../testing/results/2026-12-04-terminal-typed-views.md)，Windows结果独立保留。

后续真实pane接入明确两项生成合同：`cursor_shape=255`保留固定psmux `CURSOR_SHAPE_UNSET`（尚无子程序DECSCUSR），不改为显式default=0，也不放开7..254；视图schema及跨语言拒绝／保留测试同步。直接从同一native VT／copy捕获rows、模式和装饰，行与metadata共用单owner8MiB租约，metadata先于承载租约的Snapshot析构；精确计完逻辑长度后才分配／写首片，完成buffer转移到共享队列owner而不再复制整帧。OSC8超额／无效元数据保留“明确链接但目标为空”，不回退猜显示文字。

该producer只通过显式进程环境开关的隔离诊断桥验证，公开fixture epochs不构成真实绑定或输入授权；默认不广播v2、不注册PERSISTENT v2服务，不把该桥当作阶段B端点完成。native AppState／Rust wire／Go typed的实际证据及仍缺少的input/event/credit/health见[生成链报告](../testing/results/2026-12-04-terminal-native-checkpoint-producer.md)。

### 2.4 故障域与端到端完成条件

本方案把“可交互”拆为以下证据链；任何一层前进不能代替下一层成功，也不能用最后一张画面掩盖已失效的交互权限。

| 故障域／权威 | 必须观察的进展 | 对应恢复与验收 |
| --- | --- | --- |
| 原shell／Agent及后端VT | 原pane生存期、实际PTY读取／解析；Agent状态只能沿可信事件或有边界的推断 | 无输出不触发重启／重连；原身份的默认shell闲置与Agent退出分别验证 |
| native输入执行 | 原目标、接受seq、排队／开始／写入结果；部分写与取消后迟到结果分别保留 | 不确定就停止该View继续交互、不重放；其他pane隔离须用阻塞输入探针证明，不能由连接隔离推定 |
| view生成与传输 | 一致捕获revision、编码长度、发送offset、完整应用seq与ACK | 额度耗尽只停止该client的view生产；合法基线缺口有限checkpoint恢复；损坏／超限终止该View |
| 控制／事件消费 | 实际处理的请求及结果、event接管与最终消费credit | ping不是输入回执；终止原因锁存，副作用不随view替换；慢host消费不可持续归还信用 |
| ASD呈现与宿主 | 输入→Update、可见Screen接纳、renderer写出；实体显示另测 | stdout阻塞归为呈现问题，不改写成原pane退出；Windows Terminal宿主滚动条不经过Model.Update |

运行时权限顺序固定为：认证→有效binding→完整checkpoint→当前目标／本地代次仍有效且输入额度可用，才允许入队。关闭／删除／硬失败是原binding的终态，任何pong、迟到bound、checkpoint或native写结果都不能恢复其权限。合法resync只暂停交互并重建同连接基线，不生成新Run；重建失败沿第8节进入只读。`ready`是当前可验证的传输条件，不是Agent已就绪或操作已经显示。

**单worker不是隔离证明。** 第5、6节的固定编码／输入执行器必须避免持有业务锁做socket或native阻塞调用；输入与其后的resize／copy等有序命令仍须保持原序。对无法取消的native写入，3s只能终结调用方等待并标uncertain，不能宣称底层调用已结束、归还其未完成工作额度或启动第二次写入。若唯一执行器因此无法服务其他pane，该候选尚未通过阶段B公平性门禁；须先证明底层可有界完成／取消，或依据实测另作有界执行隔离决定，不以新增无限线程或心跳线程应答冒充解决。

首轮交付须提供一份端到端故障矩阵，逐行列明注入点、首个失败阶段、原进程身份、输入是否进入native调用、view／事件／额度是否释放、其他client是否继续前进。正常静默、半帧、持续慢流、真实超限、慢消费者、native写停滞和慢stdout分别成例。只有同时满足第9节功能、资源、兼容及Windows门禁，才能把“方案已确定”提升为“问题已解决”；现有局部实现和未提交探针均不提升该结论。

### 2.5 实施采用的统一判定与状态转换

设计收口基线为 `3b9d61b`。沿用本ADR，不另建平行协议。连接健康、视图基线、输入交付和metadata／attention是四个独立状态轴；不能用一个`connected`布尔值同时支配它们。第3～8节的约束在实际dispatcher统一执行，UI与桌宠只投影证据，不自行重新判定或授予权限。

**接管新终端输入的必要条件**为：认证有效、真实目标binding有效、完整基线有效、本地Session/Run／删除代次仍匹配、未进入终止状态、没有未解决的native输入不确定结果，并且拥有相应输入额度。这些条件逐次检查；read-only末帧、pong、metadata刷新和诊断probe均不能替代任何一项。额度不足是明确的暂时背压，不是传输断开；不默默丢弃已经接管的文本，也不增加无界补发缓冲。

| 触发 | 状态与权限变化 | 允许的下一步 |
| --- | --- | --- |
| 初次连接／新binding | 基线无效，不接管终端输入；显示同步 | 验证首个完整checkpoint后，按上述条件开放输入 |
| 正常无输出 | 不改变基线／权限，不刷新虚假的Agent工作证据 | 独立control监督；不因画面静默申请重连或checkpoint |
| 一次probe未回 | transport标suspect／SYNC，不单凭它终结binding或丢弃原输入 | 既有输入仍逐次通过权限与3s操作期限；达到第7节终止条件才转只读 |
| resize／copy原点变化／合法基线缺口 | 暂停基于旧格的输入、拖选、链接命中与表单推断；最后完整画面只读 | 同连接有界checkpoint恢复；已接管操作沿原身份完成或标不确定，不重排到新基线 |
| 输入额度满／consumer未归还credit | 不接管超额新工作；保持现有身份与已接管操作 | 真实完成／明确终结后归还额度，不用收到TCP字节或received回执提前归还 |
| native写入失败／部分写／结果不确定 | 撤销继续交互权限，锁存原操作阶段与首因 | 不重试、不换pane、不用pong恢复；底层未结束工作仍占额度 |
| metadata或attention老化 | 只改变观察鲜度与相应导航／操作资格，不改变socket健康 | 原有有界刷新；不从静默生成waiting，不用心跳给待办续期 |
| 损坏／超限／已确认传输失败 | 原binding终止、只读，停止新工作 | 有限清理；用户显式重连仍须重新校验原目标，不能自动重放 |
| 关闭／换Run／删除 | 本地代次先撤权，晚到bound／帧／事件／输入结果无权重新开放 | 排空或标不确定；停止进程沿既有删除合同，关闭View不停止Run，不删除外部Agent历史 |

这是实施与故障注入的共同判定表，不新增自动恢复权限。接收循环、编码器、native writer和renderer分别保留进展与首因；不能因为某一线程仍可应答而把整个会话标为可交互。验收必须同时断言用户可见结果、原Session/Run／pane生存期、单次投递、剩余额度及其他client进展；仅比较流量或测试返回码不够。

### 2.6 交付裁决与当前实现差额

当前核对基线为`3b3d165`及第4.20节本地释放预留候选；第4.19节原生mouse作业与既有copy-state／UI回执屏障已提交，但完整v2产品尚未交付。

**方案已定案，产品交付尚未完成。** 第3～8节为同一方案的约束，不因某个候选能运行而缩减为只读查看器、仅程序OSC52或仅缩小画面。下表只归并已提交证据，未新增运行结论；旧段落中的“当时未接通”保留为历史实施边界，以本表和所链报告辨认当前差额。

| 交付单元 | 已有可核对证据 | 启用前仍须闭合 |
| --- | --- | --- |
| 生成与预算 | [A1及信封](../testing/results/2026-12-03-terminal-transport-implementation.md)、[共享保留](../testing/results/2026-12-04-terminal-shared-memory.md)、[typed生成](../testing/results/2026-12-04-terminal-native-checkpoint-producer.md) | 全部队列／metadata／临时对象计费；正常和压力下实际堆／RSS与OS资源，不能只检查租约归零 |
| 绑定、控制与期限 | [实际服务](../testing/results/2026-12-04-terminal-stateful-binding-service.md)、[Go监督](../testing/results/2026-12-04-terminal-client-dispatcher.md)、[后端监督](../testing/results/2026-12-04-terminal-backend-deadlines.md)、[首因](../testing/results/2026-12-04-terminal-endpoint-first-cause.md) | 完整慢sink及全部逻辑总限、启动失败／退出回收、UI本地Session/Run与删除代次接入 |
| 原目标输入 | [native完成凭据](../testing/results/2026-12-04-terminal-native-input-receipts.md)、[payload预算](../testing/results/2026-12-04-terminal-native-payload-budget.md)、[origin隔离](../testing/results/2026-12-04-terminal-input-origin-isolation.md)、[text及退休credit](../testing/results/2026-12-04-terminal-input-credit-client.md)、[通用按键](../testing/results/2026-12-04-terminal-key-dispatch.md)、[整次paste](../testing/results/2026-12-04-terminal-paste-dispatch.md)、[KEY_EVENT](../testing/results/2026-12-04-terminal-console-key-delivery.md)及[原中断作业](../testing/results/2026-12-04-terminal-interrupt-delivery.md)及[mode准备](../testing/results/2026-12-04-terminal-mode-preparation.md)、[Main交接](../testing/results/2026-12-04-terminal-input-scheduling.md)、[Go排空观察](../testing/results/2026-12-04-terminal-input-drain.md)和[UI回执屏障](../testing/results/2026-12-04-ui-native-input-drain.md) | [viewport](../testing/results/2026-12-05-terminal-viewport-ordering.md)及[复制状态](../testing/results/2026-12-05-terminal-copy-state.md)主链已有候选；[原生mouse作业前置](../testing/results/2026-12-05-terminal-native-mouse-delivery.md)已有候选，完整wire／手势release未接通；真实慢socket及整体调度、鼠标等其余同步query、完整copy键位／prompt、通用wheel／mouse与release预留、resize／copy阻塞隔离、完整UI身份／排空、Windows实际模式／信号和API完成、混合client及整体公平性仍待验；队列Ok仍不等于写入 |
| 可靠事件与副作用 | [原生程序来源](../testing/results/2026-12-04-terminal-program-event-source.md)、[Go消费owner](../testing/results/2026-12-04-terminal-event-client.md) | 用户yank／鼠标释放来源、host串行调用、UI权限重验、同次后端Win32副作用抑制，以及新旧client混合边界 |
| 公平与行delta | 第5、6节为已接受合同；原队列受控pipe／paste／KEY_EVENT／router停滞与独立pane字节进展有局部证据 | 输入／事件／view共同饱和、Windows全局console锁及原生调用对其他pane隔离、基线ACK／缺口恢复及实际语义和流量对照；未开始行delta |
| 完整Windows候选 | 各报告中的交叉构建只证明相应构建产物 | 固定Go＋psmux／ConPTY整包、旧runtime更新／回退、Windows Terminal／Agent及8小时默认shell闲置，第9节D单独验收 |

2026-12-05后续接入补记：[Connection／真实程序mouse](../testing/results/2026-12-05-terminal-connection-and-mouse.md)、[可靠host输出](../testing/results/2026-12-05-terminal-reliable-host-output.md)、[copy键盘／原请求yank](../testing/results/2026-12-05-terminal-copy-interaction.md)继续闭合上述局部差额。具体以报告实测及4.21～4.25节为准；copy指针、policy限制、完整资源公平性、自动同步／C／D仍开放，不能把前表的历史缺口或新切片误写成全目标已完成。

发布裁决固定如下：

1. **入口门禁不能靠命名绕过。** 在基础能力全部实现并验收之前，正常端点不注册v2、不宣告base，默认仍走兼容路径；`input-receipt-v1`只在真实支持的所有投递分支均能正确区分written／未执行／uncertain后公布。测试注册及显式API不改变该条件。
2. **checkpoint-only是完整基础的交付形态。** 它须含真实输入、可靠事件、消费credit、健康和资源合同，不能将“只读checkpoint候选”称为已完成的checkpoint-only产品。行delta独立协商；未启用时仍满足同样正确性要求。
3. **按A→B→C→D验证，生产切换只在D通过后。** 每次升级保留旧runtime与原Run；协商前仅精确unsupported允许兼容回退，协商后损坏／身份错不得静默降级或重放操作。delta收益不达门槛时不推广delta，完整且已验收的基础仍可保留；若变更任何门槛须另记证据与决定。
4. **失败归因与修复范围分别交付。** 已证实的冗余帧／事件混装／期限仲裁问题可逐项闭合；Windows纯闲置freeze、宿主滚动条共同迟缓仍保持独立待验。单次pong、流量下降或cross-build不能关闭这些问题，也不能说明Agent已可回答或任务已空闲。

本表只归并设计与各报告已有证据，不另增通过结论。后续每个实施单元须给出第9节相应的RED／GREEN及完整故障矩阵；局部通过不能替其他单元签收。

### 2.7 完整方案的实施合同与启用清单

2026-12-05定案，核对`57e65f1`。继续采用本ADR，不建立第二套协议。本节把已有约束汇成实施清单；**方案完备表示每类工作有权威、顺序、容量、结果与失败出口，不表示这些路径已经实现或现场故障已关闭。** 设计依据沿第11节固定来源，具体预算、时钟和状态仍由本项目负责。

| 操作／数据 | 权威与必须实现的合同 | 可核对的完成证据 |
| --- | --- | --- |
| text、IME提交、key、paste与程序鼠标输入 | 宿主只提供它实际交付的事件；焦点／绑定先决定消费，后端按真实终端模式单路编码。已接管输入、同一手势press/release及后继命令保持原目标顺序 | 原native输入完成、拒绝或uncertain；队列接管、received、写入、Agent回显分别记录，不将不存在的Win32记录或模式虚构为支持 |
| resize／zoom、copy进入／退出、滚动／选区／搜索 | 接入同一有序操作链，不能越过前序未完成native操作；每类结果明确“状态已应用”，不借用“字节已写入”。几何／页原点改变撤销旧格命中权限，返回实际生效状态，再建checkpoint | 前序输入、命令结果、后继输入及新基线ACK的屏障回归；混合client尺寸策略保持，不能把请求尺寸echo当实际尺寸 |
| live／copy画面与重连首帧 | 唯一后端VT／history权威；checkpoint和行delta共用完整schema与原子发布。重连重新验证原身份，不复用旧ACK或未发送输入 | checkpoint-only与delta逐步语义对照，覆盖宽格／组合字、链接、光标／模式、选区／搜索、尺寸与alternate screen；不止比最终截图或流量 |
| clipboard／yank、终止错误与宿主调用 | 可靠事件有独立身份和消费信用，不能被最新画面替换；宿主串行消费前复核当前Session/Run／删除代次。同一次操作只选择一个副作用出口，抑制同次后端重复系统调用 | 重复记录不重复调用；接管后宿主失败、取消或结果不确定如实结束且不自动重放；系统调用完成不冒称宿主显示或用户已收到 |
| 切Tab／Run、关闭、删除、迟到回调 | 沿已有UI排空与持久删除合同；先撤销旧代次权限，旧操作只可退休自身owner，不能复活目标或迁移输入 | 当前／非当前目标、迟到帧／事件／回执、刷新与重启恢复的全链路回归；保留其他会话及外部Agent历史 |

复制浏览的产品范围保持第5节：**首轮保留psmux原有pane共享copy／scroll／search状态**，各连接独立的是表示、基线与消费额度。另一client改变共享复制状态时，所有受影响View必须获得相符的新基线，不允许继续沿旧格选择。混合新旧client也必须验证；每View独立历史浏览仍需另一个ADR，不把它暗列为本轮已承诺能力。

所有操作须在集中schema／feature表注明是否已实现、哪些状态可接管、额度及释放点、结果是否允许恢复。可选能力未实现就不公布；协商完成后不得用legacy旁路执行失败的同一操作。精确unsupported的建连前兼容回退沿第8节，协议损坏、身份错误、部分执行和uncertain不能借回退重发。

执行次序和交付物固定为：

1. **闭合A的成本与资源账。** 沿已测同条件基线补全队列、完成未消费回执、metadata、scratch、native未结束工作及OS资源；计量Go和backend实际堆／RSS，不把租约归零当进程内存已回收。
2. **完成B的可交互checkpoint基础。** 补齐上表所有适用操作、完整`Connection/Screen`与UI身份接入、可靠宿主事件、共同信用／公平调度；逐项证明阻塞Main、native调用或socket时其他pane／client的实际进展。固定worker、独立pong及调用方超时均不足以证明隔离；不能取消的工作继续占额度。任何一项失败，基础能力和默认入口保持关闭。
3. **独立完成C。** 一份在途更新＋一个最新待构建描述，按已ACK基线生成行替换；不扫描／编码未发送的中间帧、不丢真实PTY字节。基线缺口按第8节有限恢复，保留完整checkpoint路径，流量／延迟／资源须同时过第9节门槛。
4. **完成D后才能切默认。** 固定最终Go提交、psmux来源／patch及ConPTY组成完整包；验证新旧组合、同pane混合client、更新拒绝／回退与原Run存活，再分别执行Windows CI和Windows Terminal实体／8小时默认shell闲置门禁。仅Go升级或cross-build不能签收。

每阶段交付同一格式的故障矩阵：注入点、原连接／pane身份、首个失败阶段、声明／实收长度、输入开始／完成／不确定、各owner回收时间、其他client进展、用户可见反馈。只保留有界结构元数据；Windows现场与合成证据分列。阶段B完整基础验收是C的前提，D是生产默认切换门槛；若C收益不足，可以只推广经D验收的完整checkpoint基础，不能推广只读探针。

上线与失败裁决也属于完整方案，不能留给发布时临时选择。以下判断沿第6～9节执行，不增加隐式恢复或第二条输入路径：

| 验收／运行结果 | 确定处置 |
| --- | --- |
| A资源账、B完整交互或公平性任一未闭合 | 不公布完整base，不开放默认入口；保留显式隔离候选。局部功能通过不能替代整体准入 |
| B通过、C收益未达标 | 只可保留完整checkpoint基础；仍须D验收才推广。禁用delta只作用于新连接，不能在既有连接中途改解码或回放操作 |
| 原native调用不能取消且长期未返回 | 原owner持续计费，停止该binding继续接管输入；不启动替代调用。若其他pane也不能前进，则B失败，须依据阻塞证据另定有界隔离，不能增加无限worker或延长全部期限 |
| 单连接小片段／credit仍达不到控制延迟 | 保留测量及原目标，关闭推广；只有证实内核或socket队头阻塞后，另作ADR决定是否拆控制连接。不能临时旁路发送键盘或中断 |
| 新runtime不兼容、升级或回退检查失败 | 沿既有updater合同拒绝切换，保留原目录与承载Run；新旧runtime分开验证。不得覆盖活runtime、自动重启原shell或把旧输入交给新binding |

**修复完成的判据是用户路径闭环。** 普通默认shell自启动起不进入Agent的闲置用例，与Agent退出回原shell分别执行；同一Session/Run／pane仍存活、闲置后新输入确实到达原shell、没有非预期断线，并通过第9节资源与响应门槛。结构诊断须能把真实超限、半记录停流、native阻塞、consumer积压和宿主写阻塞分开。Windows未执行时这些条目保持待验，不能用本机低流量、pong或cross-build签收。

本次设计复核与本地静态结果见[定案记录](../testing/results/2026-12-05-terminal-transport-solution-contract.md)。默认shell纯闲置timeout／freeze及宿主滚动条问题仍独立待验；本方案提供区分和处置机制，不把它们预先归因为同一个已修复的传输缺陷。

## 3. 身份、协商与记录边界

### 3.1 建连必须先于输入和推送

1. Manager沿既有作用域／持久删除标记／Run和实际pane校验获得目标。backend绑定只映射经验证的原目标；客户端自报ASD Session/Run字符串不能代替后端身份验证，也不能赋予新Run身份。
2. 在独立短认证连接查询 `ASD-TRANSPORT-CAPABILITIES ; display-message -p ASD-TRANSPORT-UNSUPPORTED`。新后端整条识别且只读回应 `ASD-TRANSPORT-CAPABILITIES 2 2097152 65536 <features>`（LF结尾、整条≤512 B）；features是规范顺序的逗号分隔白名单，基础集为`bounded-control-v1,checkpoint-v1,event-v1,health-v1`，可另声明`input-receipt-v1,line-delta-v1,viewport-v1,copy-state-v1`。新后端继续回应ADR-0095原capability。**仅精确 `ERROR: unknown command: ASD-TRANSPORT-CAPABILITIES` 允许再查询compact-v1，仍不支持才legacy；超时／畸形／鉴权失败终止，不向下猜。** 查询与固定旧源明确拒绝的实际fixture须在阶段B先RED/GREEN，未通过不发布能力。
3. 实际连接AUTH后发 `PERSISTENT ASD-TRANSPORT-2`，收到精确 `ASD-TRANSPORT 2 2097152 65536`＋LF，才切换记录解码器，发送binary控制bind请求，含所选features／原目标／尺寸；server再次验证feature子集。不能把新记录喂给旧Scanner。绑定回执给出后端实例epoch、pane生存期epoch和随机connection/binding ID，客户端本地另绑定Session/Run、workspace generation与删除代次。
4. 新协议首个完整checkpoint校验完成前不开放输入；旧尺寸首帧不能抢先建立交互权限。不存在“收到任意推送就算ready”。新建Run、换pane、换backend实例均要求新绑定；重用pane数字或Session名称不延续旧权限。

### 3.2 有界物理记录与逻辑消息

运行身份候选细化：实例epoch由原backend进程按需生成并固定；pane生存期绑定实际QueuedPaneWriter，不能绑定会因copy冻结交换的parser、可复用数字pane ID或显示名。View重绑／resize／copy及delivery tracker detach保留native身份，respawn／heal更换writer时失效；默认／proxy sink不能声明native所有权。binding与候选pane epoch在原connection worker取得OS随机值，server主循环只接管／核对，不做熵源I/O；失败不得降级固定值、时间或PID，也不改变普通v1启动。Windows使用已固定windows-sys0.61.2的BCrypt系统provider，仅增加Cryptography编译feature，Cargo.lock不变；Unix诊断用`/dev/urandom`，不因此宣称所有早期启动条件已验。

独立scope元数据与编码buffer同属有界owner；完整编码后才向同一认证连接发布预期身份。该身份只证明native生命周期，仍不是Session/Run／删除代次、liveness或输入授权；显式probe的真实身份通过也不允许广播base能力。[实际源码、RED/GREEN、固定API来源及Windows构建范围](../testing/results/2026-12-04-terminal-runtime-identities.md)单列，正式bound／端点接入与全部第9节门禁继续开放。

[能力／绑定schema细化](../TERMINAL_TRANSPORT_BINDING.md)规定：仅精确unknown允许另连接fallback，失败offer为Unavailable；bind request ID／目标／feature严格匹配，bound的cols/rows为后端有效pane尺寸，首checkpoint须同scope／有效尺寸。真实本机largest实验已证实120×32请求可得200×60，不能强制请求尺寸echo或改其他client策略。Go纯状态核心只建立baseline，不授予输入；认证、local Run／删除generation和credit仍须实际端点守卫。只读probe和Go/Rust schema候选未接默认Dial／未注册v2服务，见[本地证据](../testing/results/2026-12-04-terminal-capability-binding.md)。

v2选择**长度前缀二进制信封＋UTF-8 JSON逻辑payload**，不引入压缩／新依赖。固定24 B头按序为`u32 record_bytes, u8 version=2, u8 kind, u16 flags, u64 message_id, u32 offset, u32 logical_bytes`；多字节整数大端，record_bytes含整个头。kind为1控制、2有序输入/修改、3可靠事件、4视图；flags只允许first/last两位。新message ID在该方向单调增长，同一message后续片段复用ID；尚未完成的消息只占下述固定槽，不能为任意旧ID分配状态。

长度先校验再分配；每个物理记录总长大于24 B且至多64 KiB（含信封），payload不得为空。片段偏移严格连续并前进、总长一致，first须offset=0，last须恰好抵达总长。控制消息可以在视图片段之间发送；不得在一条物理记录中途插字节。小控制消息不分片。每个绑定后的逻辑payload带schema版本与binding ID，checkpoint/delta另带view epoch/seq；只有bind前的有限握手类型可不带binding ID。

逻辑视图／checkpoint仍至多2 MiB（含其逻辑元数据），**分片不能绕过总限额**；图片、旧content、完整历史不进入此消息。单个控制消息至多8 KiB；text/paste及clipboard使用base64保持既有64 KiB解码预算，整个相应JSON至多96 KiB。不同类别分别限额。客户端只允许一份view组装与一份有界非view组装，小控制消息可独立完成；额外未完成message拒绝，不为任意ID建map。JSON最大深度16、schema字段白名单、行/每行run/总run分别受现有200/500/100,000防御上限及对象／字符串容量的预分配检查与保守内存收费，不能先把2MiB恶意小对象膨胀成无界结构再检查。已解码view保留量每View≤8MiB，现有尺寸/格宽/控制字符/link总预算继续验证。头布局、JSON schema／枚举集中写入协议规范和跨语言golden fixtures，不分散硬编码。

producer先以有界encoder确认完整逻辑长度／必需元数据可表达，才发送其begin／首片；超限发送独立可靠错误，不截断字段或伪造结束。客户端全部收到、验证JSON／UTF8／行格／链接预算／身份后才原子发布，半帧不授予权限。任意损坏、非法长度、错epoch、越界offset、未知必需kind立即结束该View输入；原shell不因此退出。旧v1仍按2 MiB含LF／CRLF／完整记录合同处理。

[结构预检候选](../TERMINAL_TRANSPORT_JSON.md)细化：字段名非空、小写ASCII字母／数字／下划线、≤64B，每对象≤64字段，转义／大小写别名及重复键拒绝，以固定span而非动态map检查；UTF8及代理项成对策略避免跨语言含糊。保留rows_v2／changes／runs集合名与200／500／100,000上限，Row／Run字段先白名单。通用8MiB结构报价曾拒绝编码未超限的密集模型；后续Go [typed view候选](../TERMINAL_TRANSPORT_VIEW.md)已按具体布局预付新旧owner容量，其余schema／真实端点／UI引用和完整资源校准仍待实现／验收，不将报价当实测堆内存。JSON失败清两组装槽并封闭decoder；成功不赋予输入／ACK权限，不应用于旧v1或公布未实现能力。初轮预检／RED和交叉验证见[历史报告](../testing/results/2026-12-04-terminal-json-preflight.md)。

### 3.3 Stateful绑定服务与注册门禁

[服务候选](../testing/results/2026-12-04-terminal-stateful-binding-service.md)将原AUTH／BufReader、Main绑定及native捕获接在一个有状态连接中；Go只读连接API保留同一decoder历史，显式消费ACK后才请求下一完整checkpoint。bind的有效几何、native scope及首屏来自同次捕获，完整编码失败不先发bound；原writer更替后旧scope拒绝，新连接才可重新验证。更新的小控制合同见[绑定文档](../TERMINAL_TRANSPORT_BINDING.md)。

生产prepare只编译模块，不注册selector或公布base。隔离测试副本只在原AUTH成功之后增加入口，服务、VT、scope和I/O代码不替换；这一步验证实际调用链，不构成完整v2能力。当前仍为请求式checkpoint、活动原pane、单worker有界Main等待，缺input／event／health／整体credit／公平调度、off-focus copy及UI本地代次接入；未完成前不走默认Dial或更新runtime profile。

四View准入必须覆盖错误写出、原socket关闭及尚未回收的Main所有权；不能在reader返回时提前腾出仍活着的连接。Go取消回调在成功交付前停止并重验context，即使完整body已缓存也不允许取消后的binding／view重新成功。双方首个终止原因、单次投递及原shell生存期合同不变；6s Unix idle和cross-build不替Windows8h或实体门禁。

[控制／画面调度后续](../testing/results/2026-12-04-terminal-control-view-scheduling.md)在同一认证socket分开原reader与一个固定writer；capture描述异步到原Main，合并wake通知完成，64个固定control槽按8条／2ms与单个view物理片轮转，不在锁内写socket。合并wake的容量跟随其最后引用，不能在连接状态销毁而Main仍持它时提前归还。ACK与最后Write返回竞态不许触发第二个并行编码；旧wire owner结束后才派发下一capture。ping/pong带request／binding／nonce，不能归还view额度、延长未ACK5s或续metadata；checkpoint_result也补齐binding并严格拒绝缺失。测试注册候选已证明Main900ms等待不阻塞pong，但Go显式Probe仍串行，独立监督／三通道整体credit与慢sink公平性未完成，不能公布health-v1或完整base。

## 4. 三种逻辑通道与单次输入

| 类别 | 内容与顺序 | 满载／失败规则 |
| --- | --- | --- |
| 控制与输入 | bind、size、copy/scroll/search等语义命令、normalized key/text/paste、request result、ping/pong、credit、view ACK/resync | 输入保留FIFO和原目标；read/refresh可合并。先获得接收额度再入队，额度不足明确拒绝／等待，不丢已接受输入、不转给其他pane |
| 可靠事件 | clipboard intent、协议拒绝、连接结束原因；未来其他副作用须逐项注册 | 独立有界FIFO／event sequence，不进入可替换画面槽；不得用丢最旧事件腾位。容量不足停止该消费者的新工作并明确失败／不确定；不能堵住server主循环或其他client |
| 视图 | 完整checkpoint、行delta、cursor/mode/copy装饰、metadata revision | producer只保留一个待构建的最新状态；每View一份在途更新。未发送的完整候选可替换；已发送片段及依赖基线的delta不可随意丢弃 |

输入沿ADR-0088语义链：宿主真实可见事件→应用消费→当前endpoint策略→FIFO→后端当前真实终端模式→原pane，**只执行一次**。继续保留Shift+Tab、普通Tab/Enter、Ctrl+V粘贴和管理／复制边界；不因换协议启用未支持的Win32记录、key-up、Kitty或CSI-u，不新增Ctrl+C广播／控制事件绕过。所有seq/message ID计数溢出都停止该binding，不能回绕复用旧权限。

每连接输入序号严格递增，后端只接受expected next；重复序号不得再次写PTY或Win32路径。前端不自动重试输入，重复保护不代表提供跨连接恢复队列。回执必须区分`received`与有实际底层写入证据的`input_written`，均不代表Agent已接收／执行／完成；发生部分写、超时、回执缺失或断连保留`uncertain`。不能把server handler入队当写入完成；不能观察native写入结果的分支不得公布强回执能力。

同一连接的尺寸、输入、copy、pointer按受控命令序号执行；更新画面可等输入batch后取最新状态，但不得重排会改变语义的输入／按下松开。响应以request ID关联，不为每个refresh再复制一份整屏；refresh回控制结果和对应view revision，视图只走视图通道。断连后不在新binding重发输入；原生写入若无法取消，记录可能迟到完成，不起第二个writer／不杀shell“补偿”。

### 4.2 原生输入队列的完成证据

固定psmux的`QueuedPaneWriter.write/flush`返回成功只说明入队；原队列线程才调用实际pipe writer或粘贴注入器。线程在pipe失败后保留inner句柄以免给原shell发送EOF，同时可能跳过后续字节，不能把上层Ok升级为`input_written`。原生Ctrl／Alt等部分路径还会同步调用控制台API而绕过此队列，不能用排空marker统一冒充它们的完成。

候选在**原有pane-writer**中增加同序完成fence：原生操作开始前预留凭据，只有同一writer能结束它；fence到达实际消费位置、此前native写／flush或有序注入／精确后缀回退完成后，才产生`Written`。没有任何queued item时返回`NoQueuedEvidence`，它既不证明未发送，也不证明同步Win32记录成功；后端copy已消费、直接Win32API成功等须由实际dispatcher分别提供证据。凭据不授权Session/Run，不作为Agent接收／执行／完成回执，不得单凭该模块公布`input-receipt-v1`。

每跟踪范围最多32个凭据owner，元数据及Arc／Gate纳入共同capacity池；未完成fence或慢消费者仍持有额度。调用方超时不取消原native调用、不重新发送；writer关闭只把未完成结果标不确定，原操作可能继续完成。首个native错误／关闭原因锁存，后续fence丢失不覆盖；已接管输入失去fence时撤销该跟踪范围的可验证回执服务，不能伪造成功或将guard交给另一writer。实际v2仍须按binding／本地删除代次拒绝晚到结果，完成原输入／release额度与恢复合同。

跟踪按需建立，不在普通pane启动时常驻新tracker；停止最后一个跟踪使用者时，先撤销旧范围，再在原输入FIFO中detach，之后的attach位于旧工作之后。旧guard不能在新范围结束；新范围复用同一inner，不重启shell，不重放。真正native I/O首因由原worker保存，新范围不得将其清空为健康。未完成旧范围仍在共同池计费；这是范围生命周期，不放宽所有binding合计的输入／release／连接准入预算，后者仍须实际dispatcher闭合。无跟踪消费者及遗留工作时须释放tracker，普通旧客户端路径不为未使用的回执增加常驻对象。

原生完成证据层最初不约束payload；后续第4.3节补追踪范围的数据所有权，**仍不是整个native mpsc或协议输入已全局有界**。旧未追踪路径、channel控制节点、每连接32项／256KiB及release保留额度仍须闭合。部分原生写入失败／Win32直达、原生队列资源耗尽和完整端点恢复仍须接通后单列验证。早期源码／真实Unix PTY和受控错误证据见[报告](../testing/results/2026-12-04-terminal-native-input-receipts.md)，Windows不得由此视为通过。

### 4.3 Native payload所有权与容量拒绝

追踪范围在原native writer接管字节副本／paste String前取得共同池额度，queued与正在执行native调用的数据均计费；单writer额外防御包络为64个payload owner／256KiB容量，单字节chunk≤64KiB。它不是协议的32个request／编码256KiB，也不能替代whole-operation准入和release/cancel保留。正式dispatcher必须联合预留操作所需的native片段与release预算，不能在普通输入耗尽native包络后宣称协议仍可保证release；该门禁未完成不启用实际v2输入。

容量跟随原writer共享状态与payload，而非View、Ticket或tracking范围。关闭、超时、丢ticket或重新跟踪不退还未结束native工作的容量。合并先支付旧／新／来源同时存活的峰值，失败就保留FIFO分开写；不因合并释放协议request credit。已拥有的paste String移交而不克隆；拒绝返还原对象并封闭当前范围后续fallback，防止容量回升后默默再发送。已接管的数据可继续按原队列完成，结果不确定不等于已取消／可重放。

真实native首因存原writer共享slot，worker记录与新范围的容量拒绝串行发布；旧pipe错误不能被更晚的QueueAdmission掩盖。原closed allocation扩为固定计数／首因状态，没有每输入新线程；增加的固定metadata与Box owner均须在资源测量中如实计入，不把capacity池归零说成整个Run内存归零。

当前只在已有delivery tracking启用时使用这些owner；默认v1未开启该范围，原无追踪mpsc及上游分配仍未整体计费。该阶段基线固定server的SendText／SendKey／SendPaste部分handler用`?`传播I/O错误，不能仅在旧队列加硬帽后开放能力；后续原连接隔离见第4.4节，异步native及完整输入门禁仍待接通。代码、RED/GREEN及Unix／Windows构建边界见[实际记录](../testing/results/2026-12-04-terminal-native-payload-budget.md)；不关闭A2/B或Windows现场问题。

### 4.4 输入失败隔离是协议启用前置条件

按原连接、原目标和操作序号保留输入所有权，贯穿接管、排队、实际执行及结果交接。同步handler返回错误、被旧`let _`／布尔结果忽略的enqueue或flush错误，以及异步native失败分别取证；不能只包住最外层`Result`就宣称底层全部可见。错误处理不得沿server主循环的`?`扩大为backend退出，也不得把队列接受当native写入成功。原连接owner与native writer的首因须协调，已知旧native失败不能被稍后的容量拒绝覆盖。

准入前的明确拒绝不升级为已发送；已经接管后不能证实未执行的操作记为不确定，撤销该binding继续交互权限，不自动重投或换目标。硬失败后原owner的后续排队工作不再取得执行权限；已进入不可取消native调用的工作仍保留其额度与迟到结果。正常关闭的排空合同、管理焦点和旧客户端行为单独兼容验证，不能把所有关闭都当成可安全取消。

隔离验收必须同时检查：发起者收到有限且脱敏的阶段原因、同pane其他合法client和其他pane仍可用、原shell身份与非导出状态保留、后续旧owner工作不执行、资源最终释放且无重复输入。单项合成enqueue探针只证明对应同步分支；不能替代异步native错误、Win32直达记录、release预留与完整dispatcher验收。工作区未提交候选不作为已交付证据。

[原连接同步隔离候选](../testing/results/2026-12-04-terminal-input-origin-isolation.md)随后将五类原输入handler统一分派，固定TLS首因观察旧忽略错误，并把PERSISTENT owner／目标／准入随请求保留；硬View终止先发布再关闭，避免只读取屏拒绝被reader关闭吞掉。legacy ingress的64节点／3s／原8MiB共享份额不是v2 credit或完整native结果；不广播新能力，不把受控错误和Unix PTY通过写成Windows现场已解决。

### 4.1 剪贴板与其他副作用

显式yank／鼠标释放复制带origin binding、input/request ID、pane epoch和单调event ID。只投递原发起者一次；客户端在校验、进入有界自身队列后ACK接管，再按既有串行host clipboard写入器执行。同一ID的重复只重复回执，不重复host请求；高水位／有限窗口去重，不保留无限ID集合。ACK只说明事件被接管；`request_sent`也不证明Windows剪贴板接受，不能报全局exactly-once。

ASD v2发起的复制选择客户端为副作用执行者，后端不再为**同一ASD操作**额外写Win32剪贴板；旧原生client按其原策略执行。程序OSC52与用户yank分别标source/audience，继续受原已允许的clipboard策略及客户端订阅范围限制，绝不因标题／输出文本而猜来源；允许的程序广播必须明确标广播，各client去重，不伪装为用户复制。源event ID与每连接连续delivery sequence分开，未订阅别人的事件不能制造本连接缺口；事件FIFO的头消息分片完成前不插入第二个事件消息。新旧client混用的全局OS剪贴板重复调用不作跨版本一次性保证，单列兼容门槛。

payload边界仍为64 KiB、UTF8、无NUL；无原始OSC8/OSC52穿透、剪贴板查询、用户输入／payload持久化或自动应答权限。事件仅在活binding内可靠交接，不承诺崩溃后恰好一次；关闭／换Run／删除时未确认副作用不重放。旧协议的事件混装缺口必须在诊断中可见，不能对fallback声称v2保证。

### 4.5 可靠事件先接原始语义来源

程序OSC52的首条链路直接观察原live parser已完成的写语义，在原QueuedPaneWriter生命周期内分配源event ID；每个binding另分连续delivery sequence。观察发生在旧Screen最新槽与server最新槽之前，不能靠屏幕取样补抓；冻结copy快照不复制observer，原writer的live parser重建继承来源，writer退役撤销旧订阅。scope与owner必须在接管时验证，订阅只接收意图，不自动获得host权限。

[事件schema 1](../TERMINAL_TRANSPORT_EVENTS.md)细化selector、两阶段回执与有界源payload。received不归还消费credit，consumed且原Write已退出才退休发送owner；原Write之后的5s接管期限与30s逻辑发送期限独立于pong／view。策略暂停与发布串行，enabled=false可在原binding明确重试；排队事项仍受host执行时的本地代次／策略重验，关闭后不补发。

仅接通程序来源不构成完整event-v1。显式yank／鼠标释放的origin/request来源、同次复制后端Win32与前端副作用去重、Go严格解码及消费owner、UI代次／策略与第6.1节60＋4控制进展都必须另验；旧client继续旧语义，不承诺混合版本的全局OS恰好一次。实际证据与未完成项沿第9节实施矩阵，不因隔离探针可接收Event就注册生产base。

### 4.6 Go侧接管、消费与保留分别建模

Go候选只在匹配已发送订阅请求的合法确认之后接收程序Event；首屏／未订阅时的Event及所有服务端Input在物理header拒绝。schema、三个真实epoch、source/audience/request、selector、规范base64／UTF8／NUL与序号先验证，才进入固定64项／编码256KiB队列。事件typed owner与旧／新view共用既有8MiB解码预算，收费含保留wire容量、临时解码bytes、不可变文本及typed对象；未提高预算。固定队列／控制metadata和其他传输池仍须完成A2整体计费／RSS校准，不能由此宣告完整内存门禁通过。

`NextEvent`只交付不可变owner，不执行host动作；`Retain/Release`只管理数据存活。显式`ConsumeEvent`接收request_sent／rejected／failed／cancelled本地结果，只确认连续已处理前缀，并等累计回执的原Write真正返回。等待取消不撤销已经接管的本地结果，不授权重复host动作；关闭后仅保留调用方仍持有的只读owner，不跨binding重放。UI真实执行前的Session/Run／删除／焦点代次和host策略仍须单独接入。

重复交付校验有限source/delivery身份窗口，只补累计回执，不再次交给host。窗口只保留64项序号对，更旧前缀须与最早已知source顺序一致；不记录正文或正文摘要。接管／消费各占第6.1节独立保留槽，未开始回执可合并，已开始记录不可改写；原writer FIFO保持request ID顺序，不宣称可抢占阻塞OS Write或已通过完整输入饱和验收。

这些是显式Go API候选，正常Dial／runtime注册继续关闭。显式yank／鼠标释放、后端Win32同次副作用、真正host串行写入及UI权限尚未接通；同连接分片事件与control互通也不替代完整30s／慢sink／Windows门禁。后续仍按阶段B／C／D完成，不以程序Event API作为完整base交付。

### 4.7 第一条v2实际输入必须保留原生完成边界

[输入候选合同](../TERMINAL_TRANSPORT_INPUT.md)接原认证binding／完整ACK基线、唯一paid Input assembly、Main与原pane-writer fence。控制可在输入分片间前进，后继有序capture／订阅不能越过它；首片记录request下界与第一条后继control上界，完整后严格校验，不能把更新后的last_request直接套到较早开始的输入。

text String／native副本分别预付；正常text最多30项／248KiB，不借2项／8KiB release/cancel。当前仅原正常单pane文本分支有实际端点证据，copy／浮窗／sync明确拒绝，统一key／paste／pointer及真实Win32等继续实现，不能以这条切片缩减目标或公布完整input-receipt。received只证明原队列接管，input_written只在实际fence；未知／部分写／超时终止原binding且不重投，原进程与其他连接保持。

同一记录从header交接到body不得重新开始物理时钟；逻辑组装及supervisor沿原首字节的绝对截止点。等待排队、Main与native分别分型，期限撤权不意味着底层I/O已退出；native payload／fence及实际回执Write仍各持自己的owner。实际RED／GREEN、隔离Unix证据、构建和未完成项见[本轮记录](../testing/results/2026-12-04-terminal-native-input-dispatch.md)，不是Windows现场关闭证据。正常注册／默认Dial继续关闭。发送端信用仍须覆盖“最终结果早到、原Write尚未返回”的重叠，不能靠receiver本地计数宣告端到端credit；后续Go输入dispatcher须一起验证饱和与release保留。

### 4.8 退休信用不能由提前到达的结果代替

[后续text发送端](../TERMINAL_TRANSPORT_INPUT.md)用独立累计input_credit报告连续退休序号及实际线上字节；服务端最终结果原Write返回后才退休。结果按input_seq完成连续前缀，通知可以合并，不能把received、提前到达的written或TCP可读代作退休证据。Go对binding／已开始操作／最终结果／累计字节逐项验证；相同通知幂等但不刷新虚假进展。原本地Write、peer退休信用和本地调用方消费均完成才释放owner。

Go输入owner32项与控制64项独立、共用固定96项FIFO；普通text30项／248KiB不能借release及control保留。序号在开始发送时分配，排队取消不留input_seq缺口；已开始后的取消／缺失结果不自动重放。typed输入编码与暂存沿原8MiB共享预算预付，尚未据此关闭全部A2／RSS门禁。已证实written／rejected与后续传输错误分开返回，不降级已有证据，也不伪称Agent接受。

writer轮转必须把未发credit／可继续的队头结果纳入就绪；有限时间片不是睡眠授权。控制份额采用2条pong＋4条输入结果／credit＋至多2条原捕获／订阅结果，不改变单连接IO阻塞限制。实际5ms原控制Write返回延迟曾触发credit-timeout，补就绪后前进；完整shared fairness／30分钟负载及Windows仍另验。实际API／原生与合成证据范围见[本轮报告](../testing/results/2026-12-04-terminal-input-credit-client.md)。正常入口／完整能力继续关闭，统一key／paste／pointer／UI及release仍须完成。

### 4.9 统一按键复用语义策略与原模式权威

后续v2按键选择复用ADR-0088的PlanKey，不在新dispatcher复制键位表、在Go缓存终端模式或逐个添加Ctrl／Enter特判。policy生成文字则沿text，生成名称则以keys／key携带一个有限canonical token，调用原Main的Keys／Key处理器。SingleKey差异属于固定后端适配，不代表新增键盘协议；名称经过两端严格准入，不能嵌入CLI或多个按键。

输入FIFO、原目标重验、完整预付、原pane-writer fence、退休信用与written／uncertain分型共用第4.7／4.8节。不重发关联Text，不把release伪造成press，也不以宿主逻辑符号猜物理Win32记录。可忽略事件不消耗操作身份；不可表达类别沿原明确拒绝／PossibleLoss。copy等未接入路径保持拒绝，不借新按键入口消费或退出复制UI。

实际隔离Unix PTY已对照普通／应用光标模式及27类输入；固定上游／许可继续沿第11节与ADR-0088，不引入新依赖或上游实现。本轮不是Windows现场通过：直接控制台API可能绕过原队列，缺少原生完成凭据时仍是uncertain，不能伪称written或补发另一通道。paste／Win32完成、UI与host整合、release、全池／共同饱和、delta及阶段D仍待完成。证据及兼容矩阵见[按键实施记录](../testing/results/2026-12-04-terminal-key-dispatch.md)，生产入口继续关闭。

### 4.10 粘贴是整次有序操作，结尾不得临时抢额度

v2 paste沿原live pane模式／换行与Windows路由处理，不从Go生成缓存模式下的标记，不把Ctrl+V逻辑按键与PasteMsg合并。正文≤64KiB，最坏再加12 B标记；执行前一次取得一或两块native Hold和有界scratch，任一失败则完整拒绝，单块上限与原writer总额不提高。不能在发送开始标记后再申请结尾容量，也不借pointer release保留槽弥补它。

工作区由Main及所有在途native部件共享保留，直到最后使用者完成；64KiB覆盖固定pipe scratch及原注入器分块数组，以原Win32记录实际类型在其函数内断言，不增加依赖feature。注入job采用已付容量，原worker负责成功或仅未消费后缀的fallback；原fence和退休信用沿同一操作返回。关闭不等于取消native工作，旧payload未退出前仍计费且不重放。

实际隔离服务已复现旧text预付只递送65,536／65,548 B，新的完整预付形成同条件对照；细节、原source／受控注入和真实Unix证据边界见[报告](../testing/results/2026-12-04-terminal-paste-dispatch.md)。原paste debug正文预览移为结构长度；没有开启原始PTY trace。Windows实际注入／ConPTY与用户Ctrl+V、统一UI／host、按键直达凭据、全池／delta及阶段D仍待验，不注册或启用正常v2。

### 4.11 控制台按键复用原worker与原完成fence

新v2将原handler选择的KEY_EVENT写入封装为原pane-writer上的有界作业，和bytes／paste同FIFO；逻辑字符／修饰／Enter及原fallback由后端既有handler提供，不接收宿主伪造VK／scan／Win32记录，不另建中断连接。预付128 B及真实作业metadata，queued_items继续表示作业数，wire不增加字段。Main只交接作业和fence，不同步执行这些WriteConsoleInputW调用。

仅“API未调用”或成功明确报告0条可走原fallback；失败返回的计数不作为零副作用承诺。成功部分写入只在同一两记录操作内推进未写offset，最多两次API调用，零进展即止，不从头重发keydown；最终不足两条或失败标console-uncertain且不补发管道／另一组记录。该操作的Reporter与原Completion共用owner，错误单向锁存；非pipe错误不污染整个writer，真正pipe错误仍沿原共享失败。关闭／超时不证明native已结束，owner保留到实际退出，不杀原shell或猜发keyup。

原legacy helper保留单次调用与既有bool解释；本轮不宣称旧协议混合客户端获得新FIFO合同。Ctrl+C控制事件／ETX及其他同步console模式查询未改，不能由KEY_EVENT路径扩大成全部Win32完成或公平性已通过。API只证明写入console输入缓冲，不证明Agent读取；其OS缓冲增长另属Windows资源门禁。源码／替身／原队列／构建边界见[报告](../testing/results/2026-12-04-terminal-console-key-delivery.md)，主流方案及许可仍沿第11节，不复制上游实现，正常入口不切换。

### 4.12 中断路由与ETX是一个原队列作业

基线`9d7fc71`的v2 KEY_EVENT已沿原worker，但C-c的原foreground／console-mode路由仍在Main同步执行，再把ETX排到pipe；原bool的false混合“刻意跳过广播”和API失败。v2候选把原single-key及plural-keys分支选择的这整次操作交给原pane-writer，预付128 B及实际Tracked类型，不新增信号、raw记录入口、执行器或协议字段；原模式／进程分类仍是后端权威，Main不等待该路由。其他同步mode query尚未全部移出Main，不能据此公布完整公平性或base。

observed helper保留原前台／bridge／console membership判断，但分别返回刻意跳过、Generate调用结果及模式／保护／detach恢复证据。只有已确认的原路由允许同作业写一次ETX；实际API失败或已知准备／恢复失败时报告`control-uncertain`，不补ETX、记录API、信号或整操作重放。保护注册失败不执行新的Generate调用；detach失败不撤销仍附着server的临时保护。legacy bool wrapper保留原调用和原成功解释，不能把它当v2完成凭据；函数替身逐场景对照原源码，不代证OS行为。

路由开始后关闭／超时不证明API已取消。原owner与额度持续保留；原pane关闭后的返回结果不恢复权限，尚未开始的ETX须再检查native closed状态，不能由迟到路由成功继续投递；已经开始的API／pipe仍可能完成，不能承诺原子撤销。局部ConsoleControl错误不毒化正常pipe，真正pipe失败沿原共享首因与fence。`input_written`只证明已选路由及其原生写入步骤完成，不是Agent读取或单个OS信号处理完成。

这一步没有重新选择Ctrl+C的Windows策略：原shell分支仍可能是一次Generate＋一次ETX，raw TUI／bridge分支仍是byte-only。官方`ENABLE_PROCESSED_INPUT`与console-wide语义表明，一个ETX不等于一个最终信号，不能把这两步写成“Windows只产生一次中断”。是否须改变原策略、PID生存期、global console lock与混合legacy顺序，仍须D的实际模式／身份／处理计数验证，未通过不公布强回执能力。用户已纠正Ctrl+C可用、失效为Ctrl+V；本轮是v2隔离与证据补齐，不宣称修复现场Ctrl+C故障。源码／RED／GREEN及官方来源见[中断作业记录](../testing/results/2026-12-04-terminal-interrupt-delivery.md)。

### 4.13 输入所需console mode查询先异步准备

基线`be366d9`的键／paste handler仍可经`window_ops::console_input_mode`在Main执行Attach／GetConsoleMode并等待全局console锁。v2候选在必要键／bracketed paste处理前，先沿原pane-writer排一个有界、只读查询作业；沿原2s cache规则，普通Unicode／IME文字不新增无关query。没有每键线程、额外socket、原始Win32记录或新协商声明。

同一输入request跨准备／实际执行两阶段移动同一个Box与原payload，不克隆输入、不重置3s总期限、不在query完成时发送received／written或退input credit。查询仍排在先前native作业之后；该输入未完成Main交接时，后续同连接输入不得越过它。活跃准备请求保留原Main permit；关闭后可释放不再引用的Box／payload／permit，但未结束查询继续持有独立native item slot、元数据与API owner，不能提前退还其额度。连接关闭／owner丢弃可阻止尚未开始的查询与后续交接；单次API context取消不等于远端取消，仍按原uncertain合同处理。不能把丢回执当底层API结束。

查询结果绑定原writer／PID，回Main后再次检查原binding、mode、输入开关、native身份与期限；结果已超过原2s鲜度则明确拒绝，不自动循环重查或写入。尚新结果也不能回退同pane更新、更鲜的cache。观察到None保留原“mode未知”的选择，不伪造raw／cooked状态。该次输入以有作用域且可嵌套恢复的快照调用原handler，避免执行中cache过期又同步query；此为观察时点，绝非OS模式租约或Agent readiness。旧legacy入口继续原query与cache规则。准备阶段尚未完成native输入接管，不为不同client建立按网络到达的全局次序；跨client按实际native交接顺序进入原FIFO，不提升legacy混合语义。

正常入口保持关闭；须以原队列、真实Main隔离fixture及Go端到端验证顺序、probe等待时control／其他pane进展、超时／关闭不重放、晚到结果不能恢复旧权限。Windows API与全局锁公平性、真实模式变更／IME／Agent及D门禁仍单列。此节仅定实现合同，不预先记录通过结果。

### 4.14 Main输入交接独立于画面writer，准备结果显式通知

基线`bb1ac98`的原Main请求仍由writer在active view为空时dispatch；因此即使reader收到合法ACK／输入，画面Write未返回也可能延误native交接。候选复用现有固定supervisor作为单一Main descriptor交接者，不新增执行器：短状态锁内poll／检查期限并取走有限请求，锁外发送原Main channel，每轮至多8项并在每项后检查2ms让步预算；这不是可抢占单项调用的实时上限。capture仍等待旧view owner释放，不能并行再编码；最早待交接项若为受阻capture，后续descriptor不能绕过它。输入与无view分配的订阅不随画面Write等待。保持原request次序、输入序号、同连接准备屏障和原Main/native身份复核，不绕过InputStart的Idle／ACK基线授权。当前在可交接descriptor中按request ID选择；只读capture可以在native准备尚未完成时观察较早状态，不能当输入完成屏障。未来resize／copy等有序修改命令仍须另外沿第4节完整合同接通。

writer仅处理物理记录和实际完成后的回执，不能因有待supervisor交接的descriptor空转。supervisor发送后必须重新读取期限／可交接状态再等通知；native query准备快于Main回交时，Preparing消息本身须显式pulse，不能只依赖更早的query结果通知或含Box的Request Drop。取消、关闭及原总期限保持，准备通知不授予received／written。

同一方向的socket Write阻塞仍会延迟回执／pong／画面；独立native交接不证明这些记录已送达，更不证明宿主显示。已有输入可能written但前端因收不到回执而uncertain，不能因此重放。通过受控Write返回停滞与独立原pane reader验证执行与回执各自时点，Windows实际阻塞及宿主反馈仍分列。

native pipe首因不得变成后续query-unavailable：query保留同一原writer的已知native失败，Pending汇合按输入序号而不是物理slot遍历；回卷slot不能让后继错误抢先。沿原首因／单向终态与局部console失败隔离，不把任何失败改成成功或重试。本节是实施合同，[原始RED／GREEN及全量门禁](../testing/results/2026-12-04-terminal-input-scheduling.md)另记，不预先提升base能力。

### 4.15 排空是原输入的观察屏障，不是重发或输入权限

Go显式v2输入客户端提供`DrainInputs(ctx)`：在同一个状态锁边界捕获当时已接管的至多32个原Input owner，通过其已有完成通知等待，不新建wire请求、channel、goroutine或第二份正文。每连接只保留一个排空观察者，重复并发调用明确拒绝；等待使用固定指针表和原操作期限，原owner／payload仍按原生命周期保留。

完成条件是每个捕获项已经明确未开始而终结，或其最终native结果／拒绝、精确累计credit及原本地Write返回都已验证。成功只说明这些输入已达上述终态；原Submit结果仍单独报告written、rejected、not-sent或uncertain，不升级为全部已发送／Agent接受／宿主显示。原连接终止或任何无法确认的结果不能变成排空成功；观察者取消只停止本次等待，不取消、重发、关闭或转移原输入。

调用后的新输入不扩大该屏障；它不是原子resize／copy命令或全局停写租约。切View／Run前，上层仍须先沿原Session／Run／删除generation guard停止新接管，再排空；其他client及legacy不受此观察者授权或排序。未来有序修改须在同一接管点绑定前序输入／geometry，不用普通只读checkpoint冒充写屏障。UI与完整终端命令尚未接入前，保持原默认入口与base门禁。

排空指针可延长至多32个操作及其done通知的metadata生存期，不复制或延长已释放正文；其固定上限和调用方栈仍须计入A2实际资源测量，不把无新channel说成整个进程零分配。

原Submit／receiver／writer共用的完成信号已经区分received、final、credit和Write真正返回；以受控peer逐段确认等待、取消不污染原输入、前序快照不随新输入增长、正常／拒绝／关闭及原pane身份。[原始反馈环和完整本地检查](../testing/results/2026-12-04-terminal-input-drain.md)单列；Windows实体操作与完整UI排空另验，不从API单元证据提升产品完整度。

### 4.16 UI回执在原writer上等待，接管与执行分开

UI沿原固定workspace writer、64项普通输入上限、pending计数和generation回执，不新增排空队列、执行器、per-input任务或计时器。连接显式具备可选`InputDrainConnection`时，每个成功的终端操作先完成原方法，再在同一writer调用`DrainInputs(ctx)`，之后才发布原操作回执。接管相关异步输入必须在方法返回前完成；未被输入凭据覆盖的其他命令仍须自己验证应用结果，不能用这个接口冒充完整resize／copy／mouse原生支持。

现有切Tab、关闭View、导航、退出等继续等待pending归零；有能力连接的旧方法提前返回不再等于UI输入完成。切换目标的新文本保留原有界缓冲，只在原目标完成且新generation成功打开后送入新目标；新回执不授予Agent readiness或显示成功。无此能力的legacy连接保持原写入合同，不能由接口存在给它补出native强凭据。Go局部v2核心的签名在编译时核对；完整Connection／typed Screen适配与对InputResult rejected／uncertain的忠实映射、默认协商仍是启用门禁，不借此开放正常v2。

**新接管和已接管执行必须区分。** 非idle、非switch的导航意图停止新终端text／key／paste／clipboard接管，且不读取其clipboard。连接中或切换中的旧有界buffer已经在原时点接管；只由匹配generation的成功workspaceOpened通过共同执行入口排空，继续验证连接、错误、容量和字节边界。不得为了冻结新输入而丢弃原目标已接管缓冲，亦不在错误／删除后把它重放到新Run。鼠标移动合并、按下／松开与保留释放槽仍沿原有规则，不因额外回执阶段重排。

重建时还必须支付初始化进展：新Open可能已拥有64条原缓冲，并须先排一条resize。暂停consumer的实测证明原64格channel会丢最后一条已接管输入。因此channel固定为64普通格＋1初始化进展格，新普通接管仍限64，不能借最后一格；只有原成功Open的受限buffer可通过执行入口占用既有进展包络。原鼠标普通队列63项／释放规则保持，不随cap变化放大。没有提高每条文本／帧上限、增加队列或放宽native／protocol信用；多一格metadata及整体UI完成消息仍须计入A2实测，不用局部容量证明代替全资源门禁。

任何排空失败都表示原操作完成未确认，包装为独立终止类别，优先于普通unsupported-key／clipboard-read等可恢复拒绝。typed cause可供检查，但错误文本和各种fmt格式只输出固定安全说明，不展示任意endpoint私有错误。不重新发键、继续排后续输入或切到缓存目标；原generation撤权、缓冲清空并保留只读观察。普通方法本身的明确未发送拒绝仍保持原可恢复语义，不进入排空。

硬失败／删除／关闭沿原disconnect取消原上下文并推进generation；迟到排空成功或失败只能属于旧回执，不能改变新Session/Run或恢复已删除来源。普通焦点变化不迁移原writer。该边界的12类操作／导航／关闭／退出／删除回归是Model与能力替身证据；原Go v2排空与真实原pane证据独立，不能拼成已经完成的runtime／UI端到端或Windows验收。[实际RED／GREEN与完整检查](../testing/results/2026-12-04-ui-native-input-drain.md)保留首轮缓冲回归和修复依据。

### 4.17 Viewport操作与重建屏障

首个有序状态操作选择`viewport-v1`（独立bit64，要求`input-receipt-v1`，不占用已有line-delta bit32）。仅显式候选API选择，正常入口／base仍不启用；不因此宣告copy／pointer等其他命令已经支持。resize共用Input记录、严格input_seq、32项／256KiB原输入信用；必填空`payload_b64`，另含cols/rows及原view_epoch/view_seq。文字／键盘／paste不允许附带这些字段，尺寸仍限500×200，不走CLI解析或raw Win32记录。

接管后暂停旧基线及基于旧格的操作；该resize等待同连接全部前序native结果明确后才派到原Main。其他client仍沿原尺寸策略，结果返回实际生效pane尺寸和实际native resize调用数，不能echo请求或把parser尺寸更新当native成功。成功为`viewport_result`／applied，安全拒绝沿原input_rejected，使用同一累计credit退休；它们不代表输入字节已写入或Agent已消费。结果、信用及原Write结束前，客户端不能发下一几何操作或重建checkpoint。

结果后原基线保持失效，下一次完整checkpoint及ACK才允许新输入；安全拒绝也保守重建，未开始即本地取消才可恢复原基线。旧ACK不能重新授权。viewport连接组装Input期间只允许不改变基线的control前进，checkpoint／订阅不得跨越尚未解析的几何操作；未选择viewport的旧实验输入路径保持原兼容合同。

本切片复用原Main的client-size／动态窗口策略及原native resize，不另造第二次调用；通过有作用域的结构观察记录原调用成功／失败。任何已调用后的错误按uncertain终止原binding，不回滚、重试或杀shell。Main上的同步native resize／parser锁仍可能阻塞，独立监督的撤权不代表调用结束；原生有界完成／取消或隔离、其他pane公平性未证明前，阶段B和默认入口不能签收。旧legacy仍保留原结果解释，所有Windows行为另验。[本地RED／GREEN及完整回归](../testing/results/2026-12-05-terminal-viewport-ordering.md)不构成完整B或生产启用。

### 4.18 有序复制状态操作及副作用边界

新增独立`copy-state-v1`（bit128，依赖input-receipt），只选择实际实现的有限复制状态操作；正常selector／base继续关闭。内部Go／Rust能力位扩为16位以避免下一未知位被截断，线上仍为原规范字符串，不改变记录头或用数字mask替代协商。旧已发布legacy／compact不进入此能力，旧实验v2遇未知feature仍按原严格规则拒绝，不能称为已发布兼容性变化。

kind=2的`operation=copy`保留原request_id／input_seq／累计信用及原生前序屏障，携带已ACK基线epoch／seq。12类动作明确为enter、exit、move、anchor、clear、rectangle、select-line、scroll、page、search、search-next、search-previous；按动作严格校验专属参数，禁止未知／多余／null参数和跨操作字段。move仅±500列／±200行，单scroll为1..200行，search保留原64KiB UTF8／base64预算，其余payload必须为空。协议与集中schema见[复制状态合同](../TERMINAL_TRANSPORT_COPY.md)。

后端在原Main直接委托唯一复制引擎，不将字符串解释为CLI、按键、shell或copy-pipe。结果`copy_state_result`只表达core状态操作applied及当前有效尺寸／copy_mode／offset；不伪造received／input_written、剪贴板成功或Agent接收。安全mode拒绝与不确定失败分开，结果、信用及原Write退出后才开放一次新epoch checkpoint，完整应用＋ACK后恢复输入；即使状态未改变也保守重建。未开始取消恢复旧基线，已开始取消不回滚／重放，已知applied不被后续EOF或丢信用覆盖。

保持pane共享copy／scroll／search的既有合同；同pane旧客户端必须能观察新操作，旧端退出后新端move须拒绝并重新同步。复制操作设置原广播dirty，实际进出copy的mode变化继续走原pane-mode-changed hook；不把原hook尚未结束的其他排队工作当本操作结果。配置的hook仍可执行其原有动作，不从此宣称所有用户配置都无副作用。

**copy-state scroll仅浏览已经进入的复制历史，不等于通用pane wheel。** 程序鼠标／滚轮、坐标手势与release、复制键绑定／交互搜索prompt、用户yank及可靠host调用仍须独立完成；不能用这12个原语替换原键位、把TUI滚轮变成复制滚动，或通过原yank入口绕开可靠事件而再次写系统剪贴板。当前显式API不授予这些权限，不宣告完整输入或完整Connection／UI完成。

逐命令完整checkpoint是B候选的保守基线；C仍须以受控合并／行delta、完整末项语义与第9节的延迟／流量／资源对照证明可用，不能将这一路径直接用作高频拖选的最终方案。native copy snapshot／search继续使用原有有界history，其原生扫描、临时对象和持久复制状态须计入实际进程资源验证，不冒充全部进入额外32MiB传输池。Main／parser锁停滞、跨pane公平性及Windows门禁未关闭。[本地实施与回归](../testing/results/2026-12-05-terminal-copy-state.md)分列真实Unix、合成peer和Windows构建，不推送或部署。

### 4.19 原生鼠标调用先取得同序完成证据

程序鼠标／wheel继续以原后端实时模式和路由为权威，不先把legacy文本命令解释为通用输入成功。原`inject_mouse`／`inject_sgr_mouse`在Main直调控制台API，原BOOL没有记录条数，也不受pane-writer fence约束；因此接v2前必须有独立原生作业入口，不把排队或BOOL直接称为written。本地候选为原writer增加有限mouse作业与`begin_mouse_delivery`，与bytes／paste／key／中断共用原FIFO和完成tracker，不新增执行器。

作业只携原路由已选择的PID与一条MOUSE_EVENT的原字段，或≤32 B的内部SGR序列（不是客户端raw Win32入口）。原helper观察API是否调用、BOOL与实际written；一条mouse记录或序列全部字节对应的KEY_EVENT条数准确完成才有native完成证据。0条、部分／过量、API失败或未调用均不能冒充成功，不重试、不补第二路输入；原legacy公开bool仍保留固定源的BOOL解释。这个证据只证明原API报告接管记录，不证明Agent读取、模式恢复或用户已看到反馈。

一次原mouse操作的pipe与record两部分在任何一部分开始前共同预付：每部分128 B及实际Tracked metadata，另共享2 KiB native工作区（覆盖≤32个原KEY_INPUT_RECORD的Vec，以真实类型作编译期断言）。任一额度失败整次拒绝，旧／新owner和workspace持续到原调用真实结束；未使用部分在Main结束归还。关闭／丢ticket或调用方超时不取消已开始API，不提前退其额度，不把鼠标调用迁到新pane。原pane的已开始API返回后仍可能有副作用，不承诺原子撤销。

严格有序观察入口不使用原全局16ms drag丢弃门槛：它不能把已经接管但被节流的移动伪装成native完成，也不能在此盲丢Agent需要的轨迹。legacy入口保留原节流；上游事件安全合并仍须遵守同手势／同pane及最终位置、press/release规则。本候选不新增GUI全局hook或宿主设置。

**这是完整鼠标链的原生前置，不是mouse feature交付。** 新wire／同binding手势与release两项／8KiB保留、mode准备、完整button／modifier策略、copy release／yank可靠事件、UI身份及实际鼠标绑定仍须接通；没有新增或公布v2鼠标能力，默认selector关闭。原ensure_vti／foreground等Main同步查询、Windows全局console锁／PID生存期、双渠道是否重复、其他pane公平性与D实机门禁继续开放。实际scope外legacy原调用不改变；受控callback与Unix队列不能签收Windows API，见[本地报告](../testing/results/2026-12-05-terminal-native-mouse-delivery.md)。

### 4.20 释放预留必须覆盖后续准入层

在任何新的mouse wire入口允许press前，必须取得同一原writer／binding／gesture／button的释放预留，不能只留Input两个槽。原生候选把未来完成回执、模式查询、两部分native payload及工作区、Main专用额度和小帧／metadata保留在一个可移动owner中；取得不全就整体拒绝，尚未发生用户输入。它是资源合同，不是输入授权；真实Client、Session/Run／删除代次、实时模式与坐标仍须在每次交接重验。

`Tracker.reserve`先占原32个完成凭据之一及其metadata，直到真正激活时才取原队列prefix；因此中间完成的其他输入不被算进release。原`begin`复用reserve＋start，原强回执边界保持。激活不再竞争新的完成槽，关闭／已知首因不能因模式过期被改成通用not-ready；只读getter保留原tracker／native failure，不能把它当本次操作已执行。

普通Main准入仍为原4项、所有原调用共享同一gate；另用无堆分配的全局8项专用计数（4个View×每View最多2个已接管手势的目标），禁止普通请求借用。独占token可随原release请求移动，不能clone或再取得一次；只在实际Main请求退出／unused owner丢弃时归还，不冒充native已结束。**原生API目前只实现全局8上限；每binding最多2及实际receiver／dispatcher使用必须由下一段wire接入证明。** 不增加executor、每手势线程或每帧任务。

每份原生释放预留还提前持有原模式查询Job／Ticket、原mouse两份128 B payload＋实际metadata及2 KiB工作区。查询只有真实release到达后才排进原FIFO，不能插入尚未结束的输入scope；不是在press时取一份会过期的模式缓存。模式依原2s鲜度，过期不自动重查／换路；release的操作期限从真实接管该事件起算，dormant资源不因没有鼠标移动变成传输故障。已经开始的不可取消查询继续保留自身额度至真实返回。

为接入层预付一个4096 B帧buffer与4 KiB后续metadata，共8 KiB，按共同32 MiB池计费；owner随原请求及组装对象移交、不重复收费。它不改变每连接两项／8 KiB**编码输入**保留或96 KiB普通action上限；额外metadata是另一个已记账成本。当前Input／Request／Submission的sizeof＋512 B有编译期预算守卫，这不是解析器／socket／隐式channel全部开销或RSS已闭合的证明。预付Protocol buffer尚未由线上receiver消费，不能据此声称全路径无配额拒绝。

旧writer、epoch或scope不能使用该owner；取走只能一次，未激活取消只丢弃资源，**不合成mouseup、Escape、回答或批准**。原binding关闭必须由其owner丢弃未用预留，已经开始的native工作按原不确定合同结束；lease本身不替代Client和本地generation撤权。共享copy／几何变化、模式或目标变化后的gesture处理与真实最终位置仍属完整wire／UI交付，不能靠保留一个token绕过。

[原生预留合同](../TERMINAL_TRANSPORT_GESTURES.md)及[实际记录](../testing/results/2026-12-05-terminal-mouse-release-reservations.md)区分真实原队列饱和、惰性API和Windows待验。Go outbox／parser／Input owner、专用Main请求构造、手势生命周期、copy释放／yank与完整Connection／UI仍未接通；未新增或广播mouse feature，默认v2关闭。此阶段解决准入与顺序前置，不能把它写成“所有鼠标松开必达”或Windows现场freeze已修。

### 4.21 Connection、Screen与本地目标权限（实施中）

从`886e811`继续：显式v2 Connection候选必须接原workspace writer，复用通用按键策略；本地`ViewTarget`包含不可混用的Session／Run、view generation与该绑定取得时的deletion generation。UI在首个Next前绑定、每次应用画面时复核，disconnect／删除先撤权；同一对象不得换Run或在撤权后重新绑定。删除无关Session只推进全局刷新代次，不使其他活动绑定获得新cookie或被无故撤销。Manager的显式候选入口复用持久删除检查，Backend复用原endpoint／实际pane与bundle验证；正常OpenTerminal／Dial不选择候选。

类型化view投影为Screen时，新增metadata／装饰对象先取得同一预算；行／样式使用同一packed owner的只读借用，不再保留第二份完整Row／Run／颜色字符串数组。借用的文本／链接须保留原typed owner。UI消息转移owner，迟到、失败、替换、关闭、删除和缓存淘汰均显式Release。缓存使用独立、先付费的深拷贝，不能携带可用于Apply的实时frame身份；缓存上限仍四项／512KiB。旧普通Screen无需owner，旧协议不会因此升级为native完成证据。配额不代表allocator／RSS已完成验收。

画面先在Model接纳，再将ACK交给原有保留槽／writer；Apply不做socket等待，也不能依赖下一个按键或poll才提交ACK。ACK仍须经过原Write返回屏障，后继输入等待该证据；重复Apply不重复发送。候选适配器仅一个Next和一个原writer操作可在途，队列满明确未发送；未发布完整鼠标／复制能力。暂复用已有工作区Refresh触发checkpoint，不增轮询线程；自动推送与delta仍按C独立完成。

### 4.22 接收装配与输入metadata的连接级预付（接收与metadata已局部验证，mouse交接待接通）

2026-12-05核对Go/Rust实际常量：control为8KiB、action为96KiB、物理记录64KiB、view为2MiB。同步纠正第4.20节将普通action误写为128KiB的文档错误；没有改动或放宽协议限制。

释放的保留不能在读完header后再次竞争全局装配额度。短期接收端采用一个连接级、先付费的96KiB action scratch，与已有8KiB control scratch分开；完整header／offset／总限不变，控制可在action分片之间通过，消费后清零已用action范围。不将scratch变成第二队列或截断消息。四View的额外action scratch上界384KiB，计原32MiB池；初始配额不足在首屏／输入开放前拒绝。须测实际堆／RSS与同条件延迟，不仅检查token。

输入保持32项、普通30项／248KiB及两项／8KiB释放保留；连接建立时一并持有256KiB payload与32×4KiB metadata容量，原Native payload／查询／完成／Main预留仍独立。payload另有32项／256KiB原子容量检查，失败回滚，原件释放才归还；metadata owner跟随Request及结果Pending，直到原接收／交接对象退役。Main响应通道限制一项，全部try_send，不在Main阻塞或忽略失败。实际release通过同一规范schema、binding／手势和原目标复核后，才移动相应预付owner，不允许普通输入借用。原生独立API的8KiB Protocol合同保留；接入时允许以已计费的连接owner承载该容量，避免再次从全局池取同一成本。资源预付不是原始Win32记录、权限、物理内存或已执行证明。

已用原Ingress在全局池占满后仍完成一条300B input的RED→GREEN，接收scratch不再按action重新取配额；这尚不是合法release解析／交接已通过。Socket另按实际BufReader容量计费。还须证明完整合法release在满池时可解析／交接，普通输入不能占释放额度，半帧与真正超限仍终止；再接鼠标手势和原native fence。完整基础／默认入口／Windows门禁保持关闭。

### 4.23 程序鼠标的显式连接候选与可观察首因

从`886e811`继续的局部接入见[Connection／鼠标执行记录](../testing/results/2026-12-05-terminal-connection-and-mouse.md)。新`program-mouse-v1`为可选位256，须同时选择input-receipt；仅显式隔离入口选择，正常runtime不注册／广播，默认selector保持关闭，不据此宣布完整base。普通shell／旧前端的legacy入口不改用它。

每个真实事件以有限action、button、三种modifier、pane坐标、view epoch/seq及原press request ID表达，不接客户端PID、raw VT或Win32记录。Go发送前检查当前已应用基线；后端接收和原Main再次检查binding／writer epoch、当前pane、实时几何与mode。每binding最多两项手势：press准备中、原fence已written、真实release关闭中；只有原native结果可推进，不把Main接管当完成。真实up若被stale／capacity等明确拒绝，不得把已written的按下重新武装；该binding单向终止，只有written或已确认mode-ignored可退休手势。主动resize／copy在真实释放前拒绝，外来client改变坐标空间则撤销原binding的手势权限，不补发up；单独alternate变化且格坐标空间不变不误伤正常TUI手势。取消／关闭不用新binding重放或制造新的鼠标事件。复制指针／yank的可靠宿主交接仍是下一步，不能用本项程序鼠标替代。

Go在press开放前预付一份4KiB未来释放编码及后续operation metadata；普通30项／248KiB不能借用最后两项／8KiB。release走原唯一writer、输入序号、结果与退休累计credit，metadata随真实在途operation保留到Write退出／退休；binding关闭仅丢弃未用预留。接收端的固定scratch与连接级Input容量沿4.22；后端真实release构造移动原专用Main token，再排已付的原模式查询／原native job。惰性owner不是批准、不是主动mouseup，也不是连续满额或RSS已验收的证明。

终端实时跟踪模式决定报告类别：None不报告、Press只按下／wheel、PressRelease不报告motion、ButtonMotion仅持键运动、AnyMotion允许hover；编码分别为legacy／UTF8／SGR，legacy超出可表达坐标明确拒绝，不截断。Windows保留原combined route和console snapshot；当前非SGR以及需record bypass的带modifier组合在副作用前拒绝，待原生证据和后续适配，不掩饰为通用Windows鼠标已完成。旧native双渠道是否重复仍须实机核查；Unix原PTY的逐字节一次性证据不替代它。

已确认模式不报告时用`mode-ignored`明确未写入。仅mouse operation可在received后依据原fence的NoQueuedEvidence得到此终态；不能将普通键或部分native失败降格为忽略。未开始的局部mode／capacity拒绝在UI显示未发送并保留连接；协议错误、已开始但不确定及真实native失败仍终止原binding。适配器等待下一Screen时必须保留core首因及declared/read元数据，禁止用泛化closed、后续好帧或UI状态覆盖。

同一预算的Screen不复制整屏Row／Run：由`RowCount/RowAt/RunCount/RunAt`借用唯一packed typed owner，生成SGR时转换颜色；缓存单独深拷贝、无实时frame权限。异步Markdown解析先克隆有界link字符串，避免一个链接保留整份画面。尚未接通C的重建前，稀疏delta不能直接投影为完整Screen。副作用／输入、缓存、首因、copy cursor及老协议语义各有针对性回归；完整B、资源／公平性、C与D继续按第9节验收。


### 4.24 可靠宿主请求的本地权限与物理输出完成（实施中）

`NextEvent` 与现有 lossy `ClipboardSource` 不互相转换。Connection 只允许一个本地待消费 owner，绑定 Manager 确认的 Session/Run、View generation 与删除代次。UI 接管消息不能授予权限；实际发起前 `Claim` 原子复核并只允许一次。切换／删除／关闭撤销未 claim 的请求并释放；已 claim 的请求只完成原尝试，不移交新目标、不自动重放。订阅程序 OSC52 不授予读取剪贴板或审批权限。

固定 Bubble Tea v2.1.2 的 `clipboard.go:30`、`tea.go:848–849/940–964/1323–1359` 表明，`Sequence(SetClipboard, done)` 的 done 只证明控制消息已被主循环接管；`execute` 将控制序列缓冲，原 `flush` 才调用宿主 Writer。可靠事件不能据这个 done 提前归还信用。本地实现给工作台唯一输出 Writer 安装一个有界单请求 fence，保持原 Fd 与终端检测；只匹配由 ASD 已允许策略生成的 OSC52，不把子进程原序列直接发给宿主。直到对应字节的原 Write 返回才分类 request_sent／failed；短写按失败，已进入 Write 的 owner 直到退出仍计费。只证明发送，不查询或宣称宿主剪贴板已接受。

全工作台至多一个 clipboard 副作用在途，legacy 与可靠事件共用此屏障；没有可观测 Writer 的嵌入 UI 不执行可靠请求。慢宿主不阻塞 Model.Update 或网络 reader，不能开始第二个副作用、提前释放 payload 或重放。退出 Program 后关闭 fence、撤销 binding、完成仍持有的 owner；未执行的 UI 命令同样可回收。输出失败使用固定安全错误，不记录 payload、其 base64 或摘要。生成／匹配／缓冲存储在 effect 发起前保守预付并到真实尝试退休才归还；整体框架 renderer／OS RSS 门禁仍另验。

依据为本地固定依赖源码（不是 Context7 返回的 beta.6 通用索引）；独立实现，不修改／复制框架代码。Windows 实体 clipboard、慢宿主和退出行为仍须原生验收。此节不声明用户 yank 或完整阶段 B 已完成。

### 4.25 原生复制交互与原请求 yank（实施中）

新增可选 `copy-interaction-v1`（位512），依赖 input-receipt 与 copy-state，先交付键盘／prompt／可靠yank切片。另注册 `copy-pointer-v1`（位1024，额外依赖copy-interaction），在真实手势／未来释放准入闭合前不广播、不选择、不开放指针执行；schema可预检不等于运行权限。仅完整实现对应切片后在隔离候选声明。普通终端键和程序 mouse 不借此能力变更。CopyMode／CopySearch／CopyGoto 的文本、有限 canonical key、左键选择和 live-page drag 使用同一有序 copy mutation、当前完整基线和原引擎，完成后等待新基线；不转换成 PTY 字节，不运行任意控制命令。模式在观测后改变时明确拒绝，不能把 copy 文本落到恢复后的 shell。原引擎退出 copy 后丢弃同次剩余字符的规则保持，release／repeat等不能表达的信号不伪造。

用户 yank 在原操作处取得原 binding、request ID、pane epoch 和单调 source event ID；只投原发起者，不广播。与程序 OSC52 共用来源序号及独立连续 delivery seq，但 source／audience 区分 `user_yank`／`origin_binding`，非零 request ID。不得从快照根 clipboard 字段补抓。原生 key binding 可能触发 yank，必须在进入原 handler 前安装有界作用域；同次 yank 只走客户端可靠 host 出口，抑制后端系统 clipboard 与 legacy OSC52；非ASD旧操作保持原行为。配置有外部 copy-command 的模式须明确拒绝，不能执行未审阅的新副作用或以第二个 clipboard 出口绕过合同。

选择提取在构建文本之前核对原选择、滚动偏移、格范围及有界访问／UTF8字节预算；临时文本先预付，过大明确拒绝、不截断，所有分支恢复 parser 原滚动位置。普通底层 copy buffer／寄存器语义与 transport reliable payload 分开，存活和资源计数分别核对；不得以释放函数返回的临时租约宣称后端原生 buffers／整个额外池已归零。发布失败／满额不得恢复后端 clipboard 出口或重试同次 copy。

interaction 的 copy_result 明确带 `yank_event_id`（0表示无yank），与独立可靠事件在任一线上顺序匹配后才交付host权限；最多64个有界origin owner，非yank／明确拒绝／排队取消及时退休。结果已确认而来源未到最多30s，不由pong或其他view续期；坏ID／未知原请求不能授权，重复delivery还复核原request身份。该确认不是宿主完成，仍须第4.24节实际Write和消费回执。

复制指针与程序 mouse 不共用编码或权限：copy 用 signed 有界格坐标保留边缘滚动，原按下／拖动／真实松开顺序沿 UI 有界队列及最终位置；鼠标报告模式或 native copy prompt 等不适用状态拒绝。真实 release 仍须有原手势／代次，不能在导航／删除后合成 yank 或原生 up。共享同 pane 的 copy 状态继续按本 ADR 第一版边界，不宣称多client选择独立。

键盘切片的就绪是两步：UI 在创建异步 reader 命令前同步启用当前本地 target 的 consumer；首个 copy 输入沿原 applied-ACK／input gate 完成订阅，不能依赖 goroutine 调度顺序。该启用只允许接管数据，绝非宿主调用授权。缺少可观察 output 时本地拒绝且不花 wire 输入；策略关闭返回已知拒绝，不误报终端断开。后续明确输入使订阅重新可用时，完成消息只在 reader 真正空闲时重启一次，不加每帧轮询。

同一回归暴露的 UI read→Update 交接采用单槽 owner：命令只向独立锁内 slot 交付 Screen，Model.Update 在所有正常 observer 前取走；关闭／换代释放未取 owner，迟到 publish 直接释放。正常消息不会绕过诊断或表单观察；不为每帧另启清理 goroutine，也不靠 finalizer。已取走的画面仍按原 snapshot/cache 的显式 Retain／Release 管理。首次Open也使用同样的单槽交接，在消息尚未被Update接管时关闭原View连接与首帧；不会结束原Run，迟到publish不能复活旧连接。

| 组合／边界 | 本键盘切片合同 |
| --- | --- |
| 新交互候选＋512 client | 原 CopyMode／Search／Goto 文本／canonical key／prompt／内建和有限同步 `send[-keys] -X` binding；原请求确认的 yank 走可靠 host |
| 旧 copy-state client／无512 | 原12项命令／字段不变，不发送交互动作；不借 legacy 重发失败操作 |
| 原 legacy client | 原 copy engine、buffers、clipboard 策略不变；不是新可靠回执证明 |
| 无可观察 host output | 不启用 consumer，不订阅／执行 copy 交互，已知本地拒绝保留原连接 |
| set-clipboard=off／external copy-command／任意命令 binding | 当前512切片在执行前 mode-refused；包括非yank导航／prompt也受此保守限制，后续须按实际效果收窄，不能写成完整复制体验 |
| 选择／工作预算 | 原选择 UTF8／临时单行≤64KiB、预检访问≤65,536格、交互总步骤≤65,536／单count≤200；超过明确拒绝，不截断；不是全500×200任意选择支持 |
| copy-pointer-v1／1024 | §4.32已接显式候选Backend／Connection／UI及原Main手势；正常endpoint支持mask／注册与默认selector仍不开放，完整生命周期／资源与Windows门禁继续 |
| Windows／完整base | 交叉构建和Unix原引擎不签收Windows；A2总体池／B完整交互公平性／C／D和默认启用门禁保持 |

已进入wire的resize／copy即使得到已知refusal，也已消费原view信用，Connection须立即标needsCapture并唤醒原Next，不能等周期Refresh或让后继操作沿旧ACK继续。普通本地准入拒绝不花信用、不触发capture；未知／部分执行仍只读。重建后后继真实新输入获得新序号，只发送一次，绝不重发被拒绝的原输入。该合同同时覆盖stateCommand与copy键盘路由。

本切片的 RED／GREEN、原 native clipboard 负控及完整检查见[实际记录](../testing/results/2026-12-05-terminal-copy-interaction.md)。临时文本／origin租约不冒充整体资源账或Windows纯闲置修复。

### 4.26 Go接收装配先付费与不可变存储转交

2026-12-05从`f904942`继续核对，发现原Go `ViewDecoder`在decoded预算不足时仍读入2,019,373B，直到完整JSON后才拒绝；2MiB线上上限仍有效，但临时装配／逐片副本／raw string复制不属于已记账的typed owner。本节闭合这条接收差额，**不等于全部A2／RSS验收**，不提高任何上限或更换协议。

同一Decoder的message ID历史从AUTH后的bound直至后续消息保留。owned模式先预付固定control8KiB／metadata，再接管binary读入；原普通API不能混用。完整header先验证kind、size、offset、message-ID历史与单条上限，再为完整声明body及装配metadata取同一8MiB份额，成功才分配和读取正文。续片直接进入该唯一数组，control可在片间穿过；预算不足报告`message/budget-limit`、声明的逻辑body长度／body已读0（物理header另计24B），不读／截断正文。半帧／损坏终止并释放部分owner，正常无输出期限不变。

完整view由opaque owner验证schema和scope后将同一数组转给typed immutable owner，逐行语义不变；原始payload只计一次，不再另外复制整条raw string。外部任意`DecodeView([]byte)`仍复制，不能采用调用方可变存储。`OwnedMessage.Borrow`只读且只在Release／转交之前有效；control slice限制capacity为实际长度，退休清零，debug格式固定脱敏。非view的`ViewDecoder.Next`数据借用仅到下次Next／Close，调用者必须显式Close；default decoder／旧wire均不改变。

转交独立实现，使用本地固定Go1.27.4 `src/unsafe/unsafe.go:256–264`的String合同：字符串存活期间不得修改字节。数组由owned decoder独占分配，转交后永不复用／写入，typed string保活，最后Release才退raw租约；普通外部byte slice没有此入口。原始／packed／escape arena的重叠仍预付；GC／allocator／OS内存另测，租约不是RSS。

control进展不重新竞争普通view预算：固定8KiB scratch及一项metadata在建立owned decoder前付费，单consumer持有到解析／Release，持有时不读下一项。关闭不提前释放正在使用的control，结束后才退费。Go收发循环不新增worker／轮询。`Connection.Close`仍只撤权；既有Core.Close本来等待原worker。新增`WaitStopped(ctx)`只观察已撤权后的原reader／writer／supervisor退出，单总体期限、无输入／取消／重放或提前退费；它不证明外部Screen／event／API结果owner已结束。

实际源码／TDD、500×200合法密集编码的五组分配对照、真实Go＋冻结Rust互通、兼容与Windows范围见[接收预算记录](../testing/results/2026-12-05-terminal-receive-budget.md)。没有改变wire／Rust runtime；不把此处存储转交称为行delta，不把编解码探针称为TUI实体反馈、完整公平性或Windows闲置修复。完整Core／outbox metadata、native／overlay／OS及第9节资源门禁继续保留。

### 4.27 Core常驻描述符先付费与退出退休

从`f503b58`的Go接收owner继续补账。真实连接在释放首帧后只记decoder8,424B，少于Core＋decoder描述符下界16,280B；常驻Core表／binding／bufio reader因此还未进入原预算。本切片先对Core结构、binding结构、明确4096B reader及其描述符／有界标识长度，在分配前取得同一8MiB的保守租约；非法options不分配Core，失败关闭本次连接。未提高预算，不宣称覆盖operation／outbox payload／channel／native／OS全部成本。

固定三个现有worker在启动前登记；各自仅在原函数及原defer清理退出后退休，最后一个done在退休后关闭。Core租约只有closed、全部worker已退出、原operation表已清空时才归还；完成但未消费／原Write未返回的操作不能因为pong／Close／WaitStopped先退费。原slot退休也检查剩余Core owner。没有新增worker、定时轮询或每事件任务；Close与输入重放合同保持。

真实net.Pipe原Write暂停、早到pong、关闭、调用者结果及最终预算归零，与父版本作RED／GREEN；详细证据见[Core描述符记录](../testing/results/2026-12-05-terminal-core-descriptor-budget.md)。这是A2的又一局部，不把常驻结构报价当全体堆／RSS或完整公平性通过；其余队列／临时对象与第9节预算继续补齐。

### 4.28 操作owner、控制替换与固定队列容量预付

基线`0b3a5e0`只补常驻Core；新回归确认控制请求未计operation／done／payload，普通input也只计编码。所有控制owner先预付descriptor、一个保守256B信号容量及两份≤512B控制buffer，再编码／分配／入队；双份用于同一未开始累计回执替换时旧新暂存，已开始记录仍不可改。普通input／鼠标移动另付descriptor和done，正文继续原OutgoingInput租约；失败不花request／input序号，不留下探测／view状态。

真实鼠标release沿按下时取得的descriptor／信号及未来完整帧额度，不在总预算已满时再申请，且不编造松开。普通owner一直等完成、消费者接管、FIFO出队及原Write退出才释放；仅取消排队、早到结果、端点关闭均不提前退休。Core另在启动前报价固定outgoing backing、八个channel／监督timer和最多64个event完成信号；这是保守容量预算，不是Go运行时ABI或堆／栈／OS实测承诺。

[操作预算实录](../testing/results/2026-12-05-terminal-operation-budget.md)保留4项RED、原writer／满额真实release与父路径回归。监督独立、保留progress槽、请求FIFO和生产默认关闭均保持。native临时对象、goroutine栈、物理资源与整组饱和公平性仍按第9节独立验收，不能把账面容量当工作集通过。

### 4.29 复制指针必须引用原手势，未来帧不能临时抢额度

当前1024仍关闭。两端codec补`copy_gesture`：down／drag-begin等于原request_id，drag／up非零且早于本请求；其余动作禁止携带。字段是绑定内关联而非权限，不能代替native共享copy原点／选择变更代次、当前基线、Session／Run和删除代次。signed边缘格沿原有边界，不钳成另一格或伪造物理mouseup。

Go未来release编码器在真实press准入前取得固定4KiB owner；只允许原gesture的真实up填入一次，使用同一个copy suffix构造器，保留普通键盘／状态及程序mouse字节。额度满仍能填入，错误尝试不消耗空owner。详细RED／GREEN与范围见[手势合同实录](../testing/results/2026-12-05-terminal-copy-gesture-contract.md)。

这一切片仍不是pointer交付：原Main／raw input／future reliable yank及origin容量、native共享copy变更撤权和Connection／UI尚未闭合，不能把合法schema或已预付Go帧当完整手势保证。后续须先验证另一client改变copy／滚动／选区、切Run／删除、取消和慢consumer不能将迟到up作用于新页，再启用1024；撤销只退休原owner，不猜用户选择或合成yank。

### 4.30 未来复制事件的原池转交与不可代用预留

[预付事件切片](../testing/results/2026-12-05-terminal-prepaid-copy-events.md)继续补1024的必要资源边界；不因此启用pointer。Lease可将已付容量分拆到同一pool，不能先release再重新take；未来文本／编码frame在原额度内生成、移交不可变SharedText，实际对象先析构再退休其容量。普通事件编码与预付编码共用规范序列化，不产生两个协议表示。

每binding最多一个未来copy yank预留，计入既有64项／256KiB事件额度；事件尚未发生时不分配source或delivery序号。预留是不可clone的opaque owner，以对象身份核对，不能用另一个队列中相同整数ID代用。Drop只原子取消，不重入State；下一原队列操作清理固定引用，避免Main请求在State锁内退休时死锁。未消费与原Write未结束的实际事件继续原合同，不以取消预留清空其他事项。

原Source提供按真实binding／订阅预付文本和未来frame的API，实际release才生成原request的user_yank，拒绝空／过期来源并保留空选区无事件语义；encoder owner到原writer的完整Write结束才退休。原程序OSC52及无预留键盘yank仍用原路径，未提高96KiB action／64KiB record／2MiB view或全池限额。prefix先验证selector、source序号及文本边界，不能因有预留就发布损坏JSON。

容量不足发生于press之前时是请求拒绝，必须作为transition的结果值返回；不是导致LINK的终止Err。真实scope／stream错误仍锁存终态，已发生副作用后的异常不降级、不补发。本轮组件对照已经捕获并修正这一区别，Source／queue真实模块与synthetic Shared外壳的证据范围分别标记。

这些API和消费端已存在，不等于Native Main已从真实press创建预留。native selection临时文本／Main准入、共享copy变更代次、Go origin／gesture owner、Connection／UI及完整公平性／C／D继续；1024与生产base仍关闭。

### 4.31 原生共享copy状态的不可回退代次

原psmux的AppState仍只有一份活动copy上下文，不声称每client选区独立。为该原生上下文增加Main线程的单调authority；不随pane停放的CopyModeState保存／恢复，饱和后失效，不回绕。原生copy变更入口、旧键盘／鼠标／send-keys -X、prompt、进入／退出／重入、真实重建与resize等撤销旧authority，即使坐标又恢复原值也不能授权旧选择。只读capture／序列化、save、普通live输出及空闲poll不递增；序列化确实修正copy页原点时才变更。对无效果的显式变更命令采用保守撤权，不靠快照坐标哈希猜身份。

完整view在同一Main捕获内保存内部copy stamp，不改变wire JSON或旧客户端合同。v2 copy执行前仍先检查Client绑定／writer epoch，再对照该已应用view的stamp；失效返回已知`mode-stale`，消耗原view信用并按既有路径重取checkpoint。不能用新的capture为尚未接通的旧pointer gesture自动授予权限；后续手势还须保存自己的stamp并在各次真实drag／up再次核对。

[实际RED／GREEN](../testing/results/2026-12-05-terminal-copy-authority.md)分别记录固定源码测试overlay、真实原生后端／Go和构建。此项已保护v2当前copy状态／键盘入口，不等于1024、Connection／UI或完整B／C／D完成；生产base仍关闭。

### 4.32 真实copy手势与两端预付的可靠进展

在显式、隔离的1024候选接入原Main的down／drag-begin／drag／真实up。新按下在改变选区前取得原binding未来yank、选区临时提取上界`6×65536+1024`、未来Context 4096B及原protected Main permit；复用原32项／256KiB输入池的2项／8KiB保留，不给copy另造PTY／Win32通道。真正up接管这些owner，Context只拆分原提取额度并由原Source发布；空click不产生事件。无新goroutine、无每帧全文扫描。native copy buffer／snapshot的原生核心成本仍须物理计量，不冒充全进入传输池。

手势保存独立于view的原scope、G和native authority stamp。原按下成功／真实motion之后更新stamp；up从reader取得同一owner及Main permit，原Main再次验证scope／stamp。另一client修改再恢复同坐标后，即使已经获得新checkpoint，也不能重授权旧gesture。新press或同连接有序非pointer操作退休旧预留；断连只释放owner，不合成up／yank。**UI仅丢弃手势但没有后续有序输入／关闭时，native预留仍有界保留；显式无副作用cancel的完整生命周期仍须补齐，不能据此签收完整B。**

Go专用入口在press前取得未来4096B帧、descriptor／signal及64 origin表中的未来槽，up绑定真实后继request且不重新申请普通槽／origin。普通CopyStateCommand禁止绕过。Backend显式候选仅按实际offer选择；Connection复用当前Session／Run／本地generation／删除代次、applied ACK和原input gate。UI沿原FIFO／motion seal与最终真正drag位置，不能把新的静态Pointer接口误当旧runtime能力，copy接口也不能授权legacy program-mouse fallback。原prompt／modifier／焦点及旧回调保护继续。

本轮双满探针发现发送预付之外的两个实际缺口，按traffic class补齐，**原Go 8MiB总额不提高**：

1. 在event订阅之前预付一个1MiB接收子预算，涵盖64项／256KiB可靠队列、其解码文字及为判定队列越界而读入的一个最大96KiB候选。原raw owner与typed clipboard沿同一子预算，不向已满普通画面池重新申请。program与yank都在该固定窗口内，不能让program偷走未来yank之外的无界容量；原source／序号／origin／队列验证和host权限不变。每连接只创建一次，覆盖原reader生命周期，避免取消手势累积一串大预留；它不预分配1MiB正文，实际buffer仍按声明有界创建。
2. 构造Core时预付16KiB子预算给四类原保留control槽：applied ACK、event received、event consumed、automatic health。只保留槽而从普通池申请descriptor仍会失败；原守护／队列不增加。每owner覆盖descriptor、signal和两份512B替换payload，四项报价必须落在16KiB内；普通Probe不得借此额度。未完成Write／未消费结果不得提前归还。

子预算均由原父额度担保，Close只停止新准入；父预留在原reader结束且所有子owner退休后归还，不能靠一条早到结果释放真实存活内存。这里是逻辑额度，不是RSS：1MiB／16KiB预留本身只分配小型metadata，不等于空闲时分配同样大的数据buffer。默认legacy路径不受v2子预算影响。

[实际证据](../testing/results/2026-12-05-terminal-copy-pointer.md)区分：真实Unix PTY／Main与Go、synthetic UI peer、逻辑双满及Context负控、正常未注册runtime的Windows交叉构建。已复现10,487B事件在正文读前因普通额度满失败，以及1824B控制descriptor仍借普通池失败；没有以提高2MiB／96KiB／32MiB或8MiB上限掩盖。Windows纯闲置freeze仍未复现；wheel、copy policy／cancel收尾、完整资源／公平性、自动画面同步、C行delta与D仍继续，不开放生产base或默认1024。

### 4.33 原手势的有序取消与执行前容量拒绝

[取消后续](../testing/results/2026-12-05-terminal-copy-cancel.md)补齐§4.32的无后继命令取消。未发布的`copy-pointer-v1`合同增加`pointer-cancel`，沿原Input序列、binding与原非零`copy_gesture<request_id`；坐标只能0/0，payload为空。使用真实按下时预付的4096B帧／descriptor／origin和原Main保留，不临时抢普通额度。它是原owner的退休，不是button-up、Escape、清除共享选区或yank，不能代替实际松开。

取消必须在原press已完成Write、明确applied和credit之后接管；Main已安装手势才发布该结果，旧press无法越过同序取消重新安装。UI先seal可替换motion，再将取消排入同一原writer，切Tab继续等待原pending／drain，不能关闭读屏而让后续copy命令等不到checkpoint/ACK。旧UI代次、删除、hard disconnect沿原撤权／close释放；不向新Run补发。对不支持此可选接口的legacy连接保持原行为，不尝试新wire或临时legacy旁路。

native只取出匹配原binding/G的预付owner并释放，不调用鼠标／PTY／clipboard。另一client改变共享copy状态、authority或模式后，取消仍可退休本连接owner，但不得回退／清除对方画面。结果是typed applied＋`yank_event_id=0`，不是`input_written`；仍需新checkpoint，不能把这个结果当新的格权限。关闭与迟到Main沿同一closed仲裁，不能重开binding。正常runtime的1024能力和默认selector保持关闭，历史已发布runtime未提供该未发布能力。

同轮实际满池探针确认：copy键／文本原`Context`申请在副作用前失败仍会经终态入口关闭binding。现在所有非release交互先取得Context，失败为`native-capacity`值拒绝，不执行原键处理；资源释放后同一连接可checkpoint，原shell不重启。执行开始后的capture／native／event失败仍保留原uncertain／终态，不能借此当作安全未发送。

此为B子项，不关闭通用wheel、clipboard-off／external binding策略、A物理资源／公平性、C行delta或D。Windows实机仍单列。

### 4.34 本地准入成功才转移原owner；语义滚轮分别报告状态与native完成

[实际后续](../testing/results/2026-12-05-terminal-semantic-wheel.md)先复现本地拒绝也提前丢Go copy owner：普通队列／预算满、view-credit不足、新press替换失败均会让原未来帧和origin被释放。现在后继命令全部准入成功才退休原owner；新press先取得自己的未来资源与描述符，再转移。拒绝不花request id、不改原预算或手势；原真实up／cancel仍能在普通预算满时使用原预付资源。native已接管后的明确结果／uncertain继续按原合同，不在Main未执行时伪装已取消。

`wheel-v1`（2048）独立协商，依赖16／128／256，正常支持mask／注册／默认选择继续关闭。采用同一有序Input，保留真实格和修饰键，在原Main按真实copy／VT／已观察console mode决定历史或程序路径。原始Win32记录、进程名猜测、未协商alternate-scroll和多发Enter均不作为fallback。实际历史操作报告state，原native队列完成才报告Written；两类证据不得互借。详情与兼容矩阵在[滚轮合同](../TERMINAL_TRANSPORT_WHEEL.md)。

Main按同一parser快照取得实际几何／copy／offset／alternate，与原binding基线和copy stamp核对；取parser在Shared锁外，防与OSC52 callback反向取锁。旧页／alternate转换后已过时的格返回mode-stale，保持原输入退休信用，下一输入须新checkpoint。普通输出导致的真实模式变化由后端决定，不要求Go猜哪个Agent正在前台；复制仍是pane共享状态。

UI不再把Ctrl/Alt/Shift wheel变成无修饰Scroll。新可选接口保留信号，legacy只能无修饰走原Scroll；无法表达的modified wheel明确拒绝，不断开、不制造按键。Windows Terminal最右侧宿主滚动条仍在宿主层，本轮不改设置或宣称其现场卡顿已修。

此轮仍是B子项：clipboard-off／external command／binding策略、完整资源／公平性、自动视图同步与C／D门禁保持。mode-ignored不证明完整Win32 record-only、PSReadLine或Windows鼠标兼容；交叉构建不升级为实机证据。

### 4.35 关闭host投递不应关闭本地复制；策略变化撤销旧手势

[策略后续](../testing/results/2026-12-05-terminal-copy-policy.md)细化并替代§4.25对clipboard-off的整段交互拒绝。原生明确`set-clipboard off`时，导航／search／goto、选区、本地paste buffer仍走原copy引擎，scoped Context始终抑制legacy系统clipboard／OSC52／外部命令出口；typed结果的yank id为0，不生成可靠事件，不借它宣称宿主已复制。外部copy-command和未知绑定的其余保守限制不在此放开。

Go单独记住完整写入／合法回复结束后的负订阅观察，不能以未订阅、未完成请求或缺少可观察宿主冒充off。原Connection仍要求当前目标及已注册的host consumer；只有合法backend disabled回复可让本地交互继续。原生当前策略为on却未建立可信订阅时继续明确拒绝，不借Go的旧disabled观察获取host权限。关闭／新binding清除此观察。

真实按下在off下仍先取得原G／scope／authority、未来release帧和Main／提取／Context额度；它不预留不会发布的native未来yank。Context对host权限只能取交集：没有原未来yank的手势不能在真实up时临时申请／取得宿主投递权。Go仍保留有限origin元数据，接受0结果后按原生命周期退休；并未提高8MiB／32MiB／事件队列限额。

策略变更同时递增原copy authority，阻止off/on ABA：同样可见选区和新checkpoint不能恢复旧press。原生回归已复现旧候选在off→on后接受旧up；新候选返回mode-stale／原credit，保留原shell及画面。旧cancel仍只退休自己的owner，不改共享选区；已有事件的消费合同不在此重写。

新旧隔离候选混用时，旧后端可继续保守拒绝off交互，不能失败后经legacy重发。正常runtime／默认入口仍关闭。完整资源、公平性、其余B、C和Windows D继续独立验收，策略修复不代表已解决Windows纯闲置断连。

### 4.36 完整画面接管回执与有界变化通知（实施中）

完整且校验通过的不可变Screen由Connection接管后，沿原预付progress槽排队ACK；不再等待Model.Update或宿主绘制。`ApplyViewTarget`仍逐次核对本地Session/Run、View及删除代次，只有它能开放该画面的输入。ACK不代表宿主显示、Agent接收或native写入；未完成原Write不提前退休owner。

阶段B的checkpoint自动同步采用独立可选`view-notify-v1`（4096）：原Main既有循环比较当前可见parser身份／修订、尺寸、cursor shape、copy authority、页面原点与有界metadata，不扫描／编码rows。与capture共用status／prompt投影并逐字节比较；64KiB metadata buffer先从原32MiB池报价，既有循环观察到期，不另设timer／唤醒。每连接只保留一个dirty描述和一个已通知标记，写出`view_changed`（binding、原view_epoch和seq）后直到下一次一致捕获不再发送；冻结copy背后的live输出不单独使可见parser变更。通知没有终端正文，也不作为health／任务运行证据。

Go原reader校验协商与身份，将通知合并为一个预付信号；原Connection.Next在UI既有读取预算和输入gate内取最新checkpoint，无新增轮询／每帧worker。捕获准入原子消费旧通知，pending capture期间的旧基线通知不创建第二次捕获；该期间后来发生的变化由后端下一次合法基线通知覆盖。原Main同一次捕获刷新通知基线，不能以发送时取一个新revision声称它对应旧画面。旧client不协商4096不收通知，旧runtime不宣告则继续显式Refresh，不重放输入或静默换协议。

新增通知路径不把普通`input_written`等同可见变化；文本、key、paste和程序mouse共用这一判定。真实无回显PTY反例证明原适配器会额外取屏，修复后等实际parser／metadata变化才取；mutation消费原基线、显式Refresh及旧无通知路径继续原合同。由原UI应用授权决定输入资格，不能以减少取屏绕过identity／输入排空。

这是一份在途完整checkpoint与一个待构建描述的自动同步，不是行delta；[集中合同／兼容矩阵](../TERMINAL_TRANSPORT_SYNC.md)与[本地证据](../testing/results/2026-12-05-terminal-automatic-checkpoints.md)分别列明接通和门禁。正常源／私有注册候选使用独立Cargo target并检查入口，拒绝将共享target的缓存产物作为正常runtime。资源／公平性与Windows验收仍分列，默认生产入口保持关闭。

### 4.37 配置复制动作按效果准入（实施中）

§4.25对非空`copy-command`的整体拒绝进一步收窄：明确不会产生yank的本地导航、选择和search／goto输入可以继续；实际可能触发外部复制动作的键／绑定在执行前明确拒绝。不静默忽略用户配置，不新增外部命令执行器，不用后端系统clipboard绕过可靠host合同。未知命令／目标覆盖／pipe／异步绑定继续拒绝。

复制key的token归一化由原执行路径与准入共用，避免把一个modifier token误当普通字符序列；实际动作仍交给原native模式与绑定。实际RED证明`S-y`会误按普通字符并yank，现将Shift前缀交回原named-key路径；这一错误路由也在legacy复制路径同步纠正，旧IPC线格式及普通shell路径不变。text预检按照当前prompt、绑定优先级、pending字符和打开prompt／退出copy的原语义处理，不把搜索中的`y`当复制。已知准入失败拒绝整项时不得先移动选区、改buffer或产生事件；wire已接管的拒绝仍花原基线并按既有合同重取checkpoint。原生执行后才发生的工作限额／提取／I/O失败仍按原不确定与终止合同处理，不承诺回滚或补发。

配置绑定的原生Command clone在执行前从原32MiB池预留8KiB文本上限＋Action descriptor，至同步调用结束才归还；原Context另付小型解析临时量，不以逻辑池满时仍能malloc当作允许。绑定内会同步执行`pane-set-clipboard`／`pane-mode-changed`字符串的命令，在相应hook存在时明确拒绝，包括显式空hook，不隐式执行未经预算的callback链。其他原生hook／完整配置资源仍另验，不宣称所有用户代码已有界。

`copy-command`实际值变化在config与CLI两处递增copy authority，空→非空→空不恢复旧手势；同值保存不无故撤权。新checkpoint只恢复当前视图，不能重新授权原press。原Session／Run／删除、release预付与不重放约定不变。

这不是任意自定义命令或所有hook已获支持；复杂／外部复制仍有明确边界，完整资源／公平性及C/D门禁不因该局部收窄通过。

## 5. 一致视图、行增量与缺口恢复

### 5.1 先减少无变化工作

后端将live parser变化、当前可见行、cursor／mode、copy装饰、metadata分开修订。复制冻结时，live PTY输出不自动将冻结rows判dirty；clock/status等metadata不要求重新扫描全部格。初次／resize／复制页变化仍完整校验对应坐标。不得用不可靠整行宽度猜wrap，不去掉OSC8目标、复制装饰或真实模式换性能。

在后端主循环／parser临界区取得一致、不可变、带revision的视图描述，编码和socket I/O在锁外。一个backend最多一个有界view编码worker；等待期间只保留最新构建请求，不每帧起goroutine/thread。源状态必须在同一一致捕获中确定，不能分别读取行和新光标后拼成从未存在的画面。native输入可能阻塞时复用或设一个固定串行input执行器，原生API不可取消的限制明确记录；不可用每键新线程逃避阻塞。

固定源复核补充：旧psmux已经有每pane的专用writer线程，不能误认所有`write`都阻塞在server主循环。本方案优先复用它们，第6节“native输入执行器≤1”是**新增执行器**上限，不是承诺把既有runtime全部writer收成一个全局线程；当前候选新增0个native执行线程。同步控制台API仍须逐条核对，原有线程／输入队列及OS资源仍纳入完整基线与阶段D计量，不能用这一文义修正降低总资源门槛。

### 5.2 行delta合同

- 每View有`view_epoch`、`view_seq`与已确认`base_seq`。checkpoint给出完整尺寸、全部可见行及cursor/mode/copy/metadata revision；delta按物理行号**完整替换受影响行**，同时携带本次变更的其他组件，先不做逐cell编辑脚本或滚动算法。
- 发送端只对**已ACK的基线**构造下一份delta；至多一份在途view更新。ACK指接收端完成组装、校验并应用到其传输层完整Screen，不代表TUI已绘制／宿主已显示。UI仍只拿最新完整Screen，因此可丢旧显示帧，内部delta链不得丢。
- 等ACK时pane可继续输出，只记录最新候选revision／dirty行集合，不堆积delta链；不能为没看到的中间revision无限扫描／编码。相同cursor/mode/row/metadata不发空视图，health由独立消息维持。
- delta过大／比完整checkpoint更贵时，在同一合法epoch选择完整checkpoint；完整消息仍须过2MiB预算。普通live grid自动滚动可替换全部受影响物理行，首版不虚构可靠scroll操作；主动复制历史翻页的原点变化才按下条建立新epoch。大范围变化不承诺同单行覆盖一样的流量收益。
- 客户端先检查binding、view epoch、base_seq、尺寸、行号、预算；通过后原子应用。重复seq不重复应用；旧seq丢弃并只回已有ACK，base缺口拒绝delta并发一次resync，期间不拿半更新画面做鼠标命中／链接打开。
- attach、新binding、resize／zoom、alternate screen切换、显示live与冻结copy的转换、页原点变化采用新view epoch＋checkpoint，第一版不试图跨这些边界做delta。后台同pane多个View各有自己的同步基线，但**native copy/scroll/search仍按pane共享**；同步独立不等于浏览状态独立。
- 正常基线缺口只在同一有效连接内申请checkpoint，至多一个resync在途；reset/abort必须显式记录，不能悄悄混用新旧片段。身份错／损坏／超限是硬失败，不能用无限resync吞错。两次恢复仍不能建立合法基线就失败只读，等待用户显式重连原目标。

历史继续按既有后端复制视口访问；已有有界范围读取保持其权限／范围限制。不新增全历史订阅、重复本地VT parser或聊天历史存储。将来每View独立历史浏览需要另一个ADR，不能以本协议的view ID作为已实现依据。

### 5.3 独立完整画面组装（C 接收端前置）

`ApplyLineDelta`只在相同已认证scope、预算、epoch、准确base_seq及坐标空间内，用物理行完整替换生成独立的完整DecodedView；不改变或持有祖先owner，不在UI对象原地修补。原输入保留到校验／分配结束，任何失败均不交出新画面。固定工作区、组合后的完整JSON、typed arena同时沿原8MiB报价；完整组合仍受2MiB上限，不能把多个各自合法的delta拼成无限增长的状态。

第一步复用现有严格完整画面decoder：借用已保留的不可变原始字段／runs，先计算完整组合长度，再预付并生成独立JSON owner，最后完整校验及接管。metadata全部来自本次delta，缺省装饰按本次完整metadata语义清除；无反射整树、无祖先链。它仍扫描／组装完整画面，不声称实现增量CPU／分配收益。

已屏蔽的显式链接保持HasLink及空目标，不因其他行腾出预算而重新启用原raw目标；各选中行的有效链接合计超出原64KiB时拒绝整次组合，不能悄悄丢合法链接或退回显示文字。单项无效目标的既有安全策略不放宽。

该函数不赋予协商、ACK、Session/Run／删除授权或resync权限。C后续必须将真实后端已ACK基线、line-delta协商、接收状态机与有限缺口恢复串成一条链并验收后才公布能力；现有Connection仍拒绝delta，正常runtime／默认selector不启用。见[合同](../TERMINAL_TRANSPORT_DELTA.md)与[实际记录](../testing/results/2026-12-05-terminal-line-image-assembly.md)。

### 5.4 已确认编码基线与独立刷新请求（C 后端接入）

`checkpoint`保留强制完整语义；仅协商`line-delta-v1`的连接可发送`view_update`，携带其已ACK的`view_epoch`／`seq`，并得到独立`view_update_result`及一条完整checkpoint或delta。服务端先核对原binding、Idle信用和准确已确认基线；不支持能力、错误身份／基线仍硬拒绝，不能默默猜测或降级输入。首次attach、显式checkpoint和mutation重建仍走原完整路径。

后端每连接最多保留一份有预算的完整编码及固定行范围索引，不另留typed终端或历史副本。原生capture生成新完整编码后，按规范编码行字节逐行比较，无hash碰撞；完整尺寸／页原点或epoch变化时用checkpoint。完整编码先受2MiB检查，delta精确计量且只有比完整更小时才发送。原池支付旧基线、新完整和可选delta并存；ACK只标记对应seq，下一请求前绝不以未ACK画面为基线。旧连接不保留此新增基线。首次实现仍生成完整编码，不声称减少后端全屏构建CPU。

客户端仅显式候选选择能力；固定reader在锁外按§5.3原子组装，成功后以独立完整owner替换传输基线，既有Connection／UI仍只看完整Screen并维持原Session/Run／删除代次授权。ACK写完前不接下一刷新，旧owner按原预算存活／退休；关闭时等原worker及操作owner退休后释放基线。既有无能力路径及正常runtime注册保持。

e197f9ce 步骤尚不将基线错误当成可恢复信号；后续已按下节独立协商接通恢复，原无能力路径保持硬失败。不得据局部正常链路宣告整个C、资源公平性或Windows门禁完成。

### 5.5 有界恢复与重复画面（实施合同）

独立可选`view-resync-v1`（bit8192，要求line-delta-v1）才允许恢复及重复ACK语义；旧line-delta runtime不获隐含能力。正常缺口须是完整且合法、同scope／当前坐标空间、准确对应当前更新结果的delta，仅base不匹配或本地完整基线丢失；身份、schema、record边界、尺寸矛盾及超限仍硬失败。

`view_resync`引用本次放弃的`view_epoch/seq`，服务端仅对当前已提供的画面接管一次恢复，在原binding、原Main/FIFO上生成新epoch与更大seq的完整checkpoint；先发`view_resync_result`显式标明重建，不重置解码器或重放输入。恢复复用view进展保留槽，至多一项在途；原更新和恢复Write均退休后才向调用者交付成功，额度不提前归还。原请求的30s完整画面期限不因旧帧、pong或重建续期。

连续恢复预算最多两次；恢复checkpoint本身不清零，只有之后正常更新得到一致完整画面并实际写完ACK，才证明基线可持续并清零。恢复结果损坏／身份错误／超时立即终止，不为了用满次数盲目重试。两次恢复后再次缺口只读失败；正常空闲不挂恢复期限。

合法旧／重复逻辑seq在完整校验后丢弃，不改变画面、基线、输入权限或health证据；最多复用一项保留owner回送已实际写完的累计ACK。弃用画面单独留两项固定身份，不ACK弃用帧。服务端重复旧ACK是无权限效果的幂等操作，不回退已确认seq或释放当前画面信用。重复物理record ID、未来epoch／错误身份及畸形旧帧不在此容忍范围。

恢复期间保留末帧并标同步，暂停旧帧鼠标／文档／表单推断授权；可选Connection freshness精确校验当前frame，异步文档还复核epoch，沿现有一秒观察给宠物独立SYNC／原pending WAIT?，隐藏旧输入光标，不增加worker或轮询。新完整画面仍经原本地Session/Run、View、删除代次和UI呈现复核，不换Run、不自动新建终端。完整资源／公平性、固定包和Windows门禁仍须分别完成，不能以恢复功能绿替代。

只暂停真正缺口恢复的新准入，不把正常复制／resize的待重建状态等同恢复而丢掉已接受的拖动。新文本／paste／按键／鼠标按下及移动在准入前明确拒绝，原松开／取消保持FIFO与预留；复制移动不能再改写已接受的合并槽。进入native操作之前的View等待取消／超时，可同时保留context原因和NotSent证据，不能据此终止仍活的binding；已有physical／copy松开义务或binding已失败时不使用此宽免，仍按原不确定／失败合同处理，不补发松开或输入。

本地原生 PTY 缺口恢复、服务端两次限额／旧ACK、丢失基线、旧帧时钟、Write所有权、Session/Run／删除及UI投影证据见[实施报告](../testing/results/2026-12-06-terminal-bounded-resynchronization.md)。普通runtime仍不注册v2；本切片不代表完整C或D通过。

## 6. 反压、预算与调度

预算是本项目首个候选的**设计上限／验收目标，不是上游默认值，也不是已经测得的保证**。实现集中在单一policy模块，文档／Go／Rust golden tests对齐；调整必须有同负载证据和ADR变更，不能为使测试变绿临时抬限。

| 对象 | 设计预算及耗尽动作 |
| --- | --- |
| view | 一个编码中／在途消息＋一个可替换待构建描述；单逻辑编码≤2 MiB；客户端一份完整Screen＋一份有界组装／变更集。旧UI末帧缓存沿现有四份／512 KiB合计，不扩成每Tab历史 |
| 输入 | 沿既有FIFO及松开保留槽；native payload≤64 KiB；v2接收额度最多32个未完成request且编码合计≤256 KiB，其中2项／8KiB保留给已接受手势的release/cancel，普通输入不得耗尽。只有接受额度内的工作可称queued；额度不足不接管文本、不虚报input_written |
| 可靠事件 | 每连接至多64条且编码合计≤256 KiB；clipboard每项解码≤64 KiB。已发送未ACK同样计费，预留一条≤8 KiB终止原因／健康控制记录，不能用错误事件递归填队列 |
| 回复／控制 | 独立有界，合计≤64条／256 KiB，命令结果≤8 KiB；refresh／credit／ACK同类可合并；不把有副作用的命令结果当snapshot替换。单连接ping最多一个在途 |
| 总池 | 每产品专用backend的额外发送buffer／view保留对象按实际容量记账，上限32 MiB，常驻View client至多4个（新旧合计，不是Session数）；one-shot查询共享最多4个未完成请求额度并计入同池。共享row只计一次，原VT/history不冒充传输额外内存但资源测量仍计入；触顶先停止view生产、拒新订阅，不能阻塞其他pane的PTY读取或无界攒控制回复；仍无法保住可靠队列时只失败该client |
| 线程／任务 | 每活动View一个连接／现有读写循环，监督任务固定且可取消；每backend编码worker≤1、native输入执行器≤1。没有每帧/每键任务、每Tab常驻连接或新进程 |

发送端维护控制、事件和view的字节额度，不在业务锁内等待socket。writer以物理片段为调度边界：有数据时一轮最多8条小控制结果、8条可靠事件片段、1条view片段，或先到2ms调度工作预算即让步；未发送完的逻辑消息保留有界游标，下一轮继续。终止错误可优先但不能无限制造；输入顺序和event序号不可改变。该2ms不是抢占阻塞OS write的保证。

view credit在接收端完整应用并ACK后归还；不是“TCP收到了就算消费”。可靠事件和命令有各自credit／回执，不能借view满载占用其全部额度。背压只暂停该View的构建／发布，不让一个慢UI停止原PTY parser、Agent或其他client。源PTY真实字节不能丢，现有psmux raw ring／有损UTF8控制输出**不能直接成为增量来源**。

事件`received` ACK只把payload所有权交给客户端，不自动释放端到端credit；它继续占用客户端有界pending槽，直到host请求已发送／明确失败／已取消才归还额度（仍非OS接受证明）。输入`received`也不释放未完成request额度，须到实际写结果或明确终结。接管回执与消费额度分开，防止server不断补发把慢UI的队列撑大；credit更新本身可合并并预留控制槽，不能与队列满互相等待造成死锁。

**终止失败为单向状态转换。** 每连接锁存首个终止原因，停止接受该连接的新工作、取消未发送的可替换视图，并用预留控制额度尽力写出一个完整终止记录后关闭该连接；失败记录不得进入普通latest-view替换规则。写出仍受原期限限制，失败时不补伪造结束符、不无限等消费者；对端未收到原因时只能报告本地可证实的断连阶段。已经进入native写入的输入按原操作保留不确定证据，不重放、不用杀shell补偿；其他client／pane继续独立工作。兼容v1可采用同一锁存与关闭原则，但不宣称因此获得v2事件ACK／credit保证。

[A2 push拒绝实现](../testing/results/2026-12-04-terminal-failure-slots.md)先将实际latest槽改为正常快照可替换、首个producer拒绝锁存；writer在记录边界优先发送并关闭该client，reader停止接收后续新工作。取出不解除封闭，异常短写不补终止符；已有native请求保留原执行／不确定边界。该局部实现不等于跨reply／push所有错误来源的首因仲裁，clipboard／可靠事件与完整v2仍待完成。

[PERSISTENT终止协调后续](../testing/results/2026-12-04-terminal-outcome-arbitration.md)将reply／push及writer队列拒绝汇入同一slot首因；Allowance只绑定原View的Weak引用，在唤醒／设置泛化资源标记前锁存canonical终止记录。合法frame-limit终止与资源额度失败分别判断，普通请求ERROR不扩大为流失败；writer拒绝若已有首因则保留并只发一次。8KiB拒绝预留在v1含LF，非法多行／超额不先复制再拒绝。此为先锁存者优先，不承诺跨线程墙钟顺序、OS write可抢占或v2事件投递完成。

单连接TCP仍有内核及单条write的队头阻塞；小片段／公平调度只缩短可调度部分，不假称消除了慢宿主／网络阻塞。若Windows证据表明限制片段后控制消息仍被同连接显著拖住，再评估独立控制连接；本次先选资源较少、身份与顺序更清晰的单连接，不预建双通道或广播中断旁路。

Go decoder先维护有界、不可变行引用的完整接收状态，变更仅复制必要的行/索引，避免每个delta再次深拷整屏；仍要计实际保留容量。ping/pong/credit和无可见变更ACK只更新传输统计，不逐条向Bubble Tea塞重绘消息；健康变化合并唤醒、可见Screen沿ADR-0084既有呈现预算采样。Model.Update不做同步网络/SQLite/整帧编码；实际显示变化必须使缓存失效。最终拖选、按下/松开/按键、mode与焦点变化不能按“无可见更新”丢弃。

新runtime的legacy writer也计入发送池、限定排队请求；不能用未计费的旧response绕过预算。旧帧不强改compact／分片或截断，也不提高ASD legacy reader的2MiB限额；legacy帧需要的资源无法接纳时，先拒新订阅，对持续超额／慢legacy只结束该client并记录资源原因，不牵连原Run。旧native client不保证能理解v2错误类别，运行证据须标清这一兼容限制；不更改用户全局psmux设置。

A2兼容实现细化：共享画面／行cache／去重签名与回复使用共同capacity租约，共享Arc只计一次，回复自身与client逻辑额度仍收费。fast-layout编码buffer采用8MiB客户端份额减4KiB的生产内存上限，增长先取得旧＋新buffer额度；未完成编码不得进入rows cache或发布。该上限不改变2MiB wire限制、decoder预算或原生legacy表示；超额返回完整资源拒绝，调用方不得让它以fatal `?`结束backend。只有legacy编码超额时单独拒绝legacy，compact仍可表达则保留。[fast-layout typed snapshot](../testing/results/2026-12-04-terminal-snapshot-budget.md)随后接入相同池：单owner至多8MiB，Vec／String分配和扩容先收费，旧／新容量同时预留；失败不返回部分数据，数据先析构、最后归还租约。此为producer副本额度，不等同Go decoded-view或OS内存。overlay慢序列化／组合metadata等仍须补计，不以这些局部租约声称全池／RSS达标。见[本地证据](../testing/results/2026-12-04-terminal-shared-memory.md)。

[组合／metadata编码后续](../testing/results/2026-12-04-terminal-metadata-buffers.md)将可复用envelope和client-render-options JSON直接纳入共同池；转义字段借用流式写入，保持旧字节拼写。只用于`is_empty`判断的完整serialized cache移为来源布尔标记，不能当作v2 ACKed基线；原seen-full／version／dirty门槛保持。scratch只在活动View期间保留，无View下一tick归还，资源拒绝立即释放；不完整buffer不更新来源版本／不发布。UTF8分片桥接固定4B，非法／半字符不能完成为前缀，错误不带源值。源格式展开／windows、tree、bindings cache与overlay等仍须补计，完整A2不关闭。

### 6.1 回执进展不能依赖业务队列腾空

第6节的容量边界同时约束接收、执行、结果与回执，不只限制socket前的排队长度。实际实现必须闭合以下循环，否则即使内存有界，也可能因互相等待表现为timeout／freeze。以下是目标合同，不是当前事件候选已通过的声明。

1. **控制owner分区。** 保持每连接64项／256KiB总限，普通请求最多60项；另各保留一项给view进展（ACK或有界resync）、event received、event consumed及health。普通请求不得借用四项保留容量；各槽的编码buffer／排队／写出和完成状态仍计费。终止原因沿已有独立预留，不再新增无界错误队列。第7.3节已提交候选的63＋1仅描述当时只读API，接通事件前须改为本合同并回归。
2. **合并的是状态，不是操作。** 同binding内尚未开始写出的累计回执可更新到连续已完成前缀；不能越过未接管或未消费项，也不能改写已经开始发送的记录。view ACK只确认实际完整应用的基线；resync与ACK不互相冒充。source event ID和每连接delivery sequence分别维护，不拿其他订阅者的缺口判丢失。
3. **接管、消费和实际写出三者分开。** received不归还端到端事件额度；consumed必须有本地明确终结证据。发送端还须等原Write返回才释放其在途owner。慢host占用有界pending，不能由reader自动代消费。累计回执无需再逐条等待“回执的回执”；非法回执仍由原连接终止规则处理。
4. **优先调度不破坏请求顺序。** 内部回执／health可使用保留槽并按有限批次调度；线上的单调request ID按实际准入发送顺序确定，不能把已编号的后请求抢到前面触发control-order。已接管用户输入及有序resize／copy等操作继续原FIFO，不因priority重排或重发。
5. **可靠来源先于可替换画面。** 程序OSC52在原live parser确认语义时取得有界事件owner，用户yank在原操作来源绑定身份；不能在latest screen槽之后补抓事件。订阅不授予host权限，执行前仍重验Session／Run／删除代次与策略；copy快照／旧历史不再触发来源。无法保留可靠事件时明确失败该binding，不能静默覆盖或停住共享PTY。

阶段B新增同一连接的饱和验收：60个普通owner的结果暂不消费，同时完成view ACK、事件接管／消费及单个health往返；断言无第65项owner、总字节不越界、无请求倒序、无双发。分别注入早到回执但原Write未返回、消费乱序、事件突发、慢host与快慢双client；确认额度不提前归还、末项可达、慢者不拖住原pane与其他client。即使这些合成用例通过，也不替代Windows实体操作及第9节全部门禁。

### 6.2 真实端点的90个结果owner饱和验证

[后续回归](../testing/results/2026-12-05-terminal-native-saturation.md)使用固定真实psmux及Go dispatcher，在同一认证连接保留59个已完成ping、30个已完成input与1个完整checkpoint的调用方结果，不提前消费。60个普通control与30个普通input同时占用时，实际应用完整view后ACK、程序OSC52接管／显式拒绝消费、真实10s空闲后的自动health及同pane第二client仍前进；再消费原结果并检验原shell及最后owner释放。测试保留结果的接口只存在`*_test.go`，不添加生产入口。

该回归使用正常120×32和公开合成内容，5个独立夹具race通过；故意移除各保留槽的overlay负控分别失败。它证明这个实际组合，不是所有owner同时执行／全部慢writer、慢host、持续输出、500×200或1000输入×5性能／30分钟资源验收。更不替代Windows实体与第9节全部门禁；生产能力继续关闭。

### 6.3 描述符、线程栈与固定验收 runtime（2026-12-07）

从 `faf98bb2` 补齐一段实际账目：[资源与固定 runtime 记录](../testing/results/2026-12-07-terminal-resource-runtime-acceptance.md)。原 `reply_payload::Sender.sent` 已把每个 request 的回复限制为一条；不能把标准库 channel 的“无界类型”直接说成存在无限正文积压。本次改用可核对布局的单回复 `Mutex<Option<Reply>>`／Condvar，保留 Empty、Timeout、Disconnected、取消和单次交付语义，不新增 executor。

- Allowance 的池／失败标记／终态槽／共享租约在分配前收费；单回复槽也先收费，拒绝时不投递 Main 请求。已交付 Reply 的 Charge 保留同一描述符租约，避免连接退出后 local pool 仍活着却先归还账目。多个 Arc owner 不重复收费，最后 owner 退出才归还。
- 显式 reader 栈为 2MiB，v2 watch／writer 栈为 256／512KiB。v2 Socket 计 reader 请求容量，两个 scoped worker 启动前一起预留，保留到 scope 的原 join 完成；不把“撤权”当“OS 调用已退出”。这是用户态请求容量／owner 账，不是 OS 实际提交、kernel socket buffer 或总 RSS 的原子上限。认证前连接、旧 CONTROL 及旧 overlay／结构 cache 的完整边界仍须单列，不能用这个局部补账签收整个 32MiB／OS 预算。
- 固定结构计数 `v2-write-active/completed/max-us` 不含正文、地址或凭据。真正停读的 TCP client 与“Write 完成后 sleep”分开验证；只失败／关闭该 client，原 pane 与另一 binding 继续服务。它不证明所有原生调用或 Main 工作可抢占。
- `prepare_candidate_runtime.py` 只在通过原 AUTH 后注册完整候选能力 16383，改动两处入口，不装 spy、延迟或 bypass，不改 dependency lock。原 `prepare.py` 和 Go 默认 selector 仍不启用 v2；与故障夹具分别建 target、冻结摘要。
- `transportv2runtime` 是显式验收构建的固定 runtime／updater 身份，psmux.exe SHA256 为 `bf105f049f28cce146ff755e3289ab3eec01ef89956c99fc47e94071679f162b`。ConPTY／OpenConsole 维持既有摘要。普通／compact 构建不因此接受新 runtime；tag 本身也不打开默认 v2。协议兼容与安装兼容分开：旧客户端可走原协议，program-only U/R 仍不能跨 runtime 摘要，完整包必须沿原 Windows 原生合同和门禁。

同条件实测、原失败、恢复的固定上游测试输入、完整 Go 检查及 Windows 范围均见记录。新增五 Session／五 backend 的受控原 native Write 停顿，普通和 race 各五轮，其他四个原目标各 1000 输入仍前进；正常无延迟 runtime 必须使探针因未建立停顿而失败。最终无 spy runtime 30 分钟长测完成；恢复后的完整 Main Rust 套件仍有 91 个与原发布源码共有失败和一项旧新均不稳定的原计时失败，不能标绿。慢宿主下 Bubble Tea renderer 锁、同步 Main resize／编码和任意 off-focus pane 的边界仍是实现／验收事项；不把同 pane 快慢 client、五个独立 Session server 或交叉构建合并成“全公平性已通过”。

### 6.4 Main 捕获、按需单编码执行器与发布重验（2026-12-07）

延续 §2.4／6 的单执行器、身份、额度和公平性合同，Main 只捕获有租约的不可变源画面及结构身份；CPU 编码交给**每 backend 一条按需、有界的编码线程**，完成后回 Main 复核。普通 prepare 及默认 Go selector 仍关闭 v2。本节实际证据见[编码隔离记录](../testing/results/2026-12-07-terminal-encoder-isolation.md)。

- 初版尝试复用连接 reader／writer：同 pane 输入能前进，但同连接 pong 在 900ms 编码停顿下超过原 250ms 回归期限，而旧 Main 编码的 pong 约 196µs。该方案不能交付；不能用输入吞吐改善掩盖控制链倒退。另一版本的全局排队会让仍处在原控制 Write 内的 writer 占队首，也已拒绝。
- 每 request 一个预付描述符，捕获／排队／编码／发布复用同一 Box；同 View 至多一个未完成画面。backend 固定四项 FIFO，**排队＋执行总数不超过四**；无每帧线程、无无界作业 channel。取消移除该 client 的排队项，保留其他项顺序；活跃 owner 直到原工作结束才退休。源 snapshot、请求、索引工作区和新旧编码继续计同一 32MiB 池。
- 唯一编码线程请求栈 512KiB，执行器及固定队列布局先付费。首个合法绑定启动，多个 View 共用；最后一个连接 reader 关闭队列并执行原 join，栈额度保留到原 join 返回。Client／Request 仅持执行器，不持 Attachment／JoinHandle，Main 从不 join。启动／停止期间新 reader 受原 3s 期限有界等待，不能重叠启动替代线程。worker 失败撤销等待受众；已关闭队列不能接受新 binding。
- Main 捕获完成即归还普通 Main 准入；编码发布仍受原四 View 的总 owner 数约束，不能增加输入并发名额。独立 reader／writer／health 继续服务，不将编码排入 socket writer。原 View Write 未物理退出前的 next-capture fence 保持，不能靠移动编码越过它。
- 原 3s 生产 deadline 覆盖等待、编码及回 Main 发布；不因捕获元数据已完成而退休。最终 Main 重新核对 native scope、同 Session／pane epoch、client 关闭和期限，才发送一次原 reply；错误／迟到工作不恢复交互、不重放或切换 pane。首屏完整编码和复核前不发送 bound。
- Main 关闭不等待 line baseline mutex：先撤权，worker 原工作结束清除 baseline；未结束时保留实际 owner 和租约。实际 native 输入 `written` 仍只表示原写边界，不升级为 shell／Agent 接受；1000 条传输的回归另由原 PTY raw reader核对字节、顺序和重复。

本段新的显式验收 runtime 为 Windows psmux.exe 10,203,648B／SHA256 `4edd1a30969c006ee9545a62e019e5dd547f01b964d3da4412b9855a7dfb2831`；§6.3 的 `bf105f…` 保留为当时证据，当前 `transportv2runtime` pin 由本段接续，两个 DLL 摘要不变。即使同称 v2 候选，program-only U/R 仍不能跨 runtime 摘要；不据此覆盖旧 bundle。

本节关闭的是 Main 的画面编码阻塞边界，**没有**把同步 native resize、capture parser 锁、任意 off-focus pane、旧 CONTROL／overlay 全账目和慢宿主 renderer 锁解释为已经解决。实际资源、固定新 runtime／旧协议互通、故障与 Windows 实机分别记录；不提升第9节生产启用门槛。

### 6.5 普通启动目标与慢宿主输出边界（2026-12-07，实施中）

用户将完成条件明确为普通用户打开Session默认走已验收v2。实现须接入原 `Backend.OpenTerminal→Manager.OpenTerminal→UI`，协商旧runtime回原表示；硬失败不可自动fallback掩盖错误。默认入口、原身份、终端键鼠／paste／可靠host效果及闲置分别回归；通过第9节及Windows整包／实体门禁才正式切默认。外部环境缺失时继续完成本地实现，不以显式候选接通冒充默认交付。

慢宿主确定性探针在固定Bubble Tea 2.1.2复现两处：renderer flush持界面mutex做实际Write，Raw flush持Program输出mutex做实际Write，后续Update／Raw入队因此等待。采用固定版本小范围本地MIT补丁：只有原输出执行序列调用物理Write；先在锁内准备独立不可变字节并释放界面／入队锁，再执行I/O。可替换View仍只有最新槽，不加异步stdout字节队列、不提前成功或退休原Write。Raw保持有序、有界、单次投递及完整错误；关闭等待原调用退出，不伪称取消任意OS Write。物理输出完成不等于实体已显示，指针与已接管手势、可靠效果继续核对原代次。

上游源输入固定 `charm.land/bubbletea/v2 v2.1.2`，Go校验 `h1:vB3XAcHhLB2gR3HOHpwO3lHB3nbvaowIgL3e5x/DUZo=`，module ZIP SHA256 `234d50d77b43e87b1629c43295be45799352b1d088871eddf292a9bf950e1627`；MIT，Copyright 2020–2026 Charmbracelet。保留原LICENSE与来源manifest，在复制前记录许可；不升级依赖版本。Context7索引只返回beta.6，不以其断言2.1.2 API；行为依据已校验固定源。若需要本地replacement，明确记录go.mod与发行归属；原始改动保留小patch，生成Go文件按顶层声明分片≤500行，不修改大小门槛或用巨大vendor隐藏产品改动。所有原行为测试、race、输出顺序／失败／关闭和实际慢sink预算须通过后才能推广。

本地实施与实际回归见[普通入口、overlay／CONTROL与慢宿主记录](../testing/results/2026-12-07-terminal-default-rollout.md)：

- `transportv2runtime` 验收构建的普通 `Backend.OpenTerminal` 现在协商并选择 v2，复用同一绑定实现；无需 UI 调用 candidate 方法。普通与 compact 产品构建仍 `selectedV2Transport=false`，原生产门槛不变。旧 runtime 的 unsupported→v1 只复用已确认的表示并新建一次认证 view，不重复 v1 probe；无效／缺少必需能力或绑定失败不 fallback，不重复输入。
- 普通与 candidate 的 Manager 均在 backend 返回后再检查取消及 Session 删除；先撤销 view authority，再关闭该连接，不停止原 Run。该屏障修复了旧普通入口缺少 post-bind 删除复核的确定性竞态。
- overlay、float 的 rows／Unicode lower-case／status 拼接改为共享池的预付缓冲，保留原字段及样式。超限锁存失败，拒绝整份回复，不能把缺少 overlay 的前缀当成完整画面。
- CONTROL 通知从逐客户端 enum/String clone 改为借用格式化、精确预付完整记录；每连接64项／1MiB（包括正在原 Write 中的项）、单记录256KiB、最多4个 CONTROL owner，共用32MiB池。连接被接纳后 reader／writer 请求栈及队列描述符计费，原 writer 512KiB、真实 join 后回收；这**不覆盖接纳之前的 AUTH 线程峰值**。通知池／项／字节拒绝关闭对应客户端，不再静默丢通知；原生 TCP 写出失败、退出与早退清理均唤醒并注销相应 owner。结构聚合计数区别 record／bytes／shared／items，无正文、端点或输入日志。
- 原 CONTROL ring 收集在 drain 和 UTF-8投影前支付保守临时容量，分配精确，锁被占用时留在原 ring 延后；原 ring 覆盖和 lossy UTF-8 语义没有升级为可靠增量流。CONTROL 的命令／回复、动态订阅／窗口／binding cache 等仍需完整计费与准入审查，不能凭通知子项关闭整个 CONTROL 资源门禁。
- Bubble Tea 采用明确的 `go.mod replace` 固定副本，原文件／patch／AST分片有各自摘要，原MIT LICENSE与上游完整测试保留；CI额外校验副本并执行嵌套模块原测试。Raw待写容量512KiB，原 Write与待写区分离，错误／短写不重放；正常退出仍排空已接受查询，不能因有界清理吞掉 capability 查询。完整原库测试捕获过此候选回归，修正后再通过。
- 本轮 Windows psmux 交叉构建 SHA256 `902631263c3f8cf90eb85880ff4314c6db15a409ab598235c853b77c5357222a`／10,196,992B，仅替换显式验收 profile 的固定身份；ConPTY／OpenConsole摘要不变。与历史4edd候选、正式旧runtime的安装合同不同，program-only升级不得跨越；原生整包／升级回退仍须执行，交叉构建不签收。

同步 native resize、capture／copy 的 parser锁和 off-focus pane 公平性仍有本地实现项；正式入口已接线不等于这些阶段或 Windows门禁完成。只有第9节全通过才原子推广正式 runtime 与普通 profile 的选择策略，不能仅看到能力16383或一次pong就切默认，也不能把尚未完成的本地事项归为Windows离线。

### 6.6 命令记录、动态状态与 Main 批次（本地续作）

从 `573bdd6c` 继续，实施与原始失败／复验见[CONTROL 准入与公平性记录](../testing/results/2026-12-07-terminal-control-admission.md)。本节只关闭列明的子项，不替代第9节，也不改变普通 profile 的启用条件。

- **在 AUTH 之前接纳原 reader。** 原 listener 保留最多12个 reader（4 view／4 query／4 CONTROL 的硬上界，仍可能先触及共享32MiB池）。创建原线程前支付2MiB请求栈、1MiB初始记录读入存储包络及描述符；只在原 thread 已完成且真正 join 后退休。accept 时顺便回收完成项，不新增轮询、执行线程或每事件任务；无后续 accept 时完成项可保留到下次接纳，仍计费且有界。v2 Socket 与 CONTROL 不再重复收取这个 reader 栈。饱和只关闭新 socket，listener 不等慢客户端写拒绝记录；结构计数不带端点、密钥或正文。AUTH 调试不再输出原行和双方 key。
- **完整 LF 命令记录。** AUTH≤256B、首条 selector/legacy命令≤256KiB，均含LF；不完整EOF不当成命令。CONTROL记录≤64KiB，TARGET／PERSISTENT后续命令≤256KiB（保留64KiB native payload的hex表示空间）；懒创建的有限reader在读超时／半个UTF-8字符之间保留同一部分记录，完成后只投递一次。30s部分记录绝对期限从首字节起算，正常空闲没有这个期限。超额、坏UTF-8、半行EOF整条拒绝，不截断，不以新记录重放前缀。这些限制是命令输入，与ASD的2MiB完整画面记录限额不同。
- **CONTROL解析与迟到Main所有权。** 拆分/合并send/normalize/alias之前支付保守解析包络，按原始字节256倍覆盖hex转换及并存的String/Vec容量；alias按其字节另取得同类额度，超过64KiB拒绝。每CONTROL连接最多64个未完成Main请求，额度跨多个输入记录共享。Owner跟随原FIFO的请求wrapper到Main原处理结束，调用方超时或Scope退出不提前回收；正常EOF仅停止新接纳，已接管完整命令仍按原FIFO排空；独立的终止状态区分正常结束与资源失败，先到原因锁存。30s到期／明确资源失败后不再执行对应迟到请求，不重放。原稳定的input-before-capture分类穿透wrapper，未启用该scope的原内部sender保持原样。响应完整block使用预付CaptureText；失败不发合法前缀。coalescer生成的`send -H`补原普通send相同的空响应，避免已排队却因响应sender被丢弃而错误报timeout；这里只是handoff，不升级为native写入成功。此项不冒充所有原命令结果producer或异步业务任务已计费。
- **CONTROL保留的动态状态。** 原CONTROL owner另预付2MiB包络；最多64个订阅，name容量≤256B、target≤1KiB、format≤4KiB、缓存value≤8KiB；pane/window tracking各≤256项。检查实际String容量，既有key在满额时可替换，新增或超额关闭对应client。poll只保留当前一份工作格式／值，通知借用后把同一个value移入cache，移除原四阶段全量clone图。每client每轮至多一个due项，client及订阅使用独立轮转，2ms让步预算在每次求值之间检查；只承诺单项最多每秒一次，不保证64项都在1s内更新。不能把“先find第一个due”当公平调度：50ms cadence的实际算法反例只能服务前20项，专门回归保留。
- **Main的有限批次。** 单轮最多接纳64个原FIFO请求，再执行原稳定优先级排序，尾项留在原队列；Vec增长old/new并存及稳定排序scratch在冷启动任何AppState／registry／listener／shell建立前支付；不足仅拒绝冷启动，不能在运行中的Main因这个常驻额度退出整个会话。不是丢弃输入、跳过release或改变消息序号，也不是证明所有原内部source队列已有限，或64个可能阻塞的handler具备绝对2ms执行期限。
- **观察不等待parser。** v2可替换的view invalidation采样采用try_lock；WouldBlock保留旧key／dirty／announced状态，由原每轮publish再观察，不把busy伪造为丢失身份或新基线。poison／目标不匹配仍走原失效语义。这只处理观察，不能据此称同步capture/copy/resize已隔离。

本节固定Windows候选为10,213,376B／SHA256 `8cc34b0d76f8feed5aee3f1d97469ea9d209396c19afe09e1b3617d7ea7af1f5`，只更新显式验收profile；ConPTY／OpenConsole不变。原release同条件20场景通过，10,000正常／5,000慢TCP输入和RSS仍过原局部门槛；完整Rust仍有91项原失败，无新增，不构成全绿。最终Go／交互／材料及失败修正索引见本节报告；普通无标签构建不提前切换。

**仍须关闭的本地边界：**原格式展开器的中间分配、递归/loop及`#(command)`同步子进程，原CONTROL结果producer和其他source/cache的完整账目（包括没有v2 delivery tracker时原生writer的legacy Bytes/InjectPaste保留，以及完整paste准入，不能只付到Main交接），慢native resize及capture/copy parser锁，off-focus pane及完整慢宿主公平性。保留原复杂格式语义，没有静默把不支持格式当空字符串，也不因本节的保留状态上限假称求值已经有限。修这些边界及原Rust失败门禁，不能归因于Windows离线。Windows整包、原生升级/回退及第9节D依旧单列；通过后才原子推广固定runtime和普通无标签构建的v2选择，不能先改默认再写“待验”。

### 6.7 Main 操作延期与原 native resize FIFO（2026-12-07，实施中）

延续 c49fe58a。capture 只同步自己有权查看的目标，不为一个 pane 的画面遍历／冻结其他 pane。目标 parser 采用非阻塞获取；忙不是断线、空画面或基线变化，保留同一请求、截止时间、许可与 Box，在原 Main 后续 turn 有界恢复。行、历史原点和高亮使用同次锁内观察。固定延期描述符在冷启动付费，取消先撤权，恢复仍复核原 Session／native pane；不能重建请求或重新延长3s期限。

native resize 的实现方向是同一 pane 既有 writer FIFO 中的有界作业，不加每请求线程。平台层只提供窄的可移动 resize handle：Windows共享原ConPTY对象，Unix复制同一PTY的控制描述符；不生成新PTY、进程或Run。复制句柄在调用原 resize 时不得占Main。原尺寸政策在Main计算，实际OS调用与同一pane live／copy parser尺寸更新在原worker执行，Main只消费完成结果并更新有效尺寸。入队不能报告applied，未完成工作继续保留资源；3s终止或关闭View不能假称任意OS调用已取消，也不能重放输入。每pane同一时间至多一个resize作业，原输入顺序不跨越它。

每个作业在取得句柄／分配前预留描述符、native队列槽和共享容量，句柄总数另设固定上界；原调用与句柄实际释放后才归还相应额度。第一条画面、后续viewport和关闭后的尺寸政策须使用同一完成屏障；旧runtime不虚构此能力。复制重锚仍采用原history trim规则，scope／writer被替换后完成结果不得改新pane。原复杂格式、CONTROL结果、legacy共存与跨pane整体公平性继续实际回归，不因本节方向接受而签收。

本节的单目标 capture 与 v2 native resize 已接入显式候选正式端点：capture 锁忙保留原 Box 和期限、每 10ms 返同一 Main FIFO；不再走无关 pane 的全局 copy 同步。resize 使用原 pane writer，先预留全部作业再入队，每 pane 一个在途作业、backend 最多 16 个移动句柄。Main 只非阻塞消费实际完成结果；句柄和原队列租约真正析构后才发布完成。原有效尺寸、history trim、writer／parser 身份及三秒原期限保持；取消不等于 OS 调用已退出，失败不重放。关闭 view 后的尺寸政策保留一个最新描述符，不把尚未完成的尺寸当成已应用。

[Main 操作实际记录](../testing/results/2026-12-07-terminal-main-operations.md)保留 parser 200ms／native 200ms 的 RED，及同后台 pane 原 native resize 900ms＋有限输出的五轮 GREEN。恢复的完整 Rust 套件较同条件基线增加 12 项通过，92 项既有失败集合相同，仍不是全绿。新 runtime 仅更新 `transportv2runtime` 验收 pin；正常无标签仍关闭 v2。复制帧取得不再等 live parser，不等于所有原生 copy 键、刷新、搜索或 legacy capture 都已隔离。复杂格式／CONTROL producer 完整计费、任意后台 pane／legacy 共存的公平性仍须继续实现；Windows 整包／实体与八小时闲置门槛保持，不能只把剩余工作归为实机不可用。

### 6.8 受控格式求值与结果生产（实施中）

继承同一32MiB池，CONTROL格式结果的8KiB上限必须在生产过程中执行，不能等大String／Vec生成后只拒绝缓存。每次求值保留原来源、scope和失败首因；分配前支付临时对象及旧新buffer并存的保守容量，结果和临时容量分开。首个实现的求值临时累计额度2MiB、单中间字符串64KiB、递归深度32、求值步数65536，仍不扩大既有8KiB结果上限。该累计额度可保守覆盖已释放临时值，不宣称是OS堆内存的精确测量；额度不足拒绝整项，不发布前缀或合法空值。

优先接入动态CONTROL订阅，再覆盖同步read-only命令和结果聚合。内部函数因失败停止展开时的空占位不得越过scope的最终检查；普通输出为空和资源失败保持可区分。求值失败不提交订阅缓存，也不为另一个client消耗重试或关闭其连接。与此不同，`#()`所触发的原生子进程不能靠返回旧cache／第一次空值来逃避等待；仍需保留单次执行、取消、结果与资源生命周期的异步owner。没有完成此部分及其他变量／regex／parser路径的审计前，不声称整个格式器已有限或所有Main阻塞已隔离。

测试只对固定真实格式器使用已有test allocator的线程内观测；不替换产品allocator、采集格式正文或把微基准当Windows反馈。后续超额拒绝、递归／循环、扩张modifier、结果聚合及慢格式与其他pane的公平性逐项RED→GREEN，保持原正常格式语义、旧客户端兼容与默认启用门槛。

本地续作接入动态订阅及read-only的session／window／pane／buffer／client列表和display-message。Root、列表／loop join及字符缓冲在增长前准入；modifier链／拆分／集合描述符有保守workspace额度；Root／括号／拆分扫描和glob回退有累计work计数。**这不是所有getter、regex引擎或系统调用的工作量上限。** `#()`和具有副作用的ExpandFormat消费者尚未接通，不能把失败占位当合法命令执行，亦不能用异步cache空值替代一次性真实结果。

同步CONTROL的原Main guard携带命令代次。结果成功后将实际String capacity＋描述符额度移交原连接writer scope；临时额度立即退休，不把整次求值2MiB累计额度留给慢writer。失败销毁值后才归还容量，期限／EOF仍由原owner管理。display-message只凭原命令失败标记绕过可视化转义，普通文本即使含旧SOH ERR前缀仍是成功数据；迟到旧命令的失败不能覆盖新代次。本轮实际范围、RED／GREEN、固定源及剩余条件见[格式生产记录](../testing/results/2026-12-07-terminal-format-production.md)，不得用局部预算或交叉构建签收默认v2。

本节无故障Windows候选10,279,424B，SHA256 `d5af5d754ec74c476afd265194293c4fd3a60f7b1d6519bd3fb03b32c5d7a842`，接续§6.7仅显式profile的`7dcfe3…`；两个DLL不变，program-only升级／回退仍不能跨runtime摘要。完整Rust本轮无新增失败，原91／92失败不标绿；普通默认及Windows D门禁不因本地通过而变更。

### 6.9 legacy原生输入与整次paste准入（实施中）

native writer是否持有v2 delivery tracker只影响回执能力，不决定数据是否计费。legacy和v2在同一pane writer的State共用64项／256KiB保留限额及原全局32MiB池，包含排队和已进入native调用的payload。逐次写最大64KiB，拒绝先于队列副本分配；合并增长支付旧／新／源buffer并存，不因scope关闭提前退款。legacy仍不获得虚构的native成功回执、自动重试或输入重放。

ASD既有paste上限64KiB UTF-8不变。实际Main paste路由在生产第一段、复制InjectPaste字符串或调用注入之前，一次预留完整payload＋12字节最坏bracket及64KiB工作区；不能只让第一片进入队列，再因尾部marker没额度而失败。v2已持有的Reservation沿用，不重复认领；legacy用短生命周期guard，剩余未用额度在scratch销毁后退休，已入队额度保留至实际native完成。scope中的资源失败不得改道／重放；无tracker的独立后继操作在空间恢复后可尝试准入，不永久锁死原shell。

字节数未满并不保证项槽足够：100,000B分成98次写可以在native consumer获调度前触及64项。本节允许同writer**尚未被worker接管的连续字节**在生产端几何合并，保留全部字节／次序，容量仍≤64KiB；增长继续支付旧／新／来源并存，不提高256KiB／64项／32MiB。Main只try_lock短缓冲锁，consumer在native调用前取走并封闭buffer；任何非字节项（包括fence、attach/detach、resize、注入和mode query）均切断合并，已预付的text/paste等操作继续原路径。不得跨这些边界修改已排队的数据或把多个可靠事件当一个事件。缓存只持弱引用，控制块和固定生产者元数据分别计费；实际worker退出关闭原State，不能向失去consumer的缓存宣称写成功。

直接native注入的200,000B字符串在原256KiB预算内可保留，不能误套64KiB的byte chunk限额；ASD／v2入口上限仍为64KiB。超过预算的原无界上游接受测试与此合同存在差异，必须保留原输入量与失败记录，补完整拒绝／恢复和合法边界证据。未解决的门禁不能靠缩小压力、提高额度、跳过或将原失败改写为绿来签收。

这是终端数据队列／paste生产的边界，不代表全部CONTROL／native元数据或同步格式子进程已验收。同步`#()`的本地双pane实测仍会阻塞Main；必须保留一次性执行和实际结果，不能用首次空缓存或回放原命令绕开。正式完成状态以本轮实际回归记录为准，普通默认及Windows D门槛保持。

[本轮记录](../testing/results/2026-12-07-terminal-legacy-input-admission.md)保存合法200KB注入、100KB突发和64KiB实际legacy粘贴的修复／回归，以及原始大paste门禁冲突。显式candidate的Windows交叉构建为10,284,032B／SHA256 `f8113b02c9911f00219fe4a45f7bb83e7139341357583e8d3975d5306a2ff16c`，接续§6.8的验收pin；DLL、普通profile及program-only跨runtime拒绝不变。这不是完整A/B/C/D通过或默认推广。

### 6.10 格式替换、裁剪与繁忙parser（实施中）

scoped CONTROL格式的最终8KiB限额不替代中间值准入。捕获组替换先遍历公开replacement语法计算完整UTF-8字节数（含前后未匹配正文），超过原64KiB单字符串限额则不生产任何成功前缀；通过后再用已计费Text写出。沿用固定regex的首次替换、`$0`／命名／可选捕获、`${…}`、`$$`及无效引用语义，不以保守的“最长捕获×模板长度”误拒合法小值。这里不宣称Regex::new的编译／DFA缓存等预算已闭合。

裁剪沿原Unicode scalar语义在借用的UTF-8边界上取prefix／suffix；不用完整Vec<char>，以unsigned_abs处理i32最小负数，marker／最终副本仍预付。不是改变为grapheme或显示格裁剪。

所有16处scoped格式parser读取用try_lock。繁忙是一次读取未取得证据：一次性CONTROL查询只发一次明确pane-busy错误，不发送伪造零值、成功前缀或输入，不关闭仍可用的原命令连接；动态订阅保留最后值和原每秒轮转，下一次原有poll再观察，不增加轮询／线程／无界队列。原命令代次、截止、reply owner和32MiB池保持。未进入Scope的legacy／status格式读取不据此宣称非阻塞；同步`#()`、进程查询和其余getter／producer继续列本地待办。

[实际记录](../testing/results/2026-12-08-terminal-format-operators.md)保留524,288B隐藏中间值、debug最小负数取负panic及504ms忙pane阻塞的RED／GREEN、原Rust完整对照和固定候选指纹。新模块为ASD独立MIT实现，未复制上游源码，Cargo.lock及psmux固定来源不变。普通默认、完整A/B/C及Windows D门槛不因本节局部通过而放开。

### 6.11 格式解释器与状态观察分离（边界已接入，作业未接入）

为解除同步`#()`对Main的依赖，先让原格式解释器依赖只读Context，而不是克隆AppState、PTY／进程句柄或整屏／历史。Context提供变量／option／shorthand、窗口／pane／client枚举、搜索及shell操作；当前AppState adapter保持原同步／status异步cache语义，原解释器仍负责条件、循环、modifier、E/T间接展开与strftime。同步一次性作业只执行真正求值到的shell occurrence；两个相同文本的occurrence各执行一次，不能按命令字符串合并，也不能预执行未选分支。status原TTL cache另按既有合同保持。普通shell结果是字面数据，只有显式原E/T语义才进一步展开。

跨执行位置的Frame只携带原7项求值标志（pane／buffer／named buffer／client override、untimed、sessionless、async），RAII在返回和unwind恢复。在active format Scope内，named-buffer名称复制前计费；无Scope调用保持旧合同，不能据此宣称已闭合资源或作业owner。Frame不是Session/Run授权或目标身份；未知key的None也不是断线／过期／繁忙的替代值，观察失败须先令原format Scope失败，不能把失败当未知键后继续执行其他脚本。

后续必须以固定且计费的worker／队列执行实际解释器，原CONTROL owner／permit／期限随作业保留；Main仅处理有界且身份复核的观察／完成消息，不等待子进程或worker。枚举位置不是身份，需按原pane／native owner和Session/Run／删除代次复核；无效不回退其他pane/client。每worker最多一个在途观察，全部计入原32MiB池；子命令必须有有界stdout／stderr、取消和总期限，不用首次空cache、复制整AppState、重放脚本或广播中断取代完成。ExpandFormat的失败不得回退成可执行原始命令。这是剩余实现要求，不是本节已经通过的门禁。

[本轮记录](../testing/results/2026-12-08-terminal-format-context.md)区分source adapter已接入、无原生状态provider测试、Windows cross-build及尚未接入的worker／Main RPC。准备manifest明确`local-only`。普通默认、验收profile runtime pin与既有部署均保持；同步`#()`仍未修复，§6.10／§6.9及A/B/C/D剩余项不因结构重构消失。


### 6.12 CONTROL 格式作业离开 Main（有限入口已接通）

从`e7aff20c`接续，保持§6.11同一解释器，不预扫描／预执行`#()`，不重放表达式。CONTROL-owned 的display／list只读格式请求转入4个固定worker、全局4项准入；原请求guard移交原permit、memory、连接及命令代次，不创建第二份执行权限。每worker最多一个观察请求，经原Main FIFO取得按原pane身份重映射的变量／选项／parser引用，Main不等待作业；完成时再次核对原session、native pane incarnation／epoch与死亡转换。窗口改名／重排和冻结copy parser不是新Run；pane删除、替换或死亡撤销旧结果。保守地撤销包含已消失成员的旧拓扑，不把新pane或当前焦点当替身。

原生命令与C搜索只在实际求值到该分支时获取同pane辅助调用slot；同pane并发辅助调用返回busy，普通输入／查询和其他pane继续使用Main。作业自准入起绝对3s，输出64KiB、公开CONTROL结果8KiB；超额拒绝整个结果，不截断或返回部分成功。每作业预留拓扑256KiB、一次观察scratch256KiB及描述符8192B；解释器原2MiB／深度／步数预算另外计费。4个512KiB线程栈、缓存512KiB和调度描述符16KiB以进程生命周期lease持有；晚到查询仍持State，不能提前退款。不是整个后端所有旧字段已收费的声明。

辅助shell仅处理受控格式子任务，stdin／stderr关闭，stdout有界非阻塞读。Unix以未reap的自有child作为PGID锚，先终止自有组再wait，ECHILD撤销PID信号权限；不承诺回收主动逃离组的后代或主进程异常退出后所有子树。Windows创建暂停child，先加入KILL_ON_JOB_CLOSE Job再恢复原线程，Job仅拥有本辅助任务；失败关闭自有Job／handle，绝不广播控制事件或向原shell／其他pane发终止信号。Windows部分目前仅完整交叉构建，未实际执行。输出与OS错误均不进入结构诊断。

成功结果只发送一次，按原CONTROL代次记录失败；脚本非零退出沿原空结果语义，失败连接可继续处理下一命令。共享cache只做有界、best-effort的新条目更新；既有status／动态订阅cache和旧调用的完整计费尚未闭合。原有客户端命令／输入FIFO不改，作业通过同一Main队列观察，不建立无界代理队列。

实际双pane原生探针已从700ms同步阻塞变为约2ms前台capture，并覆盖等待期间输入／独立控制、懒求值、同脚本两occurrence各一次、输出字面性、整结果拒绝／超时后原shell与连接、同panebusy、删除撤权。完整Rust失败集合仍与前轮相同；见[实际报告及复跑证据](../testing/results/2026-12-08-terminal-format-jobs.md)。这只关闭CONTROL-owned只读格式中的已证实`Command::output`阻塞，**legacy无owner格式、ExpandFormat、动态订阅／status、getter内原生调用和其余producer预算仍开放**。验收runtime pin及普通构建默认不随局部结果切换；Windows整包升级／回退、真实交互与8小时闲置仍独立待验。


### 6.13 格式展开失败不得成为配置或分支（有限入口已接入）

从`776cc571`接续，`ExpandFormat(String, Sender<String>)`改为内部`ExpandChecked`，结果是`Result<String, Error>`；set-option／set-environment的-F、run-shell／if-shell命令展开及if-shell -F均在副作用之前检查结果。发送失败、断开、超时、预算失败不能回退原文本、空串或真假值，也不把错误文字当作格式数据。合法空值和看似旧错误sentinel的文字仍是Ok；可信错误类型才中止。失败只返回固定安全类别，不暴露脚本、终端、环境值或OS正文。

CONTROL-owned展开复用§6.12固定worker、同Main FIFO观察、原Session／pane／代次、3s绝对任务期和8KiB结果预算；成功后才发送原配置变更。untimed和附着client的原求值语义显式保留。原子语义是“展开失败不提交变更／不选择任何分支”，不宣称配置写入本身新增数据库事务。非CONTROL旧路径也增加解释器预算与typed失败，但仍在Main求值，其owner／结果保留额度和慢native完整隔离未闭合。

CLI的if-shell -F不再另发display查询并把任意字符串当布尔，而是把整个条件与分支交给原server，在typed条件成功后选分支。格式相关run-shell／if-shell交接失败后不再本地执行未展开命令，避免不确定交接的重复副作用；无server且需要格式状态时明确失败。legacy原始回复的错误文字／exit-code合同仍不同于CONTROL结构回复，不能根据任意branch输出猜测一个新退出码；本轮没有为raw protocol凭空宣告结构化错误能力。

公开9KiB padding样例复现旧CONTROL的成功回复与旧CLI条件未报告错误；新路径在不变8KiB门槛拒绝，原值保持，条件的两个分支都不执行，正常0／1分支保持。原上游set-option fixture只适配内部请求／成功回复类型，不改断言。完整源码、原生回归、失败集合、构建及剩余门槛见[实际记录](../testing/results/2026-12-08-terminal-checked-expansion.md)。这不是legacy／动态格式全部异步化或v2默认启用。新旧client实际互通后，显式transportv2runtime验收profile更新到本轮固定Windows产物；普通默认仍旧，Windows实机门槛保持。


### 6.14 原生只读格式请求复用有界作业（有限入口已接入）

从`4df9a33a`接续。普通CLI／legacy连接的只读格式原先没有原请求owner，仍在Main同步执行`#()`。在已完成AUTH的真实raw连接上，为每个TargetedSender显式启用legacy-format owner；默认构造器不代表来自已认证socket，不凭空造CONTROL客户端。只匹配display、session／window／pane／client／buffer格式及默认list-clients，自动携带原owner后复用§6.12的同Main FIFO与固定4项worker；输入／paste／创建／变更及ExpandChecked不纳入该分类。

新Legacy client仅持原命令生命期、每backend进程独立全局8项source准入和每source64项请求额度，不占CONTROL连接槽、没有伪造writer／notification队列。源额度在预留后分配owner／gate，原Source parse倍率用于后续请求／结果保留；legacy原始解码／分词发生在此之前，其完整前置计费仍待闭合，不能声称整个入口已收费。目标／格式／client选择器合计64KiB、完整结果8KiB、同32MiB共享池；超额拒绝整个结果，不截断。

legacy来源从首个格式投递起绝对2s，给现有普通CLI约3s等待留出回复空间；它不是socket到达或目标校验的整条期限。作业截止点取原source期限与既有3s工作期的较早值，不因入队／观察刷新续期。格式回复等待有5s兜底，断开／超时返回固定ERROR并撤销该owner，不能成为空成功；旧请求／helper仍持租约与slot，实际退休前不提前退款。Scope显式不跨线程，跨Main／worker只移交原Detached权利。

失败根据原owner的失败标记区分，legacy使用原ERROR表示、CONTROL保留原sentinel／结构回复；文字恰含sentinel不算错误。无-p显示失败也不静默丢失。成功metadata仍按原target／Session／native incarnation完成；普通输入、旧最大paste、EOF接受合同和未发送输入不重放保持。legacy reply的某些CLI会重写ERROR前缀／exit-code，不能因此猜正文或宣布raw protocol有新的结构能力。

[实际记录](../testing/results/2026-12-08-terminal-legacy-format-owner.md)保存713ms实际RED、CLI与原生AUTH格式矩阵、4个真实CONTROL共存、2s超时／清理、64KiB paste、精确Rust差异及配套产物。list-sessions的CLI前端仍有独立500ms等待并忽略read错误；本轮只验证对应AUTH后端，不能把它当Windows文件枚举或该前端已完成。raw checked展开、内部AppState getter／执行、动态status／订阅、剩余预算及Windows门槛仍待完成；普通默认不切换，仅推进显式验收pin。

## 7. 期限、健康和FREE／LINK分层

### 7.1 时钟与超时分类

全部期限用单调时钟，成功重绘不刷新任何观测证据。连接至少分别记录：最后收字节／完整记录、最后应用view seq、最后control回应、最新输入阶段、最后真实metadata读取、UI接纳／写出时刻。不能互相替代。

| 操作 | 候选期限／后果 |
| --- | --- |
| capability／AUTH／绑定 | 各最多3s且受调用总context约束；失败明确阶段，不attach/重放 |
| 空闲、无未完成消息 | **没有屏幕静默read deadline**；NC、没输出、不眨光标都不构成故障 |
| 已开始的物理记录读／写 | 自首字节开始计时，5s无实际字节进展，或单记录累计10s，分别报header/body/read/write/no-progress；与空闲区分 |
| 逻辑view分片组装／发送 | 自首片起总计30s，上限与无进展预算同时生效；持续慢流到总限也明确失败，不无限等或只重置短timer |
| 输入写入 | 沿3s上限和取消；含部分写／底层native无法证实的结果为uncertain，不重试。等待有界队列本身也受调用context约束，不能排队后永不开始 |
| 正常控制结果／event接管ACK／view ACK | 请求／消息最后片完整写出后才开始5s回应预算，逾期进入对应consumer/control-stalled状态；排队／写消息仍受独立总预算。不能把普通画面没变化当ACK超时。不得盲目重发副作用 |
| 探测 | 无control响应10s才调度一次轻量ping，完整写出后5s未回应先suspect；两次连续探测失败仍无有效control证据则该View只读、报probe-timeout。ping本身排队或写不出按相应阶段报错，不伪报pong超时；任意字节或旧view不算pong。与有界记录总限分别计原因 |

探测由活动连接监督循环执行，不依赖Model.Update／每秒取整屏；正常消息已证明control活跃时抑制多余ping。忙于已接受native写入可报告busy及阶段，不能用busy无限延期；超过该操作总预算仍不确定失败。限额错误、EOF、中断／取消、连接重置、协议损坏、积压、header/body停流、probe未回分别分类，不再归为同一句timeout。

### 7.2 四种证据分别维护

| 证据 | 允许表达 | 禁止推断 |
| --- | --- | --- |
| 原进程／pane liveness | 已证实存活、已证实结束、未知 | view断线→Run退出 |
| transport health | connecting、ready、suspect、resyncing、failed及原因 | 收到输出→Agent完成；metadata失败→socket失败 |
| 画面新鲜度 | 完整基线、应用seq、同步落后／失效 | 无新画面→不新鲜；socket有字节→已绘制 |
| metadata／attention与Agent工作证据 | ADR-0089真实读取时间／15s鲜度；可信事项与明确推断；活动仅是输出活动 | 静默→idle或waiting；FREE→已验证Agent空闲 |

**LINK只用于已明确的当前目标传输失败／无法完成连接。** 仅metadata过期、UI暂时落后、可恢复resync或单次probe未回不再伪装LINK。新投影设计：有pending优先WAIT/WAIT?；无pending且正常观察FREE，短暂stale为FREE?；无可用观察／基线同步／suspect为SYNC；实际连接失败为LINK。SYNC只表达“正在同步或暂不能确认”，不是新任务状态。UI label／说明与样式必须走tokens，导航／批准权限仍按freshness＋目标重验，不能因显示FREE?放宽。

状态说明保留最后成功时间、失败阶段及原因；FREE?/SYNC不隐藏刷新错误，不通过改名把冻结写成已修复。健康自身也必须老化，不能把最后一次pong无限视为当前ready。

健康原因还须标明control、view或input delivery哪一段失效；control还能pong不保证原pane能输入。底层输入写入实际失败／不确定导致只读时保留其原因，不用pong把它刷回ready；单个合法不支持键／被拒绝命令则是request失败，不自动判整条流断开。

桌宠自己的paint老化只能改变观察鲜度，不可合成transport failed。健康监督可报告网络／解码状态，不能把heartbeat当metadata读取或自动延长待办权限；Model.Update、renderer stdout、宿主显示分别诊断。若TUI输出write阻塞，本机健康证据可保持ready同时显示“UI落后”；不通过修改Windows Terminal设置掩盖。

### 7.3 Go候选的独立收发与控制监督

[实际Go dispatcher候选](../testing/results/2026-12-04-terminal-client-dispatcher.md)用同一认证socket的固定reader／writer／supervisor替代API持锁读写。最多63普通＋1保留health owner，排队／执行／完成未消费都计入，网络I/O不持状态锁；取消排队未开始的请求不扩为别的请求失败，已开始而取消则撤销原binding、不重放。回应完成、原Write退出、调用方消费分别成立才归还owner；API成功也等待原Write返回，成功返回后不遗留能关闭连接的caller取消回调。

writeUntil、control response及view逻辑时钟独立；早到结果或完整view不能抹掉原writer期限，插入control／Next返回不重置持续decoder的view期限。匹配control用计数判据，不能因同tick丢证据；未开始的请求不能接管回应。退出后唯一reader释放半帧组装，已交付不可变owner保留原生命周期。

10s无匹配control才单个ping，完整写出后5s未回先suspect；第二次连续失败且无新control才终止。queue／write阶段失败独立，不报成pong丢失；最近两个超时probe有限去重迟到回应。只状态变化合并通知，普通pong不造成UI重绘或续metadata。ControlHealth中的ready只说明控制证据，binding终止仍保留view／write等首因；不能升级为输入／Agent可用。

真实Main900ms、实际10s idle及合成20s两次失联已有局部证据；完整慢sink／全部总限、后端调度、input/event/整体credit／UI本地代次及Windows门禁仍未闭合。正常入口与完整base继续关闭，不把客户端独立监督替代整个协议交付。

### 7.4 后端期限监督必须独立于忙闲和写出

基线`bd8695b`的只读服务候选有实施缺口：`transport_endpoint_runtime.rs:215–235`在`has_controls()`为真时直接继续循环，ACK期限检查位于其后；因此“每轮控制有批次上限”不等于“绝对期限一定执行”。这是代码层活性风险，不是已确认的Windows纯闲置根因；后续局部实现与证据见下，完整门禁尚未验收。

[后续局部候选](../testing/results/2026-12-04-terminal-backend-deadlines.md)采用原reader／唯一writer加固定监督，统一State锁内仲裁和notify_all；capture以真实结果通道中的完整Reply／Info接管作为阶段完成证据，单独Cell元数据就绪不能退休期限。接管后的原有有界Reply owner留在Pending.ready，writer取走后才转Publishing，不增加整帧副本。原writer仅把不可延长的view截止点传给插入control写，不复制可能已被合法ACK撤销的阶段期限；到期撤权和I/O退出／报告分别验证。实际Unix控制交接RED→GREEN及受控loopback证据不替代完整base、30s全部发送边界、生产入口或Windows验收。

正式实现必须遵守以下合同，第7.1节的数值和起算点保持不变：

1. **期限登记属于操作owner。** 捕获、逻辑发送、完整发送后的ACK、native输入、控制回应各自保留不可被无关活动延长的起点／到期点。排队和发送不是同一阶段；单独收到pong或画面不能销掉尚未返回的原Write。合法ACK／原捕获完成只能退休对应阶段，不能因监督者读到旧期限误杀后继阶段。
2. **监督不依赖空队列。** 每活动连接采用固定、可取消的监督任务（或能证明同等活性的事件循环）；它不能等待Model.Update、Main捕获、控制队列清空或阻塞Write返回才检查期限。持续合法control、持续view、慢consumer和慢writer均须单独验证。不得每条消息新建线程／goroutine；监督栈、状态和唤醒也纳入第6节预算。
3. **撤权与清理分开完成。** 到期时在短状态锁内核对原binding、阶段及操作代次，单向锁存首因并停止接管新工作；锁外通知原native owner和唯一writer。不得持锁等待socket／native调用。到期撤权不代表OS写已退出、资源已释放或对端已收到错误；未退出的工作继续计费。
4. **只有writer写协议。** 监督任务不另写错误、不向半条记录中插入终止消息。原writer在安全记录边界、原有有界预算内尽力写一次终止原因；部分记录写失败则关闭，不能续成另一条记录。中断／shutdown的选择必须验证不会破坏仍可发送的完整失败记录；不能把本地已锁存原因当作对端必然收到的原因。对端只收到EOF／reset时如实报告本地读取阶段。
5. **唤醒和退出有界。** writer、reader与监督共享状态时须防丢唤醒，状态转换唤醒所有相关等待者；正常close及任一任务启动失败都撤权、取消并回收已启动任务。迟到capture／ACK／回调仅按原代次退休自己的owner，不能重开binding或给新操作续期。

新增以下阶段B必过场景；这是验收设计，不是本轮执行结果：

| 场景 | 必须成立的结果 |
| --- | --- |
| 首屏完整发送但不ACK，同时持续单个在途合法ping | ACK仍按完整发送后的5s期限处理；pong不能续期；原shell身份与其他client保留 |
| Main捕获未完成，同时control持续前进 | 捕获期限仍有效；控制可用不能代证view生成；正常捕获完成须撤销对应旧期限 |
| 逻辑view分片间持续control／持续小写进展 | 记录无进展／累计期限和30s逻辑期限均生效；持续字节不能无限续总限 |
| 原Write阻塞但回应或完整view已到 | 原Write期限与owner保持；不能提前成功或释放；局部失败不广播给其他pane |
| ACK恰在到期边界／capture完成与监督并发 | 按同一状态锁与操作代次仲裁，只产生一个终态；成功完成的旧阶段不能被旧timer再次终止 |
| 监督到期、半记录失败、任务启动失败或正常关闭 | 撤权、尽力报告、实际I/O退出与额度回收分别核对；无重复终止记录、悬挂任务或输入重放 |

单连接的内核队头阻塞仍然存在。监督只能保证本地检测与撤权不被业务忙闲饿死，不能保证阻塞中的socket立即交付控制结果，也不能证明宿主已经显示。完整交付仍按第9节A～D；若片段／credit方案经Windows实测仍达不到控制延迟，再按第10节评估独立控制连接，不预先增加旁路。

### 7.5 终态必须在观察临界区提交

后续[首因交接候选](../testing/results/2026-12-04-terminal-endpoint-first-cause.md)在实际认证服务复现两类覆盖：writer已取得native `stale-scope`后、外层收尾前，supervisor以通道关闭覆盖为`producer-ended`；reader已拒绝外来binding后、收尾前，被稍后的capture期限覆盖。只在最外层`finish`锁存不够，不能把原生错误交接中的空通道当新的根因。

统一合同为：**内存状态操作的终止错误与closed在同一个State临界区提交，释放锁后才唤醒／清理。** `Shared.transition`只接管这种终止失败；普通键不支持或业务请求拒绝须作为结果值返回，不能因为共用入口而关闭binding。reader协议校验、writer结果接管与supervisor期限检查共用此仲裁；不在临界区做阻塞I/O或重入State。

I/O在锁外执行，在结果边界先提交EOF／失败，再做native client关闭与join等外部清理。正常EOF也是原binding终态，但没有凭空生成一个peer错误；之后的I/O错误、迟到成功、旧checkpoint或正常关闭都不能替换已经提交的终态，也不能再次执行受保护工作。仲裁顺序是**第一个在状态锁下提交的终态**，不承诺把不同线程尚未观察的OS错误按墙钟排序。

唯一writer在每个新view片段的准入处重新检查终态，停止未派发descriptor／新片段及旧计时阶段再开放；已经准入的OS Write仍可能有界迟到，不能宣称已取消或提前归还其额度。副作用／输入继续沿原单次投递和不确定合同，不能为错误补发输入或杀原shell。旧v1错误slot与native输入首因仍按各自已接受合同保留，不把本入口当作已完成的跨所有来源全局仲裁。

两项真实Unix交接回归、正常EOF／迟到工作及非终止结果的状态探针分别记录；它们不替代任务启动失败、全部慢sink／逻辑总限、input/event/credit、UI代次或Windows门禁。正常runtime仍不注册v2、不宣布完整base。

## 8. 恢复、代次与兼容边界

- **正常无输出：**ready保持，不申请checkpoint／不重连。有效ping/pong只证实协议端点可响应。
- **基线缺口／正常resize：**同连接一次有界resync，保留最后完整画面并标同步；几何／基线未验证时只读，完成合法checkpoint后恢复。已接受输入按原FIFO及身份完成／标不确定，不复制到新binding。鼠标手势、链接命中及表单推断暂停，不能在旧格上继续操作。
- **硬流失败：**立即只读并按原身份保留最后观察；取消该连接待构建画面、未完成片段和旧回调权限。只允许用户显式重连原Session/Run，经Manager／后端活体／删除标记复核；不自动新建Run、重启shell、发送reset或重放输入／clipboard。重连是恢复入口，不是根因修复。
- **切Tab/Run／关闭View／删除：**旧binding/generation所有异步结果失效；删除以ADR-0096明确标记优先，晚到checkpoint／ACK／待办都不能复活旧身份。其他View及其他pane不受牵连，队列与worker结束可独立验证。

自愿切换／关闭先沿原输入排空屏障，或确认取消尚未写入的任务；硬失败无法证实取消／写入的已接受工作标uncertain，不能默默当作未发送或复制到新目标。跨worker取消不保证中止已进入的native调用，旧结果只能更新原操作的不确定证据，不得重新授权旧View。
- **新旧组合：**v2前端＋旧compact backend回compact-v1；再旧才legacy。旧前端＋v2 backend依旧用原表示和共享copy语义。同pane不同表示各有一致的源revision，不能强制所有client升级；fallback明确不享有事件可靠／行delta合同。
- **能力分阶段：**checkpoint/control/event基本v2先验收；`line-delta-v1`另协商且可禁用，新连接禁用后在v2内用checkpoint-only，不改变现有连接解码。只有已协商的普通delta缺口能走checkpoint恢复；畸形数据不能默默降级。不同协议均保留完整身份及2MiB逻辑预算。
- **交付：**新psmux字节须新固定runtime profile／源码与许可，完整隔离便携包过原生门禁后推广。保留旧目录及正在承载的Run；不能仅更新Go exe声称新协议可用。updater跨runtime拒绝边界不变，不能就地覆盖活runtime或绕过回退摘要验证。无SQLite／TOML迁移需求。

## 9. 分阶段实施与可复测门禁

实施状态另见[实际记录](../testing/results/2026-12-03-terminal-transport-implementation.md)：A1 可见行缓存／重复推送通过局部本地实际 PTY 对照；健康投影已将metadata过期与流失败分开；Go/Rust信封和有界组装已互通，集中合同见[TERMINAL_TRANSPORT](../TERMINAL_TRANSPORT.md)，尚未接入／公布v2端点能力。[A2回复子系统](../testing/results/2026-12-04-terminal-writer-budgets.md)已补4视图／4查询准入、64未完成capture、capacity租约、非阻塞FIFO与公平批次；仅此回复保留池32MiB、每client份额8MiB，不等于全局额外传输池已闭合。legacy完整画面回复仍按原表示，不能套用v2小控制结果256KiB队列；新v2必须将view与小回复分开。[共享保留／layout缓冲](../testing/results/2026-12-04-terminal-shared-memory.md)随后统一接入同一32MiB池，去掉回复的整屏副本，增长期间旧／新buffer同时收费；fast-layout typed副本已有[实际保护](../testing/results/2026-12-04-terminal-snapshot-budget.md)，overlay／组合metadata和其余队列／临时对象仍未全部计费，完整v2连接／事件／credit及行delta仍须推进。阶段门禁保持，不用局部完成替代全目标。

每阶段独立RED→GREEN、短模块≤500物理行、ADR/Feature Ledger/原始证据/本地提交；未通过不进入默认发布。下列为**待执行验收**，不是本轮新测试结果；保留现有339 catalog设计状态，实施时沿既有TC-TRM-013/021、TC-LIFE-007及有关输入／资源用例补充，不改旧ID或回填已执行。

| 阶段 | 完成物 | 阶段通过条件 |
| --- | --- | --- |
| A：v1成本与可归因 | 分层结构诊断、可见dirty/metadata缓存、writer预算；仅兼容的v1优化 | 复用077237a窗口／样式／负载；正常静默、copy无变化、同pane双client、response/push、半帧分型均有对照；不声称v1具备独立可靠事件 |
| B：v2基础稳定性 | 协议规范/golden、capability与binding、长度/分片、独立事件/回执、credit与公平性、健康投影 | Go＋实际Rust互通，unsupported四组合与混合client；事件slot覆盖/重复RED→GREEN；长度拒绝无大分配；慢流/停流/取消/队列满/ACK缺失/断连均单独分类；无副作用双发、输入重放或pending Run复活 |
| C：行delta | checkpoint/base/ACK/epoch、有界dirty与接收层完整Screen | 同一受控输出并行checkpoint-only与delta逐次语义对照；Unicode/宽格/组合字/OSC8/copy/search/cursor/mode/resize/zoom/alternate-screen一致；丢/重复/旧代次delta→一次有界resync；引用窗口和内存可回收 |
| D：Windows完整候选 | 固定psmux/ConPTY全包、真实普通shell与Agent及资源报告 | 默认shell自启动起无Agent、Agent退出回原shell分别验证；Windows Terminal／最右侧宿主滚动条、IME、输入框／复制、最小化恢复与慢宿主写出单列；8小时普通shell闲置0非预期断连、原身份保持且之后能输入；不操作用户日常安装 |

性能预算：同机同负载至少5次，每组≥1000次可归因输入，报输入→Update、→本地表单View、→写出、Agent回显分开p50/p95/p99/max。正常sink的本地Update/表单响应目标p95≤50ms、p99≤100ms、max≤250ms；原100ms慢sink另列，不能把写出受限延迟混算成本地处理通过。Windows实体反馈需独立测量，不把软件write完成称已显示。

流量目标：191×69冻结copy的rows与copy装饰不变时，无对应row payload／重复扫描编码，允许必要metadata/health小消息；500×200单行100Hz nominal负载相比077237a实测约5.6MB/s至少降低80%，并报告实际输出率。低流量必须伴随最终画面／最终拖选位置一致，不能靠掉帧、停读PTY或失去输入换结果。

资源目标：复用1/5会话基线和500×200密集压力；正常5会话总额外常驻工作集目标≤8MiB、该视图压力峰值增量目标≤16MiB，分别核对Go与owned backend、OS socket/线程、分配和已记账容量；三者不是同一指标。持续输出30分钟后不得随帧数线性增长；关闭View／慢client退出后释放，原进程仍存活。若预算或收益不达标，阶段C不推广，保留已验收v2 checkpoint-only并优化；调整预算须另记证据，不以cross-build代替Windows计量。

故障矩阵必须含：首帧抢跑、header半包／损坏length、声明/实际字节不符、跨片错offset、身体持续前进与停流、真实2MiB超限、慢reader、慢Go Next、慢TUI stdout分别对照；一个slow client／持续小reply不能饿死另一client或view；可靠事件去重、错误不被好帧覆盖、接管后host拒绝不重放；普通Tab/BackTab/Enter/IME/Ctrl+V与复制手势保持顺序；删除/切Run期间旧结果拒绝。原始诊断只保留结构，持续80%以上流量下降不能作为现场timeout根因证明。

## 10. 诊断、取舍与代价

默认仅每活动连接固定64条结构环＋聚合计数：版本/epoch、本地脱敏身份、阶段、kind、request/event/view序号、base/offset、声明／实收字节、队列项/字节/高水位、构建/合并/替换/ACK/恢复次数、阶段时间与关闭原因。无正文／链接／输入／clipboard／数据hash、密钥／端点／代理信息。显式诊断导出有大小上限，常态不写每帧磁盘日志；源/二进制/profile hash作构建证据，不作用户终端数据摘要。

比较取舍：

| 方案 | 决定及原因 |
| --- | --- |
| 增大2MiB／延长所有timeout／断线自动重连 | 不采用为根因方案；改变风险窗口而不解决重复构建、队列和事件丢失，也不能证明原shell状态 |
| 只靠compact全量＋更慢刷新 | 保留兼容／回退；已证实重复成本，不能作为最终方案；不得让输入/事件跟随显示帧一起丢弃 |
| 直接转psmux raw control/在Go重建VT | 不采用；已有ring覆盖／有损UTF8及双parser/双history代价。iTerm2本地PTY架构不是现有Go UI的廉价模块 |
| 一开始逐cell delta／压缩／永久事件日志 | 暂不采用；行替换更易校验，正常快照足以checkpoint；压缩不解决可靠性且须另有解压预算，终端事件不升级为数据库事务 |
| 默认两条输入／数据连接 | 暂不采用；先用一条连接的小片段/credit，保留TCP队头阻塞限制；有原生证据证明仍不能满足控制延迟时再分离，不做临时中断旁路 |
| 本方案 | 可确定的有界可靠语义、一个VT权威、有限内存与按阶段交付；代价是新跨语言协议、有限基线/行引用、ACK/credit/状态机与完整Windows兼容测试 |

## 11. 一手依据与许可证

核查日2026-12-03。Context7用于官方索引；本次WezTerm索引返回main通用CLI而非固定mux实现，具体决定继续依据已归档固定源码。全部证据范围沿[审查报告及SHA清单](../testing/results/2026-12-03-copy-frame-review-evidence/README.md)，不把未运行源码写成平台验证。

- **WezTerm `5046fc225992db6ba2ef8812743fadfdfe4b184a`（MIT）：**[sessionhandler PerPane/compute_changes](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-mux-server-impl/src/sessionhandler.rs#L39)、[client dirty/stale/按需取行](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-client/src/pane/renderable.rs#L304)、[独立clipboard PDU](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-mux-server-impl/src/dispatch.rs#L128)。借鉴状态与按行同步；它的seqno不是本方案ACK合同，unbounded队列／按length直接分配不照搬。
- **iTerm2 `c9b64756bb9968d2e6404961153e9f26634c8c70`（COPYING实际GPLv3）：**[ByteBudget](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/Tasks/ByteBudget.swift)、[bootstrap/unpause历史与pending](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/tmux/TmuxWindowOpener.m#L231)。借鉴消费字节预算、恢复先建一致状态；该budget `take`可暂越水位，不当本项目硬帽证明。web本轮ByteBudget页读取失败，依据沿此前已验证官方blob，不把该失败当新核验成功。
- **tmux 3.3a `0b355ae8114511e1ff6359272b164f1cdf718e80`（各文件ISC风格）：**[control.c 水位/最旧block年龄/公平输出](https://github.com/tmux/tmux/blob/0b355ae8114511e1ff6359272b164f1cdf718e80/control.c#L433)、[官方control mode](https://github.com/tmux/tmux/wiki/Control-Mode)。借鉴每client反压、命令回复边界和pause后capture恢复；不照搬当前psmux同名但不同实现的pause。
- **xterm.js `7f598a36753f4d950ee63dc91bd6a92290f7e037`（MIT）：**[WriteBuffer让步点](https://github.com/xtermjs/xterm.js/blob/7f598a36753f4d950ee63dc91bd6a92290f7e037/src/common/input/WriteBuffer.ts)、[官方flowcontrol](https://xtermjs.org/docs/guides/flowcontrol/)。借鉴消费回执／高低水位和有限时间片；不采纳丢超量PTY字节或照搬50MB安全帽。
- **Bubble Tea v2.1.2／本项目：**固定主循环／renderer边界沿ADR-0084，网络优化不保证stdout/宿主渲染；ADR-0081/0088/0089/0094/0095/0096继续分别保护流错误、输入、观察、更新与删除。

仅参考机制，独立实现；不复制iTerm2 GPL产品代码、切换依赖或改变许可证。原设计轮只有设计与文档核查；后续实施证据按第9节独立记录，Windows门禁未完成。

### 6.15 列表前端按完整回复与绝对期限收取（有限入口）

从`fa38bda8`接续。§6.14的真实AUTH后端已异步，但普通`list-sessions`前端仍忽略500ms `read_line`错误，只读首个LF，能将合法慢格式返回空成功。现有单次命令协议不新增猜测式ERROR检测：客户端发送AUTH与一条命令后半关闭写端，认证需完整且准确的OK行，正文需严格UTF-8、非空且以LF结束，并读至正常EOF才接受。保留多行和看似ERROR的合法格式数据；没有长度／typed状态的旧协议仍无法证明LF后缺少的语义数据，不能冒称端到端结构化错误已完成。

认证256字节、正文2MiB、命令256KiB，超限／半帧／坏UTF-8整次拒绝，不返回可用前缀。单server绝对3s、整次枚举绝对4s，单次connect至多200ms；有进度不延长期限，无请求重放。连接／认证／读写错误保留安全分类并返回非零，不据此删除注册项；既有确认拒绝连接／死亡PID的清理不变。前面server已输出而后面失败时，退出状态仍为失败，调用方不得只用stdout判成功。raw后端ERROR与普通数据的旧协议歧义另行保留，不用任意正文前缀作判定。

本机实际套接字证明双FIN后更新SO_RCVTIMEO可能返回EINVAL，即使仍有缓冲数据；因此发送之前设置最多50ms固定读量子，读取循环独立复核原绝对期限，只在量子超时继续，不吞实际I/O错误。正常EOF立即结束，期限的OS唤醒误差不等于新增重试预算。key采用257字节固定缓冲及普通文件检查，诊断不包含key／请求／正文；文件系统open／read本身不能由socket期限打断，不能承诺整个OS调用硬实时。原目录／port扫描、raw checked展开、动态格式、原生getter及完整资源／Windows门槛未因此闭合。

[实际记录](../testing/results/2026-12-08-terminal-listing-response.md)保存真实CLI的700ms RED／GREEN、真实socket／受控CLI故障矩阵、全套差异和配对构建证据；受控peer与原生server分开，强制Unix的Windows式文件名镜像不作为Windows枚举验收。普通无标签默认保持旧协议，显式验收pin仅对应本轮核对的固定产物。

### 6.16 raw checked 展开的阶段 owner 与后继值租约

从`3df714a4`接续。真实AUTH raw的`set-option -F`仍无source owner，713ms双pane RED证明`#()`在Main同步执行；普通CLI的dispatch不能替代该raw路径证据。只在真实raw TargetedSender显式启用的legacy owner上，在`checked_expand`发送前建立独立2s阶段scope，复用原typed成功／失败、固定4项worker、目标身份和同Main FIFO；已有CONTROL／来源scope不替换、不重复预留。未经真实AUTH的默认构造器仍不伪造来源。

该scope只覆盖展开，不能将2s期限套给随后set／if分支或正常长命令。成功返回前，`format_values::Values`保存原owner的只保留额度的Hold；退出阶段恢复CURRENT，不给后继操作假造格式焦点或格式deadline。后继Main请求用独立FormatValues封装，保留原结果／参数额度、每来源64项permit及实际描述符额度；Main在原unpack之前取出keep，维持到该次消费结束，peek保留原输入优先／稳定排序及Targeted身份。keep没有执行权、不替换原target、不重放或扩大请求额度。取消展开不保存成功值，迟到作业仍按原witness／2s期限拒绝。

每raw命令最多持有原legacy准入的8个来源；旧引用／排队请求／长正文仍占原source slot与额度直到实际退休，不因阶段过期提前退款，也不宣称该保守保留是零成本。描述符／permit准入失败使本命令sticky拒绝，raw返回固定ERROR并清除pending chain，不在额度恢复后继续该命令。前面已经接受的操作不广播取消；独立后续命令可重新准入。仅资源Hold不会让新变更因已完成展开的deadline而失效，原请求自身的身份／输入／排空合同不变。

这只闭合展开值与后继Main在途生命周期，不将AppState最终保存的所有option／env／动态状态计费冒称完成，也未隔离内部原生getter／动态status或所有内部调用。原32MiB池、8KiB结果、64KiB格式、CONTROL期限与输入／paste上限保持。新增实现独立撰写，沿固定MIT psmux边界接入，不复制iTerm2源码。

[实际记录](../testing/results/2026-12-08-terminal-legacy-checked-owner.md)保存raw AUTH RED／GREEN、2s失败不变更、2300ms正文一次执行、条件分支和原shell证据。完整Rust／Windows交叉构建及配套产物按实际证据补齐，不以局部测试或新模型签收普通默认。Windows实机及§9门槛保持。

### 6.17 同步输出没有释放前缀时移交原缓冲

从`11c9c57f`接续。原4MiB sync gate计时门槛在旧、新冻结程序各3轮均未通过，不能以它是历史失败就签收。固定MIT psmux的扫描范围已经是新字节＋尾部，另一个开销是每次open更新仍执行`data.split_off(0)`，产生一个长度为零但容量随held增长的返回Vec。实际生产函数片段RED在4,177,928输入字节／255批上观察到空返回容量累计1,061,212,136B；这是累计容器容量，不是峰值RSS或唯一物理分配。

在没有可释放前缀（at=0）时，直接将data移交held并留下空Vec；有前缀时仍沿原split路径。不反复制造已有held的副本／大容量空输出，也不增加cache、worker、队列、协议cap或窗口上限。原1s超时、4MiB实际held上限、query flush保持open、结束标记、EOF、原字节顺序与下游parser入口不变。未扩大本轮到部分begin标记的旧检测语义或重写整个同步输出架构。

新回归给4MiB输入的空结果累计容量设16MiB上限（允许按输入批次有界复用），旧路径RED、新路径0B GREEN；逐字节分片覆盖前缀、多帧、Unicode和OSC8字节，另覆盖query／timeout／EOF／超限释放。生产函数片段probe验证manifest与原片段SHA，不能以它替代完整backend或Windows。实际owned PTY另核对完整帧可见性、1s无新输出flush和原Session／pane／shell输入连续性。

[实际记录](../testing/results/2026-12-08-terminal-sync-gate.md)保留分配RED、未改变的500ms旧／新对照、完整Rust与原生／交叉构建的不同证据。只减少原同步缓冲的累计容量申请／复制，不宣称已给全部native解析／history／OS内存建立新总预算，也不以此认定Windows纯闲置、宿主滚动条或所有Agent卡顿根因已解决。其余本地预算／getter及Windows／普通默认门槛保持。

### 6.18 格式元数据读取的锁与首次复制边界

从`e614c072`接续。`pane_current_path`曾遗漏scoped parser准入，仍在Main直接`Mutex::lock`；占锁500ms的真实格式求值回归复现约501ms等待。改用既有`format_lock::acquire`；锁忙或poison沿既有typed错误退出，不查询原生进程目录、不发布server cwd兜底、不清除订阅或重放命令。无scope的内部读取保持原锁语义。

`pane_path`与`pane_current_path`还曾在后续裁剪之前无条件克隆OSC路径。128KiB合成路径经过只保留一个字符的表达式时，旧求值仍分配131072B。借用的路径和shell-command元数据改在首次拥有副本前使用既有字符串／累计临时预算；拒绝保持sticky，不能以空字符串冒充成功，结果上限、worker数量、原source owner和身份校验不变。不修改或截断parser自身的OSC状态。普通／Unicode及无scope的上游含义沿原解释器保留。

这只关闭已证实的parser等待与首次元数据复制缺口，**不是**将全部原生getter、进程表／PEB／registry调用移出Main；这些原生调用、动态status／订阅及最终AppState长期状态预算仍须继续实现。实际RED／GREEN、完整Rust差异、候选产物及Windows边界见[记录](../testing/results/2026-12-12-terminal-format-observation.md)。普通默认仍按§9门槛，未因局部回归提前推广。独立实现，沿固定MIT来源，不复制iTerm2代码。

### 6.19 原生格式观察的有界快照、原进程引用与单次期限回复

从`6781806d`接续。CONTROL／legacy只读与checked格式已在固定worker求值，但current-command/path变量仍回Main调用原生进程表／PEB／registry。定向700ms边界在真实私有PTY／AUTH／Main路径复现兄弟checkpoint约709ms；非Windows夹具只启用原child.process_id缓存并延迟原stub，不能当Windows API或现场根因证据。

Main只取有界OSC／title／hint快照，保持原tiled／floating目标；fallback原生查询移到既有4个format worker和同pane native permit。OSC command仍优先，不做不必要进程查询；目录保留bridge公告优先、真实目录、warm hint及公告／server cwd顺序。WSL查询使用原有有限registry读取，不初始化或等待legacy渲染的共享OnceLock。此处不改变内部AppState／动态status的旧调用路径。

Windows Child增加只读ProcessObserver。原OwnedHandle由Arc共享，Main仅克隆引用，不锁proc、不DuplicateHandle或调用Win32；worker在观察前后用原handle核对PID和零等待存活状态。原proc Mutex与poison恢复合同保留，observer不与它竞争；不延长pane job寿命，不发送控制事件、kill或终端输入。GetProcessId/Wait失败表示未知，不冒充进程结束。另以Session／pane版本、writer epoch、dead和cached PID复核原Run；CwdHint共享latch只供身份比较，worker不提交，回Main核对精确hint对象后才latch，替换／移除／ABA均拒绝。

原2MiB格式临时预算中一次预留1.5MiB native workspace，同一job的顺序观察复用，不逐变量累加。进程表最多512完整行；名称投影前先限制原生字段260 UTF16单元，沿原whole-string lowercase规则转换（含上下文sigma），再压紧保留容量，最多1024B。单行有限decode／case／shrink scratch不超过16KiB，包含在1MiB table／name／creation memo／树包络内，不先建无界lossy／lowercase副本。既有USHORT目录／registry／转换另在512KiB内；这是保留容量包络，不是OS kernel或全进程RSS硬帽。只在worker本次观察使用表，不写render全局cache／新建刷新线程；超限与不完整枚举整次拒绝，不截断。PEB奇数字节数在分配／读取前拒绝，避免floor长度分配后多写一字节。

不可中断的原生函数可能晚于job期限返回。Main按原期限／撤权给调用方一个typed失败，late Complete不得再次回复、改status或交付后继副作用；原worker、pane permit、状态和容量仍持有到真实返回，不能通过提前退额度／另起线程绕过限制。同pane新native观察及时busy，兄弟输入／控制仍由Main服务。CONTROL原3s job上限及legacy来源更短的2s期限保持；不把超时当原生调用已经取消。

实现仅沿固定MIT psmux `20aa1d7254ee93f64dafa059ef89341d9767470a`独立适配；filedescriptor 0.8.3已有OwnedHandle Send／Sync实现，不新增依赖。Win32条件核对官方[GetProcessId](https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-getprocessid)、[WaitForSingleObject](https://learn.microsoft.com/en-us/windows/win32/api/synchapi/nf-synchapi-waitforsingleobject)及[进程对象寿命说明](https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-terminateprocess)，不复制iTerm2代码。实际测试、Unicode边界修正和剩余门槛见[记录](../testing/results/2026-12-12-terminal-native-format-observation.md)。§9普通默认、完整动态／长期状态预算及Windows整包／真实交互／8小时闲置门槛保持。

### 6.20 CONTROL 定时订阅使用原作业池并为前台保留容量

从`67ddcf3f`接续。§6.19只接管一次性格式作业；`control_dynamic::poll_at`仍在Main同步展开订阅。真实私有PTY／AUTH／CONTROL的700ms `#()`复现兄弟pane checkpoint约713ms，不能把四client轮转和两次求值之间的2ms检查当成可抢占的时间预算。

订阅改为每实际CONTROL client最多一个在途观察，复用原4个format worker、Main FIFO／RPC和原解释器。派生owner绑定原notification sender及每源64项command permit，不创建伪CONTROL连接、代理队列、每事件线程或新的执行权限。后台全局最多2个真实未退休作业；共享4项gate的后台准入仅在总占用小于2时允许，给前台保留另外2项，前台自身仍不能越过原4项总帽。后台名额和租约随原worker真实退休，不因取消、超时或订阅移除提前退款。

每观察3s绝对期限，原Main快照／Session／pane版本、writer epoch、PID及dead状态复核沿§6.19。另保存一个紧凑的原active pane／window／Session身份和每client单调订阅代次；替换、取消（包括同名ABA）、正常EOF、关闭和原Run变化使旧结果失效。浮动pane用实际求值pane，不以tiled pane冒充通知来源。重新观察即使字符串相同，只要原身份不同也不能被旧缓存吞掉。旧`what/target`字段的上游实现原本未用于选择求值对象，本节保持当前active求值范围，不宣称实现完整tmux目标订阅语义。

原每订阅1s节奏、client／名称轮转、4client／64名称／4096B格式／8192B值及2MiB每client保留预算不放宽。观察额外预付1024B ticket／descriptor包络、16KiB来源owner及原请求描述符；复用原job与2MiB临时预算，结果容量由原Hold保留直到通知编码／缓存移交，缓存仅保存一个weak pane stamp，不按64名称复制256-pane拓扑。仅成功入原有界通知队列后才提交缓存。busy、过期、撤权和目标变化表示此次未知，不提交伪值或关闭健康源；实际求值／大小错误仍沿原策略拒绝原client。容量、通知和opaque native调用不是无限等待或全进程RSS硬帽。

[实际记录](../testing/results/2026-12-12-terminal-control-subscriptions.md)分别记录同条件RED／GREEN、原生通知生命周期、资源退还及固定源对照。现有内部status／自动命名／其他AppState格式入口和长期选项／环境状态仍须核对；本节不将它们改为后台订阅，也不签收完整预算或普通默认。Windows整包升级回退、真实交互、8小时闲置及§9默认门槛继续单列；没有推送发布。参考原ADR固定上游机制独立实现，不复制iTerm2源码。

### 6.21 Main 观察忙 pane 时保留未知及原归属，不等待 parser

从`1a4d3911`接续。§6.7的单pane capture和§6.20的格式池并未覆盖Main的数据tick／100ms housekeeping。实际标题／进度／OSC52 helper在原parser占锁500ms时均等待约500ms；双pane真实PTY／AUTH／v2探针中，后台原parser占锁900ms、等过150ms housekeeping后，前台checkpoint仍等待约759ms。只改OSC52后真实路径仍失败；owned进程栈确认另一路为`run_server → for_each_pane_mut → update_mouse_proto_owner → Mutex::lock`，不是把该等待归给网络或Windows。

这四个观察入口改为非阻塞读取。标题忙时保留旧值并继续其他pane，下次观察重试；OSC52未取得锁就不得take，原一次性payload保留在原parser，下次原housekeeping消费，其他已就绪pane可先服务。不同pane不保证全局到达顺序，沿原每次扫描首个**可取得**payload和单槽转发政策；同pane不猜新值、不重放或重复消费。进度忙时不提供观测、不发送`0;0`伪重置；旧client缺字段不写host OSC，下一实际值可再次发送。

鼠标归属在同一次锁内读取协议mode和alternate-screen，锁忙／poison均不改变已有owner或wheel授权。不得用None／false兜底造成鼠标撤权，也不在放锁后为同一判断反复取锁。原进程归属与libuv签名政策不变；它们的原生查询仍是另一个需隔离的入口，不能把本节当作所有原生调用已迁出Main。原reader在放锁后递增data-version、设置PTY_DATA_READY并唤醒Main，保证真实解析的模式转换还有后续data tick，不新增轮询、线程、无界队列或后台pane取屏。

真实模式恢复回归另发现固定源`alternate_on`按active tiled pane取值，命名pane／list-panes格式与target-aware鼠标flag不一致。该字段使用现有target_pane解析（含既有floating选择），仍用scoped非阻塞parser读取，不通过切换真实焦点来取值。保持Session／Run／writer身份及原输入／复制顺序，不更改键位或发送原始OSC到宿主。

[实际记录](../testing/results/2026-12-12-terminal-main-metadata-observation.md)保留分阶段RED／GREEN及没有通过的中间候选，不以helper单测替代整个Main。仅参考原ADR固定上游的异步观察／各pane公平原则，MIT边界内独立改写，不复制iTerm2源码。内部status求值／异步shell cache、其他Main命令producer、完整长期状态预算及Windows整包／真实交互／8小时闲置仍开放；普通无标签默认按§9门槛，不因本节局部通过提前推广。


### 6.22 默认窗格列表复用只读作业与完整回复预算

从`79884fb9`接续。带`-F`的列表已走固定池，裸`ListPanes`仍在Main递归读每个parser并生产未计费String。真实双pane／AUTH／v2在后台原parser持锁900ms时，默认列表使兄弟checkpoint等待约906ms。它与§6.21 housekeeping是不同入口，不把该RED归给网络或Windows。

实际raw AUTH的legacy owner白名单及CONTROL只读作业准入同时纳入`ListPanes`／`ListAllPanes`。复用原4 worker、每来源permit／deadline、Main FIFO／query、Session／pane版本／writer epoch／PID／dead复核及2MiB临时／64KiB字符串／8KiB结果；没有创建新队列、每命令线程、伪CONTROL来源或扩大32MiB池。后台订阅仍保留原2项帽及前台容量。未适配的内部无来源handler仍为旧合同，本节不假造owner或签收其余Main命令。

默认输出通过同一解释器的固定模板生成，保留原tiled／floating顺序、pane-base-index、真实window index、浮动内容坐标／层级、active marker及末尾换行；没有用户表达式或新增shell执行。默认全会话列表只取尺寸／身份，不因无关parser忙而虚构历史。历史变量沿既有target_pane读取live_parser，纠正列表／命名目标误读active pane；与原格式变量的live-history合同一致，不复制历史，不切真实焦点。任一需要的parser忙／poison、身份失效、预算或期限失败均整条typed拒绝，不返回已构建前缀或假0，原worker／额度持到真实退休和原writer消费。

CLI仅在默认语法下识别完整且精确的既有错误记录并失败退出；`-F`文本即使与错误相同仍是数据。`list-panes -a`复用已有listing_io的AUTH、完整EOF／UTF-8／2MiB缓冲、每server 3s和整个枚举4s绝对期限，保留500ms连接上限且服从剩余时间；不再500ms读错即空成功。只在明确connection-refused时沿原规则清registry，忙／半帧／超时不能清除活会话。多server枚举仍可先输出已完成server，随后失败会非0退出，不承诺跨server原子快照。

实际RED／GREEN、原生与受控peer区别、固定Rust失败对照及产物见[记录](../testing/results/2026-12-12-terminal-default-listing-fairness.md)。测试暂停仅在私有fixture的原parser.process之后、原Mutex内；Main marker只写固定ready字样，不记录命令／输出，不进正常runtime。参考原ADR固定tmux默认格式／后台公平原则独立实现，原MIT来源保留，不复制iTerm2代码。

本节不覆盖内部status／shell cache线程、剩余mouse native查询、mixed legacy多pane布局及长期option／env保留预算；Windows整包升级回退、真实交互、慢宿主及8小时原shell闲置仍须按§9执行。普通无标签默认不因本节局部通过提前切换，目标保持未完成。

### 6.23 内部 status helper 共享作业池、缓存与结果持有预算

从`71b55ea5`接续。`AsyncFormatGuard`只保证#()不在Main等待子进程，旧实现仍每过期命令启动一个线程，`Command::output()`无界收集stdout，原cache／完成channel也无项／字节预算。内部cache在原Mutex占锁500ms时读等待约506ms；3个公开60KB命令键留存180045B。真实private PTY／AUTH／Main的status/tab渲染同时启动3个700ms helper，是资源生产RED，与未证明的Windows用户现场卡顿分开。

内部刷新不伪造CONTROL／legacy来源，不另建线程池。原4项format worker接收内部只读Job；后台只在共享在途数小于2时准入，保留另2项前台容量，与§6.20订阅遵守同一gate。每AppState至多2项pending、全局后台最多2项；已有前台占位也参与该判定。没有每事件线程、代理队列或第二PTY。SyncSender容量2，原job permit及768KiB quote随Reply保持到Main实际消费／丢弃；子进程结束但回复未消费不得提前退款。Main每tick最多消费2项；完成空字符串也触发一次有界dirty，使先前忙拒绝的其他status命令有机会在后续渲染准入。

helper复用§6.19已有的私有PGID／Windows JobObject、null stdin/stderr、非阻塞stdout读取／回收，stdout与完成字符串各64KiB完整帽、入队起3s绝对期限。超限／超时／取消丢弃整个新值，保留上次值并按TTL再尝试；普通非0退出仍沿旧合同返回空字符串，不升格为Agent状态。只能停止该helper及其owned子树，不向pane／shell发送输入、控制事件或广播信号。不可中断spawn／native回收晚于期限时，原worker／permit／quote一直持到真实返回，不启动替身退款。Unix进程遭外部SIGKILL的清理不由该RAII保证，Windows JobObject及实体资源行为仍待原门槛验证。

每个AppState cache先取得512KiB lifetime quote，覆盖最多64项／table capacity128、key+value capacity总和128KiB、单项key/value各64KiB及单次Main投影／替换峰值。额度不足直接禁用，不在池外分配空owner。所有生产cache写入集中到同一pre-copy容量检查和try-lock；worker不触碰AppState map。过期且不在真实pending的其他键可回收，当前旧值保留供刷新；不允许64个旧键永久堵住新配置。Owner在map之后drop，仍活worker持原lifetime额度到真实退休。原长期option／env和完整status表达式／最终字符串的预算是另外的范围，不能拿cache quote代证。

每Job绑定原AppState owner、Session以及现有compact active window／pane weak version、writer epoch、PID和dead身份；Main定期撤权，落cache前再验。无pane的session-only求值只在原Session且仍无window时有效。同命令TTL共享cache保持原语义，它是装饰性命令缓存，不能推断Agent readiness／运行／阻塞。新的同步一次性结果会取消同key原pending ticket；迟到结果不能覆写新值／时间或重置其running状态。AppState drop撤销新执行，pending／取消不释放仍在运行的原作业额度。渲染仍只返回最后值或空值；不自动批准、答复或发送终端输入。

完整Rust的全局资源fixture必须计入server已初始化的永久worker额度，不能假定全局0。warm后填满余量并断言仍为32MiB再验证拒绝；原生未退休占用按baseline+实际payload核验，最终须退回baseline，不把永久栈当payload，也不重置池或放宽阈值。

一次性CONTROL／legacy格式继续在原前台worker求值并返回实际stdout；本节只约束它对共享cache的best-effort更新。其他无来源的内部同步#()入口、原生变量／自动命名／mouse console查询、mixed legacy布局和完整状态预算仍须继续，不把本节当所有Main阻塞已移除。

[实际记录](../testing/results/2026-12-12-terminal-background-format-budget.md)保留RED／GREEN、TTL／旧语义、真实双pane与正常artifact、失败和对应来源。固定MIT源／lock沿原ADR，独立适配，不复制iTerm2代码。普通默认和Windows完整包／真实交互／8小时闲置门槛保持，未推送发布。

### 6.24 内部 status / Tab 的完整求值与缓存投影计费

从`4aa5fe61`接续。§6.23只约束#() helper及cache；Main内部的`expand_status_formats`与`list_windows_json_with_tabs`仍能绕过格式求值Scope。公开`#{p1048576:#{l:x}}`在原status／Tab路径分别产生1048576／2097330B最大单次分配。它是本地确定的生产端预算缺口，不等于已复现Windows现场冻结。

两入口沿用原AsyncFormatGuard、原格式语义与§6.14的2MiB累计临时额度、64KiB单字符串、65536工作／32递归深度，预付后分配，不以最终值大小掩盖中间值。status多字段共享一次Scope，status-format和literal数组各最多64项；codepoint-widths／terminal-overrides先校验和计费，不能因某个装饰格式失败丢失合法字符宽度配置。装饰失败退为完整安全默认，literal元数据不能完整表达则拒绝画面。原字段／URI／输入／键位不改，不发送截断格式或执行两次helper。

`StatusFormats`持有原producer Lease至全部字段使用／释放完毕；不在返回多字段后提前退款。status-format JSON经有界格式文本及原JSON escape生产。Tab先收集并计费所有真实window id／name／flags／index，最多256窗口，再做装饰求值；任一装饰失败清掉整组派生标签／styles，保持合法身份。字面身份超限则失败，不能将错误名字或截断名字作为成功缓存。最后直接`frame_json::encode`进CaptureText，返回缓存自己持有真实容量quote；临时WinInfo退休后才退其Scope。

Main两处metadata rebuild不再用Tab错误`?`结束server；缓存失败带拒绝标记，由原完整画面resource-refusal路径处理，后续实际请求／dirty更新可重试。不会将缺少window身份的空字符串拼成成功JSON。已有完整记录边界、2MiB wire上限、v2 Session／Run校验和输入顺序不变；不把本项当行增量或所有长期AppState计费完成。

[本轮记录](../testing/results/2026-12-12-terminal-render-format-budget.md)保存原路径RED、六项定向GREEN、原异步语义、完整Rust逐名对照及真实后端结果。固定MIT源／lock不变，新增模块为独立适配。内部native变量仍可能在Main同步查进程／console，preview装饰、其他tree/bindings缓存／长期options/env、自动命名、mixed legacy捕获还需各自闭合；本节不能证明这些已解决。普通构建默认启用继续遵守§9；Windows整包升级回退、真实交互／慢宿主和8小时原shell闲置单列，不推送发布。

### 6.25 内部原生格式观察不占 Main 等待

从`0369fec2`接续。原`FORMAT_ASYNC`只改变pane_current_command的快照缓存策略，pane_current_path仍同步走前台进程／目录查询，冷cache、PEB、桥接路径／registry也不由该标记保证非阻塞。本地仅测试编译的Unix native边界注入400ms时，原真实status helper等待406403µs；这证明调用链，不冒称Windows原生API或用户现场同样耗时。

内部渲染的这两个变量改为`render_native`观察，不伪造CONTROL/Witness。现有`format_native::Snapshot`捕获原pane只读process observer、OSC／cwd_hint／原hint原子对象；捕获只做可计费copy／try-lock与已有observer的Arc clone。现有一次性前台`resolve(State)`保留，抽出相同原生策略`observe(deadline,live)`供真实内部owner使用，依旧原进程handle存活复核、bounded process scope、PEB／bridge／CWD顺序和Main的hint对象复核。AppState、parser锁、PTY writer或可kill的child job均不搬到worker。

作业仍在原四worker、总四在途gate；内部native与#()共用“总占用<2”后台准入，为前台保留两项，不加新线程／队列通道。还共用原per-pane native permit，避免同Run原生观察与前台原生操作盲目并发。Main从未等待其返回；首次无可靠值为空，之后最多返回该原pane的最后装饰观察，1s TTL触发刷新。可靠OSC command及dead/no-PID的既有cheap元数据优先即时返回，不被旧native cache覆盖。这不是readiness、任务运行／阻塞证据，不影响交互连接健康或注入用户输入。

每App先取得512KiB lifetime quote才建owner／cache／容量2的结果通道；cache最多64项，值capacity总128KiB、单值64KiB，满后只淘汰无真实pending的最老项。job768KiB拥有捕获及结果，worker原格式Scope2MiB包括native workspace1.5MiB，沿原65536 work／32深度及全局32MiB帽。Main读cache的遍历、淘汰计入现有work，不按每次变量查找重复全pane拓扑扫描；命中的当前pane stamp直接复核，完成／撤权时才按有界拓扑查找。每tick poll最多2项、drain最多2项，不每帧重扫64个pane。

每项绑定原AppState owner、Session、window id和pane weak version／writer epoch／cached PID／dead。换Run／删除／关闭后撤权，落cache和settle hint前再次按当前位置复核；window重排通过id找回，不把focus当身份。3s是从准入起的绝对期限；过期只撤销可发布权限，不能退款仍未返回的opaque调用、起替身或杀pane。真实worker及Reply持原slot／lease直到实际退休／Main消费；Owner drop先标闭，再由其独立Receiver清掉未消费Reply，worker持原Life到真实返回，避免owner与完成队列成环。失败保留旧装饰值，不发布部分结果、不做同步原生回退。

[实际记录](../testing/results/2026-12-12-terminal-render-native-observation.md)区分受控native边界、手动驱动的真实格式RPC／worker、本地无fault PTY及Windows交叉构建。原process-global mouse console查询、自动命名、完整preview／其他tree/bindings与长期options/env预算仍未由本节签收；普通默认、Windows整包升级回退、实体交互／慢宿主和8小时闲置保持原§9门槛，不推送发布。

本节真实PTY投递还复现了共用缓存失效缺口：状态栏23B值已匹配，Tab仍为0B。Main原来丢弃内部drain的changed，只置state_dirty，不能重建Tab metadata。native与#()的真实value change现均置meta_dirty；completed计数仍独立置state_dirty以保持原空结果和延迟命令准入语义。不能仅因worker计算成功就签收用户可见投递。

### 6.26 辅助 WindowDump 的装饰／输出预算与 parser 忙拒绝

从`b583412b`接续。普通Main的`WindowDump PreviewState`另有一份未进入格式Scope的装饰求值及`serde_json::to_string`，不受§6.24覆盖。提取同一原生产函数后，公开padding表达式使最大单次分配2097444B；原窗口捕获在目标parser被持有400ms时等407113µs。两项均有本地确定RED，不是Windows API或用户纯闲置故障的复现。

两种WindowDump最终JSON均改用原frame_json／CaptureText与SharedText，按原8MiB生成端／32MiB全局池先准入，复制成本和Arc header保持到原connection socket写出／放弃；不再移动一份未计费的大String。内部response类型换为明确Value／Empty／Resource，成功线格式不变；不存在／无效preview仍`{}`，实际额度失败用原固定resource-limit记录，不发送部分JSON或截断成功。它不提高v2的2MiB逻辑消息帽，也不赋予旧协议新能力。

preview装饰复用原2MiB累计临时／64KiB字符串／65536 work／32深度Scope；目标window查找计步，literal border-lines与indicators在首次复制／parse前付费。保留原user option→environment→hidden session/global→empty默认优先级；只新增只读borrow accessor。装饰失败整对回为显式空样式，literal几何／选项不可完整表达则拒绝；原window id／layout、floating focus和JSON schema保留。所有字段先退休，再退原producer Scope；最终SharedText的租约独立持有。

仅Main WindowDump捕获进入`preview_capture`作用域。该scope内原layout builder的两处parser获取用try_lock；busy／poison保持一次不可用证据，整份layout拒绝，不将原fallback空leaf发布为成功。内层或后续好读不能清掉本次失败；退出／panic恢复原TLS状态，锁释放后同一原pane可重试。其余旧layout API在scope外仍沿原行为；不为一个busy preview重连、停进程、合成输入或变更焦点。

本节**不签收原typed LayoutJson捕获的全部Vec／cell／title分配与CPU预算**，也不将别的legacy多pane捕获同步锁视为已消除。CPU大画面构建、tree/bindings及长期options/env仍要闭合。另已定位内部格式C修饰符的原search路径仍在Main编译Regex／构建行字符串并扫描格子；现有前台format_task_search的预算不能自动覆盖该内部入口，须复用有界策略并补独立回归。已核对Main鼠标归属调用的console query持portable-pty的process-global RwLock，该锁也保护其他native输入及ConPTY spawn；仅把调用移线程不足以证明跨pane原生输入公平。真实Windows API／console身份恢复／资源须按§9，不能用Unix stub或本节parser锁探针代证。

[实际记录](../testing/results/2026-12-12-terminal-preview-budget.md)保存原路径RED、正常语义、SharedText寿命及最终runtime的真实辅助协议／v2原身份回归。固定MIT源、lock及上游参考不变，不复制iTerm2代码；默认selector及Windows整包、真实交互／慢宿主、8小时原shell闲置门槛不变，不推送发布。

### 6.27 内部 C 格式搜索共用预算与观察调度

从`0ffc0229`接续。内部`format_context_local::search`与前台`format_task_search`曾是两份实现：32KiB公开模式在真实内部provider产生2097152B最大单次分配，原Scope仍报告成功。先将两者接回同一有界producer；pattern超过1024B在复制／Regex编译前拒绝，沿原Regex 64KiB compiled／DFA、32嵌套、1MiB临时工作区、100000格上界，再逐格计入既有65536 work和2MiB累计临时预算；不能用最终行号很小掩盖Regex／行字符串成本。空模式、literal转义、Unicode／case／regex、零基行号及无匹配空值保持，超预算／busy／过期不能作为合法无匹配成功。

内部AsyncFormatGuard的C修饰符应接入已有render观察owner、四worker及两个后台准入，共享native／#()压力，为真实前台保留两项；不增加线程池、队列、每pane常驻进程或伪CONTROL。普通同步provider和真实前台RPC使用同一有界producer，前台仍返回本次完整结果；内部首次未知为空，只有异步观察完整返回并经Main复核后进入装饰cache。此结果不是Agent readiness或任务阻塞状态。

沿已有512KiB owner、64项、128KiB值capacity、容量2的完成通道、768KiB job／3s绝对期限、每tick最多2项poll/drain；不因增加搜索提高原上限。模式最多1024B，完整模式及regex／case flag进入cache key，不能只用哈希。除原Session／window／pane writer epoch／PID／dead／data_version对象身份，搜索还绑定实际parser对象、行列、scrollback位置及输出代数；换Run、删除、换parser／resize或新输出后旧结果不能落cache，也不能显示旧画面的匹配行。Main准入只try-lock采样滚动位置，完成再try-lock核对实际视口；poll仅做cheap身份检查，不把worker持锁误判为删除或在Main等锁。worker编译Regex后才获取parser，锁内验证观察视口；宽字符占位格跳过文本拼接但仍计格工作量，不能将相邻宽字符拆成带空格的搜索串。只读parser Arc进worker，不搬AppState、writer、宿主句柄或终端正文；只保留有界模式和行号，不落盘／记录内容。

同一表述的真实调用按原规则去重；过期只撤销发布，不退款尚未返回的worker或起替身。cache、ticket、完成Reply及writer引用的真实寿命继续持原slot／Lease，owner关闭不形成结果通道环。真实value变化沿已有changed→meta_dirty重建status／Tab；不得只因求值成功就宣称用户画面已更新。

本节代码／测试及构建结果见[实际记录](../testing/results/2026-12-12-terminal-render-search.md)继续补齐。原typed layout、其他Main原生／tree和长期options/env预算不由本节签收；Windows整包升级回退、真实交互／慢宿主和8小时原shell闲置仍遵守§9。普通默认selector不在缺少门禁时提前启用，不推送发布。

§6.27真实投递补充：只接通非空value change不够。初版真实PTY中匹配消失后status0B、Tab仍1B；原cache清空没有changed，后续空结果又与空cache相等。原owner现锁存失效／淘汰非空值的一次dirty，drain无新Reply也返回changed，Main因此置state_dirty及meta_dirty，重复空读不重复通知。它属于同一有界owner，不增队列或扫描预算；实际RED／GREEN分别保留，不将之前只检查0→1的绿色用例扩大为已验清除。

### 6.28 WindowDump typed graph 的生产端预算与所有权

从`4ebb2ad1`接续。§6.26的输出租约没有覆盖原typed LayoutJson构建：9MiB公开标题被原生产入口直接克隆，最大单次分配9437184B，且没有预算失败。将原preview_capture作用域接入既有snapshot_memory::Budget及32MiB全局池，图仍为8MiB上界，不用最终JSON大小倒推已发生的字段／Vec复制。原builder的Vec创建／增长、路径、split sizes、cell／run文字、颜色、标题、OSC 8目标与复制字段逐项在生成前计费；固定颜色formatter的最大32B结果及每格临时underline颜色由预付信封覆盖。池只剩16KiB仍克隆32783B URI的独立RED已补计费，不以字符串可见等同于预算完备。

preview_capture返回私有Owned<T>，字段先于原Budget退休；encode出口只返回已单独计费的SharedText。完整图／临时容量持有至序列化闭包完成，而不是离开capture就退款。嵌套capture共享同一Rc owner及累计限额，内层失败不能被外层清除，逃逸的内层Owned不得随外层drop提前退费；scope结束／panic恢复原TLS。该Rc不越过Main／socket边界，不克隆AppState、PTY或完整终端历史，不增加线程／队列。原成功JSON、layout/copy/selection、焦点、Run、URI及输入路由不改，额度失败走既有完整resource-limit，忙parser仍按原合同整份不可用。

新增有限结构／工作保护：总100000格沿既有MAX_RUNS，512节点、32深度、256窗口；单字符串64KiB。初版465536工作单位误拒合法500×200组合字符画面，原VT每格最多32B的固定源码边界核对后用4MiB累计工作单位覆盖正常100000格及元数据；该计数限制与8MiB live图、8MiB生成输出、32MiB全局池和2MiB线上完整记录上限分别存在，没有调高这些既定帽。超预算整图拒绝，不截断标题／链接、拼部分JSON或重连／重发输入。其他无preview作用域的旧layout API保留旧行为，不能借此宣称所有legacy Main捕获已异步化或预算完备。

[实际记录](../testing/results/2026-12-12-terminal-typed-layout.md)区分原路径RED、受控池／实际VT格式、debug与release、真实协议及Windows交叉构建。同步typed构建与Main批次下的实际公平性还须实测，内存有界不代表时间已隔离。其余tree/bindings、长期options/env及native全局console路径、Windows整包升级回退／实体交互／8小时闲置仍按§9；默认selector不提前启用，不推送发布。

§6.28实测补充：500×200双pane共99800格，3个辅助query worker×8份完整WindowDump与20次原绑定输入／独立控制并行，三轮最大输入11.291–20.535ms、控制33.178–59.679ms；原Scope／shell命令计数保持。4个query全占时第5条在421µs精确拒绝资源，不能当作Main冻结，也不扩大既有4项准入。该压力通过250ms局部门禁，但同步typed工作／Main批次仍无严格时间隔离证明，不据此签收全部Main路径。23个真实PTY top-level三遍150含subtest通过，兼容9、显式profile78通过；其余预算与Windows门槛保留。

### 6.29 旧 dump-layout 的非阻塞冻结同步与完整结果所有权

从`c1027b86`接续。原Main DumpLayout经原typed producer等待parser，受控400ms持锁实测405905µs且成功；单独的WindowDump修复不能覆盖它。该命令沿既有preview／typed budget及frame_json产生SharedText，不再先造未计费String，原Sender／writer保持租约直到真实退休。Main将busy／resource／invalid变为完整、明确的ERROR行，不用`?`结束整个服务，也不发布空对象成功。旧自动fast-layout／dump-state不由此签收。

原freeze同步在该作用域内改为两阶段：256窗口／512节点／32深度、同一32MiB池的有限临时Budget，先借原parser引用、对相同地址去重try-lock并取得全部容量，再按原遍历顺序同步freeze／parked scrollback与offset authority。获取失败前不改冻结、offset或已发布端点；成功不克隆parser／历史，不切焦点或输入。至多512²指针比较；无新增worker、线程、轮询或无界队列。作用域外旧native API仍按原规则，不能推导所有Main同步路径已收尾。

已发布copy端点在完整JSON编码成功后提交；9MiB标题编码拒绝却先更新端点的独立RED已覆盖。拒绝保持上次paint endpoint，而copy模式真实冻结／offset同步与“已绘制”分开；不能把采样或冻结成功当成显示成功。parser busy不伪装无copy／空白成功，不自动重放用户输入。

persistent native popup经新owned请求送Main，只有唯一SharedText可移动原String，无整屏clone；共享或静态owner明确拒绝。该显式交接转入原native语义状态，不把native popup长期存储冒称为传输池仍持有／已完整计费。普通旧ShowTextPopup复用相同native几何：不按行分配Vec，长行／多行用饱和代替u16 wrap；常规尺寸行为对照保持。其他native overlay／长期options/env仍需独立预算。无键位、终端焦点、Session/Run或v2 checkpoint/ACK合同变化。

[实际证据](../testing/results/2026-12-12-terminal-legacy-layout.md)区分原路径RED、错误对照夹具、零测试／未完成构建驱动错误、生命周期GREEN、真实无fault PTY及Windows交叉构建。固定MIT源／lock沿原ADR独立适配，不复制iTerm2代码。普通默认、Windows完整包升级回退、实际交互／慢宿主和8小时原shell闲置仍按§9，不推送发布。

§6.29补验：最终受控400ms parser锁时23µs整条拒绝。真实无fault两pane、后台stdout已在rows_v2确认后，普通／race各三轮共120次原输入、120次控制、100份完整布局／20次busy；原Scope及原shell计数保持，无重送。普通max输入0.402–0.419ms／布局0.906–1.037ms／控制11.039–11.290ms，race分别2.502–6.318／1.761–13.881／19.000–26.147ms；每轮20样本，不冒称分位数或Windows显示。Rust4973通过／95原失败／1忽略，逐名无新增；兼容9、显式profile78通过。详细源版本、初版与最终Go夹具、原五轮资源及剩余门槛见本节记录，未据此启用普通默认。

### 6.30 旧自动 fast view 的有界观察、等待 FIFO 与 CONTROL 完整错误

从`31cbc889`接续。§6.29没有覆盖旧`dump-state`及自动push的fast-layout；原入口在400ms parser锁下分别等待409651／408220／408723µs（当前／后台／copy），并把成功的读当作可以继续Main。现将原fast producer纳入独立累计Budget／preview观察，parser只try-lock，失败不发布空leaf。256窗口／512节点／32深度／100000格、4MiB工作单位、有限Vec及shape检查沿同一32MiB池，输出仍单独持CaptureText租约，2MiB线上完整记录帽不改。正常／compact及copy的成功字节与原unscoped producer对照，不引入新JSON schema。

临时busy只延后**纯画面请求**：保留原Sender／reply cell、CONTROL generation／Guard、format-value Keep及首次准入Instant；3s绝对期限不随重试延长。至多原4 View＋4 query客户端，每客户端不超过既有64 pending，静态有限ring及描述符先由Main根租约／原请求计费，不增加线程／无界通道。每Main turn只恢复一项，客户端round-robin；同客户端head处于Main或重试期间，followers不能越过，即使parser已释放也先入原FIFO。RAII flight在原owner退休后解锁该客户端，不在registry锁内析构owner或格式化诊断。注册客户端丢失、Session／window／pane weak版本、writer epoch／PID／dead变化撤销原请求；旧协议没有ASD逻辑Session／Run字段，不冒称它具备v2完整身份。

push繁忙保留dirty，10ms最早再试，不以0ms轮询空转；自动copy refresh繁忙同样保留待刷信号，不能先发旧snapshot再清掉dirty。native snapshot刷新先取得原copy与live parser的全部try-lock（同Arc去重）才替换；失败不推进copy authority／refresh version。原native核心snapshot长期历史容量仍是未闭合项，本节不能将它当已计费传输历史。完整legacy envelope成功生成后才提交其raw copy endpoint，compact自有鼠标契约不改，不把生成成功当宿主实际绘制。

CONTROL `dump-state`结果先取得真实body＋descriptor quote再复制String，租约转给原parse source直到write／batch退休，不因结果很短掩盖生产分配；没有source／额度不足整条拒绝。原`if let Ok`等待会把timeout／EOF吞成空成功，改为完整ERR sentinel，分别报告wait expired／producer ended／resource。底层reply cell沿原预留终态保存首因；Main启动预热已知静态错误，平台首次Mutex／Condvar同步描述符在准入前付费并初始化，避免池耗尽后错误路径又发生隐性分配。此探针只证明已测Rust平台同步对象，不是Windows OS全部同步成本证明。

请求稳定排序递归看穿Targeted wrapper，capture保持在终端input之后；每批结束恢复临时target focus，覆盖early-continue，不让辅助目标泄漏到服务器自己的工作。没有重放键、粘贴、控制动作或重复resize；不改变应用键位。

[本轮实际记录](../testing/results/2026-12-12-terminal-fast-view.md)保存原入口RED、CONTROL正文配额RED、timeout／EOF和FIFO回归、夹具错误、完整Rust逐名对照、真实PTY及资源结果。固定MIT上游／lock和参考原则沿原ADR，独立适配，不复制iTerm2源码。其他tree／bindings、长期options/env/native overlay／snapshot和原生console路径尚须继续闭合；适用门禁未完整通过前普通默认仍false。Windows完整包升级回退、实体shell／Agent／输入与宿主、8小时普通shell闲置单列，不以交叉构建代验，不推送发布。

§6.30实证补充：同400ms锁18／20／33µs整条拒绝；最终普通／race混合流共120次输入／state／控制均保持原Scope，实际defer／restore非零且未重放；普通max输入398–441µs／state17484–31814µs／控制11921–13585µs。完整Rust4991pass／95同名原fail／1ignore，原25项PTY三遍156含subtest、兼容9／profile78、五轮资源23／host11均通过。详细慢客户端、RSS、构建与失败夹具保留原始证据；tree／bindings等metadata前置生产仍有本地缺口，本节不等于完整传输验收或Windows纯闲置根因修复。

### 6.31 tree／bindings 与键名元数据的完整生产预算

从`008cecc4`接续。普通dump-state／push的前置metadata rebuild与独立ListTree仍绕过fast-layout本体预算。原tree在9MiB公开标题下最大单次分配18874492B且成功；仅剩16KiB池时，131072B标题／binding命令仍分别产生262268／262226B分配。最终结果小或已有输出quote不能证明前置字段克隆、command join／key formatter已付费。

Tree改为只借原AppState，在现有frame_json／CaptureText中直接序列化原schema；不构造WinTree／PaneInfo Vec及标题、名称的String副本。先验证256窗口／512节点／32深度，再以4MiB累计文本／节点工作上界预检；64KiB临时栈／serde scratch沿原snapshot Budget及32MiB全局池。保留原窗口顺序、display index／active、pane id和浮动标题override／fallback；没有将浮动容器id当pane id。输出仍独立持真实容量直到cache／reply／writer退休，8MiB生产上界与2MiB视图线上完整记录帽均不提高。

bindings先检查256 table、4096 binding／单chain元素和4MiB累计工作。原format_action／format_key_binding继续决定全部Action与键名、修饰顺序、引号及chain分隔符；首次调用formatter前为原输出／重分配及key scratch付费，每项临时String持原Budget到序列化结束。表名只借用，note继续不输出。直接序列化原t/k/c/r schema，不克隆整组图；任一失败退掉部分数组，返回failed的空CaptureText，由完整resource-refusal合同处理，不能用成功的[]隐藏缺失。标准JSON可将原\u0008／\u000c写成等义\b／\f，解码值与原helper逐项对照；不把这种合法转义差异当命令内容变化。

Main tree／bindings／status-style／prefix缓存均保留真实有界容量，任一失败阻止完整帧成功并允许后续按既有dirty／failed条件重建。ListTree辅助／chooser用拥有SharedText的明确结果，资源、timeout、producer ended分别完整报错，不以?结束Main或吞成空成功。persistent native popup保留list-tree／choose-tree标题，只移动唯一String到原native语义状态，不克隆；其后的原native长期状态仍须按独立边界审查。该纯capture进入原稳定排序的input之后，保留peer顺序和原target／CONTROL解包。

完整缓存可用性还必须约束NC。原策略在metadata生成失败而dirty已清、旧完整frame／版本仍在时可能回答NC，阻止后续failed条件重建；实际生产链接的策略RED已复现。现在使用具名Cache借用view，windows／tree／bindings／prefix／prefix2必须已初始化且未失败，literal style允许合法空值但不能failed。刷新、绘制和NC使用同一判定，NC将无效缓存视为metadata dirty；不解析／重扫缓存正文或新增轮询。恢复后生成完整frame，再回到正常NC。该条件测试不是Windows现场根因结论。

独立真实协议RED：合法prefix为引号时，原Main直接把format_key_binding结果拼进带引号模板，完整JSON在9530/16009字节处报语法错误；只换C-b的同条件probe通过。prefix／prefix2改为原native formatter之后各自生产完整JSON字符串，最终envelope不再额外包原始引号；None仍是空字符串。每次先付512B有限formatter scratch，缓存输出单独持有CaptureText。没有替换键位、建立新按键别名或从VT重造Win32事件；它修的是控制元数据编码，不能当Windows物理键盘／Ctrl+V已现场验收。

[实际记录](../testing/results/2026-12-12-terminal-tree-bindings.md)保存三个原入口RED、quoted-prefix真实Main RED／普通prefix对照、17新增＋56相邻定向以及后续最终构建与完整对照。固定MIT源／lock及上游参考沿原ADR，独立适配，不复制iTerm2源码。原AppState options/env、native overlay／snapshot及console路径的剩余预算／公平性仍需逐项闭合；本节未将借用的原生长期源状态虚报为传输池覆盖。普通默认仍按§9，不以Unix／交叉构建替代Windows整包升级回退、实体交互或8小时普通shell闲置；不推送发布。

§6.31实证补充：最终Rust5008pass／95同名原fail／1ignore，无新增；真实26项PTY三遍159含subtest、兼容9／profile78、五轮原资源23／host11通过。普通及race新增探针共120次原输入／state／tree／控制，原Scope及shell计数保持；普通max输入411–575µs／state＋tree17068–18644µs／控制12867–17084µs。完整Go普通／race各2940pass／240环境skip及其余门禁通过。首轮Go失败来自旧fixture将完成顺序等同连接身份，测试现保留每条协议顺序并按call id归属，反序与两构造路径race300次通过；未更改产品握手或放宽断言。全部限制与Windows待验仍按主记录，不切默认、不推送发布。

### 6.32 Native popup／floating overlay 的非阻塞生成与文本生存期

从`c9b4839c`接续。§6.29唯一String交接曾显式释放transport owner后转入native语义状态；这不能算长期容量已计费。实际131072B公开文本在原Mode仍持有时pool增量为0的RED已复现。现在唯一String及全部原lease一起移动，另预付标题／owner；Mode移动、替换、关闭及失败都按实际文本生存期退休。旧plain popup按实际capacity准入，超过既有8MiB或池不足时保留原Mode并明确状态；不克隆正文或提高32MiB总帽。原命令历史最多100条，在有界CaptureText内直接格式化，失败不先克隆大command／收集Vec。原run-shell结果每Main轮最多取两份，FIFO尾保留；**原worker `.output()`和结果channel尚未因此有界**，不将消费量子冒称完整生产背压。

实际Main `serialize_overlay_json`在400ms popup parser持锁时等待407877µs，且成功；普通fast-layout的修复并未覆盖此处。将popup及active-window floating overlay一同纳入原preview观察，parser只try-lock。原两个Main入口（请求／push）都处理整个结果：busy沿§6.30有限延期，保留首次期限、reply／CONTROL／format owner、原target与dirty，不发布空白成功、不跨目标恢复或重送输入；资源／损坏则完整失败，不以?结束服务。floating JSON字段的envelope位置随统一观察移动，字段值／数组顺序、selection、title及cursor语义不变。

生成前借用预检：合计4MiB文本工作、4096 menu／customize items、512 floating panes、100000 popup＋float格，单PTY overlay不超过500×200；静态popup行数必须可由原u16 offset完整寻址，超限整份拒绝而非截断或wrap。64KiB有限临时workspace与输出／row snapshot各有自己的原全局pool owner，不以最终短JSON倒推前置工作已受限；失效的status不耗活动工作预算，sticky0保持原语义。失败后的行循环停止。原VT／PTY canonical状态与popup创建／console等调用仍不由该观察声称已全部异步化。

独立菜单RED：原serializer将合法双引号key直接插入JSON字符串而不转义；改用同一字符UTF-8的通用JSON转义，覆盖引号、反斜线、控制字符与Unicode，没有更换快捷键或增加特判映射。旧非PTY process fallback在实际input dispatcher只追加一次退出状态并清原process slot；替换文本先全额付费、旧文本先于旧lease释放，Esc/q关闭仍不作用于原shell。

[实际记录](../testing/results/2026-12-12-terminal-popup-storage.md)保留RED、受控锁／容量与命令生命周期回归、真实Main／PTY及最终固定runtime验证。固定MIT上游／lock与独立适配原则沿原ADR。普通默认仍按§9；长期options/env、原生创建／console、原run-shell生产端及Windows完整包升级回退、实体交互、8小时普通shell闲置未由本节签收。不推送发布。

§6.32探针边界补充：native popup模态期间原v2输入应明确mode-refused，不能绕过送底下shell。私有rapid-command fixture的默认line editor计数在新旧backend及无ASD、同120×32直接PTY均出现差额，raw reader的20×123B＋13B却逐字节／SHA256一致；written不升级为shell接受。最终生命周期计数用明确关闭line editor的私有shell，另单列默认编辑器burst与raw忠实度记录，不加产品sleep／重放或修改用户配置，不借此签收Windows键盘、Agent或全部交互。

### 6.33 捕获型 run-shell 的有界生产、原来源与实际退休

从 `67c96664` 接续，闭合§6.32明确保留的非`-b`捕获生产端。Main、旧PERSISTENT和one-shot共用原四个format worker；全局一个捕获作业，从准入、实际子进程、Main完成槽到socket response实际退休均持同一class／background slot。只使用两个后台位置之一，另一个后台位置和两个前台位置保留；没有每命令线程或无界完成channel。原`-b`不捕获路径及长期options/env、原生创建／console不由此签收。

每次先在32MiB共同池以20MiB ceiling原子预付6MiB工作区、64KiB描述符和16KiB App owner；其他工作保留12MiB headroom。command长度≤65536B／capacity≤131072B，session/socket目标合计≤65536B且首次克隆前检查。stdout/stderr共≤256KiB，worker轮流非阻塞读两条私有pipe；超额继续排空，整份错误、不截断成功、不杀进程或重放。保留stdout后stderr／必要换行、lossy UTF-8及非零退出仍返回输出的原语义。

原准入起3s（取原parse owner更早期限）只限制**启动**。唯一spawn前向Main重新核对原Session、window id与pane weak version／writer epoch／PID／dead；PERSISTENT接真实连接关闭监视器，CONTROL关闭单列，不能把输入排空合同扩大为新shell副作用授权。完成后Main再次核对，旧目标／关闭来源不安装popup或转投新Session。已启动不透明调用继续排空到实际结束，不能提前退款或起替身；one-shot response保持slot／租约到writer退休。固定两项完成槽、每轮最多两份；PERSISTENT链有原容量和单回复完成owner，失败不放行链。

native popup在替换Mode前拒绝超过u16行地址范围的文字，捕获器仍独立防御直接注入的异常旧状态。上游三个只依赖旧私有channel／状态fixture的文件在**恢复测试树**用单独适配patch观察真实完成，原stdout／stderr／alias／running断言保留；不放宽生产target检查。两个既有超长popup夹具分别核对构造拒绝与异常状态捕获拒绝。[实际记录](../testing/results/2026-12-12-terminal-run-shell.md)保留全部RED、环境拒绝、初轮102失败、适配及最终逐名对照。

本轮仅将显式`transportv2runtime`的psmux.exe pin推进到`6cabe8e3d36b08064b1bb533c220e83d6be26445bbd47288f78eab7e7aae6ef6`（10891776B）；普通默认仍关闭，ConPTY／OpenConsole摘要不变。固定runtime为无fault独立候选，不把Windows交叉构建当Windows执行，不将散件任意拼为已接受便携包。§9的Windows整包升级回退、实体Terminal／Agent、慢宿主与8小时普通shell闲置门槛保持，不推送发布。

§6.33 Windows首轮：用户要求开始测试后，固定候选在Windows10 19045／私有PS7.7完成10s原shell普通OpenTerminal、原身份／resize恢复，1pass零skip。共同五项原生合同4pass，CLI场景因测试helper丢失显式bundle路由失败；最小修正仅保留CLI原TerminalBundle，不改产品或PATH，原场景保留RED。[实际Windows记录](../testing/results/2026-12-12-windows-terminal-v2.md)区分复验及8h状态，不提前关闭§9整包／实体／慢宿主／8h门槛。

§6.33 Windows续验：测试helper修正`3653de99`后相同五项＋六个拒绝子测试全部pass、零skip；产品／runtime原字节不变。一次性8h任务于北京时间2026-12-13 00:00:24开始，原shell回执、控制器／test／backend身份及实际加载的固定ConPTY摘要已观察；状态running，不能把267009或短时通过算8h成功。最终结果／正常清理及其余§9门槛仍待核对，见上述Windows记录。

### 6.34 原宿主输出观察器保留完整终端文件（2026-12-13）

用户实际反馈和前轮截图确认侧栏／正文重叠、折叠残留和分隔线漂移。本轮[实际诊断](../testing/results/2026-12-13-ui-terminal-file-contract.md)在真实 Windows Console／ConPTY 以独立最终单元格 RED→GREEN 定位：只转发 Fd 的原宿主输出观察器不满足固定框架的 term.File，导致输出模式保持 0x7，跳过框架初始化而非几何数据错误。最小适配仅对原文件转发完整 Read/Write/Close/Fd；Write 仍经过同一可靠副作用 fence，失败／短写／关闭不重放，非文件 writer 不增加终端能力。框架、tokens、协议和 runtime 指纹均不变。

四阶段原生回归修复后为 0xF、最终单元格完全一致，退出恢复原模式。实际工作台／用户入口的后续验证另记；不回填之前失败的桌面或将未解释的宿主配置／退出证据升级为通过。

§6.34 实机续验：clean `3db697da` 在实际三个 PowerShell 的鼠标折叠／展开、正文输出、清屏、resize 与重开后完成17个布局检查；原 v2 demo 入口已原子更新，两个后台终端身份保持。第一次 manager 退出0，第二次退出1原因未明，整条桌面流仍 failed；一次无窗口私有测试宿主强制结束单列，不提升整体接受。详见同一实际报告及新证据目录。

## 2026-12-14：退出时保留框架输出所有权

Alpha 7 发布资源门禁 278fc699 的一会话有限输出后，管理 q 实际退出 1；空工作区两次退出 0。原程序在 Update 内调用 Model.Close，同时关闭宿主物理输出边界，违反已有“Program.Run 返回后 Close”合同；独立 Go RED 在 q 返回 QuitMsg 后写最后恢复字节，得到 ErrOutput。内部退出改用 prepareQuit，仅撤销模型工作、终端视图与输入；外部 Model.Close 在 Program.Run 返回后完成物理输出关闭和未决 copy receipt 退休，异常退出也沿同一路径。普通 q、排空后 q、传统管理页及更新交接均使用同一顺序，不吞框架错误、不将 failed effect 改成成功。

本地回归与原生整套复验分别记录在[本轮发布报告](../testing/results/2026-12-14-alpha7-release.md)；原失败不改写，较早桌面未知 exit 1 不据此追认为通过。资源助手对今后非零退出追加所属 driver pane 最后 200 行诊断，原非零门槛及完整资源负载不变。
