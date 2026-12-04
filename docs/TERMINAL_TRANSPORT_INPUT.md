# 终端传输 v2 输入：首条实际投递候选

权威为[ADR-0097](adr/0097-bounded-terminal-transport-and-independent-health.md)，公共信封沿[传输合同](TERMINAL_TRANSPORT.md)。本文固定首条 `text` 实际输入链，不缩减 ADR 的完整键盘／粘贴／鼠标目标。**生产入口、默认 Go Dial 和能力广播仍关闭；现有 Go 显式查看 API 仍只选择 base。** 隔离注册服务可选择 `input-receipt-v1` 验证原 Main／pane-writer，不能据此发布完整能力。

## 输入信封与准入

方向 client→backend，kind=2，逻辑 JSON ≤98,304 B，可按原64KiB物理记录分片。字段不得重复／多余；UTF8／canonical键规则沿通用结构预检。

```json
{"schema":1,"type":"input","request_id":3,"binding":"01010101010101010101010101010101","input_seq":1,"operation":"text","payload_b64":"YWJjDQ=="}
```

- request ID 参与该连接所有请求的严格单调顺序；与方向上的物理 message ID 是不同命名空间，不要求二者相等。
- input_seq 从1严格递增；合法接管的操作即使后来明确拒绝，也消耗此序号。重复、缺口、错误binding、非法schema均终止原binding；绝不再次写入。
- payload 为规范 padded base64，解码1..65,536 B的合法UTF8。允许文本本身包含NUL、ETX、Tab、CR与ESC，不套用禁止NUL的剪贴板规则；文本不重新解释为应用快捷键，不制造原始宿主键记录。
- 必须已协商输入回执且首屏已ACK。真实 Session／pane／backend／writer epoch 与原binding在 Main 执行前再次校验；当前候选尚不代替UI的Run／删除代次守卫。
- 固定32个未完成owner，编码合计256KiB；普通text最多30项、248KiB。其余2项／8KiB留给已接管手势的release/cancel；该路径尚未实现，普通text不能借用。超额发送违反接收credit并失败该binding，不增加补发队列。

当前接受的执行分支是原pane处于Passthrough、允许输入且未结束；复制／其他后端交互模式、floating focus或sync-input明确拒绝，不偷偷消费复制动作、改投浮窗或广播。后续统一key/paste/copy/pointer分支沿ADR-0088接入，完成各自真实模式及写入证据后才扩展支持范围。

## 分片期间的顺序与时钟

物理header确认Input后建立唯一paid assembly，再通知状态机记录首片前的request下界；完整payload验证前不执行native操作。分片间可完成control：ping／ACK可前进，后继checkpoint／订阅保留为有界描述，待输入完整后按request ID进入原Main。

完整输入的request ID必须高于首片前的下界、低于分片间第一条control的request ID；不能用control更新后的全局last_request错误拒绝早已开始的输入，也不能让后继capture越过它。原Main的稳定批次排序将这些v2输入及捕获置于同一顺序级别；不改变legacy输入自己的合同。

物理记录首字节启动5s无进展／10s累计时钟，`InputStart`只交接同一记录，不重置起点。逻辑输入30s截止点继承原首字节，reader和独立supervisor共用，插入control不续期。记录读入后，原操作3s覆盖排队／Main／native等待；分别报 `input-assembly-timeout`、`input-queue-timeout`、`input-main-timeout`、`input-native-timeout`。这些候选期限不证明Windows控制台API必然可取消。

## 实际投递与回执

Main在原有mode-aware文本路由前，预留一次完整native写所需的容量：`max(text_bytes,128)`（原Windows named-key／lone-ESC转换的空间），单块≤64KiB。该预付owner直接移交原queued payload，不重复收费；没有预付owner的第二次写被拒绝，不默默降级为另一次分配／投递。输入String和native副本同时存在时各自计费。

沿原 `input_operation::Text` 和同步错误观察调用，不另建writer、直接中断旁路或每输入任务。原pane-writer按FIFO处理payload及完成fence；Main通过单个结果通道交接Ticket，不等native I/O。完成凭据用固定通知唤醒既有连接writer／supervisor，不为每项创建等待线程。

Control回执均带原binding、request_id及input_seq：

| type | 语义 |
| --- | --- |
| received | Main已取得完整预付与原native队列接管凭据；不表示实际写完、Agent接受或可退回未完成credit |
| input_written | 原fence观察到实际pipe write／flush成功及queued_items；不表示Agent处理或屏幕显示 |
| input_rejected | 未投递用户文本的明确拒绝，reason为mode-refused、input-disabled、native-capacity、native-unsupported、resource-refused或expired；不等于传输断开 |

当前回执含queued_items（非written时为0）及reason（成功阶段为空）。输入owner须在最终拒绝／写入结果的原socket Write真正返回后才退休；received不退额度。native失败、无法证明的完成、同步handler错误或等待超时终止原binding并保留不确定结果，不允许后续输入从pong恢复权限。统一failed记录按既有脱敏格式报告阶段；调用方仍须保留原pending操作身份，不从缺失回执推导“没有发送”。

## 发送端信用仍须闭合的边界

当前实现的是receiver的固定owner／字节计数及原Write后退休，尚无正式Go输入sender或独立的peer信用归还通知。不能仅因客户端先读到最终结果，就假定服务端原Write已经返回；在30项饱和时提前复用一项会与旧owner重叠。阶段B必须接通可证明退休之后发布的有界累计credit（或同等、经实际探针证明的合同），同时验证发送端与接收端容量、原Write延迟返回、release预留及最终项可达，再启用完整输入能力。这里没有把receiver计数或单项／两项夹具当作端到端credit已完成。

## 取消、兼容与尚未完成

读半帧、错误身份、旧序号均不得获得native权限。关闭后尚未执行的Main请求重验closed／scope，不再执行；已经进入原native队列的工作可能迟到完成，实际payload／fence继续持有额度，不能因View退出或3s到期提前释放、重放或杀原shell。一个binding结束不撤销同pane其他连接。

普通legacy／compact路径不改线格式；未选择输入feature的v2连接在Input header拒绝。正常入口仍不注册v2，旧runtime更新／回退合同不变。新增预付字段在原writer中有固定metadata成本，完整资源计量仍需覆盖它，不把保留池归零称为整个进程归零。

剩余完整目标包括Go typed输入dispatcher、统一KeyEvent及真实模式编码、paste和相关Win32路径、copy／pointer／release预留、UI身份与取消／排空、yank／host事件、公平饱和、A2全池、自动视图推送、行delta、整包及Windows原生门禁。代码层或Unix PTY成功不证明用户Windows纯闲置／宿主冻结已经修复；不发布能力，不部署用户安装。
