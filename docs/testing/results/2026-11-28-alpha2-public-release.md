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
