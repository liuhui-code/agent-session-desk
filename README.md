# Agent Session Desk

## macOS Intel 托管 ACP 预览

下载 [macOS Intel ZIP](https://github.com/liuhui-code/agent-session-desk/releases/download/v0.1.0-alpha.13%2Bmacos/asd-macos-intel-0.1.0-alpha.13.zip)，解压后进入包含 `asd` 的目录。包内附构建清单与许可。需要本机的 tmux 3.8 和 Node.js 22 或更新版本，验收使用 Node.js 26.3.0。Windows 继续使用独立发布包。[版本页及校验文件](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.13%2Bmacos)

下面的示例把两个适配器和各自的会话目录放到独立目录。先把 `ASD_TMUX` 换成 tmux 3.8 的绝对路径。

```sh
ASD="$PWD/asd"
ASD_TMUX="/absolute/path/to/tmux-3.8"
ASD_ROOT="$HOME/.asd-acp-demo"
mkdir -p "$ASD_ROOT/codex-main" "$ASD_ROOT/codex-predict" \
  "$ASD_ROOT/deepseek-main" "$ASD_ROOT/deepseek-predict"
npm install --prefix "$ASD_ROOT/adapters" --save-exact \
  @agentclientprotocol/codex-acp@2.16.1 @openai/codex@0.178.0 \
  @agentclientprotocol/claude-agent-acp@0.119.2

asd_acp() {
  namespace="$1"
  shift
  "$ASD" --backend "$ASD_TMUX" --namespace "$namespace" \
    --runtime-dir "$ASD_ROOT/${namespace}-runtime" \
    --state-dir "$ASD_ROOT/${namespace}-state" "$@"
}
```

### Codex

在两个独立目录内用 Codex 配置模型登录。下面的两次登录可以使用同一个获授权的账号。

```sh
CODEX_HOME="$ASD_ROOT/codex-main" "$ASD_ROOT/adapters/node_modules/.bin/codex" login
CODEX_HOME="$ASD_ROOT/codex-predict" "$ASD_ROOT/adapters/node_modules/.bin/codex" login

cat > "$ASD_ROOT/codex.toml" <<TOML
schema_version = 1

[agent]
kind = "codex"
adapter = "$ASD_ROOT/adapters/node_modules/@agentclientprotocol/codex-acp/dist/index.js"
home = "$ASD_ROOT/codex-main"

[prediction]
kind = "codex"
adapter = "$ASD_ROOT/adapters/node_modules/@agentclientprotocol/codex-acp/dist/index.js"
home = "$ASD_ROOT/codex-predict"
share_turn_text = true
TOML

asd_acp asd-acp-codex start --name 'Codex ACP' --cwd "$PWD" --acp-profile "$ASD_ROOT/codex.toml"
asd_acp asd-acp-codex list --json
# 将下面的 SESSION_ID 换成 list 输出里的会话 ID。
asd_acp asd-acp-codex attach SESSION_ID
```

### DeepSeek V4 Pro

这里选择真实 Claude Agent ACP 0.119.2 作为协议适配器，主会话与预测均连接 DeepSeek 的 Anthropic Messages 端点。此路径通过 DeepSeek API 认证。请先在当前 shell 安全加载 `DEEPSEEK_API_KEY`，使用独立的命名空间首次启动 tmux 服务。[DeepSeek 官方接入说明](https://api-docs.deepseek.com/zh-cn/quick_start/agent_integrations/claude_code/)

```sh
cat > "$ASD_ROOT/deepseek.toml" <<TOML
schema_version = 1

[agent]
kind = "claude"
adapter = "$ASD_ROOT/adapters/node_modules/@agentclientprotocol/claude-agent-acp/dist/index.js"
home = "$ASD_ROOT/deepseek-main"

[prediction]
kind = "claude"
adapter = "$ASD_ROOT/adapters/node_modules/@agentclientprotocol/claude-agent-acp/dist/index.js"
home = "$ASD_ROOT/deepseek-predict"
share_turn_text = true
TOML

(
  unset ANTHROPIC_API_KEY
  export ANTHROPIC_BASE_URL='https://api.deepseek.com/anthropic'
  export ANTHROPIC_MODEL='deepseek-v4-pro'
  export ANTHROPIC_AUTH_TOKEN="${DEEPSEEK_API_KEY:?load your DeepSeek API key first}"
  asd_acp asd-acp-deepseek start --name 'DeepSeek V4 Pro' --cwd "$PWD" --acp-profile "$ASD_ROOT/deepseek.toml"
)
asd_acp asd-acp-deepseek list --json
asd_acp asd-acp-deepseek attach SESSION_ID
```

在任一路线发送「只回复 ASD-ACP-ONE。不要使用工具。」。回合完成后，空草稿会自动显示灰字，输入中文应立即撤回。下一回合结束后按 **F2**，确认原草稿有文字且底部提交计数保持原值。单独按 **Enter** 后，原会话提交计数才加一。**F3** 可复制可见建议。用相同命名空间执行 `stop SESSION_ID` 可结束该 Run。更换 DeepSeek 凭据后用新命名空间启动，或先结束原命名空间的会话再启动。

删除 `[prediction]` 或设 `share_turn_text = false` 关闭预测。启用时，近期已完成的对话文本会发送给独立 ACP 预测进程。Codex 要确认 `read-only`，DeepSeek 所用的 Claude Agent ACP 要声明并处于 `plan` 且禁用工具和 MCP。凭据通过模型配置或当前 shell 提供，避免放入 TOML 或启动参数。已验证真实 Codex 与真实 DeepSeek。Claude Agent ACP 连接 Claude 模型一项只完成本机回环验证。Windows 和图形终端 IME 本轮跳过。[实测证据](docs/testing/results/2026-12-23-acp-macos-release.md)

Windows x64 [**v0.1.0-alpha.12 已公开**](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.12)。本版改进已访问会话重连、终端 Markdown 路径、Profiles 编辑及工作区模式反馈。[发布核验](docs/testing/results/2026-12-20-alpha12-release.md)。

[Windows 实机重连对照](docs/testing/results/2026-12-20-reconnect-desktop-ab.md) · [会话删除资源复验](docs/testing/results/2026-12-20-session-deletion-resources.md)。

Windows x64 [**v0.1.0-alpha.10**](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.10) 包含石墨灰工作区、PowerShell 5.1 原生补全适配、离线 Profiles 命令和桌宠非激活置顶。[发布核验](docs/testing/results/2026-12-18-alpha10-release.md)。

历史 Windows x64 [**v0.1.0-alpha.9**](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.9)：确认 Enter 隔离、PowerShell 读行器恢复、阿尼亚 RUN 写作业动画与误加侧栏 + 撤除。**原生 Windows Terminal 标签栏 + 改绑仍未交付；本版用户 Windows 实机未验证。** P 保持原行为，HTTP 监听仍需配置、真实 CLI 尚未联调。[发布与附件核验](docs/testing/results/2026-12-16-alpha9-release.md)。

历史 Windows x64 [**v0.1.0-alpha.8**](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.8)：管理 d 持久删除、可配置只读 HTTP question 监听、十个后台 v2 连接、PowerShell 补全、P 预置与侧栏 +。监听默认关闭、需配置，真实 CLI HTTP 联调尚未验证。[发布核验](docs/testing/results/2026-12-15-alpha8-release.md)。

2026-12-15 Alpha 8：新增[可配置的只读 HTTP question 监听](docs/ATTENTION_HTTP.md)，复用待办与宠物提醒；本地及 CI 模拟通过，真实 CLI／Windows 实体交互待联调。

2026-12-15 Alpha 8：新建普通 PowerShell 支持历史行内建议、右箭头接受、Tab 原生补全和 Ctrl+R 历史搜索；Agent CLI 保持原生输入。[用法](docs/SHELL_COMPLETION.md) · [验证边界](docs/testing/results/2026-12-15-shell-history-completion.md)。Windows 实体操作另验。

2026-12-14 实现、Alpha 8 发布：默认 v2 保留最近十个后台终端连接，切回直接复用；末帧缓存取消 512 KiB 总限制，后台降低取屏频率。[决定](docs/adr/0112-retained-terminal-views.md) · [本地验证](docs/testing/results/2026-12-14-retained-terminal-views.md)。Windows 实体切换和完整新资源预算另验。

2026-12-13 源码默认已按 [ADR-0098](docs/adr/0098-default-v2-terminal-runtime.md) 切为 v2 终端与配套固定 runtime；历史公开 Alpha 安装不自动替换。Windows 新整包与实际点击结果见[本轮记录](docs/testing/results/2026-12-13-default-v2-windows-click.md)，完整验收仍单列。

历史 Windows x64 [**v0.1.0-alpha.7**](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.7)：默认 v2 终端、最多十份后台末帧、选区右键 Add to chat、退出输出顺序与更新下载改进。**运行库已变化，请下载完整 ZIP 解压到新目录；旧 Alpha 不能通过 U／仅替换 exe 跨运行库升级。** [发布核验](docs/testing/results/2026-12-14-alpha7-release.md) · [发行说明](docs/testing/results/2026-12-14-alpha7-release-evidence/release-notes.md)。实验预发行，完整接受仍开放。

历史 Windows x64 [**v0.1.0-alpha.6 已公开**](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.6)：修复 Command 直接填写 `codex` 的 Windows 批处理入口，补真实 Codex 选择表单／隐藏光标与有界后台提醒。完整 ZIP 默认 Anya，metadata 继续 v12；Alpha 5 受管理便携安装可按 U 选择新 tag 审阅更新，Alpha 3 不能仅程序跨格式更新。[发布核验](docs/testing/results/2026-12-03-alpha6-release.md) · [发行说明](docs/testing/results/2026-12-03-alpha6-release-evidence/release-notes.md)。Windows CI、隔离真实 Codex 帧与用户实体 Windows 待验分开记录。

历史 Windows x64 [**v0.1.0-alpha.5**](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.5)：Ctrl+V／Enter、行内 Markdown、主动表单提醒、两字段新建与 U 原地更新。[发布核验](docs/testing/results/2026-12-03-alpha5-release.md) · [发行说明](docs/testing/results/2026-12-03-alpha5-release-evidence/release-notes.md)。

Alpha 5 修复逻辑 Enter 的 associated text／键盘区映射，补 Windows 原始 Ctrl+V 的有界文本剪贴板粘贴，支持中文正文中的行内 Markdown 路径；已有[本地回归与交叉构建](docs/testing/results/2026-12-02-input-inline-regressions.md)及本轮 CI 原生组件检查；真实 Agent／Windows 实体反馈仍待验。


Alpha 5 新增**无需 Agent 主动上报的表单提醒**：对当前已连接会话中光标附近稳定的 `Allow …? [y/N]` 等确认格式做有界推断，桌宠显示 WAIT?，待办标注“inferred; verify”。只导航、不代答、不保存正文；后台未打开 pane 与任意 Agent form 尚不保证识别。[支持边界／ADR](docs/adr/0086-bounded-inferred-terminal-forms.md) · [本地验证](docs/testing/results/2026-12-02-terminal-form-inference.md)。

Alpha 6 已包含：用真实 Codex 0.173.0 的工具授权／Plan 选择题复现 Alpha 5 漏报后，补齐编号选择器、隐藏光标和回答后清除；psmux 另以有界可见页读取观察其他会话，保持 WAIT? 与显式事项优先，不把无输出判成阻塞。真实 CLI 使用隔离配置与本地假模型验证，Windows CI 另有受控 live-grid 检查，Windows Terminal／用户安装及其他格式仍待验。[ADR-0093](docs/adr/0093-observed-codex-selectors-and-background-forms.md) · [证据与覆盖](docs/testing/results/2026-12-03-codex-form-reminders.md)。


历史 Windows x64 [**v0.1.0-alpha.4**](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.4)。完整 ZIP 解压到新目录，Start.cmd 默认 Anya。会话删除、键盘转发、Markdown 点击、终端流诊断和 TUI 响应改进已包含；metadata v12 与旧 Alpha 3 v11 的仅程序更新不兼容。[发布核验](docs/testing/results/2026-12-02-alpha4-public-release.md) · [门禁修复与逐轮证据](docs/testing/results/2026-12-02-alpha4-gate-repair.md)。

Alpha 4 包含[应用内会话删除](docs/SESSION_DELETION.md)：管理／历史列表 **Delete**，先预览对象与影响，默认取消；后台终端存在时明确“停止并删除”。保留项目文件、Agent 历史和本应用只读记录，重开不复活；metadata 升至 v12，不能和 Alpha 3 的 v11 仅程序互换。[实际验证与限制](docs/testing/results/2026-12-01-session-deletion.md)，Windows 实体操作仍待验。

Alpha 4 已包含终端 Shift+Tab 的 BackTab 转发，Alpha 5 继续保留。用户已确认 Ctrl+C 可用，本轮粘贴修复针对 Ctrl+V；真实 Agent 的完整按键矩阵仍待验。[验证与排查记录](docs/testing/results/2026-12-01-backtab-fix-and-ctrl-c.md)。

Alpha 5 接入有界逻辑键事件与统一后端操作选择，补齐 Ctrl+标点、Ctrl+Space，修正 Ctrl+Shift 字母／Alt+Shift 被误读为 S；保留绑定、焦点与普通 Ctrl+C 路径。Windows Agent 实体验证仍待完成，见[兼容矩阵](docs/TERMINAL_KEYBOARD.md)。

Alpha 4 已包含终端流的错误分类和完整帧检查，Alpha 5 保留；退出 Agent 后的现场断流原因仍待 Windows 对照。[排查与本地验证](docs/testing/results/2026-12-01-terminal-stream-after-agent.md)。

历史 [Alpha 3](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.3) 保留。当前 Alpha 5 同样包含独立英文 Terminal、空工作区和固定启动入口；CLI／UI 共用包内数据目录。[使用说明](docs/WINDOWS_PORTABLE.md) · [配置与 Agent 接入](docs/CONFIGURATION.md) · [实际发布验证](docs/testing/results/2026-12-03-alpha5-release.md)。

保留此前 Alpha 2／3 的 F7 指令片段、Alt+1～9 编号切换、有界屏幕／历史范围读取及底栏提示精简。历史 Windows 10 定向原生与实际 Terminal 流程分别留证，不追认为 Alpha 5 实体桌面验收；本轮 CI 与六附件核验见上方报告。未签名，STAB-009／010 和旧 CI 资源驱动 STAB-011 继续开放；本机 Windows 公网更新下载超时记为 STAB-012，体验使用完整 ZIP；不代表稳定版、真实 Agent 或完整资源接受。

Alpha 2 新增 **F7 指令片段库**：搜索全局／当前目录的项目片段，预览后粘贴到原终端，不追加 Enter。配置只读、按需加载；本机 Windows 测试入口已更新，128 项库／20 次取消的[实机与内存补验](docs/testing/results/2026-11-28-snippets-windows-validation.md)已记录。多行在 shell 中仍可能执行，详见[使用与 Agent 配置说明](docs/SNIPPETS.md)。

Alpha 2 支持[有界屏幕／回滚范围读取](docs/AGENT_API.md#22-读取来源read)：`read --start-line -200 --end-line 20 SESSION_ID`。保留默认快照，单次最多 2000 行／64 KiB，不消费输出，不改变原终端输入；[实际验证与边界](docs/testing/results/2026-11-28-bounded-range-read.md)单独记录。

其他 Agent 接手先看[配置与接入说明](docs/CONFIGURATION.md)和[功能与适配索引](docs/AGENT_ADAPTATION.md)，含配置位置、作用域、优先级、可复制示例与验证边界。

Alpha 5 新增管理 `U` 的[原地更新面板](docs/UPDATES.md#工作台内更新alpha-5)：按需检查、校验下载、默认取消的重启确认，正常退出后切换入口并打开新 Terminal 窗口；保留后台 Run 和前版，无常驻更新进程。相同状态格式／终端库限制保留，Windows 实机待验。

Alpha 2 加入[可回退的便携更新](docs/UPDATES.md)：显式选择 tag、按需下载与双重 SHA256 校验，关闭工作台后备份并切换程序；回退保留当前数据。仅受管理 alpha.json 安装及相同状态格式／终端库，旧公开包缺更新合同会拒绝；没有后台自动更新。

Alpha 2 新增管理模式 **D 诊断**与 **R 恢复中心**：查看连接／失败并主动导出脱敏报告，或明确选择接回原终端、按原配置新建、按 Agent 声明恢复。恢复默认取消，需确认旧 Run 已结束；启动成功不等于对话已恢复。[诊断说明](docs/DIAGNOSTICS.md) · [恢复操作](docs/AGENT_RECOVERY.md#工作台恢复入口)。

自定义 Agent 可按[简易恢复协议 v1](docs/AGENT_RECOVERY.md)和[填写说明](docs/AGENT_RECOVERY_INSTRUCTIONS.md)准备自己的恢复配置；附 JSON Schema 与示例。Alpha 2 已有声明登记、持久配置、显式恢复与结果提交 CLI；恢复到原 Session 的新 Run，历史由 Agent 保存。实际范围见[验证报告](docs/testing/results/2026-11-27-agent-recovery-execution.md)，真实 Agent／完整重启仍需另验。

**面向 Windows 的本地 CLI Agent 多会话工作台。**

Alpha 2 新增[工作台单实例与窗口定位](docs/WORKBENCH_INSTANCES.md)：同一数据作用域重复启动只尝试恢复原工作台，首次启动使用专属 Windows Terminal 窗口；不同作用域分别打开。首次升级须先退出旧版 UI；后台 Run 保留。实际验证范围见[专项报告](docs/testing/results/2026-11-26-workbench-instance.md)。

Alpha 2 支持[桌宠阻塞提醒](docs/DESKTOP_REMINDERS.md)：复用已有待批准／待回答事项，显示待处理数量。有可验证待办时，点击重新核验并打开原会话；空闲或没有可验证目标时，只恢复原工作台窗口，也支持从最小化状态恢复。查看后仍待处理，继续在原终端表单中选择。开发版按全部会话聚合：有到期人工提醒显示 WAIT／WAIT?，全部空闲才 FREE，其余 RUN（运行显示汇总，不证明 Agent ready）；见 [ADR-0105](docs/adr/0105-pet-session-activity-aggregation.md)。独立 `pet-demo` 只用于外观诊断。

使用新的 Windows 工作台构建，在原启动参数后加 `--pet`；原来的 backend／runtime／namespace／state 参数保持一致。例如：

```text
asd --terminal-bundle DIR --runtime-dir DIR --namespace NAME --state-dir DIR --pet
```

Alpha 3 新增阿尼亚外观，Start.cmd 默认启用；也可右键 **Character: Cat / Anya** 临时切换。CLI 显式选择为 `--pet --pet-style anya`，省略角色仍为小猫。选择角色不改变提醒或终端输入，见[角色说明](docs/DESKTOP_REMINDERS.md#选择角色)与[实际验证](docs/testing/results/2026-11-29-anya-pet.md)。

本机 Windows 日常快捷方式已按用户选择更新为默认 **Anya**，原配置保留；四帧为微笑睁眼、闭眼眨眼、举手提醒、歪头疑问。通用命令省略角色仍为小猫，右键可临时切回。见[本机交付记录](docs/testing/results/2026-11-29-anya-daily.md)。

直接运行 CLI 时桌宠默认关闭；Alpha 3 的 Start.cmd 和本机日常快捷方式已启用。工作台退出一起关闭，隐藏或退出桌宠不解决事项、不停止会话。拖动可移动，右键或托盘可隐藏／恢复。原事项联动的[Windows 局部验证](docs/testing/results/2026-11-26-pet-blocking.md)和指定宿主的[桌面流程](docs/testing/results/2026-11-26-integrated-desktop.md)分别留证；决定见 [ADR-0051](docs/adr/0051-pet-existing-blocking-reminders.md)。

Windows x64 当前体验包为上述 Alpha 8；[历史 Alpha 2](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.2)与 [Alpha 1](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.1)保留。完整解压到新目录使用，保留旧安装与数据；更新边界见 [UPDATES](docs/UPDATES.md)，[本次公开包验证](docs/testing/results/2026-12-15-alpha8-release.md)与历史日常交付分开记录。

Alpha 2 支持[打开外置 Markdown 文档](docs/EXTERNAL_MARKDOWN.md)：终端焦点下 `Ctrl+单击` 完整可见的本地 `.md`／`.markdown` 路径或基本 Markdown 链接，按 Windows 默认编辑器／阅读器打开。相对路径按原 pane 报告目录解析，推荐绝对路径；可显式加 `--document-app system-notepad`，保持默认关联；受控文档实际打开与原窗恢复见[桌面报告](docs/testing/results/2026-11-26-integrated-desktop.md)，其他阅读器与实体鼠标仍另验。

Alpha 4 已包含 OSC 8 隐藏的 Markdown 目标保留及满宽边框误拒绝修复，按显示格识别完整单行引用，见[实现与验证](docs/testing/results/2026-12-01-markdown-click-fix.md)。Windows 实体 Ctrl+单击仍待验。

桌宠最近更新（[ADR-0054](docs/adr/0054-pet-workbench-restore-and-blink-anchor.md)）：

- **空闲点击唤起**：从记事本等应用点猫，可回到原工作台；最小化恢复和草稿保持已有[Windows 实机验证](docs/testing/results/2026-11-26-pet-interaction.md)。
- **眨眼保持稳定**：保留眨眼，修正睁眼／闭眼图的身体横向偏移；清理猫身与名字之间随换帧跳动的碎片，见[补充验证](docs/testing/results/2026-11-26-pet-fragment.md)。
- **日常入口已更新**：退出旧工作台，再用桌面快捷方式重开即可生效，后台 Run 保留；本次公开 Alpha 2 已包含这些功能；日常旧安装不会自动替换。

工作区侧栏显示会话与分组。`Alt+J/K` 切换会话视图，[`Alt+1～9` 直达已打开的视图](docs/testing/results/2026-11-28-numbered-tabs.md)，`Ctrl+S` 显隐侧栏，`F6` 切换管理与终端焦点。管理模式按 `?` 查看快捷键。`F2` 重命名当前活动或选中项，`n` 沿用最近成功或默认配置创建，`N` 显式编辑，`x` 关闭视图。Alpha 11 的临时提示显示在底部留白上方。当前开发版移除常驻标题，将模式和临时提示放在物理末行。[本地模式反馈对照](docs/testing/results/2026-12-19-workspace-mode-feedback.md)。

日常便携 Windows Terminal 的原生“＋”使用独立普通 PowerShell，英文标签名 `Terminal`；它与工作台内管理 `n`／`N` 新建 Session 分开。保留标题栏及窗口按钮，宿主界面配置为英文；已打开窗口的语言可能需下次正常重开宿主生效。[配置边界](docs/CONFIGURATION.md#原生-windows-terminal-新标签)与[实际验证](docs/testing/results/2026-11-28-native-terminal-default.md)单列；Alpha 2 包含此原生新标签配置。

Alpha 8 默认 v2 保留最近十个后台终端连接及最新帧，切回复用原连接；取消末帧 512 KiB 总限制。首次打开、连接已淘汰或实际断流后仍需重新连接；未确认的新连接只显示原 Run 的只读末帧，输入不会重放。详见[保留连接合同与证据](docs/adr/0112-retained-terminal-views.md)，完整资源预算及实体切换体验仍另验。

v2 终端选中文字后，右键选择 **Add to chat** 可将选区作为 Markdown 引用粘贴到当前 agent 的原生输入区，保留原草稿，不额外发送 Enter；Esc 取消，不写系统剪贴板。普通 shell 的多行粘贴仍可能执行，具体 CLI 行为和本轮证据见[选区引用报告](docs/testing/results/2026-12-13-selection-quote.md)。

Alpha 2 新增[原生 Agent 决策提醒](docs/ATTENTION.md)：已绑定的适配器上报授权／选择事件后，顶部留白和会话行显示待处理标记，`Alt+N` 定位原终端，查看不会解决事项或代答。新增 Alt+A／管理 t 打开待办中心，s／S 稍后 10／30 分钟、u 恢复；稍后仍 pending；当前以模拟 CLI 验证，真实 Agent 适配、桌面通知与后台提醒仍开放。

管理模式 `r` 重命名所选会话或分组，`Ctrl+R` 刷新；连接失败时 `r` 重试。会话名称独立保存，列表、Tab、搜索和离线历史使用当前显示名，原终端身份与启动快照不变；会话同名增加简短身份标记。当前数据库为 schema v11，旧程序不能直接读取新 schema。分组改名保留稳定 ID、成员和折叠状态，默认组也可改显示名；同级重名／旧版本提交拒绝。实际验证与剩余范围见[会话重命名](docs/testing/results/2026-11-23-session-rename.md)及[组重命名](docs/testing/results/2026-11-23-group-rename.md)。

管理焦点用 `Shift/Ctrl+↑↓`、`K/J` 或 `+/-` 调整并保存所选会话的同组顺序，组标题仍调整同级组，默认组固定首位；终端焦点的同名键仍交给原程序。详见[组排序验证](docs/testing/results/2026-11-23-group-order.md)及[会话排序验证](docs/testing/results/2026-11-24-session-order.md)。

psmux Tab 的管理焦点 `V` 新鲜捕获并复制列表所选会话的当前 pane 页，不含历史、不切换活动 Tab；`v` 仍进入原生选择／搜索，终端中的 `V` 仍原样输入。提示只说明已向外层终端发送复制请求，系统剪贴板接受仍需实测。见[可见页复制验证](docs/testing/results/2026-11-24-visible-copy.md)。

侧栏长标题按固定上游列裁切，元信息独立换行；程序标签从完整路径中提取实际文件名，同名／裁切后重名仍保留身份提示。长 Unicode、高亮和缩放点击的[局部验证](docs/testing/results/2026-11-24-long-cards.md)不代替完整桌面接受。

管理焦点 `<`／`>` 调整并保存侧栏比例，拖动结束时保存最后位置；`=` 保存自动比例，随管理／终端焦点恢复 35%／18%。独立 `ui.toml v7` 保留手动比例与主题，v1–v6 只读加载后在显式修改时升级；保存失败恢复最后有效选择并显示错误，退出等待已接受保存。详见[比例保存验证](docs/testing/results/2026-11-24-split-preferences.md)。

Alpha 8 管理焦点选中会话按 `d`／Delete 打开持久删除确认，默认取消；确认后撤销列表、全部视图及 Alt 导航目标。管理 `s` 单独停止终端与程序，保留其自身停止语义；`x` 仅关闭视图。项目文件、Agent 历史及只读应用记录保留。详见[删除合同](docs/adr/0116-management-d-session-deletion.md)与[停止合同](docs/adr/0026-explicit-session-stop.md)。

管理焦点选中组标题按 `d`，核对将删除的组结构和成员数量；默认取消，明确确认后将成员移入默认组，保留原 Tab、终端及历史。默认组不能删除。详见[删除组验证](docs/testing/results/2026-11-23-group-removal.md)。

管理 `?` 打开居中的“五键入门”，`Tab` 切换全部快捷键；完整页可用方向键／j/k、翻页键和 Home/End 滚动。帮助中的其他按键及整段粘贴只关闭帮助，不同时执行原动作或写入终端。工作区的末行用于显示终端或会话列表。整体还原的当前差异见[逐项清单](docs/design/UI_PARITY_AUDIT.md)。

通过一条 CLI 命令启动本地 agent，在清晰、美观的 TUI 中管理多个会话，并让会话能够读取彼此的输出、传递任务和返回结果。

> 当前阶段：**M0 首批源码迁入已落地，五项 Windows 原生后端场景已在指定 Windows Server 2025 runner 通过；完整验收仍待完成。** 已有 Go / Charm v2 开发切片，包含 psmux Tab 工作区、原生终端输入、通用 CLI 创建、辅助列表／预览及全屏 attach；已有供体验的实验性预发布，尚未完成稳定版验收。运行方法见 [M0 开发指南](docs/M0_DEVELOPMENT.md)，证据分别记录在[源码迁入报告](docs/testing/results/2026-11-21-m0-source-migration.md)和[Windows 执行报告](docs/testing/results/2026-11-21-m0-native-windows.md)。另已完成 0/1/5/10 会话的[原生 Windows 短资源实验](docs/testing/results/2026-11-21-m0-windows-resources.md)，含真实 TUI 启停、重开与直接程序对照。桌面交互、资源预算、长稳和发布仍需独立验收。项目名称与原创部分的许可证仍待定。

后端协作切片提供 `read`、`send`、`deliver`、`status`：读取来源片段、持久建单，通过 `send --deliver` 或 `deliver` 明确投递；前端不增加通信入口，大写 `M` 仍是 Move。原生粘贴不追加 Enter，写入不代表 agent 接收或完成。当前数据库为 v11；方法及回退边界见[消息说明](docs/MESSAGING.md)。

Agent 接入的命令参数、JSON 字段、作用域、幂等和错误恢复合同见[接口参考](docs/AGENT_API.md)，含 PowerShell 调用示例；已提供 agent-bind／inbox／reply／replies，用绑定原 Run 的凭据提交关联结果；实际范围见[结构化回复验证](docs/testing/results/2026-11-26-structured-replies.md)。

2026-11-27 已恢复遗留稳定性专项，包含实际 Windows Terminal 操作、受控模拟与原生合同。限定 8 小时长稳已完成；当前通过项、失败轮和未完成门槛见[稳定性报告](docs/testing/results/2026-11-27-stability.md)；短轮通过不等于完整发布验收。

## 产品目标

- **Windows 原生运行**：目标是在 Windows Terminal 中使用，核心使用流程不要求 WSL。
- **CLI 优先接入**：配置启动命令、参数、工作目录和环境变量，即可创建受管理会话；不把支持的 agent 写死为几个品牌。
- **还原上游体验的多会话 TUI**：尽可能还原固定 Agent Deck 的布局比例、交互与配色，以 Tab 为主要会话工作区；普通 shell／CLI 与 agent 使用终端原生输入。新方向已按 [ADR-0014](docs/adr/0014-upstream-ui-tabs-and-general-terminals.md) 接受，已接入首个 psmux Tab 工作区，完整还原与验收仍开放。
- **低运行开销**：限制预览、缓存和历史占用，关闭非必要预热；以 Windows 全进程树测量制定预算。
- **可靠的会话管理**：统一管理会话身份、运行实例、Tab、输出记录、后台运行和重新连接。
- **会话之间可通信**：读取带来源的输出，向明确目标投递消息，并区分排队、写入、接收和完成。
- **知道哪个会话需要处理**：可靠事件触发待批准、待回答或待检查标记，提供汇总入口和可选 Windows 通知；已查看与已解决分别记录。
- **按能力增强**：基础终端接入不要求 agent 实现专用协议；准确状态、自动投递、原生历史和对话恢复通过可选适配增加。

## 核心使用场景

在一个项目中，用户启动“开发”和“评审”两个 CLI agent。目标界面以 Tab 管理会话，在活动 Tab 中直接操作原 CLI，并支持普通 shell／命令行；全屏 attach 可作为显式辅助模式。当前 psmux 开发切片已能在 Tab 内直接操作终端，Unix tmux 暂保留列表与辅助全屏 attach。用户可以把开发会话的相关输出交给评审会话，并查看投递状态。退出管理界面后，终端后台继续托管任务；再次打开时接回仍在运行的实例。

对于已经退出的 agent，是否能继续原对话取决于该 agent 的恢复能力。保存终端输出不等于恢复模型上下文。消息持久化与自动投递也分别实现：没有消费者运行时消息等待；M3 的后台自动协作由共享轻量 Host 承担。

用户在一个会话输入时，另一个会话的审批或提问可进入待处理列表；开启桌面通知后，通过独立通知路径提示，原会话输入不受影响。准确识别依赖已验证信号，UI 退出后的持续监测依赖运行中的消费者；当前仍为计划能力，见 [FL-020 / ADR-0006](docs/adr/0006-human-attention-and-notifications.md)。

## 已接受的技术方向

| 部分 | 选择 |
| --- | --- |
| 应用 | Go 模块化单体；TUI 与管理 CLI 共享核心 |
| 界面 | Bubble Tea / Lip Gloss v2，Bubbles 按需；迁入 Agent Deck 的适合代码 |
| Windows 终端 | psmux，参考 Agent Manager 的平台适配；M0 验证 |
| 其他系统 | 后续通过独立适配支持 tmux |
| 数据 | TOML 配置、SQLite 元数据和消息、有界文件日志 |
| 接入与协作 | 通用 CLI、稳定 Session/Run 身份、按证据记录消息状态 |

本轮维护状态核查未发现整体弃用技术；参考代码的 Charm v1 属于旧主版本，迁入目标为稳定 v2。精确版本、官方依据、待验证项见[技术选型](docs/TECH_STACK.md)。

## UI 探索记录

首轮四屏图稿被反馈为信息过多，**未采纳为实现基线**。当前目标已由 ADR-0014 调整为上游体验尽可能还原、Tab 主导航与通用终端输入；Tab 内完整交互纳入首版计划，psmux 已接入原生 Tab 输入，列表／全屏 attach 保留为辅助路径。

[查看 v0.1 探索与反馈](docs/UI_DESIGN.md) · [设计源文件](docs/design/) · [历史交互稿](docs/design/agent-session-desk.html)

历史交互稿仅演示界面，不会启动本地进程或发送真实指令；图片不是原生产品运行截图。

## 文档导航

| 文档 | 内容 |
| --- | --- |
| [产品计划](docs/PRODUCT_PLAN.md) | 用户场景、产品目标、功能范围、需求编号和验收条件 |
| [阶段路线图](docs/ROADMAP.md) | M0–M4 阶段、交付物和进入下一阶段的条件 |
| [技术选型](docs/TECH_STACK.md) | 已接受的技术方向、版本快照、维护状态与待验证项 |
| [架构说明](docs/ARCHITECTURE.md) | 模块、终端托管、会话身份、消息与恢复语义 |
| [ADR](docs/adr/README.md) | 架构决定的背景、取舍、代价和重新评估条件 |
| [Feature Ledger](docs/FEATURE_LEDGER.md) | 20 项能力、需求映射、状态与验收证据 |
| [测试设计与用例库](docs/testing/README.md) | 339 项设计基线与独立执行报告；设计覆盖和实际测试分别记录 |
| [配置与 Agent 接入](docs/CONFIGURATION.md) | 文件位置、默认／最近配置、启动示例、界面和快捷键、作用域隔离与当前限制 |
| [M0 开发指南](docs/M0_DEVELOPMENT.md) | 构建、CLI 用法、Windows 验证步骤和已知限制 |
| [原生授权／选择提醒](docs/ATTENTION.md) | 既有阻塞事项、Alt+N 定位与查看／解决的区别 |
| [桌宠阻塞提醒](docs/DESKTOP_REMINDERS.md) | Windows --pet 启用方式、状态、交互和剩余验证范围 |
| [外置 Markdown](docs/EXTERNAL_MARKDOWN.md) | Ctrl+单击文件引用、相对路径边界与默认应用 |
| [原生 Windows 自动化](docs/testing/NATIVE_WINDOWS.md) | 固定发行物、真实 fixture、运行与复现方法；[实际结果](docs/testing/results/2026-11-21-m0-native-windows.md)另行记录 |
| [Windows 资源实验](docs/testing/WINDOWS_RESOURCES.md) | 进程身份、负载、内存/CPU 口径与复现；[实际结果](docs/testing/results/2026-11-21-m0-windows-resources.md)含失败与修复 |
| [源码复用清单](docs/REUSE_MANIFEST.md) | 实际迁入文件、固定提交、修改点与许可证 |
| [UI 探索记录](docs/UI_DESIGN.md) | 当前交互约束、未采纳的四屏图稿与验证点 |
| [参考项目](docs/REFERENCES.md) | 值得借鉴的开源项目、一手资料、Windows 限制与复用边界 |
| [决策记录](docs/DECISIONS.md) | 已确定要求、建议默认行为、待验证选择 |
| [协作方式](CONTRIBUTING.md) | 如何描述需求、报告问题、提交文档或代码变更 |

## 第一版的范围

第一版计划完成：配置命令 → 创建会话 → 查看和输入 → 多会话切换 → 读取与发送内容 → 退出界面后重新连接。

需要特别区分的能力：

| 能力 | 计划承诺 |
| --- | --- |
| 启动兼容 Windows 终端环境的本地 CLI | 基础接入能力，具体命令需做兼容验证 |
| 显示终端画面、读取已保存输出、转发输入 | 基础终端能力 |
| 准确判断思考、审批、空闲和一轮结束 | 依赖可验证的 agent 状态信号 |
| 自动在空闲时投递消息 | 仅对具备可靠状态信号的接入开启 |
| 人工介入标记与提醒 | 可靠事件形成明确待处理事项，文本规则仅标疑似；桌面通知可选，退出 UI 后持续监测需实际运行的消费者 |
| Agent 主动操作其他会话 | 需要 agent 具备执行管理 CLI 或调用工具的能力，并获得使用说明 |
| 退出进程后恢复原对话 | 依赖 agent 自身恢复能力及适配 |

## 当前进度

- [x] 整理产品目标、用户场景与范围。
- [x] 建立需求、路线图、参考项目和决策文档。
- [x] 绘制首轮 UI 探索稿和交互演示，记录未采纳反馈。
- [x] 已记录原列表／预览与全屏 attach 方向；2026-11-22 经 ADR-0014 调整为上游体验还原、Tab 主导航及通用终端，psmux 已实现首个 Tab 切片，完整要求仍待验收。
- [x] 核查技术维护状态，记录选型、ADR 与 Feature Ledger。
- [x] 根据 Feature Ledger 建立测试设计、覆盖表、环境/故障合同与可校验用例库；此项不代表产品测试通过。
- [x] 补充人工介入提醒的 FR-14、FL-020、ADR-0006 与专项测试设计；功能仍未实现。
- [x] 建立固定 psmux 发行物的 Windows 原生自动化，五项可控进程／后端场景通过；独立 fixture 证据和此前失败均已归档，不代表完整 Windows 场景通过。
- [x] 完成受控 CLI 的 0/1/5/10 会话短资源实验、TUI 退出重开及直接程序对照；完整资源预算、长稳和桌面交互仍需独立验证。
- [ ] 完成 Windows 原生终端与 UI 验证。
- [x] 完成首批上游 UI / Windows 平台代码选择性迁入，锁定 Charm v2 并建立自动化回归；完整 UI 及原生终端验收仍待完成。
- [ ] 完成首个单会话流程。
- [ ] 完成多会话、后台重新连接和通信。
- [ ] 完成人工介入状态、通知和后台监测，并取得真实 Windows 验收证据。
- [ ] 发布经过 Windows 实机验证的预览版本。

## 参考与项目关系

以 Agent Deck 为主要 UI 来源，以 Agent Manager 为 Windows 平台适配来源，参考 ASMGR 的 attach 流程；Agent of Empires 保留为交互与替代方案参考。完整清单见[参考项目](docs/REFERENCES.md)。本仓库采用独立核心与选择性源码复用。首批实际迁入和来源哈希见[复用清单](docs/REUSE_MANIFEST.md)，第三方权利声明见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。

## 许可证

项目原创部分的整体许可证待定，记录于[决策记录](docs/DECISIONS.md)。已迁入的 Agent Deck 与 Agent Manager 部分分别保留 MIT 与 Apache-2.0 原文、版权及 NOTICE；详见[第三方说明](THIRD_PARTY_NOTICES.md)。

文档基线更新：2026-11-21。决策接受与软件实现分别记录，实际完成状态以 Feature Ledger 的证据为准。

2026-11-22 后续切片：已实现[只读 TOML 启动模板](docs/LAUNCH_CONFIG.md)与[集中 UI design tokens](docs/adr/0008-ui-design-tokens.md)。局部证据见[执行报告](docs/testing/results/2026-11-22-m1-config-tokens.md)；M0/M1 整体验收仍未完成。

M1 最小元数据切片：已加入 [Session/Run 元数据与 history](docs/METADATA.md)，重开后核对实际后台，历史不自动变为在线；[ADR-0009](docs/adr/0009-session-run-metadata.md) 与[实际证据](docs/testing/results/2026-11-22-m1-metadata.md)单独记录。

后续切片已加入 [pane 退出观测与元数据 v2](docs/adr/0010-pane-exit-observations.md)：保留退出来源和观测时间，退出码未知，不把 shell 存活或历史观测当作 agent 结果。

M1 后续切片提供 TUI 只读历史：h 打开最近 100 条，Enter 查看详情，Esc 返回；历史不接回终端、不推定当前状态。[用法](docs/METADATA.md#tui-只读历史)与[局部验证](docs/testing/results/2026-11-22-m1-history-ui.md)单独记录。

M1 恢复切片已加入离线 `metadata check / backup / restore`，恢复只写新数据库，不覆盖已有库、不重启 agent。[用法](docs/METADATA.md#离线检查与备份恢复)与[实际证据](docs/testing/results/2026-11-22-m1-metadata-recovery.md)分别记录；完整 M1 仍按[清单](docs/testing/M1_ACCEPTANCE.md)推进。

M1 元数据恢复增加离线 `metadata check / backup / restore`，只读检查、完整快照与非覆盖恢复保持原 Run 证据；[使用说明](docs/METADATA.md)与[原生执行](docs/testing/results/2026-11-22-m1-metadata-recovery.md)单独记账。M1 仍在补齐输出记录和完整流程，见[清单](docs/testing/M1_ACCEPTANCE.md)。

M1 输出记录支持 `record SESSION_ID` 显式保存有限画面、`output RUN_ID` 离线读取；固定标记为不完整屏幕快照，按原 Run 保留，见[用法与边界](docs/OUTPUT_RECORDS.md)。

ADR-0014 的首个技术切片已按 [ADR-0015](docs/adr/0015-pinned-psmux-native-terminal-client.md) 实现原生 psmux 屏幕／输入／resize／重连适配；fixture 与普通 shell 的[两项 Windows 局部证据](docs/testing/results/2026-11-22-native-terminal-transport.md)已记录。[ADR-0016](docs/adr/0016-tab-workspaces-and-input-ownership.md) 已接入首个 psmux Tab UI：终端直接输入，F6 切换管理焦点，Ctrl+PgUp/PgDn 切 Tab，管理模式 n 新建、x 关视图、Enter 重开；退出 UI 不停止 Run。Unix tmux 保留旧辅助路径。普通 shell 的[局部桌面证据](docs/testing/results/2026-11-23-tab-workspaces.md)不等于完整上游还原、IME、鼠标、资源或真实 agent 验收。

Tab 窄窗口管理已恢复[上下／单列布局](docs/testing/results/2026-11-23-workspace-responsive.md)：F6 进入管理，Enter 返回原终端并展开输入区域；Tab 栏持续保留。实际 63／49 列的普通 shell 草稿恢复已有局部证据，真实 IME、滚动及完整上游对照仍待验证。

会话列表可单击选择，Enter 或双击打开原 Run；选择与当前活动 Tab 分开，单击不会提交终端草稿。三种布局与两条普通 shell 的[实际鼠标证据](docs/testing/results/2026-11-23-workspace-list-mouse.md)已记录，子程序鼠标／滚动另待实现。

当前 Windows 10／Microsoft 拼音组合下，Tab 终端与创建表单的[真实候选、确认和取消](docs/testing/results/2026-11-23-ime-composition.md)已有局部实机证据；候选确认不提交 shell 命令。其他输入法、切换键与候选中焦点切换仍待验证。

Tab 终端支持[原生历史滚动](docs/testing/results/2026-11-23-workspace-scroll.md)：终端区域滚轮浏览，Esc／q 返回原草稿，向下到末尾恢复实时输出；列表区域滚轮只选择会话。基础普通 shell 已实测，完整选择复制与目标应用鼠标另待验证。

此前 Tab 的[系统宿主资源复测](docs/testing/results/2026-11-23-tab-resources.md)失败：UTC 覆盖误判修复后，第三轮仍因 F6 未确认管理焦点而安全退出，未盲发 q。旧列表 UI 的资源结果没有替代新 Tab。

后续[宿主分界与复测](docs/testing/results/2026-11-23-tab-resource-host.md)已定位该 Windows 10 系统 ConPTY 的 VT 输入条件；使用显式测量宿主候选后，同一正式产品完成 7 场景／22 阶段／280 快照与 7 次正常清理。产品后端未随之采用 SDK；缺测、完整时长、预算、目标 agent 与视觉验收继续单独保留，旧失败不改写。

分组导航（psmux Tab）：默认“我的会话”组；管理焦点 `Alt+V` 切换分组／平铺，`1` 选组标题，`Enter`／`→`／`l`／`Tab` 展开折叠，`←` 回到组后再次折叠。终端焦点仍把这些键交给目标程序。管理 `g` 创建根组／子组（Tab 切名称／默认目录、↑↓ 切层级），`M` 移动所选会话；组内 `n` 预填默认目录，既有 Run 不执行 cd。空组和成员关系独立保存，移动不改变终端身份。密度、模式和稳定 Group ID 折叠共用 `ui.toml` v4（含布局比例）；v1/v2/v3 只读加载，显式修改后升级。新导航的限定实机结果与键位未决项见[桌面报告](docs/testing/results/2026-11-23-sidebar-navigation-desktop.md)，完整验收仍未完成。

界面设置（psmux Tab）：管理焦点下大写 `S` 打开（与 `s` 区分），默认选主题行，支持 Dark／Light／System；`↑↓`／`j/k`／`Tab` 选行，`←→`／`h/l` 调整主题或 Full／Compact／Minimal／Auto 密度，空格轮换，保存成功后应用，`Esc`／`S` 返回。偏好在元数据目录的独立 `ui.toml v7`，随 `--state-dir` 隔离；旧 v1–v6 只读加载，显式修改后升级，旧版不能读取 v7。保存错误保留旧有效值并可返回，终端焦点仍将同名键交给程序。System 跟随合法终端声明；Windows 无声明时只读观察应用主题，未知保留上次配色（首次 Dark），设置 `r` 重试；不写系统设置。完整设置面板与 Windows 视觉仍待验，实际范围见[System 验证](docs/testing/results/2026-11-24-system-theme.md)、[主题验证](docs/testing/results/2026-11-24-themes.md)及[原密度证据](docs/testing/results/2026-11-23-sidebar-density-preferences.md)。

终端选择／搜索已接入：F6 管理后 v，使用后端自己的选择与 /／? 搜索，Enter 将选择发送给外层终端剪贴板。原 shell 草稿保留；查询不会读取用户剪贴板。参见[操作与验证](docs/testing/results/2026-11-23-native-copy-search.md)，完整鼠标／终端／真实 agent 兼容仍开放。

当前已确认的终端限制：固定官方 psmux 3.4.0 在缩高时可能丢失历史行。独立修复候选已有原生验证，尚未纳入默认依赖；[复现、候选和剩余门槛](docs/testing/results/2026-11-23-resize-history.md)单独记录，完整终端体验仍未验收。

Windows x64 显式开发配置现可通过 `--terminal-bundle` 选择固定历史补丁后端＋Microsoft 宿主，并核验实际加载。与官方默认路径分别记账，参见[开发用法](docs/M0_DEVELOPMENT.md#显式-windows-x64-终端开发-bundle)、[ADR-0019](docs/adr/0019-explicit-windows-terminal-bundle.md)及[原生／桌面结果](docs/testing/results/2026-11-23-terminal-bundle.md)。它尚非发布版本，跨权限接入、完整视觉与资源等门槛仍开放。

Tab 管理模式现可按 `/` 搜索当前会话，选择后接回原 Run；查询与终端原生输入隔离。布局、配色、三条普通 shell 的实际 Windows 流程及剩余范围见[本地会话搜索报告](docs/testing/results/2026-11-23-session-search.md)。

自定义组的 SQLite v4 迁移、备份／恢复与实际检查见[分组报告](docs/testing/results/2026-11-23-custom-groups.md)及 [ADR-0023](docs/adr/0023-persistent-groups-and-membership.md)。组改名、同级组排序和 [ADR-0024 删除／收纳](docs/adr/0024-group-removal-and-member-preservation.md)已有独立局部证据；会话手动排序随后由 [ADR-0025](docs/adr/0025-persistent-session-order.md) 接入局部实现；完整上游体验接受、真实 agent 和发布仍未完成。

分组后续完成[固定来源弹窗对照与三 shell 桌面流程](docs/testing/results/2026-11-23-groups-desktop.md)，核对组内实际目录、原 Run／草稿、窄屏和 UI 重开；另修复中文表单占位提示的 NUL 显示。组编辑及整体验收继续开放。

未声明鼠标的实时终端可直接左键拖选，按下／单击和同格微动不发输入，首次实际拖动才交给原生选区；管理焦点 `v` 进入原生复制模式后也可拖选。切 Tab／缩放等取消本地手势，不自动补发释放；可用 Esc 取消保留的原生选区。声明鼠标的程序已接左／中／右单按钮按下、拖动、释放与 Shift／Alt／Ctrl，切 Tab 等主动操作前先沿原队列释放；外部模式变化时保留未知，详见[程序左键本地验证](docs/testing/results/2026-11-24-program-mouse.md)。无按钮／无修饰运动已通过原 pane 转发，由后台判断 any-event 跟踪；中间位置有界合并。修饰悬停、多按钮和弦仍未接入，Windows 程序鼠标和实际选区／剪贴板仍待验证，见[程序按钮／悬停本地验证](docs/testing/results/2026-11-24-program-mouse-buttons.md)、[直接拖选](docs/testing/results/2026-11-24-direct-drag.md)与[原生模式](docs/testing/results/2026-11-24-copy-pointer.md)。

工作区已移除常驻底栏。处于终端焦点时按 `F6` 返回导航，再按 `?` 查看帮助。既有 `ui.toml v7` 的 `footer` 值仍可载入和保存，当前工作区忽略该值。[决策记录](docs/adr/0131-workspace-without-status-footer.md)。

固定主题使用来源实际 TrueColor 显示值；作者配色保留，程序自身的终端颜色不变。[精确配色验证](docs/testing/results/2026-11-24-source-colors.md)与 Windows／字体／色彩降级接受分别记录。

界面随终端报告的颜色能力使用来源的 TrueColor、256／16 色或无色显示；有限颜色模式不请求 RGB 默认色。能力改变不影响当前会话和输入，具体复验及真实终端限制见[颜色能力报告](docs/testing/results/2026-11-24-color-profiles.md)。

Alpha 5 的新建已简化为 **名称＋可选命令**：管理 `n` 保留一键新建，`N` 只编辑这两项；命令留空使用默认启动配置，也可填 `codex`、`deveco`、`codeagent` 或单个可执行路径。不再选择 cmd／pwsh，不显示目录、JSON 参数或环境字段。外层仍使用 Windows Terminal，内部必要的 shell 由程序处理；高级参数继续通过配置文件／CLI 声明。

当前开发版按 [ADR-0106](docs/adr/0106-new-terminal-first-command.md)将第二字段改为 **First command**：普通交互终端启动后执行首条命令，例如 `codex`、`cd C:\work` 或 `Get-Date`；命令不存在、失败或语法报错仍保留终端供继续输入，重连原Run不重放。Windows按PowerShell语法处理引号、变量和管道；配置／CLI仍保留独立executable／args。历史Alpha保留原直接argv行为，本轮验证与demo交付见[专项报告](docs/testing/results/2026-12-13-initial-command.md)。

默认名称为 `tab_1、tab_2…`，编号参考持久元数据；默认按首次记录时间从旧到新排列，改名不再让已知时间的会话换位置，用户显式手动排序保持。现有会话不批量改名。分组默认目录与目录建议保留；新建仅继承组上下文，界面不再提供目录选择。见 [ADR-0090](docs/adr/0090-simple-session-creation-and-chronological-defaults.md) 与[本地验证／Windows 实体待验](docs/testing/results/2026-12-02-simple-session.md)；本版已预发布，现场视觉／真实 Agent 仍待验证。

后端处理归属已有 claim／renew／claim-status：原 Run 凭据之外，使用单独的私有领取文件授权处理和回复；新 reply 必须带 --claim-file。租约不确定时不自动接管，不改前端；接口与 v7→v8 接入调整见[参考](docs/AGENT_API.md)，实际范围见[领取验证](docs/testing/results/2026-11-26-task-claims.md)。

开发版会话名称后显示近期页变化：转圈/静默蓝点；当前只看最多8个可见项，未知无标识。见 [ADR-0057](docs/adr/0057-terminal-activity.md)。

可在[快捷键配置](docs/KEYBINDINGS.md)替换工作区／管理动作及全局唤起，重启生效。

版本：version 显示revision；管理 U 或 check-update 查公开release，仅查询。

连接行显示终端观测到的当前程序，隐藏 pwsh/powershell 等启动shell；无法识别则只显示连接状态。启动命令/历史保持原值。

[终端预置配置](docs/TERMINAL_PROFILES.md)已随 Alpha 8 发布：管理 `P` 选择保存的名称／目录／首条命令，Enter 在当前工作台新建 Tab 并执行；Ctrl+N 新增、Ctrl+E 编辑、Ctrl+S 保存。原 Run 重连不重放。

Windows 桌面快捷方式 **Agent Session Desk v2 Status Test** 已更新至 2026-12-20 工作区构建，包含 CodeAgent 编号提问提醒、终端 Markdown 链接修复及工作区界面更新。[Windows demo 交付记录](docs/testing/results/2026-12-20-windows-demo.md)。

当前开发源码沿用一份 `terminal-profiles.toml`（schema 1），新增离线 `profiles path`／`check [FILE]`／`import FILE`，便于用户和 AI 查询、校验及按原 ID 去重导入。UI 与 CLI 共用文件，旧版原地升级无需转换。[字段、Windows 转义、完整样例与迁移步骤](docs/TERMINAL_PROFILES.md) · [配置命令验证](docs/testing/results/2026-12-16-profiles-config.md)。

开发源码已撤除误加的侧栏 **[+]**。用户要求替换原生终端 Tab 栏已有 +，该宿主接入尚未完成。现有 n／N 新建和 P 预置保持。[调查与验证边界](docs/testing/results/2026-12-16-native-host-plus.md)。

开发版管理模式：Session 行 **d／Delete 删除会话**，默认取消，成功后移除列表及全部视图／Alt 导航引用；**s 仅停止**，大写 S 仍为设置。组标题 d 沿原移除组语义，CLI stop 不变。Alpha 7 尚为 d 停止；[新决定与本地验证](docs/adr/0116-management-d-session-deletion.md)。
