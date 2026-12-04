# 终端可靠事件合同（schema 1）

细化[ADR-0097](adr/0097-bounded-terminal-transport-and-independent-health.md)第4／6节。当前开始逐条接通原生来源、服务与Go消费，不是完整event-v1或生产启用声明；正常runtime保持不注册v2。逻辑信封、单次输入、身份和2MiB view限额不变。

## 订阅与来源

初版在首个完整checkpoint后接管订阅：Control `event_subscribe`含`schema=1,type,request_id,binding,program_clipboard=true`；只有原Main校验当前native scope并安装真实来源后，才回复`event_subscription`，含相同schema／request／binding及`enabled`布尔值。订阅只请求接收intent，不授予系统剪贴板、批准、应答或任意命令权限。关闭binding取消该订阅，未消费事项不跨binding重放。

每binding最多一个安装中的订阅及一个已启用订阅；重复启用违反控制顺序。后端策略关闭时回复enabled=false且不安装来源，可在策略允许后以新request_id沿原binding重试，不要求重建shell或连接。已安装来源随实际set-clipboard策略暂停／恢复；策略更新与来源发布串行，更新返回后不再发布被禁来源。更新前已排队的事件仍须在host执行前重新检查客户端策略。初版没有独立取消订阅命令，关闭binding取消；Go程序来源API已接通，UI与其他来源尚未完成。Go重复调用已成功的订阅在本地返回，不发送重复启用。

来源必须是原live VT在OSC52解析完成时观察到的写请求，不能从可替换frame、旧滚动历史或可见文字猜测。程序来源遵守实际`set-clipboard`策略；无订阅不建立无界历史。copy snapshot不复制活动observer，parser重建保留原live来源；respawn的新writer不得继承旧来源。旧parser／legacy最新值槽和旧客户端行为保持，跨旧客户端的全局OS恰好一次不作承诺。

## Clipboard intent

kind=Event，完整JSON必填字段：`schema=1,type="clipboard",binding,backend_epoch,pane_epoch,event_id,delivery_seq,source,audience,request_id,selector,text_b64`。三个epoch／binding是经认证绑定的canonical非零16B hex；payload本身不授予Session／Run／删除代次权限。selector为长度0～8的ASCII串，只含`cpqs01234567`，保存实际来源选择器；客户端适配器可拒绝不支持的选择器，不能从文字推导或改写为批准请求。

`program_osc52`只配`pane_subscribers`且request_id=0。显式yank后续须配`user_yank`／`origin_binding`及原已接受request_id，只交原发起者；来源未接通前不得伪造该类别。源event_id单调且属于实际writer生命周期；delivery_seq在每连接从1连续递增，不因未订阅其他人的事件产生缺口。两者都溢出即停止原范围，不回绕。

`text_b64`为规范base64的UTF8文本，解码≤64KiB、无NUL。整条逻辑Event≤96KiB，物理记录仍≤64KiB；事件头消息分片完成前不开始另一事件，小control／view可公平调度。完整校验scope、schema、长度和容量后才接管，不让原始OSC52／OSC8穿透宿主，也不执行剪贴板查询。

原OSC52来源可沿固定后端兼容地容忍ASCII空白与无padding的2／3符号尾块；出现padding时必须完整且尾位合法，拒绝混合／半padding、非法UTF8及NUL。在线Event重新编码为规范base64，不沿用原始未校验字节。固定psmux的on／external均可转发程序意图，只有on写入其旧paste buffer；本候选保持该已存在区别，不将external说成与原生tmux完全相同。

## 接管与消费额度

Control `event_received`／`event_consumed`各含`schema=1,type,request_id,binding,delivery_seq`；原控制请求序号和身份规则不变。这是同连接单调累计回执，不能确认未发送的未来序列；重复旧回执不重复归还额度。

received只证明客户端进入有界pending；不能释放端到端事件额度。consumed表示host请求已发送、明确拒绝／失败或取消，不证明OS接受，不能报exactly-once。额度须同时等原Write真正返回，不能因早到ACK／consume就归还仍在途的工作。每连接最多64项、编码合计256KiB，发送未消费同样计费；预留终止控制记录与独立健康额度，源payload／编码buffer计共同池，先租容量再分配。一个慢consumer只失败其binding，不暂停PTY、杀shell或静默丢最旧事件。

客户端按delivery_seq接管／去重，重复只回执而不重复host动作；明确缺口／错scope／损坏终止原View，不能从最新画面补造事件。host调用及本地Session／Run、删除／焦点代次和策略必须在真实执行前重验；仅有事件文本、订阅、received、pong都不够。首帧／订阅尚未确认时不执行host动作，metadata或绘制不续事件权限。

## Go显式消费API与本地结果

`PSMuxV2View.SubscribeProgramClipboard(ctx)`只订阅程序意图，成功须同时等真实确认与原Write退出；未订阅时的Event在header拒绝，不先分配正文。`NextEvent(ctx)`为一个有序消费者交付`ClipboardEvent`，Header含原认证scope／source／audience／selector／序号，Text借用不可变存储。调用方每次成功Retain对应一次Release；Release不是消费，不发送consumed。调试格式仅输出结构计数，不输出payload。

`ConsumeEvent(ctx, owner, disposition)`只接受已交付的本binding owner和四类明确本地结果：EventRequestSent、EventRejected、EventFailed、EventCancelled。它不调用剪贴板、不代表OS接受；后续项先完成时保留结果，累计前缀须等前项也完成才前进。函数等消费回执的实际Write完成；等待超时不撤销已记录结果，调用方可用同结果等待，不得据此重复host动作。关闭撤销后续交互，持有的只读owner仍按引用存活。

typed事件owner与view共享原8MiB预算，不增加另一份8MiB额度；wire容量、decode buffer和不可变文本同时收费。固定64项／编码256KiB另约束可靠队列，解码预算不能替代该协议credit。关闭／已完成消费只释放队列引用，调用方仍持有的owner继续计费。队列／控制节点及所有暂存的完整A2计费、进程RSS和Windows资源门禁仍未完成。

source/delivery重复交付补接管／消费累计回执，不再次交付host；每类回执仅一个保留owner，未开始值可以合并，开始后保持不可变。最近64项保留source与delivery序号对，更旧仅接受可由最早已知source顺序证明的前缀；身份错配／缺口终止binding。不存正文摘要或无限ID集合。回执需求自身用有界标量代次，原Write退出才退休该代次，防止写出中的重复需求被误当成已确认。

程序来源的Go API仍为未注册候选，不代替UI本地Session/Run／删除／焦点代次重验或真实host写入器；user_yank尚未接通，解码器明确拒绝该来源。Go peer校验与监督中的终止错误在观察的同一状态锁提交，worker清理不能先覆盖首因；本地合法请求拒绝／消费等待取消不升级成整条流失败。

## 实施门禁

必须有同一真实pane的OSC52、同批多事件与复制冻结、scope／重建／关闭、received不释放／consumed释放、重复／未来ACK、消息分片及慢消费者双client回归。Go显式API、真实host串行适配器与本地代次分别验收；替身不调用OS剪贴板。所有来源／队列／信用和旧client兼容闭合前，不公布完整base或关闭Windows现场门禁。
