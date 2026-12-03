# updater：安装检查 deadline 与下载错误覆盖

2026-12-03。基于本地 `b4b2403`（实现 `5ae9e3b`、原诊断 `436ea22` 均保留）。用户补充现场 `installation not ready context deadline exceeded`，本轮将它作为 **STAB-017** 单独分析；没有将它归为 HTTP 502。只操作源码和自有测试目录，不对用户安装执行 status／repair／apply、替换或重启；没有连接 Windows、推送或发布。决定见 [ADR-0094 补记](../../adr/0094-bounded-update-retries-and-progress-deadlines.md)。

## 固定版本与已证实断点

Alpha 5 `a42d6ef47a1e03bbcbe5753c03bc4367193ac2e8` 与 Alpha 6 `7b5d4fd55e349b4e69e6e55f0ccd02e075bb6f43` 的六个关键源文件逐字节相同，指纹见 [legacy-sources.json](2026-12-03-updater-inspection-context-evidence/legacy-sources.json)。以下旧行号两版相同：

| 边界 | 固定源位置／确定行为 |
| --- | --- |
| U／R | [release.go:38](https://github.com/liuhui-code/agent-session-desk/blob/a42d6ef47a1e03bbcbe5753c03bc4367193ac2e8/internal/ui/release.go#L38) 打开后 check；R 同样进入 check。63 行生成两分钟操作 context，82–84 行查询另用五秒子 context；子查询 deadline **不取消父 context** |
| D 前检查 | [workbench_update.go:46](https://github.com/liuhui-code/agent-session-desk/blob/a42d6ef47a1e03bbcbe5753c03bc4367193ac2e8/internal/cli/workbench_update.go#L46) 先 Inspect(ctx)，失败直接返回；没有 pending 才 Engine.Download(ctx)。前检查和下载均用外层两分钟 |
| 操作后检查 | [release.go:94](https://github.com/liuhui-code/agent-session-desk/blob/a42d6ef47a1e03bbcbe5753c03bc4367193ac2e8/internal/ui/release.go#L94) 对 check／download／discard 都调用 Inspect(ctx)，**复用原操作 context**；结果写入 r.inspectErr |
| 错误覆盖 | [release.go:118](https://github.com/liuhui-code/agent-session-desk/blob/a42d6ef47a1e03bbcbe5753c03bc4367193ac2e8/internal/ui/release.go#L118) 先赋操作错误，121–123 行再以 Installation not ready 覆盖，并附 repair 建议；真正下载阶段／错误因此消失 |
| 过期 context | [files.go:23](https://github.com/liuhui-code/agent-session-desk/blob/a42d6ef47a1e03bbcbe5753c03bc4367193ac2e8/internal/updater/files.go#L23) 的 locked 入口先 ctx.Err；过期时**没有访问安装文件或尝试内核锁**就返回 deadline |
| 锁争用 | [files_windows.go:18](https://github.com/liuhui-code/agent-session-desk/blob/a42d6ef47a1e03bbcbe5753c03bc4367193ac2e8/internal/updater/files_windows.go#L18) 使用 LOCKFILE_FAIL_IMMEDIATELY；非 Windows 同样非阻塞。locked 将获取锁失败映射为 ErrBusy，不等待两分钟 |

因此，**该 UI 前缀对应结束后的 Inspect 槽位**，并不证明下载没开始、HTTP 502 或安装损坏。D 的下载／前检查累计耗尽旧两分钟后，健康安装也会立即在结束复查中 deadline；覆盖链路已复现。U／R 单独的五秒发布查询超时不会造成同样的父 context 过期。若检查本身消耗了剩余预算，或工作台父 context 已结束，也可能命中结束检查错误；仅凭用户原文无法反推这之前是哪一步。用户实际源版本、动作与耗时仍未核实。

## 复现与最小修复

在两份固定 tag 的隔离源码副本插入同一个 characterization 测试，调用真实 updateOperation／releaseEvent：Download 等待原 context 到期，Inspect 检查收到的 context，虚拟两分钟后两份均显示：

```
Installation not ready: context deadline exceeded · use update status / repair
```

原 `controlled transfer expired` 消失。另一测试证明 U／R 五秒子查询超时时结束检查仍有活父 context。各版两个测试通过是在**确认旧缺陷**，不等于产品已修复；源和回执均归档。

此前 5ae9e3b 已将结束 Inspect 改为独立五秒、保留首错。本轮进一步实现：

- [workbench_update.go:66](../../../internal/cli/workbench_update.go#L66)：前检查最多五秒，属于 D 总限；失败用 PreDownloadInspectionError 标识，**不开始下载**。成功后向 Download 传原十分钟 context，不误传已取消的检查 context。
- [release.go:101](../../../internal/ui/release.go#L101)：结束 Inspect 独立使用工作台父 context 的五秒预算，工作台结束仍取消。D 总限十分钟包含前检查和传输，结束复查另有最多五秒；U／R 查询五秒加检查五秒。C 保留原取消／迟到候选守卫，不恢复下载、不自动安装。
- [update_outcome.go:10](../../../internal/ui/update_outcome.go#L10)：查询／下载与检查／复查分别显示。例：`Download failed: …` 下一行 `Installation recheck: available; no staged candidate`。超时／取消／busy 明确为 state unknown，不要求 repair；前检查失败写明 download not started。失败检查清空 Review／PlanID 并拒绝审阅安装。
- [review.go:40](../../../internal/updater/review.go#L40)、[inspection_reader.go:9](../../../internal/updater/inspection_reader.go#L9)：文件读取／哈希支持协作取消，候选 probe 保留 deadline／cancel 身份，最终返回前再次检查 context；取消后不返回计划授权。原大小、身份、摘要、兼容性及应用事务守卫保持。
- [portable_update_probe.go:25](../../../internal/cli/portable_update_probe.go#L25)：子进程超时不再折成无差别 probe failed；仍有五秒 context 和一秒 WaitDelay，不记录 stderr 或原始命令内容。

没有新增网络重试类型、协议、后台服务、安装重放或自动 repair。上一轮阶段／主机／状态脱敏、有界 GET 退避、总限与无进度保护保持。

## 可执行证据

[证据目录](2026-12-03-updater-inspection-context-evidence/)保存原始定向回执、固定源探针与 SHA256 清单；完整 ordinary／race 原 JSON 位于 `/private/tmp/asd-inspect-fix-20261203/`，仓库保存生命周期投影与原文件摘要，投影不冒充完整字节。

| 场景 | RED／GREEN 或确定性结果 |
| --- | --- |
| 两步结果与超时状态 | outcomes-red 两项失败：只有笼统 operation failed／错误 repair 提示；outcomes-green 及完整回归通过，下载失败与健康复查、成功查询与未知检查分别可见 |
| 下载前预算 | preflight-red 沿旧调用耗尽一分钟；green 恰五秒返回 typed deadline，下载零次。busy／已有候选／取消也不下载；正常前检查后仍用活十分钟下载 context |
| Review 授权与原因 | review-context-red 原 Probe 超时被折为 candidate probe unavailable；取消后仍返回有效 PlanID。green 保留上下文身份，取消后空计划 |
| 持续慢流＋超时复查 | 真实 Engine.Download、真实磁盘及每秒一字节合成正文，虚拟十分钟到总限；真实 Review(过期下载 ctx) deadline，真实 Review(独立 ctx) 正常。旧程序／previous／alpha.json／runtime／数据逐字节不变，无 pending／intent／暂存残留 |
| 内核锁争用 | 测试 worker 持有实际 OS 安装锁，Review 立即 ErrBusy（虚拟耗时零）；释放后健康 Review 成功，无数据变动。Windows LockFileEx 路径本轮只有源码／构建证据 |
| 文件取消 | Read 完成时取消，返回取消身份；下一次 Read 不访问底层。没有通过遗弃 goroutine 假装能中断任意内核 I/O |
| U→R→D | 实际 Model 工作区 harness 验证 query／inspect／query／inspect／download／inspect 顺序，120×32 渲染含两步结果，无自动安装。该测试的 UI Actions 是替身；隐藏 CLI 前检查及 Engine 真实路径另测，不能合称完整 Windows E2E |

完整普通和 race 各 **940 顶层／2194 含子测试 pass，2 顶层 skip，无 fail**。两项跳过仍为非 Windows 的 TestWindowsLaunchEnvironmentAndScriptBoundary／TestWindowsCommandPATHEXTOrderAndMissingPATH；22 个有测试包通过，4 个无测试包跳过。vet、go mod verify、500 行检查、catalog check --generated 通过。TC-REL-005 仅扩充设计步骤，339 项 designed／not_run 与既有 needs_decision 不提升。实现源指纹见 implementation-source.json。

## 剩余范围与安全处理

这次定位证明旧源码有共享过期 context 与覆盖原错，**没有复现用户网络／文件系统，也不能断言现场之前确实为 program 下载超时**。HTTP 502 仍按 STAB-016 看阶段／主机／状态，不能从此错误推导。安装锁是非阻塞；路径打开、属性查询及文件 Read 仍可能受设备／杀毒／网络盘拖延。context 检查不能抢占一个已经阻塞的内核调用，候选进程退出清理也可能超过截止；不宣称严格五秒墙钟完成所有文件系统操作。

用户已发布 Alpha 5／6 不会因本地改动自动改变。没有安装损坏证据时，不建议因这句 deadline 执行 repair；本轮也没有对用户安装运行任何操作。后续最小现场信息为源版本／commit、触发 U／R／D、从触发到报错的耗时；新构建可进一步提供脱敏的两步诊断，不需签名 URL、代理配置或文件内容。Windows 实机的真实 slow／stall／C 取消、LockFileEx／杀毒延迟、正常候选审阅及窗口交接仍待验证。

## 最终提交与 Windows 构建

实现固定本地提交 **`704d77c36d6d114eda3542e212729b1d97414233`**；保留 b4b2403／5ae9e3b／436ea22 祖先。本节仅追加文档／构建回执，implementation-source.json 的源／测试指纹复核无变化，原证据在 Git 中的 SHA256 与清单一致。

从该干净提交完成 Windows amd64、CGO=0 程序及 updater／UI／CLI 三个测试 exe 交叉编译；go version -m 确认为精确 revision、vcs.modified=false，见 [windows-build.json](2026-12-03-updater-inspection-context-evidence/windows-build.json) 和 build-info。产物只留自有 `/private/tmp/asd-inspect-fix-20261203/windows/`，没有执行／上传／部署。交叉编译不计为原生执行或现场通过。本轮不推送、不发布、不替用户升级。
