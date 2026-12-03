# 终端producer拒绝：锁存、单次投递与失败视图关闭

2026-12-04，基线 `f1530cd`／产品候选 `5a4d1a4`。继续[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)全阶段目标，本轮完成A2中的push终止拒绝子合同；完整预算、v2端点、可靠事件／credit、行delta及Windows门禁仍未完成。不连接Windows、不操作用户会话／安装、不推送／发布。

## 根因与RED

候选 `types.rs` 的 `FrameSlot=Mutex<Option<SharedText>>` 同时接收正常快照和producer错误。`push_frame`直接替换待发送值，未区分可替换状态与终止拒绝；writer取出后只写一行，没有因producer错误结束连接。

两条独立可执行证据：

- [实际槽函数探针](../../../tools/experiments/psmux-transport-v2/check_slot_cleanup.py)抽取候选的注册／push／注销函数，链接真实compact／cache／pool／parser。在好帧→resource拒绝→另一张不同好帧后，期望拒绝，实际得到新JSON，exit101。初版夹具用了不参与可见签名的`status_text`而误绿，改为真实消费的`status_message`才复现；两个原始结果分开保存，初版不作为正确性证据。
- 实际原生后端加raw观察者，raw不随Go错误自动Close。在typed拒绝后旧writer发4条resource拒绝，仍无EOF，3秒读取期限到达，测试exit1。另一个沙箱内试次在创建夹具时10秒超时，不是产品RED；隔离执行得到上述实际故障。没有据此推断Windows现场根因。

## 修改及边界

[view_slot.rs](../../../tools/experiments/psmux-transport-v2/view_slot.rs)独立实现latest快照槽和单向terminal状态。正常快照仍合并，空→满才唤醒；首个producer拒绝替换旧快照后永久封闭，后来的好帧和其他拒绝都不能覆盖或重新开启。记录取出时保留失败属性，消费持有原共享租约、不复制正文；I/O在锁外，短写失败不补伪LF。

实际writer在完整记录边界优先检查锁存拒绝，写出后由原Guard关闭／注销该客户端。reader在下一命令处理边界停止新工作；已交给native执行器的请求不回放、不假装撤回、不杀shell补偿。不增加线程、轮询或无界队列。原OS写超时保持；不承诺抢占已经阻塞的write或native操作。

注册／push函数也已用实际提取代码验证：1000张不同快照突发，legacy独有拒绝保留、compact仍取最新画面；每个未排空槽只有一次wake；poison剪枝及末View缓存释放保持。只有源码生成的独立`ASD-VIEW-ERROR `记录封闭槽，JSON里显示同样文字不触发。

这是兼容v1的push拒绝保护，**不是v2事件FIFO／源ID／接管ACK／消费credit**。clipboard仍混装在旧画面，仍有丢失／重复风险；命令reply的非resource终止分类及全连接多来源首因仲裁尚须统一，不能把本槽首因保护扩大成所有错误路径已关闭。普通legacy／compact成功字节、2MiB、身份与copy语义保持；不改变默认runtime或updater。

## GREEN与隔离范围

纯内存合同：42项通过，含四项新slot行为及原短写合同；实际提取槽函数回归4项通过。真实backend回归包括：

- raw compact peer收到**一条完整resource拒绝后EOF**；Go失败视图拒绝新输入；owned夹具显式清屏／重开后，正数shell `$$` 与非export变量保持，新输入成功。非Windows `pane_pid`为空不能作为身份依据。
- 500×200均匀copy页的legacy content超过固定producer预算，仅legacy收到一条拒绝及EOF；同pane compact仍显示copy、退出copy并向原shell输入，原PID保持。这是实际混合表示隔离，不把1000帧内存探针当TCP慢消费者或Windows延迟结果。

随后补强raw观察器：默认Scanner会将无LF的末token当一行，针对性RED证明该探针缺陷；改为必须见LF，缺尾报UnexpectedEOF。最终三项race定向回归通过（两条真实backend＋观察器边界），不是用默认Scanner推断完整记录。

源由固定archive／compact patch再应用累计patch及短模块重建，132成员文件集与实际构建源逐一hash一致，Cargo.lock不变；owned新增产品Rust模块81行，独立测试96行，prepare逐个独立模块执行≤500规则，上游大文件继续以补丁复现。未复制iTerm2代码、添加运行依赖或变更原MIT许可。

## 完整检查与产物

原始结果与构建／源manifest见[证据目录](2026-12-04-terminal-failure-slots-evidence/README.md)。两次全量运行均正常exit0，各2312项含子项通过、2项明确Windows专项skip；没有fail。它们在上述raw观察器补强之前完成，之后仅改测试观察器并定向复验三项，产品Rust源／Go产品源未再改，不将新测试补计到旧全量数字。vet／mod verify／源码上限／catalog／差异与文档链接检查通过；catalog仍339条设计状态，不是产品运行计数。

最终native backend为23,445,256B、SHA256 `510c2d6178e8d704d0f3dc7311377f8dcd8cdb78eaca7a385c1dc872b8502361`。Windows MSVC release交叉构建4m23s exit0：9,600,512B、SHA256 `5e3562981300c64d1868eb84d4c97c81e32840984ce8ee89ce08900cb6571ac3`。Go Windows构建27,095,040B，摘要在独立构建记录；没有执行Windows程序、认证新runtime profile或打包／部署。

同条件冻结copy探针最终3.017秒／0B／0重复画面，rows-builds41→41；关闭View后cache36,728→0、client1→0，自有backend仍存活，最终正常kill且端点关闭。它证明保留A1局部效果，不是延迟分位数、进程RSS或Windows长时稳定性通过。

## 未完成

A2仍有源格式展开、metadata缓存／overlay、旧CONTROL／directive／wake节点及主循环工作预算待闭合；32MiB已租赁对象不等于完整进程RSS硬帽。v2协商／schema／binding／输入回执／事件／credit／健康监督、ACK行delta及完整Windows包／8小时资源门禁继续，见[实施矩阵](2026-12-03-terminal-transport-implementation.md)。

STAB-018普通Windows Terminal纯闲置非交互未复现；本轮锁存拒绝不是它的已证实根因修复。实体输入／宿主右侧滚动条、Agent退出回shell、默认shell长闲置和完整runtime更新／回退均保持待验。
