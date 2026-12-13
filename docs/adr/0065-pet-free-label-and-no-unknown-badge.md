# ADR-0065：桌宠空闲 FREE 与未知状态无角标

2026-12-13：[ADR-0105](0105-pet-session-activity-aggregation.md)替代桌宠空状态投影：全部会话空闲才 FREE，待人工优先 WAIT，其余 RUN；身份／鲜度与点击授权规则保持，历史证据不改写。

后续 [ADR-0089](0089-bounded-attention-freshness-and-stream-health.md)已实施观察鲜度与原流健康分层，替代本 ADR 中全局未知覆盖 pending 的规则；增加 FREE?，保留 WAIT?／数量。LINK 仍不证明任务状态，历史执行证据保持原义。

- 日期：2026-11-27
- 状态：已接受，按用户明确要求实现
- 关联：ADR-0051、FL-020；仅替代原空闲文案与未知角标的表现

无待提醒事项的桌宠文案由 ASD 改为 FREE，表示当前没有待提醒事项，不推断 Agent 空闲、ready 或任务完成。未知状态保留 LINK，去掉右上角减号及其底色角标；待批准／待回答仍显示原数量与 !／?。DEMO 标记、内部数量、提醒生命周期、点击导航及窗口绑定不变。

使用既有 bitmap 字体补齐 F／R 字形；尺寸、颜色、位置仍取 design tokens，不新增样式值、缓存或进程。验证用例、预览及执行边界见[报告](../testing/results/2026-11-27-pet-free-label.md)。

2026-12-02：用户报告 LINK 跳变后，[固定 iTerm2 对照与本地诊断](../testing/results/2026-12-02-iterm2-status.md)确认一次 Workspace 失败可在原终端连接仍正常时触发 LINK。当前语义仍遵守本 ADR；连接／鲜度／任务分层为后续提案，不将 FREE 重新解释为 Agent idle，不把研究记为行为修复。
