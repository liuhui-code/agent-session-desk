# CONTROL 格式作业：证据角色与复跑

工作根 `/private/tmp/asd-v2-format-jobs-20261208`。所有gzip mtime=0，[index.json](index.json)包含压缩前后字节和SHA256。只有公开夹具及结构计数，无用户终端、认证、剪贴板或表单内容；不归档二进制。构建输出中的源路径为隔离工作区，不是用户会话记录。

| 编号 | 角色／边界 |
| --- | --- |
| 00 | 原固定release双pane慢脚本RED，705597µs，250ms标准未改 |
| 01 | 原owner缺少detach API的编译RED |
| 02／03／07 | 中间接线错误及green2；不能替代最终源 |
| 04／05／06／09 | green3原生单元目标／实际debug／Windows完整单元目标交叉构建及18项过滤执行；不是Windows执行 |
| 08 | 原实际双pane探针三轮GREEN，不含后来增加的输入／独立控制断言 |
| 10-green3-full／18 | 全4945项及前轮精确失败集合对照；4848／96／1，无新增失败，门禁仍有失败 |
| 10-go-unit | 错误继承历史opt-in环境的中断运行，不作当前runtime或基础门禁证据 |
| 11／12／14／17／19 | 本轮夹具失败：helper参数格式展开、standalone服务器选择、把原命令描述误判为成功输出；完整保留 |
| 13／20 | debug中间功能及身份／busy回归GREEN |
| 15／16 | 无钩子feature16383显式候选native／Windows优化构建；Windows未执行 |
| 21 | 清除全部历史ASD环境后的Go／race／vet／module／limits／catalog／准备器门禁 |
| 22／23／24 | 准备器10项、finalprepare、所有282源文件与实际编译green3逐字节等价；仅manifest feature说明修正 |
| 25／26 | native优化构建5测试×5轮=25通过，完整语义／错误／身份与三个阶段延迟 |
| 27／28／29／30 | 安静的同条件20资源子场景与摘要；27错误第三filter未执行TCP，28准确filter单独补5轮，未将缺项算通过 |
| 31 | 显式验收profile下candidate和OpenTerminal各3轮；Unix adapter／endpoint夹具，不是无标签默认或Windows |
| 32／33 | 基础／实际候选／恢复上游测试源manifest及产物摘要；不混淆源角色 |
| 34／35 | 仅两只精确private image的PID／comm只读审计匹配0、最终500行检查；不读取参数／环境，不发信号，不作整棵子树或Windows证明 |
| 33-clean-go-build／33-buildinfo／36 | 本地代码提交99140bef干净树上，普通／验收各4个Windows Go程序交叉构建；逐个核对revision和vcs.modified=false。原runtime pin不变，不是配对新runtime的整包或Windows执行 |

固定输入：`fixed-source.zip` SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767`；上游 `20aa1d7254ee93f64dafa059ef89341d9767470a` test tar SHA256 `1eec5930cf878ee543488400c4038becded815cee3f7c63b47528b34b9805844`。沿既有离线缓存、Go1.27.4、Rust1.95.0，Python3.9即可；libc／windows-sys版本不变，根dependency边有意变化。完整manifest和lock摘要见主报告。

复跑先用全新临时目录，不操作用户runtime／registry／安装，依次执行：

```sh
python3 -B tools/experiments/psmux-transport-v2/prepare.py --archive FIXED.zip --destination PREPARED
python3 -B tools/experiments/psmux-transport-v2/prepare_upstream_tests.py --help
python3 -B tools/experiments/psmux-transport-v2/prepare_candidate_runtime.py --source PREPARED/psmux-alpha.1 --destination CANDIDATE
cargo build --offline --locked --release --manifest-path CANDIDATE/psmux-alpha.1/Cargo.toml --bin psmux
cargo xwin build --offline --locked --release --target x86_64-pc-windows-msvc --manifest-path CANDIDATE/psmux-alpha.1/Cargo.toml --bin psmux
```

上游测试恢复工具的固定输入和调用方式沿前轮报告，独立目标只增加原测试输入及已记录注册适配；不能替换生产源或断言。`run_tests.py.gz`保存隔离HOME／环境、单线程、60／900s上限和零测试拒绝的驱动，空filter执行全套；`make_patch.py.gz`仅为本轮补丁生成审计，复跑prepare无需执行它。

清除继承的全部 `ASD_*`，显式将新native release设为 `ASD_CONTROL_SHELL_BACKEND`、`ASD_FORMAT_JOBS_BACKEND`、`ASD_CONTROL_FORMAT_BACKEND`，执行：

```sh
go test -json ./internal/terminal -run '^(TestControlShellFormat|TestControlFormatJobs|TestControlFormatRefusal)' -count=5
```

资源先设新release为`ASD_V2_LINE_BACKEND`，`ASD_V2_RESOURCE_ROUNDS=5`、`ASD_V2_STARTUP_ROUNDS=5`运行`TestNativeLineResourceAndFairnessProbe`与`TestNativeWholeViewStartupResourceProbe`；完成后另以`ASD_V2_SLOW_SOCKET_ROUNDS=5`运行`TestNativeKernelBackpressureKeepsSiblingClientResponsive`。每类必须非零执行，保留20个子场景、原窗口／样式／阈值。不要与构建或其他探针并行。`summarize_resources.py.gz`验证10个normal、5个slow和15个RSS阶段记录及原阈值。

31显式设置`ASD_V2_CANDIDATE_BACKEND`为新native release，`go test -json -tags transportv2runtime ./internal/backend -run '^(TestPSMuxCandidateBackendOnOwnedUnixPTY|TestPSMuxOrdinaryOpenOnOwnedUnixPTY)$' -count=3`。Windows整包和物理交互未执行；本轮验收pin未更新，无标签默认仍关闭。
