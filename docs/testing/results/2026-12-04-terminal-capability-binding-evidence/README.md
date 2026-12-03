# capability／bind隔离证据

范围及限制见[报告](../2026-12-04-terminal-capability-binding.md)、[规范](../../../TERMINAL_TRANSPORT_BINDING.md)。所有输入为公开合成／隔离自有shell，日志只保留结构；没有用户终端、clipboard、Agent form或凭据。公开日志把回环端口替换成`[loopback]`，private原日志保留；源码／二进制摘要不是用户数据hash。

- `capability-red/green`：缺base被放行→严格准入；`features-red/green`：未offer扩展被选择→构造器拒绝；`bound-partial-red/green`：失败返回部分身份→全零结果／封闭。
- `interop-red/green`：实际Rust进程与Go对空feature分类不一致→统一。`peer-Cargo.*`及`pinned-peer-dependencies.json`固定全部11个registry包与原lock相同的版本／checksum，非升级依赖。
- `offer-red/green`、`auth-budget-red/green`、`diagnostic-red`／`geometry-diagnostic-green`：失败Unavailable、AUTH发起前限额、LF的Declared不冒充512B。RED包FAIL独立可见，封装cat的exit0不是测试成功。
- `legacy-source.json`：原Alpha6 archive SHA及108源成员，解压前验证、未打compact/v2补丁；`legacy-build`保留locked/offline build及7条原upstream warnings，未跑缺失上游tests的`cargo test --lib`。
- `native-probe`首轮因辅助list-panes少`-t`失败；`native-probe-targeted`修正own target后三种真实后端通过。只读audit、原pane／几何及正shell PID／非导出变量／fresh input独立断言，不操作用户会话。
- `shared-geometry.json`与`geometry-probe.py.gz`：同一自有largest窗口A=200×60、B请求120×32而实际200×60；仅几何、pane数字、无正文和正常owned kill结果。不是Windows或真实v2 producer证据。
- `geometry-red/green`：候选强制请求echo误拒→ACK有效尺寸匹配；旧请求尺寸首屏仍拒绝。
- `source-manifest-before-geometry.json`／`go-full/go-race`：修正前44源、ordinary/race各2601pass；`source-manifest.json`／`go-full-final/go-race-final`：最终44源，各2603pass、2个明确Windows条件skip，均exit0。不要跨轮拼计数。
- `rust-tests-final`：14项，串行test-only allocator统计；pure stdio contract peer，不是AUTH服务／runtime注册或真实nonce生成。
- `fuzz-final`：最终2秒设定、实际128,215次无失败；初轮178,969次另保留，不累加成稳定性验收。
- `build-artifacts.json`区分旧／最终Go Windows程序与Rust peer，Windows均未运行；最终MSVC peer249,344B、SHA256 `8887f8e8459cd8d62a772b3fa2517e283e50503b4b341383096937441ce0f129`。没有新psmux runtime bundle／profile。
- `app-dependencies`现在包含wirev2；`default-entry-check.json`另检查默认入口文件不变、probe非测试引用仅声明，以及prepare／patch未注册新协议模块／命令，不能把依赖图当默认启用。
- vet／mod verify／source limits／catalog／diff／文档相对链接分别检查。339为设计目录，catalog工具执行产品测试0条。Windows纯闲置与完整A2／B／C／D目标仍开放。

`manifest.json`校验证据文件；无产品／源程序二进制纳入Git。所有真实后端、Go和Cargo作业确认终态后才归档，不因观察超时重复启动。
