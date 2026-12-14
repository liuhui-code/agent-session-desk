Windows x64 实验性预发布。请下载完整 `asd-windows-x64-0.1.0-alpha.7.zip`，解压到新目录后双击 `Start.cmd`；无需 WSL、Go 或单独安装 psmux。

本版包含：

- 默认 v2 终端及匹配运行库，程序状态观察、终端光标与历史浏览修复。
- 后台末帧缓存上限从 4 个增加到 10 个；512 KiB 总预算不变，切换仍只保留一个活动连接。
- 选中终端文字后右键 **Add to chat**，将 Markdown 引用加入原 Agent 输入，保留草稿、不额外发送 Enter；普通 shell 对多行粘贴可能自行执行。
- 修正退出工作台时的宿主输出关闭顺序，保留后台 Run。
- 更新下载加入有界重试、进度超时，并区分下载结果和安装检查结果。
- 保留既有会话管理、分组排序、快捷键、Windows 命令入口及默认 Anya 桌宠。

**升级方式：使用完整 ZIP 新目录。** Alpha 7 的终端运行库与旧 Alpha 不同，旧 U／仅替换 exe 无法跨运行库升级。保留旧安装和有效备份；不自动搬迁 data、活 Run 或 Agent 对话。metadata 仍为 v12、UI 偏好 v7。

附件含完整 ZIP、独立程序、更新合同、负载清单、修改版 psmux 源码和 SHA256SUMS。独立 exe 供相同合同的受管理安装使用，不是首次安装包。请核对 SHA256SUMS。

最终 CI、原生检查、资产和公开下载结果见[发布核验](https://github.com/liuhui-code/agent-session-desk/blob/main/docs/testing/results/2026-12-14-alpha7-release.md)。未签名；实体 Windows Terminal／IME、完整真实 Agent 矩阵、新版本长稳、整体资源及稳定版接受仍开放。已记录的原生组件／受控 shell／隔离 Codex 证据不等于所有用户环境通过。

已核验提交：07a81c0b7c30f1e791025f16692813d1fade4a1e。

[Linux／Windows Verify](https://github.com/liuhui-code/agent-session-desk/actions/runs/49192433197)、[Windows 原生候选与完整短资源](https://github.com/liuhui-code/agent-session-desk/actions/runs/49192556007)、[命令入口专项](https://github.com/liuhui-code/agent-session-desk/actions/runs/49192560277)均通过。每套短资源为七场景／22 阶段／280 快照，保留观察缺口；实际 v2 bundle 另测 UTF-8 中文、历史／resize／重连与选择粘贴。许可附 Go 标准库、固定 vendor 超集的 Rust notices 及来源索引；完整许可审计仍开放。
