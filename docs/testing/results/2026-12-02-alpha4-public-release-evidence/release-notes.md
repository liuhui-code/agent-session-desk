Windows x64 实验性预发布候选，当前尚未公开。

推荐完整 ZIP 解压至新目录，Start.cmd 默认 Anya，不覆盖旧安装或数据。

- 会话管理／历史列表增加 Delete 审阅入口，默认取消；有运行终端时明确停止并删除。删除本应用中的逻辑会话，保留项目、Agent 历史和本应用只读记录。
- 终端 Shift+Tab 保持 BackTab；统一未消费键的观察字段／编码选择，修正已本地证实的 Ctrl+标点、Ctrl+Shift、Alt+Shift 映射。不声称 Windows Agent 的 Ctrl+C 故障已修复，没有增加重复中断或广播信号。
- Markdown Ctrl+单击保留 OSC 8 显式目标，按显示格命中，修正有明确边界的满宽单行引用误拒绝；保留本地路径、Session/Run、陈旧画面与编辑器校验。
- 终端流区分 EOF、超时、过大及损坏帧，要求完整行边界；并未确认或宣称现场 Agent 退出后冻结已修复。
- 复用无可见变化的工作区 View，仅合并同复制手势内部未提交的冗余移动，并给完整快照消费有界让步；输入 FIFO、release、代次和程序鼠标保护保持。本地同条件合成反馈显著改善，不等于 Windows 像素反馈；宿主最右侧滚动条未证实修复。

重要升级边界：本版 metadata v12，Alpha 3 为 v11；UI 偏好仍 v7，启动／快捷键／恢复格式仍 v1。旧 Alpha 3 的同格式程序更新会拒绝本版，不要直接互换 exe 或用旧程序打开已迁移数据库。完整包不自动搬迁旧 data／Run／Agent 对话；保留原安装和有效备份，在明确 backend/runtime/namespace/state 作用域后使用显式 metadata backup/check/restore。不要手改数据库版本或清库。

源码／版本准备提交：f87ab1364c20f2e752ea8807e8157039d408231d。最终 Verify 46840269977 的 Linux 与 Windows 原生阶段通过，资源阶段失败，整体 failure；独立 portable 候选 46840352325 在并发 store.Open 测试得到 SQLITE_BUSY，未进入构建／打包／真实旧版迁移验证，也没有公开附件。当前说明仅为待发布内容，Alpha 4 标签／Release 未创建。Windows 日常测试机离线；不以交叉编译、模型或 hosted runner 的 CLI 测试替代 Windows Terminal 实体键鼠、真实 Agent、Start.cmd 工作台与长期资源验收。现有 STAB-011 资源门禁失败未关闭；未通过时不公开本轮 Release。未签名，整体发行接受仍开放。
