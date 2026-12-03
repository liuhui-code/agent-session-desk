# ADR-0097：兼容 writer 的有界回复与公平性

起点 `343841c`，继续[完整目标及阶段矩阵](2026-12-03-terminal-transport-implementation.md)。本轮实现 A2 的回复子系统；**不是完整 A2 总池、v2连接／可靠事件／credit、行delta或Windows现场验收**。不操作用户安装／会话，不推送／发布，保留updater与删除保护。

## 已实现的边界

候选仍只公布compact-v1，旧PERSISTENT表示与LF／2MiB客户端限制不变。固定源archive及ADR-0095、A1基础不换依赖；[prepare](../../../tools/experiments/psmux-transport-v2/prepare.py)重建源，独立Rust模块均小于500物理行。

- 同一backend最多4个PERSISTENT视图，新旧表示合计；许可随writer保留到关闭／登记清理完成。关闭后可复用，拒绝第五个连接不停止原shell。早期socket clone失败也清理已登记对象。
- native one-shot入口最多4个未结束RPC；CONTROL的dump-state另受此额度约束。许可在原调用结束释放，诊断查询自身也占一个；并非每Session常驻线程。
- 每PERSISTENT连接最多64个尚未结束的dump-state请求，先取得额度，再向main提交。已在writer手中的回复仍计数；只有纯capture可因连接取消而不再生成，终端输入仍沿原FIFO，不重试／重放。
- 回复payload按实际String.capacity加Reply对象收费；每客户端最多32MiB/4=8MiB，共享回复保留池32MiB。排队、已交给writer和写出中的payload都持有租约，完成／失败／取消才释放；只ACK接管不能提前释放的原则沿ADR-0097。满额送完整静态错误，拒绝截断。单个客户端的超额不借走其他客户端份额。
- writer用固定队列保存尚未完成的producer结果，poll不会阻塞5秒而饿死已在slot中的推送；原回复FIFO保持。每轮最多8条directive／8条回复、回复调度约2ms后让出，并检查一次最新画面。2ms不能抢占OS write；不是宿主显示延迟保证。
- 已接受capture的producer等待5秒与无请求时静默分开；static空队列一整天也不是timeout。网络write保留每次OS write的5秒timeout（不等于已实现单记录5秒进展／10秒总限），一次性capture增加有限producer等待和取消后的清理。物理记录总限／逻辑消息期限仍属v2后续工作。
- 发送使用两个栈上IoSlice（body＋LF）和正确的partial-write循环，不再为PERSISTENT画面拼一份同长度格式化临时String。中途写失败结束连接，不补假的LF或继续发送错误帧。

Go只接受固定resource-limit／reply-timeout／reply-ended控制记录，分别显示安全原因并撤销该view输入；畸形后缀不进入用户错误文本。首屏ACK阶段的资源拒绝也有明确分类。流失败不等于Run退出，pending事项、原键位和删除代次保护不变。

## 实际TDD与探针修正

macOS darwin/amd64，Rust1.95.0／Go1.27.4，真实本地PTY、临时HOME／registry／namespace、`/bin/sh -i`与空配置；无Agent／Windows Terminal／用户会话。只保存结构计数及合成标记是否出现，不保存终端正文、clipboard、凭据或端点。

1. 保留A1二进制，对同一原生backend连续打开五个Go视图，RED：第五个也被接受。候选在第5个拒绝；前4个仍能在原pane执行合成printf。混合legacy／compact关闭与重新打开，峰值始终4，全部关闭归零。输出校验要求行首marker，避免把输入回显当执行结果。
2. 最初试图以16,384次只读dump必然逼满队列并要求EOF，失败。结构计数峰值17，后续小接收buffer／更大有限burst峰值26／49，也未到64；这是错误探针前提，**不是产品拒绝失效或用户超时复现**。最终native场景允许健康吞吐或有归因的容量拒绝，要求有界计数、另一视图及原shell继续前进；16,384个NC为49,152B，不把吞吐量当用户反馈分位数。
3. 确定性暂停consumer：实际request Gate接管64项，第65项拒绝；取消整队后所有许可和receiver归零／关闭。producer未就绪时立即返回给调度，后面的已就绪回复不能越过前者；写完之前不返还count／bytes。
4. payload单元测试覆盖超额capacity而非仅len、完整静态拒绝、receiver取消、一次请求不能send两次、共享池的客户端份额隔离。短写测试覆盖完整LF及中途失败没有伪造LF。共8个Rust模块测试通过；它们不是原生Windows或RSS测量。

## 一次性错误与命令链

500×110的空白copy视口，旧legacy per-cell content使单条capture超出8MiB回复份额；compact视图仍可表达。新资源错误最初沿用ASD专用记录，native one-shot链未把它视为命令失败。原生认证socket发送`dump-state ; display-message -p <合成标记>`，确定RED：拒绝后仍执行第二条只读命令。

修正为one-shot的native ERROR记录并终止剩余链；CONTROL使用原error sentinel；独立CLI的dump-state分支也必须把ERROR传播为非零退出，不能只打印后报成功。没有用真正输入／项目文件操作测试链。之后从原compact视图退出copy并要求原shell实际输出行首marker，检验拒绝仅影响其消费者。初次CLI带`;`参数的探针被客户端重构／引号影响，64B输出不足以证明真实链路，保留失败；随后直接认证socket才建立上述RED。另一个独立CLI探针遗漏`-t`，实际未路由owned session；安全诊断仅保留exit／字节数／已知错误布尔值，补显式目标后资源错误非零与原shell继续输入均通过。该探针错误不能算产品故障。

最终原始日志、source manifest、源／产物摘要、普通／race与交叉构建范围见[evidence](2026-12-04-terminal-writer-budgets-evidence/README.md)。失败轮与最终轮分开，不累加多轮通过数；不得将未结束作业或空日志当通过。

## 最终检查与构建

最终普通Go整轮2285项含子项通过、26skip（未设置可选backend／Rust peer）；较早完整race2308项通过、2个Windows限定skip，不含后补chain。后补chain及最终backend由10项本地native定向race覆盖，0skip；不累加成一轮。8项Rust回复合同通过；vet、go mod verify、源码行数与339设计catalog通过。源清单118成员与实际构建源完全一致，Cargo.lock未变。

最终psmux native SHA256 `9fe678ea128376d40c3ef3f9e4b9d6dba7708392f72a60809ccb0d0094967908`；Windows MSVC release交叉构建9,602,048B、SHA256 `ca4fe774c91c327b56840f25f01e6278e01b657905623a32a09a07d8ad069fcc`。Go Windows x64为27,095,040B，摘要见build-products。cargo-xwin初次cache写权限失败保留；使用owned clone cache后4m58s构建exit0，没有改系统缓存权限或用户安装。**没有执行Windows程序、认证新runtime profile或生成可发布完整便携包**。

## 未完成，完整目标保持

回复池已经计费，但producer构建中的String、layout／缓存／共享push、directive及旧CONTROL转发临时副本还未统一纳入32MiB总池；大legacy视图仍可能先构造再拒绝。**不能从本轮局部租约推导整体工作集或峰值达到ADR预算。** 老协议clipboard与producer错误仍可能混在可替换slot，不能宣称可靠事件已闭合。

下一步仍须把producer／其余保留对象计费与工作调度闭合，完成v2 JSON结构／schema、能力与绑定、输入单次递送及分级回执、可靠事件／消费credit、健康监督，再实现ACK基线的行delta。现有独立codec不代表实际v2端点已接通；不因本轮通过而公布能力或切runtime profile。

Windows真实默认shell长闲置、Agent返回、原生键鼠／IME／剪贴板、最右侧宿主滚动条、完整便携包更新／回退与8小时／资源门禁仍待验。STAB-018纯闲置根因仍未复现；这里只闭合已确定的局部队列与错误合同。
