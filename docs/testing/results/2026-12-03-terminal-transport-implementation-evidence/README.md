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

## 健康投影与门禁探针

`health-evidence-manifest.json`记录摘要；`health-projection-red.jsonl.gz`保留原观察无基线／过期误LINK，`health-projection-green.jsonl.gz`为修复后整pet包验证；`health-wire-final.jsonl.gz`补字形／陈旧导航测试（该轮未设置Rust peer，跨语言项明确skip，不算互通证据）。

`output-open-separation-red.json`是完整race轮中原输出并发探针的失败原文（Open/init SQLITE_BUSY）；`output-open-separation-green.jsonl.gz`修正探针后仍要求24次输出写入保留，并同时复验真正并发Open与v0/v11/v12持锁拒绝。生产DB代码和一秒锁预算未改；不以成功复验抹去首次失败。

## Wire／构建与完整检查

`wire-build-evidence-manifest.json`记录本节文件摘要；`local-source-sha256.json`固定本机Go及本候选短模块／patch源指纹，不含运行数据。

- `wire-{record,message,slot,write-stage}-{red,green}`：Go逐项实现，slot及write-stage是实际错误行为的RED；不是只有缺符号编译失败。
- `rust-wire-*`／`rust-message-*`：Rust信封／组装逐步实现；最初harness错误和后续缺模块RED分开。
- `rust-codec-final-build.log.gz`：增加边界测试时漏导入module的测试编译失败；`rust-codec-fixed-build.log.gz`修正后，`rust-codec-final-tests.log.gz`为6项最终通过。
- `go-rust-interop.jsonl.gz`：第一轮实际pipe互通；`wire-final-interop.jsonl.gz`再补四种kind准确逻辑上限，总43项含子项通过、0skip；两者独立，不相加。
- `wire-final-fuzz.txt.gz`：2秒／2worker／158,094执行，非Windows、非长稳。
- `go-all-initial-no-space.jsonl.gz`：早期并行link遇ENOSPC，保留环境失败；后续使用串行包构建完成同检查，没有删除历史证据或忽略失败。
- `go-current-all.jsonl.gz`：完整普通Go检查通过2292项含子项、3个明确skip；此时尚未加入最后一个纯wire上限测试，后者另在最终wire回归中通过。
- `go-current-race.jsonl.gz`：原完整race终态失败，唯一失败为已单列的输出探针Open/init预算；不以局部通过替代完整结果。修正探针后的最终race另追加，不覆盖本文件。
- `go-current-vet`／`go-current-mod-verify`：vet及依赖完整性通过；`go-current-windows-build`是Go交叉构建日志，空日志表示exit0不是原生执行。
- `a1-windows-cross-build.log.gz`／`build-products.json`：固定A1源的Windows交叉构建及native/Windows/pipe peer摘要，不构成新runtime profile或可发布整包。

完整输出均来自仓库隔离fixture；日志不接触用户日常会话。结构诊断与源码／构建hash不等同终端内容hash。

## 最终补丁复验

`final-evidence-manifest.json`与`final-local-source-sha256.json`固定后补poison剪枝／私有cause后的实际源；前面的`local-source-sha256.json`保留为较早候选快照，不能要求它匹配后续合法修改。

- `slot-prune-{red,green}.log.gz`／对应sources.json：从types.rs抽取相同实际slot函数（保留codehash），验证自动prune归还view计数和缓存；只在内存中poison自己的mutex，无socket／系统剪贴板。RED有slot已移除但2B缓存／1client残留，GREEN和迟到deregister幂等通过。
- `a1-prune-source-manifest.json`：后补patch可从固定archive重建，112源文件与最终native／Windows候选源逐个一致。`a1-source-manifest.json`仍对应原Cow候选，未覆盖。
- `frozen-prune-green.json`／log：最终native SHA256 `79476a1a…c52d0b`，3.002s／0重复帧，行构建40→40、关闭缓存归零和原shell保留。`native-prune-semantics.jsonl.gz`是同binary实际PTY全语义回归。
- `go-final-race.jsonl.gz`：修正输出探针后的完整race2293项通过、3skip。较晚新增的wire上限／隐私测试在`wire-redaction-green-race.jsonl.gz`单独44项通过、0skip，不冒称已包含在前一完整轮。
- `wire-redaction-red.jsonl.gz`：结构Error的JSON/debug会泄露导出cause；GREEN将cause私有且格式化固定为安全结构，仍通过Unwrap保留typed错误。
- `wire-final-race.jsonl.gz`：隐私修正前43项race；不与最终44相加。
- `post-prune-{source-limits,catalog}.txt.gz`／`go-final-vet.txt.gz`：源行数／339设计catalog／最终vet检查，均不执行Windows。

`prune-windows-cross-build.log.gz`与`final-build-products.json`记录最终112文件源的Windows release交叉构建（9,559,552B，SHA256 `3fda9db0…4abfe9`），明确windows_execution=false／runtime_profile_changed=false。原Cow产物另在build-products.json，不覆盖。

`go-final-all.jsonl.gz`为最终源完整普通Go整轮2299项含子项通过、3skip；`final-checks.json`明确各轮覆盖差异及未执行Windows。不把多轮计数合成一轮，也不将早期绿日志倒填为后来新增测试通过。
