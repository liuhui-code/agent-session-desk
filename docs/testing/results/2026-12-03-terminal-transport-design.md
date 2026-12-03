# 终端传输完整方案：设计核查记录

2026-12-03，起点 `077237a`。用户本轮要求确定方案并形成ADR；产物为[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)。**仅设计及文档核查，没有产品实现、性能复测、Windows连接、用户安装操作、推送或发布。** 既有updater、删除及compact提交保留。

## 决定与已有证据

接受后端唯一VT/history权威，单认证连接有界多路复用，可靠事件／输入回执与可替换视图分离；长度前缀小记录承载有界逻辑消息；完整checkpoint＋可见行替换delta，消费ACK／credit、有限worker和阶段期限。断线显式重连原目标，连接内正常基线缺口有限重同步；未知输入／副作用不重放。

当前实测数字均引用[077237a审查](2026-12-03-copy-frame-forwarding-review.md)：冻结copy约3s/6.09MB、500×200小更新约5.6MB/s、实际事件覆盖／重复、共享pane copy。**本轮没有产生新的运行结果，也没有把这些样本当Windows timeout根因。** 设计中的64KiB物理片段、2MiB逻辑视图、各队列/总池、阶段期限、80%流量下降及内存/延迟目标都是新候选的设计门槛，不是已测通过。

来源复核：Context7复用已解析 `/wezterm/wezterm`／`/tmux/tmux`；WezTerm索引回main通用CLI条目，不足以确认固定mux协议，继续依据[前轮21文件Git blob/SHA清单](2026-12-03-copy-frame-review-evidence/upstream-sources.json)。官方tmux control mode与xterm.js flowcontrol已重读；WezTerm固定sessionhandler公开页可读；本轮web对iTerm2 ByteBudget返回不可访问，沿前轮已归档官方固定blob，没有报告新下载核验。固定版本、文件位置、许可证与借鉴/未采纳边界见ADR第11节；没有上游源码迁入。

## 合同推演与设计修正

这是**设计走查，不是可执行产品测试通过**：

| 反例／竞争 | ADR约束 |
| --- | --- |
| 正常shell长期没有输出 | 无屏幕静默deadline；独立轻量control探测，普通无输出不要求全屏取样或推导Agent阻塞 |
| 完整画面接收很慢但仍有进展 | 首字节起的无进展、物理记录累计、逻辑消息总限分开；ACK回应预算到最后片写完才开始，避免发送中误报未回ACK |
| 只收一半header、恶意length、小对象膨胀 | 先检查24B头/64KiB记录及kind的逻辑预算，再组装/解码；先做结构/对象/容量收费，拒绝半消息授权 |
| view传输期间有clipboard/错误 | 逻辑通道分离，片段边界调度；可靠FIFO不得由普通画面替换，源event ID与每client delivery seq分开 |
| event ACK迟到/客户端关闭 | 有界队列计费、去重与不确定状态；不靠自动重发副作用或跨binding日志承诺OS exactly-once |
| 客户端刚接管event便归还额度 | 设计已分开received ACK与消费credit；payload已转移仍计客户端pending，直到host请求终结才归还，控制credit更新有预留槽避免死锁 |
| delta中间状态被覆盖 | 只对已ACK基线发一份在途更新；pane只记录最新候选，不囤delta链；Go接收层先形成完整Screen，TUI才可合并显示帧 |
| Resize/alternate-screen/copy页原点改变 | 新view epoch＋checkpoint；原epoch鼠标、链接与表单判定暂停；语义先稳定再恢复交互 |
| 新key/paste挤占release额度 | 32项/256KiB输入额度内保留2项/8KiB给已接受手势release/cancel；不同Run绝不补发旧release |
| 大回复／慢client／旧legacy并存 | 每client额度＋全局发送池／常驻View限制；legacy不能绕过计费，拒绝资源不足而不截断其旧帧；慢client不阻塞PTY parser或其他View |
| UI/metadata没更新却socket正常 | 不以旧观察生成transport failed；FREE?/SYNC与LINK分开，heartbeat不能刷新metadata时间或授予待办权限 |
| 原shell仍活，view确实断线 | 只读保存原身份和最后观察；重连需Manager/后端重新验证，不能用新连接重放 uncertain输入或自动新建Run |
| 删除同时有晚到checkpoint／ACK | 持久删除标记＋generation/binding/pane epoch屏障；无论画面是否有效都不能复活已删Session或旧Run |

设计已明确：控制ACK等小记录可在view片段间传输，但TCP/OS write不可抢占；如果固定片段＋credit在Windows仍证明控制延迟不达标，另评估独立控制连接。没有用“逻辑分通道”假称彻底消除了物理队头阻塞。

## 预算算术及文档检查

核查项：24B头字段总长；最大物理payload=65,536−24=65,512 B；2MiB逻辑视图需33片，物理头额外792 B，**旧v1含LF的2MiB线限制不变，新v2分别限制物理记录与逻辑消息**；64KiB文本base64=87,384 B，96KiB逻辑消息尚余10,920 B给元数据，编码器仍须验证实际总长；输入保留槽与控制终止预留不得在额度之外增长。

文档／源码行数／catalog的实际输出保存在[design-evidence](2026-12-03-terminal-transport-design-evidence/)。检查不执行产品／Windows测试，339设计目录执行状态保持。没有产品代码变化，本轮不重跑全量Go／race／交叉构建；前轮结果不重复计为本轮通过。

初次`check --generated`因新增ADR-0097尚未进入派生COVERAGE而报stale；按既有工具render后复查。派生变更仅ADR计数96→97与该ADR零引用行；没有修改case JSON、TC ID、339条设计状态或虚构执行覆盖。

## 未完成与实施门禁

ADR阶段A兼容优化与结构诊断、B v2基础协议／事件／health、C行delta、D Windows完整候选均**未实现／未运行**。实施前将JSON schema、固定二进制头/golden与旧source明确unsupported复验一起提交，不能只看设计串字面就宣称兼容已成立。每阶段RED/GREEN和原始日志独立保存，产品源文件≤500物理行。

Windows无Agent纯默认shell长时闲置、Agent退出回同一shell、实体输入/host scrollbar/clipboard、慢输出和固定新runtime原生门禁继续单列。8小时闲置、正常sink延迟及内存/流量门槛都是待验；任一失败继续归因，不通过抬限／忽略失败或把设计接受写成已修复。只发布完整且通过门禁的runtime profile，现有程序单独更新／回退拒绝边界保持。
