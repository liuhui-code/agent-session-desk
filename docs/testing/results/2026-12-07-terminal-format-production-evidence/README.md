# CONTROL 格式预算证据与复跑

私有工作根`/private/tmp/asd-v2-format-budget-20261207`；不含用户终端、表单、认证或进程参数。原始文本gzip使用mtime=0，index保留解压前后摘要。中间构建与最终构建分角色；日志中的失败不改写为通过。

| 记录 | 意义 |
| --- | --- |
| 04／05 | 首个padding RED，单次申请1,048,576B |
| 11／12 | 原数字精度panic；15实际CONTROL使Main退出 |
| 21 | 中间实现保住Main但把错误转义为成功，保留失败 |
| 26 | 命令代次修复后实际错误／数据冲突三轮通过 |
| 29／30 | Root大分配RED，writer及代次回归分开记录 |
| 35／36 | 64层间接递归RED |
| 39／40 | 96,015B loop join RED |
| 44／45 | 聚合GREEN |
| 46／48 | writer误留76,100B临时额度RED |
| 49／50 | 容量修复已通过；测试误把原trim的`x`预期为空格，未称整组绿 |
| 52／53 | 有限glob工作RED；修正原trim预期后的writer GREEN |
| 56／57 | 累计工作预算GREEN |
| 58–64 | 最终普通258成员／候选两入口／恢复原始测试／无钩子构建与定向回归 |
| 65 | 最终真实CONTROL完整错误、正常命令及原shell输入五轮 |
| 66／73 | 完整Rust 4,822／91／1，无新增失败；原计时失败一项本次未复现 |
| 51／77／82 | Go普通和race各2,939通过、203skip，显式native另列 |
| 83–91 | release／Windows候选与实际bundle、双pane五轮、178通过／17skip矩阵及普通OpenTerminal |
| 94 | 干净b627cfef的两profile八份Windows交叉构建，全部modified=false |
| 95–97 | 独立20资源子场景／15,000输入、RSS及关闭容量，原预算不变 |
| 98–100 | Windows backend验收程序仅构建、本地材料和私有精确映像审计 |
| 101 | Windows完整Rust Main测试目标交叉构建通过，没有执行 |

02重复定义已有test allocator、10错误cwd、18借用生命周期编译失败、41生成器引号失败后误编译旧源、43聚合闭包生成错误、47在编译完成前读取artifact，均是保留的夹具／实施过程失败，不作产品RED。观察器最终复用已有allocator，产品未替换allocator。手工overlay测试树不是最终source；58／59重新正式准备后才执行64／66。

## 复跑最终候选

采用主报告固定Go 1.27.4、Rust 1.95.0和精确两个归档摘要。运行前隔离HOME／registry、空配置、`PSMUX_NO_WARM=1`；删除继承的`ASD_*`测试变量，按各角色显式设置，不指向正在使用的runtime。

```sh
python3 -B tools/experiments/psmux-transport-v2/prepare.py \
  --archive /isolated/fixed-source.zip --destination /isolated/normal
python3 -B tools/experiments/psmux-transport-v2/prepare_upstream_tests.py \
  --source /isolated/normal/psmux-alpha.1 --base /isolated/fixed-source.zip \
  --archive /isolated/upstream-20aa.tar.gz --destination /isolated/tests --adapt-for-asd
python3 -B tools/experiments/psmux-transport-v2/prepare_candidate_runtime.py \
  --source /isolated/normal/psmux-alpha.1 --destination /isolated/candidate
```

在tests目录以`CARGO_INCREMENTAL=0 cargo test --offline --locked --bin psmux --no-run --message-format=json`构建，留存`run_tests.py`接收该JSONL及输出标签、过滤器；使用`asd_control_format_`、`asd_control_dynamic_`、`control_command::tests`、`wire_json::tests`，空过滤器执行完整套件，不剔除原91／92失败。每次正式构建后冻结artifact，再改其他角色的source。

在candidate目录锁定依赖构建，保留`psmux`basename，冻结无故障钩子产物后：

```sh
ASD_CONTROL_FORMAT_BACKEND=/isolated/frozen/psmux \
  go test ./internal/terminal -run '^TestControlFormatRefusalPreservesOriginalPaneAndCommandConnection$' -count=5 -v
```

慢native另用`prepare_resize_fault.py`正式准备，仍调用原API，仅原后台pane一次等待900ms；设置`ASD_V2_RESIZE_FAIR_BACKEND`运行`TestV2SlowBackgroundResizeKeepsSiblingCaptureAndInputResponsive -count=5`。不要把夹具产物当release／RSS证据或原生Windows。

Windows交叉构建、运行时三文件摘要与program-only跨runtime拒绝不代替原生portable更新／回退或8小时闲置。完整同步`#()`、其他producer／getter／native公平性仍未完成，普通默认保持关闭；详见主报告。
