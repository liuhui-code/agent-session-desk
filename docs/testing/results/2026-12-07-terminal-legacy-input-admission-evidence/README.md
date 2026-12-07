# legacy输入准入：角色、失败和复跑

工作根`/private/tmp/asd-v2-legacy-admission-20261207`，格式子进程诊断单列`/private/tmp/asd-v2-shell-jobs-20261207`。gzip使用mtime=0，index核对解压前后SHA256。仅公开合成数据及结构计数，无用户终端、认证、输入或表单。源与产物分角色，不将overlay树冒充最终source。

| legacy编号 | 实际含义 |
| --- | --- |
| 01／02 | 首次过滤执行零项，不能计通过；随后补原合同文件注册，驱动拒绝零项 |
| 03／04 | 真正legacy无tracker payload预算RED；原6项合同另列 |
| 05／06 | 全部数据进入共享预算GREEN |
| 07 | 夹具参数类型编译错误，不作产品RED |
| 08／09 | 实际Main paste已有65,600B未闭合前缀RED |
| 10／11／17 | 整次预付GREEN，v2 reservation和在途ticket兼容 |
| 19／20 | 直接InjectPaste工作区漏计RED，只有4,168B保留 |
| 24／32 | 正式准备source的工作区、资源和Main回归GREEN |
| 33／34 | 原完整Rust新增5失败的原始记录，未改写／删除 |
| 35／36 | 修复200,000B误限，原取消／退休测试恢复通过 |
| 40／41 | 原大输入量拒绝／恢复和合法边界回归 |
| 42／45 | 原100,000B突发新增失败，不能归为超预算输入 |
| 49／50 | 阻塞native sink后确定性100×1024B突发RED |
| 51／52 | 有界生产者合并GREEN；原100,000B字节精确及注入FIFO不缩量 |
| 53／58 | 最终原始Rust 4,830／96／1；新增4个超预算无界接受预期保持失败 |
| 60–62／69／71 | 无钩子release与Windows交叉构建、隔离900ms resize夹具，分角色冻结 |
| 63／64／74 | 最终Go普通／race各2,939通过、205skip |
| 70 | 最大64KiB legacy Unicode／CRLF真实PTY，五轮10场景 |
| 72–76／79 | 实际bundle／升级边界、179通过／17skip矩阵、普通OpenTerminal显式profile |
| 77／78 | Windows完整Rust Main和Go backend测试目标仅交叉构建 |
| 80–84 | 编译结束后的双pane五轮与原20资源子场景；所有最大值／RSS保留 |
| 87–90 | 本地59689baa提交，干净源码两profile八程序、材料及精确映像审计 |

shell诊断01／02错误地把CONTROL echo也计入结果次数，属夹具错误；03先复现约714ms共享Main阻塞，04用计算标记排除shell回显伪证，约706ms仍为RED。没有用无输出判断Agent阻塞；不是Windows现场或纯闲置已修证明。

## 复跑

工具链Go1.27.4、Rust1.95.0，固定源及测试归档摘要见主报告。先隔离HOME／registry／空配置、`PSMUX_NO_WARM=1`并清除继承的`ASD_*`故障变量；不要指向日常runtime。

```sh
python3 -B tools/experiments/psmux-transport-v2/prepare.py \
  --archive /isolated/fixed-source.zip --destination /isolated/normal
python3 -B tools/experiments/psmux-transport-v2/prepare_upstream_tests.py \
  --source /isolated/normal/psmux-alpha.1 --base /isolated/fixed-source.zip \
  --archive /isolated/upstream-20aa.tar.gz --destination /isolated/tests --adapt-for-asd
python3 -B tools/experiments/psmux-transport-v2/prepare_candidate_runtime.py \
  --source /isolated/normal/psmux-alpha.1 --destination /isolated/candidate
```

tests目录用`CARGO_INCREMENTAL=0 cargo test --offline --locked --bin psmux --no-run --message-format=json`构建。留存驱动读取该JSONL，复制固定二进制后串行运行`native_payload::`、`native_paste_budget::`、`asd_legacy_`、原`pane::tests_pane_writer_queue::burst_writes_survive_backpressure_and_arrive_complete`、原`pane::tests_inject_paste_queue::bytes_inject_bytes_arrive_in_order`；空过滤器运行完整原始Main套件，所有失败保留。

candidate锁定构建并冻结无钩子`psmux`后：

```sh
ASD_LEGACY_PASTE_BACKEND=/isolated/frozen/psmux \
  go test ./internal/terminal -run '^TestLegacyPersistentMaximumPasteKeepsOriginalShellAndExactBytes$' -count=5 -v
ASD_CONTROL_SHELL_BACKEND=/isolated/frozen/psmux \
  go test ./internal/terminal -run '^TestControlShellFormatDoesNotBlockSiblingPaneAndExecutesOnce$' -v
```

第二条仍是待修RED，不把默认skip当通过。原要求无界排入超预算大paste的测试仍保持原文、输入大小和失败记录；不能靠提高预算或过滤它们宣布完成。Windows整包／升级回退／真实键鼠／8小时闲置及普通默认均未签收。
