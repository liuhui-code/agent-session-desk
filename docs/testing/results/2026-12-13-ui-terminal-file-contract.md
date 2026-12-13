# Windows 布局重绘：完整终端文件合同

日期：2026-12-13。用户报告默认 v2 demo 的分隔线落到最左侧、分组收起只隐藏一行、展开后错位及正文覆盖侧栏。关联 ADR-0097 §6.34、FR-02/03/11/12、FL-002/015/016/018；前轮的[实际桌面失败](2026-12-13-default-v2-windows-click.md)保留，不追认为通过。

## 复现与根因

按 diagnose 先列四个可排除假设：完整布局列宽、增量光标状态、折叠缓存失效、Windows 换行模式。固定 Bubble Tea 2.1.2 的 Windows initInput 与 colorprofile 0.4.3 都要求输出满足 x/term 0.2.2 的 `term.File`（io.ReadWriteCloser＋Fd）。可靠 OSC52 输出观察器只转发 Write/Fd，现有测试只断言 Fd，导致真实 stdout 被误判为非终端。框架因此跳过输出模式初始化、终端输出尺寸及恢复路径，并丢失终端颜色识别。

新的真实文件合同测试首先 RED。随后修复前的 Windows 回归以固定 psmux／ConPTY 启动一个真实 Tea 子终端，四阶段分别为初始三行列表、全部收起、全部展开、宽度切换／正文更新；通过原后端独立 capture 核对每个最终单元格。实际 before/during 均为 `0x7`，首帧一致、其余三幅不一致，四阶段输出模式均错误。该测试没有替换 VT 引擎、Console API 或真实写入。

## 最小修复与 GREEN

`internal/hostclipboard/output.go` 仅为原本具有 ReadWriteCloser/Fd 的 writer 添加完整转发：Write 仍经过唯一原 Output fence，Read/Fd 转发原文件，Close 关闭观察器并委托原文件。Fd-only writer 和普通 sink 保持原有能力，不伪造终端。未改变几何、分组数据、tokens、输入队列、v2 runtime 或固定框架源码；没有升级依赖。

本地合同及原可靠输出／短写／关闭测试通过。相同 Windows 原生四场景 GREEN：before=`0x7`、during=`0xF`，四幅最终屏幕全部逐格一致；退出还核对恢复为原 before。RED 为 19.02 秒，GREEN 为 1.05 秒；这不是性能基准或 Windows Terminal 桌面接受。

Context7 没有 2.1.2 索引，返回 beta.6，未用其替代锁定源码。实际核对本仓库固定 tty_windows、term.File 与 colorprofile.Detect。DeepSeek 只读排查调用返回 IncompleteRead，没有可用建议或补丁；由 Codex 接管，没有重复委派。

## 实际构建与回归

产品提交 `3db697da1006b5735ec472d4e1463672e2142969`，普通无 tag、clean Windows amd64 构建；Go 1.27.4。`asd.exe` 为 `9612f01596fc95fdf5cf2838dd5666a089f573c5ad0bc13f060a80525cd4fe0a`（27,907,584 bytes）。v2 runtime 保持 `6cabe8e3d36b08064b1bb533c220e83d6be26445bbd47288f78eab7e7aae6ef6`，ConPTY/OpenConsole 合同未变。整包 117 文件的构建记录及全部三个程序 buildinfo 在证据内，测试用 namespace 各自隔离。前轮 native UI 520/1424 不归给本二进制。

本地 `go test ./...` 与 race 分别为 1,259 top-level pass / 186 skip；含 subtest 分别为 2,942 pass / 243 skip，零 fail。Windows-only/opt-in skip 保留。vet、module verify、两个显式 runtime profile 测试、源文件上限和 339 项 catalog/generated 检查通过。catalog 基线仍是 designed/not_run。

## Windows 实际鼠标与键盘

Windows 10 19045、固定私有 Windows Terminal 1.25.3131.0，使用原普通构建及三个合成 PowerShell shell。真实 SendInput 鼠标点击与键盘输入，UIA 读取实际 TermControl；未操作剪贴板，没有修改 Caps 或执行策略。所有点击限定原测试窗口与 manager，坐标取实际 TextRange 或当前网格。截图仅选人工检查过的合成画面，个人 demo 不参与测试。

第六轮完成 20 次点击、7 次键、7 次显式文本输入、16 幅完整窗口内捕获、17 个独立布局检查：

- 三次分组收起，全部三个名称均隐藏；三次展开均各出现一次并位于分隔线左侧。
- 20 行命令输出、Clear-Host、活动视图收起、收起时输出及展开后输出始终在分隔线右侧。
- 实际窗口 1100×720 → 1400×760 → 1100×720，观察网格尺寸改变，恢复后输出仍对齐。
- 第一次 F6/q 退出原 manager 为 0，三个原 shell 仍存活；重新打开后看到原输出，并通过原 shell 的 PID 自校验输出 REOPENED_A。
- 五个独立合成落盘标记各一次，未自动重放命令。管理与终端焦点的正常 divider 列不同（42/23，宽窗口管理为54），均保持整列一致，不要求跨焦点固定列宽。

**整条桌面流程仍为 failed：第二次 F6/q 的原 manager 真实原生 handle 返回 exit 1，原因未查明。** 第一次退出 0 与重开后对齐不覆盖此失败。后续只读宿主观察未取得错误画面，不能解释为无错误或观察器缺陷。三个精确测试 Run 均由独立 CLI stop 正常结束；不将此次整流、整体 UI 或发布接受记为通过。

## 保留的驱动失败与清理

六轮使用相同产品字节，结果按轮保留：

| 轮次 | 实际结果 |
| --- | --- |
| 1、2 | Windows PowerShell Restricted 阻止合成 `-File` 启动脚本，identity 超时；0 UI 输入/捕获。脚本实际无解析错误，JSON 显示的转义不是源码引号错误。改用合成 EncodedCommand，不改执行策略。 |
| 3 | 1 幅初始对齐图；驱动把 UIA Rect[] 当 double[]，0 UI 输入，正常按键退出专用窗口。 |
| 4 | 13 幅，折叠/输出/宽度变化通过；尺寸变化瞬间 UIA GetText 抛错。随后仅为读取加入有界重试。 |
| 5 | 14 幅；resize 后驱动只凭旧 A> 判断已可输入，早期字符缺失，命令错误而 RESIZE_A 仍出现。保留该实际失败，不声称已解决快速输入门槛；下一轮先点击正文、观察焦点及五个稳定网格读数再显式输入。 |
| 6 | 上述 17 个布局检查通过；第二次退出 1，整流仍 failed。 |

共18个精确 Session/Run stop 回执为0；后四轮登记的12个原 shell 身份最终全部结束，前两轮没有成功生成 identity 文件，不补造身份覆盖。九个精确任务在核对 action/working directory/非 running 后删除并独立确认不存在。一个已无窗口的专用 Windows Terminal server 未自行退出，核对 PID/FILETIME/私有 image 后显式结束，记录为 **1 次强制测试宿主结束**；产品和 shell 强制结束为0，最终私有包进程为0。此清理从未命中用户 demo。不能宣称全程无强制宿主结束。

## 原 v2 demo 交付

用户确认已关闭工作台后，再次核对 root 应用进程为0、无 pending/intent、原 alpha 摘要未变。北京时间 2026-12-13 11:22:19，向原 `%USERPROFILE%\asd-v2-demo-20261213` 添加同一已测二进制 `asd-layout-fixed-3db697da.exe`；持有既有 updater 文件锁，复核 CAS、合同及 hash，以同目录原子替换 alpha 并保留原 alpha 备份。旧 asd.exe、launcher、快捷方式、namespace、runtime 不改；未读取/写入个人数据目录，未自动打开 UI。

原 **Agent Session Desk v2 Test** 快捷方式通过旧固定 launcher 的完整入口/hash 校验和新 `update probe`，实际解析为 clean `3db697da`。交付前后两个原 psmux 进程的 PID/FILETIME 身份集合一致；仅保存 count=2/2 和相等布尔值，没有保存个人 PID/Session/Run、正文、数据库或密钥。旧程序与 alpha 备份支持人工回退；这是本地 demo 修复交付，不是公开 updater 发布。

[证据索引](2026-12-13-ui-terminal-file-contract-evidence/index.json)包含原始/脱敏 SHA、gzip 日志、六轮结果、驱动、四幅已检查截图、交付与清理回执，以及1097项源码/模块指纹。运行 `python3 -B docs/testing/results/2026-12-13-ui-terminal-file-contract-evidence/verify.py` 只校验证据，不重新执行 Windows 测试。第二次退出异常、快速焦点/输入、更完整 IME/Agent/资源及整体视觉接受继续开放。之前所有失败报告保持原样。
