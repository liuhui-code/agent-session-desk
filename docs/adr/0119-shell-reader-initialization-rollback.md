# ADR-0119：补全初始化失败时撤销半安装读行器

2026-12-15，已接受，补充 ADR-0113；关联 FL-001／FL-002／FL-018、FR-01／FR-02／FR-11。实际源码、RED→GREEN 和平台范围见[报告](../testing/results/2026-12-15-new-session-autonomous-prompt.md)。

## 问题

用户确认 Alpha 8、Windows 10，侧栏 +／n／N，首命令空或非空都发生，完全不操作仍持续新增目录提示。与 ADR-0118 的显式 Enter repeat 缺口不同。

受控 Windows Server 2025 使用系统 PSReadLine 2.0.0 时，关闭 Prepare 保持一个默认 prompt；开启初始化后首个观察已有 23 个 prompt。进一步只增加异常取证，再次增长，捕获 `Native shell reader unavailable`：导入模块后桥接未找到预期方法。原 catch 仅发 warning，却留下新模块的全局 PSConsoleHostReadLine；它不能可靠等待原生输入。不是根据刷新周期猜测 Enter，也没有改 prompt 来掩盖循环。

## 决定

- 将原生 reader 替换视为同一新 shell 内的可回退操作。变更前保留当前 reader 的 **ScriptBlock 值**与已加载 PSReadLine 模块。不能仅留可被替换的 FunctionInfo，再在失败后取它的 ScriptBlock。
- 导入或桥接失败，先撤销部分导入的模块，再通过原 PSModuleInfo 恢复完整模块（清单版本、嵌套导出命令），而非仅导入 Path 指向的根脚本；恢复原 reader 的函数体。原本没有 reader，则清除残留函数，让宿主使用普通输入。警告只说明建议不可用、回到原输入，不宣称补全已启用。
- Function provider 读取／删除使用可见函数名；设置使用 global scope。独立进程回归覆盖原 reader 存在／不存在，原生测试继续验证真实 shell 实际等待并处理输入。
- 成功初始化的固定包、原生桥接和按键不变。旧运行时不满足方法合同时允许明确回退；不伪称已运行新版本读行器或支持历史预测。
- 不吞空行／Enter／Ctrl+C，不定时重试初始化，不改刷新、屏幕、首命令参数、重连输入、持久格式或 runtime pin。首命令只在新 shell 启动时执行一次；重连不重放。
- 不改变任何执行策略、不自动答复信任提示、不修改 profile／用户历史。额外 Restricted 进程对照发现模块发布者确认阻塞，是不同的未解决边界，不将其记作本轮 prompt 修复通过。

## 范围

Windows Server 2025 的系统旧模块用于复现兼容路径，不能替代用户 Windows 10／实体 Windows Terminal 的现场验收。本地真实 PowerShell PTY、回退合成模块和 Windows 原生组件分开记录，不把文档目录校验当作产品测试。ADR-0118 的独立输入修复仍保留。

2026-12-15 后续：用户授权的 Windows v2 Status Test demo 已更新到 clean `680b5b1f`；Windows 10 模型与 PowerShell 7 非交互合成恢复通过，原入口实际 probe／哈希核对成功。没有启动用户工作台或对默认 Windows PowerShell 5 做实体 shell 验收，不据此关闭上述门槛，详见报告“Windows demo 后续交付”。

2026-12-16：本 ADR 中已经完成的实现已随 [Alpha 9](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.9) 发布，受测产品源固定 bb3fa6c1；[同源 CI 与附件记录](../testing/results/2026-12-16-alpha9-release.md)单独保存。用户 Windows 实机不可用，本版未实测；原生宿主 + 改绑仍未交付，不把侧栏误加控件撤除算成该功能完成。此前准确源的局部原生证据不追认为本版实机接受。
