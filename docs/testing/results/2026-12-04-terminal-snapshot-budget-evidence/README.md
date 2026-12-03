# fast-layout typed snapshot 证据

从6ce283e继续。macOS darwin/amd64、Go1.27.4、Rust1.95.0，固定psmux 3.4.0候选源／Cargo.lock。纯内存harness链接实际VT parser，无socket／PTY；native只操作私有ROOT／config／registry的合成shell。无Windows、用户内容／安装／会话、clipboard／编辑器，不推送／发布。

- `snapshot-pool-red`：从原layout投影提取的无预算模块在满共同池时仍成功；当时尚未注册native入口，不能把这个RED称为Windows或完整backend故障复现。`snapshot-pool-green`预算接入后单项通过。
- `snapshot-semantics-first`是9项早期module结果；最终`public-memory-tests`为31项／0skip，含新增typed projection／quota与原cache／reply／compact等，不累加。测试包括满池、归还、cached rows无副本、原生width／Unicode／OSC4／underline／OSC8、重复URI拒绝，mutable Lease防overflow／侵占他人额度。
- `native-snapshot-first`与`native-final-race`是较早native新输入／资源语义试次，后者11项含子项通过、0skip，但当时PID比较尚可接受空字段，**不据此证明进程身份**。pool／snapshot容量及原shell可执行新指令仍有相应断言。
- `go-all-final-race`保留完整失败轮：新增正PID前置断言失败于`owned shell identity unavailable`，测试尚未开始压力。固定源码non-Windows get_child_pid为None，pane_pid显示为空，是探针平台假设错误。其余通过不能替代全轮结果，也不能将失败当作产品或Windows回归。
- `native-identity-fixed`：用shell builtin输出正`$$`和未导出变量，恢复后再次读取；这两个独立的shell状态信号都需相同。失败view先拒绝输入、显式Close后归还owner，只在owned夹具明确清屏／新建view；原产品不自动reset／重连／重放。此定向race通过，新的完整race／普通Go整轮另列。
- native长链接夹具有限输出24×120交替style，OSC8目标只输出一次、每run投影可能复制；plain capture仅检查结束marker，然后native dump-state资源错误与`snapshot-refused`才归因typed阶段。live可能先遇到2MiB frame-limit，不把任意错误等同typed保护。
- `frozen-final.json`：最终binary的3.015秒0B／0重复帧，rows-builds41→41、缓存36,728→0B、原shell保留、owned端点最终关闭。不是输入延迟／工作集／8小时验收。
- `slot-cleanup`：实际函数提取的poison剪枝回归1项／20filtered，无socket／OS剪贴板／原生panic。
- `source-manifest.json`是prepare的126成员，与实际两平台源完整集合逐项匹配，Cargo.lock未改；`memory-harness-sources`固定公共probe真实模块和fixture；`reuse-provenance`给被适配源／许可和新模块hash。`local-source-sha256`固定实际Go／Rust／工具／patch源，hash不含终端数据。
- `native-final-build`／`windows-final-build`是同126源的native／MSVC交叉构建；Windows4m38s exit0，无原生运行。`build-products.json`给产物size／SHA，不代表认证profile、可发布整包或更新／回退验收。
- `go-final-race`／`go-final-all`最终整轮结果及两个Windows限定skip写在final-checks.json；此前失败原文保留不覆盖。`go-vet`／`go-mod-verify`／`go-windows-build`／`source-limits`／`catalog`范围独立；catalog只检查339设计条目，不运行产品或Windows。

容量指标只描述本轮计费对象，不是进程RSS或全传输池已闭合。overlay／metadata／其他队列、完整v2与delta／Windows门禁仍未完成；STAB-018纯闲置现场不关闭，现有updater／删除保护保留。所有作业仅在确认终态后归档。
