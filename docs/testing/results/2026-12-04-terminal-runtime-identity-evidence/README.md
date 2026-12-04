# Native runtime identity：原始证据

基线`2366791`，本地macOS／Go1.27.4／Rust1.95.0／cargo-xwin0.23.0。仅自有临时PTY/backend与公开合成数据；无Windows连接、用户会话／安装、剪贴板、原始终端正文或输入、终端数据hash。源／二进制摘要用于构建复查，随机运行身份不进入日志。

- `epoch-red`／`epoch-green`与`identity-all-green`：OS provider从Unavailable到可用，非零／失败不缓存／并发单实例／redacted合同。
- `native-epoch-red` 43 pass／1 fail（默认native owner拒绝）；green与`native-final`44 pass，含原queue／paste／真实Unix PTY及新增生命周期。`native-red-queue-slice`／`native-red-epoch-fixture`保留RED时实际抽取源，不能拿后续已修改工作目录重解释RED。
- `runtime-scope-red`：旧后端拒绝version2；`runtime-scope-green/final/qualified-final`是夹具失败，分别保留目标路由／语法与Unix显式command launcher限制；`runtime-scope-respawn-diagnostic`仅错误类别／长度。`runtime-scope-default-shell`是修正夹具后的定向GREEN，最终完整ordinary/race再次执行相同测试。
- `memory-final`67 pass、`native-final`44 pass：两集合重复基础模块，不相加作独立覆盖。`native-dependencies`25个registry name/version/checksum均属于固定backend Cargo.lock。
- `go-all`／`go-race`各2,609 pass、2 Windows skip，23测试包pass，另4包无测试；vet／mod verify／Windows Go cross-build单列。log内临时loopback端口规范脱敏，gzip mtime=0；不删失败重写为成功。
- `native-build`与`windows-build`：完整candidate binary构建；`windows-import-check`只检查PE32+／BCryptGenRandom import，不执行API。`build-products`及before-windows记录产物／旧artifact；之前Windows executable在私有临时目录单独保存，没有覆盖用户安装。
- `final-source-manifest`148文件；prepare与最终新目录source逐字节相同，`final-source-verification`明确Cargo.lock不变且新增Windows Crypto feature。`source-frozen`822个构建／测试输入在最终复验后仍相同。`pinned-api`记录实际windows-sys0.61.2 generated声明位置及源摘要，Context7 master不是固定ABI权威。
- `checks.json`是实际最终结果，不是339条Windows设计用例已执行；source limits、catalog与链接检查另列静态日志。

复现使用[prepare](../../../../tools/experiments/psmux-transport-v2/prepare.py)生成新目录，再按[实验README](../../../../tools/experiments/psmux-transport-v2/README.md)运行memory／native harness。针对真实scope需明确提供新binary：

```sh
ASD_V2_PRODUCER_BACKEND=/isolated/cargo-target/debug/psmux \
  go test ./internal/terminal -run '^TestProducerNativeRuntimeEpochs' -count=1 -v
```

完整ordinary/race当时还显式提供既有wire/json/view/handshake peer、legacy/compact兼容binary及ASD_WRITER_BACKEND／ASD_COMPACT_BACKEND／ASD_V2_PRODUCER_BACKEND，后3者指向本轮native构建。未设置对应env会skip opt-in测试，不能当互通通过。

所有文件大小／SHA256见`evidence-manifest.json`；不含该manifest自身及本README以避免自引用。Windows API执行／实体操作／完整PERSISTENT v2与8h闲置不在此证据范围，详见[报告](../2026-12-04-terminal-runtime-identities.md)。
