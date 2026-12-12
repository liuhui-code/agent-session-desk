# 内部原生格式观察（2026-12-12）

从`0369fec2`接续，决策见[ADR-0097 §6.25](../../adr/0097-bounded-terminal-transport-and-independent-health.md)。普通默认尚未切，Windows离线，不改用户会话或安装，不推送发布。

## 已证实断点

固定release源`536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`、MIT upstream `20aa1d7254ee93f64dafa059ef89341d9767470a`及lock `858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e`不变。原`format.rs::expand_var_inner`的pane_current_path在AsyncFormatGuard内仍同步调用get_foreground_cwd；pane_current_command也仍由Main触及cached/fresh process函数。`render_native_probe`仅`cfg(test) && !windows`，只给固定公开假PID的Unix stub增加400ms延迟；没有env钩子、真实Windows调用、用户进程或kill接口。`01/02`原真实status helper等待406403µs，超过40ms门槛，确定RED；这是调用层证据，不是Windows现场API耗时。

## 修改与语义

`render_native.rs`、`render-native.patch`将这两个内部native变量接回原四worker及两项后台准入，共享#()压力，不另建池或伪CONTROL。原format_native::resolve(State)改为委托同一observe(deadline,live)，仍用同一process observer及路径策略。Main只做当前pane可计费捕获、原身份复核／cache查询；OSC command、dead/no-PID cheap信息优先即时返回。首次未知值为空，后续最多显示原pane上次完整装饰观察；1s TTL，不能当任务状态或Agent readiness。

512KiB owner先准入，cache64项／128KiB值capacity／每值64KiB，job768KiB和原2MiB临时／1.5MiB native工作区、全局32MiB不变。容量2的完成channel，Main poll/drain各最多2；job／reply实际持slot和lease，3s超时、Run变更或关闭只撤权，不提前退款或同步重试native。独立Receiver由App owner持有，避免未消费Reply的Life环；原process handle只读观察保留到真实返回。完成及cwd_hint settle必须再验Session、window、pane weak version／writer epoch／cached PID／dead及原hint Arc。内容只在有界内存缓存，不落盘或记录原生路径／终端正文；测试仅打印公开结构数据。

`03`首次编译失败为struct字段分号、闭包live命名遮蔽及Box Job捕获移动；`05`按实际错误修正，保留原日志，不当产品RED或Windows问题。`06`首次GREEN Main返回476µs；`08`生命周期5项通过，`10`12项内部status/Tab/native、原native策略4项和原异步渲染9项均通过。400ms同条件Main返回89µs；两个慢native pane在400ms压力尚未结束时，两项真实前台格式RPC合计185µs完成。它们是原worker／evaluator与手动Main query/complete，合成OS延迟，不是Windows PTY／实体输入测量。

回归覆盖同一pending去重、迟到Run结果不落cache、新Run恢复、OSC覆盖cached fallback、3s超时后原3500ms调用仍占slot／quote、关闭后最终退回真实warm baseline、池满owner零未付分配。没有改变预算阈值或复位全局计数。后续工作预算RED／GREEN、全套对照和无fault runtime验证另补封版数据。

原mouse process-global console查询、自动命名、preview其他表达式／tree/bindings缓存及长期options/env仍待本地闭合；Windows整包升级回退、真实shell／Agent键鼠／IME／剪贴板／切会话、慢宿主和8小时原shell闲置仍未执行，不由本节代证。

`11/12`追加工作预算RED：先耗尽原65536 work，再直接调用生产native观察，旧实现仍成功返回空值，漏计内部cache/身份扫描。`14/15`缓存命中改为当前不可变pane borrow的stamp核对，64项查找／淘汰显式计步；完整有界拓扑只在Main完成／poll最多2项处。13项内部回归、原4项native policy及9项异步路径通过，work-limit由实际scope报告，未加大上限。

`09`源首轮完整Rust4931通过／95失败／1忽略，`18/19-initial`与上一轮逐名同95失败。首轮release材料`63/64`仅属该源，后续不能当最终产物。真实无fault PTY的`21`发现内部值未同时送达status和Tab；`22`补结构诊断确认status_match=true／23B、一个window但tab_match=false／0B，不记录路径正文。断点是Main只使用drain的完成数更新state_dirty，忽略真实value change，Tab metadata cache不重建。`render-native.patch`将native及同类#()完成的changed合并到meta_dirty；完成数仍单独保留，避免空结果使其他延迟命令失去准入机会。原生观察、Main缓存发布、实际legacy画面与v2原Run须再用最终runtime复验，不以单元测试代证。

## 最终源码与功能门禁

`25/26`为最终生产逻辑，13项内部回归（新增native7项）、原native policy4项／render-path9项通过。`17/19`完整Rust4932通过／95失败／1忽略，逐名与上一轮同95失败，无新增／消失；完整套件仍不是绿色。初轮4931、工作预算RED及后续修复均保留。`70`Go／race各2939通过／233 opt-in跳过／0失败；vet、module verify、源500行、catalog339结构及12准备器通过。

`62`从最终仓库重新准备，309生产成员／200 owned模块的每个SHA均与实际编译源一致；恢复测试1719成员，固定lock不变。`23/24`最终Unix／Windows release通过；`76/77`Windows Main及portable-pty lib no-run通过，未执行Windows。Unix7509824B，SHA256 `a656cef9f401cb2673484f6b2c879df4000497a2df6bad45494b26941e5794a5`；Windows10654720B，`7c9d21b5fa0704495e819566aceefe8d33a36729c386f207ae3393583fb5ac1b`。ConPTY119608B／`e971856f89748dc3b458125e9afdd79b5e9574a7c937676116d3cbbd3b71f492`、OpenConsole1089336B／`b17e48b07ef153b420f0a6e178bacd31fb4c3390e21ae746586213fc0719a775`保持。`87–89`准确源再次Cargo fresh=true，摘要与冻存一致；只更新显式profile pin。

`73-native-final`20项top-level各三轮，含子项141通过／0失败／0跳过。之前失败的真实OSC→PTY→Main捕获→worker→cache→status/Tab现在全部匹配，原v2 scope及shell PID保持。该新探针末段shell标记走既有legacy注入；同组其他回归（双pane／后台helper）另用真实v2 SubmitText验证输入，不能混称。`74`新旧runtime／历史与当前Go客户端兼容9通过；`75`显式profile backend78通过，含匹配三文件runtime、普通OpenTerminal、私有Unix PTY与wheel/copy/pointer。ordinary仍保持原合同，显式profile通过不等于普通默认已切或Windows真实键鼠已验收。

`79`最终真实runtime三样本：内部路径经CLI往返投递到status/Tab为24616–38956µs；700ms双helper与后台200行期间，原前台checkpoint669–2915µs、v2输入297–1397µs、一次性格式17489–29597µs，在压力结束前完成。它们是范围，不当分位数／纯native API时间／Windows实体反馈。

`80–84`在本轮其他owned构建／功能测试全终态后复用原5轮／20场景，含top-level23通过，原8／16MiB门槛不变。10000普通输入各轮p99为312–1584µs、max432–7586µs；5000停读TCP输入p99为283–345µs、max452–6104µs。普通输入尾部高于上一轮274–345µs，五pane repetition1的p99为1584µs；原始逐轮数据保留，未以重跑抹去，也无足够A/B证据把差异归因新代码或外部调度。全部仍在原验收阈值内，不声称每项时延都改善。

5个120×32 view的backend RSS增量3002368–3063808B <8MiB；一个dense500×200为13754368–14229504B <16MiB。所有view关闭但shell仍活时Go quote五轮均0；OS RSS仍较零view多13524992–14016512B，不记0、不当整个process/helper树总成本。native池是32MiB显式quote，不是多进程RSS帽。

`83/86`原191×69真实Tea renderer／ASD form，正常与100ms慢sink各五轮，11通过／10样本、无失败跳过；不是Windows Terminal实际paint或宿主右侧滚动条。精确私有image只读清查见`69`，不涵盖完整shell树。普通默认仍未切换，上述本地剩余项和Windows门槛保持。

本地产品／ADR提交`5cb2b3da058f048e217d1cf8f27f3fa02227ad79`；`92/93`在该干净提交交叉构建ordinary／acceptance各四个Windows Go程序，八份buildinfo均为该revision、vcs.modified=false。`build/transport-v2-render-native-5cb2b3da-20261212`保存八程序、三文件runtime、309成员source ZIP／manifest与MIT共14份，逐项大小／SHA在索引。两个profile的runtime合同不同，不把配套材料当普通默认便携包或原地升级／回退已验收。

[177份可复跑证据与两层摘要](2026-12-12-terminal-render-native-observation-evidence/README.md)保留全部RED、实际投递失败、最终回归和源码对应。不推送发布，不修改用户安装。
