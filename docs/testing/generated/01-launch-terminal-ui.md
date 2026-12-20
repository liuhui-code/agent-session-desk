# 启动、终端、UI、焦点与 Windows

> 从 [JSON 源](../cases/01-launch-terminal-ui.json) 自动生成。请修改源并运行 `python tools/test_catalog.py render`。

**全部为测试设计，当前未执行产品或 Windows 测试。** ready 仅表示预期依据明确。

[总索引](../CASE_INDEX.md) · [覆盖表](../COVERAGE.md) · [字段约定](../CASE_FORMAT.md)

| ID | 场景 | 优先级 | 阶段 | 规范状态 |
| --- | --- | --- | --- | --- |
| [TC-LCH-001](#tc-lch-001) | 绝对路径启动通用 exe，不要求品牌注册或专用协议 | P0 | M0 | 依据明确 |
| [TC-LCH-002](#tc-lch-002) | 空格与中文路径保持完整 | P0 | M0 | 依据明确 |
| [TC-LCH-003](#tc-lch-003) | argv 数组的空参数、空格、引号与末尾反斜杠 | P0 | M0 | 依据明确 |
| [TC-LCH-004](#tc-lch-004) | 单行启动命令的解析规则与歧义错误 | P1 | M0 | 待决策 |
| [TC-LCH-005](#tc-lch-005) | 直接启动模式中的 shell 元字符保持字面参数 | P0 | M0 | 依据明确 |
| [TC-LCH-006](#tc-lch-006) | 显式 shell 模式只在用户选择时解释 shell 语法 | P1 | M0 | 待决策 |
| [TC-LCH-007](#tc-lch-007) | 脚本入口的启动器与参数边界 | P1 | M0 | 待决策 |
| [TC-LCH-008](#tc-lch-008) | 命令别名不能被误当成全局 executable | P1 | M0 | 待决策 |
| [TC-LCH-009](#tc-lch-009) | PATH 查找遵循目标环境并可核对入口 | P1 | M0 | 依据明确 |
| [TC-LCH-010](#tc-lch-010) | 环境变量仅作用于目标子进程 | P0 | M1 | 依据明确 |
| [TC-LCH-011](#tc-lch-011) | 环境的空值、删除和大小写冲突处理 | P1 | M1 | 待决策 |
| [TC-LCH-012](#tc-lch-012) | 无效 executable 不产生伪运行会话 | P0 | M0 | 依据明确 |
| [TC-LCH-013](#tc-lch-013) | 工作目录不存在、为文件或无法访问 | P0 | M0 | 依据明确 |
| [TC-LCH-014](#tc-lch-014) | 创建前验证后 executable 或 cwd 被移除 | P0 | M1 | 依据明确 |
| [TC-LCH-015](#tc-lch-015) | 启动访问被拒绝时保留明确错误 | P1 | M0 | 依据明确 |
| [TC-LCH-016](#tc-lch-016) | 超过支持范围的路径或命令长度 | P1 | M0 | 待决策 |
| [TC-LCH-017](#tc-lch-017) | 未提交的新建表单取消不启动进程 | P1 | M1 | 依据明确 |
| [TC-LCH-018](#tc-lch-018) | 启动期间重复提交不会产生隐藏重复 Run | P1 | M1 | 待决策 |
| [TC-LCH-019](#tc-lch-019) | 启动后立即退出的真实状态 | P0 | M1 | 依据明确 |
| [TC-LCH-020](#tc-lch-020) | 慢启动与尚未就绪不等同于启动失败或 ready | P1 | M1 | 待决策 |
| [TC-LCH-021](#tc-lch-021) | 配置保存重载不改变参数边界 | P1 | M1 | 依据明确 |
| [TC-LCH-022](#tc-lch-022) | 真实自定义 agent 最小启动闭环 | P0 | M0 | 待决策 |
| [TC-LCH-023](#tc-lch-023) | 执行目标与 cwd 配置保持分别处理 | P1 | M1 | 依据明确 |
| [TC-LCH-024](#tc-lch-024) | 空入口或只含空白的配置被拒绝 | P1 | M0 | 依据明确 |
| [TC-TRM-001](#tc-trm-001) | 显式辅助全屏 attach 再 detach 的基本闭环 | P0 | M0 | 依据明确 |
| [TC-TRM-002](#tc-trm-002) | 正常离开 attach 后终端模式恢复 | P0 | M0 | 依据明确 |
| [TC-TRM-003](#tc-trm-003) | attach 客户端异常退出恢复管理器 | P0 | M0 | 依据明确 |
| [TC-TRM-004](#tc-trm-004) | 目标在 attach 建立前退出 | P0 | M0 | 依据明确 |
| [TC-TRM-005](#tc-trm-005) | ASCII、中文及组合字符输入保真 | P0 | M0 | 依据明确 |
| [TC-TRM-006](#tc-trm-006) | 中文输入法候选确认与取消 | P0 | M0 | 依据明确 |
| [TC-TRM-007](#tc-trm-007) | 多行粘贴与显式提交边界 | P0 | M0 | 依据明确 |
| [TC-TRM-008](#tc-trm-008) | 不支持 bracketed paste 的目标降级 | P1 | M0 | 待决策 |
| [TC-TRM-009](#tc-trm-009) | CRLF、LF 与尾部换行按输入合同处理 | P1 | M0 | 待决策 |
| [TC-TRM-010](#tc-trm-010) | 长粘贴跨缓冲分块仍完整 | P1 | M0 | 待决策 |
| [TC-TRM-011](#tc-trm-011) | 颜色、光标定位与擦除序列 | P1 | M0 | 依据明确 |
| [TC-TRM-012](#tc-trm-012) | UTF-8 与 ANSI 序列跨读取块 | P1 | M0 | 依据明确 |
| [TC-TRM-013](#tc-trm-013) | alternate screen 进入退出与历史区分 | P1 | M0 | 依据明确 |
| [TC-TRM-014](#tc-trm-014) | 窗口缩放连续传递且最终尺寸正确 | P0 | M0 | 依据明确 |
| [TC-TRM-015](#tc-trm-015) | 被动预览不得改变活跃 attach 尺寸 | P0 | M2 | 依据明确 |
| [TC-TRM-016](#tc-trm-016) | 单行超过终端宽度的显示与滚动 | P1 | M0 | 依据明确 |
| [TC-TRM-017](#tc-trm-017) | Ctrl+C 只作用于当前终端目标 | P0 | M1 | 依据明确 |
| [TC-TRM-018](#tc-trm-018) | 方向键、Tab、Enter 与功能键无双重消费 | P0 | M0 | 依据明确 |
| [TC-TRM-019](#tc-trm-019) | 终端查询响应不会被当作用户命令 | P0 | M0 | 依据明确 |
| [TC-TRM-020](#tc-trm-020) | 鼠标与滚轮按当前模式处理 | P1 | M0 | 待决策 |
| [TC-TRM-021](#tc-trm-021) | 异常字节与未结束控制序列不会破坏管理器 | P1 | M0 | 依据明确 |
| [TC-TRM-022](#tc-trm-022) | 被动预览中的控制序列不会越权改变宿主 | P1 | M3 | 待决策 |
| [TC-UI-001](#tc-ui-001) | 英文石墨灰逻辑 Tab 工作区、侧栏和快捷栏 | P1 | M0 | 依据明确 |
| [TC-UI-002](#tc-ui-002) | 空列表的引导与 Enter 边界 | P1 | M0 | 依据明确 |
| [TC-UI-003](#tc-ui-003) | 长名称与 CJK 列宽不遮挡关键状态 | P1 | M2 | 依据明确 |
| [TC-UI-004](#tc-ui-004) | 窄窗口与最小布局退化 | P1 | M0 | 待决策 |
| [TC-UI-005](#tc-ui-005) | 对话框验证错误保留用户上下文 | P1 | M1 | 依据明确 |
| [TC-UI-006](#tc-ui-006) | 状态含义不只依赖颜色 | P1 | M2 | 依据明确 |
| [TC-UI-007](#tc-ui-007) | 预览只更新当前选择的会话 | P0 | M2 | 依据明确 |
| [TC-UI-008](#tc-ui-008) | 预览读取失败时管理操作仍可用 | P1 | M2 | 依据明确 |
| [TC-UI-009](#tc-ui-009) | Charm v2 键盘事件适配无重复动作 | P0 | M0 | 依据明确 |
| [TC-UI-010](#tc-ui-010) | Charm v2 View 与布局尺寸回归 | P1 | M0 | 依据明确 |
| [TC-UI-011](#tc-ui-011) | Charm v2 配套组件的粘贴与颜色回归 | P1 | M0 | 依据明确 |
| [TC-UI-012](#tc-ui-012) | 真实运行视觉验收及来源可追溯 | P1 | M0 | 依据明确 |
| [TC-FOC-001](#tc-foc-001) | 管理器表单输入不泄漏给 agent | P0 | M1 | 依据明确 |
| [TC-FOC-002](#tc-foc-002) | attach 输入不同时触发管理命令 | P0 | M1 | 依据明确 |
| [TC-FOC-003](#tc-foc-003) | 跨会话草稿各自保留且目标不串用 | P0 | M2 | 依据明确 |
| [TC-FOC-004](#tc-foc-004) | 管理器草稿不覆盖子终端未提交输入 | P0 | M2 | 依据明确 |
| [TC-FOC-005](#tc-foc-005) | 焦点切换边界上的单个按键不重复或错投 | P0 | M1 | 待决策 |
| [TC-FOC-006](#tc-foc-006) | 弹窗确认与取消只完成一次动作 | P1 | M1 | 待决策 |
| [TC-FOC-007](#tc-foc-007) | 失去外部窗口焦点后无幽灵重复输入 | P0 | M1 | 依据明确 |
| [TC-FOC-008](#tc-foc-008) | 输入法切换不触发全局会话动作 | P0 | M0 | 依据明确 |
| [TC-FOC-009](#tc-foc-009) | 快捷键帮助与实际配置一致 | P1 | M1 | 待决策 |
| [TC-FOC-010](#tc-foc-010) | 草稿正在编辑时目标 Run 改变 | P0 | M3 | 待决策 |
| [TC-FOC-011](#tc-foc-011) | resize 期间表单光标与输入焦点保持一致 | P1 | M1 | 依据明确 |
| [TC-FOC-012](#tc-foc-012) | 多行编辑键不意外当作发送确认 | P0 | M3 | 待决策 |
| [TC-WIN-001](#tc-win-001) | 未安装 WSL 的原生 Windows 最小路径 | P0 | M0 | 依据明确 |
| [TC-WIN-002](#tc-win-002) | Windows 构建、CPU 架构与终端版本支持矩阵 | P1 | M4 | 待决策 |
| [TC-WIN-003](#tc-win-003) | 终端字体、缩放与语言环境组合 | P1 | M0 | 待决策 |
| [TC-WIN-004](#tc-win-004) | psmux 缺失、版本不匹配与不可执行 | P0 | M0 | 依据明确 |
| [TC-WIN-005](#tc-win-005) | 正式 psmux 与同版本字符串开发构建可区分 | P1 | M0 | 依据明确 |
| [TC-WIN-006](#tc-win-006) | 产品私有后台配置不污染用户环境 | P0 | M0 | 依据明确 |
| [TC-WIN-007](#tc-win-007) | Windows 用户名与产品数据目录含空格/中文 | P0 | M0 | 依据明确 |
| [TC-WIN-008](#tc-win-008) | 锁屏、休眠唤醒与时间变化后的终端恢复 | P1 | M2 | 依据明确 |

### TC-LCH-001

**绝对路径启动通用 exe，不要求品牌注册或专用协议**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0039](../../adr/0039-launch-dialog-environment-overrides.md)、[ADR-0090](../../adr/0090-simple-session-creation-and-chronological-defaults.md)、[ADR-0092](../../adr/0092-direct-command-arguments-and-windows-batch-entry.md)、[ADR-0099](../../adr/0099-interactive-navigation-resize-and-host-zoom.md)、[ADR-0106](../../adr/0106-new-terminal-first-command.md)、[ADR-0114](../../adr/0114-terminal-profiles.md)、[ADR-0115](../../adr/0115-sidebar-add-session-button.md)、[ADR-0118](../../adr/0118-confirmation-enter-input-ownership.md)、[ADR-0119](../../adr/0119-shell-reader-initialization-rollback.md)、[ADR-0121](../../adr/0121-native-host-plus-session-intent.md)、[ADR-0122](../../adr/0122-profiles-layout-and-feedback.md)、[ADR-0123](../../adr/0123-single-file-profiles-config.md)、[ADR-0126](../../adr/0126-shell-reader-nullable-signature.md)、[ADR-0127](../../adr/0127-shell-reader-health-and-tab-fallback.md)、[ADR-0130](../../adr/0130-powershell-51-native-completion.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：functional
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。
- FX-ECHO 为原生 Windows exe，未实现任何 agent 专用协议。

#### 操作步骤

1. 通过 CLI 或 launch.toml 设置 FX-ECHO 的 exe 绝对路径、两个已知参数、cwd 与一项合成环境变量，提交一次。
2. 进入所建会话，读取 fixture 启动快照并发送标记输入。
3. UI 新建只在名称与可选首条命令两字段及按钮间导航；比较留空默认、普通交互终端中的命令成功／不存在／非零返回／抛错／语法错误、单引号／变量／管道／内置cd、tab_N 编号、取消及不确定结果；缩放并往返主题与颜色能力。确认首条命令后仍可输入，重连／重开视图不重放；配置／CLI 结构化参数不二次拆分。
4. Delete 并确认删除中间的 tab_2 后，通过 Quick New／编辑表单及 UI 重开核对复用最小空号；tab_1/tab_3 与稳定 Session/Run 身份保持。
5. 管理 P 打开预置配置，Ctrl+N 创建名称／目录／首条命令，Ctrl+S 保存后关闭重开；名称过滤、方向选择、Enter 与鼠标打开新 Tab。覆盖 Ctrl+E 编辑、Delete 默认取消／y 删除、外部修改冲突、损坏配置、重复提交、窄低屏与原 Run 草稿。
6. 按 ADR-0121，确认不存在误加的侧栏 + 或其鼠标热区；待原生宿主适配后，通过终端 Tab 栏原有 + 打开现有 Session 表单，取消不启动，确认后只加入列表。不得用新增控件或临时终端 Tab 代替；P 预置保持。宿主接入尚未实现，不能标为通过。内部 listOnly 回执、重复提交与不重放合同单独验证。
7. 在 N／P 的 Enter 确认及 + 创建后的列表 Enter 打开前后，以受控异步回执注入确认键的显式重复事件；分别观察无操作、刷新、resize、原 Run 重连，再明确发送正文与一次 Enter。单独对照终端原生 Enter 长按和不报告 release 的新 Enter。
8. 普通 PowerShell 使用系统旧 PSReadLine，分别留空／填写一次首命令，经 +／n／N 创建；启动后完全不输入，比较原后端默认 prompt 与外层绘制、计数输入调用。另用部分导入后失败的合成模块验证原读行函数存在／不存在的回退；明确输入、原 Run 重连后再输入。
9. 使用同一合成预置库，在120×32、80×24、63×20、49×12、40×12、28×12及12×4、2×1对照改前改后的实际Profiles View。覆盖长中文名称、长目录／命令、搜索光标、最后一行选择、新建／编辑各字段和Save焦点、失败反馈、主题切换及Unicode中间光标。纯键盘Tab／Shift+Tab／Enter／Ctrl+S／Esc操作，并点击按钮边界与说明留白。
10. 在 Profiles 编辑字段分别注入宿主粘贴正文和 Windows Ctrl+V 键，覆盖中间光标、Unicode、多行／超限和剪贴板读取失败；将读取结果延迟到切换字段、重开编辑器、缩小隐藏或收到宿主粘贴之后。
11. 按ADR-0123，在无后端环境使用同一exe／参数执行profiles path、check [FILE]、import FILE；以旧schema 1库重复导入并手工编辑、P重开、UI保存，再读同一文件。覆盖相同ID相同内容／冲突、同名不同ID、顺序、未知版本／类型／字段、损坏或缺失源、合并超限、并发新目标发布、跨目录相对cwd及完整Windows转义样例。
12. 用固定 PSReadLine 实际程序集严格匹配 ReadLine 的 Nullable[bool] 参数。分别验证 Windows PowerShell 5.1 当前加载兼容读行器、允许加载固定包及 Restricted／包不可用的原生输入。可预测路径检查 History、行内样式和右箭头；旧读行器验证候选菜单或顺序补全。通过与工作区一致的 Tab 键事件确认编辑行候选、接受后无执行、明确 Enter 只执行一次，原 Run 重连后仍可补全，覆盖禁用与首命令不重放。

#### 预期与不变量

- fixture 报告的 executable、argv、cwd 与合成环境值匹配配置；只产生一个对应的 agent Run。
- 无品牌注册、账号或 ACP 前置要求；终端输入到达该 Run。
- 只有明确创建才提交一次；常规UI新建将第二字段作为普通shell启动后执行的首条命令，沿用默认目录／环境，不把命令预先解析／查找为终端主程序。shell显示命令与语法错误，失败后保留交互终端；显式exit仍遵从shell。命令内单引号／变量／管道等按shell语义执行，Windows preset变量／目录在同一PowerShell中保持；空白沿默认配置。最近成功启动快照保存shell及启动参数，n创建新Run可再次执行；重连原Run不重放。恢复中心未编辑的原快照与配置／CLI保留原结构化合同。原平台传输、身份及不确定结果守卫保持；单行／长度限制在创建前拒绝且不回显正文。两字段及按钮均可导航，窄低屏保留输入／光标，不改变tokens；合成服务不冒充实际子进程或真实Agent结果。
- 自动名称只避开当前 scoped 列表占用，不继续历史累计高水位；不重命名已有会话、不把名字当终端目标，不承诺跨客户端名称租约。
- 保存／删除只操作 scoped terminal-profiles.toml，不启动或改已有 Run、作者 launch.toml；选择后仅新建一个产品 Tab，以普通 shell 启动参数执行首条命令，空命令普通 shell。显式目录优先于组／默认模板，环境来自默认模板；外部变更拒绝保存／启动，创建不确定时不重试，28×12 以下或选中行不可见时不启动。终端焦点 P 保持原生输入。
- 误加侧栏 + 已撤除，原区域点击不打开表单，提醒仍可点击；原生宿主 + 必须在创建终端前处理 ASD 新建 Session 意图，确认只 Start 一次且不追加独立 Tab／窗口。此宿主端行为尚未实现，模型调用不能代替实际点击验证。
- 确认键的显式 repeat 事件不跨导航／异步创建归属进入终端或连接缓冲；正常终端自身的 Enter 重复和新的明确 Enter 保持。被动观察和原 Run 重连不发送正文／Enter／初始化，首条命令只在新 shell 启动时一次执行。缺少 repeat/release 信息的宿主不猜抬键或按时间吞输入；原生无操作提示符增长必须独立记录，不将模型通过当成未知现场复现。
- 补全导入／桥接失败必须撤销半安装全局读行函数并恢复原模块清单版本、导出命令及原输入；无操作不新增 prompt、不转发输入，首命令仅一次且重连不重放。明确输入正常到达；支持的环境仍使用真实新 reader，旧环境明确记录原模块回退，不能用自定义 prompt／有首命令的计数替代空首命令默认 prompt 对照。Windows Server／ConPTY 不替代 Windows 10 实体宿主验收，Restricted 信任阻塞独立记录。
- 按ADR-0122，搜索文字和光标同一物理行；标题、当前选中行、详情、操作与快捷键不重叠。长列表详情标省略号，字段全文／逻辑位置不变；窄窗完整标签与输入成对滚动，保存始终可见且仅实际按钮热区可提交。字段Enter只前进，Save上的Enter或Ctrl+S保存；校验聚焦首个无效字段，I/O失败保留草稿，取消保留原过滤／选择，移除中与成功使用正确反馈。损坏库只读，空状态不可启动；小于28×12仅提示调整尺寸，放大恢复草稿，无隐形输入或提交。主题变化不残留旧输入样式。记录真实Windows宿主／字体／缩放与IME结果，本地投影和交叉构建不得替代实机。P、新Tab、首命令一次及重连不重放保持。
- 两种粘贴来源只在活动编辑字段的光标处写入单行草稿，拒绝多行和超限文本，延迟的旧结果不能插入其他字段或编辑器。粘贴不保存预置、不启动 Run、不向终端发送输入。分别记录事件注入和 Windows Terminal 实际按键结果。
- Profiles唯一编辑源仍为metadata同目录的terminal-profiles.toml，schema 1不升级；UI与离线命令同一路径与存储，不初始化后端或数据库。既有库升级不重写，新目标原文复制，已有目标保留原顺序后追加新ID；同ID同内容跳过，重复导入不写，冲突或任一配置无效／未来版本整次拒绝，不部分导入或覆盖原文件。缺失源不变空库；跨目录新相对cwd拒绝，不更改路径含义。字段值、ID、顺序保留，首次发布不覆盖新出现的目标；支持范围与多写者CAS限制明确。手工修改后P重开可见，UI写回同文件；错误保留草稿，未来版本重开只读。检查／导入／保存零Run启动或输入，P新Tab／首命令一次／重连不重放保持；Windows仅构建不得冒充实测。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-LCH-002

**空格与中文路径保持完整**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：functional、boundary、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 把 fixture 和工作目录分别放入参数矩阵指定的临时路径；每组创建一个会话。
2. 核对实际映像路径、cwd 与启动错误；读取一条 echo。

#### 预期与不变量

- 含空格或中文路径不会被按空格拆分，不会启动同名前缀的其他程序。
- 路径按原意传给子进程，错误也能定位到实际字段。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- 路径形状：`["D:/ASD Test/agent.exe", "D:/临时 项目/代理.exe", "D:/试验/混合 path/agent.exe"]`


### TC-LCH-003

**argv 数组的空参数、空格、引号与末尾反斜杠**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：boundary、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 通过结构化参数配置分别传入参数矩阵，启动 FX-ECHO。
2. 逐个比较 fixture 实际收到的参数数量、顺序、长度和字符。

#### 预期与不变量

- 空字符串不丢失，带空格参数不拆成多项，字面引号与末尾反斜杠不多转义或被截断。
- 实际 argv 与输入数组一致；不能以展示出来的命令字符串代替 argv 证据。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- 参数数组样本：`[["", "a b", "中文"], ["quote\"inside", "D:\\dir\\", "x\\\\y"], ["--name=hello world", "--", "-literal"]]`


### TC-LCH-004

**单行启动命令的解析规则与歧义错误**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：boundary、negative
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-004](../../DECISIONS.md)、[O-009](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 按待确认的单行命令语法输入带引号的 exe 路径和多参数；核对解析预览。
2. 分别输入未闭合引号、仅空白、歧义反斜杠组合并提交。

#### 预期与不变量

- 合法输入映射到已定义的 executable/args；歧义或非法输入给出可定位错误，不能静默改变参数。
- 错误路径不启动部分命令，不执行意外 shell 语句。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

说明：需先固定单行命令语法与显式 shell 模式的分界；本用例不指定必须采用某种解析库。


### TC-LCH-005

**直接启动模式中的 shell 元字符保持字面参数**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：security、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 准备只会在被误执行时写入临时 sentinel 的无害命令文本，将其作为 FX-ECHO 普通 argv 值。
2. 分别输入参数矩阵后启动，检查 argv 与 sentinel 文件是否出现。

#### 预期与不变量

- 直接模式将文本传给 fixture，不把参数中的元字符当作管理器 shell 语法执行。
- sentinel 不出现；fixture 收到完整字面文本，未发生其他进程的意外启动。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- 字面参数：`["a&b", "x|y", "%ASD_SENTINEL%", "$ASD_SENTINEL", "$(synthetic_marker)", "a;b", ">marker.txt"]`


### TC-LCH-006

**显式 shell 模式只在用户选择时解释 shell 语法**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0014](../../adr/0014-upstream-ui-tabs-and-general-terminals.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：functional、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-004](../../DECISIONS.md)、[O-009](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在已批准的 shell 配置下创建只使用临时测试文件的管道或变量展开命令。
2. 再把相同文本以直接 executable/args 模式运行，比较两次结果。
3. 在普通交互 shell Tab 中连续执行两个合成命令，每次返回提示符后再次输入；不启动 agent。

#### 预期与不变量

- 显式 shell 模式按所选 shell 的已记录规则执行；直接模式保持参数边界或给出明确无效入口错误。
- 两种模式在配置和错误信息中可辨认，不通过自动猜测悄悄切换模式。
- 普通 shell 无需 agent 协议或管理器聊天框，终端原生输入可用；命令返回提示符后仍是同一 Session/Run，不显示未经证实的 agent 工作状态。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- shell 候选：`["PowerShell 7", "Windows PowerShell", "cmd.exe"]`

说明：具体支持哪些 shell 及启动参数待定；不将全部候选都计为已支持。


### TC-LCH-007

**脚本入口的启动器与参数边界**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：compatibility、boundary、negative
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-004](../../DECISIONS.md)、[O-005](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 按支持矩阵逐一配置 .ps1、.cmd、.bat fixture，每个脚本将 argv/cwd 写入测试观察文件。
2. 传入中文、空参数和带引号值；同时测试脚本路径含空格。

#### 预期与不变量

- 已声明支持的入口通过正确启动器运行，参数保真；不支持的组合明确报错。
- 执行策略或宿主不可用时给出真实原因，不将失败包装为运行成功。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- 入口类型：`[".ps1", ".cmd", ".bat"]`


### TC-LCH-008

**命令别名不能被误当成全局 executable**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：negative、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-004](../../DECISIONS.md)、[O-009](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 准备同名 executable 与合成 shell 别名，但将它们的输出标记区分
2. 直接模式按声明的 executable/PATH 规则解析；显式 shell 模式在受控 shell 初始化中解析别名
3. 分别移除可执行入口或别名，使所请求的解析模式失败并观察是否偷偷改换模式

#### 预期与不变量

- 直接模式可按明确 PATH 规则执行同名 exe，并不因为存在 shell 别名而被判错误
- 显式 shell 模式按其作用域/初始化合同解析别名；请求的解析方式失败时明确报错，不静默切换模式
- 实际入口、模式与参数可核对；不得假定父 shell 的临时别名自动继承到子 shell

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-LCH-009

**PATH 查找遵循目标环境并可核对入口**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：functional、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。
- 环境继承与 profile 覆盖规则已有明确实现约定。

#### 操作步骤

1. 在两个临时目录放置同名、不同标记的 FX-ECHO，配置有明确先后顺序的 PATH。
2. 以短名称启动，交换 PATH 顺序后再次创建新的会话。

#### 预期与不变量

- 每次启动对应已声明 PATH 规则下的入口，fixture 标记与解析路径吻合。
- 已运行会话不受后续配置修改影响；诊断可识别实际选中的程序。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-LCH-010

**环境变量仅作用于目标子进程**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0039](../../adr/0039-launch-dialog-environment-overrides.md)
- 优先级 / 阶段 / 层次：P0 / M1 / windows_e2e
- 类型：functional、concurrency、security
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 并行建立 A/B 两个配置，给同名合成环境变量赋不同值。
2. 读取两个 fixture 环境快照，再在外层终端读取该变量。
3. 新建表单用合成敏感值及非法 JSON／KEY／NUL；模拟带覆盖的后端 stderr 回显和已创建但结果不确定，核对字段定位、错误摘要、取消重开及原 Session/Run。

#### 预期与不变量

- A 与 B 分别得到自己的值，不串用；外层进程和用户全局环境未被修改。
- 配置中的合成敏感值不在默认列表或错误摘要中明文展开。
- 原环境、模板和 UI 偏好不修改，取消／重开不记忆覆盖。校验前拒绝无效请求；有覆盖的启动错误不展示原始后端内容，已知应用错误前缀只映射静态字段提示。已产生 Session/Run 时仍保留身份且不重试，不把此 UI 隐藏规则说成加密或整个 CLI 后端的通用脱敏。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-LCH-011

**环境的空值、删除和大小写冲突处理**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M1 / windows_e2e
- 类型：boundary、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-004](../../DECISIONS.md)、[O-008](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 按待定环境合并规则测试空值、继承值覆盖、显式删除、仅大小写不同的同名键。
2. 启动 FX-ECHO，比较环境集合与保存后重载的配置。

#### 预期与不变量

- 每个分支符合已记录的合并规则，不能随机取值或因序列化改变语义。
- 未决定的冲突行为不能作为已通过；无效配置给出字段级错误。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- 环境边界：`["空字符串", "从父环境继承", "明确移除", "Asd_Value 与 ASD_VALUE 同时出现"]`


### TC-LCH-012

**无效 executable 不产生伪运行会话**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)、[FR-12](../COVERAGE.md#fr-12)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：negative、recovery
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)、[FX-PROCESS](../FIXTURES_AND_FAULTS.md#fx-process)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 分别提交不存在的路径、目录路径和非可执行数据文件。
2. 核对界面错误、实际子进程及会话记录，再使用合法命令重试。

#### 预期与不变量

- 失败原因关联入口字段，未出现可输入的伪存活 agent；残留后台对象按失败清理规则处理。
- 修正后能重新创建；失败记录不会被当作成功 Run 复用。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- 坏入口：`["不存在", "目录", "非可执行数据文件"]`


### TC-LCH-013

**工作目录不存在、为文件或无法访问**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)、[FR-12](../COVERAGE.md#fr-12)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：negative、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 使用不存在目录、普通文件路径、测试账户无访问权限目录作为 cwd 创建会话。
2. 观察错误并确认 fixture 是否实际启动；纠正目录后重试。

#### 预期与不变量

- 无效 cwd 不静默退回用户主目录、仓库根目录或管理器目录。
- 失败可定位且不伪报正常运行；纠正后实际 cwd 匹配。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- cwd 失败：`["不存在", "文件", "拒绝访问"]`


### TC-LCH-014

**创建前验证后 executable 或 cwd 被移除**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)、[FR-12](../COVERAGE.md#fr-12)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M1 / windows_e2e
- 类型：concurrency、negative、recovery
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)、[FX-FAULT](../FIXTURES_AND_FAULTS.md#fx-fault)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在验证配置与实际创建子进程之间设置故障屏障。
2. 分别删除测试 exe 或移动 cwd，释放屏障后观察创建结果。

#### 预期与不变量

- 以真实创建结果为准显示失败，不因前置验证成功就标为运行中。
- 不自动查找另一个同名程序或换目录启动；能清理已创建但未成功绑定的后台对象。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-LCH-015

**启动访问被拒绝时保留明确错误**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)、[FR-12](../COVERAGE.md#fr-12)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：negative、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 使用隔离测试账户和只影响 fixture 的拒绝执行条件启动。
2. 记录底层错误与 UI 描述，解除测试条件后再次启动。

#### 预期与不变量

- 错误能区分访问失败与命令不存在，不自动提权或重试到其他入口。
- 其他会话保持可用，解除条件后能正常启动。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

说明：使用可回滚的测试 ACL/账户条件，不修改用户安全策略。


### TC-LCH-016

**超过支持范围的路径或命令长度**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：boundary、negative
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-004](../../DECISIONS.md)、[O-005](../../DECISIONS.md)、[O-009](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 明确本版本支持的路径与 argv 边界 B_LAUNCH_PATH、B_LAUNCH_ARGV 后，分别生成边界前、边界、边界后样本。
2. 逐项提交并比对 fixture 的完整输入或明确拒绝结果。

#### 预期与不变量

- 支持范围内不截断路径或参数；超出范围明确拒绝，不能启动被截断后指向的程序。
- 不会仅因错误而崩溃或留下可误操作的 Run；边界尚未确定时记录为阻塞。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- 长度点：`["B_LAUNCH_PATH-1", "B_LAUNCH_PATH", "B_LAUNCH_PATH+1", "B_LAUNCH_ARGV-1", "B_LAUNCH_ARGV", "B_LAUNCH_ARGV+1"]`


### TC-LCH-017

**未提交的新建表单取消不启动进程**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0037](../../adr/0037-directory-pickers-and-bounded-recents.md)、[ADR-0039](../../adr/0039-launch-dialog-environment-overrides.md)
- 优先级 / 阶段 / 层次：P1 / M1 / windows_e2e
- 类型：functional、negative、usability
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 填写有效命令与参数，取消表单或使用已定义的关闭动作。
2. 回到列表检查新会话与进程树，再重新打开表单。
3. 打开目录建议并在自定义／已有项间浏览、采纳、隐藏后取消；阻塞目录扫描或缓存写入，核对取消不启动、旧结果不注入原终端。
4. 输入环境草稿后尝试超限／多行粘贴，再取消并重开；核对已接受草稿未被拒绝输入改变，重开为空。

#### 预期与不变量

- 没有提交动作就不创建 agent Run；取消不会改动其他运行会话。
- 草稿保留或清空符合已记录的表单规则，不被错误当作已启动项。
- 目录浏览、采纳或取消都不创建 Run；只有明确成功启动写最近目录，失败／不确定结果不写；提示缓存错误不能把已启动改成失败或自动重试。
- Env 沿单行／64 KiB 字段上限；拒绝或取消均不启动、不写模板／偏好，也不记忆上次环境值。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-LCH-018

**启动期间重复提交不会产生隐藏重复 Run**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)、[FR-12](../COVERAGE.md#fr-12)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M1 / windows_e2e
- 类型：concurrency、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-009](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)、[FX-FAULT](../FIXTURES_AND_FAULTS.md#fx-fault)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在创建后端会话的可控延迟期间连续触发两次创建动作。
2. 等待操作结束，核对 UI、持久记录与实际进程数。

#### 预期与不变量

- 按已确定的重复提交规则处理；不出现 UI 只列一个但后台启动多个未关联 agent 的结果。
- 若允许用户明确创建两次，两个对象必须分别有身份并可见；不能悄悄丢失任一 Run 的管理记录。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

说明：本用例要求无隐藏重复启动；按钮防重/请求幂等的具体方式待交互合同决定。


### TC-LCH-019

**启动后立即退出的真实状态**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)、[FR-12](../COVERAGE.md#fr-12)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M1 / windows_e2e
- 类型：state、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-PROCESS](../FIXTURES_AND_FAULTS.md#fx-process)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 配置 FX-PROCESS 启动后立即返回指定退出码，并分别输出/不输出一条标记。
2. 创建后立即进入预览与详情，核对退出证据。

#### 预期与不变量

- 短生命周期不会永久停在 starting 或伪报 agent 存活；保留可获得的退出码与错误原因。
- 后端 shell 若继续存活，不被当作 agent 仍运行；无输出不被解释为成功完成任务。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- 退出码：`[0, 1, 42]`


### TC-LCH-020

**慢启动与尚未就绪不等同于启动失败或 ready**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)、[FR-12](../COVERAGE.md#fr-12)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M1 / windows_e2e
- 类型：state、negative、recovery
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-004](../../DECISIONS.md)、[O-009](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-PROCESS](../FIXTURES_AND_FAULTS.md#fx-process)、[FX-CLOCK](../FIXTURES_AND_FAULTS.md#fx-clock)、[FX-FAULT](../FIXTURES_AND_FAULTS.md#fx-fault)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 让 FX-PROCESS 在输出首个标记前等待控制屏障，同时维持进程存活。
2. 观察创建状态，触发取消/继续两个独立分支，记录子进程处置。

#### 预期与不变量

- 状态区分正在启动、进程已存活和 agent 就绪；静默不能推导 ready。
- 超时/取消策略有明确终态和可核对的进程处置，不自动重复启动。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

说明：启动超时、取消时点和动作需先记录；用控制屏障避免依赖固定睡眠。


### TC-LCH-021

**配置保存重载不改变参数边界**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)
- 决策：[ADR-0003](../../adr/0003-bounded-resources-and-background-work.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M1 / windows_e2e
- 类型：functional、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。
- 配置 schema 已定义并实现。

#### 操作步骤

1. 保存含空参数、中文、引号、反斜杠与合成环境值的启动配置，退出后重开。
2. 从重载配置启动 FX-ECHO，与首次配置的规范化快照比较。

#### 预期与不变量

- 序列化与反序列化不增加引号、不丢空值、不修改 cwd 或参数数组。
- 不能将用于界面展示的合并命令反向当作真实参数源。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-LCH-022

**真实自定义 agent 最小启动闭环**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)、[FR-02](../COVERAGE.md#fr-02)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M0 / manual
- 类型：functional
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-006](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 选定 O-006 中一个用户实际使用且能原生运行的 CLI，以其原有命令创建会话。
2. 完成一次输入/响应、detach、重新 attach，核对 cwd 与同一 Run。

#### 预期与不变量

- 不依赖把该品牌硬编码进注册表即可进入终端；既有 CLI 的基本输入/输出流程可用。
- 测试结果只覆盖所记录 agent 和环境；不扩展为全部自定义 CLI 已支持。

#### 需要的证据

- 完整 agent 命令与版本（凭据脱敏）、环境清单。
- 原生 Windows 运行录屏及 Run 身份对照。


### TC-LCH-023

**执行目标与 cwd 配置保持分别处理**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M1 / windows_e2e
- 类型：functional、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 将 exe 放在 A 目录、cwd 设为 B 目录，两个目录均放置不同标记的同名配置文件。
2. 启动 fixture 并令其读取 cwd 下的测试配置。

#### 预期与不变量

- exe 从 A 启动，工作数据来自 B；不因可执行文件位置而悄悄替换 cwd。
- 多个 profile 共享 exe 时，各自 cwd 不串用。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-LCH-024

**空入口或只含空白的配置被拒绝**

- 功能：[FL-001](../COVERAGE.md#fl-001)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：negative、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 分别提交未填写 executable、空字符串、仅空格/制表符的入口。
2. 观察字段错误并检查进程树与记录，再填合法入口。

#### 预期与不变量

- 没有有效入口时不启动默认 shell 或任意预置 agent。
- 错误可定位且保留用户其他合法字段；修正后能够正常提交。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-TRM-001

**显式辅助全屏 attach 再 detach 的基本闭环**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0014](../../adr/0014-upstream-ui-tabs-and-general-terminals.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：functional
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-PROCESS](../FIXTURES_AND_FAULTS.md#fx-process)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。
- detach 绑定已按 O-009 明确并显示；A Run 保持存活。

#### 操作步骤

1. 显式选择 A 会话的辅助全屏 attach 入口，输入唯一标记；该路径不作为默认 Tab 验收。
2. 按已配置的 detach 动作返回列表，随后再次进入 A。

#### 预期与不变量

- attach 时管理侧栏与表单隐藏，唯一标记只进入 A 的原 Run。
- detach 恢复原列表选择与焦点，不停止或重启 agent；再次进入保留原终端状态。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

说明：保留全屏辅助模式回归；不得将本条局部证据计为 ADR-0014 默认 Tab 工作区通过。


### TC-TRM-002

**正常离开 attach 后终端模式恢复**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：functional、recovery
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-VT](../FIXTURES_AND_FAULTS.md#fx-vt)、[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 让 FX-VT 设置光标可见性、颜色和终端模式，然后正常 detach。
2. 在管理器输入搜索词、打开表单，再正常退出产品并在外层 shell 输入标记。

#### 预期与不变量

- 管理器重绘正确，输入模式、光标和样式不残留为子程序状态。
- 退出产品后外层 shell 可正常编辑和显示；终端控制序列不以文字泄漏。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-TRM-003

**attach 客户端异常退出恢复管理器**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)、[FR-12](../COVERAGE.md#fr-12)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：recovery、negative
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-PROCESS](../FIXTURES_AND_FAULTS.md#fx-process)、[FX-FAULT](../FIXTURES_AND_FAULTS.md#fx-fault)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在 attach 到 A 时仅终止本次 attach 客户端，不结束后台 server 或 agent。
2. 观察管理器错误与恢复；重新 attach A 并读取连续计数。

#### 预期与不变量

- 终端输入所有权回到管理器，错误可见，不留黑屏、坏 raw mode 或重复键处理。
- A 的原 Run 继续存在；不会自动重启成新 agent 掩盖断开。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-TRM-004

**目标在 attach 建立前退出**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-12](../COVERAGE.md#fr-12)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：concurrency、negative
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-PROCESS](../FIXTURES_AND_FAULTS.md#fx-process)、[FX-FAULT](../FIXTURES_AND_FAULTS.md#fx-fault)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在选中 A 与建立 attach 之间设置屏障并使 A 退出。
2. 继续进入动作，记录实际目标与管理器恢复。

#### 预期与不变量

- 不 attach 到回收标识后出现的其他 Run，不启动新 agent 伪装为原连接。
- 界面显示目标不可用并恢复可操作的管理状态。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-TRM-005

**ASCII、中文及组合字符输入保真**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)、[FL-018](../COVERAGE.md#fl-018)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0014](../../adr/0014-upstream-ui-tabs-and-general-terminals.md)、[ADR-0015](../../adr/0015-pinned-psmux-native-terminal-client.md)、[ADR-0016](../../adr/0016-tab-workspaces-and-input-ownership.md)、[ADR-0019](../../adr/0019-explicit-windows-terminal-bundle.md)、[ADR-0087](../../adr/0087-host-paste-logical-controls-and-inline-documents.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：compatibility、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在 echo 目标中依次输入参数矩阵文本并提交。
2. 按定义的提交边界比较实际文本码点、字符顺序和回显。
3. 分别使用终端字面输入与粘贴向独立 Console.ReadLine／原始键读取器发送 ALT输入α；在普通主屏和受控 alternate screen 比较 UTF-16 码元，同时记录实际宿主、输入模式和代码页，不把回显相似当作收件正确。
4. 显式 bundle 分别验证正确文件与错误哈希／目录；核对实际 server PID／FILETIME／EXE、已加载 DLL 和 OpenConsole 子进程。分别执行同权限桌面与 SSH／桌面不同权限上下文，不因诊断探针通过而提升产品路径。
5. 对照 CR、合成 VK_RETURN、带 associated C0 text 的 Enter 与 keypad Enter；对单独修饰键、repeat/keyup、Ctrl+J 与管理焦点作控制组

#### 预期与不变量

- 正文无乱码、重复、丢字或意外规范化；提交动作不混入正文。
- 管理器预览中的宽度截断不改变真实 agent 收到的输入。
- 末字 α 必须为码元 945，不能被 NUL、替换字符或其他字符取代；改代码页或只验证 PSReadLine 不代替目标读取方式的验收。
- 已有系统宿主 Run 或实际宿主无法核验时拒绝交互，保留原 Run，不自动重启、提权或重放输入；新建核验失败只清理新生成的精确 Session。
- 已知逻辑 Enter 只编码一次；规范 associated C0 text 不成为普通正文/拒绝，独立修饰键不污染错误提示；普通 CR 与 Ctrl+J 语义不混淆。Windows 实际按键形态与目标接受另验。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- 文本：`["Hello 123", "中文，标点。", "Café", "A中B", "🙂👩‍💻"]`


### TC-TRM-006

**中文输入法候选确认与取消**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0014](../../adr/0014-upstream-ui-tabs-and-general-terminals.md)、[ADR-0016](../../adr/0016-tab-workspaces-and-input-ownership.md)
- 优先级 / 阶段 / 层次：P0 / M0 / manual
- 类型：compatibility、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在管理器表单与活动 Tab 终端分别开启已选中文 IME，输入拼音并保持候选未确认；显式辅助全屏 attach 另作独立对照。
2. 依次选择候选、取消候选、提交整段文本，记录目标收到的事件。

#### 预期与不变量

- 预编辑不会提前作为完成文本发送；候选确认不额外触发会话进入或整条指令提交。
- 取消候选不清空其他已确认输入；最终正文只进入焦点目标一次。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- IME 操作：`["确认候选", "Esc 取消候选", "切换中英文后继续输入"]`

说明：分别记录表单、Tab 原生终端与辅助 attach 的结果。组合预编辑、候选确认与显式命令提交分开观察；不以 Unicode 注入或剪贴板代替 IME。


### TC-TRM-007

**多行粘贴与显式提交边界**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0087](../../adr/0087-host-paste-logical-controls-and-inline-documents.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：boundary、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-VT](../FIXTURES_AND_FAULTS.md#fx-vt)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。
- 已固定目标输入合同与提交键；以 fixture 的逻辑输入记录比对。

#### 操作步骤

1. 在支持 bracketed paste 的测试目标中粘贴含中文、空行和尾部换行的多行正文。
2. 先检查未提交输入，再用已定义的显式提交动作提交。
3. 分别用宿主 bracketed PasteMsg 与 Windows 原始 Ctrl+V 文本读取；立即 Enter、切会话、取消/读取失败/超限、重复/keyup 与管理/自定义绑定作控制组

#### 预期与不变量

- 正文作为粘贴内容到达，不因管理器处理换行而拆成多条意外执行；包装序列不成为正文。
- 粘贴与提交有可区分证据，目标最终文本符合固定输入合同。
- 一条输入事件只产生一次 paste，不重读宿主 payload；读取在原 FIFO，Enter 不抢先，迟到剪贴板不投新 Run。读取失败为本地未发送，保留原连接且继续完成排空；运输不确定不得重发。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-TRM-008

**不支持 bracketed paste 的目标降级**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：negative、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-009](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-VT](../FIXTURES_AND_FAULTS.md#fx-vt)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在不支持 bracketed paste 的 fixture 上粘贴含换行的正文。
2. 按已选降级规则观察提示/拒绝/确认后的实际输入。

#### 预期与不变量

- 不暗示多行输入一定安全地作为单条指令提交；行为符合已记录的降级规则。
- 不能由目标未支持该能力仍显示已安全粘贴；管理器保持可操作。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-TRM-009

**CRLF、LF 与尾部换行按输入合同处理**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：boundary、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-009](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 分别通过键盘粘贴和后端 buffer 路径传入 LF、CRLF、单 CR、末尾无换行的样本。
2. 比较目标实际收到的正文与提交事件。

#### 预期与不变量

- 只执行已明确的换行转换，不双倍插入空行或因尾部换行多提交一次。
- 尚未定义的控制字符/换行规则使该分支阻塞，不能按“看起来相同”判定通过。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- 换行样本：`["A\\nB", "A\\r\\nB", "A\\rB", "A\\n", "A"]`


### TC-TRM-010

**长粘贴跨缓冲分块仍完整**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：boundary、stability
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-009](../../DECISIONS.md)、[O-012](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 确定本版本粘贴上限 B_PASTE_BYTES，生成带头尾标记和内容哈希的长正文。
2. 分别粘贴上限前、上限、上限后的样本，核对最终目标内容与拒绝信息。

#### 预期与不变量

- 支持范围内字节/逻辑正文完整有序，无中间截断或分块间意外提交。
- 超限按已定义规则明确拒绝或截断提示，不能静默改写后显示成功。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- 正文长度：`["B_PASTE_BYTES-1", "B_PASTE_BYTES", "B_PASTE_BYTES+1"]`


### TC-TRM-011

**颜色、光标定位与擦除序列**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：compatibility、functional
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-VT](../FIXTURES_AND_FAULTS.md#fx-vt)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. FX-VT 输出可复现的调色板、光标移动、行/屏擦除和覆盖写入场景。
2. 在 attach 和管理器被动预览中分别观察最终屏幕。

#### 预期与不变量

- 按各显示路径已声明的能力呈现可核对内容；光标与覆盖位置正确，没有旧文本残留污染当前画面。
- 预览不把屏幕控制序列当成新输入写回 agent。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-TRM-012

**UTF-8 与 ANSI 序列跨读取块**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：boundary、compatibility、stability
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-VT](../FIXTURES_AND_FAULTS.md#fx-vt)、[FX-LOAD](../FIXTURES_AND_FAULTS.md#fx-load)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 以固定切分点发送多字节中文/emoji、ESC 序列前缀与剩余字节。
2. 对比完整写出与逐块写出两次的最终预览，过程中保持管理器响应。

#### 预期与不变量

- 已支持序列的最终画面与整块样本一致；不会把不完整前缀错误显示为永久乱码。
- 处理不完整序列时不阻塞 UI，不把数据当成可执行管理命令。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- 切分位置：`["UTF-8 每字节切分", "ESC 与 [ 分开", "颜色参数跨块", "序列终止字节单独到达"]`


### TC-TRM-013

**alternate screen 进入退出与历史区分**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)、[FL-018](../COVERAGE.md#fl-018)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0014](../../adr/0014-upstream-ui-tabs-and-general-terminals.md)、[ADR-0015](../../adr/0015-pinned-psmux-native-terminal-client.md)、[ADR-0016](../../adr/0016-tab-workspaces-and-input-ownership.md)、[ADR-0019](../../adr/0019-explicit-windows-terminal-bundle.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：state、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-VT](../FIXTURES_AND_FAULTS.md#fx-vt)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. FX-VT 先输出主屏标记，再进入 alternate screen 绘制表格并退出。
2. 在两个屏幕状态分别切回管理预览，再重新 attach。
3. 主屏输出 40 条短编号后进入 alternate screen，在 94×25→61×18 缩放后返回，分别核对实时 capture、独立收件及子程序报告尺寸，并与不缩放对照。

#### 预期与不变量

- 活动屏幕状态正确；退出 alternate screen 后恢复对应主屏内容，不混合两套画面。
- 保存/预览记录标识其实际来源，不把全屏重绘误当作完整聊天历史。
- 未达到历史限额时编号 1–40 无缺失或重复；已知缺行后的视图／管理器重开仅证明残存状态保留，不能提升为完整历史通过。
- 固定后端的 alternate_screen 启发式提示不单独作为真实模式证据；记录受控 VT、原进程身份和独立观测。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-TRM-014

**窗口缩放连续传递且最终尺寸正确**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)、[FL-018](../COVERAGE.md#fl-018)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0014](../../adr/0014-upstream-ui-tabs-and-general-terminals.md)、[ADR-0015](../../adr/0015-pinned-psmux-native-terminal-client.md)、[ADR-0016](../../adr/0016-tab-workspaces-and-input-ownership.md)、[ADR-0018](../../adr/0018-native-copy-search-and-host-clipboard.md)、[ADR-0019](../../adr/0019-explicit-windows-terminal-bundle.md)、[ADR-0028](../../adr/0028-explicit-visible-pane-copy.md)、[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)、[ADR-0099](../../adr/0099-interactive-navigation-resize-and-host-zoom.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：boundary、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-VT](../FIXTURES_AND_FAULTS.md#fx-vt)、[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在 Tab 终端及显式辅助 attach 中把终端依次变为宽、窄、高、矮窗口，fixture 报告实际行列；分别覆盖首次连接前已输出和确定初始尺寸后才输出。
2. 在主屏幕输出独立可核对、短于最窄宽度的连续编号和 Unicode 标记；使用 120×32→94×25→61×18→94×25，先核对首次缩高前后的实时 capture，再在复制／搜索模式中重复缩放。
3. 快速重复 resize 后停止，检查最终尺寸、光标和交互；分别核对冻结复制画面与背后实时 capture 的编号，不以搜索能找到某一行代替历史完整。
4. 管理 V 复制所选 B、活动 Tab 保持 A；穿插原生复制事件、切 Tab、原 Run 替换、重复同代次旧完成及超限／C1／损坏文字；观察实际 OSC52 请求与子程序输入。
5. 显式v2 viewport候选在原native字节写入停滞时提交resize，核对独立control与实际尺寸；再覆盖500×200、Unicode／OSC8、manual尺寸、相同尺寸、结果／credit早到而原Write未退出、旧ACK、未选择能力、过期基线和半消息夹checkpoint。
6. copy-state显式候选按原input_seq执行12类复制状态原语，再重建新epoch；对照原native写1500ms停滞、只豁免copy屏障的负控、queued取消、模式拒绝、丢信用、错误结果类型、旧协议观察／退出及500×200 copy中resize／Unicode搜索。
7. 在原写入/resize被有界暂停时，连续200次大幅左右拖动分隔线；松开后排空，核对最终原终端宽高等于当前内容区域，再穿插一条真实文字输入。

#### 预期与不变量

- 最终 agent 尺寸与实际 attach 终端一致，屏幕不永久停留在中间尺寸。
- 中间 resize 可合并但不能破坏后续输入；无异常退出或错位残留。
- 未达到声明的历史保留上限时，受控编号在实时 capture 中保持顺序、没有缺失或重复；复制快照与实时历史分别核对，主屏幕和 alternate screen 的保留边界分别记录。
- 每帧尺寸、Session/Run 和原 pane 可核对；若固定后端已丢失数据，报告失败和边界，不通过客户端补写历史或把可见快照的连续性当作完整保留。
- 新鲜捕获只读原 pane 当前页，不用旧预览、历史或 manager 装饰；空／超限／截断／损坏文字不提交，C1 控制沿源规范化。V 终端焦点保持原文字；两个复制来源最多单 host 提交，独立令牌拒绝旧回执，排队目标重核，未发送旧代次不重放。请求输出不是系统剪贴板已保存，原生桌面另验。
- viewport等待同连接前序native结果后才执行，applied与input_written分别表达，返回实际尺寸／原native调用数；结果、累计信用、原Write结束和新checkpoint＋ACK分别建立屏障。未知／部分结果不重放，保留原shell；本地Unix／合成验证不替代Windows原生／完整UI验收。
- 复制原语与PTY字节回执、通用wheel／mouse和yank／host分开；原native前序结果、信用和原Write结束均不可被早到applied代替。保持共享pane复制合同，不注入查询或改变原paste buffer，不将Unix／合成／交叉构建提升为Windows或高频拖选验收。
- 尚未派发的连续resize可以合并，任何文字/键/鼠标/复制操作都是顺序边界；最后尺寸不因64项队列压力丢失，不改变已发送请求、队列上限或输入身份。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。
- 首次连接／每次缩放前后的受控 capture、rows_v2／content 合成文本投影、独立编号预期和清理身份；不归档认证密钥或用户会话内容。

#### 参数变体

- 窗口样本：`["120×40", "80×24", "40×12", "160×50"]`
- 输出与浏览时序：`["首次 attach 前已有输出", "确定尺寸后才输出", "复制／搜索模式缩放与实时历史分别核对"]`


### TC-TRM-015

**被动预览不得改变活跃 attach 尺寸**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)、[FR-05](../COVERAGE.md#fr-05)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M2 / windows_e2e
- 类型：concurrency、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-VT](../FIXTURES_AND_FAULTS.md#fx-vt)、[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 用一个 attach 客户端以固定尺寸操作 A，同时在另一个管理器视图只读预览 A。
2. 反复改变管理器窗口尺寸并刷新预览，读取 A 的尺寸事件。

#### 预期与不变量

- A 不因预览窗口变化收到 resize；其尺寸只由拥有交互控制的路径按约定改变。
- 预览可裁切/降级显示，但不得破坏正在编辑的目标内容。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-TRM-016

**单行超过终端宽度的显示与滚动**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：boundary、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-VT](../FIXTURES_AND_FAULTS.md#fx-vt)、[FX-LOAD](../FIXTURES_AND_FAULTS.md#fx-load)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 输出长度为当前列数 C-1、C、C+1、4C 的行，混入宽字符与尾部唯一标记。
2. 通过目标/后台已声明的滚动入口查看，缩放窗口后再次核对。

#### 预期与不变量

- 真实输出不被 UI 截短后回写或丢失；预览截断与可读范围有可识别边界。
- 换行、裁切或滚动符合显示合同，尾部可访问性与已声明能力一致，行列不越界。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- 行长：`["C-1", "C", "C+1", "4C"]`


### TC-TRM-017

**Ctrl+C 只作用于当前终端目标**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0080](../../adr/0080-terminal-backtab-and-interrupt-evidence.md)、[ADR-0101](../../adr/0101-copy-notice-keeps-live-input-visible.md)
- 优先级 / 阶段 / 层次：P0 / M1 / windows_e2e
- 类型：functional、state
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-PROCESS](../FIXTURES_AND_FAULTS.md#fx-process)、[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 同一 Agent、版本和合成 cwd，在原生终端直跑与应用内终端焦点分别运行可取消任务；A 为当前目标、B 输出独立计数，分别记录直接启动 Agent 和 shell 内输入 Agent 命令。
2. 每次只按一次 Ctrl+C 并覆盖重复按键；观察 root/Agent PID 与创建时间、前台分类、console membership、处理模式、控制行、信号结果、原始字节及 Agent 读取；管理焦点另列，不代答任何授权。
3. 保留辅助 attach 对照，记录宿主选区／复制模式作为变量；核对 A、B、shell 和管理器生命周期，不把这些变量当既定原因。
4. 对正在运行的合成命令鼠标拖选：释放不复制且保留高亮；连续Ctrl+C含repeat每次均复制且保留高亮；Esc取消选区后Ctrl+C中断。另测选中态直接Ctrl+V，显式Enter前不得提交。

#### 预期与不变量

- Ctrl+C 按目标终端行为送达 A，不误终止 B、所有 server 或管理器本身。
- 目标忽略或处理 Ctrl+C 的行为按实证展示，不将“按过键”当成已停止。
- 控制行写成功不冒充 Agent 收到；未证明实际递送条件时，不重复发送中断、不降级为强杀，不以合成进程树反例声称现场根因。
- 复制保留同一原生选区；任何复制Ctrl+C均不进入Run。无选区Ctrl+C保持单次中断；Ctrl+V确认退出选区后仅粘贴一次，不因重连或拒绝重试。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-TRM-018

**方向键、Tab、Enter 与功能键无双重消费**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0082](../../adr/0082-typed-terminal-keyboard-routing.md)、[ADR-0113](../../adr/0113-native-shell-history-completion.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：compatibility、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。
- 最终管理键与 detach 键配置已按 O-009 固定。

#### 操作步骤

1. attach 到按键记录 fixture，发送方向键、Tab、Enter 和实际支持的功能键。
2. detach 后在列表与表单发送相同键，比较两种模式下的接收者。
3. 按 docs/TERMINAL_KEYBOARD.md 对照 Ctrl+标点／Space、Ctrl+Shift 字母、Alt+Shift、release／repeat、未知修饰；核对原 pane 目标和单次控制请求，分别记录本地与 Windows 结果。
4. 新建普通 PowerShell，核对行内 History 建议、RightArrow 只接受、Tab 命令／中文路径菜单、前缀 ↑↓ 与 Ctrl+R；确认菜单接受／Esc／Ctrl+C 不自动提交，另在直接 Agent CLI 核对原按键接收。

#### 预期与不变量

- attach 中普通终端键只由目标处理，不同时触发会话导航/提交管理表单。
- 管理模式中的导航键不泄漏到后台 agent；已保留的 detach 键明确显示并按约定处理。
- 应用绑定／管理／模态消费后不再发终端；BTab 保持，逻辑字段到 FIFO 不丢失；固定后端不支持的组合明确拒绝。Ctrl+Shift 字母与 Ctrl+Space 不误成 Ctrl+S，不能以本地片段通过宣称现场 Ctrl+C 已修复。
- 仅支持的普通 PowerShell 启动接入固定 PSReadLine；原生历史、光标与候选由 shell 保持，工作台不另存历史或自动 Enter。Agent／复杂脚本／其他 shell 与关闭 ASD_SHELL_COMPLETION 时不注入；缓存改变拒绝加载，原始启动描述不累积生成脚本。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-TRM-019

**终端查询响应不会被当作用户命令**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：concurrency、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-VT](../FIXTURES_AND_FAULTS.md#fx-vt)、[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. FX-VT 发出光标位置/设备属性等已支持的终端查询；同时由人工在 attach 输入唯一文本。
2. 记录终端响应字节、逻辑用户文本与管理器事件。

#### 预期与不变量

- 协议响应与用户文本被正确路由，查询回包不进入管理器命令表单。
- 输入与响应不交错为目标意外指令；不支持查询按既定能力降级。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-TRM-020

**鼠标与滚轮按当前模式处理**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)、[FL-018](../COVERAGE.md#fl-018)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0014](../../adr/0014-upstream-ui-tabs-and-general-terminals.md)、[ADR-0015](../../adr/0015-pinned-psmux-native-terminal-client.md)、[ADR-0016](../../adr/0016-tab-workspaces-and-input-ownership.md)、[ADR-0029](../../adr/0029-native-copy-pointer-gestures.md)、[ADR-0030](../../adr/0030-direct-terminal-drag-selection.md)、[ADR-0031](../../adr/0031-program-left-mouse-routing.md)、[ADR-0038](../../adr/0038-program-mouse-buttons-and-motion.md)、[ADR-0040](../../adr/0040-verified-conpty-single-mouse-channel.md)、[ADR-0052](../../adr/0052-open-external-markdown-documents.md)、[ADR-0083](../../adr/0083-preserve-explicit-document-links-and-visible-ranges.md)、[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)、[ADR-0099](../../adr/0099-interactive-navigation-resize-and-host-zoom.md)、[ADR-0107](../../adr/0107-host-mouse-input-boundary.md)、[ADR-0108](../../adr/0108-scrollback-input-cursor.md)、[ADR-0109](../../adr/0109-view-owned-cursor-roles.md)
- 优先级 / 阶段 / 层次：P1 / M0 / manual
- 类型：compatibility、usability
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-004](../../DECISIONS.md)、[O-009](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-VT](../FIXTURES_AND_FAULTS.md#fx-vt)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 分别在 Tab 终端内容区域、会话列表和管理控件中点击／滚动，再用显式辅助全屏 attach 独立对照。
2. 在普通 shell 输出历史与声明支持鼠标的 FX-VT 目标中分别滚动；核对原生复制模式、返回实时输出和当前焦点，关闭目标鼠标模式后重复并记录事件。
3. 原生复制模式内左键按下／拖动／释放，越过 Tab／侧栏边缘；穿插切 Tab、resize、画面尺寸变小再恢复、模式退出、搜索提示及重复释放，核对原 pane 与原队列。
4. 未声明 WantsMouse 的实时终端单击／微动及直接拖选；延迟原生模式帧，观察退出再恢复，穿插外部模式／鼠标声明变化和切 Tab；对比有／无交接能力连接。
5. 声明 WantsMouse 的程序左按／拖／释放，越过 Tab／框，压力填满等待队列；穿插键／粘贴／滚轮／切 Tab／缩放与外部模式／屏幕增长后恢复，核对原程序和新 Run 独立输入。
6. 对声明 WantsMouse 的实时程序执行三按钮与八种 Shift／Alt／Ctrl 组合、锁定状态、修饰变化及错按钮释放；阻塞 writer 后持续运动、切 Tab，核对最后接受状态释放。无按钮无修饰运动持续 200 次，穿插外部模式／尺寸往返、离开 pane、键／切 Tab 和旧连接回执。
7. 为VT raw stdin与Win32 ReadConsoleInput分别记录每个显式手势的原始序列和独立区间，对比普通/修饰、hover及单次wheel；与无产品直接终端对照。记录具体OS、实际DLL宿主和明确候选profile。
8. 按 ADR-0083 输出合成 Markdown 裸路径、引号、括号、Markdown 标记、file URI 与 OSC 8 隐藏目标；覆盖同行正文、Unicode 宽字两格、满宽边框、上一行满宽、左右截断、复制翻页、焦点与程序鼠标。用编辑器替身核对 Ctrl 悬浮与单击共用目标，以及切换视图后丢弃迟到结果。用两个独立 PowerShell 在 cd 前后打开同名文件核对原 Run 目录；Windows 默认关联、记事本和宿主真实鼠标另验。
9. 显式原生mouse候选在原pane-writer排入pipe与record操作，分别阻塞前序pipe及native callback；覆盖记录0／部分／过量／失败、整次预付第二槽拒绝、开始后关闭、另pane进展和legacy原节流／BOOL对照。
10. 在真正press前取得同原writer／epoch／binding／gesture／button的释放预留；阻塞原pipe并占满64 native项、32完成槽、4普通Main准入，确认预付query与release可在原FIFO继续。穿插中间输入、未闭合输入scope、错误scope／writer、重复使用、配额中途失败、关闭与已开始查询后drop。
11. 在私有便携宿主中真实 Ctrl+竖直滚轮向上/下，核对工作台 profile 实际字体和网格变化，普通 Terminal profile及其他设置保持；覆盖纯Ctrl与锁定态、其他修饰组合、无provider、失败/取消及连续滚轮。
12. 按 ADR-0107 将主终端 SGR 鼠标报告在 ESC[< 后拆开，延迟超过 Escape 超时再续传；连续报告穿插普通键入／bracketed paste 的相似坐标文字，另测 Windows 发布缓冲区交接后复用、超长片段和独立 Escape。
13. 按 ADR-0108 输入未提交草稿，滚轮上翻历史再下翻实时页；穿插历史页左键单击、实时页拖选、普通键入、显式复制键盘导航、搜索、resize／refresh、队列拒绝与断开重连，观察模式标签、选区、输入光标及原草稿。
14. 按ADR-0109先把A滚到光标不可见的历史页，再切B并切回A，等待新连接的完整帧；另将A显式进入复制导航后重复，穿插Tab重排、连接阻塞、旧代次帧、新Run及关闭视图后重开原Run。

#### 预期与不变量

- 会话列表／管理控件的选择与滚动不向 CLI 发送鼠标包或上下箭头；Tab 终端内容区域与辅助 attach 按后台／目标已记录的能力处理，鼠标指针区域与键盘管理焦点分别核对。
- 不支持的组合明确记录，不把浏览器交互稿视作鼠标兼容结果。
- 复制选区仅在已聚焦原生内容开始无修饰左键手势；内容零基坐标，经原 FIFO，不伪造键盘。手势越界不转管理操作；模式／视图／尺寸失效清除，恢复不续接，不合成释放或自动复制。CopyMode 观察不是锁，外部并发模式解释与实体鼠标／系统剪贴板独立记录；正常终端直接拖选与程序鼠标不以本地通过认定已验收。
- 单击／同格微动不进入模式、不发输入；首次实际运动带原锚点交接原 pane，原 FIFO 持续且不向新 Run 续接。写入接受不冒充已进入 CopyMode，观察退出或原锚点失效后不恢复；缺少能力不降级为文字／按键，原有原生模式指针仍可用。首次运动冻结与源客户端不同，真实后端／实体鼠标、程序鼠标和系统剪贴板分别验证。
- 左键只到原 pane 内容，重复事件不重发，不改为选区／文字／按键。程序按住期间保留一个释放位置，主动操作前在原 FIFO 释放一次；外部模式／几何失效不转投且结果未知。CopyMode 仍选区优先且取消不合成复制；VT／Win32、其他按钮／修饰／悬停及实体鼠标、系统剪贴板分别实测。
- 程序事件保持原按钮／修饰与原 pane，非法协议不写，旧 Pointer 连接不把新事件降级成左键／文本。按住仍保留一个释放位置，拒绝运动不改最后接受状态；悬停最多一个已接受写入／一个最新待发位置，失效或旧回执不续接新 Run。固定后台只单独核对 button=35 的 any-event，修饰悬停不发；Go wire／模型不证明 VT／Win32 record bypass、实体鼠标或程序处理。
- 按下、拖动及释放核对整个原始区间，不能只要求正确事件至少出现一次；重复或无修饰提前释放均失败。wheel事件数、方向与原始幅度分别记录，不将宿主归一化说成物理幅度一致。Shift若由宿主保留须记录，自动化不执行可能触发复制/粘贴的Shift中/右键；脚本剪贴板API为0不证明宿主副作用为0。ADR-0040仍为候选提议，不由引用升级采用或原生通过。
- 整次预付成功才开始原两路，原fence等待实际调用完成；失败不换路或重试，关闭后未结束owner持续计费，另一pane普通输入可进展。有序观察不丢已接管移动；合成callback不证明Windows实际模式、信号／记录递送、global console锁公平性或完整wire／UI。
- 全局8专用token与普通4隔离，释放不临时再抢native／完成槽；activate才取prefix，中间输入不计本次release。未闭合scope拒绝query且不消耗它，过期不重查，已知failure优先，失败整体归还未用配额且不合成输入；已开始native查询额度保留至真实返回。该原生证据不等于每binding2／真实Main RPC／receiver／Go wire／UI已实现，也不等于Windows松开必达或纯闲置freeze修复。
- 纯 Ctrl+wheel 不改变 Session 选择、不发送子程序鼠标或模拟键；仅受控私有工作台 profile 字号串行变化，其他组合保留既有路由；不可用或失败可见，配置不被部分覆盖。
- 已识别鼠标报文保持有界协议状态，坐标尾部不会进入目标 CLI 命令行；发布输入包不被生产者复用覆盖。普通键入／粘贴的 7;10M、M[<35;20;9M 保持逐字内容，不使用文字黑名单；裸 ESC／ESC[ 超时的既有歧义单独记录。Console 合成事件与实体鼠标／宿主边界分开取证。
- 历史页单击或拖选只更新后端复制位置及选区，鼠标操作和普通键入不呈现假输入光标，有空间时底行显示复制模式。明确键盘复制导航和搜索光标仍有效；回到实时页使用最新输入坐标且草稿未提交。resize／refresh不清除浏览意图，拒绝准入不改变显示角色；跨连接归属遵循ADR-0109，滚轮不抢键盘焦点。
- 普通输入光标的显示只由最新已应用帧和可见视口决定，不依赖上次滚轮事件或连接寿命。明确复制角色属于原Tab及Session/Run，切换重连重排不丢失，确认live结束；新Run或新视图不继承旧角色。缓存、待排空输入、未同步帧和迟到旧代次消息不改变其他视图角色；不重放输入或启动新Run。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

说明：普通 shell 历史、目标 TUI 鼠标协议、拖动选择与辅助 attach 分别取证，不能由一个子集推定其他组合通过。


### TC-TRM-021

**异常字节与未结束控制序列不会破坏管理器**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0081](../../adr/0081-terminal-stream-failures-and-record-boundaries.md)、[ADR-0097](../../adr/0097-bounded-terminal-transport-and-independent-health.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：negative、boundary、stability
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-VT](../FIXTURES_AND_FAULTS.md#fx-vt)、[FX-LOAD](../FIXTURES_AND_FAULTS.md#fx-load)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 分别输出无效 UTF-8、未终止 ESC/OSC 和长控制序列样本；对一直不终止的组观察有界处理及管理操作
2. 对恢复组先发送该序列合法终止符或已声明的复位序列，再输出正常结束标记
3. 尝试 detach/重入并检查管理器终端恢复
4. 协议层另注入完整 LF／CRLF、分段、EOF 缺 LF、最大合法行与超限行、真实读取 timeout／reset；与子终端 VT 样本分开记录。
5. 新协商传输另用原认证连接注入预读的bind、半header／body、错kind及旧ID；对照ACK后无输出、view credit未归还、末字节取消、坏目标和同pane legacy client，保留原shell及各阶段结构字节。
6. 同连接持续ping并令原Main取屏受控延迟，对照有未消费view、已消费idle及错误binding；检查pong、checkpoint结果各自关联及期限，其他视图与原shell保持。
7. Go实际连接API并行Probe与checkpoint；在持续decoder的view分片间插入control，构造回应／完整view早于原Write返回、排队未发送回应、取消／关闭和相同时钟tick；另比较10s控制静默与两次5s未回应。
8. 后端持续单个在途合法ping交接而不ACK首屏；另注入Main4000ms等待、仅Cell就绪而完整结果交接停滞及非读取sink。检查ACK／capture／逻辑view绝对期限、ACK完成退休旧timer、native错误首因、两个等待者唤醒和任务退出；撤权、报告、I/O返回分别记录。
9. 对同一认证服务分别制造真实旧native生命周期拒绝及合法外来binding拒绝，在原reader/writer收尾和supervisor检查间施加有界调度等待；对照正常EOF、迟到成功及非终止请求拒绝，检查提交首因与原shell/其他client。
10. 在原live pane实际发出OSC52单项／64项突发／64KiB文本，比较冻结copy、双订阅、received与consumed、早回执但原Write未结束、未来／重复回执；再做策略off→on、live parser重建、writer替换与关闭重绑，全部使用合成内容和拒绝host动作的替身。
11. Go显式API接通真实pane的订阅／typed event／明确拒绝消费；另用合成peer注入重复／错配source与delivery、乱序完成、回执原Write未退出、分片夹control和64项／编码256KiB满载；在实际owner准入层占满60普通项再验证四类保留槽，区分完整输入饱和与局部准入。
12. 隔离v2选择输入回执：通过原Main／pane-writer执行一次text，验证received与native fence；再比较64KiB分片夹ping及后继checkpoint、重复input_seq、copy／sync拒绝与native PTY受控停滞。另用持续有进展的慢header/body验证InputStart交接仍守原10s物理期限与首字节逻辑期限。
13. Go显式输入API与实际原生服务串联received／written／退休累计credit；对照原Write早到结果、排队取消与后续序号、30项／248KiB准入和错误累计字节。用Output控制写有界5ms返回延迟检查时间片后剩余结果／credit进展，再用受控前台reader核对Unicode字节，不把shell解释当传输回执。
14. Go通用按键API复用PlanKey，对照key／keys／text单次投递、关联CR／CRLF的Enter、Tab／BTab及不可表达／release事件；隔离真实pane前台raw reader分别启闭DECCKM核对27类公开逻辑输入、额外字节、原shell身份；只读factory与copy模式拒绝另验。
15. 同一v2输入链以Paste操作投递源UTF8／换行，启闭live bracket并核对64KiB正文＋12B标记、CRLF／非BMP跨块；对照第二块额度不足时零开始标记、partial inject消费offset、关闭后在途预算／原shell身份与安全的具体输入错误分型。
16. 将后端既有KEY_EVENT操作置于原pane-writer FIFO：阻塞前序bytes、完整／零／部分／失败API结果、只续up记录、原fence／关闭及独立pane进展分别验证；原platform函数API替身与Windows实际调用分列，并保留控制事件／ETX及legacy混合路径待验。
17. v2原C-c路由受控阻塞时保留前序byte／paste顺序；对照raw TUI、raw／cooked shell、bridge／private console、准备／Generate／恢复失败、pane关闭后返回及独立pane进展。原函数API替身与Windows原生模式／信号处理计数分列，legacy混合client不得推定全FIFO。
18. 使mode相关键在原pane worker准备900ms／4000ms；跟随后续普通文字、control Probe及关闭，检查原Main再交接、鲜度／PID／scope拒绝、64 native query owner及原3s期限。另以原始协议分别核对后端准备超时和Go API本地总体超时，不要求两个3s时钟固定以peer先到。
19. 原worker query立即返回但Main延迟150ms交回Preparing Box；另在完整view末次Write返回前暂停900ms／4000ms，输入普通字节并用独立原pane reader检查单次递送。对照不ACK首屏、未组装输入屏障、早capture与复用slot的已知native首因，记录native／回执时点。
20. 在原输入received、written、credit及本地Write尚未返回的各阶段调用Go DrainInputs；另对照观察者取消／60ms期限、后续新输入、同时第二观察者、明确未开始的队列取消、safe rejection、EOF前有／无written及只读factory。用实际原pane夹具验证原输入与shell身份，不操作host。
21. UI能力适配器令原Send返回而native Drain暂未完成，分别操作12类终端action及切Tab／关闭View／导航／退出；对照排空错误包裹unsupported-key的分类、导航后的新Paste／clipboard、导航前已有连接buffer、已提交删除后的旧generation成功／失败回执。真实Go／原pane与Model替身分列。
22. UI连接已接管64项原buffer，成功Open须先排resize，故意暂停consumer再排空；另占满普通新输入额度尝试借进展格，保留原鼠标63项／释放回归，完整检查前后源码分别固定。
23. 显式v2 Connection接入实际UI：逐项验证当前Session/Run／删除代次，首帧应用后ACK不阻塞Model；迟到、替换、缓存、关闭、删除与取消均退休原Screen owner，失败保留首个结构原因。
24. 程序鼠标以真实模式和编码核对press／drag／release／hover／wheel，含三modifier、legacy不可表达坐标、UTF8 500×200；占满30普通输入及Go 8MiB、后端32MiB接管额度，真实up仍走原许可／native fence一次。无选择能力、模式忽略、普通拖动拒绝、旧手势／基线分别验证；Windows combined路由单列。
25. 两份各2,018,629B、500×200／32,000样式段的合法画面在原8MiB中共存；原typed owner只借用，cache独立深拷贝，OSC8异步解析不保留整帧；copy／历史隐藏live cursor，稀疏delta在C重建前不能成为完整Screen。
26. 可靠clipboard接通实际Connection／UI／唯一宿主Writer：重复事件、分段写、原Write迟返、短写、失败、无输出fence、退出前命令未执行与准入拒绝分别验证；同时处理普通UI输入，禁止调用真实剪贴板。
27. 512 copy交互候选用原prompt、文本／paste／Enter／BTab、内建和有限自定义binding触发yank，事件先／后copy_result均复核原request；无output、首键先于reader订阅、缺失事件、错误origin、策略关闭和1024未协商分别验证。原native clipboard替身控制及两条作用域旁路负控必须暴露双出口／丢失来源。
28. 退出或切代时使Next已返回Screen但Update尚未接管，分别在publish前／后撤销、正常take后关闭；检查资源归零、无双释放，正常frame仍到诊断及表单观察。真实Tea用户yank退出与合成slot回归分列。 对已上wire的copy键／enter／resize注入已知refusal，不调用周期Refresh，验证立即新checkpoint／ACK后下一真实输入按新seq单次递送。
29. Go接收预算耗尽时传入2,018,629B合法密集view，只读取24B header即拒绝body；在100%普通预算时处理预付control。对照500×200／32,000runs两份view、不可变存储转交、schema／scope／kind／half-frame／旧message ID、控制借用退休及关闭原reader；微基准和真实PTY分别记录。
30. 释放首帧但保持原连接，核对Core／decoder／binding／reader常驻报价；再在已收到pong但原Write未返回时关闭，确认Core owner直到原worker及调用者操作退休后归零。对照父版本和实际连接，不用模型表替代I/O证据。
31. 固定控制／输入／鼠标owner预算，注入满额、早到结果但原Write未退出、排队取消未出队及未开始累计回执替换；核对无身份花费和真实release预留。
32. 在未启用copy-pointer前先做两端schema对照：无／零／未来／错误起始gesture、非pointer混入、signed最终格、满额未来up帧及重复填入；确认当前1024仍拒绝。
33. 占满原池与事件64项／256KiB，在press前预付未来yank；核对同ID异队列凭据、锁内取消、无事件时序号、已付文本／frame转交及容量拒绝不关闭binding。
34. 在同一原生pane取得copy完整view后，以另一条旧CONTROL进行cursor-right／cursor-left ABA；旧view发送copy命令，随后checkpoint并ACK新view再操作；同时冻结选区下重复capture／idle poll并注入live输出。
35. 在显式1024候选经原Main、Go Backend/Connection/UI执行copy down/drag/up与live drag-begin；保留64个未消费source事件再尝试press，peer修改后恢复同选区并刷新新view再up；分别占满32MiB native与8MiB Go逻辑池、绕过up Context作负控，核对可靠事件和四类控制进展、旧runtime静态接口与删除撤权。

#### 预期与不变量

- 异常输入不导致崩溃、忙循环、无界积累或管理侧命令副作用
- 合法终止/复位后正常标记可按合同处理；不要求未终止控制序列中的普通文本立即显示
- 异常字节按已声明策略处理，不伪造完整解析成功
- 诊断区分 EOF／真实超限／读取超时／OS 码，不泄露正文、端点或密钥；未完成定界的帧不得授予交互权限，真实故障保留最后画面只读，不自动重连／重播输入。
- 首屏只在完整bound／同捕获checkpoint校验后建立基线；无输出不触发screen静默超时，半帧不伪装EOF或超限。未消费view不生产下一帧，取消／旧native lifetime不重新成功，错误只隔离原连接，正常包不得宣告尚未完成的base能力；本机fixture／cross-build不计完整Windows门禁。
- pong只证明关联的control响应；不得归还view额度、续metadata或掩盖未ACK5s失败。Main等待不阻止有界控制响应；checkpoint_result缺失／错误binding拒绝。物理片之间调度，不在片中插字节；慢socket不冒称无队头阻塞。
- 固定收发／监督循环与64有界owner：回应、原Write退出、消费分别完成才退休；好回应或view不遮住write期限，control不重置view逻辑时钟。未发送／错scope不接管回应；无输出不发新checkpoint，只有匹配control续控制证据，不续metadata／Agent状态；关闭释放半帧且旧owner只读。Windows原生仍单列。
- 期限监督不等待控制队列空或原Write返回；无关control不能续ACK／capture／逻辑发送期限，合法完成不能被旧timer误杀。原writer在安全记录边界有界报告，不向半记录并发写错误；真实Write未返回仍持owner。原shell及非失败client保持，候选仍不默认注册。
- 内存状态操作的终止错误与closed在同一观察临界区提交，后续通道关闭/捕获超时/EOF不能覆盖已提交原因；锁外I/O先提交结果再清理，未开始的迟到工作不执行。普通请求拒绝不关闭binding；不承诺尚未观察的OS事件按物理时间排序，不重放输入或停止原Run。
- 程序事件在原解析语义处取得scope及独立序列，不经latest画面槽；原Write与消费分别持有额度，64项／256KiB耗尽仅失败慢binding。非法padding／UTF8／NUL不发布，事件ACK期限不被pong续期；无host剪贴板动作、历史重放或原shell误杀。策略关闭的订阅可沿原binding显式重试；Go/UI完整消费、yank来源及Windows仍另验，不提前公布base。
- 严格事件scope／schema与来源校验后才接管，未订阅Event或服务端Input在header拒绝；owner释放不等于消费，消费只前进连续前缀，原Write退出才退休回执。重复只补回执不重复交付，错配撤权；固定身份窗口无正文摘要。Go终态在观察锁内提交，旧清理不覆盖；UI权限、真实host、yank和Windows全链路仍另验，不提升base能力。
- 只有原native完成凭据可产生input_written；重复序号不重投，模式／容量拒绝不擅自改目标或关闭合法control，native不确定只撤销原binding并保留原shell及其他连接。分片期间控制能前进、有序修改不越过输入；物理与逻辑时钟不因状态机交接重置。text切片不等于完整键盘／paste／release／UI或Windows验收，不公布生产能力。
- 已证明的written与后续传输错误分开；信用仅覆盖连续最终结果、精确累计线上字节，原本地Write退出及调用方消费前保留owner。取消未发送输入不消耗input_seq；普通输入不能借release槽或control进展槽。未协商只读API拒绝输入，正常入口仍关闭；局部准入模型／合成peer与原生服务、Windows及完整键盘／paste／release门禁分别标明。
- 通用按键不得复制映射或从旧Screen编码模式；忽略／拒绝不花输入身份，合法按键沿同一原native fence／退休信用。Unix字节证据不替代Windows直达控制台API、PasteMsg或实体IME；NoQueuedEvidence不得报written或补发第二通道。
- paste必须整次预付正文／标记及scratch，不借release槽、不抬单块／总池；只补未消费后缀，不追加Enter或重放。Unix raw reader／受控注入不替代Windows真实ConPTY、宿主PasteMsg、Agent及实体剪贴板证据。
- API失败计数不授权fallback；成功部分写只推进原记录offset，最多两次且零进展即止；console操作错误不得伪造written、整键补发、污染正常pipe或因迟到成功重新授权。控制台输入缓冲接受不等于Agent已读取／完成。
- v2原router及其ETX在同worker有序执行，已确认路由才开始一次ETX；API／恢复不确定不补发，closed后不开始迟到ETX，未结束owner持续计费。原shell Generate＋ETX不等于单一OS信号，实际模式／计数和Win32全局锁须单独验证，legacy原调用／bool保持。
- query不计输入回执或退信用，原Request／payload不复制，后继同连接输入不得越过未交接准备；过期／错PID拒绝，晚到不回退更新cache，关闭不早退未结束API owner、不迟到写入。Go与后端各自期限有界且不重置，原shell身份保留；源码／Unix隔离证明不升级Windows模式／锁公平性或完整base验收。
- Preparing交接显式唤醒，输入Main dispatch不等待view writer；capture仍等旧owner且后继不越序。不ACK不获输入权限；回执受阻仍uncertain，不因native已见字节重放或早退额度。固定supervisor／有界批次、无每项任务或writer忙转；Pending按seq汇合首因，原shell保留。完整字节后的受控返回停滞不充作真实Windows慢socket／宿主证据。
- 排空只观察调用时已接管输入，必须等原最终结果／credit／本地Write完成，或明确未开始终结；不消费原Submit结果、不发wire或花序号。观察者取消不取消／重放原输入，不延伸到后来输入；并发观察有界，失败保留首因和已证实written而非伪造成功。UI仍须先关本地接管权限，API不替代有序resize/copy或Windows实机门禁。
- UI回执在原固定writer等待排空，pending不提前归零；排空不确定优先终止，固定安全格式保留typed cause，不继续队列或切目标。新接管冻结不丢弃先前原目标buffer，Switch的下一目标buffer仍有界且只投正确代次；删除／失败旧回执不复活来源。无能力legacy不虚构native完成，UI替身表不提升完整命令／runtime／Windows能力。
- 固定64普通＋1初始化进展包络可容纳原64项buffer及resize，不依赖consumer抢先读腾位；新普通输入不能借最后一格，原鼠标普通／释放数量不放大。不抬高单条文本／帧／native额度，不把局部队列容量当完整A2堆／RSS／OS预算通过。
- 宿主发送权限在当前Session/Run／本地generation／删除代次上单次claim；只有实际Write返回才完成，短写／失败不重放，晚到不转投新目标。保留真实Fd，pending owner直到原尝试结束才归还；request_sent不证明宿主剪贴板接受。
- 用户yank只投原binding并匹配原操作结果，缺失来源有独立期限；订阅不是host许可，首键不因异步调度跑到未订阅状态，无consumer只在本地拒绝并保留连接。native同次不走第二个OS／legacy clipboard出口，policy和有限绑定限制如实记录，未协商指针不执行。
- UI消息队列不充当Screen最终owner；撤销释放未应用画面、迟到publish释放、已take只由既有owner释放；原诊断／被动表单路径仍观察正常frame。不以租约归零宣称整体堆／RSS或Windows已验收。 已知wire拒绝仍消费旧view信用并立即重建；未发送本地拒绝不造capture，不重播原操作。
- 完整声明body在读取／分配前收费，原始数组只转交一次、旧typed view不损坏；普通DecodeView仍复制外部可变输入。control预留不借普通预算、存活owner不提前退费，结束清零并脱敏。已撤权连接的WaitStopped仅有界观察原I/O退出、不取消或重发；Core.Close原阻塞合同与UI Connection.Close不混淆。租约／编解码分配不冒称RSS、TUI反馈或Windows通过。
- 常驻Core在分配前预付；closed、worker退出与operation消费分别核对，早到control不授权提前归还。未计的operation／outbox／channel及native／OS成本仍列为遗留，不把描述符报价提升为完整资源或Windows通过。
- 操作descriptor／完成信号和两份有界控制payload在分配前付费；完成、消费、FIFO出队及原Write退出共同退休。固定queue／event信号容量先预付，不扩大owner或输入上限；真实release使用按下时额度，不把逻辑预算当物理堆／RSS验收。
- 合法gesture关联不代替native scope／共享复制变更代次或Session／Run／删除权限；future up仅填一次真实手势，不重新抢预算、不合成松开。codec通过仍不开放未完成的Main／event／origin与UI路径。
- 未来额度与真实事件合计受原上限约束，不release再take，不把未发生事件排进FIFO；opaque owner取消不重入State、不借其他gesture。press前容量不足是请求拒绝；scope／stream失败及实际Write退休仍保留原合同。组件替身不冒称Native Main／Windows通过。
- 共享copy authority不随坐标或CopyModeState恢复而回退；旧view已知mode-stale且信用退休，重取后新命令与原shell可用。只读画面／空闲与冻结页下live输出不误撤权；不将此stamp单独当未来pointer或Windows权限。
- 原press先付未来yank、提取、Main及Go frame/origin，up不借普通额度；满队列press前拒绝且stream可恢复，新view不恢复旧gesture。原8MiB内的1MiB事件窗口与16KiB控制窗口覆盖接收和进展，父预留等reader/全部owner退休；限额不提高。只调用一次经身份复核的host替身Write，无原生clipboard第二出口或删除后输入。纯UI cancel、wheel/policy、物理资源/完整公平性、C/D与Windows仍分别列门禁，不提升为完整验收。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

说明：具体替换字形不在此硬编码；判定不崩溃、有界处理和可恢复。 ADR-0097原copy-pointer取消：按下尚未applied/credit时不发送；纯UI取消、修饰变化、焦点/resize/Run切换先seal motion并按原FIFO退休，无合成up/yank，peer ABA后只释放原owner且不清共享选区；66次取消不耗尽64个未来事件槽。执行前Context满池是明确拒绝，副作用开始后的错误不转为not-sent。Windows／A完整资源／公平性／C／D设计门禁保持。 ADR-0097 wheel-v1：宿主修饰/坐标保留，原Main决定历史state或实际mouse native fence；state与received/native_written不可互借，旧alternate/页原点/authority拒绝。无报告不制造方向键/Enter；legacy modified wheel明确拒绝。后继本地准入失败不先毁原copy未来owner，满Go/native池原up可继续。完整A/B自动同步/公平性、C和Windows D门禁保持。 ADR-0097 clipboard-off：完整负订阅观察后允许本地copy导航/search/手势与内部buffer，host yank=0、同次legacy系统出口抑制；on而未订阅/未注册consumer仍拒绝。off/on策略变化撤销旧手势，即使新view与同选区也不得重授权。Source/Connection原Run及删除代次、owner归零分别回归；不升级Windows或全A/B/C/D验收。


### TC-TRM-022

**被动预览中的控制序列不会越权改变宿主**

- 功能：[FL-002](../COVERAGE.md#fl-002)、[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-06](../COVERAGE.md#fr-06)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M3 / windows_e2e
- 类型：security、negative
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-009](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-VT](../FIXTURES_AND_FAULTS.md#fx-vt)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在隔离环境让目标输出合成 OSC 标题、剪贴板与超链接序列，只打开被动预览。
2. 检查外层终端标题/测试剪贴板是否被改变，记录可疑序列显示方式。

#### 预期与不变量

- 预览按已明确的控制序列处理策略展示；不能把未审查的输出直接扩展为管理操作。
- 对宿主标题/剪贴板等副作用有明确允许范围与验证结果，未定策略前不判通过。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

说明：该项是预览信任边界设计门槛；不改变全屏 attach 中终端自身明示的功能策略。


### TC-UI-001

**英文石墨灰逻辑 Tab 工作区、侧栏和快捷栏**

- 功能：[FL-003](../COVERAGE.md#fl-003)
- 需求：[FR-03](../COVERAGE.md#fr-03)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0001](../../adr/0001-architecture-and-reuse.md)、[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0014](../../adr/0014-upstream-ui-tabs-and-general-terminals.md)、[ADR-0017](../../adr/0017-sidebar-density-preferences.md)、[ADR-0022](../../adr/0022-default-group-sidebar-navigation.md)、[ADR-0027](../../adr/0027-persistent-workspace-split.md)、[ADR-0034](../../adr/0034-configured-footer-modes.md)、[ADR-0035](../../adr/0035-pinned-source-display-colors.md)、[ADR-0036](../../adr/0036-framework-color-profile-display.md)、[ADR-0037](../../adr/0037-directory-pickers-and-bounded-recents.md)、[ADR-0041](../../adr/0041-minimal-workspace-and-iterm-appearance.md)、[ADR-0101](../../adr/0101-copy-notice-keeps-live-input-visible.md)、[ADR-0128](../../adr/0128-graphite-workspace.md)、[ADR-0131](../../adr/0131-workspace-without-status-footer.md)、[ADR-0132](../../adr/0132-session-discovery-timeout.md)、[ADR-0134](../../adr/0134-workspace-bottom-notices.md)、[ADR-0135](../../adr/0135-workspace-heading-bands.md)、[ADR-0136](../../adr/0136-workspace-compact-headers-and-divider.md)、[ADR-0137](../../adr/0137-workspace-quiet-mode-feedback.md)
- 优先级 / 阶段 / 层次：P1 / M0 / manual
- 类型：usability、functional
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。
- ADR-0128 的已认可英文稿为工作台视觉基线。系统字体、色彩能力和 Windows 宿主边界须记录实况。

#### 操作步骤

1. 分别以零个、一个和多个会话启动管理器，查看默认页面。
2. 按 ADR-0128／0136／0137 核对分组首行和原生首行、24% 默认分栏、竖线边界及冷蓝焦点。两侧不绘制常驻顶部色带，63×20 堆叠保留第二个会话与 WAIT。用 Ctrl+PgUp/PgDn、侧栏双击／管理 Enter 打开原逻辑视图，管理 n/x 新建或只关闭视图。
3. 管理焦点 S 打开设置，向下选择侧栏密度行，再用左右／h/l 和空格切换 full／compact／minimal／auto；保存成功后退出并重新打开 UI。
4. 管理焦点检查 Workspace 默认组和自定义组计数，Alt+V 往返平铺，1 定位组标题，Enter／右／l／Tab 切换折叠；退出重开检查模式／折叠／密度。
5. 管理 ? 打开五键入门，Tab 切全部快捷键；分别在宽／窄／低窗口用 j/k、方向键、PgUp/PgDn、Ctrl+U/D、Home/End、g/G 到达首尾页，再切回短页。
6. 帮助中点击 Tab／滚轮不操作后台；在短／全帮助分别粘贴 n、q、j、Tab 字符和多行，核对消费整段并关闭，不解释载荷；另用 n、q、Ctrl+C、F6、Ctrl+PgDn、Enter 关闭，核对没有同时新建、退出、切换或向原终端提交；打开前阻塞已接受输入，完成写入后才显示帮助。
7. 在 12／49／63／80／120／160 列核对标题和堆叠。切换 Session 时比较连接中与已连帧的末行、有效终端尺寸和光标，测试键盘／粘贴、末行鼠标与主动搜索提示。
8. 隔离注入状态查询超时、窗格未知和列表漏报。观察冷启动、首次重试、连续失败、手动刷新和成功恢复。按原连接切换活动和后台标签，穿插正式退出、原生流故障及排队切换时目标消失。
9. 在宽窗、短窗和隐藏侧栏中显示及清除底部状态提示，加入一条待办并点击实际提示行。在同一窗口切换原 Session 和触发原生历史搜索，核对终端末行、提示行及底边空隙。
10. 以相同合成数据与尺寸核对主界面管理／终端焦点、空白、连接中、错误和长字段；在各密度选择嵌套组中的会话，检查缩进及元信息整行高亮；鼠标悬停／按住／移出分隔符并缩放，核对粗线和颜色及输入归属。
11. 调整并保存侧栏比例，拖动中观测磁盘不变；用无按钮松开／漏松开后移动等结束，再重开。穿插其他偏好保存、旧回执、写失败和等待退出。
12. 通过隔离 ui.toml v7 加载历史底栏模式 full／compact／minimal／curated，修改主题／密度后重开核对值保持，工作区显示一致；测试终端焦点 S／方向键仍属程序。
13. 在固定来源和产品 TrueColor helper 中分别读取作者色值与实际显示值，逐单元格对照两主题 20 角色及 6 组合；再在真实 View 同时显示原终端 RGB／索引属性，分开检查管理样式和终端内容。
14. 固定 TrueColor／ANSI256／ANSI／ASCII，在来源与产品真实渲染器禁用输入、只写内存，对照 24 颜色／6 组合；再向实际 Model 报告能力，往返有限能力／TrueColor，检查模态、原 Run／草稿和默认色请求／复位包。
15. 在新建／创建分组目录字段对照来源建议：预选与自定义项、浏览／编辑／软选择、Tab 文件系统轮换、非空无效目录留在字段；输入期间延迟扫描，关闭／换字段／新弹窗后交付旧结果。按主题、四能力与宽／窄／低窗口核对浮层和输入焦点。
16. 在实时提示符位于原终端最后一行时拖选合成文字，释放不复制；Ctrl+C复制且保留高亮，再直接Ctrl+V并显式Enter。分别检查真实CopyMode/Selection、焦点、连接、原提示符/草稿和live cursor。

#### 预期与不变量

- 产品内 Tab 是主要会话工作区，活动 Tab 直接操作终端且保留导航；列表／搜索只能辅助组织。
- 布局、比例、颜色、间距及焦点按认可英文稿，记录字符网格、颜色和字形差异。其他弹窗继续按各自 ADR。
- 额外表单按需显示；日常输入使用目标终端原生输入区，不新增管理器聊天输入框。
- 按当前宽高计算 3／2／1 行，紧凑行的状态符号紧跟名称，有程序信息才另起元信息行。Auto 不依赖上次密度，28 列以下退到标题。偏好只写状态目录 ui.toml，不写启动模板／Run 或终端输入，UI 重开恢复已保存选项。
- 默认组标题一行；ui.toml v7 串行保存整份偏好，旧 v1–v6 加载不改写，显式修改才升级；模式／折叠不改变原 Run 或终端输入。
- 帮助还原来源居中紫框、标题／分区／键列角色及短／全列表切换，全部实际命令可滚动到达；末页不显示下方更多，来源与中文换行差异如实记录。
- 帮助消费关闭键一次，粘贴消费整段并关闭、鼠标留在帮助，不操作后台；原 Tab／Session/Run、CLI 草稿、偏好及生命周期不改，不提供未实现业务的虚假快捷键。
- 按 ADR-0131／0137 只在 Help 展示快捷键。物理末行显示低调 Terminal 或高亮 Navigation，并与实际临时状态、可点击待办共享。普通切换时底行逐帧保持，额外空行取消。终端末行显示、光标、主动历史搜索与输入仍按终端区域路由，消息变化和悬停不触发 resize 或终端写入。
- 查询超时显示稳定提示并退避，手动刷新可使用空闲查询槽。冷启动区分等待和已确认空列表，未知或暂时漏报时凭原生连接证据保持原输入。真实退出或流失败撤销权限，切换到无效目标不得显示前一标签的画面或重放输入。
- 默认分组使用大写、粗体和强调色的 WORKSPACE。常规分组布局中会话名比父组文字向右三格，程序元信息随卡片缩进。平铺沿用原对齐，深层或窄栏优先保留名称及 WAIT／!。选中与活动卡片保持完整 surface 背景。分隔符常态为高对比粗竖线，终端可输入时用焦点色，悬停／拖动时切换实心分隔符。各态贯穿正文。缓存画面只在能于既有上方留白标记只读时显示，缓存末行及活动视口坐标保持。移出／几何变化清除过期悬停。
- ui.toml 自 v4 的 0 自动／10–90 手动合同保持；旧 v1–v6 加载不改写，显式保存升级 v7，旧 max-v6 读写拒绝 v7。拖动结束仅保存最后预览一次，不依赖松开坐标；运动预览不夹带进其他整份保存，旧成功不回退较新比例，失败恢复旧有效值、显示错误并取消等待退出。终端键仍只输入原 Run。
- 历史底栏设置在其他整份保存中保留，其值不影响工作区显示。旧 v1–v6 加载及显式升级合同保持，旧程序仍拒读 v7。
- 非工作台的来源兼容色按原规则，工作台深色栏目使用批准稿取样的显式石墨灰色值。测试分开比较角色和终端内容属性。原终端 RGB／索引颜色、身份与输入不改；16／256 色、Windows／字体／恢复和整体视觉仍需独立证据，前轮差异档案保留。
- 四能力各 30 项固定显示角色精确一致，ANSI／256 比较调色板索引而非用户终端的绝对 RGB；无色去管理属性，作者 tokens 与原终端屏幕属性不改。有限模式不请求 RGB 默认色，未知／坏能力不覆盖已知值；默认色包复位不冒充实际恢复，用户自定义调色板／Windows／完整视觉仍需独立执行。
- 分组 Tab/Enter 只采纳不提交，Esc 先隐藏；新建自定义项回编辑，实际项 Enter 采纳并下一项。自动扫描仅路径形查询、显式 Tab 可补齐普通相对目录，单次至多 10000 条／20 候选，至多一个实际扫描／一个最新待发；迟到结果不改新输入，极小视口恢复编辑焦点。最近目录按 backend scope 分离，成功明确启动后才记录，20 条／4096 字节／192 KiB；坏版本拒绝覆盖，保存失败不重复启动。独立 UI 建议缓存不充当历史或备份内容，ui.toml v7／SQLite v5 不变。
- 复制已完成且后端退出CopyMode后，信息通知不覆盖实时末行或隐藏原光标；新输入经原FIFO接管后清掉旧信息。管理复制通知及真实失败/在途/重连/只读保持可见，不能伪造模式/光标或重放输入。原生backend受控输出与实体系统剪贴板分开记证，后者完整备份/验证恢复，私人正文不落盘。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-UI-002

**空列表的引导与 Enter 边界**

- 功能：[FL-003](../COVERAGE.md#fl-003)
- 需求：[FR-03](../COVERAGE.md#fr-03)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0001](../../adr/0001-architecture-and-reuse.md)、[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0022](../../adr/0022-default-group-sidebar-navigation.md)、[ADR-0023](../../adr/0023-persistent-groups-and-membership.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：boundary、negative、usability
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)、[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在无会话状态启动，依次按 Enter、方向键、搜索和取消。
2. 通过明确的新建入口创建第一个会话。
3. 零会话 grouped 模式选择标题并展开／折叠，再切 flat 后使用明确的新建入口。
4. 零会话用 g 创建根组／子组并重开；取消后核对无 Run，空组仍保留。

#### 预期与不变量

- 无选中对象时不会 attach 到默认/其他 namespace 会话，不报数组越界。
- 新建入口可发现，取消不会产生假会话，创建后列表选中实际新对象。
- 零会话可显示默认组计数 0；标题 Enter 只改变展开状态，不启动会话；新建始终使用明确入口。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-UI-003

**长名称与 CJK 列宽不遮挡关键状态**

- 功能：[FL-003](../COVERAGE.md#fl-003)
- 需求：[FR-03](../COVERAGE.md#fr-03)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0001](../../adr/0001-architecture-and-reuse.md)、[ADR-0005](../../adr/0005-dependency-lifecycle-and-upgrades.md)、[ADR-0023](../../adr/0023-persistent-groups-and-membership.md)、[ADR-0016](../../adr/0016-tab-workspaces-and-input-ownership.md)
- 优先级 / 阶段 / 层次：P1 / M2 / windows_e2e
- 类型：boundary、usability、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 加载空名错误样本、长英文/中文/emoji 名称及相似前缀名称的数据。
2. 在正常与窄窗口查看列表、状态和完整名称入口。
3. 打开空的分组、新建和搜索表单，在宽／窄视口查看中文占位提示和真实光标，再输入文字核对原字段值。
4. 使用长 ASCII／CJK／组合字符／keycap／ZWJ 标题、超长目录路径及同前缀名称，在四种卡片密度下缩放并点击元信息后 Enter 打开。对照固定源首行裁切和元信息末行；另测路径控制序列。

#### 预期与不变量

- 名称按显示规则截断/换行且不破坏列边界，当前选择与运行状态仍可辨认。
- 查看详情能取得实际名称/稳定身份，不凭截断文本将同名前缀会话混为一项。
- 空中文占位提示不输出 NUL／破坏单元格边界；显示适配不改变 Value、焦点、真实 Cursor 或实际终端输入。
- 卡片首行沿源空尾裁切，元信息独立省略，完整行背景和宽高不溢出。原命令路径不变，程序标签先去控制序列再取完整路径 basename 后有界显示；可见重名仍有身份提示。选中／点击／Enter 绑定原 Session/Run，原终端草稿不被提交／重放；源文字合同、原始组件与真实桌面分别记账。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-UI-004

**窄窗口与最小布局退化**

- 功能：[FL-003](../COVERAGE.md#fl-003)
- 需求：[FR-03](../COVERAGE.md#fr-03)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0001](../../adr/0001-architecture-and-reuse.md)、[ADR-0005](../../adr/0005-dependency-lifecycle-and-upgrades.md)、[ADR-0017](../../adr/0017-sidebar-density-preferences.md)、[ADR-0022](../../adr/0022-default-group-sidebar-navigation.md)、[ADR-0023](../../adr/0023-persistent-groups-and-membership.md)、[ADR-0027](../../adr/0027-persistent-workspace-split.md)、[ADR-0016](../../adr/0016-tab-workspaces-and-input-ownership.md)、[ADR-0074](../../adr/0074-bounded-instruction-snippets.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：boundary、usability
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-009](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 按已确认最小尺寸及其前后边界启动/resize 管理界面。
2. 打开新建和发送表单，导航到确认/取消以及错误字段。
3. 在 grouped／flat 与四种密度下缩放窗口，点击组标题／会话元信息，滚动至末尾并 Enter 打开目标。
4. 创建嵌套组，在 g 名称／目录及 M 移动列表中缩放、切字段、滚动选择；核对真实光标和末项可见。
5. 调整并保存侧栏比例，拖动中观测磁盘不变；用无按钮松开／漏松开后移动等结束，再重开。穿插其他偏好保存、旧回执、写失败和等待退出。
6. 使用长 ASCII／CJK／组合字符／keycap／ZWJ 标题、超长目录路径及同前缀名称，在四种卡片密度下缩放并点击元信息后 Enter 打开。对照固定源首行裁切和元信息末行；另测路径控制序列。
7. 在 120/63/49/32 列和 32/20/12/10 行验证片段搜索／预览与长正文滚动；缩至 12 列 3 行后尝试确认。

#### 预期与不变量

- 支持尺寸内没有不可到达的主要动作或相互覆盖的输入字段。
- 低于支持尺寸时明确提示/采用已设计退化布局，不崩溃、不误发输入。
- 侧栏设置短窄窗口保留当前选项和保存错误；Auto 按当前会话项与可用空间重算，不振荡。最低全局支持尺寸仍按 O-009 另行决定。
- 一行组标题与 1–3 行卡片共用渲染命中矩形，缩放或滚动不导致打开相邻 Session。
- ui.toml v4 的 0 自动／10–90 手动保持选择；旧 v1–v3 加载不改写，显式保存才升级，旧版拒读 v4。拖动结束仅保存最后预览一次，不依赖松开坐标；运动预览不夹带进其他整份保存，旧成功不回退较新比例，失败恢复旧有效值、显示错误并取消等待退出。终端键仍只输入原 Run。
- 卡片首行沿源空尾裁切，元信息独立省略，完整行背景和宽高不溢出。原命令路径不变，程序标签先去控制序列再取完整路径 basename 后有界显示；可见重名仍有身份提示。选中／点击／Enter 绑定原 Session/Run，原终端草稿不被提交／重放；源文字合同、原始组件与真实桌面分别记账。
- 片段帧与光标不溢出；小于片段可确认尺寸只提示放大，不能在预览不可见时粘贴。原终端正文和显示投影分开。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- 布局边界：`["B_UI_MIN_COLS-1", "B_UI_MIN_COLS", "B_UI_MIN_ROWS-1", "B_UI_MIN_ROWS"]`


### TC-UI-005

**对话框验证错误保留用户上下文**

- 功能：[FL-003](../COVERAGE.md#fl-003)
- 需求：[FR-01](../COVERAGE.md#fr-01)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0001](../../adr/0001-architecture-and-reuse.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0017](../../adr/0017-sidebar-density-preferences.md)、[ADR-0022](../../adr/0022-default-group-sidebar-navigation.md)、[ADR-0023](../../adr/0023-persistent-groups-and-membership.md)
- 优先级 / 阶段 / 层次：P1 / M1 / windows_e2e
- 类型：functional、negative、usability
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)、[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在新建表单填写多字段，只让一个字段无效后提交。
2. 修正错误字段，再取消或成功提交。
3. 令独立侧栏偏好不可替换，改变密度后核对错误、原偏好及原有效密度，再恢复写入并显式重试。
4. 延迟导航偏好保存并同时改密度；保存中管理 q 退出，再分别令保存成功／失败。
5. 保存折叠尚未返回时切 Tab 揭示嵌套目标，核对没有新增偏好写入；分组提交失败后返回刷新核对，禁止自动重试。

#### 预期与不变量

- 错误靠近或清楚指向对应字段，其他已填内容不被清空。
- 修正、取消和成功提交不会重复触发创建；焦点始终可定位。
- 未保存时保持原有效值、清理临时文件且仍能返回管理；不自动重试，不把设置键或粘贴转投原终端。
- 整份偏好无并发写入或字段覆盖；管理退出等待已接受保存，失败保留上次有效值并留在界面显示错误，显式 q 可退出。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-UI-006

**状态含义不只依赖颜色**

- 功能：[FL-003](../COVERAGE.md#fl-003)
- 需求：[FR-03](../COVERAGE.md#fr-03)、[FR-12](../COVERAGE.md#fr-12)
- 决策：[ADR-0001](../../adr/0001-architecture-and-reuse.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0005](../../adr/0005-dependency-lifecycle-and-upgrades.md)、[ADR-0104](../../adr/0104-quiet-terminal-neutral-marker.md)
- 优先级 / 阶段 / 层次：P1 / M2 / manual
- 类型：usability、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 加载 starting、存活但工作未知、已退出、投递未知等合成状态。
2. 在单色/低色能力及明暗背景的已支持配置下查看。

#### 预期与不变量

- 状态仍有文字或符号区分，unknown 不以成功色单独暗示完成。
- 当前选择、错误和禁用入口可辨认，字体/配色变更不改变状态语义。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

说明： ADR-0104：健康、鲜活、完整且无显式程序状态时，静默圆点只代表终端安静；原始Agent状态保持unknown，不授予ready或自动输入权。


### TC-UI-007

**预览只更新当前选择的会话**

- 功能：[FL-003](../COVERAGE.md#fl-003)
- 需求：[FR-03](../COVERAGE.md#fr-03)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0001](../../adr/0001-architecture-and-reuse.md)、[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)
- 优先级 / 阶段 / 层次：P0 / M2 / windows_e2e
- 类型：concurrency、state
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-FAULT](../FIXTURES_AND_FAULTS.md#fx-fault)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 让 A/B 输出不同序列标记，在列表中快速切换选择。
2. 在迟到的 A 预览返回时已选中 B，检查主预览与标题。

#### 预期与不变量

- 迟到数据不会画到 B 的标题下；显示内容的 Session/Run 与当前选择匹配。
- 列表导航不发送终端输入，不因预览刷新自动 attach。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-UI-008

**预览读取失败时管理操作仍可用**

- 功能：[FL-003](../COVERAGE.md#fl-003)
- 需求：[FR-03](../COVERAGE.md#fr-03)、[FR-12](../COVERAGE.md#fr-12)
- 决策：[ADR-0001](../../adr/0001-architecture-and-reuse.md)、[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)
- 优先级 / 阶段 / 层次：P1 / M2 / windows_e2e
- 类型：negative、recovery
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-FAULT](../FIXTURES_AND_FAULTS.md#fx-fault)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 使当前预览 capture 返回可控错误/暂时延迟，保持另一个会话健康。
2. 进行搜索、切换、查看错误和重试。

#### 预期与不变量

- 预览错误关联正确目标，不冻结整个 UI，也不显示旧缓存为新鲜成功结果。
- 其他会话仍可选择操作；重试不会自动重启 agent。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-UI-009

**Charm v2 键盘事件适配无重复动作**

- 功能：[FL-003](../COVERAGE.md#fl-003)
- 需求：[FR-03](../COVERAGE.md#fr-03)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0001](../../adr/0001-architecture-and-reuse.md)、[ADR-0005](../../adr/0005-dependency-lifecycle-and-upgrades.md)、[ADR-0017](../../adr/0017-sidebar-density-preferences.md)、[ADR-0022](../../adr/0022-default-group-sidebar-navigation.md)、[ADR-0027](../../adr/0027-persistent-workspace-split.md)、[ADR-0028](../../adr/0028-explicit-visible-pane-copy.md)、[ADR-0032](../../adr/0032-persisted-dark-light-ui-themes.md)、[ADR-0033](../../adr/0033-observed-system-ui-theme.md)
- 优先级 / 阶段 / 层次：P0 / M0 / contract
- 类型：compatibility、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-UNIT](../ENVIRONMENTS.md#env-unit)
- 夹具：[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 对迁入的列表和表单发送单次按下、长按重复、键释放序列。
2. 核对选择步数、文本追加次数与提交次数，再回放同一序列。
3. 延迟折叠保存，连续左键及 Alt+V 往返；在终端焦点按 Alt+V，核对目标实际输入。
4. 记录 Caps Lock／输入布局，对照 Unicode、SendKeys 和原生 VK 的实际控制台字符及框架 Code/Text/Mod/String；分别在管理与终端焦点核对大写 S，并还原锁定状态。
5. 调整并保存侧栏比例，拖动中观测磁盘不变；用无按钮松开／漏松开后移动等结束，再重开。穿插其他偏好保存、旧回执、写失败和等待退出。
6. 管理 V 复制所选 B、活动 Tab 保持 A；穿插原生复制事件、切 Tab、原 Run 替换、重复同代次旧完成及超限／C1／损坏文字；观察实际 OSC52 请求与子程序输入。
7. 管理 S 进入主题首行／密度次行，切 Dark/Light/System 并快速混合密度选择、等待关闭／写失败／旧回执；旧 v1–v5 只读与 v6 显式保存重开，核对原 Run 和显式终端颜色，分开记录模型与真实桌面。
8. System 在合法／非法 COLORFGBG 和 Windows 隔离测试键下验证初值与变更通知；快速切到显式主题再切回，延迟打开／关闭并重放旧回执。真实 OS 主题／桌面改变须另授权，不以测试键代替。

#### 预期与不变量

- 按下/释放/重复事件按 v2 输入模型正确处理，单次 Enter 不重复创建或重复进入。
- 测试断言用户可见行为和事件效果，不只验证编译成功或 import 版本。
- 稳定 v2 空格事件只轮换一次；管理 S 与终端字面 S 分离，设置保存串行并保留最新选择。
- 重复左键保持折叠意图；快速选择最后状态有序保存；终端 Alt+V 不切管理侧栏。
- 实际文本 S 与 s 按声明的大小写合同处理；VT 的 shift+s 不作为硬件 Shift 证据；输入前端未交付或日志缺口保留未决，不新增猜测别名。
- ui.toml v4 的 0 自动／10–90 手动保持选择；旧 v1–v3 加载不改写，显式保存才升级，旧版拒读 v4。拖动结束仅保存最后预览一次，不依赖松开坐标；运动预览不夹带进其他整份保存，旧成功不回退较新比例，失败恢复旧有效值、显示错误并取消等待退出。终端键仍只输入原 Run。
- 新鲜捕获只读原 pane 当前页，不用旧预览、历史或 manager 装饰；空／超限／截断／损坏文字不提交，C1 控制沿源规范化。V 终端焦点保持原文字；两个复制来源最多单 host 提交，独立令牌拒绝旧回执，排队目标重核，未发送旧代次不重放。请求输出不是系统剪贴板已保存，原生桌面另验。
- 主题与密度串行整份保存，成功后应用，失败保留旧配色、可见错误且取消等待关闭；旧密度接口不能假存主题，旧程序拒读 v6。20 个颜色值及合成帧不是完整视觉或 Windows 恢复接受；完整设置与 Windows System 视觉／原生通知保持未验，原终端显式属性和身份不变。
- 每 UI 一阶段、一待消费最新观测、一读取，关闭完成才重建；旧／重复结果无效。未知保留最后配色／首次 Dark，错误不泄露来源数据；观测不保存解析主题或写终端，打开表单文字／光标／焦点保留。COLORFGBG 持续优先是明确源差异；原生／桌面证据独立。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-UI-010

**Charm v2 View 与布局尺寸回归**

- 功能：[FL-003](../COVERAGE.md#fl-003)
- 需求：[FR-03](../COVERAGE.md#fr-03)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0001](../../adr/0001-architecture-and-reuse.md)、[ADR-0005](../../adr/0005-dependency-lifecycle-and-upgrades.md)、[ADR-0017](../../adr/0017-sidebar-density-preferences.md)、[ADR-0014](../../adr/0014-upstream-ui-tabs-and-general-terminals.md)、[ADR-0016](../../adr/0016-tab-workspaces-and-input-ownership.md)
- 优先级 / 阶段 / 层次：P1 / M0 / contract
- 类型：compatibility、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-UNIT](../ENVIRONMENTS.md#env-unit)
- 夹具：[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 用固定会话数据与终端尺寸渲染迁入的列表、预览与弹窗。
2. 在宽/窄和中文名称矩阵中比较布局语义、裁切边界及可用操作。
3. 对照四种侧栏密度与设置 radio 选项、实际命中行高和短窗选中项，重复相同尺寸计算再缩放。
4. 以固定上游实际帧校对工作区边框／页脚行带、设置和新建外宽、首次／普通上下留白，以及 27／49／63 列帮助与焦点提示。
5. 按管理／终端／组／空白／连接／错误／长字段／悬停／拖动状态与八组宽高生成实际主界面帧；比较嵌套卡片背景和分隔符可见单元格角色，而非仅搜索 ANSI 字符串，独立记录 v1/v2 的精确序列化差异。
6. 在新建四字段、会话／组改名、分组名称／目录和搜索中输入长 ASCII 及中文／组合字符／ZWJ emoji／keycap；分别停在末尾和中部，120→63→49→27 列及 12 行往返缩放后继续编辑。
7. 使用长 ASCII／CJK／组合字符／keycap／ZWJ 标题、超长目录路径及同前缀名称，在四种卡片密度下缩放并点击元信息后 Enter 打开。对照固定源首行裁切和元信息末行；另测路径控制序列。

#### 预期与不变量

- v2 View 返回与声明式终端状态生效，布局不丢失主体或叠加旧帧。
- 上游体验为还原基线；v1→稳定 v2 外宽语义等必要差异逐项说明并评审，未经接受的视觉裁剪保留待改。
- 缩放保留完整字段值、逻辑插入位置和焦点；可容纳的字段中原插入位置与可见真实光标一致，末尾不落到裁剪／边框。keycap 视图按完整 grapheme 投影，不静默改写组件 rune 插入位置；模型、原生套件、隔离 ConPTY 和真实桌面证据分开记账。
- 卡片首行沿源空尾裁切，元信息独立省略，完整行背景和宽高不溢出。原命令路径不变，程序标签先去控制序列再取完整路径 basename 后有界显示；可见重名仍有身份提示。选中／点击／Enter 绑定原 Session/Run，原终端草稿不被提交／重放；源文字合同、原始组件与真实桌面分别记账。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-UI-011

**Charm v2 配套组件的粘贴与颜色回归**

- 功能：[FL-003](../COVERAGE.md#fl-003)
- 需求：[FR-03](../COVERAGE.md#fr-03)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0001](../../adr/0001-architecture-and-reuse.md)、[ADR-0005](../../adr/0005-dependency-lifecycle-and-upgrades.md)、[ADR-0032](../../adr/0032-persisted-dark-light-ui-themes.md)、[ADR-0033](../../adr/0033-observed-system-ui-theme.md)、[ADR-0034](../../adr/0034-configured-footer-modes.md)、[ADR-0035](../../adr/0035-pinned-source-display-colors.md)、[ADR-0036](../../adr/0036-framework-color-profile-display.md)
- 优先级 / 阶段 / 层次：P1 / M0 / windows_e2e
- 类型：compatibility、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在使用到的 Bubbles v2 输入组件内粘贴中文/多行文本，切换焦点并触发重绘。
2. 切换已支持主题/终端颜色能力，检查输入框和错误样式。
3. 管理 S 进入主题首行／密度次行，切 Dark/Light/System 并快速混合密度选择、等待关闭／写失败／旧回执；旧 v1–v6 只读与 v7 显式保存重开，核对原 Run 和显式终端颜色，分开记录模型与真实桌面。
4. System 在合法／非法 COLORFGBG 和 Windows 隔离测试键下验证初值与变更通知；快速切到显式主题再切回，延迟打开／关闭并重放旧回执。真实 OS 主题／桌面改变须另授权，不以测试键代替。
5. 通过隔离 ui.toml v7 配置 full／compact／minimal／curated，50 列前后、70／100／101／160 列及组／空列表／不可连接行核对；修改主题／密度后重开，测试终端焦点 S／方向键仍属程序。
6. 在固定来源和产品 TrueColor helper 中分别读取作者色值与实际显示值，逐单元格对照两主题 20 角色及 6 组合；再在真实 View 同时显示原终端 RGB／索引属性，分开检查管理样式和终端内容。
7. 固定 TrueColor／ANSI256／ANSI／ASCII，在来源与产品真实渲染器禁用输入、只写内存，对照 24 颜色／6 组合；再向实际 Model 报告能力，往返有限能力／TrueColor，检查模态、原 Run／草稿和默认色请求／复位包。

#### 预期与不变量

- 组件行为与已定输入合同一致，无 v1/v2 消息类型不匹配导致的吞键或重复输入。
- 颜色适配不会让文本消失或布局改变成不可操作状态。
- 主题与密度串行整份保存，成功后应用，失败保留旧配色、可见错误且取消等待关闭；旧密度接口不能假存主题，旧程序拒读 v7。20 个颜色值及合成帧不是完整视觉或 Windows 恢复接受；完整设置与 Windows System 视觉／原生通知保持未验，原终端显式属性和身份不变。
- 每 UI 一阶段、一待消费最新观测、一读取，关闭完成才重建；旧／重复结果无效。未知保留最后配色／首次 Dark，错误不泄露来源数据；观测不保存解析主题或写终端，打开表单文字／光标／焦点保留。COLORFGBG 持续优先是明确源差异；原生／桌面证据独立。
- 默认 full 仍宽度自适应，compact／minimal 强制对应层级，curated 最多三个真实上下文动作并保留最后 S／?；窄于 50 列沿既有提示。配置经其他整份保存保留，旧 v1–v6 只读／显式升级且旧程序拒读 v7；来源配置归一化与精确 SGR 差异单列，不把 112 模型帧或 144 来源参考状态当作 Windows／整帧接受。
- 作者 20 色保持；仅样式构造的 token 显示副本映射 Dark accent／Light dim 两个已测来源值，20 角色和 6 组合精确匹配，不使用 RGB 容差。原终端 RGB／索引颜色、身份与输入不改；16／256 色、Windows／字体／恢复和整体视觉仍需独立证据，前轮差异档案保留。
- 四能力各 30 项固定显示角色精确一致，ANSI／256 比较调色板索引而非用户终端的绝对 RGB；无色去管理属性，作者 tokens 与原终端屏幕属性不改。有限模式不请求 RGB 默认色，未知／坏能力不覆盖已知值；默认色包复位不冒充实际恢复，用户自定义调色板／Windows／完整视觉仍需独立执行。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-UI-012

**真实运行视觉验收及来源可追溯**

- 功能：[FL-003](../COVERAGE.md#fl-003)
- 需求：[FR-03](../COVERAGE.md#fr-03)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0001](../../adr/0001-architecture-and-reuse.md)、[ADR-0005](../../adr/0005-dependency-lifecycle-and-upgrades.md)、[ADR-0014](../../adr/0014-upstream-ui-tabs-and-general-terminals.md)、[ADR-0032](../../adr/0032-persisted-dark-light-ui-themes.md)、[ADR-0033](../../adr/0033-observed-system-ui-theme.md)、[ADR-0034](../../adr/0034-configured-footer-modes.md)、[ADR-0035](../../adr/0035-pinned-source-display-colors.md)、[ADR-0036](../../adr/0036-framework-color-profile-display.md)
- 优先级 / 阶段 / 层次：P1 / M0 / manual
- 类型：usability、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)、[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在相同尺寸、字体、主题与合成数据下并排核对固定 Agent Deck 源码版本与当前 Windows 构建。
2. 展示新建、Tab 切换、普通 shell／CLI 与 agent 原生输入、弹窗和辅助 attach 返回流程。
3. 列出来源文件／上游提交／修改点与必要差异，由用户评审布局比例、颜色、间距、键鼠及焦点交互。
4. 若采用来源终端单元格回放，保留原始 ANSI／文本／光标与哈希，显式核验编码、实际列行、字体主题及逐行结果；编码错误和末格差异不能算作一致。
5. 管理 S 进入主题首行／密度次行，切 Dark/Light/System 并快速混合密度选择、等待关闭／写失败／旧回执；旧 v1–v6 只读与 v7 显式保存重开，核对原 Run 和显式终端颜色，分开记录模型与真实桌面。
6. System 在合法／非法 COLORFGBG 和 Windows 隔离测试键下验证初值与变更通知；快速切到显式主题再切回，延迟打开／关闭并重放旧回执。真实 OS 主题／桌面改变须另授权，不以测试键代替。
7. 通过隔离 ui.toml v7 配置 full／compact／minimal／curated，50 列前后、70／100／101／160 列及组／空列表／不可连接行核对；修改主题／密度后重开，测试终端焦点 S／方向键仍属程序。
8. 在固定来源和产品 TrueColor helper 中分别读取作者色值与实际显示值，逐单元格对照两主题 20 角色及 6 组合；再在真实 View 同时显示原终端 RGB／索引属性，分开检查管理样式和终端内容。
9. 固定 TrueColor／ANSI256／ANSI／ASCII，在来源与产品真实渲染器禁用输入、只写内存，对照 24 颜色／6 组合；再向实际 Model 报告能力，往返有限能力／TrueColor，检查模态、原 Run／草稿和默认色请求／复位包。

#### 预期与不变量

- 评审材料来自当前构建且可复现，不能拿旧图稿或上游视频替代。
- 记录接受/需修改项与对应版本；来源清单能证明实际复用范围，不声称未统计的复用比例。
- 逐项记录还原结果与差异原因；仅沿用配色或局部布局代码不构成完整体验还原，缺少真实 agent 时明确保留待测。
- 来源运行平台、回放、真实 Windows 产品与用户评审分别留证；不以静态回放或 fixture 推定上游 Windows、真实 agent 或完整视觉通过。
- 主题与密度串行整份保存，成功后应用，失败保留旧配色、可见错误且取消等待关闭；旧密度接口不能假存主题，旧程序拒读 v7。20 个颜色值及合成帧不是完整视觉或 Windows 恢复接受；完整设置与 Windows System 视觉／原生通知保持未验，原终端显式属性和身份不变。
- 每 UI 一阶段、一待消费最新观测、一读取，关闭完成才重建；旧／重复结果无效。未知保留最后配色／首次 Dark，错误不泄露来源数据；观测不保存解析主题或写终端，打开表单文字／光标／焦点保留。COLORFGBG 持续优先是明确源差异；原生／桌面证据独立。
- 默认 full 仍宽度自适应，compact／minimal 强制对应层级，curated 最多三个真实上下文动作并保留最后 S／?；窄于 50 列沿既有提示。配置经其他整份保存保留，旧 v1–v6 只读／显式升级且旧程序拒读 v7；来源配置归一化与精确 SGR 差异单列，不把 112 模型帧或 144 来源参考状态当作 Windows／整帧接受。
- 作者 20 色保持；仅样式构造的 token 显示副本映射 Dark accent／Light dim 两个已测来源值，20 角色和 6 组合精确匹配，不使用 RGB 容差。原终端 RGB／索引颜色、身份与输入不改；16／256 色、Windows／字体／恢复和整体视觉仍需独立证据，前轮差异档案保留。
- 四能力各 30 项固定显示角色精确一致，ANSI／256 比较调色板索引而非用户终端的绝对 RGB；无色去管理属性，作者 tokens 与原终端屏幕属性不改。有限模式不请求 RGB 默认色，未知／坏能力不覆盖已知值；默认色包复位不冒充实际恢复，用户自定义调色板／Windows／完整视觉仍需独立执行。

#### 需要的证据

- 当前 Windows 构建运行截图/录屏、构建身份。
- UI 评审结论、未解决问题与实际迁入来源清单。


### TC-FOC-001

**管理器表单输入不泄漏给 agent**

- 功能：[FL-012](../COVERAGE.md#fl-012)
- 需求：[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0001](../../adr/0001-architecture-and-reuse.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0074](../../adr/0074-bounded-instruction-snippets.md)
- 优先级 / 阶段 / 层次：P0 / M1 / windows_e2e
- 类型：functional、negative
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. A/B 均运行输入记录 fixture，在管理器打开新建或通信草稿表单。
2. 输入唯一文本、Tab、方向键并取消；查看两个 agent 的输入记录。
3. 打开 F7 指令片段库，输入／粘贴查询、切换预览并取消；再明确预览／确认一个合成片段。

#### 预期与不变量

- 管理器编辑只改变当前表单，A/B 均未收到正文或按键。
- 取消不会产生发送或提交动作，返回后列表焦点明确。
- 查询、导航和确认键不进目标；只有明确确认的原文通过原终端一次 Paste，不追加 Enter。多行可能由 shell 执行，应显示提示。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-FOC-002

**attach 输入不同时触发管理命令**

- 功能：[FL-012](../COVERAGE.md#fl-012)
- 需求：[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M1 / windows_e2e
- 类型：functional、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。
- 最终键绑定已固定；测试使用实际产品配置。

#### 操作步骤

1. 进入 A attach，在目标内输入与管理器快捷键相同的普通字符/组合。
2. 核对 A 输入与后台新建、停止、发送动作日志。

#### 预期与不变量

- 除明确保留的 detach 入口外，目标输入不被管理器再次消费。
- 不会意外停止 B、打开管理器表单或创建新 Run。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-FOC-003

**跨会话草稿各自保留且目标不串用**

- 功能：[FL-012](../COVERAGE.md#fl-012)
- 需求：[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0001](../../adr/0001-architecture-and-reuse.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0074](../../adr/0074-bounded-instruction-snippets.md)、[ADR-0075](../../adr/0075-numbered-open-tab-shortcuts.md)
- 优先级 / 阶段 / 层次：P0 / M2 / windows_e2e
- 类型：state、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 分别为 A/B 编辑不同的管理器草稿，反复切换并重命名会话。
2. 回到 A 检查草稿，再显式提交到已经确认的目标。
3. 在活动 A 且侧栏选中 B 时打开片段；加载中取消、全局唤起、原 Run 替换、连接失败和 copy/search 模式分别复验。
4. 通过 Alt+1～9 在已打开视图中直达，验证缺失位置、Tab 排序／关闭、分组折叠、原输入在途及模态；核对原 Run 与草稿。

#### 预期与不变量

- 草稿按稳定 Session 关联，不因名称或列表顺序变化串到 B。
- 提交只使用当前确认的草稿和目标；未提交的 B 草稿保持原样。
- 片段以明确展示的活动原 Session/Run/pane/view 为目标；取消／旧回执不重开；身份或连接变化不写入、不在重连后重放。
- 按当前 Tab 位置选择原身份，缺失不循环／新建／写入；原输入先排空，切换中不改投，焦点／侧栏显隐保持，临时揭示不保存。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-FOC-004

**管理器草稿不覆盖子终端未提交输入**

- 功能：[FL-012](../COVERAGE.md#fl-012)
- 需求：[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0014](../../adr/0014-upstream-ui-tabs-and-general-terminals.md)
- 优先级 / 阶段 / 层次：P0 / M2 / windows_e2e
- 类型：state、functional
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-VT](../FIXTURES_AND_FAULTS.md#fx-vt)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 分别在普通 shell 与 agent 的 A Tab 原生输入区写入未提交文本，切换至 B Tab。
2. 在管理器编辑／取消另一份表单草稿，再通过 Tab 导航返回 A，不先执行 detach。

#### 预期与不变量

- 目标原生未提交输入保持原样；管理器没有把自己的草稿写入目标。
- 两类草稿在操作入口与语义上明确区分。
- Tab 切换不自动提交或创建新 Run；agent 和普通 shell 均使用自身终端输入，不依赖统一聊天框。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-FOC-005

**焦点切换边界上的单个按键不重复或错投**

- 功能：[FL-012](../COVERAGE.md#fl-012)
- 需求：[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M1 / windows_e2e
- 类型：concurrency、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-009](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-FAULT](../FIXTURES_AND_FAULTS.md#fx-fault)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在管理转 attach、attach 转管理两个交接点用屏障安排唯一按键。
2. 多次固定顺序回放，记录哪个接收者得到该按键。

#### 预期与不变量

- 按已定交接规则最多由一个接收者处理，不同时进入管理器和 agent。
- 若边界输入被明确丢弃/暂存，行为可解释且一致，不能发给另一 Session。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-FOC-006

**弹窗确认与取消只完成一次动作**

- 功能：[FL-012](../COVERAGE.md#fl-012)
- 需求：[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0001](../../adr/0001-architecture-and-reuse.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M1 / windows_e2e
- 类型：concurrency、negative
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-009](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)、[FX-FAULT](../FIXTURES_AND_FAULTS.md#fx-fault)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 打开有提交按钮的表单，在有延迟的回调下快速按 Enter/Esc 或点击取消。
2. 记录 UI 终态与创建/发送调用次数。

#### 预期与不变量

- 依据已定义的提交和取消竞争规则得到一个可解释结果，不隐式重复发送。
- 已提交与已取消状态不能同时宣告；焦点回到正确页面。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-FOC-007

**失去外部窗口焦点后无幽灵重复输入**

- 功能：[FL-012](../COVERAGE.md#fl-012)
- 需求：[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M1 / manual
- 类型：compatibility、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在 attach 或表单中按住可重复键，并切换到另一个外部窗口。
2. 释放按键后返回，输入新的唯一标记。

#### 预期与不变量

- 仅处理实际终端发送的事件，不在无新事件时自行持续重复键操作。
- 返回后的新标记进入当前明确焦点对象，不向旧 Session 回放残留队列。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

说明：不假设每个终端都会提供窗口 focus 事件；以实际事件记录判断。


### TC-FOC-008

**输入法切换不触发全局会话动作**

- 功能：[FL-012](../COVERAGE.md#fl-012)
- 需求：[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0014](../../adr/0014-upstream-ui-tabs-and-general-terminals.md)、[ADR-0016](../../adr/0016-tab-workspaces-and-input-ownership.md)
- 优先级 / 阶段 / 层次：P0 / M0 / manual
- 类型：compatibility、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。
- 最终产品键绑定与测试 IME 切换键已记录。

#### 操作步骤

1. 在表单、活动 Tab 终端与显式辅助 attach 下分别用测试环境配置的 IME 切换键切换语言。
2. 在候选显示、确认后和空输入三种状态重复。

#### 预期与不变量

- 语言切换不误触发停止、发送、新建或 detach；确认文字不重复。
- 冲突组合必须被支持矩阵明确处理，不能只测试英文字母输入。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-FOC-009

**快捷键帮助与实际配置一致**

- 功能：[FL-012](../COVERAGE.md#fl-012)
- 需求：[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)、[ADR-0017](../../adr/0017-sidebar-density-preferences.md)、[ADR-0022](../../adr/0022-default-group-sidebar-navigation.md)、[ADR-0075](../../adr/0075-numbered-open-tab-shortcuts.md)
- 优先级 / 阶段 / 层次：P1 / M1 / manual
- 类型：usability、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-009](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)、[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 查看列表、表单和 attach 进入前的键位提示，逐一执行显示的主要操作。
2. 如支持重绑定，应用一组合法变更后再次核对。
3. 核对管理帮助中的 Alt+V、1、左键与组标题 Enter／右／l／Tab，并确认 h 仍为只读历史。
4. 检查编号直达帮助与 tab_1～tab_9 的默认、改绑、禁用及新增默认键冲突配置。

#### 预期与不变量

- 提示与当前可用动作一致，用户可以找到进入和分离路径。
- 不继续展示历史稿中未采纳的 F6 或未实现操作；重绑定能力未实现时不宣称可用。
- 帮助的管理 S、左右／空格即时保存与 Esc/S 返回和实际行为一致；终端焦点下不拦截这些字面键。
- 帮助说明与管理／终端输入归属一致，明确本产品 h 差异，不把尚未实现的自定义组入口列为可用。
- 帮助区分已打开视图顺序与侧栏组数字；配置冲突明确拒绝，旧键回到原终端且受导航屏障约束。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-FOC-010

**草稿正在编辑时目标 Run 改变**

- 功能：[FL-012](../COVERAGE.md#fl-012)、[FL-013](../COVERAGE.md#fl-013)
- 需求：[FR-11](../COVERAGE.md#fr-11)、[FR-12](../COVERAGE.md#fr-12)
- 决策：[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M3 / windows_e2e
- 类型：state、concurrency
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-009](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-PROCESS](../FIXTURES_AND_FAULTS.md#fx-process)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。
- 先确定草稿是在创建、选择目标还是建立投递请求时绑定 Run，以及目标变化的确认交互

#### 操作步骤

1. 为 A 的原 Run 编辑尚未提交的发送草稿，期间让 A 退出并重启成新 Run。
2. 返回草稿尝试发送，检查实际绑定对象与提示。

#### 预期与不变量

- 草稿与目标变化按已记录的绑定时机处理，正文不会串入另一个 Session
- 建立投递请求时固定实际 target_run_id；请求建立后旧 Run 消息不得静默转投新 Run
- 是否保留旧目标并要求再次确认，按未决交互关闭后的合同验收；不能仅由本用例擅定

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-FOC-011

**resize 期间表单光标与输入焦点保持一致**

- 功能：[FL-012](../COVERAGE.md#fl-012)
- 需求：[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0001](../../adr/0001-architecture-and-reuse.md)、[ADR-0005](../../adr/0005-dependency-lifecycle-and-upgrades.md)
- 优先级 / 阶段 / 层次：P1 / M1 / windows_e2e
- 类型：boundary、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在中文长文本中移动光标到中间，连续缩放窗口并输入标记。
2. 切到下一字段再回到原字段，检查文本位置与视觉光标。

#### 预期与不变量

- 输入插入正确逻辑位置，宽字符显示偏移不导致删除或覆盖相邻字符。
- 焦点不落到隐藏按钮或子终端，文本未因重绘清空。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-FOC-012

**多行编辑键不意外当作发送确认**

- 功能：[FL-012](../COVERAGE.md#fl-012)
- 需求：[FR-11](../COVERAGE.md#fr-11)、[FR-07](../COVERAGE.md#fr-07)
- 决策：[ADR-0001](../../adr/0001-architecture-and-reuse.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M3 / windows_e2e
- 类型：boundary、usability
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-009](../../DECISIONS.md)
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在发送表单中使用已定义的换行、编辑、提交按键，正文含空行和中文。
2. 只执行编辑时检查消息记录，再明确提交。

#### 预期与不变量

- 编辑操作不创建消息或写入目标，提交动作与普通换行可区分。
- 明确提交后只建立一次对应请求，正文按输入合同保真。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-WIN-001

**未安装 WSL 的原生 Windows 最小路径**

- 功能：[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)、[FR-02](../COVERAGE.md#fr-02)、[FR-05](../COVERAGE.md#fr-05)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M0 / manual
- 类型：compatibility、functional
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-RELEASE](../FIXTURES_AND_FAULTS.md#fx-release)、[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-PROCESS](../FIXTURES_AND_FAULTS.md#fx-process)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在干净、未启用 WSL 的选定 Windows 环境安装测试构建与锁定 psmux。
2. 完成创建、输入、resize、detach、关闭管理器和重新连接。

#### 预期与不变量

- 核心路径无需 WSL、Unix shell 或 tmux；实际启动链为记录的原生组件。
- 原 Run 在允许的后台生命周期内持续存在，输入与终端恢复达到对应核心用例要求。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-WIN-002

**Windows 构建、CPU 架构与终端版本支持矩阵**

- 功能：[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)、[FR-02](../COVERAGE.md#fr-02)、[FR-05](../COVERAGE.md#fr-05)、[FR-07](../COVERAGE.md#fr-07)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M4 / release
- 类型：compatibility、release
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-005](../../DECISIONS.md)
- 环境：[ENV-WIN-COMPAT](../ENVIRONMENTS.md#env-win-compat)
- 夹具：[FX-RELEASE](../FIXTURES_AND_FAULTS.md#fx-release)、[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-VT](../FIXTURES_AND_FAULTS.md#fx-vt)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 按拟定支持矩阵逐个运行核心用例集合，包含计划支持的最低 Windows 构建与 CPU 架构。
2. 对矩阵外组合记录探测/失败情况，汇总每个组合的真实证据。

#### 预期与不变量

- 只有实际验收通过的组合可列为支持；不从 ConPTY API 最低版本推导产品最低系统。
- 架构不匹配或缺少能力时错误明确，不以 Linux 交叉编译替代 Windows 行为验证。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-WIN-003

**终端字体、缩放与语言环境组合**

- 功能：[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-11](../COVERAGE.md#fr-11)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M0 / manual
- 类型：compatibility、boundary
- 设计 / 执行：`designed / not_run`
- 规范状态：待决策（`needs_decision`）
- 待决依据：[O-005](../../DECISIONS.md)
- 环境：[ENV-WIN-COMPAT](../ENVIRONMENTS.md#env-win-compat)
- 夹具：[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-VT](../FIXTURES_AND_FAULTS.md#fx-vt)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在已列入测试矩阵的字体、缩放比例、中文/英文语言环境中运行 CJK、IME、resize 与长名称用例。
2. 记录每组实际行列、字体回退和可见结果。

#### 预期与不变量

- 已声明支持组合中中文、宽字符与光标可用，未通过组合有明确限制。
- 不将字体缺字问题误判为输入丢失；输入正确性用 fixture 记录独立核对。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

#### 参数变体

- 组合维度：`["字体及其回退", "100%/150%/200% 缩放测试点", "中文/英文用户环境"]`


### TC-WIN-004

**psmux 缺失、版本不匹配与不可执行**

- 功能：[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)、[FR-02](../COVERAGE.md#fr-02)、[FR-12](../COVERAGE.md#fr-12)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：negative、compatibility
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)、[FX-RELEASE](../FIXTURES_AND_FAULTS.md#fx-release)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。
- 产品采用的依赖探测和兼容范围已在当前构建记录。

#### 操作步骤

1. 分别在后端缺失、路径无执行权限、版本不在当前验证范围的环境启动管理器。
2. 尝试创建会话，观察诊断和是否自动启动其他后台。

#### 预期与不变量

- 缺失或不可执行时给出明确诊断，不显示虚假的运行会话。
- 未验证版本不伪装成已验证版本；实际处理按依赖兼容策略记录，不静默使用 tmux/WSL 代替。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-WIN-005

**正式 psmux 与同版本字符串开发构建可区分**

- 功能：[FL-016](../COVERAGE.md#fl-016)
- 需求：—
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0005](../../adr/0005-dependency-lifecycle-and-upgrades.md)
- 优先级 / 阶段 / 层次：P1 / M0 / contract
- 类型：compatibility、release
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-RELEASE](../FIXTURES_AND_FAULTS.md#fx-release)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 准备稳定发行二进制与一个同版本字符串但来源不同的测试开发构建。
2. 记录后端身份并运行相同基础命令合同，核对验收报告。

#### 预期与不变量

- 报告包含来源/哈希或等价可核对身份，不只写版本字符串。
- 开发构建的成功不能计为稳定版能力证据；共享 server 实验功能不成为首版依赖。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-WIN-006

**产品私有后台配置不污染用户环境**

- 功能：[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)、[FR-05](../COVERAGE.md#fr-05)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0003](../../adr/0003-bounded-resources-and-background-work.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：compatibility、security
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)、[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-PROCESS](../FIXTURES_AND_FAULTS.md#fx-process)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 先在独立 namespace 运行一个用户自有 psmux 测试会话并记录其配置。
2. 启动/停止产品会话，检查产品 namespace、数据目录、配置与环境。

#### 预期与不变量

- 产品按 ADR 使用私有 namespace/目录/config，不修改用户全局设置或停止无关会话。
- 产品关闭预热的策略仅作用于自己的后台；真实进程树仍需单独测量。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-WIN-007

**Windows 用户名与产品数据目录含空格/中文**

- 功能：[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-01](../COVERAGE.md#fr-01)、[FR-02](../COVERAGE.md#fr-02)、[FR-05](../COVERAGE.md#fr-05)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P0 / M0 / windows_e2e
- 类型：compatibility、boundary、security
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-DATA](../FIXTURES_AND_FAULTS.md#fx-data)、[FX-ECHO](../FIXTURES_AND_FAULTS.md#fx-echo)、[FX-PROCESS](../FIXTURES_AND_FAULTS.md#fx-process)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 将测试产品数据目录、配置路径与临时 buffer 目录放入包含空格/中文的目录。
2. 执行创建、预览、粘贴、detach、重开与清理产品自己的测试数据。

#### 预期与不变量

- 配置、命名缓冲和运行发现都使用完整路径，重开能定位相同产品 Session/Run。
- 清理只触及本次隔离数据，不能因转义错误读取/删除相邻目录。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。


### TC-WIN-008

**锁屏、休眠唤醒与时间变化后的终端恢复**

- 功能：[FL-016](../COVERAGE.md#fl-016)
- 需求：[FR-02](../COVERAGE.md#fr-02)、[FR-05](../COVERAGE.md#fr-05)、[FR-11](../COVERAGE.md#fr-11)、[FR-12](../COVERAGE.md#fr-12)
- 决策：[ADR-0002](../../adr/0002-terminal-backends-and-attach.md)、[ADR-0004](../../adr/0004-cli-agents-and-session-messaging.md)
- 优先级 / 阶段 / 层次：P1 / M2 / manual
- 类型：recovery、compatibility、state
- 设计 / 执行：`designed / not_run`
- 规范状态：依据明确（`ready`）
- 待决依据：—
- 环境：[ENV-WIN-BASE](../ENVIRONMENTS.md#env-win-base)
- 夹具：[FX-PROCESS](../FIXTURES_AND_FAULTS.md#fx-process)、[FX-CLOCK](../FIXTURES_AND_FAULTS.md#fx-clock)

#### 前置条件

- 产品已有对应可运行实现，所列 fixture 合同已实现；本条当前仅设计，未执行。
- 使用隔离的合成数据目录；记录产品提交、Windows 构建、终端、shell、psmux 二进制哈希和 fixture 版本。

#### 操作步骤

1. 在可回滚的 Windows 测试环境分别锁屏解锁、睡眠唤醒；在另一分支调整测试墙上时钟后恢复。
2. 检查实际 agent/后台存活情况，再操作列表与 attach。

#### 预期与不变量

- 依据真实存活证据恢复或显示断开，不把机器暂停时的静默当作 agent ready/完成。
- 无幽灵输入、错误 Run 重连或后台重复启动；不保证系统已杀死的进程仍可恢复。

#### 需要的证据

- 带用例 ID 与环境清单的执行记录。
- 目标 fixture 的输入/输出或生命周期事件记录，以及对应界面截图或录屏。

说明：只在受控测试环境调整时间/电源状态；此用例不承诺电脑重启恢复活进程。
