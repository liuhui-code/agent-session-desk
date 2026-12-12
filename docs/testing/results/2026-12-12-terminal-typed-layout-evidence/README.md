# ADR-0097 §6.28 可复跑证据

[结论与未验项](../2026-12-12-terminal-typed-layout.md)。产品提交 `1185d23b4ae81f19b8032df3f7f61df1bc847c1b`；162份gzip的原文／压缩字节与SHA见[index.json](index.json)。仅公开合成fixture、结构日志、构建／测试、manifest和脚本，无用户终端正文、Agent输入、表单或凭据。测试binary不入库，指纹见91。

- `01/02`真实原typed生产入口：9MiB公开标题直接克隆9437184B且成功；`03/04`预付预算后拒绝、最大分配512B。
- `05/06`池仅余16384B仍复制32783B OSC8 URI且成功；`07/08`链接接同一Budget，拒绝前最大分配88B。
- `09/10`过小的新work政策误拒合法500×200组合字符；`11/12`依据固定VT32B/cell校准新工作计数至4MiB。原8MiB图／输出、32MiB池及2MiB完整wire帽未提高。
- `13/14`11新增、原preview7／schema5／内部25通过；191×69辅助copy布局2232972B与原逐字节相同，不能混为旧2238384B跨流样本。完整字段／URI／样式、嵌套owner、退款、panic、前置拒绝均有回归。
- `15`后台pane绑定target-mismatch；`16`resize未ACK新baseline的view-credit；两者均为压力前夹具错误，保留原保护。`18/20`四query饱和时第五条不是Main超时；`26`仅test overlay准确确认31B完整资源拒绝／421µs，预期失败不计绿色。
- `21`旧capture CLI在最终观察时非0、64B诊断未采正文，尚未确定其原因；`25`原v2 checkpoint完整确认20次输入、原Scope与完整布局，避免混同辅助观察失败与输入执行。
- `73-native-final`三个preview worker×8、99800格双pane、20输入／控制；23个top-level三遍150含subtest通过，无fail/skip；三轮输入max11291–20535µs、控制33178–59679µs。不是Windows实体延迟，也非所有Main同步批次已时间隔离。
- `17/19`完整Rust4962pass／95fail／1ignored，逐名与基线95相同，无新增／移除；不是全量绿色。
- `62/90`317生产成员／208 owned模块、1727恢复测试及fresh同源逐项核验。固定release archive、MIT upstream、lock见主报告。
- `23/24/65/67`无fault native／Windows release及最终冻结摘要；`87–89`准确源fresh命中且摘要相同。ConPTY/OpenConsole不换。
- `74/75`历史／当前Go×新旧runtime9通过；显式普通OpenTerminal profile78通过，普通默认false。
- `76/77`Windows Main／child Rust测试只编译no-run，不是Windows执行。
- `71-restricted-*`首轮Go/race因sandbox拒绝loopback bind，各1fail，保留未改skip；`70`授权隔离环境普通Go／race各2939pass／237skip／0fail，vet/modules/源500/catalog339/prepare12通过。
- `80–82`其余owned工作终态后五轮quiet、23项资源／慢TCP消费者通过，保留原8/16MiB门槛；输入递送不是Agent回显，关闭后Go quote0不等于OS RSS0。
- `83/84/86`191×69真实ASD form/Tea输出，正常／100ms慢sink各五轮1000输入、11pass／10结构样本；不是Windows物理显示。
- `69`9个准确私有image只读comm审计零匹配，不是完整shell树或用户环境审计。
- `92/93`干净产品提交ordinary／acceptance各四个Windows Go程序，vcs.modified=false；三runtime、317成员确定性sourceZIP／manifest／MIT共14份本地材料。不是正式portable或原生升级回退验收。

两层摘要复核：

```python
import gzip, hashlib, json
from pathlib import Path
root = Path('docs/testing/results/2026-12-12-terminal-typed-layout-evidence')
for row in json.loads((root / 'index.json').read_text()):
    data = (root / row['file']).read_bytes()
    raw = gzip.decompress(data)
    assert len(data) == row['gzip_bytes']
    assert hashlib.sha256(data).hexdigest() == row['gzip_sha256']
    assert len(raw) == row['raw_bytes']
    assert hashlib.sha256(raw).hexdigest() == row['raw_sha256']
```

复跑固定Go1.27.4／Rust1.95、报告所列archive与Cargo.lock；不换master／日常psmux。准备器→恢复原测试`--adapt-for-asd`→cargo no-run，终态后冻结binary，再以`--test-threads=1`运行`asd_typed_preview_`、`asd_preview_`、`tests_preview_window_state`、`asd_internal_`。完整Rust逐名对照上轮95失败，`phase.py/run_tests.py/compare_rust.py`保留实跑，零测试拒绝。

真实新回归只对私有runtime设置`ASD_TYPED_LAYOUT_BACKEND`，执行`go test -json ./internal/terminal -run '^TestNativeTypedPreviewBurstKeepsOriginalInputAndControlResponsive$' -count=3`；完整23项env见`run_native_first.py`，兼容见`run_compat.py`。资源须其他owned工作结束后`run_resources.py`五轮，再`run_host.py`。脚本临时／toolchain路径换成本机新隔离目录，已有目标拒绝复用；loopback／PTY需测试权限，绝不指向用户会话。`saturation-overlay.json`及公开替身只属诊断，不混入产品。

本节没有Windows执行，不签收完整Main／长期状态预算。普通默认仍false；Windows整包升级回退、真实交互／慢宿主、8小时原shell闲置单列。未推送发布或替换用户安装。
