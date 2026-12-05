# 终端 checkpoint 自动同步与接管回执

权威为 [ADR-0097 §4.36](adr/0097-bounded-terminal-transport-and-independent-health.md#436-完整画面接管回执与有界变化通知实施中)。这是显式 v2 候选的阶段B实现，不是行增量或默认启用；[实际证据](testing/results/2026-12-05-terminal-automatic-checkpoints.md)单列 Windows 和剩余门禁。

## 协商与通知

可选 `view-notify-v1`，位4096，沿原AUTH／capability／bind确认。它依赖已有base，不暗示`line-delta-v1`。显式Go交互factory仅在已验证offer包含4096时选择它；只读手动Core保留原ACK／Checkpoint合同。正常runtime不广播、不注册v2；测试注册仍只在隔离fixture构建中存在。

后端原Main已有循环比较当前可见parser身份／修订、尺寸、cursor shape、copy authority、copy原点及squelch状态，不扫描可见格或历史。状态文本和prompt byte cursor使用与capture相同的有界投影，逐字节比较，不用时间戳、指针或内容hash代替相等。原Main循环也观察状态到期；不新增timer、轮询连接或每帧worker。

每client最多一个dirty描述与一个announced标记。原writer在Idle状态发送一次：

```json
{"schema":1,"type":"view_changed","binding":"<32 lowercase hex>","view_epoch":1,"seq":1}
```

这是已发布基线的失效提示，不是新的画面、事件消费credit、input-written或health证据。固定schema拒绝未知／重复字段、零／未来序号和外部binding。原writer按完整control记录写出；不含正文、链接、输入或剪贴板。

Go原reader只合并成一个预付信号；原Connection.Next沿既有UI读取预算、输入gate和原binding取最新完整checkpoint。capture准入与清除旧信号共用原Core锁；已pending的capture覆盖旧基线通知。后端在同一次一致capture中登记新基线：parser修订取自Snapshot的同一parser临界区，不能在编码完成后取新revision为旧画面背书。capture之后的变化再产生下一次通知。没有队列化中间画面或新增goroutine。

协商通知后，普通`input_written`不再强制取屏：它证明native写入，不证明parser／画面已变。通用输入路由等待真实变化，覆盖文本、按键、paste和程序mouse，不逐个键特判。resize／copy／wheel等花掉原view信用的mutation仍沿`requireStateCapture`建立新基线；显式Refresh和未协商通知的旧手动路径保持。实际无回显PTY已消费输入而无输出时，不制造一个checkpoint；稍后真实输出仍能唤醒。

## ACK与交互权限

`PSMuxV2Connection.Next`完成typed校验、投影及不可变Screen接管后，沿原16KiB预付progress子池排队ACK，不等待Model.Update或宿主paint。原Write实际返回前不退休ACK owner；全池耗尽不借普通池制造进展。

`ApplyViewTarget`仍是单独的本地呈现授权：Session、Run、View generation、删除代次和当前FrameIdentity必须匹配；否则输入不能发送。重复呈现不再发第二条ACK；关闭／删除后的迟到Apply、通知或帧不能重新授权。后继capture仍受该适配器原gate及前一UI应用状态约束，不把慢UI变成无限接收／编码。

ACK仅证明传输接管；不证明宿主已经显示、native已经写入、Agent接收或任务完成。独立health继续使用实际控制回应，无输出／通知静默不构成流失败。

## 容量与兼容

- 每watch一个64KiB状态metadata buffer及固定descriptor，先从原native 32MiB池报价再分配；四个AppState weak槽固定有界。关闭先撤权，原Main清除对应weak槽，所有owner退休后归还。不保留VT行、历史或状态文本日志。
- Go额外一个固定信号纳入原8MiB Core预算；不提高2MiB消息、物理记录或事件限额。通知只在完整写出后累加结构计数／字节；失败仍锁存首因。
- 冻结copy比较可见parser；背后的live PTY输出不自动触发复制画面重建。其他client变更共享copy／状态仍使相关watch失效；同步基线按连接独立，不宣称选区独立。
- 新client＋旧runtime不协商4096，继续显式Refresh／操作后checkpoint。legacy／compact client不收v2通知。同pane慢watch不要求快client等待；旧实验v2发现器若不认识新feature仍按旧合同拒绝未知能力，不能称所有旧实验API透明兼容。
- 正常源与私有注册候选必须用独立Cargo target构建并检查入口，不能把共享target返回的候选缓存当正常runtime。

## 仍未完成

这里传输的仍是全量checkpoint。按已ACK基线的行替换delta、原子Screen组装、有限resync、完整A/B物理资源与公平性、C/D及固定portable profile验收继续独立推进。当前局部证据不关闭Windows纯闲置freeze／timeout，也不替代Windows Terminal、ConPTY、IME、宿主滚动条和8小时原shell测试。
