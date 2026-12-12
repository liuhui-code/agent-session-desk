# ADR-0097 §6.18：格式观察的原始证据

从`e614c072`接续。`index.json`记录每个原始文件及gzip的大小／SHA256；gzip mtime=0。不包含二进制、用户终端正文、认证材料或用户文件。所有终端样例为本轮隔离的公开合成数据。原工作目录为`/private/tmp/asd-v2-format-native-20261212`，不保证临时目录永久存在。

| 文件前缀 | 含义 |
| --- | --- |
| 01／02 | 仅加入真实解释器忙锁回归的RED构建及500.611ms失败 |
| 03–05／07 | scoped锁GREEN中间源、构建及恢复 |
| 06／08 | 后续首次复制RED，131072B先分配后拒绝 |
| 09–13／17 | 最终正常／candidate／恢复测试源及native、Windows优化构建 |
| 14／16 | 旧xwin缓存缺文件导致metadata请求DNS失败、复制现有固定缓存；不删除失败 |
| 15／18／19／39 | 17项针对性回归、结构测量、完整4880/95/1及与原95失败名称完全相同的对照 |
| 20–25 | 缺失临时Go模块／工具链源码的setup失败、固定模块恢复、Go官方同版本大小与摘要；24为Windows Main测试目标no-run |
| 26 | 恢复后的Go／race、vet、module、500行、339结构目录和10准备器实际结果 |
| 27／28 | 新原生夹具误计异步输出通知的失败、修正分类后的旧runtime通过；不是产品修复RED |
| 30／34–38 | 固定产物大小／摘要、291生产／1701恢复测试成员、相对前轮三个源文件变化、Cargo.lock不变 |
| 31–33 | 最终优化runtime的96项原生通过、9项新旧互通、78项显式profile backend通过 |
| 40／41 | 干净add777a7代码提交对应的8个Go Windows程序及14文件配对审查材料，源ZIP 291成员逐字节校验 |
| 42／43 | 42驱动误期望negative测试失败；43精确pin测试对旧bundle按预期拒绝，新bundle在33通过 |
| 44 | 四个精确私有镜像路径零匹配；无参数／环境／信号，不是整个进程树审计 |
| 45／46 | 最后一次原生OSC复验、兼容对照所用三个历史镜像的实际大小／摘要 |

## 复跑

先校验index中原始和gzip摘要，再将所需`.py.gz`解压到新的隔离工作目录。公开输入、固定commit／SHA和测试差异沿[实际报告](../2026-12-12-terminal-format-observation.md)及[前轮](../2026-12-08-terminal-sync-gate.md)。不得覆盖已有prepared目录。原归档若缺失，从Alpha6公开Release取得`psmux-source.zip`，核对固定SHA；上游测试tar必须是`20aa1d7254ee93f64dafa059ef89341d9767470a`及报告指定SHA，不用master。

```sh
python3 -B tools/experiments/psmux-transport-v2/prepare.py \
  --archive /isolated/fixed-source.zip --destination /isolated/final
python3 -B tools/experiments/psmux-transport-v2/prepare_candidate_runtime.py \
  --source /isolated/final/psmux-alpha.1 --destination /isolated/final-fixed
python3 -B tools/experiments/psmux-transport-v2/prepare_upstream_tests.py \
  --source /isolated/final/psmux-alpha.1 --base /isolated/fixed-source.zip \
  --archive /isolated/upstream-20aa.tar.gz --destination /isolated/final-tests --adapt-for-asd
CARGO_INCREMENTAL=0 CARGO_TARGET_DIR=/isolated/unit-target \
  cargo test --offline --locked --no-run --bin psmux \
  --manifest-path /isolated/final-tests/psmux-alpha.1/Cargo.toml --message-format=json \
  > /isolated/12-final-unit-build.jsonl 2> /isolated/12-final-unit-build.log
python3 /isolated/run_tests.py --nocapture 12-final-unit-build.jsonl observed \
  asd_control_current_path_busy_parser_returns_error_without_main_wait \
  asd_control_path_observation_admits_before_copy_even_when_trimmed
```

完整Rust跑同一冻结binary且filter为空字符串，保留exit101和95个已知失败；`compare.py`按名称对照前轮日志，不仅对比数量。驱动内前轮路径需指向从前轮证据恢复的baseline，不能制造空日志或以本轮替代旧基线。实际RED来自当时冻结的旧生产源＋新增测试；最终源不能冒称RED。

candidate优化构建后冻结为`bin/release/psmux`，Windows三个文件放到`bundle`并独立核对30的摘要。`run_native.py`保存14项×3轮、兼容及profile的完整命令；历史Go客户端与Alpha5原生runtime须按既有基线独立提供，路径在驱动中显式列出，不以当前版本替身。`run_repo_checks.py`要求完整Go1.27.4及go.mod/go.sum固定模块；本轮恢复缓存不变更依赖。

40/41使用干净提交，逐项查`vcs.revision`与`vcs.modified=false`。这是8程序＋三个runtime文件＋确定性源ZIP／manifest／MIT许可证的审查材料，普通程序仍有不同runtime合同，不是已验收portable或Windows更新。普通无标签默认、实机升级回退、真实Agent输入、慢宿主和8小时闲置仍开放。
