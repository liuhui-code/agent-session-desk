# ADR-0143 · macOS 托管 ACP 终端会话

- 状态：已实现，macOS Intel 预发行验收见实测记录
- 日期：2026-12-23
- 关联：[ADR-0014](0014-upstream-ui-tabs-and-general-terminals.md)

## 背景

原版 Codex 与 Claude 终端编辑器没有可供 ASD 原子校验并写入其草稿的兼容接口。macOS 的现有产品入口以 tmux 启动和附着 Run。为了让自动建议和一键填写有明确的写入所有者，新增可选的 ACP 会话类型。普通 CLI 继续通过原生终端启动。

## 决定

- `asd start --acp-profile FILE` 通过已有 Manager 和 tmux 在原 Run 的窗格内启动 ASD 自有终端编辑器。`asd attach SESSION_ID` 和管理工作台继续使用原附着入口。这个窗格只持有一个输入和一个主 ACP Session。分离保留窗格进程和草稿。
- `schema_version = 1` 的 TOML 用 `[agent]` 指定 `kind`、绝对 `adapter` 与绝对 `home`。`[prediction]` 可使用不同 ACP 适配器，须经 `share_turn_text = true`，且配置目录与主会话目录物理分离。模型账户由适配器配置，启动命令中不传密钥。子进程环境只保留通用运行变量与当前供应方的模型配置。
- 主会话持续使用同一 ACP v1 stdio Session。以匹配请求的 `end_turn` 和当前可编辑状态作为正式就绪，忽略其他会话通知。Claude Agent ACP 0.119.2 必须声明会话选项能力，提供并实际处于 `plan`，并配置空工具集、禁用工具、严格空 MCP 和禁止绕过。Codex 要求 `read-only`。产品候选只支持文本会话。遇到客户端操作、工具调用或权限模式变化时收回就绪并关闭会话。原版 CLI 仍用于需要完整工具交互的会话。
- 预测来自独立只读 ACP 子进程，在临时工作目录进行。一个窗格至多一个有期限的预测调用。只交给预测器有大小上限的已完成用户和助手正文。输入、画面尺寸变化或终端报告失焦时撤回；预测进程退出时主会话继续运行。预测关闭时不发起预测进程。窗口未产生终端失焦事件时，已有候选仍受当前窗格、草稿修订和有效期约束。
- F2 在所属窗格的编辑事件循环中复核 ACP Session、已完成回合、上下文与输入修订、显示范围和有效期，随后只设置草稿。F3 显式复制。独立 Enter 发送当前草稿。候选文本不经过通用终端 Paste 或主 Agent 的模型通道。

## 验收

使用同一个 macOS 发布归档通过正常产品启动和附着，分别验证 DeepSeek V4 Pro 与 Codex 的真实模型。对 Claude 模型的适配验证保留回环范围。证据需列出真实模型认证、原 Session／Run 和窗格、灰字与用户输入撤回、F2 填入后的提交次数以及独立 Enter 后的主回合。远端提交、标签、附件与公开验证在验收后执行。Windows 本轮跳过。见[预检与实际结果](../testing/results/2026-12-23-acp-macos-release.md)。
