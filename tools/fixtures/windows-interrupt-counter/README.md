# Windows Ctrl+C 观察夹具

仅用于隔离测试，不发送信号。使用仓库 Go 工具链交叉构建此目录，将 exe 与 Windows UI 测试程序放进测试根目录；设置 `ASD_CTRL_C_BUNDLE` 为固定 runtime，`ASD_CTRL_C_FIXTURE` 为该 exe，再运行 `TestWindowsNativeCtrlCIsOneInterruptAndKeepsView`。

参数为独占新建 JSONL 文件及模式 `notify` / `raw` / `exit-two` / `default`。Go 注册 os.Interrupt 后显式 `SetConsoleCtrlHandler(NULL,FALSE)` 解除父进程可继承的忽略标志，以便真实计数；raw 清除输入模式低三位并读取原始字节。最多90秒/100轮事件循环，输入 channel 64项，文件由测试临时目录清理。exit-two 只在收到两次真实事件后自然返回；default 不安装 Notify，用于观察系统默认退出。stdout 仅提供合成标记，独立文件为计数依据。

不得把该探针当普通 PowerShell、真实 Agent 或实体桌面证据；最初未解除 ignore 的零计数失败保留在[实际报告](../../../docs/testing/results/2026-12-13-ctrl-c.md)。
