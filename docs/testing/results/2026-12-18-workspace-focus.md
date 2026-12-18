# 石墨灰工作台侧栏与焦点验证

2026-12-18，关联 ADR-0128、FL-003／FL-018 与 TC-UI-001。以[用户认可的新版样板](../../design/workspace-graphite-focus-preview-v2.png)为准。实际画面取自 Go `Model.View`，前后使用相同的六条合成会话、待办和终端输出。

| 条件 | 实际画面 | 核对结果 |
| --- | --- | --- |
| 改前，120×40 | [原画面](2026-12-18-workspace-focus-evidence/before.png) | 侧栏标题显示 `n New`，竖线铺满内容区，活动卡内有蓝色竖标。 |
| 改后，120×40 终端焦点 | [终端焦点](2026-12-18-workspace-focus-evidence/terminal.png) | `Sessions` 标题去掉提示，细蓝线两端各空两格。选中卡用蓝灰底，原生光标仍在 PowerShell 提示行。`WAIT` 和省略后的长名称状态都保留同行。 |
| 改后，120×40 管理焦点 | [管理焦点](2026-12-18-workspace-focus-evidence/navigation.png) | 分隔线切换为细灰，活动视图标记与列表选中可分辨。管理快捷栏仍提供新建入口。 |
| 改后，49×12 终端焦点 | [窄窗](2026-12-18-workspace-focus-evidence/narrow.png) | 终端全宽显示，光标、底栏和既有提醒的新鲜度说明可见。管理态的堆叠和单列表也有帧边界回归。 |

像素图用 13×23 的字符格展示，窗口顶栏仅标记 `Model.View`。真实画面保留既有提醒汇总，侧栏第二行沿用程序名。分隔线的实际像素宽度取决于 Windows Terminal 字体和 DPI。

旧代码运行新增及更新的针对性断言，分别在标题提示、分隔线两端、焦点颜色和长名称待办处失败。修正后 UI 套件通过。帧检查覆盖 120×40 至 2×1，49 列下的正文、Tab、右箭头、Enter 和问号仍各写入原终端一次。全高度拖动命中区、比例、悬停与实际拖动已有回归。独立审查复核了代码差异及交互边界。DeepSeek 工作包在预检被转回本地，未调用模型或返回补丁。

使用 `ASD_GRAPHITE_EVIDENCE_DIR=DIR go test ./internal/ui -run '^TestGraphiteWorkspaceExportDesignFrames$' -count=1` 导出实际帧，并用原有 `tools/fixtures/workspace-preview/render.py` 渲染。测试前恢复了临时目录中缺失的 Go 1.27.4 标准库和锁定依赖，未变更仓库依赖版本。

整仓普通测试与竞态测试各通过 1,440 个顶层、1,863 个子项，共 27 个包，无失败。各有 250 条环境条件跳过记录与 6 个无测试包。`go vet ./...`、`go mod verify`、源文件行数检查及测试目录生成校验均通过。Windows amd64 的 UI 测试程序与产品程序交叉构建成功，Windows 实际运行、实体字体及 demo 更新仍待单独执行。

## Windows demo 验证与交付

2026-12-18 01:00:59，北京时间。Windows 10 19045 上运行了交叉构建的 UI 测试程序，共 7 项通过，覆盖工作台标题、分隔线留白与颜色、窄窗帧、按键路由、长名待办和分隔线拖动。测试使用合成终端连接。实体 Windows Terminal 的画面、字体及物理键盘操作仍待核验。

原桌面快捷方式 `Agent Session Desk v2 Status Test` 和 `Start.cmd` 已核对。原启动器解析到 `asd-workspace-focus-20261218.exe`，版本为 `0.1.0-alpha.9 a8dca25 dirty`。这是基于 `a8dca257` 的未提交 UI 预览构建，程序 SHA-256 为 `44638e694461e8690ccbde2b6271f651e50dcf07de108061be4b155cb75aa045`，UI 差异 SHA-256 为 `2ab35fede5652196c500ce4808befcd9527c5d87953509d892cfacd5a9ffdf9b`。运行库兼容信息和已安装运行库摘要与旧版一致。旧程序保留，原清单备份为 `alpha.before-workspace-focus-20261218.json`。

交付时工作台已关闭。切换清单前后核对 6 个原 psmux 后台进程的 PID 与创建时间，身份一致。更新过程未运行用户工作台，也未读写 Session 数据库或进行终端输入。六会话的窗口重开表现需单独取证。正式内置更新拒绝带有未提交标记的预览构建，旧清单可保留现场回退路径。
