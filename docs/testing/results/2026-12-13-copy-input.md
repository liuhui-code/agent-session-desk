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
