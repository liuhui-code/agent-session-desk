# Viewport原始证据

对应[实际报告](../2026-12-05-terminal-viewport-ordering.md)及ADR-0097第4.17节。150份原始材料由`index.json`列原始字节／SHA256和归档字节SHA256；`SHA256SUMS`覆盖原始材料与index共151项，不含自身及此说明。所有`.gz`可直接解压，Go／Rust片段不成为产品包。未提交构建二进制，大小／SHA保留在JSON。

- `encoder-red`／`feature-red`／`schema-contract-red`／`client-red`与相应GREEN保留逐层首次失败。
- `schema-red.log.gz`是固定上游缺测试文件导致的Cargo失败；不作为产品行为RED。
- `order-red2-test.log.gz`及原runtime／pane源码片段保留有完成标记的1500ms真正顺序RED；`order-green-test`及全量日志记录修复复验。900ms初版另存，不据其单独关闭观测时点疑问。
- `input-contract-parallel-failure.log.gz`保留全局allocator／pool并行干扰，`input-contract.log.gz`为既有单线程合同53 pass；不是用串行替代服务并发门禁。
- `handshake-build.log.gz`为错误源映射导致的夹具失败，`handshake-build2`与capability探针为修正后的真实模块构建。
- `all.jsonl.gz`／`race.jsonl.gz`、`go-checks.json`分别保存全量和race的2850 pass／2 skip；平台skip与Windows原生验收分开。`source-limits`及`catalog`仅静态／目录核验。
- `native-builds.json`列14个新native角色；`viewport-delay-binary.json`列同源1500ms夹具。15份最终源码核对及83模块／patch固定见`rust-source-verification.json`；额外RED源码manifest独立保留。
- `go-before.json`与`go-after.json`为844份相同Go／module输入，含历史参考源码；`final-freeze.json`记录冻结核对。`all-fixture-binaries.json`列24个fixture路径，明确新产物与旧兼容对照，不将路径数当唯一二进制数。
- `windows-products.json`与`psmux-windows.json`只是构建结果，全部executed=false，不是整包／原生／升级／回退验收。
- `task-image-audit.json`仅确认准确自有目录的映像无匹配；所有已知句柄已结束，不作用户进程或孤儿shell全局结论。

数据仅来自公开合成fixture、固定源码与测试结构；未读取用户终端正文、Agent输入／表单、真实链接文件或剪贴板。无用户端点／密钥／代理／认证正文；旧对照路径只用于构建／测试指纹。代码片段来自原MIT源或ASD独立实现，原MIT声明保存在`UPSTREAM-LICENSE.txt`。iTerm2未复制源码。
