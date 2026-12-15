# 2026-12-15：Alpha 8 新建后无操作仍新增提示符的追查

关联 FL-001／FL-002／FL-018、[ADR-0118](../../adr/0118-confirmation-enter-input-ownership.md)／[ADR-0119](../../adr/0119-shell-reader-initialization-rollback.md)。本轮继续暂停界面改版。

## 当前结论

用户明确现场是已发布 Alpha 8、Windows 10，侧栏 +／n／N，首命令留空或填写都发生，完全不操作仍持续新增目录提示行。此前 `0d156705` 修复的是导航确认 Enter 的显式 repeat 跨焦点归属，不能解释这条无操作现场。**本轮已在系统旧读行器环境复现无输入增长，定位到初始化失败遗留的全局 reader，并实现回退修复；用户 Windows 10 实体宿主仍待现场复验。** 没有修改刷新频率、吞掉空输入或屏蔽画面。

本地 main 为 `0d156705`，正式 Alpha 8 产品源为 `a1741d4e`。原生 CI 对照均在隔离诊断分支 `diagnose/new-session-idle-20261215` 上执行，使用公开 Alpha 8 的配套原生 runtime；诊断源含上述 repeat 防护，因此不是发布 EXE 本体的桌面回放。main 的正式 workflow、发布标签、Release、用户安装、运行会话与设置均未修改。

## 关闭初轮证据缺口

初轮 Windows fixture 用首命令替换 prompt 并计数。它验证了输入与重连合同，但没有覆盖空首命令及默认 prompt，也没独立确认 PSReadLine 桥接安装。本轮新增三层受控对照：

1. 真实后端／shell：保留默认 prompt、首命令留空，启动后才打开 v2 视图。连续 30 次 Refresh／Preview，每次间隔 100ms；记录提示符数量。观察结束后才提交第一次真实输入，用文件确认输入可用。
2. 真实 Manager／Model／writer／轮询：+／n／N × 补全开／关。无宿主键输入的 Tea 程序里，实际创建并打开默认 shell；比较原后端屏幕、UI 原生屏幕，同时计数 SendText／SendKey／SendKeyEvent／Paste。空闲期间调用数必须为零，之后明确粘贴＋Enter 必须恰好两次。包装连接转发 v2 视图授权与输入 drain；未转发 clipboard／warm-view 可选接口，不据此声明这些能力已覆盖。
3. 原生 stdin／stdout：将实际 Tea Model 放入外层 ConPTY，使用原 stdin、stdout 及原输出模式初始化；再创建内层真实 shell。+ 用原生鼠标事件，n／N 用原生文本，Ctrl+S 提交空表单；+ 创建只入列表，之后显式 Enter 打开。对照外层绘制屏幕与内层原 shell，区分终端真实新增和宿主重复绘制。最后显式命令写文件一次，并发送管理退出；清理由各自隔离 namespace 的 Stop 完成，未另行核验子程序正常退出状态，不能将发送 q 当作已证明正常退出。

这些是 Windows Server 2025 原生组件／ConPTY 证据，**不是用户 Windows Terminal 窗口、实体键盘或发布 EXE 的桌面接受**。原生 stdin/stdout fixture 省略 CLI 的桌面 owner／单实例窗口绑定，不隐瞒这一差异。工作目录、数据库与补全缓存使用合成测试隔离目录，未访问用户现场会话／历史。默认 prompt 对照保留 CI runner 的原生 PSReadLine 历史策略，未采集其历史文件；它不等同于已验证任意用户历史配置隔离。macOS PTY 则沿原 fixture 使用合成历史。

## 实际执行

| 运行 | 来源与结果 |
| --- | --- |
| [49564936082](https://github.com/liuhui-code/agent-session-desk/actions/runs/49564936082) | `8c994802`。真实 Model 六个子项全部通过，34.33 秒；空闲输入转发为零，内外默认 prompt 各一个。真实默认 shell 四个子项（PowerShell／pwsh × Prepare 开／关）全部通过，21.03 秒。每组 30 个样本均一个 prompt，随后明确输入可用。 |
| [49566333316](https://github.com/liuhui-code/agent-session-desk/actions/runs/49566333316) | `95cd3777`。真实 stdin/stdout／ConPTY 的 +／n／N 三个子项全部通过，23.42 秒；原 shell 与外层绘制均一个 prompt，明确输入成功。再次执行四个原后端对照通过。 |

各次运行的日志与 stderr 见[证据索引](2026-12-15-new-session-autonomous-evidence/index.json)，gzip 同时记录原文及压缩字节的 SHA256。没有把多次运行相加为独立覆盖场景。

runtime 下载前校验完整 ZIP SHA256 `82837b38eb680a55fc18e79a619df4ae757697826681c9a6fc87ee75e96b7d8a`；实际 psmux SHA256 `1b9758d4488f244dd653c4a4e1cd3cbcd29793961e969c87d717c54094224a83`。初轮两次开关对照的默认环境都加载 PSReadLine 2.4.5，因此关闭 Prepare 并没有覆盖系统自带旧 PSReadLine；进一步环境对照单独记账，不据此排除旧 Windows 环境。

## 根因、修复与范围

[49566971621](https://github.com/liuhui-code/agent-session-desk/actions/runs/49566971621)（`95095a3b`）补齐 PSModulePath 仅指向系统模块的环境，实际基线 PSReadLine 2.0.0。未经过 Prepare 时，连续 30 样本一个 prompt；开启后首个观察已有 23 个 prompt，且后续取屏继续增长。此时除了打开 v2 观察／Refresh／Preview，没有任何终端输入。原生 ConPTY 的默认环境三入口仍通过；失败不是把整个 Windows 环境笼统归为不兼容。

[49567949321](https://github.com/liuhui-code/agent-session-desk/actions/runs/49567949321)（`948a51e2`）仅增加合成目录异常留证，重复同一路径，首屏 5 个 prompt、清理观察已增长到几十个。捕获准确异常为 `Native shell reader unavailable`，位于 reader.ps1 的 GetMethod 空结果检查。导入后未能建立预期 ReadLine 方法桥接；catch 只警告，却保留了新模块导出的 PSConsoleHostReadLine。控制组默认新模块 2.4.5 的实际桥接存在、提示符稳定。证据确定失败发生在方法选择／桥接阶段，未单独记录故障瞬间的程序集完整身份，因此不把 CLR 程序集缓存的具体机制写成额外已证实结论。

最小修复在 prepare.go 与独立 recover.ps1：变更前保存原模块和原 reader 的 ScriptBlock；失败先清理部分导入，再通过原 PSModuleInfo 恢复完整模块及原函数体，无原 reader 则删除残留函数。正常路径不变，失败只发一次明确回退警告；不重试初始化，不调用虚构 Enter，不改变 Refresh、原 prompt 或首命令 argv。旧运行时可能继续使用原模块而不支持新行内预测，不能只看模块清单版本便宣称完整补全。

独立局部 RED 使用临时假 PSReadLine 模块：先导出 BROKEN reader，再使实际桥接失败；原 catch 在有原函数／无原函数两种情况都留下错误状态。修复后分别恢复 ORIGINAL 返回值／没有残留函数。早期两次回退尝试暴露了 FunctionInfo 引用与 Function provider 读取 scope 的问题，失败日志保留；最终保存 ScriptBlock 值、用可见函数名读取和删除。又以 StrictMode 2／ErrorActionPreference Stop 对照复现“无原函数时取空对象属性”的新缺口，改为先判断再保存；最终四个子项通过，不将中间失败记作 GREEN。

- **已证实：** 无操作增长可以发生在原后端 shell，而非只有外层画面；触发条件是系统旧 reader 的补全初始化失败，取屏不等同于输入。之前新机器默认均为 2.4.5 的对照缺少这一条件。
- **尚未证实：** 周期 Refresh 与 view notification 可能合并不充分而多取屏。没有证据证明它会追加真实 prompt；未修改该通道。
- **独立未解决边界：** 两次 RED 运行额外使用进程级 Restricted 策略时，补全导入停在发布者信任确认，没有到 prompt。关闭 Prepare 时仍可输入。这不是本轮已复现的无操作循环；最终回退回归不包含此场景，不自动答复、不放宽策略，也不将该对照记作通过。
- **平台限制：** 用户补充 Windows 10、空／非空首命令均触发；尚缺其原 Windows Terminal 的实际读行／窗口采集。现场 SSH 只读探测超时，未连入其运行环境。Server 2025 的系统 2.0.0 是可重现的兼容路径，不是 Windows 10 桌面验收。

## 本地检查

- 普通全量与 `go test -race -p 1 -json ./...` 均 exit 0：1,386 顶层／3,188 含子项 pass，189／246 skip，27 测试 package pass，0 fail。未变化 package 可复用 Go 缓存；普通执行中的 opt-in PowerShell／Windows 项仍跳过，另行执行结果不混入这个统计。
- 设置隔离 ASD_TEST_PWSH，最终 shellintegration 全包通过，13.516 秒：包括真实 macOS PowerShell 7.5.4 PTY 的原历史／补全回归、部分导入回退及严格模式四子项（回退部分 6.10 秒；完整清单／命令恢复 1.60 秒）。它不是 Windows 结果。
- vet、go mod verify、source limits、catalog check／generated 与 diff check 通过。339 目录用例仍 designed／not_run，TC-LCH-001 增补旧 reader、空／非空首命令与回退设计；不据此回填整项 Windows 接受。

## 实施与委派

DeepSeek v4-pro 并行只读复核 shell 启动与取屏两条链路，指出初轮 fixture 缺口并提出候选；两次均未执行测试、未提交补丁。后续 bounded_impl 测试任务被路由器以 protected-domain 判定返回 needs_codex，0 API calls，直接由 Codex 接手，没有改写任务绕过。所有最终生产代码、回归和原生 CI 验证由 Codex 完成；没有接受 worker 补丁。

诊断分支 workflow 仅 contents:read；正式 main workflow 未改，无新发布／标签、无远端 main 推送。最终产品代码和回归同步到本地 main；源码相等核对与 Windows 最终结果见本报告追加记录。原有 repeat 防护仍是独立修复，首命令一次和原 Run 重连不重放继续按真实文件与输入记录验证。

## 修复验证的中间失败

[49569271281](https://github.com/liuhui-code/agent-session-desk/actions/runs/49569271281)（`a64cf1a8`）将真实 Manager／UI 与原生 ConPTY 三入口全部改为系统旧模块：UI 六子项 38.82 秒通过，原生 stdin/stdout 三子项 25.47 秒通过，均零空闲写入、一个原 prompt、明确输入可用；Windows 上 pwsh 的回退合成两子项也通过。后端八子项全部失败，原因是新测试复用的 newShellFile 会 TrimSpace，期待值却含末尾换行，真实文件已写入 INPUT／FIRST。保持该运行失败；它没有执行到后续重连，不能据此宣称首命令／重连合同已通过。

最终仅修正这三个文件期待值以匹配既有 helper 的归一化合同，内部换行与完整次数比较仍在，重复 FIRST／INPUT 不会被裁剪隐藏。系统模块版本从关闭 Prepare 的真实控制组校准，不把 2.0.0 硬编码为其他 Windows 机器的必需版本。并加入上述严格模式快照守卫；生产取屏、输入、首命令与重连代码未变化。


[49570807590](https://github.com/liuhui-code/agent-session-desk/actions/runs/49570807590)（`de0c3c3a`）修正文件断言后，后端六子项通过，但两个旧模块回退子项在真实输入成功后测到模块版本 0.0（基线 2.0.0），全运行保持失败；尚未进入这两个子项的重连验证。UI 九子项与严格回退合成四子项通过。原因是 Import-Module -Name PSModuleInfo.Path 导入的是 psm1 根脚本，丢失清单版本及嵌套导出命令，不能把“已能输入”当作完整恢复。

新增独立真实 pwsh 进程的 TestReaderModuleRecovery，用版本 1.2.3 的合成清单／ORIGINAL reader／ORIGINAL_OPTION 导出验证。按 Path 恢复明确 RED（Original module manifest lost），改成 Import-Module -ModuleInfo 后 GREEN。原生后端同时校准未初始化的原模块版本，并实际调用 module-qualified Get-PSReadLineOption 读取 EditMode，验证导出命令可用；不只比较画面或版本文本。


## 最终 Windows GREEN

[49572229073](https://github.com/liuhui-code/agent-session-desk/actions/runs/49572229073)，准确源 `9cd3bd898d8f15619c252bfb6d7787e34f468d4e`，job 成功、4 分 20 秒。最终产品两份变更文件、既有 reader、四份回归文件及输入路由共九个关键文件与本地 main 逐字节相同，见 source.json；这不是整仓库／实体宿主一致性声明。

| 检查 | 实际结果 |
| --- | --- |
| 真实 Manager／UI，+／n／N × 补全开／关，系统旧模块 | 六子项全通过，32.05 秒；空闲输入方法调用零、原后端和 UI 一个 prompt，之后明确输入各一次。 |
| 原 stdin/stdout／ConPTY，+／n／N，系统旧模块 | 三子项全通过，20.09 秒；原 shell 与外层绘制一个 prompt，明确输入可用。 |
| 原生后端／shell，八子项 | 全通过，141.17 秒；包含 PowerShell 默认／系统旧模块、pwsh、新初始化开／关以及旧模块空／非空首命令。四阶段 prompt 稳定为 1／2／2／3，第一阶段零输入；原 Run 重连不重放。非空首命令 FIRST 文件始终一次；INPUT／AFTER 各一次。 |
| 实际 reader／模块命令 | 原生默认 2.4.5 的新桥接存在；系统旧模块失败后恢复 2.0.0，与关闭初始化控制组一致，新桥接不存在且明确警告；每组实际 module-qualified Get-PSReadLineOption 都返回 Windows 编辑模式。没有将旧环境回退冒充新历史预测。 |
| Windows 上 pwsh 的部分导入／完整模块恢复 | 两顶层／六含子项全通过，1.608 秒；含 StrictMode、原函数有／无及清单版本与导出命令恢复。 |

本轮没有新增版本／标签或更改已发布 Alpha 8。已验证的是源码修复和有界原生组件对照；上述代码回合结束时未替换用户安装；下节单独记录随后授权的 demo 交付。实体 Windows Terminal、完整键盘／IME／资源、真实 Agent 等门槛保持各自范围。


## Windows demo 后续交付

用户随后明确要求更新 Windows demo。机器已恢复可达：Windows 10 19045。只读核对发现，桌面 Alpha 入口仍是 11 月旧构建；依照既有 demo 交付约定，本次更新 **Agent Session Desk v2 Status Test**，目录 `%USERPROFILE%\asd-v2-status-20261213`，namespace 保持同名。未改动旧 Alpha 桌面入口。

干净源码 `680b5b1f0ae647b7fb4a765590a58412e01f1bbe`，Go 1.27.4 普通 Windows amd64／CGO=0／trimpath 构建，`vcs.modified=false`。程序 `asd-reader-680b5b1f.exe`，28,876,288 字节，SHA256 `6315bf9b026e19943ed6b551e9cda165d4db5a547c76d4c7a884ee0b971b6475`。产品与 UI／shell 两个测试 exe 的三个哈希在 Windows 逐一验证；程序 probe 与原 launcher 的 metadata 12／UI 7 及全部 runtime 合同相同，安装内三个 runtime 文件也实读 SHA256 核验通过。

Windows 10 实际执行：UI 三顶层／十二含子项、PowerShell 合成回退两顶层／六含子项，全部通过、零 fail／skip。UI 是受控模型，覆盖确认 repeat、+／n／N／P 空闲刷新和重连零重放；shell 使用已安装 PowerShell 7.7.0 的非交互临时模块，覆盖原函数有／无、StrictMode 和完整清单／导出命令恢复。没有运行工作台、真实 shell idle 或实体窗口输入；前节 Server 2025 的默认 shell／ConPTY 证据不因此升级为 Windows 10 实体接受。

首次用 Windows PowerShell 5 执行暂存 ps1 被系统 Restricted 文件策略拒绝，尚未进入验证／切换；不记作测试通过。随后使用仓库既有交付流程的 PowerShell 7（RemoteSigned）执行同一验证，未改任何执行策略、profile 或用户历史。此检查不证明默认 Windows PowerShell 5 下所有补全／信任路径通过，先前 Restricted 发布者确认边界保持开放。

于 **2026-12-15 23:35:04 北京时间**完成更新锁内切换：确认 UI 关闭、清单与 review 哈希相同、无 pending／intent；旁置新 exe，保留 `asd-selection-quote-68d2fbf4.exe`，以 File.Replace 非覆盖备份原清单为 `alpha.before-reader-680b5b1f.json` 后原子切换。备份 SHA256 `e90219eb5c52e1b46838d7c0635cb0b6ea4c9a041648fddb41ac5daee4bb9511`，新清单 `16eb2e94717bb44722eb003a4cd424df2c62a707648179fc9322b52bf0bc94e5`。

原快捷方式 SHA256 前后一致；独立读回 Start.cmd，确认仍执行固定 asd-launch.exe，实际 launcher probe 解析到 clean `680b5b1f`。交付前后 scoped 后台 runtime 均 **0**，不是非零后台进程保活验收；未停止任何 Run。交付脚本对用户 data 文件读写 **0**，工作台启动 **0**，未操作桌面／剪贴板，未发布新 GitHub 版本或推送 main。

重新双击原 **Agent Session Desk v2 Status Test**，新建 Session 验证修复。既有运行中的 shell 不会被自动注入初始化或重放首命令。[交付证据](2026-12-15-new-session-autonomous-evidence/windows-demo/index.json)保存构建信息、脚本、合成日志、准确计数及回执；build-info 的原始尾 tab 留在 raw.gz，可读文本去尾空白；不归档其他入口清单、私人会话数据或实际 PID 集合。本轮交付按既有流程由 Codex 执行，无新的 worker 补丁。
