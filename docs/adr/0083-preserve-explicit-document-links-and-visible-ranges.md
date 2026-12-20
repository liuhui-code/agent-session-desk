# ADR-0083：保留显式文档目标，按可见范围识别单行链接

- 日期：2026-12-01
- 状态：已接受并实现本地切片；Windows 真实点击／编辑器验收待做
- 关联：FR-03、FL-012/016/018；局部替代 ADR-0052 的纯文本命中及整行满宽拒绝，其文件与副作用策略继续适用

## 审视结果与固定来源

前轮 [6b21116 的诊断](../testing/results/2026-12-01-markdown-click-diagnosis.md)已证明固定 psmux parser／snapshot／rows_v2 保留 OSC 8 link，但 Go Run 丢弃；整行及上一行满宽守卫还会拒绝完整路径。可见文字不是链接目标，行宽也不是换行来源。

WezTerm 固定 `b65608c35ff43c8cc746945b48f1f6d96472e116` 的 [hyperlinks recipe](https://github.com/wezterm/wezterm/blob/b65608c35ff43c8cc746945b48f1f6d96472e116/docs/recipes/hyperlinks.md#L3) 使用 OSC 8 file 链接，[open-uri](https://github.com/wezterm/wezterm/blob/b65608c35ff43c8cc746945b48f1f6d96472e116/docs/config/lua/window-events/open-uri.md#L3) 将激活与外部打开策略分开。只借鉴职责分离；不采用示例里的 shell 注入、远程 fallback 或任意 URI 默认打开。

VS Code 固定 1.106.3／`bf9252a2fb45be6893dd8870c0bf37e2e1766d61`：[adapter:80](https://github.com/microsoft/vscode/blob/bf9252a2fb45be6893dd8870c0bf37e2e1766d61/src/vs/workbench/contrib/terminalContrib/links/browser/terminalLinkDetectorAdapter.ts#L80) 使用 xterm 的真实 isWrapped 收集逻辑行；[local detector:99/105/258](https://github.com/microsoft/vscode/blob/bf9252a2fb45be6893dd8870c0bf37e2e1766d61/src/vs/workbench/contrib/terminalContrib/links/browser/terminalLocalLinkDetector.ts#L99) 限长、映射字符串范围到 buffer 格并调用 resolver 验证。当前 psmux rows_v2 只有总 run width 与 link，无逐格／wrap map，不能声称实现了它的完整跨行能力。官方[使用说明](https://code.visualstudio.com/docs/terminal/basics#_links)也区分可验证文件链接和文本识别。

来源 URL、SHA256、位置及许可核验见[实际报告](../testing/results/2026-12-01-markdown-click-fix.md)。两个仓库为 MIT；只阅读并独立实现本地适配，没有复制 TypeScript／Lua 产品代码、增加依赖或替换后端版本。

## 决定

1. `Run.Link` 是可空目标；nil 表示无显式链接，空字符串表示被拒绝的显式元数据。每条至多 4096 UTF-8 字节、每帧累计 64 KiB；超额／控制字符元数据只保留“显式但无效”的身份，不能退回显示标题。原 2 MiB 帧限制与内容校验保持。http、网络、设备、非 Markdown、文件不存在等仍由原 resolver 拒绝。
2. link 随当前 Screen 及有界会话显示快照保存；快照独立复制并计入原 512 KiB／4 项上限。只在点击时构造单行投影，不建立全屏链接索引、历史列表、轮询或后台进程。
3. 文本投影共用 Render 的控制字符过滤，按同一 x/ansi `FirstGraphemeCluster` 建立字节范围与可见格映射；宽字符两格指向同一字素，组合字符不拆开。隐藏文字、跨同一字素的冲突目标、裁掉的半个宽字不命中。**这是 Go 重绘格，不冒充后台原始格**；固定 ZWJ 样例的 backend C 列 2、Go 显示 C 列 4，只使用后者定位。本机结果不等于 Windows 字体／最终宿主格宽已验证。
4. 点击可见显式 link 时优先取目标，不要求标题像路径；不向外层宿主重发 OSC 8。打开仍经原 Session／Run／pane 目录、最终普通本地 Markdown 文件校验与原 editor hook；不让宿主默认浏览器抢走本应用策略。
5. 文本识别器返回完整语法的字节范围及明确引号／基本 Markdown 边界。候选全部可见且无隐藏／冲突元数据才允许。完整的引号／Markdown 语法可以到右边缘；裸路径到右边缘仍拒绝。上一行满宽只影响从本行第 0 格开始且无明确包围边界的裸路径；行内空白／明确语法隔开后可用。满宽边框不会再否决内部候选。绝不根据满宽猜拼多行，也不把后台未传出的硬换行当成已知信息。
6. Ctrl 精确修饰、终端焦点、复制搜索／程序手势、单次打开及配套鼠标消费沿用原路由。异步解析除了原 generation／Run／连接检查，还核对 CopyMode／scrollback offset，翻页后不提交旧解析结果。已发给系统的委派无法撤销，成功仍只表示请求已返回。

## 验证边界

2026-12-20 补充：Ctrl 悬浮和 Ctrl 单击共用当前原生画面的可见格、完整目标与原会话解析。悬浮只为当前目标安排一个待完成校验，移动到其他目标时取消旧校验；确认后在原字符样式和几何上加下划线。点击重新解析文件及目录，切换视图、翻页或画面内容失效后不采用旧结果。无需宿主代为打开链接。仅报告移动时修饰键的宿主需要实际移动指针，实体 Windows 鼠标待验证。

复制模式的绘制会按 native run width 推进。当它与 Go 可渲染的逐 grapheme 宽度不一致时，当前协议无法证明格子对应关系，整行的文档点击保守拒绝；不按总宽比例缩放坐标。普通一致宽度的复制浏览仍可打开，搜索提示保持拒绝。后续取得真实逐格／wrap 元数据后再扩展，不在本轮改动复制绘制或 psmux。

逐项保存 OSC 8 标签、满宽边框、缓存容量／所有权与复制翻页的 RED→GREEN。固定后端原帧经过真实 OpenPSMux 与合成 SGR 解码到实际 Model，文档服务／编辑器为替身；另有普通路径、Unicode、宽字两格、边界／截断、冲突属性、焦点／复制／鼠标、旧 Run 以及原 resolver 回归。实际计数和完整检查以报告为准，不把替身、跨编译或上游源码当成 Windows 执行。

本轮不发布；Alpha 3 安装包保持原字节和旧限制。实体 Ctrl+点击是否到应用、原 Agent 输出字节、宿主链接抢占、默认关联／记事本、真实 Windows 字体和复制格宽留待实机。没有放宽 URI authority、网络／WSL 路径、扩展名、编辑器参数或任意文件访问范围。
