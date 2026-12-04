# 终端v2退休信用与Go文本发送端

2026-12-04，基线 `37f401c`。继续[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)完整目标，本轮接通text发送端及真实退休信用；默认Dial／正常runtime注册／完整能力广播继续关闭。未连接Windows、操作用户安装／会话／文件或剪贴板，未推送发布。

## 实际变化

后端结果按input_seq连续前缀发送。最终结果的原Write返回后才退休owner及编码额度，独立input_credit携带连续退休序号和累计实际逻辑JSON字节。通知可合并，不能用提前可读的written或received当信用。2条pong＋4条input结果／credit＋至多2条原捕获／订阅结果保留轮转；待发送信用及可继续队头结果纳入就绪条件。

Go新增显式 `OpenPSMuxV2Input`／`SubmitText`，旧 `OpenPSMuxV2View`仍只选base。输入32 owner与原控制64 owner独立，共用固定96项FIFO／原reader、writer、supervisor；普通text30项／248KiB，不借2项release或4个control进展槽。Go typed编码及保守转换暂存沿原view/event同一8MiB预算预付；全部队列metadata及RSS仍属A2后续门禁，未称进程资源已验收。

序号在writer开始时分配，队列取消不留input_seq缺口；request ID可以有间隙。信用须匹配binding、已开始且收到最终结果的连续操作，以及精确累计线上字节。相同累计值幂等，不伪造新的control进展；未来／错字节／错binding／缺结果拒绝。原本地Write未退出、调用方未消费时仍保留owner。

`InputResult`区分not-sent、written、rejected、uncertain；已确认written／rejected不因后续信用错误、取消或传输失败被抹成未知。error不授权重试；缺信用也不能表述为Agent未接收。输入操作3s与原Write监督独立，最终结果后有独立5s信用等待。详见[协议与API合同](../../TERMINAL_TRANSPORT_INPUT.md)。

## RED／GREEN与证据边界

- 实际原认证服务基线只有received／written，等待独立信用RED；新服务在退休之后发送精确信用，原shell计数1／PID／非export token保持。Go API从未实现的编译RED到真实服务调用GREEN，类型名与原feature常量重名的编译问题单独保留，不当作运行缺陷。
- 原Output有界5ms返回延迟复现 `input-credit: timeout`：最终结果已经可读，本轮时间片后却睡眠，未发信用无人继续唤醒。新增就绪条件后同条件GREEN，未提高期限、加轮询或每项线程。该条件证明具体调度缺口，不是Windows现场或内核Write阻塞复现。
- 合成net.Pipe让原客户端Write在对端已读完后继续持有：结果与信用先到仍不结束API／释放原Write owner。排队取消后下一条input_seq为2，取消项没有写入或消耗序号。该可控Write包装不是Windows OS调用证据。
- Go合成peer实际接收30条输入后暂不给结果，额外text明确not-sent，Probe仍可通过；连续结果与精确信用归还后第31项可达。错字节／未来序号／错binding／缺最终结果关闭原binding，已确认written证据保留。与60个control＋4个进展槽的布局准入模型分开，不称整个原生后端已经通过30项共同饱和／公平性。
- 本地248KiB编码容量拒绝不保留内存、不消耗request／input序号；已取消owner退休后typed预算归零。只读factory拒绝SubmitText且不花request ID。编码器覆盖Unicode／C0／NUL／ETX、20位序号、单次赋号、无效UTF8／长度与封闭预算，以及格式化不泄露输入。
- 真实前台公开reader在自有PTY读取精确7字节 `界🐈` 并报告匹配，退出后原shell身份／token保持。早先把Unicode直接嵌入原LANG=C交互shell命令的夹具没有得到预期结束标记；ASCII对照与编码往返、独立前台reader均通过，尚不能单凭这些证据确定shell解释／行编辑的具体分支。没有改写输入绕过它，也不宣称Windows Agent Unicode或IME现场已验证。
- 原copy／sync拒绝、重复序号、64KiB分片夹control、native等待与另一同pane连接控制继续回归；拒绝不变成传输失败或自动退出copy。

全部公开合成输入／临时私有目录和自有shell，无真实Agent、自动应答或用户终端数据／其摘要。新Python原始reader只属测试辅助，不是产品依赖。

## 检查、构建与局限

九角色及Windows交叉构建采用本轮最终冻结源；固定ZIP及原AUTH／Main／VT／pane-writer不替换，正常入口仍不注册。最终Go普通／race均以 `-count=1` 执行：各2745 pass／2个Windows条件skip（普通139.726s、race152.907s），各23包通过／4包无测试；vet、module verify通过，815份Go源码／模块输入前后逐项一致。Rust输入模块48项及实际队列／Unix PTY61项通过，部分共享模块不相加；原生Windowsbuild-tag未执行，两项条件skip仍为启动环境／script边界及PATHEXT。339目录保持设计not_run。初次完整Go检查发现旧control准入测试遍历整个扩容数组，误要求额外Input槽已被control填满；修正为保留64 control逐项断言，并另断言32 Input槽为空，不放宽原门槛。

缓存空间不足时，先核对相关编译器／Go工具已退出，仅清理任务专用可再生缓存：cargo本包缓存及24小时前的Go build-cache。源码、日志、验证二进制副本与module缓存保留；与正在编译的Rust目录分开。清理不是产品性能／内存测量，原始数目和字节另录。

Windows仅cross-build，不含原生执行／完整便携包／升级／宿主滚动条或8小时普通shell闲置。源码／二进制hash仅用于来源核查。统一key／paste／Win32直达、pointer／copy／release整操作、UI focus／Run／删除代次与排空、yank／host副作用、自动推送、A2全池／真实资源及共同饱和、行delta和完整阶段D继续开放。保持所有旧updater、删除、键盘、Markdown与提醒提交，不以text信用完成缩减完整目标。

本轮保留容量探针（Go1.27.4／darwin amd64）测得text1／16／32768／65536 B分别生成141／161／43829／87521 B逻辑消息，保留编码容量160／180／43848／87540 B，typed owner及保守暂存共同收费217／252／76672／153132 B；释放后均0。仅实际记账，不是heap／RSS、总队列或Windows资源测量。

Windows交叉构建产物：Go 27,096,064 B，SHA256 `93f9d9e7d06107b45d783eb0c56953f56fff3f1c7c55d10c3996bac88c0db0c6`；正常未注册psmux 9,780,224 B，SHA256 `814cbdf290d74464c91be6d361a7baca090740996d220eb0ddc1ba955e860922`。不是已验收便携包或可部署新profile，不执行这些Windows程序。

完整失败／复验、Go原始JSON、九角色源码、构建及容量探针见[证据附件](2026-12-04-terminal-input-credit-evidence/README.md)。最后本任务映像路径与编译器均0匹配，审计后未额外强制清理；静态核对单列，不作为Windows或资源验收。

最终静态检查：diff whitespace、产品源码500行及catalog generated一致性通过；8份相关文档相对链接目标1160个均存在，附件SHA逐项校验。Owned Rust最长451行，未关闭全部A2或Windows门禁。
