# 2026-12-13 鼠标复制后原生输入行恢复

用户反馈：鼠标选择后底部长期显示 Copy request sent to the terminal，看不到输入光标，普通 Ctrl+C/Ctrl+V 也不能恢复。范围与决定见[ADR-0101](../../adr/0101-copy-notice-keeps-live-input-visible.md)。

## 复现与修复

- 本地真实 clipboard 完成消息→View 回归 RED：复制完成状态覆盖最后一行的原提示符/草稿，Cursor=nil。修复仅调整成功信息通知的可见性，GREEN；管理 V 的复制消息及原实际 Tea OSC52 输出测试保持通过。
- Ctrl+V 新输入成功接管后旧成功通知仍保留的独立 RED；在原 FIFO 接管点清除该信息，GREEN，不改变输入/credit/排空。
- Windows 原生 backend/Manager＋真实 Tea Program＋受控物理 host Write 的 RED3：鼠标原生选择/释放、OSC52 已实际写出；copy=false、selection=false、focused=true、connected=true、pending=0、cursor=false、无连接失败，状态为原提示。证明后端已退出复制，提示覆盖实时末行导致视觉上不能输入。
- 首两个 Windows 探针初始标记超时不能算产品 RED：第二轮改 EncodedCommand 仍失败，实际是探针查 Screen.Rows，但 v2 画面通过 packed owner 投影；改用实际 Render 后定位原生格子。RED3 使用只把 workspace_overlay.go 映射到10df9932基线的 Go overlay构建，不回滚工作区实现。测试初稿未用import和一处变量重名编译失败单列，不当行为 RED。

## 验证与交付

本地普通/race各1270顶层、2962含子测试通过，186/243 skip；vet、mod verify、两个backend profile、source limits及目录检查均通过。首个原生GREEN光标已恢复但精确payload等待超时，日志不足以断言具体复制内容；仅增加合成payload观察的下一轮完整选择/Ctrl+C/Ctrl+V/Enter通过（1.92s）。最终探针补原生提示符位置就绪条件并重复执行，结果另列，不把初始时序变化当已证明根因。固定 runtime/ConPTY、用户 Session/Run、底层输入/选择及剪贴板回执未改。系统剪贴板与受控输出必须分开记录，旧鼠标/首次只读/退出1不因此自动关闭。

本轮沿用前轮 CodexSaver provider 工具标记解析失败后的 Codex 接管；没有重新委派或发送用户剪贴板/本地运行数据。

最终原生UI/Tea端点探针三遍全部通过（1.72s/1.31s/1.32s）：真实选中payload、退出copy、可见live cursor、Ctrl+C清理成功信息、Ctrl+V经注入读取器入原FIFO，Enter后合成文件仅一条。此处host输出和clipboard读取受控，不是系统剪贴板验收。

进一步按“正常Ctrl+C”验证发现：鼠标释放已经自动复制，但后接Ctrl+C仍发给Run，针对选择/repeat的模型RED记录两条C-c。补即时generation上下文：首次C-c留在已发复制，后续独立C-c正常中断；新粘贴/点击/换Run控制组验证不误吞正常中断。9ce39354仅是通知修复前置源码/整包，尚未交付，后续最终源码及全检另列，不把前置通过算新代码通过。

最终行为源码为2a6b91f35ef5d4709046e69737e97a76203e79f3，普通无tag clean构建；应用69da0ad32dad7f6d013b7e18b086c7f17b8a7928d02de33998f3712a2a08f147（27,944,960B），整包eb7c8c482fdbb3848e7715a8f6602f6614d17cc8855d4d9f1840391e5239f3b8。显示层前置9ce39354没有交付；最终原生端点三遍1.65/1.41/1.76秒全部通过，系统clipboard仍须实体另验。

最终实体第二轮使用同一 clean 2a6b91f3 产品字节、独立 namespace：按终端网格计算选区后，系统剪贴板完整等于 PUBLIC_CLIP_2718。第一 Ctrl+C 保留原 ping，第二次独立 Ctrl+C 使原 ping 退出 0xC000013A，原 PowerShell/manager 保留。Ctrl+V 先粘贴选中文字而不提交；取消该草稿后，第二次 Ctrl+V 粘贴命令，Enter 才使独立文件出现一条 PASTE_AFTER_SELECT，随后普通打字产生一条 TYPE_AFTER_COPY。四幅捕获，明确 F6/q，保留的原 manager native handle 验证退出 0。第二轮所有 4 格式及数据均恢复到第二轮开始状态；不能补称首轮原始私人内容恢复。

最终 Windows 完整 UI 为 531 顶层/1440 含子测试通过，12 skip、0 fail。原精确草稿断言不减，仅补等待原输入回执；产品源码/二进制与 clean 2a6b91f3 相同，测试观测补丁另提交，首次失败保留。

两幅已人工检查的第二轮 PNG 显示无长期 Copy 通知覆盖、原 live cursor 可见、真实粘贴草稿。第二轮当前用户 DPAPI 加密临时备份在恢复成功后删除另由清理审计确认，所有私人备份/原文均不归档或提交。

首次交付尝试因原 demo 窗口仍运行而在 NoUI 检查停止，尚未切换 manifest；已请求用户只关界面、保留后台 Run。后续实际交付凭据单列，不能把已上传/已实测等同原入口已更新。

最终完整本地普通/race各1272/2967 pass、186/243 skip，vet/mod/profile/limits/catalog全过。Windows整套首次530/1439 pass、12 skip、1 fail：已有group_order_test在元数据完成后、独立输入回执之前检查草稿，20次定向也见失败；首次PS7 -Command定向因argv拆成-test而未执行，保留exit2。补等待原pending归零，原精确写入断言不减；普通/race各20次通过，完整Windows后验另列。该补丁仅测试，不改变2a6b91f3产品源码。

实体第一轮：交互会话9备份4格式成功后创建窗口，拖选真实输出；完整字串等待超时。后经同桌面只读确认，系统剪贴板包含PUBLIC_CLIP_2718加额外空白，属于测试选区坐标/端点精确性失败，不能记成正确无空白复制。恢复助手只认可不带空白版本，拒绝恢复后退出，内存备份丢失；首轮原始剪贴板**未恢复**，原内容未记录，当前为合成文字；已明确告知用户并致歉。SSH会话0的空剪贴板与桌面9无关，不把它当桌面丢失证明。

后续修正仅测试辅助：按实际终端网格推导横向单元格，尾空白识别；每轮数据/格式备份增加当前用户DPAPI加密临时恢复文件及回读确认，未完成备份不能开始输入，恢复全部验证后删除。第二轮即使恢复成功，也只恢复第二轮开始状态，不能补称首轮私人剪贴板已恢复。所有加密备份/私人原文均不收集、不提交。

最终清理审计：4 个唯一原测试 manager/shell 结束，4 个精确任务已移除，私有测试镜像和共享测试 runtime 镜像均 0，强制结束 0；第二轮加密恢复文件不存在。用户原 demo 未被关闭/更新：最后只读检查仍有原 fed9fa6b UI，alpha 哈希仍 f41e1a0b02676f0bdba050dd029770a6692ed8aae3938f83be5561c91bd13b6f，等待用户只关闭该界面。没有以交付受阻为理由停止其后台 Run。

用户随后明确已关闭界面。2026-12-13 06:09:37 UTC 实际交付完成：原 `Agent Session Desk v2 Test` 快捷方式不变，旧 launcher 已解析到 `asd-copy-input-fixed-2a6b91f3.exe`，clean revision 与应用 SHA256 再次匹配。alpha 原子替换并保留旧程序/manifest，新的 manifest SHA256 为 5801d19948fd6bab38c271068e34af01280b2d723bd1028398c246e10d8ba661。交付前后 3 个原 runtime PID/FILETIME 全部保持；namespace/runtime 合同不变、数据文件读写 0、未替用户启动工作台。此为入口交付成功，不回填前述受阻尝试或首轮剪贴板事故。

[公开证据索引](2026-12-13-copy-input-evidence/index.json) 保存受控材料、1115 项 Go/module 指纹及各轮 native test exe 哈希，数量以索引为准。产品源码指向 clean 2a6b91f3；仅测试等待补丁指向 25e45702，生产源码保持相同。部分早期探针源码逐轮增补，原二进制哈希保留，不能声称全部早期 test 构建可逐行还原。`python3 -B docs/testing/results/2026-12-13-copy-input-evidence/verify.py` 只校验证据，不执行产品。339 目录保持 designed/not_run；整体 UI/Agent/资源/IME/发布及此前其他失败不自动提升。
