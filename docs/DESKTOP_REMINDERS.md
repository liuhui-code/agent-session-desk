# 桌宠阻塞提醒

2026-12-16：Windows v2 Status Test demo 已更新 clean `aa0ee27d`。Anya 的 RUN 使用四帧伏案写作业循环，FREE 保留原坐姿眨眼、WAIT 保留原提醒。相同状态刷新不会重新开始动画；RUN 含未知回退，动画不是 Agent 进度证明。[预览、回归与交付状态](testing/results/2026-12-15-anya-homework.md)。
2026-12-13 开发版：[全部 Session 状态聚合](adr/0105-pet-session-activity-aggregation.md)已实现，**任一到期待人工 → WAIT／WAIT?；全部空闲 → FREE；其余 → RUN**。未开 Tab／后台会话也参与；缺失或过期观察不算空闲。RUN 是其余状态的显示汇总，原故障和未知仍在工作台可查，不授予自动投递权。当轮 Windows demo 更新到 `2c88c26b`（当前版本见上方），重新双击原 **Agent Session Desk v2 Status Test** 即可使用；原生模型／窗口回归与交付见[后续记录](testing/results/2026-12-13-pet-session-activity.md#windows-demo-后续交付2026-12-13)，新桌宠真实多会话实体流程仍待验。

开发版（未发布）已加入**无需 Agent 上报的确认表单推断**：当前已连接 pane 光标附近的完整 `Allow …? [y/N]` 等窄格式稳定出现后，显示 **WAIT?** 和疑问角标。待办里标 `Possible terminal form (inferred; verify)`，详情明确来自最后观察的屏幕；点击只打开原会话，不替用户选项。普通问号、可辨认的代码/引用示例与复制历史不触发。

这不是任意 Agent 的通用 form 识别：目前仅覆盖[ADR-0086](adr/0086-bounded-inferred-terminal-forms.md)列明的格式及可见光标条件；后台未打开的 pane 无新检测，已经发现的提示切走后保留最后观察。确认消失/换 Run/结束才清除，推断 snooze 不跨 UI 重启。显式事项优先，查看不解决，混合来源时仍 WAIT?；原有可信事项单独显示 WAIT。真实 Agent 与 Windows 窗口仍待验，详见[本地报告](testing/results/2026-12-02-terminal-form-inference.md)。


桌宠现在可显示[已有授权／选择提醒](ATTENTION.md)。使用新的 Windows 开发构建，在原工作台参数末尾加 `--pet`，例如：

```text
asd --terminal-bundle DIR --runtime-dir DIR --namespace NAME --state-dir DIR --pet
```

保留原来那套 backend／runtime／namespace／state 参数，才能看到同一作用域的事项；本功能不新增 Agent 接入步骤，也不自动识别所有终端中的授权文字。旧 exe 不支持此开关，独立 `asd-pet-demo.exe` 仍是外观演示。本机日常快捷方式已启用桌宠与系统记事本，数据库备份、升级及安装竞争修复见[交付报告](testing/results/2026-11-26-integrated-desktop.md)；Alpha 2 包含既有提醒联动；新增 Anya 的可用构建单独记录。

## 选择角色

[Alpha 3 完整便携包](https://github.com/liuhui-code/agent-session-desk/releases/tag/v0.1.0-alpha.3)的 Start.cmd 已默认启用 Anya，旧 Alpha 2 保留；仅程序更新不修改旧启动脚本。完整 ZIP 的 Windows 首开／重开和公开资产校验见[发布报告](testing/results/2026-11-29-alpha3-public-release.md)。

2026-11-29，本机 Windows 日常快捷方式已更新到 a9c1e2a 构建，并固定传入 `--pet --pet-style anya`，因此该快捷方式默认显示 Anya。四个表情：空闲睁眼微笑、闭眼眨眼、举手提醒、歪头疑问。原配置不改，菜单仍可临时切换小猫；[交付记录](testing/results/2026-11-29-anya-daily.md)与公开 Alpha 2 分开。

新构建保留默认小猫，新增阿尼亚：`asd --pet --pet-style anya`，其余原 scope 参数保持。也可右键桌宠／托盘，选择 **Character: Anya** 或 **Character: Cat**，即时切换，不需要退出终端。菜单选择只影响本次运行；下次由启动参数决定。不写入 launch.toml 或 ui.toml，不修改 Agent 配置。改变已运行工作台的启动参数须先正常退出 UI；重复启动仍只恢复原实例。

阿尼亚沿用 FREE／WAIT／RUN、点击定位和原表单授权，切换角色不会批准或处理事项。只解码当前角色的四帧，不额外启动进程。独立预览为 `asd pet-demo --style anya`，始终标 DEMO。[ADR-0078](adr/0078-bounded-selectable-pet-characters.md) · [实际验证与边界](testing/results/2026-11-29-anya-pet.md)。已公开 Alpha 2 不含这次角色新增，需本轮构建。

- 全部当前会话有有效空闲观察才显示 FREE（不代表 Agent ready），其余无待人工时显示 RUN；待处理显示 WAIT 及数量，待批准为 `!`、待回答为 `?`。
- 点击猫／右键 Open workbench / pending item：有可验证待办时优先打开未查看事项，重新核验后定位原会话；否则只恢复原工作台窗口，支持已最小化的原窗口。看过仍待处理，继续在原终端表单中选择。
- 失联或观察失败归到 RUN；已有待人工仍保持 WAIT? 与数量，故障不会解决事项或授予点击导航权。
- 托盘固定提示点击恢复；实时数量与 FREE／WAIT／RUN 在宠物本体显示，眨眼／换角色不再每次同步更新托盘。
- 拖动移动；右键隐藏／恢复或关闭提醒。隐藏后用托盘恢复，隐藏期间仍接收状态；关闭宠物不会停止会话或处理请求。
- 工作台退出时宠物一起退出，没有新增常驻后台。

普通状态变化不抢焦点；Windows 若拒绝前台激活或窗口归属无法确认，工作台会提示自行切回原窗口。同宿主多个 Tab 的精确前台选择仍待验；不使用模拟快捷键强行激活。

[ADR-0051](adr/0051-pet-existing-blocking-reminders.md)记录边界，[局部执行报告](testing/results/2026-11-26-pet-blocking.md)记录实际通过范围。原生窗口／后端模拟表单通过不等于实体鼠标、真实 Agent、长期资源或完整 Windows Terminal 桌面验收。

后续 [R5 实机集成](testing/results/2026-11-26-integrated-desktop.md)已在指定宿主中验证从记事本点击猫恢复原 Windows Terminal 前台及原表单；不提高同宿主多个原生 Tab、其他应用或实体鼠标的接受范围。

[ADR-0054 修复](adr/0054-pet-workbench-restore-and-blink-anchor.md)补齐空闲点击，并将闭眼图的身体锚点对齐睁眼图，保留原眨眼节奏。针对记事本／最小化与草稿的实际验证见[报告](testing/results/2026-11-26-pet-interaction.md)；名字上方跳动碎片的[补充修复](testing/results/2026-11-26-pet-fragment.md)也已更新到日常入口。已运行的旧界面不会自动替换，须退出后再用快捷方式启动，后台 Run 保留。

暂停的 pending 不计入 WAIT／点击定位；到期后由原刷新恢复。Alt+A 可查看全部。工作台退出没有后台计时；详见 [ADR-0056](adr/0056-bounded-attention-center-and-snooze.md)。
