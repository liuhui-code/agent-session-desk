# 终端 v2：CONTROL 格式作业与跨 pane 公平性

从`e7aff20c`接续 ADR-0097 §6.12，保留此前同步 native resize／capture 的拆分、updater、会话删除、输入与帧修复。本轮实际接通 CONTROL-owned 只读格式的后台作业，解除已复现的慢 `#()` 对 Main 的阻塞。**不是整个 v2 默认可用目标完成**，普通默认和验收 runtime pin保持原值，没有推送、发布、连接 Windows 或操作用户安装／会话。

代码、ADR与第一批证据已保存为本地提交 `99140bef29c893ada28d4a3ab303d5422901f677`。随后在该干净提交上交叉构建普通／显式验收两个profile的 `asd`、`asd-launch`、`asd-fixture`、`asd-pet`，8个程序全部成功，均核对 `vcs.modified=false`及同一revision。材料位于本地 `build/transport-v2-jobs-99140bef-20261208`；它们仍使用原profile pin，不是已配对本轮新runtime、可推广的完整便携包。构建摘要沿33／36，Windows未执行。

[原始证据、摘要与复跑](2026-12-08-terminal-format-jobs-evidence/README.md)按原始／中间／最终角色保存。正文只描述实际执行；交叉构建、无 AppState provider、原生 Unix PTY 和 Windows 待验分别标注。

## 实际修复边界

原路径是 AUTH／CONTROL → 原命令解析 → Main → 同步格式解释器 → `Command::output`。上一轮 `Context` 重构没有改变阻塞。本轮保持同一解释器与19个函数的语法及懒求值，通过 `format-tasks.patch` 将 CONTROL-owned 的 display／session／window／pane／client／buffer 只读格式派发到4个固定 worker。Main 不等待 worker；每个 worker一次最多一项观察，沿原 Main FIFO 取得当前变量／选项，或既有 parser 的 Arc。没有复制 AppState、完整历史或终端句柄，也没有预执行脚本／从头重跑解释器。

原 CONTROL guard 的 permit、lease、连接和命令 generation整体转移；结果回 Main 再核对 Session、pane incarnation（原 data_version Arc 身份）、已绑定 epoch、死亡状态及原拓扑。窗口标签／顺序改变与冻结 copy parser 不改变 Run 身份；删除／respawn／死亡转换撤销旧结果。旧图中任一成员消失会保守地取消该图的作业；这比改用新焦点安全，但可能取消原本只使用其他成员的求值。没有从 id 复用推断为同一 Run。

| 位置 | 作用与当前界线 |
| --- | --- |
| `format_task.rs`／`format-tasks.patch` | 原生 Main 派发、4项准入、固定 worker、原 owner 生命周期和单次完成；完整格式表达式不回放 |
| `format_task_context.rs`／`format_task_rpc.rs` | 同一 Main FIFO 内的有界单项观察；结果容量由原作业 scratch 持有到晚到 query 退休；Main 不等待 helper |
| `format_task_topology.rs` | 最多256 pane／window／client／buffer、512遍历节点；按稳定身份重映射，名称总量64KiB，不复制 buffer 正文 |
| `format_shell*.rs` | 真正执行原脚本；绝对3s、stdout64KiB、stdin／stderr关闭、非阻塞读取、取消回收自己的辅助任务 |
| `format_task_search.rs` | C 搜索使用原 parser、try-lock，最多100000格、1024字节模式、有限 regex 编译和行暂存，实际计算离开 Main |
| `control_command.rs`／`format_budget.rs` | 原 owner移交、失败标记不污染后继代次、观察结果64KiB和公开结果8KiB分别检查 |

每任务预留256KiB拓扑／Frame、256KiB一次观察scratch和8192B描述符，外加原解释器2MiB累计临时额度／深度32／65536步限制。4×512KiB线程栈、512KiB缓存及16KiB调度描述符由进程生命周期 lease持有；初始化部分失败先关闭队列并join，再归还栈额度。正常关闭 View不会伪称固定 worker或共享 cache已销毁。全局4项任务数和每pane原生辅助调用互斥分别计数；只有实际求值到 shell／C 搜索才取得 native slot，其他元数据和普通输入不被同pane slot封锁。

Unix以未reap的自有 child 锚定 PGID，先终止自有组再 wait；`ECHILD`撤销信号权限，避免PID复用误杀。它不能保证主进程异常退出或辅助脚本主动 setsid 后的完整树回收。Windows采用暂停启动 → AssignProcessToJobObject → 恢复原线程，KILL_ON_JOB_CLOSE；失败只处理所持 child／Job handle，绝不发广播控制事件或终止原 shell。Windows只交叉构建，尚无运行证据，嵌套 Job和机器策略失败为显式 helper failed，不静默绕过。

成功结果单次提交，超量、超时、busy、身份失效或求值失败均拒绝整个结果；不返回成功前缀。脚本非零退出保留原空结果语义。stderr／命令／正文／OS错误不写入诊断；panic路径只保留固定失败类别。缓存是有界 best-effort 新写入，不将 legacy status cache未收费的旧值冒充已清理。

## RED → GREEN 与故障语义

同条件实际基线是本地固定 release `92612d35…`，不是用户发布包。原公开双pane probe在后台脚本 sleep700ms期间测到前台capture **705.597ms**，超过未改变的250ms门槛。新优化构建五轮同脚本：capture **640–772µs**，原生输入回执 **315–360µs**，独立控制请求（含CLI启动）**10896–12205µs**。脚本恰执行一次，前台原scope／shell PID不变。capture／输入回执／原 shell计算标记分别验证，不将命令回显当作脚本执行证据。

最终25条原生回归（5个测试×5轮）全部通过：

- 未选择分支不执行；相同脚本两次出现各执行一次；从隔离文件产生的 `#{pane_id}`保留为字面输出；非零退出为空。
- stdout超过64KiB为单一完整 `%error`，无成功前缀；3秒后超时，迟到副作用没有执行，原连接与原shell仍能使用。
- 同pane并发 helper为busy且未执行，删除后台pane令原作业target-changed，旧结果不成功；下一命令不继承前一代失败，兄弟pane仍可输入。
- 原极值格式资源拒绝与正常旧 sentinel 文本回归保持，不能按任意正文中含 ERR来判断失败。

中间夹具问题分别保留：11／12把待验证标记直接放在helper参数中，实际发生合法的参数格式展开；改为隔离文件产生输出。14 standalone `kill-pane -t %id`缺少服务器选择；改为原已认证CONTROL连接。17／19把 `%begin`原命令描述中的标记也算作成功结果；改成完整结果行判定。没有为这些夹具失败修改产品语义。01是新增 owner API缺失的RED；02的三项接线编译错误随后修复，不能算既有Rust失败。

## 固定源码与完整 Rust 对照

固定上游 `20aa1d7254ee93f64dafa059ef89341d9767470a`，原源码归属和MIT许可证保持。完整 prepared source 282文件；最终prepare仅修正manifest的Windows feature描述，与实际编译green3的所有源文件逐字节相同。固定源archive与上游test输入摘要沿证据README；没有手工覆盖生产树或改上游失败断言。

全Rust：**4848通过、96失败、1忽略**；前轮为4844／96／1，失败名字集合完全相同，新增失败0。新4项为owner跨线程移交1项及拓扑／容量3项，既有6项Context回归继续通过。保留原92项环境／历史失败和4项大于现有64KiB／256KiB准入合同的paste差异；本轮未修改、跳过或豁免，不能称全Rust门禁通过。

| 产物 | 字节 | SHA256 | 证据性质 |
| --- | ---: | --- | --- |
| native optimized psmux | 7382568 | `ca0154bbd7b669be5b21f5eaac495a9a1beb525bf66cb24b854581427b39d79b` | 无钩子、feature16383显式候选；实际Unix原生探针 |
| Windows optimized psmux.exe | 10481664 | `23d0f60bae1892e8c5982ffbe64d30671cb265b572ccaac3b44367cfdd133f2c` | x86_64-pc-windows-msvc完整交叉构建；未执行 |
| 完整Rust Main测试目标 | — | 见build artifact记录 | native实际执行；Windows完整no-run交叉构建 |

Cargo.lock SHA256现在是 `858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e`。新增非Windows直接依赖**已锁定的**libc0.2.190，只有根dependency边变化，既有包版本／checksum不变；不能沿用旧lock hash或声称lock文件没变。windows-sys仍0.61.2，新增Job／Thread／ToolHelp／Pipe feature。准备器逐字节校验预期根边变化，其他lock差异拒绝。

## 资源与仓库检查

所有构建与基础检查结束后，27／28分开执行原20资源子场景：5轮、相同120×32／500×200窗口、2 run／行和密集100 run／行、相同8MiB／16MiB门槛。1／5会话10,000输入的native回执p99=270–327µs、max=329–634µs；真实TCP停读另5,000输入，p99=265–354µs、max=487–649µs。五会话view启动RSS增量3,121,152–3,198,976B，加入密集视图13,914,112–14,336,000B，低于原门槛。关闭后Go quote均0，原shell／history仍存活，OS RSS仍高13,737,984–14,082,048B，不能填0或承诺即时回到基线。

该probe的baseline在后台server已启动后取得，因此包含本轮预启动固定worker；view增量不能证明固定worker自身为零成本或全系统预算闭合，也不是30分钟持续输出、TUI／Windows working set或宿主反馈验收。27最初组合filter的第三项名称错误，实际只跑两个明确匹配probe；28以准确filter补实际TCP5轮，没有将零项或缺项计通过。

最终21序列：Go普通及race各2939通过／208skip／0fail；vet、module verify、500物理行、339目录结构和10项实验准备器测试均通过。新增三个opt-in原生测试在基础套件中skip，实际25次执行另见25序列，不拿skip当执行；其他包有缓存，终端包实际执行。31在显式验收profile以当前新runtime运行candidate与OpenTerminal各3轮，6项通过；它只强制Unix fixture的adapter选择和endpoint拼写，不是Windows整包或普通无标签默认已启用。

首次10序列误继承历史 `ASD_*` opt-in runtime环境，已中断并保留部分日志，不作为当前候选验证；最终驱动清除全部 `ASD_*`后运行仓库基础检查，原生探针则分别显式指定当前候选。

## 一手依据与许可证

没有复制iTerm2 GPL代码。状态观察／定额／异步作业沿ADR-0097既有机制独立实现。C搜索是固定psmux MIT语义适配，保留Copyright (c) 2025 Godwin Sam Josh及原LICENSE。

Windows wrapper依据 [AssignProcessToJobObject](https://learn.microsoft.com/en-us/windows/win32/api/jobapi2/nf-jobapi2-assignprocesstojobobject)、[ResumeThread](https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-resumethread)、[PeekNamedPipe](https://learn.microsoft.com/en-us/windows/win32/api/namedpipeapi/nf-namedpipeapi-peeknamedpipe)官方合同及本地锁定windows-sys0.61.2（VCS `32c3144490c016fe496a0aed769bce60987a2e9d`，MIT OR Apache-2.0）。libc0.2.190 VCS `7b0ab5528dc7f361f3a0b4c06c2cad9971617f75`同为MIT OR Apache-2.0。实际Rust1.95源码中 main_thread_handle／spawn_with_attributes仍属unstable，因此没有据泛用索引使用nightly API；暂停进程的原线程通过ToolHelp有界查找，执行前复核owner。

## 剩余完成条件

本地仍可继续处理：legacy无owner格式、会变更命令的ExpandFormat（不得以错误／原格式冒充展开成功）、动态订阅／status cache、getter内原生调用与预复制预算、其他regex modifier临时分配，以及原生copy／search／退出冻结的普遍公平性和剩余完整资源门禁。新CONTROL作业不会替它们作已完成声明。

Windows整包升级／回退、旧runtime混合与真实启动、普通shell／Agent键鼠／IME／剪贴板、慢宿主／最右侧滚动条、8小时原shell闲置后输入，均仍待隔离Windows执行；本轮不连接。当前验收profile仍钉住前轮 `cabb0636…`，本轮新exe为独立构建材料，不能把旧profile包称作已包含本次修复。普通默认仍false，goal保持未完成；达到原ADR适用验收后才切换。
