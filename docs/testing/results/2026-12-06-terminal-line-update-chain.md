# ADR-0097 C：真实行增量、已确认基线与完整 Screen 链

基线 `3ecc530b`，保留 updater、删除、输入、复制与 C 组装提交。继续仅本地隔离验证，不连接 Windows，不操作用户会话／安装，不推送或发布。新增能力只在私有注册fixture和明确的候选路径选择，生产默认保持关闭。

## 已接通

[ADR-0097 §5.4](../../adr/0097-bounded-terminal-transport-and-independent-health.md#54-已确认编码基线与独立刷新请求c-后端接入)／[协议合同](../../TERMINAL_TRANSPORT_DELTA.md)约定独立`view_update`／`view_update_result`，保留显式checkpoint完整语义。

- psmux原Main capture保留同一一致来源，一份有预算的规范完整编码＋固定行范围；ACK前不将待确认帧当基线。行字节精确比较，delta精确计长，较完整更贵时回完整。未知身份／错误基线／信用错误仍硬拒绝，未新增自动重连或输入重放。
- Go显式Open／Backend入口协商bit32；固定reader在Core锁外重组，得到独立完整owner后才推进状态。Connection和原UI仍只消费完整Screen，原Session/Run／删除、FIFO／手势／host权限保护保持。无新增worker、timer、无界队列或历史副本。
- 新编码按已知长度预付exact buffer，不靠扩容保留多余capacity；原共享32MiB和Go8MiB预算不抬高。旧无能力路径不新增编码基线；完整资源／公平性尚未验收。

主要入口：Rust `transport_line.rs`、`transport_view[_json].rs`、原endpoint control／rpc／runtime；Go `v2_line_update.go`、`v2_dispatch[_receive].go`、`v2_core_memory.go`、`v2_connection.go`、`backend/terminal_v2.go`。正常runtime仍不注册v2，未更换runtime profile或迁移数据格式。

## RED／GREEN 与实际范围

原根 `/private/tmp/asd-v2-line-update-20261206`；压缩日志／指纹见[索引](2026-12-06-terminal-line-update-chain-evidence/README.md)。仅公开合成命令、画面、结构统计，不保存用户或Agent终端正文。

| 记录 | 证据 |
| --- | --- |
| 01／05／06 → 07 | 01缺新API；05发现本地新增变量落错reserve wrapper作用域的编译错误。修正后06固定旧runtime明确缺LineDelta能力，不能假装支持；07新后端原AUTH／PTY／Connection正常链GREEN |
| 08～14 | Unicode对照初次在LANG=C交互shell中输入Unicode命令未观察到输出标记，12只记长度／字符存在性；纯ASCII printf octal生成相同Unicode后13通过。另将就绪条件收紧为真实输出行首，避免命令回显被当作执行完成。未据此宣称定位通用Unicode输入或Windows现场问题 |
| 10 → 11 | 错误结果类型已经让客户端关闭，peer仍试写后继帧而失败；改为在该分支等待原连接关闭，不为夹具放宽产品拒绝 |
| 15／24 | 真实191×69：单行含`界🙂`（宽4）和OSC8目标，更新JSON825B、同状态强制checkpoint18910B，减少约95.6%；所有typed行／样式与完整帧一致，旧owner保留原内容。是实际接收的逻辑JSON，不含控制消息、24B物理记录header、TCP或宿主写出成本 |
| 15／24 | 原生500×200 resize、copy进入／退出分别强制完整新epoch；每行改变时同epoch选择完整JSON6698B，未因更新请求强制做更贵delta |
| 15／24 | 同pane快client3次更新，慢client按自身已ACK基线一次获取最新画面，关闭慢者不影响快者继续输入；Go关闭及外部owner释放后预算归零。native copy仍是pane共享，未宣称浏览状态独立 |
| 15／24 | 未ACK不能更新、错误base／结果种类和未选择能力的delta硬拒绝；旧完整owner保留。只offer未select的客户端继续checkpoint，不因能力被广播而自动启用 |

24的初始Backend筛选正则未匹配测试，保留`no tests to run`，不记作Backend证据；最终整仓检查另执行真实`TestPSMuxCandidateBackendOnOwnedUnixPTY`，实际结果如下节。

## 完整门禁与构建

31普通265.169s／race295.306s均退出0，各3112 pass／2个Windows条件skip、1344顶层pass，23个测试包通过、4个无测试包。两项skip为`TestWindowsLaunchEnvironmentAndScriptBoundary`和`TestWindowsCommandPATHEXTOrderAndMissingPATH`。vet2.538s、module verify2.301s通过；969个Go/module输入和35个冻结native角色的before／after完全一致，不把普通和race计数相加。

整仓确实执行并通过`TestPSMuxCandidateBackendOnOwnedUnixPTY`，补齐24错误筛选正则遗漏的Backend证据。主要候选／session／copy／wheel／notify及新LINE角色共享本轮冻结注册产物，正常runtime单独构建；其他故障角色沿既有冻结来源，不能把35角色都称新编译。

33校验111个自有Rust模块（最大482物理行）、两个最终prepared tree各220个来源文件、patch／模块与仓库摘要一致，Cargo.lock未变。Go／Python／PowerShell500行与catalog339结构检查通过，catalog未执行产品测试。正常源和私有注册源使用独立Cargo target，正常入口不注册／广播v2的原门禁在整仓通过。

正常psmux Windows release交叉构建5m19s，9922560B，PE AMD64，SHA256 `4cbbd6e131e36b77e1bb513d0b5d051c64182b6a68c9463f32084f6b88b1d183`。32四个Go Windows目标asd／asd-fixture／asd-launch／asd-pet构建通过，完整大小／摘要见manifest；asd.exe27536896B，SHA256 `271f3b7f980bc7b65b0ea778458c20fdcee5f1e9d62b832b557218f16c09b7ea`。以上来自记录的未提交源码，不是Windows执行、runtime全包或发行验收。

34测试后只读精确28个冻结映像路径审计0匹配，没有读取argv或执行清理；不等同完整OS子进程／WindowsPID/FILETIME生命周期验收。原Windows实机纯闲置故障仍未复现，不因本地通过关闭。

## Rust测试入口与来源

25／26原`cargo test --bin psmux`在编译阶段失败：固定源ZIP只有108个文件，缺types.rs引用的上游`tests-rs/test_pr267_backpressure_proof.rs`等；不改生产文件或补空测试绕过。

29／30另建隔离bin入口，仅引入prepared原始`transport_memory/capture_text/wire_record/frame_text/snapshot/snapshot_memory/transport_view`及其原测试，未替换函数、未引入类型替身，原源码及Cargo.lock保持；34项实际模块测试串行通过，含新增已ACK基线／epoch完整回退和exact容量／超写拒绝。它不是完整psmux上游测试通过，原失败保留。原生服务编译及真实PTY证据独立列出。

仍使用原固定源ZIP SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`及原compact来源。新增实现独立编写，既有MIT声明保留，没有复制iTerm2/tmux实现、升级依赖或开启未验证协议。

## 剩余完成条件

- C：有限resync、旧／重复seq恢复和完整故障矩阵仍未接通；当前错误基线终止该连接、保留只读末帧。不是整个C或最终传输方案完成。
- 当前仍生成完整编码并做完整客户端重组；不以流量减少宣称CPU／分配／TUI反馈优化。A/B物理堆、RSS、OS资源、1/5会话、慢Main／native／host及完整公平性仍待验。
- Windows只有交叉构建。原生ConPTY、键鼠／IME／粘贴、宿主滚动条、普通shell从未进Agent与Agent退出后分别8小时闲置、portable/profile和新旧升级回退均未验收，不能称Windows timeout／freeze已修。

无推送／发布或用户安装更新；catalog339设计状态保持。
