# ADR-0113：普通 PowerShell 的原生历史建议与补全

2026-12-15，已接受。用户要求 iTerm2 式历史命令提示／自动补全，并明确限定普通 shell；Agent CLI 保持原生输入。关联 FL-001／FL-002／FL-018、FR-01／FR-02／FR-11，补充 ADR-0014／0016／0090，不新增聊天输入框。

## 决定

- 本轮支持默认 Windows PowerShell／pwsh 的新建普通交互会话。由 PSReadLine 管理实际编辑缓冲、光标、历史与补全，不由工作台记录按键、读取屏幕猜命令或另存历史数据库。cmd、Unix shell 和直接 Agent CLI 不注入补全器；其原生能力保持。
- 使用原样嵌入的官方 PSReadLine 2.4.5，适配 Windows PowerShell 5.1 及 PowerShell 7。固定提交、包和成员 SHA256、BSD-2-Clause 见 [复用清单](../REUSE_MANIFEST.md)。不在运行时联网或安装用户模块，不修改 profile、全局环境、执行策略、历史路径／保存／敏感过滤规则。
- 配置 History 单一来源、InlineView；行末 RightArrow 接受建议，中间位置仍移动光标；Tab 使用 MenuComplete，Ctrl+R 使用 ReverseSearchHistory，↑／↓ 按已输入前缀查历史。接受建议／菜单项仍由原生编辑器处理，Enter 由 shell 原样处理，不由应用自动发送。原生菜单 Esc 与 Ctrl+C 沿原编辑器取消。F2 仍是工作台重命名，不承诺其 PSReadLine 视图切换快捷键。
- 只识别 powershell／pwsh 的完整 basename，以及无参数或仅 NoLogo／NoProfile／NoExit 的明确交互参数；NoExit 加末尾 EncodedCommand 可保留一个原首命令。File／Command／NonInteractive／未知选项和非交互编码启动不改写。原 startup 按 UTF-16LE 校验后原样接在初始化代码之后，单个 EncodedCommand 保留 Windows 长度防护。
- Manager 在元数据可写检查之后、真实 Start 之前生成有效启动参数。持久描述与最近配置仍保存用户的原始 resolved Launch，避免重开／恢复累积生成代码和缓存路径。正常启动每个新 Run 初始化一次；重连不向现存 shell 或 Agent 写初始化指令。进程级或 Launch Env 的 ASD_SHELL_COMPLETION=0 可关闭整段初始化，最后一个同名覆盖优先。
- 每个用户缓存仅发布一个固定版本／校验和目录，临时目录完整写入后原子发布，并发赢家重新校验。每次使用核验所有原包成员的类型／尺寸／哈希，拒绝链接或已改内容，不静默覆盖。模块原许可留在包及缓存；用户历史不进入缓存。协议、psmux runtime pin、SQLite 和 UI 配置版本不变。

## 读行兼容

宿主可能在 EncodedCommand 前自动加载旧 PSReadLine。仅导入新版本会撞同名 cmdlet；移除旧模块后，PowerShell 还可能缓存旧 PSConsoleReadLine 类型，导致查询新配置却由旧读行器接收按键。实际 PTY 的 Tab 失败复现了这个差异。

本轮在新 shell 中移除已加载模块，导入固定包，再从实际导入 cmdlet 的程序集取得原生 ReadLine 方法。PSConsoleHostReadLine 桥接沿上游保持 last-run-status／StrictMode 语义，显式调用该方法。编辑／历史／候选计算仍全部由原生 PSReadLine 执行。桥接函数从同版本上游适配并保留 BSD 归属；固定模块文件不修改。初始化不支持时显示通用提示并保留普通 shell，不声称 Agent ready。

参考 iTerm2 [自动补全／shell integration 文档](https://iterm2.com/documentation-shell-integration.html)，借鉴其能力目标，不复制 GPL 产品代码；使用 PowerShell 官方原生编辑器交付类似操作，不宣称 iTerm2 浮动窗口像素一致。

[实际检查与未完成的 Windows 门槛](../testing/results/2026-12-15-shell-history-completion.md)单独记录。

2026-12-15 后续：[ADR-0119](0119-shell-reader-initialization-rollback.md)补充初始化失败回退。系统旧读行器环境复现了桥接缺方法后遗留全局函数、无操作 prompt 增长，原 warning 不足以保证原生输入安全。现在失败时撤销部分导入并恢复原 reader；旧运行时可能继续使用原模块、不具备新建议能力，不将模块清单版本当作实际读行器兼容证明。

2026-12-15：本 ADR 的已实现切片已随 [Alpha 8](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.8) 发布，准确产品源 a1741d4e。正式 CI、草稿及公开匿名六附件验证见[发布报告](../testing/results/2026-12-15-alpha8-release.md)；不提升本 ADR 其余开放门槛，真实 CLI／Windows 实体交互与完整资源接受仍按各自证据记账。

2026-12-17 后续：[ADR-0126](0126-shell-reader-nullable-signature.md)将 reader 反射参数从 bool 改为固定包实际 Nullable[bool]。用户 demo 实际 2.0.0／无预测选项确认未启用预测，但尚未取得其初始异常；真实程序集严格匹配 RED→GREEN 与本地 PTY 通过不替代 Windows 实测。保留原初始化失败恢复，旧模块环境启用补全的原生回归必须得到 2.4.5／桥接；[实际记录](../testing/results/2026-12-17-shell-reader-signature.md)单列，本轮 demo 未更新。
