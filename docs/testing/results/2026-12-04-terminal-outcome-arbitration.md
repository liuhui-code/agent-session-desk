# 终端回复／推送共享终止状态

2026-12-04，起点 `b8ab821`。继续[ADR-0097完整矩阵](2026-12-03-terminal-transport-implementation.md)，本轮补齐PERSISTENT视图中命令回复、producer push和writer队列拒绝的终止协调。Windows离线、不操作用户会话／安装、不推送或发布；不关闭未复现的STAB-018。

## 实际断点及RED

上一轮只修push槽。`reply_payload::Reply.failed()`此前只表示回复资源额度耗尽；合法保留的`ASD-VIEW-ERROR frame-limit ...`仍是`failed=false`。实际writer写出该reply后继续循环，且未建立首帧的compact连接不接收push，因此不能由push锁存补救。

[真实后端回归](../../../internal/terminal/reply_terminal_backend_test.go)先AUTH／PERSISTENT协商、**不发首次dump**，再让owned shell运行有限的700字节URI／交错样式网格。原生capture仅等已知marker，不保存正文。随后首次dump返回真实frame-limit：声明2,297,253B，限制仍2,097,152B；旧writer仍不EOF，3秒raw读取期限失败。该连接从未进入first_frame_ready，故定位到reply而非push／Go自动Close。没有把这个合成超限当用户Windows纯闲置原因。

## 修改与不变合同

- 每连接Allowance只可绑定一次原View的Weak slot；不拥有View、不跨连接重绑。reply的canonical终止记录在唤醒writer及设置通用资源失败标记**之前**加入同一首因锁存。先锁存的producer push或reply保持；不是按线程墙钟推断谁“最早发生”。
- 防御性owner丢失回归先RED：绑定过但Weak已失效时，原判断误当作尚未绑定而允许capture。现在明确区分从未绑定的one-shot和绑定失效，后者保持closed；Weak不造成owner循环，也不能由迟到回调恢复权限。
- `Reply.terminal()`区分终止记录与`failed()`资源额度标记，frame-limit不伪装成资源耗尽。普通native命令ERROR仍是原请求级语义，不一概关闭连接。
- writer的资源拒绝、pending队列错误／producer结束／等待超时也经同一`reject`入口；完整记录边界优先处理首因，发送后关闭本client。I/O已经失败时只关闭，不追加第二条“错误”或伪LF，不承诺抢占native调用或OS write。
- 已封闭View的后续pure capture尽早拒绝；原reader屏障、已交给native的输入不确定边界及无重放保持。正常快照合并、旧one-shot／CONTROL合同、键盘／复制语义、Session/Run及删除撤销不改。
- 拒绝记录预留最多8KiB**含LF**；超额／多行／非终止输入在复制前选固定resource拒绝，避免为了报告错误再构造大对象。全局池耗尽时仍可使用已保留静态记录；正常JSON内的相同文字不被当协议拒绝。

这是原PERSISTENT兼容实现，不是v2可靠事件／ACK／消费credit，也未接入v2端点。clipboard仍走旧混装路径，不因本轮终止去重就获得事件一次性保证。

## 本地GREEN

真实backend同一fixture在新实现收到一条完整frame-limit后EOF；显式fixture清屏／重开后，正数shell `$$`及非export token与之前一致，新的Go terminal.SendText／Enter可用。没有产品自动清屏、重连或shell重启。

同轮定向race还通过上一轮typed resource拒绝EOF、500×200仅legacy拒绝而compact继续copy／退出／输入，以及严格LF观察器，共4项。所有raw记录需LF，EOF末token不能冒充完整记录；诊断仅保留字节、原因与布尔结果，URI／屏幕正文不写日志。

最终prepared源纯内存45项通过，独立reply harness 19项通过；真实提取slot函数4项通过。新增合同验证reply/push两种先后、writer更晚原因不覆盖／不再写第二条、封闭后的capture拒绝、Weak无owner循环及8KiB单行预留；没有将这些内存测试外推成Windows或OS剪贴板结果。

源由原固定archive＋compact patch＋累计patch及短模块复现，132成员文件集／hash与实际源完全一致、Cargo.lock不变。产品模块`view_slot.rs`123行、`reply_payload.rs`232行；无新依赖、线程／轮询或数据库／配置迁移，不复制iTerm2代码。完整runtime profile／bundle仍未切换。

## 检查、来源与产物

原始RED／中间GREEN／最终结果分开保存于[证据目录](2026-12-04-terminal-outcome-arbitration-evidence/README.md)，manifest逐附件验证大小与SHA256。Go ordinary及race完整运行均exit0，各2314项含子项通过、2项Windows专项skip；这两次使用Weak丢失修正前的native候选，Go产品与测试源之后未改。Weak修正后的最终native独立重跑所有相关backend／Go安全解码合同：11顶层／15含子项pass、0skip；最终prepared memory 45项、slot提取4项、独立Rust reply 19项通过。不将后续复验补记到旧全量数字。

最终native backend为23,470,344B、SHA256 `9af46cd44dae712b688551b2a887ac7e0a7b2af2e1d43ef3bd6f831cffca19a0`。Windows MSVC release最终交叉构建3m25s exit0：9,605,120B、SHA256 `134e4c7dad35ff88043ea3aed28e059238f40a0b90890815c2f9113a7a3fe601`；修正前4m01s构建另列，不混为同一源。Go Windows构建27,095,040B，摘要另存；不是Windows执行或完整bundle验证。vet／module verify及源码上限／catalog／差异／文档链接检查通过，catalog仍339条设计状态、执行产品测试0条。

最终冻结copy同条件3.005s、0B／0重复帧，rows-builds39→39；View关闭后cache36,728→0／client1→0，owned backend保留，最终正常kill且端点关闭。不据此宣称延迟分位数、RSS预算、持续输出30分钟或Windows8小时门禁通过。

## 未完成目标

A2仍须闭合源格式展开／metadata cache／overlay、directive／旧CONTROL及其他队列节点、工作调度与实测峰值；不能将局部32MiB租约当所有内存硬帽。B的JSON schema／解码前结构预算、实际能力与binding端点、单次输入回执、可靠事件／credit／健康监督，C的ACK行delta及D完整Windows验收继续。下一条协议工作先做结构预检，未通过不可启用能力。

默认shell纯闲置、Agent退出回原shell、Windows Terminal实体输入／最右侧滚动条、慢宿主、8小时和完整更新回退均保持独立待验；本轮既未连接Windows，也未宣称现场freeze已修。
