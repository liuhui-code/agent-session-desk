# ADR-0097：普通入口、通知计费与慢宿主续作

从 `40757e65da082cbf53ebcd67d78c46d1af5ea3be` 继续。**目标尚未完整完成，生产普通 profile 仍未启用 v2。** 显式验收构建现可经普通 `Backend.OpenTerminal→Manager.OpenTerminal→UI` 选择 v2；不再要求 UI 调用 candidate 方法。这是实际接线与本地进程回归，不是 Windows 普通启动／实体接受。

本轮不连接 Windows、不读用户会话／表单、不改安装、不推送或发布；updater、删除及既有传输提交保留。原始隔离日志保留在 `/private/tmp/asd-v2-default-rollout-20261207`，入库的结构摘要另见本记录的证据目录。没有收集用户终端正文、密钥、剪贴板或认证信息。

## 实现及确定性回归

### 普通打开、协商和身份

[普通后端入口](../../../internal/backend/terminal.go)、[协商策略](../../../internal/backend/terminal_v2.go)使用 runtime profile 选择策略：`transportv2runtime` 的普通打开协商 v2；生产／compact 仍保留 v1。unsupported 的旧 runtime 才允许 legacy／compact；无效能力、缺少必需功能或绑定错误不隐藏 fallback。确认过的 v1 表示经 [DialPSMuxV1Offer](../../../internal/terminal/compact.go)新建一次认证 view，保留身份与首帧检查，省掉重复 v1 probe。按键不重放。

- `56`：同一原生夹具换回基线 `terminal.go`，普通入口在缺少 v2 identity guard 处 RED；`47` 新入口及 candidate 两种入口各两轮 race 通过。真实 Unix PTY、同一个 shell／Run、显式画面应用、一次输入／滚动／关闭再开均核对。这里只强制本地适配器 kind 并镜像 Windows 拼写的 endpoint 文件，不是 Windows 或整个 `cmd/asd` 启动证据。
- `61`／`85`：六类协商与失败矩阵，各五轮 race。`84` 捕获旧回退重复 probe 的 RED；修正后旧 runtime 两次 capability 发现＋一次 view，共三条连接；原 v1 policy 两条。无效／部分 v2 offer 不打开 view，绑定失败只尝试一次。
- `89`：已协商 v1 的无效／取消拒绝及原 Dial 回归通过。`86` 初次过宽测试选择器错误启用了继承环境的 native 用例，沙箱下 new-session 超时，保留失败；不是产品输入失败或最终验证。
- `36`：普通 Manager 在 native 打开期间删除 Session，旧 view 仍被返回，RED。现在 [Manager 共用 post-bind 屏障](../../../internal/manager/terminal.go)检查取消及删除，先 Revoke 后 Close，candidate 同用此实现。`38` 三轮、`82` 删除／取消与撤权顺序五轮 race 通过；不 Start／Stop 其他 Run。

### overlay 与 CONTROL 通知

[resource.patch](../../../tools/experiments/psmux-transport-v2/resource.patch)令 popup／float rows、lowercase 与 status 拼接使用预付 CaptureText／Snapshot。保留宽格、颜色、underline 和原字段；失败锁存，整个结果拒绝，不能发送缺少 overlay 的合法前缀。

- `04` 共享池满时原 popup 仍分配成功，RED；`37` 四项实际 AppState／parser 回归及 frame_text 回归通过，覆盖 Unicode、真实超限、持有与 Drop 回收、格宽和样式。早期 `11` 的两个过滤器匹配零测试，不计作通过证据。

这里的CONTROL是后端控制协议，与键盘Ctrl修饰键不同。[control.patch](../../../tools/experiments/psmux-transport-v2/control.patch)与独立模块将原通知变成借用格式化、精确计费的完整记录：每连接64项／1MiB，正在原 Write 中的项也保留额度；单记录256KiB，最多四个 CONTROL owner，共用32MiB池。接纳后 reader 2MiB／writer 512KiB 请求栈、通道描述符及原 worker join 归属分开记录；这不是接纳前 AUTH 线程峰值已受控的证明。溢出关闭对应客户端，不再静默丢通知。`control-notify-record/bytes/shared/items` 是有限结构聚合计数，没有输出／输入正文。

原 CONTROL PTY ring 收集在分配／drain前支付 raw 与最坏 lossy UTF-8投影，锁占用时留在原 ring 延后；不再逐客户端 clone 原正文。保留上游 ring 覆盖与有损 UTF-8语义，**不是可用作 v2 增量的可靠字节流**。原通知线格式保留，未把通知/原始 OSC 直接写回用户宿主。

- `51` 实际 AppState emit 发现排队输出没有共享租约，RED；`62`／`67` 实际 emit／ring、条数／字节／全局拒绝、原持有生命周期及原格式对照通过。固定源格式覆盖22个通知实例，包括全部 variant 和 exit 有无 reason。
- `77`／`78` 首个 TCP probe 漏指定测试 Session，失败停在 send-keys；补齐明确目标。`79` 紧凑4MiB突发只形成约98KiB CONTROL数据，队列压力未建立，负控保留。不能以 producer 字节数冒充队列中的实际字节。
- `80` 改用公开、有限、可停止的 paced PTY producer；由结构 refusal 计数确认真实字节／条数分支。`81` 五轮 race，每轮拒绝前仍有103–106次同 pane v2 probe、拒绝后100次；p99最高861µs、最大1,084µs，仍低于原50/100/250ms门槛。慢客户端显式断开；原 shell PID保留，producer退出后可继续输入。不是 Windows ConPTY／实体宿主证据，也没有将此测试写成慢 native resize 公平性。

**CONTROL 未完整闭合：**命令输入／解析临时物、命令回复、动态订阅／窗口／binding cache 的全部准入和计费仍是本地工作。不能用通知层通过标记整个资源门禁完成。

### 慢宿主与固定 Bubble Tea

固定 Bubble Tea **v2.1.2** 的两个已复现锁边界：`cursedRenderer.flush` 持状态锁执行实际 Write，`Program.flush` 持 Raw 准入锁执行实际 Write。采用[固定小补丁](../../../tools/experiments/tea-output-isolation/output.patch)：准备不可变当前字节后释放状态／入队锁，原物理 Write仍按原执行序列完成；不新增异步 stdout 执行器、无界队列或提前成功。View只保留最新值；Raw待写上限512KiB，按序、单次投递，超额不送出。错误和短写保留首因，不重放；关闭仍等待原 Write。

- `12` 原实现两种 Write 持有都阻塞连续两次表单 Update，RED；第一次只检查一次 Update 的探针不充分，`10` 保留，不作 renderer 因果证据。`15` 未修改源的 AST分片仍 RED，排除 splitter 自行改变行为。
- `25` Raw上限未接入的版本 RED。`29`／`40` 五轮 race 的 view／Raw慢写、超额拒绝、原错误／短写、无重复及原调用未返回不能退休均通过。`39` 首因测试一度把既有安全脱敏 wrapper 当作保留原 sentinel 的层，改成直连受控 writer检查框架首因，observer回归分开；不移除产品错误脱敏。
- 原库完整测试在 `30` 捕获正常退出时清理误吞 capability 查询的回归；修正后 `35`、正式副本 `60` 原完整测试 race均通过。原 unmodified 对照 `24` 通过，未删原用例。
- `63` 同一191×69／每轮1000输入／快 sink与100ms sink，各五轮：快 sink p95=4,356–4,386µs、p99=4,486–4,604µs、max=19,591µs；100ms sink p95=4,369–4,449µs、p99=4,482–4,823µs、max=21,105µs。各5000输入未丢／重复。实际表单/Tea程序，终点是 Update；不代表 Windows像素、Agent回显或500×200密集终端全路径。

来源为[官方固定 renderer](https://github.com/charmbracelet/bubbletea/blob/v2.1.2/cursed_renderer.go)和[Program](https://github.com/charmbracelet/bubbletea/blob/v2.1.2/tea.go)。module ZIP SHA256 `234d50d77b43e87b1629c43295be45799352b1d088871eddf292a9bf950e1627`，MIT／Copyright 2020–2026 Charmbracelet，原 LICENSE保留。Context7只返回beta.6概览，未据此升级或断言稳定版API。通过明确 go.mod replace 使用90份分片源／原测试；AST分片保持声明、初始化文件顺序、平台后缀和构建约束，生产Go均≤500行。CI校验源／patch／manifest并另外跑嵌套模块原测试；发行packager另带原MIT LICENSE。

## 固定构建、资源与兼容边界

psmux发布ZIP仍 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`；固定上游 `20aa1d7254ee93f64dafa059ef89341d9767470a`，tar `1eec5930cf878ee543488400c4038becded815cee3f7c63b47528b34b9805844`，原MIT许可。Cargo.lock不改。

`76` 新 Windows psmux交叉构建成功：10,196,992B、SHA256 `902631263c3f8cf90eb85880ff4314c6db15a409ab598235c853b77c5357222a`。ConPTY `e971856f89748dc3b458125e9afdd79b5e9574a7c937676116d3cbbd3b71f492`／OpenConsole `b17e48b07ef153b420f0a6e178bacd31fb4c3390e21ae746586213fc0719a775`不变。仅更新显式验收 profile，`87` 实际三文件摘要验证通过。旧4edd验收包保留；安装合同不同，program-only U/R不得跨 runtime，不能复用旧 native contract认证新字节。

`83` 固定 Alpha5 Go、当前显式 v1 Go API与新／旧源码 runtime 的真实Unix PTY互通，各两轮race通过，原shell保留；旧runtime没有虚构v2。`88` 初次Windows Go构建误列不存在的资源UI目标，失败保留，实际四入口为 asd／asd-launch／asd-fixture／asd-pet；最终构建记录另附。协议互通、交叉构建、原生加载／升级回退三者分开。

`68` 首轮完整Go普通／race各2944项通过，189测试skip（另5个无测试包，JSON合计194个skip action）（大量显式runtime/资源用例未在这个清空ASD环境的入口执行），23个测试包／5个无测试包分列；vet／mod verify／catalog／source／工具单元检查通过。不沿用前轮39个runtime角色的执行当作新字节通过。最终源变更后的重复检查另附，339 catalog仍 designed/not_run。

`69` 完整恢复后的Rust Main：4769通过、92失败、1 ignored；与固定基线92个失败集合逐项相同，新增／消失均0（`72`）。这是实际非Windows执行，保留原StubMasterPty/StubChild布局替身边界；不称全套绿，也不因共有而豁免。最终计费／边界变更后的`95`为4771通过、91失败、1 ignored，无新增失败；少的仅为既有不稳定计时用例`sync_gate_flood_inside_an_open_frame_stays_linear`，不作已修复或门禁豁免。

## 剩余完成条件

本地仍需实现／闭合：CONTROL命令／回复和动态状态的全部预算；同步native resize与capture/copy parser锁、off-focus pane的公平性；完整慢宿主／密集终端与交互矩阵，及固定新字节的完整故障矩阵复验。它们不是Windows离线造成的全部外部阻塞。

必须外部原生条件：固定三文件Windows加载与实际ConPTY；普通默认shell、真实Agent、键盘／鼠标／剪贴板／IME、最小化恢复、Windows Terminal最右侧滚动条和慢宿主；原生完整便携包与真正update contract，Check／Stage／Apply／Rollback及旧runtime拒绝边界；普通shell自启动起无Agent的8小时闲置、原PID/Session/Run不变且后续能输入。Windows未启动，以上未执行，未改或连接用户安装。

生产推广须满足ADR-0097第9节后，原子选择已接受runtime和普通profile的v2策略，再以普通`cmd/asd`路径验收；本轮不能只因入口接通或pong成功就修改生产默认。没有推送／发布，不宣称 Windows freeze／timeout现场已解决。


## 后续核验补记

`96` 的500×200／1与5 Session、真TCP慢消费者、五会话从无View到普通／密集后关闭，共20个子场景通过。但该Unix executable实际是debug（25,522,184B），与前轮release基线（7,177,144B）不一致，`93`亦同；不能据它判断RSS／CPU回归或宣告原资源目标通过。保留完整测量，未调整8MiB／16MiB目标，按原release条件另建并复测。

`98` 三轮race，每轮两个v2＋CONTROL打开关闭周期：原reader／writer请求栈确实计入共享池，最终额度精确回到原查询基线129B；未把即时773B／257B退出采样写成泄漏，也未将lease归还等同OS RSS归还。

`94` 恢复的完整Windows Rust测试目标交叉编译通过，未执行。`90` 四个正确Go Windows入口交叉构建通过，保留dirty build-info；干净提交构建及其摘要另记，不复用历史native update contract。


`99`按原release配置重建Unix runtime：7,173,072B／SHA256 `715b7982ea51d96df5534b60a62f33dccc00cbf1e8d69579adfdb47cd2fefb37`。`100`无本轮其他重负载并行，原三组各五轮／20子场景通过；10,000次正常写回执p99=248–327µs，5,000次真实TCP压力写回执p99=280–529µs，最大1,546µs。五会话native RSS增量2,977,792–3,043,328B，加入密集500×200后13,967,360–14,172,160B，低于原8MiB／16MiB目标；未提高预算。Go quote在关闭后0，原shell仍可用；native即时退出采样与精确owner退休的`98`分开，RSS不保证回基线。这里没有TUI实体显示、Windows working set或off-focus任意pane证明。

`103`从原固定ZIP重新准备Bubble Tea副本，90份文件及整个source manifest逐字相同。Windows checkout的原始LICENSE／golden／manifest字节由gitattributes保留；Windows门禁也已接入固定源校验及原库测试，仅为可执行准备，未冒称Windows已运行。


`102`最终源普通／race各2946项含子项通过、191测试skip，另5个无测试包（原JSON的196个skip action包含这5个包）；23个有测试包／5个无测试包；普通90.30s、race96.03s。显式native／资源用例在上述独立入口执行，不将skip算作通过或删用例。vet／mod verify／catalog／source／副本验证／16项CI工具测试均通过；1285份Go／Rust／Python／PowerShell及根module输入前后摘要完全相同。`101`另有7项release工具测试通过。新增行为不修改现有339项设计catalog的执行状态。

`104`显式新runtime profile的updater／CLI／backend race回归单列，用隔离安装与本地服务验证逻辑合同和拒绝边界；不是Windows文件替换／加载的实机证据，用户安装未操作。


`105`在最终普通Go检查后，仅把Windows长期门禁的backend打开改为普通`OpenTerminal`并要求验收profile；脚本总是显式编译`transportv2runtime`，保留原测试名／参数。`idle_8h_gate`与要求固定三文件bundle的`full_8h_gate`分开，未降低门槛。Windows backend测试目标交叉构建与16项脚本工具回归通过；这两处Windows专用测试／脚本未执行，普通Go生产源码与`102`相同。


暂存检查`106`发现固定上游的三份issue/workflow模板原有空白及unified patch上下文被当作Go缩进，未改写校验源。只对三份原样非产品模板保留字节空白，对patch容器的上下文关闭对应误判；准备器另严格拒绝真正新增Go行的尾空白／space-before-tab，正反输入保护和17项CI工具测试在`107`通过。生成Go仍接受普通源码空白与500行检查，未放宽产品门槛。


## 本地代码提交与干净构建

代码与首批证据提交为`e73a6cb939a9e6468dcdc7fa095b3c782794fa3a`，保留40757e65及其全部祖先。`109`从该准确干净提交构建四个Windows Go目标，逐个确认完整revision、`vcs.modified=false`、Windows/amd64；仅交叉构建，未执行。build-info／大小／摘要见证据索引。

`111`在`build/transport-v2-default-e73-20261207`保留独立三文件runtime、固定源ZIP／manifest和干净Go程序；236份源成员逐个按原manifest复核，不复用历史native contract。没有新update-contract或正式便携包，没有绕过原packager原生Check／Stage／Apply／Rollback条件。`110`只读核对28个去重后的精确登记临时映像，0匹配；不读取进程参数／环境，不称完整OS子树或Windows清理证明。

最后补存被全局log忽略规则隐藏的本目录已脱敏结构日志；不修改生产源，不覆盖代码提交。未推送／发布，未改变用户安装。
