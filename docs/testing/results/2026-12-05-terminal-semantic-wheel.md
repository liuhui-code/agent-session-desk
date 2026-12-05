# ADR-0097：后继准入与语义滚轮

基线be1554ff，保留全部updater／删除／紧凑帧／输入及copy取消提交。Windows离线，不连接／修改用户环境，不推送或发布。新增wheel与v2仍是显式隔离候选，正常runtime不广播／接受2048，也未打开默认入口。

## 修改与复现

先修原owner的本地准入时点：`reserveInputSpecLocked`原在view-credit／容量／编码成功前取消旧copy；新press也先释放旧预留。四个可重复RED表明拒绝后丢了5,832B原owner，未来up/cancel不能继续。现在仅在后继全部准入成功后转移；新press先取得自己的资源。本地拒绝不花request、不改原预算／scope。实际原生双满回归：8MiB Go额度＋32MiB native额度下，拒绝新文本／新press后仍能真实up、收到原选区并归还事件信用；没有把未接管输入补发出去。

另加入独立`wheel-v1`，复用原Input序列／owner／完成信用，在Main复核原Session/pane/writer及几何／页原点／alternate/copy authority，动态选择：历史状态或实际程序鼠标队列。新typed `wheel_result`分别报告`native_written`及实际copy/offset，禁止把state当PTY写入；真实写入还须原received与native fence。UI保留Ctrl/Alt/Shift，legacy不能表达的modified wheel明确拒绝。详情和限制见[协议与兼容矩阵](../../TERMINAL_TRANSPORT_WHEEL.md)、ADR-0097 §4.34。

这没有将主机最右侧滚动条接进Model.Update，也没有解决全部Windows现场timeout／freeze。源采用终端明确模式，不猜程序名，不为more.com发送Enter，不宣告后端尚未暴露的DECSET1007／record-only支持。Windows PowerShell／PSReadLine的实际模式与普通shell体验仍待验。

## 实际证据

临时根`/private/tmp/asd-v2-wheel-20261205`；后继准入RED/GREEN另在`/private/tmp/asd-v2-successor-admission-20261205`，最终合并归档见[证据](2026-12-05-terminal-semantic-wheel-evidence/README.md)。

| 日志 | 实际范围 |
| --- | --- |
| admission 01 | 四分支RED：普通容量／预算、旧基线、新press本地拒绝均丢原owner；普通预算原因先被提前释放改变成capacity，不冒充Windows现场 |
| admission 02 | 移后原owner退休后四项race GREEN，确认实际拒绝分支、预算及request不变；受控本地receipt模型，不是native压力 |
| admission 03 | 实际冻结原Main／PTY与191×69、>7KiB选择：满Go额度下拒绝新输入后原up继续；旧压力角色与当前压力复验分列 |
| 01／02 | 新API编译RED→严格Go wheel编码／能力合同GREEN，无PTY执行 |
| 04–08 | 固定ZIP＋实际native候选；普通历史up/down分别状态应用、0 native项；7修饰位程序wheel由公开raw reader收到精确SGR92／93，各一次；没有现场Agent |
| 09–12 | 实际Go wire／合成peer；10用be1554ff旧scroll单文件overlay，修饰7变成0 RED；现入口保留7/0、同Run顺序及删除撤权GREEN。schema拒绝伪造native/copy证据、坏大小及额外yank字段 |
| 13–16 | 最终108模块／实际候选重建；抽取实际schema／assembly／budget等模块的Rust contract 76 pass，0 fail／ignore；不等于完整上游cargo test或Windows执行 |
| 18–20 | 最终native／UI／复制／额度race子集；实际PTY另验证copy共享authority ABA及alternate grid变化拒绝旧格；新alternate无报告模式不制造方向键。local receipt模型验证state和native不能互借证据，owner归零 |
| 21–23 | 当前108模块另构建压力后端，原Main native与Go双满仍前进：armed／release-admit为33,554,432B，consume时32,991,808B。临时提取预留正常退休，不能说全过程始终满或等同RSS。23的backend筛选没有命中测试，正式Backend轮转接入由全量门禁单列 |

native压力在真实up准入时由测试专用Lease补齐原池，不触碰用户剪贴板；Go压力同为逻辑额度。原始结构日志、实际源清单和冻结二进制摘要单列。部分故障角色仍沿先前固定提交的原生夹具，不把所有角色称为本轮108模块构建；本轮普通／copy／wheel主候选和双满角色为当前源码。

## 门禁与构建

- 普通224.439s、race231.625s，各3046 pass、2个Windows专用skip，1302个顶层pass；23测试包通过，4个无测试包。vet1.265s、module verify1.840s均退出0。
- 950个Go/module输入和32个冻结native角色前后指纹相同；当前108个owned模块与prepared source、patch一致，Cargo.lock不变。正常mask仍512，1024/2048仅fixture开放。
- 四个Go Windows目标构建通过；正常Rust Windows release构建4m11s。冻结runtime 9,897,984B，SHA256 `9c389c9b833c3699fb0fe2d88cabd5ab6bcdc9193570c8489031320233e4160a`。仅交叉构建，不是Windows执行。
- 全量门禁包含实际Backend选择wheel／up-down状态并回到原shell的测试分支，`ASD_WHEEL_EXPECT=1`在before/after证据中保存。产品500行、catalog和diff检查通过；失败原文保留。

## 完成边界

本轮完成原owner本地准入修复与语义wheel子项；没有关闭clipboard-off／external command／binding策略、完整A计账／物理堆RSS／1与5会话／500×200／30分钟／公平性门禁。B自动画面同步和UI/transport ACK边界、C已ACK行delta／有限resync仍未完成；不把瘦身或手工checkpoint当增量。D完整portable新旧runtime／回退、Windows实体输入／剪贴板／宿主滚动条、8小时普通默认shell纯闲置和Agent退出都待验。默认v2、base注册与正常runtime1024/2048保持关闭。
