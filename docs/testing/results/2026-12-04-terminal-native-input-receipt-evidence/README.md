# 原生输入完成凭据证据

对应[报告](../2026-12-04-terminal-native-input-receipts.md)及[ADR-0097](../../../adr/0097-bounded-terminal-transport-and-independent-health.md)。无用户会话、正文／数据hash、剪贴板、密钥、registry或二进制；gzip固定mtime=0，loopback端口脱敏。公开fixture字符串用于测试断言，不是用户现场数据。

最终证据使用`accepted`前缀：

- `checks.json`／`go-accepted-*-summary.json`：完整Go普通／race各2608通过、2个Windows测试跳过，另4包无测试、23测试包通过；Windows原生未执行。
- `accepted-source-manifest.json`／`accepted-source-verification.json`：143个prepared源文件均匹配，固定archive／累计patch／模块摘要和未改Cargo.lock。
- `accepted-source-fingerprints.json`：814个Go／Rust／构建输入，最终检查前后逐项相同；不含终端数据hash。
- `accepted-native-tests.txt.gz`：34项，真实原队列／paste remainder与受控sink、原PID／非export变量连续及正常退出的一个Unix PTY。`native-harness-*`记录实际抽取源／fixture及Cargo.lock；26个registry依赖逐项匹配固定backend锁。
- `accepted-memory-tests.txt.gz`：62项，含5项ledger及既有budget／schema等，和native组有重叠，不能相加作独立覆盖。
- `accepted-native-build.txt.gz`／`accepted-windows-build.txt.gz`／`accepted-build-products.json`：最终产物、大小／SHA256；native与MSVC交叉构建，不是新runtime或Windows通过。
- `go-final-vet/mod-verify/windows-build`：最终Go工具及cross-build；这些名称中的final没有改变Go产品源，不与下述失败测试混淆。

失败与复验：

- `ledger-red/first-green`、`ledger-abandon-*`、`native-scope-*`、`native-close-*`、`native-flush-*`、`ledger-first-cause-*`保留逐行为RED/GREEN。
- **`go-final-all/race`是eager tracker阶段失败**：各2607通过／1失败／2跳过，原View关闭门禁发现128B残留。门禁源码未改；`view-release-green`和最终`go-accepted-*`为按需attach／detach后的通过，不用重复跑掩盖失败。
- `lazy-native-tests`捕获无active tracker时将旧guard错误归类为Unavailable；随后精确拒绝WrongWriter，最终accepted scope重连／真实故障保持测试通过。
- `final-native-pty-tests`编译明确No space。`pty-retry-after-cache-cleanup`曾在看到marker后停止读出，随后正常退出断言失败、panic清理阻塞；按确切镜像及原始父子关系清理owned harness/child。`failed-pty-cleanup-audit.json`证明两PID已消失、166B遗留fixture及目录移除；不谎称此轮正常退出。
- `pty-drain-green`持续读出且失败清理有界后通过，后续accepted层也通过；未修改产品PTY或归因为Windows故障。
- `final-cause-windows-build`仅给出泛化编译失败；同期空间不足不是独立根因证明。`windows-retry-after-cache-cleanup`是同一较早源复验，**最终**仅用`accepted-windows-build`；非活动owned编译cache被清理，源码／exe／旧Windows摘要保留。
- `go-bootstrap-failure.json`记录发生于Go执行前的空间／env文件失败，产品执行0条，不当产品回归失败或通过。

不包含实际v2端点、binding epochs、直接Win32完成、线上输入／可靠事件、credit、全队列预算、delta、Windows原生／实体／长时／完整包验收。Scope内32凭据不替代payload及跨scope／binding准入预算。`SHA256.json`覆盖其余文件，可逐项核对。
