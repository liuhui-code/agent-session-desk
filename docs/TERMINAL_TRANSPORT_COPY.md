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
