# Alpha 4 发布准备与门禁记录

**后续结果：Alpha 4 已于 2026-12-02 10:44:11 UTC 公开为 prerelease。** [Release](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.4) 固定产品／launcher 提交 `827b42aa7bcbdb154acd9c690e22154444f99fd0`，tag 注释对象 `95ff2ac449da676c321543a7bf258449ee852ad9`。两项阻断及后续测量器／打包验证器问题均继续修复，最终两个全门禁流程通过，六附件匿名下载大小／SHA256 全部一致；详见文末和[逐轮修复](2026-12-02-alpha4-gate-repair.md)。下文保留首轮失败当时的状态，不代表当前仍受阻。

2026-12-02。用户授权普通快进推送 main 并发布下一份 Alpha prerelease；不移动旧标签／覆盖旧 Release，不改 Windows 日常安装或启动会话。初始干净 HEAD 为 `73f3255e73827b74b5cd6edbb16c12e7a0948d56`，远端 main 为 `dc34a909476e76d284baf2be177b34cb851055ac`，恰好十个提交，已核实祖先关系。公开最新预发布为 Alpha 3，检查时 Alpha 4 标签／Release 均不存在。

## 推送与检查

首次 push 连接中断；只读确认远端仍为旧值后，HTTP/1.1 普通 push 成功，独立 GitHub API 确认 main 到达 73f3255。原始回执在[证据目录](2026-12-02-alpha4-public-release-evidence/)。没有 force、标签覆盖或发布操作。

[Verify 46837207756](https://github.com/liuhui-code/agent-session-desk/actions/runs/46837207756) 已完成：Linux job 成功，Windows 原生合同阶段成功，后续资源阶段报 `Normal Tab workspace did not become ready in its driver ConPTY.`，整体 **failure**。[job 状态](2026-12-02-alpha4-public-release-evidence/verify-jobs.json)与[失败日志](2026-12-02-alpha4-public-release-evidence/verify-failed.log)保留。现象与开放的 STAB-011 相同，不能推断所有根因一致；旧资源观察器仍要求旧标题／中文常驻页脚，启动命令与当前窗口所有权交接也不同。本轮不放松 owner 保护、不修改该门禁来制造通过、不拿新候选 CLI workflow 替代资源接受。未通过时阻止本轮公开发布。

## 干净候选准备

原程序版本常量仍为 Alpha 3。新版本识别测试先 RED 后改为 `0.1.0-alpha.4`；版本包复验通过。首次全包测试在沙箱回环监听被拒绝，沙箱外原测试通过，没有修改测试语义。离线负载校验新增篡改拒绝回归，先 RED 后 GREEN，发布工具共六项通过；500 行和 catalog 检查通过，catalog 只验证结构。

按 ADR-0072 增加只产出 artifact 的手动 Windows portable workflow：核对完整预期提交与干净树，保留现有 windows.ps1 原生门禁，构建同提交程序／固定 launcher，以实际 Windows 程序生成合同，固定摘要下载历史运行库／许可／源码及官方 Terminal，再调用原打包器。不得复用旧产品字节、手填原生合同或自动创建标签／Release。最终候选的实际运行与资产状态在后文追加，准备记录不等于构建通过。

新 CLI 验证器只在独立临时 fixture 执行离线命令：完整初始负载检查后核对版本／真实 probe／launcher，以真实 Alpha 3 建 v11 空库、保留 v11 备份、新程序迁移 v12、旧程序拒读 v12、旧 updater 拒绝新格式。偏好／快捷键字节不变检查仅证明这些离线 CLI 未重写文件，不能当作 UI 配置装载或真实有数据迁移验收。

## 变更及边界

候选涵盖十个已保留提交中的会话删除、BackTab／类型化输入、严格流帧与错误分型、OSC 8 Markdown 目标和显示格命中、工作区 View／复制移动有界优化；拟发行说明见[候选说明](2026-12-02-alpha4-public-release-evidence/release-notes.md)。产品原测试／探针证据分别见相应 12-01／12-02 报告，不重复计数或提升 Windows 接受。

metadata 从 Alpha 3 v11 升至 v12，旧同格式程序更新拒绝跨格式升级；v12 不能由 Alpha 3 回读。完整包新目录不自动搬数据／Run／Agent 对话，明确作用域和旧备份后才能显式迁移。UI v7、其余配置 v1 与运行库哈希保持；[便携说明](../../WINDOWS_PORTABLE.md)和[更新边界](../../UPDATES.md)同步。

Windows 日常测试机离线，本轮不连接；Ctrl+C、Agent 退出后现场冻结、Windows Terminal 最右侧滚动条及共同迟缓、实体 Ctrl+单击和删除等仍待实机验证。GitHub Windows Server CLI／原生合同检查不等于 Windows Terminal 实体桌面测试。

## 最终候选提交与实际失败

候选准备提交 `f87ab1364c20f2e752ea8807e8157039d408231d` 已普通快进推送并由匿名 API 独立确认。版本测试与工具回归、ADR／升级说明及 workflow 都在该干净提交，没有覆盖此前十个提交。

| 检查 | 精确运行／结果 | 边界 |
| --- | --- | --- |
| 最终 Verify | [46840269977](https://github.com/liuhui-code/agent-session-desk/actions/runs/46840269977)，整体 failure | Linux job success；Windows 原生阶段 success，资源阶段 failure |
| Windows 原生阶段 | [summary](2026-12-02-alpha4-public-release-evidence/final-native-summary.json)，所有 14 个记录命令 exit 0 | ordinary／race／vet／modules／catalog／source-size／实际构建／config／metadata／exit／官方 psmux 原生门禁；ordinary 840 顶层／2025 含子测试 pass，40 个环境／helper／权限相关 skip；后续独立 psmux 原生九顶层通过、零 skip。race 是非 JSON 输出，只报告命令成功，不编造逐项计数 |
| Windows 资源阶段 | [summary](2026-12-02-alpha4-public-release-evidence/final-resource-summary.json)，同一工作区未就绪错误 | managed-0 的末屏为空，只有 1 个启动观察 snapshot，没有完成测量阶段，不当作资源通过或性能／RSS 数据 |
| portable 候选 | [46840352325](https://github.com/liuhui-code/agent-session-desk/actions/runs/46840352325)，failure | 在 windows.ps1 ordinary unit 阶段停止；构建、打包、实际 Alpha 3 迁移 probe、六附件上传均未执行 |
| 错误输入守卫 | [46840290513](https://github.com/liuhui-code/agent-session-desk/actions/runs/46840290513)，failure | 首次手动调度误填 expected_revision；严格源码守卫拒绝，没有构建。随后另发正确完整 SHA 的上轮候选，未修改守卫 |
| 本地 Windows 交叉构建 | [build-info](2026-12-02-alpha4-public-release-evidence/cross-build-info.txt)／[摘要](2026-12-02-alpha4-public-release-evidence/cross-build.json) | f87ab13、clean、windows/amd64 PE；没有原生执行，不是可发布 portable 附件 |

portable 失败明确落在 `internal/store/concurrency_test.go:41` 的 `TestConcurrentConnectionsKeepAllCommittedIdentities`，由 `store.Open` 返回 `open metadata: database is locked (5) (SQLITE_BUSY)`；[原测试事件](2026-12-02-alpha4-public-release-evidence/portable-unit-failure.json)和[失败阶段摘要](2026-12-02-alpha4-public-release-evidence/portable-native-summary.json)保留。它与同提交 Verify 的通过是两次独立执行，不合并为全绿，也不以一次成功消除另一次失败。

源码确认 Open 的 `initialize` 取 BEGIN IMMEDIATE，沿既有 1000 ms busy_timeout；测试让四个 Open／建 schema／Save 并发，又要求四者全部无错误，可能超出 ADR-0009 的有界竞争合同。但本轮只有拒绝错误与源码条件，没有现场锁持续时间／持有者采样，不追认唯一调度根因、不直接改生产锁预算或放宽断言。登记 STAB-015；后续先用独立持锁连接和启动屏障分别验证 Open／Save 的有界拒绝、成功提交保留、失败事务无半份记录，再决定测试与合同如何对齐。没有自动重试用户任务，也没有为取包循环重跑失败 workflow。

完整下载的 native artifact 保留在 `/private/tmp/asd-alpha4-20261202/`，[文件摘要索引](2026-12-02-alpha4-public-release-evidence/downloaded-evidence-index.json)可核对；仓库保存选定原始 summary／失败日志与[逐项计数](2026-12-02-alpha4-public-release-evidence/native-test-counts.json)。CI 原 artifact 的留存期不能当作永久保存承诺。证据 SHA256SUMS 对应仓库 LF 文本；原下载文件的字节摘要独立保存在索引中，不能混为同一字节文件。

## 发布状态与下一道门禁

**本轮发布受阻，未创建 Alpha 4 tag／草稿／公开 Release，也没有六附件或公开下载 SHA256 可以报告。** 不将本地交叉构建充当 Windows 原生合同，不手填合同，不绕过 failed gate。08:30 UTC 的[匿名独立核对](2026-12-02-alpha4-public-release-evidence/anonymous-release-readback.json)确认 main=f87ab13，Alpha 4 标签与公开 Release 均 404，公开最新预发布仍是 Alpha 3；之后仅追加本报告等文档证据提交，不改变已测产品源。

恢复公开发布须先解决并复验 STAB-011 的真实窗口／测量入口与当前 UI 就绪合同，以及 STAB-015 的并发打开失败；随后从选定最终干净提交运行现有全门禁和 portable workflow，执行真实旧／新程序的升级 fixture，取得六附件后再创建不可覆盖的 tag／prerelease，并做公开匿名下载摘要核验。Windows 实体日常验收仍单列，不冒充已完成。本轮没有连接 Windows 测试机、改默认设置、更新日常安装或启动日常会话。

## 后续完成：最终发布与独立核验

最终源提交 827b42a 的 [Verify 46859295445](https://github.com/liuhui-code/agent-session-desk/actions/runs/46859295445) 和 [portable 46859301461](https://github.com/liuhui-code/agent-session-desk/actions/runs/46859301461) 均 success。原生 ordinary 为 843 顶层／2031 含子测试 pass、40 个环境／helper 等 skip；原生 psmux 单独九顶层／15 含子测试 pass、零 skip。race／vet／模块、原 config／metadata／killed-writer／exit 门禁通过。七场景资源 22 阶段、280 快照、七项正常清理、零强制清理；原 120×32、100 行/秒×256 字节×25 秒、3 秒预热／12 秒采样及 >=2000 行等标准未降低。统计仍保留覆盖缺口，不能当长期预算或完整生命周期 CPU。

Go 1.27.4 原生构建，实际程序生成合同，product 与 launcher 同一 clean revision；初始 ZIP 299 文件、298 负载摘要、runtime／许可集合均验证。发布 exe SHA256 `7bab1889675d393cdc05a45f604dd10213c4c638bec747612cb8f8139b7e3957` 与资源门禁实际执行的程序一致。本地交叉构建单独成功，其字节不同，不用它冒充原生发布物或 Windows 执行证据。

真实 Alpha 3 在全新临时作用域创建并明确停止一份普通 shell Session/Run，保留 v11 备份，然后最终程序迁移 v12；全部 15 张旧表记录相同。旧版拒读 v12 并保留文件，旧 updater 明确返回 unsupported update state formats，UI／快捷键 fixture 字节不变，临时目录清理成功。只证明受控 CLI／元数据和配置未重写，不证明用户 UI 偏好全部装载、真实 Agent 恢复或活 Run 跨安装迁移。

标签确认未占用后仅新建／普通推送，未 force 或移动旧标签；新草稿 ID 466151103 的六附件服务端 digest 与回下载字节均一致后才公开。草稿按 tag 的 REST 查询返回 404，改以已认证列表定位并按本轮精确 ID 核验后公开，没有重复创建。公开后另用无认证 Python HTTP 请求确认 main/tag 指向、draft=false、prerelease=true，并独立下载全部六附件，大小和 SHA256 都匹配。原始[公开核验](2026-12-02-alpha4-gate-repair-evidence/public-verification.json)、[六附件清单](2026-12-02-alpha4-gate-repair-evidence/assets.md)、[发行说明](2026-12-02-alpha4-gate-repair-evidence/release-notes.md)及[原生结果](2026-12-02-alpha4-gate-repair-evidence/final-portable/portable-check/result.json)永久记录。原始下载字节和仓库 LF 文本的摘要分别记账；受控二进制测试库留在本机隔离证据目录并记录摘要。

本记录之后只补文档／证据提交到 main；发布 tag 固定上述源提交，产品／工具／工作流源不变。Windows 日常机全程未连接或更新。Ctrl+C、Agent 退出后现场冻结、宿主滚动条与共同迟缓、实体 Markdown 点击／删除／IME、真实 Agent、长稳和完整兼容接受仍未宣称完成。
