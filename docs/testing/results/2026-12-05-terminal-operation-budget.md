# ADR-0097：操作owner与固定队列容量预算

基线`0b3a5e0`，保留接收／Core、复制／yank、updater和删除成果。默认v2关闭，没有推送／发布／部署／Windows连接或用户会话操作；只改Go，复用冻结Rust角色。

## 根因与实现

新增4个回归在父版本全部RED：控制owner额度0而最小descriptor＋payload＋信号984B；普通input只有233B正文额度而下界1025B；满预算仍接管控制请求；取消排队owner尚在FIFO却无额度。仅有固定槽位数量不等于字节预算已闭合。

[操作报价](../../../internal/terminal/v2_operation_memory.go)在编码前预付descriptor与256B保守信号容量。控制另付两份≤512B编码容量，覆盖未开始累计回执替换的同时存活；开始后仍不可改。输入／非release鼠标的正文保留原OutgoingInput预算。错误不花序号／request ID，不设置pending／probe，不留局部租约。所有owner沿原完成＋消费＋出队＋原Write退出条件归还。鼠标真实release使用原按下取得的未来帧与descriptor额度，不在总预算饱和时重新申请。

[Core预付](../../../internal/terminal/v2_core_memory.go)另覆盖96指针的outgoing backing、八个channel、一个原监督timer及最多64个event完成信号。256B是保守容量报价，不是Go运行时ABI保证；Go堆／栈、native、OS与完整资源门禁仍需实测。未新增worker／goroutine／轮询、没有调大8MiB／单条输入／owner上限或重放操作。

## 实际验证

- `01`父版本4项RED，`02`当前4项GREEN；`06`定向policy race连续20次通过。
- `03`保留夹具缺省budget、虚占位清理假设，以及未启用自有本地PTY权限时native fixture启动失败。`04`清理误碰无done的60个布局占位，已将清理范围限定实际接管的4个control；没有据此放宽产品合同。
- `05`隔离权限下真实原生PTY／Connection／鼠标／预算race通过，含30个在途input且view额度满时真实release仍单次送达；普通shell身份及原输入语义保留。没有操作Windows／真实Agent／宿主剪贴板。

## 最终门禁

最终完整普通／race各2,999项通过、2个Windows专用skip；顶层各1,268项通过，23个测试包／4个无测试包。普通187.359s、race204.750s、vet1.318s、module verify1.901s，均退出0；922个Go／module输入前后一致。source500、catalog generated和diff检查通过。4个Windows amd64主程序／测试二进制交叉构建通过，未执行Windows；累计Rust patch与102模块仍匹配f904942，复用其22个冻结角色，没有重建runtime。

首次全量普通回归中的`TestOutputWritersShareTheDatabaseLockAndRetainScopedOrder`在2.01s返回SQLITE_BUSY，原日志保留。相关store产品／测试源码逐字匹配0b3a5e0；隔离同测试10次全部通过（每次0.69～0.70s），随后在交叉构建结束后运行上述完整门禁。没有修改SQLite超时、重试或测试断言；首次错误没有区分Save与RecordOutput，构建I/O竞争只是待证假设，不能写成已确定根因或修复。该残余保留在门禁证据中。

额外隔离容量校准为Go1.27.4／Darwin amd64，各5组×10,000对象：无buffer channel的TotalAlloc差值112B／项，timer含channel为248～249.596B／项。它支持本机256B保守报价，不能证明运行时ABI、Windows或堆／RSS／OS限额通过。原始失败、最终全量与容量探针见[证据归档](2026-12-05-terminal-operation-budget-evidence/README.md)。

## 剩余

这是A2逻辑owner容量的局部闭合，不能替代native overlay、runtime／OS、1／5会话／30分钟、完整输入／事件／view共同饱和公平性和第9节分位数预算。copy-pointer／wheel、自动同步、C行delta、D完整包与Windows实机仍继续；未宣称现场纯闲置freeze／timeout已修。
