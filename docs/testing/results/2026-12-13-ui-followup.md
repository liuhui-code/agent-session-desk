# Windows UI 四项反馈复验

日期：2026-12-13。关联 [ADR-0099](../../adr/0099-interactive-navigation-resize-and-host-zoom.md)、FL-002/003/004/012/016/018。用户明确确认第二项使用 Delete 并确认删除，第四项希望复用空出的编号；不将 d 停止或 x 关闭等同删除。

## 已复现与局部结果

- 连续200次极端拖动，在被暂缓的原 writer 下填满64项队列，最终原终端仍为9列、当前内容要求94列。只合并未开始的连续尺寸后 GREEN；尺寸/文字/后续尺寸顺序边界单独通过。
- 原 UI/Manager/SQLite Delete 成功清理已有回归通过。新增真实 Windows psmux/Manager/SQLite 三会话测试（3.29s）也确认删除中间会话、Alt1/2/3/J/K/P 不返回删除目标。此时尚未应用快捷键新过滤，不把该通过冒充用户现场根因。另一个可重复 RED 确认：当前列表不再包含的保留视图仍占 Alt+数字位置；新过滤跳过未知缺席旧视图，保留原有效连接及明确 Stop 的只读导航；完整相关回归首先发现过度过滤停止视图，已修正后复验。
- 原默认编号 Delete tab_2 后表单给出 tab_4；同一真实 SQLite 删除流程改为 tab_2 后 GREEN，不重命名 tab_1/tab_3。
- 纯 Ctrl+wheel 原本导航侧栏/进入后端鼠标路径。UI行为 RED 后，统一宿主字号请求、单写入者/有界合并/失败停止回归 GREEN。私有 profile 更新与无关字段保留、取消/非法格式/错误profile/无portable/软链接拒绝单列。

DeepSeek 本轮只读检查调用返回 IncompleteRead，无有效结论或补丁，由 Codex 接管。Context7 查固定 Terminal 1.25.3131.0 后进一步核对同 tag 原源码：VT mouse 优先分支确实绕过 Ctrl+wheel 原生 zoom。新代码使用现有 Tea 消息与标准库，不升级依赖。

## 后续状态

完整 Go 检查、最终 clean Windows 产品与实际鼠标拖动/字号变化、用户 demo 交付和清理待实际结果补齐。上轮退出1等未解决门槛保持，不提前记为通过。
