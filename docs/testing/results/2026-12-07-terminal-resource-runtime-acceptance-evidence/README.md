# ADR-0097 资源与固定 runtime 本地证据

对应[实际记录](../2026-12-07-terminal-resource-runtime-acceptance.md)。从 `faf98bb2` 开始，Windows 离线，不推送／发布。`index.json` 是文件摘要和大小，`SHA256SUMS` 可独立复核；`.gz` 为固定 mtime 的压缩原始日志／结构记录。

- `02/04/06`、`08`、`33/35`：描述符／线程栈／交付 Reply 最后 owner 的 RED／GREEN；并未发现或宣称原 sent 合同允许无限回复。
- `17/25/63`：早期负载未建立真实阻塞的失败，以及相同窗口加密样式后实际原 TCP Write 未返回的五轮结果；`27/28/63` 是零 view→五 view→密集 view→关闭的资源采样。
- `29`：固定 Bubble Tea Program 的普通／100ms sink，各五轮×1,000 输入；非 Windows 物理显示延迟。
- `59/65/66/67`：双 capture 比较时生产者尚未 freeze 的探针错误、结构定位、受控生产者修正及回归。旧原生／前端二进制不因此重写。
- `69`／`soak-samples`：最终无 spy runtime 的实际 30 分钟连续输出，31 次结构采样。原 shell 和 Go owner 释放验证在日志末尾。
- `74/77/79/80/81/83/84/85`：Darwin ps 续行解析与 FD 类型 parser 的失败／回归，五个自有 backend 的实际线程和 TCP FD。
- `53/54/56/57/58/72`：独立 runtime 摘要 profile、真实历史 Alpha 5 客户端四组合、准确 PE／DLL 字节的隔离更新／回退模型及跨 profile 拒绝。模型替身不冒充 Windows 执行。
- `normal-test`、`race-test`、`go-check-results` 和前后 fingerprint：完整 Go 检查及 993 个 Go/module、35 个冻结 native 角色输入不变。最终 `closure-` 是包含新增跨 Session 探针的完整执行，各3174 pass／1369顶层 pass，994 Go/module／36 native角色前后不变。
- `prepared/fixed/restored-source-manifest`：准备源码、无故障 hook 的固定候选、仅恢复原始测试＋显式 API 适配的输入分别冻结。`upstream-source-comparison` 核对固定官方 commit 与原发布 ZIP 的 108 文件关系；锁文件未升级。
- `rust-suite-results`／`final-rust-baseline-comparison`：只保存 Main 原始套件的测试名、数量、panic 源码位置与私有原日志摘要；原断言正文可能打印主机默认值，故不入库。最终 current 4,745 pass／92 fail／1 ignored；原发布源码 4,591 pass／91 fail／1 ignored。全部 91 原失败仍在；新增仅原 4MiB 调试计时，旧新配对样本均不稳定。不能标完整 Rust 通过。
- `97`／`paired-sync-gate-timings`：接口适配后定向回归和未降低的 500ms 门槛；不以重跑偶然成功覆盖失败。
- `99/102/103`（结构文件 `windows-rust-test-builds`）／`100/101`：Windows 内联 module 所需空目录的恢复器修正及最终测试目标交叉编译；Windows 程序未执行。
- `106-vt` 68 pass；`106-pty` 缺正常 Cargo authors 环境失败，`112-pty` 按固定 manifest 传递 Cargo 环境后原三项通过；不改原测试断言。

所有 PTY 内容均为公开合成夹具，不采集用户会话、输入或表单；原始测试的认证值只经私有管道传递，不写证据。未将原生 Windows、实体 Windows Terminal、8h 闲置、完整包事务及完整 ADR 签收记为通过。

`113/114/116` 是五 Session 慢 native 原调用的普通／race 五轮与无压力负控；`115` 及 `closure-*` 是最终完整 Go 检查。`117/118/119` 是源码上限／catalog／工具回归。`120/121/122` 和 `reproduced-*` 验证当前准备器从固定归档得到逐文件相同的被测源。`124-vt-*` 是全部12个 VT unit/integration target 共198项通过，非 Windows 执行。

`clean-go-builds.json`／`clean-*.build-info` 是本地提交 bf48d5c95fd595155908515aa1218bcfdb2897a7 的四目标干净交叉构建，`clean-windows-backend-test.json` 是测试目标编译；全部 Windows execution=false。`final-owned-image-audit.json` 只读核对31个去重临时映像路径，0匹配，无追加终止。
