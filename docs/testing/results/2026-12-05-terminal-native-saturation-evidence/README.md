# 真实90-owner饱和证据

对应[报告](../2026-12-05-terminal-native-saturation.md)与ADR-0097 §6.2；29原始条目／30索引文件／53,764B。gzip固定mtime，index.json保存原始及存储摘要，SHA256SUMS核验。无二进制、用户终端或剪贴板内容。

- 01：新增测试先在隔离overlay通过；02：保存同源测试后真实psmux／Go race5次通过，不累加成完整套件数量。
- negative-*／control-results／05：四类保留槽分别移除的受控负例，全部失败；保留各overlay和变异源码，不是历史产品RED。
- evidence--production-source-reuse：产品Go／模块／Rust输入匹配3a87a5b，重用该提交完整门禁；本新增测试单独验，不伪造全量3000项计数。
- 03／evidence--windows-test-product：Windows terminal测试交叉构建，未执行Windows；06／07／08为vet／source500／catalog。
- export_test.go与native_test.go、overlay保留初次运行副本；正式同源回归在仓库internal/terminal/v2_saturation_*_test.go。

在本目录运行 `shasum -a 256 -c SHA256SUMS`。重跑须自建隔离fixture并设置冻结candidate role，不连接用户会话。默认v2关闭，完整公平性、物理资源与C／D未完成，未推送／发布／部署。
