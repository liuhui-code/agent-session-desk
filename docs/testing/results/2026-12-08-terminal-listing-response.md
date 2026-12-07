# 终端 v2：列表前端完整回复与期限

从本地`fa38bda8`接续ADR-0097 §6.15，保留既有updater／删除／终端修复。**普通默认v2仍未完成**；本轮不推送发布、不连接Windows、不改变用户环境。

代码／ADR／首批证据保存在本地`4a02ca06dafeb403a961a4ab11f4d077b69dc75a`。40／41在干净提交上交叉构建ordinary／transportv2runtime两profile的asd、asd-launch、asd-fixture、asd-pet共8程序，逐个核对同revision、vcs.modified=false。配对目录`build/transport-v2-listing-response-4a02ca06-20261208`含8程序、三个runtime文件、288成员逐字节校验的确定性source ZIP、manifest与MIT许可证，共14文件。完整大小／SHA256见40／41；只是本地审查材料，不是已执行Windows portable安装／升级／回退。50只审计三个精确private测试镜像路径，零匹配，无参数／环境读取或信号，不冒称完整子树审计。

[原始证据与复跑](2026-12-08-terminal-listing-response-evidence/README.md)区分原生server、受控协议peer、恢复上游测试及交叉构建。

## 断点与修改

§6.14只修复真实AUTH后的只读格式owner。`src/main.rs`普通`ls/list-sessions`仍用500ms读取，忽略所有write/read错误，认证OK之后只读一个正文LF，并克隆整个String。真实CLI＋原生server、公开700ms格式作业的RED：583ms后exit0、1字节空行，未拿到结果（01）。并非Main仍被该只读作业阻塞；是独立CLI前端的结果收取缺陷。

新`listing_io`在发送后半关闭写端，完整认证后读正文到正常EOF；多行／Unicode及看似ERROR的合法数据保持。认证256B、正文2MiB、命令256KiB；半帧／超限／坏UTF-8／停流均非零错误，不清理活注册项。单server3s／全枚举4s，进度不续期，不重放。认证key最多257B固定缓冲、只允许普通文件。正常EOF立即完成，不靠短暂静默判断边界；错误不输出key／正文。原raw错误与合法数据的歧义没有被猜测性前缀规则掩盖，后续server失败仍可有先前成功stdout，必须检查退出状态。

首次6项socket回归09发现本机双FIN后`set_read_timeout`返回EINVAL，而接收缓冲仍有合法数据。独立socket实验复现；现改为请求发送前安装≤50ms固定读量子，绝对期限单独判定；不忽略EINVAL或真实I/O错误。13六项全部通过。OS文件操作仍无可移植可中断期限，不以网络预算宣称文件系统也硬实时。

## 验证

12实际native debug runtime三轮：700ms格式完整返回、helper执行一次、原shell继续输入。Go夹具仅在自己的registry目录镜像原port文件名，弥补强制Unix源码保留Windows反斜线拼法；原key／PID／端口／认证／server不换，仍不是Windows文件枚举证据。

20为实际CLI＋隔离受控TCP peer：多行Unicode／字面ERROR、认证后EOF、半帧、坏UTF-8、错误认证、2MiB+1、停流均按合同通过。停流3127ms返回错误、原注册项保留；不采集终端正文。14–16保留夹具失败：先漏掉CLI原有连接探活，再核对实际命令的引号；探活无正文不算AUTH，夹具修正后未放宽产品断言。04保留中间编译错误，08为修正编译。

31最终优化runtime三轮：30个顶层、另51个子场景，共81个通过记录，0fail／skip。700ms慢作业期间，兄弟pane capture 652–844µs、输入318–421µs、独立CONTROL 11113–12166µs；普通legacy格式单独capture 726–766µs。新列表799／791／805ms完整返回、helper各一次，原shell均保留。除新列表与故障矩阵外，含四个真实CONTROL并存、typed失败不写选项／环境、格式交接失败不在本地执行，以及bracketed／非bracketed 64KiB精确paste。这里的输入是native回执，不是物理paint或Agent处理延迟。

24恢复完整Rust：4864通过／96失败／1忽略；29与前轮4858／96／1逐项比对，新增6通过，失败名称集合完全一致。92项环境／历史失败和4项既有大paste合同冲突均未跳过、修断言或签收。27完整Windows Main单元目标no-run与22完整优化Windows交叉构建通过，未执行。

32–34全部构建结束后复跑同20场景、5轮、1／5会话、120×32／500×200、2及100 run／行，原8MiB／16MiB预算不变。10,000普通输入p99 272–323µs、max 326–564µs；5,000真实TCP停读场景输入p99 291–389µs、max 486–736µs。五会话view RSS增量3,043,328–3,117,056B、密集大视图13,705,216–14,090,240B，均在原门槛内。关闭后Go quote全0，OS RSS仍保留13,389,824–13,791,232B；baseline含预启动worker，不填零或当作完整终身成本／30分钟验收。

42当前／历史Go client与新／Alpha5 runtime三轮互通，43新列表CLI＋旧Alpha5 server三轮实际700ms格式与原shell保持；不是仅用假socket证明兼容。44验收tag跑完整backend包，核对匹配bundle三文件并执行实际owned Unix PTY的Candidate与普通OpenTerminal路径、wheel、copy／pointer；普通无标签仍关闭v2，不能把tag内普通入口称为默认推广。

46追加整次枚举期限：8场景三轮共27通过记录，两个peer各延迟2.3s，CLI总耗时4175–4180ms后非零退出（含启动／探活／OS唤醒开销），第二个server不重置4s期限，两个注册项保留。先前server的完整输出与后续失败能共存，不能只读stdout判成功。49对最终两个listing测试实际启用race并通过，独立于基础opt-in skip。

26／45最终普通Go与race各2939通过、217skip、0fail；vet、module、500物理行、339目录结构及10准备器合同通过。两个新增native opt-in在基础套件skip，实际执行证据另列，不能计为基础执行通过。47／48按预期拒绝旧bundle摘要，无安装／repair／apply／用户文件操作。

## 固定源与产物

35–38保存完整manifest及前轮基线；相对上一轮仅新增listing_io与其测试、修改Main列表分支。正式源288成员；仅测试树恢复为1698成员，candidate只变AUTH后的注册与feature声明，没有fault hooks／clipboard spy。Cargo.lock与上一轮相同SHA256 `858f8050204f062f15dcc145867860027484a3ca95aa0ac1871e5f4ce217f35e`，不回写固定上游归档。

| 配对产物 | 字节 | SHA256／证据 |
| --- | ---: | --- |
| native optimized psmux | 7407216 | `08166517426cd76401e0cd84a0424085c0ffd659a516aa75dd1a31974ab37d58` |
| Windows optimized psmux.exe | 10513920 | `ff0d063770b37e16a7c4d758539a7deedaa52c5220a7436f4b7fc7660692a1d5` |
| conpty.dll | 119608 | 原pin，30完整摘要 |
| OpenConsole.exe | 1089336 | 原pin，30完整摘要 |

显式`transportv2runtime` pin对应该Windows产物；普通profile、用户安装、更新事务和部署不变。固定MIT上游与既有复用清单沿用，新增I/O为独立ASD实现，不复制iTerm2源码。

## 剩余完成条件

raw ExpandChecked、内部AppState原生getter／执行、动态status／订阅及剩余前置生产预算仍需继续闭合，不能只归为Windows离线。完整资源／跨pane公平性仍沿ADR门槛。Windows整包实际启动／升级／回退、普通shell／真实Agent键鼠／剪贴板／IME、慢宿主与最右侧滚动条、8小时普通shell闲置恢复单列待验；当前没有实机证据，普通默认不切换。
