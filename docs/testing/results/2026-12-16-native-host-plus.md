# 原生终端 + 的目标更正、补跑与宿主限制

2026-12-16。侧栏误加入口已撤除并完成本地回归；**原生宿主 + 改绑尚未实现**。撤除代码保存于 89f0a4ec，随后随 [Alpha 9](2026-12-16-alpha9-release.md)（产品源 bb3fa6c1）正常推送并发布；Windows demo 未更新。关联 ADR-0121、FL-001／FL-003／FL-018。实际记录：[checks.json](2026-12-16-native-host-plus-evidence/checks.json)。

## 结论与可核验的限制

用户要的是外层 Windows Terminal Tab 栏已有 +：点击后进入 ASD 现有新建 Session 表单，成功只加入列表，再切换使用；保留 P。此前在侧栏新增 [+] 是误解。内部 Tab 条按 ADR-0041 已移除，不能用 Go 内容区鼠标坐标模拟外层宿主控件。

固定 Windows Terminal v1.25.3131.0 的 tag 已核对到不可变 commit `f88b209f1e57e1d8ca35977260c3cddacccaeb31`。以该 commit 的[原始源码](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/cascadia/TerminalApp/TerminalPage.cpp#L397)物理行号为准：336 行取得原控件；397 行注册主按钮 Click；408 行直接调用 `_OpenNewTerminalViaDropdown`；1365 行实现终端创建入口。1299／1334 行的下拉菜单 action 创建与分发是另一条分支。主按钮的这一点击没有配置 action／回调查询；schema 和实际设置注册表也没有主按钮回调选项。

因此，**当前官方预编译宿主不能通过公开配置或只改 ASD 内部 Go 代码完成原生 + 改绑**。`defaultProfile` 仍会先创建终端，`newTabMenu` 只改变下拉菜单；“先开后关临时 Tab”不满足要求。结论不扩大成“源码也无法实现”：修改包内宿主的原 Click 处理是可行方向，但本轮没有产生定制宿主或接通桥接。

七个固定源文件／schema／设置注册表的 URL、SHA256 与准确行号见[宿主源审计](2026-12-16-native-host-plus-evidence/host-source-audit.json)。旧报告链接曾用网页解析器压缩空行后的 365 行，已更正到物理行 397；判断依据仍是同一函数分支。

## 实际源码改动

- 从 workspace_add_session.go、workspace_view.go、workspace_mouse.go 撤除侧栏 + 的渲染／点击矩形，清除 design_tokens.go 的相关值与 attention.go 的避让。原有 n／N、P 处理分支未改。
- 内部 listOnly 创建／回执合同保留，模型测试明确改成内部调用，不再声称点击了原生宿主按钮。成功合并列表、原活动 Run 保持、取消／失败／不确定结果、输入排空、首条命令与重连不重放仍由现有模型回归验证。
- 补“无侧栏 [+]／旧热区不新建”与提醒点击回归。原生空闲输入测试移除已经撤除的侧栏 + 场景，保留 n／N；旧 Windows 报告不改写成原生标签栏点击证据。
- 完整检查发现 workspace_controls_test.go 的长标题测试仍要求显示侧栏按钮。实际失败已留存；更正成“无额外控件且管理创建可达”，不是删除测试。
- 同步 ADR、Feature Ledger、当前说明及用例设计。339 项目录仍保留 designed/not_run；不把本轮局部实现或测试归并为全部需求接受。

## TDD 与本地验证

本地为 macOS／Go 1.27.4。下列 Windows 专属源文件未在 macOS 执行；交叉编译单独列出。首次目录副本未包含 go.mod 中的本地 replace 依赖，产生 setup failure；复制既有 third_party 后，隔离旧实现才得到下表的真正行为失败。这个准备失败不是行为 RED。

| 检查 | 实际结果 |
| --- | --- |
| 旧实现＋新撤除回归 | 隔离副本恢复 HEAD 的五个生产文件，在 120×32 报 unexpected extra sidebar +，exit 1；[日志](2026-12-16-native-host-plus-evidence/sidebar-red.log.gz) |
| 定向撤除／列表创建／新建输入／P 预置 | exit 0；[日志](2026-12-16-native-host-plus-evidence/targeted-green.log.gz) |
| 完整检查的旧断言失败 | 仅长标题测试仍要求侧栏 [+]；[日志](2026-12-16-native-host-plus-evidence/full-old-assertion-failed.jsonl.gz) |
| 修正后的完整 UI | 611 顶层／1,573 含子项通过，4 跳过，0 失败；[日志](2026-12-16-native-host-plus-evidence/ui-green.jsonl.gz) |
| 最终 go test ./... | 27 包通过；1,391 顶层／3,197 含子项通过，190／247 跳过，0 失败；[日志](2026-12-16-native-host-plus-evidence/full-final.jsonl.gz) |
| 最终 go test -race ./... | 同 27 包、1,391／3,197 通过、190／247 跳过，0 失败；[日志](2026-12-16-native-host-plus-evidence/race-final.jsonl.gz) |
| go vet ./...／go mod verify | exit 0；all modules verified |
| Windows amd64 UI test -c | exit 0，只编译未执行；产物散列见 checks.json |
| gofmt／source limits／diff check／catalog check --generated | 通过；生产源文件均不超过 500 行；目录工具没有执行产品测试 |

首次完整 Go 检查因沙箱禁止 loopback 监听，HTTP／终端合同用例失败；允许本地监听后复验。原[受限环境日志](2026-12-16-native-host-plus-evidence/full-sandbox-blocked.jsonl.gz)保留，不当作产品失败或行为 RED。此前磁盘耗尽的尝试亦未产生行为结果，不能追认为已通过；本次补跑才取得以上实际证据。

## Windows 实测边界

Windows SSH 两次未建立连接，均返回 255；第二次显式限定连接等待。未进入该机执行命令，因此没有核实其当前宿主散列／版本、VS／SDK 安装情况，也没有实际点击原生 +、启动修改宿主或测试原生终端输入。没有创建测试任务、改用户配置、更新 demo 或操作现有 Session。不能将连接超时解释成“该机缺少 VS”，更不能把本地模型或 Windows test -c 当实机通过。

已通过异步问题请求恢复连接或提供新连接别名；该信息未到达前不声称可以执行 Windows 联调。用户此前的 Windows prompt／输入与 Anya 交付证据保留各自准确版本，不套用于此次源码。

## 可交付方案与剩余门槛

[原生宿主 Session + 交付方案](../../design/NATIVE_HOST_SESSION_PLUS.md)已明确：修改既有 Click、绑定当前活动工作台 Tab 的显式意图桥接、复用 Go 表单与 listOnly 回执、P 保持独立、关闭撤权与去重；同时列出源码／编译／完整 portable 宿主闭包散列和实际鼠标点击／输入矩阵。

当前 packager 只接受固定官方宿主归档 SHA；仅把 ASD 程序更新到新版本不能改变原生按钮。真正交付需专有宿主构建及完整包，不是放宽归档校验或覆盖系统 Windows Terminal。本轮没有生成未经验证的宿主补丁、可用桥接或候选 ZIP。

原生 + → Session 正向实际点击、取消／重复点击、只 Start 一次、宿主 Tab／窗口零增长、目标隔离、退出竞争、普通 shell／真实 Agent 输入，以及候选宿主打包和 demo 更新仍未完成；需求保持开放。

## 分工与 Git

DeepSeek v4-pro 本轮执行一次只读复核，没有修改文件、产出可应用补丁或运行测试。Codex 完成源码检查、旧实现失败、旧断言修正、全部复验与固定宿主审计。复核中建议添加 Go 标题栏坐标点击／直接新建 Tab，与原生宿主目标及用户 listOnly 语义不符，未采纳；对异步表单的疑虑经 openLaunchDialog 同步赋值代码核对后未采纳。不把建议算成已应用交付。

先前有界撤除工具调用失败、API 次数 0，仍无 worker 补丁应用。提交只包含本次入口撤除、测试和文档；原生宿主仍沿官方固定字节，未变更发布 tag 或远端。
