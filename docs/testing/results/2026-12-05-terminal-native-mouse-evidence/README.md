# 原生鼠标完成边界证据

父提交`412123a`；当前源码、测试和协议边界随本地实现提交保存。[实际报告](../2026-12-05-terminal-native-mouse-delivery.md)区分受控native callback、原API惰性替身、完整Go检查和Windows交叉构建。没有新mouse wire能力或正常入口启用。

- `index.json`保存213份原始项的原字节／SHA256及存储摘要；`SHA256SUMS`含它们及index共214项。不含README／SHA清单自身。所有源片段压缩为`.gz`，不进入Go包扫描；不归档程序二进制。
- `queue-final2.log.gz`：精确原队列／remainder／owned Unix PTY，共93项；新mouse按原FIFO、双路预付、开始后关闭、另一pane普通pipe进展及原pipe首因分别验证。受控API callback不是Win32运行或全局console锁公平性。
- `api-final-deterministic.log.gz`：原platform helper，仅extern调用替换惰性API；10项包含4项mouse helper及既有key／finite job合同。严格移动采用确定节流状态，不依赖16ms竞速。真实Windows mode／PID／递送仍待验。
- `api-negative*`：测试副本仅把complete退回legacy BOOL，8 pass／2 fail；用于证明零／部分记录不能当完成，不进入任何最终native服务，不能当现场Windows复现。`unit-red.log.gz`是新增API未存在的编译RED，不是用户故障。
- `psmux-wrong-target.log.gz`为初次选错未安装GNU目标的离线失败；随后MSVC使用既有工具链／固定锁通过。`psmux-windows.json`及`windows-products.json`均executed=false，只有交叉产物大小／摘要。
- `sandbox-run1-*`与`new-backend-targeted-sandbox.log.gz`保留回环监听被沙箱拒绝的失败；该完整检查有意停止、terminal exit143、incomplete。`sandbox-stop.json`只含精确自有runner与子进程PID。环境修正后定向GREEN，源码未改、检查未跳过。
- `pre-handoff-fixture-*`保留首次完整普通通过／race单项失败以及准确旧测试源；新host夹具只改ready／release因果及错误观察，保留500ms与启动前开始的总5s。`cli-before-serial.log.gz`及直接helper记录不复现首次原因；`cli-causal-red.log.gz`／`cli-causal-green.log.gz`记录协议RED及5次race GREEN。首次具体原因没有被补成事实。
- `all.jsonl.gz`／`race.jsonl.gz`／`go-checks.json`为最终完整门禁，各2874 pass／2 Windows条件skip，vet／mod通过；原Go产品代码不改。`handoff-fixture-only-change.json`／两套freeze记录分清两轮Go源码。
- `rust-source-verification.json`与16套manifest限定89模块／累计patch及原有依赖；`native-builds.json`、`all-fixture-binaries.json`保存16个新native及25个最终变量指纹。旧codec／legacy／handshake控制按各自固定来源保留。
- `final-freeze.json`确认最终857份Go／模块输入及Rust／native／Windows指纹；857含历史参考，不是产品文件数或测试数。`task-image-audit.json`只覆盖本任务精确可执行路径，0匹配，不作全系统或全部shell残留保证。

只记录公开合成夹具、构建及结构元数据，无真实Agent正文、输入、剪贴板、用户配置或签名URL。`UPSTREAM-LICENSE.txt`为固定psmux MIT许可证，原helper主体沿该授权，独立模块为ASD自有实现；不复制iTerm2代码。完整手势／release、mode、button／modifier、copy/yank／host、UI、A2／C／D继续开放。
