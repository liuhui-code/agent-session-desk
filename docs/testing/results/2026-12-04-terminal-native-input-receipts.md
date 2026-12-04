# ADR-0097：原生输入完成凭据

基线`3935343`，继续完整A–D目标。接实际v2输入前，固定源码确认现有Ok只代表入队；本轮先接通真实native writer结果。**没有完成实际PERSISTENT v2／认证runtime绑定、线上输入／事件schema、credit／health／delta或Windows验收**，默认能力／Go Dial不切换；不操作用户会话／安装、不连接Windows、不推送发布。

## 已证实的边界及修改

固定Alpha6 archive／psmux3.4.0与前轮相同，原`src/pane.rs:33–75,302–383`的QueuedPaneWriter使用mpsc，`write`只复制入队，`flush`直接Ok；真正pipe写入在原`pane-writer`线程。pipe失败后线程保留inner句柄防止原shell EOF，同时跳过后续字节。`src/input.rs:4380–4464`等还有直接Win32注入／控制路径，不能把所有键都归为该队列。以上是源码事实，**没有证明用户Windows纯闲置或Agent退出冻结就是此原因**。

- [delivery_ledger](../../../tools/experiments/psmux-transport-v2/delivery_ledger.rs)提供Start／Fence／Ticket。先预留，再围绕同一原生writer的一次串行操作，最后把fence放在原有输入队列；不新起每键线程、不重放、不改变编码或Win32／VT路线。
- 原队列真正写入／flush或有序paste注入／未消费后缀回退完成后才报告Written。零queued item为NoQueuedEvidence，不能声称同步Win32动作成功／未发送；上层实际dispatcher须补直接API与backend消费证据。
- 同一writer身份强绑定；错误guard／丢失已接受工作的fence会终止其可验证回执服务。首个native错误／关闭原因锁存；部分写、丢fence、关闭是失败或不确定，不变成重试许可。某个writer失败不关闭其原PTY，也不停止另一writer。
- 每跟踪范围至多32个凭据owner；Tracker／Gate／Completion的实际ABI大小与Arc头在分配前取得共同pool租约，先销毁permit和数据、再归还owner额度。已完成但消费者仍保留的ticket也占额度；ticket提前丢弃，排队fence仍保留额度直到处理。范围不是input payload配额；旧／新范围及所有binding的输入预算仍须完整端点统一守卫。
- 全量Go／race首次复验都捕获`TestWriterBackendViewCloseReleasesAdmissionWithoutNewRun`失败：视图数据清零后仍常驻128B eager tracker。保留检查，改为首次使用时才在原队列attach，最后使用者关闭时有序detach。旧guard不能交给新范围；排空后新范围复用原inner，真实I/O故障仍由worker保持、不会被新tracker清除。新旧范围并存期间各owner仍计池，不把reset当作消除实际故障。
- 修复实际paste回退`write_paste_parts`忽略末尾flush错误：false由原worker变为native失败，inner仍随原pane存活；不为失败回退重发前缀或重复粘贴。

这些API尚未由协议dispatcher调用，QueuedPaneWriter的旧write返回语义不变；不把此提交称为所有CLI输入已经拥有native回执。原mpsc字节队列及其分配仍属A2待闭合，32个凭据不等于payload／每连接credit已受256KiB约束。固定源已有每pane writer，本轮新增native执行线程0；ADR澄清额外执行器预算，不降低完整资源门槛。

## RED／GREEN与证据层次

原始日志保留在[证据目录](2026-12-04-terminal-native-input-receipt-evidence/README.md)，阶段失败不覆盖。`Ticket.wait_timeout`用于独立测试／有界等待，不得在Model.Update或server主循环同步等待；实际v2仍需固定监督循环处理结果，不为每键启动任务。

| 行为 | RED | GREEN及范围 |
| --- | --- | --- |
| native完成前不能确认Written | 首个核心仅Unavailable，无法预留／验证 | 实际队列进入受控阻塞Write后ticket仍pending，放行才Written；另一writer可在此前完成 |
| 已接受输入的guard不能迁移 | 错writer结束后原writer仍可开启新凭据 | WrongWriter；原writer失去fence后回执服务封闭，另一writer不受污染 |
| 关闭不等于取消native调用 | 原owner关闭后ticket仍无关闭状态 | ClosedUncertain；放行后原已接受字节仍仅写一次，未伪称取消 |
| 部分注入回退flush失败 | 实际回退函数忽略flush，错误报Written | Stage::PasteRemainder失败；partial前缀不再写，顺序仍A→完整paste→B |
| 首个native错误不可被覆盖 | PipeWrite失败后close变成ClosedUncertain | 完成／丢fence两条路径都保留PipeWrite/BrokenPipe；不记录私有OS错误字符串 |

[受控实际队列测试](../../../tools/experiments/psmux-transport-v2/native_queue_contract_tests.rs)抽取prepared源的真实QueuedPaneWriter／worker和paste remainder；不重写算法，只有原生Write／injector／trace由受控替身提供。覆盖正常阻塞、partial write、flush／pipe失败、原inner生命周期、另一writer前进、partial注入精确回退、32项额度与消费者／worker所有权。此层不执行Windows API，不当Windows行为证据。

[真实Unix PTY测试](../../../tools/experiments/psmux-transport-v2/native_pty_delivery_tests.rs)进一步使用固定portable-pty-psmux0.9.8创建临时HOME、空继承环境、120×32 `/bin/sh -i`。原shell正数PID有效，第一条写入设置非export变量和`$$`，第二条比较原`$$`并输出原变量，第三条exit；三次都取得Written，原子进程保持至主动正常退出。只在内存检查公开fixture marker，读出总量≤64KiB，最多保留4096B尾窗；无用户正文／输入hash／剪贴板／真实Agent操作。

最初PTY夹具在看到marker后停止读出，随后正常退出断言超时，panic清理又进入阻塞wait；该失败不计产品通过。按精确测试镜像／父子PID确认并清理该owned harness和原始子进程，后验两PID均消失，166B遗留fixture文件及其目录已清理。修正为持续排空直至结束，并把失败清理改为有界；**没有改产品PTY行为**。修正后的32项harness（含真实PTY）通过，不将旧强制清理轮次写成正常退出。

## 构建、检查与仍待完成

最终prepared源143文件指纹匹配、产品Cargo.lock未改；portable harness26个registry name/version/checksum均匹配固定锁。完整memory harness62项、native queue／PTY harness34项通过，包含重复基础模块，不相加作独立覆盖；最终Go／race、vet、mod、Windows交叉构建和产物大小／SHA256见证据checks.json。交叉构建不是Windows执行。

最终完整Go普通／race各2,608项通过、2项Windows测试跳过，23个测试包通过（另4包无测试）。原零保留测试源码与`3935343`逐字节一致；eager阶段的128B失败没有通过改测试解除。814个源码／构建输入在最终复验前后相同；产品物理行数检查及52个owned Rust模块均≤500行，Rust最大473行。

| 最终产物 | B | SHA256 |
| --- | ---: | --- |
| native psmux | 23,468,056 | `a810630c5cb0a4c28db34dea6acc80c92c0c69c25c6e4af0c02d755474dadf3a` |
| Windows psmux | 9,652,736 | `088470bc935a522701e48a1975a83547641c1c004fed852c5b3e973f6af27c37` |
| Windows Go ASD | 27,094,528 | `471431bb33b5f23b62c8ce58dac2c0147fcd19e48b4a3f4d3e6f42fffa65c558` |

均为隔离候选，未生成／接受新runtime profile或便携包，也未部署到用户安装。

细化目录用例`TC-SEND-015`的入队／native／协议回执分层与首因要求，ID、M3阶段和designed/not_run保持；本轮仅有native子层证据，不能提升为整条Host／持久化／Windows投递通过。派生目录重新生成，仍339条设计用例、产品执行0条。

期间PTY编译明确报临时磁盘耗尽，另有Go检查在shell重定向前失败、尚未执行任何测试。Windows某次只有泛化编译错误，同期磁盘满不足以独立确定其根因；保留原日志，同源清理非活动编译缓存后复验。源码、旧exe／构建摘要与原证据保留，没有抬产品限额、吞错误或拿未运行测试作通过。

仍需实际v2绑定／epochs及dispatcher、Session/Run／删除代次校验、线上received／native结果与不确定状态、直接Win32 API证据、事件／credit／release保留额度、队列全预算与恢复；再做行delta和完整Windows原生／8小时闲置、资源及便携runtime门禁。当前工作只使native写入证据可取得，不宣称现场timeout、Ctrl+V或全部freeze已解决。完整目标保持活动。
