# Alpha 9 发布记录

**已公开 [v0.1.0-alpha.9](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.9)**，Release ID 484197184，draft=false、prerelease=true，公开时间 2026-12-16 03:09:38 UTC。产品与注释标签固定 bb3fa6c1f292227c016dc7b238ac74285186cf93；匿名附件复核结果见后文。

2026-12-16，发布准备与实际过程如下。用户确认 Windows 实机不可用，明确授权提交、普通推送 main、执行既有 CI、发布下一可用版本并验证标签／附件。原生 Windows Terminal + 改绑不在已完成交付内。

## 已完成范围与发布输入

本地 main 原有提交无需重复合并：0d156705 的确认 Enter 重复事件隔离；680b5b1f 的 PowerShell 补全失败时完整恢复原模块／读行器；aa0ee27d 的阿尼亚 RUN 伏案写作业动画；89f0a4ec 撤除误加侧栏 + 并补回归／固定宿主审计。P 预置入口保持。历史 d 删除、HTTP question 监听与缓存能力沿用 Alpha 8，不重复声称为本版新增。

远端 main 核对为 0f25c15670c2436936bb8e4107c450824e7f3394，是本地 89f0a4ec 的祖先；远端领先 0、本地领先 6。核对时最新公开版本 Alpha 8，Alpha 9 tag／Release 均未占用。选择 v0.1.0-alpha.9，先版本测试失败再更新常量，版本 RED／GREEN 及七项发布工具测试见证据目录。

沿用公开离线输入 commit 9eacb1a95d208ec0f7d984c4c74dc542686947b5，ZIP SHA256 2f64f3e5d921fc68fa995ddcdc9091338ba3ea2015adc782df9e6462c109afee；runtime、许可证与源码来源不变，无私人配置或会话数据。正式 Verify、windows-portable 和命令入口专项沿原流程运行，contents:read、固定源码／runtime 检查与资源门槛不放宽。

## 证据边界

本地撤除／输入／P 模型回归、完整 Go／race／vet／模块及 Windows 交叉编译见[入口报告](2026-12-16-native-host-plus.md)。这些不替代本版同源 CI，更不替代用户 Windows 实机。

Windows 用户机现不可用。本版的原生 + 改绑仍未交付，现有原生按钮继续打开普通 Terminal；仅撤除了误加的侧栏 +。新建仍走 n／N，P 保持原预置行为。真实 CLI HTTP 联调、用户 Windows Terminal／IME／实体键鼠、完整资源与长稳接受仍待验。

本报告将随实际 CI、受测候选、唯一注释标签、草稿／公开回下载结果更新；当前不预填成功、版本产物或附件摘要。

## 分工

尝试将随包说明／发布说明和只读附件合同复核分别委派给 CodexSaver；等待数分钟未返回结果后终止本轮等待，由 Codex接管。没有返回可审核的 worker 补丁、模型元数据或测试结果，没有应用 worker 改动。实际文档、版本检查、同源门禁调度和发布核验由 Codex 完成；不把未返回的任务算成已交付实现。

## main 推送与准确门禁

版本／随包说明提交 bb3fa6c1f292227c016dc7b238ac74285186cf93 已正常快进推送 main，远端回读同值。首次普通 push 的 sideband 应答中断；随后只读确认远端仍为旧 0f25c156，没有把模糊应答当作成功。仅本次连接使用 HTTP/1.1 与 10 MiB postBuffer 再次普通 push 成功，未强推、未修改全局配置。不能据此断言网络故障的具体根因。

[Verify 49701383820](https://github.com/liuhui-code/agent-session-desk/actions/runs/49701383820)、[portable 49701453651](https://github.com/liuhui-code/agent-session-desk/actions/runs/49701453651)、[命令专项 49701468360](https://github.com/liuhui-code/agent-session-desk/actions/runs/49701468360) 均核对 head 为 bb3fa6c1。命令入口 job 已 success，其互斥资源 probe 按条件 skipped，不计作通过；其余门禁仍在运行时不预填成功。

固定公共输入已匿名完整读取 7,193,335 字节，摘要匹配原 SHA；公开输入和正式 workflow 文件保持不变。

## portable 首轮失败与限定复验

portable run 49701453651 的首轮普通 unit 和固定 v2 shell／selection 通过，完整 race 中 TestManagementDDeletesSessionAndRevokesAllAltTargets/retained=false/noncurrent-unseen 在 session_d_deletion_test.go:109 的原三秒等待失败；sessions=3、listBusy=true、attentionBusy=true，画面仍显示正在验证／停止／提交删除，没有明确业务错误或 DATA RACE，race.stderr 为空。失败时资源和附件构建均 skipped，未发布该轮任何候选。原始 race、summary 及失败步骤日志保留；首轮 summary 的原始 CRLF 字节另存 raw.json.gz，普通 .json 供阅读并允许 Git 规范行尾。

独立 Verify 同一 bb3fa6c1 的 Windows 原生门禁（含完整普通／race）已通过并进入资源测量。这个对照支持在不改源码、断言、超时、CI 命令或门槛的前提下，仅对失败 portable job 复验一次；不将 runner 调度／IO 负载推测写成已证实根因，也不声称已永久修复这次等待超时。失败轮次不因后续成功而追认为通过。

本地另以原命令约束对完整 d 删除／Alt 撤权矩阵执行 race -count=15，通过（26.304 秒）。这是 macOS 模型重复证据，不充作 Windows 的 failed job 复验。连接器已接受对 portable 失败 job 的原源复验请求，未重新调度已成功的 Linux／命令专项。

## 独立 Verify 已通过

Verify 49701383820 的 Linux 和 Windows jobs 均 success。Windows Server 2025（10.0.26100、win25-vs2026／20261207.335.1）19 项记录命令全部 exit 0；unit 1,404 顶层／3,209 含子项 pass，79／112 skip；race exit 0；官方 psmux 原生 10 顶层通过。1,405 个 Go／模块源指纹前后一致，包含历史参考文件，不能当作 1,405 个模块。

该轮短资源 7 场景、22 阶段、280 快照、7 正常清理，原 registry 所有归属进程集合为空。系统测量宿主、官方 psmux 与实际产品分别记录；受测产品 SHA256 e77925bb9e0a3133c4e8e084a51c30ace7fa2c9c08a4f81f9e0691f781eda052，须继续与最终候选核对。

population_complete=false。仅列 managed_total/private_bytes 的完整观察缺口：managed-0/idle 0/12、managed-5/all-output 3/12、managed-10/selected-output 3/12。原 analysis、samples、events 和 summary 保存；不填零，不将观测和当完整生命周期成本，其他 group／指标以原数据为准。该结果不等于新十后台连接、桌宠或 HTTP 监听的完整资源预算接受。

已核验下载的 Verify artifact 16957085251，1,198,200 字节，SHA256 e4d812247c7b1bb75e66b712488f130667c01cf533f9ddc33970280ce1e46ced；选定原始证据已归档。GitHub 原始附件仍受 14 日留存策略限制。

## 最终同源门禁成功

三套正式工作流均已核对 source 为 bb3fa6c1f292227c016dc7b238ac74285186cf93、status completed、conclusion success。Verify／命令专项为 attempt 1；portable 为保留原失败后的 attempt 2，原代码、测试阈值、命令与权限保持。命令专项 12 顶层／27 含子项通过，互斥 probe job 按条件 skipped。

成功 portable 的 Windows 基础同样为 unit 1,404 顶层／3,209 含子项通过、79／112 skip，race exit 0；19 项记录命令均 exit 0，原生 psmux 10 顶层／16 含子项 pass、fail／skip 0。固定 v2 bundle 5 顶层通过，selection 1 顶层通过，均无 fail／skip；这些是 CI 受控 shell／输入路径，不能算用户实机或真实 CLI 联调。

portable 短资源同为 7 场景／22 阶段／280 快照／7 正常清理，和独立 Verify 是同一场景重复实测，不相加为独立覆盖。其 managed_total/private_bytes 完整观察缺口为 managed-5/all-output 9/12、managed-10/idle 0/12、managed-10/selected-output 0/12、managed-10/all-output 2/12，population_complete=false。原始缺失保留，其他 group／指标以原 analysis 为准。

两套资源中的实际产品 SHA256 都为 e77925bb9e0a3133c4e8e084a51c30ace7fa2c9c08a4f81f9e0691f781eda052。成功 portable 也有 1,405 项源指纹前后相同。真实 Alpha 3 停止 fixture 的 v11→v12、原 v11 备份、15 旧表及配置字节保留均通过，588 负载验证通过；没有启动工作台或承诺活 Run 跨安装迁移。

最终成功 evidence artifact 为 16957171450、1,229,826 字节、SHA256 3e540acedd773ba5682c8bb5660bb4f6af2d9e4a29ee11cd93e760551624cb7e。它和首轮失败 artifact 16956395624 同名但不同 ID／摘要，分别归档，未混用。六附件 candidate artifact 16956941919 为 58,396,498 字节、SHA256 942243e107240c6d8ad8c090764948efdf2ae5b4242265297214d8a560532dc7，实际下载核验仍需完成后才进入标签／发布阶段。

## 候选、标签与同一草稿

candidate artifact 14 分段（最多 16 并发）中的若干响应未满足范围／长度条件被拒绝重取，全部分段和完整 58,396,498 字节 SHA256 精确匹配后才提取。六附件集合、SHA256SUMS 五条、更新合同、ZIP 588 负载／589 文件逐项摘要、两个 clean 同源 build-info、alpha.json、runtime 三文件与原宿主配置均通过。独立 exe 与 ZIP 内 asd.exe 均为 30,272,000 字节、SHA256 e77925bb9e0a3133c4e8e084a51c30ace7fa2c9c08a4f81f9e0691f781eda052，和两套资源实测产品相同。完整 ZIP 为 39,612,172 字节、SHA256 80b03bdfd8ea7685d1f2c1998315b8aceab6582238754a4f2db22292b1597126。

兼容合同与 Alpha 8 全等，metadata 12／UI 7／其余格式与固定 runtime 保持；它不等于任何旧版本都能只换 exe 升级。随包 README 已为 Alpha 9，并显式说明 Windows 用户实机未验证、原生 + 未实现／未交付、P 保持及 HTTP 默认关闭／需配置／真实 CLI 未联调。

创建并普通推送唯一注释标签 v0.1.0-alpha.9，tag 对象 95b3b772f189764a4b162c74328e98c4796d8c0f。Git 远端 peeled ref 与独立 GitHub API 均指向准确 bb3fa6c1，未移动已有 tag。

创建唯一草稿 Release 484197184。按 tag 的 published-release REST 路径对草稿返回 404，未据此重复创建；Release 列表与按 ID 读取确认 tag_name／target／draft／prerelease，HTML 临时 untagged URL 不代表 Git 标签变化。六附件均 uploaded，服务端 size／digest 与候选一致，正文与经审核 notes 文件逐字一致。

常规 authenticated 回下载大文件较慢；已验证附件 ID 的 Range 支持后，通过 gh 自身认证并行回下载大文件，原常规下载已完成的四个小文件也经完整 SHA 核对。草稿六附件重新执行全套静态包检查，和受测候选全等。没有提取或打印 raw 认证凭据；验证完成后仅按本任务目标文件、精确 gh argv 与 UID 停止那份冗余慢下载，不涉及产品或用户进程。该人为停止不算 CI／产品失败。

## 公开与匿名验证

公开同一 Release ID，保持 prerelease=true、latest=false，不替换受测附件。authenticated API 与无 Authorization／cookie 的匿名 API 均确认 draft=false、原正文、tag_name、target 和六附件元数据相同，canonical URL 为本报告首行链接。随后对六附件执行匿名实际回下载，完成结果继续核对，不以元数据可见代替下载通过。


匿名实际回下载已全部完成：六个公开附件的大小／SHA256 与候选、草稿全等；公开 ZIP 588 负载逐项验证、更新合同与 runtime 复核通过。匿名 Git ref／tag API 也确认唯一注释 tag 对象与准确产品提交。见 public-verification.json、public-download.json 和 public-inspection.json。所有下载只使用该公开 Release 的稳定 URL，匿名流程未提供 Authorization／cookie；临时 artifact 下载地址不入库。

## 收尾

README、Feature Ledger、相关 ADR、正文与实际证据同步为 Alpha 9；文档收尾另作本地提交并正常 push，产品／tag／已公开六附件固定不动。未修改用户 Windows demo、安装目录、配置、会话或剪贴板。正式 workflow 与 CI 权限没有变更，没有 force push、旧 Release 编辑或附件替换。

本版仍为未签名实验预发布。Windows 用户实机验证不可用、原生 + 改绑未交付；真实 CLI HTTP、实体键鼠／IME、完整资源预算、长稳和完整接受仍开放。首轮 CI 等待失败、复验及所有观察缺口保留，不以最终成功宣称已永久消除时序问题。
