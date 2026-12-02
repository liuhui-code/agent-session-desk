Windows x64 实验性预发布。推荐下载 **asd-windows-x64-0.1.0-alpha.4.zip**，完整解压到新目录后双击 **Start.cmd**，默认 Anya。

- **会话删除**：管理／历史列表 Delete，先审阅对象和影响，默认取消；有运行终端时明确停止并删除。本应用保留只读记录，不删除项目文件或 Agent 自身历史。
- **键盘转发**：保留 Shift+Tab→BackTab；统一未消费键的文本、修饰键和事件路由，修正已证实的 Ctrl+标点、Ctrl+Shift、Alt+Shift 编码选择，保持管理／复制模式边界及单次投递。
- **Markdown 点击**：保留 OSC 8 明确目标，按实际显示格命中，修正边界明确的满宽单行路径误拒绝；保留本地文件、Session/Run 和陈旧画面校验。
- **终端流**：区分 EOF、超时、超限和损坏帧，严格要求完整帧边界，保留原身份、上限和失败后只读保护。
- **TUI 响应**：复用无可见变化的工作区画面，仅合并同复制手势内部未提交的冗余移动，对快照消费有界让步。终端输入／增量字节不丢弃，程序鼠标轨迹不盲目合并。本地密集鼠标合成场景明显改善，不代表 Windows 像素反馈。

**升级边界**：metadata 从 Alpha 3 v11 升至 v12；UI 仍 v7，其余配置格式仍 v1。旧 Alpha 3 的仅程序更新拒绝跨格式升级，不能直接互换 exe 或用旧版打开已迁移数据库。保留原安装与有效备份，完整包不自动搬迁 data、活 Run 或 Agent 对话。需要迁移时先核对 backend/runtime/namespace/state 作用域，再使用显式 metadata backup/check/restore；不要手改数据库版本或清库。

产品／固定 launcher：`827b42aa7bcbdb154acd9c690e22154444f99fd0`，Go 1.27.4、windows/amd64、干净原生构建；附六个资产、SHA256SUMS、负载清单、实际程序生成的更新合同、许可集及原修改 psmux 源码。旧版本保持不变。

验证：本地普通／race 各 824 顶层／2012 含子测试通过，各有一项非 Windows 跳过；vet／模块检查通过。Windows Server 2025 的完整 [Verify 46859295445](https://github.com/liuhui-code/agent-session-desk/actions/runs/46859295445) 与原生 [portable 46859301461](https://github.com/liuhui-code/agent-session-desk/actions/runs/46859301461) 均通过。七场景资源检查完成 22 阶段、280 快照、七项正常清理，零强制清理；旧版一份 Session／Run 与全部 15 张旧表记录、v11 备份及反向拒绝验证通过。完整 ZIP 的 299 文件已核对，发布 exe 与资源门禁实际运行的 exe 字节一致。短 runner 观察不等于长期资源预算或 Windows 实体输入兼容接受。

修复发布探针的启动／窗口标题／英文界面识别、数据库初始化竞争测试边界和管道排空；生产 SQLite 一秒锁预算不变，不吞掉错误或自动重放任务。真实 Alpha 3 在隔离 runner 创建并停止 shell fixture 后验证 v11→v12、原记录／备份保留与旧版反向拒绝；不等于活会话跨安装迁移。

**实机待验**：真实 Agent 的原生快捷键，特别是用户报告的 Ctrl+C；Agent 退出后的现场冻结；Windows Terminal 最右侧宿主滚动条及共同迟缓；实体 Ctrl+单击、删除和完整 IME／鼠标矩阵仍待现场确认。没有宣称这些现场故障已修复。Windows 日常测试机未连接、未更新安装。未签名 Alpha，长期资源和完整兼容接受仍开放。
