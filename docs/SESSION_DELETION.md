# 删除本应用中的会话

本文按开发版 [ADR-0116](adr/0116-management-d-session-deletion.md)说明管理 d 删除、s 独立停止；公开 Alpha 7 的 d 仍是停止，新行为尚未发布。持久删除的对象／事务范围沿 [ADR-0079](adr/0079-reviewed-session-deletion.md)，本轮验证见[实际报告](testing/results/2026-12-15-management-d-deletion.md)。

在管理模式选中 Session 行后按 **Delete** 或 **d** 进入同一审阅删除流程；已停止而不在侧栏的会话，可在 **h 历史列表**选中任一该会话记录后按 **Delete**。删除的是整个逻辑 Session，不是那条历史 Run。组标题行的 **d** 仍只删除组结构；新增 `management.stop` 默认 **s** 只做停止确认，CLI 的 stop 不变。**x** 仍只关闭视图。终端焦点下的 **d**／**s**／Delete 继续传给原程序。

确认框先核验并显示当前名称、完整 Session、最新 Run、程序、应用历史数量和影响。默认 **Cancel**；Enter 默认取消。确认运行中／仍有后台退出画面的终端时，按钮明确为 **Stop and delete**，可能丢失未保存工作。先处理已接受的终端输入，再打开确认，不向表单重放之前按下的 y／Enter；未完成或窗口过小的预览不能确认。

成功后：

- 该 Session 从会话列表及恢复入口移除，其所有应用 Tab 关闭；其他 Session/Run 和分组保持。
- 撤销本应用对该 Session 的 Agent 凭据，失效待提醒事项，不回答或批准 Agent 表单。
- 本应用历史和有界屏幕记录保留供只读核查，历史显示 **[Deleted]**；不提供“撤销删除”或从该记录恢复的入口。
- 不读取、遍历或删除项目目录、项目文件、Agent 自身会话历史。全局配置、最近成功启动配置及其他会话也不随之清除。

停止终端和写数据库不能作为一个事务。若停止后 SQL 失败，原终端可能已经停止，但删除未确认；界面保留记录并提示返回刷新。不要把失败当成原进程已恢复，也不要自动重复确认。后端未知、多终端身份冲突、名称／归属／Run 集合已变化或未决恢复启动时拒绝，并要求重新核查。

快捷键沿用 keybindings.toml，`schema_version` 仍为 1，程序不自动重写：

```toml
schema_version = 1
[management]
delete = "d"
delete_session = "delete"
stop = "s"
```

均可改绑或空字符串禁用。`management.delete_session` 对管理模式和历史删除入口一致生效；`management.delete` 在 Session 行进入删除、在组标题行删除组；`management.stop` 只停止。直接执行 Agent 的快捷键由终端焦点处理。本次 d 变更与 stop 分离见 [ADR-0116](adr/0116-management-d-session-deletion.md)。

metadata.sqlite3 事务迁移至 **v12**，新增作用域内删除标记；界面配置仍 v7。旧 v11 程序拒读新数据库，更新合同也拒绝 v11/v12 仅程序切换。使用新开发构建前正常关闭旧 UI 并保留有效元数据备份；不要通过改 user_version 或删库降级。原备份保留其原 schema。新记录按持久标记过滤，重开和迟到发现不会复活；这是逻辑删除，不是数据安全擦除，归档策略仍另行待办。

2026-12-03 跟进：[ADR-0096](adr/0096-deletion-revokes-workbench-references.md)让已打开工作台在正常刷新中核对其持有 Session 的明确删除标记；不能把普通列表缺席直接当删除。成功回执或刷新确认后，清理目标所有 Tab／最近访问／画面缓存／活动标识及待办／桌宠发布。Alt+J/K、数字、Alt+P 和 Alt+N 不再保有该目标，旧创建／恢复／提醒回执不能重新加入它；其他会话的连接和已接受输入保持。恢复列表过滤 Deleted，应用历史仍只读保留。实际本地回归、Windows 交叉编译和原生待验项见[专项报告](testing/results/2026-12-03-session-deletion-lifecycle.md)。
