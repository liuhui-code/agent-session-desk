# ADR-0124：DevEco Code 原生表单的有界提醒

- 日期：2026-12-16
- 状态：用户漏报后的适配修复，已实现；本地验证与 Windows／真实 CLI 分开
- 关联：FL-020／FL-018、FR-14／FR-11；扩展 ADR-0086／0093，保留 ADR-0006／0117

用户报告 Alpha 9 中华为 DevEco Code 停在提问或审批时，列表和宠物均无提醒。代码核对确认：原屏幕识别只覆盖 Codex 选择器与窄 inline `[y/N]`，不覆盖 DevEco 的左边线面板、水平审批按钮及 question 操作条。HTTP 监听默认关闭，且必须明确配置端点与原 Session/Run 绑定；已实现通用 HTTP question 能力不能解释为默认支持 DevEco。此次不再要求用户提供版本或本地复现材料作为处理前提。

在原 formwatch 中增加独立 DevEco 视觉适配边界；前台完整原生帧与后台已核验 live-grid 都走同一识别器。识别必须同时满足左面板边线、完整固定操作条和对应内容结构：审批的标题／Allow once、Allow always、Reject，或连续编号答案／Review 页面。覆盖窄窗上下排列、宽窗无分隔边线的原生侧栏、自定义答案、多选和确认／拒绝子表单；不以低活动、无输出或任意 question／permission 关键词作为依据。宽窗侧栏列由完整操作条之后的留白或下方仅右侧内容推导，不写死窗口或上游侧栏宽度。

保持已有 750ms 稳定双观察、32 项上限、16KiB／4096 run 单次扫描预算与后台单 worker／每 poll 至多两 pane。相同表单的选中标记与右侧栏变化不改变摘要；新发生、消失后重现、换 Run 等沿原 occurrence 规则处理。不完整审批是未知，不能当作确认消失。只保存摘要、原 Session/Run/pane 和固定提示，不保存表单正文。

DevEco 审批提示的 Kind 为 approval，提问为 question；两者始终 Inferred，经现有列表／全局待办／AttentionObserver 到宠物 WAIT?。不进入可信事件库，不获得自动投递、回答、批准或 ready 能力。显式事件优先、查看与解决分离、snooze、断线不等于解决、旧代次不得串源等既有合同保持。

公开源码参考来自第三方 DevEco 镜像的 `0.1.0-TD.4` 分支快照，**不是官方当前 stable 的同一性证明**。夹具是依据该源码结构人工构造的合同输入，不能标成真实 DevEco 录屏。已核对官方 npm stable 元数据／启动包装为 0.3.1-stable；未执行其 native binary、未登录或改写用户配置。原生格式、中文操作条、被裁掉操作条的极窄画面及其他未声明界面不作兼容保证；视觉完全相同的裸示例仍有推断误报边界。可信 HTTP question 仍需独立配置，单独 POST permission 不能发现新审批，本次不提交任何 POST。

来源、RED→GREEN、UI／宠物组件回放、完整本地检查与尚未执行的 Windows 实机项见[实际报告](../testing/results/2026-12-16-deveco-attention.md)。本次源码修复不改变已发布 Alpha 9，不自动提升真实 DevEco／Windows 接受或触发发布。
