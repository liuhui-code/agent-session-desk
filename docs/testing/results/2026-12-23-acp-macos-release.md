# macOS Intel 托管 ACP 预发行验收

对应 [ADR-0143](../../adr/0143-managed-acp-terminal.md)。用户将第二条发布门槛从真实 Claude 模型改为真实 DeepSeek V4 Pro，保留真实 Codex。两条路线沿用相同的安全、输入顺序与原会话约束。Claude 模型路径的证据限于先前回环。[初始预检与回环证据](2026-12-23-acp-managed-macos.md)

## 同一受测归档

- 版本为 `v0.1.0-alpha.13+macos`，源码提交 `b56e40c0a5f609f255e0284c5ba73d0ccda5e487`。Go 1.27.4 从干净隔离源码以 `go build -trimpath -buildvcs=true ./cmd/asd` 构建。二进制版本输出为 `Agent Session Desk 0.1.0-alpha.13+macos b56e40c`。
- ZIP `asd-macos-intel-0.1.0-alpha.13.zip` 的 SHA-256 为 `b6e162b83cb5cf5884e96774aa01c0e0bec9f040e93753142ed65a7806b0a1f6`。解包后二进制的 SHA-256 为 `35cff76d45ae2bbf1d254d5db0c517415f85fffc3693623b4dd4f029d4281569`。归档携带构建清单、30 个实际嵌入 Go 模块的许可与既有复用许可。Agent 适配器、tmux 与凭据由本地提供。
- Intel macOS 使用 tmux 3.8 和 Node.js 26.3.0。两条路线均从该 ZIP 解出的同一个 `asd` 执行 `asd start --acp-profile` 和 `asd attach`。验证驱动只通过普通终端 PTY 发出按键，读出窗格与应用状态。窗格保持 138×34。没有专用注入、就绪桥或模型替代。两条真实模型路由均使用合成对话。
- 正式就绪来自当前 ACP 会话与匹配请求的完成结果。Codex 使用 codex-acp 2.16.1 和现有 ChatGPT 登录。在 DeepSeek 路线上，Claude Agent ACP 0.119.2 通过 Claude Agent SDK 0.3.355 连接 `https://api.deepseek.com/anthropic`，主会话和预测的请求模型均配置为 `deepseek-v4-pro`。托管 Claude 适配器严格核验已声明且生效的 `plan`，阻断工具及 MCP。回环拒绝与权限负向证据保留于初始记录。

## 现场结果

| 路线 | 原会话与窗格 | 两次灰字延迟 | F2 后 | 独立 Enter 后 |
| --- | --- | --- | --- | --- |
| 真实 Codex | `ACP 1f16ee39`，`%0`，PID 98271，Run 摘要 `d42340761e0e` | 11.729 秒、9.314 秒 | 保持 `Submitted 2 / Completed 2` | 原草稿进入同一会话的第 3 回合，1.945 秒完成 |
| 真实 DeepSeek V4 Pro | `ACP 61ca78c1`，`%0`，PID 98199，Run 摘要 `ea75a15357b1` | 9.495 秒、6.466 秒 | 保持 `Submitted 2 / Completed 2` | 原草稿进入同一会话的第 3 回合，3.385 秒完成 |

两条路线均以中文输入撤回第一条灰字。第二条建议与 F2 后草稿的摘要相同，灰字前景色 243 变为正常草稿前景色 250。F2 后等待 0.7 秒，提交计数未变。独立 Enter 后，转录里的用户消息包含此前 F2 填入的完整草稿，主会话标签、窗格身份及视口尺寸与前两回合一致。计数是 ASD 端的请求及完成观察。DeepSeek 通过正式调用端点验收，未采集账单。空闲进程树 RSS 样本随两份日志保留。

- [真实 Codex 现场回执](2026-12-23-acp-macos-release-evidence/codex-final.log)
- [真实 DeepSeek 现场回执](2026-12-23-acp-macos-release-evidence/deepseek-final.log)

发布源码的整仓 Go 竞态测试、`go vet ./...`、模块验签、文件行数和 339 条设计用例目录检查通过。Loom 独立复核确认两条日志、ZIP 内外清单、解包字节和嵌入模块许可覆盖。

## 发布范围

只发布 macOS Intel 预发行 ZIP 与校验附件。Windows 本轮跳过，无 Windows 安装包上传。Intel 现场验证不覆盖 Apple Silicon、Mac 实体 IME 和 Claude 账号模型。标签加上平台后缀，旧 Windows 版的更新筛选忽略该标签。既有工作区其他改动保留。README 提供两条可复制的接入方式。

## GitHub 核验

GitHub Release `493993255` 于 2026-12-23 04:09:01 UTC 公开。先从草稿下载三件附件逐字节核对，再公开预发行。匿名重新下载以下公开附件，文件内容与受测原件一致。标签对象 `714fadc81fa3a17369f7402ee01f3b280b87731d` 解引用到受测源码 `b56e40c0a5f609f255e0284c5ba73d0ccda5e487`。README 和发布核验以文档提交追加到 main。[GitHub 版本页](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.13%2Bmacos)

| 附件 | GitHub 资产 ID | 字节数 | SHA-256 |
| --- | ---: | ---: | --- |
| `asd-macos-intel-0.1.0-alpha.13.zip` | 925675027 | 13474759 | `b6e162b83cb5cf5884e96774aa01c0e0bec9f040e93753142ed65a7806b0a1f6` |
| `manifest.macos-intel.json` | 925675030 | 395 | `3dc52f0b3bdf0ea5913b46b4516d53fdb6f86825870cf652ddab105cd113b90b` |
| `SHA256SUMS.macos-intel` | 925675025 | 193 | `f0665e297d6bb748ac9d674d4c7173e18c097a78385c5cf8bcdb3d72b687f1cc` |

两条路线的受测窗格进程经 `asd stop` 清理，原 PID 98199、98271 均已退出。
