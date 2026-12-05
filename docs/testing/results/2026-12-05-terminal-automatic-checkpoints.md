# ADR-0097：自动checkpoint、画面接管与输入／输出证据分离

基线 `0cf31a5f`，保留之前的 updater、删除、键盘、compact、copy／wheel 等本地提交。本轮只在本机隔离夹具开发和验证，不连接 Windows，不操作用户终端、安装、项目或 Agent 历史，不推送／发布。

## 已实现的边界

集中合同为 [TERMINAL_TRANSPORT_SYNC](../../TERMINAL_TRANSPORT_SYNC.md)／[ADR-0097 §4.36](../../adr/0097-bounded-terminal-transport-and-independent-health.md#436-完整画面接管回执与有界变化通知实施中)，沿此前 iTerm2／tmux 固定来源的有界描述和消费原则独立实施，没有复制上游实现或改依赖。

1. Connection完整投影并接管Screen后排队transport ACK；不再等待Model.Update。UI的`ApplyViewTarget`仍逐次复核Session／Run／View／删除代次，未应用不得输入。只读手动Core API未改变，原Write未结束仍占额度。
2. 独立可选4096 `view-notify-v1`，只有明确offer／bind后启用。原Main已有循环采样可见parser身份／修订、尺寸、shape、copy authority、页原点、squelch及有界metadata，原writer一次通知后等下次capture；不扫描rows／全历史，不增worker／timer／队列。Go原reader只合并一个预付信号，Next沿既有预算／gate取最新checkpoint。
3. capture的parser修订取自Snapshot同一parser锁；status／prompt使用同一投影和精确字节比较，含UTF8 cursor位置与到期。每watch先从原32MiB池报价固定64KiB metadata buffer和descriptor；关闭在原Main清掉weak槽。Go新增信号纳入原8MiB报价。
4. 通用输入路由不把`input_written`当画面变化；有通知的连接等实际parser／metadata变化。mutation仍强制重建原基线，手动Refresh及旧无通知路径保持，不对Enter或某个Agent加特判。

主要入口：Go `internal/terminal/v2_connection.go`、`v2_view.go`、`v2_dispatch_receive.go`、`wirev2/view_changed.go`；Rust `transport_view_notify.rs`、`transport_capture[_meta].rs`、`transport_endpoint_rpc.rs`与原writer／Main补丁。正常runtime不注册或公布base／1024／2048／4096，Go默认selector不变。

## 可复现RED／GREEN

原根 `/private/tmp/asd-v2-auto-view-20261205`；压缩原文、来源和摘要见[证据索引](2026-12-05-terminal-automatic-checkpoints-evidence/README.md)。所有文本来自公开合成夹具；无用户会话正文、剪贴板、表单或输入日志。

| 记录 | 确认的现象／结果 |
| --- | --- |
| 01／03 | peer确认旧ACK等UI，新增接管回归RED；修复后Next先ACK、未呈现输入仍被挡，错误删除代次／撤权不能授权，重复Apply不重复ACK |
| 13／12 | 固定旧Go `0cf31a5f`与同一冻结后端，首屏接管后6s不Apply：RED收到真实`peer-endpoint consumer-stalled`；新Go相同条件GREEN，原shell之后可输入、Go owners归零。未把5s期限调大 |
| 04／09／17 | 自动通知原先无合法协商路径RED；新协议通过原peer完整bind／通知／checkpoint／ACK，Next不需Refresh。旧／重复／pending提示合并，未来／外部／未协商提示拒绝，不产生health证据 |
| 19／20 | 19首次测试错误地只读legacy `Screen.Rows`，因此遗漏typed行；改用正式RowCount／RowAt／RunAt，产品未为该断言失败改动。20真实原引擎GREEN |
| 21／25 | parser不变、只修改status的实际RED；共享有界metadata投影后GREEN，状态出现及1500ms到期均触发，普通copy和冻结页回归仍通过 |
| 30 | 最终原生候选五项通过：慢UI、冻结copy＋legacy peer、metadata到期、8次View关闭、快慢两个notify client。见下表 |
| 43／45 | 输入原生完成但无输出，旧通用Connection仍发checkpoint，peer RED；修复后只等待可见变化，空闲Next超时只取消等待、独立Probe仍成功 |
| 44／46 | 实际无回显raw PTY读取一次输入，只保存`read=1`，无终端输出时旧路径返回新屏RED；修复后capture增量0，之后真实输出可唤醒，原shell身份保持 |

### 负载和容量证据

| 条件 | 实际结果 | 不代表 |
| --- | --- | --- |
| 191×69，150批有限输出，UI暂停读取 | 30记录148次可见来源变化合并为1条通知，完整线上126B，0次新capture；恢复取屏得到最终画面。20／25同条件各152次变化也为1通知／0capture，parser可合并多个批次 | 不按批次虚构parser revision，不是行delta、持续吞吐或Windows显示延迟 |
| 同pane两个notify client | 快者67次checkpoint期间，慢者未读取、0次额外capture；慢者恢复可取最终画面，关闭不影响快者继续输入 | 不宣称copy选区独立、全部公平性或5会话资源门禁 |
| 冻结copy＋legacy compact peer | 背后真实PTY输出不增加notify capture／通知；legacy可退出共享copy，v2得到新页；撤权后输入拒绝 | 不证明Windows原生mouse／clipboard／宿主滚动条 |
| 8次View开关 | 原生逻辑池每次回到0 B，原shell保持；Go owner退休另有断言 | 不是RSS、OS线程／socket全寿命、1/5会话或30分钟资源验收 |
| 未变化空闲 | capture／通知增量0；独立control继续工作 | 不从静默推断Agent idle／blocked，不签收8小时Windows闲置 |

这仍是“变化通知＋按需完整checkpoint”。未读client不构建中间屏；正在读取的client每次仍编码完整画面。没有用此数据声称500×200单行100Hz达到行delta的80%流量目标。

## 工具／构建失败与纠正

- 11首次临时旧源码提取用了当前Python不支持的`tarfile.extractall(filter=...)`，临时模块为空而Go报缺go.mod。修正为验证相对路径／无链接后提取固定internal／cmd／go.mod／sum；13才是真正产品RED，不用11作为根因证据。
- 31共用Cargo target构建正常源只耗0.21s，返回的SHA与私有注册候选相同；33入口门禁明确失败。使用全新独立normal target重建，35实际证明不广播／不注册v2；不改产品注册、不跳检查、不把缓存成功当门禁成功。
- 37 Go Windows首轮误列不存在的console-probe目标；前两项目构建成功，第三项工具路径错误。38改为仓库实际四个cmd，均通过；无产品代码修复归因于该失败。

## 完整门禁与构建

第一阶段36普通250.977s、race273.554s均退出0，各3064 pass／2个Windows专用skip、1316顶层pass，23个测试包通过、4个无测试包；vet2.651s、module verify2.334s通过。958个Go/module输入、33个冻结native角色前后相同。

发现并完成通用无回显取屏修复后，47执行最终门禁：普通254.302s、race311.008s，各3066 pass／2个Windows专用skip、1318顶层pass；23个测试包通过、4个无测试包。vet2.915s、module verify2.500s通过。960个Go/module输入、33个冻结native角色前后相同；不把两轮通过数相加。

Rust109个自有模块与prepared manifest匹配，Cargo.lock未改。正常未注册Windows release交叉构建5m47s，9,910,784B，SHA256 `655eb2f604a61c6e6e09230511b5b98ebad01a61a22c116a701d844cdfae6a1e`，PE machine AMD64。四个Go Windows目标asd／asd-fixture／asd-launch／asd-pet在最终改动后48全部复验通过，完整大小／SHA256见证据manifest；最终asd.exe 27,520,512B，SHA256 `662ebc1e31f93a405e6d6f25e18789d3a4a14df78a00cbbafc9bd67561629b64`。以上均从记录的最终源码指纹构建，编译时尚未提交、不是Windows执行或portable发布全包验收。

最终Go／Python／PowerShell 500行、109个自有Rust模块500行、catalog 339项设计结构与diff门禁均通过。两个prepared tree各218个来源文件未变，patch／模块与仓库摘要匹配。测试结束后的精确冻结映像只读审计零匹配、未读取argv或执行清理动作，不提升为完整子进程／Windows FILETIME清理验收。catalog不执行产品测试，不能把其结果记为设计用例已全跑。候选主要正常／交互／通知角色是本轮构建，其余故障角色沿既有冻结来源，不能把33个角色都称为本轮新编译。

## 剩余完成条件

- A/B：其余配置绑定／外部命令策略收窄、全部临时对象／metadata／队列、物理堆／RSS／OS资源、1/5会话／500×200／30分钟，以及Main／native阻塞／慢宿主的完整公平性与故障矩阵。
- C：真实已ACK基线行替换delta、原子完整Screen装配、checkpoint选择与有限resync，当前没有接通。
- D：固定Go＋psmux／ConPTY portable profile、新旧客户端／更新回退、Windows真实键鼠／IME／粘贴、最小化与最右侧宿主滚动条。默认shell从未进Agent和Agent退出回原shell分别8小时闲置＋恢复输入；用户Windows纯闲置根因仍未现场复现。

默认v2、生产注册和runtime profile保持未启用，无推送／发布／用户安装更新。候选局部GREEN不关闭Windows timeout／freeze问题，也不等同整个ADR交付。
