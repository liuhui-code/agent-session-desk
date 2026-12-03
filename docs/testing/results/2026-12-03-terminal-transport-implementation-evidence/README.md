# ADR-0097 实施原始证据

本目录持续按阶段追加，不覆盖失败记录。[报告](../2026-12-03-terminal-transport-implementation.md)区分已执行范围与待完成门禁。

## A1

- `a1-source-manifest.json`：从固定 archive／compact patch／本候选 patch／短模块生成的112文件摘要，实际候选逐个一致。仅源码元数据。
- `a1-evidence-manifest.json`：本阶段归档文件 SHA256 与原始长度。文本日志采用 gzip，零时间戳可重现。
- `frozen-red.json`：旧候选277帧／6,692,348B，可见行不变；对应log保存预期断言失败。
- `frozen-cow-green.json`：最终候选0重复帧／0B、行构建42→42、关闭缓存归零，原 shell/backend仍在、最终owned清理验证。
- `row-cache-close-red`：先只降低 wire 流量，未降低行构建的预期失败。
- `nonvisual-cache-close-red`／`frozen-final-green`：缓存回收尚未闭合的中间失败；文件名含green不代表通过，以退出／断言与报告为准。
- `parser-*`／`notification-revision-*`：保守修订API与非可见通知排空的RED/GREEN，后者3项真实parser测试通过。
- `escaped-stamp-*`：转义提示JSON不能借用str的RED，Cow后5项缓存／投影测试GREEN。
- `native-cow-semantics.jsonl.gz`：最终 executable 实际PTY混合协议／Unicode／OSC8／copy／search／resize／真实超限拒绝与原shell后续输入，通过1个顶层实际backend测试。
- `native-cow-build.log.gz`：Rust native debug构建；不表示Windows构建或执行。
- `initial-missing-upstream-tests.log.gz`：最初不适合archive的 `cargo test --lib` 缺文件；原日志曾被并发重定向形成NUL空洞，保留而不计为产品RED。
- `frozen-probe-argument-error.log.gz`：新探针误用 `--backend`，由argparse拒绝，尚未启动PTY；修正为 `--binary` 后才执行最终样本。

没有用户原始终端正文、输入、剪贴板、凭据、端点或内容hash。fixture计数仅为自主生成的合成输出进度；没有执行宿主OSC52／系统剪贴板操作。不得从本机短时通过推导Windows闲置现场已修复。
