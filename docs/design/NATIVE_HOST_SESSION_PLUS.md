# 原生终端 + 新建 Session：可交付方案

2026-12-16。关联 [ADR-0121](../adr/0121-native-host-plus-session-intent.md)。这是实现与交付方案，尚无修改宿主的构建产物；不能当作原生 + 功能已经完成。

## 当前宿主的具体限制

固定 Windows Terminal v1.25.3131.0 对应 commit `f88b209f1e57e1d8ca35977260c3cddacccaeb31`。下列行号以下载的原始源码物理行计算，不能使用网页解析器压缩空行后的行号。

| 路径 | 固定源码位置与含义 |
| --- | --- |
| 原有控件 | `TabRowControl.xaml` 的 `NewTabButton` 是现有 SplitButton，不属于 Go TUI；不能用工作台内容坐标模拟该控件 |
| 控件取得 | `TerminalPage.cpp:336` 取得这一原生控件 |
| 原生主按钮点击 | `TerminalPage.cpp:397` 注册 Click；408 行直接进入 `_OpenNewTerminalViaDropdown`，没有可配置的应用回调／action 查询 |
| 下拉菜单动作 | `TerminalPage.cpp:1299` 创建菜单 action，1334 行使用 action dispatch；这是另一分支，不能替换主按钮 |
| 新建终端 | `TerminalPage.cpp:1365` 开始处理新 Tab／修饰键分支；回调必须在调用它之前决定是否消费点击 |
| 宿主身份 | `TerminalPage.cpp:237` 的 Initialize 接收窗口 HWND；它只有宿主窗口含义，不能独自代表当前活动的工作台 Tab |

源码、schema、实际设置注册表的 URL／SHA256 和准确行号见[审计数据](../testing/results/2026-12-16-native-host-plus-evidence/host-source-audit.json)。schema 与设置注册表没有主按钮回调选项；`newTabMenu` 配置下拉菜单，`defaultProfile` 决定新终端配置。只改 settings、快捷键、默认启动命令或 ASD Go UI，均不能在原生主按钮创建终端前接管。

这证明官方预编译宿主没有本需求所需的公开改绑入口，**不表示源码不可修改**。方案是维护产品专有的最小宿主补丁；不使用先开后关临时 Tab、遮盖原控件、全局鼠标钩子、DLL 注入或伪造另一个 +。

## 推荐实现与文件责任

1. **宿主入口**：保留现有 SplitButton。在现有 Click 处理里、进入终端创建函数前，尝试投递版本化的“新建 Session”意图。仅对完成握手且当前活动 Tab 确认为 ASD 工作台的目标启用；普通 Terminal profile 与其他窗口保留原行为。不能仅按标题、默认 profile、前台 HWND 或继承环境变量判定目标。已识别为 ASD 但目标退出／握手失效时显示不可用，不回退成新建终端来冒充成功。
2. **显式桥接**：扩展 `internal/instance` 的专有端点，与原激活消息区分。沿现有 Scope、SID、PID／创建时间／映像与绑定窗口检查；新增运行期握手和活动 Tab 关联。只携带 UI 意图和请求 ID，不携带待执行 shell 文本。原生窗口过程不能阻塞等待 Go UI；采用有界队列、明确 ready 状态与重复请求回执。UI 未就绪、忙于模态框、断连或关闭时不重放旧点击。实现还需针对 HWND／PID 复用和迟到消息验证。
3. **Go UI 接收**：`internal/cli/workbench.go` 在 program 就绪后注册接收器，再投递专用 UI 消息；`internal/ui` 沿现有输入排空与 `beginSessionCreation` → `workspaceSessionLaunch` → listOnly 表单路径处理。重复点击不能覆盖已输入的表单或重复 Start。创建成功只合并、选中 Session 列表；原活动 Run 保持，用户 Enter／双击再切换使用。P 继续走自己的 `acceptLaunchedSession` 行为，不改为 listOnly。
4. **宿主构建与打包**：固定上游 commit、补丁和许可证，使用该版本声明的 Windows 构建工具生成 portable 宿主。实际点击代码属于 TerminalApp 组件，不能只替换 WindowsTerminal.exe 就假定改动已装入。记录修改组件及完整宿主闭包的散列、构建日志和来源；`tools/release/package_windows.py` 当前只接受官方归档 SHA，必须增加显式的专有候选输入与验证，不放宽成任意归档。正式升级需要带宿主的完整包和清晰的能力版本检查；仅更新 ASD 程序不足以交付此功能。全局 Windows Terminal 和其他安装目录不修改。

已有 listOnly 合同可复用，但不把目前的模型直接调用算作宿主已连通。源码审计只定位补丁入口，不证明新增 IPC、宿主编译或点击验收通过。

## 必须交付的验收产物

| 场景 | 必须观察的结果 |
| --- | --- |
| 实际点击原生 + | 验证目标 HWND／原控件身份后点击其主按钮；表单打开，原生 Tab／窗口数量不增加，终端输入写入计数不增加 |
| 创建与切换 | 确认一次仅 Start 一次，Session 列表增加一次；原活动 Run 与草稿保留；Enter／双击能在当前工作台切换 |
| 取消、重复点击和慢启动 | 取消不 Start；重复点击不替换表单；排空已接受输入后才打开；迟到消息不重放 |
| 原生输入 | 普通 shell 保留文本、Enter、Ctrl+C、方向键和粘贴；静置 prompt 不增长；首条命令只执行一次，重连不重放；受控原生读取 fixture 与真实 Agent 分开记录 |
| P 预置 | 原入口、选择与启动行为保持，命令执行一次；不误入 listOnly |
| 宿主／目标隔离 | 另一个普通 Terminal 窗口／Tab 不接收 ASD 创建意图；旧 HWND、已退出工作台、错误 Scope 和不匹配握手被拒绝 |
| 退出与恢复 | 撤销桥接后不连接旧身份；保留原 Run；宿主与 ASD 能力不匹配时给出明确不可用状态 |

实际点击应同时记录原宿主与 ASD 身份、Tab／窗口前后计数、表单可见性及受控终端写入。可用 UI Automation 调用原控件补自动化，仍需一次真实鼠标主按钮路径；不得仅直接发送 Go 消息或调用 `beginSessionCreation`。桌面驱动只使用隔离 fixture 与自有进程，不使用剪贴板。Windows 构建、模型／ConPTY 执行和 Windows Terminal 桌面点击分别记账。

## 本轮可交付与阻塞

已交付侧栏误加入口撤除、相应本地回归、固定源审计及本方案。Mac 本地编译不能生成或验证完整 WinUI／MSBuild 宿主。两次 Windows SSH 连接均未建立，因此未核实该机 VS／SDK 是否安装，也没有执行原生点击、宿主构建或 Windows 输入；不能写成“该机缺少 VS”或“Windows 测试通过”。真实目标 Agent 仍按原项目门槛未验证。

宿主 fork、桥接实现、候选 portable ZIP 与上述 Windows 验收仍是后续交付项，不因本地模型测试通过而关闭。当前不能更新 demo 宣称原生 + 已完成。
