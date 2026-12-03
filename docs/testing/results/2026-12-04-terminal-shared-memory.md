# ADR-0097：共享保留预算与有界 layout 构建

从本地 `c36d65a` 继续；保持[完整阶段矩阵](2026-12-03-terminal-transport-implementation.md)，不推送／发布、不连接Windows或操作用户安装／会话。此轮继续A2，并非完整全池、v2端点／事件／credit或delta完成。

## 确认的缺口和修正

原回复32MiB池与可见行缓存、推送画面、去重签名互不计费；`Frames`中的画面又在回复入口`to_string`复制。隔离真实模块测试先占用四份接近8MiB的回复，再生成64KiB compact画面：旧源仍返回画面，RED。不是从吞吐量或Windows现象推断出来的内存泄漏。

新增独立 `transport_memory`：回复保留、共享画面、去重签名、行缓存及本轮layout编码buffer共用32MiB capacity池。保留前取得租约，引用同一画面只计一次，最后一个引用释放才归还；跟踪String.capacity、text对象及Arc头，allocator／channel／线程等成本另测。共享字符串一次分配并移入Arc对象，不再先format整份再复制／shrink到另一个buffer。回复保留逻辑额度仍是原32MiB／每client8MiB，另计每个回复对象的实际保留；引用别人的共享payload不会在总池再收费一遍。池不足给完整静态资源错误，不截断、不借用其他Session身份。

行缓存仍最多4项／8MiB；optional cache无法接纳只是不缓存。签名未能分配则禁用该次去重，不伪造相等。只读 `ASD-MEMORY-WORK ; display-message -p ASD-MEMORY-UNSUPPORTED` 经过原AUTH与4查询准入，给固定结构计数，无正文／内容hash／地址。Debug共享文本仅输出字节数。

## layout编码与失败边界

新增独立 `capture_text`，快速layout编码返回仍持租约的完整结果。增长前同时为旧buffer与新buffer取得额度；失败锁存，finish拒绝整个结果，未完成rows不能进入cache。调用方不得把前缀当完整JSON，且不能让资源错误沿`?`退出原backend。编码区超额后停止后续行／pane编码，保留原VT/history权威。

legacy layout的编码内存上限为原8MiB客户端份额减4KiB（8,384,512B），给对象／控制记录留余量；这是已存在回复接纳边界的生产端保护，**不提高／替代ASD 2MiB完整记录上限**。compact仍在原完整帧检查中拒绝真实超限。不是通过提高帧上限／timeout来处理故障。

四个实际fast-layout调用点分别接管错误：请求的primary失败只拒绝该请求；仅legacy编码失败，用legacy资源记录代替，compact结果保持；主动推送的primary失败发完整资源拒绝并结束本次dirty尝试，避免同一失败无变化紧循环。原shell与pane不终止，副作用不重放；native one-shot／CONTROL沿上轮失败语义停止链。当前旧协议错误仍无独立可靠FIFO，不能由此升级为v2保证。

## 实际验证

macOS darwin/amd64，Go1.27.4、Rust1.95.0，固定psmux archive和Cargo.lock不变。合成内存模块无socket／PTY；实际backend使用临时HOME、空config、私有registry及 `/bin/sh -i`。所有输出只保存结构、测试结果与合成行首marker是否出现，无用户数据、OS clipboard或编辑器。

- 共享池 RED→GREEN：回复几乎占满后画面不再绕过总池；释放后恢复。64KiB共享画面进入回复只多保留小回复对象，交付过程中租约保持，最后owner释放。21项模块测试通过，其中包含旧reply/cache/compact合同，不与其他轮次累加。
- capture独立合同6项（含3项共同内存测试）：超限没有发布前缀，增长时旧＋新buffer共同收费、资源失败／取消释放，完整Unicode保持。初次RED是模块尚不存在的编译失败，不能称实际backend已复现；真实后端分支另由下项验证。
- 最终实际PTY定向race：10项含子项通过、0skip；500×110旧copy请求进入**构建阶段**拒绝，capacity high=8,384,512、对应limit同值；已接入池high=12,896,465、limit=33,554,432B。这不是进程RSS、全部临时对象或Windows峰值。
- 同一个拒绝探针确认后续只读命令不执行、CLI非零退出，compact退出copy后原shell实际执行行首marker。4个混合legacy／compact视图全部关闭后，已租赁payload／row／signature字节归零，原pane不变；不是声称backend所有缓存或RSS归零。
- 实际compact语义仍覆盖Unicode、OSC8、复制／选区／搜索、500×200与真实2MiB超限拒绝；共享类型未改变可见结果或原输入路径。实际slot poison剪枝提取回归1项通过，19filtered；无socket／原生panic注入。

公共`check_memory.py`对最终prepared模块执行24项／0skip；完整普通Go与完整race各2309项含子项通过、各2个Windows限定skip，不累加。vet、依赖完整性、源码行数、339设计catalog通过。prepare的122源成员与实际完整文件集合／摘要一致，Cargo.lock未改。

最终native psmux SHA256 `1ca7b11aca6e61b65eae4e3c5cd598c4e352860e45ddd73c9fdadf99a1ee12b1`。Windows MSVC release交叉构建4m39s exit0：9,610,240B、SHA256 `7b1c8fca7afb76488a669e5748723a23a9e756092f0f1877c4cae5a01657d0c3`；Go Windows x64为27,095,040B，摘要另列。未执行Windows或生成认证新bundle/profile。最终冻结copy3.007s／0B／0重复帧，rows-builds36→36，关闭缓存归零、原shell保留；不是输入延迟／RSS／长稳通过。

最终源码、构建、检查及失败轮日志见[evidence](2026-12-04-terminal-shared-memory-evidence/README.md)。编译／本地PTY不替代Windows Terminal／ConPTY实体交互。

## 完整目标仍待完成

这轮32MiB池覆盖上述明确对象，**仍不能称整个额外传输内存已达硬上限**：typed RowSnap／CopyCell临时副本、combined/cached metadata与layout之外的escape／overlay临时String、旧CONTROL转发副本、directive／wake／channel节点及队列对象还未全部收费／限定；原主循环处理capture的工作批次也未完成公平预算。必要的暂态allocator行为与OS socket／线程更须单独计量。下一步需统一这些生产／保留对象及取消／资源拒绝，不能以本报告关闭A2。

B实际协商／schema与身份／输入单次递送／独立事件／消费credit／健康监督、C ACK基线行delta仍须实施。当前只广播compact-v1，独立v2 codec未接端点；没有认证新runtime profile、完整新包或调用updater。既有updater、删除、键盘与流保护保留。

STAB-018 Windows纯默认shell长闲置根因仍未复现；8h闲置、Agent退出回shell、实体键鼠／IME／剪贴板、宿主最右侧滚动条、慢宿主、工作集与完整包更新／回退仍待验。没有以局部预算或低流量冒称现场freeze已修复。
