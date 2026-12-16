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

## Windows 10 SSH 后续：已复现，交付被模块信任阻断

用户指定 `ssh windows-pc` 后实际连接成功。本节是 `44f81d6d` 的新 Windows 执行，替代前文对应“not_run”状态，不追认为此前本机检查。候选、测试程序 SHA256 与[脱敏回执](2026-12-17-shell-reader-windows-evidence/diagnosis.json)固定；demo 仍是 `aa0ee27d`，没有切换 manifest。原始测试日志仅保存在隔离暂存目录，公共报告不保留用户主目录或终端正文。

1. 首轮测试参数未加引号，PowerShell 将 `-test.v` 错解析为 `-test`，没有执行测试；修正调用参数并保留失败日志。该次不算产品失败。
2. 精确签名合同在系统 PowerShell 5.1.19041.6456 实际执行，退出 1：Import-Module 被格式文件验证拒绝，尚未走到 GetMethod。全部五级策略 Undefined，系统有效策略 Restricted。
3. 已安装 PowerShell 7 的有效策略为 RemoteSigned，但相同签名合同仍退出 1，显示格式文件被软件限制策略拒绝。不能声称仅改 RemoteSigned 就能解决。
4. 对固定包三个原样文件独立检查：格式文件 SHA256 `1ca887463598d38aa18236a97a4193b2228d1d8434fa73cc8c7932f42a0565cf` 与仓库一致，无 Zone.Identifier；Authenticode 状态 NotTrusted。签名证书 `F5877012FBD62FABCBDC8D8CEE9C9585BA30DF79` 确实在 `Cert:\CurrentUser\Disallowed`。清单和 psm1 的签名状态 Valid，使用另一证书。预装 PS7 的格式文件也报告同一不信任签名证书；本节未核对其文件字节与固定包完全相同。
5. 不改变任何策略或证书，执行真实固定 v2 runtime 的 TestWindowsDefaultShellIdle，整体退出 1，102.42 秒。三个 Windows PowerShell completion=true 子项实际加载 2.0.0、bridge=false，因“成功路径不得静默回退”断言失败；PS7 关闭和开启补全两项均没有可用 PSReadLine option command。精确失败位置见[摘录](2026-12-17-shell-reader-windows-evidence/native-failures.txt)。禁用路径的其他子项未报告失败；本次未使用 -v，不编造独立通过日志。

这证明现场机器存在实际模块加载阻碍，能复现“旧模块／无预测”；不把反射参数修正当作现场问题全部解决，也不推断是谁、何时写入该拒绝记录。普通 X509Chain 的过期／Revoked／ExplicitDistrust 状态不能单独证明发行者真实吊销，应以 Authenticode 与后续完整信任验证为准。

本轮仅在新隔离目录上传候选、测试和三个原样模块文件，复制已核对哈希的固定 runtime，创建测试自有 Session；未读取用户历史、修改 profile／执行策略／证书库、停止用户会话或自动答复发布者信任提示。结束只读审计：stage runtime 映像 0，demo UI 0；不扩大为全系统进程清理证明。没有启动实际 Windows Terminal UI，灰字颜色／右箭头／Tab 菜单实机验证仍阻塞；不能算已经补全测试通过。

最小后续需先由用户决定如何处理当前用户中该精确证书的明确拒绝，并重新验证官方文件完整签名；若仍不受信任则停止。系统 PS5.1 还需用户明确允许的脚本加载策略配置，尽量限定工作台新普通 shell 的进程，保留组策略优先、Agent 原生输入和系统／用户级设置。先前只问 RemoteSigned 的授权不足以处理证书拒绝，不据此移除任何证书。ADR-0113／0119 的原约束是“不修改执行策略”“不自动答复信任提示”，本轮遵守，未应用例外。验证失败前不交付候选替换原 demo；推送、发布也未执行。
