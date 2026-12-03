# v2 能力与绑定：严格合同、真实旧后端及有效几何

2026-12-04，基线`9aeb382`。继续[ADR-0097完整A—D矩阵](2026-12-03-terminal-transport-implementation.md)，未以局部成功替代完整目标。不连接Windows、不操作用户安装或日常会话、不推送发布；保留updater、删除、键盘、Markdown和桌宠等全部既有提交。

## 本轮实现

[绑定规范](../../TERMINAL_TRANSPORT_BINDING.md)固定完整base／规范feature次序及子集、精确unknown另连接fallback、bind／bound小控制schema与首个checkpoint门禁。新增Go `ProbePSMuxTransport`仅做认证只读发现，AUTH／回复有512B边界、查询总3秒并受caller context约束；失败Unavailable、静态阶段和保留类型的脱敏cause。它**没有被默认DialPSMux调用**。

Go `Binding`由串行endpoint loop拥有，验证请求／回执／首屏顺序；失败清scope并封闭，typed失败不返回部分身份。baseline不是输入授权，没有认证服务、事件／输入／credit或健康监督接入。decoder必须保持同一连接的highest message ID，测试的ACK→checkpoint链确实复用同一record decoder。

Rust `transport_capability.rs`／`transport_bind.rs`独立实现同样合同，后者先走既有8KiB JSON预检、拒绝转义，再借用typed字段。Serde1.0.229／serde_json1.0.151沿原Cargo.lock；隔离peer全部11个registry依赖name/version/checksum均在固定Alpha6 lock中，产品依赖不升级。Context7 resolve后查询官方serde-rs通用借用／deny_unknown_fields说明，索引没有该固定版本专用入口；最终以固定源码及实际编译／borrowed pointer测试为准，不把通用文档当版本升级证据。

Rust peer只做stdio合成，无AUTH服务／PTY／clipboard，也未由prepare注册；scope身份是公开固定fixture，**不是实际runtime随机epoch或认证证明**。因此这不是实际psmux v2 binding完成，基础能力未广播，PERSISTENT v2常量也不构成该命令已被实现。

## RED→GREEN与设计缺陷

| 行为 | 已保存RED | 修正与GREEN |
| --- | --- | --- |
| 完整base feature | 临时新API仅认前缀，缺event仍放行 | 严格白名单／顺序／完整base；拒绝未知／重复／缺项及不支持的版本／限额 |
| typed bound失败 | pane_epoch全零仍返回部分Request／前两个身份 | 所有失败返回全零结果，Binding封闭，晚到正确回执不能重开 |
| 选中feature子集 | 新构造器最初忽略offered，允许未offer的line-delta | Supports校验并在Begin前拒绝；formatter成功不代表实现完成 |
| Go/Rust分类 | 空feature串Go missing-base、Rust invalid-features | Rust统一为空集合缺base，真实pipe矩阵GREEN，不隐藏reason |
| 失败offer | 零值误表示legacy | Unavailable为零值，error不再携带看似合法fallback结果 |
| AUTH边界 | 过长Key到达dial | 发起任何连接前按完整AUTH≤512B拒绝；不打印密钥 |
| native有效几何 | 要求ACK尺寸echo请求，拒绝真实largest的有效pane尺寸 | request ID／目标／feature严格匹配，ACK cols/rows独立表示有效尺寸；首checkpoint按ACK校验，旧请求尺寸不能抢先通过 |
| 行诊断 | 将512B本地上限写成对端Declared | LF无长度声明，Declared=0，Read为已消耗行字节；阶段与cause保留、限额来自协议常量 |

RED为新候选／临时API baseline，不声称已发布Alpha包含同名v2接口或这些候选缺陷。各测试输出FAIL保留；初期封装命令末句cat的exit0不当作测试通过。没有提高线上2MiB、view保留8MiB或共同32MiB目标。

## 三种真实本机后端与只读性

macOS darwin/amd64、Go1.27.4、Rust1.95.0。新建临时HOME/config/registry/namespace、禁止warm、只起`/bin/sh -i`；不复用用户端点。不代表ConPTY／Windows Terminal。

| 固定后端 | 实际结果 |
| --- | --- |
| Alpha6原源zip，未加compact／v2 | v2 query精确unknown→另连接compact query精确unknown→legacy offer；既有Dial也能以legacy取得首屏 |
| ADR-0095旧compact候选 | v2精确unknown→另连接compact；既有Dial正常 |
| 当前A2 bounded候选 | 同上compact，无v2声明；既有Dial正常 |

每例实际2个query连接／4次AUTH或query写，audit无attach／resize／终端输入；原pane／尺寸前后相同，先后shell builtin `$$`为相同正PID，非导出变量仍为`owned_probe`，并验证fresh input。identity输出只匹配行首，避免输入echo被当成执行证明。不用非Windows空pane_pid做伪证据。测试结束只kill本例owned session。

legacy源从SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767` archive独立解出108源成员，确认无ASD-VIEW-CAPABILITIES；locked/offline native build42.52秒通过，保留上游7 warnings，未改上游源。这里的“legacy”仅指这份固定Alpha6源码，不能概括所有同报3.4.0的官方／第三方二进制。旧compact／A2源码及产物沿前轮固定证据，未覆盖重建。

首个native探针遗漏辅助`list-panes`的明确`-t`目标，三例在CLI查询失败（exit1，64B诊断省略）；补齐owned target后三例通过，没有改产品行为或放松权限。原失败日志保留。

## 共享几何的实际证据

同一隔离A2 server、`window-size largest`、两个compact client：A请求200×60；B请求120×32，二者实际frame及后续list-panes均为同一pane的200×60。只记录几何／pane数字及无正文标记；owned cleanup command成功。源码对应`server/mod.rs`的ClientSize及`resize_window.rs`动态策略，不靠推测。

这证明候选原“回执必须echo请求尺寸”的合同有缺陷。修正后Go实际record绑定测试接受后端有效200×60 checkpoint，拒绝相同scope但旧120×32首屏；身份、请求号、feature、尺寸上界和失败封闭未放宽。实际服务端仍须在处理bind后一致捕获ACK与首屏；此报告没有证明尚不存在的v2 producer做到这一点。

## 自动化、构建与范围

Go/Rust实际进程pipe覆盖11组capability声明的成功／分类、三组feature选择的Go bind→Rust借用decode／encode→Go bound，并将Go canonical bound反向送Rust验证；fixed hex golden独立检查所有16B身份。恶意schema／未知字段／超尺寸／缺base／负零／转义目标均拒绝且无ACK。Rust14项合同通过（含已有codec／JSON测试），无Runtime新feature注册。

原pipe／状态回归含：取消／context期限、不完整／超长LF、AUTH失败无fallback、断连不重试、借用字段／未知字段、错request／target、关闭后迟到结果、重复Begin／bound、首delta、错误scope／几何、保留原owner及无部分身份。不是普通Agent“ready”、input_written、事件副作用或UI物理反馈验证。

几何修正前ordinary/race各2601项含子项pass、2个Windows条件skip；**最终冻结源码**重新ordinary/race均exit0，各2603项pass、同2项skip。分别保留44源manifest，不混用两轮。最终vet／mod verify及Windows x64 App、wire与terminal测试程序交叉构建通过。跳过仅`TestWindowsLaunchEnvironmentAndScriptBoundary`、`TestWindowsCommandPATHEXTOrderAndMissingPATH`；无测试文件package skip不计用例。最终2秒fuzz128,215次、37个新interesting、无失败，不是长时稳定性或Windows证据。

Rust同源MSVC release peer交叉构建14.79秒通过，249,344B、SHA256 `8887f8e8459cd8d62a772b3fa2517e283e50503b4b341383096937441ce0f129`；final Go Windows wire 7,341,056B、terminal测试程序7,500,288B、App27,094,528B。没有运行Windows程序、生成新psmux bundle/profile或迁移SQLite/TOML。源码、产物／所有失败和检查日志见[证据目录](2026-12-04-terminal-capability-binding-evidence/README.md)。

App依赖图如今含wirev2，因为新probe在terminal包中引用了它；默认入口三个文件`compact.go/psmux.go/backend/terminal.go`未改，新probe的非测试引用只有自身声明。依赖图或cross-build均不证明默认连接改用v2。标准旧握手／键盘／粘贴／copy／MD等回归继续走原路径。

最终文档检查1226个相对链接均存在；source limits／catalog339／diff检查通过，新增产品Go源最长144物理行，所有owned Rust模块≤500行。仅源／构建hash，无用户数据摘要；Go、Cargo及native探针句柄均确认终态后归档，没有把观察超时当退出或重复启动依据。

## 剩余完整目标

继续A2全源格式／cache／overlay／队列记账和实际峰值；B必须接通实际认证runtime capability／PERSISTENT v2／bind与epoch来源、Rust视图生成、UI owner／本地代次，补input/event及其他control schema、单次native输入回执、可靠事件／消费credit／公平调度和独立健康；C再完成ACKed行delta／checkpoint对照恢复；D完整Windows包、默认shell8小时闲置、Agent返回、真实输入／IME／粘贴／选择、宿主右侧滚动条、资源及更新回退。

STAB-014/018/020保持开放；Windows纯闲置timeout／freeze未复现闭环，不宣称已经修复。仍有可在本机推进的实际端点工作，不因Windows离线将整体目标标为阻塞或完成。
