# 终端传输v2：复制状态候选

沿[ADR-0097第4.18节](adr/0097-bounded-terminal-transport-and-independent-health.md#418-有序复制状态操作及副作用边界)，复用[输入合同](TERMINAL_TRANSPORT_INPUT.md)与[状态重建屏障](TERMINAL_TRANSPORT_VIEWPORT.md)。这是有限状态API，不是复制键位、yank、通用滚轮或完整Connection；正常Dial／runtime入口保持关闭。

## 能力与动作

`copy-state-v1`是bit128、要求base及input-receipt；规范feature顺序接在viewport后。内部mask使用16位，线上始终字符串。OpenPSMuxV2CopyState选择base＋input-receipt＋copy-state，并只在对方实际offer viewport时一并选择已实现的viewport；不自动启用delta。

Input公共字段仍为schema=1、type=input、request_id、binding、input_seq、operation、payload_b64；copy操作另必须有view_epoch／view_seq及copy_action。每个动作只允许表中参数；所有列出的参数都必填，null不表示缺省，其他参数一律拒绝。

| copy_action | 参数与payload | 实际权威 |
| --- | --- | --- |
| enter／exit | 无专属参数；payload为空 | 原copy_mode进入／退出；exit需正在复制 |
| move | copy_dx（−500..500）、copy_dy（−200..200）；payload为空 | 原复制光标及边界滚动 |
| anchor／clear／rectangle／select-line | 无专属参数；payload为空 | 原选区／矩形／整行状态 |
| scroll | copy_lines=1..200、copy_up=bool；payload为空 | 当前copy历史，不向子程序发送滚轮 |
| page | copy_up=bool；payload为空 | 原整页滚动 |
| search | copy_forward=bool；payload为非空、至多64KiB UTF8的标准base64 | 原历史搜索，文字原样作为查询，不解释命令 |
| search-next／search-previous | 无专属参数；payload为空 | 原搜索结果导航，无匹配可合法不改变状态 |

enter允许普通终端或原复制状态，exit允许原copy及其prompt，其余操作需普通CopyMode；sync-input／floating focus等不明确目标状态安全拒绝。原身份仍须经当前backend／writer／pane校验，不能因copy是阅读功能省略绑定。

```json
{"schema":1,"type":"input","request_id":3,"binding":"01010101010101010101010101010101","input_seq":1,"operation":"copy","payload_b64":"","view_epoch":1,"view_seq":1,"copy_action":"scroll","copy_lines":6,"copy_up":true}
```

不允许resize的cols／rows混入copy，其他input也不能带copy_action或copy参数；不接受yank、任意send-keys -X、copy-pipe或raw Win32记录。

## 结果及消费

成功控制消息字段全部必填，不带输入字节结果或查询正文：

```json
{"schema":1,"type":"copy_state_result","request_id":3,"input_seq":1,"binding":"01010101010101010101010101010101","cols":120,"rows":32,"copy_mode":true,"scroll_offset":6}
```

cols=1..500、rows=1..200；offset是原parser实际scrollback，copy为原mode是否处于copy。结果是原语已执行，允许光标被边界夹住／搜索无匹配等无变化，不表示Agent输入、最终副作用或宿主显示。其他客户端之后仍可改变共享状态，下一完整画面才是下一个基线，结果不是状态租约。

安全拒绝沿input_rejected及原有限reason（如mode-refused、resource-refused、expired）；known parser／scope／状态错误终止原binding。三者均不自动重发或换目标。input_written／received及viewport_result不能冒充copy结果，重复／错配结果拒绝；已知applied保留，即使信用后续缺失也不伪装成未执行。

同一原输入seq／32项／256KiB信用、release保留及原Main配额保持。copy必须等同连接前序native结果明确后才执行。接管起旧基线暂停；最终结果、累计信用及原本地Write结束后允许一次checkpoint，强制新epoch，应用并ACK后恢复。尚未开始的本地取消可以恢复原基线；已开始而取消仍不确定。DrainInputs观察原操作，不改变上述顺序、不重放。

## 覆盖边界

copy-state直接调用原复制引擎，无CLI／绑定求值；原进出复制hook及legacy广播沿原Main处理。保留共享pane状态，不宣告每View独立浏览。通用pane wheel仍须由后端按当前前台模式选择TUI／历史；程序鼠标、copy键绑定／prompt及yank／host可靠副作用另验，不能静默退回旧通道执行同一操作。

候选每个状态操作后全checkpoint，会增加高频动作往返；行delta与安全合并仍属C必验内容。原native copy snapshot和搜索临时分配属于原生进程资源，尚不等同额外传输池已完整计费。真实Windows、Main/parser停滞隔离、完整UI及整体资源门禁仍开放。[实际证据](testing/results/2026-12-05-terminal-copy-state.md)单列，不连接或修改用户会话、不推送发布。

## 交互与手势身份（仅显式隔离候选）

`copy-interaction-v1`（512）另要求copy-state。`text`的payload为非空、至多64KiB UTF8；`key`只允许现有canonical token（如Enter／BTab），不解释CLI。两类仍进入原复制／Search／Goto引擎，结果增加必填`yank_event_id`（0为无yank），非零须与原request的origin_binding可靠事件匹配，才能进入已有host权限链。clipboard-off已按ADR-0097 §4.35分离本地交互与host投递：负订阅完整观察后可导航／搜索／本地选区，不生成host yank；on而未订阅仍拒绝。外部copy-command和任意绑定的其余保守限制见§4.25，不能当作完整键盘体验。

`copy-pointer-v1`（1024）额外依赖512；原Main、Go专用入口、显式候选Backend及Connection／UI已接通，**正常runtime不广播／不接受1024，默认selector关闭**。实际提供能力、当前身份与未来额度共同决定执行权限：

| 动作 | 附加字段／边界 |
| --- | --- |
| pointer-down | copy_gesture=request_id且非零；copy_x=0..499、copy_y=0..199 |
| drag-begin | 同上手势；copy_dx=0..499、copy_dy=0..199为真实anchor；copy_x=−500..499、copy_y=−200..199为当前格 |
| pointer-drag／pointer-up | 非零copy_gesture<request_id，严格引用原手势；同上signed当前格 |

这些动作payload为空，不混入copy_lines／up／forward或键盘文字；非pointer及非copy输入禁止copy_gesture，null／小数／零／未来gesture拒绝。实际尺寸、原View基线及手势当前状态仍须由后端重验；单个语法上合法ID不证明Session／Run／删除代次或原选择权限。

`pointer-cancel`沿同一未发布1024能力，以原G、0/0格和空payload退休本连接预付owner。只能在原press的Write/applied/credit后接管；与真实up共用唯一未来帧，二者不能各发送一次。它不执行鼠标helper、yank、Escape或共享选区清理；peer已改变authority时仍只退休自己的owner。UI纯取消、键／paste／resize／wheel与切Tab先排入同一FIFO，hard删除／断连由close撤权，不给新Run补发。详情见[取消验证](testing/results/2026-12-05-terminal-copy-cancel.md)。

Go先取得4096B未来release帧、descriptor／signal与未来origin，再允许真实松开填入一次原gesture和signed格；原普通额度满仍不抢新帧／origin。真实最后drag与原FIFO保持，up沿原native语义读取已显示的drag endpoint，不人为补一个motion。未收到真实松开、撤销或删除时不得合成pointer-up。native Main先保留未来yank、临时提取与protected Main，up再次核对手势自己的authority；见[候选实际记录](testing/results/2026-12-05-terminal-copy-pointer.md)。

## 未来事件额度（已接原Main候选）

当当前host策略及可信订阅允许投递时，后端Source可先为原binding取得一个不可clone的未来yank owner，含文本与编码frame的原池租约；真实up才用后继request ID发布。opaque队列凭据与整数gesture分别核对，其他队列相同ID不能使用。预留占原64项／256KiB，action仍最多96KiB；未发生不发事件、不花source／delivery序号。取消只退休该owner，不生成up、yank或重入State。

writer取得一次预付frame owner后按原规范编码／分片，不能先归还额度再重新申请。普通program事件和无预留键盘yank不使用未来槽。真实press已在原Main生成owner；原临时提取／Context和Main准入均先付费，取消或空click不发事件。新的press／有序非pointer操作、显式pointer-cancel和关闭退休旧owner；纯UI取消已通过原FIFO接入，完整B验收仍待其余交互／资源／公平性。

Go在订阅前从原8MiB预付1MiB接收窗口，覆盖64／256KiB队列与一项最大准入候选，raw／typed在同一窗口处理；Core另从原额内预付16KiB给四类control进展。只分配小metadata，正文按声明创建；不是提高总额或实际空闲RSS。父额度一直覆盖原reader和存活子owner，不能早退。见ADR-0097 §4.32及其双满／负控证据。

## 共享copy状态撤权

v2当前copy状态／键盘命令还复核原Main的内部authority stamp。另一个原生客户端／旧CONTROL、prompt、鼠标或copy重入改变共享上下文后，旧完整view不得继续操作，即使visible坐标已恢复。已知`mode-stale`不会终止连接；原信用退休后须重新checkpoint并ACK，再接收用户的新操作。stamp不在wire上传输，不修改legacy表示或放宽Session／pane／writer身份；只读capture和冻结页底层输出不自动撤权。

authority是活动AppState的保守上下文代次，不随CopyModeState停放／恢复。当前pointer owner另存自己的stamp；新view不能把被peer修改过的旧gesture重新授权，真实后端已覆盖同坐标ABA。见[authority记录](testing/results/2026-12-05-terminal-copy-authority.md)与[手势接入](testing/results/2026-12-05-terminal-copy-pointer.md)。

配置绑定与非空copy-command按实际效果准入，含Shift token分类、Command clone预付、inline hook拒绝及策略ABA；边界与兼容矩阵见[复制配置合同](TERMINAL_TRANSPORT_COPY_POLICY.md)。

## Clipboard关闭与策略代次

正常候选在off下保留原copy导航／prompt／鼠标及本地paste buffer，宿主yank结果为0，legacy系统调用和外部出口继续被scope抑制。完整负订阅观察与“没有host consumer”不同；后者仍明确拒绝。off手势不占native future-event槽，但仍先付原release/Main/提取资源，不能在up临时授予host。策略变更使旧copy stamp失效，包括off/on ABA；新view不能恢复旧press。见[实际验证](testing/results/2026-12-05-terminal-copy-policy.md)。
