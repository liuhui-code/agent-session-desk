# Alpha 11 发布记录

**已公开 [v0.1.0-alpha.11](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.11)**，GitHub Release ID 488651242，公开时间 2026-12-19T00:53:52Z。产品固定提交 `6cb205d7101fc41fd92168666cd1b36e9b795cb2`，注释标签对象 `c544bb97f1cb44b48eb9de9e9a5b4b9da82d5913`。

Windows x64 v0.1.0-alpha.11 未签名预发布。使用与 Alpha 10 相同的固定 v2 运行库输入、metadata v12、UI 偏好 v7 及更新合同。

## 交付与实机范围

- [工作区标题与分栏](2026-12-19-workspace-hierarchy.md)收紧标题区并加强分隔，临时消息与待办共用底部保留行。先前两个 Windows 10 build 19045 demo 分别运行了 10 项和 12 项原生 Go UI 回归并验证启动入口。最终紧凑标题版和本次候选尚未在用户 Windows 桌面尝试。
- [会话发现回归](2026-12-18-session-discovery-timeout.md)在隔离故障注入中复现旧版串行查询超时，候选的有界并发在原期限内返回六条会话。另在 Windows 10 build 19045 用隔离的六会话夹具验证 Alpha 10 和早期候选均可通过 Start.cmd 重新打开，会话和进程身份保持。两版均未复现用户现场超时，原故障原因仍待核实。
- [转发画面待办回归](2026-12-18-forwarded-attention-events.md)按经核验的可见终端帧识别已知结构化事件，并撤除定时 HTTP 待办 GET 和 SSE 失败后的轮询补查。可选 SSE 在成功订阅与已绑定事件后仍校准。真实 Agent 的事件覆盖仍待验证。
- 用户桌面、实体键鼠、IME 和 PowerShell 5.1 专项的现场验证另记。

## 发布门禁准备

旧资源测试以没有分隔符的标题行和细竖线判断空工作区，不能识别新的单行标题与粗分隔线。实际 120×32 Go 渲染帧在旧观察器返回失败，更新夹具和匹配规则后通过。紧凑只读标记也纳入拒绝用例。原生流程仍校验窗口身份和受控输入回执。PowerShell 7.5.4 本地路由回归通过。

mapper 核对同源门禁并复现旧观察器问题，builder 修正识别并核验真实渲染夹具，critic 审读提交范围和 Windows 证据。DeepSeek 工作包在模型调用前失败，Codex 更新便携说明、复核变更并完成发布。

## 正式门禁与公开回下载

三项门禁的源码提交一致，全部通过。命令入口 12 项顶层／27 项含子项通过。Verify 与 Windows portable 各完成 19 条检查和 10 项原生 psmux 顶层用例。两套短资源测量各为 7 场景、22 阶段、280 份快照、7 次正常清理，两套记录均保留观察缺口。固定 v2 运行库、隔离 Alpha 3 元数据 v11→v12 迁移和原 v11 备份均核验通过。[Verify](https://github.com/liuhui-code/agent-session-desk/actions/runs/50418841568) · [Windows portable](https://github.com/liuhui-code/agent-session-desk/actions/runs/50418869635) · [命令入口专项](https://github.com/liuhui-code/agent-session-desk/actions/runs/50418873822)。

六件候选、草稿与公开匿名回下载的文件名、字节数和 SHA-256 一致。ZIP 核验覆盖 588 项清单负载。两个 Windows 资源工作流的产品散列与独立 exe 和便携包中的程序一致，更新合同与 Alpha 10 一致。[精确核验收据](2026-12-19-alpha11-release-evidence/receipt.json)。

| 附件 | 字节数 | SHA-256 |
| --- | ---: | --- |
| `asd-windows-amd64.exe` | 30,445,568 | `5760b920d6b2bd4588292043aaedb7f730d8096bbf0209a2ed0c928207a460f1` |
| `asd-update.json` | 703 | `f9df56af73498ec0f430a05e6a08136c56621592af4388e5fc86a5c098136df5` |
| `manifest.json` | 71,318 | `70a268b21411be730596789de07f8f005987c8c2269de6d06b18770b3da70d9f` |
| `psmux-source.zip` | 1,836,551 | `ceaa015120589ada70b08177c13fad15e574589ba0588fa93c2b9b8feb8d631d` |
| `asd-windows-x64-0.1.0-alpha.11.zip` | 39,688,957 | `cd48e31f08f736a30ee428a6e3f108bca9c46d18b22b10b4ed1ac0fc3d423cf3` |
| `SHA256SUMS` | 439 | `cd976e4a5832cafae2a999c4a9e77fc2c354ebb1dcc672a6ff00f6162088e59f` |
