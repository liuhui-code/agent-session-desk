# ADR-0097：CONTROL 准入、完整记录与公平性续作

从 `573bdd6c` 接续，保留此前 updater、删除、输入及紧凑帧成果。**v2 整体尚未完成，普通无标签构建尚未启用。** 本轮完成以下实际实现和本地回归；不以部分通过替代 ADR-0097 第9节，也不把本地缺口全部归因于 Windows 离线。普通 `OpenTerminal` 已接线的验收 profile 与产品默认 profile 继续分开。

原始隔离证据目录 `/private/tmp/asd-v2-control-admission-20261207`；入库的结构证据见[索引](2026-12-07-terminal-control-admission-evidence/index.json)。全部 PTY、端口、文件与前台 reader 均为独立公开合成夹具，不观察用户安装／会话，无 Windows 连接、推送或发布。只保存结构计数、测试结果和源／构建摘要；没有用户输入、画面、form、认证、剪贴板或签名 URL。CONTROL 是后端控制协议，不是键盘 Ctrl 修饰键。

## 实现与回归

### 原 connection reader 的接纳和完整记录

[connection_readers.rs](../../../tools/experiments/psmux-transport-v2/connection_readers.rs)在 listener 创建原线程之前支付原2MiB请求栈、1MiB初始记录读入包络及描述符；最多12条，仍受共享32MiB池限制。原 JoinHandle 留在有界数组，真正结束并 join 才退休；没有新事件线程或无界待 join 队列。accept 时回收完成项，无新连接时可保守保留到下次 accept。v2／CONTROL 不再双算同一 reader 栈。拒绝新 socket 不在 Main／listener 同步写错误；既有 client 不被替换。

[control_line.rs](../../../tools/experiments/psmux-transport-v2/control_line.rs)使用分配前收费、精确容量的完整 LF reader：AUTH 256B、初始 selector／legacy命令256KiB；CONTROL后续64KiB，PERSISTENT／TARGET后续256KiB，均含 LF。可重试读取超时保留原部分记录，包括 UTF-8 标量中间；仅完整且合法 UTF-8 记录进入原解析器。部分记录首字节起30s绝对期限；完全空闲没有此期限。过长、半行EOF、坏UTF-8整体拒绝，不投递前缀、不截断。

- `04→06`：原 `clear/read_line` 的半行EOF、超额及分段 UTF-8 RED→GREEN。`01`缺少独立 harness 模块是编译夹具错误，保留；不作为产品 RED。
- `30→36`：前版真实 runtime 的三个 CONTROL 用例失败；当前五类 native 用例各三轮 race 通过（15次），覆盖5.3s读超时、完整引号／Unicode、半行EOF不注入、超额只关闭相应连接、原 pane 后续仍可输入、真实慢 CONTROL 消费者。
- `36`还用16条不发送AUTH的新 socket 建立真实接纳压力；每轮7条被拒，200次既有v2 probe最大632–757µs。共享请求容量峰值33,372,221B，低于32MiB；精确 owner 最终回原查询基线。此值不是 RSS 或 OS 栈提交量。
- `137`新增真实TCP→原 `handle_connection`→原 Main channel测试，拆在 UTF-8 标量中间，跨实际 legacy 10ms batching超时仍只交付一个完整payload。接收端受控，不能把它称为完整 PTY 测试；原异步writer退休也等待并核对，避免污染后续共享池用例。
- `133→134/135`：同一真实 PERSISTENT／原 Main／PTY→前台 raw reader 探针，前版运行时 RED；当前五轮 race 逐字核对 Unicode，随后另五轮加入普通 Enter，核对精确7个UTF-8字节＋一个CR，顺序不变、无重复。只断言公开合成结果标记，不把终端草稿回显当交付。

`102–131`保留探针修正过程：最初对 PERSISTENT 使用仅适合其他协议的 display-response 预期，后续 sink／目标／CRLF／脚本输出预期均未建立。结构 trace 表明完整命令已到 Main，目标接受输入且原 native writer 开始处理；此 trace 不在正式 runtime。`131`不加等待的同脚本也失败，不能把它归因于部分记录。改为上述受控 raw reader 后得到可归因的 RED/GREEN；没有宣称原脚本失败的根因已查明，也不把失败记录删除。

### CONTROL 命令、正常 EOF 与动态状态

[control_command.rs](../../../tools/experiments/psmux-transport-v2/control_command.rs)在 split／coalesce／tokenize／normalize 之前收取原字节256倍的保守解析包络；alias在clone前按其字节增加预留，超过64KiB拒绝。每CONTROL连接最多64个未完成Main请求，跨记录共享。owner随原FIFO的wrapper到原处理结束，Scope退出或调用方超时不能提前归还。原稳定的input-before-capture分类穿透wrapper；未进入CONTROL scope的原sender语义保留。

正常EOF停止新接纳，完整已接管命令仍排空；资源失败与正常结束由首因锁存的三态区分，只有失败或30s到期拒绝迟到未执行命令。原结果block使用预付 CaptureText，失败拒绝整块。此处并未收费全部原结果producer／复杂格式中间分配。coalescer生成的 `send -H`补齐原空handoff回复，防止已入队却误报 `%error command timed out`；`%end`仍不代表 native written。

- `86`捕获正常EOF错误取消已接管命令的RED，三态修复后`96/118`通过；真实原Main被公开有限格式job占用时，完整命令排队、连接完全关闭、原reader退休后再释放Main，命令仍只执行一次且原shell可继续使用。
- 最早`102`使用TCP半关闭并等待读取结束，在刻意阻塞Main时超时；后续测试明确验证完全关闭的正常EOF合同。该半关闭组合未签收，不能与普通EOF／畸形部分EOF用例混为一项通过。
- `91`真实coalesced-send的false-error RED；`96/118`补回复后通过。Main channel断开时同步失败并退休自己的owner，不能返回成功handoff。

[control_dynamic.rs](../../../tools/experiments/psmux-transport-v2/control_dynamic.rs)用每CONTROL额外2MiB请求容量，限制64个subscription、256个pane/window条目；名称／target／format／cached value按容量分别限制256B／1KiB／4KiB／8KiB。允许满额时更新已有key。移除原四阶段全图clone，单次只保留一个working value，失败关闭所属client。每client每turn至多一个到期值，轮转client和该client的subscription cursor，2ms只在求值之间检查；不是可抢占求值器。

`65`用每50ms推进的真实调度节奏发现64个subscription只服务20个的RED；轮转cursor后`70/96/137`覆盖64项均能服务、容量与替换、预算拒绝及回收。原复杂格式、loop／递归及 `#(command)` 同步行为没有静默改成空值；它们仍是必须继续解决的本地边界。

### Main 批次与画面观察

[main_batch.rs](../../../tools/experiments/psmux-transport-v2/main_batch.rs)每turn最多从原FIFO取64项再做原稳定排序，后续项留原channel；固定descriptor／sort scratch预留在冷启动任何AppState、registry、listener或shell建立之前。`47`原无限drain一次收129项的RED；`65/79/137`核对64项及尾部FIFO。`73`完整原Rust审计捕获将startup budget拒绝放在后续路径的两个新增失败；移到第一步后原审计恢复，未删用例或增加白名单。

[transport_view_notify.rs](../../../tools/experiments/psmux-transport-v2/transport_view_notify.rs)对被占用的parser使用非阻塞观察，保留原key／dirty／announced直到下一turn；不能将锁忙判成目标消失或新画面。`22`持锁150ms时原Main观察阻塞155.84ms的RED；`26/96`修复后低于30ms，后续仍发现真实变化。只解决观察路径，原capture／copy／native resize尚不因此隔离。

## 固定构建与兼容性

固定psmux发布ZIP SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`；测试输入官方commit `20aa1d7254ee93f64dafa059ef89341d9767470a`、MIT。Cargo.lock未改，新模块独立实现，没有复制iTerm2代码。`114`从固定归档重新准备，生产全部源成员与整个manifest逐字相同；新增connection-loop测试只在cfg(test)隔离树登记，不进入生产manifest。

`99`冻结的无spy／无延迟 runtime：

| 产物 | 大小 | SHA256 |
| --- | ---: | --- |
| 本地release psmux | 7,181,320B | `aa69631738190646cc0503a2a995cb896acfeda6b02fd2fd90fc9e8ff8ed4c94` |
| Windows psmux.exe交叉构建 | 10,213,376B | `8cc34b0d76f8feed5aee3f1d97469ea9d209396c19afe09e1b3617d7ea7af1f5` |

显式验收manifest SHA256 `8eddabdb3ec4e5cecefc93b84818031c0e67bfdd0fa411282c44179d9113f6fe`。debug／trace二进制单列，不能用于release RSS对照或正式runtime pin。ConPTY `e971856f89748dc3b458125e9afdd79b5e9574a7c937676116d3cbbd3b71f492`、OpenConsole `b17e48b07ef153b420f0a6e178bacd31fb4c3390e21ae746586213fc0719a775`维持原字节。

`118`新release的实际PTY交互矩阵两轮通过，包含text／通用键、真实paste模式、SGR／legacy UTF-8鼠标、viewport／copy／resize／Unicode／OSC8／行更新、多client／非选中窗口、idle监督、历史Go与旧runtime互通和CONTROL压力；`119`验收profile的普通 `OpenTerminal` 与candidate各三轮通过。后者只在私有夹具强制适配器kind并镜像endpoint拼写，不能称Windows `cmd/asd`启动验收。`122`实际三文件bundle下显式profile的updater／CLI／backend race合同通过，`123`普通profile拒绝新candidate bundle通过；program-only U/R不能跨runtime摘要。`121`源ZIP及runtime材料逐成员复核，**没有**伪造native update-contract或完整portable接受。

Windows Rust完整测试目标在`127`交叉编译通过，未执行。最终Go检查、资源复测与干净提交构建另附实际结果，不能沿用中间源检查或debug资源数据。

## 尚未完成与默认启用条件

本地仍有：原格式求值中间分配／递归／同步子进程和CONTROL结果producer的完整账目；没有v2 delivery tracker时legacy native Bytes／InjectPaste的保留与整次paste准入；同步native resize和capture／copy parser锁隔离；任意off-focus pane与全部慢宿主／密集终端公平性；固定最终字节的完整故障矩阵及未绿的原Rust门禁。单次64项和2ms检查不能抢占其中一个同步阻塞调用，不能据此签收。

Windows外部门槛：固定三文件原生加载及真实ConPTY；完整portable／原生update Check/Stage/Apply/Rollback及旧runtime拒绝边界；普通shell与真实Agent的键鼠／clipboard／IME、最小化恢复、宿主最右侧滚动条／慢输出，以及原PID／Session／Run保留的8小时纯闲置后输入。当前Windows不可用，这些未执行，未操作用户安装。

普通／compact仍 `selectedV2Transport=false`；显式验收profile走普通入口的v2不是用户普通构建默认v2。ADR的生产切换须在A/B/C适用项与D实际通过后，将固定runtime身份和普通selector一起原子切换，并从普通`cmd/asd`路径复验。本轮不降低此门槛、不宣称timeout／freeze现场修复、没有推送或发布。

## 最终本地复验

`139/140`最终Go普通／race各2,939项含子项通过，201测试skip，另5个无测试包，23个有测试包；native显式用例在独立入口实际执行，不把skip算通过。`141/142/144–148`的vet、module verify、500行检查、17项CI工具、7项release工具、固定Tea90份源校验及339项设计catalog检查通过；`143`误用`--check`报错，正确命令为`check --generated`，失败保留。catalog执行产品测试仍为0。

`137`七组最终Rust定向回归通过；`138/150`完整恢复套件4,799通过、91失败、1 ignored，与固定前版92失败相比无新增，少的一项是旧有不稳定计时用例`sync_gate_flood_inside_an_open_frame_stays_linear`，不作已修复或豁免。初次完整套件`73`额外的两项源审计失败已在`79`修正；不能把历史中间结果混算为最终绿。

`118`包含子项的80次native pass、`119`6次普通／candidate打开pass。`122`251项pass／2项skip，逻辑update合同与真实Windows替换分开。`135`独立5轮按序Unicode＋Enter精确字节pass。

`151/153/155`按原release配置、500×200、样式密度及五轮执行20个资源子场景；重负载构建／测试结束后测量。正常10,000次写入回执p99=245–338µs，max=701µs；真实TCP停读5,000次p99=218–539µs，max=1,425µs。五会话120×32 RSS增量3,207,168–3,289,088B，加入一个密集500×200后13,864,960–14,299,136B，均低于原8MiB／16MiB目标；未提高预算。Go quote在关闭后0；native按原owner退休另查，不要求OS RSS立刻回基线。这些不是TUI实体反馈或Windows working set。`151`选择器只执行第一组，另外两组在`152`因缺独立开关skip，`153`显式开关补齐并实际通过，未把skip冒作通过。

`154`除普通生产source／manifest逐字重现外，也从该正常源重新运行正式candidate准备器，验收source与整个manifest逐字一致。普通manifest为`48d09c023ce2673971a8f423e440617f721cb257f4cea5b49a6d5992d9c3225d`；候选只改变所声明的两处能力注册／feature入口，生产仍未启用。

## 本地提交与干净构建

代码及首批证据保存在`1e617d2e3c675adb0339e790f44ded2abb7817b5`，其祖先保留573bdd6c及此前全部工作。`156`从此准确干净提交构建 ordinary无标签／transportv2runtime验收两种profile，各四个Windows目标 asd／asd-launch／asd-fixture／asd-pet；八份build-info均核对完整revision及`vcs.modified=false`。只交叉构建，未执行Windows程序。

`157`用最终恢复测试树重新交叉编译完整Windows Rust测试目标通过，仍未运行；与`127`的较早测试树分开。生产PE未改变，新增connection-loop test只在cfg(test)树，不能据此重新声明runtime身份或执行证据。

`159`在`build/transport-v2-control-1e617d2e-20261207`保留两种程序、三文件candidate runtime和精确源ZIP，245个源成员逐个核对manifest。ordinary程序与candidate runtime材料分别存放：前者仍要求旧runtime合同，不能把二者装配为已验收普通包。没有native update-contract，没有正式portable包，不绕过Check/Stage/Apply/Rollback门禁。八份程序及材料摘要见证据索引。

`158`只读核对本轮23个去重精确映像路径，0匹配；没有读取进程参数或环境，不称完整OS子树或Windows清理证明。用户安装与日常会话未操作，没有推送／发布。当前剩余本地事项及Windows外部门槛仍以上节为准，目标没有被标成完成。
