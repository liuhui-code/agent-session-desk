# 旧 dump-layout 的 Main 等待、完整回复和复制发布

从`c1027b86`接续，[ADR-0097 §6.29](../../adr/0097-bounded-terminal-transport-and-independent-health.md)。只用隔离本地源码／PTY／合成数据；不连接Windows、不操作用户安装或日常会话、不推送发布。普通无标签默认仍false。

固定release archive `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`、MIT upstream `20aa1d7254ee93f64dafa059ef89341d9767470a`、lock `858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e`不换。参考原ADR的有界Main／独立控制原则适配，不复制iTerm2源码。

## 已复现路径与修改

Main `CtrlReq::DumpLayout`原样同步调用`layout::dump_layout_json`，该函数先`sync_copy_freeze`逐pane等待parser Mutex，随后构建原typed layout并复制String。原Main使用`?`，IO失败可能退出服务循环；不是网络deadline、Agent或Windows实机根因的推断。

`01/02`固定原生产入口、原AppState、受控parser持锁400ms：Main调用405905µs，返回成功。`03/04`同入口非阻塞拒绝，随后原pane恢复；`05/06`扩展生命周期测试，parser持锁时14µs拒绝，背景忙时冻结／已发布端点／authority stamp均不变。旧拖选释放仍通过。

现在该入口复用已有preview作用域／typed graph／frame_json及SharedText租约，8MiB graph／输出、32MiB池及2MiB逻辑流限制不提高。窗口／节点／深度有界的freeze journal先收集原parser引用、取得全部try-lock及临时额度，再同步冻结／停放位置。重复parser地址只锁一次，动作按原顺序执行；不克隆parser／历史或等待锁。busy、resource和invalid整条明确拒绝，不作为`{}`成功，也不让辅助请求IO错误结束Main。

成功结果的原租约持到原writer退休。persistent旧popup沿单一SharedText送Main，只在唯一owner时移动原String到原native semantic popup，禁止整屏clone／失败重试。交给native核心后的popup是单独语义状态，不冒称仍由传输池计费；其他长期native popup／options/env预算仍开放。原popup小尺寸计算保持；去掉按行Vec，长行／多行u16溢出改为饱和几何。它是固定psmux native popup，未新增ASD界面样式。

## 过程中未通过的检查

`04`的`raw_mouse_up` filter命中0，被驱动125拒绝，不计绿色；后续使用实际`a_legacy_mouse_up`／`a_release_`原测试名称。

`06`一项对照夹具误用指定窗口预览作普通copy布局参考，唯一差异是`copy_mode`。固定原源码明确：普通调用`win_id_override=None`标记copy，指定窗口`Some`保留不同语义。改用cfg(test)薄包装调用原`dump_layout_inner(None)`＋原serializer，保留原冻结行为；该参考不进入release、不替换为自造JSON。不改产品来迎合错误夹具。该次失败仅公开fixture图案，无用户内容。

`08-premature-run`驱动在07构建终态前未取得compiler-artifact，StopIteration，零测试；复核原handle至成功后冻结准确binary运行，未重启构建或签收缺失测试。

`07/08`独立新RED：9MiB公开标题导致完整编码拒绝，但已发布复制端点由(6,9)提前变(2,3)。`09/10`只在完整编码成功后提交paint endpoint，失败保留上个端点；parser冻结／offset同步属于真实copy模式状态，不将它等同于已显示新frame。最终受控持锁时23µs明确拒绝。11项新增、原preview7／typed11及旧mouse-up2／release4、copy authority3回归通过。具体完整计数与后续产物另列。

## 适用边界

本节修的是一次性／persistent `dump-layout`命令入口及其回复；旧自动dump-state／fast-layout路径、其他非作用域layout API、tree/bindings、长期options/env和原process-global native console不能由本节签收。临时busy会明确返回错误，未给旧命令增加自动重发／重连或保证每次预览成功；v2已有同owner deferred checkpoint合同不改。实际Main wire压力和Windows交叉构建须与受控入口单测分别记录。

Windows完整便携包升级回退、真实shell／Agent、键盘／鼠标／剪贴板／IME／宿主滚动条、慢宿主与8小时普通shell闲置仍未验；不以Unix PTY或build替代，普通默认晋级门槛保持。


## 真实协议、兼容与固定产物

`12`首个无fault探针在压力前的CLI send-keys失败（64B未采诊断正文）：裸`%pane`没有显式Session，固定main.rs的port文件选择回落default，而夹具只有owned_shell。固定parse_target支持`Session:.%pane`，这与直接认证socket上的`-t %pane`不同。`13`修正完整目标后，原scope的20次输入及控制完成，17份完整JSON／3次明确busy，max输入463µs／布局940µs／控制11601µs。没有放宽目标保护或修改产品CLI行为。

`14–16/18`进一步先在后台pane真实rows_v2观察公开stdout标记，再开始压力，普通及race各三轮；夹具SHA `6df3bb94a2a75639e192b65d1f49e66099f0a73b8d19b0cdf4c10b88a20c8cb4`。窗口沿原120×32、两pane；有限producer每行201B，上限12000行（不是宣称全部已经输出或固定实际速率）。累计120输入／120控制／120布局，100份完整JSON、20次busy，其后checkpoint均确认原Scope及原shell计数20，无重送。

普通三轮max输入402–419µs、布局906–1037µs、控制11039–11290µs；race三轮分别2502–6318／1761–13881／19000–26147µs。每轮仅20样本，不冒称分位数、Windows反馈或Agent回显；与下面五轮资源基线分开。原压力矩阵`73`初版探针（当时只发Enter、尚未增加stdout断言）24个top-level三遍153含subtest通过；最终新增stdout断言由14/15普通／race各3遍独立复验，其他23项未因测试夹具增强而重复跑。`run_native_first.py`已可复跑最终24项。

`17/19`完整Rust4973通过／95失败／1忽略；逐名与上一轮95相同，无新增／移除，不是全量绿色。`74`历史／当前Go×新旧runtime三轮9通过，`75`显式普通OpenTerminal profile78通过。`76/77`Windows Main／child测试仅编译no-run；`62/90`320生产成员／211 owned模块、1730恢复测试及fresh同源，`87–89`准确源release fresh命中且与冻结摘要一致。

| artifact | 大小 B | SHA256 |
| --- | ---: | --- |
| 本地无fault psmux | 7591904 | `78537bbe4dbadcd36601a76a17c553df256b5a1a3c6c7d3b98f391c46b72cf4d` |
| Windows psmux.exe | 10759680 | `4df5949f1344ea2506b0da91bda3ac5c18d21da4b1f2a974df39bef5b3af9403` |
| conpty.dll（未变） | 119608 | `e971856f89748dc3b458125e9afdd79b5e9574a7c937676116d3cbbd3b71f492` |
| OpenConsole.exe（未变） | 1089336 | `b17e48b07ef153b420f0a6e178bacd31fb4c3390e21ae746586213fc0719a775` |

`71-initial`首轮Go／race均通过；该轮次在夹具增强期间完成，单独保留。因测试源码增加有效输出覆盖断言，70从最终冻结测试源码完整重跑。生产Rust源与上述固定artifact未因Go夹具增强改变。默认selector仍false，仅显式profile更新hash。


## 最终门禁与同条件资源

`70`最终测试源码：Go普通／race各2939通过／238 opt-in或环境skip／0失败；vet、mod verify、500行、339 catalog generated check、12 prepare tests均通过。显式native矩阵与Windows只编译另列，不能拿普通skip当作Windows验证。

`80–82`在其他本轮owned构建／功能工作全部终态后单独运行原五轮、23项含subtest通过，无skip；原8／16MiB门槛不变。

| 指标 | 本轮范围 |
| --- | --- |
| 正常输入10000次 p99／max | 246–404µs／300–530µs |
| kernel TCP慢消费者5000次 p99／max | 305–541µs／412–793µs |
| 五会话120×32 backend RSS增量 | 3096576–3145728B，<8MiB |
| 密集500×200视图 backend RSS增量 | 13733888–14131200B，<16MiB |
| 关闭全部View，shell仍存活 | 五轮Go quote均0；OS RSS增量13553664–13930496B，未归零 |

同上一轮窗口／样式／输入与慢消费者条件，无预算回归。原记录保留p50／p95／p99／max、steady wire、Go heap／goroutine／quote和各backend计量；不能以quote代替RSS，不能将多个backend的quote之和当成单进程池32MiB。新legacy／stdout压力见14/15，未混入上述quiet基线，也不称覆盖所有helper／native组合。输入递送不是Agent回显或Windows物理显示。


`83/84/86`正常及100ms慢sink、191×69真实ASD form/Tea输出各五轮／每轮1000输入，11项通过、10份结构样本。正常本地p95 4438–4557µs／p99 4926–5336µs／max16285–19629µs；慢sink分别4428–4510／4660–5278／16681–20894µs。保留p50、write次数／字节，不称Windows屏幕已显示。`69`7个精确私有runtime/test image路径只读comm审计零匹配，不是完整shell树或用户进程审计。


## 本地交付

产品提交`624e304d3a3fc935d6d109611e3c5b579ddddc2a`。`92/93`从准确干净提交构建ordinary／acceptance各四个Windows Go程序，均`vcs.modified=false`；匹配三文件candidate runtime、320成员source ZIP／manifest／MIT共14份材料，位于`build/transport-v2-legacy-layout-624e304d-20261212`。这不是可将两个角色混搭的portable发布／安装包，不签收原生升级回退，不改用户安装。

152份[可复跑证据与两层摘要](2026-12-12-terminal-legacy-layout-evidence/README.md)保留RED、夹具／驱动失败、最终GREEN与脚本；未删除失败日志。普通默认仍false，目标未完成，旧自动画面与长期状态预算、本节列出的Windows门槛继续推进。
