# Alpha 12 发布记录

Windows x64 未签名预发行 [v0.1.0-alpha.12](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.12) 已公开。GitHub Release ID 为 490145447，发布时间为 `2026-12-20T15:29:38Z`。注释标签绑定产品提交 `b2772a398fd60d434123ce00fc9409c73f8dc829`，标签对象为 `77a92d6d14d49029b104252f06157dd3d0f1687a`。

产品包括重连只读末帧、工作区模式反馈和侧栏层级、终端 Markdown 路径定位、Windows Profiles 粘贴及 CodeAgent 编号提问提醒。[实机重连对照](2026-12-20-reconnect-desktop-ab.md) · [会话删除资源复验](2026-12-20-session-deletion-resources.md)。

## 发布门禁

普通 Go 测试、竞态测试、vet、依赖校验、Python 打包工具、源码行数与用例目录检查通过。本地在仅转换新 CodeAgent 夹具为 CRLF 时复现提问用例失败；固定该文件的 LF 后，在启用 `core.autocrlf=true` 的独立检出中确认字节及相关测试通过。首轮 Windows Verify 和便携门禁还发现 PowerShell 显式关闭增强时启动参数被改写；恢复原参数后，Windows 原生定向对照复现旧测试错误并通过修复后的三轮测试（6 个顶层、9 个子项）。首轮 Verify 另观察到一次既有输出并发测试的 SQLITE_BUSY；存储逻辑与锁预算沿用原合同。最终发布 CI 对包含两项修复的同一提交运行。

三个正式工作流以产品提交为准，均通过。命令入口 12 项顶层、27 项含子项通过。Verify 与便携包工作流分别记录 10 和 10 项原生 psmux 顶层用例，各 7 个短资源场景、22 个阶段及 7 次正常清理，分别保留 279 和 280 份快照。两套结果保留资源归属观察缺口。固定 v2 运行库、原生输入与选择、隔离 Alpha 3 元数据 v11→v12 迁移及旧格式备份均核验通过。[Verify](https://github.com/liuhui-code/agent-session-desk/actions/runs/50641835859) · [便携包](https://github.com/liuhui-code/agent-session-desk/actions/runs/50641872615) · [命令入口](https://github.com/liuhui-code/agent-session-desk/actions/runs/50641872578)。

DeepSeek `deepseek-v4-pro` 提供了变更摘要草稿，未产生代码补丁。Loom 分别核对发布门禁和暂存内容。Codex 完成测试、审核、提交流程、发布以及附件核对。

最终附件通过了 Windows Server 2025 原生 TUI、短资源及便携迁移门禁。Windows 10 测试机的 SSH 连接在传输候选前失败，本轮未启动最终发行包的实体桌面。桌面重连与删除对照对应较早候选指纹。真实 Agent、长稳和完整 IME 覆盖仍待验证。

## 公开附件

CI 候选、草稿和公开匿名回下载的六件资产均按字节数及 SHA-256 核验一致。便携包精确明细包含 588 个负载文件，独立 exe 与包内 `asd.exe` 字节一致，更新合同保持 Alpha 11 兼容字段。[发布收据](2026-12-20-alpha12-release-evidence/receipt.json)。

| 附件 | 字节 | SHA-256 |
| --- | ---: | --- |
| `asd-windows-amd64.exe` | 30,515,200 | `02011081ab36e171e78a6e770b3aa984807476e65a5eaeb253f9b6e7ce8145b5` |
| `asd-update.json` | 703 | `a174f4de72d87a2e3cd8db999d960ee4991b57af6fd39661773bc97d6c1f70c3` |
| `manifest.json` | 71,318 | `7a46c87e229c3f5d9783238a5a64d5668b17ea08307ad5332157d470664e544d` |
| `psmux-source.zip` | 1,836,551 | `ceaa015120589ada70b08177c13fad15e574589ba0588fa93c2b9b8feb8d631d` |
| `SHA256SUMS` | 439 | `48f10fce42f2231c10016e69e5d97e555914a45124701b4bb2a52734b41d5422` |
| `asd-windows-x64-0.1.0-alpha.12.zip` | 39,717,559 | `b94d6c9bcda893689c6a3675f210c03b581a6ae0e431cc473aad07a2be47e06e` |
