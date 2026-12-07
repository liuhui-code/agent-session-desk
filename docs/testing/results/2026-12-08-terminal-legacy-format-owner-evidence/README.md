# Legacy 格式 owner：角色与复跑

工作根`/private/tmp/asd-v2-legacy-format-owner-20261208`。gzip mtime=0，[index.json](index.json)含压缩前后大小／SHA256。只有公开fixture与结构计数，无用户终端、表单、认证、clipboard或环境内容；二进制不入库。

| 编号 | 角色／结论边界 |
| --- | --- |
| 01 | 真实普通CLI、后台pane、700ms helper令兄弟capture=712759µs的RED；250ms门槛未改 |
| 02–10 | green1中间准备／原测试恢复／native与Windows测试目标／实际debug和focused／full；不等同最终源 |
| 11–14 | 最终286成员基础树、显式无钩子candidate、上游测试恢复和native完整测试目标 |
| 15／16 | 构建调度早于准备完成：15未找到manifest所以未编译；16中止，不作产物证据 |
| 18／19 | 先完整验证source manifest后才开始的正式native／Windows优化构建，独立记录，不沿用不明中间产物 |
| 20／23 | 初版matrix误把CLI前缀重写和强制Unix目录枚举当统一后端结果；23按准确CLI／AUTH角色复验 |
| 21／22／24 | 最终focused 25项、全4955项及精确失败集合；4858／96／1、无新增失败，原失败未豁免 |
| 25／29 | 优化runtime 13顶层×5=65，加50子场景，总115通过；真实CLI／4 CONTROL／64KiB paste及原回归 |
| 26 | 最终产品代码Go／race／vet／module／500行／339目录／10准备器检查；新增native测试在25真实执行 |
| 27 | 最终完整Windows Main测试目标no-run交叉构建；未执行Windows |
| 28 | 新／Alpha5 runtime和历史／当前Go client实际3轮互通／回退，同原pane；不是Windows包验证 |
| 30／31 | 旧pin拒绝新exe的RED，显式验收pin更新后backend包／三文件hash／实际Unix candidate与OpenTerminal GREEN |
| 32–34 | 所有构建／其他检查结束后的安静20资源子场景、原5轮／尺寸／样式／预算与分位数 |
| 35 | 相同产品代码追加5轮AUTH无-p后端错误回复；不是CLI无-p显示／exit-code证明，不重计25顶层数 |
| 36–39 | 三类源manifest、产物／DLL摘要、500行及两只精确private image的PID／comm匹配0；无参数／环境读取或信号，不作整棵子树／Windows清理证明 |
| 40／41 | 干净代码提交0a989534的普通／验收8程序Windows cross-build，逐个vcs.modified=false；14文件配对材料与286源成员摘要，不是原生安装验收 |
| 42／43 | 新profile对旧runtime目录的预期hash拒绝；负例exit1且验证具体SHA-256错误，没有忽略实际门禁失败 |

固定输入／许可沿前轮：source ZIP SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`；MIT上游`20aa1d7254ee93f64dafa059ef89341d9767470a` tests tar SHA256 `1eec5930cf878ee543488400c4038becded815cee3f7c63b47528b34b9805844`。Go1.27.4、Rust1.95.0、Python3.9及原离线依赖；本轮未改锁／版本／checksum或上游断言。

用全新私有HOME／registry／空配置准备并逐项等待完成，生产／候选／恢复测试树不能混用：

```sh
python3 -B tools/experiments/psmux-transport-v2/prepare.py --archive FIXED.zip --destination PREPARED
python3 -B tools/experiments/psmux-transport-v2/prepare_candidate_runtime.py --source PREPARED/psmux-alpha.1 --destination CANDIDATE
python3 -B tools/experiments/psmux-transport-v2/prepare_upstream_tests.py --source PREPARED/psmux-alpha.1 --base FIXED.zip --archive UPSTREAM.tar.gz --destination TESTS --adapt-for-asd
cargo test --offline --locked --manifest-path TESTS/psmux-alpha.1/Cargo.toml --bin psmux --no-run --message-format=json
cargo build --offline --locked --release --manifest-path CANDIDATE/psmux-alpha.1/Cargo.toml --bin psmux
cargo xwin build --offline --locked --release --target x86_64-pc-windows-msvc --manifest-path CANDIDATE/psmux-alpha.1/Cargo.toml --bin psmux
```

`run_tests.py.gz`冻结test image，隔离环境、单线程、60／900s上限并拒绝零项。focused过滤`legacy_format::`、`control_command::`、`format_expansion::`、`format_context::tests`；空filter跑全套。`make_patch.py.gz`为补丁生成审计，prepare不需执行它。

清除全部继承ASD变量，25将当前native release分别设为`ASD_LEGACY_FORMAT_BACKEND`、`ASD_LEGACY_PASTE_BACKEND`、`ASD_CHECKED_FORMAT_BACKEND`、`ASD_CONTROL_SHELL_BACKEND`、`ASD_FORMAT_JOBS_BACKEND`、`ASD_CONTROL_FORMAT_BACKEND`，运行：

```sh
go test -json ./internal/terminal -run '^(TestLegacyCLIFormat|TestLegacyFormatsCoexist|TestLegacyPersistentMaximumPaste|TestControlChecked|TestNativeChecked|TestNativeFormatHandoff|TestControlShellFormat|TestControlFormatJobs|TestControlFormatRefusal)' -count=5
```

35只设`ASD_LEGACY_FORMAT_BACKEND`，`TestLegacyFormatsCoexistWithFourControlClientsAndRefuseWholeFailures`五轮。session矩阵走实际AUTH后端，强制Unix环境的Windows式registry文件名不支持该CLI目录枚举；其余五类和慢格式走实际CLI。没有忽略一次目录枚举失败后将它算CLI通过。set-buffer无-w，不调用系统clipboard。

28设置新native为`ASD_V2_FIXED_RUNTIME`、已冻结Alpha5 native为`ASD_V2_ALPHA5_RUNTIME`、旧Go probe为`ASD_V2_HISTORICAL_GO_CLIENT`，执行`TestFixedRuntimeWithHistoricalAndCurrentGoClients`三轮。31显式tag`transportv2runtime`，新native设`ASD_V2_CANDIDATE_BACKEND`、匹配三文件Windows目录设`ASD_V2_FIXED_RUNTIME_DIRECTORY`，执行完整backend包。

32将新native设`ASD_V2_LINE_BACKEND`，三个round变量`ASD_V2_RESOURCE_ROUNDS`／`ASD_V2_STARTUP_ROUNDS`／`ASD_V2_SLOW_SOCKET_ROUNDS`均5，准确选择`TestNativeLineResourceAndFairnessProbe`、`TestNativeWholeViewStartupResourceProbe`、`TestNativeKernelBackpressureKeepsSiblingClientResponsive`。必须非零执行且不与构建／其他探针并行；`summarize_resources.py.gz`校验10 normal、5 slow及15 RSS阶段和原阈值。

普通默认未切。CLI list-sessions前端500ms／忽略read错误、raw checked、内部／动态格式、剩余producer和Windows整包升级回退／真实交互／8小时闲置保持待办；不把后端owner结果泛化到它们。
