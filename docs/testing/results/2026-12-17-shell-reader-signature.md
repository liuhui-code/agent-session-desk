# PSReadLine 行内建议不可用：精确方法签名修复

日期：2026-12-17。基线 `1d8798e2`，关联 ADR-0126／0113／0119 与 TC-LCH-001。

用户报告 demo 没有灰色提示或补全，实际 Get-Module 为 2.0.0，PredictionSource／PredictionViewStyle 无输出。这确认当前会话没有预期预测功能；未直接捕获用户机器的最初导入异常，不能宣称已完整确定现场根因。

## 可核验缺口与修复

固定官方包保持 PSReadLine 2.4.5，SHA256 `cb9390e9733208456c234a7971d1ec4a917886c239502aab68f4b71aa4bba235`。在隔离的真实 PowerShell 7.5.4 进程中预载其自带 2.3.6，再导入固定包，实际 2.4.5 程序集显示三参数 ReadLine(Runspace, EngineIntrinsics, Nullable<Boolean>)。旧 reader.ps1 却向 GetMethod 传 bool。

本机运行时可将该查找转换为实际方法，因此之前的 macOS PTY 成功不足以证明参数身份精确。新增测试使用真实包类型和 TypeDelegator 严格参数代理，避免依赖运行时隐式转换；旧脚本抛 Native shell reader unavailable。它是可移植方法合同测试，**不代表已执行 .NET Framework Binder、Windows 5.1 或捕获用户现场异常**。

生产修复只把 reader.ps1 的第三参数改为 Nullable[bool]。保留程序集定位、调用、原生编辑与历史来源、键位及完整失败回退，不尝试在用户原 Run 热替换 reader，不改策略／profile／历史保存设置，也不重放首命令。

Windows 默认 shell 原生回归不再要求 builtin 环境启用补全后回退旧版本：开启时必须加载 2.4.5 和桥接，关闭时保持原读行器。空闲 prompt、明确输入、首命令一次和重连零重放的原断言保留。真正部分导入失败的恢复仍由独立 reader_recovery_test 覆盖。该 Windows 用例本轮仅交叉编译，尚未执行。

## RED → GREEN 与实际执行

- 新增精确签名回归先运行旧脚本：1 顶层失败，退出 1，Native shell reader unavailable。日志 `/tmp/asd-reader-signature-red.jsonl`。
- 一处参数修正后，设置隔离 ASD_TEST_PWSH 运行 shellintegration 全包：27 含子项通过，0 fail／skip，退出 0。
- 真实 PTY 七阶段通过：实际模块／配置、历史灰字、右方向键接受但不执行、明确 Enter 一次、Tab 菜单接受再明确提交、Esc／Ctrl+C 后继续、前缀历史、Ctrl+R 和中文路径。阶段日志沿用原七项组合计数，不相加为 Windows 覆盖。
- 完整普通／race 各 1438 顶层／3305 含子项通过，188 顶层／245 含子项环境跳过，0 失败，27 测试包和 6 无测试包，退出均 0。ASD_TEST_PWSH 本轮启用；不同于此前默认跳过这些用例的计数。
- vet、module verify、source limits、catalog／diff check 通过。Windows shellintegration 和 backend 测试程序交叉构建通过，Windows 实际执行为 not_run。Windows-only 断言调整在本地完整检查之后完成，只编译验证；不计作本机执行。

命令与输出摘要见[检查记录](2026-12-17-shell-reader-signature-checks.json)。临时程序集探针仅用官方模块、隔离进程和合成数据，不读用户历史。339 个 catalog 设计状态不回填为实测。

## 交付与仍待验证

本轮没有替换用户 Windows demo、修改其模块／profile／执行策略、推送或发布。demo 仍不能因本地提交而获得新代码；旧 Run 不自动重新初始化。后续需在实际 Windows PowerShell 5.1／原生终端路径验证真正加载的 2.4.5、History／InlineView、灰字接受、Tab 和安全回退；还须核对是否存在其他旧程序集、宿主虚拟终端能力或发布者信任阻碍。未验证前不承诺此一处修正即可消除用户全部现场问题。

文档 bounded_impl 委派未在本轮等待中返回可用回执，已结束等待，由主模型完成两个原分配文档及其余实现／验证。未应用 worker 补丁；没有取得可核验的模型或 API 调用计数，不声称 worker 检查通过或零调用。
