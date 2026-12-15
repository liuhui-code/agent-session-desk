# 终端预置配置使用说明

本文档说明内置终端预置配置面板的交互方式、编辑器字段和 `terminal-profiles.toml` 存储格式。

## 打开与选择

- 在管理界面按 `P`（先按 F6 切换到管理模式）打开终端预置配置面板。
- 在面板顶部输入文字可按名称过滤配置。
- 使用 `↑` / `↓` 方向键选择配置。
- 选中配置后按 `Enter`：打开一个新的产品 Tab，并仅执行一次该配置的 First command。
- 如果 First command 为空，则打开一个普通 shell，不额外执行命令。
- 新建使用普通 shell 的语法；Windows 默认是 PowerShell，例如 `codex`、`npm run dev`。
- 终端至少 28×12 且所选行可见时才允许打开。

## 管理预设

| 快捷键 | 行为 |
| --- | --- |
| `Ctrl+N` | 新增一个终端配置预设。 |
| `Ctrl+E` | 编辑当前选中的配置。 |
| `Delete` | 请求移除当前选中的预设；仅移除预设记录，不删除工作目录或文件，也不修改 `launch.toml`。 |
| `Ctrl+S` | 保存当前编辑内容，但不启动 Tab 或命令。 |
| `Esc` | 取消当前编辑并放弃未保存的修改；列表中关闭面板。 |

## 编辑器字段

- **Name**：配置显示名称。
- **Working directory**：启动 shell 时的工作目录。留空按当前组／默认模板／系统 shell 默认目录选取；相对路径以预置文件所在目录为起点，支持 `~`。
- **First command**：在该 Tab 中首次执行的命令；为空表示只启动普通 shell。

## 存储格式

- 文件路径：与 metadata 同级的 `terminal-profiles.toml`。
- `schema_version` 必须为 `1`。
- 配置以 `[[profiles]]` 数组保存，每项包含 `id`、`name`、`cwd`、`command`。
- 限制：最多 64 个 profiles；整个文件最大 1 MiB。
- `launch.toml` 保持只读，终端配置面板和启动流程不会编辑已有作者模板；首次默认初始化仍沿现有规则。

## TOML 示例

以下示例使用示意性 Windows 目录路径，仅用于说明 TOML 字段格式，不构成 Windows 测试、演示或发布声明。

```toml
schema_version = 1

[[profiles]]
id = 'codex'
name = 'Codex'
cwd = 'C:\Projects\codex-app'
command = 'codex'

[[profiles]]
id = 'web-dev'
name = 'NPM Run Dev'
cwd = 'C:\Projects\web-app'
command = 'npm run dev'

[[profiles]]
id = 'plain-shell'
name = 'Plain Shell'
cwd = 'C:\Projects\scratch'
command = ''
```

## 运行边界

- 不会创建额外的操作系统终端窗口。
- 不会向已有 Run 面板注入输入。
- 启动配置只影响新的产品 Tab；保存配置不会自动启动。

删除确认按 `y` 接受，Enter／Esc 默认取消。保存／创建中等待结果，重复 Enter 不会重复创建。配置被外部修改时应关闭面板重新打开后操作；不确定的创建须先检查实际会话再重开 UI。

成功打开会更新最近启动快照；之后管理 `n` 新建可以再次执行同一首条命令。重连已有 Run 不重放。名称／目录／命令分别限制为 256 B／32 KiB／64 KiB，Windows 编码启动参数仍受现有长度上限约束。

[架构决定](adr/0114-terminal-profiles.md) · [实际检查与平台边界](testing/results/2026-12-15-terminal-profiles.md)

会话列表上方 **[+]** 使用独立的新建 Session 表单，成功只加入列表；它不会触发本说明的 P 预置新 Tab 流程。
