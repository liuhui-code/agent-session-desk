# v2整次粘贴证据

对应[实施记录](../2026-12-04-terminal-paste-dispatch.md)、ADR-0097第4.10节及输入合同。只含公开fixture、源／产物来源指纹和结构计数，不含用户终端正文、剪贴板／输入、凭据或它们的摘要。

- `native-whole-paste-red`：原text预付导致实际65,536／65,548 B，原服务不确定；`native-whole-paste-green/final`为早期四组GREEN，最终五组以all／race和public-paste-byte-counts为准。
- `go-paste-red/green`、`rust-paste-red`、`final-input-contract`：Go API／合成peer与Rust schema各自证据，不代证OS递送。
- `input-diagnostic-red/green`：已知失败分型RED／GREEN；最终九组常量及未知文本检查在完整Go日志中。
- `verified-native-contract`：最终原queue／remainder、预算及controlled injector／自有Unix shell；不是Windows API测试，共享模块不重复相加。
- `all.jsonl.gz`／`race.jsonl.gz`／`go-checks`：最终完整检查；保留两项Windows条件skip和实际总时间。
- `verified-*source-manifest`／source-verification／native-builds：最终183／184文件及九角色；naive／final-source、before-abi-guard和Windows最初E0433单列，不混成最终来源。
- `verified-windows-*`／windows-products：最终交叉构建，正常runtime不注册v2；未执行或安装，不是便携包／升级通过。
- `go-inputs-before/after/check`：821份仓库Go源码／根模块冻结，含归档参考源，不代表821个产品编译单元。
- 原始文本日志均gzip原样归档，逐项解压与临时原件比对；SHA仅用于源／构建／证据文件，不对用户终端数据取摘要。

Cargo及lib材料只属独立测试harness；源码按固定ZIP＋累计patch／owned模块重建。完整schema、原生、合成、Windows构建范围分别保留；静态检查和摘要不提升完整base、Windows或资源门禁状态。所有已知作业终态后仅核对任务映像路径和编译器，无用户会话操作／追加强制清理。
