# Alpha 6 发布记录

**已公开 [v0.1.0-alpha.6](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.6)**，Release ID 467303546，draft=false／prerelease=true，公开时间 2026-12-03 05:45:01 UTC。产品、launcher 和注释标签固定 `7b5d4fd55e349b4e69e6e55f0ccd02e075bb6f43`；六附件服务端、草稿回下载和公开匿名下载大小／SHA256 全部一致。

2026-12-03。用户授权将干净 fix/codex-form-observation 的 c695f8f 合入 main 并发布下一未占用 Alpha。远端 main 核对为 9baddbd6aadbda7aedf51f4f78e87a9199aaa566，属于修复源祖先；Alpha 6 标签未占用。保留 48a508e／afc210a 和全部前置提交，不覆盖旧版本，不修改用户日常安装或会话。

## 发布准备

版本识别先 RED（实际仍为 Alpha 5）后 GREEN；七项发布工具测试、源码 500 行限制、目录生成检查通过。新增 Windows 原生受控隐藏光标选择器的 live-grid 采集与清除测试，官方 psmux 及既有发布 bundle 分别执行；这不是 Windows 真实 Codex 或桌面宠物验收。测试交叉编译通过，不冒充原生执行。

沿 ADR-0072 现有 Verify、Windows portable 全门禁，从同一准确 main 提交构建产品及 launcher，保留资源原标准、兼容验证和失败证据。增加 command-entry 专项在相同提交复验 ADR-0092。待门禁完成后才创建新 tag／草稿预发行，核对六附件后公开并匿名下载复核。

功能与边界见 [命令启动](2026-12-03-command-launch.md)、[真实 Codex 表单](2026-12-03-codex-form-reminders.md)、ADR-0092／0093。真实 Codex 0.173.0 帧来自本机隔离 PTY 与无凭据本地模型替身；Windows CI 为受控程序与原生后端。用户 Windows Terminal、真实 npm 安装、实体 WAIT? 与切会话仍待验证。

metadata 保持 v12、UI v7，其余配置 v1；同格式 Alpha 5 受管理便携安装可按 U 审阅并就地升级，Alpha 4 可用显式 CLI 合同；Alpha 3 v11 不支持仅程序更新跨格式。需同一 scope/runtime、干净候选和正常关闭 UI；完整 ZIP 另目录不是自动迁移活会话。最终以实际合同对照为准。

本节为准备阶段记录，尚不宣称公开或门禁通过；后文追加准确提交、运行和附件核验。证据见 [目录](2026-12-03-alpha6-release-evidence/)。

## 首轮受控探针编码修正

3771677 的命令专项 47040331602：已有命令入口、bare codex、默认 shell、参数和缺失 PATH 全通过；新增 live-grid 测试等待识别超时。a61a06f 在 47040771339 保留完整测试自有帧，两个后端均实际得到 `> 1. Yes, proceed (y)`，而输入脚本源码为 `› 1.`。画面采集完整（32 行，未截断），断点在严格选中符匹配前。Windows PowerShell 的 Console 输出编码将该符号替换为 ASCII `>`；这不是已验证 Codex 的 UTF-8 输出，也不是采集丢行。

只给受控 PowerShell fixture 显式设置 UTF-8 Console.OutputEncoding，继续严格检查真实 Codex `›` 签名；没有将任意 `>` 文本放宽成阻塞表单。失败及诊断原日志留在证据目录；原 Verify 因后续 main 被取代而取消的结果不计为通过，旧 portable 结果亦不用于发布。最终准确提交重新执行完整门禁，未创建旧候选标签或 Release。

## 最终门禁与交付

最终 [Verify 47041273372](https://github.com/liuhui-code/agent-session-desk/actions/runs/47041273372)、[portable 47041280349](https://github.com/liuhui-code/agent-session-desk/actions/runs/47041280349)、[command-entry 47041274531](https://github.com/liuhui-code/agent-session-desk/actions/runs/47041274531) 均 success，head_sha 均为上述精确源。所有普通推送均无 force，完整保留用户指定源与 Windows Command／表单修复祖先；没有覆盖任何历史 tag／Release。

| 检查 | 实际结果 | 边界 |
| --- | --- | --- |
| Linux Verify | ordinary、race、vet、模块、catalog、500 行及 CI 工具全通过 | 不将本机交叉构建记为 Windows 执行 |
| Windows ordinary | 两次各 938 顶层／2158 含子项 pass；54 项 skip（42 顶层） | skip 原因保留，包括专用 native／bundle／桌面环境与 helper，不能称全部零跳过 |
| Windows 原生检查 | race／vet／模块／构建／config／metadata／killed-writer／exit 等全部 exit 0 | 两份 native-summary、source-before/after 指纹完全相同 |
| 独立 psmux 原生 | 各 10 顶层／16 含子项通过，零 fail／skip | 新增完整 live-grid 表单出现／清除；不是 Windows 真实 Codex |
| 命令专项 | 12 顶层／27 含子项通过，零 fail／skip | bare codex、cmd/bat、默认 shell、真实 argv、缺失 PATH、canary、逻辑快照；官方及已发布 bundle。该 workflow 的另一 probe job 按输入条件跳过，完整资源另由两套门禁执行 |
| 短资源 | 两次各七场景／22 阶段／280 快照，七次正常清理，无剩余 owned process | 120×32／2000 历史、100 行/秒×256 字节×25 秒、3 秒预热／12 秒采样及原输出门槛不变；保留完整观察缺口，非长期 RSS 或实体宿主延迟接受 |
| 原生便携打包 | 299 ZIP 文件／298 负载通过；版本、产品／launcher clean revision、合同一致 | 未在本机执行 Windows exe |
| 兼容 fixture | 真 Alpha 3 受控 Session/Run 停止后 v11→v12，15 张旧表保持、v11 备份保留、旧版反向拒绝、配置字节不变 | 不等于活 Run 跨目录或 Agent 对话历史恢复 |

原生资源实际程序 SHA256 与发布 exe 相同：`a7f5cdc31d79e520d4ff9f9d2447d5f56969e64580f289cd8f7f6a37be3d4941`。未在测量后重建附件。浅 checkout 的 Go 主模块伪版本与本地可见标签集合可能不同；实际 native version／probe／合同为 Alpha 6、7b5d4fd、dirty=false，不冒用本机交叉构建字节。

## 公开状态及下载核验

创建标签前核对远端 main 精确匹配、三个要求保留的源提交均为祖先、Alpha 6 未占用。普通推送新注释 tag，核对 tag object → commit，再创建唯一草稿 ID 467303546。草稿的公开 tag endpoint 暂返 404，改从授权列表及 ID 核对同一草稿，没有重复创建。六附件上传均 uploaded，API size／digest 与候选一致；按确切 asset ID 回下载全部匹配后公开同一 Release，latest=false、prerelease=true。

公开后以无认证 Python HTTP 独立核对 main、注释 tag、Release ID／draft=false／prerelease=true／公开时间，下载六附件全部核对大小及 SHA256，见 [public-verification.json](2026-12-03-alpha6-release-evidence/public-verification.json)。完整 ZIP **35,989,092 字节**，SHA256 `ba23495ecc97ea7710f6f2bbc40ad472e0b61a0c772c66d23f03f5542f274b0a`；[六附件清单](2026-12-03-alpha6-release-evidence/assets.md)及[实际发行说明](2026-12-03-alpha6-release-evidence/release-notes.md)可复核。

大 artifact 的最初 gh 下载长时无可见进度，取消（130）后对同一 archive 有界续传；完整 52,338,373 字节与 GitHub artifact SHA256 `04ad5d6e249f70e06d1d937648458155e1fe7e0616ea8269793042ad7bae9eb0` 一致。公开下载重复跳转慢时保留已取部分，只解析一次公开跳转再 Range 续传；不带认证，不将认证头转给存储域。所有最终全文件摘要均通过，没有换包、盲目重跑产品测试或降低门禁。

## 升级与未验边界

原生 Alpha 4／5／6 更新合同逐项相同：metadata v12、UI v7、其他 v1，三份 runtime 摘要不变，见 compatibility-and-native-byte-check.json。Alpha 5 **受管理 Windows amd64 便携安装**可管理 U 明确选择 `v0.1.0-alpha.6`，下载／审阅／确认后正常关闭 UI 再切换；须原 scope/runtime、干净候选及数据库／实例正常释放。Alpha 4 使用显式 CLI；Alpha 3 metadata v11 不允许仅程序跨格式更新。独立 exe、自定义 scope 不保证 U 切换；完整 ZIP 新目录不自动搬 data、活 Run 或 Agent 历史。未替用户更新或重启安装。

本机真实 Codex 0.173.0 隔离 PTY＋本地无凭据模型的工具授权／Plan 选择题帧，经过固定 parser、实际 Go decoder 与工作台／Companion 投影验证；Windows 原生 CI 使用受控 PowerShell 画面和 shim。两者都不是用户 Windows 实体验收。真实 npm 安装／Tab3、实体 WAIT?／回答后清除／切会话、任意自定义语言／格式、当前活动复制历史观察、隐藏／最小化、Ctrl+V／Enter／Markdown 鼠标、Agent 退出冻结、宿主最右侧滚动条、公网更新窗口交接／RSS／IME／长稳仍待验证。不以静默推断阻塞，不自动应答，不存表单正文；用户已确认 Ctrl+C 可用，不宣称本版现场修复 Ctrl+C。

证据含原始下载文件索引与摘要、选定日志 UTF-8／LF／去行尾空白的可读投影及其独立摘要、两套资源表与 skip 明细、原生 CLI 记录和验证脚本 .py.txt。完整原始 artifact 下载在 `/private/tmp/asd-alpha6-20261203/`；GitHub 留存期到 2026-12-17，非永久保留承诺。发布后只追加文档／证据到 main，产品与标签不再变化。未签名，不提升稳定版、完整 Windows／真实 Agent 或整体接受，339 项目录执行设计基线不变。

证据仓库回读补正：三份下载日志以 .txt 保留以免被 .log 忽略规则排除；ASSETS_SHA256SUMS 为 LF 可读副本，公开原文件的 CRLF 字节以 ASSETS_SHA256SUMS.raw.b64 无损保留，另附双摘要。EVIDENCE_SHA256SUMS 按实际 Git 内容复验，不把换行投影当原公开附件。
