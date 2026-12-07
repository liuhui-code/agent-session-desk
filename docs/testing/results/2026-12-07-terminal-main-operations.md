# 终端 v2：Main 捕获与原生 resize 隔离

从本地 `c49fe58a` 接续 ADR-0097 §6.7；不推送、不发布、不操作用户安装或会话。所有进程为私有配置、registry 和临时目录中的公开合成 shell／PTY。Windows 离线，无 Windows 执行、真实 Agent、宿主绘制或八小时闲置通过声明。

原始证据、失败和来源索引见[本轮证据](2026-12-07-terminal-main-operations-evidence/README.md)。数字前缀是本轮原日志编号；中间二进制与最终二进制分开，不沿用前轮通过。

## 确定的阻塞与修改

`03`：目标 parser 被占用 200ms 时，原 `transport_capture` 在 Main 等待 208.21ms。它还调用全局 `sync_copy_snapshot`／`sync_copy_freeze`，会接触无关后台 parser；metadata highlights 又做第二次 parser 观察。

现在 [transport_capture_source](../../../tools/experiments/psmux-transport-v2/transport_capture_source.rs)只准备原目标，使用 try_lock；锁忙和 poison 分开。行、尺寸／模式、history 及修订号在同一 guard 中取得，metadata 不再重新锁 live parser。冻结 copy 画面不等后台 live reader。锁忙不产生半帧或假 terminal error；[deferred](../../../tools/experiments/psmux-transport-v2/transport_main_deferred.rs)保留原请求 Box、输入／回复额度及原期限，固定五槽、10ms 后返回同一 Main FIFO。关闭取消，恢复再次核对原 Session／pane／writer，重复提交／过期不会重新授权。

`16`：原 viewport handler 的 MasterPty resize 延迟 200ms，实际占 Main 206.49ms。`50`：同 backend 两个原生 pane 中，仅后台 B 的原 resize 边界延迟 900ms，A 的 Main checkpoint 超过 250ms；不是只测独立 pong 或另一个 Session server。

[native_resize_job](../../../tools/experiments/psmux-transport-v2/native_resize_job.rs)和[plan](../../../tools/experiments/psmux-transport-v2/native_resize_plan.rs)将物理 resize 与 parser 尺寸更新放入同 pane 既有 writer FIFO。窄平台接口取得同一 PTY 的可移动 resize handle，Windows共享原 ConPTY 内部对象，Unix复制原控制 FD；不生成新 PTY、进程或 Run，不每次新建线程。Main 保留原几何政策，只非阻塞消费完成状态。

描述符、native 队列槽、Ticket、Plan 及句柄在分配／克隆前计入原池，句柄最多 16、每 pane 一个在途 resize；忙时保留同请求，不重新计算用户操作。第一帧、viewport 及 view 关闭后的尺寸政策使用完成屏障，关闭／reap 可保留一个最新后继尺寸。已排队输入不跨越原 resize；入队不能报告 applied，失败／取消不重放。`57` 又发现完成通知早于句柄析构；修复为实际析构、归还原作业容量之后才发布完成，`59` 验证。OS 本身不可取消的调用仍保留资源，不声称三秒能强制取消系统调用。

## 实际回归

`59` 的七项 capture、五项 native resize，以及已有 encoding／copy authority／Main 批次回归通过。覆盖目标／无关后台 parser 忙、冻结 copy 不等 live reader、同请求和序号只发一次、关闭／换 Session 后不复活、慢原生调用、实际退休屏障、过期与关闭前不调用 OS、OS 失败不报 applied／不重放、旧 parser 完成不修改替换对象。

`94` 最终源码夹具五轮：120×32 容器、两个水平 pane，resize 到 160×40，A 实际 79×40；后台 B 每 10ms 写一块 4KiB 红色合成输出，合计 409,600B，再在原 resize 调用前受控等待 900ms。后台生产耗时 1.27–1.33s，单次 Write 最大 314–382µs；该数是生产者总量，不冒充已解析／积压字节。每轮确认延迟边界进入、实际调用一次，A 的原 shell 前台 raw reader 精确收到 100 个 `x`，没有重复或换身份。

| 指标 | 五轮结果 |
| --- | --- |
| A 的 Main checkpoint | 16.21–20.41ms，均低于原 250ms 限制 |
| A 的 Main `display-message` 回复，含 CLI 启动 | 12.98–14.00ms |
| A 输入写入回执 p99／max，每轮 100 次 | 552–764µs |
| 后台 B 原 resize 调用 | 每轮一次，完成后原 scope 保持 |

`66` 无故障后端通过 viewport／manual policy／Unicode／OSC8 与旧格拒绝；复制 spy 测试误传无 spy 后端，按前提失败，不能算产品 RED。该平台原 clipboard helper 是非 Windows no-op；`80` 使用独立 spy 产物后，原复制键／prompt／绑定／yank 生命周期两轮通过，不触碰系统剪贴板。

`89` 最终无 spy release 路径的输入／通用键／paste 模式、鼠标、copy 状态、viewport／行增量／OSC8、CONTROL 饱和与 idle 监督通过。历史 runtime 一项误传目录导致两轮启动失败；`93` 改用同一已冻结可执行文件后，新旧 runtime 与 Alpha 5／当前 Go 客户端两轮互通。两类夹具错误原样保留，不用盲目重跑掩盖产品失败；resource／soak 的显式 skip 单列。

`53/63/76`：相同私有环境下复跑固定上游完整 Main 套件，基线 4,798 通过／92 失败／1 ignored，新代码 4,810／92／1；失败名字集合完全一致，没有新增或移除。原始计时失败仍在，不豁免，不称完整 Rust 门禁绿。`81/82` 从最终生产源正式恢复测试输入，与实际测试树全部 1,663 成员逐字相同。Windows 完整 Rust 测试目标在 `78` 交叉编译通过，未执行。

`68/74` Go 普通／race 各 2,939 通过、202 测试 skip、23 有测试包通过及五个无测试包；显式 native 另列。`69–71` runtime／CI／release Python 工具最终各 10／17／7 通过（runtime最终为`101`）；vet、module verify、339 项设计 catalog 结构检查与 500 行检查通过。Rust 自有模块最大 475 物理行；未把复用的固定上游长文件改记为自有短模块。

`97` 在其他编译／功能测试结束后独立完成原20个资源子场景：500×200、每行两样式run、1／5 Session各五轮的10,000次输入，p99=255–385µs、max=456µs；真实TCP停读五轮5,000次输入，p99=287–539µs、max=716µs。五会话120×32启动RSS增量3,182,592–3,313,664B；加入一个每行100色run的密集500×200后13,885,440–14,204,928B，低于原8MiB／16MiB目标，未提高上限。关闭后Go quote为0，保留原shell/history的OS RSS不保证立即回基线。`95`开头与六次普通入口功能检查重叠，原样保留，以无重叠的`97`作对照。此为本地进程／传输合同，非Windows working set或TUI实体延迟。`96`显式profile的普通／candidate OpenTerminal各三轮通过，私有夹具强制adapter并镜像endpoint拼写，仍不是Windows cmd/asd启动验收。

## 固定构建与兼容

Go 1.27.4、Rust 1.95.0；固定发布归档 SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`。原测试输入 `20aa1d7254ee93f64dafa059ef89341d9767470a`／MIT；Cargo.lock 保持 `36d4f0b7c3a141c1baab7b9d1a1810a654d2438a7d084e4ff28a9657a97b6164`。独立实现机制，没有复制 iTerm2 源码或升级依赖。

最终 source 各 253 成员：普通 manifest `8dca3691f88f4d6a45c9a30b3c18deb8590da5d7e2d7a39088c30ddeea63d446`；显式验收 `159b120de988450add225cb6e8624936bde1a9d1d205701d066643ee845a18fd`。后者只更改声明的能力注册入口。`104–106`从固定归档重新准备，两份整个manifest逐字相同；`100–103`补准备器symlink拒绝回归，未改变已测故障夹具的源或manifest。

| 无 spy／无延迟产物 | 大小 | SHA256 |
| --- | ---: | --- |
| 本地 release psmux | 7,214,160B | `43232e83484fde3a71040659ec2379b3ea15feafaa4501f8ec559b023044dd83` |
| Windows psmux.exe，交叉构建 | 10,263,040B | `7dcfe3d0031ce4a0f916d923209422eae067d18adb23b817d4161eef38f90260` |

ConPTY／OpenConsole 两份 DLL 维持前轮固定字节。`88` 对真实三文件隔离 bundle 校验及显式 profile 的 backend／updater／CLI race 合同 251 通过、2 skip；`90` 普通 profile 拒绝新候选。更新仅改变显式验收 pin，普通程序不接受该 candidate bundle，program-only U/R 不能跨 runtime 摘要。此非原生 Windows Check/Stage/Apply/Rollback 或正式 portable 验收。

## 剩余完成条件

本地仍须完成复杂格式的递归／loop／中间分配／同步 `#()` 与 CONTROL 结果 producer 计费；legacy 未跟踪 Bytes／InjectPaste 及整次 paste 准入；原生 copy 键／刷新／搜索和 legacy resize/capture 的其余同步锁与 CPU；任意非选中 pane／float、legacy 共存的完整公平性。当前双 pane 证据不能扩大为所有这些路径已完成。

Windows 单列：固定三文件加载、完整 portable 和实际升级／回退、普通 shell／真实 Agent 的键鼠／clipboard／IME、慢宿主／Windows Terminal 右侧滚动条／最小化恢复、保持原 PID／Session／Run 的八小时纯闲置后输入，均未执行。

普通无标签 selector 仍为 false。显式验收构建的普通 OpenTerminal 路径已有局部实际证据；只有 ADR-0097 适用 A/B/C 与 D 通过后才切普通默认并重验。本轮未将 goal 标完成，没有推送、发布或替换安装。

## 本地提交与干净构建

实现、ADR及首批证据保存为`11c75f3fd2f621624d5e630be6b8c701848bc2cc`；其祖先保留c49fe58a及此前updater／删除／传输工作。`110/111`从该准确干净提交，使用`-trimpath -buildvcs=true`交叉构建ordinary与transportv2runtime两种profile的asd／asd-launch／asd-fixture／asd-pet，共八份，均核对revision及`vcs.modified=false`。构建通过不是Windows执行。

`113`将八份程序、显式candidate三文件、253成员逐个验证的源码ZIP及摘要保存于本地`build/transport-v2-main-11c75f3f-20261207`。ordinary程序与candidate材料分角色存放，不能视作已验收普通包；无原生update-contract，无正式portable接受。`112`只读核对20个本轮私有精确映像路径为0匹配，没有读参数／环境，未终止其他进程；不作完整OS子树或Windows清理证明。未推送、发布或替换用户安装。
