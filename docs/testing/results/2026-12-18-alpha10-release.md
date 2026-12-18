# Alpha 10 发布记录

**已公开 [v0.1.0-alpha.10](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.10)**，Release ID `487332665`，公开时间 2026-12-18 03:05:06 UTC，为未签名 Windows x64 预发布。产品提交固定 `b6c538d8be543a0e58e46013d5ffd6536dec0c49`。

2026-12-18，准备 `v0.1.0-alpha.10` Windows x64 预发布。GitHub 远端 `main` 以 `33f52aaa2a931c6e729d8cef3008724bcdfde134` 为起点，最新已公开版本为 Alpha 9，Alpha 10 标签和 Release 均未占用。

## 交付和验证范围

- 纳入 Profiles 表单、离线 Profiles 命令、DevEco 合成待办识别和已配置 HTTP 的有界 GET 校准、PowerShell 读行器回退与 5.1 补全适配、石墨灰工作区与底栏移除、桌宠非激活置顶。纳入原焦点验证引用的样板和合成 Go 帧。未引用的探索图和工作区原型不纳入发布。
- [早期 Windows 10 demo](2026-12-18-workspace-focus.md)仅通过七项使用合成终端连接的 UI 测试。安装清单切换时六个原后台 PID／创建时间保持，但当时没有重开工作台。六会话恢复超时继续待验。
- [5.1 与工作区本地回归](2026-12-18-ps51-quiet-workspace.md)中的实际 PTY 是 macOS PowerShell 7，Windows 构建是交叉构建。正式 CI 不启用 5.1 补全专项，也不替代用户 Windows Terminal、桌宠实体交互、键鼠、IME 或真实 Agent 联调。
- 固定便携输入沿用公开提交 `9eacb1a95d208ec0f7d984c4c74dc542686947b5` 和 SHA-256 `2f64f3e5d921fc68fa995ddcdc9091338ba3ea2015adc782df9e6462c109afee`。成功发布需要同源 Verify、Windows portable 和命令入口专项，并核对候选、草稿和公开回下载的六件附件。

## 首轮同源门禁失败与修正

初始候选 `1736ff9fd843d858fb79636e15911f6dd9068294` 正常快进推送。[Verify](https://github.com/liuhui-code/agent-session-desk/actions/runs/50211026990) 的 Linux job 通过，Windows 单元失败。[命令入口专项](https://github.com/liuhui-code/agent-session-desk/actions/runs/50211053668) 通过 12 项顶层、27 项含子项，无失败或跳过，互斥资源 probe job 未运行。[Windows portable](https://github.com/liuhui-code/agent-session-desk/actions/runs/50211048746) 的固定 v2 原生前置检查通过，同源 Windows 单元门禁仍因 DevEco 合同失败，未生成发布候选。两份原始失败归档分别为 `17189060937` 和 `17188143301`，完整摘要已核对。

六份 DevEco 合成表单本应以 LF 表示帧行，Git Windows checkout 将其转换成 CRLF。前台、后台或宠物测试构造逻辑帧时保留了 CR，严格的可见终端读取合同拒绝它。使用 `core.autocrlf=true` 的真实 Git 导出复现六种前台断言失败。在 `.gitattributes` 固定这些合成夹具为 LF 后，重新导出的六种前台／被动合同行为通过。保留产品解析器、断言和发布门禁，用新的准确提交重跑三项流程。

## 修正后同源候选

候选 `b6c538d8be543a0e58e46013d5ffd6536dec0c49` 正常快进推送并回读确认。[Verify](https://github.com/liuhui-code/agent-session-desk/actions/runs/50211861193)、[Windows portable](https://github.com/liuhui-code/agent-session-desk/actions/runs/50211881956) 和[命令入口专项](https://github.com/liuhui-code/agent-session-desk/actions/runs/50211890754) 的 head 一致且均通过。命令入口 12 顶层／27 含子项通过，互斥 probe job 没有运行。

两套 Windows Server 2025 检查的系统版本均为 10.0.26100，镜像 20261213.340.1。各完成 19 条检查命令、10 项原生 psmux 顶层测试、7 个短资源场景、22 个阶段、280 份快照和 7 次正常清理。两套资源观测的 `population_complete` 均为 false，保留缺口。便携流程另通过 5 项固定 v2 bundle、1 项选区测试及隔离 Alpha 3 v11→v12 迁移检查，保留原 v11 备份和旧配置字节。

便携候选 artifact `17189727216` 完整回下载为 58,463,295 字节，SHA-256 `e66c6dc123fcdb7ce598e930848fe948cea44e40e7b0ecd6f2dd94461b1ed7b8`。六附件、五条 `SHA256SUMS`、ZIP 内 588 项负载、更新合同、固定运行库与程序／launcher 的干净同源构建信息均核对。两套资源验证中的程序、ZIP 内 `asd.exe` 和独立 Windows exe 的 SHA-256 一致，均为 `9e29e05568010403922261fa2ea277fefc43930ab59b574403a39e185cd9ff5b`。固定输入 ZIP 和两套验证归档（`17190475801`、`17189207862`）另行核对远端摘要。

## 标签与公开附件

正常推送新注释标签。Git 远端 peeled ref 与匿名 GitHub Git API 均确认标签对象 `52cd7e5b1630064cb63851056c4074cb208ac905` 指向受测提交。唯一草稿 `487332665` 的正文与六附件元数据匹配，认证回下载再复核整包后公开同一个 Release。公开后匿名实际下载全部六件，重新复核 588 项包内负载、更新合同和固定运行库。候选、草稿和匿名回下载的文件名、大小与 SHA-256 完全一致。

| 附件 | 字节 | SHA-256 |
| --- | ---: | --- |
| `asd-windows-x64-0.1.0-alpha.10.zip` | 39,648,580 | `19d7d042a3e6b8b3d31c3e7e23007d8e383aba305d7f17abc15e58dd0e194c97` |
| `asd-windows-amd64.exe` | 30,362,112 | `9e29e05568010403922261fa2ea277fefc43930ab59b574403a39e185cd9ff5b` |
| `asd-update.json` | 703 | `7ca0070f9a81bdddf95caa4695960371a1182f3a4711c65a56eee88572b595f8` |
| `manifest.json` | 71,318 | `2ce27ed455b55ed0737c0ff01bb9b3703843274580c0c2603967fda300f69bd0` |
| `psmux-source.zip` | 1,836,551 | `ceaa015120589ada70b08177c13fad15e574589ba0588fa93c2b9b8feb8d631d` |
| `SHA256SUMS` | 439 | `68d2403bfe7bce248e11bac2895258ffa560597a415f917e257ef5c655cf2f58` |

Loom 的 mapper 核对门禁和 Windows 失败根因，critic 独立复核出站文件及实测边界。DeepSeek `deepseek-v4-pro` 审读公开文档并提供发布说明草稿，未提交补丁或执行命令。Codex 完成修正、最终说明、Git 操作、门禁处理及候选、草稿与公开附件验证。原型与未引用草图留在本地。发布说明保留六会话恢复超时待复查，未修改用户 Windows demo 或数据。
