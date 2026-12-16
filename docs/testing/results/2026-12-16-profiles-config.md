# 2026-12-16：Profiles 单文件配置、显式迁移与 UI 读写

## 结果与基线

基线 main `a0289a87`。先核对 Alpha 8、Alpha 9 和基线源码：`internal/profiles/library.go` 三者 SHA256 均为 `7686ca11a021a0a34ebe9d3d17b4b0003fad2db03ef3097604aa5313e4696a8f`，`internal/cli/quick_launch.go` 均为 `c23063d5f92fe357ac1d5104de7c22d111976a2144f2f07e0f5779f11fac8d00`。已有 P 预置已保存于 metadata 同目录 `terminal-profiles.toml`，不是数据库表或每项一文件。

因此按 [ADR-0123](../../adr/0123-single-file-profiles-config.md)复用原位置与 schema 1，原地升级不搬迁、不重写、不重建 ID。UI 与离线路径／校验／导入使用同一解析与读写器，没有引入第二份界面配置或自动扫描所有工作台。新增命令尚未公开发布，未更新 Windows demo。

[完整说明](../../TERMINAL_PROFILES.md)覆盖路径优先级、版本、字段类型／默认值／上限、顺序／身份规则、完整样例、Windows／UNC 路径与命令两层转义、编辑及迁移步骤。[示例文件](../../examples/terminal-profiles.toml)通过真实解析器和精确解码值测试；说明里的完整内联样例也由实际 CLI 校验为 schema 1／4 项。

## 实现与保留合同

- `profiles path` 只输出当前工作台参数对应的绝对文件位置；默认 `check` 读同一份文件，显式 `check FILE` 仅验证候选。命令在后端初始化前分发，无后端、数据库或 GUI 前置；`--config` 仍只属于启动模板。默认缺失文件报告 `exists:false`／版本 1／0 项，不创建文件或目录；显式候选缺失报错。
- `profiles import FILE` 只支持已知的 schema 1。新目标复制已校验源原文，含注释／顺序；同目录临时文件写入、sync／校验后非覆盖发布，竞争出现的目标不被替换。源从不删除或写回。
- 已有目标保留其顺序，再按源顺序追加新 ID。同 ID 全字段相同只计入 skipped；不同 ID 的同名项仍保留。重复导入不写。冲突／任一文件无效或未来版本／合并超限整次拒绝，不部分导入；不猜测其他历史格式。
- 非空相对 cwd 的新增项仅在配置目录相同时可导入；跨目录拒绝，提示在迁移副本中明确改成等价绝对路径。空目录、绝对目录和当前用户 `~` 语义保持，避免“字段文本不变却启动到另一项目”。
- UI 与合并共用 `SaveReviewed`：保存前比较已观察库、发布前复核文件字节。无实际变更保留原文；实际编辑／合并继续使用原 TOML 编码器，保留字段值／ID／顺序，注释／排版不保证保留。这不是跨进程原子 CAS，仍需协调人工／AI／多 UI 写入者。
- 类型、大小写、未知字段、版本、UTF-8、文件类型与大小仍严格校验；读取时复核打开文件身份。未知版本有明确错误，UI 重开后只读，正在编辑的保存失败保留草稿。没有写成空库、自动降级或暗中回退到另一文件。
- P 在管理模式新建一个产品 Tab；终端焦点 P 原生输入、首命令仅通过新 shell 参数执行一次、重连不重放均保持。配置导入／保存不启动、停止或连接 Run。SQLite、UI TOML、launch.toml、依赖与终端 runtime pin 不升级。

## RED → GREEN 与实际回归

先运行新离线命令回归，实际失败为 `unknown command "profiles"`；迁移骨架实际失败为 `profile import not implemented`。接入共享路径／命令、实现严格读写和显式导入后通过。关键 RED 原文与最终检查分开保存，见[证据索引](2026-12-16-profiles-config-evidence/index.json)。

真实临时文件回归覆盖：新目标原文复制、源不变、原 ID／命令／名称／顺序保持、追加顺序、重复导入零写入、同名不同 ID、先遇新项后遇冲突仍不部分导入、无效源／目标／未来版本／未知字段／重复 ID／错误类型／非法 UTF-8、缺失源、合并超过 64 项、相对 cwd、同文件导入、并发首次非覆盖发布、临时文件清理、review 过期、未改保存保留注释、空库保存后新增、可选字段与 Windows 混合引号往返。

UI 模型实际完成“导入→P 重开→编辑保存→读回同文件→手工编辑→P 重开”，精确核对字段、ID、顺序，Start 计数为 0；外部改成未来版本后保存拒绝且保留草稿，重开只读、无光标，按键不启动也不覆盖文件。既有 Profiles／确认 Enter／首命令／不重放回归沿用，未缩短断言或延长截止。

## 编译后二进制的离线操作

[实际 CLI 回执](2026-12-16-profiles-config-evidence/offline-demo.json)由本轮 macOS 二进制执行，不是模拟命令返回；后端路径刻意指向不存在文件，数据位于全新临时目录：

1. path 返回预期目标，目录不存在；默认 check 返回 exists:false，仍不创建目录。
2. 校验完整 Windows 示例为 4 项；首次 import 返回 imported:4／created:true。
3. 重复 import 返回 imported:0／skipped:4／created:false；源与目标字节 SHA256 相同。
4. 手工把本测试目标设为 schema 99，check 与 import 均返回非零；目标及源原文保留。
5. 无后端 runtime／metadata.sqlite3 创建；临时测试状态结束后删除。Windows 路径在这里是配置数据，不是 Windows 文件系统／PowerShell 执行证据。

## 最终本地检查

| 检查 | 结果 |
| --- | --- |
| 定向 Profiles／迁移／读写／UI／示例 | 47 顶层／82 含子测试 pass，1 项 opt-in 渲染导出 skip，0 fail |
| 最终 `go test ./... -count=1` | exit 0；1421 顶层／3253 含子测试 pass，191 顶层／248 含子测试 skip，0 fail；27 测试 package pass／6 无测试 package |
| 最终 `go test -race ./... -count=1` | exit 0；同为 1421／3253 pass、191／248 skip，0 fail，无 Go race 报告 |
| `go vet ./...`／`go mod verify` | exit 0；all modules verified |
| Windows amd64 CLI／profiles／UI 测试程序交叉构建 | 全部 exit 0；只构建，未在 Windows 执行 |
| source limits／catalog `check --generated`／diff check | exit 0；所有产品源文件 ≤500 行，339 设计用例仍 designed/not_run |

Go 1.27.4，固定依赖未更新。首次完整普通／race 已通过；复核后给上限测试补齐 fixture 写入错误检查，再对最终源码完整复验，不叠加重复运行数。[源码指纹](2026-12-16-profiles-config-evidence/source-fingerprints.json)与最终检查起点一致，原始日志／压缩日志摘要见索引。

## 边界与委派

未操作用户真实配置或会话，未执行真实 Agent 命令，未发布、推送或部署 demo。用户已确认 Windows 实机不可用，本轮没有 Windows 10／便携宿主／PowerShell 或目标文件系统实测；交叉构建、配置字符串往返与 macOS 文件 IO 不替代它们。首次导入的非覆盖发布在不支持该文件操作的文件系统上安全失败，源保留，不用覆盖降级；手工迁移须先备份并检查目标。既有终端生存、真实 CLI、长期资源与宿主 + 接入门槛不提升。

CodexSaver 的示例 work packet 与独立只读入口复核请求未返回可用结果，停止等待；备用 CLI 所配置 worker 为 `deepseek-v4-pro`，请求结束后路由结果是 failed／`Failed to parse deepseek response (JSONDecodeError)`，并无可用补丁或 worker 检查。采纳补丁 0；配置迁移、最终样例／说明、复核与全部检查由 Codex 完成，不把传输完成视为 worker 成功，也不声称测得成本节省。
