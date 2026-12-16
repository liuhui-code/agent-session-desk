# 终端预置配置使用说明

本文档说明内置终端预置配置面板的交互方式、编辑器字段和 `terminal-profiles.toml` 存储格式。

## 打开与选择

- 在管理界面按 `P`（先按 F6 切换到管理模式）打开终端预置配置面板。
- 终端焦点下的 `P` 仍是原生程序输入；切到管理模式后再操作预置。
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
| `Tab` / `Shift+Tab` | 在三个字段与 Save preset 按钮间前后循环。 |
| `Enter`（编辑中） | 字段内移到下一项；仅在 Save preset 按钮上提交保存。 |
| `Esc` | 取消当前编辑并放弃未保存的修改；列表中关闭面板。 |

取消编辑会回到原来的列表过滤和选中项。保存成功后回到列表并选中刚保存的预置；移除成功显示 Preset removed。保存和启动中等待明确结果，重复提交不生效。保存按钮旁的留白和快捷键说明不是提交区域。

## 编辑器字段

- **Name \***：配置显示名称，必填，最多 256 B。
- **Working directory**：启动 shell 时的工作目录。留空按当前组／默认模板／系统 shell 默认目录选取；相对路径以预置文件所在目录为起点，支持 `~`。
- **First command**：在该 Tab 中首次执行的命令；为空表示只启动普通 shell。

长名称、目录和命令在列表详情中以省略号标记；编辑字段横向滚动显示，原值不被截短，可用 Home／End 和方向键查看。短窗口按完整的标签／输入对滚动，标题、保存按钮与快捷键仍可见。小于 28×12 时只显示调整尺寸提示，保留草稿，暂停编辑、保存、删除和启动；放大后继续，Esc 仍可退回。

字段校验失败会聚焦首个无效字段，修改后清除旧校验提示。磁盘保存失败保留全部草稿并显示错误；外部修改冲突按提示关闭面板重新打开后处理。加载失败的库保持只读，不显示可用的新增／编辑操作。无预置与过滤无匹配分别提示，不会从空选择启动。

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

[架构决定](adr/0114-terminal-profiles.md) · [布局与焦点决定](adr/0122-profiles-layout-and-feedback.md) · [本轮渲染对照与平台边界](testing/results/2026-12-16-profiles-layout.md)

误加的侧栏 + 已撤除；原生终端标签栏 + 的宿主接入仍未交付，见 [ADR-0121](adr/0121-native-host-plus-session-intent.md)。P 的预置启动行为独立保留。
