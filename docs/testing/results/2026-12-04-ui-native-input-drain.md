# UI原生输入排空回执与接管边界

2026-12-04，基线`041ad2b`；继续[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)全部A～D，第4.16节。Windows离线，不连接、不操作用户会话／安装／剪贴板，不推送或发布。正常v2入口、完整base、默认Dial和runtime profile保持关闭。

## 修改与可确认合同

[可选InputDrainConnection](../../../internal/terminal/connection.go)把[已有Go排空API](2026-12-04-terminal-input-drain.md)接到[原workspace固定writer](../../../internal/ui/workspace_input.go)。成功操作完成原方法后，writer在同一上下文等待可选DrainInputs，再发送原action回执。没有新队列、额外worker、per-input goroutine、timer或输入副本；原普通64项限制、pending计数和generation继续约束UI切换／关闭／导航／退出。

这是完成位置的通用策略，覆盖原writer全部成功action，未按Shift+Tab／Ctrl+V等逐键添加例外。无该能力的legacy连接维持原写入合同，不能据此升级为native确认；方法本身的明确未发送失败仍走原可恢复分类，不自动排空或重发。Go v2局部核心的接口签名在编译时核对，但它尚不是完整terminal.Connection／typed Screen适配器，未接默认服务。

任何[排空错误](../../../internal/ui/workspace_native_drain.go)都优先作为完成不确定，终止原View交互，而非可继续的unsupported-key／clipboard-read。typed cause通过Unwrap保留，Error／fmt各格式只输出固定安全说明；不会把任意endpoint私有错误内容带进UI。普通切换继续保留下一目标的有界输入，只在原目标回执完成、新generation成功打开后交给新目标；失败清缓冲、不切换、不重放。

**新接管和原有缓冲执行分开。** 非idle／非switch的导航意图停止新的text／key／paste／clipboard接管，不读取新clipboard。已经在连接前被原容量／字节边界接管的buffer，只有匹配generation的成功workspaceOpened才能通过共同执行入口排空；执行仍重验连接、错误、容量和字节界限。不能因冻结新输入而丢失旧buffer，也不把它当作失败后的重试。

旧输入回执仍携原generation。硬失败／删除／关闭推进generation并撤权，旧成功／失败不能改变新Session/Run或复活来源。当前callback没有新增独立身份捷径；Manager、backend绑定、完整基线和本地删除身份仍须在完整v2适配接通后一起验收。

## RED、回归与修复过程

| 反馈环 | 已执行结论与范围 |
| --- | --- |
| 固定041ad2b不调用native Drain | 原UI方法返回便发布完成，能力夹具未被调用；RED为`native drain capability was not called before UI input receipt`。新hook后先保持原View，再完成切换；新目标文本没有写到原目标 |
| 初始未包装的hook候选 | 复用旧recoverable分类时，排空错误即使包裹unsupported也会当可继续拒绝，随后切目标。独立固定差分夹具实际RED；不是已发布版本具有native hook或用户现场复现。新终止类型保留typed cause且诊断不输出私有详情 |
| 固定041ad2b导航期间的新Paste | 待原输入完成的导航仍接管了新Paste，pending增长；实际RED。新接管冻结后拒绝Paste／clipboard回调，原输入保留，未读host clipboard |
| 首轮完整检查的两个失败 | 新冻结误伤连接前已接管buffer，旧`TestConnectingEndpointRejectionDrainsFollowingInputAndClose`及`TestWorkspaceCloseWaitsForInputBufferedDuringConnect`失败。保留完整日志，未改两个测试期望；接管／执行分离后两项和新增有能力buffer用例通过 |
| 12类成功action | text、key、key-event、paste、clipboard-paste、resize、refresh、scroll、pointer、program-mouse、copy-drag、copy-mode，在实际Model／原worker上均等待能力夹具完成才允许导航。copy／mouse等能力是明确替身，只验证回执位置，不宣称这些native命令已实现或到PTY |
| close／quit／删除迟到回执 | 关闭View和退出等待原回执，关闭View保留Session；模拟已提交删除后打开其他目标，旧generation成功／失败回执均不能复活或损坏当前目标。Store持久删除独立沿ADR-0096既有验证，不由Model夹具冒充 |
| 导航前的连接buffer | 已接管a在原连接打开后仍执行并等待native能力夹具，导航后新Paste未追加／读取，完成后才显示help；不移交到别的Run |

固定RED使用`git archive 041ad2b internal go.mod go.sum`的薄源副本，仅叠加归档UI测试夹具；三个日志均是具体断言失败而非编译错误。未包装hook候选只在该隔离副本的原writer增加匿名Drain接口调用，完整片段与源指纹保留；它是初始候选的差分重现，不冒充041ad2b或发布版已有行为。没有连接用户环境或启动真实Agent。

最初测试就绪观察仅检查atomic标志，可能等到下一条Tea消息才重新观察；其1s不是native延迟。改为夹具明确entered广播，再复跑固定RED和最终GREEN，不用轮询UI消息猜就绪。本轮没有以该数字声明性能收益。

首轮完整ordinary为2825 pass／2条件skip／2 fail，耗时201.855s，22个package通过、1 fail、4无测试。脚本按门禁在该失败后停止，未运行race／vet／module；修正后必须重新完整执行。首轮831份Go／根模块指纹前后相同，失败源片段保留，不靠重跑碰运气或跳过检查。

### 暂停consumer暴露的初始化容量边界

在上述full2完整检查通过后，另以实际Model／queue、故意不启动consumer的隔离容量探针复现：原连接缓冲已接管64项、初始化resize先占一格，执行第64项时失败（index 63、queue_capacity=64、pending=64）。这是UI资源包络，不是PTY吞吐、实际OS调度或Windows反馈；consumer合法地晚开始即可触发，不能依靠它恰好先读一条腾位。

修复为固定64普通格＋1初始化进展格。新普通接管仍拒绝第65项；原buffer通过匹配Open的执行入口取得该受限包络。原鼠标普通队列63项及释放规则保持，未提高文本／帧／native或protocol信用上限，也没有新队列或worker。容量＋鼠标／移动针对性回归通过；整体UI已完成未消费metadata、分配及OS资源仍在A2范围，不宣称这一个格解决全部资源。

full2记录保留为容量修复前的通过证据，容量修改后的最终源码须重新完整检查及交叉构建，不能把full2当作最终通过。

## 兼容与仍需完成的适配

| 路径 | 当前边界 |
| --- | --- |
| legacy／compact及无Drain能力连接 | 原输入／wire／返回合同不变，没有虚构native完成；只新增正确的新接管冻结与保留已接管buffer |
| 显式输入能力的适配器 | 必须在原方法返回前接管相关输入，Drain只观察原连接。方法未覆盖的其他命令须自己验证应用结果，不能把排空成功当作已发送／Agent接受 |
| Go局部v2核心 | 满足InputDrain签名；完整Connection／Screen适配及对InputResult rejected／uncertain的忠实映射仍须接通，不能丢结果只看error |
| UI Model能力表 | 不执行真正的copy、resize、Win32、ConPTY或host clipboard；真实Go排空／原pane证据沿前报告分别保存，不拼成完整runtime端到端 |
| Windows及发布 | 本轮仅交叉构建，正常v2仍关闭；新旧profile整包／回退及实体Windows尚未验收 |

Rust、累计patch与固定依赖不变；实际后端测试复用9d881fa的14隔离角色及源指纹，Windows psmux同样沿先前固定产物。本轮不重新计算它们为新构建或Windows执行。只复用主流方案中“确认层次分开、原串行链与有界接管”的原则，不复制iTerm2代码，不新增运行依赖。

## 最终检查与证据

容量修改前full2 ordinary 2828 pass／2条件skip（188.005s），23个package通过、4个无测试；race同为2828／2（220.737s），23个package通过、4个无测试；vet（2.765s）、go mod verify（2.633s）通过。full2的831份Go源码／根模块指纹前后完全一致，含归档参考源，不等于产品编译单元数。容量修改前full2 Windows交叉构建三项分别exit 0：ASD 27,101,184 B（SHA256 `b20770663c447cee663d73a99ee2323ba7e38ed84fa97b84a24f3cca25316c03`），终端测试8,224,768 B（`e52f6ff8284f8efd3f80f4f575ae290b551213768aa926e4bd523e0397df1b5d`），UI测试26,927,104 B（`f0790b6a014468637d9d814a7c07736c371468e0e27f7f7067e4e49492041a53`）。均未执行／安装／打包，不算Windows测试运行。正常源及fixture共14份源码树、80个Rust owned模块和14角色二进制逐项复验与9d881fa相同，不把复用算新native／Windows构建。

最终容量修复后ordinary为2830 pass／2条件skip（190.077s），23个package通过、4个无测试；race同为2830／2（196.358s），23个package通过、4个无测试；vet（1.727s）、go mod verify（2.051s）通过。两个skip仍为Windows PATH／PATHEXT条件用例，不计Windows执行。最终832份Go源码／根模块指纹前后相同；full1与full2也各自冻结，未在运行中改编译输入。本轮Windows三项交叉编译重新成功：ASD 27,102,208 B（`26e07b3fe6ba3dc7c59761e002633546935480ccee87b1ad8673f916be5ae8b7`），终端测试8,224,768 B（`e52f6ff8284f8efd3f80f4f575ae290b551213768aa926e4bd523e0397df1b5d`），UI测试26,935,808 B（`2f2cfccc372217a77b4f703ef800d846873d050bf67796b7fe9084b644d02595`），均未执行，详情沿windows-products。

生产Go/Python/PowerShell 500行检查通过；本轮最长修改产品文件workspace.go为495行。catalog保留339 cases／217 ready／122 needs_decision及designed／not_run基线，检查不提升Windows执行状态。原始RED、首轮完整失败及最终复验保存于[证据目录](2026-12-04-ui-native-input-drain-evidence/README.md)，文本／JSONL／源码片段gzip逐份比对原字节，只含公开合成夹具／结构元数据。全部已知作业终态后精确任务及复用fixture映像审计无匹配，不是全部用户进程或孤儿shell普查，未对用户进程采取动作。

## 完整目标未完成

还需真正的完整Connection／typed Screen／Session/Run／删除generation适配，有序resize／copy／scroll／search／pointer和release预留、可靠yank／host串行及副作用去重；UI hook没有替这些门禁验收。原native控制台全局锁／PID生存期、A2全部metadata／队列／实际堆／RSS／OS资源、共同饱和公平性、自动视图推送与行delta继续推进。

Go＋固定psmux／ConPTY全包、旧runtime更新／回退、Windows Terminal／真实Agent／IME／最右侧宿主滚动条和8小时默认shell闲置仍待验。STAB-018纯闲置timeout／freeze未闭环，不由本轮UI模型或交叉构建宣称现场已修。完整A～D目标保持，目前仍有可独立推进的本地工作，不标整体完成或阻塞。
