# ADR-0097 原生输入候选证据

正文见[实际报告](../2026-12-04-terminal-native-input-dispatch.md)。`SHA256.json`覆盖除本README及manifest自身外的附件；摘要对象是源码／构建／公开合成夹具证据，不是用户终端数据。

- `earlier-*`保留能力拒绝、分片基线错误、generic native阶段、物理时钟RED及探针自身失败；原始分片探针编译常量错误、Python兼容／依赖／测试复制错误、慢header停流与沙箱拒绝不作为产品RED。
- `final-*`为修正原首字节后九角色构建、`-count=1` Go普通／race原始JSON、vet／module、48项Rust输入模块与61项实际队列／Unix PTY及Windows交叉构建。不是Windows执行。
- `source-*.json.gz`是各自冻结来源；normal181成员、fault182、其他181。`final-source-verification.json`独立核对所有成员、owned模块及累计patch，`final-native-builds.json`记录实际二进制摘要。`final-windows-products.json`只记录cross-build。
- `*-sources.json`与独立crate锁记录所编译的真实模块和范围：deadline／wake／first-cause的RPC/input布局是明确占位，不作为生产内存或实际输入证据；native-check只有事件来源显式不执行，原输入队列／PTY未替换。
- `earlier-physical-red2.txt.gz`是每段有进展、累计期限被重置的真正RED；`earlier-physical-green.txt.gz`记录原Socket在10,000ms以26声明／25实读拒绝。`earlier-physical-red.txt.gz`是最初误构造的5s停流，保留作区分。

全部使用临时私有命名空间、自有shell和公开合成数据，无真实Agent、用户文件／剪贴板动作或自动应答。任务本地构建、完整临时源与前期未压缩原始日志保留在 `/private/tmp/asd-v2-input-20261204`；不依赖该目录才能核对附件源码与结果。没有部署、推送、发布或修改用户Windows安装。
