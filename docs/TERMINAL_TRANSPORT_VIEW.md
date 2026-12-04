# v2 完整视图 schema 与保留容量

本合同细化[ADR-0097](adr/0097-bounded-terminal-transport-and-independent-health.md)，信封及通用结构政策分别沿[传输合同](TERMINAL_TRANSPORT.md)、[JSON预检](TERMINAL_TRANSPORT_JSON.md)。当前typed解码已用于[真实native服务候选](testing/results/2026-12-04-terminal-stateful-binding-service.md)的同连接checkpoint；**仅测试注册入口，默认产品连接／runtime／v2能力未启用**。本文本身不是完整control／input／event schema、delta应用器或输入授权，显式消费ACK合同另见[绑定](TERMINAL_TRANSPORT_BINDING.md)。

## 视图 schema 1

仅kind=4的完整逻辑payload可进入本解码。长度≤2MiB，完整UTF-8对象；canonical键、无重复、深度／字段／行／run限制沿JSON政策。根字段只允许下表，未知字段拒绝；Row、Run及下述复制子对象同样白名单，不用通用DOM反序列化。允许字段顺序与JSON空白改变。

| 字段 | 类型与含义 |
| --- | --- |
| `schema` | 必填整数1；浮点、指数、负数不作为整数别名 |
| `type` | 必填字面字符串`checkpoint`或`delta` |
| `binding,backend_epoch,pane_epoch` | 必填，各32个小写hex字符、非全零，不接受转义别名；解码为16B并逐项匹配已认证绑定的预期值 |
| `session_name,pane_id` | 必填；后端稳定session键为非空≤256B、无控制字符的原文UTF-8字符串，不接受转义身份别名；pane为u64，0可合法；均精确匹配绑定原目标，session键不是用户显示名称或ASD逻辑Session/Run授权 |
| `view_epoch,seq,base_seq` | 必填u64；前两者非零；checkpoint的base=0，delta满足0<base<seq。与本地已应用基线的进一步比较属于接收状态机 |
| `cols,rows` | 必填整数，1..500／1..200 |
| `cursor_row,cursor_col,hide_cursor,cursor_shape` | 必填整数、整数、bool、整数；row<rows，col≤cols（保留native待wrap的一格外状态），shape=0..6或255；255保留固定psmux的CURSOR_SHAPE_UNSET，表示未观察到子程序DECSCUSR，不向宿主发形状覆盖。不得归一为显式default=0，其他值拒绝 |
| `alternate_screen,wants_mouse,copy_mode,scroll_offset` | 必填bool／bool／bool／u64；来自同一次后端一致捕获，不由客户端猜终端模式 |
| `rows_v2` | checkpoint必填且delta禁止；恰好rows个对象，每个仅含必填`runs`数组，顺序为物理行号 |
| `changes` | delta必填且checkpoint禁止；0..rows个对象，每个必填`row,runs`，row在本尺寸内且无重复；完整替换对应行，不是逐cell编辑 |
| `status_message` | 可选≤64KiB无控制字符的UTF-8字符串；不作为终端控制序列执行 |
| `status_label,status_cursor` | 可选且必须同时出现；仅copy_mode、status存在时有效，UTF-8解码后byte边界，0≤label≤cursor≤status字节数 |
| `selection` | 可省略／null；否则仅copy_mode可用，必填`start_row,start_col,end_row,end_col,mode`；坐标在视口内，start_row≤end_row，mode为`char,line,rect` |
| `copy_cursor` | 可省略／null；否则仅copy_mode，必填u16 `row,col`。保留旧resize语义：超出当前视口的可选caret隐藏，不丢合法搜索提示 |
| `copy_hl` | 可选数组，每项恰好4个整数`[row,start,end,kind]`，坐标在视口内、start≤end、kind=0..3；条数≤cols×rows×4；非空仅copy_mode允许 |

checkpoint与delta都包含完整的标量／模式／复制元数据；可选字段缺省代表该消息的空状态，**不是沿用旧值**。只有行集合采用delta。这里验证语法和消息内部一致性，不验证seq已经应用、不ACK、不重排、不把另一尺寸／epoch的行拼到旧屏幕；阶段C须在此基础上实现原子状态应用。

每个run必填`text,fg,bg,flags,width`，可选`link,ul,ulc`。text无Unicode控制字符，width为0..cols的整数；非空text不可width=0；本行run数量≤cols、宽度之和≤cols。使用后端真实格宽，不按rune数推断或重新测量组合字／宽字。

flags=0..255原样保留；ul=0..5，缺省0。颜色为`default`、`idx:0..255`或`rgb:R,G,B`（分量0..255），解码后保留为uint32：default=0、indexed=`0x01000000|index`、RGB=`0x02000000|(R<<16)|(G<<8)|B`。ulc缺省default。保留元数据不代表当前UI已渲染所有上游属性。

link缺省／null为无明确链接；字符串为明确目标。沿旧`boundLinks`合同：每目标4096B、全消息64KiB、无控制字符，超过或非法时保留`HasLink=true, Link=""`，不回退为猜测显示文字。URI是否允许、Markdown文件／路径、原Session/Run、陈旧点击与外部编辑器校验继续在原打开链路完成；解码本身不打开任何文件或转发OSC8。

## 先收费、后分配

`DecodeView(payload, expectedScope, budget)`先用固定深度／span及至多200个行计划借用扫描；完整schema、类型、身份和容量规划全部通过，才向共享`ViewBudget`取得额度。不能用客户端自报的Session/Run代替Manager和后端认证绑定；绑定生成与实际端点尚未实现。

通用`InspectJSON`保持原8MiB结构报价；typed路径仅在该私有入口换为具体容量计划，**不放宽2MiB、深度或集合上限**。计费为：

```text
sizeof(DecodedView)
+ len(不可变wire字符串owner)
+ 2 × 所有保留转义字符串的解码字节
+ rowCount × sizeof(ViewRow)
+ runCount × sizeof(ViewRun)
+ highlightCount × sizeof(ViewHighlight)
```

行、run和highlight数组一次精确分配；run使用共享flat数组，各row切片限制cap，不逐run分配字符串／指针／map。未转义文本／链接借用自有wire字符串；转义值进入一个精确大小arena，再形成不可变字符串。临时arena与最终字符串的重叠按两份计费，arena保留到owner释放；不使用unsafe字符串别名。`unsafe.Sizeof`仅作当前目标ABI结构大小计算，无unsafe内存操作。

预算8MiB覆盖同一接收View仍存活的新旧owner总和；释放最后引用才归还额度。`Retain/Release`显式管理，关闭budget禁止新owner但不破坏已有只读末帧。所有借用Header字符串、Rows/Runs、Highlights都必须在持有owner期间使用且不修改；不得把裸slice／string带出owner生命周期后仍声称额度已归还。产品UI投影／缓存的接入和引用保留仍需后续端到端验证。

计费是可解释的保留容量，不是RSS硬帽：Go分配器size class、GC、栈、socket和输入组装buffer另测；记录组装仍守独立2MiB，调用者临时输入不在该owner计费里。不得把B/op或额度合计作为Windows工作集结果。

## 完整记录组合及边界

`ViewDecoder`使用实际24B信封／两组装槽；完整view调用上述typed解码，不先过会误拒密集画面的通用DOM报价。成功仅返回owner及kind/message ID，不再把组装payload一同留给调用者。非view消息仍只有原JSON结构预检，**不能直接进入未完成的业务handler**。

任一结构／schema／身份／容量失败清两组装槽、单向封闭该decoder，后续调用不读新字节。最后成功owner仍可只读呈现；关闭／删除／新Run的本地代次和input drain仍需endpoint执行。正常完整记录边界EOF、半header／body和错offset沿已有分型；本模块无新timer、后台轮询、PTY输入、clipboard或文件副作用。

早期容量证据见[typed报告](testing/results/2026-12-04-terminal-typed-views.md)，后续[生成链](testing/results/2026-12-04-terminal-native-checkpoint-producer.md)及[stateful服务](testing/results/2026-12-04-terminal-stateful-binding-service.md)分别验证native捕获与测试入口的原认证bind／显式view ACK。完整生产注册、input/event/health、整体消费credit／调度、UI owner／本地代次、ACKed delta及Windows全包仍未完成；不能由合成或Unix测试推导Windows验收。
