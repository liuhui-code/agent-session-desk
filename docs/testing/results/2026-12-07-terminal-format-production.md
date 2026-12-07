# 终端 v2：CONTROL 格式生产预算

从 `0657beb8` 接续，保留 `c49fe58a`、Main resize／capture、updater及删除会话成果。只在私有配置、registry和合成PTY中测试；不连接Windows，不操作用户会话，不推送或发布。协议决策见[ADR-0097 §6.8](../../adr/0097-bounded-terminal-transport-and-independent-health.md)，原始编号、失败与复跑方法见[证据索引](2026-12-07-terminal-format-production-evidence/README.md)。

## 本轮确认的问题

| 原始记录 | 已复现行为 | 修改 |
| --- | --- | --- |
| 05 | padding在最终8KiB检查前分配1,048,576B | 分配前检查扩张量，拒绝整项 |
| 12／15 | 巨大数字精度使真实格式器panic；实际CONTROL导致Main及原pane退出 | modifier扩张预付／有限准入，不执行不可接受的精度格式化 |
| 30 | 重复metadata使Root缓冲先增长至1,048,576B | Root改用有界字符缓冲，先付旧新并存容量 |
| 36 | 64层短间接变量绕过结果大小限制 | 求值深度32，失败不缓存／通知前缀 |
| 40 | 16窗口先join出96,015B才拒绝结果 | 先检查完整拼接量／分隔符／描述符预算 |
| 48 | 一字节回复让writer继续持有76,100B已结束的求值额度 | 仅移交实际结果capacity＋描述符，临时额度退休 |
| 53 | 小的false结果隐藏glob大量回退计算 | 受控扫描和glob累计65,536工作步 |

这些是固定源码和本地执行确认的缺陷，**不是Windows纯闲置冻结的已证实根因**。没有采集终端正文或用户输入。

## 实施范围和所有权

[format_budget.rs](../../../tools/experiments/psmux-transport-v2/format_budget.rs)复用原32MiB池；每次受控求值累计临时额度2MiB、单中间字符串64KiB、结果8KiB、深度32。Root／括号／拆分扫描和glob回退计入工作步；这些不是全引擎墙钟／所有分配的硬上限。普通非scope调用保持原行为。

[format_text.rs](../../../tools/experiments/psmux-transport-v2/format_text.rs)在扩容和join前准入，失败不返回可发布的前缀。动态CONTROL失败只关闭自己的订阅client，不污染另一client。同步read-only列表／display-message在原Main guard中执行，结果由[control_format_result.rs](../../../tools/experiments/psmux-transport-v2/control_format_result.rs)检查后经原sender投递一次。

结果容量无释放／重新认领空隙地移交原CONTROL owner，保留到原writer完成／退出；已结束的求值临时额度单独归还。仍在Main队列中的旧请求持有原owner、期限及代次。异常格式产生完整错误块，不以空字符串伪装成功、不换Session／Run、不重放输入。

21保留一项真实中间失败：Main虽不再panic，display-message把错误sentinel可视化转义后当作`%end`。修复只依赖原命令的失败代次；正常数据即使包含同样的SOH ERR字节也保持原转义和成功语义。旧失败不能污染下一命令。

## 验证与构建

64：10项格式预算／正常语义／独立client回归通过，已有动态订阅、CONTROL owner／代次、JSON allocator回归通过。65：最终无故障钩子候选五轮真实AUTH／CONTROL→Main→完整`%error`，随后正常命令和原shell输入通过；原pane scope和PID保持。此为本地实际PTY合同，不是Windows或真实Agent验收。

51：Go普通回归2,939通过、203跳过；新增native探针默认跳过，显式执行如65单列。vet、module verify、500行检查、339目录结构检查通过；目录工具没有执行产品测试。69：实验准备器10项Python测试通过。

66／73：恢复原始测试后的完整Rust为4,822通过／91失败／1 ignored；与前轮`0657beb8`记录的4,810／92／1比较，新增失败集合为空。原`pane::test_sync_output_gate::sync_gate_flood_inside_an_open_frame_stays_linear`本轮未复现；没有修改其计时门槛、宣称已修或把完整Rust标绿。77／82：Go race同样2,939通过／203跳过。80／81的CI／release Python分别17／7通过。

84／88在编译结束后独立复用原双pane场景：容器120×32→160×40，原后台pane在实际resize调用前等待900ms，同时每10ms输出4KiB，合计409,600B。五轮前台Main取屏16.777–20.608ms、Main控制（含CLI启动）13.100–14.937ms、每轮100次输入回执p99／max为673–1,130µs；后台生产1.302–1.343s、单次Write最大308–410µs。每轮实际resize一次，前台精确收到100个`x`，原scope保持。相比原同条件取屏16.21–20.41ms、输入552–764µs，本轮没有越过原250ms控制／取屏门槛；差异如实保留，不把该局部负载扩大成全后台／Windows公平性验收。

固定上游仍为MIT的`20aa1d7254ee93f64dafa059ef89341d9767470a`，发布源ZIP SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`。Cargo.lock保持`36d4f0b7c3a141c1baab7b9d1a1810a654d2438a7d084e4ff28a9657a97b6164`。本轮机制独立实现，没有复制iTerm2代码或升级依赖。

普通及显式候选各258个文件。70逐个核对manifest与实际源：普通manifest `9459596957863018f0231588ba05edd9a4ab6b7e88acdb24ff351a838966fc8c`，候选`bf3907d20b6f33f69f23ab521ad1a49ef014f229b76d9e375243132a342954e5`；候选只改变既定两处能力注册入口。最终测试输入从普通生产源正式恢复，没有用手工overlay树冒充最终源。

83／85：无故障release的本地psmux为7,238,832B／SHA256 `92612d35f03b6a6f6c5ca691bb33947468a59f9367da437ad32d73d2a09fb8ce`；Windows交叉构建为10,279,424B／`d5af5d754ec74c476afd265194293c4fd3a60f7b1d6519bd3fb03b32c5d7a842`。ConPTY／OpenConsole字节不变。只更新显式`transportv2runtime`的pin，普通profile不接受该新bundle；不是Windows加载或正式portable验收。

86／89：实际三文件bundle的显式profile backend／updater／CLI race合同251通过、2skip，普通profile明确拒绝该candidate。87／91：最终无故障release的native／协议矩阵178通过、17skip，包含历史Alpha5 runtime与历史／当前Go客户端；故障夹具、spy及长测未配置项明确保留跳过。90：显式profile的普通及candidate `OpenTerminal`各三轮通过，夹具只强制Unix的adapter选择并镜像endpoint拼写，不是Windows `cmd/asd`执行证据。

95–97在编译和功能矩阵结束后独立执行原20个资源子场景：500×200、两样式run／行、1／5会话各五轮10,000次输入，p99=241–364µs、max=279–652µs；真实TCP停读五轮5,000次输入，p99=242–473µs、max=389–1,752µs。五会话120×32启动RSS增量3,084,288–3,166,208B，加入一份100色run／行的密集500×200后13,766,656–14,249,984B，仍低于原8MiB／16MiB目标。关闭后Go quote为0；保留原shell/history的OS RSS不保证回基线，实测仍高13,574,144–14,057,472B。没有把native输入回执延迟当TUI／Agent回显、Windows working set或宿主滚动条反馈。

## 本地提交与材料

实现、ADR及首批证据已保存为`b627cfefa4e1c977449213fffb837ac9a1f22bed`。94从该干净提交交叉构建ordinary／transportv2runtime两种profile的asd、asd-launch、asd-fixture、asd-pet八份程序，均核对revision和`vcs.modified=false`。98另构建Windows backend native验收测试程序，未执行。

99将八份程序、candidate三文件、258成员逐个核对的源码ZIP、manifest及原psmux MIT许可保存在本地`build/transport-v2-format-b627cfef-20261207`。ordinary与candidate分角色，不是完整portable或已验收原生升级包。100只读核对本轮精确映像路径为0匹配，不读参数／环境、不作完整OS子树或Windows清理证明。没有推送、发布、替换安装。

101从同一最终恢复输入交叉编译Windows完整Rust Main测试目标通过，未执行。它与98的Go native验收程序分别留存构建日志，不把测试可编译等同于Windows门禁通过。

## 未完成条件

本地仍有同步`#()`的单次执行／异步owner、regex及部分getter／parser／进程信息调用、ExpandFormat消费者的失败合同、具有副作用命令和其他非format结果producer的预算；legacy Bytes／InjectPaste及整次paste准入；原生copy／search／freeze退出和一般后台pane公平性。这些不会因局部预算测试绿而自动完成。

Windows另列：固定三文件加载、完整portable升级／回退、真实shell／Agent键鼠／clipboard／IME、慢宿主及Windows Terminal右侧滚动条、8小时原shell闲置后恢复输入，均未执行。普通无标签构建仍不默认v2；保持ADR门槛，goal未完成。不把已有本地缺口归因于Windows离线。
