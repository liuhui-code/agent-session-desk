# ADR-0109：视图拥有的光标角色与实时视口派生

日期：2026-12-13。状态：接受／实现；Windows 局部验证与交付以专项报告为准，完整实体验证仍开放。

## 背景

ADR-0108 曾用连接级 wheelBrowsing 位和默认复制光标选择修正滚动后的光标观感。该模型在 A-B-A 连接替换下失败：断开清除了临时位，但后端历史页与复制光标仍在；新连接默认选择复制光标，再次把它画到原输入位置。

先前的一个断开测试写入了错误期望：它把“断开清除连接位后恢复复制光标”当作正确行为；真正需要验证的是视图（Tab）在 SessionID/RunID 上的角色，以及最新终端帧的光标可见性。

## 决定

- 默认输入光标渲染只从最新已应用终端帧和可见实时视口派生；移除连接级 wheelBrowsing 临时位。
- 显式复制导航角色属于 Tab 视图；角色记录当前 SessionID/RunID，不属于可替换的连接。
- 该角色在连接替换、Tab 重排后继续有效；用户改为滚轮浏览／粘贴时切回默认角色，或在确认进入实时模式后结束。角色只是显示意图，不证明后端模式已改变或输入已成功。
- 角色不得转移到新 Run 或新打开的视图。
- 选区光标与搜索光标继续独立，由后端提供坐标；默认渲染不得抢走它们。
- 缓存、连接中、待排空输入及未越过 applied-state fence 的帧不能清除原视图角色；迟到旧代次消息沿既有身份检查拒绝。

本变更不改变协议、运行库、schema、传输或依赖；不新增历史副本，不重放输入。全部样式继续来自原 design tokens。

## 机制参考

iTerm2 固定 commit `c9b64756bb9968d2e6404961153e9f26634c8c70`：

- [iTermTextDrawingHelper.m:4610](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/Drawing/iTermTextDrawingHelper.m#L4610)：可见行裁剪。
- [PTYTextView.m:2155](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/TerminalView/PTYTextView.m#L2155)：普通光标与复制光标分开。
- [PTYSession.m:3025](https://github.com/gnachman/iTerm2/blob/c9b64756bb9968d2e6404961153e9f26634c8c70/sources/PTYSession/PTYSession.m#L3025)：按会话持有视图。

GPL v3 源码仅作为机制参考，不复制实现。ASD 继续使用后端的唯一终端／历史权威，不声称复制了 iTerm 的本地 VT／绝对坐标引擎。

## 验证与交付

[本轮记录](../testing/results/2026-12-13-cursor-lifecycle.md)分别列模型、Windows 原生、完整检查与交付，不把源码参考当作平台接受。

ADR-0108 的既有报告保留为当时局部证据；其连接级滚轮意图和默认复制光标选择被本 ADR 取代，不视为覆盖 A-B-A。

## 重新评估

发现新的跨视图／Run／同步边界失败时，以同一最新帧和视图角色合同扩充回归；不恢复连接级事件标记或自动重放终端输入。
