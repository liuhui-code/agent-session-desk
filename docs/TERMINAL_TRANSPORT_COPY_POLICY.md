# 终端传输 v2：复制动作与配置的准入

这是 [ADR-0097 §4.37](adr/0097-bounded-terminal-transport-and-independent-health.md#437-配置复制动作按效果准入实施中) 的候选实现合同。沿用 [copy 合同](TERMINAL_TRANSPORT_COPY.md)、原 Session/Run/pane、删除代次、copy authority 和原 FIFO；正常 runtime 及默认 v2 仍未启用。没有新增外部命令执行器、宿主剪贴板权限、能力位或 wire 字段。

## 根据实际效果决定是否执行

配置了 `copy-command` 不再整体禁用复制导航。预检与原生执行共用 `input_operation::copy_key_token` 的 token 分类；动作仍由原模式和绑定决定，不替换用户键位。普通 shell 的输入编码不变。

| 当前状态或配置 | 行为 |
| --- | --- |
| 非空 `copy-command`，普通导航／选择／搜索 | 保留本地操作，仍须通过原身份、模式和 host 订阅／clipboard-off 校验 |
| 搜索／goto prompt 中的文字 | 按原生 prompt 输入；`y` 或配置为 yank 的字符不自动成为复制命令 |
| 非空 `copy-command`，可能 yank 的内建键或有限绑定 | 执行前整包 `mode-refused`；不先移动、修改 buffer 或产生宿主事件 |
| 非空 `copy-command`，pointer press／drag-begin | 在承诺未来 yank 前拒绝；不在松开后才发现无法兑现 |
| 有限配置绑定 | 仅允许原白名单中的 `send[-keys] -X [-N n] action`，有限次数；不执行任意脚本、target、管道、链或 shell evaluator |
| 绑定动作会同步触发 `pane-set-clipboard`／`pane-mode-changed` hook | 对应 hook 存在时拒绝，包括显式空 hook；不让有限命令名隐藏任意回调 |
| 原池不足以支付配置 Command clone | `native-capacity`，保留原连接／选区；不执行后再补额度 |
| `S-y`／`S-Down` 等修饰 token | 走原 named-key 解析和实际修饰绑定，不能把 `S-y` 当成字符序列触发 `y` |

预检遵循实际绑定优先级、pending find／text-object 字符、进入 prompt 和退出 copy 后停止解释的顺序。拒绝只消费原 wire 请求及对应基线，客户端仍按既有合同取得并确认新 checkpoint；不重放请求。

这里的无副作用拒绝只指执行前已确认的准入失败；原生执行已经开始后的工作限额、提取或 I/O 失败仍沿既有不确定结果／终止合同处理，不承诺回滚已执行的动作，也不补发原请求。

`S-` 分类修正也适用于原 legacy 复制 send-keys 路径。旧 IPC 格式和普通 shell 路径不变；这是可观察的复制键路由修复，不能描述为所有 legacy 行为完全未变。

| 组合 | 本轮兼容性 |
| --- | --- |
| 现有 Go＋旧 runtime | 不产生新协议请求；仍受旧复制行为限制 |
| 旧前端＋本轮正常源 runtime | 原 legacy／compact 表示；复制 S- token 路由修正适用，不公布 v2 |
| 显式 v2 候选＋本轮私有注册 runtime | 使用原 copy-interaction／pointer 协商，新增效果准入与策略代次，不新增 feature |
| 生产默认／便携包 | 未启用、未更新 profile 或发布；不能只替换 Go 程序声称获得该后端行为 |

## 预算与权限代次

原 Context（或原 release 预留）支付小型解析临时量。匹配配置绑定时，在原 32 MiB 逻辑池再预付 8192 字节文本上限加原生 Action descriptor，同步调用完成后归还。未提高池总额，不把该报价当作堆／RSS 上界，也不在每个键创建 worker。

config 与 CLI 的 `copy-command` 实际值变化都递增原 copy authority。空→非空→空不能恢复旧 press，即使之后取得新 checkpoint；同值保存不撤销未变的手势。原 release 预留、不合成 up、不重放及保留原 shell 的约定不变。

## 范围与验证

该实现只收窄已证实过宽的拒绝并保护实际执行边界。任意外部 copy 命令、复杂绑定、其他原生 hook 的完整预算和资源公平性仍未验收；未声称每类用户代码均可安全执行。Windows 原生键鼠、ConPTY、宿主剪贴板和用户现场仍待验证。

真实 Unix PTY、原 psmux 绑定／模式引擎、宿主调用计数替身及容量压力的 RED/GREEN 见 [实际报告](testing/results/2026-12-05-terminal-copy-effect-admission.md)。系统剪贴板与外部程序均未调用；Windows 交叉构建单列，不替代实机验收。
