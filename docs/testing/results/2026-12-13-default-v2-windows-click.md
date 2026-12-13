# 默认 v2 与 Windows 真实点击

日期：2026-12-13。关联 [ADR-0098](../../adr/0098-default-v2-terminal-runtime.md)，FR-02/03/04/11/12、FL-002/005/015/016/017/018。用户本轮明确要求普通启动默认 v2 并在 Windows 实际点击。实现、验证及桌面证据随实际执行补充，不代表全产品／发布接受。

## 默认切换与 TDD

普通无 tag 与显式 `transportv2runtime` 选择相同固定 v2 psmux；原 `compactruntime` 保留。运行包摘要校验、原生身份检查、坏能力／绑定拒绝和跨 runtime 的 updater 拒绝不放宽。新包使用新目录，不覆盖日常安装或用户会话。

默认构建首次执行 `TestV2RuntimeProfileHasAnIndependentPinnedContract` 明确 RED：`default and explicit v2 profiles must exercise ordinary v2 entry`。随后只切默认协议与共享固定指纹；相同测试及六个协议兼容／硬失败子测试 GREEN。新 tag 覆盖范围让该固定合同也在无 tag 套件执行。

本机初始 PATH 无 Go，已按官方 JSON 清单核验并恢复 Go 1.27.4 至隔离 build 目录。最初 `.sha256` URL 返回 HTML，被摘要断言拒绝，未执行未核验工具链。DeepSeek 仅进行了七份公开源码的只读测试清单检查；其自动校验报 `go: command not found`，由 Codex 接管，未应用外部补丁。

完整回归首轮因临时 Go 工具链目录被 `go test ./...` 扫描而出现工具链自带 fixture 的构建错误；该轮已终止（自有 Go 进程 SIGTERM），原日志保留。隔离构建目录后重新执行，不将该轮计为产品测试结果。

## Windows 前置

此前 8 小时为 a06c55f8 产品／3653de99 测试，实际北京时间 00:00:24–08:00:26 通过，exit 0、fail/skip 0、私有映像剩余 0。属于旧验收构建，本轮不重计。

本轮新独立目录与 Interactive/Limited 预检任务已建立。2026-12-13T02:13:37Z 的只读预检观察 session 9、输入桌面 Default，零点击、零剪贴板 API；这只证明当时可访问桌面，不等于后续动作已通过。原 SSH 会话的 query.exe 不存在，保留为驱动前置失败，不改变系统配置。

## 本地完整检查与固定构建

实现提交 `ea5aab0ed28d8fac0f21f43aec64340735e5f0be`。`go test ./...` 与 `go test -race ./...` 分别为 2,941 pass、0 fail、243 opt-in skip（含子测试；各 1,258 顶层 pass、186 顶层 skip），不得相加为不同场景。vet、mod verify、显式 v2／历史 compact profile、500 行检查及 catalog/generated 通过。行数检查首轮仍扫描工具链而失败；随后工具链与模块缓存移出仓库再通过。新增 ADR 后重生成 COVERAGE 的 ADR 总数／零引用行，339 项 JSON 状态未改。发布辅助工具七项测试及 117 份应用负载 manifest 校验通过。

普通无 tag Windows 产品 SHA256 `98adad879d2e304ec0e04348e63072958232f22353f8f6bd7dab8884c0f99b3f`，27,899,904 B；launcher `24af5f5d2a63ac88bc2f39f5912dd6264bfc4ce3d17e37914ed7f96c02ded843`。从干净提交构建并核对 `vcs.modified=false`，无 transportv2runtime 标签。固定 runtime 沿 ADR-0098；新独立 ZIP 99,553,712 B／`b4ab1eefad6e3a467afa99bd4d77e5467d5db5d681b3df9c2d4cac71678ddb0e`，Windows 核对 123 份负载摘要，其中应用 manifest 为 117 份。外层还含原生测试程序，不冒称公开发行 ZIP；官方 Terminal archive 以 `273d6f15…` 校验，使用全新 portable 配置，不复制用户宿主设置。打包初轮未处理 Go 模块缓存的大写转义，在未生成 ZIP 前拒绝，修正打包助手后成功。

## 本轮 Windows 原生结果

Windows 10 19045，现有已固定的 PowerShell 7.7.0 作为测试驱动。实际普通构建运行结果：

| 套件 | 顶层 pass | 含子测试 pass | fail | skip |
| --- | ---: | ---: | ---: | ---: |
| 后端原生（五项生命周期、v2 shell 10s 空闲、默认合同） | 7 | 13 | 0 | 0 |
| 便携 CLI 无参数共用状态 | 1 | 1 | 0 | 0 |
| 首轮 UI 模型／组件 | 512 | 1,404 | 8 顶层／21 fail 事件含 package | 9 |
| 同 UI 二进制补固定夹具后 | 520 | 1,424 | 0 | 9 |

首轮 UI 漏随包携带三个 testdata 目录，失败均为缺失公开 JSON fixture；补齐 12 份原源码夹具并在对应目录执行，产品／测试 EXE 未变。不删除断言、伪造平台行为或重复计数。9 项 opt-in skip 不当作通过。真正 Windows 程序生成的 update contract 核对同一 ea5aab0e、产品 SHA 和 v2 runtime，metadata12／ui7 不变；原生套件结束的私有映像数组为 `[]`。这些模型结果不替代下面的实际鼠标流程。

## 实际桌面：局部行为证据

新包实际 Start.cmd 已启动；两个默认 Windows PowerShell shell 的原 PID／FILETIME、Session/Run 与独立回执均有记录。真实 SendInput 双击侧栏切换 A/B、终端区域单击与显式 Enter 已分别得到 `A_ONCE`／`B_ONCE` 各一次，切换前的未提交草稿保持；两个原 psmux 实际加载本次固定 conpty.dll 已独立观察。

截图发现清屏／焦点宽度切换后的侧栏文字缺失及旧终端文本残影，保留为未解决视觉问题，不能将功能输入通过表述为完整桌面或视觉通过。原生加号、重开及清理的最终边界见下节。

339 项 catalog 的 designed/not_run 基线保持，实际局部结果单列。

## 最终桌面结果与失败边界

本轮实际桌面总体为 **fail／部分行为通过**，不是全绿。全部控制器继续使用同一测试目录、原 shell 与未提交草稿，不因观测失败重建或重放命令。十段连续阶段共有 100 条动作／观察回执、15 次原生鼠标单击、5 次 key 动作、9 次 Unicode text 动作及 13 份编号捕获；重叠截图不当作独立场景。

已实际验证：Start.cmd 的默认新建、A/B 两个默认普通 shell、侧栏真实双击切换与终端区域单击、草稿保留、三次不同命令的单次执行、一次 UI 正常退出与重新打开后原 A 的继续输入。原 A PID 4372／FILETIME `134416023255855415`，原 B PID 11648／`134416025474061360`；Session/Run 在控制器回执中保持。A_ONCE、B_ONCE、REOPEN_ONCE 的最终独立文件计数均为 1。UI 重开后的身份断言实际执行，但最终 before/after 数组保存被退出观察失败打断，不补造缺失最终数组。

仍未通过／未解释：

- **实际绘制残影**：清屏与焦点宽度变化后出现侧栏标题缺失、旧终端文本和分隔线残留；重开截图仍见分隔线不完整。本轮没有同宿主旧 v1 对照，不把现象直接归因为 v2 协议。两份经检查的窗口内部原始 PNG 见证据目录，不包括边界外桌面和含账户路径的普通原生 Tab 截图。
- **原生 Tab 配置差异**：第一次点击命中 split button 中间区域，观察仍只有原 Tab；第二次按实际截图点击加号后确实新建一个普通 PowerShell Tab，但其标题为 `Windows PowerShell`，不是包内预期 `Terminal`，故等候条件超时。随后独立截图／两个 Tab 的实际名称确认了创建，按已观察的关闭图标只关闭该新 Tab。没有向该原生 shell 输入。`.portable` 标记及 settings.json 在源／实际目录均存在且字节相同，不能将差异解释为“复制漏文件”；生效配置来源仍待查。
- **第二次退出证据不足**：首次管理 q 的 0 退出已记；重开后 q 在 20 秒内没有得到预期的 0 回执。后续独立清理查询时两个原管理器均已结束，因此不将其记作一直卡死，也不反推第二次退出码为 0。重开实际字体／行距变化，而驱动沿用此前像素行距，第二次点击／退出的观察前提不足；须重新校准并保留原 process handle／退出码另验。

保留全部驱动失败：首段误将标题 TextBlock 和 TermControl 都当终端提供器（零输入）；修正为实际 TermControl 后，其 TextRange 没有可用行矩形；阶段 3 的错误“全新会话”前置为零操作；阶段 6 的 PowerShell 数组坐标括号错误为零键鼠；其余失败及可见点击 checkpoint 逐段保存。只读 UIA／窗口观察器有独立任务，早期观察器没有隐藏自身控制台，不能据此作全程无干扰声明。后续观察器隐藏自身窗口；没有访问剪贴板或修改 Caps／用户宿主设置。

## 回收、归档与范围

独立清理先复核两条原 Session/Run 与 PID/FILETIME，再各显式 stop 一次并等待原 handle 结束，CLI 两次均 exit 0。清理开始时两个管理器已结束，退出码不可追溯；剩余自有 Terminal 窗口通过其准确私有映像／窗口正常关闭。**强制产品结束 0、强制宿主结束 0，私有应用映像路径剩余 0**。这不是全机没有其他 shell 或完整宿主／外层 launcher 生命周期成本证明。18 个本轮准确任务与旧的已完成 8h 任务均核对动作后删除，独立复查 19 个 absent；计划任务 LastTaskResult 0 不替代 result.json 中的失败状态。

[证据目录与校验入口](2026-12-13-default-v2-windows-click-evidence/README.md)保存 RED/GREEN、本地全部检查、干净构建信息、固定负载／源码指纹、原生首轮失败及复验、十段桌面回执、两份已检查窗口内部截图、清理与旧 8h 最终结果。1,088 份指纹覆盖受跟踪 cmd/internal/fixed Bubble Tea 的 Go 源码（含测试）及模块文件，不是产品模块数；原目录其余历史源不纳入本轮这一范围。

Context7 按版本核对 Win32 SendInput／输入桌面，以及 Windows Terminal 1.25.3131.0 portable spec；文档只说明预期机制，不替代实际绘制／生效配置结果。源码变更已成为普通默认；日常旧安装未覆盖、未推送／发布。真实 Agent、IME／物理键盘、完整 Windows 配置／升级回退、Rust 既有失败与资源预算继续开放。实际桌面失败仍开放，不能因本地及原生模型绿色而宣称接受。

## 用户自行测试入口

用户随后询问 Windows demo 是否更新并希望自己测试。已新增桌面 **Agent Session Desk v2 Test**，指向 `%USERPROFILE%\asd-v2-demo-20261213\Start.cmd`，WorkingDirectory 为该新目录。复制前后核对 117 份应用负载；仅将 alpha.json 的 namespace 改为 `asd-v2-demo-20261213` 并同步包内 manifest 摘要／说明。程序仍是 ea5aab0e 的 `98adad87…`，三文件 runtime、launcher 与宿主配置字节不变。实际 Windows probe 与快捷方式回读通过；交付时 data 目录尚不存在、未代用户启动。

旧日常 demo、旧桌面入口和会话未覆盖，没有将自动化测试的数据库／会话复制到新 demo。新入口仍包含本报告已记录的显示和宿主配置问题，不是修复后或全通过的另一构建。回执与驱动追加进同一证据索引。
