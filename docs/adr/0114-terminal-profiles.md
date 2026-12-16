# ADR-0114：可编辑终端预置配置与工作台新 Tab

2026-12-15，已接受。用户要求参考 iTerm2 Profiles，选择预置配置后方便地打开终端执行特定命令，并明确选择“当前工作台新建一个 Tab”。关联 FL-001／FL-003／FL-018、FR-01／FR-03／FR-11，补充 ADR-0090／0106；原 Tab、Run 和终端输入合同保持。

## 决定

- 管理模式 `P` 打开名称搜索／方向键选择的预置列表；`Enter` 只提交所选配置，打开并聚焦一个新产品 Tab。终端焦点的 P 仍传给原程序。管理 `n`／`N` 沿用原入口。面板内 Ctrl+N 新增、Ctrl+E 编辑、Ctrl+S 保存；Delete 只删除配置，确认默认取消，`y` 明确接受。
- 每项使用独立稳定 ID、显示名、可选工作目录和单行首条命令。空命令为普通 shell；命令通过 ADR-0106 的新 shell 启动参数执行，不等待提示符、不模拟粘贴、不重连重放，也不推断 Agent ready。显式选择两次可新建两个 Run；本轮不提供操作系统新窗口。
- 可编辑库放在 scoped metadata 同目录的 `terminal-profiles.toml`，schema 1，最多 64 项／1 MiB。严格拒绝未知或错误大小写字段、重复 ID、非法编码、损坏／未来版本／非普通文件；损坏库不能通过 UI 覆盖。读取缺失库不创建文件。写入同目录私有临时文件，sync／校验后替换整份文档。保存前重新比较已观察的库，发现外部修改时拒绝；这不宣称跨进程事务 CAS。
- `launch.toml` 继续作为只读作者模板。新 shell 继承默认模板的环境；目录按预置显式目录、当前组选中时的默认目录、默认模板目录、系统 shell 默认目录依次选择。预置相对目录锚定预置文件所在目录，`~` 沿现有目录解析。旧默认程序及 argv 不作为新 shell 参数。成功创建仍记录正常最近启动快照，之后 n 可再次执行其首条命令。
- 列表加载不创建 Run，编辑／保存／删除不操作已有终端。打开面板先排空已接受输入；后续输入不转交旧 Run。操作串行，保存／创建中不接受重复提交。创建返回非空 Session 身份与错误时视为结果不确定，本 UI 实例不再通过预置启动重试；用户须检查实际会话再重开。取消和退出撤销加载，晚到消息按原 dialog 身份丢弃。
- 样式复用现有 search／form design tokens；启动前需至少 28×12，且所选行实际可见。渲染和鼠标共享命中几何，窄低屏保留有界内容／光标；保存不启动。

## 来源与边界

2026-12-16：[ADR-0123](0123-single-file-profiles-config.md)确认已有单文件 schema 1 为唯一编辑源，沿用原位置与身份，增加共享路径的离线 path／check／import、按 ID 去重及原文件保护；不升级格式或改变启动合同。完整字段和迁移步骤见[说明](../TERMINAL_PROFILES.md)。

2026-12-16：[ADR-0122](0122-profiles-layout-and-feedback.md)修复搜索框三行被裁成一行和光标错行，采用独立 Profiles geometry tokens、成对字段视口及保存／错误反馈；取代上节直接共用 search 几何的部分。其余库、P、Tab、首命令一次与不重放合同保持，见[同数据实际渲染对照](../testing/results/2026-12-16-profiles-layout.md)。

参考 iTerm2 [Profiles General](https://iterm2.com/documentation-preferences-profiles-general.html) 的 Command／初始目录和 [菜单／Profiles](https://iterm2.com/documentation-menu-items.html) 的选择后打开体验。2026-12-15 通过 Context7 `/websites/iterm2` 阅读公开文档，没有复制 iTerm2 产品源码或增加依赖。交互目标借鉴不等于像素或全部 Profile 功能一致；快捷键、配色、标签、操作系统窗口和多 profile 批量启动不属于本轮。

[使用说明](../TERMINAL_PROFILES.md)与[实际检查](../testing/results/2026-12-15-terminal-profiles.md)分开记录。macOS 模型／真实 Unix shell与 Windows 交叉构建不替代 Windows Terminal／psmux／真实 Agent 实机验收；SQLite、UI TOML 和 runtime pin 不升级。

2026-12-15：本 ADR 的已实现切片已随 [Alpha 8](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.8) 发布，准确产品源 a1741d4e。正式 CI、草稿及公开匿名六附件验证见[发布报告](../testing/results/2026-12-15-alpha8-release.md)；不提升本 ADR 其余开放门槛，真实 CLI／Windows 实体交互与完整资源接受仍按各自证据记账。
