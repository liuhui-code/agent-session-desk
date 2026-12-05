# 操作owner预算证据

对应[报告](../2026-12-05-terminal-operation-budget.md)及ADR-0097 §4.28。39份原始条目、40个索引文件、708,702B；gzip固定mtime，index.json双摘要，SHA256SUMS核验。无二进制／用户终端／剪贴板数据。

- 01／02：4项父版本RED及当前GREEN。
- 03：旧纯模型夹具未设budget／仍虚占位，另有原生夹具因隔离权限未开放启动失败；04含清理误碰纯布局占位的nil-channel panic。06修正仅清理实际接管owner后race20次通过；不放宽产品合同。
- 05：隔离权限下真实PTY与Connection／mouse／原Write退休race通过，包括view全额＋30在途input下真实release。
- 08／gate-pre-contention-*：原全量普通的SQLITE_BUSY失败保留，不算通过。
- 12／gate-store-source-audit：store源码未变、隔离同测试10次通过；Save／RecordOutput具体阶段未分，构建竞争待证，没有产品修复。
- 13／gate-normal-test／gate-race-test／gate-go-check-*：最终普通／race各2,999通过、2Windows skip；1,268顶层、23测试包／4无测试包，922输入一致，vet／module通过。
- 09／gate-windows-products：4个Go Windows交叉构建，未运行Windows；gate-native-source-reuse匹配102模块，复用f904942冻结native角色，无Rust重建。
- runtime_capacity_probe.go／gate-runtime-capacity：Go1.27.4 Darwin amd64容量校准，每种5×10,000对象；不是实际工作集或Windows验收。
- 14／15：source500与catalog generated最终检查。

本目录执行 `shasum -a 256 -c SHA256SUMS`。临时绝对路径只标识当时的自有环境，复跑使用新隔离目录。默认v2关闭，完整A2／B公平性／C／D及Windows仍待验，未推送／发布／部署。
