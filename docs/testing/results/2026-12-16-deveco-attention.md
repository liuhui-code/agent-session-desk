# DevEco Code 人工介入漏报适配记录

日期：2026-12-16。基线 main `7e60d2a5`，用户使用发布版 Alpha 9；关联 TC-ATTN-006、FL-020／018、ADR-0124。用户已明确不是要求复现某个本地构建，处理不以其再次提供版本或材料为前提。

## 结论与证据

Alpha 9 与基线 main 的 `internal/formwatch`、`ui/form_inference.go`、`ui/form_background.go`、`attentionhttp`、`pet/live.go` 无提交差异。既有 `codex_picker.go` 只接受 Codex 固定标题／编号选项／操作条，另有窄 inline `[y/N]` 规则；DevEco 的 `△ Permission required`、水平 Allow once／Allow always／Reject 和 question 操作条不在支持范围。`cli/attention_http.go` 对缺少 `attention-http.json` 返回禁用，明确绑定仍为必要条件。由此确认默认 DevEco 适配缺失；不能把“已有 HTTP 监听代码”当作用户已启用监听的证据，也不把宠物状态聚合直接判为根因。

新增源码派生合同后，未改实现先执行 `go test ./internal/formwatch -run TestDevEco -count=1`：六种前台合同全部 `foreground form missed`，稳定审批生命周期得到空列表。原始失败暂存在 `/tmp/asd-deveco-red.txt`。这是本地确定性反例，**不是用户现场或真实 DevEco 的运行复现**。

## 改动

- `internal/formwatch/deveco_picker.go`：左边线、固定操作条和对应内容共同识别；支持审批、窄窗、多题／多选／自定义答案、Review、Always allow、Reject permission。无分隔边线侧栏按内容列裁开，不硬编码宽度。选中符号／侧栏不参与请求摘要。
- `observation.go`／`detect.go`：前台完整帧和后台 live-grid 共用 matcher；不借历史、末帧缓存或普通输出替代现场观察。
- `tracker.go`：DevEco 的 approval／question Kind 传到原提醒项；仍是 Inferred，保留 750ms 稳定双观察、32 项、16KiB／4096 run 预算及原身份绑定。
- 既有 UI 待办／列表和 AttentionObserver→Companion 共用同一项，宠物 WAIT?；双观察消失清除，不完整观察保留为未知，旧工作台代次不能串源，检测不写入终端。

没有提交答案、批准、输入模拟、放开 DevEco permission 配置或新增常驻进程；HTTP 的 question 生命周期和显式绑定不改，POST permission 单独不能发现新审批。

## 来源与限制

官方 [DevEco Studio 页面](https://developer.huawei.com.cn/consumer/cn/deveco-studio/)区分 AI Agent 包 `@deveco/deveco-code` 与构建工具 DevEco CLI；没有用后者的 LSP API 当作 Agent 待办 API。官方[通用配置](https://developer.huawei.com/consumer/cn/doc/HarmonyOS-Guides/ide-deveco-code-common-configure/)引用 OpenCode schema，但不能据此假定某个端口、sessionID 或 HTTP 配置已存在。Context7 未找到精确 DevEco Code AI CLI 索引，返回的 DevEco CLI 构建工具资料未用作接口依据。

官方 npm stable 包查询为 `0.3.1-stable`，启动包装下载后按官方 SHA512 验证，仅检查 README／LICENSE／配置与包信息；未运行 postinstall、native CLI、登录、访问私人会话或修改用户配置。大型 native 包下载过慢，终止本任务原下载进程；不完整归档没有执行。

UI 文字／结构参考第三方 [CarSmallGuo/deveco-code 的 0.1.0-TD.4 分支](https://github.com/CarSmallGuo/deveco-code/tree/0.1.0-TD.4)；源摘要、路径和夹具性质记录于 [testdata README](../../../internal/formwatch/testdata/README.md)。该分支与官方 stable 同一性未证明。`deveco-contract-*.txt` 为人工合成的源码合同，pet 测试经真实 Go 原生协议解析／Model／轮询／Companion 组件，底层对端仍是 net.Pipe 替身。

因此本轮证明适配规则及组件链路，**不宣称用户现场已消除漏报、最新 DevEco 原生格式或 Windows Terminal／ConPTY 已实测通过**。中文操作条、操作条被裁掉的极窄画面、其他未声明表单、采样间短暂出现后消失、UI 退出后仍有独立边界；裸输出若完整仿造相同界面，仍可能触发推断，不能当可信事件。

## 回归与检查

最终定向 15 顶层／53 含子测试通过；普通与 race 各 1430 顶层／3289 含子测试通过，191 顶层／248 含子测试环境跳过，0 失败，27 测试包与 6 无测试包。vet、module verify、源码上限、catalog、diff 检查通过；formwatch／UI／pet 三个 Windows 测试程序交叉构建通过。最终命令、实际计数与退出结果见[机器可读检查记录](2026-12-16-deveco-attention-checks.json)。普通／race 全库、vet、module verify、源码上限、catalog 与 Windows 三个测试程序的交叉构建分项记录；交叉构建不算 Windows 执行。

定向覆盖前后台六种表单、宽／窄布局、普通输出／围栏／引用／过期输出反例、选中与侧栏摘要稳定、多题／多选／无自定义选项、瞬态不提醒、不完整不清除、清除后新 occurrence、切换与旧帧隔离、未打开后台会话无需 HTTP、原生帧协议→UI→宠物 WAIT?→清除和零自动输入。既有 Codex 真实录制夹具／前后台及宠物回归同跑，保留其原证据性质。

初版完整检查通过后，补“不完整 question 操作条仍为未知”的边界，再执行最终完整检查。Windows 实机未执行；未更新 demo、推送或发布，本地修改不改变用户已安装的 Alpha 9。

## 委派与审查

按仓库约定尝试两个只读 CodexSaver 包：HTTP／permission 审查被 protected-domain 路由到 Codex（0 API 调用，未重试绕过）；聚合链路由 deepseek-v4-pro 进行一次只读分析，但返回缺少路由要求的 patch 字段，没有可应用补丁或实际检查。Codex 接管实现、全部验证和最终审查，采纳部分结构线索；其“freshness 会隐藏宠物数量”推测经 `pet/live.go` 核对不成立，未采纳。worker 实际应用代码补丁为 0。
