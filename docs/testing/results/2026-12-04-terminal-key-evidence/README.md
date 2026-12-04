# v2通用按键证据

对应[实施记录](../2026-12-04-terminal-key-dispatch.md)及ADR-0097第4.9节。只包含公开fixture、源码／构建指纹与结构结果；无用户终端正文、输入、剪贴板、凭据或它们的摘要。

- `go-key-red/green`：Go API首条RED／合成peer GREEN；`native-key-red/green`：旧隔离服务拒绝、新实际AUTH／Main／PTY字节对照。
- `rust-key-red/green`：schema从text-only到名称键；`rust-final-contract`含严格token回归。
- `all.jsonl.gz`／`race.jsonl.gz`：最终完整Go输出；`go-checks.json`为统计，两个Windows条件skip保留。
- `final-*-source-manifest`／`source-verification`／`native-builds`：冻结源和九角色来源；ZIP／patch摘要为构建来源，不是终端数据hash。
- `windows-*`：仅交叉构建及未执行产物摘要，不代表原生Windows、便携包或升级通过。
- `go-inputs-before/after/check`：817份仓库Go源码／根模块输入；归档参考Go文件也在内，不等于817份产品编译单元。
- `cache-cleanup`／`cleanup-audit`：仅专用可再生缓存及作业终态后的结构核对，未清理用户会话。

所有源码和编译器输入在执行期间保持冻结；`input-contract-*`为测试harness材料，不是新增产品模块。额外static结果及SHA清单只证明档案／静态一致性，不填补Windows或完整协议门禁。
