# ADR-0089：有界观察鲜度、原终端健康与桌宠状态分层

2026-12-13：[ADR-0105](0105-pet-session-activity-aggregation.md)替代桌宠空状态投影：全部会话空闲才 FREE，待人工优先 WAIT，其余 RUN；身份／鲜度与点击授权规则保持，历史证据不改写。

- 日期：2026-12-02
- 状态：已接受／本地实现，Windows 桌面与真实 Agent 待验
- 关联：FL-012/020、FR-14；补充 ADR-0006/0057/0086，替代 ADR-0051/0065 中“观察未知或任一目标不可达就整体 LINK”的投影规则
- 用户授权：参考已固定的 iTerm2 方案形成 ADR，实施已证实的状态问题修复；不要求外部 Agent 改造／主动调用 ASD

## 依据与本次边界

[固定 iTerm2 对照](../testing/results/2026-12-02-iterm2-status.md)已复现：原终端正常时，一次 Workspace 刷新失败就令 FREE→LINK→FREE；任一不可达待办还会掩盖其他可达事项。FREE 现有语义是“没有待提醒事项”，不是 Agent 空闲；LINK 不是任务运行／阻塞事件。

iTerm2 `c9b64756bb9968d2e6404961153e9f26634c8c70` 分开处理输出活动、shell 生命周期与程序状态。参考 [PTYSession 输出时间及滞回](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/PTYSession/PTYSession.m#L7457)、[有界程序状态与优先级](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/iTermProgramStatus.swift#L294)、[迟到命令结束的序号保护](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/VT100/iTermProgramStatus.swift#L828)的分层／鲜度／身份原则。仅参考机制，不复制 GPL 实现；无新依赖。

本次实现已有证据足够的观察与投影层。侧栏输出活动仍是 ADR-0057 的独立信号；可信待办与有界表单推断仍按 ADR-0006/0086 分开。没有借本轮宣告完整 Agent running/idle、OSC 7501／21337 或 shell 生命周期支持，也不把进度／低 CPU／静默猜成 waiting_user。

## 决定

用 `session.AttentionSnapshot` 代替无时间的 `items, known bool` 回调。快照分别包含有界 Items、ObservedAt、Freshness（fresh／stale／unavailable）与原活动 pane 的 StreamObservation（未观察／已连接／实际失败及 Session/Run/BackendID）。已有 AttentionItem 的显式／推断来源、pending/version、暂停及生命周期保持，快照不新增持久状态。

1. **时间来自完成的读取。** 只在当前 generation 的 Workspace／List 成功回执接纳时保存其 worker 完成时间。不能用 Update 收到回执的时间替代；迟到的成功也可能已经过期。失败不推进时间，表单 poll、重绘、查看／稍后、重复发布和点击都不能延长它。未知／零／未来时间不授予导航权。
2. **有界鲜度。** 选择 15 秒有效窗口，沿用现有活动观察鲜度的量级作为本次显示／导航容错选择，不是平台响应保证。窗口内刷新失败保留最后观察、立即标 stale；窗口外或没有成功基线则 unavailable。成功新读可恢复 fresh。长期错误不得无限保留未标记 FREE，也不因重复失败滑动延长窗口。
3. **原流独立。** `failWorkspace` 在原身份仍可核对时立即发布 StreamFailed，不等待下一轮发现。流失败不等于 Run 退出或事项解决；流未观察（例如临时关闭视图／辅助 attach）也不伪造实际断流。一个失败目标仅影响严格相同 Session/Run/BackendID，不能污染其他 pane。
4. **待办优先且不虚构完成。** 当前到期 pending 仍显示数量；目标不可达或观察过期只加不确定标记，不删 pending，不让一个目标把全部提醒覆盖成 LINK。只有来源自身的现有生命周期才能结束／移除事项。
5. **显示与权限分开。** 展示最后观察不授权操作。宠物与工作台使用同一 Freshness／原目标可达性检查；仅 fresh、到期且可达的当前事项可提交导航意图，随后仍经原 Manager.OpenAttention／Session/Run/version 校验和输入排空。过期点击只恢复原工作台，键盘入口提示并复用现有单 worker 刷新。迟到 OpenAttention 回执再次检查当前观察，不能越过已失效的导航条件。无自动批准、代答或终端输入。
6. **界面繁忙时也会老化。** 桌宠在已有动画／paint 路径纯计算观察年龄；没有新增 timer、轮询、goroutine、队列或每会话驻留进程。隐藏时不需要动画计时，点击按当前时间检查、重新显示时再老化。有效期到达的实际显示受既有动画周期影响，不承诺恰好在第 15 秒绘制。新鲜同值快照更新期限而不重新 paint／重置眨眼，原位置锚点保持。

## 投影表

| 当前观察／原流／到期待办 | 桌宠 |
| --- | --- |
| fresh，无 pending，无实际流失败 | FREE：没有待提醒事项，不证明 Agent idle |
| 有成功基线、窗口内 stale，无 pending | FREE?：最后观察为空，但现在不能确认 |
| 没有基线／已过窗口，无 pending | LINK：当前观察不可用，不证明进程死亡 |
| 原目标实际流失败，无 pending | LINK：及时暴露原连接问题 |
| fresh 的显式、可达 pending | WAIT 与数量 |
| 推断 pending、stale／unavailable 或含不可达目标 | WAIT? 与最后观察数量；不遮盖其他可达 pending |
| 已确认来源清除／Run 退出／删除 | 复用既有失效规则；新成功快照据实更新 |

`?` 统一表示需要核实，内部仍区分“内容推断”与“观察不新鲜／目标不可达”；不能将 stale 写成 Inferred，不能修改来源事件。姿态和 caption 只沿用现有四种图像／已有字符，颜色、尺寸及 spacing tokens 不变。辅助 attach 会暂停全局观察，窗口内 stale 而非立即伪造断开；到期仍 unavailable。

## 资源、兼容与后续边界

同一工作台的最新快照，上限仍 256 项，至多一条原生活动更新唤醒；无表单正文新存储、输出轨迹或输入内容日志。新增的是一个成功读取时刻及标量健康信息；纯投影无额外分配，实际基准另记，不能视为 Windows 进程内存验收。SQLite v12、TOML、psmux 和便携包格式均不变。

内部 Go `Options.AttentionObserver` 与 Companion.Publish 改收一个 AttentionSnapshot，替身／Windows 测试相应更新；没有新增 Agent 必须调用的 CLI／协议。历史诊断测试已转为新投影回归，历史原始日志不覆盖。

现有 psmux 的 host_progress 没有完整来源事件时间／任务语义，OSC 7501／21337 未进入当前传输；本轮不添加未被使用的字段、不回复未支持能力探测。后续应在实际后端边界补有界、带身份／序号的原生状态，再将可观察证据接到独立任务状态；不能从重绘／画面 hash／命令标签伪造。本次不承诺识别所有自定义 Agent 的内部工作或表单。

RED→GREEN、同 Run／迟到／长期失败／资源基准与 Windows 待验见[实际报告](../testing/results/2026-12-02-observation-status.md)。不连接日常 Windows、不部署／推送／发布；实体行为与资源验收保持开放。

2026-12-03：用户授权的[ADR-0097目标设计](0097-bounded-terminal-transport-and-independent-health.md)进一步区分transport健康、画面同步与metadata鲜度，规定仅实际连接失败用LINK、观察不可用／恢复用SYNC。后续本地候选已实现上述投影分离，见[RED/GREEN证据](../testing/results/2026-12-03-terminal-transport-implementation.md)；本ADR的15秒、权限和待办语义保持。完整 v2 control/pong监督及Windows仍未实现／验证；旧已发布Alpha仍按本表投影，不宣称现场已修。
