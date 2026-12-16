Windows x64 实验性预发布。完整下载 `asd-windows-x64-0.1.0-alpha.9.zip`，解压到新目录，运行 `Start.cmd`；无需 WSL、Go 或另装 psmux。

本版包含已完成改动：

- 修复新建 Session／打开视图的确认 Enter 重复事件进入新终端的问题，保留后续正常输入。
- PowerShell 补全初始化失败时完整恢复原模块／读行器，避免新建后无人操作却持续刷新目录／prompt。首条命令只执行一次，重连不重放。
- 阿尼亚 RUN 使用伏案写作业动画；FREE／WAIT 行为保持。
- 撤除之前误加的侧栏 `+`。`n`／`N` 新建和 `P` 预置入口保持原行为。

**原生 Windows Terminal 标签栏原有 `+` → 新建 Session 的改绑仍未实现／未交付。** 当前宿主 `+` 仍打开普通 Terminal，不会登记为工作台 Session；本版不以新按钮或独立 Tab 代替这一需求。

**本版 Windows 用户实机未验证。** 用户测试机目前不可用，实体 Windows Terminal、原生鼠标／键盘、IME 与真实 Agent 尚未完成本版现场验证。Windows 托管 CI 的受控原生合同与资源结果另行记录，不等同于用户实机接受。

沿用 Alpha 8 的 d／Delete 持久删除、十个后台 v2 连接和 HTTP question 只读监听。**HTTP 监听默认关闭、需配置，真实 CLI 联调尚未验证**；SSE、完整 GET 待办 URL／映射及原 Run 绑定需按实际接口设置，监听器不提交回答或审批，仅 POST permission 无新审批发现能力。P 预置行为保持。

metadata v12、UI 偏好 v7、固定 v2 runtime 不变。推荐完整 ZIP 新目录安装，保留旧安装与有效备份；旧于 Alpha 7 的版本不能仅替换 exe 跨运行库升级，独立 exe 仅供满足完整更新合同的受管理安装。不会自动搬迁活 Run 或恢复 Agent 对话。

六附件包含完整 ZIP、同字节独立程序、更新合同、负载清单、修改版 psmux 源码及 SHA256SUMS。未签名实验预发布；完整资源预算、真实 CLI HTTP、实体桌面与长稳接受仍开放。

[HTTP 配置](https://github.com/liuhui-code/agent-session-desk/blob/v0.1.0-alpha.9/docs/ATTENTION_HTTP.md) · [宿主 + 方案与边界](https://github.com/liuhui-code/agent-session-desk/blob/v0.1.0-alpha.9/docs/design/NATIVE_HOST_SESSION_PLUS.md) · [实际发布记录](https://github.com/liuhui-code/agent-session-desk/blob/main/docs/testing/results/2026-12-16-alpha9-release.md)。
