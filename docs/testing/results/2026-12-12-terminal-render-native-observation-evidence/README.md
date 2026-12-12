# §6.25 可复跑证据

[结论、范围与未验项](../2026-12-12-terminal-render-native-observation.md)。产品提交`5cb2b3da058f048e217d1cf8f27f3fa02227ad79`；177份gzip及原文／压缩两层字节数、SHA256见[index.json](index.json)。只含公开合成夹具、结构日志、构建／测试记录、manifest及本轮脚本。无用户终端正文、Agent表单、输入内容或凭据；真实PTY用私有临时HOME／registry／普通shell。测试binary不提交，指纹见`91`。

- `01/02`：原真实status helper在仅测试编译的Unix stub原生边界等待406403µs；不是Windows API执行。
- `03`：首轮编译类型／字段／捕获错误，不能当业务RED；`05/06`初始GREEN，`07/08`生命周期，`09/10`双慢pane与两项真实前台格式RPC。
- `11/12`：耗尽原work后仍可进行native观察的RED；`14/15`缓存命中计步及直接stamp核对GREEN。没有提高WORK／内存上限。
- `18/19-initial`：09源码的首轮完整4931／95／1；`17/19`：25最终源码4932／95／1，同95项失败、无新增／消失。不称全套绿色。
- `21/22`：首轮无fault runtime真实OSC／PTY投递失败，结构诊断status匹配23B、Tab0B；`25/26`接通changed→meta_dirty，最终13项内部、原native4及render9通过。
- `23/24/67`：最终无fault native／Windows release及冻存摘要；`63/64`是09初轮产物，不是最终。`62/90`309生产成员、200 owned模块、1719恢复测试的逐项来源与SHA；固定MIT上游／release archive／lock未换。
- `73-native-final`：最终正常release真实AUTH／PTY／Main，20项各三轮141通过。新观察探针用v2 scope＋legacy注入核对原shell；同组另有真实v2 SubmitText，不能把所有阶段混称同一路输入。
- `74/75`：历史/当前Go×新旧runtime9项、显式普通OpenTerminal profile78项；不是ordinary默认或Windows实机。
- `76/77`：Windows Main／portable-pty lib no-run；`87–89`准确源Cargo fresh及冻结摘要核验。
- `70`：Go/race、vet、module、源500、catalog339结构及准备器12项。
- `80–86`：其他本轮owned构建／功能测试已终态后的原5轮资源及实际Go renderer/form；普通输入尾部高于上一轮，逐轮`84`保留，没有用重跑抹去或无证据归因。
- `69`：11个精确私有image只读审计无匹配，不是完整shell树或用户环境审计。
- `92/93`：干净产品提交ordinary／acceptance各四个Windows Go程序，vcs.modified=false；三文件runtime、309成员确定性source ZIP／manifest、MIT共14份本地材料。不是默认portable、安装／更新回退验收。

所有压缩／原文校验：

```python
import gzip, hashlib, json
from pathlib import Path
root = Path('docs/testing/results/2026-12-12-terminal-render-native-observation-evidence')
for row in json.loads((root / 'index.json').read_text()):
    data = (root / row['file']).read_bytes()
    raw = gzip.decompress(data)
    assert len(data) == row['gzip_bytes']
    assert hashlib.sha256(data).hexdigest() == row['gzip_sha256']
    assert len(raw) == row['raw_bytes']
    assert hashlib.sha256(raw).hexdigest() == row['raw_sha256']
```

复跑用报告中的固定source archive、MIT upstream archive及原Cargo.lock；不能换master、系统其他psmux或修改测试上限。仓库`prepare.py`→`prepare_upstream_tests.py --adapt-for-asd`→`cargo test --offline --locked --bin psmux --no-run --message-format=json`，等待build-finished成功后冻结准确binary；运行`asd_internal_`、`format_native::tests`、`tests_render_path_async_format`各`--test-threads=1`。脚本`phase.py/run_tests.py`保存实跑命令和隔离环境，零测试拒绝。路径改为新的私有temp目录，原有目的目录拒绝重用；本地监听器／PTY需要测试权限。

native延迟钩子仅`cfg(test) && !windows`，固定公开假PID，不由环境开启、不能注入发布runtime。它不等价于真实Windows handle／console API。无fault release另由`prepare_candidate_runtime.py`准备，原AUTH、OS clipboard／native路径保留；完整Cargo终态后才冻结，显式pin与三文件bundle必须匹配。

Go真实观察复跑：只在私有runtime设`ASD_RENDER_NATIVE_BACKEND`，运行`go test -json ./internal/terminal -run '^TestNativeInternalObservationsFollowOriginalPane$' -count=3`；完整20项及变量在`run_native_first.py`。`run_resources.py`仍使用原5轮／8和16MiB门槛，其他owned构建／测试全终态后单独运行；`run_host.py`为191×69、正常及100ms sink各5轮。Unix PTY、手动Main RPC、合成延迟、交叉构建、实际Windows与8小时闲置证据分开，不相互代证。普通默认仍未启用。
