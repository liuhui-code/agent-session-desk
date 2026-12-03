# PERSISTENT终止协调证据

只使用owned POSIX shell／私有注册表／合成样式URI及stdio内存合同，没有连接Windows、调用外部编辑器／host剪贴板或操作用户会话。未保存终端正文、输入、URI、凭据或正文hash；source／binary hash仅标识构建。日志gzip mtime=0，自有loopback地址脱敏。

- `native-reply-red.jsonl.gz`：无首次dump／push基线，旧reply写出frame-limit后没有EOF，3秒探针失败。`native-green.jsonl.gz`是共享协调后的4项实际回归。
- `weak-owner-red.log.gz`／`weak-owner-green.log.gz`：后续防御性回归，绑定过的Weak owner丢失不能重新允许capture。修正后独立reply合同19项通过。
- `go-all.jsonl.gz`／`go-race.jsonl.gz`：各2314含子项pass、2项Windows条件skip、process exit0。两次均为Weak防御修正前的native字节；Go产品与测试源之后未改，不混称最终native全量。
- `native-weak-final.jsonl.gz`：最终native重跑全部相关backend／Go安全解码回归，11顶层／15含子项pass、0skip，含首回复超限、mixed clients、原shell新输入、严格LF及NC首基线。
- `memory-weak-final.log.gz`／`memory-final-sources.json`：最终prepared模块45项合同。`slot-weak-final.log.gz`／`slot-final-sources.json`：实际源码函数提取4项合同。较早的memory／slot结果另存。
- `source-manifest-final.json`／`source-equality-final.json`：132成员与实际构建源的集合及hash全匹配，Cargo.lock未改；`source-manifest-pre-weak.json`／旧source-equality用于前一阶段，不移花接木。
- `build-artifacts-final.json`：最终native／Windows backend及Go Windows的大小与SHA256。`pre-weak-artifacts.json`及两个Windows构建日志保留前后不同源；均非Windows执行、profile认证或发布。
- `frozen-final.json`：同条件3.005s无重复推屏，cache归零、owned backend保留且最后正常清理；不是RSS或Windows延迟验收。

复现按[候选README](../../../../tools/experiments/psmux-transport-v2/README.md)在新目录prepare固定archive；运行memory／slot工具，独立reply须`--test-threads=1`。设置`ASD_WRITER_BACKEND`及`ASD_COMPACT_BACKEND`为该隔离native构建，`ASD_COMPACT_DENSE=1`，执行`go test -race ./internal/terminal -run '^(TestWriterBackend|TestCompactActualBackend|TestProducerReplyFailures|TestWriterRawObserver)' -count=1`。

`manifest.json`验证所有附件；`test-summary.json`分阶段列进程结果与计数。[本轮报告](../2026-12-04-terminal-outcome-arbitration.md)和[实施矩阵](../2026-12-03-terminal-transport-implementation.md)保留完整未完成目标，不因本轮修复关闭Windows纯闲置STAB-018。
