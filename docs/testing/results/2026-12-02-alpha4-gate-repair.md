# Alpha 4 两项门禁修复与复验

**已完成并公开 [v0.1.0-alpha.4](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.4)。** 最终源码 827b42aa7bcbdb154acd9c690e22154444f99fd0；完整 Verify 和内置全门禁 portable 流程通过，六附件已独立匿名回下载验证。以下保留逐轮诊断，最终状态见文末。

2026-12-02，从已推送 f88ed46 继续；[原失败记录](2026-12-02-alpha4-public-release.md)及所有提交保留。只在本机隔离 fixture 和 GitHub Windows runner 执行，不连接日常 Windows。用户授权通过两项门禁后继续同版本预发布，不覆盖旧 tag／Release。

## 初始反馈环

- STAB-015：独立真实 SQLite 写者持有 BEGIN IMMEDIATE；未改生产的 store.Open 约 1.02 秒返回原 SQLITE_BUSY，原“每个并发 Open 必成功”前提确定 RED。后续分开并发 Save、并发 Open、持锁 fresh／v11／v12 的失败无半迁移与解锁恢复，不重放用户任务。
- STAB-011：原空帧和旧中文标题／页脚识别保留为基线。诊断探针只在全新目录下载固定官方 Terminal ZIP，启动真实 attached psmux → 原 asd.exe，观察 pane_title／原生窗口交接和当前英文工作区。先验证启动环境和原窗口链，再改正式采样探针；不先删窗口守卫，也不把 CLI 成功当作工作区可用。

关键决定见 [ADR-0085](../../adr/0085-release-gate-probes-and-initialization-contention.md)。实际运行、RED／GREEN、资源统计与发布结论在后续追加，诊断 workflow 不发布。

第一轮真实宿主探针 run 46849374983：原产品已通过真实 Windows Terminal／活祖先链／token 绑定，随后明确报 `workbench title acknowledgement unavailable`。实际 attached client 与 server 父链都保留；pane_title 一直为主机名，未启动 TUI。固定 psmux 默认 `allow_set_title=false`，`propagate_osc_titles` 先检查该开关；因此原始 title 不会进入 pane_title，探针无法转发。下一轮仅在隔离测量 config 显式开启 allow-set-title，继续观察真实标题，不预先改 HWND 标题、不改产品守卫。

第二轮 run 46850209860：只开启 allow-set-title，真实产品／Terminal 启动成功，观察到真实 pane_title 后才开启 host 标题转发。原空工作区显示英文 Navigation 页脚，已不再有旧标题／中文常驻页脚。正式资源入口接入 attached client、真实 HWND／PID／创建时间／nonce 属性及标题核验；终端模式页脚隐藏，需单次下游 fixture ACK 才建立受控焦点，再以 F6 和可见管理页脚复核后 q。未知焦点仍拒绝退出文字。测量 Terminal 及辅助开销并入单独 driver 组，不计产品合计；该分组扩展的 RED→GREEN 保留。原采样、窗口、输出负载、原进程与清理条件未减少。

正式资源首轮 run 46851365386：Windows SQLite 定向 race 全部通过；真实产品在测量时钟 668.6 ms 发出标题，随后 C# 观察器首次 Add-Type 冷编译使核验直到 3899.5 ms 才完成，产品原三秒 title 应答预算已过。失败为测量器自身启动开销，不延长产品期限；下一轮在启动与计时前初始化观察器，并把拒绝时的 alive／path／绑定数／caption 单独报告。原失败和时间线保留。

观察器预热后的 run 46852331913：四档托管工作区／输入 ACK／关闭重开／原 nonce 解除和窗口关闭均完成，全部 22 个采样阶段、279 个快照；direct-10 的第二个夹具在 25 秒只写 1993 行，未达原 2000 行门槛，整体仍 failure，最后十个夹具只能按严格原身份兜底结束，六项正常清理不能当七项。没有降低门槛或称为产品低吞吐。另识别 Windows redirected anonymous pipe 的同步读取可能占据共享 .NET pool，增加受控阻塞读取的确定性排空回归；下一轮使用最多二十个固定长期 reader 排空 direct 夹具双流，错误必须 join，实际负载速率／大小／时长和门槛完全不变。此为测试脚手架改动，旧 CI 的调度根因仍按证据区分。

## 通过的对照及最终候选

648774c 的完整 [Verify 46852329487](https://github.com/liuhui-code/agent-session-desk/actions/runs/46852329487) 通过，22 阶段／280 快照／七次正常清理；其独立资源 run 的 1993 行失败仍保留。修复排空后 d1f48a1 的 [46856155699](https://github.com/liuhui-code/agent-session-desk/actions/runs/46856155699) 通过：22 阶段／279 快照／七次正常清理、零强制清理；八次 HWND 绑定／产品正常退出／窗口关闭、六次单次下游 ACK，direct-10 每份实写 2499–2500 行。受控阻塞读取证明旧共享池排空可能阻断控制续接，新长期 reader 可继续推进且全部 join；这不追认旧 CI 唯一调度根因。

本地普通／race 各 824 顶层／2012 含子测试通过，各有非 Windows 跳过一项；vet／模块／500 行／catalog 和 16 项 CI 工具回归通过。最终发布工具七项通过。目录仍保持 339 个设计／执行基线，实际证据单独记录。

首次完整 portable [46856805527](https://github.com/liuhui-code/agent-session-desk/actions/runs/46856805527) 已通过全部原生／资源、打包和十二条版本／迁移命令，但清理时实际报 WinError 32，文件正是验证器自己打开的 metadata.sqlite3。Python Connection 的事务上下文不等于 close：新增实际 SQLite Connection 观测回归先 RED，显式 contextlib.closing 后 GREEN；不靠 GC、忽略清理错误或产品锁预算变化。新候选使用精确新提交，旧构建未发布。

最终 **827b42a** 的 [Verify 46859295445](https://github.com/liuhui-code/agent-session-desk/actions/runs/46859295445) 与 [portable 46859301461](https://github.com/liuhui-code/agent-session-desk/actions/runs/46859301461) 全 success。portable 流程在同提交的原生合同和完整七场景资源门禁后，才构建／原生生成合同／打包。最终资源 22 阶段、280 快照、七次正常清理、零强制清理；阶段样本与缺口原样保留。实际门禁运行 exe 与发布 exe 的 SHA256 相同。

## 根因分界与修改范围

- **STAB-011 是测量启动／识别失配**：detached ConPTY 没有当前真实宿主与活祖先链，旧 UI helper 要求已删除的标题／中文常驻页脚。固定旧 helper 与真实新帧对照复现识别拒绝；attached Terminal 的实际窗口守卫仍有效。另两次新探针失败分别确认默认关闭 OSC 标题传播、冷编译观察器挤占产品三秒应答期限。只修测量器，不放松产品 owner 守卫。
- **STAB-015 是测试把初始化竞争混为提交丢失**：Open/init 的 BEGIN IMMEDIATE 可在原一秒预算返回 typed SQLITE_BUSY，外部持锁确定复现。并发提交仍须全部保留；并发打开／fresh、v11、v12 拒绝／备份／解锁恢复另行验证。生产 Open／迁移／恢复代码未改，错误没有被吞掉，用户任务没有自动重放；原 CI 的具体锁持有者无采样，未编造唯一调度归因。
- **后续失败独立处理**：direct 对照排空共享池风险由受控阻塞测试与实际写量对照验证，固定双流 reader 有界；验证器的数据库句柄泄漏由实际 WinError 32 和显式 close 回归确认。没有降低原资源负载、行数、采样、身份或正常清理条件。

核心产品 Go 源码本轮不为门禁添加绕过入口；CI／发布工具和测试改动均 <=500 物理行。Windows Server 自动化窗口和受控输入不是 Windows 10／用户 Terminal 实体反馈，也不是对真实 Agent 的输入模式、Ctrl+C、退出冻结或宿主 scrollbar 根因确认。

## 发布与证据

公开时间 2026-12-02 10:44:11 UTC，Release ID 466151103、prerelease=true，tag 注释对象 95ff2ac449da676c321543a7bf258449ee852ad9 指向最终源提交。六份上传摘要／草稿回下载／公开匿名下载均匹配，[公开回执](2026-12-02-alpha4-gate-repair-evidence/public-verification.json)和[资产清单](2026-12-02-alpha4-gate-repair-evidence/assets.md)可复核。完整包 35,903,030 字节，SHA256 为 `f24ba90ff42c045d21769ac805273f37680cbc1caa3df716baf02c99c54298a0`。

真实 Alpha 3 创建／停止一份隔离 shell Session/Run，备份 v11，再迁移 v12；原 15 张旧表记录、v11 备份和配置 fixture 字节保持，旧版拒读／旧 updater 拒绝新格式，最终临时目录清理成功。原生 CLI 证据[在此](2026-12-02-alpha4-gate-repair-evidence/final-portable/portable-check/result.json)。不是活 Run 跨安装迁移或真实 Agent 历史恢复；原配置作用域、升级边界和实机待验项继续保留。

仓库保存最终完整 portable 日志／资源观测、独立 Verify 的原生阶段、选定失败与回归、公开回执和原始下载摘要索引；文本归一化为 LF 后另算 SHA256SUMS。三份受控二进制夹具数据库在 `/private/tmp/asd-alpha4-repair-20261202/` 保留并记入摘要索引，不当作用户文件或产品资产。发布后只补文档证据到 main，不移动 tag、不覆盖旧 Release、不连接日常 Windows。
