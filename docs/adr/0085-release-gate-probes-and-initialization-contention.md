# ADR-0085：发布门禁的真实宿主与数据库初始化竞争分界

2026-12-02，已接受。延续 ADR-0009／0072；对应 STAB-011／015。接受范围为本分界与已执行的 runner 门禁，不提升用户实体 Windows／真实 Agent 或长期资源接受。

## 已证实与决定

原发布失败原样保留。独立 SQLite 持锁连接的 BEGIN IMMEDIATE 使真正 store.Open 在约一秒返回带原始类型的 SQLITE_BUSY，没有可用 Store。这复现的是原测试“并发打开都须成功”的错误前提；不证明旧 CI 的锁持有者或调度细节。生产 busy_timeout=1000 ms、事务、错误返回及迁移策略不变。

将四连接并发提交测试的 Open 前置，仍要求四份 Save 全部提交、身份／数量／完整性不丢失；另保留真实并发 Open 和确定性持锁测试，严格区分 typed SQLITE_BUSY、其他错误、失败迁移无改动、解锁后的显式 Open／Save 与备份保留。没有吞掉生产错误、自动重放任务或延长锁预算。v0、v11、v12 分别验证，不将初始 schema 竞争混作已接受提交丢失。原恢复／killed-writer 原生门禁保持。

2026-12-04 ADR-0097全量race检查在既有 `TestOutputWritersShareTheDatabaseLockAndRetainScopedOrder` 的并发Open/init约1.18秒返回SQLITE_BUSY；同样将该探针的四个Open前置，仍并发执行四scope的Save与全部24次RecordOutput，并保留顺序／唯一序号／最终9个文件断言。生产一秒预算和真正并发Open／持锁失败测试不改；原锁持有者未采样，不将构建负载猜成唯一原因。证据沿[传输实施记录](../testing/results/2026-12-03-terminal-transport-implementation.md)。

资源门禁不再假设默认产品会在任意 detached ConPTY 中绕过 Windows Terminal／HWND 交接。先在隔离 runner 使用实际、固定摘要的官方 Terminal 1.25.3131.0，运行 pinned psmux 的 attached client 和原 asd.exe，保留活祖先链、一次性窗口 token 与真实应用标题应答。只改变测量启动探针，不放松产品 CaptureWindow／PID／FILETIME／nonce 守卫，不用替身 TUI 或改名 helper 冒充正式程序。

探针先观察实际 pane_title，再启用 psmux 的 set-titles 转发，让原窗口通过真实 OSC 标题路径应答；不预先伪造产品标题。成功还需当前英文工作区、管理退出，以及后续正式七场景资源、原 120×32／负载／采样／清理标准。测量宿主开销单列，不宣称真实 Agent 或用户 Windows Terminal 实体键鼠验收。

## 依据和验证

SQLite 官方 [结果码](https://www.sqlite.org/rescode.html)、[事务](https://www.sqlite.org/lang_transaction.html)、[busy timeout](https://www.sqlite.org/capi3ref.html#sqlite3_busy_timeout)区分 BEGIN 的有界拒绝和提交／回滚；Context7 本轮核对。Win32 官方 [窗口 PID](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-getwindowthreadprocessid)和[可见性](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-iswindowvisible)仅描述窗口身份，不等于焦点或物理桌面输入。固定 psmux 与 Terminal 来源、实际运行、失败和原始证据追加至[修复记录](../testing/results/2026-12-02-alpha4-gate-repair.md)。当前仅接受诊断分界，不预先宣称宿主探针或资源门禁通过。

正式实现细化：资源宿主被单列为 measurement_terminal／driver 观察开销；准备窗口观察器在启动产品前完成，不能占用产品三秒 title 应答预算。只有旧 helper 的固定归档（SHA256 `39507f07e3b5da8dec542384bbcd75a5ac546c9a6d05b090de8776b71c021b30`，与 f88ed46 字节相同）和真实当前空帧的对照才作为识别失配回归；最终可用性另外要求实际 fixture ACK、原 manager exit 0、nonce 清除和 HWND 关闭。

排空细化：direct 对照的 stdout／stderr 同步管道采用每流一个 LongRunning reader，最多十进程二十 reader，避免占用控制续接所需的共享 .NET pool；没有输出缓存或额外夹具进程。受控 pool／阻塞 Stream 对照要求旧排空无法推进控制任务、新排空可推进且全部 reader join；实际七场景仍须原 >=2000 行与完整采样覆盖。其开销计入 sampler，不转嫁或遗漏为产品成本。

发布验证器也必须显式关闭 Python SQLite 只读连接，不能以事务上下文退出代替 close 或靠 GC 清理 Windows fixture。真实 Alpha 3 创建并停止一份独立 shell Session/Run 后，备份 v11、迁移 v12 并逐表比对旧记录；不测试或承诺活 Run 跨安装迁移。旧验证器在原生 runner 确实报 WinError 32，显式 close 的 RED→GREEN 与最终清理成功均保留。

最终 827b42a 的 Verify 46859295445 和 portable 46859301461 全部通过；实际资源门禁程序与发布 exe SHA256 相同，v11→v12 保留原 Session/Run 和全部 15 张旧表记录。版本、公开下载摘要及现场待验项见[发布核验](../testing/results/2026-12-02-alpha4-public-release.md)。
