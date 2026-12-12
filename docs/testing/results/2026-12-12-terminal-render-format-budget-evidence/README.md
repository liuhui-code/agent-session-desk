# §6.24 可复跑证据

[结论与限制](../2026-12-12-terminal-render-format-budget.md)。代码提交`bd165abe4a9a3eff70f0d3de161d440e95e75d1a`；125个gzip文件、解压前后字节数／SHA256见[index.json](index.json)。只含公开合成夹具、结构数据、构建／测试输出、源码manifest及本轮脚本，无用户终端正文、输入、凭据或日常安装数据。不保存二进制；测试binary指纹在`20`，配套runtime／Go材料在`67/89/92/93`。

- `01–11`：status原路径RED／GREEN；`03`编译类型推断失败与`07`确定的1048576B业务RED分开。
- `12–16`：Tab RED／GREEN；`13`sandbox监听器拒绝与`15`真实2097330B RED分开，`16`六项新回归和原9项异步路径。
- `17/19`：完整Rust及与上轮同名95失败的对照；不能把exit101称为全套通过。
- `18`：构建source root参数错误的说明，终态成功之前未冻结产物。
- `21/22`：无fault release真实AUTH／PTY／Main，19项各3轮、138个含子项pass；计时范围与含CLI/纯checkpoint区别见报告。
- `62–69/76–77/87–90`：最终生产／恢复测试source逐文件对应、release及Windows no-run、准确artifact指纹／fresh核验、精确私有image审计；不是Windows执行。
- `70`：Go、race、vet、module、source500、catalog及准备器。
- `74/75`：历史/当前Go×新旧runtime、显式普通OpenTerminal profile。
- `80–86`：其他本轮owned构建／测试已终态后的原五轮资源、停读TCP与正常/100ms慢sink表单。
- `92/93`：干净产品提交的ordinary／acceptance各四个Windows Go程序，vcs.modified=false；306成员source ZIP、manifest、MIT及三文件runtime。14份本地配套材料，不是默认portable／更新回退验收。

校验所有压缩及原文：

```python
import gzip, hashlib, json
from pathlib import Path
root = Path('docs/testing/results/2026-12-12-terminal-render-format-budget-evidence')
for row in json.loads((root / 'index.json').read_text()):
    packed = (root / row['file']).read_bytes()
    raw = gzip.decompress(packed)
    assert len(packed) == row['gzip_bytes']
    assert hashlib.sha256(packed).hexdigest() == row['gzip_sha256']
    assert len(raw) == row['raw_bytes']
    assert hashlib.sha256(raw).hexdigest() == row['raw_sha256']
```

复跑使用报告中的固定release archive、MIT upstream archive及原Cargo.lock；不能用master或系统其他runtime替换。仓库`prepare.py`→`prepare_upstream_tests.py --adapt-for-asd`→`cargo test --offline --locked --bin psmux --no-run --message-format=json`，再运行编译出的确切binary，`asd_internal_`和`tests_render_path_async_format`过滤器各`--test-threads=1`。脚本`phase.py/run_tests.py`保存完整实跑命令、hermetic HOME／registry及零测试拒绝；路径按新的私有temp目录调整，不复用用户registry。原native监听器／PTY需本地测试执行权限。

实际runtime须用`prepare_candidate_runtime.py`在新目录生成、不加fault／spy；编译完成且build-finished=true才冻结。Go私有回归使用`ASD_RENDER_BUDGET_BACKEND`及原相关显式变量（`run_native_first.py`列全），`go test -json ./internal/terminal -run '^(TestNativeInternalDecorationRefusalPreservesOriginalPane|TestNativeBackgroundHelpersReserveForegroundCapacity)$' -count=3`。资源仍用`run_resources.py`原5轮／原8和16MiB门槛，其他owned构建／测试终态后单独运行；不能将本地TCP／PTY与合成慢sink当Windows Console、8小时闲置或真实Agent验收。
