# v2 JSON结构预检证据

本轮只用合成字节、Rust stdio peer、既有隔离owned PTY回归；Windows离线。没有用户输出／输入／clipboard、URI打开或数据hash。source／binary SHA256仅标识构建，gzip固定mtime=0；自有loopback地址脱敏。`manifest.json`验证大小／摘要，`sources.json`含15份仓库源及冻结peer文件。

- `go-depth-red.jsonl.gz`：临时语法-only新API baseline错误放过17层对象，exit1；不是旧已发布API的运行证据。`go-depth-green`为固定深度后通过。
- `go-rust-matrix.jsonl.gz`：坏hex游标Go11／Rust10的真实stdio RED，未删该字段；`go-json-final`97项通过，包含44模型逐项预算／原因／游标、物理信封及失败封闭。
- `rust-json-final.log.gz`：11项serial合同（包含原codec），test-only allocator观测成功／膨胀拒绝零分配，以及两未完成槽在JSON失败后无保留。
- `go-json-fuzz.log.gz`：2秒／120,427执行，零失败；不是8小时稳定性门禁。
- `go-all.jsonl.gz`／`go-race.jsonl.gz`：同最终Go源，各2446含子项pass、2项Windows条件skip、process exit0；启用固定旧wire peer、新JSON peer及原2fd4cfc native backend，不外推成JSON endpoint或ConPTY通过。
- `windows-rust-json-build.log.gz`／`go-json-windows-build.log.gz`／`go-windows-build.log.gz`及`build-artifacts.json`：同源MSVC stdio测试peer、Go wire测试程序及GoApp交叉构建，未执行Windows／安装或发布。
- `asd-dependencies.log.gz`：App不包含wirev2依赖。JSON模块也未由psmux prepare注册；完整schema、typed容量与密集报价校准、端点／事件／credit／delta继续开放。

复现：按[候选README](../../../../tools/experiments/psmux-transport-v2/README.md)编译`json_tests`（`--test-threads=1`）及`json_probe`；设置`ASD_V2_JSON_BINARY`后执行`go test -race ./internal/terminal/wirev2 -run '^TestJSON' -count=1`。全wire包的既有互通测试另须`ASD_V2_CODEC_BINARY`，编译命令沿[传输合同](../../../TERMINAL_TRANSPORT.md)。

[本轮报告](../2026-12-04-terminal-json-preflight.md)和[JSON政策](../../../TERMINAL_TRANSPORT_JSON.md)明确：报价不是实测堆内存或typed租约，未超wire的密集模型仍可能被保守拒绝，尚不可推广v2或关闭Windows纯闲置STAB-018。
