# 原生 Agent 决策提醒

Alpha 8 新增[只读 HTTP question 监听](ATTENTION_HTTP.md)：显式配置 SSE／完整 GET 和原 Run 绑定；不提交回答或审批，真实 CLI 待联调。

Alpha 5 已含[有界终端表单推断](adr/0086-bounded-inferred-terminal-forms.md)：无需 Agent 上报，从活动 pane 的标准帧观察窄格式 inline 确认，显示 `Possible terminal form (inferred; verify)`／WAIT?。仅内存、不记录表单正文；CLI attention-list/status 仍只返回可信持久事项。推断不是 ready／审批／完成证据，不自动输入。Alpha 5 原包不覆盖真实 Codex 编号表单或后台首次出现；原[验证报告](testing/results/2026-12-02-terminal-form-inference.md)范围保持。

后续未发布修复 [ADR-0093](adr/0093-observed-codex-selectors-and-background-forms.md)支持已验证的 Codex 授权／Plan 编号选择器，隐藏光标不再直接否定它；普通 composer 下方状态栏允许回答后双观察清除。每个既有 poll 最多读两个其他 psmux pane，单 worker／两秒总预算、16KiB 完整 live-grid；不读历史、不 attach／resize、不取 clipboard／bell，不写快照。后台没有光标元数据时仍不猜 inline `[y/N]` 输入边缘。切换、旧 Run、尺寸变化、截断、失败或过期回执受原身份／稳定性守卫；显式事项优先。工作台未运行、未识别格式和采样间瞬时表单不保证检测，静默也不判卡死或等待。真实 Codex、重放／宠物链与 Windows 待验分列于[本轮报告](testing/results/2026-12-03-codex-form-reminders.md)。


以下合作式接口原更新于 2026-11-27；[ADR-0049](adr/0049-native-agent-decision-attention.md)。实际范围见[原报告](testing/results/2026-11-26-native-decision-attention.md)，仍未完成品牌 Agent 合作式接入验收；上面的真实 CLI 画面探针不是线上模型或全品牌兼容结论。

Agent 终端里已有授权菜单、问题或选项时，由经过绑定的适配器上报事件。顶部已有留白出现 `! N need attention · Alt+N`，对应会话行显示 `!`。不会抢焦点或改变终端尺寸；点击汇总打开待办，按 `Alt+N` 回到原会话。看过仍为待处理，用户在原 Agent 界面操作；只有来源明确结束事件或已知 Run 退出才移除。所有新 UI 文字保持英文。

## 桌宠显示现有事项

Windows 工作台显式加 `--pet` 可复用同一份 pending 快照，点击仍走原事项核验和原终端导航，无需新增 Agent 接入。已查看不减少数量，工作台退出一起关闭；详见[桌宠提醒](DESKTOP_REMINDERS.md)。

## 接入步骤

沿用 [Agent API 的作用域与凭据](AGENT_API.md#1-调用约定与作用域)：固定 exe／bundle／runtime／namespace／state，先 `agent-bind --session SESSION_ID --run RUN_ID --token-file FILE`。不要在报告、日志、命令正文或提交中泄露私有文件内容；凭据持有者是合作式代理，不声明 OS 进程身份认证。

适配器为每次原生交互生成完整 32 位小写十六进制 attention_id，并在重试／恢复期间保留原 ID、版本和原正文；不同请求即使内容一样也用不同 ID。用参数数组调用：

```text
asd [同一套全局参数] attention-event --token-file FILE --event-file EVENT.json
asd [同一套全局参数] attention-event --token-file FILE --event-file -
asd [同一套全局参数] attention-list
asd [同一套全局参数] attention-status ATTENTION_ID
```

第二种从 stdin 读取单个 UTF-8 JSON 对象；不接受未知字段、尾随对象或超过 16 KiB 的输入。文件路径用参数传递，勿拼接 shell。示例：

```json
{
  "attention_id": "0123456789abcdef0123456789abcdef",
  "version": 1,
  "kind": "approval",
  "state": "pending",
  "title": "Allow this operation?",
  "detail": "Choose in the original Agent terminal."
}
```

kind 仅 approval／question；state 上报仅 pending／resolved／withdrawn。标题必填、单行、无控制字符、最多 256 UTF-8 字节；detail 可空，最多 8 KiB，沿用消息正文控制字符限制。version 为正 int64，针对同一事项递增。关闭事件也带相同 kind 和合法标题，不提供删除、自动批准或输入字段。

| 情况 | 保存结果 |
| --- | --- |
| 相同 ID／版本／完整正文重试 | 返回原最新记录；不重复提醒、不清除 viewed |
| 同版本正文不同 | 报错，调用方核对原事件 |
| 更低版本，包括迟到的关闭 | 忽略并返回最新版本；调用方须检查返回 state/version |
| 新 pending 版本改变标题／详情 | 相同事项更新，重新变为未查看 |
| resolved／withdrawn 先到 | 保存结束墓碑，旧 pending 不会复活 |
| 结束事项后更高版本 pending | 拒绝；新交互使用新 ID |
| 其他 Run／kind 复用 ID | 拒绝 |
| 已明确记录原 Run／pane 退出 | pending 变 invalidated；旧 Run 凭据不能继续上报 |
| 后端暂时断连／目标不再发现 | 保留请求，不能当成解决或 ready；UI 重新核对目标后才打开 |

调用返回非零、超时或回执丢失时，查询原 attention_id，或只用完全相同事件幂等重试；不要自动换 ID。版本更高不允许恢复已经结束的同一事项。调用成功也只证明事件已保存，不证明用户看见或已决定。

## 返回和状态分离

返回 AttentionItem：原事件字段，加 event_id（`attention_id.version`）、source、viewed_at（可空）、created_at／updated_at UTC 时间及 terminal_available。source 是原 Session/Run／后端身份快照；Manager 在实时工作区中投影当前显示名。时间为产品记录／查看时间，不是 Agent 实际提问或决定的精确时间。

`attention-list` 只返回 pending，按建立时间／ID 排序，最多 256 条；`attention-status` 可查结束墓碑。两者无需后端可执行文件，但仍打开／初始化或升级对应作用域数据库，并可能持久化已知 Run 退出的 invalidated；不是严格只读数据库检查。离线 terminal_available=false，不能根据保存的 source.TerminalState 推断现场可用。它们不返回任何批准／输入能力。

viewed_at 表示用户主动请求导航已核验；不证明连接最终成功、人已阅读或已同意。Alt+N 在连接前记录查看，因此连接失败仍保留 pending。不要把 viewed_at、通知点击、提醒消失或 Run 结束解释为 agent 接收决定／任务 completed。resolved 仅为来源显式结束该交互，不说明选择了允许、拒绝或哪一项。

pending 阻止本产品对该 Run 的新 `deliver`／`send --deliver` 和新 `claim`，不会自动撤销在途输入或暂停既有外部工作。已有 claim 的查询、续期、结果元数据，以及用户在原生终端的按键仍可用。接口中没有 approve／answer 命令。

## 恢复、容量和适配责任

数据库 schema v9，v1–v8 事务升级；先保存旧备份并固定已验证构建，旧程序不得写新库。元数据备份包含事项／墓碑／已查看状态；恢复后必须重新发现原 Run，备份不是原生表单恢复。全部 scope 合计最多 256 个事项，包含结束墓碑，满额拒绝新建，不自动淘汰；当前没有清理／归档 API，长期使用前须另补维护合同。

尚无通用屏幕识别或自动安装 hook。真实适配器须先证明来源绑定、稳定请求身份、版本／关闭关联，重试与进程退出处理，且不能通过 hook 决策输出改变原生授权行为。比如当前 Claude Code PermissionRequest 文档没有稳定 tool_use_id 的保证，不能直接假设某个 hook 字段足以去重和关闭，见 ADR-0049。

本轮只提供 UI 运行时的应用内提示／定位；桌面通知、声音、系统激活、稍后提醒、全屏 attach 可见通知、后台 Host 和真实 Agent 适配没有交付。UI 外显式生产者保存的事件可在重新打开后读取，但没有生产者运行时不会凭空检测授权菜单。

## 待办中心与稍后提醒

按 `Alt+A`、管理模式 `t` 或点击顶部汇总。`Tab` 切换 All／Due／Snoozed，方向键选中；`s`／`S` 稍后 10／30 分钟，`u` 恢复。`Enter` 重新核验原事项并打开原终端，`Esc` 返回。已查看、暂停、到期均不解决事项，也不发送答案。暂停仍阻止自动投递／新领取；改动后的提示清除旧暂停，相同内容只升版本则保留。

复用最多 256 条，关闭时不新增常驻组件；到期通过现有轮询，退出 UI 后不承诺持续提醒。SQLite 升至 v10，旧程序拒读；详见 [ADR-0056](adr/0056-bounded-attention-center-and-snooze.md)。

2026-12-02 [iTerm2 状态对照诊断](testing/results/2026-12-02-iterm2-status.md)：桌宠 FREE 是“无待提醒事项”，LINK 是“观察未知”，均不证明 Agent 空闲／工作。一次 Workspace 错误即切 LINK 的现状已用隔离模型复现，当前终端可以仍正常。后续分离连接／鲜度／任务语义的方案尚未实施；现有显式／推断权限边界不变。

## 提醒观察与连接状态（ADR-0089，本地已实现）

[ADR-0089](adr/0089-bounded-attention-freshness-and-stream-health.md)替代过去一个 known bool 的投影：成功读取完成时刻、观察 fresh/stale/unavailable、原 Session/Run/pane 的 stream 健康分别保存。重绘、表单采样或重复发布不延长 15 秒观察窗口；迟到回执按其完成时间判定，只有新的成功读取恢复鲜度。

没有待提醒事项：fresh 显示 FREE；窗口内 stale 显示 FREE?。本地 ADR-0097 候选将无基线／过期显示为 SYNC，仅已确认原流失败显示 LINK；旧 Alpha 仍沿 ADR-0089 将无基线／过期显示 LINK。仍有到期 pending 时，显示 WAIT／WAIT? 与最后观察数量，目标不可达不遮盖其他待办。问号可能来自表单推断、观察过期或目标不可达，内部来源分开；FREE 不代表 Agent idle，LINK 不代表任务运行／阻塞。原生动画和点击会按当前时间检查过期，隐藏后点击也不获得陈旧权限；重绘不能续期。见[本地实现证据](testing/results/2026-12-03-terminal-transport-implementation.md)，尚非完整 v2 健康监督或 Windows 验收。

宠物、Alt+N 和直接导航均要求 fresh、当前到期且原目标可达，再执行既有 OpenAttention/version/Run 核验；迟到 OpenAttention 回执也重新检查。过期点击只恢复工作台，不回答／批准／写终端。观察不可用不会把真实 pending 自动解决或撤回；来源退出／清除、暂停和显式事件优先级保持。

实际验证、资源与 Windows 边界见[报告](testing/results/2026-12-02-observation-status.md)。任意自定义 Agent 的内部 running/idle 仍需可观察信号；当前没有宣告 OSC 7501／21337 或将 host_progress 当 waiting_user。
