# ADR-0086：工作台主动观察有界终端表单

- 日期：2026-12-02
- 状态：已接受／最小实现；真实 Agent 与 Windows 桌面待验
- 关联：FR-14、FL-020、TC-ATTN-005/006；补充 ADR-0006/0049，替代 ADR-0051 的“不新增检测器”限制

后续 [ADR-0093](0093-observed-codex-selectors-and-background-forms.md)针对真实 Codex 选择表单补充隐藏光标、composer 清除及有界后台 live-grid 采样；替代本文首版仅活动 pane／仅 inline `[y/N]` 的范围。以下历史测试仍按原范围解释，不改成已通过真实 Codex／Windows 的证据。

## 决策与证据

用户明确外部 Agent 不会主动上报，要求工作台自己观察。Alpha 4 `827b42a` 与改动前 main `4aded99` 的产品代码相同；现有 `rows_v2` 提供经 Session/pane 校验的可见格、光标、复制/滚动及终端模式，不提供可靠的 waiting_user、表单 ID、审批生命周期或 Agent hook。活动蓝点、程序名、问号与 OSC 链接均不是该结构化信号。旧 Windows 模拟表单成功来自 fixture 另行执行 `attention-event`，不是画面检测。

因此增加工作台内存级的 **推断提示**，不伪造可信事件，不要求用户改 Agent 或执行上报命令。以连接创建时不可变的 Session/Run/BackendID 绑定流，列表更新不得把旧流画面改归属；只复用已验证的活动 pane 屏幕；不新增捕获往返、连接、协程、计时器或文件。既有一秒轮询采样，至少两次相同候选、间隔 ≥750ms 才出现。不是每帧扫描，屏幕瞬态可能漏掉，采样间的连续稳定性不作保证。

## 首版识别边界

- 公开依据是 `cmd/asd-fixture/attention.go` 的原生 `Allow the simulated operation? [y/N]`。另接受同一语法族：Allow / Continue / Proceed / Do you / Are you / Would you 起始，问号、空格及 `[y/n]` 结尾（大小写不限）。正文可含 Unicode。
- 必须位于可见光标的当前输入尾部，或紧邻下一空行；下方没有正文。完整单行不占满宽度，上一行占满宽度时因缺少 isWrapped 证据拒绝猜测。
- 复制模式、非零历史偏移、隐藏光标、隐藏格、不完整/超预算帧仅表示未知。普通问号、形似事件 JSON、`>` 引用、缩进、可见代码围栏、邻近 Example/Sample/示例/引用标记不创建提示。
- 这些是窄规则，不是所有 Agent 的通用表单解析。没有任何外观差异的裸输出示例与真实等待可能不可区分；故始终标推断，无安全决策权。任意多选、光标隐藏的全屏 form、中文专用问句等未声明支持。
- 首版只从当前已连接 pane 发现新表单；离屏 Preview 可能混有历史且无光标元数据，禁止据此推断。切走保留已发现的最后观察，回来重新观察。未曾打开的后台表单、辅助 attach、UI 退出期间不保证发现；不为此加轮询负载。

## 身份、生命周期与优先级

每个工作台实例（已固定 backend/runtime/namespace/state）独立维护至多 32 个 Session/Run/BackendID 条目，只保存摘要、固定说明和时间，不保存表单正文或选择。摘要相同的稳定表单 occurrence 只发一条；消失后重现是新 ID。换 Run/pane、已观察终止或工作台已确认的删除会移除；同一活 pane 两次有效观察确认不再匹配才移除。单次消失、滚动/复制、断连、发现漏列不等于完成；不得猜用户答案。发现失败/漏列仍遵循 LINK 与导航守卫；流错误停止新识别，保留已标明 last observed 的推断，重连后重新观察。

显式事项优先，含其 snooze；同一原 Run/pane 的推断不重复计数。某一已观察表单被显式事项覆盖后，即使它从 pending 快照消失，也不让原画面复活成推断，直到确认表单消失或出现另一候选。不同 Run 的显式和推断可以共存；总呈现上限仍为 256，显式先占位。

推断 `AttentionItem.Inferred` 只存在 UI/pet 快照：question/pending 表示“可能仍需人工查看”，不是可靠 waiting_user。固定标题 `Possible terminal form (inferred; verify)`、固定详情说明最后观察来源；桌宠 WAIT? / ? 表达不确定性，混合计数也显示 WAIT?。未知时仍 LINK。无正文进入 DB、诊断导出或日志；CLI attention-list/status 不包含这些内存提示，数据库仍 v12。

复用现有发布、待办中心、查看/暂停和输入排空导航。推断查看不调用 Store/Manager 的可信 OpenAttention；先核对内存 ID/版本及当前 scoped Session/Run/pane 可达性，随后连接仍执行原后端身份校验。点击不发输入，不标 resolved。推断 snooze 仅内存保存，UI 重启即失效。没有自动答复、审批、ready、完成或新增自动投递权限；Store 的可信事件、投递与领取合同不改。

## 成本与验证门槛

每次扫描最多 16KiB、4096 个 style run、200 行；超限返回未知，已有提示不因预算不足被清除。没有每帧全文扫描或新输出队列；1000 个帧消息在无 poll 时不触发识别。32 条内联记录约 20KiB（具体编译布局见探针），额外字符串只有既有会话元数据与固定说明，不存屏幕副本。

本地 160×50／1921 style run 探针记录 1000 次分位数；回归预算 p99≤10ms、分配≤512 次/scan，是本机宽松防退化门槛，不是 Windows 用户反馈 SLA。120×32、160×50、500×200（会命中预算拒绝）各三轮 benchmark 留档。原始 RED、可信关闭复活 RED、协议解码、误报、去重、清除、跨会话、显式共存与性能证据见[执行报告](../testing/results/2026-12-02-terminal-form-inference.md)。

未复用外部终端/Agent 代码，无新依赖或许可变化。Windows 原生窗口 WAIT? 文案/角色、最小化/隐藏/关闭、真实 Agent 帧格式、输入/滚动响应和长稳需后续实机验证；本轮交叉构建不替代它们。
