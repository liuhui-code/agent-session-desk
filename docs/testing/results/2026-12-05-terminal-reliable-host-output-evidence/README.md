# 可靠宿主请求原始证据

对应[结果报告](../2026-12-05-terminal-reliable-host-output.md)及 ADR-0097 §4.24。基线 ed10ac3；原生 psmux 复用上阶段20角色固定源码／二进制，没有 Rust 变更或重新编译；其来源、许可与原生 profile 见[上阶段证据](../2026-12-05-terminal-connection-and-mouse-evidence/README.md)。

- `01`～`16`：RED、GREEN、失败夹具、真实 Unix PTY、实际 Tea 程序与 owned sink、源文件上限／catalog。
- `gate-normal-test.jsonl.gz`／`gate-race-test.jsonl.gz`：完整执行记录；23通过package、4无测试package，Windows专属两项skip没有改为假执行。
- `gate-verified-go-before.json.gz`／`gate-verified-go-after.json.gz`：897份Go／模块输入完全一致。
- `gate-windows-products.json.gz`：四个 Go Windows 构建的大小／摘要，全部 executed=false；不包含EXE或Windows执行证据。
- `gate-dependency-inputs.json.gz`：固定 Bubble Tea v2.1.2 输入；Context7返回beta.6的局限保留。

`index.json`记录原始文件摘要／长度及gzip存储摘要；`SHA256SUMS`涵盖除本README和自身以外的全部附件。仅公开合成数据与结构，不含用户正文／输入、凭据、运行数据库、终端数据摘要或可执行程序。测试Source输入哈希不属于用户终端数据摘要。
