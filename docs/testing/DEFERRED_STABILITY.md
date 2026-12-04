# 稳定性遗留与验证安排

记录日期：2026-11-26。

2026-11-27：用户明确恢复遗留稳定性、真实 UI 操作／模拟及功能端到端真机测试，按[本轮执行矩阵](STABILITY_CAMPAIGN.md)推进。下文暂停要求是历史安排，本轮不再适用；各项只有实际复验后才更新关闭状态。

用户决定：先登记遗留问题，稳定性专项后续再进行。本轮不启动专项测试、不处理已有未提交后端候选修复。恢复执行时先确认场景与目标构建，保留既有失败和局部证据。

| 编号 | 遗留事项 | 已知事实与边界 | 后续完成标准 |
| --- | --- | --- | --- |
| STAB-001 | Windows 切换会话时界面退出回宿主终端 | 用户报告无报错，暂无复现环境；本轮普通 shell 有界切换未复现。本轮已对握手失败 typed-nil 作 test-only RED→GREEN 并纳入候选，普通／race 和 Windows 后端通过；40 次实际切换未复现旧退出，不能认定它就是旧实机退出根因 | 留存实际退出／异常依据；在确定的原目标与连接失败路径复现，再核验修复，失败只影响目标视图，管理器保持可用 |
| STAB-002 | 焦点、快捷键与输入归属完整矩阵 | ADR-0044 已修复 F2 保存成功／取消后恢复原焦点与侧栏；17 项 Windows 局部检查及普通 shell 取消／Alt A/B/A 实机通过。其他断连、输入在途、快速切换、失效 Run 与模式变化仍待专项覆盖 | 快捷键按约定保持／恢复模式；草稿与已接受输入不丢失、不重放、不串入其他 Run；错误路径不可假装连接可用 |
| STAB-003 | 真实 agent 及完整输入交互 | 已有 shell／fixture 与有限 Microsoft 拼音证据，尚无实际目标 agent 完整接受；其他 IME、修饰键、粘贴、鼠标／滚动／复制及 resize 组合仍有缺口 | 在用户实际 CLI、版本与 Windows Terminal 组合完成日常输入／显示流程，分别记录支持范围与未通过项 |
| STAB-004 | 界面关闭／重开与进程生命周期 | 既有局部身份／重开证据保留；不是当前完整交付组合的全部异常恢复接受 | 正常退出 UI 后原 Run 继续；重开接回相同 Session/Run；目标退出、失联与 agent 状态分开说明，未提交输入不自动重放 |
| STAB-005 | 长稳、资源和故障专项 | 既有短资源报告含观察缺口；当前最终 UI 未完成半天日常／长时间高输出、多会话、磁盘／数据库故障等完整矩阵 | 以固定发布组合记录实际时长、负载、输入响应与资源；缺测不填零，不把短实验外推为长稳通过 |
| STAB-006 | 历史鼠标测试的状态文字断言失配 | 提醒定向扩展检查发现 3 个旧顶层测试失败；clean 6326029 同样失败。压力提示仍断言中文“释放位置”，两项外部模式／尺寸测试断言大写 Unknown，而产品提示已改成英文／小写 unknown。原日志见[提醒报告](results/2026-11-26-native-decision-attention.md)，不当作本轮新增输入回归 | 后续统一状态文字合同与测试断言，并继续验证原程序释放／未知状态行为；本轮不借此扩展鼠标稳定性专项 |
| STAB-007 | 历史列表鼠标用例失配 | Markdown 定向扩展检查新增发现两项旧顶层失败：上方指示仍断言中文、连接期间列表双击等待超时。无改动 main 0f7a0d1 同样复现；与 STAB-006 共五项既有失败，原始对照见[报告](results/2026-11-26-external-markdown.md)，没有归因为本轮新功能 | 后续在当前留白／英文布局下重新诊断列表命中与测试前置；保留连接期间焦点／输入归属约束，不借修文案掩盖行为问题 |
| STAB-008 | 新建期间 CLI list 读取失败 | 历史交付现场丢失 stderr；本轮隔离五次新建／三十次读取复现三次 invalid M0 backend metadata，定位为进程创建先于发现记录发布。ADR-0073 修复后原生发布边界与三十次并发复验通过，原身份及损坏守卫保留；见[阻塞项报告](results/2026-11-28-release-blockers.md) | 本轮已复现原因修复；干净候选包重新验证及替换草稿附件仍需单列，历史丢失 stderr 的现场不追认为同一唯一根因 |
| STAB-009 | 原生新标签关闭后的空 OpenConsole 残留 | 交付轮一次包内空宿主残留的精确 PID／创建时间／哈希已保存，原父进程及直接子进程均不存在。本轮四个普通 Terminal 对照、三个原产品正常退出均无最终残留；cmd exit 对照未完成另列，不能据此关闭。见[阻塞项报告](results/2026-11-28-release-blockers.md) | 继续原生手动与 UIA 生命周期复验，保留 Windows Terminal／系统／后台归属；不推断普遍泄漏或 Agent 状态，不增加常驻清理器 |
| STAB-010 | 冷 CLI list 可见但 stop 返回目标不在后端 | 片段首轮留存一次真实拒绝；清理器另有 backend 名称误判，不能混同原因。本轮三组双会话 57 次 CLI 与一次真实 UI 关闭后 stop 均成功、八个原 Run 正常回收，未复现旧拒绝；见[补验报告](results/2026-11-28-snippets-windows-validation.md) | 保留原调用参数、作用域、原始枚举与完整 Session／Run／pane 证据再复现，不将未复现记为修复，不放松目标守卫或重复不确定控制操作 |
| STAB-011 | 旧 CI 资源 UI 驱动与当前 Windows Terminal 启动／窗口所有权不兼容 | run 46156939857 原生契约零 skip 通过后，managed-0 在 UI 就绪前失败，原帧为空、零测量阶段；驱动还沿用旧标题／中文页脚 | 后续重新设计显式测量入口及真实原窗口验证；不放松产品 owner 守卫，不用模型或改名 helper 代替正式程序资源证据；不将本轮公开 Alpha 的局部功能验证提升为资源接受 |
| STAB-012 | 本机 Windows 公网更新产品流两分钟超时 | Alpha 2 公开后原产品真实 GitHub download 在产品流阶段返回 context deadline exceeded；pending=false、repair_required=false，旧入口及原 Run 保持，无输入；Mac 六附件匿名核验与 Windows 受控原生更新分别通过，见[发布报告](results/2026-11-28-alpha2-public-release.md) | 保留既有超时与目标摘要，另验本机网络／CDN／传输；不归因未证实的协议或代理，不用本地预下载文件冒充公网更新，不提升更新接受 |
| STAB-013 | 独立 GUI-only 桌宠诊断入口退出观察 | Anya 本轮 GUI-only asd-pet-demo.exe 曾在结束报告后仍未确认及时退出，旧控制器原生等待不处理消息也构成混淆；最终 asd.exe pet-demo 的四个交叉顺序场景退出 0，不能追认 GUI-only 通过，见[角色报告](results/2026-11-29-anya-pet.md) | 用同样可处理消息的观察器单独复验 GUI-only 入口，核对原句柄／窗口／退出码；不归因未证实的信号或外壳原因，不改默认工作台提醒状态 |
| STAB-014 | Agent 后选区、两类输入框与 Windows Terminal 宿主滚动条共同迟缓 | 12-01 两版隔离探针证实鼠标派发／整屏 View 可积压至约 9.3 秒，非 Windows；应用表单本地未复现秒级。12-02 固定微软源码续查输出锁／外层 I/O／宿主 UI 输入背压，存在条件链但现场共同根因未闭合，见[本地报告](results/2026-12-01-tui-input-latency.md)和[宿主续查](results/2026-12-02-tui-host-output-latency.md)。12-02 按 ADR-0084 完成本地应用分支修复与同条件 A/B，见[修复报告](results/2026-12-02-tui-latency-fix.md)；快移／复制最慢约 200／240 ms，普通／race 完整回归通过。慢 sink、现场共同根因及原生验收仍开放，没有实机连接 | 固定实际 exe／两层 ConPTY／宿主及同 Session/Run；同步采样 Go Reader／Update／View／stdout 和 WT UI／输出／锁／呈现，分别验证选区、宿主 scrollbar、两类输入框；按原报告尺寸／负载／分位／最大值复测最小修复，验证无串 Run／重复／丢释放，实机证据不能由本地吞吐或微基准替代 |
| STAB-015 | Windows 并发打开 metadata 的测试失败 | Alpha 4 候选 run 46840352325、f87ab13 的四连接测试在 store.Open 得 SQLITE_BUSY；同提交独立 Verify 原生阶段通过，资源阶段仍因 STAB-011 失败。当前 busy_timeout=1000 ms，initialize 取写锁，但尚无锁持有者／持续时间现场证据，见[发布门禁记录](results/2026-12-02-alpha4-public-release.md) | 用确定性持锁／并发启动 fixture 分离 Open、Save、有界拒绝和成功提交保留；拒绝其他错误及半份记录，不靠延长生产锁预算、吞掉错误或反复重跑过门禁；修正经证明的问题后重新验证最终候选 |
| STAB-016 | Alpha 6 相关原地更新 HTTP 502 缺少请求阶段证据 | 源版本未核实，先对照固定 Alpha 5→6；download.go 三个 GET 共用 `release download HTTP 502`，无状态重试。隔离四阶段复现确认安装／前版／数据不变；本机公网 Go／curl 仅复现 exe 200 后两分钟超时，未复现 502，见[定位报告](results/2026-12-03-update-502.md) | 核实现场版本与脱敏阶段／最终主机／状态；区分 GitHub/CDN／代理响应及正文超时，补阶段诊断与有界安全 GET 重试后再验真实网络；不据本地未复现归因代理或重发资产，不与 STAB-012 混同 |
| STAB-017 | 更新结束后 Installation not ready deadline 覆盖真正错误 | 固定 Alpha 5／6 的 D 共用两分钟 context；耗尽后结束 Inspect 立即 deadline，UI 覆盖原错，本地隔离可复现；U／R 五秒查询超时本身不导致此情况，内核锁争用立即 ErrBusy。按 ADR-0094 补记实现独立前／后检查预算与分别显示，见[专项报告](results/2026-12-03-updater-inspection-context.md) | 保留现场实际源版本、动作与下载阶段待核实；Windows 实机确认慢流／取消／锁争用及正常安装，不把 deadline 归为 HTTP 502 或文件损坏；不操作用户安装，不自动 repair |
| STAB-018 | 不进入 Agent 的默认终端闲置后报 frame exceeds stream limit | 用户补充且此前缓解只延后；固定 Alpha 4／5／6 为 ErrTooLong 分支。POSIX 同源后端＋真实 shell 180 秒闲置未复现；独立 191×69 明确复制模式稳定生成约 2.24 MB 的冗余 content 帧，Go 2 MiB 拒绝但原 shell／后端仍活，见[诊断](results/2026-12-03-idle-terminal-stream.md) | 纯 Windows PowerShell 闲置现场根因未闭合，需同连接帧模式／边界／生产长度与读入量；已证实复制条件建议协商紧凑帧而非加大上限／重连。没有改产品或部署，与 STAB-017 更新检查 deadline 分开 |
| STAB-019 | 删除后旧 Tab／提醒或迟到结果仍引用 Session | 真实 UI/Manager/隔离 SQLite 复现刷新移除列表却保留 Alt 候选，以及 pending 发布／恢复候选／迟到创建等缺口；[ADR-0096](../adr/0096-deletion-revokes-workbench-references.md)已本地修复 | 17 项新增顶层回归及完整 Go 检查通过；Windows Terminal／原生 psmux 目标进程线程退出与故障组合待验，未操作用户安装或发布。ASD 只读历史与外部 Agent 历史保留 |
| STAB-020 | 复制副作用混入可替换画面／紧凑全量仍重复工作 | [固定复制转发审查](results/2026-12-03-copy-frame-forwarding-review.md)：实际函数证实clipboard及producer拒绝记录可被slot替换，私有TCP证实一次yank的response/push重复；冻结copy约2MB/s、500×200小更新约5.6MB/s | 先补事件归属／去重／独立有界可靠通道、可见dirty和回复预算；delta＋checkpoint仅后续试验。pane共享copy是现有合同，未承诺每View独立。审查不改产品，Windows纯闲置STAB-018、实体剪贴板和资源门禁独立开放 |

2026-12-03 STAB-012/016 源码修复补记：用户重试失败后按 ADR-0094 实现三阶段脱敏、有界 GET 退避、总限／无进度分离及 UI/CLI 期限对齐；旧默认 Transport 的持续慢流在两分钟失败，新代码完整 26.9 MB 虚拟 6m50.5s 暂存，真实回环 TLS 与完整本地门禁通过。最终源的本机公开下载在自有 Alpha 5 副本完整校验，非用户 Windows、非 502 现场复现或公网速度 A/B。见[修复报告](results/2026-12-03-updater-resilient-downloads.md)。上表的旧症状保留，两个现场项继续开放；公开 Alpha 6 未换包，未操作用户安装或发布。

2026-11-27 全量冻结 main 基线发现 54 个 UI 顶层失败，超出原登记五项；多数为后续英文／留白／导航变更后的旧断言与前置失配，另发现窄设置密度选项裁切，逐项修复与复验记录在本轮报告。原先五项并非完整失败清单。

这些事项暂缓不等于已解决，不提升 M0–M4、Feature Ledger 或 339 项 catalog 的接受状态。已有局部修复与通过证据不撤销。后续功能开发保留必要的局部验证，不自动启动上述专项。

2026-12-02 Alpha 4 跟进：STAB-011 的 CI 测量入口按 ADR-0085 恢复真实 Terminal／原窗口守卫与当前 UI 识别，最终同提交七场景门禁通过；STAB-015 的并发 Open／迁移拒绝与并发提交测试已分开，原 typed 错误、一秒预算及恢复保护保留。两项当前发布阻断已解除，[逐轮证据](results/2026-12-02-alpha4-gate-repair.md)不撤销此前失败。未关闭 STAB-005 的长期资源、STAB-003 的真实 Agent 或 STAB-014 的现场共同迟缓，也未宣称所有 SQLITE_BUSY 都是异常或已消除。

用户随后同意 FR-06/07/09 的显式跨会话协作并要求成熟方案，已按 [ADR-0046](../adr/0046-backend-only-message-delivery.md)推进读取来源片段、持久建单、后端 CLI 明确投递和写入结果。仅执行该切片所需局部功能／迁移检查，不恢复上述稳定性专项，也不认定 M3 完成；自动排队、共享 Host 与人工介入提醒继续按各自合同推进。

2026-11-26 用户随后要求在没有真实 agent 时模拟并完善接口稳定性，本次明确恢复消息接口的有界并发／故障／进程中断验证，见[合同](MESSAGING_CONTRACT.md)。STAB-001～005 的 UI、真实 agent、完整生命周期、长稳及资源范围继续暂缓；消息局部结果不能关闭这些遗留事项。

## 2026-11-27 专项进展

实际结果与逐轮失败见[本轮报告](results/2026-11-27-stability.md)，源码／产物／驱动与原始观察分开归档。STAB-006/007 的历史文案和前置失配已在冻结基线复现、修正并通过全量及原生 UI 回归；不由此关闭更大的输入矩阵。

STAB-001～005 保持部分验证状态：40 次 A/B 快捷键切换、分组、F2、五字段创建、授权提醒／点猫／外部记事本、正常关闭重开、目标正常与异常退出、受控 UI 崩溃、排序／搜索／只读历史及离线恢复已取得本轮证据。短资源轮完成 7 场景／22 阶段／264 快照；8 小时、其他硬件／IME、真实品牌 Agent 和完整故障矩阵不能由这些结果外推。

输入组合 R5 追加五路真实并发复用、VT／Win32 鼠标、Ctrl+C、四尺寸、实际系统复制与 BMP 多行粘贴，原剪贴板全部格式和值恢复；ReadFile 补充字符直连同样替换，单列观察边界。正式 10 会话 8 小时任务运行中，需 harvest 最终结果及独立清理，STAB-005 未关闭。

2026-11-27 收尾：正式 10 会话 8 小时运行完成（28,801.75 秒／1919 快照／150 次有限负载），原 UI／Run／进程身份保持并全部正常回收，任务经外部精确清理后 absent=true。读取无缺口样本为 988/1919，缺测不补零；STAB-005 的完整资源预算／持续高输出／更广故障仍开放，不改为整体关闭。见本轮报告最终节。

2026-12-03 STAB-018 研究补记：[iTerm2／原生 tmux 对照](results/2026-12-03-iterm-stream-and-tmux-comparison.md)固定来源、区分本地 PTY／增量控制输出和独立历史恢复，官方相似冻结／暂停案例不等于 ASD 同因。紧凑视图协商仍是提议，现有 psmux raw control 的环覆盖／有损转换／pause 判定也须验证后才能作为替换；本轮无产品修改或 Windows 实机，纯闲置现场不关闭，updater STAB-017 保持分开。

2026-12-03 STAB-018 实施补记：[ADR-0095](../adr/0095-negotiated-compact-terminal-views.md)及[紧凑视图验证](results/2026-12-03-negotiated-compact-views.md)闭合已证实的大复制帧冗余路径：同条件实际 2,238,384→24,197 字节；保留真实超限拒绝／LF／身份校验。仅有界结构诊断，不采正文。Windows 从未进 Agent 的纯闲置现场仍未复现，不能将 copy 修复写作现场根因已解决；STAB-017 updater 工作保持独立。新 runtime 原生、整包、Windows Terminal 和资源门禁待验，未部署／推送／发布。

2026-12-03 STAB-014/018/020 设计补记：[ADR-0097](../adr/0097-bounded-terminal-transport-and-independent-health.md)已确定分阶段完整方案及预算、期限、恢复、兼容与Windows验收，尚未实施；[设计核查](results/2026-12-03-terminal-transport-design.md)仅检查文档／状态合同。三项仍开放，不用接受设计代替修复或现场证据；updater与删除修复保持。

2026-12-04 实施补记：ADR-0097 A1 冻结copy消除重复行构建／推送已有本地实际PTY对照；健康投影将metadata无基线／过期改SYNC，真实流失败仍LINK。见[阶段证据](results/2026-12-03-terminal-transport-implementation.md)。writer预算、v2可靠通道／credit／行delta、Windows长时闲置仍未完成；三项不关闭，不把显示分类改正写成现场freeze已修。

2026-12-04 生成链补记：[native checkpoint producer](results/2026-12-04-terminal-native-checkpoint-producer.md)在隔离真实PTY验证有界捕获／编码／分片／Go typed语义与500×200，补native cursor=255合同。只有fixture one-shot桥，未开放真实v2端点／事件／credit，不能作为STAB-018纯闲置或STAB-020全量／副作用问题已关闭的证据；Windows及完整性能资源门禁保持。

2026-12-04 输入证据补记：[原生完成凭据](results/2026-12-04-terminal-native-input-receipts.md)补入队与native结果区分、按需生命周期及首因锁存，真实Unix PTY／受控故障与原资源门禁分别验证。没有证明该原生写队列解释Windows纯闲置／Agent退出现场；同步Win32API、完整端点／credit／payload预算和Windows长时门禁仍开放，不关闭STAB-018／020。

2026-12-04 A2局部补记：兼容writer的准入／回复count及capacity预算、非阻塞FIFO／有限批次和native拒绝传播已有[本地证据](results/2026-12-04-terminal-writer-budgets.md)。不是完整发送池、v2事件可靠性或Windows现场timeout修复；STAB-014/018/020保持开放。

2026-12-04 A2后续：[共享保留／layout缓冲](results/2026-12-04-terminal-shared-memory.md)已纳入共同capacity池并提前拒绝大legacy编码，原compact／shell可继续；实际关闭视图归还已租赁对象。typed snapshot／metadata等尚未全部计费，v2未接端点，STAB-014/018/020仍开放。

2026-12-04 A2 typed补记：[fast-layout RowSnap／CopyCell](results/2026-12-04-terminal-snapshot-budget.md)已有共同池／单owner分配前保护与真实backend拒绝／原PID新输入回归；全A2仍含overlay／metadata／队列缺口，v2和Windows原生门禁未过，STAB-014/018/020不关闭。

2026-12-04 A2 metadata补记：[组合／metadata编码](results/2026-12-04-terminal-metadata-buffers.md)有共同池／释放和原生NC首帧证据，仍未覆盖源格式展开／cache／overlay和所有队列。v1 error／clipboard slot缺口、完整v2及Windows纯闲置保持开放，不用局部内存合同关闭STAB-014/018/020。

2026-12-04 A2 push拒绝补记：[首因锁存／单次发送后关闭](results/2026-12-04-terminal-failure-slots.md)已用实际槽函数及raw peer RED/GREEN覆盖producer错误被好帧替换、连续拒绝不关闭的路径。500×200 legacy独有拒绝后compact与原shell保持；clipboard／reply其他终止类型、全来源仲裁、完整v2和Windows纯闲置仍未完成，STAB-014/018/020保持开放。

2026-12-04 A2 reply补记：[PERSISTENT共享终止](results/2026-12-04-terminal-outcome-arbitration.md)补齐首回复frame-limit写出后不EOF的实际RED；reply／push及writer拒绝统一锁存，Weak原View丢失保持关闭，原shell新输入保持。不是v2事件／credit，clipboard与全预算／Windows纯闲置仍开放；不关闭STAB-014/018/020。

2026-12-04 B前置补记：[JSON预检](results/2026-12-04-terminal-json-preflight.md)已有Go/Rust结构限额／固定span／白名单及失败封闭候选，尚未用于旧v1或实际端点。密集模型的保守报价边界、typed容量、完整schema／v2／Windows仍未验收；STAB-014/018/020保持开放，不把zero-allocation探针当现场卡顿修复。

2026-12-04 B视图补记：[Go typed view](results/2026-12-04-terminal-typed-views.md)已对完整schema做预先验证及新旧owner具体容量收费，密集模型／合成Rust分片与失败封闭有本地回归。产品连接／UI引用、Rust生产编码、control/input/event schema／credit及delta应用仍未完成，Windows纯闲置与实体反馈未复验，STAB-014/018/020保持开放。

2026-12-04 B协商补记：[capability／bind](results/2026-12-04-terminal-capability-binding.md)已有严格声明／子集、小控制schema和首屏基线核心，native旧协议回退及largest有效尺寸已验证；baseline不是InputReady，默认入口未启用v2。真实认证runtime bind、事件／回执／credit、完整预算及Windows闲置仍开放，不关闭STAB-014/018/020。
