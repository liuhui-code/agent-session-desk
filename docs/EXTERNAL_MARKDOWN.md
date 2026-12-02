# 打开外置 Markdown 文档

2026-12-02 开发版未发布补充：支持 `说明：docs/plan.md，请查看。` 等带正文/中文句读的裸引用；同一行已有 Markdown 标记不再禁掉另一独立路径。含空格或会与正文混淆的句读文件名请用 ASCII 引号或 `[标题](路径)`。不支持的复杂 Markdown 内部片段仍不能当作另一个文件打开；原 OSC 8 优先级、焦点、白名单、同 Session/Run 与编辑器策略不变。[回归报告](testing/results/2026-12-02-input-inline-regressions.md)。


Windows 开发工作台中，先将焦点放到内容区，再按住 Ctrl 单击 Agent／CLI 输出中的完整文件路径或 Markdown 链接。系统会用 .md／.markdown 的默认编辑器或阅读器打开文件，终端不接收这次点击对应的输入。

支持以下单行输出：

```text
C:\project\docs\plan.md
"C:\work space\设计.md"
`docs/plan.md`
[设计文档](C:/project/docs/设计.md)
[设计文档](<C:/work space/设计.md>)
file:///C:/project/docs/plan.md
```

相对路径按原会话 pane 报告的目录解析；目录未知时提示使用绝对路径。shell 切目录、历史输出或远程目录可能与当前 pane 报告不同，推荐 Agent 输出绝对路径，不按工作台所在目录猜测文件。路径含空格时需要引号或明确链接边界。行／列后缀与锚点只用于识别文件，首版不控制默认程序跳转位置。

文件必须已存在且为普通本地 Markdown 文件。换行、右边缘截断、复杂嵌套链接和有歧义的路径不自动重组；可以加宽窗口或让 CLI 输出短的完整引用。普通单击／拖动继续终端原有选字或程序鼠标行为。

打开失败会在底部显示原因；没有默认应用时，先在 Windows 中为 .md 配置默认编辑器／阅读器。成功提示表示已请求打开，不表示已阅读。切换会话或断连会取消尚未提交的解析结果。

本地 main 按 [ADR-0083](adr/0083-preserve-explicit-document-links-and-visible-ranges.md)已保留 OSC 8 隐藏的本地 Markdown 目标；标题可以是“查看文档”，无效目标不会退回猜标题。满宽边框内、或由行内空白／引号／基本 Markdown 明确隔开的完整单行引用可以点击。右边缘裸路径、上一行满宽后从第 0 格开始的无包围裸路径仍可能续行，继续拒绝，不自动拼接。实际范围见[修复报告](testing/results/2026-12-01-markdown-click-fix.md)。

Alpha 3 已包含原功能入口，公开 Start.cmd 缺省使用 Windows 文件关联，但**尚未包含这次修复**；此前日常快捷方式的记事本参数不代表所有公开包默认值。发布版旧限制及 Windows 待验见[前轮诊断](testing/results/2026-12-01-markdown-click-diagnosis.md)；历史默认阅读器／实体鼠标验证边界见[原实际报告](testing/results/2026-11-26-external-markdown.md)、[日常交付](testing/results/2026-11-26-integrated-desktop.md)和 [ADR-0052](adr/0052-open-external-markdown-documents.md)。

用户可在工作台启动时显式指定 `--document-app system-notepad`，使用系统记事本，不修改默认关联；省略或 `--document-app default` 继续使用 Windows 有效关联。[R5 桌面报告](testing/results/2026-11-26-integrated-desktop.md)已验证受控文档实际可见及外部编辑器跨 UI 退出存活，其他阅读器和实体鼠标仍另验。
