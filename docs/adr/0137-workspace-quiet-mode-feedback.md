# ADR-0137 工作区顶部与模式反馈

- 日期 2026-12-19
- 状态 已实现／本地验证
- 关联 [ADR-0134](0134-workspace-bottom-notices.md)、[ADR-0136](0136-workspace-compact-headers-and-divider.md)

撤去常驻 Sessions 和终端标题色带。分组导航和原生终端从各自内容首行开始，宽窗保留可拖动的高对比分隔线。

物理末行提供单行反馈，取消额外的底部空行。管理模式使用高亮 Navigation，终端模式使用低调 Terminal。模式词仅反映键盘路由，普通会话切换不替换模式词。快捷键由 Help 提供。实际状态和可点击待办继续按空间共用这一行，待办靠右，极窄时优先显示实际状态。

缓存画面只在确有缓存且空间足够时显示。在其上方的现有留白中补只读文字，原视口尺寸与缓存末行都保留。空间不够时显示连接占位。短窗优先保留终端最低高度。

交互参考为 Zellij 的按模式反馈、tmux 的可选状态行和活动窗格边框，以及 Lazygit 的焦点边框和可隐藏底部控制。[Zellij 工作区说明](https://zellij.dev/tutorials/basic-functionality/) · [tmux 入门](https://github.com/tmux/tmux/wiki/Getting-Started#customizing-the-status-line) · [Lazygit 配置](https://github.com/jesseduffield/lazygit/blob/master/docs/Config.md)。

## 侧栏层级

默认组的内置名称显示为大写、粗体和主题强调色的 WORKSPACE。用户命名的组保留原文。常规宽度下，分组中的会话名比其父组文字向右三格，程序信息随会话名缩进。窄栏和较深层级限制缩进，用于保住会话名与 WAIT／! 所需的显示空间。平铺沿用原对齐。

鼠标选中、活动色块及卡片高度依旧使用现有共享行矩形。[侧栏回归](../testing/results/2026-12-19-workspace-group-hierarchy.md)。
