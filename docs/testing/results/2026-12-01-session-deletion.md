# 会话删除：本地实现与验证

2026-12-01，维护前 main dc34a90。用户要求删除本应用 Session、明确确认对象／影响、处理运行中及取消／失败，并验证列表和重启；不删除项目文件或 Agent 历史。按 [ADR-0079](../../adr/0079-reviewed-session-deletion.md)实现，main 开发代码，**尚未发布，也未更新日常 Windows 安装**。

## 语义和实现

原 d 只停止后端 Run 并保留 Tab/名称/分组/历史，x 只关闭视图；归档尚无独立实现。新增管理／历史列表 Delete，后者删除整个逻辑 Session 而非单条旧 Run；可配置 management.delete_session，原 management.delete 的 d 语义不改。终端焦点 Delete 仍是原程序的 DC 键。

预览只枚举后端并读元数据，不借 Workspace 发布新 Run 发现。它显示当前名称、完整 Session/最新 Run、程序、记录数、停止风险、关闭 Tab／恢复移除、凭据／待办失效及文件保留范围。默认 Cancel；未加载／不可完整显示的审阅不能确认。后台终端存在时明确 Stop and delete，按唯一原身份复验、停止、再确认后端缺席。取消前不执行停止／删除，已接受输入先排空，模态按键和粘贴不会进入 Agent。

SQLite v12 新增 scoped tombstone，确认事务重新验证当前投影／全部 Run 身份印记，再一次性写删除标记、撤销凭据和失效待办。删除后列表、关联 Tab 和恢复入口移除；应用历史显示 Deleted，原有界输出保留只读，项目／Agent 文件不触碰。普通发现 Save 遇删除标记会被拒绝，Manager 跳过已删除发现，不污染其他会话列表。v1–v11 事务迁移、check／快照保留新表；旧程序拒读，更新合同拒绝 v11/v12 仅程序互换。未增加依赖、后台线程或另一份完整历史缓存。

停止与 SQL 不原子。失败可能留下已停止的原 Run，界面保持不确定提示及原记录，不伪造回滚、完成／退出码或重复提交；SQL 标记／凭据事务失败整体回滚。恢复预留与删除通过同一数据库检查／写事务仲裁，launch_unknown 拒绝删除；任意外部 backend respawn 仍非跨系统原子保证。

## 最终执行结果

实际本地 Go 1.27.4 darwin/amd64；最初临时工具链 src 已被清空，恢复官方既定版本归档并核对 SHA256 `2b799377704ef12db39bd254995d5c348c9cc8d86562ca817724390e56c38f43` 后才取得有效行为 RED。环境损坏的失败不当作功能 RED。

| 最终定向检查（count=1） | 顶层／含子项通过 | fail／skip |
| --- | --- | --- |
| Store：持久删除／凭据／SQL 回滚／文件输出／v11 迁移与快照／并发 Run 印记 | 6／6 | 0／0 |
| Manager：唯一原目标／过期和未知拒绝／停止后 SQL 故障／只读预览 | 4／11 | 0／0 |
| UI：默认取消、目标 Tab、输入排空、失败屏障、窄窗、迟到回执、改键／历史与实际 SQLite 重开 | 6／6 | 0／0 |
| 按键边界与固定解码刻画（另一个任务） | 3／3 | 0／0 |

总计 **19／26**，其中删除 **16／23**。原始事件见[最终定向 JSONL](2026-12-01-session-deletion-evidence/final-targeted5.jsonl)与[汇总](2026-12-01-session-deletion-evidence/verification-summary5.json)。前两条为真实 SQLite/Manager 合同；终端进程以受控 double 模拟，不冒充真实 psmux 或 Agent。

UI 的跨重开测试使用真实 Model→Manager→Store→SQLite，终端连接为 double：删除 A 后只剩 B 的列表／Tab，正常关闭 UI 和数据库；重开时故意重新发布 A 的旧发现，仍只显示 B，A 历史保持 Deleted 和原停止证据。文件／输出测试核对隔离项目与 Agent 历史哨兵均原样，原应用输出仍可读，另一 scope 同 ID 不受影响。这证明对应组合行为，不是 Windows Terminal 桌面／电脑重启测试。

冻结源码后的 `go test -timeout=5m ./...`、`go test -race -timeout=5m ./...`、`go vet ./...`、`go mod verify` 均 exit 0；缓存项保留原日志。检查前后 cmd/internal 全部 Go（含测试）及模块文件摘要一致，见[命令与源码记录](2026-12-01-session-deletion-evidence/checks-final5.json)。生产源码均不超过 500 物理行，catalog --generated／diff 通过。TC-SESSION-013 规格转 ready；339 项的 status/execution 仍 designed/not_run，目录结构工具没有执行产品测试。

Windows amd64 产品及 UI／Store／Manager 测试可执行文件编译通过，摘要见[跨编译信息](2026-12-01-session-deletion-evidence/windows-cross-build.json)。跨编译发生于新增固定解码测试前，产品代码与最终检查保持一致；它们来自未提交工作树，不是已发布干净构建，**未在 Windows 执行**。不以这些文件存在关闭 Windows 接受，也不修改 Alpha 3 发布附件或日常数据库。

## 关键失败和复验

- 第一条持久性行为 API 缺失 RED→GREEN；之后“删除后能重新绑定凭据”定向 RED，补 activeAgent 的 tombstone 拒绝，凭据撤销／拒绝新绑定通过。
- 历史删除最初绕过自定义绑定 RED；管理和历史复用同一 action 的有效键，重绑／禁用旧键与终端 Delete 保持通过。
- 预览最初借 Workspace 存入了新发现 RED；改为直接后端 List＋SQL 只读预览，Run 集合不变且确认时仍重新复验。
- 初轮 v12 普通套件发现测试旧 schema 混合夹具未去掉新表及旧 11 断言；仅修正旧夹具完整移除新对象与当前格式断言，原 v1–v11 快照来源保持其历史版本。没有通过 IF NOT EXISTS 接受混合数据库或放宽校验。
- UI 驱动曾未等 Tab switch idle 就切 F6、误把必要 resize 当终端正文、将默认两 Tab 假设为一 Tab；分别保留观察器失败，修正状态前置／断言后通过。并未为这些驱动假设改产品行为。
- 中途检查虽然命令均通过，但期间源码继续调整；该轮 source_unchanged=false 单列保留，最终才使用冻结源码的上述全量结果，不把早轮字节当最终通过。

相关失败／复验和原始／归档摘要见[索引](2026-12-01-session-deletion-evidence/archive-index.json)。归档规范化 CRLF，并替换测试路径；不含私人配置、数据库、Agent 内容或凭据。新 UI 复用既有 Agent Deck MIT 确认交互，版权／固定来源与 design tokens 保留，详见 REUSE_MANIFEST。

## 遗留与继续条件

用户随后确认 Windows 机未启动，本轮限定为代码分析，不再连接。此前最后一次 exit 255 的[有界复核](2026-12-01-session-deletion-evidence/windows-connect-final.json)仅保留作历史证据。删除的 Windows 原生停止／UI／重开、真实 Agent、更多系统权限／外部 respawn／崩溃时序列为后续验收；本轮未强杀用户程序、未调用剪贴板、未修改项目／Agent 历史或日常安装。

另一个任务的[快捷键定位](2026-12-01-keyboard-routing-diagnosis.md)已按最新要求完成固定版本代码分析，新增解码与后端纯函数探针，明确 Shift+Tab 兼容差异及 Ctrl+C 条件性路由。Windows 同 Agent 直跑／应用内对照列为后续，本轮无需等待机器或命令；不得将代码层结论写成现场确认、已修复或发布验收。

本地 Git 提交记录保存本切片；没有替用户推送 main、发布新版本或把本地编译候选交付到其运行环境。
