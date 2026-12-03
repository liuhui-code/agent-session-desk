# ADR-0097：fast-layout typed snapshot 预算

起点本地 `6ce283e`，继续[完整阶段矩阵](2026-12-03-terminal-transport-implementation.md)。本轮闭合fast-layout的RowSnap／CopyCell临时副本，不等于完整A2、v2或Windows验收。不连接Windows，不操作用户安装／会话，不推送／发布。

## 确认的路径与方案

原 `layout.rs` 在parser锁内先克隆所有行／复制格、run文本和每个run的OSC8 URI，随后才在锁外编码。前轮只限制编码buffer，typed Vec／String不计共同池；即使最终JSON会被拒绝，复制图可能已先分配。不能把该代码缺口推断为Windows纯闲置根因或已发生泄漏。

提取该投影为短模块 `snapshot.rs`，保留固定psmux的MIT版权／完整许可；基础源与许可由固定archive及先前source manifest定位。容量算法独立实现，没有复制iTerm2代码。投影仍在同一parser锁内取得一致cells，锁外编码；palette、flags、原生格宽、链接、copy内容和选区元数据语义保持。缓存已有rows且不需要legacy content时，不建立typed副本。

`Snapshot`的Vec／String通过一个可增长的租约统一收费，单owner候选上限8MiB，并计入已有32MiB共同池。每次分配／扩容前取得额度，扩容期间旧＋新容量都收费，完成后才归还旧容量；记录实际reported capacity。Vec保留普通Run／CopyCell结构，避免给每格新增Arc／租约对象。成功结果的租约最后释放，失败先丢所有typed数据再归还；拒绝不会发布部分行或授予输入权限。

新增mutable Lease使用checked增长，过量release拒绝且不侵占其他owner。snapshot额度不足交给既有typed capture资源拒绝，不沿fatal `?`结束backend，不重启／清屏／自动重连原Run，不重放输入。8MiB是独立producer临时快照限额，不是Go decoded-view预算或OS工作集证明；原2MiB完整wire记录上限不改。

只读memory诊断补 `snapshot-bytes`（当前所有owner）、`snapshot-owner-high`（单owner历史峰值）、`snapshot-limit`和`refused`，无终端正文、URI／内容hash。新增路径不做网络或数据库I/O，不增加轮询、线程或每格任务。原VT/history内存另测，不伪装为传输额外池。

## RED／GREEN与实际验证范围

macOS darwin/amd64、Go1.27.4／Rust1.95.0；实际VT parser来自固定source，原Cargo.lock不变。纯内存probe不打开PTY／socket；native场景只创建临时HOME／config／registry及owned shell。

- 从既有layout路径提取的无预算投影在共同池已满时仍成功，合同RED；这时新模块尚未注册到native入口，因此是提取投影的内存合同证据，不是Windows现场复现。加预算后满池拒绝、释放恢复GREEN。
- typed图归还、cached rows零副本、Unicode／组合字／emoji的原生width、OSC4 palette／扩展underline、显式OSC8保持；反复长URI不能在clone阶段越过8MiB。mutable Lease的overflow／过量release不破坏其他owner。最终公共harness覆盖本轮及旧cache／compact／reply合同，具体计数见evidence。
- native有限emit一次OSC8长目标，24×120格交替样式，URI本身只发一次；renderer投影却需为多个run复制该目标。`capture-pane`只检查合成结束标记，随后one-shot dump-state确实走snapshot资源拒绝；不依赖首先推送的帧恰好是哪一幅。
- 早期push可能先触及2MiB完整帧上限，也可能先资源拒绝，测试如实区分：live只要求进入已约定frame／resource失败；`snapshot-refused>0`及native命令错误才证明最终完整图触发typed分支。不是见到任何错误就算snapshot保护通过。
- 失败view拒绝再输入，显式Close后有界等待owner归还。只在owned夹具通过原生CLI明确清屏，重新连接原pane后执行新printf、核对原shell自报PID为同一个正整数并且未导出变量保持；这不是产品自动恢复行为或输入重放。
- 首个native探针owner high=8,387,769B／limit8,388,608B，共同池high=8,400,815B／limit33,554,432B。它们是租约容量证据，不是整个进程／OS内存。最终试次与较早源分开归档。

首次完整race新增的正PID前置断言失败，原日志保留。源码确认 `platform.rs` 的`cfg(not(windows)) mouse_inject::get_child_pid`直接返回None，`format.rs` 的pane_pid只是显示该Option；所以初始“两个相同空字符串”的探针不能证明进程身份。改成原shell明确输出`$$`和一个未导出变量，恢复后再次读取并要求正PID／变量同时相同；没有修改产品的PID接口／超时预算，也不跳过此身份验收。定向race复验通过，整轮最终结果单列。

最终公共内存harness31项通过、0skip；完整普通Go及最终完整race各2310项含子项通过、各2个Windows限定skip。最初完整race整体exit1，不能因最后updater包pass就视为全轮通过；最终process状态与failed-test列表另存。vet、go mod verify、源码行数及339设计catalog通过。prepare126源成员完整集合／摘要与两平台实际源相同，Cargo.lock未改。

最终native psmux SHA256 `97108070392e140abbbe5308ad26725a84f101e958ba0b87fb7ae11830f57258`。Windows MSVC release交叉构建4m38s exit0：9,614,336B、SHA256 `2a5e8f5c0933ad929092439648ca1674bb24cdf0d1f258e4700a4e8375251067`；Go Windows产物27,095,040B，摘要另列。没有原生Windows执行／认证profile／整包。冻结copy最终3.015s、0B／0重复帧，rows-builds41→41、close缓存归零、原shell保留。

完整原始日志、prepared源、许可指纹和构建证据见[evidence](2026-12-04-terminal-snapshot-budget-evidence/README.md)。实际backend保持copy／search／Unicode／链接／500×200及真正2MiB拒绝回归；不将微观内存合同当用户反馈延迟或Windows实体结果。

## 未完成范围

当前仅fast-layout typed副本闭合：overlay／popup慢序列化、combined／cached metadata、escape等临时String、旧CONTROL副本、directive／wake／channel节点和主循环工作批次仍需统一预算；不能称完整A2或全进程32MiB。v2 capability／binding／schema／单次输入／事件／credit／health，ACK行delta以及全部资源／延迟门禁保持原目标。

无新的能力广播、认证runtime profile或完整Windows bundle；现有updater与删除撤销提交保留。Windows纯默认shell闲置STAB-018根因仍未复现；Windows8h／Agent返回／实体输入／宿主滚动条／资源／更新回退待验，不因合成图资源拒绝正确就宣称现场freeze修复。
