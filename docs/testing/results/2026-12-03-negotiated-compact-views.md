# 2026-12-03 按连接紧凑终端视图实现与验证

基线 a404e36（研究），沿 b913536 固定 Alpha 6 源和复制帧证据；保留此前 5ae9e3b／704d77c 等 updater 修复。决策先写 [ADR-0095](../../adr/0095-negotiated-compact-terminal-views.md)，细化 ADR-0081。只在隔离目录构建和启动自有 shell；未连接 Windows、改用户安装／会话、推送或发布。

## 实现边界

Go `DialPSMux` 先独立认证、只读命令列表查能力，再开实际连接等待 compact ACK，之后才 attach／resize／dump。固定旧后端**单条未知命令会静默关闭**，最初该探测失败；源码确认 `in_command_list` 才有明确 ERROR，因此用只读列表精确触发旧版本拒绝，避免把 EOF／超时当“不支持”。仅精确 unknown-command 回落 legacy；畸形、截断、取消不获得输入权限。

新 psmux writer 注册前 ACK，首个显式 dump-state 前 gate compact push。`dump_layout_json_fast_for_view` 从生成源跳过 legacy per-cell content，而非生成大 JSON 后删字段；active copy 状态与 need_content 分开。命令回复及 push 按连接表示取共享 Arc 帧；未协商者保持原协议，某表示尚未构造的新连接等待自己的 dump，不偷换格式。FrameSlot 仍只保留一条最新快照。混合客户端额外构造必要的 legacy 布局，不能承诺旧客户端共存时已消除其全部编码成本。

compact 每条编码含 LF ≤2,097,152；仍超限则在写帧前发完整 `ASD-VIEW-ERROR frame-limit N 2097152`，不会截断、切换格式、自动重连／重放。Go 保留 LF／CRLF、原 Session/pane、屏幕／Unicode／链接预算、复制／光标校验。raw control 的环覆盖和有损 UTF-8 路径未接入。

`stream_metadata.go` 每连接保留 8 条记录的前缀类别、长度、序号及累计／未完成长度、时间、代次、可安全表达的 Session/Run ID、pane、表示和限额；不保存正文、原始前缀、URI、key、端点或内容摘要。读取批次只做字节边界扫描，失败／按需诊断才复制小结构；错误原分类保持，UI 加数字收据。类别是前缀观察，不等于 JSON 已验证或进程活性证据。生产不新增持久日志、轮询或后台进程。

## 实际 RED／GREEN 与线字节

macOS amd64，Go 1.27.4，Rust 1.95.0。两份后端均来自固定发布源 ZIP `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`；旧版 108 成员未改，新版只加独立 MIT 短模块及最小 glue patch，Cargo.lock 不变。源码版本仍 3.4.0，不能凭版本串判断能力。

隔离真实 psmux＋`/bin/sh -i`＋实际 Go adapter，同一私有 Session/pane，191×69 明确进入 copy：

| 实际记录 | 含 LF 字节 | 说明 |
| --- | ---: | --- |
| 固定旧 producer 完整 legacy copy | 2,238,384 | 旧 Go reader 在 2,097,152 前无 LF 而拒绝；普通 shell 输入及旧协议回落已先通过 |
| 新 producer 的 legacy 原协议客户端 | 2,238,384 | 同服务与 compact 客户端共存，旧表示未全局删字段 |
| 新 producer 的 compact copy | 24,197 | 实际 TCP 完整记录；多出的 24 字节为 asd_view marker，非仅算术投影 |
| legacy content JSON 值 | 2,214,213 | 新 compact 不构造该数组，发 `[]` |
| rows_v2 JSON 值 | 18,357 | 原行／格数据保留 |
| 新 compact 500×200 稀疏 Unicode／搜索画面最大记录 | 120,998 | 实际缩放；不是高密度最坏预算 |

191×69 降约 **98.92%**。原研究 24,173 是未含 marker 的算术估算，不能替换本次实际值。旧失败时完整 producer 长度来自独立同 pane dump；失败 TCP 尾部未补获，新旧线上完整记录另由有界诊断原协议 peer 实收。真实 fixture 内容只在测试内存检查，证据只保留结构和存在性。

混合客户端比较 rows_v2、复制状态／选区／copy cursor／highlight、光标、尺寸／pane、offset；同选区 native legacy 实际约 2,238,346–2,238,374 字节（client metadata／时点影响），结果相同。关闭旧客户端后 compact 仍正常；退出 copy 后原 shell 接受新的显式命令，原 PID／pane 不变。未把关闭 view 当停止 Run。

正向覆盖真实 Unicode 中文／组合字符／emoji、OSC 8 目标元数据、search prompt 与 highlight、191×69→500×200→120×32。最初用 LANG=C 的交互 shell 直接输入非 ASCII 命令未得到预期输出，独立 dump 同样无 Unicode／链接；探针改用 ASCII 八进制 printf **输出**确定 UTF-8 字节后通过，未改产品输入来掩盖该探针条件，也不将其作 Windows IME 证据。

有限 awk 高样式密度输出使 compact 本身超过预算：一次实际编码 **2,326,597** 字节，收到短拒绝而非该 JSON；实际最大已交付记录仍 120,998、未完成字节 0，原 shell 活，后续输入明确拒绝。数字受输出与快照时点影响，回归验证超限分支／完整边界，不写死该数字。

## 兼容矩阵

| 组合／故障 | 本地证据与限制 |
| --- | --- |
| 新 Go＋新 backend | 实际 probe→ACK→首帧→push、copy/搜索/缩放通过 |
| 新 Go＋固定旧 backend | 实际正常 shell／输入通过，legacy copy 仍按原 2 MiB 失败，符合回退边界 |
| 原协议客户端＋新 backend | 实际完整 legacy copy、混合连接和选择字段一致；未执行旧 Windows ASD EXE |
| 连接中途更换表示／Session/pane | 合成真实 Go 适配器拒绝并撤销输入权限 |
| capability／ACK 坏版本／长度／缺 LF／拒绝 | 合成拒绝，不 attach、不悄悄降级／重试 |
| compact 真超限／损坏／缺边界／半帧 | 实际高密度 producer 拒绝＋合成 2 MiB/半帧/粘连/坏 JSON 全链路守卫 |
| 最大合法记录分段到达 | 2 MiB 含 LF，未到 LF 不发布，到齐才接受；CRLF 既有回归保留 |
| 不同 updater runtime 合同 | 两向 Stage 及跨合同 previous rollback 拒绝，原 EXE／alpha／数据／runtime 不变，无 pending；同 runtime 既有更新／回退回归保留 |

## 构建与交付边界

Windows x64 psmux 离线 release **交叉构建**通过，9,537,536 字节，SHA256 `623714c155dd4096f0dc4baad11141344d46277d5301cc34d8dd1dad92a04b72`。ConPTY／OpenConsole 不变，严格验证新旧两个完整 profile，不接受任意哈希或混搭。普通 Go 构建保留旧 updater 合同，显式 `compactruntime` 构建的新整包合同匹配新 runtime；协议协商不受该标签开关影响，运行宿主 PID/FILETIME/DLL 检查不放松。源／完整三文件／构建信息准备在隔离目录，候选说明见工具 README。

Windows 测试入口 `TestWindowsCompactRuntimeCopyResizeAndOriginalInput` 复用真实 harness，明确 opt-in 后能力不符即失败；原有 official/legacy suite 不变。交叉编译不算原生执行。当前默认发布流程仍使用已发布旧 runtime；新候选需独立原生验证和完整源／license／contract 后才能推广，不能用 program-only U 获得新 backend，也不能把旧合同复用为新合同。

实现提交 **97e9779f963b5d76da9cb9d85b268a3f36974df1**；Windows Go 程序／launcher 从该干净提交构建，buildvcs=true／vcs.modified=false。program 26,990,592 字节，launcher 7,804,416；源码／runtime／源 ZIP 的摘要与构建日志见 [evidence 清单](2026-12-03-negotiated-compact-views-evidence/verification.json)。后续文档证据提交不改变该构建来源。

隔离草案完整 ZIP **35,987,904** 字节，SHA256 `bfc485290caab84dc9a16f88efb573df2ea7afcc6d8a7624dfc1475d2864bccd`，299 个文件。固定 Alpha 6 原始包只提供未变的 Terminal／license／资源；替换自有程序／launcher／runtime，使用全新专属 namespace，无 data 目录。逐个核对 ZIP CRC、299 文件大小／摘要、源归档 109 个成员与实际编译源码一致。新旧 source ZIP 未混淆。**没有复用旧 asd-update.json 或原生 Release manifest**，明确 CANDIDATE/native_windows_executed=false；它是完整交叉构建准备树，不是原生验收通过的可发布包，也不推荐用户安装。正式原生 contract、Windows 启动／迁移与发布门禁继续待验。

新 Go 路径下 120×32 普通 shell 无 Agent 空闲 **180 秒**、静默和周期 dump-state／NC、原 PID／pane 随后接受命令通过；再独立执行 copy／搜索／缩放／故意密集超限，全流程约 181 秒。只证明本机 POSIX 路径，Windows 现场仍开放。原进程清理核对未发现已记录的自有 PID 留存；没有广泛查杀或操作日常会话。

验证结果：`go test ./...`、`go test -race ./...`、最终新增 updater 回退测试的 `-race`、`go vet ./...`、`go mod verify` 均通过。默认及 compactruntime 的 backend/updater 回归和真实新旧 bundle 文件摘要校验通过；Windows product／launcher／fixture、backend／terminal／CLI 测试程序仅交叉编译通过。Rust 独立协议模块 4 测试通过，未声称执行上游全部 Cargo 测试。source limits 全通过，新增独立 Rust 模块 186 行、Go/Python 产品文件各不超过 500；已有上游大型文件只保存小胶合补丁，不声称将其全文拆短。catalog render 后 check --generated 通过，339 设计项执行状态未提升。

前置探针失败保留：单条未知命令无答复→改为固定旧源能明确拒绝的只读列表；已在 copy mode 中再次调用 copy-drag-begin 按旧协议不会建立新手势→测试按真实 UI 入口先退出 copy；LANG=C 的非 ASCII shell 命令输出未达预期→用确定的八进制 UTF-8 输出验证序列化。另有测试 fixture BOM 读取修正；这些不作为产品根因或 Windows 通过结论。关键 RED／GREEN、故障守卫、构建、同源清单和结构日志单独归档。

## 未闭合项

- STAB-018：Windows Terminal 中从未进入 Agent 的默认 shell 纯闲置现场仍未复现；本次闭合复制冗余路径，不宣称纯闲置已修。需结构收据＋同原 pane 的进程／writer 元数据核对真实触发分支。
- Windows 原生新 bundle 的 ConPTY、完整便携包启动／shell 续用／回退、原生老新版共存、资源与实体桌面，全部待验；不操作用户安装或日常 Run。
- 慢宿主 sink／大窗口高样式密度持续负载的公平性及资源门禁没有被本次字节收益取代；共存 legacy 仍需其编码成本。
- 紧凑后复制帧约 24 KB，不足以据此决定长期增量协议。先补同基线 profile；原 control output 不具备已验证的无损字节／反压合同，未切换。
