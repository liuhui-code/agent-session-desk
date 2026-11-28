# Alpha 2 正式公开预发布

2026-11-28，用户明确授权 push 和发布可用版本。沿用 [ADR-0072](../../adr/0072-reproducible-windows-portable-delivery.md)，发布 v0.1.0-alpha.2 的 Windows amd64 便携预发布。此报告初始为准备记录；最终源提交、干净字节、CI、实际包验证与公开资产结果收尾追加。

本轮包含修正的 live 发现发布边界、F7 有界指令片段、Alt+1～9 编号直达和有界屏幕／回滚范围读取。没有增加任务队列消费者或后台提醒 Host。现有 Alpha 1 保留，Alpha 2 草稿旧附件仅在新包验证后替换；不移动已公开 tag。

沿用固定 psmux 开发候选／ConPTY／官方 Terminal；程序与 launcher 从同一干净提交构建，附实际模块许可证、原 NOTICE 和修改后端源码。保留 STAB-009／010 的未复现状态，真实 Agent、完整 Windows／IME／实体输入和长稳／总体资源／许可接受仍开放，不称为稳定版。

## CI 输入接线修正

上轮 main d18af65 的实际 run 46129384765 在 Native suite 门禁报 passed=7／skipped=1；匹配范围中的普通 Shell 测试要求 ASD_SHELL_TEST_BINARY，windows.ps1 未赋值。先保留真实 RED，再在同一已使用 pwsh 的原生阶段明确传入 Get-Command pwsh.Source，并纳入原进程环境保存／恢复；不改测试选择、不放宽零 skip 门禁或产品行为。新源码、准确 CI 与实际执行结果在后续记录。首个 5cdea1e 构建的 Windows 定向检查已通过，但不会套用为修正提交的新字节通过。

## 第二轮 CI 诊断

f3ae8a4 的 run 46156939857：Linux race 在同 ID 16 写者场景得到 wins=14／单份结果，旧断言要求 16 次全成功。旧日志没有保存两个拒绝原因，本机原用例 race 重复 20 轮通过，不能唯一追认 CI 根因。另用真实 SQLite 连接持有 BEGIN IMMEDIATE，确定复现已存在结果的相同 ID 回写在一秒后返回 typed SQLITE_BUSY；旧“每次立即成功”断言稳定 RED。ADR-0009 原先已规定 busy_timeout=1000ms，不是任意负载 SLA。

修正只在测试中允许 typed SQLITE_BUSY（主结果码 5），其他相同 ID 错误仍失败；所有 16 个连接在竞争结束后必须返回同 ID、正文和原时间，仍只保存一份。新增锁未释放时明确拒绝／解锁后返回原结果的确定性回归，复验原竞争路径；不延长 busy_timeout、不改事务／幂等／业务实现或自动重试外部任务。

同一 f3ae8a4 Windows 原生零 skip 门禁已通过，整体 job 随后在旧资源驱动的 managed-0 就绪阶段失败。原帧为空、阶段和正常清理计数尚未建立；当前产品默认通过 Windows Terminal 并绑定可验证窗口，而旧 psmux 测量入口没有经过该手交接，且识别器仍要求已移除的标题／中文页脚。纯英文识别诊断 RED／GREEN 只证明观察器差异，不能修复窗口所有权前置。相关临时修改未进入产品／资源脚本，不降低窗口守卫、不跳过门禁或以 helper 冒充正式程序。资源接受保留开放，当前 CI 整体 failure 原样记录。

2026-11-28 发布中的用户 UI 反馈：按 ADR-0077 移除 full／compact／minimal／curated 底栏的 Expand／Collapse；分组本来操作不变。相关 Footer 与分组输入隔离快速检查通过，发布字节将以包含该改动的干净源码重新构建，不复用先前 31e9667 字节。

## 最终公开资产与源码

公开地址：[v0.1.0-alpha.2](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.2)，release ID 461325010，2026-11-28 15:47:18 UTC 公开，prerelease=true；未设置为稳定 latest，Alpha 1 保留。最终 tag 为 **b7a97d70b35764dc66e6f44d188e186b74b32c02**，与 main 推送一致。公开之后不移动 tag、不为补报告重建产品。

产品与 launcher 均为 Go 1.27.4、windows/amd64、CGO_ENABLED=0、trimpath、buildvcs=true，从同一干净提交构建，modified=false。a840ff8 的双终端实际桌面与最终 b7a97d7 之间只改变自动生成的 COVERAGE.md；产品、launcher 和测试源码完全相同，但二进制因 VCS 信息不同，不能互称同一字节。最终字节另做原生更新及真实空首开。

| 资产 | 字节／SHA256 |
| --- | --- |
| Windows x64 ZIP | 34,652,757；db26ab3a6f86d4c7bf93fc6f64abf04a63d70ebcf174b1d7cd930c75fc135057 |
| asd-windows-amd64.exe | 25,351,168；70a2488fc4af32752f237a3061804795390787a8739adbd63ec100ec611957eb |
| 固定 launcher（ZIP 内） | c11f3e739628aca82c01018f36d4b01d6134deddfcb9ed2c76c78d9c80f8eaee |
| asd-update.json | 503de8e32f3d6e5950a83a0f304a11c5803ee9d3c1af5f45de6692bd933abae0 |
| manifest.json | 24aede06d21f386d471c04f4482d930d8736180843244c081d0f61c97ba44332 |
| psmux-source.zip | 536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767 |

打包工具产出 299 个文件，manifest 核对 298 项负载；不含 data、私人配置或会话记录。官方 Terminal 1.25.3131.0 ZIP 和固定 psmux／ConPTY 输入沿用 ADR-0072，运行库摘要未变，不是升级后端。旧草稿附件先保留历史下载，再只替换未公开 Alpha 2。公开前六附件的 API size／digest、上传状态与认证回下载字节一致；公开后六附件均以不带认证的 HTTPS 再下载，大小、SHA256 与本地原资产完全一致。完整签名／发行许可／新 VM 接受仍开放。

## 最终原生与实际桌面

实际系统为 Windows 10 19045，控制器 PowerShell 5.1.19041.6456。最终 b7a97d7 产品、固定 launcher 及隔离旧 f89444c 都由摘要核对；测试可执行文件来自 a840ff8，测试源码在两提交间完全相同。

| 最终 Windows 定向测试 | 顶层／含子项通过 | 失败／skip |
| --- | --- | --- |
| updater 全包 | 19／26 | 0／0 |
| CLI 便携／更新／范围读取 | 6／6 | 0／0 |
| UI 编号／片段／Footer | 34／155 | 0／0 |
| 真实 psmux 有界范围 | 1／1 | 0／0 |

CLI 实际使用文件、SQLite、固定启动入口、原生后端及一个被刻意终止的更新子进程，验证备份、切换、保留当前数据回退和 repair；受控 HTTP 不算真实公网更新。backend 测试核对两个原 Run、160 个种子输入、历史／当前屏幕／跨边界范围、无新输出重复读取、离线记录与正常 stop。最终 native 目录审计零私有镜像。

实际 Terminal 桌面分两组，不能合并冒称同一字节：

- **a840ff8 双终端流程**：独立 ZIP 校验后空首开，底栏没有 Expand／Collapse；n 只新建普通系统 PowerShell，无终端正文输入。之后两个独立夹具 A/B，Alt+2／Alt+1 保留各自草稿，缺失 Alt+9 不循环；每份草稿显式 Enter 一次。F7 读项目片段、预览、粘贴，未提交前输入仍只有一次；显式 Enter 后 A 两次／B 一次。两个相同范围读取正文一致、来源仍为 A、不注入输入。
- **a840ff8 关闭／重开续跑**：原脚本错误地假设重开自动打开所有视图；实际只打开 A，Alt+2 正确提示 No open tab at this position。只读 UIA 与原 PID／FILETIME 证明两 Run 仍在；第一次续跑的 UIA FindText 不受宿主支持，未接受键鼠动作。第二次从已核对状态用 F6／下移／Enter 明确打开 B，再 Alt+1／2 均通过；A 两次／B 一次保持。原生＋得到普通英文 Terminal 新标签，仅关闭该新标签，原标签不变；最后正常退出并 stop 原两夹具。原始失败文件保留，不重放终端正文。
- **最终 b7a97d7 完整 ZIP**：重新在 Windows 核对 298 项负载，实际 Start.cmd 打开英文空工作区，版本准确且不带 dirty，底栏无组折叠提示；正常 q 退出、没有示例 Session、零私有镜像。不是只检查独立 exe。

桌面动作始终核对唯一原窗口、manager endpoint、PID／FILETIME／镜像及无用户持键，语义 SetFocus 仅恢复拥有的 Terminal 焦点；未伪造焦点键或绕过前台守卫。没有剪贴板 API、输入重放或强制结束桌面产品。旧 f3ae8a4 空测试窗在确认 []、原身份和空页后正常 q 退出 0，未操作日常安装。

点内存观察：a840 UI 两夹具 ready private 61,145,088／working set 26,959,872 字节，编号与片段后 63,111,168／29,499,392；最终 b7 空工作区为 60,416,000／25,571,328。不是全进程树、趋势、峰值或资源预算接受，不从两个点推断稳定性。

## CI 与真实公网更新边界

最终代码提交 a840ff8 的 run [46160240420](https://github.com/liuhui-code/agent-session-desk/actions/runs/46160240420) 中，Linux 与 Windows 的 ordinary tests、race、vet 和 module verification 已通过，随后都因 COVERAGE.md 未收录 ADR-0077 而失败；最终 b7a97d7 只由 JSON 工具重新生成该文档，check --generated 通过。workflow 的 push paths 不包含 docs，所以 b7 没有自动新 CI，不编造最终全绿。f3ae8a4 的九项原生门禁通过及后续资源失败仍保留，STAB-011 未关闭。

公开后，在独立的旧 f89444c 安装夹具中，通过原产品 update download --tag v0.1.0-alpha.2 访问真实 GitHub。已取得合同并开始产品流，产品在既有两分钟上限返回 **context deadline exceeded**；不放宽超时、不替换来源或改用预下载文件冒充公网通过。未进入 apply／rollback，不能声称本机 Windows 公网更新可用。Mac 六个公开附件匿名下载通过，与 Windows 更新失败分别记录。发布说明已补充该限制；完整 ZIP 是本轮已实测入口。

失败后的清理重新核对旧入口摘要／版本及原 Session／Run／PID／FILETIME，确认没有新入口或正文输入，再正常 stop 原夹具；原失败和清理回执分开留存。用户日常安装、原会话及配置均未替换。

原始测试内容限独立合成夹具；归档替换用户 home，保留原文件 SHA256 与归档摘要。详见 [evidence](2026-11-28-alpha2-public-release-evidence/)、[归档索引](2026-11-28-alpha2-public-release-evidence/archive-index.json)、[公开附件核验](2026-11-28-alpha2-public-release-evidence/anonymous-verified.json)及[最终原生结果](2026-11-28-alpha2-public-release-evidence/final-native.json)。报告之后的 main 文档提交不属于该 tag 的产品字节。

## 最终清理与文档收尾

[公网失败清理](2026-11-28-alpha2-public-release-evidence/public-update-cleanup.json)确认 pending=false、repair_required=false、入口仍为 old.exe／f89444c，原 Run 和进程未变，夹具输入为 0，正常 stop 原进程；只有更新 lock 文件保留。该下载观察记为 STAB-012，不推断代理／CDN／协议根因。

首个任务清理在 desktop2-worker／desktop3-worker 名称匹配处拒绝，已删除的第一个任务没有恢复；先只读观察实际动作，再修正这两个既有任务的文件名匹配。保留原 task 名称、动作路径、非运行状态与所属测试根守卫。最终八个任务均不存在，五个本轮 Alpha 候选目录无剩余镜像；见[最终审计](2026-11-28-alpha2-public-release-evidence/final-audit.json)。没有强制结束桌面产品、剪贴板访问或日常安装替换。

README、更新说明与 Feature Ledger 已同步公开状态；文档派生检查、物理行数与 diff 检查通过。未为纯文档收尾再跑全量产品测试，也未重建／移动已公开 tag。
