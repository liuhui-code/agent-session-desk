# 2026-12-03 会话删除全链路撤销修复

基线 `6ecb0de`，保留 `97e9779` 紧凑视图及所有 updater 祖先提交。用户反馈列表删除后相关信息仍在、Alt 可跳回。本轮仅本机 macOS 源码／真实 SQLite／隔离 UI 夹具，不连接 Windows，不操作用户会话／安装，不推送或发布。[ADR-0096](../../adr/0096-deletion-revokes-workbench-references.md)先记录协议边界，细化 ADR-0079，metadata 仍 v12。

## 复现与已证实原因

先用实际 Model.Update／Manager／临时 SQLite 对照两条路径，终端为受控 double：

| 路径 | 修复前观察 | 定位 |
| --- | --- | --- |
| 本窗口 Delete→审阅→y→成功回执 | 目标 Tab 基础清理通过，Alt 未返回该 Tab | 原 `forgetDeletedSession` 确实被调用，不先认定所有删除都没清 Tab |
| 同一删除服务完成，另一已打开模型通过刷新收到状态 | 数据库已有 tombstone，列表只剩 B，但 Alt+1 仍选中 A | `workspaceSessions` 按“枚举缺席是未知”保留旧 Tab，刷新没有明确撤销信息 |
| 本窗口成功删除，之前有可信 pending | Store pending 已失效，UI reported／桌宠发布仍残留 | 原 helper 只 Forget 推断表单，未清显式 reported，且在其他引用清理前发布 |
| 旧新建请求完成后延迟交付回执 | 已删 A 被重新 append 到列表／Tab | quick/modal 创建结果只核对请求指针，没有删除代次／新鲜源复核 |
| 恢复中心加载历史／旧审阅迟到 | Deleted 行仍列为候选，旧审阅可重新显示 A | 历史保留被当成恢复候选；审阅仅校验 center 指针和源身份 |
| A 的旧提醒回复晚于 B 的新打开请求 | A 不会通过最终身份检查，但会先清掉 B 的 busy／intent | 清请求状态早于核对回复属于哪个打开请求 |
| 直接传旧 Session/Run 到 Manager.OpenTerminal | 已删 ID 仍到达后端 double | 仅转发到 native backend，缺少已持久撤销身份的拒绝边界 |

现场具体删除键位／窗口／包摘要未采集，不能断言用户必经“另一窗口刷新”。上述是可重复的条件路径，有确实复活的迟到创建路径，也有 Tab 保留及只读信息的不同现象。没有仅凭界面文字判断存储是否删除。

对照 d：它仍是 **Stop run**，可保留旧只读 Tab，Alt 可选到该只读画面；没有写 tombstone。Delete 才是按确认框删除逻辑 Session。该区别有独立回归，不把现有停止语义偷偷改成删除；若现场实际按 d，保留只读视图本身符合现合同。

## 修复及源码入口

- [readSessions／deletionReferences](../../../internal/ui/session_deletion_refresh.go)：既有一次异步刷新先取 Workspace，再对窗口持有的 Session／Tab／缓存／最近访问／待办／恢复／未标记历史引用及返回行查询明确删除状态。Store 只读事务内按 **128 个参数**分批去重，限定 scope 与请求 ID；不扫描返回全部 tombstone、不增加轮询／goroutine 或增长的前端删除历史缓存。失败不作删除，不把普通缺席当删除。
- [Store.DeletedSessions／CheckSessionNotDeleted](../../../internal/store/session_deletion.go:132)：提供明确撤销查询；既有 DeleteSession 的印记、先停止／复验缺席、单事务 tombstone＋凭据撤销＋pending invalidation 保持。无 schema、配置或 updater 合同变化。
- [forgetDeletedSessions](../../../internal/ui/session_deletion_cleanup.go:12)：成功回执与刷新确认共用清理。移除该逻辑 Session 所有 Run 的 Tab、快照、最近导航、活动状态、推断和显式 pending，清理旧打开 intent，最后重新构建并发布提醒。当前目标被删才断开其原流／丢弃其不再授权的缓冲，旧代次拒绝；删除非当前目标不取消其他会话连接或已接受输入。保留未删 active viewID，重算焦点索引，清理切换目标／鼠标命中缓存和 backing slice 尾部。
- [Model](../../../internal/ui/model.go)：先确认消息代次和读取成功，再消费撤销、过滤本次返回行及提醒；正常刷新继续处理分组／选择。旧 discovery 不能覆盖删除结果。
- [quick/modal launch](../../../internal/ui/quick_launch.go)、[recovery](../../../internal/ui/recovery_center.go)：窗口内删除代次撤销旧回执权限；若较新的 scoped 发现已确认另一个精确 live Run，可接受它的有效创建回执。其余只刷新已提交事实，不重复 Start、自动 attach 或猜测回滚。新历史列表跳过 Deleted，旧审阅重新加载；已关闭中心的旧指针仍无效。
- [attentionOpened](../../../internal/ui/attention.go)：回执带原打开请求指针，检查后才清 busy／intent，旧 A 不能消费 B 的导航。推断提醒走同一请求归属保护；后台 form 样本还须匹配当前 Session/Run 和流代次。旧桌宠事件只有在当前有效 pending 快照中匹配才可导航。
- [Manager.OpenTerminal／Attach](../../../internal/manager/terminal.go:26)：有元数据的生产 Manager 在调用后端前检查 tombstone，读错也不授予新控制权限；原 backend 的精确身份与进程检查不变。无元数据的窄适配测试合同保持。被动预览／表单观测仍只读，不新增每帧写库；其旧结果不能产生新导航源。

公开 Workspace JSON 没有新增字段或改变已有键位；服务新增可选 `DeletedSessions(ctx, ids)`。生产 Manager 实现该接口；自定义 Service 若不提供它，只能依据本窗口成功回执清理，不能从空列表推断跨窗口删除。

## 数据与“线程”的归属

| 数据／对象 | 处理 |
| --- | --- |
| ASD 当前 Session/Run 投影、Tab、原流客户端、快照／最近导航、活动标识 | 撤销活动引用，相关客户端关闭；不能 Alt 返回或据旧回执重建 |
| ASD pending／凭据 | 删除事务失效／撤销；UI 明确与推断事项、桌宠快照同步清除，不回答／批准 |
| ASD sessions/runs、名称／归属、launch、恢复声明／尝试、消息／任务收据、有界 output | 保留历史审计；Deleted 标记阻止活动发现和恢复。消息 queued／unknown／input_written、claim 的事实状态不伪造为已完成或被安全取消；Manager 投递须重新确认活动目标，Agent 凭据已撤销 |
| Agent 自有对话／线程目录、项目文件 | 不读取或清理；隔离项目与“外部 Agent 历史”标记文件删前删后一致 |
| 操作系统线程／进程 | 后端原路径按 validateTarget 的精确原 Session 执行 kill-session，Manager 复验缺席；不按进程名查杀或停止其他 Session。**本轮没有原生 Windows 线程退出证据**，不能用 double 的移除推断任务管理器中的进程已消失 |

保留历史不是保留交互权限，也不是数据擦除；历史 h 的 Deleted 行仍可只读查看，不进入恢复候选。SQL tombstone 从同数据库重开仍有效，迟到 Save／同逻辑 Session 的新 Run 也被拒绝。显式恢复一个删除前的数据库备份是另一项有意操作，不是本轮重启验收场景。

## 验证

新增 **17 个顶层回归**，包含多子场景，真实 SQLite 与 UI/Manager 协作，终端和进程控制为 double；不是 Windows Terminal／ConPTY 实测。关键失败及 GREEN 见 [evidence](2026-12-03-session-deletion-lifecycle-evidence/verification.json)。

- 当前、非当前已打开、非当前已关闭视图删除；三会话删除一条后另两条通过 Alt+J/K、Alt+1/2、Alt+P 正常切换，越界数字不选中已删目标。
- 可信 pending 的立即撤销与桌宠发布；另一个 pending 保持 pending，Alt+N 正常打开；旧桌宠激活不导航。既有推断表单删除测试继续通过。
- 删除非当前会话时原连接／代次／pending 输入保持，同一内容只写一次；删除当前目标后旧 opened 连接关闭，旧 frame／input receipt／discovery／activity 不复活、不伤害剩余会话。
- 迟到 quick/modal 创建及恢复审阅拒绝；其他当前已确认 Run 的有效回执不误丢；旧提醒回复不能消费另一个打开请求。失败的删除状态观察不执行清理。
- Scoped／跨 128 参数批次／重复 ID／未请求历史／取消；同 ID 在其他 scope 不受影响；删除后新 Run Save 也不能复活；打开／attach 入口不触达后端。
- 实际 Store 重开／再发现、历史保留、取消、重复确认、SQL 失败原子回滚、停止后提交不确定、恢复预留竞争等既有回归保持。
- 受控外部文件内容不变。没有启动真实编辑器或 Agent，没有扫描用户数据，也没有更改日常安装。

`go test ./...`、`go test -race ./...`、`go vet ./...`、`go mod verify`、source 500 行门禁与 catalog check --generated 通过。新增产品文件均 <500 行，当前 Model 为 497 行；schema v12／ui v7 不变。Windows UI/Manager/Store 测试入口仅交叉编译通过；最终产品构建信息和摘要另存 evidence，交叉构建不记作原生执行。catalog 的 339 designed/not_run 不因工具检查提升。

## 待 Windows 核验与限制

Windows 当前离线：未连接、未部署、未替用户重试／删除／重启会话。待固定用户包摘要和真实 Delete／d 入口，在隔离 Windows Terminal＋实际 psmux 上复验当前／非当前 Session 删除、原 pane／shell／Agent 子进程及客户端线程退出、桌宠 WAIT 解除、Alt 导航、正常退出／重开和 SQL 故障。确认剩余 Session 原 PID／Run／草稿保持，外部 Agent 历史保留；不能只看列表缺席。

跨进程撤销由既有刷新到达，不是全局瞬时广播；刷新成功前的新控制请求还会经持久标记和后端身份复核。SQL 和操作系统进程不是分布式事务；外部任意 respawn、用户主动替换数据库、跨资源提交未知等原 ADR 边界不取消。紧凑视图和 updater 代码保持原提交，不将本轮删除修复外推到 STAB-017／018 或 Windows 闲置问题。

## 最终构建与本地保存

实现提交 `93ed3909ae94b87bb0f6797ba7c1ffa56303ecdc`；默认与 `compactruntime` Windows 产品均从干净提交 `buildvcs=true` 构建，build-info 显示 `vcs.modified=false`。大小／SHA256 与 Windows UI/Manager/Store 测试程序摘要见 evidence verification.json，二进制只在隔离临时目录保存，不作为可发布或原生通过的包。

最后一次 Windows UI 测试交叉编译曾因本机临时磁盘耗尽失败，未计作通过。确认最终 runtime 与原生探针另有相同摘要副本后，仅清理本任务自有 Rust target 中间目录，保留源码／最终包／日志及原路径原生探针；使用遇错即停重跑三个入口均 exit 0。失败 stderr 摘录和清理清单单列，不吞错误或降低门禁。

完整普通／race 检查后，补充的最终 attach 断言和 Stop 控制场景分别随 Manager/UI race 复验通过。`git diff --exit-code 6ecb0de -- internal/updater internal/terminal tools/experiments/psmux-compact-view` 为 0；未修改紧凑流或 updater 源码，保留其提交。后续证据提交不改变上述二进制的准确源码来源。
