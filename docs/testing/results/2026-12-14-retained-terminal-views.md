# 2026-12-14：保留最近终端连接与取消末帧总字节限制

依据 [ADR-0112](../../adr/0112-retained-terminal-views.md)，关联 FL-015／FL-018、FR-11／FR-12。基线为 main `0ac8fe0132ac23e3821c92e3e702d709a0e90144`，本报告随实现提交入库，可用 `git log --all -- docs/adr/0112-retained-terminal-views.md` 定位实际提交。当前环境 macOS、Go 1.27.4 darwin/amd64；合成测试内容，无用户会话数据。

## 行为与范围

默认 v2 adapter 显式支持持久视图保留：十个后台连接加当前连接，按最近使用顺序淘汰，后台每 250ms 至多发起一次下一帧读取。切回直接展示原连接的最近完整帧；后台消息不替换前台画面，可复用前台绘制结果。输入仍排空后切换，不重放到另一 Run。

连接绑定代次与 UI 激活代次分开；返回同一个连接也分配新的 UI 代次。仅屏幕按原连接路由，旧输入／手势／已交付剪贴板回执失效。后台复制读取取消；握手若已在可靠通道上开始，以独立三秒期限完成订阅，再结束读取，避免把取消读取当作不确定控制写而关闭连接。

纯显示末帧保留仍最多十份，取消 512 KiB 总计费限制；复制／选区／搜索末帧继续排除，原连接状态可保留。协议、单帧、输入 FIFO、连接自身与终端历史保护没有取消。旧轮询 adapter 保持其重连行为。关闭 Tab、明确删除、后台错误、不可用观察、淘汰、管理模态操作与退出各自清理连接；不停止后台 Run。首次访问、已淘汰或真实断线仍需连接。

## RED 与修复

1. 新增 A→B→A 回归：骨架初轮缺字段无法编译；接入状态骨架后，原切换路径实际失败 `switch closed retained client`。转移连接／读交付槽／屏幕所有权并分离 UI 代次后通过。
2. 新的大画面测试配原实现实际失败 `large screen was not retained`（600 KiB 文本）；去掉总字节淘汰后通过。实际输出见证据 `cache-red.txt`。
3. 全 UI 首轮仅原 copy cancel 测试失败：原测试要求切走后立即 `budget.Used()==0`。保留其精确 FIFO／Run／取消断言，改为切走仍保有原 owner、退出后预算归零。没有放宽输入顺序。
4. 剪贴板测试第一版在等订阅时触发定时刷新，随后直接调用内部立即切换函数，绕过正常输入排空，错误断开是该夹具问题。改为实际导航入口，并给事件订阅增加显式开始／回复屏障。
5. 对该屏障用例单独恢复原适配器，实际 RED 出现 `terminal v2 operation: cancelled`，原连接关闭；三秒有界握手与读取取消分开后，八项新用例三轮通过。见 `clipboard-red.log`。
6. 最后审查补迟到 intent：原 handler 在拒绝完成前启动 replacement reader，显式持有返回命令的测试实际失败 `replacement reader started before old intent completion`；改为拒绝完成消息触发下一次读取后通过，见 `clipboard-restart-red.txt`。
7. 首次构建遇到本机磁盘满，仅清理可重新生成的 Go build cache 后继续。初轮全仓还被沙箱禁止本地监听，后续使用允许回环监听的检查，不将这些失败算产品通过。

## 实际检查

最终结果：

| 检查 | 实际结果 |
| --- | --- |
| `go test ./...` | exit 0；24 个测试 package 通过、5 个无测试；1333 顶层／3090 含子测试 pass，186 顶层／243 含子测试 skip，0 fail |
| `go test -race ./...` | exit 0；同样 1333／3090 pass、186／243 skip，0 fail，无 race 报告 |
| 八项 `TestWorkspaceWarm`，`-count=3` | exit 0；24 次顶层通过，见 `warm-green.txt` |
| `go vet ./...`／`go mod verify` | 均 exit 0；all modules verified |
| `GOOS=windows GOARCH=amd64 go build ./cmd/asd` | exit 0，仅交叉构建 |
| source limits／catalog `check --generated`／`git diff --check` | 均 exit 0；catalog 仍 339 designed/not_run |

最终普通与 race 各自计数，不相加为独立覆盖；原生、opt-in 与平台 skip 保留。实际本轮普通与 race 的大部分未变化 package 可用 Go 测试缓存；最终 UI package 均实际执行。最终 Windows exe SHA256 为 `4c3ef0f977b4e7f9ad7cb4c4bffd514258e47dfc2c831f4c3bca05d3e89c564a`。

[证据索引](2026-12-14-retained-terminal-views-evidence/index.json)记录原始／压缩字节校验和；`test-final`／`race-final` 是最终补丁，`test-localnet`／`race-localnet` 是迟到 intent 顺序修复前的通过结果，`test` 保留沙箱限制及初版夹具失败。1270 个仓库 Go／根 module 文件的指纹也保存，其中包含历史参考与实验代码，不能全部称为产品文件。

八项新测试覆盖：A→B→A 无额外 OpenTerminal、后台画面不串前台、12 个目标／十后台 MRU／取目标先于淘汰、关闭后台 Tab、删除活动与后台客户端、后台断流仅关闭自身并显式切回重连、旧输入回执失效、实际 v2 协议输入一次且发原 Run、订阅握手中切换及恢复读取、退出归还所有协议预算、迟到 intent 拒绝完成先于新读取。既有末帧测试另覆盖大于 512 KiB、十项边界和原 Run 隔离。

## 委派与审核

尝试两份 CodexSaver 工作：缓存实现 work packet 在路由阶段报工具请求失败，0 API calls，无补丁；只读测试调查由 deepseek-v4-pro 返回已有断言线索，但 worker 环境缺少 `go`，检查 exit 127，转回 Codex。没有接受／应用 worker 补丁。Codex 完成全部实现、审查和本地复验；未将建议当作已执行测试。

## 未执行与限制

本轮没有 Windows 原生执行、用户 demo 安装、Windows Terminal 实体交互、0/1/5/10 新连接策略资源采样或八小时长稳。Windows 交叉构建只证明编译。没有更新 runtime pin、依赖、数据格式或发布 GitHub 版本；公开 Alpha 7 不包含本轮改动。TC-PERF-001／002／014 的完整进程树／时长、实体 Agent 体验与整体接受保持开放；339 项设计 catalog 不回填为已执行。
