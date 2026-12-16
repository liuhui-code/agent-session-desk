# ADR-0115：会话列表 + 只创建 Session

2026-12-15，原决定；2026-12-16 入口选择由 [ADR-0121](0121-native-host-plus-session-intent.md) 更正。侧栏 + 是对用户目标的误解，撤除。以下保留历史实现与发布记录，不作为当前入口要求。

2026-12-15：用户明确限定当前工作台的 + 按钮：走既有新建 Session 流程，创建后出现在会话列表，可切换使用，不自动创建独立 Tab 或系统终端窗口；P 预置入口保持 ADR-0114 行为。关联 FL-001／FL-003／FL-018、FR-01／FR-03／FR-11。

## 决定

- 当前源码按 ADR-0041 已移除旧 Tab 条的 +，不存在可改绑的产品点击分支。将产品 + 放在会话列表上方原有留白行；不是重建 Tab 条，也不改 Windows Terminal 自己的 + 或全局宿主配置。按钮文字和样式统一使用 design tokens／现有样式。
- + 打开现有名称／首条命令创建表单，标记本次创建为 listOnly；保存、命令参数、目录／环境、Start、最近启动记录、失败／不确定结果守卫继续沿既有流程。Ctrl+S／确认按钮才提交，取消不创建。
- 成功回执按 Session／Run 幂等合并进列表、选中并展示 Enter 提示，保持原活动 Run，不向 workspace.tabs 追加独立视图。列表 Enter／双击仍沿既有会话切换路径在当前工作台打开；这属于用户后续明确打开，不是 + 自动开 Tab。空工作台与 Start 前发现／后回执的两种顺序都不能自动初始化 Tab。
- + 导航仍先排空已接受输入；后续输入不重放。按钮只有实际可见时可点，隐藏侧栏／不足空间不暴露命中面。提醒与按钮共享顶部留白但使用不重叠矩形；不增加终端或列表行数，不挤占原生输出。
- n／N、P、CLI、恢复和其他入口的启动／打开行为保持。尤其 P 仍使用 acceptLaunchedSession 新建并聚焦产品 Tab。SQLite、配置 schema、runtime 和宿主窗口配置不变。

## 验证

[本轮实际报告](../testing/results/2026-12-15-add-session-button.md)记录 RED、定向回归、完整检查与平台边界。本地模型与编译不等于 Windows 桌面实际点击接受；没有更新用户 demo 或发布。

2026-12-15：本 ADR 的已实现切片已随 [Alpha 8](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.8) 发布，准确产品源 a1741d4e。正式 CI、草稿及公开匿名六附件验证见[发布报告](../testing/results/2026-12-15-alpha8-release.md)；不提升本 ADR 其余开放门槛，真实 CLI／Windows 实体交互与完整资源接受仍按各自证据记账。
