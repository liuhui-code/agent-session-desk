# 2026-12-13 保留原生选区的普通复制粘贴

用户明确要求复制后也保留高亮。决定见 [ADR-0102](../../adr/0102-native-selection-keeps-highlight.md)，取代上轮自动复制／拦截下一次键的策略；[上轮证据与剪贴板事故](2026-12-13-copy-input.md)保留。

## 复现与实现

- 模型 RED：连续三次 Ctrl+C（含repeat）只到达一次原生 writer，前两次被旧本地状态吞掉。删除该状态后每次都进入原 FIFO。
- Windows 修复前真实后端 RED：拖选释放后有实际合成 OSC52，CopyMode/Selection 均消失，首次 Ctrl+C 无法保持选区。使用原 runtime、真实 Manager/PowerShell/Tea Program，未读取系统剪贴板。
- v2 鼠标释放现在只退休原 gesture reservation，保留原生选区；原生有限 C-c binding 复制且不清除选区。Ctrl+V 确认退出、重新应用画面后投递一次。
- Windows 原生最终3次通过（另两组各3次的中间复验单列）：mouseup 不复制、连续3次 Ctrl+C 都有受控物理输出且 selection=true、Ctrl+V 恢复实时光标、显式 Enter 后原 PowerShell 副作用恰好一次。各组分别记录，不能相加为不同场景。
- 协议 peer 另验证 paste 不可在退出画面应用之前写入；复制仍在原生 copy scope。最初测试把有限 exit 回复误写为含 yank_event_id 的交互回复，严格解析拒绝；修正测试回复后复验。

## 验证与交付状态

产品提交 `f9b54dde769150358c3cf282a97d2c250121117e`。普通构建不加 tag，应用 SHA256 `8beff3c63e04eb6e41a90313acd75b8c1dc948f0409ce3ddea95ed8bcae8ee7b`（27,948,032字节）。完整117文件包 SHA256 `c08de256ddbb9a6808f4282dcb1fa491e3a393e1ac46e1322044d120e10d0609`。

- 本地 ordinary/race 各1272顶层、2965含子测试通过，186/243 skip；vet、mod verify、v2/compact backend profiles、物理行数和 catalog --generated 全过。首次全量使用仍旧的三个 UI wire fixture 以及错误的 exit/yank 回复而失败，保留原日志；更新真实 wire 预期与 fixture 后完整复验。部分 v2 offer 在完整契约验证前进入 binding 的测试失败也保留，现已在配置前拒绝。产品与原生未使用这些 fake helper 作为通过证据。
- 最终 Windows UI 全量530顶层、1436含子测试通过，12 skip，零失败；真实 opt-in shell 场景另列，未将 skip 当作已运行。
- Windows 真实桌面：一原始 PowerShell、一个运行中的 ping、一个管理器；45回执、5完整窗口截图。鼠标松开后剪贴板仍为受控 sentinel；3次实际 Ctrl+C（每次先重设 sentinel）均得到精确选中文字，ping 保持原PID/FILETIME；截图显示释放后与3次复制后同一高亮。Esc取消后一次 Ctrl+C 结束 ping（`-1073741510`），原 shell/manager 均继续；重新拖选后直接 Ctrl+V 得到未提交草稿，再用实际 Ctrl+V 和显式 Enter 验证独立文件副作用恰好1次，后续普通输入也恰好1次。管理器正常退出0，原 shell 通过 owned Stop 结束，三个原始身份均结束，零强制结束，私有程序匹配0，唯一任务已删除。
- 此次桌面在任何窗口/输入前完整克隆并加密备份7种剪贴板格式，结束时所有格式与数据验证相同，私有加密恢复文件确认已删除；内容、digest、运行数据库未归档。这里恢复的是本轮开始时的剪贴板，不能据此宣称恢复了上轮已丢失的原剪贴板。开始时显示 Global shortcut unavailable；本轮未验证全局热键。
- 五张截图均已人工检查，只包含合成 shell 内容。完整 raw日志经路径脱敏压缩，source fingerprints覆盖1116个 tracked Go/module文件（包括历史参考文件，不等于1116个产品模块）。[证据索引](2026-12-13-selection-retain-evidence/index.json)含压缩/内容/原始hash；[释放后](2026-12-13-selection-retain-evidence/windows/desktop/02-highlight-after-release.png)、[连续复制后](2026-12-13-selection-retain-evidence/windows/desktop/03-highlight-after-three-copies.png)、[恢复输入](2026-12-13-selection-retain-evidence/windows/desktop/05-original-input-restored.png)。

## Windows demo 交付

2026-12-13 06:34:30 UTC（本地14:34），用户关闭当前窗口后，现有桌面 **Agent Session Desk v2 Test** 快捷方式与 Start.cmd 保持原路径，入口原子切换为 `asd-selection-fixed-f9b54dde.exe`，launcher probe解析到上述干净提交。namespace保持 `asd-v2-demo-20261213`，旧程序和清单备份保留；新 alpha SHA256 `4d314908c7d4d716db1e5c238f9d76c6d82325454d93855fb99cf2d1b65b2cd4`，原 alpha `5801d19948fd6bab38c271068e34af01280b2d723bd1028398c246e10d8ba661`。

三个原后台 psmux PID/FILETIME 身份前后相同；交付未启动管理器，未读写用户数据文件。runtime `6cabe8e3…`、ConPTY `e971856f…`、OpenConsole `b17e48b0…` 及完整兼容性契约均保持不变，既有 server 无须替换。首次编码执行因 Windows 命令行过长在脚本执行前失败；改用 PS7文件入口后受仍打开的demo窗口保护而停止。旁置精确程序后等待用户明确“已关闭”，核验原清单仍相同后再完成最终切换；未重放用户输入或结束其会话。

本轮由 Codex 接手并完成，未重新委派。结果限普通 PowerShell、当前pinned运行包与此桌面；不提升完整 Agent/IME/子TUI、资源长稳或整体发布验收，339目录仍为 designed/not_run。
