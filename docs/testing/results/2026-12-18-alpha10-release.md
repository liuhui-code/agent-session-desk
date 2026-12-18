# Alpha 10 发布记录

2026-12-18，准备 `v0.1.0-alpha.10` Windows x64 预发布。GitHub 远端 `main` 以 `33f52aaa2a931c6e729d8cef3008724bcdfde134` 为起点，最新已公开版本为 Alpha 9，Alpha 10 标签和 Release 均未占用。

## 交付和验证范围

- 纳入 Profiles 表单、离线 Profiles 命令、DevEco 合成待办识别和已配置 HTTP 的有界 GET 校准、PowerShell 读行器回退与 5.1 补全适配、石墨灰工作区与底栏移除、桌宠非激活置顶。纳入原焦点验证引用的样板和合成 Go 帧。未引用的探索图和工作区原型不纳入发布。
- [早期 Windows 10 demo](2026-12-18-workspace-focus.md)仅通过七项使用合成终端连接的 UI 测试。安装清单切换时六个原后台 PID／创建时间保持，但当时没有重开工作台。六会话恢复超时继续待验。
- [5.1 与工作区本地回归](2026-12-18-ps51-quiet-workspace.md)中的实际 PTY 是 macOS PowerShell 7，Windows 构建是交叉构建。正式 CI 不启用 5.1 补全专项，也不替代用户 Windows Terminal、桌宠实体交互、键鼠、IME 或真实 Agent 联调。
- 固定便携输入沿用公开提交 `9eacb1a95d208ec0f7d984c4c74dc542686947b5` 和 SHA-256 `2f64f3e5d921fc68fa995ddcdc9091338ba3ea2015adc782df9e6462c109afee`。成功发布需要同源 Verify、Windows portable 和命令入口专项，并核对候选、草稿和公开回下载的六件附件。

## 首轮同源门禁失败与修正

初始候选 `1736ff9fd843d858fb79636e15911f6dd9068294` 正常快进推送。[Verify](https://github.com/liuhui-code/agent-session-desk/actions/runs/50211026990) 的 Linux job 通过，Windows 单元失败。[命令入口专项](https://github.com/liuhui-code/agent-session-desk/actions/runs/50211053668) 通过 12 项顶层、27 项含子项，无失败或跳过，互斥资源 probe job 未运行。[Windows portable](https://github.com/liuhui-code/agent-session-desk/actions/runs/50211048746) 的固定 v2 原生前置检查通过，同源 Windows 单元门禁仍因 DevEco 合同失败，未生成发布候选。两份原始失败归档分别为 `17189060937` 和 `17188143301`，完整摘要已核对。

六份 DevEco 合成表单本应以 LF 表示帧行，Git Windows checkout 将其转换成 CRLF。前台、后台或宠物测试构造逻辑帧时保留了 CR，严格的可见终端读取合同拒绝它。使用 `core.autocrlf=true` 的真实 Git 导出复现六种前台断言失败。在 `.gitattributes` 固定这些合成夹具为 LF 后，重新导出的六种前台／被动合同行为通过。保留产品解析器、断言和发布门禁，用新的准确提交重跑三项流程。
