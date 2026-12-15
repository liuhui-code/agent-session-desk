Windows x64 实验性预发行。首次使用请下载完整 `asd-windows-x64-0.1.0-alpha.8.zip`，解压到新目录后运行 `Start.cmd`；无需 WSL、Go 或单独安装 psmux。

本版包含：

- 管理模式 `d`／Delete 确认为持久删除 Session。删除成功后撤销会话列表、已打开视图和 Alt 导航目标，避免 Alt+J 跳回已删除身份。管理 `s` 是单独停止入口；组标题 `d` 保持删除组语义。
- **可配置的只读 HTTP question 监听**：订阅 `question.asked/replied/rejected`，启动、重连及定时通过完整 GET 待办校准；按原 Session/Run/request ID 关联、去重，复用现有待办 UI 和宠物提醒。GET 失败保留最后观察，刷新独立于终端枚举。
- **监听默认关闭，必须配置** metadata.sqlite3 同目录的 `attention-http.json`，填写当前 Agent server 的 URL、字段映射及原 Run 绑定。GET 必须是完整权威待办列表。本轮只有本地模拟 HTTP／SQLite／UI／宠物验证，**真实 CLI 联调尚未验证，不声明任何品牌兼容**。监听器不提交回答或审批；仅有 POST permission 时仍无法发现新审批。工作台退出即停止监听。
- 保留最近十个后台 v2 终端连接，取消末帧 512 KiB 总限制，切回复用连接；额外资源和 Windows 实体切换体验仍需验证。
- 普通 PowerShell 支持历史行内建议、原生补全和 Ctrl+R 历史搜索；Agent CLI 保持原生输入。
- 管理 `P` 提供可编辑终端预置配置，选择后打开当前工作台 Tab 并执行首条命令。
- 侧栏 `+` 走现有新建 Session 流程，创建后进入会话列表，可切换使用，不自动创建独立 Tab 或系统窗口；P 行为保留。

[HTTP 监听配置](https://github.com/liuhui-code/agent-session-desk/blob/main/docs/ATTENTION_HTTP.md) · [删除语义](https://github.com/liuhui-code/agent-session-desk/blob/main/docs/SESSION_DELETION.md)。

推荐完整 ZIP 新目录安装。metadata v12、UI 偏好 v7；本版继续使用 Alpha 7 同一固定 v2 runtime，旧于 Alpha 7 的版本不能仅替换 exe 跨运行库升级。独立 exe 只供满足完整更新合同的受管理安装使用。保留旧安装和有效备份；不自动迁移活 Run 或 Agent 对话。

附件包含完整 ZIP、独立程序、更新合同、负载清单、修改版 psmux 源码与 SHA256SUMS。请核对 SHA256SUMS。未签名实验预发行；真实 CLI HTTP 联调、实体 Windows Terminal／IME、长稳、完整资源预算与稳定版接受仍开放。Windows CI 模拟 HTTP 测试不替代实机联调。

准确产品提交、CI 门禁及附件回下载结果记录于[发布报告](https://github.com/liuhui-code/agent-session-desk/blob/main/docs/testing/results/2026-12-15-alpha8-release.md)。

已核验产品提交：a1741d4ea855cea53ceb82a79fdf2dec55138bcd。

[Linux／Windows Verify](https://github.com/liuhui-code/agent-session-desk/actions/runs/49532875762)、[Windows portable](https://github.com/liuhui-code/agent-session-desk/actions/runs/49533027334)、[命令入口专项](https://github.com/liuhui-code/agent-session-desk/actions/runs/49533034552)均通过。两套同源短资源各有七场景／22 阶段／280 快照和七次正常清理；不是两倍独立覆盖，观察缺口保留。v2 原生功能另测受控 shell 的输入／历史／resize／重连与选择粘贴。真实 Agent HTTP 联调、实体桌面／IME、长稳和完整资源预算仍待验。
