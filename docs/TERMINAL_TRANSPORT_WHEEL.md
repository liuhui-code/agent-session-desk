# 有序语义滚轮（ADR-0097，隔离候选）

`wheel-v1`为bit2048，依赖base、input-receipt、copy-state与program-mouse。它不授权原始Win32记录、自动Enter、方向键或未协商的alternate-scroll。正常runtime支持mask和默认入口均未启用该能力；旧runtime不收到这种Input，不在失败后经legacy重发。

## 线上合同

Input沿原`request_id/input_seq/binding`、完整分片／额度和`view_epoch/view_seq`。`operation=wheel`、空payload，复用严格mouse对象，但action只允许wheel-up/down，button=3，gesture=0，保留0..7修饰键与真实0基格坐标。不能混入copy、resize或文字字段。它是可能改变历史视图的有序操作，等待前序真实完成，后续输入等待结果、新checkpoint及ACK；不能用旧格命中新页。

原Main复核Session/pane/writer scope、实际尺寸、copy／页原点／alternate grid与copy authority。短parser读取在Shared锁外，不能与持parser的OSC52回调反向取锁。模式在原Main决定，不由Go猜进程名称或Agent画面。

| 当前真实模式 | 行为与证据 |
| --- | --- |
| copy／search／goto | 调用原copy滚轮分支，返回实际copy／offset，未写PTY |
| 普通live、无程序鼠标模式 | 遵循scroll-enter-copy-mode和原3行步长，正常向上进入历史，向下到底退出；direct scroll保留原配置。不会为more.com或未知前台程序制造Enter |
| VT明确请求鼠标／alternate或已观察record mode | 经原mouse编码／native队列／完成fence，只有实际Written才报告native_written=true；不支持的格式／模式按原明确拒绝或mode-ignored，不临时换路线 |
| modified history wheel | 没有可移植映射，mode-ignored，保留修饰信息，不剥掉后当普通滚轮 |
| alternate但未请求可表达的鼠标报告 | mode-ignored，不捏造DECSET1007协商或方向键 |
| 旧基线／已删除或换Run | 拒绝，不能通过轮转／重连恢复旧权限 |

新策略以明确终端模式为权威，不复用legacy的前台程序名／mouse_proto_owner猜测。普通PowerShell／PSReadLine是否留下鼠标模式、Win32 record-only／修改键、原宿主滚动条及ConPTY行为仍须Windows验收；`program-mouse-v1`的既有原生限制不因新增wheel消失。

## 结果、信用与UI

唯一`wheel_result`携带schema/type/request_id/input_seq/binding、实际cols/rows/copy_mode/scroll_offset及`native_written/queued_items`。历史状态只能false/0；原生完成只能true/正数且copy_mode=false，并必须有原received。另一类结果不能代替它，重复／错序／错目标终止原binding；input_written不能单独冒充轮转结果。

原生无报告可返回mode-ignored，容量／模式拒绝仍有原input_credit；不强装成功写入。额度和descriptor继续沿原8MiB／32MiB／30+2槽与控制进展池，不新增worker或无界队列。UI保留修饰键并串行派发，old Scroll仅无修饰fallback；旧协议不能表达的修改滚轮明确拒绝，保持连接。切Run／删除和纯copy手势取消沿原FIFO／代次，不复制到新Run。

本协议没有把主机窗口最右侧滚动条接进Model.Update；它由Windows Terminal处理。完整A资源、公平性、其余B、C自动同步／行delta和D验收均另计。见[实际记录](testing/results/2026-12-05-terminal-semantic-wheel.md)、[输入合同](TERMINAL_TRANSPORT_INPUT.md)和[ADR-0097](adr/0097-bounded-terminal-transport-and-independent-health.md)。
