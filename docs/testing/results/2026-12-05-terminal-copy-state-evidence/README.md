# 有序复制状态候选：原始证据

父提交`7073ee7`；最终代码、规范和测试随本地实现提交保存。Windows离线，全部执行为本机隔离Unix PTY／Go／Rust合同或受控peer；Windows产物仅交叉构建。完整范围见[报告](../2026-12-05-terminal-copy-state.md)。

- `index.json`列174份原始项的原长度／SHA256与存储SHA；`SHA256SUMS`覆盖它们及index，共175项。`.gz`仅存储压缩，Go／Rust源片段不会成为产品构建输入。README及SHA清单自身不计入清单。
- `go-checks.json`、`all.jsonl.gz`、`race.jsonl.gz`为最终完整检查。普通／race各2874 pass／2 Windows条件skip，vet／mod通过；不是Windows实体测试。
- `full1-*`保留首次2873 pass／2 skip／1 fail及准确旧夹具；`fixture-only-change.json`证明仅修复测试offer集合，没有放宽产品拒绝规则。`handshake-fixture-green.log.gz`为修复后的真实Go／Rust往返。
- `prefix-negative-control.log.gz`和`copy-bypass-*`是显式测试副本豁免copy前序完成屏障的RED，不是已发布现场复现。`prefix-green.log.gz`在相同1500ms原native写入延迟下验证正常屏障；negative binary不进入最终全量环境。
- `mixed-and-receipt-compile-failure.log.gz`保留夹具类型错误；`mixed-and-receipt-cli-failure.log.gz`及`mixed-cli-diagnosis.log.gz`保留原set-buffer缺-t误指默认Session的诊断。明确自有目标后通过，不读写OS剪贴板。
- `native-builds.json`为16个本轮native二进制；`all-fixture-binaries.json`为25项最终变量的实际文件指纹，含保持不变的旧compat／codec控制。`rust-source-verification.json`／`final-freeze.json`及每角色source-manifest限定源码范围。857份Go／模块输入含历史参考，不是产品文件数。
- `input-contract.log.gz`为56项串行全局池／分配合同，`dispatch.log.gz`4项，`poll.log.gz`2项；不能替代完整上游Cargo tests或Windows API。全局计数采用原有串行要求，Go race与实际native服务仍单独执行。
- `windows-products.json`与`psmux-windows.json`仅交叉产物大小／SHA256，所有executed=false。无整包／ConPTY原生／更新回退执行。
- `task-image-audit.json`只审计本任务精确可执行路径，无匹配；不作全系统或所有shell残留保证。未检查用户会话。

`UPSTREAM-LICENSE.txt`为固定psmux源码MIT许可证；本项目自有模块独立实现，其他机制来源沿ADR-0097。不归档程序二进制、认证信息、用户文件或真实Agent输入／终端正文。本候选不是完整B／C／D，正常v2入口保持关闭。
