# native checkpoint producer证据

对应[实际报告](../2026-12-04-terminal-native-checkpoint-producer.md)和[ADR-0097](../../../adr/0097-bounded-terminal-transport-and-independent-health.md)。本目录无二进制／registry／密钥／用户终端正文；gzip为mtime=0的原始结构日志，loopback端口脱敏。合成fixture中的公开文字／URI用于断言，不能当用户现场内容。

- `checks.json`：最终通过与未完成项；Go普通／race各2608项通过、2个Windows测试跳过（另有4个无测试包），不是Windows执行。
- `final-owner-source-manifest.json`／`source-verification.json`：141个prepared源文件全部一致、固定原archive与两层patch／模块摘要、Cargo.lock未改。
- `local-source-sha256.json`：809个Go／Rust／构建输入，在最终回归前后逐项相同。仅源码hash，不含用户终端数据hash。
- `go-all.jsonl.gz`／`go-race.jsonl.gz`：完整产品回归，显式提供真实隔离backend及新旧interop peers，native producer、compact混用、超限拒绝、删除、键盘、updater等沿各测试范围验证。
- `final-owner-harness.txt.gz`：最终prepared源57项模块回归；较早的subset harness30项和上一代prepared56项单列，不相加为不同功能覆盖。
- `final-owner-native-build.txt.gz`／`final-owner-windows-rust-build.txt.gz`／`go-windows-build.txt.gz`及`build-products.json`：最终native及Windows交叉构建和大小／SHA256。旧Windows产物在覆盖可再生成build路径前另存并核摘要，见`prior-windows-preserved.json`；未更新用户runtime/profile。
- `cursor-*-red.txt.gz`／`typed-view-green.txt.gz`／最终harness：真实native sentinel=255缺口的跨语言RED/GREEN；7..254仍拒绝。
- `view-red/green`、`transfer-red/green`、`wire-borrow-behavior-red/green`、`link-capture-red/green`：完整schema、lease转移、无额外payload复制、链接复制前限额的原始失败与复验。`wire-borrow-red`是先前harness缺少模块的编译失败，不充作行为RED。
- `producer-initial`／`producer-native-second`：前者遗漏AUTH OK回执，后者默认关闭时假定必有拒绝LF；修正探针后继续验证。`producer-native-structural`是实际producer bounds拒绝；细分cursor-shape、固定源与单元RED给出原因，最终完整Go通过。
- `reproduced-build`／`reproduced-build-reuse`：临时磁盘不足的两次构建失败；仅清理已终止构建的本任务可再生成incremental缓存后继续，源码／原日志／可执行文件保留。未降低产品限额或通过丢弃失败日志获得GREEN。

完整v2端点、真实binding epochs、native输入／可靠事件／credit／health、行delta、完整预算以及Windows原生／实体／长时门禁均未完成；诊断桥不可作为输入授权或默认协议。所有运行使用测试自有shell和临时作用域，不操作用户正在使用的会话。`SHA256.json`覆盖本目录其余文件，可逐项复核。
