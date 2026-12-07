# 格式Context边界原始证据

对应[报告](../2026-12-08-terminal-format-context.md)与ADR-0097 §6.11。全部是固定源码、隔离公开fixture及无AppState provider；没有读用户终端内容、调用Windows或操作用户会话／安装。index.json保留原始／gzip两份字节数和SHA256；gzip使用mtime=0。不要把这里的替身shell结果当作真实异步子进程／Main证据。

| 记录 | 角色 |
| --- | --- |
| 01 | 新泛型接口未接受旧&&mut AppState调用的编译失败，属于本轮问题 |
| 02／03 | 中间显式reborrow的格式／provider／CONTROL回归；5个过滤器均实际执行，部分重叠 |
| 04／07 | 正式final4准备／恢复源构建，6个过滤器合计212项执行通过 |
| 05 | 正式完整Rust Main Windows测试目标cross-build，未执行 |
| 06 | Go／race（23 packages cached）、vet、modules、500行、catalog及准备器检查 |
| 08／09 | 完整原Rust＋新合同：4844／96／1；与前轮失败名称无增减 |
| 10 | 正式272成员逐项校验、Cargo.lock／manifest和源码角色 |
| 11 | 完成后精确自有test image只读匹配0；不是完整子树或Windows清理证明 |

first／green1／final／final2／final3都是中间角色，正式使用final4与final4-tests；没有修改原Rust压力输入、忽略96项失败或手工覆盖最终测试树。普通runtime pin／default保持前轮，不把新source manifest配成既有已验证runtime。

## 复跑

用相同固定ZIP／原上游20aa归档，在全新隔离目录执行：

```sh
python3 tools/experiments/psmux-transport-v2/prepare.py \
  --archive /isolated/fixed-source.zip --destination /isolated/prepared
python3 tools/experiments/psmux-transport-v2/prepare_upstream_tests.py \
  --source /isolated/prepared/psmux-alpha.1 --base /isolated/fixed-source.zip \
  --archive /isolated/upstream-20aa.tar.gz --destination /isolated/tests --adapt-for-asd
```

Cargo.lock、依赖、原测试适配器和许可不变。使用`CARGO_INCREMENTAL=0 cargo test --offline --locked --bin psmux --no-run --message-format=json`构建测试目标；归档run_tests.py读JSONL后冻结binary、独立HOME／XDG／registry、单线程执行，并拒绝0项。

最终过滤器为`format_context::tests`、`format::tests`、`asd_control_`、`control_command::`、`native_payload::`、`native_paste_budget::`。空过滤器跑完整原套件；compare_rust.py按完整失败名和最终计数与前轮19-final-rust-full-0.log比较，而非只看总数。212与完整结果不相加。Win目标只使用`cargo xwin test --no-run`交叉构建，不替代原生测试。

本节只有本地AppState adapter接入；worker／Main RPC、真实脚本生命周期与身份复核均未接通，不能以绿色provider测试宣布同步RED修复、默认可用或Windows接受。
