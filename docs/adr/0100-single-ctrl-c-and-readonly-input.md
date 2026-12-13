# ADR-0100：单次 Ctrl+C 投递与只读终端退出边界

- 日期：2026-12-13
- 状态：按用户严重问题反馈实施；实际 Windows 验证单列
- 关联：FL-002/011/016/018；ADR-0016/0079/0097/0098
- 部分替代 ADR-0097 的 v2 Ctrl+C 复用旧具名键 router 选择，其他键与 legacy 接口保持原合同。

## 决定

1. v2 正常终端 Ctrl+C 沿原 FIFO/输入序号、native receipt、credit 与排空屏障写入一次 ETX。固定 ConPTY 按目标当前 console mode 转换为中断或原生输入；不再同时调用旧具名 C-c 的显式 GenerateConsoleCtrlEvent 广播。按键策略仍生成语义 C-c，在复制模式完成 Applied ACK 后继续走原 CopyKey 取消，不可提前改成正文。
2. 实际观察到：旧路径在接受 Ctrl+C 的 cooked Windows 合成目标中，单次 UI 语义按键产生两次独立中断；受控观察器必须解除继承的 ignore 标志，未解除时的零计数不能证明无投递。单次重复投递可以导致目标提前退出，但尚不能断言已经完整复现用户那一个 PowerShell/命令提示符 Run 的首次只读原因。
3. 连接/输入失败撤销交互权后，连续 Ctrl+C 仅消费，不再从终端中断意图变成管理器退出。保留最后已观察画面及真实失败，明确 r Retry / q Quit；不自动重启、重连、重放未确认输入或伪装目标仍存活。健康终端 Ctrl+C、明确管理焦点 Ctrl+C 及明确 q 退出保留原边界。
4. v2 映射在原 copy 路由之后、实际输入准入之前进行，复用同一条输入、不增加 worker/预算，不修改运行包哈希、schema 或现有 Session/Run。Windows 实际按键、合成 raw/cooked 事件、测试模型与本地执行分别记录。

## 证据与未决

见[实际测试报告](../testing/results/2026-12-13-ctrl-c.md)。未复现的普通 shell 场景、测试驱动失败和退出异常码不得写成通过；不以单次修复关闭 Agent/桥接进程/全部平台/长稳/整体 UI 或发布接受。
