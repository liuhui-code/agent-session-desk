# 华为 CodeAgent 提问漏报

2026-12-20，TC-ATTN-006，补充 ADR-0133。用户确认漏报发生在华为内网的 `codeagent`，终端面板已等待用户回答。

Alpha 11 的结构化筛选要求收到画面中完整的 `question.asked` JSON。视觉路径另有 Codex 和 DevEco 的规则，但不识别 CodeAgent 专用提问操作条及编号选项。参考公开集成中独立的 serve 事件处理和终端菜单替身，证据限定在集成代码和合成布局，用户现场是否同时输出事件正文仍未知。[公开 serve 事件处理](https://github.com/TianLin0509/ai-hub-huawei/blob/fbf9e9c464c07a2c3d2c9e7ad10d1c952612b630/core/codeagent-serve-client.js) · [公开合成提问布局](https://github.com/TianLin0509/ai-hub-huawei/blob/fbf9e9c464c07a2c3d2c9e7ad10d1c952612b630/tests/fixtures/codeagent-permission-standin/fake-permission.js)。

现用原有视觉观察确认 CodeAgent 的专用操作条、连续编号和唯一高亮，生成普通疑似提问事项。现有稳定双观察、无需 HTTP、同一题去重和回到当前输入框后清除保持。模型选择与审批共用的 `Navigate` 操作条不作为提问依据。发现列表暂缺或标未知时，已同步的原终端仍提供画面证据，导航继续校验目标可用性；已知终止或替换的 Run 不提供新观察。布局补白单独受网格面积预算限制，去补白后的 16 KiB 与 4,096 run 上限保持。

两个检测 RED 分别复现华为 CodeAgent 夹具无法分类，以及相同的可识别题目在 240×100 的补齐网格漏报。补上识别器后，UI 层在已同步连接且列表暂缺时仍单独复现漏报。修复后，本地模型覆盖去重、分行操作条、旧题残留、普通输出、退出、发现漏列、原 Run 提示和零自动输入。独立审查发现共用菜单底栏误报和填充原始预算两处边界，已收紧并补旧提问标头下的模型／审批反例。DeepSeek 工作包预检只执行了现有通过的测试，实际模型请求及应用补丁均为零，修复由 Codex 完成。

Windows 程序和新增合成原生测试已交叉构建。Windows SSH 两次连接超时，未运行原生测试或更新桌面 demo。真实 CodeAgent 本地化、无编号选择以及用户现场具体版本仍待验证。未推送或发布 GitHub 版本。

本地全量 Go 测试和竞态测试均通过，`go vet`、模块校验、源码行数、用例目录和差异检查通过。Windows 候选二进制的 SHA-256 为 `706928b071e879f949657767943dbeb2bde4d49aa6a86f78f248b1e891b4d133`，源清单 SHA-256 为 `3daa908aef03f4a8aa738f0311f261d580e0c8a0fdf086e5e6db1523b7defa61`。

## Windows demo 后续

随后在 Windows 10 build 19045 用包含该修复的更新源码执行 `TestWindowsCodeAgentQuestionThroughNativeTerminal`。隔离 psmux 内的合成提问生成原 Run 的疑似提醒，提示刷新后事项清除。该版本已部署至 **Agent Session Desk v2 Status Test**。真实华为 CodeAgent 的现场场景仍待验证。[实际交付](2026-12-20-windows-demo.md)。
