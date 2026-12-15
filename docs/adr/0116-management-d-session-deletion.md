# ADR-0116：管理 d 删除 Session，s 独立停止

2026-12-15，已接受。用户根据 [ae0e766d 的跨版本定位](../testing/results/2026-12-15-d-stop-altj.md)明确确认：管理模式按 d 并确认是删除 Session，删除成功后不保留可导航的停止视图；单独停止入口保留自身语义。关联 FL-004／FL-018、FR-02／FR-03／FR-11。

## 决定

1. 管理焦点在 Session 行，`d` 进入既有 beginSessionDeletion，复用 Delete 的审阅、默认取消、输入排空、原身份复验、Stop＋复验缺席＋SQLite tombstone 和成功撤销事件。不再把 d 交给 beginSessionStop。组标题的 d 沿原移除组合同，不删除成员 Session；终端焦点 d 仍是原生输入。
2. 保留 `management.delete` 的动作 ID／默认 d，但其 Session 行语义更新为删除；`management.delete_session` 继续默认 Delete，历史列表仍只使用后者。按动作的现有改绑／禁用机制生效，不增加配置 schema 或自动重写文件。禁用 d 不禁用另一个 Delete 别名，若需两者均禁用应分别设置空串。
3. 独立 UI 停止入口为 `management.stop`，默认小写 `s`，走既有 beginSessionStop／StopReviewed，仍有确认、默认取消、停止确认和保留只读视图／历史语义；CLI stop 不变。终端焦点 s 和 Delete 保持原生输入；大写 S 仍为设置。新增默认键与旧自定义键冲突时沿已有严格校验报错，由用户改绑，不静默覆盖。
4. 成功删除共用 forgetDeletedSessions：撤销整个逻辑 Session 的全部 Run 视图、warm、快照、recent、活动／待办和输入权限，后续所有 Alt 候选自然不含它；旧枚举／帧／创建回执不复活。Manager 的持久删除检查继续在 backend.OpenTerminal 之前拒绝旧身份。项目文件、Agent 历史及本应用带 Deleted 的只读审计记录保持。
5. 不通过全局排除所有 Exited、吞掉连接错误或清空末帧实现此语义。d 成功后不会走 Stop 的保留视图分支。独立 Stop 的视图合同与未知发现／断连合同不变；此前报告中的独立 Stop 只读激活重连缺口仍为单独工作，不冒充本轮修复。

## 替代范围

部分替代 ADR-0026 的 d 默认入口，以及 ADR-0079／0096 中“d 仍只停止”的说明；其停止／删除事务、身份、失败／未知、历史及外部文件合同继续成立。ADR-0099 的快捷键资格继续适用于尚未删除的停止视图，不赋予已 tombstone 的 Session 导航权限。

Alpha 7 保留历史 d=Stop 行为；本轮是源码语义更新，不是对旧包的原地修补或发布声明。[按键说明](../KEYBINDINGS.md)、[删除说明](../SESSION_DELETION.md)和[本轮实际回归](../testing/results/2026-12-15-management-d-deletion.md)分别记录操作及证据。

2026-12-15 发布门禁补记：Windows race 中一例 d 改绑测试在夹具初始化的 3 秒等待内未就绪，尚未进入删除断言；同源独立 portable 全套通过，故不能据此确认产品根因。现将该按键／删除夹具的既有 Session 元数据在 UI 启动前准备，按原场景测已有会话的操作；保留原 3 秒等待和全部持久删除／零重连断言，另增加失败时的读取状态诊断。冷元数据建库／写入合同仍由既有 Store／Manager 测试覆盖。首次失败、复验与最终发布结果见 [Alpha 8 报告](../testing/results/2026-12-15-alpha8-release.md)。

2026-12-15：本 ADR 的已实现切片已随 [Alpha 8](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.8) 发布，准确产品源 a1741d4e。正式 CI、草稿及公开匿名六附件验证见[发布报告](../testing/results/2026-12-15-alpha8-release.md)；不提升本 ADR 其余开放门槛，真实 CLI／Windows 实体交互与完整资源接受仍按各自证据记账。
