# Windows 六个 PowerShell 会话重开与恢复复验

2026-12-20，TC-UI-001／TC-LIFE-002。Windows 10 build 19045，使用公开 Alpha 11 便携 ZIP 复制出的独立工作台。测试副本采用独立 namespace、状态目录和宿主设置，程序字节与当日 demo 相同，SHA-256 `85d9cc4b1c0d6f408bbf1bb536808d88b160ebcea6fdcf7e848df6e4ff3d4237`。工作区 Go 和模块构建输入清单仍为 1,464 项，SHA-256 `6fccf1d0378d27286b4f51c8f0262448781607c19fcbafc2abb0a6c0ba8c2ce2`。试验使用 Windows PowerShell 5.1.19041.6456 和 PowerShell 7.7.0 各三个普通会话，没有启动真实 Agent。[demo 基线](2026-12-20-windows-demo.md) · [Alpha 11 发布记录](2026-12-19-alpha11-release.md)。

## Windows Terminal 实际桌面

| 场景 | 绑定耗时 | 六个名称及首个原 Shell 提示全部可见 | 关闭至进程退出 |
| --- | ---: | ---: | ---: |
| `Start.cmd` 首开 | 1,770 ms | 2,209 ms | 650 ms，退出码 0 |
| `Start.cmd` 重开 | 919 ms | 1,320 ms | 163 ms，退出码 0 |

34 次原生 Alt+数字导航均观察到对应 Shell 的唯一提示。读取时间从派发按键到 UI Automation 观测匹配，范围 115–608 ms，中位数 160.5 ms，包含轮询与 UIA 读取开销。样本来自单机短流程，用于复现观察。开始、首次关闭后、重开后、再次关闭后分别比对六组 Session／Run／backend ID、Shell PID、创建时间与映像。四次 `list --json` 耗时 314–397 ms。

真实窗口接收两条合成命令。先在第 1 个会话键入草稿，切到第 6 个显式提交一次，回到第 1 个核对草稿。关闭并重开工作台后完成五轮 1→6 导航，仍在第 1 个原 Run 看到草稿，且文件系统尚无该命令回执。显式 Enter 后，第 1、6 个会话的专属文件各记录一次正确命令，第 2–5 个会话没有回执。用窗口当前提示、CLI 独立快照、Shell PID／创建时间以及文件回执交叉验证。六个原测试 Shell 最终均通过精确 `stop` 结束，测试窗口均正常关闭，私有进程残留为零，任务已移除。实际日用 demo 程序指纹未改变，未读写日用会话或系统剪贴板。[独立结果回读](2026-12-20-six-shell-reopen-evidence/desktop.json)。

正式结果之前保留四次夹具失败。第一次辅助脚本加载被 Windows 策略拒绝，未创建 Shell。随后六个 Shell 已启动，PowerShell 5.1 将 `ConvertFrom-Json` 外层数组计为一项，退出清理六个原进程。下一轮脚本的共享窗口引用范围错误，拒绝发送输入；按精确绑定在交互桌面正常关闭私有窗口并清理六个 Shell。再下一轮成功看到六个名称与首屏，键盘夹具误用 `[ushort]` 失效，发送按键为零，两类进程均已清理。最终改用 `[uint16]` 和已验证的作用域，使用新的隔离副本全程复验，系统脚本执行策略保持原样。

## 元数据与升级回退

- 对隔离的六会话 SQLite 做 `metadata check`、备份、恢复至新 `state-dir`、检查 v12 和读取 `history`。六组 Session／Run／backend ID 与桌面运行一致，源文件及备份摘要保持，恢复到已存在目标的请求被拒，既有目标摘要保持。首次观察器将嵌套 `session` 的字段按顶层读取，导致校验失败，修正观察器后以同一批六会话元数据通过。TOML、输出记录、进程和 Agent 历史均在本次数据库恢复范围之外。
- `TestWindowsNativePortableUpdateRollbackAndKilledTransaction` 使用公开、干净且运行库兼容的 Alpha 10 与 Alpha 11 程序，验证实际打包探测、受控流式下载、工作台在线时拒绝更新、入口切换、真实 v12 状态备份、回退保留新改名和原 Run、故意结束测试更新器后显式修复。下载服务使用测试替身，测试不涉及 GitHub 公网链路、实体更新窗口或日用安装。测试日志中的 `v11 backup` 为旧文案，断言实际检查 `SchemaVersion == 12`。[原生用例](../../../internal/cli/portable_update_windows_test.go)。
- 原版原生用例通过五会话 15 次热切换，以及真实 PowerShell 下选择、回到输入与合成粘贴。另两项旧夹具直接打开 v2 连接却未绑定原 ViewTarget，按现有守卫报 `unbound`。用临时 Go 测试覆盖文件为原连接绑定并应用首帧后，二会话六次热切换及 PowerShell 提示、Unicode 粘贴、草稿重连分别通过。原 shell 复测在独立环境目录内完成。覆盖文件只影响测试程序，产品源码、运行库和初次失败记录均未被替换。两轮测试统计独立保留，各自无私有进程或 fixture 残留。[补充结果](2026-12-20-six-shell-reopen-evidence/extra.json)。

当前结果支持指定 Windows 10 桌面和普通 PowerShell 条件下的六会话重开，以及受控元数据和升级路径。用户此前的现场超时在本轮未复现，根因仍开放。真实 Agent、IME、长稳、高输出及公网升级仍需各自复验。
