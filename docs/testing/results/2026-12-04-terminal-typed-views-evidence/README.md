# typed view 本地证据

范围见[报告](../2026-12-04-terminal-typed-views.md)与[协议合同](../../../TERMINAL_TRANSPORT_VIEW.md)。仅合成输入／隔离PTY及结构日志；没有用户正文、剪贴板、URI打开、Windows连接或部署。公开副本将本地回环端口替换为`[loopback]`，其余失败、计数及原字段保持；private原日志保留。

- `dense-red/green`、`links-red/green`：新API沿generic报价的RED及typed GREEN；转义链接容量重用计数的独立RED／GREEN。RED日志含包FAIL，不将封装shell末句cat的exit0当成测试通过。
- `go-full/go-race.jsonl.gz`：沙箱内首次完整失败，保留本地bind拒绝及隔离后端启动失败，未删例／降门槛。
- `go-full-authorized/go-race-authorized.jsonl.gz`：确认旧句柄exit1后，同产品源允许本地回环／隔离子进程重验；均exit0，各2501项含子项pass、2项Windows条件skip。
- `wire-final-race.jsonl.gz`：只补元数据边界测试后，整个wire包256项pass，0fail/skip；另有最终wire vet／Windows编译日志。不是把该计数加到前轮称作一轮全量。
- `source-manifest-before-metadata-tests.json`固定27源；`source-manifest.json`最终28源，只增加测试文件，产品源不变。Rust peer为冻结副本的std-only Cargo crate，`peer-Cargo.*`保留；`view_probe.rs`不是runtime producer。
- `rust-fixture-tests.txt.gz`：7项；初次遗漏测试模块的编译失败另有明确标注的`harness-attempt-note`重建说明，不冒充raw compiler日志。
- `capacity-final`／`allocation-check`：dense的56B run／32B row、单份3,817,381B／双份7,634,762B与关闭预算仅Error分配；这是容量计费，不是RSS。
- `interop`／`typed-target/typed-race`：独立Rust完整schema经实际记录／分片、Unicode／delta及身份拒绝。没有执行副作用或Windows程序。
- `benchmark`是与fuzz竞争的早期短轮，不用于性能结论；`benchmark-isolated`与`benchmark-no-arena-pass`为独占三轮完整解码比较，不是UI输入延迟分位数。
- `fuzz`与`fuzz-final`分开，最终2秒设定／实际148,091执行，无失败；不是8小时或长时稳定性门槛。
- `build-artifacts.json`含源码外二进制大小／SHA256，Windows产物均未运行。最终Windows wire测试程序7,237,120B、SHA256 `af2bce7c7263ca4c5db32777077b492b648f80b2a5b26a60eb852c46b9cec84a`；旧轮产物条目保留。
- `fixture-size-correction.json`纠正前轮文档算术：固定旧fixture为2,018,213B，完整schema增加416B。没有修改旧原始日志／source manifest。
- `app-dependencies`证明App仍不含wirev2；旧psmux与runtime profile不变。source/catalog/diff/link检查不代表产品／Windows验收。

`manifest.json`记录本目录证据文件摘要；不包含用户终端数据摘要。完整端点／其他schema／事件／credit／delta和Windows闲置根因仍开放。
