# 两字段新建与默认时间顺序：本地验证

- 工作时间：2026-12-02 至 2026-12-03；基线 `27b6ce3`，既有提交全部保留。
- 决策：[ADR-0090](../../adr/0090-simple-session-creation-and-chronological-defaults.md)。本轮仅本地实现，不推送、发布或部署；未连接 Windows、未操作用户会话。
- 原始日志：[证据目录](2026-12-02-simple-session-evidence/)。文件指纹与编译产物摘要见其中 `sources.json`、`verification.json`。

## 行为与边界

管理 `n` 保留一键新建，复用上次明确成功的执行配置；`N` 编辑界面只保留名称与可选 Command。默认名称为 `tab_1`、`tab_2`…；原 last-launch 名称不再被当作下一名称。命令留空使用作者 default 配置，未配置时使用内置普通 shell。Windows Terminal 继续充当外层宿主，内部 shell 不再作为界面选项。

Command 是单个可执行项／路径，不拆分参数；自定义命令清除旧 shell 的 Args/Env。作者配置、CLI、项目模板与恢复快照的高级参数支持保留。恢复审阅快照未改命令时保留原配置，清空命令则回到 default。组默认目录继续隐式生效；取消、不确定启动、旧结果、输入排空与失败脱敏边界保留。

默认顺序改为首次持久记录时间升序，解决 `tab_10` 插入 `tab_2` 前以及改名移动问题。该时间取现有 Run 元数据的最早 `recorded_ns`，不是进程或 Agent 实际启动时间；未知日期保留原确定性后备，同时间按 ID。显式同组手动顺序仍优先，组结构和产品 Tab 顺序保持各自语义。

编号从当前 scope 的原始／改名元数据扫描高水位，关闭、改名、重开后仍可继续；其他 scope 不参与。编号不是跨客户端全局唯一预留，名称不是 Session/Run/pane 地址，不批量改名现有会话。备份回退或并发独立客户端不保证永久单调。

SQLite 仍为 v12，无迁移或新表；不改用户配置文件格式。Workspace 增加可选 `last_tab_number`，Session 增加投影 `created_at`，原始发现必须保持零值。Manager.Start 返回身份核对后的投影，创建已发生而投影失败时仍禁止重复启动。

## RED → GREEN 与回归

| 行为 | 保存的失败 | 修复后证据 |
| --- | --- | --- |
| 两字段新建 | `red-form.log.txt`：仍有五字段 | `green-form.log.txt`、最终针对性回归 |
| 12 项按时间排序、改名不移动 | `red-order.log.txt`：第 2 项错误为 tab_10 | `green-order.log.txt`、存储重开回归 |
| 清空恢复命令采用默认 | `red-cleared-command.log.txt`：仍启动 old-agent 并携带旧参数/环境 | `green-cleared-command.log.txt`、最终针对性回归 |

`first-integration.log.txt` 保留了旧目录字段断言与新增投影导致的四处结构比较失败。退休的新建目录／JSON 参数环境界面测试已替换为两字段、粘贴边界、命令隔离与不重复启动回归；后台传输／配置／恢复测试保留。存储比较只在旧语义断言中排除新增 CreatedAt，新增独立测试核对日期、重开、改名和 scope，未放宽旧 Run／组／排序字段。

`second-integration.log.txt` 保存两处测试驱动问题：组扫描初始消息未排空便等待实际扫描；快速创建的等待条件在延迟 Start 前提前成立。修正驱动后组目录 worker 的串行、取消、旧 owner 拒绝仍被验证。没有跳过产品检查。

最终针对性竞态日志 `final-targeted-race.log.txt` 覆盖：两字段视图、可选命令、连续创建、恢复清空、自定义命令不带旧环境、长字段／粘贴、组目录 worker、数字高水位、时间顺序、元数据重开与跨 scope。全部通过。最后增加的是跨 scope 的测试断言，产品代码与完整检查时相同。

## 完整检查结果

| 检查 | 结果／日志 |
| --- | --- |
| `go test ./...` | 通过，`go-test.log.txt`；含缓存包，非全部重新执行声明 |
| `go test -race ./...` | 通过，`go-race.log.txt`；含缓存包 |
| `go vet ./...` | 通过，`go-vet.log.txt`（成功无输出） |
| `go mod verify` | 通过，`mod-verify.log.txt` |
| Windows amd64 产品及 UI/Store 测试二进制交叉编译 | 通过，`windows-build.log.txt`、`windows-tests-build.log.txt`（成功无输出） |
| 产品文件物理行数限制 | 通过，`source-limits.log.txt`；改动源文件不超过 500 行 |
| 测试目录生成校验 | 通过，`catalog.log.txt`；339 个设计用例，无执行状态晋级 |

环境为 macOS、Go 1.27.4 darwin/amd64；隔离本地 fixture 的监听需要沙箱外执行，未访问 Windows。完整命令与摘要保存在验证清单。交叉编译文件仅在临时目录，不安装、不启动真实编辑器或 Agent。

每个 Workspace 只做一次时间聚合，Go 只保留当前发现 ID 的时间映射；编号流式扫描标题，不复制整个 Run 历史。无新增轮询、常驻进程或无界队列。未测本次 Windows 运行内存，不据此宣称资源验收。

## Windows／真实 Agent 待验

1. Windows Terminal 启动后的 `n`／`N`、两字段焦点、IME／粘贴、取消，以及留空命令返回默认普通终端。
2. PATH 中的 `codex`／`deveco`／`codeagent` 与带空格的真实可执行路径；合成服务接纳不等于后端实机成功。
3. 连续新建超过 10 项、改名、关闭重开、应用重启及已有手动排序的视觉顺序与原 Session/Run 身份。
4. 组默认目录、已有配置升级／回退与不确定启动现场边界。

本报告不扩大到键盘、Agent 状态检测或历史流的 Windows 验收；既有相关待验项继续保留。
