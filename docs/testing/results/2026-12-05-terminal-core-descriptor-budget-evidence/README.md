# Core描述符预算证据

对应[报告](../2026-12-05-terminal-core-descriptor-budget.md)及ADR-0097 §4.27。47份原始条目、48个索引文件、492,330B；gzip固定mtime，index.json记录原始／存储摘要，SHA256SUMS校验归档。无程序二进制、用户终端／表单／剪贴板数据。

- 01／02／04：父版本常驻Core不足RED、独立overlay与分配前构造GREEN；03为漏保留bufio import的编译失败。
- 06／07：测试未等Close生效，WaitStopped返回still-open；08加入socket关闭屏障后，父版本原Write未返回而额度提前归零RED。09当前race10次GREEN。
- 10及gate-normal-test／gate-race-test／gate-go-check-results：最终普通／race各2,995pass／2Windows skip，1,264顶层通过、23测试包／4无测试包；920源输入前后一致，vet／module通过。不累加此前重复运行数量。
- 11／gate-windows-products：最终4个Go Windows交叉构建通过，未运行Windows。gate-native-source-reuse核对102个Rust模块与累计patch，复用f904942冻结角色，不计为新构建。
- 17／18：最终source500与catalog generated检查。

在本目录运行 `shasum -a 256 -c SHA256SUMS`。归档脚本中的临时绝对路径仅标记当时自有夹具；复跑使用新隔离目录。默认v2关闭，全部资源、公平性、C／D及Windows实机门禁未完成，未推送／发布／部署。
