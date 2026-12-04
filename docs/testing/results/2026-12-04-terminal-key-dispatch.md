# v2通用按键与原pane模式投递

2026-12-04，基线`98a72ff`。继续[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)完整A～D目标；本轮接通通用按键，不把局部候选当作整体完成。Windows离线，未连接或操作用户会话、安装、数据／剪贴板，未推送发布。

## 实际变化与证据

Go显式`OpenPSMuxV2Input`新增`SubmitKey`，复用原`PlanKey`／`PSMuxInputPolicy`。宿主关联Enter文本归一、BTab、single/plural handler选择及不可表达类别沿已有策略；新连接层不维护另一份映射、不猜pane模式、不重发关联Text。普通文字仍走同一text，名称按键使用key或keys操作、原Main／原`input_operation`及pane-writer。两端限制有限canonical token，不经CLI字符串解析；keys只有一个token，容器保留也先计费。

共同FIFO、原目标校验、32 Input owner／30普通项、248KiB普通编码容量、整块native预付、native fence、原Write及退休信用均复用上一轮，不增每键任务或队列。可忽略release／modifier-only返回not-sent、nil且不花身份；不支持的事件沿原错误明确拒绝。普通keypad仍有原PossibleLoss，未宣称新增物理记录或扩展模式。

- Go首条BackTab测试编译RED（原API缺少SubmitKey），随后合成peer核对单次Input、BTab、原native结果及累计信用GREEN；这条自身不证明后端执行。
- Rust实际schema对`operation=keys`的BTab为RED（48通过／1失败），扩展两类名称操作后GREEN；保留text的UTF8／C0／ETX与身份／序号验证，另对非法token／重复倒序prefix／命令换行／无效操作做准入回归。
- 新Go API接旧隔离服务，在首个普通Tab得到peer拒绝，真实原生服务RED；新服务在完全相同的公开输入链GREEN。旧隔离构建不是已发布Windows runtime，未替换默认入口。
- 原AUTH／Main／VT／queued pane-writer配合私有前台Python raw reader，分别令live DECCKM关闭、开启。每种模式27类输入，预先独立写明期望字节，reader精确读取后检查150ms额外可读输入；两组均完全匹配、无额外输入。Up／Home在同一输入策略下得到CSI或SS3，证明没有用前端缓存模式编码。每组reader退出后原shell PID与非export token保持。
- 27类覆盖普通／Shift Tab、带CR／CRLF关联文本的Enter、Escape、Backspace、方向、导航、Insert／Delete、F1／F12及Ctrl+F5、多修饰方向、Ctrl+C／V／Shift+C／Space、Alt+Escape／b／Shift+b、repeat、Unicode／多字IME提交与keypad可表达退化。它们是公开合成逻辑事件，不是物理键盘／实体IME操作。
- 合成peer逐条核对独立预期操作及payload、连续序号、written和退休信用；忽略／拒绝事件不出现在线路或消耗序号。只读factory对text／Enter仍无输入权限；真实copy模式拒绝Enter并保留原shell状态，不用按键退出或修改复制UI。

## 兼容矩阵与未闭合范围

| 组合／信号 | 本轮可证明 | 未证明／保留限制 |
| --- | --- | --- |
| 新显式Go＋新隔离服务、普通VT | 上述27类及live DECCKM准确字节、原native结果／credit | 不是生产默认入口、真实Agent或Windows执行 |
| 只读Go factory | Enter和text均不投递／不花身份，Probe仍可用 | 不因新增公开方法获得授权 |
| text已有API＋新服务 | 原text schema、顺序和信用兼容，原回归保留 | 不承诺只有结果、无信用的旧开发候选互通 |
| 新按键＋旧text-only隔离服务 | 明确失败原binding，不fallback重放 | 开发候选须成对使用；正常产品不公布此能力 |
| 已发布legacy／compact客户端与默认入口 | 原协议／策略／注册未改 | 不获得v2回执或可靠事件保证 |
| release、keypad、F13+／额外修饰 | 原忽略／退化标识／拒绝边界 | 未虚构Kitty、CSI-u、物理VK／scan code或宿主已截获事件 |
| Ctrl+V逻辑按键 | 原C-v操作，Unix raw reader得到单个0x16 | Windows Terminal接管的粘贴／PasteMsg、bracketed paste另验，未读取系统剪贴板 |
| Windows控制台直达API | 原处理器保留；NoQueuedEvidence仍不能报written，不能补发另一通道 | 实际API成功凭据、阻塞／取消及ConPTY递送未验证，完整input feature不得启用 |

当前按键共享Passthrough、非sync、无floating-focus的既有准入；copy／其他模式仍明确拒绝。与UI焦点、Session/Run删除代次及输入排空的整合尚未接通；自动view推送、paste整操作与release保留、yank／host消费、全池资源及共同饱和、行delta和完整Windows包／8小时idle门禁继续推进。原生字节成功不表示Agent接受或宿主已经显示，也不能关闭Windows纯闲置timeout／freeze问题。

固定来源与许可沿ADR-0088的WezTerm键盘对照及ADR-0097第11节；只复用本项目既有策略和已注明MIT来源的psmux handler，没有引入新依赖／上游源码。协议详情见[输入合同](../../TERMINAL_TRANSPORT_INPUT.md)。

## 检查与构建

最终固定ZIP SHA256为`536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`；累计patch未改。72个owned模块逐项匹配本轮prepared源；normal及八个注册／延迟／故障角色重新构建，九份实际源码manifest全部校验，普通181文件、fault182文件。默认normal仍不注册v2。最终Rust schema／assembly／ledger／payload合同50项通过；原生输入证据来自Go实际服务与原PTY，不把模块测试当OS执行。

Go ordinary／race均`-count=1`：各2778 pass／2个Windows条件skip，分别157.202s／157.664s；各23包通过、4包无测试。vet及module verify通过；817份仓库Go源码／根模块输入前后完全一致。skip为Windows launch environment／script边界和PATH/PATHEXT测试，不计通过；原生Windows build-tag未执行。目录339条仍designed/not_run，没有从本地结果回填Windows设计用例。

Windows仅交叉构建：Go exe 27,096,064 B，SHA256 `7bc6573844c57bbe225450601479d5c2855b75a6ee55f85f240fe1c600c0be65`；未注册入口的psmux exe 9,780,736 B，SHA256 `e57b44914f28e21c8d6aa0af001ae1d310af13d21525fdaccb6aeefba51d4cb6`。两者均未执行，不是已验收完整便携包／新runtime profile，不能部署或用于覆盖用户安装。

磁盘空间不足前先确认编译器／Go工具已退出，仅删除任务专用Go build-cache内24小时前、普通非链接的64hex-d文件及cargo本包缓存，保留源、module缓存、证据与二进制副本。Go缓存移除2278项／3,787,323,951 B；这不是产品资源测量。全部作业终态后，任务映像路径及编译器0匹配，未额外强制清理。所有测试只用公开fixture和自有临时进程，不归档用户输入／终端正文或其摘要；局部native与合成模型不合并为Windows结果。

完整RED／GREEN、Go原始JSON压缩件、源码／角色构建manifest、构建日志及结构审计见[证据附件](2026-12-04-terminal-key-evidence/README.md)。源码500行、目录及相对链接静态检查单列，不替代尚未完成的A～D验收。

最终静态检查通过：10份相关文档的1969个相对链接目标存在，diff whitespace、产品源码物理行数及catalog generated一致；实验目录89个独立Rust文件（含测试）最长473行。65份证据SHA逐项可核对；静态结果不增加Windows／完整base／资源接受程度。
