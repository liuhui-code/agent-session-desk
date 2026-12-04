# v2控制台按键证据

对应[实施记录](../2026-12-04-terminal-console-key-delivery.md)、ADR-0097第4.11节。仅公开fixture、源／产物指纹、结构计数和测试输出；没有用户输入、终端正文、clipboard、凭据及其摘要。

- `native-key-policy-red/green`：原bool成功不能证明完整pair；最初unit子模块根入口错误另列harness错误。
- `native-queue-api-red`、`native-pair-red`：新增队列及续写API的编译RED。`verified-native-key-contract`为最终74项原queue／remainder／预算与受控API callback合同，含自有Unix PTY；不是Windows API执行。
- `exact-console-api-contract-inert`：7项通过，含4项共享policy。抽取原platform helper和记录构建，实际Win32／布局API使用惰性替身；不是物理VK、console mode、binding或Agent证明。早期签名／链接harness错误分别完整保存。
- `api-contract-inert-main.rs.gz`：保留固定上游MIT notice；只用于上述函数替身检查，不是完整后端源码。
- `input-contract`：51项schema／操作／payload合同，不能与上述共享模块合并计数。
- `go-console-phase-red/green`、`all.jsonl.gz`／`race.jsonl.gz`／`go-checks`：安全失败分型及最终完整检查，两项条件skip保留。
- `verified-*-source-manifest`／source-verification／native-builds：最终九角色、185／186文件及76模块；`final-*`为续写前来源，before-pair构建单独保留，不混成最终来源。
- `windows-products`／`windows-*-build`：最终Go／psmux交叉构建；未执行、安装或作为发行包更新。正常入口与base公布仍关闭。
- `go-inputs-before/after/check`：821份仓库Go源码／根模块输入冻结；含归档参考源，不代表821个产品编译单元。

原始文本／JSONL日志以及测试harness材料gzip原样保存，`archive-verification.json`记录解压后逐份与临时原件一致。测试用Cargo/lib不是新依赖或生产产品；生产源按固定ZIP、累计patch与owned模块重建。`SHA256.json`校验所有归档文件（不含自身），不对用户数据取摘要。静态检查、构建与controlled callback均不提升完整base／Windows／资源门禁状态。
