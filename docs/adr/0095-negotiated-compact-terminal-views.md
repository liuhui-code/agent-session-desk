# ADR-0095：按连接协商的紧凑终端快照

2026-12-03。状态：接受／已实现，本地验证；Windows 原生待验。用户明确授权短期协议实现；细化 ADR-0015／0081，保留 ADR-0094 updater 修复。来源为[固定 iTerm2／tmux 对照](../testing/results/2026-12-03-iterm-stream-and-tmux-comparison.md)；实现独立编写，不复制 iTerm2 源码。STAB-018 的 Windows 纯闲置根因仍开放。

## 协议 v1

所有记录以 LF 完成，允许 CRLF；鉴权、Session/pane 和屏幕验证不放松。compact 线上记录含 LF 最多 2,097,152 字节。raw VT／已有 control-mode 不在本轮接入。

1. 新 ASD 在一个独立、最多三秒、未 attach 的认证连接上发送 `ASD-VIEW-CAPABILITIES ; display-message -p ASD-VIEW-UNSUPPORTED`。固定旧源对单条未知命令静默关闭，只有列表才给出明确拒绝；此只读列表让旧后端在第一项拒绝并停止，新后端识别整条列表直接回复能力，不执行第二项。新后端只回复 `ASD-VIEW-CAPABILITIES 1 compact-v1 2097152` 并结束此查询连接。仅旧固定后端的精确 `ERROR: unknown command: ASD-VIEW-CAPABILITIES` 视为不支持，选择 legacy；超时、截断、其他错误或畸形响应明确失败，不掩盖成兼容回落。
2. 新开实际视图连接，AUTH／OK 后，已确认能力者发送 `PERSISTENT ASD-VIEW-1`。后端在注册 frame slot／启动 writer／接收 attach 之前回复 `ASD-VIEW compact-v1 2097152`。客户端验证该 ACK 后才发送 client-attach／client-size／dump-state。未支持者保持原 PERSISTENT，不发送协商到 shell／Agent。
3. compact JSON 根带 `asd_view:"compact-v1"`，保留原 rows_v2、尺寸、身份、链接、光标、copy_mode／selection／cursor／highlight／prompt／offset。只有 legacy content 不在该表示的生成端构造，值为空数组；不能通过撤销 copy_mode 省字节。NC 原语义保持。
4. compact 仍超限时，在写任何该帧字节前改为一个完整小记录 `ASD-VIEW-ERROR frame-limit <encoded-bytes-including-LF> 2097152`；客户端明确失败、只读，不自动重连或重放。未协商 legacy 表示保持原格式，包括原生客户端原有大帧行为；ASD legacy reader 的 2 MiB 防护不变。
5. 每连接表示不可中途改变。命令响应和主动推送都按表示选择。混合客户端只构造必要的两种表示，紧凑布局直接生成；共享不可变帧由最新槽引用，不复制历史。某表示在构造后才出现的新连接不能收到别的表示，等待其明确首个 dump-state。compact 连接在首个显式 dump-state 应答前不接推送，防止 attach 时旧尺寸快照抢先成为首帧。
6. Go 保留固定大小的近期记录结构计数（类别、字节、LF、序号、模式、连接代次及 Session/Run/pane），错误附带安全摘要；不记录文本、链接目标、密钥、端点或数据摘要，不新增持久日志／轮询／后台进程。

## 交付与安全边界

固定发布 psmux 源归档作基线，新增独立短模块和最小胶合补丁；Go、Python／PowerShell 自有产品源物理行数仍执行 500 行门禁，新增 Rust 模块也不超过 500 行。上游已有大文件不迁入产品仓库，胶合差异以可核验 patch 保存，不为行数要求重写上游全部架构。

新 runtime 的 psmux 哈希不同；既有旧 bundle profile 仍须可选择并验证，不能修改正在承载 Run 的目录。普通构建保留 legacy runtime 更新合同，`compactruntime` 构建标签仅为完整新候选包选择新固定哈希合同，不控制协议能力。两种构建均严格验证两个已固定完整 profile，实际运行宿主的身份校验保持。现有默认发布流程的旧输入不变，未来推广新完整包须另过原生门禁。当前 updater 必须继续拒绝跨 runtime 的仅程序切换／回退；新 runtime 以完整隔离便携包验证，原数据／配置和旧安装保留。普通 shell、输入／复制语义、旧 UI 与新 backend、新 UI 与旧 backend、混合客户端、首帧、推送、损坏／截断／超限和 Windows 原生门禁分别记账。

实施与回归见[实际报告](../testing/results/2026-12-03-negotiated-compact-views.md)和[候选准备说明](../../tools/experiments/psmux-compact-view/README.md)；本 ADR 接受不等于 Windows 实机通过或发布。长期增量协议在 compact 后实际性能结果支持时再决定；不使用当前 psmux 有环覆盖／有损转换的 control output 冒充无损终端事件。

## 2026-12-03 复制转发审查补记（不改变协议）

[固定 iTerm2／tmux／WezTerm 与实际后端审查](../testing/results/2026-12-03-copy-frame-forwarding-review.md)明确：compact-v1 仍是完整快照，连接独立的是表示，不是 pane 的复制／滚动／搜索状态。共享 Arc 仅免除槽之间的全长复制，不等于 producer／reply／writer／Go decode 无复制。

实际双客户端共享选区，另一客户端 Escape 可退出该 pane 的复制；这与后端原生 mode 合同一致，不宣称每 View 独立。发现一次性 clipboard 与超限错误记录使用可替换槽，前者可丢失，response＋push 还会重复投递；Go 的独立 clipboard 通道只保护解码后的屏幕合并。上述可靠事件／副作用归属是待修缺陷，不以本 ADR 原有“最新画面”原则为其背书。

191×69 冻结复制、可见行未变时约3秒仍传6.09 MB；500×200 单行更新约5.6 MB/s，为可见 dirty 分层及行增量＋checkpoint 的后续试验提供依据。先补可靠事件、预算与公平性，再用同条件CPU／内存／用户反馈决定演进；本轮只审查，未接受新的增量协议、提高限额或改变 runtime。Windows 纯闲置与新 runtime 原生门禁保持开放。

随后用户授权确定完整方案：[ADR-0097](0097-bounded-terminal-transport-and-independent-health.md)接受分阶段新v2设计，可靠事件独立、消费额度及行delta＋checkpoint；本ADR仍是legacy/compact-v1兼容合同。新设计未实现／发布，不能将其保证套到旧runtime或本ADR的全量帧，STAB-018仍开放。
