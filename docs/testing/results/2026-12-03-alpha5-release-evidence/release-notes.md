# Agent Session Desk v0.1.0-alpha.5

Windows x64 便携预发布。建议首次使用完整 ZIP，解压到新目录；不覆盖项目文件或 Agent 自身历史。此版本仍为 Alpha，Windows 日常机当前离线，公开构建的 CI 原生合同、资源门禁与用户实体桌面体验分别记账。

## 本次更新

- **终端输入**：修正逻辑 Enter 的 associated text／键盘区映射；补宿主未接管 Ctrl+V 时的有界 Windows 文本剪贴板粘贴，共用有序输入路径与端点键盘能力策略。宿主已发 PasteMsg 时仍走原粘贴流程，不重复发送。Ctrl+C 保留原路径，不把此前误报当作本版现场修复。
- **Markdown 链接**：支持中文正文前后的行内本地 `.md` 路径，继续按可见格命中、原 Session/Run、路径及编辑器策略校验，保留已有 OSC 8 支持与陈旧结果保护。
- **桌宠／待办**：对当前连接 pane 中已明确支持的稳定确认表单做有界推断，无需 Agent 主动上报；显示 WAIT?／推断来源，只导航、不自动选择或批准。不是任意 Agent 表单识别器。观察鲜度与终端流健康分开，避免一次短暂取屏失败直接将所有状态变为 LINK。
- **新建会话**：编辑界面只保留名称＋可选单个命令，例如 codex、deveco、codeagent；隐藏 shell／参数／目录／环境选择。默认名称 tab_1、tab_2…，按首次持久记录时间从上到下，保留显式手动排序与组默认目录；旧会话不批量改名，高级配置／CLI 仍保留。
- **原地更新**：管理焦点 U 打开按需检查／下载／审阅面板，下载期间可返回终端继续使用。明确确认后正常退出工作台、备份、切换程序入口并打开新的 Terminal 窗口，保留后台 Run；无常驻更新进程。失败保留 status／repair／rollback 路径，不自动重试或恢复旧数据库。

## 升级边界

metadata **v12**、UI **v7**、其余启动／快捷键／恢复等格式 v1 及终端库与 Alpha 4 相同；更新仍只接受受管理 Windows amd64 便携安装的同格式／同终端库程序资产。Alpha 4 已有显式 update CLI，可按 UPDATES 文档选择此 tag；新 U 面板须先获得本版程序才出现。公网下载及全程 UI 更新尚待隔离 Windows 实机验证。

Alpha 3 的 metadata v11 → v12 仍不能通过仅程序更新；不要绕过格式校验、用旧版打开已迁移数据或自动覆盖备份。完整 ZIP 不自动搬迁原 data、存活 Run 或 Agent 对话历史。包内 Terminal／launcher／许可保持已有交付方式，Start.cmd 默认 Anya。

## 验证与未完成项

各功能已有本地表驱动／受控输入与组件回归；更新链使用真实 SQLite 备份／完整性／回退测试。公开附件只从固定最终提交，在现有 Windows Server 2025 全门禁 portable workflow 通过后构建／原生生成合同／打包。实际运行链接、计数和附件摘要见仓库本次发布报告。

Windows Terminal 上真实 Agent 的 Ctrl+V／普通 Enter、行内 Ctrl+单击、表单提醒准确率、退出 Agent 后原 shell 继续交互、宿主最右侧滚动条、原地更新窗口交接／RSS，以及完整 IME／长稳兼容仍待实体验证。CI／交叉构建或模拟 HTTP 不替代这些结论。未签名；SHA256 不等于发行者签名。

文档：docs/UPDATES.md、docs/CONFIGURATION.md、docs/TERMINAL_KEYBOARD.md、docs/ATTENTION.md；决策 ADR-0086～0091。后台终端输出、Agent 对话历史与工作状态继续分开判断。

实际候选提交：`a42d6ef47a1e03bbcbe5753c03bc4367193ac2e8`。[Verify 46930147599](https://github.com/liuhui-code/agent-session-desk/actions/runs/46930147599) 与 [Windows portable 46930156665](https://github.com/liuhui-code/agent-session-desk/actions/runs/46930156665) 均 success；原生资源门禁 22 阶段、280 快照、七次正常清理。六资产和 298 项 ZIP 负载已离线核验，发布程序与资源门禁实际程序 SHA256 相同。Alpha 4／5 的原生更新合同兼容字段逐项相同；这不替代真实 Windows 公网更新／窗口交接验收。
