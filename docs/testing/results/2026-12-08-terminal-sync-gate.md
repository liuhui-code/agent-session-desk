# 终端 v2：同步输出的空结果重复缓冲

从本地`11c9c57f`接续ADR-0097 §6.17，保留列表回复、raw checked owner、updater、删除及终端输入／流改动。普通默认仍未启用，无推送发布、Windows连接或用户环境操作。

代码／ADR／第一批证据保存在本地`d866b8d1f1baefa90b5c5cc2e3025ba28ef47315`。40／41在干净提交上交叉构建ordinary／transportv2runtime两个profile的asd、asd-launch、asd-fixture、asd-pet共8程序，逐项核对相同revision、vcs.modified=false。配对目录`build/transport-v2-sync-gate-d866b8d1-20261208`含8程序、三个runtime文件、291成员逐字节验证的确定性source ZIP、manifest和MIT许可证，共14文件；全部大小与SHA256保留。这是本地审查材料，普通程序与candidate runtime仍有不同合同，不是可发布便携包或Windows原生升级／回退验收。

[原始证据与复跑](2026-12-08-terminal-sync-gate-evidence/README.md)区分实际生产函数片段、真实owned PTY、完整恢复Rust及交叉构建。

## 断点与修复

前轮旧／新冻结Rust binary的4MiB sync gate样例各3轮均超过原500ms门槛。源码的marker扫描已只检查新字节＋尾部；每批仍调用`data.split_off(at)`，在open且at=0时返回长度0但保留增长容量的Vec。01使用manifest校验后的实际生产函数片段：4,177,928输入字节、255批，空返回累计容量 **1,061,212,136B**，16MiB预算RED。不能把该累计容量说成峰值RSS或唯一物理分配。

生产改动仅在at=0用mem::take移交原buffer，有前缀仍split；没有新队列／thread／cache，不改1s超时、4MiB实际held限制、query flush保持open、结束／EOF、字节和下游parser语义。03同条件空返回累计容量 **0B**，3项合同全部通过，完整3测试执行0.07s（原0.97s）；这些是片段测试总时长，不是Windows实体延迟或原500ms测试的计时值。

新逐字节split矩阵保持前缀、多帧、Unicode与OSC8原始字节；query／timeout／EOF／超限释放不截断、不重复。不能把局部mem移动等同新的传输协议或所有native内存的总预算。

## 原生与最终回归

04首版native夹具在LANG=C交互shell输入中含UTF8字面命令，未到达预定文件阶段；没有据此宣称产品Unicode输入故障。改为ASCII printf生成同样UTF8输出，同时检查written receipt。05保留诊断format类型的编译错误，08在未改生产代码的旧runtime上通过：同步帧中间内容未暴露，完整Unicode内容出现，未结束帧 **1006ms**空闲后释放，原scope／shell随后可输入。该1秒是原同步输出约定，不是8小时闲置验收或Windows结论。

12在完整恢复的Main测试binary上运行：新增3项资源／字节合同通过，原16项同步输出合同全部通过；完整套件 **4878通过／95失败／1忽略**。39相对前轮4874／96／1新增3通过，另将原sync_gate_flood计时失败变为通过；没有新失败，余下95个名称完全一致。四项既有大paste合同冲突及其余环境／历史失败未跳过或放宽。

49用相同冻结debug binary、相同环境交替各3轮运行**原始**4MiB测试，不改输入／500ms断言／优化等级。旧529.357–640.971ms，三份exit101；新 **24.868–25.360ms**，三份exit0，500ms门槛实际GREEN。此处比的是同一生产helper测试，不能称为整个TUI／Windows反馈。

61固定优化runtime：13个顶层×3轮=39顶层，另54子场景，总 **93通过记录、0fail／skip**。同步帧／UTF8、无新输出 **1015–1027ms**超时、原scope／shell均保持；同时保留typed与raw慢格式、4个CONTROL共存、64KiB精确paste、新列表完整回复和故障矩阵。raw后台700ms作业期间兄弟capture 640–729µs、输入272–340µs、独立CONTROL10992–11886µs。65对5个关键native集成启用race，不把基础skip算原生通过。

26普通Go／race各2939通过、220skip、0fail；vet、module、source500、339目录结构与10准备器合同通过，66按最终源复验source／preparer。新增native opt-in基础skip，实际运行另列。09／10完整优化native／Windows与50完整Main Windows单元目标no-run通过，均不当作Windows执行。62新／历史Go客户端与新／Alpha5 runtime三轮互通，63验收tag完整backend包及实际owned Unix PTY的普通OpenTerminal／wheel／copy／pointer通过；不扩称旧runtime支持新能力或所有大copy边界。51拒绝前轮旧bundle，未安装或apply。

46–48在构建／其他检查退出后沿用同20场景／5轮／1与5会话、120×32及500×200、2与100 style run／行，8MiB／16MiB原门槛不变。10,000输入p99 268–373µs、max348–519µs；5,000真实TCP停读场景p99 268–497µs、max407–779µs。五会话view RSS增量3,014,656–3,121,152B、密集视图13,783,040–14,090,240B，均在预算内。关闭后Go quote全0，OS RSS仍高13,565,952–13,873,152B；baseline含固定worker，不填0或称为全生命周期成本。此常规基线不等于4MiB sync缓冲的峰值RSS、30分钟资源或8小时验收。

## 固定源与产物

35–38保存最终291源成员、candidate、1701成员恢复test树及前轮baseline。34证明只改src/pane.rs和增加src/sync_hold_tests.rs；Cargo.lock与前轮相同SHA256 `858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e`。原固定MIT与归档hash、无fault／spy候选策略保持。

| 产物 | 字节 | SHA256 |
| --- | ---: | --- |
| native optimized psmux | 7415432 | `692a6fae08bd3057a5eec86de4b6e699bc4007210278e336733bc99b0b572c5c` |
| Windows optimized psmux.exe | 10525696 | `6de20dab815b67c6c380722918bcc575e483168bf5356cbf3decf43968df83fe` |
| conpty.dll／OpenConsole.exe | 原pin | 30完整摘要，未更换 |

仅显式transportv2runtime pin对应该Windows产物，普通profile保持。配对材料见40／41；52只读审计七个精确private镜像路径，零匹配，不读参数／环境、不发送信号，不冒称完整子树审计。没有可发布或Windows实际升级回退结论。

## 剩余边界

此处减少旧同步缓冲累计生产，不把全部native parser／history／OS内存纳入新全局配额。内部原生getter、动态status／订阅／长期状态及其他CONTROL产物仍须继续核对；有限正文不替代任意run-shell输出预算。Windows整包实际启动／升级／回退、普通shell／真实Agent键鼠／IME／剪贴板、慢宿主与最右侧滚动条、8小时普通shell闲置恢复均仍待实机。不能据本轮判定用户Windows纯闲置／所有Agent卡顿已修。
