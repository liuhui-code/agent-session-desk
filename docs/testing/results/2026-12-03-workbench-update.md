# 工作台原地更新与重启：本地实现和验证

- 日期：2026-12-03；基线 `40a279c`，保留此前所有本地提交。
- 决策：[ADR-0091](../../adr/0091-workbench-portable-update-and-restart.md)，沿用 ADR-0070/0072 的版本槽、下载、备份、回退及中断合同。
- 本轮不推送、发布、部署或连接 Windows；不操作用户安装、数据库、Agent 或会话。
- [原始证据](2026-12-03-workbench-update-evidence/)，来源指纹与构建摘要分别见 `sources.json`、`verification.json`。

## 可用流程

管理焦点 `U` 打开 Updates；终端焦点的 U 保持原终端输入语义。面板按需查询发布并审阅安装，显示确切 tag，不按发布时间判断开发版一定落后。`D` 下载，单个 worker 与现有有限下载槽串行；`Esc` 可返回原终端继续使用，`U` 再打开查看，`C` 明确取消，`X` 丢弃暂存。没有后台定时查询或常驻 updater。

完整摘要、candidate probe、相同状态格式和运行库核对通过后，`Enter` 审阅候选 tag／commit 和重启影响。默认 Cancel；须声明其他工作台已关闭，再选择 Restart and update。窗口无法显示完整影响／候选时拒绝确认，持久设置和终端输入未完成时不退出。

真正 apply 在 `cli.Run` 等待内部 `run()` 全部返回之后执行：TUI 客户端、桌宠、metadata 和 workbenchHost 的 defer 已完成。原程序沿已审阅计划和离线互斥执行备份／入口切换，再从新目标执行一次有限的外层 Windows Terminal 启动，等待既有 WaitReady 回执，打开新的专属窗口。旧更新进程随后退出，不等待新 UI 整个生命周期，不产生逐次升级积累的父进程链。

保留用户参数和配置，去掉旧内部 inside-terminal／window-token，让原有宿主流程生成新 token。后台 Run 不停止，输入不重发。外层启动回执不是新 UI 长期健康或 Agent 恢复证明。

## 安全与兼容边界

- 仅原生 Windows amd64、当前受管理便携入口、干净构建、包内相同 backend/runtime/namespace/state 和原生标准输入输出。独立 exe、自定义作用域、其他平台仅查询，不升级另一个目录。
- `Engine.Review` 验证当前文件身份、安装摘要、候选完整摘要、probe、格式和 runtime，不取 UI 离线锁、不备份或写 metadata；没有候选时返回空审阅。`ApplyReviewed` 将确认绑定到计划摘要，另一客户端替换计划后拒绝提交；既有 apply 门禁再次执行，审阅不替代安装时检查。
- 取消、失败、过期视图或旧操作回执不能发起安装。下载可在面板外完成，只有同一代次且未明确取消的操作可在重新打开的面板显示结果；落盘候选始终仍需明确确认。每次最多一个操作，不按鼠标／按键创建额外 worker。
- 备份／校验／离线门禁失败不越过检查；入口已经切换但新窗口失败时明确要求原快捷方式或 `update status`／`repair`／`rollback`，不自动重试、恢复旧数据库或杀进程。未知中断仍需 ADR-0070 的显式修复。
- SQLite v12、UI v7、update protocol 1、launcher 和终端运行库不变，无新依赖。跨格式／运行库更新仍拒绝，Alpha 3 v11 → Alpha 4 v12 不因本功能放行。首次获得面板仍须人工安装含功能的版本。

## RED → GREEN 和具体证据

| 行为 | 证据与结论 |
| --- | --- |
| 安装与候选审阅 | `red-review.txt` 为缺少接口的编译 RED，`green-review.txt` 通过；读审阅不切入口、不备份 |
| 两阶段确认／单次下载 | `red-panel.txt` 编译 RED，`green-panel.txt` 及最终回归通过 |
| 退出后交接 | `red-handoff.txt` 编译 RED；最终回归验证 defer 先完成，再 apply／查入口／单次启动，参数边界保留 |
| 窗口太小不能确认 | `red-small-confirm.txt` 行为失败，`green-small-confirm.txt` 通过；覆盖 120×32、63×18、30×6、1×1 渲染边界 |
| 安装审阅失败不下载 | `red-unavailable-download.txt` 行为失败，`green-unavailable-download.txt` 通过 |
| 下载时继续使用原终端 | `red-background-download.txt` 行为失败；`green-background-download.txt` 与最终竞态通过，原 Session/Run 和新草稿保留 |
| 换计划／坏 candidate／scope 隔离 | `final-focused-race.txt` 覆盖 dirty、平台、当前文件身份、运行库、candidate、probe、格式、intent、替换计划，以及 binary/runtime/bundle/namespace/state 五种偏离 |
| SQLite 备份与回退 | `sqlite-lifecycle.txt` 及最终完整套件：真实 SQLite、SnapshotFixed／Check、切入口后新增第二条会话，程序回退后两条元数据仍在 |
| 取消／迟到／重复／失败 | 最终竞态覆盖查询取消、面板代次、明确下载取消后的迟到成功拒绝、后台完成、输入排空、设置未完成、安装／入口／启动失败和已取消上下文；不重试、不重复启动 |

最终针对性竞态 **16 个顶层测试＋18 个子测试通过，0 失败**。这些是本地合成／组件与真实 SQLite 检查：候选 exe 字节和 probe、离线 gate、宿主启动使用受控替身，不能当作真实 Windows 文件锁、ConPTY、Terminal 或 Agent 验证。

失败也保留：`panel-driver-first.txt` 的驱动在默认 Cancel 后未重新打开确认；`handoff-old-window-expectation.txt` 仍期待内部窗口参数，与新窗口设计不符。`focused-first.txt` 是测试驱动未排空初始 resize/input 回执就等待 worker，49.690s 后主动中断；`focused-timeout.txt` 是同一驱动的 15s 定位堆栈。修正驱动排空顺序后，产品的先排空输入保护保留。没有跳过失败测试或改门槛。

## 最终检查

环境：Go 1.27.4 darwin/amd64，隔离临时目录／fixture；完整套件包含缓存包，不宣称全部包重新执行。部分原有 fixture 需要本机监听权限，使用沙箱外执行，不访问 Windows。

| 检查 | 结果 |
| --- | --- |
| `go test ./...` | 通过，`go-test.txt` |
| `go test -race ./...` | 通过，`go-race.txt` |
| `go vet ./...`、`go mod verify` | 通过，`go-vet.txt`、`mod-verify.txt` |
| Windows amd64 产品／UI 与 CLI 测试二进制交叉编译 | 通过，`windows-*.txt`；未执行或安装 |
| 产品源文件 ≤500 物理行 | 通过，`source-limits.txt`；model.go 496、workspace.go 494、更新主体文件均更短 |
| 目录生成校验 | 通过，`catalog.txt`；339 个 designed/not_run 用例不晋级 |

完整检查后仅将 probe 的旧注释补上 review 调用场景，未改执行代码；最终 Windows 产品／CLI 测试二进制已按该注释版本重新编译。`before-background-*` 为补齐下载返回／取消前已通过的完整检查，保留但不冒充最终字节结果。`go version -m` 原始尾随 tab 保存在 `windows-build-info.raw.b64`，原字节 SHA256 见验证清单，txt 只是去行尾空白的可读投影。无实际网络下载／公开 Release 操作；沿用下载资产、坏哈希、备份失败、并发、repair 和 rollback 的既有回归。

新增长期内存只有一份小面板状态；按需单操作、继承 32 KiB 流式缓冲／64 MiB 产品上限及既有版本槽和备份数量。没有轮询或新常驻进程。未测本轮 Windows RSS，不宣称升级期间峰值或常态内存通过。

## Windows 待验

1. 在隔离的含更新合同便携包中，从当前干净构建下载同格式候选；公网下载、取消、后台完成、重开面板以及一次切换／回退。
2. 原生 UI mutex／文件锁和旧句柄释放，备份失败、intent 中断／repair、另一个登录会话或不合作旧 UI；声明不能替代这些现场覆盖。
3. 现有 Windows Terminal 设置下的新窗口、旧窗口退出、WaitReady 和新版本身份；桌宠／system-notepad／配置参数与后台 Session/Run/PID／草稿保持，连续多次升级不积累旧父进程。
4. 新窗口启动失败或超时是否保留明确恢复入口；真实升级、回退后的 metadata、外部项目文件和 Agent 历史分别核对。
5. 实际下载／切换期间的交互延迟和峰值／常态 RSS，真实 Agent 输入、IME、快捷键及宿主滚动条仍按既有门禁单独验证。
