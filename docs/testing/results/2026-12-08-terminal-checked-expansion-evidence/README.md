# typed 展开：证据角色与复跑

工作根`/private/tmp/asd-v2-checked-expansion-20261208`，gzip mtime=0，[index.json](index.json)验证解压前后字节／SHA256。仅公开夹具与结构数据，无用户终端、表单、认证、环境内容或clipboard；不提交二进制。父代码`776cc571`，原固定版本和许可证保持。

| 编号 | 角色与边界 |
| --- | --- |
| 01／06 | 最初1MiB精度RED及cleanup失败；没有可归因的Main退出证据，不用来断言崩溃原因 |
| 02–11 | green1／green2准备、测试恢复、native／Windows单元目标、中间focused／full；最终源另列 |
| 12 | 缩小为9KiB padding的实际旧CONTROL／原生CLI RED，排除超大精度负载 |
| 13 | typed CONTROL通过，但CLI -F仍走另一路的实际失败，促成后续CLI修复 |
| 14–17 | green3修复CLI转发后的debug及原生GREEN；不是最终优化runtime |
| 18–27 | 最终283源文件／显式候选／恢复测试；native／Windows单元目标、双平台优化构建、最终focused及完整Rust |
| 21-repo | 增加no-server回归前的中间Go／race／其余门禁，不替代30 |
| 28 | 缺server的原生旧run-shell／if-shell本地副作用RED，两个公开标记均被写出 |
| 29／35 | 最终优化runtime十个顶层测试各5轮，加两个子场景，共60通过记录与阶段摘要；无fail／skip |
| 30 | 最终Go／race／vet／module／limits／catalog／10准备器检查；四个新增opt-in测试及原生场景在29实际运行 |
| 31 | 精确Rust失败集合对照：4851／96／1，较前轮4848／96／1新增0、消失0；不豁免既有失败 |
| 32 | 新／Alpha5 runtime与历史／当前client实际3轮；同原pane，Unix不是Windows |
| 33／34 | 旧验收pin拒绝新exe的RED；更新显式验收pin后完整backend包／bundle三文件校验／实际Unix candidate及OpenTerminal GREEN |
| 36–38 | 无构建／其他探针并行的同条件20资源场景及摘要，原5轮／窗口／样式／阈值 |
| 39／40 | 最终基础／候选／测试source manifest与runtime／DLL摘要，严格分角色 |
| 41／42 | 500行检查及两只精确private image只读PID／comm匹配0；不读参数／环境、不发信号，不作整棵子树／Windows清理证明 |
| 43／44 | 干净代码提交fe9cf0a5的8个Windows Go程序，vcs.modified=false；14文件配对材料、283源成员逐字节校验及摘要。不是Windows执行或已接受portable发布 |
| 45 | 新验收profile对旧runtime目录的预期hash拒绝，负例exit1，防止把换Go exe等同于升级runtime |

固定输入沿前轮：source ZIP SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`；上游`20aa1d7254ee93f64dafa059ef89341d9767470a` test tar SHA256 `1eec5930cf878ee543488400c4038becded815cee3f7c63b47528b34b9805844`。Go1.27.4、Rust1.95.0、Python3.9及既有离线依赖；本轮没有版本／checksum／lock变化。只适配test_set_option_control.rs内部请求及Ok包装，原断言保持；适配摘要见39-tests manifest。

复跑使用全新目录、私有HOME／registry／空配置，不使用用户runtime或安装。生产prepared树和测试恢复树不能混为一谈：

```sh
python3 -B tools/experiments/psmux-transport-v2/prepare.py --archive FIXED.zip --destination PREPARED
python3 -B tools/experiments/psmux-transport-v2/prepare_upstream_tests.py --source PREPARED/psmux-alpha.1 --base FIXED.zip --archive UPSTREAM.tar.gz --destination TESTS --adapt-for-asd
python3 -B tools/experiments/psmux-transport-v2/prepare_candidate_runtime.py --source PREPARED/psmux-alpha.1 --destination CANDIDATE
cargo test --offline --locked --manifest-path TESTS/psmux-alpha.1/Cargo.toml --bin psmux --no-run --message-format=json
cargo build --offline --locked --release --manifest-path CANDIDATE/psmux-alpha.1/Cargo.toml --bin psmux
cargo xwin build --offline --locked --release --target x86_64-pc-windows-msvc --manifest-path CANDIDATE/psmux-alpha.1/Cargo.toml --bin psmux
```

`run_tests.py.gz`提供冻结test image、隔离环境、60／900s上限、单线程及零测试拒绝；空filter全套执行。新模块filter `format_expansion::`，原fixture `tests_set_option_control`，还有`format_context::tests`／`control_command::`。`make_patch.py.gz`只作生成审计，prepare不依赖运行它。

清除所有继承的`ASD_*`，明确将新native release设为`ASD_CHECKED_FORMAT_BACKEND`、`ASD_CONTROL_SHELL_BACKEND`、`ASD_FORMAT_JOBS_BACKEND`、`ASD_CONTROL_FORMAT_BACKEND`，运行29的准确filter：

```sh
go test -json ./internal/terminal -run '^(TestControlChecked|TestNativeChecked|TestNativeFormatHandoff|TestControlShellFormat|TestControlFormatJobs|TestControlFormatRefusal)' -count=5
```

32分别设置新native为`ASD_V2_FIXED_RUNTIME`、已冻结Alpha5 native为`ASD_V2_ALPHA5_RUNTIME`、旧Go probe为`ASD_V2_HISTORICAL_GO_CLIENT`，运行`TestFixedRuntimeWithHistoricalAndCurrentGoClients`三轮。34显式tag `transportv2runtime`，新native设`ASD_V2_CANDIDATE_BACKEND`、新三文件Windows runtime目录设`ASD_V2_FIXED_RUNTIME_DIRECTORY`，运行完整backend包；文件校验不是执行Windows。

36将新native设`ASD_V2_LINE_BACKEND`，`ASD_V2_RESOURCE_ROUNDS=5`、`ASD_V2_STARTUP_ROUNDS=5`、`ASD_V2_SLOW_SOCKET_ROUNDS=5`，准确选择`TestNativeLineResourceAndFairnessProbe`、`TestNativeWholeViewStartupResourceProbe`、`TestNativeKernelBackpressureKeepsSiblingClientResponsive`。每类非零执行，保持原20场景；不要与构建／其他探针并行。`summarize_resources.py.gz`校验10个normal、5个slow及15个RSS阶段记录和原门槛。

普通无标签默认仍false。legacy异步／结果owner、动态格式／cache及其余producer、Windows整包升级回退／真实交互／8小时闲置均未完成；所有cross-build、合成与实际证据按表区分。
