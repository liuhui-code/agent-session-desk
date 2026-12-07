# 终端 v2：原生只读格式 owner 与 Main 公平性

从`4df9a33a`接续ADR-0097 §6.14，保留typed展开、updater、删除、输入／paste、stream与resize／capture修复。前轮是实际进展，本轮修复它尚未覆盖的普通CLI只读格式路径。**普通默认v2仍未完成**；没有推送、发布、Windows连接或用户安装／会话操作。

代码／ADR／第一批证据提交为本地`0a989534b0ac6b173024429626086960338a81ca`。随后在该干净提交上交叉构建普通／验收两个profile的asd、asd-launch、asd-fixture、asd-pet共8程序，逐个核对同revision与vcs.modified=false。配对材料位于本地`build/transport-v2-legacy-format-0a989534-20261208`：8程序、新psmux／原ConPTY／OpenConsole、286源成员逐字节核对的确定性ZIP、source manifest和MIT许可证，共14文件。40／41记录全部大小与SHA256；42／43验证新profile明确拒绝旧runtime目录。它是审查材料，不是已通过原生启动／升级／回退的可发布便携包。

[原始证据与复跑](2026-12-08-terminal-legacy-format-owner-evidence/README.md)区分实际原生／合同／交叉构建及中间树。源码、格式和终端正文均不用于用户诊断；原生探针只使用公开夹具及结构指标。

## 断点与修改

此前CONTROL的TargetedSender已有parse owner，Main将其格式请求交给固定worker；普通已认证CLI连接的sender没有owner，所以相同`display-message -p '#(…sleep 0.7…)…'`仍在Main上同步执行。实际同一server两个pane、明确后台target的RED为 **712759µs**前台capture。250ms标准保持，后台helper仅执行一次，不能靠重连、改大timeout或重放规避。

现在真实AUTH之后的raw命令sender显式启用`legacy_format::Owner`，只匹配display／session／window／pane／client／buffer格式及默认list-clients。`command_client::Client`将CONTROL与Legacy来源分开；Legacy没有假CONTROL socket、writer或notification队列，不占真实CONTROL连接槽。默认TargetedSender构造器不代表来自已认证socket，未凭空赋予owner；内部／替身调用不因此算原生执行证据。

原Main FIFO、normalize、target临时焦点恢复和固定4项格式作业继续复用。owner随原Request／Detached／Witness转移，格式结果容量留在原source账本，直到reply写完／旧pending真正退休；Scope本身禁止跨线程。窗口重排／标签和copy parser不等于新Run，原Session／native incarnation／epoch／死亡转换仍按前轮重验，不把新焦点当旧目标。

| 限制／入口 | 当前行为 |
| --- | --- |
| legacy来源 | 每backend进程独立全局8槽，每source64个Main请求；clone／迟到请求保留槽，不在过期时提前退款 |
| 生命周期 | 首次格式send起绝对2s；作业deadline取source与原3s工作期的较早值；不刷新续期 |
| 回复 | active格式最多等5s兜底，断开／超时是固定ERROR，撤销该owner；不回空成功／部分值 |
| 大小／预算 | 格式＋selector／filter合计64KiB、结果8KiB，沿同32MiB池；超限整个拒绝 |
| 失败语义 | 原owner失败标记证明错误，legacy回原ERROR表示、CONTROL保留原sentinel／结构；看似sentinel的合法值正常可视化 |
| 输入／其他命令 | key、paste、创建、变更及ExpandChecked未纳入该分类；没有修改发送次数／顺序或输入排空 |

2s从首次格式投递算，不是socket到达或target验证的端到端期限；5s兜底也不能承诺打断已进入的OS调用。legacy解码／分词在本owner之前，其完整前置计费仍开放。Source倍率预留覆盖后继请求／格式结果，不以它冒充整个原生前端已闭合资源预算。非格式回复保留原wait语义；只有取得owner／被明确拒绝的格式走新接收器。

## 实际回归

25最终优化runtime执行13个顶层测试×5轮=65个顶层通过，另50个子场景通过，总115个通过记录，0fail／skip。

- 普通原生CLI慢格式五轮：后台target由真实pane_id验证；前台capture **755–1241µs**、输入回执 **372–511µs**。原scope／shell PID不变，原helper恰执行一次，原CLI得到实际后台pane结果。
- 六类格式（display、window、pane、client、buffer、session）：4个真实CONTROL客户端同时保持，普通格式仍可用；9KiB padding拒绝整个结果，错误后可继续使用。
- 普通helper超2s后返回timeout，在不变3s外层检查内完成，延后副作用未发生。错误文字前缀被CLI改写与后端ERROR分别验证；不会用任意正文猜失败。
- 成功的旧sentinel样文字保留；35另在相同产品代码上追加5轮AUTH无-p后端错误回复验证，未把它等同于CLI无-p前端的显示／exit-code；pure合同另验证reply断开／超时不是空成功。
- 原CONTROL／checked作业、懒求值、两occurrence、typed错误、目标删除、同pane busy、原代次和no-replay继续通过。
- 64KiB UTF-8／CRLF／CJK／emoji最大paste，带／不带bracket共10个实际场景，原native reader逐字节确认归一化、边界、无额外Enter，之后原shell PID继续输入。没有触碰系统clipboard。

list-sessions的前端在强制Unix psmux fixture中扫描目录，但其registry文件名保留Windows反斜线拼法；因此矩阵的session项使用同一真实server的AUTH raw命令，不伪造Windows文件枚举。其余五项和慢格式使用实际CLI。20的fixture错误（CLI改写ERROR前缀、目录枚举）保留，23／25按准确边界复验；测试没有以忽略一次实际CLI失败来伪称该前端通过。内部set-buffer无-w，仅写隔离backend的buffer stack，不调用系统clipboard。

## 全套与兼容

22完整固定Rust：**4858通过／96失败／1忽略**，前轮4851／96／1，24精确失败名集合新增0、消失0。新增7项覆盖分类、2s原期限／迟到租约、超时撤权、可信失败标记、源超额、真实CONTROL不被替换及独立8槽clone寿命；并在分类中保护最大paste。没有修改上游断言、豁免或跳过原92环境／历史失败和4项大paste合同差异，不称全Rust门禁通过。

26最终Go及race各2939通过／215skip／0fail；vet、mod verify、500物理行、339目录结构及10准备器合同通过。新增两个native opt-in在基础套件skip，真实运行单列25，不计skip为通过。08为中间Windows单元目标，27为最终完整Windows Main测试目标no-run交叉构建，均不是Windows执行。

28新／Alpha5 runtime与历史／当前Go client各3轮通过，原pane保留，新runtime的v2与v1 client依次共存，旧runtime正确不宣告v2并回退。31用显式验收tag运行完整backend包、匹配bundle三文件校验和实际Unix candidate／OpenTerminal，通过；不当作普通无标签或Windows整包启动。

32–34在所有构建／检查结束后复用原20场景、5轮、1／5会话、120×32／500×200、2 run／行及100 run／行、原8MiB／16MiB门槛。10,000输入回执p99=278–378µs、max=317–651µs；真实TCP停读另5,000输入，p99=214–339µs、max=425–662µs。五会话view启动RSS增量3,059,712–3,125,248B，密集视图13,639,680–14,118,912B，低于原门槛。关闭后Go quote均0，原shell／history保持，OS RSS仍高13,361,152–13,877,248B，不能填0。baseline包含预启动worker，不能用view增量证明固定成本为零或所有预算闭合；不是30分钟输出、TUI、Windows working set／宿主反馈验收。

## 源与产物

固定MIT上游仍`20aa1d7254ee93f64dafa059ef89341d9767470a`，依赖／Cargo.lock及LICENSE不变；owner／client分类和合同为ASD独立MIT，未复制iTerm2代码。最终286源成员逐项验证，实际无钩子候选只注册已验收的显式feature16383；恢复上游测试树另分角色。

| 产物 | 字节 | SHA256 | 证据 |
| --- | ---: | --- | --- |
| native optimized psmux | 7399008 | `706aa6ad88e4991d63c4bae1bf1df8c978b1042ab10f25e8f9c7cd006c8e0668` | 实际Unix原生测试 |
| Windows optimized psmux.exe | 10507264 | `c59ffa9e2d48d9a7168d1bae496c8bf2a7eec667941395ba5ee5944eb592cac6` | 完整MSVC交叉构建，未执行 |

15构建因准备目录尚未完成而没有启动编译，16为依赖顺序不确定的中止构建，不作产物证据。随后确认完整source manifest后才启动18／19，源内容未改，所有正式字节／hash来自18／19；没有把工具调度失败记成产品回归或复用不明产物。30保留旧pin拒绝新exe的RED，31更新**显式验收profile**后通过；普通profile仍原accepted runtime和v2=false。

## 剩余完成条件

本轮代码确认：CLI list-sessions前端仍使用500ms read timeout，忽略read_line错误／EOF，可能在格式慢于500ms时把不完整回复当空行；本轮没有修复或声称实测该前端，需要独立有界记录／期限和失败测试。其源码位置是固定main.rs的list-sessions分支（约1788–1820），不是新后端reader。AUTH后端的2s合同不能替旧前端自动续期。

其他本地待办：raw checked展开、内部直接AppState求值／native getter／先复制后计费、动态status／订阅cache、其余格式／CONTROL producer及copy／search／冻结退出的普遍公平性、长期资源门禁。不能把本轮的只读格式owner泛化成全部原生输入／命令都已迁移。

Windows整包实际启动／升级／回退、新旧运行时共存、普通shell／Agent键鼠／IME／clipboard、慢宿主和最右侧滚动条、8小时普通shell闲置后输入仍未执行。匹配cross-build及本地材料不替代实机门禁；默认v2和goal保持未完成，不推送发布。
