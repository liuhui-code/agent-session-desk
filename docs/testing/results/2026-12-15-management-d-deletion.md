# 2026-12-15：管理 d 持久删除 Session

依据用户明确确认与 [ADR-0116](../../adr/0116-management-d-session-deletion.md)，基线 main `ae0e766d`。前轮 [tag／main 定位](2026-12-15-d-stop-altj.md)证明 d=Stop 导致保留 Exited 视图后 Alt 错误重开；本轮按新产品语义改入口，未把通用连接错误当删除。

## 实现

管理 Session 行 d 与 Delete 共用 beginSessionDeletion。默认取消、审阅对象／影响、输入排空、原 Session/Run/backend 身份核查、明确停止并确认缺席、SQLite tombstone、成功回执 forgetDeletedSessions、历史保留及失败／不确定不重试沿既有流程。成功后不经过 sessionStopResult，不留下该逻辑 Session 的停止视图、recent、warm 或任何 Alt 候选；Manager 再拒绝旧已删除身份。

组标题 d 仍移除组并保留成员；独立 UI `management.stop` 默认 s，保留旧 StopReviewed／停止确认／只读视图和历史语义；CLI stop 不变。终端焦点 d、s、Delete 原生输入，S 仍设置。management.delete 动作 ID／默认 d 保持、语义更新；management.delete_session 仍 Delete 别名。两动作可分别改绑／禁用，keybindings schema 1 不变，无自动重写。已有 custom s 冲突按既有严格校验拒绝，不静默覆盖。

Manager、Store、CLI、runtime、数据库格式没有产品改动，不全局屏蔽 Exited。独立 Stop 的旧只读激活重连缺口不在本轮另修；已删除目标的不可导航与 Stop 合同分开。

## TDD 与针对性回归

- 新行为先 RED：管理 d 未进入持久删除。第一次 GREEN 尝试的断言过早检查，F6 的异步 resize 尚在排空；修正夹具等待实际模态出现，保留排空约束。随后用 overlay 恢复基线 workspace_keys.go，对修正后的同一测试再得到确定 RED（d 仍进入 Stop）；未放宽产品断言。
- 改动仅将 d 的 Session 分支接入现有删除流程，新增 s→Stop 及帮助／底栏文案；原停止测试改用独立 s，保留原取消、输入、身份、失败、不重试、晚到回执断言。
- 新增 5 顶层／17 含子项：普通／retained 两种客户端，各覆盖未查看的非当前项、已查看的非当前项、当前项、最后一项。真实 UI/Manager/SQLite，受控后端在 Stop 后按原身份拒绝 Open，并在拒绝前计数。
- d→审阅→y 后实际读 Store，确认目标 tombstone；Tab 数减少、目标从所有删除引用／warm 移除。随后第一步就是 Alt+J，并遍历 Alt+K/P、Alt+1–9、Ctrl+PgUp/PgDn，目标后端 Open 次数相对删除前增量为 **0**，Start=0、Stop=1。再直接向 Manager 传旧身份也被 ErrSessionDeleted 拒绝，未触及 backend.Open。
- 旧枚举／流回执注入后不复活目标；默认 Enter 取消无 Stop／tombstone；d 改绑／禁用和 Delete 独立别名生效；s 可改绑／禁用；终端焦点精确收到 `text:d,text:s,key:DC`，未打开管理模态。现有 Delete／组移除／P／独立 Stop 回归继续通过。

## 实际检查

| 检查 | 最终结果 |
| --- | --- |
| `go test ./...` | exit 0；1371 顶层／3162 含子项 pass，186 顶层／243 含子项 skip，0 fail；26 测试 package pass、6 无测试 package |
| `go test -race ./...` | exit 0；同为 1371／3162 pass、186／243 skip、0 fail，无 race 报告 |
| `go vet ./...` | exit 0 |
| `go mod verify` | exit 0，all modules verified |
| source limits／catalog `check --generated`／diff check | exit 0；339 条设计案例保持 designed/not_run |

环境 macOS、Go 1.27.4 darwin/amd64，完整测试沿用隔离 PowerShell 7.5.4 夹具；未变化 package 可复用缓存，本轮 UI 实际运行。没有本轮 Windows 交叉构建／实机执行、用户数据访问、demo 更新、推送或发布，Alpha 7 仍是原 d=Stop 字节。

首次全仓 Go／race 和 vet 因上两轮隔离诊断的临时 `.go` 文件及本轮旧键位 overlay 源位于 build/ 而被递归当作独立 package，出现 3 个构建失败；产品 package 当轮已通过，但整轮不计通过。将这些自有 scratch 源改为 `.go.txt`，保留其归档内容并更新 overlay 路径，然后同一产品代码完整重跑普通／race／vet，得到上表最终结果。原失败逐项 JSON 和 stderr 原样保留。磁盘不足时仅清理先前任务可重建的验证 exe 与最旧 Go cache，未删源码／证据／demo 或身份不明的工作副本。

[证据索引](2026-12-15-management-d-deletion-evidence/index.json)保存 RED、定向与最终逐项日志、最初失败、源码／模块指纹及原始／gzip 哈希。报告与代码同提交，可沿 ADR Git log 查准确版本。

## 委派与审阅

含两份文档的 MCP bounded packet 在 23.081s 请求失败，0 API calls，无补丁；Codex 接手。备用 DeepSeek v4 Pro CLI 实际返回两文件文档草稿（160.527s），结构校验因受保护文档／风险组合标记 needs_codex，不视为工具批准或 worker 检查通过。Codex 逐段审阅并整合 KEYBINDINGS／SESSION_DELETION 的准确内容，修订默认键拼写、开发版／Alpha 7 范围、禁用别名和冲突说明。只有文档正文被采纳，没有 worker 产品代码或实际测试；全部产品实现、回归和检查由 Codex 完成，未使用预设节省率作为测量结果。

## 剩余边界

本轮解决用户确认的 d 删除语义和成功后的身份撤销；不改独立 Stop 语义，不把此前“外部已删＋枚举失败”的另一个观察缺口宣称已修复。后端 Stop 与 SQL 仍不是跨资源事务；失败／提交未知保持既有明确错误与人工核对，不能自动重试。Windows Terminal／实际 psmux 和实体按键接受仍需另行运行。
