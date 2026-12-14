# Alpha 7 发布记录

**已公开 [v0.1.0-alpha.7](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.7)**，Release ID 480949942，draft=false、prerelease=true，公开时间 2026-12-14 01:59:38 UTC。产品与注释标签固定 07a81c0b7c30f1e791025f16692813d1fade4a1e，标签对象 33090f123187224d9d7825a544dff3ca2fbf383b。六附件服务端与实际草稿回下载的大小／SHA256 一致；公开匿名六附件回下载也全部匹配，注释标签与正文另经无认证 API 核对。[证据目录](2026-12-14-alpha7-release-evidence/)。

2026-12-14。用户明确授权将当前代码合并 main、push 并发布 GitHub 新版。干净开发源 `dbde61a4778088f520f0b5ab4357ee7bda0eb915` 相对原 main `4f112795d273c1be424b43b05d45cdceb4289e9d` 有 184 提交，fast-forward 后普通推送成功；前两次 HTTP 分块传输中断，远端核对未变化，改有界缓冲后成功，未 force／丢提交。

本轮准备 `v0.1.0-alpha.7`。版本识别 RED 显示旧 Alpha 6，变更常量后 GREEN；全套实际结果与最终产品提交、工作流、资产、公开状态在完成后追加，准备阶段不宣称已公开。

默认 v2 固定 psmux `1b9758d4488f244dd653c4a4e1cd3cbcd29793961e969c87d717c54094224a83`，对应源码 ZIP `ceaa015120589ada70b08177c13fad15e574589ba0588fa93c2b9b8feb8d631d`，原生构建与源码匹配证据见 [程序观察报告](2026-12-13-program-observation.md)。本轮逐文件重核既有受控构建负载，118 项匹配，不从日常 data／设置采集。Go notices 与实际程序 28 个嵌入模块集合一致；完整发行许可审计仍开放。

Windows 日常机 SSH 本轮超时，未执行远端发布操作；改在 hosted Windows 上保持原原生合同、七场景资源、独立 Verify，另测实际 v2 bundle。历史 Alpha 3 保留作隔离兼容 fixture；草稿临时 distribution 输入按 asset ID 和摘要绑定，公开前移除，最终仅六附件。产品／launcher 在同一干净 revision 构建，由实际 Windows 程序生成 update 合同，不能手填合同或在测量后换 exe。

功能范围见 ADR-0098／0103／0110／0111 与各自实际报告。十份仅后台末帧、当前画面另算、512 KiB 总预算不变，单活动连接仍重建。右键 Add to chat 沿原 Run Paste，不额外 Enter；原生真实 Codex 的既有 11 顶层／19 含子项结果属于先前 `68d2fbf4`，不能冒用为本次新字节的实体宿主验证。Alpha 7 的 runtime 与 Alpha 6 不同，旧 U／仅程序跨 runtime 升级拒绝；使用完整 ZIP 新目录，不自动迁移活 Run／Agent 历史。metadata v12、UI v7；未签名实验预发行，完整桌面／IME／真实 Agent／新字节长稳和整体资源接受仍开放。

CodexSaver 发布审查被路由为 needs_codex（protected domain，0 模型请求），本轮发布集成由 Codex 完成，无工作者补丁应用。

## v2 原生测试消费者适配

准备提交 `5094ac7f` 的 Linux Verify 与 Windows 命令专项已通过；独立 Windows 基础合同已进入资源阶段，尚未作为最终发布结果。审查本轮新启用的 bundle flow 发现它原为 legacy 消费者：直接读取 Rows、没有绑定／应用 v2 视图，也没有释放持有帧。仅将测试消费端适配为 v2 Bind／Apply、独立有界 Snapshot／Release 和单最新观察泵；普通 legacy 路径沿原接口。Unicode 精确输入、40 行历史、alternate resize、原 PID／Session／Run 和重开断言保持，等待尺寸消费者也释放帧；不改产品输入、runtime 或协议门槛。最终提交需重新执行门禁，旧候选状态另存。

## 原生资源失败与退出顺序 RED→GREEN

准备源 278fc699cab4cb04ce2cea06d6c4b578101b9ca0 的 Verify 49186838801：Linux success，Windows 基础 native checks success，但资源失败，不能作为发布通过。Windows Server 2025 10.0.26100、镜像 win25-vs2026 20261207.335.1、PowerShell 7.6.10；仅完成 5 阶段／65 快照，managed-0 两次 q 为 0，managed-1 / recovery-idle 后 q 为 1。所选 fixture 有限输出实际完成 2499 行／639744 字节，after-load ACK 收到，F6 管理 footer 明确后才发送 q；不是焦点未确认时盲送。失败发生在 Stop-Manager 原非零退出门槛，不降低标准。资源原始 artifact 16707011688（467427 字节）SHA256 f6205252338ded28e443ee74d9e93787693be83cad056259ac7ca5821d299c36，本地回下载一致；失败摘要与事件另存。

Go 新回归在管理 q 返回 QuitMsg 后模拟框架最后恢复写入，原代码确定得到 host clipboard output unavailable or write failed（RED）。Update 内 Model.Close 同时关闭了物理输出；现抽出 prepareQuit 仅停止模型、视图、输入，外部 Close 在 Program.Run 返回后再关闭 host output、收尾可靠复制 ticket。四个内部退出点统一，保留实际错误；GREEN 及相关排空／复制收尾 race 回归通过。原生完整复验结果完成后追加，不能仅据 Go 测试宣称现场已修复，也不将较早 3db697da 未知 exit 1 改为通过。

资源助手新增失败后所属 driver pane 的最后 200 行取证及小型 routing fixture，原 gate、退出等待、所属进程检查不改。若取证自身失败仍保留原非零错误；不访问用户剪贴板或日常目录。


后续只读代码追踪实际委派给 deepseek-v4-pro（1 次请求），工作者指出终端 reader 错误自身不直接产生 CLI 非零状态，并因缺少 Close／物理输出定义请求回 Codex；该报告未确认根因、无补丁或命令执行。Codex 独立读取 Close 与 host output、添加上述 RED、实现修复并复验；不将工作者推测作为产品证据。

同源 portable 49186876657 的原七场景资源测量完成，但只读 GITHUB_TOKEN 下载未公开草稿输入返回 HTTP 403，未进入 v2 专项或正式打包；它不能替代独立 Verify 的资源失败。自动审批拒绝给 portable job 增加 contents:write，理由为扩大 CI 仓库写权限超出发布授权。该修改没有提交／应用；保留 contents:read，以仅授权该单文件的 GitHub 短时只读下载链接交付，仍核对 asset ID、SHA256、固定源码与实际 runtime 合同。临时链接经 event 文件读取并遮蔽，不进入源码／证据，不向 runner 发送账号或仓库写凭据。输入获取前置，过期／错摘要早停；没有提前公开输入或减少门禁。

只读链接方案随后也被自动审批拒绝，理由是短时 bearer URL 可能保留于 workflow 元数据；该方案未实际发送或运行。两项方案均停止，不再要求用户批准。最终采用无凭据的公开静态输入分支 release-input/v2-20261214，准确输入提交 8a41214317e02b1c7cc1f60bdf47c2a8f9c757c6，三个根文件：README、5855 字节逐文件清单、6189022 字节输入 ZIP。ZIP 的 48 文件全部限定为 terminal-runtime、licenses、psmux-source.zip，逐项 SHA256 复核；没有 asd 程序、账号或会话数据。普通非 force 推送成功，未将二进制并入 main。CI 保持只读，按准确 Git 提交取得公开输入，原摘要和合同校验保持。前述授权问题已由更小权限替代解决，无需提高 CI 权限或传访问令牌。

## 许可输入补齐与 Unicode fixture 对照

最初 demo 衍生输入只有 48 文件，尚未携带 Go 标准库及完整 vendor notices，不用于最终发布。按与原生 runtime 构建相同的 vendor ZIP（841d1c40d70fcd9fe95052032652bdf3a3ea4615253a3c8c60652850d82cd699）补入 247 个依赖超集的 464 份 notice、两个本地 Rust crate 原文和 Go 1.27.4 LICENSE／PATENTS。三个缺原文的 crate 从各自 Cargo VCS 精确提交取得 workspace 许可；两个 GNU 目标包明确标注共享 winapi 0.3.9 来源，不假称原归档带有这些文件。索引是源码 notice 清单，不是精确链接图或法律合规结论，完整审计仍开放。最终公开输入提交 9eacb1a95d208ec0f7d984c4c74dc542686947b5，518 文件／7193335 字节，ZIP SHA256 2f64f3e5d921fc68fa995ddcdc9091338ba3ea2015adc782df9e6462c109afee；runtime、源码 ZIP 和 28 模块 Go 索引与旧输入完全同字节。

源 0e5fdf08 的独立 Verify 49189474992 两项 job 均 success，含修复后完整短资源；同源 portable 49189517505 也完成资源，但新增 v2 bundle 测试在 normal.txt 实际取得 ALT??α，而非 ALT输入α，其余四项 v2 profile／拒绝检查通过，选区 UI 检查和打包未执行。这是保留的 RED，不能忽略或将问号作为正常 Unicode 断言。

该 fixture 使用 Console.ReadLine，增加显式 CP437 应用对照和 UTF-8 声明：同一 Run、同一 SendText 输入先在 CP437 下观察替换，再在 65001 下要求完整原文，normal／alternate 的 ALT输入α 断言保持。编码回执、实际文件和原 PID／Session／Run 同时留证；只有原生结果才能确认这次归因，未改产品数据传输或用户程序的代码页。v2 功能检查前置以尽早暴露失败，原完整 native／Go／race／资源门禁及构建后打包合同仍全部必需。

依据：[Console.InputEncoding 官方说明](https://learn.microsoft.com/en-us/dotnet/api/system.console.inputencoding)；[Console setter 的 reader 重置](https://github.com/dotnet/runtime/blob/main/src/libraries/System.Console/src/System/Console.cs)与 [Windows 输入流编码路径](https://github.com/dotnet/runtime/blob/main/src/libraries/System.Console/src/System/ConsolePal.Windows.cs)。不把当前 main 实现当作本次 PowerShell 内嵌 .NET 的版本升级，实际编码由受控进程回执确认。

## 最终同源门禁与实际字节

最终源 07a81c0b 的 [Verify 49192433197](https://github.com/liuhui-code/agent-session-desk/actions/runs/49192433197)、[portable 49192556007](https://github.com/liuhui-code/agent-session-desk/actions/runs/49192556007)、[命令专项 49192560277](https://github.com/liuhui-code/agent-session-desk/actions/runs/49192560277) 均 success；先前取消或失败不计为最终通过。

| 检查 | 实际结果与边界 |
| --- | --- |
| Linux Verify | 全套 Go、race、vet、模块、固定 Tea／UV、目录及源码限制通过 |
| 两套 Windows 基础门禁 | 各 1337 顶层／3090 含子项 pass，68 顶层／101 含子项 skip；19 个记录命令 exit 0；每套 1345 源指纹前后相同，不累计成两倍独立测试覆盖 |
| 官方 psmux 原生 | 每套 10 顶层／16 含子项 pass，fail／skip 0 |
| 两套完整短资源 | 各 7 场景、22 阶段、280 快照、7 正常清理；各 8 次 UI q 均 exit 0，forced cleanup 0。原始观察缺口完整保留，不能将未观测填零 |
| 固定 v2 bundle | 5 backend 顶层 pass（race），1 UI native selection/input pass；fail／skip 0。实际 psmux 为 1b9758d4…，不以官方后端功能替代 |
| 编码对照 | 同 Run 初始 InputEncoding 437；明确 CP437 下 ALT输入α 变成 ALT??α，明确 UTF-8 65001 下 normal／alternate 均精确原文，保留 40 行历史、resize、重连和原 PID／Session／Run |
| 命令入口 | 12 顶层／27 含子项 pass，fail／skip 0；另一 probe job 按输入条件跳过 |
| 原生打包 | 589 ZIP 文件／588 清单负载；版本、程序／launcher clean revision 与原生 update 合同一致 |
| 兼容 fixture | 真 Alpha 3 受控 Session／Run 停止后 v11→v12，15 张旧表保持，v11 备份保留，旧读者和仅程序反向拒绝，配置字节不变；不等于活会话或 Agent 历史迁移 |

资源测量使用官方 psmux 3.4.0、system measurement host；实际 v2 bundle 另有上表功能检查。本轮没有取得新版本 v2 全资源预算、长稳、完整 Windows Terminal／IME 或全部真实 Agent 接受。两套资源的实测产品 SHA256 均为 3a16a1a287af4aa2f6b24a3000980314f012ab9042ba565d577580131ca57eb6，与发布 exe 同字节；没有测量后重建换包。

最终资源表、原始 samples／events、source-before／after、普通和 native 日志分别归档。Go 原生结果中的专用环境跳过不是通过；339 个目录案例的设计／not_run 基线保持。实际 v2 UI selection 是 Go 程序消息驱动的原生后端检查，不是实体鼠标／Windows Terminal 接受；此前真实 Codex 68d2fbf4 的边界保持。

## 上传、标签与公开

主分支实际 fast-forward 后正常推送，后续退出修复和 fixture 修正逐项提交；标签前核对远端 main 与所测源相同，所需开发源均为祖先。创建并普通推送唯一注释标签，无 force 或历史覆盖。草稿 target 更新期间 GitHub 回传自动 untagged 标识；正式标签推送后仅修正同一 Release ID 的 tag_name，没有重复创建版本。

54,709,961 字节 candidate artifact SHA256 8e01bbce6d7af147aa3a47f176da5876f70ea06ca8c56c02d0fa716a1357de34。最初单流下载慢，最终以八段长度／Content-Range 校验后合并，完整摘要一致；原单流仅被本轮 Ctrl+C 停止，exit 130，不作为产品失败。最终独立目录防止重复下载覆盖正在核验的附件。

删除本轮旧草稿输入资产 877075059，保留公开固定输入分支。仅上传六个正式附件，每个 uploaded，服务端 digest／size 与候选一致；按实际 asset ID 完整回下载再核对后公开同一草稿，prerelease=true、latest=false，未替用户更新或重启日常安装。

完整 ZIP 37,773,796 字节，SHA256 d4454baa309eb843b74bc4211717062559c13af063f110c7b3a2f0d11fddd80c。独立 exe 28,119,552 字节；全部资产、runtime 和格式字段见 assets-inspection.json。metadata v12、UI v7，其余格式 v1；三文件 runtime 与 Alpha 6 不同，旧 U／仅程序不能跨库，使用新 ZIP 目录且不自动迁移活 Run。

未签名实验预发行；已记录 Rust 套件继承失败未在本轮重跑整套或转绿，整体法律审计、平台／真实 Agent／长期资源及完整接受仍开放。原始 artifact 按 GitHub 留存策略可过期；本目录保存选定原始证据、来源 ID、摘要与复核脚本，不声明完整永久云端留存。

## 公开匿名复核与最终记录

公开后无认证 API 确认唯一 Release ID／draft=false／prerelease=true／公开时间／正文，注释标签对象 33090f12… 指向准确产品源 07a81c0b。无认证下载全部六附件逐一匹配候选大小与 SHA256，见 public-verification.json；没有携带账号认证或将认证头转给存储域。公开完整 ZIP SHA256 为 d4454baa309eb843b74bc4211717062559c13af063f110c7b3a2f0d11fddd80c。

发布后只追加 README、更新说明、Feature Ledger、ADR 链接及本轮证据到 main，产品和标签不再变化。证据子目录保持原始字节；大文本采用逐文件 round-trip 校验的 gzip，raw-compression.json 记录原始／存储双摘要，另有递归 sha256.json，Git 内容回读另验；raw Windows CRLF／终端 padding 不为文档检查而重写。Windows 日常机本轮始终不可达，未更换用户 demo、安装、会话、设置或剪贴板。
