# ADR-0103：原生程序信号贯通至会话状态

日期：2026-12-13。状态：接受／本轮有界实现、Windows原生及桌面验收完成，完整包已旁置交付；用户明确授权记录 ADR 并完成后端→v2→UI→Windows 验证。补充 ADR-0006/0089/0097，替代 ADR-0057 以画面摘要作为主要活动依据的部分。关联 FL-002/012/015/018/020、FR-02/11/14。

## 问题与来源

当前 UI 的100行 Preview 摘要、三秒近期变化和有限表单识别，不能表示程序真实工作、空闲或等待人工。v2帧尚无原生信号字段。参考此前固定的 [iTerm2 状态研究](../testing/results/2026-12-02-iterm2-status.md)及官方 [Program Status](https://iterm2.com/documentation-session-status.html)、[OSC 9;4](https://iterm2.com/documentation-escape-codes.html)、[Shell Integration](https://iterm2.com/documentation-shell-integration.html)。只参考公开协议，独立实现；不复制 GPL 源码，不伪装终端身份，不安装或修改用户 Agent hooks/配置。

## 决定

1. 原生 parser 在真实 print／相关 C0 输出时累计饱和 output_seq并保留原生单调时钟的最近输出时刻，读取时只投影output_age_ms；独立 bell_seq 只观察 BEL，不消费既有铃声。resize、copy、UI重绘和查询不制造输出事件。保留一个最新观察，无输出正文／历史副本。
2. 解析已有输出中的 OSC 133 命令边界、OSC 9;4 原生进度及 OSC 7501 程序状态。显式程序状态优先；进度仅证明进度状态，暂停不冒充待批准，BEL仅为需要查看的终端提醒，查看只确认已观察到的铃声计数而不解除显式blocked／error。仅实现所列信号子集，不实现OSC7501能力查询回复。没有这些信号时，真实工作状态为 unknown；画面静默不再冒充 Agent idle/ready。
3. OSC 7501 每 pane 至多8个有界 task id，单id至多128字节，控制消息总参数至多4096字节；不存消息／标题／表单正文。blocked > error > done > working > idle；重复同状态保持事项 occurrence，不被别的 working 覆盖。容量超限保留已有已知等待并标不完整；非法报告不替换已知状态；清除和 shell 新 prompt 使旧程序状态失效。未知程序内部状态不推断为完成。
4. 原生观察通过协商的 program-observation-v1、有限标量 v2 metadata和只读背景格式读取贯通。绑定继承原 backend/pane epoch与Session/Run身份；delta保留完整metadata，信号变化也唤醒已连接视图。复制冻结的画面仍观察原 live parser 的信号。旧 runtime 缺能力可继续原终端输入，但状态明确无原生依据，不虚报精确空闲。
5. 当前活动连接复用原帧；后台至多一worker、每轮两个原pane、两秒总deadline、有界轮转与鲜度，输入／连接／切换优先；同一poll必须先固定被动采样资格，再排入自动refresh，避免refresh自身的pending永远饿死后台采样。清除／删除／换Run拒旧回执；未知或失败不变成idle，不延长观察时间。保留有限表单推断并标来源；显式程序等待优先。提醒只导航原终端，不授予批准／自动输入权；查看不解决程序仍报告的blocked。原生信号形成有界的临时聚合状态提醒，不是可信 Agent 的逐批准 request id，不进入持久批准／自动队列授权；多个 task 并列切换不宣称逐事项生命周期完整。后台读取鲜度为15秒；进度15秒无新报告即未知。前台已经应用的状态只在同一健康受监督的v2连接中跨静默保留，既不伪造新观察时间，也不证明Agent进程存活。
6. 所有样式由现有tokens组合。转圈明确分终端活动与报告working；原生idle／done使用空闲标识，blocked及终端提醒使用!，故障／同步／未知保持独立。选择输出、复制、缩放或切换不当作程序状态变化。

## 验收与运行包

按一条行为 RED→GREEN推进：相同文字重复输出、静默但显式working、blocked期间另有working、重复blocked去重、恢复／idle／clear／新prompt、同pane重连、复制冻结与live状态、旧Run／删除迟到事件、容量／畸形消息、后台观察失败与原生缺能力。Go协议peer和原生parser分开记；Windows用真实进程和真实Agent（隔离配置／受控模型）验证运行→人工→恢复→空闲，实际终端点击另列。完整Go/race/vet/mod/source/catalog检查及runtime来源／hash均留证。

新增runtime必须旁置并验证完整包，不覆盖运行中的旧server，不停止用户Run，不绕过更新器跨runtime兼容检查。既有Run只能报告其实际支持的信号；完整新能力不得归给旧进程。每轮实际实现、失败、验证与demo交付见[实际报告](../testing/results/2026-12-13-program-observation.md)，未实际通过的门禁继续开放。
