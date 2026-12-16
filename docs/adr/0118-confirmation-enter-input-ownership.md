# ADR-0118：确认 Enter 不跨导航边界成为终端输入

2026-12-15，补充 ADR-0016／0106／0114／0115 的输入归属合同。关联 FL-001／FL-002／FL-018、FR-01／FR-02／FR-11。状态：已实现定向修复，实际平台范围见测试报告，不据此认定用户现场唯一根因。

## 问题与证据

初轮调查时，用户报告新建 Session 后目录提示持续刷新，类似不断收到 Enter；创建入口、构建版本及松开按键后的行为尚未确认。本地 main 是 `0f25c156`，产品版本 Alpha 8，产品源码与已发布 `a1741d4e` 相同。

用户随后确认：已发布 Alpha 8、Windows 10，侧栏 +／n／N，首命令留空或填写均发生，完全不操作仍持续新增。这条现场不能归因于确认键长按；本 ADR 修复的显式 repeat 缺口是独立问题，不能据此关闭现场报告。[无输入追查](../testing/results/2026-12-15-new-session-autonomous-prompt.md)记录默认 prompt、空首命令及原生 stdin/stdout 的进一步对照；[ADR-0119](0119-shell-reader-initialization-rollback.md) 独立修复补全初始化失败的回退。

确定性模型复现了一条真实输入路径：新建表单／P 预置的 Enter 确认，或 + 创建后从列表 Enter 打开，在异步回执切换到终端焦点后，同一确认键的后续显式 repeat 事件会被原输入路由发送到新 Run。连接期间还可以进入原有输入缓冲。三个入口的 RED 均实际记录到三次 `key:Enter`；不是只观察到提示符文字变化。

这能证明输入归属缺口，不能证明没有按键事件时 shell 会无限循环，也不能用来代替未知现场的原生输入记录。定时 Refresh、重新绘制、尺寸改变、shell 自身读行与确认键重复分别验证，不默认归因于缓存。

## 决定

在 Model 的模态／终端路由之前保留一个确认 Enter 状态：

- 普通 Enter 在创建表单、预置选择或管理导航中按下，后续明确标记 `IsRepeat` 的 Enter 仍归该导航动作，消费而不写入终端，即使异步创建／打开已经完成。
- Enter release、其他键，或者新的非 repeat Enter，结束旧确认归属。正常终端内部按住 Enter 的重复事件仍按原生输入发送。
- 不按时间去抖，不猜测物理抬键，不吞无 repeat 标记的新 Enter，不改宿主输入协议。没有 repeat／release 信息的 VT 路径不能可靠识别同一物理长按，保留这一能力边界。
- 键盘修改只作用于输入路由；不修改默认目录、首条命令、PSReadLine、刷新频率、原生屏幕或重连策略。首条命令仍只作为新 shell 启动参数执行，不作为 UI 文本／Enter 补发。
- + 创建后仍仅加入列表，P 仍打开新产品视图，n／N 继续既有创建语义；不改变 Session／Run／Tab 身份、持久格式或 runtime pin。

## 验证

[实际报告](../testing/results/2026-12-15-new-session-prompt-input.md)分别记录模型 RED→GREEN、空闲刷新／原 Run 重连、显式输入、真实 PowerShell PTY 与隔离 Windows 诊断；保留测试准备失败和未复现的分支，不把交叉编译、mock 或 CI 原生组件当作实体 Windows Terminal 现场接受。

2026-12-16：本 ADR 中已经完成的实现已随 [Alpha 9](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.9) 发布，受测产品源固定 bb3fa6c1；[同源 CI 与附件记录](../testing/results/2026-12-16-alpha9-release.md)单独保存。用户 Windows 实机不可用，本版未实测；原生宿主 + 改绑仍未交付，不把侧栏误加控件撤除算成该功能完成。此前准确源的局部原生证据不追认为本版实机接受。
