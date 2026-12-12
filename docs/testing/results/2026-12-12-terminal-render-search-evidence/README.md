# ADR-0097 §6.27 可复跑证据

[结论、边界与未验项](../2026-12-12-terminal-render-search.md)。产品提交`8b03d30b24bd2094a0ff83865c328f90cba61011`；211份gzip的原文／压缩两层字节与SHA见[index.json](index.json)。仅公开合成fixture、结构日志、构建／测试、manifest及脚本；不含用户终端正文、Agent输入／form或凭据。测试binary不提交，指纹见`91`。

- `01/02`：实际内部provider的32768B模式最大单次分配2097152B却无预算失败；`03/04`复制／编译前拒绝0B。04另两项错误filter被零测试guard报125，不计通过。
- `05/06`：仅test编译的Unix真实搜索producer延迟400ms，Main408208µs；`07/08`共用观察调度后164µs。不是Windows API／用户现场。
- `09/10`：真实parser滚动、无PTY新输出，匹配行0→1却复用0；`11/12`scrollback及完成视口复核GREEN。
- `13/14`：wide continuation插假空格，邻接宽字符／组合字符漏匹配；`15/16`跳过占位文本、仍计格工作GREEN。
- `18/19-work-red`：耗尽work仍先分配1448B；`20/21`key复制／Regex前计步后sync／async均0B。11新增＋13原内部、provider6、preview5／budget7通过。
- `initial-17/19`：20源完整4950／95／1及逐名基线；initial native／Windows构建只属该源。`initial-73`147项当时只验marker0→1，不含消失，不能扩为完整清除通过。
- `25`：增加消失用例后，真实原shell的status0B而Tab仍1B，2s后失败；`26/27`独立producer证实cache已清却drain(0,false)。`28/29`原owner的一次性失效dirty和Main state/meta dirty修复，12新增＋13原内部及其他兼容通过，Main122µs；两项400ms搜索占用时两项实际前台RPC合计138µs。
- `17/19`：最终完整4951通过／95失败／1忽略，逐名同上轮95，无新增／移除。不是完整Rust绿色。
- `62/90`：最终315生产成员、206 owned模块、1725恢复测试逐项来源和SHA；initial源／manifest另存，不混为最终。固定release archive、MIT upstream和lock不变。
- `23/24/65/67/68`：最终无fault native／Windows release、冻存摘要和显式profile pin；`87–89`准确源Cargo fresh=true及同摘要。ConPTY／OpenConsole不换。
- `73-native-final`：最终22 top-level各三轮147通过，含真实出现／变行／消失、原PID的单次v2输入及checkpoint scope。首值三轮约1.02–1.04s，不等于Main122µs或物理键入延迟。
- `74/75`：历史／当前Go×新旧runtime9通过；显式普通OpenTerminal profile78通过，不是ordinary默认或Windows实机。
- `76/77`：Windows Main及portable-pty测试no-run，仅编译。
- `70`：Go／race各2939通过／236跳过／0失败，vet、modules、源500、339 catalog及prepare12通过。
- `80–86`：所有本轮owned构建／功能工作终态后的原5轮资源及正常／100ms慢sink、191×69真实Go renderer/form；普通基线未配置C，C压力另见定向worker／RPC，不能称完整组合矩阵。OS RSS未归零。
- `69`：14个精确私有image只读comm审计零匹配，不是完整shell树或用户环境审计。
- `92/93`：干净产品提交ordinary／acceptance各四个Windows Go程序、vcs.modified=false；三文件runtime、315成员确定性source ZIP／manifest与MIT共14份本地材料。不是portable正式包、原生升级回退或默认晋级验收。

两层摘要校验：

```python
import gzip, hashlib, json
from pathlib import Path
root = Path('docs/testing/results/2026-12-12-terminal-render-search-evidence')
for row in json.loads((root / 'index.json').read_text()):
    data = (root / row['file']).read_bytes()
    raw = gzip.decompress(data)
    assert len(data) == row['gzip_bytes']
    assert hashlib.sha256(data).hexdigest() == row['gzip_sha256']
    assert len(raw) == row['raw_bytes']
    assert hashlib.sha256(raw).hexdigest() == row['raw_sha256']
```

复跑固定Go1.27.4／Rust1.95和报告中的release／MIT upstream archives／Cargo.lock；不可换master、日常psmux或提高上限。仓库准备器→恢复原测试并`--adapt-for-asd`→cargo no-run，成功终态后冻结准确binary，再以`--test-threads=1`运行`asd_internal_`、`format_context::tests`、`tests_preview_window_state`、`asd_preview_`。完整Rust必须逐名比较上轮最终95失败；脚本`phase.py/run_tests.py/compare_rust.py`保留实跑方式，零测试拒绝。

真实搜索链复跑只向私有runtime设`ASD_RENDER_SEARCH_BACKEND`，运行`go test -json ./internal/terminal -run '^TestNativeInternalSearchFollowsActualScreenAndOriginalPane$' -count=3`。完整22项及env在`run_native_first.py`，兼容在`run_compat.py`。`run_resources.py`沿原5轮、8／16MiB门槛，在其他owned工作全终态后单独运行；随后`run_host.py`191×69普通／100ms sink各5轮。脚本临时／toolchain路径须替换为本机新隔离目录，原目的目录拒绝复用；本地监听器／PTY需测试权限，不能指向用户会话。

`render_search_probe`仅cfg(test)且非Windows、固定公开模式，无env开关或native输入／进程接口；正常release不含该延迟。源／控制流证明、本地VT／worker／PTY、交叉构建、实体Windows分别记录。其他typed layout／非Async legacy／native及长期状态预算尚开放；普通默认selector仍false。Windows整包升级回退、真实交互／慢宿主、8小时原shell闲置单列未验，不用本地材料代证。
