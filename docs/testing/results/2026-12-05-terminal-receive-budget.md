# ADR-0097：Go接收装配预算与单份原始画面

基线 `f904942`，继续§4.26。上一提交的复制／yank、UI交接、updater和删除成果保留。默认v2／生产注册仍关闭，未推送／发布／部署／连接Windows或操作用户会话。本轮只改Go，102份owned Rust模块／累计patch未变；复用f904942固定的22个隔离native角色，源码／二进制身份核对见清单，不把旧Rust构建说成新构建。

## 已证实的问题与修复

预算不足的真实`ViewDecoder`仍读入 **2,019,373 B**（2,018,629B logical body及分片header）才在typed解码处拒绝。原2MiB线上限制有效，这是一处**未提前计费及重叠副本**，不是新的无限帧、缺边界、idle超时或Windows纯闲置根因。

`OwnedDecoder`从binary bound前预付control及metadata，保留同一message ID历史；完整header合法后，先按整条body取原8MiB份额，再分配／读取。续片直接写入最终数组，不另分配每片body。view完整并通过schema／scope后将数组转给typed owner，不复制另一条raw string；最后typed Release才退休。未完成／坏帧释放装配，已保留的完整view不损坏。普通外部`DecodeView([]byte)`仍复制；没有获得调用方可变数组的转交权。

受控同条件GREEN是 **只读24B header、body读0** 即拒绝；固定原因`message/budget-limit`保留声明2,018,629B及body已读0。2MiB logical、64KiB physical、8KiB control、96KiB action和8MiB本地预算均未提高。没有截断、自动重连、回放或新增worker／轮询。

control从独立预付8KiB scratch取得进展，普通预算占满仍能解析pong／回执；单consumer未释放时不读下一项。关闭不提前退正在借用的存储；最后释放再退费。借用限定实际capacity、退休清零、debug固定脱敏。ViewDecoder现在要求Close，非view数据只借用到下次Next／Close，原普通Decoder API不能混用owned流。

存储转交采用固定Go1.27.4本地`src/unsafe/unsafe.go:256–264` String合同，数组由decoder独占分配且转交后永不修改／复用。GC仍保活typed string引用，重复读取／GC／释放回归通过。独立实现，无iTerm2代码复用，也不把存储转交称为行delta。SDK版本与文件摘要保存在清单。

入口：[接收owner与配额](../../../internal/terminal/wirev2/owned_message.go)、[typed转交](../../../internal/terminal/wirev2/view_owned.go)、[header后分配入口](../../../internal/terminal/wirev2/record.go)、[初次绑定／画面](../../../internal/terminal/v2_view.go)、[正式候选receive loop](../../../internal/terminal/v2_dispatch_receive.go)、[只观察退出](../../../internal/terminal/v2_shutdown.go)。本地Session/Run／删除权限仍由原Connection／UI复核，不来自header或新数组。

## 证据与测量

| 条目 | 结果／边界 |
| --- | --- |
| 01／02 | 预算不足仍读2,019,373B RED→只读header GREEN；最终18有严格24B／声明body／body读0断言 |
| 03／05／06 | 原测试把partial view未计费当成budget=0，接入后按真实装配＋固定owner调整生命周期；两份密集view／GC／控制／真实Tea UI回归GREEN |
| 04／05 | 普通预算100%时逐条control重新竞额的RED；独立预付control GREEN，不能让反压堵住消费／释放回执 |
| 07–11 | Connection.Close后decoder仍有8,424B真实reader owner；新增有界WaitStopped观察。首个夹具错误地同步调用原本阻塞的Core.Close后才释放held Read，SIGQUIT精确收集该自有net.Pipe测试堆栈，修正夹具顺序后GREEN；不改产品Close语义 |
| 27／31／32 | 四项Rust view探针显式Close及Read进入屏障通过；固定源完整重跑，之前失败保留且不累加执行数量 |
| 12、18、20 | kind／physical／logical header拒绝、半帧、原first cause、跨API／message历史、control关闭借用、普通输入和鼠标release满额回归GREEN |
| 15／16 | 当前Go＋冻结Rust actual AUTH／scope／Connection／prompt／yank／mouse／原shell PID/token连续性通过；Go+真实Tea投递分列。未用Win32替身称Windows |
| 17／18 | 资源拒绝原无结构extent的RED→声明logical body与body已读0 GREEN；物理header24B单列 |
| 19／20 | decoder格式及退休control可能暴露旧内容RED→固定格式、capacity限制和清零GREEN；没有用户数据 |

受控密集对照均为500×200、32,000个run、每view 2,018,629B；两份view同时保留。5组×3次，完全同一benchmark源码，baseline包从f904942只读提取；当时本机Intel i7-9750H、Go1.27.4。结果中位数：

| codec-only每对画面 | f904942 | 当前owned路径 |
| --- | ---: | ---: |
| 分配B/op | 15,744,194 | 7,660,376 |
| 分配次数/op | 139 | 82 |
| ns/op | 73,850,033 | 71,088,609 |

分配下降 **51.34%**，主要去掉逐片body与整条raw重复；两份typed view加decoder实际记账 **7,643,506B**，仍在原8MiB内。该探针没有PTY／Model.Update／renderer／慢sink／输入分位数；表中时间不能当用户反馈改善或第9节性能验收，记账也不是实际堆／RSS／OS socket成本。wire字节未减少，未实现delta。

## 最终门禁

最终普通／race 各 **2,993 pass／2 Windows skip**，1,262个顶层通过，23个测试package通过、4个无测试package，零失败。普通189.973s、race202.534s、vet2.453s、module2.186s；918份Go／模块输入前后一致。产品500行、catalog generated均通过，339 designed/not_run保持。

完整检查先保留了Rust独立view探针的旧budget=0／缺Close失败，修正明确生命周期后定向通过；第二轮还抓到held-reader夹具未等待真实Read进入的启动竞争，补显式进入屏障、race连续20次通过，再完整重跑。本轮没有增加产品超时、放宽资源／身份断言或跳过用例。

四个Windows Go主程序／CLI／terminal／UI测试二进制交叉构建通过，没有Windows执行；psmux的102模块／累计patch与f904942逐项相同，复用其固定22角色及已有Win构建，不重复声称新Rust构建。最终产物大小／摘要、原失败与GREEN、完整门禁及源码指纹见[证据清单](2026-12-05-terminal-receive-budget-evidence/README.md)。

## 剩余范围

本轮闭合Go原始装配、转交和控制接收存储；完整Core／outbox／其余metadata、native copy buffer／overlay／scratch、实际堆／RSS／OS及共同饱和／公平性仍未全部闭合。第9节1／5会话、500×200、30分钟资源与≥1000输入分位数门禁继续保留，不能由微基准签收。

copy pointer1024仍不广播／不执行；512的policy off／external copy-command等限制、通用wheel／zoom、自动同步、C行delta与恢复、D完整Windows包／旧runtime更新回退继续推进。Windows实体input／IME／Ctrl+V／Enter、宿主右侧滚动条／慢写出、真实Agent、8小时默认shell闲置及Agent退出回原shell均待验；未宣称现场timeout／FREE→LINK已修。
