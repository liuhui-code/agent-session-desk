# ADR-0097 §6.31 可复跑证据

[结论与边界](../2026-12-12-terminal-tree-bindings.md)。产品提交`4f75e2908ef0751cb16c4509117ed3b54f749b75`；218份gzip（约1.67MB）的原文／压缩字节及SHA256见[index.json](index.json)。只有公开固定源码、合成fixture、结构计量和测试／构建驱动，不含用户终端正文、表单输入或凭据。可执行文件不入库，指纹见65／67／91／92／93。

- `00`记录隔离目录冲突、初版manifest变量重名、fixture误设window id、fresh freeze目的目录缺失及Go observer竞态。失败均保留；不会因后续成功隐藏它们。
- `01/02`原tree／bindings producer的三个RED。9MiB title最大分配18874492B；只剩16KiB池，131072B title／action仍分配262268／262226B。原fixture和相对上节固定源的test-only patch分别保留02-original-producer-red-fixture.rs／.patch。
- `03/04`初版借用／预付producer GREEN，三个拒绝路径最大分配0。03-initial-metadata-producer.rs是这一开发版本，**不是最终生产模块**。
- `05/06`十项中九通过；deep topology拒绝已生效，但测试把真实window id 0误设为7。保留原id后复验，不改产品迎合。
- `07/08`14 metadata＋56相邻capture/copy通过；中间完整Rust5005pass／95原fail／1ignore，intermediate-*单列，不作最终产物。
- `09/10`真实pre-change Main的quoted-prefix RED；10保存JSON错误9530/16009字节的结构定位，无正文。`11`同fixture只换C-b后通过；旧runtime指纹65及Go驱动env记录可复查。
- `12/13`prefix／prefix2各自产生完整JSON字符串后71项通过；prefix-*中间完整Rust5006pass／95原fail／1ignore、PTY159、兼容9／profile78、Windows no-run均单列，仍缺随后确认的failed-cache NC修复。
- `15/16`Main实际接入的NC策略在failed cache、dirty已清且仍有旧frame/version时错误回答NC；原policy／fixture／相对上节源patch保留16-before-cache-policy.rs、16-cache-nc-red-fixture.rs／.patch。
- `18/19`具名Cache统一NC／刷新／绘制判定：必需JSON字段必须初始化且未failed，literal style可为空。最终17 metadata＋56相邻共73项通过；19-final-metadata-fixture.rs保留最终测试源。
- `17`旧Go compact observer按goroutine完成顺序猜连接身份，在首轮Go unit实跑中反序失败；17-before-compact-observer.go及prefix-70日志保留。现在按dial call id归属，每条原握手命令序列仍严格检查，显式反序及两种构造路径race各100次／合计300通过；只修测试，没有改产品握手或放宽协议。
- `32/33`最终完整Rust5008pass／95同名原fail／1ignore，逐名与上一节95相同，无新增／移除，不是全量绿色。
- `62/63/90`final/fresh同源：328生产成员／219 owned模块、1738恢复测试；新旧metadata patch摘要分别复核，固定archive／MIT upstream／lock见主报告。
- `23/24/67`最终native／Windows无fault release，`87–89`准确源Cargo fresh命中且摘要相同。intermediate-*、prefix-*构建不得混签；ConPTY／OpenConsole未换。
- `73`最终26个真实PTY top-level三遍159含subtest通过；`38/39`新增探针race三遍、6份结构样本和准确最终Go源。每轮20计时输入／state／tree／控制，另有setup／readiness校验；原shell计数与v2 Scope保持。
- `74/75`历史／当前Go×新旧runtime9通过、显式普通OpenTerminal profile78通过；ordinary无标签默认仍false。
- `76/77`最终Windows Main／child测试只编译no-run，不是Windows执行。
- `70`最终Go普通／race各2940pass／240 opt-in或环境skip，vet/modules/源500/catalog339/prepare12通过；此前prefix-70失败不可忽略。
- `80–82`其余owned构建／功能工作终态后原五轮quiet资源／慢TCP，23项通过，8／16MiB原帽不改。Go quote0不等于OS RSS0。
- `83/84/86`191×69真实ASD form／Tea、正常／100ms慢sink各五轮／每轮1000输入，11pass／10结构样本；不是Windows物理显示。
- `69`12个精确私有runtime/test image（含旧fixed控制runtime）的只读comm审计零匹配，不是完整shell树或用户环境审计。
- `92/93`干净产品提交ordinary／acceptance各四Windows Go程序，vcs.modified=false；三runtime、328成员确定性source ZIP／manifest／MIT共14份本地材料。不是可混搭替换日常安装的portable发布包，也不是Windows原生升级回退验收。

两层摘要与文件集合复核：

```python
import gzip, hashlib, json
from pathlib import Path
root = Path('docs/testing/results/2026-12-12-terminal-tree-bindings-evidence')
rows = json.loads((root / 'index.json').read_text())
assert {p.name for p in root.iterdir()} == {'README.md', 'index.json'} | {r['file'] for r in rows}
for row in rows:
    data = (root / row['file']).read_bytes()
    raw = gzip.decompress(data)
    assert len(data) == row['gzip_bytes']
    assert hashlib.sha256(data).hexdigest() == row['gzip_sha256']
    assert len(raw) == row['raw_bytes']
    assert hashlib.sha256(raw).hexdigest() == row['raw_sha256']
```

复跑用Go1.27.4／Rust1.95、主报告固定archive／lock，新隔离HOME／registry和全新目的目录；不要指向日常会话。prepare.py→prepare_upstream_tests.py --adapt-for-asd→cargo no-run；构建终态后冻结实际compiler-artifact，以--test-threads=1依次运行asd_metadata_、asd_fast_view、asd_legacy_state、asd_legacy_layout_、asd_preview_、asd_typed_preview_、a_legacy_mouse_up、a_release_、asd_copy_。phase.py／run_tests.py保留实际命令及零测试拒绝，临时toolchain／target路径需换成本机隔离目录。完整Rust与上一节32-final-full-rust-0.log逐名对照95原失败，不跳过它们。

原三个producer RED在008cecc4隔离树只注册02-original-producer-red-fixture.rs及对应cfg(test) wrapper／include，再prepare／restore／no-run，不应用最终metadata.patch；保存的02 patch是相对上一节已准备fixed源的差异。16的NC RED使用对应patch＋旧policy／fixture模块（同一基础），不要混入最终Cache类型；只是隔离test变体，不能替换用户runtime。最终生产直接用当前checked-in prepare.py／patch复建，不依赖开发make_patch.py。

真实协议run_native_first.py含26项及env；新单独probe用ASD_METADATA_PRODUCER_BACKEND指向私有fixed runtime，运行TestNativeMetadataPreservesTreeBindingsAndOriginalInputUnderOutput普通／race各3遍。旧runtime下默认quoted-prefix应失败；仅诊断A/B时ASD_METADATA_PREFIX_BASELINE=plain走C-b控制；最终矩阵会清除此变量，必须验证quoted-prefix。39-final-metadata_producer_backend_test.go是准确最终Go fixture。兼容run_compat.py；资源在其余owned工作全部结束后五轮run_resources.py，再run_host.py。loopback／PTY需要本地测试权限。

build_go.py要求干净产品提交；package_materials.py逐项核验source与材料，不执行Windows EXE。ordinary与acceptance角色不混搭。原AppState长期options/env、native overlay／snapshot及console路径预算／公平性仍需独立闭合；Windows完整包升级回退、实体交互、8小时原shell闲置未验，普通默认false。未推送发布或更新用户安装。
