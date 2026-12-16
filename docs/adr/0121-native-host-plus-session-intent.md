# ADR-0121：原生终端 + 的 Session 创建意图

2026-12-16，用户语义已确认；侧栏误加控件已撤除，原生宿主接入尚未实现。关联 FL-001／FL-003／FL-018、FR-01／FR-03／FR-11。更正 ADR-0115 的入口选择。

## 决定与边界

用户要替换的是外层终端 Tab 栏已有的 +：在当前 ASD 工作台打开现有新建 Session 表单，成功只加入会话列表，后续可切换；不新增侧栏 +，不新建独立终端 Tab／窗口。P 预置入口保持现有行为。原 listOnly 创建、输入排空与不重放合同保留，但内部模型入口不能声称已经连接原生按钮。

撤除误加的侧栏控件、渲染值、鼠标矩形和提醒避让。保留既有 n／N 和 P。原生 + 的替换仍是未完成能力，不用先新建临时 Tab 再关闭、改 defaultProfile 或伪造另一按钮替代用户要求。

## 宿主源码证据

产品内部 Tab 条在 ADR-0041 已移除。包内固定宿主 Windows Terminal v1.25.3131.0 的 [TerminalPage.cpp](https://github.com/microsoft/terminal/blob/f88b209f1e57e1d8ca35977260c3cddacccaeb31/src/cascadia/TerminalApp/TerminalPage.cpp#L397) 在 `_newTabButton.Click` 中直接调用 `_OpenNewTerminalViaDropdown(NewTerminalArgs())`。它不查询 ASD UI，也不把这一点击作为可重绑 action 分发。`newTabMenu` 配置的是下拉菜单，`defaultProfile` 只能决定新 Tab 的启动配置；两者都不能实现本需求。

当前产品只有工作台激活 IPC，没有原生宿主 + 到新建表单的回调。真正替换需要修改并重建产品自带宿主，在创建终端前分发显式 UI 意图，并校验当前宿主／工作台身份；还需打包来源、许可证、二进制散列及 Windows 原生点击、取消、重复点击、其他宿主窗口和退出竞争回归。此为待实现方向，尚未构建或发布修改宿主。

## 实际验证

见[撤除与调查报告](../testing/results/2026-12-16-native-host-plus.md)。历史发布附件与 Windows demo 未被替换，不能将本轮源码撤除计为原生 + 已完成。

## 2026-12-16 补跑与可交付路径

磁盘清理后补齐侧栏撤除的旧实现失败证据，并更正完整回归中一项仍要求显示侧栏按钮的过时断言；本地完整 Go、Windows 交叉编译与实际 Windows 执行分别记账，见[报告](../testing/results/2026-12-16-native-host-plus.md)。

已核对 tag 的不可变 commit 为 `f88b209f1e57e1d8ca35977260c3cddacccaeb31`。原生主按钮 Click、下拉 action 与 schema／设置注册表的散列及准确源码物理行号见[审计数据](../testing/results/2026-12-16-native-host-plus-evidence/host-source-audit.json)。先前网页解析后的行号不是 GitHub 源文件物理行号，已将链接更正到 397 行。

结论限定为：**当前官方预编译宿主不能通过公开配置改绑这个主按钮；修改宿主源码可实现**。它不是“Windows Terminal 在技术上永远做不到”。本轮未生成定制宿主，也未接通新建 Session 桥接。推荐的补丁位置、身份约束、包交付和实际点击／输入验收详见[可交付方案](../design/NATIVE_HOST_SESSION_PLUS.md)。Windows 联调连接两次未建立，不能据此断言该机缺少构建工具，或将本地通过计为实机点击通过。

2026-12-16：本 ADR 中已经完成的实现已随 [Alpha 9](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.9) 发布，受测产品源固定 bb3fa6c1；[同源 CI 与附件记录](../testing/results/2026-12-16-alpha9-release.md)单独保存。用户 Windows 实机不可用，本版未实测；原生宿主 + 改绑仍未交付，不把侧栏误加控件撤除算成该功能完成。此前准确源的局部原生证据不追认为本版实机接受。
