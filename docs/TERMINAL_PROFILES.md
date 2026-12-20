# 终端预置配置使用说明

Profiles 的名称、工作目录和首命令集中在 **一份 `terminal-profiles.toml`**。沿用 Alpha 8／9 的 `schema_version = 1` 和原位置，已有文件不搬迁、不改 ID、不自动重写。UI 和下述离线命令使用同一路径解析、校验和存储；不要另建第二份供界面专用的配置。

Alpha 12 提供 `profiles path/check/import`，这些命令也已在 2026-12-20 Windows demo 上用于导入和核对预置。旧版的文件位置与 schema 1 格式兼容。[配置命令的实现与验证](testing/results/2026-12-16-profiles-config.md)。

## 找到唯一配置文件

使用工作台实际使用的 `asd.exe`／便携 `asd.cmd`，并复用同一组全局参数。参数放在子命令前：

```powershell
.\asd.cmd profiles path
.\asd.cmd profiles check
# 使用显式数据目录时，UI 和 CLI 都使用这一参数：
.\asd.cmd --state-dir 'D:\ASD data\state' profiles path
```

`path` 只输出实际绝对路径，不初始化后端、数据库或配置文件。优先级如下；不要仅凭当前目录猜位置。

| 使用方式 | `terminal-profiles.toml` 的位置 |
| --- | --- |
| 显式 `--state-dir DIR` | `<DIR>/terminal-profiles.toml`，优先于其他缺省 |
| 已识别的便携安装，无显式 backend／bundle／state 覆盖 | `<安装目录>/data/state/terminal-profiles.toml` |
| 非便携，显式 `--runtime-dir DIR`，未指定 state | `<DIR>/<namespace>/terminal-profiles.toml`；namespace 缺省 `asd-m0` |
| 普通 Windows，无上述覆盖 | `%APPDATA%\agent-session-desk\terminal-profiles.toml` |
| 普通 macOS，无上述覆盖 | `$HOME/Library/Application Support/agent-session-desk/terminal-profiles.toml` |
| 普通 Linux，无上述覆盖 | `$XDG_CONFIG_HOME/agent-session-desk/terminal-profiles.toml`；变量为空时 `$HOME/.config/agent-session-desk/terminal-profiles.toml` |

文件始终与实际 metadata 同目录。同一个 state 目录共享这一份库；只改 namespace 未必换文件。显式 backend／bundle 会跳过便携缺省选择，因此接入已有工作台时应同时复用 runtime、namespace、state。不同数据目录不自动扫描／合并，以免混入其他工作台配置。[完整参数规则](CONFIGURATION.md#1-先确定工作台的作用域)。

`--config` 仍指只读 `launch.toml` 启动模板，不用于选择 Profiles 文件。`last-launch.toml` 是最近启动快照，不是第二份 Profiles 配置，也不作为迁移来源。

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
| `Ctrl+V`（Windows 编辑字段） | 在当前光标处粘贴单行文本。 |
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

编码为 UTF-8，推荐无 BOM。键名区分大小写，拒绝未知键、重复键、错误类型、重复 ID 和不支持的版本。字段长度按 UTF-8 字节计：

| 字段 | 类型／是否必填 | 默认值与规则 |
| --- | --- | --- |
| `schema_version` | 整数，必填 | 仅接受 `1`；缺失、字符串 `"1"`、其他版本均报错，不自动降级 |
| `profiles` | table 数组，可省略 | 默认空列表；使用有序 `[[profiles]]`；空库也可写 `profiles = []`，不要与同名 `[[profiles]]` 混写 |
| `profiles.id` | 字符串，必填 | 无默认；1–64 个 ASCII 字母／数字／`-`／`_`，整库唯一；UI 新建分配，手工新增可用稳定 slug；重命名保留 ID |
| `profiles.name` | 字符串，必填 | 无默认；不得全空白／含控制字符，最多 256 B；文件原值读取不修剪，UI 保存名称沿原行为去首尾空白 |
| `profiles.cwd` | 字符串，可省略 | `""`；非空时最多 32 KiB，不含 NUL／CR／LF；绝对路径直接使用，相对路径以本文件目录为基准；支持当前用户 `~`、`~/`，Windows 还支持 `~\` |
| `profiles.command` | 字符串，可省略 | `""`；空或全空白打开普通 shell；其他内容按 shell 语义作为新终端首命令，最多 64 KiB，不含 NUL／CR／LF |

顺序就是文件中 `[[profiles]]` 出现的顺序，UI 搜索仍按此顺序过滤；同名但不同 ID 的项不合并。最多 64 项，整个文件最多 1 MiB。有效的空库可只含 `schema_version = 1`；文件不存在时 UI 使用内存空库，第一次明确保存才创建文件，空文件则是无效配置。

空 `cwd` 依次使用当前组默认目录、默认启动模板目录、系统 shell 默认目录。配置读取不会展开 `%VAR%`、`$env:VAR` 或 `$VAR` 作为目录。`command` 的变量、引号、管道和分号由新 shell 处理；Windows 沿用普通 PowerShell。库通过校验不等于目录／程序存在；Windows 编码启动参数还有更严格的原有长度上限，启动时另验。

这里只配置上述字段，不支持添加 `env`、`args`、`executable` 等未知键。基础环境仍来自既有默认模板；`launch.toml` 的只读作者配置语义保持，Profiles 不覆盖它。

## 完整 TOML 示例

可直接复制的[完整示例文件](examples/terminal-profiles.toml)由真实解析器回归校验。以下目录与命令均为示意，不是本机路径或已验证的 Agent 安装：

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

[[profiles]]
id = 'quoted-tool'
name = '混合引号与带空格程序路径'
cwd = 'C:\Projects\quoted-tool'
command = "Write-Output 'hello \"world\"'; & \"C:\\Program Files\\Tool\\tool.exe\" --flag"
```

## Windows 路径与命令转义

推荐用 TOML 单引号字面量写目录，反斜杠原样保留：`cwd = 'C:\工作区\项目'`；UNC 写作 `cwd = '\\server\share\project'`。若使用 TOML 双引号，每个反斜杠必须转义：`cwd = "C:\\工作区\\项目"`。不要写未转义的 `"C:\tools"`，其中 `\t` 会变成制表符；这不是路径中的反斜杠加 t。

命令先经过 TOML 解码，再交给 shell，不能混用 JSON 的包裹方式。上例最终解码为一行：

```powershell
Write-Output 'hello "world"'; & "C:\Program Files\Tool\tool.exe" --flag
```

TOML 双引号中的 `\"` 产生双引号，`\\` 产生单个反斜杠；单引号字面量内不能靠 `\'` 插入单引号。若命令同时含单双引号，也可使用**同一行**的三单引号字面量：

```toml
command = '''Write-Output 'hello "world"'; & "C:\Program Files\Tool\tool.exe" --flag'''
```

TOML 多行字符串在语法上可解析，但解码后的 `command` 只允许一行：不要把命令换到下一行或用 `\n` 插入回车／换行。加载、检查、保存、导入均不执行命令；仅管理 P 中明确打开预置时执行一次，重连原 Run 不重放。

## 手工／AI 编辑与离线检查

1. 运行 `profiles path`，确认与当前工作台使用相同参数。关闭正在编辑的 Profiles 面板，协调其他写入者并备份文件；已有终端无需停止。
2. 用文本编辑器／AI 编辑这份文件，以 UTF-8 保存。只改需要的字段；保留原 `id` 与不打算调整的数组顺序。
3. 执行 `profiles check`，成功返回 JSON，例如 `{"path":"…","schema_version":1,"profiles":4,"exists":true}`。失败返回非零，不改原文件，也不回显命令正文。
4. 重新打开 P 读取变更。没有文件监听或后台自动覆盖；已有 Run 不因配置编辑重启。UI 保存也写回同一文件，下一次 `check` 可读到更新。

`profiles check FILE` 只校验指定候选文件，不改变 UI 目标；显式文件不存在报错。缺省目标尚不存在时 `profiles check` 返回 `exists:false`、版本 1／0 项，不创建目录或文件。UI 保存前核对已观察库、发布前复核文件内容；外部变更会拒绝提交，错误保留草稿。该检查不宣称跨进程原子 CAS，手工／AI 编辑仍应与其他写入者协调。

UI 实际修改或合并导入后会按现有 TOML 编码器重写格式，注释／排版不保证保留；字段值、ID 和顺序保持。未改变的保存、重复导入、已有版本 1 的打开／升级不会重写原文。

## 已有预置迁移

Alpha 8／9 和当前 main 已使用同一位置、同一版本 1 文件，**原地升级无需转换或导入**，打开不会重写。只在把另一目录的已有版本 1 库集中到当前目标时显式导入：

```powershell
.\asd.cmd profiles path
.\asd.cmd profiles check 'D:\旧安装\data\state\terminal-profiles.toml'
.\asd.cmd profiles import 'D:\旧安装\data\state\terminal-profiles.toml'
.\asd.cmd profiles check
```

- 先保留旧目录／源文件备份，确认目标路径和源校验结果。源为同一目标文件也安全，结果为全部跳过。
- 跨目录源中若有**新条目使用相对 `cwd`**，导入会拒绝，避免悄悄改变目录含义。先制作迁移副本，把这些 cwd 明确改为等价绝对路径，再检查／导入副本；不直接改原始备份。空 cwd 和当前用户 `~` 保持原语义。
- 新目标文件复制源文件全文（含注释／顺序），非覆盖发布。已有目标保留原条目顺序，再按源文件顺序追加新 ID。相同 ID 且全部字段相同只计入 `skipped`；再次导入 `imported:0`，不重复写入或导入。不同 ID 即使同名也保留。
- 相同 ID 不同内容、任一文件无效／未来版本、合并超过 64 项／1 MiB，均整次拒绝，不部分导入。返回错误时原源／目标保留。不要改版本号来强行打开未知格式；本轮没有凭空猜测其他旧格式的转换器。
- 首次发布需文件系统支持非覆盖发布操作；不支持时返回失败，保留源，不以覆盖已有文件的方式降级。可在停用配置写入并备份目标后手工复制已校验版本 1 文件，再 `check`；不要覆盖已有有效库来替代合并。
- JSON 结果包含目标 `path`、`schema_version`、`imported`、`skipped`、`created`。重新打开 P 验证内容、ID、顺序，确认后再由用户决定是否归档旧文件；程序不删除源文件，不创建或操作任何 Session／Run。

无效／不支持的配置加载失败后界面只读并提示；编辑期间文件被改坏时，保存失败保留草稿，重开后只读。请修复原文件或从备份恢复后重新检查，不会自动写成空库、降级版本或回退到另一份隐藏配置。

## 运行边界

- 不会创建额外的操作系统终端窗口。
- 不会向已有 Run 面板注入输入。
- 启动配置只影响新的产品 Tab；保存配置不会自动启动。

删除确认按 `y` 接受，Enter／Esc 默认取消。保存／创建中等待结果，重复 Enter 不会重复创建。配置被外部修改时应关闭面板重新打开后操作；不确定的创建须先检查实际会话再重开 UI。

成功打开会更新最近启动快照；之后管理 `n` 新建可以再次执行同一首条命令。重连已有 Run 不重放。名称／目录／命令分别限制为 256 B／32 KiB／64 KiB，Windows 编码启动参数仍受现有长度上限约束。

[架构决定](adr/0114-terminal-profiles.md) · [布局与焦点决定](adr/0122-profiles-layout-and-feedback.md) · [本轮渲染对照与平台边界](testing/results/2026-12-16-profiles-layout.md)

误加的侧栏 + 已撤除；原生终端标签栏 + 的宿主接入仍未交付，见 [ADR-0121](adr/0121-native-host-plus-session-intent.md)。P 的预置启动行为独立保留。
