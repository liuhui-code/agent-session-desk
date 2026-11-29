# Alpha 3 Windows 预发布

2026-11-29，用户明确授权 push main 并重新发布。准备 v0.1.0-alpha.3，沿用 ADR-0072／0078；保留已公开 Alpha 2，不移动或覆盖旧标签／附件。

本轮包含 Anya 内置四帧、角色菜单、逐像素分配优化与原生托盘绘制／销毁修正。新完整 ZIP 的 Start.cmd 显式传入 --pet --pet-style anya；asd.cmd 继续转发用户参数，通用 CLI 缺省保持。已有程序更新不会替换 Start.cmd，不能声称更新旧 exe 会自动改变旧入口的角色。

Start.cmd 的一条行为先 RED（缺少 Anya 启动参数），再 GREEN；记录与实际完整包、最终干净构建、Windows 执行、CI 和公开附件核验将在本报告收尾。此前 Anya 的[原生／资源证据](2026-11-29-anya-pet.md)及[日常交付](2026-11-29-anya-daily.md)各自保持对应字节，不直接套用为新构建已通过。

继续实验性未签名预发布；真实 Agent、完整 Windows／输入矩阵、长期资源、STAB-011 的旧 CI 资源观察器、STAB-012 的 Windows 公网更新超时及 STAB-013 的独立 GUI-only Demo 退出观察仍开放。使用真实 asd.exe 工作台，原终端库／官方 Terminal 候选与数据格式保持；没有新增后台服务。

## 最终源码与公开资产

[v0.1.0-alpha.3](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.3)，release ID 462065555，于 **2026-11-29 04:21:34 UTC** 公开；prerelease=true、latest=false。main 与新 tag 当时均为 **3835d8427d876b80212a1c5ec4fc931888dba36b**。首次 HTTPS push 中断，先确认远端仍为 fd05a60、未收到新提交，再用 HTTP/1.1 非分块请求推送成功。未覆盖或移动 Alpha 2；后续报告提交不重建产品。

产品和固定 launcher 均从该干净提交以 Go 1.27.4、windows/amd64、CGO_ENABLED=0、trimpath、buildvcs=true 构建，modified=false。实际 Windows 执行产品生成 tag 对应的更新合同，程序大小／SHA 与内嵌版本吻合；数据格式、固定终端库和实际 Go 模块许可集合均通过打包校验。

| 资产 | 字节数／SHA256 |
| --- | --- |
| 完整 ZIP | 35,842,691；d783e051535eeb17c8bb1f8a97c8e51d519de553fece5c2739c94c111ee3d48d |
| asd-windows-amd64.exe | 26,605,056；4aecf297f8b93a607c6c098baf3df633a132a646ad43927bf50f1c0022d99522 |
| 固定 launcher（ZIP 内） | 68b0319485a2ae9b302dcbbdedd9974f0af0592d64002374fa2ae650a1d50e13 |
| asd-update.json | 0eaca18469c81939e2032123513e4edadd233e3125ddc0f09119424dbddfdb82 |
| manifest.json | 9810116981427081d7a29e037f0af35dd35994a9d5a8baaf439757f1ec1879b8 |
| psmux-source.zip | 536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767 |

299 个包文件，manifest 覆盖 298 份初始负载；不含 data 或私人设置。终端库、官方 Terminal 及修改后端源码沿用已公开 Alpha 2 的相同字节，不升级依赖。草稿六附件的 API state／size／digest 和认证回下载都一致；新草稿按 tag 的首次 API 读取返回 404，改为只读列表识别实际 ID 后复核，未重复创建。公开后六附件再次不带认证下载，均与本地资产逐字节一致，见[草稿核验](2026-11-29-alpha3-public-release-evidence/draft-verified.json)和[匿名核验](2026-11-29-alpha3-public-release-evidence/anonymous-verified.json)。

## 最终 Windows 和本地验证

实际 Windows 10 19045、PowerShell 5.1.19041.6456，独立私有测试目录使用与发布相同的修改 psmux／ConPTY 字节。最终产品、launcher 和测试二进制均由摘要核对；不是复用 a9c1e2a 的执行结果。

| Windows 定向检查 | 顶层／含子项通过 | fail／skip |
| --- | --- | --- |
| pet 模型、角色、采样、ABI／GDI、托盘提示 | 16／26 | 0／0 |
| CLI 参数／初始化隔离 | 3／6 | 0／0 |
| 原生眨眼、切换／隐藏恢复及窗口几何 | 2／2 | 0／0 |
| cat／anya 真实后端合成表单联动 | 2／2 | 0／0 |

合计 **23／36**，全部测试进程正常退出 0，测试后私有镜像为零。[原生结果](2026-11-29-alpha3-public-release-evidence/native-result.json)。表单是独立合成 CLI，不能称真实品牌 Agent；测试命令发送到所属测试 HWND，不升级为实体鼠标全矩阵接受。

完整 ZIP 在 Windows 新目录校验全部 298 份负载；实际 Start.cmd 两次打开准确的 Alpha 3 英文空工作区，核对原 endpoint、manager PID／FILETIME／镜像、真实 Anya 参数与同进程可见桌宠。每次在唯一所属窗口及空管理态／前台／无持键守卫下仅发送 q，退出均为 0，原宿主和桌宠同步结束；前后 live list 都为空，没有创建示例或写终端正文。[完整包结果](2026-11-29-alpha3-public-release-evidence/desktop-result.json)。本轮未重跑完整默认新建／输入切换矩阵，不提升历史矩阵的覆盖范围。

首个桌面驱动在任何启动前，因此前日常 PID 2740 已不存在而失败（launch_count=0）；保留[原失败](2026-11-29-alpha3-public-release-evidence/desktop-attempt1.json)，不推断结束原因。续跑先确认零启动、无私有宿主，将该旧实例状态记为 ended，才执行上述两次新包流程。未重放已接受动作或触及日常界面。本轮不替换日常安装。

两次空工作台的点样本 private／working set 分别约 65.96／33.48 MiB 与 65.06／32.93 MiB；不是桌宠独占、趋势或长期预算。三项私有控制任务按原动作归属与已结束状态删除，零私有镜像、零强杀、零剪贴板 API，见[清理回执](2026-11-29-alpha3-public-release-evidence/cleanup.ps1.stdout)。

本机普通 Go／race／vet／module verification 均通过，缓存项保持原日志，不称全部重新执行。Python 打包工具 5 项通过，Start.cmd 行为 RED→GREEN 记录保留；source limits／catalog --generated／diff 检查通过。catalog 仍为 339 项 designed/not_run 基线，结构工具没有执行产品测试。

## GitHub CI 与保留边界

本次 [Verify run 46223966735](https://github.com/liuhui-code/agent-session-desk/actions/runs/46223966735)：Linux job success；Windows 的普通／race／vet／模块／catalog／source-size 及原生合同阶段均 exit 0，官方固定 psmux 的原生门禁 **9 项通过**。这是 runner 上官方 backend 合同，不能代替上述 Windows 10 完整包／修改后端验证。

随后 Windows 资源阶段失败，实际报错 **Normal Tab workspace did not become ready in its driver ConPTY.**；与 STAB-011 既有现象一致，不能追认所有根因相同或记为已修复。整体 CI 为 failure，未放宽守卫、跳过资源门禁或称全绿。精确[CI 状态](2026-11-29-alpha3-public-release-evidence/ci-status.json)、[通过阶段摘要](2026-11-29-alpha3-public-release-evidence/ci-native-summary.json)、[资源失败摘要](2026-11-29-alpha3-public-release-evidence/ci-resource-summary.json)和失败日志分开归档。公开时 Windows CI 仍运行，结束后已据实补充发布说明；未更换附件或标签。

本轮没有重测 Windows 真实公网 CLI 下载，不从 Mac 匿名附件下载成功推断 STAB-012 已解决。整体资源、长稳、真实 Agent、独立 GUI-only Demo 以及完整签名／许可接受继续开放。

归档对 Windows CRLF 统一为 LF，关键失败的本机路径替换为占位符；[索引](2026-11-29-alpha3-public-release-evidence/archive-index.json)同时保存原始文件和归档摘要。私人数据库、配置正文和日常终端内容不入库。Git 产品提交 3835d84 与随后 README／报告收尾提交分别保留，不为纯文档再次构建或重跑全量测试。
