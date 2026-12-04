# 终端传输方案完整性复核

当前完整方案及57e65f1基线见[2026-12-05定案记录](2026-12-05-terminal-transport-solution-contract.md)；下文保留历次复核的当时证据。

## 当前定案快照（基线1a58c3b）

本轮按用户要求确认完整方案，沿用[ADR-0097第2.6节](../../adr/0097-bounded-terminal-transport-and-independent-health.md#26-交付裁决与当前实现差额)，不创建平行ADR。新增交付差额表，区分已提交的程序事件收发、控制／期限候选与尚未接通的完整输入、用户复制／host、整体预算／公平性、delta及Windows。正常入口仍关闭，未操作用户环境、不推送／发布。后续各节保留不同历史基线下的复核，不将其中的待实现表述误作当前源码清单。

裁决：完整checkpoint-only产品必须具有真实输入和可靠事件等基础合同；只读API不构成产品交付。先做A、B，再验证独立delta及D整包，生产默认切换要求D通过；delta不推广时可保留已经完整验收的基础。能力公布、兼容回退和输入结果必须依实际路径，不能用enqueue／pong／received替native写入或host完成。

本次使用Context7先resolve xterm.js，再查询`/websites/xtermjs`。官方[flowcontrol](https://xtermjs.org/docs/guides/flowcontrol/)与[hooks执行阶段](https://xtermjs.org/docs/guides/hooks/)区分入队、解析消费和呈现；固定[tmux control.c](https://raw.githubusercontent.com/tmux/tmux/0b355ae8114511e1ff6359272b164f1cdf718e80/control.c)及[WezTerm sessionhandler](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-mux-server-impl/src/sessionhandler.rs)入口可读取。借鉴每client有序状态、消费反馈与有限工作，不复制实现或套用其具体预算。iTerm2仍沿ADR第11节已归档固定来源，本轮未重新执行或追加其源码核验声明。

本轮实际检查：五份文档的1,118个相对链接目标均存在；`git diff --check`、`python3 -B tools/ci/check_source_limits.py`和`python3 -B tools/test_catalog.py check --generated`通过。目录仍339条（217 ready／122 needs_decision）；产品与Windows执行测试0条，不把此前事件或构建测试计为本轮重跑。

## 本次定案：可靠消费与饱和时的控制进展（基线7cbfe0e）

用户要求依据ADR和业界实践形成完备方案。本次沿用ADR-0097，补第6.1节，不创建竞争协议；现有14份未提交事件／Rust／Go测试候选原样保留，不修改、构建或将其作为通过证据。当前代码候选仍不等于完整base交付，Windows纯闲置根因继续开放。

本次收紧的缺口是：只有“队列有上限”和“有health保留槽”还不能保证事件消费／view ACK可前进。目标控制owner明确为60个普通＋4个进展保留，仍守64项／256KiB；累计回执只确认连续前缀，received不退消费额度，原Write退出前不释放在途owner。内部优先调度必须与线上request ID顺序相容，用户有序操作不重排。新增饱和、乱序消费、早回执／慢Write、突发来源及快慢双client验收；没有将其标为已实现或已执行。

总体决策不变：唯一VT权威；首屏前协商与真实身份绑定；输入／可靠事件／可替换视图分离；checkpoint后独立协商行delta；消费反压与固定调度；无屏幕静默期限、独立监督与首因；LINK与观察／呈现状态分开；只读保留原身份，不重放输入。完整运行时兼容与Windows 8小时门禁通过前不切默认入口。

一手依据：本次按Context7先resolve再查询`/xtermjs/xterm.js`，结果为master索引，未升级固定来源。[官方flowcontrol](https://xtermjs.org/docs/guides/flowcontrol/)区分write入队与处理回调，并说明高低水位；本项目借鉴消费进展，不照搬暂停共享PTY或丢字节策略。固定[tmux control.c](https://raw.githubusercontent.com/tmux/tmux/0b355ae8114511e1ff6359272b164f1cdf718e80/control.c)确认每client／pane队列和输出顺序；固定[WezTerm sessionhandler](https://raw.githubusercontent.com/wezterm/wezterm/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-mux-server-impl/src/sessionhandler.rs)确认按pane追踪变化和dirty lines。这些是源码／文档证据，不是本项目Windows运行证据，也不意味着上游采用本项目的60＋4分区。iTerm2沿ADR第11节此前固定来源，本次不追加重新核验声明。不迁入上游代码或改变许可证。

本轮只执行文档／仓库静态检查，产品及Windows执行0条，不连接Windows、不触及用户会话／安装、不推送或发布。检查结果见本节后续记录；本轮设计不增加现有候选的实现／验收完成度。

实际检查：四份改动文档975个相对链接目标存在；`git diff --check`、`python3 -B tools/ci/check_source_limits.py`及`python3 -B tools/test_catalog.py check --generated`通过。目录保持339条设计用例（217 ready／122 needs_decision），产品／Windows执行0条；修改前后14份原有候选文件的源码SHA256逐一相同，仅核对保留状态，不对终端数据取摘要。

2026-12-04，基线 `5a4d1a4`。用户要求依据ADR及业界实践确定完整方案；本轮只完善[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)，保留已有产品、updater及删除修复，不连接Windows、不操作用户安装／会话、不推送／发布。

## 复核结论

延续后端唯一VT/history权威、单认证连接三类有界逻辑通道、checkpoint后行delta、ACK／消费credit、分阶段期限与独立健康证据。新增第2.1节把timeout、超限、冻结、状态跳变和事件丢失逐项对应到可观察阶段；第6节明确首个终止原因锁存，不得被后续好画面覆盖，有限写出后仅关闭失败连接。

实施顺序固定为正确性／预算→实际v2基础→行delta→完整runtime验收。基础能力必须整体通过才公布，codec互通不替代实际端点；checkpoint-only是已验收后可保留的路径，协议损坏不能用静默降级掩盖。原生copy状态仍属于pane，并不因连接同步独立就变为每client独立。

## 来源及证据范围

本轮重新读取[xterm.js官方flowcontrol](https://xtermjs.org/docs/guides/flowcontrol/)：生产快于消费可导致迟缓，消费回调及高低水位用于传播反压；这里借鉴消费预算，不采用丢弃PTY字节的保护策略。重新打开[固定WezTerm sessionhandler](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-mux-server-impl/src/sessionhandler.rs)；详细源码判断沿[既有固定源码审查](2026-12-03-copy-frame-forwarding-review.md)，本轮未新增运行结论。

本轮web读取固定tmux control.c失败，未计为重新核验成功；tmux与iTerm2机制仍以ADR第11节及前轮归档SHA源码为依据。没有迁入任何上游代码，不改变依赖和许可证。

## 验证与未完成

本轮为文档走查，检查相对链接、补充段落及派生目录一致性；不重跑全量产品测试，不将历史测试计为本轮通过。性能和Windows目标沿ADR第9节，实际完成状态沿[实施矩阵](2026-12-03-terminal-transport-implementation.md)。

实际检查：`git diff --check`通过；两份方案文档的21个相对链接均存在；`check_source_limits.py`通过；`test_catalog.py check --generated`通过（339条设计用例，执行产品测试0条）。

完整v2端点／事件／credit、行delta和Windows完整包／实体交互／8小时资源验收仍未完成。Windows普通默认shell纯闲置故障没有现场根因闭环，本轮未宣称修复。

## 当前源码后的设计冻结复核

以干净的 `d33766f` 再核对实际实施矩阵与协议合同。ADR新增第2.2节，将安全性、活性、容量、兼容性、诊断五项并列为交付条件；明确控制pong、native写入、画面应用与TUI写出不可互相代证。线上2MiB与typed保留8MiB分开验收，当前JSON粗报价的密集模型误拒风险须在阶段B校准，不抬限或把粗报价冒充真实容量。

再次打开xterm.js官方flowcontrol及ADR固定WezTerm sessionhandler成功；固定tmux control.c的web读取仍失败，沿既有归档证据，不追加上游运行结论。没有新建协议分支或复制上游代码。本次仅完善设计文档；不运行产品测试、不连接Windows、不推送／发布，已有产品与updater／删除提交保持。

本次文档检查：四份改动文档的881个相对链接均存在，source limits与catalog `check --generated`通过（339设计用例，产品测试执行0条）；`git diff --check`通过。历史产品／原生结果不计为本次执行。

## 端到端方案收口：故障域与权限

基线 `762b7ab`；工作区已有未提交的Rust producer／capture／writer候选，本次保留，不将它们计为已交付。用户再次要求依据ADR与业界实践确定完整方案，本次沿用ADR-0097，不增加平行协议或修改产品行为。

新增ADR第2.4节：从原进程／VT、native输入、view、控制／事件、ASD呈现／宿主五个故障域建立完成证据，固定认证→binding→完整基线→当前目标及额度的交互准入。删除／关闭／硬失败后的权限不可被迟到消息恢复；pong、输入写入、view应用与宿主显示不得互相代证。

特别保留唯一native输入执行器的限制：调用方3s超时不证明不可取消的底层调用结束。未证实取消／完成前仍占未完成额度，不重试、不另起writer；若它阻塞其他pane，阶段B隔离门禁失败，不能靠心跳线程继续应答宣称健康。是否需要有界执行隔离，必须由实际后端阻塞证据决定，不能在设计中许诺目前无法证明的隔离。

本轮重新打开xterm.js官方flowcontrol及固定WezTerm源码成功；固定tmux control.c的web读取失败，仍只沿既有归档源码证据。xterm.js的消费回执／水位启发本方案消费credit；本项目不照搬其PTY暂停范围，因为后端同时承载其他client，慢View只能限制本身生成／发送。iTerm2／tmux／WezTerm的固定commit与许可证继续沿ADR第11节，未复制上游代码。

验收新增逐故障域的注入／首因／原身份／native输入阶段／资源释放／其他client进展矩阵。Windows纯闲置与实体反馈仍待验；本轮只做文档一致性检查，产品执行测试0条，不重跑全量产品测试、不连接Windows、不推送或发布。检查结果见下方本轮记录。

本轮实际检查：三份文档784个相对链接均存在；`git diff --check`、`check_source_limits.py`、`test_catalog.py check --generated`通过。目录仍为339条设计用例，本轮产品／Windows执行0条。源码长度检查不构成未提交producer候选的行为验收。

## 统一权限判定复核（基线3b9d61b）

本次仍为用户要求的方案确定，保留工作区已有四份未提交identity／scope Rust候选，不改它们或产品行为。ADR第2.5节把第3～8节约束汇成实际dispatcher与测试共用的权限条件和九类转换：连接、静默、suspect、基线变化、额度满、native不确定、观察老化、硬失败及删除／关闭。一次探测失败不直接销毁binding；真正输入不确定也不能被pong恢复。协议、输入、观察和显示分别保持自己的证据。

本次使用Context7 `/xtermjs/xterm.js`查询消费回调与水位；返回master片段，仅作索引，不变更已固定来源。重新读取[xterm.js官方flowcontrol](https://xtermjs.org/docs/guides/flowcontrol/)、[固定WezTerm sessionhandler](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-mux-server-impl/src/sessionhandler.rs)及[固定tmux control.c原始文件](https://raw.githubusercontent.com/tmux/tmux/0b355ae8114511e1ff6359272b164f1cdf718e80/control.c)成功：消费进展与网络接收分开、每client输出状态／水位／排队顺序均有一手依据。tmux GitHub页面入口本次读取失败，raw固定commit入口成功；iTerm2 ByteBudget的raw入口本次失败，继续沿已归档源码，不追加核验或运行结论。

本项目的权限表、具体预算／期限及ACK合同是独立设计，不称为上游统一标准；也不照搬会丢PTY字节的保护策略。单连接仍有内核队头阻塞，Windows纯闲置／实体反馈仍待证。实施顺序及全部A～D门禁不变，现有局部codec、probe和native凭据不等于完整v2已交付。本次不执行产品／Windows测试、不连接Windows、不推送或发布；只运行文档和仓库静态一致性检查，结果单列如下。

本次实际检查：四份改动文档900个相对链接目标存在；`git diff --check`、`check_source_limits.py`及catalog `check --generated`通过。目录保持339条设计用例、217 ready／122 needs_decision，本次产品与Windows执行0条。检查结果只证明文档／静态一致性，不证明尚未集成的协议或未提交Rust候选行为。

## 当前方案确认（基线9f17429）

用户要求根据ADR与成熟终端实践确定完备方案。本次沿用ADR-0097，不另建竞争方案：一个后端VT／历史权威；协商后的单认证有界连接；输入／可靠事件与可替换视图分离；checkpoint先交付、行delta另协商；消费credit与公平调度；独立健康、观察与呈现证据；原身份只读恢复和不重放合同。第9节A～D仍是实施与验收顺序，当前实现未完成不改变它。

本次补第4.4节，明确输入owner贯穿同步／异步阶段、失败只隔离原binding、旧native首因优先于后续准入拒绝，以及必须验证原shell和其他client。这是设计合同；保留工作区已有输入候选，不改产品代码、不把其中一个enqueue测试提升为全链路完成。普通Windows默认shell纯闲置根因仍开放。

一手复核：Context7先解析并查询`/xtermjs/xterm.js`，返回master WriteBuffer片段，只作索引，不替换第11节固定commit。[官方flowcontrol](https://xtermjs.org/docs/guides/flowcontrol/)区分write入队与处理回调，并介绍高低水位；[固定WezTerm sessionhandler](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-mux-server-impl/src/sessionhandler.rs)与[固定tmux control.c](https://raw.githubusercontent.com/tmux/tmux/0b355ae8114511e1ff6359272b164f1cdf718e80/control.c)本次可读取。借鉴消费进度、每client状态与有序输出，不复制源码；上游机制不证明本项目Windows行为。iTerm2沿既有固定源码归档，本次未追加运行或重新核验声明。

本轮仅文档修改，产品／Windows执行测试0条；静态检查结果另录，不重跑全量Go，不连接Windows、不推送或发布。

本轮实际检查：四份文档908个相对链接目标存在；`git diff --check`、`python3 -B tools/ci/check_source_limits.py`、`python3 -B tools/test_catalog.py check --generated`通过。目录仍339条、217 ready／122 needs_decision；长度检查覆盖当前工作区但不验证未提交候选行为。无产品／Windows执行或新性能测量。

## 期限活性与方案最终约束（基线bd8695b）

本次继续用户要求的方案确定，沿用ADR-0097，不另建平行协议。保留当前10份未提交Go／Rust／探针文件，本轮不修改或执行这些候选，不提升其完成度。已有完整设计继续适用：一个VT权威、协商单连接三类有界通道、可靠事件与输入单次投递、checkpoint及独立行delta、消费credit、公平调度、原身份恢复、状态分层、完整runtime兼容和Windows门禁。

新增第7.4节收紧活性：固定监督不等待队列空、Main完成或Write返回；到期按原操作代次撤权，原writer独占记录边界及有限错误报告，未退出I/O仍计费。代码依据是已提交`bd8695b`的`transport_endpoint_runtime.rs:215–235`：`has_controls()`的continue先于ACK期限检查。这证明候选检查位置存在绕过路径，不能由此认定用户Windows闲置故障已经复现，也不能把工作区后续修补视为已验收。

六类新增验收覆盖持续单个在途ping而不ACK、Main停滞、分片夹control、早到回应而原Write阻塞、完成／到期竞态、半记录／任务失败与清理。须分别测撤权时间、错误可见时间和真正回收时间；不把3s调用超时、pong成功或软件写出提升为native操作完成／宿主显示。第9节全部性能、资源、兼容、8小时Windows默认shell闲置与Agent退出对照仍保留。

一手来源复核：Context7先解析xterm.js并查询`/websites/xtermjs`；[官方flowcontrol](https://xtermjs.org/docs/guides/flowcontrol/)说明消费回调及水位，[parser hooks](https://xtermjs.org/docs/guides/hooks/)进一步区分处理回调与屏幕更新。固定[WezTerm sessionhandler](https://github.com/wezterm/wezterm/blob/5046fc225992db6ba2ef8812743fadfdfe4b184a/wezterm-mux-server-impl/src/sessionhandler.rs)及[tmux control.c原始文件](https://raw.githubusercontent.com/tmux/tmux/0b355ae8114511e1ff6359272b164f1cdf718e80/control.c)可读取；tmux页面入口、iTerm2 ByteBudget原始入口本次读取失败，iTerm2继续沿已归档固定源码，不声称重新验证成功。上游来源／许可沿ADR第11节，不复制代码，本项目的具体期限与调度合同是独立决定。

本轮仅修改设计与索引；不连接Windows、不触及用户安装／会话、不推送发布，不运行全量产品测试。文档及静态检查单列在后，不作为产品或Windows通过证据。

本轮实际检查：四份文档923个相对链接目标均存在，`git diff --check`、源码500行检查与catalog `check --generated`通过；339条设计用例仍217 ready／122 needs_decision，产品及Windows执行0条。修改前后10份既有未提交文件的SHA256逐一相同，只用于源码保留核对，不对用户终端数据取摘要。
