# 捕获型 run-shell：原始证据

主报告见[实际记录](../2026-12-12-terminal-run-shell.md)，机制见[ADR-0097 §6.33](../../../adr/0097-bounded-terminal-transport-and-independent-health.md)。只含隔离公开 fixture、结构计数、固定源 manifests 和本地驱动；没有用户终端正文、密钥或运行数据。

`index.json`逐项记录gzip及解压字节数／SHA256。解压后可核对原命令、阶段、失败与结果；文件集应与索引完全相同。gzip日志不能凭后缀当成功，以原exit及断言为准。

- `02/12/15/20/26`：实际RED；`14`为loopback被沙箱拒绝，不计产品RED。
- `17/31`：中间GREEN与相邻夹具失败；`21`编译期间include短暂改动后恢复，不计最终证据。
- `32/34`：初轮完整Rust102失败，以及相对95原失败的逐名差集。`35`恢复测试树应用独立适配；`36/37`为最终定向／完整复验。
- `28`是固定无fault runtime源；`29/30/38`为最终native及Windows交叉构建／摘要。它与最终恢复测试树的注册／cfg(test)输入区分；依赖和生产行为未变。
- `40`：Go普通／race／vet／modules及catalog、源码行数、prepare测试。`41/42/43`：实际7项PTY三轮和2项race三轮，含文件屏障、副作用拒绝、原Scope／shell、raw字节与长任务。
- `44/45/46`：显式验收profile、新旧client/runtime组合和普通默认拒绝新候选的边界。
- 后续buildinfo／材料摘要只证明本地构建和文件一致；不证明Windows运行、安装或发布。

复跑时给 `phase.py` 全新阶段名，明确其固定ZIP／upstream archive／Cargo target路径。`run_tests.py`从Cargo JSON抽取实际executable，运行时隔离HOME/XDG/registry并拒绝零测试；完整Rust继承失败按原名比较，不删除或标绿。`native_checks.py`只连接自己的私有PTY／loopback；环境未提供时Go opt-in会skip，不能将之计为通过。原runtime的Windows basename必须保持`psmux.exe`，不要覆盖用户安装。
