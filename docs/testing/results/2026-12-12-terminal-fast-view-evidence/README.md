# ADR-0097 §6.30 可复跑证据

[结论与边界](../2026-12-12-terminal-fast-view.md)。产品提交`97f32c942caf24bcf0d1cfabd5cce1f60c4054aa`；246份gzip的原文／压缩字节及SHA256见[index.json](index.json)。仅固定公开源码、合成fixture、结构计量及测试／构建驱动，不含用户终端正文、真实Agent输入或凭据。可执行文件不入库，指纹见91／67／92／93。

- `01/02`旧fast producer的400ms parser锁RED（当前／后台／copy），冻结原测试源01-lock-red-fixture.rs。
- `03/05`缺Instant import／括号导致编译失败；`07/08`锁／预算回归开始GREEN，但满池终态隐式分配64B失败；09固定Rust同步对象独立allocator探针。10/11同步预付准入后GREEN。
- `12`生成脚本转义错误，shell继续使用旧patch又编译失败，不计通过；其后依赖步骤用set-e。
- `13/14`131072B CONTROL结果在剩余16384B池仍大额复制RED，原helper保留14-unbudgeted-control.rs；15/16 producer先付费GREEN。
- `17/18`Targeted wrapper没被排序peek看穿RED；后续递归解包回归通过。
- `19/20`CONTROL timeout／EOF无完整error body RED，旧helper保留20-empty-wait-control.rs。
- `21/22`同客户端第二项已准入capture被等待adapter拒绝RED，原单slot状态机保留22-single-client-slot.rs。
- `23/24`FIFO与owner实现后56组前身复验中一项fixture误设轮转起点；部分猜测filter为0被125拒绝。首次全Rust（17/19）因此有96失败（原95＋该fixture），不可当作无新增。
- `25/27`fixture先独立派发head再加入followers，27通过；26/28补新到请求FIFO屏障及既有64边界。
- `29/31`最终自动refresh忙时保留dirty／push等待；56定向全部通过，0测试不计绿色。
- `30`普通Go Screen面对split layout按原单leaf契约拒绝；34改用真实认证compact流并保留Session／合法JSON检查，v2仍用正式Go客户端。中间runtime结果与最终交付分开。
- `32/33`最终完整Rust4991pass／95原fail／1ignore，逐名与上一节相同，无新增／移除，不是全量绿色。
- `62/90`fresh同源：326生产成员／217 owned模块、1736恢复测试。固定archive／MIT upstream／lock见主报告，没有更换依赖。
- `23/24/67`最终无fault native／Windows release，`intermediate-*`保留先前开发构建，不能混签；`87–89`准确最终源fresh命中、artifact摘要相同。
- `73`最终25个真实PTY top-level三遍156含subtest通过；`38/39`新增探针race三遍及结构样本，39-final-native-fixture.go保留准确最终Go测试。原pane输入／state／控制各120次、最终legacy push与v2 checkpoint身份保持。
- `74/75`历史／当前Go×新旧runtime9通过、显式ordinary OpenTerminal profile78通过。ordinary无标签默认仍false。
- `76/77`Windows Main／child测试仅编译no-run，不是Windows执行。
- `70`最终Go普通／race各2939pass／239 opt-in或环境skip，vet/modules/源500/catalog339/prepare12通过。
- `80–82`其他owned构建与功能工作终态后，原五轮quiet资源／慢TCP、23项通过，8／16MiB门槛不改；Go quote0不等于OS RSS0。
- `83/84/86`191×69真实ASD form／Tea，正常／100ms慢sink各五轮、每轮1000输入；11pass／10样本，不是Windows物理显示。
- `69`16个精确私有runtime/test image的只读comm审计零匹配；不是完整shell树或用户环境审计。
- `92/93`干净产品提交ordinary／acceptance各四Windows Go程序，vcs.modified=false；三个runtime、326成员确定性source ZIP／manifest／MIT共14份本地材料。不是可混搭替换用户安装的便携发布包，也不是Windows原生升级回退验收。94保留一次package成功后informational glob使archive尚未执行的驱动说明；随后独立archive并双摘要复核。

两层摘要复核：

```python
import gzip, hashlib, json
from pathlib import Path
root = Path('docs/testing/results/2026-12-12-terminal-fast-view-evidence')
for row in json.loads((root / 'index.json').read_text()):
    data = (root / row['file']).read_bytes()
    raw = gzip.decompress(data)
    assert len(data) == row['gzip_bytes']
    assert hashlib.sha256(data).hexdigest() == row['gzip_sha256']
    assert len(raw) == row['raw_bytes']
    assert hashlib.sha256(raw).hexdigest() == row['raw_sha256']
```

复跑用Go1.27.4／Rust1.95、主报告固定archive／lock、新隔离HOME／registry及全新目的目录。先prepare.py→prepare_upstream_tests.py --adapt-for-asd→cargo no-run；构建终态后冻结实际compiler-artifact，再--test-threads=1运行asd_fast_view、asd_legacy_state、asd_legacy_layout_、asd_preview_、asd_typed_preview_、a_legacy_mouse_up、a_release_、asd_copy_。phase.py／run_tests.py记录路径与零测试拒绝；临时toolchain／target路径应改为本机隔离目录，不能指向日常会话。完整Rust与上节17-full-rust-0.log逐名对照95原失败，不删除或忽略它们。

原锁RED在31cbc889隔离树只注册01-lock-red-fixture.rs与既有fixture include后prepare／restore／no-run，不能应用最终fast-view.patch。其余独立RED可用40中指纹的旧helper＋对应filter在隔离test变体复跑；不替换用户runtime。当前产品prepare.py加checked-in patch即可复建最终生产源，make_patch.py只记录开发生成过程，不是复建依赖。

真实协议run_native_first.py包含全部25个名字及env；新增单独用ASD_FAST_VIEW_BACKEND指向私有fixed runtime，运行TestNativeFastViewAndLegacyPushKeepOriginalInputDuringBackgroundOutput普通／race各3遍。兼容run_compat.py；资源必须其他owned工作结束后五轮run_resources.py，再run_host.py。loopback／PTY需本地测试权限。build_go.py要求干净产品提交；package_materials.py逐项校验，不执行Windows EXE。

native长期snapshot／overlay、tree／bindings metadata及其他长期状态仍有本地预算缺口；旧协议原生身份不冒称v2逻辑Session／Run。Windows整包升级回退、实体shell／Agent／输入／宿主、8小时普通shell闲置未验，普通default仍false。未推送发布或更新用户安装。
