# ADR-0097 §6.26 可复跑证据

[结论、覆盖与未验项](../2026-12-12-terminal-preview-budget.md)。产品提交`c626f7a7425c62ac8088b7372c512316116995ac`；118份gzip的原文／压缩两层字节数与SHA256见[index.json](index.json)。仅公开合成fixture、结构日志、构建／测试记录、manifest和本轮脚本；不含用户终端内容、Agent输入／表单或凭据。binary不提交，指纹见`91`。

- `01/02`：提取原PreviewState生产函数，大padding最大单次分配2097444B的RED；`03/04`预算GREEN，256B。
- `05/06`：实际原LayoutJson producer的parser被持有400ms，Main等407113µs；`07/08`忙拒绝后33µs，锁释放后同pane恢复，7新增／5原preview／13内部回归通过。不是Windows API探针。
- `18-initial-73`：首次真实后端141通过、3失败，均在Unicode种子且未走preview。`10`及`11/12`对照前后固定runtime的同一LANG=C shell：字面Unicode经-l／-H未出现公开标记，ASCII printf转义产生真实Unicode。它不是preview新增回归，精确原因仍开放；没有更改产品输入。
- `17/19`：完整Rust4939通过／95失败／1忽略；与上一轮逐名同95失败，不称全套绿色。
- `23/24/67`：无fault native／Windows release与冻存摘要；`62/90`312生产成员、203 owned模块、1722恢复测试来源；固定release、MIT upstream和lock未换。`87–89`准确源Cargo fresh及同摘要。
- `73-native-final`：21项top-level各三轮，含子项144通过；实际辅助预览、大padding空装饰／恢复、Unicode rows、原v2 checkpoint与SubmitText／shell PID保护。
- `74/75`：历史／当前Go×新旧runtime9通过、显式普通OpenTerminal profile78通过；不是ordinary默认或Windows实机。
- `76/77`：Windows Main与portable-pty测试no-run，仅编译。
- `70`：Go/race各2939通过／235跳过／0失败、vet、module、源500、catalog339和prepare12。
- `80–86`：本轮其他owned构建／功能测试终态后的原5轮资源、慢TCP及实际Go renderer/form；正常输入最大值16.9ms高于上轮，保留而不重跑消掉；OS RSS不写归零。
- `69`：6个精确私有image只读审计零匹配，不是完整shell树或用户环境审计。
- `92/93`：干净产品提交ordinary／acceptance各四个Windows Go程序、vcs.modified=false；三文件runtime、312成员确定性source ZIP／manifest与MIT共14份本地材料。不是portable正式包、原生升级回退验收。

两层摘要校验：

```python
import gzip, hashlib, json
from pathlib import Path
root = Path('docs/testing/results/2026-12-12-terminal-preview-budget-evidence')
for row in json.loads((root / 'index.json').read_text()):
    data = (root / row['file']).read_bytes()
    raw = gzip.decompress(data)
    assert len(data) == row['gzip_bytes']
    assert hashlib.sha256(data).hexdigest() == row['gzip_sha256']
    assert len(raw) == row['raw_bytes']
    assert hashlib.sha256(raw).hexdigest() == row['raw_sha256']
```

复跑固定Go1.27.4／Rust1.95和报告中的release／upstream archives／Cargo.lock；不能改为master、日常psmux或提高上限。准备器→恢复原测试并`--adapt-for-asd`→cargo no-run，成功终态后冻结准确binary，再以`--test-threads=1`运行`asd_preview_`、`tests_preview_window_state`、`asd_internal_`；完整Rust逐名对照上一轮报告的最终95失败。`phase.py/run_tests.py`保存实跑命令，零测试拒绝；临时目录及toolchain路径需替换为本机新隔离目录，原目的目录拒绝复用。

真实preview复跑只向私有runtime设`ASD_PREVIEW_BUDGET_BACKEND`，运行`go test -json ./internal/terminal -run '^TestNativeWindowPreviewKeepsBoundedStylesSchemaAndOriginalPane$' -count=3`。完整21项和env在`run_native_first.py`；兼容在`run_compat.py`。`run_resources.py`沿原5轮、8／16MiB门槛，在其他owned工作全终态后单独运行；随后`run_host.py`191×69普通／100ms sink各5轮。本地PTY需测试权限，不可指向用户日常会话。

原typed layout构建、其他Main native／内部search／tree与长期状态计费仍未由这一步签收。默认selector保持false；Windows整包升级回退、实体交互／慢宿主及8小时原shell闲置独立待验。Unix、替身、交叉构建、真实Windows证据不能互相代用。
