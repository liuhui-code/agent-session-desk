# Native payload预算：结构证据

基线`4687f09`，macOS darwin/amd64，Go1.27.4／Rust1.95.0／cargo-xwin0.23.0。只用测试自有PTY／backend、受控sink／injector和公开合成数据；没有Windows连接、用户安装／会话、剪贴板、原始用户终端正文／输入或终端数据hash。源码和构建摘要不等于终端数据摘要。

- `native-budget-red`：实际旧queue在阻塞native写时继续接管第五份64KiB，44 pass／1 fail。
- `native-budget-green`仍失败（47 pass／1 fail）：fixture看到早期失败ticket后主动drop原writer，导致未开始的队列项按既有关闭合同丢弃；不是产品擅自吞掉已接管输入。`native-budget-drained-green`改为等待真实写入进展后48 pass；保留两次原始结果。
- `native-budget-paste-scope`50 pass：paste原String所有权、实际remainder fallback拒绝、旧新范围共享在途quota及另一writer前进。
- `native-prior-failure-red`50 pass／1 fail：旧PipeWrite被新scope的更晚admission错误抢先遮盖；`native-prior-failure-green`51 pass。RED时queue与fixture抽取源单独保留；最终core包含共享slot，旧RED queue并不调用它，不把修改后的working目录当RED源码。
- `native-final`52 pass与`memory-final`70 pass，集合有基础模块重叠；native含原固定portable-pty真实Unix shell的原PID／非export变量／正常结束。不是Windows API或Agent已接收证据。
- `layout-old/new`各只运行一项结构测量，复制的实际queue加临时cfg(test)打印，产品源未改。owner48→64、item40→40、shared close data1→40、usize8；不是Windows/RSS或性能验收。
- `go-all/go-race`各2,609 pass／2 Windows skip、23测试包pass，另4包无测试。明确设置实际writer/compact/producer及既有wire/json/view/handshake peer与legacy兼容env；未设置这些env的skip不能声称同覆盖。
- `native-build/windows-build`为完整psmux候选编译；Windows仅cross-build。`build-products`／`prior-build-products`记录复用target前保存的旧artifact与本轮新产物，未改用户runtime；GoWindows构建另列。
- `prepared-source-manifest`150固定源成员、Cargo.lock保持，已有Windows Crypto feature属于上轮；825个`source-frozen`输入在最终ordinary/race前后相同。`native-dependencies`记录harness所有registry元组属于固定lock。
- source limits／catalog／links为静态检查，不执行339条产品／Windows设计用例；最终归档大小和SHA256见`evidence-manifest.json`，不含该manifest和本README以避免自引用。

完整复现用[prepare](../../../../tools/experiments/psmux-transport-v2/prepare.py)从固定Alpha6 source ZIP建立新目录；再按[实验README](../../../../tools/experiments/psmux-transport-v2/README.md)运行check_memory与check_native_delivery，均要求新destination。共享pool测试按`--test-threads=1`；native工具实际创建一个自有Unix PTY，不操作用户会话。

日志gzip mtime=0，临时loopback端口规范脱敏，未删除失败。实际v2 dispatcher／whole-operation与release／origin隔离、旧mpsc及上游预算、完整Windows runtime／8h闲置仍不在本轮通过范围，见[报告](../2026-12-04-terminal-native-payload-budget.md)。
