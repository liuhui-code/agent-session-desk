# Windows 布局重绘：完整终端文件合同

日期：2026-12-13。用户报告默认 v2 demo 的分隔线落到最左侧、分组收起只隐藏一行、展开后错位及正文覆盖侧栏。关联 ADR-0097 §6.34、FR-02/03/11/12、FL-002/015/016/018；前轮的[实际桌面失败](2026-12-13-default-v2-windows-click.md)保留，不追认为通过。

## 复现与根因

按 diagnose 先列四个可排除假设：完整布局列宽、增量光标状态、折叠缓存失效、Windows 换行模式。固定 Bubble Tea 2.1.2 的 Windows initInput 与 colorprofile 0.4.3 都要求输出满足 x/term 0.2.2 的 `term.File`（io.ReadWriteCloser＋Fd）。可靠 OSC52 输出观察器只转发 Write/Fd，现有测试只断言 Fd，导致真实 stdout 被误判为非终端。框架因此跳过输出模式初始化、终端输出尺寸及恢复路径，并丢失终端颜色识别。

新的真实文件合同测试首先 RED。随后修复前的 Windows 回归以固定 psmux／ConPTY 启动一个真实 Tea 子终端，四阶段分别为初始三行列表、全部收起、全部展开、宽度切换／正文更新；通过原后端独立 capture 核对每个最终单元格。实际 before/during 均为 `0x7`，首帧一致、其余三幅不一致，四阶段输出模式均错误。该测试没有替换 VT 引擎、Console API 或真实写入。

## 最小修复与 GREEN

`internal/hostclipboard/output.go` 仅为原本具有 ReadWriteCloser/Fd 的 writer 添加完整转发：Write 仍经过唯一原 Output fence，Read/Fd 转发原文件，Close 关闭观察器并委托原文件。Fd-only writer 和普通 sink 保持原有能力，不伪造终端。未改变几何、分组数据、tokens、输入队列、v2 runtime 或固定框架源码；没有升级依赖。

本地合同及原可靠输出／短写／关闭测试通过。相同 Windows 原生四场景 GREEN：before=`0x7`、during=`0xF`，四幅最终屏幕全部逐格一致；退出还核对恢复为原 before。RED 为 19.02 秒，GREEN 为 1.05 秒；这不是性能基准或 Windows Terminal 桌面接受。

Context7 没有 2.1.2 索引，返回 beta.6，未用其替代锁定源码。实际核对本仓库固定 tty_windows、term.File 与 colorprofile.Detect。DeepSeek 只读排查调用返回 IncompleteRead，没有可用建议或补丁；由 Codex 接管，没有重复委派。

## 状态

完整回归、实际工作台分组三会话的鼠标收起／展开、命令输出及 resize 待本轮实际执行后补齐。修复前截图、驱动问题、宿主新 Tab 配置和退出观察不足保留；不推断这些问题都由本补丁解决。用户现有 demo 不在测试过程中操作；交付修复时保留其现有进程／数据。
