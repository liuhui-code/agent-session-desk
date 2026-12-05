# 复制手势合同证据

对应[报告](../2026-12-05-terminal-copy-gesture-contract.md)与ADR-0097 §4.29。54份原始条目、55索引文件、519,564B；gzip固定mtime，index.json双摘要及SHA256SUMS。无程序二进制、用户终端／表单／剪贴板数据；go-copy-vectors是7条公开合成fixture，不是采集内容。

- 01／02：旧Go缺gesture仍编码RED与当前GREEN；03／05：实际Rust parser RED及全部66个串行合同GREEN。
- 04／08：copy与原mouse release定向race10次、全wirev2 race；包括满额未来up、坏up不消费frame、最大u64／signed格／重复拒绝。
- 06／07／11／12及gate-prepared-source-manifest／gate-candidate-source-manifest：新鲜固定archive、102模块、native check与512／mouse／clipboard-spy候选构建；1024未注册。
- 10：默认用户cache symlink设置被sandbox拒绝；14：改用既有自有XWIN_CACHE_DIR的Windows Rust release构建通过，无Windows执行。gate-cross-tooling记录Context7官方索引与安装CLI版本，不复制上游代码。
- 13／gate-windows-products／gate-windows-psmux：Go4个Windows构建与Rust单个Windows普通未注册v2构建的SHA。与f904942 dev大小分开，不声称运行内存改善或完整bundle验收。
- 15：当前源码native候选的复制／旧client／90-owner定向race；gate-native-sources明确3项schema模块变化与其他冻结角色复用，未计为全部runtime重建。
- 19／gate-normal-test／gate-race-test／gate-go-check-*：最终普通／race各3,004pass／2Windows skip、1,273顶层、23测试包／4无测试包；927Go输入及29角色环境项SHA前后一致，vet／module通过。
- 20／21／copy_golden_overlay_test.go／golden-overlay及gate-schema-*：实际Go→实际Rust parser的7向量／1,598B／seq7，独立单项通过；不是完整67项重跑，更不是native pointer执行。
- 22／23：source500与catalog generated最终检查。

本目录运行 `shasum -a 256 -c SHA256SUMS`。源manifest和私有harness绝对路径只标记当时隔离环境，复跑须适配新目录、保留固定archive／依赖与源摘要。默认v2关闭，native gesture owner／authority及UI未闭合，完整A2／B／C／D和Windows实机待验；未推送／发布／部署。
