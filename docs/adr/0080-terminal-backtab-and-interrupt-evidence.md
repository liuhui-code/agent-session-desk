# ADR-0080：终端 BackTab 映射与中断修复证据边界

2026-12-01，按用户明确要求接受。关联 FL-012/018，补充 ADR-0015/0016 的输入适配；保留 ADR-0079 会话删除提交。

固定发布后端把 `S-Tab` 编成 `ESC[9;2~`，不能经其 named_key_record 转成 Shift+Tab；固定 UV 解码器也不识别该序列。相同后端的 `BTab` 则使用 `ESC[Z`，可表达 BackTab，VT 读取模式还可转换为 VK_TAB＋Shift 记录。证据来自固定发布归档，不以最新 master 代替。

只在 `workspaceTerminalKey` 将纯 Shift+Tab（允许锁定状态位）映射为 BTab，位于已完成焦点／可配置绑定决策之后。普通 Tab、Ctrl/Alt 等额外修饰组合、管理焦点和模态不变；不改通用 SendKey、后端二进制、ConPTY、协议／配置／数据格式，不增加驻留状态或依赖。默认绑定将 Shift+Tab 交给终端，自定义已占用该键的动作仍优先。

回归覆盖实际 Model→FIFO→OpenPSMux/SendKey 控制连接；固定源码提取的分发表达式／写入函数与固定 UV 解码器分别验证 VT 和合成 Win32 key-down 表达。派生夹具带来源摘要，通过原函数探针重新生成比对，不把夹具或 API double 当真实 ConPTY。

用户补充 Ctrl+C 在普通终端可用、应用内启动本地 Agent 始终无效，故继续优先查两条启动／输入路径的差异，不将焦点／选区／复制模式直接判为现场原因。现有中断路径需前台身份、控制台模式、成员归属及信号结果才能确认；本轮证据不足，不改 Ctrl+C，不增加中断重发、强杀、广播或全局模式修改。仅凭 named_key_record(03)=None 不能认定丢键：微软对应 Terminal tag 源码另有 03→Ctrl+C 记录的处理，且不能将该 tag 等同于固定 SDK DLL。

实际 RED→GREEN、本地检查和具体剩余缺口见[本轮报告](../testing/results/2026-12-01-backtab-fix-and-ctrl-c.md)。Windows 测试机未启动，本轮不尝试连接；同 Agent 原生直跑／应用内、两种焦点、模式和原会话隔离仍待实机验证。接受设计／本地通过不代表 Windows 现场问题已全部修复或可以发布。
