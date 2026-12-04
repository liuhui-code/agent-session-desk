# 终端v2首条实际输入与native完成交接

2026-12-04，基线 `fd23fc6`，沿[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)全阶段目标继续实施。本轮接通显式隔离服务的text输入，不操作用户安装、日常会话、文件或剪贴板，不连接Windows、不推送发布。完整目标仍未完成，不能把本报告当作默认v2已启用。

## 实际调用链与完成证据

原AUTH→选择binding的input feature→完整首屏ACK→固定reader的唯一paid assembly→原request顺序→Main真实scope／模式检查→整个text写预付→原 `input_operation::Text`／同步首因观察→原pane-writer payload＋fence→固定连接writer回执。没有另建PTY／VT、输入旁路或每键线程。

Main不等待native结果；一个Ticket及原完成通知唤醒现有writer／supervisor。received只证明原队列接管；实际pipe／flush fence才能产生input_written，零queued证据、同步错误、native失败或超时不得升级成功。最终回执原Write返回前owner仍保留。新增预付空间／metadata有实际成本，未改变全目标资源门槛。

协议和具体边界见[输入合同](../../TERMINAL_TRANSPORT_INPUT.md)。text支持1..64KiB UTF8及C0（包括NUL／ETX），不同于clipboard的NUL拒绝规则；新入口先拒copy／浮窗／sync路由，避免把原目标文本消费为管理动作或广播。它不是逐键特判，统一key／paste／pointer等仍须后续接入。生产注册／capability广播／默认Go Dial仍关闭，Go现有显式View API仍只选base。

## RED／GREEN与局部实证

| 场景 | 原失败／证据 | 最终结果与范围 |
| --- | --- | --- |
| 一条输入执行一次 | 基线服务不接受输入feature，bind失败，尚未进入PTY；最初helper显示unknown-field（它把failed当bound解析），不是Agent错误 | 原真实shell计数1、原PID及非export token保持；收到received后等实际fence，关闭View后仍能执行原shell命令 |
| 64KiB分片夹control | 首版在后继checkpoint改变phase后，误拒较早开始输入为input-baseline | 首片固定原准入及request下／上界；ping可在两片之间返回，有序Main输入不被后继capture越过；完整view仍可解码 |
| 重复、copy及sync | 实际状态探针 | 重复input_seq关闭原binding、计数保持1；copy／sync返回input_rejected，计数保持0，之后ping仍可用；没有改变原后端模式或擅自转投 |
| native等待与其他连接 | 原generic input-timeout不能定位等待阶段 | 自有shell有界sleep下，received后native完成凭据未到；3s报input-native-timeout，另一同pane连接500ms probe成功，shell原PID／token在5s sleep后保持；不是另一pane实际输入或Windows证明 |
| 首片交接时钟 | 真正RED：header内每次间隔均<5s，首字节0s、后续4s／8.5s、末body10.3s；首版InputStart重置计时竟接收成功 | 原Socket模块GREEN在10,000ms拒body，声明26B／实读25B；不重置原物理时钟，逻辑期限及supervisor共用原首字节截止点 |
| 整操作预付与完成通知 | 实际队列／受控sink、原始真实Unix PTY及独立schema测试 | 预付不重复收费，额外第二次write拒绝且不能回成功；原fence仅唤醒一次、无每输入waiter；原native PTY继续保留shell与draft |

首条text测试、分片、重复／模式（3子项）及native等待共4个top-level／7个含子项，在最终普通和race中均实际执行。仅此合成／Unix范围，不外推到真实Agent接受、Windows控制台记录、TUI显示或宿主滚动条。

保留探索失败：最初分片探针误用Go常量名、Python3.9缺tomllib、prepare漏复制两个测试文件、独立crate缺依赖模块，均是工具／探针问题，修正后才进入行为断言。早期canonical／echo的64KiB组出现3s input-timeout，当时未细分阶段，不能据此断言具体OS阻塞点；分片顺序组随后使用受控raw／no-echo，与独立native等待组分开。最初慢header探针一次停8.5s，正确触发既有5s无进展；修正为4s／4.5s前进后才得到累计期限的真实RED。不把这些失败混算Windows根因，也没有放宽期限。

## 最终检查与构建

最终冻结源码181成员；fault角色182，其余181。正常未注册、service、capture900／4000ms、control5ms、publication4000ms、input fault、native race、reader race九角色均重新构建。随后逐文件独立验证九份source manifest及二进制大小／SHA，72份owned模块与工作区准备输入一致。固定source ZIP SHA256仍为 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`。Owned Rust最长451行；原大文件变更继续只在累计补丁中维护。

最终Go使用 `-count=1`：普通2730 pass／2 Windows条件skip（156.776s），race2730 pass／同2 skip（151.035s）；各23包通过、4包无测试。vet、module verify通过，808份Go源码／模块输入前后逐项一致。跳过项是Windows启动环境／script boundary及PATHEXT，原生Windows build-tag同样未执行。339目录只补TC-TRM-021设计步骤和判据，仍designed/not_run、217 ready／122 needs_decision，不以本轮局部实证回填整体目录执行。

独立真实模块schema／assembly／ledger／payload检查48项通过，依赖name/version/checksum均匹配固定后端lock，base64选择产品实际0.23.1而非lock内另一传递版本。原pane-writer及Unix PTY检查61项通过（含新预付／原始native队列）；它们有部分共享模块测试，不把两组相加称独立覆盖。wake／首因／deadline探针继续验证实际对应模块；其RPC/input布局是明确占位，不是实际输入或RSS证明。deadline loopback首次被沙箱拒绝，获准执行后通过，未把权限失败算产品RED。

Windows只有交叉构建：

| 产物 | bytes | SHA256 |
| --- | ---: | --- |
| Go程序 | 27,095,040 | `5ac04aafd921fb8fdfbd73b06998f7df887d027ea14a6f34f5bfdf5c86c9d45c` |
| 正常未注册psmux | 9,780,224 | `bd00761cb28f5d9ed32ee6313deca46c3e2fed87ca7b1e33133d4e202cd26f5a` |

未执行Windows、未生成已验收便携包或改变固定runtime profile。旧上游文档／平台unused警告保留，构建无错误。最终仅按本任务可执行路径审计0进程匹配、编译器0匹配，审计后未执行额外强制清理。源／二进制摘要只作构建来源证据，不对用户终端数据取摘要。

关键失败、复验、原生与跨语言模块清单、九角色来源、Go原始JSON及构建日志见[证据附件](2026-12-04-terminal-native-input-evidence/README.md)。后续静态检查结果在记录末补充，不把静态检查当产品执行。

## 完整目标与下一步

当前只有receiver本地输入额度，未接正式Go sender；最终结果可能先于服务端原Write返回，不能据早到结果立即复用额度。下一条实施必须完成退休后信用回授、Go输入dispatcher及30项饱和／release场景，同时保留原有输入排空、取消、Run／删除代次与统一KeyEvent。Main呈现／echo effects及自动view发布仍须在完整接入时验证，不能把字节成功当作UI反馈已完成。

统一key／paste／Win32直达、copy／pointer／release、off-focus目标、用户yank／host副作用、全部A2计费／公平调度、行delta及完整runtime／Windows阶段D仍开放。Windows默认shell纯闲置、Agent退出后的冻结与宿主共同迟缓未复现，不因本轮fence、流量或cross-build关闭。保留全部既有updater、删除、键盘、Markdown和桌宠成果，继续完整ADR目标，不以本条text候选重新定义成功。

本轮最终静态核查：`git diff --check`、产品源码500行检查及catalog `check --generated`通过；九份文档1,177个相对链接目标存在。证据SHA清单逐项验证；这些静态检查不增加产品／Windows执行次数。
