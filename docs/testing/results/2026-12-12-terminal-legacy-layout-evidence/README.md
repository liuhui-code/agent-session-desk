# ADR-0097 §6.29 可复跑证据

[结论与边界](../2026-12-12-terminal-legacy-layout.md)。产品提交`624e304d3a3fc935d6d109611e3c5b579ddddc2a`；152份gzip的原文／压缩字节与SHA见[index.json](index.json)。只有公开合成fixture、结构记录、测试／构建、manifest和驱动，无用户终端内容、Agent输入或凭据。测试binary不入库，指纹见91。

- `01/02`原dump-layout真实producer／AppState，400ms parser锁使Main调用405905µs且成功，RED。最小实际测试源保留01-lock-red-fixture.rs。
- `03/04`scope／owned输出及freeze journal首次GREEN；`raw_mouse_up` filter零测试由125拒绝，不计绿色。
- `05/06`10项中9通过；copy JSON对照夹具误拿指定window预览，只有copy_mode不符。固定源码的None／Some合同不同，后改cfg(test)薄包装原普通producer＋serializer，不改产品去迎合夹具。公开fixture的完整失败图案单列。
- `07/08`独立RED：整体编码拒绝却提前发布copy端点。原freeze模块／测试源保留07-before-publish-freeze.rs／07-publish-red-fixture.rs。08-premature-run记录一次构建未终态、缺compiler-artifact导致的驱动StopIteration；零测试，复核同handle成功后再冻结binary，没有重启构建。
- `09/10/11`最终11新增、原preview7／typed11、原mouse-up2／release4／copy authority3通过；400ms锁下最终23µs明确拒绝。失败保持上次paint endpoint，完整JSON后才提交；parser busy先全量准入再同步，不部分冻结。
- `12`裸%pane CLI缺显式Session，port查找fallback default，压力前失败64B；`13`Session:.%pane正确语法后通过。直接认证socket的%pane与CLI选择server不是一层；产品目标规则未放宽。
- `14/15/16/18`最终fixture先在后台pane的真实rows_v2确认stdout，普通／race各3遍；累计120输入／控制，100完整JSON／20busy，原Scope／shell计数保留。16-final-native-fixture.go与16内SHA一致；每轮仅20样本，不称p99或Windows反馈。
- `17/19`完整Rust4973pass／95fail／1ignored，逐名与前轮95相同，无新增／移除；不是全量绿色。
- `62/90`320生产成员／211 owned模块、1730恢复测试、fresh同源逐项验证。固定release archive、MIT upstream、lock见主报告，未换依赖。
- `23/24/65/67`无fault native／Windows release及准确冻结摘要；`87–89`同源Cargo fresh命中且摘要相同；ConPTY／OpenConsole不换。
- `73-native-final`初版fixture24 top-level三遍153含subtest通过，无fail/skip；此时新fixture只发Enter，尚未加stdout覆盖断言。14/15以最终新断言普通／race各3遍另验，未重跑其他23个未变用例。复跑脚本现含最终24项。
- `74/75`历史／当前Go×新旧runtime9通过；显式普通OpenTerminal profile78通过，ordinary默认仍false。
- `76/77`Windows主／child测试只编译no-run，不是Windows执行。
- `71-initial-*`夹具增强期间完成的首轮Go/race单列；`70`冻结最终测试源码后完整Go／race各2939pass／238skip／0fail，vet/modules/源500/catalog339/prepare12通过。
- `80–82`其余本轮owned工作终态后原五轮quiet资源／慢TCP，23项通过，原8/16MiB门槛；Go quote0不等于OS RSS0。
- `83/84/86`191×69真实ASD form/Tea、正常／100ms慢sink各五轮1000输入，11pass／10结构样本；不是Windows屏幕显示。
- `69`7个准确私有image只读comm审计零匹配，不是完整shell树或用户环境审计。
- `92/93`干净产品提交ordinary／acceptance各四个Windows Go程序，vcs.modified=false；三runtime、320成员确定性sourceZIP／manifest／MIT共14份本地材料，不是可直接替换日常安装的混合portable包。ordinary与candidate角色不能混搭，未签收Windows原生升级回退。

两层摘要复核：

```python
import gzip, hashlib, json
from pathlib import Path
root = Path('docs/testing/results/2026-12-12-terminal-legacy-layout-evidence')
for row in json.loads((root / 'index.json').read_text()):
    data = (root / row['file']).read_bytes()
    raw = gzip.decompress(data)
    assert len(data) == row['gzip_bytes']
    assert hashlib.sha256(data).hexdigest() == row['gzip_sha256']
    assert len(raw) == row['raw_bytes']
    assert hashlib.sha256(raw).hexdigest() == row['raw_sha256']
```

复跑使用Go1.27.4／Rust1.95、报告所列固定archive／lock，新隔离目录／HOME／registry；不要指向用户会话。准备→恢复上游测试`--adapt-for-asd`→cargo no-run，终态后冻结binary；`--test-threads=1`依次跑asd_legacy_layout_、asd_preview_、asd_typed_preview_、a_legacy_mouse_up、a_release_、asd_copy_；完整Rust逐名对照上轮95失败。phase.py／run_tests.py／compare_rust.py记录实跑，零测试拒绝。

02的RED可在c1027b86隔离工作树只注册01-lock-red-fixture.rs及include，再prepare／restore／no-run，运行单个asd_legacy_layout_busy_parser用例；基线不应用最终legacy-layout.patch。08的独立发布RED可用保留的07-before-publish-freeze.rs和对应旧测试filter复跑；只作为隔离test变体，不能替换日常runtime。所有目的目录拒绝复用，脚本临时／toolchain路径需换成本机新目录。

真实协议用ASD_LEGACY_LAYOUT_BACKEND指向私有fixed runtime，运行最终TestNativeLegacyLayoutDuringBackgroundOutputKeepsOriginalInputResponsive普通及race各3遍（run_final_fixture.py）；完整24项及env见run_native_first.py，兼容见run_compat.py。资源必须其他owned工作结束后五轮run_resources.py，再run_host.py。loopback／PTY需测试权限。

本节不覆盖旧自动fast-layout／dump-state、其他长期native核心预算。native popup是唯一String从传输转入原语义状态，未将其长期保留冒称为传输池覆盖。普通默认false；Windows整包升级回退、真实交互／慢宿主、8小时原shell闲置单列未验。未推送发布或更新用户安装。
