# 终端 v2：有界基线恢复与后续门禁

日期 2026-12-06。起点 `e197f9ce`，沿 ADR-0097 §5.5；保留此前 updater、删除、输入、紧凑帧及行增量提交。本轮仅隔离本地开发／验证，没有连接 Windows、操作用户会话或安装、推送或发布。完整目标仍未验收，正常 runtime/profile／默认 selector 不开放 v2。

## 行为与权限

- 新增可选 `view-resync-v1`（8192，依赖 line-delta-v1），Go／实际 Rust 同连接协商。合法完整 delta 的 base 缺口／本地基线丢失才申请；scope、schema、帧边界、几何及限额错误不进入恢复。
- `view_resync` 引用本次弃用画面的准确 epoch／seq，独立 `view_resync_result` 后是新 epoch 的完整 checkpoint。同一 socket／decoder／binding／pane，原本地 Session／Run／View／删除代次不变，不启动 shell，不重放输入。
- 至多一个恢复子操作，复用原 ACK 进展预留槽；原更新和子 Write 结束前不交付成功或归还仍执行的额度。连续恢复最多两次；重建及其 ACK 不清零，只有之后正常更新得到完整画面、ACK 实际写完才清零。
- 旧／重复逻辑画面先完整 typed 校验，再退休；不前移画面、基线或健康证据。仅可合并回送已有累计 ACK。服务端旧 ACK 不授权当前画面，物理 ID 重用仍拒绝。两项固定弃用身份，不保存历史或原始正文。
- 原 30s 总期限不随恢复／pong／旧帧续期。新增回归实际发现旧帧会抹去“等待新首帧”的 5s 期限，现恢复原绝对期限。损坏、失败或超时保持原首因并只读，不用重连伪装修复。
- 旧完整 Screen 可继续显示。恢复时旧格暂停链接／表单授权，原 pending 不清除；现有一秒观察投影为 SYNC／WAIT?，不冒充 LINK 或 FREE。隐藏旧输入光标、撤销焦点装饰，新完整 Screen 仍须原 target Apply。文档异步解析另核对 epoch，恢复后不能打开旧点击目标。

代码入口：`wirev2/capability.go`、`view_update.go`、`checkpoint_control.go`、`endpoint_failure.go`；Core `v2_recovery.go`、`v2_dispatch*.go`、`v2_control_health.go`；Connection `frame_sync.go`；UI `workspace_document.go`、`form_inference.go`、`attention_observation.go`、`workspace_view.go`／`workspace_presentation.go`；session／pet 的同步投影。原生为 `transport_endpoint_control.rs`／`state.rs`／`runtime.rs`，未复制上游代码。

## 针对性 RED／GREEN 与故障证据

原始日志／源码和二进制指纹见[证据目录](2026-12-06-terminal-bounded-resynchronization-evidence/README.md)。合成 peer 与真实 `/bin/sh -i` PTY 分开；每个夹具有独立 HOME／配置／registry／namespace，只操作它创建的终端。

| 证据 | 实际结果／范围 |
| --- | --- |
| 01→02 | 首条缺口恢复契约先因未实现能力失败，再通过同 binding／新 epoch 完整 owner。恢复中 SubmitText 拒绝旧基线，不补发输入 |
| 06→07、22、41→42 | 旧画面 Ctrl+点击先仍可执行，补 freshness 后不进入 resolver；异步旧 epoch 拒绝；表单不新增、不根据不确定空帧清除；独立 SYNC／WAIT?，不授予导航 |
| 14→16、43 | 丢失基线故障注入暴露 nil Release，补判空；子 Write 尚未返回时保留父子 owner，恢复成功仍须新 Screen Apply；删除／撤权不接管迟到结果，原末帧可读 |
| 17→19 | 连续合法旧帧会把首帧等待拖到 caller 7s 取消；修复后约 5s 原 `view-start/timeout`，旧消息不能刷新期限 |
| 11 | 两次恢复、第三次缺口拒绝；正常更新实际 ACK 才重置；重复逻辑帧退休；身份错误／epoch矛盾／delta冒充重建／坏JSON／无结果／无画面／半帧／取消均失败，保留末帧，最终 owner 归零 |
| 12／18 | 实际 PTY 191×69，第二次真实 delta 仅注入一个合法错误 base，服务端在原连接返回完整新 epoch；后续仍可输入。scope 不变，Resyncs=1；累计 2 checkpoint／2 delta，逻辑 JSON 39,800 B（含弃用 delta），不是单帧大小 |
| 18 | 同 pane 四个实际连接：正常 line、支持恢复的 line、选择旧 feature 子集的 line、legacy compact；恢复不改变别的 binding 的 epoch／信用，原生池峰值 2,004,488 B。旧 v2 子集由当前 Go 选择，不能称历史 Go 二进制已执行 |
| 33 | 60 普通控制＋30 输入 owner／普通 8MiB 额度被占满的本地准入模型，恢复仍使用原 slot60 和预付额度；不是完整画面在零剩余额度下也必能接收 |
| 46→47 | 实际服务端限额及旧 ACK 分支：新画面未 ACK，旧 ACK 后的 update 被拒；第三次连续 resync 被拒。原先安全但泛化为 peer/refused，补常量白名单后保留 resync-order／update-baseline；另一个原 client 仍可输入 |
| 21 | 实际自有 view／codec／control 模块 45 Rust 测试通过；无 RPC/layout 替身。独立私有 bin，不等于原 psmux 全套测试 |
| 54–59 | 新输入仍可进入同步队列、复制移动仍可替换旧槽的真实RED；新准入暂停后保留松开／取消。将普通copy待重建也当作恢复曾打断旧拖动，既有wire回归捕获后收窄为真正resync。尚未进入native的等待超时同时保留NotSent和context原因，不终止活binding；已有release义务／失败binding保持原失败边界。最终定向race通过 |

`DropV2BaselineForTest` 只编入测试，模拟接收端基线丢失；不证明现场发生过该分支。原生错误 base 注入只改公开夹具的 base_seq，重新生成相同完整物理记录，没有人为损坏边界／身份／终端正文。未复现 Windows 纯闲置问题，不能据上述恢复测试声称现场已修。

## 1／5 会话、预算与公平性探针

macOS darwin/amd64，Go1.27.4／Rust1.95.0；实际 500×200（用 Header 复核），初始每行两段颜色；1／5 个独立 Session server，首 pane 另有一个慢取屏 client。每组五轮，每轮 1000 次真实有序 `:\r` shell 输入、100 次跨 Session 轮换取屏／完整组装。原生写完成不是 Agent 接受／回显，也不是 TUI Model.Update／View 或宿主已显示。期间另有隔离持续输出 probe，不能与历史无竞争基准作精确 CPU 对照。

| 五轮范围 | 1 Session | 5 Session |
| --- | --- | --- |
| 输入样本／完整画面样本 | 5000／500 | 5000／500 |
| native 写完成 p95／p99 | 0.635–0.692／0.741–0.811 ms | 0.661–0.696／0.759–0.782 ms |
| 单轮最大写完成 | 0.891–0.988 ms | 0.847–2.275 ms |
| 取屏＋组装 p95／p99（每轮100样本） | 51.235–54.593／51.501–59.163 ms | 51.327–57.257／51.823–62.080 ms |
| 观察到的 Go 计费峰值（组内总和，不含慢 client） | 348,203 B | 1,741,015 B |
| native 传输池采样峰值（组内总和，含慢 client） | 1,445,156 B | 4,335,724 B |
| native RSS 前后差 | 667,648–778,240 B | 1,519,616–2,682,880 B |
| 每轮 RSS 观测覆盖 | 1/1 | 5/5 |

所有受测 native 峰值仍低于各 server 原32MiB、Go低于各连接原8MiB。慢 client 不请求更新就不构建／传送中间画面，最后按自己的 ACK 基线取最新；关闭后其他 client 可继续输入；所有外部 owner 释放及 Close 后 Go预算为0，native测得残留128B／server、snapshot为0。这里的 RSS 是相对“已经填满并取过基线”的增量，**不是从无连接启动时的整个额外常驻工作集**，也没有统计所有子进程／OS线程和峰值；不能签收8MiB／16MiB Windows门禁。

30 原始探针缺少 PID `pid:creation` 解析及多会话均匀取屏，RSS覆盖0；保留为探针局限。32修正夹具后按同样1000输入／100次取屏重测，以上只取32。未把旧缺测RSS的0当作真实0；采样 ps 只访问临时 registry 所属 PID，无终端正文／用户文件。

同 pane 真实连续输出另做五轮并行对照（49）：500×200、相同源与两条独立绑定，一条正常Update／delta，一条强制checkpoint；名义100Hz，最后观测到的公开计数对应至少78–85.5Hz（不是精确实现率）。每轮2.124–2.246s，delta 10–23帧、full 10–23帧，最终完整rows逐项一致；每次更新都完整校验并ACK，不丢PTY数据。实际接收记录字节含control／view header：delta 13,543–31,240 B、full 1,277,266–2,938,588 B，五轮总字节下降98.93%–98.98%；不同轮次实际消费率受并行构建／测试竞争影响，不能直接与077237a的5.6MB/s相减当同条件收益。仍完整编码和Go完整重组，低流量不等于CPU优化。48初次探针对未清空的数字背景用不定长整数解析导致计数溢出为0；49限定公开计数的12位格范围复测，未把0当作无输出。

独立长测（31）实际1800.65s，通过：500×200公开连续输出，32,690份完整接管画面（32,689 delta），接收逻辑JSON累计38,303,340 B，无恢复、忽略或非预期断连。最后观测到公开源计数147,380，对应至少约81.9次/s；不能把它称精确100Hz。结束后验证原shell PID保留且仍可输入，外部owner释放并Close后Go计费为0。

31次一分钟级结构采样均有backend RSS，固定5个Go goroutine；Go计费324,830→348,151 B，native计费710,581→722,646 B、全程池高水位1,018,465 B。Go GC后live heap约660→763KB，累计分配约5.53GB，说明仍有完整重组分配成本，不能称零分配或已优化所有CPU。native采样RSS最大21,377,024 B，最后14,589,952 B；RSS下降受OS回收影响，不当作额外优化收益，也未捕获所有瞬时OS峰值。

长测编译时点在后续UI准入／SYNC投影和错误白名单完善之前；被测Core收发／行重组／恢复状态机与固定Rust字节没有随后改变，输入／UI新边界另外定向和全量验证。它是独立正常传输链长测，不是最终整包TUI／Windows长测；原始源码前后差异清单保留，不能把不同证据扩大成整包接受。

最终完整检查与构建摘要在下节单独记录。

## 最终检查与构建指纹

冻结后的60检查全部成功：普通／race各3,156项含子项通过、1,366个顶层通过，无失败；各4项skip为两个Windows条件测试和两个必须显式启动的资源／长测。资源与长测已按32／31独立运行，不再冒充race长测。23个有测试包通过、4个无测试文件包；vet／go mod verify成功。986份Go／module输入和35个原生角色前后摘要完全相同。每文件500行和catalog检查通过，339设计用例及设计执行状态未修改。

19个故障角色从本轮相同固定源重建并冻结，保留原条件／capability子集，重建后实际跑进最终矩阵；其余主候选／normal和历史wire／兼容对照按指纹分别记录，不把历史golden程序说成本轮完整runtime。两次中间普通／race／vet／module执行虽成功，但收尾新行为导致源码快照变化，原guard明确失败；中间日志原样保留，只有最终输入不变的60计入完整门禁。

62／63另发现旧Rust本地期限探针未随先前copy字段和新Pending字段更新，编译失败。补明示的copy布局替身及update/resync=false初始化后，64／65／66通过实际State/watch/IO／首因／wake合同，保留原池回收断言。它们仍有明确RPC/input/gesture布局占位，不执行AUTH／VT／Windows，不作真实布局预算或完整runtime证明；独立实际模块45项也不代替缺失的上游全套测试。

固定源221文件、自有112模块，最大482行，Cargo.lock未变。正常／私有native SHA256为`127d23c4a90891b4f43e21e5ff250ad1d0abbfb1b5a2c9a7293cf18a304d70e0`／`c1fd2ff6d424eee836d1dd8fc8748ae35dd7d2e536bf61fa197e02dabd9faa60`。两份Windows MSVC release均交叉构建：正常9,922,560 B，SHA256 `a88c00be48bacf7077b4c82b8802d955ee61fd8894893f26d7b0181b6aac873c`；私有注册夹具10,172,416 B，SHA256 `c1cc10e41c243ef732cd8f386e48ab21e8f315297b1bfb5b6993b6d10c275a11`。后者含clipboard spy，明确不是可发布产品runtime。

最终四个Go Windows目标及backend测试可执行文件交叉构建通过；asd.exe 27,484,672 B、SHA256 `cdf01c2a2d0c8071f89dc4a63516cd17682db7c37b97426abac7b2fdc99e39d5`，其他摘要及build-info分别归档。编译时工作树尚未提交，build-info如实标记modified=true；未伪造clean/native update contract。发布工具7项测试通过，不等于已打出或运行完整便携包。最后27个精确冻结映像路径审计0匹配，不读取进程参数、无额外终止动作；不是全OS或Windows清理证明。

本地实现／ADR／回归与证据提交为 `d2d23c91e3be7c0614ef00a9e40f966872dd2091`。随后从这份准确干净提交重新交叉构建四个Go Windows目标，均验证build-info含该完整revision及modified=false；71与clean-build-info保留独立摘要。清洁构建的asd.exe仍27,484,672 B、SHA256 `69f35c8a006a386c7a2463d6f4a1ed01e0df5c763b51b9e364414fae5cfd168c`。VCS信息改变使它与先前dirty产物字节不同，未覆盖旧证据；源代码986份指纹保持不变。仍没有Windows执行、native update contract或整包接受，不因清洁cross-build提升门禁状态。

## Windows、固定包、更新与仍未通过项

- 新增 `internal/backend/transport_v2_windows_test.go` 与 `tools/ci/windows-transport-v2.ps1`：显式 opt-in、固定源码提交／psmux SHA、全新证据目录与临时 Session，普通 PowerShell 从开始不进入 Agent；固定本地 Session／Run、绑定与实际 PID，闲置后输入、resize及清理。10s／30m 不能冒充8h；脚本对 skip／失败拒绝通过，并分别标记桌面=false。临时 profile 环境避免读取／写入日常 shell 历史。仅交叉编译，未执行。
- 固定源ZIP及Cargo.lock保持；原正常 runtime 不注册 v2，实验注册有独立 source manifest 和二进制。普通／私有 Windows 构建必须独立 target；本轮35复用 target 误命中正常缓存、摘要相同，已排除为私有构建证据，36用全新 target 重建并确认两种字节不同。不能用“编译命令exit0”掩盖错误产物。
- `cargo test --bin psmux` 仍被固定发布源码ZIP缺 `tests-rs/test_pr267_backpressure_proof.rs` 阻断；保留40原始失败。没有伪造文件／删除上游测试／改依赖以绕过。45项真实模块测试不是这道门禁的替代品。
- 现有发布 profile 的 psmux 哈希仍是已发布 legacy／compact；新字节未写入已接受 profile，也未生成虚假的原生 update contract。program-only updater 跨 runtime 哈希必须拒绝；现有检查和临时文件／previous／data合同保持。工具测试不等于新 Windows 全包／原地更新／回退执行。
- 后续生产完成条件：完整A/B源头临时对象／资源与共同饱和清单、独立真实慢socket／native／Main／宿主写出下隔离；同条件输入到Update／本地表单／宿主写出五轮≥1000样本；真正500×200单行100Hz与旧基线流量、copy冻结无重复构建；C全部语义与最终字节；提供缺失的准确Rust测试输入；通过独立Windows完整包／固定ConPTY及其模块加载、8h无Agent闲置与Agent退出、Windows Terminal右侧滚动条／IME／Ctrl+V及实体反馈；同runtime更新／数据保留回退和跨runtime拒绝。默认启用条件不降低。
