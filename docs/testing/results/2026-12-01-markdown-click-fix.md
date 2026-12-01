# Markdown Ctrl+单击：固定上游审视与修复

2026-12-01；基线 **6b21116**（上轮只读定位），本轮保存本地成果，不推送／发布。Windows 仍离线，没有 SSH／桌面连接、真实编辑器调用或用户文档访问。已提交的会话删除、BTab、流修复和键盘路由保留。

## 方案审视

| 一手来源 | 确认原则 | 本地取舍 |
| --- | --- | --- |
| WezTerm `b65608c35ff43c8cc746945b48f1f6d96472e116`，[hyperlinks recipe](https://github.com/wezterm/wezterm/blob/b65608c35ff43c8cc746945b48f1f6d96472e116/docs/recipes/hyperlinks.md)、[open-uri](https://github.com/wezterm/wezterm/blob/b65608c35ff43c8cc746945b48f1f6d96472e116/docs/config/lua/window-events/open-uri.md#L3) | OSC 8 可有不同于标题的目标；激活后可独立决定如何打开。 | 保留 target，复用原 ResolveMarkdown／编辑器。没有采用 recipe 中把编辑命令发回 shell 的方式。 |
| VS Code 1.106.3／`bf9252a2fb45be6893dd8870c0bf37e2e1766d61`，[adapter:80](https://github.com/microsoft/vscode/blob/bf9252a2fb45be6893dd8870c0bf37e2e1766d61/src/vs/workbench/contrib/terminalContrib/links/browser/terminalLinkDetectorAdapter.ts#L80)、[local detector:99/105/258](https://github.com/microsoft/vscode/blob/bf9252a2fb45be6893dd8870c0bf37e2e1766d61/src/vs/workbench/contrib/terminalContrib/links/browser/terminalLocalLinkDetector.ts#L99) | 用真实 isWrapped，而非行长猜测逻辑行；限制候选长度，字符串范围转格范围，再由 resolver 验证文件。 | 固定 rows_v2 无 wrap／逐格 map，只采用独立校验和范围映射原则；不移植它的跨行能力。 |
| VS Code [官方终端 links 说明](https://code.visualstudio.com/docs/terminal/basics#_links)、WezTerm [官方 OSC 8 示例](https://wezterm.org/recipes/hyperlinks.html) | 识别显示文本、识别明确 URI 与打开实际文件是不同步骤。 | 标题可见不等于路径存在；无效显式 URI 不能退回打开同名标题。 |

本轮经 Context7 resolve/query 查阅 WezTerm，再取上述官方 Git 源固定 SHA；VS Code 固定正式 tag，不把用户给的移动 main 当不可变来源。六个原文件／许可的 URL、字节数与 SHA256 在 [upstream.json](2026-12-01-markdown-click-fix-evidence/upstream.json)。两仓库 MIT，完整许可随证据；产品实现独立编写，无 TS／Lua 源码复制、新依赖或后端升级。决定记录为 [ADR-0083](../../adr/0083-preserve-explicit-document-links-and-visible-ranges.md)，只替代 ADR-0052 的文本限定、整行拒绝与前缀宽度命中部分。

## 已实施

- [screen.go](../../../internal/terminal/screen.go#L56) 增加可空 link；[screen_links.go:11](../../../internal/terminal/screen_links.go#L11) 在真实 OpenPSMux 解码后限制每条 4096 字节、每帧累计 64 KiB。超长／控制字符目标变为空目标，保留“显式但无效”的身份。未知协议字段兼容仍在，frame／stream 原边界不变。
- [display_line.go:36](../../../internal/terminal/display_line.go#L36) 按实际 Go Render 使用的文本过滤、FirstGraphemeCluster 和完整 glyph 截断生成按需格→字节范围。宽字两格指向同一 grapheme；同格不同 link／隐藏属性冲突拒绝。这里是 **Go 显示投影，不是伪造的 native cell map**。render／copy render 只提取同一个过滤 helper，不输出 OSC 8 给宿主。
- [document.AtByte](../../../internal/document/links.go#L38) 提供完整可见语法范围；[workspace_document_reference.go:10](../../../internal/ui/workspace_document_reference.go#L10) 点击优先明确 URI，文本回退只接受完整候选范围。边框占满行不再否决内部完整路径；上一行满宽时，带本行分隔／引号／Markdown 边界的候选可以打开。裸路径触及右边缘、上一行满宽且当前裸目标从第 0 格开始、缺失闭合语法、截断、多行拼合仍拒绝。
- [workspace_snapshots.go:29/65](../../../internal/ui/workspace_snapshots.go#L29) 给 URI 字节和指针计费，并独立复制目标；原四份／512 KiB 快照上限不增。没有额外全屏格缓存、轮询或常驻进程。
- [workspace_document.go:33/89](../../../internal/ui/workspace_document.go#L33) 保留焦点、Ctrl、内容区域、活动手势、搜索提示与原 generation／Run 校验。显式坏目标被消费并提示，不能落回标题。异步解析提交前另核对 CopyMode／scrollback offset；翻页后不打开旧结果。真正文件解析、当前目录查询、默认关联／notepad 参数和系统委派源码未改。

## 回归与证据

使用原诊断固定 parser 生成的四份帧，来源 SHA 与 [6b21116 证据](2026-12-01-markdown-click-evidence/REPLAY.md)相同；新帧副本位于 internal/terminal/testdata/markdown。实际 OpenPSMux／net.Pipe、固定 SGR decoder、实际 Model 一起运行；document service 和 editor 是受控替身，真正路径校验另外用 t.TempDir 与原 Manager 测试覆盖。这些是本地可执行分段证据，不是 Windows／真实 Agent 端到端。

| 行为 | RED／观察 | 最终行为 |
| --- | --- | --- |
| OSC 8 的“查看文档”隐藏目标 | resolver 之前意图为空 | 原 file URI 进入 resolver，一次打开替身，标题不参与猜测 |
| 满宽框内完整路径 | 整行守卫提前返回 | 完整内部候选被接受；右边缘裸目标继续拒绝 |
| 组合字符与同格不同属性 | 最初用 DecodeSequence 时，ASCII 后的 combining mark 被分离，冲突未拒绝 | 改用与 Render 截断一致的 FirstGraphemeCluster；组合字符、宽字两格与冲突格回归通过 |
| 目标进快照 | 原容量统计忽略 link | 原预算计费、克隆所有权；不改变原 Session／Run |
| 复制页改变 | 旧 resolver 仍调用 opener | 页面 stamp 改变后拒绝 |
| 复制 native／Go 宽度不一致 | RenderWithCopyStyles 实际空白的位置可能被命中 | 不知道逐格 map 时保守拒绝该行，正常复制浏览保持 |
| 缺少开／闭引号 | 非边缘位置仍可能退回裸文件名 | 未闭合引号相邻的裸候选拒绝，完整引号及原位置后缀保持 |

首次 OSC 8 GREEN 尝试仍失败：UI 提前调用按当前 OS 解释的 NeedsDirectory，使 macOS 合成 Windows URI 被拒绝；撤掉这一重复前置校验，仍由原 Manager 验证。中间一次 GREEN 有未用 import 的编译失败，已修正；保存为开发过程，未冒充通过。

最终定向 **20 顶层／72 含子项，零失败／跳过**；完整普通与 race 各 **815 顶层／1998 含子项通过，1 个非 Windows 测试跳过**，20 个 package pass、4 个无测试文件的 package skip，两次进程退出 0。`vet`、`go mod verify`、源文件行数及目录检查通过，Windows amd64 交叉构建通过但未执行。命令、exit code、源码指纹与静态检查见 [summary.json](2026-12-01-markdown-click-fix-evidence/summary.json) 和 [复现说明](2026-12-01-markdown-click-fix-evidence/REPLAY.md)。首次完整普通／race 的三类失败均为沙箱拒绝本地 TCP／HTTP 替身监听，随后在允许回环监听的环境重新完整执行；初次原始 JSONL 和最终日志分别保存。没有打开 Windows 测试门禁。

TC-TRM-020 扩充场景，ID 与全部 339 项 designed/not_run 基线保持；目录工具只校验／渲染文档。ADR、Feature Ledger 与使用说明同步，所有新增／修改产品源文件总物理行数 ≤500。

## 兼容矩阵与剩余限制

复制页检查依据当前已观察到的 CopyMode／offset 等值比较，不是后端稳定行版本；相同 offset 的内容替换或未观察到的往返没有新增协议保证。沿用原 Run／generation 守卫，不把本轮局部页校验声称为完整历史行身份。

| 输入／状态 | 本地结果 | 尚未证明 |
| --- | --- | --- |
| 裸路径、引号、基本 Markdown、file URI、位置后缀 | 原识别／文件策略回归保留；完整候选可打开 | Windows 真实关联、权限及用户目标是否落盘 |
| OSC 8 中文标题，标题像另一文件 | 优先原 URI；无效目标拒绝，零标题回退 | 原 Agent 是否确实输出 OSC 8、原始控制字节是否到达 |
| 中文、组合字符、emoji、两个相邻链接、半宽／宽字边缘、ZWJ 固定帧 | 按 Go 重绘格命中，不按 backend 总宽比例缩放；不点击被裁掉的半字 | 实际 Windows Terminal 字体／宽度选择，不能从本机输出证明物理点击格 |
| 普通一致宽度复制浏览／搜索提示 | 前者允许，后者拒绝；复制翻页取消旧意图 | native／Go 宽度不一致时本轮保守拒绝，未取得逐格协议 |
| 管理焦点、非 Ctrl、Ctrl+Alt、隐藏字、已有程序手势 | 不打开；有效 Ctrl 点击及其 move/up 不送子程序，不重复打开 | 实体 Ctrl／坐标是否被宿主消费 |
| 旧连接、切 Run／Tab、复制页变化 | 旧结果不打开新对象，原身份保持 | 系统已接受的外部打开不能撤销；不声称委派即窗口可见 |
| 满宽上一行 + 下一行第 0 格裸路径 | 缺 wrap map 仍拒绝；缩进／引号／Markdown 可明确边界 | 无法区分固定帧里那次真实 CRLF 与潜在 soft wrap；未伪造元数据 |

后续 Windows 验证按用户要求保留：合成临时 Markdown 文件＋真实自定义 Agent 原始输出、实体 Ctrl 单击、两种编辑器策略、复制／切页／切 Run、原 shell 输入连续性。宿主先消费超链接的问题仍按上轮固定 Microsoft Terminal 源记录独立验证；本轮没有向外层重发 OSC 8，也没有改宿主设置来绕过。
