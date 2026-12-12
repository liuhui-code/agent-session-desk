# CONTROL 定时订阅的 Main 隔离与前台容量（2026-12-12）

从本地`67ddcf3f`继续ADR-0097 §6.20；保留既有终端、更新器、删除和输入修复。只操作隔离夹具；不推送发布、不连接Windows、不变更用户安装／会话。普通默认尚未切换，目标仍在进行。

## 可重复问题和修复范围

`control_dynamic.rs::poll_at`以前在Main直接`expand_format`。最多四client／每client每轮一个订阅／轮间2ms检查限制了调用数，不能限制一次同步原生调用或`#()`的时间。使用上一阶段冻结原生runtime `9ddf5142…`的真实AUTH／CONTROL／私有双pane／原shell，公开合成脚本等待700ms时，兄弟v2 checkpoint实测713423µs（原250ms门槛失败），之后输入663µs、独立CONTROL11058µs。原始RED为证据`01`；它不是Windows或真实Agent现场证明。

修复将定时订阅交给原有四个格式worker和Main RPC，使用真实CONTROL notification sender派生只读owner。每client一项在途，全局后台至多两项，后台仅在原四项总gate占用小于二时准入，给前台留两项，未增加worker或无界队列。取消／超时不能提前退仍在执行的native占用；原native过程不能承诺被强制中断。每job3s、原32MiB共享池、2MiB临时、64KiB字符串、8192B结果及来源permit保持。

每client单调订阅代次保护同名替换／取消／ABA，结果发布前核对原Session、active window／pane、data-version对象、writer epoch、PID和dead。原Run变化或正常EOF不提交旧值；同一字符串落在新Run时不能被旧缓存吞掉。后台结果Hold保留原容量至通知／缓存移交，只有成功入原有界notification队列才更新缓存。实际大小／求值错误拒绝原client；忙、过期、撤权和目标变化保留未知／原有效观察，不伪造零值或误关健康源。

单client预付2MiB保留预算不变：64项format≤4096B、name≤256B、target≤1024B、value≤8192B，再加原映射开销、每键一个紧凑weak身份和一项pending。每后台ticket额外1024B、派生owner16KiB及原请求描述符、原job包络分别预付。这里是显式容器容量／准入预算，不是OS、opaque API或全进程RSS硬帽。上游`what/target`字段此前未选择求值对象，本轮保持active求值语义，不宣称完整tmux订阅目标兼容。

## 验证口径

- `internal/terminal/control_subscription_backend_test.go`：真实TCP、CONTROL解析、原worker／解释器、原PTY；公开临时marker，不启动Agent、不采集用户终端正文。`ASD_SUBSCRIPTION_BACKEND=/absolute/fixed-candidate/psmux go test -json ./internal/terminal -run '^TestControlSubscription' -count=3`。
- owned Rust：真正AppState／CONTROL sender／format job、RPC、Complete和原预算。测试仅泵生产Main消息，不替换解释器或来源owner。涵盖64名称轮转、旧值静默、超限、parser忙后恢复、替换／ABA、Run更换、EOF、same-value新Run、前台预留及取消后真实持有。
- 完整Rust按固定上游归档恢复测试，再与上一阶段的95项失败**按名称**对照；失败不改成通过，不调门槛。编译缺失的新增ControlClient字段只在fixture适配中补默认值，保留原断言。
- Windows release／Main及portable-pty测试的交叉构建仅证明构建，不是Windows执行；显式`transportv2runtime` pin跟随准确产物，普通默认不动。Go／race／native／兼容／资源实际结果与摘要随最终证据记录。

## 失败过程保留

`02`直接在发布源跑Rust测试缺少原tests-rs，按既有流程恢复；`04`发现恢复fixture缺新增字段，修正固定测试适配（不改断言），`07/10`构建后复验。`12`中间普通prepared runtime没有AUTH v2 selector，三个checkpoint入口测试均在打开时拒绝，不能当GREEN；同次真实CONTROL通知生命周期六个子项通过。最终必须使用无fault／spy的`prepare_candidate_runtime.py`候选重新验证全部，不能把两份二进制结果拼成最终通过。

## 未关闭的门槛

本节只解决CONTROL订阅。内部status／自动命名、其他Main格式入口、长期option／env／动态状态及未闭合producer预算仍需推进。Windows整包安装／升级／回退、真实shell／Agent键盘鼠标剪贴板／IME／切换、慢宿主反馈及8小时原shell闲置恢复均未执行；不能据本轮断言Windows纯闲置或现场LINK／freeze根因已修。ADR-0097 §9普通默认门槛保持，未推送发布。

## 已获得的最终候选结果

工作根为`/private/tmp/asd-v2-subscriptions-20261212`，测试同步适配后的最终源码采用`sealed`／`sealed-fixed`／`sealed-tests`；先前`final*`结果和源身份另保留，不混为新一次执行。源归档沿上一节固定SHA `536b372a…`和MIT上游`20aa1d7254ee93f64dafa059ef89341d9767470a`归档；Cargo.lock仍为`858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e`。生产298项、恢复测试1708项；189个owned模块与仓库逐项SHA相同。候选只在既定AUTH selector／能力两处注册，无fault／spy；最终完整清单见证据`34`，先前`26`单独保留。

| 检查 | 实际结果与界线 |
| --- | --- |
| 定向Rust | `32`：25项通过，包含六项新增失败的原断言复验、真实Main消息泵及取消不退仍持有名额；不是网络或Windows证明 |
| 最终真实原生链路 | `21`：16个top-level各3轮，含子项108通过／0失败／0跳过；包括原checked／legacy／paste／同步输出／OSC元数据和新增订阅 |
| 700ms订阅等待 | checkpoint 700–862µs，input 352–372µs，独立CONTROL 10677–12047µs；3次样本为范围，不给伪分位数。每次helper实际执行一次，原scope／shell保持 |
| 订阅生命周期 | 完成后通知一次、取消及同名替换后无旧通知／重复helper；真正CONTROL TCP＋原解释器，原生Unix执行，非Windows表单或宿主渲染 |
| 新旧客户端／runtime | `22`：3轮共9通过，新旧Go × 新runtime／Alpha5原生runtime，非Windows整包升级 |
| 显式profile | 最终`37`：backend 78通过／0失败／0跳过，准确三文件校验、普通OpenTerminal／wheel／copy／pointer均沿既有owned Unix PTY入口；不是普通无标签默认切换 |
| 普通Go／race | `70`：各2939通过／227跳过／0失败；新增2个原生opt-in无环境时显式跳过，不算native成功。vet／mod verify／源文件500行／339 catalog结构／10项准备器检查通过 |
| Windows构建 | `31`完整候选release、`39`Main测试和`40`portable-pty lib测试no-run均通过，未执行Windows |
| 旧bundle负控 | 最终`44`（早期`25`另留）：上一节bundle在新显式pin下准确拒绝（预期exit1），没有apply、repair、文件替换或pending；不把它当升级回退完整验收 |

最终本地Unix候选7,448,256B，SHA256 `70e18151289170421c6adebcd5355496bda1ee5ee01c77ca376c61498cede262`；Windows候选10,567,680B，SHA256 `372493febd5d7177141e54c90508e8648f2f8e94b50f7bdc2fcb56c8c3317a09`。ConPTY 119608B／`e971856f…`和OpenConsole 1089336B／`b17e48b0…`与前节相同，最终完整摘要见`35`。只更新显式验收pin，program-only跨runtime仍拒绝。


### 完整对照发现并修正的测试断点

`24/27`首次完整运行为4894通过／101失败／1忽略；旧95项全部重现，新增六项均保留原日志。五项在提交异步观察后立即检查源已关闭／通知已送达；join夹具另复制了15个相同window／pane ID，新身份复核正确拒绝为target-changed，未进入所测join。`format_budget_native_tests.rs`改用真实Main消息泵等待完成，并为16个window／pane提供唯一身份；没有删除、跳过或放宽任何原断言。

分配观察器是线程局部的，不能仅把旧`measure(poll)`改成`measure(pump)`就宣称测到worker分配。适配保留对**实际原解释器／生产函数所在测试线程**的scoped求值与≤65536B最大分配断言，并额外断言该生产者确实拒绝；随后独立走实际异步worker／RPC链路验证原源关闭、他源可用、无前缀发布。它证明相同生产算法及异步拒绝链，不冒称一个线程局部meter观察了所有worker／OS分配。`32`定向25项全部通过，完整集仍需独立对照。


### 封版源码、构建元数据及完整复验

测试适配后只变化`src/format_budget_native_tests.rs`的cfg(test)内容，源码`sealed*`三树和189个模块再次逐项核对（`34`）。实际重新构建后，Unix runtime字节／SHA与`21/22`使用的程序完全相同，因此保留这些真实执行证据，不虚构为新一次运行。Windows构建大小相同但SHA变化；`36/38/41`逐节及字节核对仅12字节不同：COFF时间2字节、debug目录时间2字节、CodeView GUID 8字节，`.text`等其余节全部相同。先前“仅timestamp”猜测在`38`明确失败，`41`才完整分类；这不是Windows可复现构建声明。显式pin采用本次实际`372493…`，并由`37`重新验证准确三文件与OpenTerminal profile，不替换用户安装。

`33/42`封版完整Rust：**4900通过／95失败／1忽略**，对照上一阶段4895／95／1，95项失败名称完全相同，无新增或消失；保留四项旧large-paste合同冲突及其他环境／历史失败，不标全绿。`24`的六项新增失败、适配原因和复验均独立保留，不用新汇总覆盖原日志。

### 同条件安静资源基线

等所有自有构建／其他测试结束后，`43`复跑原三个测试、五轮／20个场景（含top-level共23 pass，0 fail／skip），不改变窗口、style密度、慢TCP或原门槛。`45/46`按Package／Test重组Go JSON分片后取实际结构记录，不以缺失值填零：

| 度量 | 实测 |
| --- | --- |
| 1／5 Session、500×200、普通10,000次输入 | p99 274–370µs；各轮max 337–680µs |
| 同pane真实停读TCP、500×200／20,000 style runs、5,000次输入 | p99 278–467µs；各轮max 386–1114µs |
| 从零view到5个120×32普通view，合计backend RSS增量 | 2973696–3166208B，小于原8MiB门槛 |
| 一pane500×200密集view | 14237696–14413824B，小于原16MiB门槛 |
| 全部view关闭、原shell仍活着 | Go quote五轮均0；OS RSS仍较零view多14004224–14315520B，不写成0或完整寿命回收 |

这些是Unix原生writer／取屏／输入与OS样本，不是TUI Update、Windows工作集、宿主实际绘制或8小时空闲验收。32MiB为每backend显式池，不是五进程总RSS帽；前台预留worker名额也不保证共享池已满时仍成功准入。

## 本地提交与配套材料

实现／ADR／当轮证据保存于本地`8122e15258d3c86868862ab9d3868cc6a351b920`。在该干净提交上实际交叉构建ordinary／`transportv2runtime`各4个Go Windows程序（asd／asd-launch／asd-fixture／asd-pet），8份buildinfo全部是准确revision且`vcs.modified=false`。`build/transport-v2-subscriptions-8122e152-20261212`包含八程序、准确三文件runtime、298项确定性source ZIP、manifest及MIT LICENSE，共14文件；逐项大小／SHA见`92/93`。这些仅是本地review材料，ordinary与candidate的runtime合同不同，不称为普通默认便携版或原生升级通过。

`48`只读精确检查8个私有runtime／test image路径，均无剩余匹配；不读取argv／env、不发送信号，不把这个窄检查当作完整shell／进程树验收。原始日志、脚本和每层摘要见[证据索引](2026-12-12-terminal-control-subscriptions-evidence/README.md)。Windows门槛、内部status／其他Main求值与长期动态状态继续开放，目标未完成；本轮未推送、发布或更新用户安装。
