# ADR-0123：复用 Profiles 单文件配置与显式去重迁移

2026-12-16，已接受／源码实现。关联 FL-001／FL-003／FL-018、FR-01／FR-03／FR-11，补充 ADR-0114／0122；用户要求集中编辑、明确格式并保护已有预置。

## 核对结果

Alpha 8、Alpha 9 与本轮基线 `a0289a87` 的 `internal/profiles/library.go`、`internal/cli/quick_launch.go` 分别具有相同指纹：已有预置就是 metadata 同目录的 `terminal-profiles.toml`，schema 1，非 SQLite 或多文件记录。没有发现需要猜测转换的另一种历史 Profiles 格式。

## 决定

- 沿用同一文件名、同一数据目录与 schema 1，不改名／搬家、不把已有 ID 当显示名重建。每个选定 state 目录只有一份可编辑库；不是自动合并所有 namespace／安装。UI 与离线命令共用 metadata→绝对 Profiles 路径解析和同一读写器；不改变便携／显式 state／runtime 的既有选择规则。
- 格式继续为 `schema_version` 整数和有序 `[[profiles]]`，字段仅字符串 `id/name/cwd/command`。ID／name 必填，cwd／command 默认空串；列表顺序就是数组顺序。沿用 64 项／1 MiB、UTF-8、严格字段／类型／版本验证。缺失文件是内存空库；无效或未来版本是错误，绝不变成空库覆盖。
- 新增后端初始化之前的 `asd profiles path`、`check [FILE]`、`import FILE`。path 只输出共享文件绝对路径；check 默认检查它，显式 FILE 只检查候选，返回 JSON。默认文件缺失报告 `exists:false`／schema 1／0 项，不创建文件；显式候选缺失报错。`--config` 仍只属于启动模板。
- 既有 schema 1 原地升级是无写入操作。迁移其他 schema 1 库必须显式 import；保留源文件，已有目标条目先保留，再按源顺序追加新 ID。相同 ID 且全部字段相同跳过，重复导入不写；相同 ID 不同内容、源／目标无效、超限均整次拒绝。不同 ID 即使同名也独立保留，不生成替代身份或按名字去重。
- 新目标按源原文复制，使用同目录私有临时文件、sync／重读校验、非覆盖发布，不能覆盖发布间隙出现的新文件。不支持该发布操作的文件系统安全失败，不降级为覆盖。合并与 UI 共用 reviewed whole-document writer，保存前比较已观察库、发布前比较已读取文件字节；未改变的保存保留原文。实际合并／编辑沿原编码器重写，字段值／身份／顺序保留，注释／排版不承诺保留。该 guard 不是跨进程原子 CAS，外部编辑仍需协调写入者。
- 迁移不悄悄重解释 cwd。新增项相对 cwd 只能在相同配置目录导入；跨目录拒绝，要求用户／AI 在迁移副本中明确改成等价绝对路径。空目录、绝对目录和当前用户 `~` 按既有语义保持。不做环境变量替换，不猜其他历史格式。
- UI 加载未来版本显示明确提示并只读；保存失败保留编辑草稿。P 新 Tab、首命令新 shell 启动参数一次执行、重连不重放、终端焦点原生 P 均不变；导入／检查／保存不启动、不停止也不连接任何 Run。launch.toml、最近启动快照、数据库、UI TOML、依赖和 runtime pin 不升级。

## 文档与验证

[使用说明](../TERMINAL_PROFILES.md)记录路径优先级、所有字段类型／默认值、完整示例、TOML／Windows／PowerShell 两层转义、编辑和迁移步骤；[可复制样例](../examples/terminal-profiles.toml)用真实解析器校验。读取配置与执行命令分开，AI 不应把命令正文当应用配置插值。

[实际报告](../testing/results/2026-12-16-profiles-config.md)保存 RED→GREEN、CLI 离线实跑、迁移／读写／UI 回归、最终源码指纹和检查。macOS 本地模拟／真实文件 IO、Windows 交叉构建与尚未执行的 Windows 10 实机分开；未部署 demo 或发布新版本。
