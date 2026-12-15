# 2026-12-15：会话列表 + 新建 Session

依据用户明确范围与 [ADR-0115](../../adr/0115-sidebar-add-session-button.md)。基线 main `a77fdbc4`，实现与本报告同提交，可由 ADR Git log 定位完整版本；关联 FL-001／FL-003／FL-018。环境 macOS、Go 1.27.4 darwin/amd64。

## 实现范围

检查发现 ADR-0041 后当前 Go 产品已移除旧 Tab 条的 +，没有可重绑的旧产品点击分支。因此在会话列表顶部原有留白行补回工作台内 `[+]`，共用渲染／命中矩形与 tokens，提醒文字另留范围。侧栏隐藏、空间不足时无按钮／命中；没有恢复重复 Tab 条、调整列表／终端行数或修改系统 Windows Terminal 自己的 +。

点击打开既有名称／首条命令表单（标题 New Session），Ctrl+S 或现有确认动作才 Start。创建回执的 listOnly 分支只合并并选中新 Session、提示 Enter 打开、保持原活动 Run 和 Tab 数；空工作台与 Start 前发现均不自动初始化 Tab。后续列表 Enter／双击沿现有切换路径在当前工作台使用该 Run，不重启、不创建系统窗口。P 仍通过原 acceptLaunchedSession 新建并聚焦产品 Tab，n／N、CLI、恢复路径不变；配置／数据库／runtime schema 均未改。

## RED、回归与修正

- workspaceAddButton 骨架返回不可见，顶部留白／共享命中测试实际 RED；实现后 GREEN。保留 button-red 原始输出。
- 针对 + 的 7 个顶层／9 个含子项用例实际通过：已有工作台成功创建后列表／原活动 Run／Tab 数，明确从列表往返切换不重复 Start；取消／重复点击；空工作台 Start 前发现及重复提交；失败与不确定结果无凭空行／Tab及不重试；原 Run 输入排空且后续输入不重放；提醒／按钮不重叠、右键／边界外点击；多尺寸／隐藏侧栏几何与输出边界。
- 初次完整 UI 仅失败一项旧断言：它把整个画面出现任意 + 当成恢复旧 Tab 条。按本轮新合同改为允许顶部恰好一个 `[+]`，继续拒绝重复标题／关闭控件，并验证长标题不能遮挡／复制新按钮。原顶部留白测试改点按钮外侧，保留空白不选会话且不打开创建的断言。
- 现有 P 的创建／一次执行／新 Tab／原 Run 输入、n／N、新建目录环境、取消与不确定结果测试全部继续通过。定向输出 regression-final 与完整逐项 JSON 分开留存，不把重复执行相加。

## 实际检查

| 检查 | 实际结果 |
| --- | --- |
| `go test ./...` | exit 0；1366 顶层／3145 含子项 pass，186 顶层／243 含子项 skip，0 fail；26 测试 package pass、6 无测试 package |
| `go test -race ./...` | exit 0；同为 1366／3145 pass、186／243 skip、0 fail，无 Go race 报告 |
| `go vet ./...`／`go mod verify` | 均 exit 0；all modules verified |
| Windows amd64 产品／UI 测试交叉构建 | 均 exit 0，仅编译，没有 Windows 执行结果 |
| source limits／catalog `check --generated`／diff check | 均 exit 0；339 条设计基线保持 designed/not_run，未回填整体接受 |

完整 Go／race 使用既有隔离 PowerShell 夹具配置，未变化 package 可复用缓存；本轮 UI 实际执行。Windows 产品 SHA256 `28b8839e14d6179a3f78f2c5700cc840c42b736b1794825db2df69d6a1d5bf33`；UI 测试 exe `2909af5f78f4d975aa562d63b3b23cd1233b6eb6ac0eca3b5cf9fb5c107f6ccc`。它们是工作树验证构建，不是发布物。1292 项源码／根 module 指纹包含历史实验文件，不等于全部为产品文件。

[证据索引](2026-12-15-add-session-button-evidence/index.json)保存关键失败、定向与完整结果、各检查输出、原始与 gzip 校验和及源码指纹；二进制不入库。

## 委派与边界

尝试将独立 UI 回归文件委派给 CodexSaver；配置 worker 为 deepseek-v4-pro，但工具因请求含 protected `production` 路由 needs_codex，0 API calls，0.229s，未产生或采纳 worker 补丁／测试结果。按要求直接接手，全部实现、测试、审阅和检查由 Codex 完成，没有绕过路由或报告节省估算。

本轮没有远程连接、用户会话／宿主设置操作、demo 更新、推送或公开发布。本地 Model/FIFO 验证不替代 Windows Terminal／psmux／实体鼠标实机点击与真实 Agent 接受。按钮只执行后台现有 Start 合同，未新增窗口启动 API；系统终端自身的 + 仍由宿主管理。
