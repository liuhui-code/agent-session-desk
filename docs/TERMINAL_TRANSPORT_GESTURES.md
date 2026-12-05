# 终端传输：手势释放的原生预留合同

依据[ADR-0097 §4.20](adr/0097-bounded-terminal-transport-and-independent-health.md#420-释放预留必须覆盖后续准入层)。本页是已实现原生候选与下一段接入约束，没有定义或公布一个已可用的mouse wire feature。旧legacy／compact及默认Dial保持。

## owner与取得时点

未来接入层须在真正投递press前取得释放owner。其scope由已验证binding的16B身份、非零press request／gesture ID及0..2按钮组成；原writer的Arc身份和epoch由后端给定，不接受客户端PID或raw Win32记录。Scope只绑定资源，不能替代原Client、Session/Run／删除代次及模式／坐标检查。

一次原生预留包含：

| 对象 | 成本与规则 |
| --- | --- |
| 完成回执 | 原tracker最多32项中的一项；reserve时不取prefix，activate时才确定本操作的before；旧/新ticket不能互换 |
| native动作 | 2×128 B、实际Tracked metadata及共享2 KiB工作区；与普通输入共用原64项／256 KiB native上限，已占用部分不被普通输入借用 |
| 原模式查询 | 原队列上的1个Job／Ticket及其metadata，提前占native额度；真实release才排队，仍守原PID／2s鲜度，没有自动重查 |
| Main | 原4项普通gate保持，专用全局8项（4 View×目标2手势）token不能clone／借给普通操作；当前尚未接入实际wire请求构造 |
| 未来帧／metadata | 4096 B实体buffer＋4 KiB未来Input／Request等metadata，共8 KiB共享owner，计共同32 MiB；只能移动一次。它不扩大每连接两项／8 KiB编码保留 |

任一取得失败整体回滚，尚不发送终端输入。当前原生API只守全局8上限；每binding最多2、每个真实press只取得一份、普通输入不能利用释放通道，均须接入层另验。

## 实际原生API

`PaneInputSink.reserve_mouse_release(scope,pid,wake)`要求原writer identity已建立且没有尚未结束的输入scope。它预付所有上述owner；未用drop不写输入，不代表Agent已按下或已松开。

真实release接管后，接入层移动一次`take_protocol`及`take_main`的owner，再用原writer的`query_mouse_release`排队已付的原模式查询。查询不能插入一个尚未完成构造的输入scope，不能用None／过期值虚构模式。`mode()`只返回实际查询结果；已知原tracker／native failure必须优先保留，不因同时过期改写首因。

模式完成且新鲜、原scope仍有效后，`begin_mouse_release`激活已付回执和payload；原helper／native job沿原FIFO，`finish_text_delivery`原fence证明真实结果。期间完成的其他输入不增加这次release的queued_items。返回状态不代表Agent读取／执行、用户批准或宿主显示。

关闭、原epoch／writer更换、scope不符或同一owner再次取用均拒绝。对已开始API，取消或drop不能承诺终止；原Job保留实际native额度直到返回。unused部分可退还，但不能把退还写成已发送release，也不能借新的binding重放。

## 当前边界与下一段接入

当前代码具备上述原生预付／查询／激活／原fence及专用Main token；`transport_endpoint_rpc`的原普通调用已统一用同一4项gate，普通request的许可类型保留在有界owner中。专用token尚未被真实release的RPC构造消费，Protocol buffer也没有代替当前receiver分配，不能把独立原生探针拼成完整终端交互。

Go两项释放owner、编码buffer、receiver／parser与Input元数据、真实手势表、模式策略、坐标／几何变更、末项顺序及UI本地generation还须接通；收到真实up但不能确证投递时按原不确定性处理，不自动注入mouseup或其他按钮。copy释放可能触发yank，必须联同可靠事件／host单次副作用完成。

没有新增轮询、线程或驻留进程，没有改变2 MiB记录、普通action或native chunk上限。配额账不是OS heap／RSS验收；Windows实际模式、API、PID生存期、全局console锁与原生长闲置仍待验。[执行范围与RED／GREEN](testing/results/2026-12-05-terminal-mouse-release-reservations.md)单列，不改变339目录执行状态。

## 2026-12-05：Connection／程序鼠标接入候选

后续[执行记录](testing/results/2026-12-05-terminal-connection-and-mouse.md)已接Go释放编码、严格mouse schema、每binding两项真实手势表、固定Ingress／Input metadata和实际release Main请求；上文“尚未接通”描述的是`886e811`之前的原生预留阶段，不是本轮完成声明。

`program-mouse-v1`只由隔离测试入口公布，正常runtime／默认Dial不选择；只覆盖程序鼠标。Go在press前取得4KiB未来帧和operation owner，后端press前取得原native释放owner；真正up才移动专用Main token及原模式查询，不发送重复、猜测或补发的输入。完整copy pointer／yank、可靠host、共同预算／公平性和Windows门禁仍开放。

实际Unix PTY核对SGR六类事件及legacy／UTF8，UTF8含500×200的499,199坐标；Go真实协议peer在30项普通输入与满8MiB预算下仍接收单次release。后端额度探针在press退休后及release解析后的接管处达到32MiB，普通drag拒绝，release完成；原生预付对象随后释放，因此不声称额度全程占满或实际RSS达到32MiB。Windows非SGR及带modifier的record bypass当前明确拒绝；原combined route是否重复、console mode和实机长闲置均未签收。
