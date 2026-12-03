# Agent Session Desk v0.1.0-alpha.6

Windows x64 便携预发布。首次使用下载完整 ZIP 并解压到新目录；Start.cmd 默认 Anya。未签名；SHA256 用于字节核验，不是发行者签名。

## 本次修复

- **Command 直接填写 codex**：创建时按 PATH/PATHEXT 解析可执行文件及 Windows .cmd/.bat shim；批处理入口由应用内部使用系统 cmd，无需用户填写 cmd。支持直接命令参数、双引号、空参数和带空格路径；保留逻辑 Agent 身份及原始参数，不将内部批处理环境持久化。未安装或不在 PATH 时准确报错；默认 shell 保持，.ps1 仍需显式 PowerShell 入口。
- **Codex 表单与桌宠**：识别已验证的工具授权及 Plan 选择器，包括隐藏光标、编号选项及确认提示；两次稳定观察后显示 WAIT?，回答返回 composer 后清除。增加单 worker、有界的其他会话 live-grid 观察，切会话后仍可发现已支持表单。显式事项优先，推断不授予自动答复／批准权限，不保存表单正文或原始输入。
- 不是通用“静默即阻塞”检测。普通无输出、任务卡死仍不能据此判断；未验证的自定义格式／语言、截断画面和当前活动复制／历史浏览有覆盖边界。UI 退出后不保证持续监测。

## 验证层次

本地表驱动、隔离模型／状态生命周期、完整 ordinary／race／vet／模块与源码门禁已有证据。真实 Codex **0.173.0** 在本机隔离 PTY、独立配置及无凭据本地模型替身中产生真实授权和选择帧，再经固定终端解析器、Go 解码及工作台到宠物投影验证；这不是 Windows Codex 或真实云任务。

最终 Windows Server 2025 CI 执行原生后端、命令入口／参数回执、受控表单 live-grid 出现和清除、完整短资源标准、原生便携打包和旧版兼容 fixture。具体提交、运行和最终结果见仓库发布报告。

用户 Windows Terminal 上真实安装的 codex／其他自定义 Agent、实体桌宠 WAIT?／清除／切会话，以及 Ctrl+V／Enter、Markdown 单击、Agent 退出后 shell 交互、宿主最右侧滚动条、公网原地更新窗口链、RSS／IME／长稳仍待实机验证。用户已确认 Ctrl+C 可用，本版没有宣称修复现场 Ctrl+C。

## 升级条件

metadata **v12**、UI **v7**、其他配置 v1 与 Alpha 5／4 相同，runtime 指纹保持。**Alpha 5 的受管理 Windows amd64 便携安装可在管理焦点按 U，选择本 tag 检查／下载／审阅，确认后正常退出再切换程序入口**；必须同一 scope／runtime、干净候选且数据库及实例正常释放，无后台自动升级。Alpha 4 只有显式 update CLI，按 docs/UPDATES.md 操作，不会凭空出现 U。

Alpha 3 metadata v11 不能通过仅程序更新跨到 v12；不可绕过格式检查或用旧版打开迁移数据。独立 exe／自定义作用域不保证 UI 就地更新。完整 ZIP 新目录不自动搬迁 data、活 Run 或 Agent 对话历史；按文档保留备份与作用域。未替用户更新、重启或操作日常安装。

文档：docs/WINDOWS_PORTABLE.md、docs/UPDATES.md、docs/ATTENTION.md、docs/AGENT_ADAPTATION.md；新增决策 ADR-0092／0093。

发布提交：`7b5d4fd55e349b4e69e6e55f0ccd02e075bb6f43`。最终 [Verify 47041273372](https://github.com/liuhui-code/agent-session-desk/actions/runs/47041273372)、[Windows portable 47041280349](https://github.com/liuhui-code/agent-session-desk/actions/runs/47041280349)、[命令专项 47041274531](https://github.com/liuhui-code/agent-session-desk/actions/runs/47041274531) 均 success。两次 Windows ordinary 各 938 顶层／2158 含子项通过，54 项环境／helper 等跳过；独立原生 psmux 各 10／16 零跳过，命令专项 12／27 零跳过。两套资源各 22 阶段／280 快照／七次正常清理，完整观察缺口保留。原生打包验证真实旧版受控 v11→v12 迁移与反向拒绝，兼容字段／runtime 与 Alpha 4／5 逐项相同；不替代 Windows 实体或公网更新验收。

完整 ZIP：35,989,092 字节，SHA256 `ba23495ecc97ea7710f6f2bbc40ad472e0b61a0c772c66d23f03f5542f274b0a`；其余资产见 SHA256SUMS。首次原生受控表单探针因 Windows PowerShell 将 `›` 编码为 `>` 而失败，仅修正 fixture 为 UTF-8 后从最终提交重跑全部门禁，没有放宽产品识别或跳过检查。
