# 便携版更新与程序回退

[Alpha 8 已公开](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.8)，包含 d 持久删除及需显式配置的 HTTP question 只读监听；真实 CLI 联调尚未验证。Alpha 8 与 Alpha 7 的 metadata／UI／runtime 更新合同相同，受管理安装仍须通过完整合同、原作用域和 UI 正常退出检查；推荐完整 ZIP 新目录。旧于 Alpha 7 的版本不能仅程序跨 runtime 升级。[本轮发布与六附件核验](testing/results/2026-12-15-alpha8-release.md)。

[Alpha 7 已公开](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.7)。默认 v2 runtime 与 Alpha 6／5／4 不同，即使 metadata 同为 v12，旧 U／仅程序更新也不能跨 runtime 升级。使用完整 ZIP 新目录，保留原安装和有效备份；不自动搬迁 data、活 Run 或 Agent 对话。后续同合同程序更新仍须原 scope／runtime 和正常关闭 UI。[本轮发布核验](testing/results/2026-12-14-alpha7-release.md)。

[Alpha 6 已公开](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.6)，实际原生更新合同与 Alpha 4／5 的格式及终端库逐项相同。Alpha 5 受管理 Windows amd64 便携安装可在下述 U 面板明确填写 `v0.1.0-alpha.6`，审阅后更新；须保留原 scope／runtime、干净候选并正常关闭工作台。Alpha 4 沿用显式 CLI；Alpha 3 v11 不能仅程序跨格式更新。[本次发布核验](testing/results/2026-12-03-alpha6-release.md)，用户 Windows 公网更新／窗口交接仍待验。

[Alpha 5](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.5)新增下述 U 更新面板。与 Alpha 4 的实际原生更新合同格式／终端库逐项相同，仍是按需同格式程序更新；[历史发布与六附件核验](testing/results/2026-12-03-alpha5-release.md)单列。

[Alpha 4 已公开](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.4)，其[会话逻辑删除](SESSION_DELETION.md)将 metadata 升为 v12，Alpha 3 为 v11。仅程序更新必须同格式，Alpha 3 的更新器会拒绝 Alpha 4，不能用旧包回退已迁移的数据库；应保留有效旧备份和原安装，关闭旧 UI 后再按明确作用域使用新构建。不把修改 user_version、清库或解压新包当成自动迁移方式。[原生迁移与附件核验](testing/results/2026-12-02-alpha4-public-release.md)已单独留证，不承诺活 Run 跨目录搬迁。

[Alpha 3](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.3)已公开，完整 ZIP 的 Start.cmd 默认 Anya。仅程序更新可获得角色功能，但不替换旧启动入口；正常退出 UI 后，原入口显式传入 `--pet --pet-style anya` 才按该角色启动。[本轮验证](testing/results/2026-11-29-alpha3-public-release.md)不关闭既有 Windows 公网下载超时 STAB-012。

Alpha 2 提供按需 update CLI；U 继续查询公开发布。没有后台检查或常驻更新进程。决定见 [ADR-0070](adr/0070-explicit-portable-update-and-rollback.md)。

[Alpha 2 完整便携预发布](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.2)按 [ADR-0072](adr/0072-reproducible-windows-portable-delivery.md)增加固定 `asd-launch.exe`／Start.cmd；每次从 alpha.json 选择当前程序，CLI 与 UI 统一包内缺省作用域。它和 Terminal 配置属于完整 ZIP，不会由仅程序更新补装。六个公开附件已匿名下载核验，实际 Windows 公网下载／切换／回退结果见[发布报告](testing/results/2026-11-28-alpha2-public-release.md)。

## 适用范围

仅原生 Windows amd64、已有 alpha.json 的受管理便携目录和固定 terminal-runtime。首次换到支持 update probe 的程序仍走人工交付；历史 Alpha ZIP 不会因此自动具有更新能力。当前程序和候选都须为可识别的干净构建，并声明相同 SQLite 格式（公开 Alpha 3 为 v11，Alpha 4／5／6／7 为 v12）、UI v7、launch／keybindings／recent-dirs／Agent recovery v1 以及三份终端运行库哈希。

本轮只更新程序 exe；涉及后端、外部资源、新依赖许可证集合或状态格式变化的发布，须完整打包并另行验证。更新只切换安装入口，保留数据库格式、启动模板、界面偏好与快捷键文件，保留 Run 与已接受输入，不把新进程启动当作恢复对话。SHA256 和 GitHub HTTPS 只提供本次传输／资产一致性，不等于代码签名或独立发行者认证。

## 工作台内更新（Alpha 5）

Alpha 7 按 [ADR-0094](adr/0094-bounded-update-retries-and-progress-deadlines.md)补充下载韧性，已随 Alpha 7 发布，Alpha 6 原包保持旧行为：metadata／manifest／program 分阶段脱敏诊断，502／503／504 最多三次安全 GET，每次重新从规范入口开始，退避纳入期限。整次下载上限 10 分钟，正文连续 30 秒无正字节进度即终止；较短调用者期限与 C 取消仍生效。不会自动重做安装事务或把半流拼成候选。实际回归与现场待验见[修复报告](testing/results/2026-12-03-updater-resilient-downloads.md)。

Alpha 7 还分开显示发布查询／下载与安装检查／复查结果。下载前检查最多五秒且失败不下载；结束后复查使用独立最多五秒工作台 context，避免耗尽下载期限后误报 `Installation not ready` 并遮盖真正错误。检查超时、取消、busy 只表示状态未知，不能据此要求 repair；具体固定版本复现与边界见[检查专项](testing/results/2026-12-03-updater-inspection-context.md)。该修复已随 Alpha 7 发布，Alpha 5／6 字节保持旧行为。

按 [ADR-0091](adr/0091-workbench-portable-update-and-restart.md)，管理焦点 `U` 打开 Updates 面板；终端焦点的 U 仍发送给原程序。`R` 按需查询公开发布和当前安装，`D` 下载面板中显示的确切 tag，`X` 丢弃已暂存下载。只支持本机受管理 Windows amd64 便携目录的当前干净构建及原包内作用域；独立 exe、自定义 backend/runtime/namespace/state、其他平台只查询，不切换错目录。

候选通过完整摘要、probe、状态格式与运行库核对后，`Enter` 审阅具体 tag／commit 和影响。默认 Cancel；`Space` 声明其他使用此安装的工作台已经关闭，`Tab` 选 Restart and update，再 `Enter`。窗口过小、输入或设置尚未完成时拒绝确认。下载中 `Esc` 返回原终端继续使用，单个下载 worker 继续运行；`U` 可重新查看。`C` 明确取消操作，取消回执不能采用迟到候选；查询中返回会取消查询。返回或取消都不触发安装。取消时已经完整暂存的候选可下次检查、丢弃，不自动安装。

确认后当前 UI 正常退出，释放终端客户端、桌宠、数据库和单实例门禁，再由旧程序执行现有离线 apply。成功后从新入口执行一次有限的 Windows Terminal 外层启动流程，打开新的专属窗口；旧更新进程在启动确认后退出，不驻留为新 UI 的父监督进程。桌宠／编辑器／配置参数保留，窗口 token 重新生成；后台 Run 保留，不重发输入。没有定时检查、自动下载或常驻 updater。

安装或重启失败不会自动重试、停止 Agent 或用备份覆盖当前数据。查看错误并使用下述 `update status`、`repair`、`rollback`；入口已切换而新窗口启动失败时，可先用原快捷方式启动一次。启动确认沿既有实例机制，不等于新 UI 健康、真实 Agent 或跨版本会话验收。

首次获得本面板仍需安装含该功能的完整版本；Alpha 4 不会凭空出现新入口。跨 schema／运行库更新仍拒绝，尤其 Alpha 3 v11 → Alpha 4 v12 不适用。完整包资源更换和跨格式自动迁移另行设计。[本地合成验证及交叉编译](testing/results/2026-12-03-workbench-update.md)与 Alpha 5 CI 原生组件／资源门禁均已有证据；Windows Terminal 实机升级／失败恢复与 RSS 待验。

## 用户操作

在安装目录的普通 PowerShell 中读取当前程序路径；保留本次操作的 `$app`，它在切换后是可用的前版入口。下次更新重新读取当前入口。

```powershell
$root = (Get-Location).Path
$app = Join-Path $root (Get-Content -Raw .\alpha.json | ConvertFrom-Json).entrypoint
& $app update status
& $app check-update
# 用自己明确选择的真实发布 tag 替换以下示例；不按发布时间推定开发版落后。
& $app update download --tag v0.1.0-example
```

下载时原工作台可继续使用。历史发布缺少 asd-update.json、产品资产或 API SHA256 digest 时拒绝，不静默安装旧包。

正常退出所有使用这个安装目录的工作台，再执行：

```powershell
& $app update apply --confirm-closed
```

程序仍检查并持有当前作用域的启动门禁和 UI 存活 mutex；工作台在线就拒绝，不帮用户关窗口或杀进程。`--confirm-closed` 是用户对其他 scope／登录会话和不参与协议的旧 UI 的声明，不是自动检测已覆盖这些情况的证明。管理 CLI 仍可能写同格式元数据；备份采用 SQLite 一致快照，不要求终端或 Agent 停止。

安装前校验两个程序的无后台 `update probe`、当前文件／候选哈希、运行库和 metadata；元数据存在则创建并验证备份。成功回执给出 current／previous 和 `.asd-update` 内的 metadata_backup 文件名。再手动调用原快捷方式一次；安装器不自动重试启动。

新版本界面不能使用时，正常退出它，用本次更新前保存的程序入口回退：

```powershell
& $app update rollback --confirm-closed
```

回退再次校验前版程序、运行库和当前元数据格式，只换程序入口，保留更新后的新数据。不会用旧备份覆盖当前数据库。若当前数据已由其他方式升级到不兼容格式，回退拒绝；离线检查和恢复仍用 [metadata](METADATA.md) 明确选择新的目标数据库。

## 中断、丢弃与边界

```powershell
& $app update status
& $app update repair --confirm-closed
& $app update discard
```

intent 存在时不再 apply／rollback。repair 只核对旧／新入口完整文件的摘要：仍为旧入口则撤销准备、保留已下载候选供重新审阅；已是新入口则仅完成清理；两者都不是时拒绝自动修复。它不重新启动程序、重新做备份或恢复数据库。discard 仅清除已确认无安装事务的固定下载槽；不会删除根目录的版本或备份。未知文件／链接／无法核对的状态保留供人工检查。

流式下载缓冲 32 KiB，产品最多 64 MiB、合同最多 32 KiB、API 元数据最多 256 KiB。公开 Alpha 6 及之前仍为下载整体两分钟／元数据五秒；Alpha 7 改为整次 10 分钟、metadata 20 秒、manifest 30 秒、每次响应头 30 秒及正文无进度 30 秒，包含退避且不随进度无限续期。Retry-After 超过有限等待预算时报告失败；取消或下载失败不切换入口。只有一个下载槽，最多三个本协议产品槽、三个轮转元数据备份及一个固定捕获临时槽；原目录已有的旧版本不自动删。当前和前版不用于准备新版本；未登记的槽拒绝覆盖。备份大小取决于现有数据库，这些数量限制不是磁盘总预算或长期 RSS 通过证明。

并发更新由安装目录内核文件锁串行拒绝；进程退出由 OS 释放。替换入口使用同目录完整临时文件再 rename，事务 intent 留作中断辨别；不是断电持久性或对不合作文件编辑器的原子 CAS 保证。不要在更新期间手改 alpha.json／版本文件、替换目录或从其他安装工具更新同一目录。

## 发布方和后续 Agent

在 Windows 上，用最终干净、已验证的候选生成合同；不为改版本字符串重建未验证字节。输出路径必须不存在。

```powershell
.\asd-windows-amd64.exe update package --program .\asd-windows-amd64.exe --tag v0.1.0-example --output .\asd-update.json
```

必须将这两个原始文件作为同一个公开本仓库 Release 的资产发布：`asd-windows-amd64.exe`、`asd-update.json`。发布不由 package 命令触发；现有 workflow 不会自动为本功能发布。下载端要求两资产均 uploaded，API digest 为 sha256；合同中的 tag／源 revision／大小／产品摘要必须与资产及实际 probe 一致。合同 protocol=1，platform=windows/amd64；字段以 internal/updater/contract.go 为准，不能靠手填虚假的兼容值越过检查。

只允许 GitHub 的本仓库下载入口及明确的 GitHub 资产 CDN HTTPS 重定向，不附带账户、凭据或本地会话内容；超过三跳拒绝。规范 JSON 拒绝重复键、大小写别名、未知字段及不合法 typed 值。旧发布不会被补造更新声明，也不因本功能实现而获得完整 Windows／签名／许可／发布接受。

Alpha 4 的 v12 与 Alpha 3 的 v11 不能仅程序互换；勿手改更新合同或数据库版本绕过校验。恢复旧备份应另选显式目标并验证，不自动覆盖新数据；metadata 迁移不会恢复 Agent 对话历史，也不会自动接管不同 runtime 路径的存活后台。
