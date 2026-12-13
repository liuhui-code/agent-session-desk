# Windows UI 四项反馈复验

日期：2026-12-13。关联 [ADR-0099](../../adr/0099-interactive-navigation-resize-and-host-zoom.md)、FL-002/003/004/012/016/018。用户明确确认第二项使用 Delete 并确认删除，第四项希望复用空出的编号；不将 d 停止或 x 关闭等同删除。

## 已复现与局部结果

- 连续200次极端拖动，在被暂缓的原 writer 下填满64项队列，最终原终端仍为9列、当前内容要求94列。只合并未开始的连续尺寸后 GREEN；尺寸/文字/后续尺寸顺序边界单独通过。
- 原 UI/Manager/SQLite Delete 成功清理已有回归通过。新增真实 Windows psmux/Manager/SQLite 三会话测试（3.29s）也确认删除中间会话、Alt1/2/3/J/K/P 不返回删除目标。此时尚未应用快捷键新过滤，不把该通过冒充用户现场根因。另一个可重复 RED 确认：当前列表不再包含的保留视图仍占 Alt+数字位置；新过滤跳过未知缺席旧视图，保留原有效连接及明确 Stop 的只读导航；完整相关回归首先发现过度过滤停止视图，已修正后复验。
- 原默认编号 Delete tab_2 后表单给出 tab_4；同一真实 SQLite 删除流程改为 tab_2 后 GREEN，不重命名 tab_1/tab_3。
- 纯 Ctrl+wheel 原本导航侧栏/进入后端鼠标路径。UI行为 RED 后，统一宿主字号请求、单写入者/有界合并/失败停止回归 GREEN。私有 profile 更新与无关字段保留、取消/非法格式/错误profile/无portable/软链接拒绝单列。

DeepSeek 本轮只读检查调用返回 IncompleteRead，无有效结论或补丁，由 Codex 接管。Context7 查固定 Terminal 1.25.3131.0 后进一步核对同 tag 原源码：VT mouse 优先分支确实绕过 Ctrl+wheel 原生 zoom。新代码使用现有 Tea 消息与标准库，不升级依赖。

## 最终版本与完整检查

产品提交 `fdbf463a6fb0616fa31c0986acccd57f9c186400`；Go1.27.4，普通无tag、clean Windows amd64构建。产品 SHA256 `4ea9e69ba76380acb33b93ae3cfe1bdc56d30327d6a4682651b91bcae6440f70`，27,939,840 bytes。117文件整包 SHA256 `0603c1f1e4bc6ae21a3a661bce07c59db7d0cbc9458b3bc5891f0c288ce2a40b`。固定psmux仍为 `6cabe8e3d36b08064b1bb533c220e83d6be26445bbd47288f78eab7e7aae6ef6`，ConPTY/OpenConsole摘要与前轮相同；schema/runtime/其他输入预算不改。

| 检查 | 实际结果 |
| --- | --- |
| 本地普通／race，分别 | 1,267 top-level pass / 186 skip；含subtest 2,955 pass / 243 skip，零fail |
| vet／module verify | pass |
| 显式 v2／compact profile | 均pass，保留不同固定合同 |
| Windows最终7项专项 | 7 pass、0 fail/skip；其中Delete场景是实际psmux/Manager/SQLite，另6项为Windows UI模型/文件合同，不能都称真实进程桌面 |
| Windows全部普通UI | 526 top-level / 1,430含subtest pass，10个opt-in skip，零fail |
| Source limit／固定Tea完整性 | 所有生产源≤500行；固定2.1.2的90文件及MIT license保持 |
| Catalog/generated | 339项设计基线不改、未冒充实际执行，生成文件同步 |

首轮本地全回归因沙箱禁止监听回环临时端口出现5个失败事件（含subtest），保持原日志；在获准的回环环境以同源码完整重跑普通/race及其余检查通过，不删/跳相关测试。Windows普通UI首次遗漏相对路径夹具，518/1410 pass、20 fail、10 skip；补齐12个已跟踪公开测试文件及正确cwd后，以同一测试二进制完整重跑得到526/1430。没有改产品、降低断言或增加skip。最早相关套件还捕捉到快捷键过滤过度排除了明确Stop视图；最小修正保留该已接受只读导航合同，随后相关和完整检查通过。

## 四轮真实桌面及诊断边界

实际 Windows10 `10.0.19045`、固定私有Windows Terminal `1.25.3131.0`。所有点击/拖动/按键为真实SendInput，限定原窗口、进程/FILETIME/原宿主绑定及前景；UIA观察实际TermControl。未调用剪贴板API，未写Caps或输入法设置，鼠标按钮/临时Ctrl和线程DPI在finally恢复；不声称外部用户状态没有变化。

| 轮次 | 结果与处置 |
| --- | --- |
| 1 | C#辅助类跨动态assembly引用DeskFlow失败；零会话/窗口输入。将鼠标辅助放进原同一类，保留失败。 |
| 2 | 三会话，八次往返拖动后独立Console宽度95/95；Ctrl+wheel确实把私有字号10→11，但宿主重载弹“找不到文件”，控件不能唯一定位，整流failed。保留两幅捕获与警告观察。 |
| 受控探针 | 首个File.Replace探针task返回1且无有效结果，不能计比较成功。随后File.Replace、补齐伪HOME子目录、显式Consolas和原文件写入四次对照仍见同一警告。不能把它归因于Go Root.Rename或声称已修复替换API。 |
| 3 | 保持宿主正常用户环境、继续私有产品数据/XDG及合成子进程HOME；相同产品字节完成真实放大/缩小、Delete和Alt1/2。驱动仅凭缓存提示符判断切换完成，接着AltJ超时，整流failed。保留画面和结果。 |
| 4 | 同字节新命名空间，等待条件同时排除Reconnecting/Connecting/Switching；完整四项流程pass，原manager退出0。 |

正常宿主环境相对第二轮更改了USERPROFILE/APPDATA/LOCALAPPDATA这组测试覆盖；精确是哪项Windows目录/加载API触发错误尚未定位。因此这是特定人为环境下仍失败的边界，不能宣称所有重定向HOME或任意宿主都可缩放；用户demo使用本轮通过的正常宿主环境。产品进程使用便携私有数据路径；XDG与合成子进程HOME仍隔离。宿主会沿其正常配置加载机制工作，不把此轮称为全HOME隔离或无系统来源读取；归档仅保留明确合成会话内容。

第三轮未证明底层Alt丢键；第四轮没有重放不确定命令或修改产品去自动重试。前轮第二次退出1、快速焦点输入缺字等历史问题也不因本轮单次正常退出而关闭。

## 最终实际桌面回执

第四轮为8次点击、14次键/组合键、7次显式文本输入、2次真实Ctrl滚轮、一次按住拖动中的16次大幅移动（8个往返）、8幅完整窗口内捕获、12个布局检查：

1. 分隔线往返85%/15%区域后，真实原PowerShell `[Console]::WindowWidth` 为125，独立UIA当前内容区推导也为125。随后原输出留在右侧，三会话留在左侧。
2. Ctrl滚轮上/下实际改变私有工作台profile字号10→11→10，并观察真实字符网格缩小/恢复；普通Terminal profile及defaults字体未由服务改写。字号写入私有profile，会随重开保留，这是与宿主会话临时zoom的区别。
3. 对中间tab_2真正按Delete、看完整原Session/Run预览并y确认；列表变2。真实Alt2/1/J/K/P/3分别检查目标，没有旧tab_2或not interactive；不存在的第三个位置不绕回旧目标。
4. N打开新建表单预填tab_2；填显式合成fixture命令并Ctrl+S创建，实际新Session/Run都与被删原B不同。原A/C身份和进程继续存活；返回A核对原PID，输出AFTER_RECREATE_A一次。三个独立落盘标记均一次，未重放。
5. 最后F6/q：保留原native manager handle，Wait返回0、GetExitCode成功且exit0，原宿主窗口结束。随后只对原A/C及新fixture三个精确Session/Run正常stop，均exit0；被Delete的B不再次停止。

四幅已人工检查的最终PNG在[证据目录](2026-12-13-ui-followup-evidence/index.json)：放大、恢复、复用空号表单和原A继续输入。其他图不作为公开已检查截图；第二轮宿主错误图另存，绝不回填为通过。

## 清理、交付与剩余门槛

三轮登记的9个原PowerShell PID/FILETIME均结束，新合成fixture经精确Run stop且无镜像残留；三个测试命名空间独立CLI枚举均0。所有测试根镜像及共享测试runtime镜像均0。十个精确任务在核对action、工作目录、非running后删除并确认不存在；两个失败桌面通过正常q退出，恢复回执exit0。**本轮产品/shell/闲置测试宿主强制结束均0**，不覆盖上轮记录的一次强制宿主结束。任务返回0与脚本保存的failed分开记账。

北京时间2026-12-13 12:06:30，确认原demo根无应用进程、无pending/intent、alpha摘要和兼容合同未变后，复用既有updater锁、同目录原子alpha替换和非覆盖备份，添加同一已测 `asd-ui-fixed-fdbf463a.exe`。**Agent Session Desk v2 Test** 原快捷方式/旧launcher通过完整入口/hash校验，`update probe`实际解析clean fdbf463a。旧程序及原alpha保留，namespace/runtime不改，未自动启动UI；个人data目录读/写均0。交付前后三个后台psmux进程PID/FILETIME集合一致；仅归档3/3与相等布尔值，不归档个人身份/会话/正文/密钥。这个数量不与前轮2/2相加，也不推断外部变化来源。

[证据索引](2026-12-13-ui-followup-evidence/index.json)保存141个受控公开材料的原始/脱敏SHA、1108项Go/module源码指纹、buildinfo、分项RED/GREEN、失败轮次、最终7项/526项Windows回归、桌面、交付及清理。运行 `python3 -B docs/testing/results/2026-12-13-ui-followup-evidence/verify.py` 只校验证据，不执行产品。没有推送、公开更新发布或整体UI/Agent/IME/资源接受；明确Stop只读视图仍可导航，历史与Session/Run身份合同保持。
