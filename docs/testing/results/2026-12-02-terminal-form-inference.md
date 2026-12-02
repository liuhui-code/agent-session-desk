# 2026-12-02 原生终端表单主动推断与桌宠投递

本轮从诊断推进到最小实现；用户不需要修改 Agent 或调用 attention report。仅本地源码、合成帧和隔离测试；未连接 Windows、未操作日常会话、未部署／推送／发布。决定见 [ADR-0086](../../adr/0086-bounded-inferred-terminal-forms.md)，补充 [ADR-0051](../../adr/0051-pet-existing-blocking-reminders.md)。

## 基线与确诊边界

Alpha 4 `827b42aa7bcbdb154acd9c690e22154444f99fd0`；改动前 main `4aded99f22c6aff75484a5cc105a6e59d22842a8`。两者 `cmd/internal/tools/go.mod/go.sum` 差异为空，链路十个文件 SHA256 逐项相同，见 [baseline-source.json](evidence/2026-12-02-form-inference/baseline-source.json)。原提交保留，新能力不属于已公开 Alpha 4。

| 段落 | 源码位置（当前工作树） | 可确定的事实 |
| --- | --- | --- |
| 显式生产者 | `internal/cli/attention.go:17,64`；`internal/manager/attention.go:11` | attention-event 解析单对象、凭据及原 Run 验证，然后提交事件。没有 Codex/Claude/OpenCode 原生 form hook 或 waiting_user 订阅 |
| 写入与作用域 | `internal/store/attention.go:15,56,61,153`；`internal/store/agent_credentials.go:76` | scope + Session/Run 凭据、version/fingerprint、pending 与墓碑；等待不因“看过”结束，已知 Run/pane 退出才失效 |
| 工作区发布 | `internal/manager/groups.go:14,30`；`internal/ui/model.go:251` | Workspace 只读取该 scope 的持久 pending，再匹配原 live 身份；失败保留观察、publish(false) |
| 桌宠 | `internal/cli/workbench.go:48`；`internal/ui/attention_companion.go:23`；`internal/pet/live.go:34,99` | 必须启用 --pet；同 UI 进程的有界快照投递；无事件不产生 WAIT；没有屏幕文字检测的旧路径 |
| 原生窗口 | `internal/pet/window_windows.go:153,201`；`internal/pet/tray_windows.go:102` | 窗口隐藏仍更新模型；Quit 不会自行重启；未知为 LINK；UI 退出终止窗口。此为源码行为，本轮未执行 Windows |
| 旧模拟“form 成功” | `cmd/asd-fixture/attention.go:40,45,66`；`internal/pet/live_windows_test.go:209` | fixture 打印 `[y/N]` **同时另行执行产品 CLI 上报**，独立测试再输入并上报 resolved；不是从 PTY 发现 form |

[2026-11-26 Windows 模拟证据](2026-11-26-pet-blocking.md)是真实 psmux／SQLite／原生窗口的受控合作式表单，不是品牌 Agent 适配证明。普通 shell 内再启动自定义 Agent、Codex 或其他 CLI，只会贡献终端帧、当前程序等观察；启动方式本身不安装上报器。Agent 仅将真实表单渲染进 PTY 时，旧版没有任何 AttentionItem 生产者，这足以解释“完全没有提醒”，前提是现场确实没有显式适配器。没有读取现场数据，不能据此断言其 scope/窗口也都正常。

若合法显式 pending 已存在，则仍应分别查 exact scope/exe、原 Session/Run、snooze、TerminalAvailable、列表错误、--pet、窗口隐藏/关闭；不能用本次启发式掩盖旧投递故障。对这些既有路径的本地全仓库/定向回归与真实 Windows 验收分开。

## 已实施的窄格式观察

`internal/terminal/psmux_screen.go:17,46,79` 已校验 Session/pane、格宽/大小/控制字符，给出光标、CopyMode、scroll offset、alternate screen、mouse 等；这些都没有标准“待回答 form”语义。没有可直接使用而免 Agent 修改的可靠结构化等待信号。因此按用户授权使用推断，不伪称检测到 Agent 原生事件。

- `internal/formwatch/detect.go:20`：只识别公开 fixture 同款 `[y/N]` 确认语法族，见 ADR 的精确前缀；内容可含 Unicode。光标必须在完整单行输入尾部或其下一空行，下方无正文。上一行满宽／当前行满宽因缺少可靠 wrap 标记拒绝猜拼。用现有 DisplayLine 格映射确认可见边界。
- `internal/ui/form_inference.go:14`、`internal/ui/workspace_navigation.go:90`：只在既有 poll 采样当前连接屏幕，约一秒一次。新建 `streamSource` 在 `connectWorkspace` 捕获不可变原目标，防列表标签改变把旧流误归给新 pane。Preview、warm cache、复制历史不是检测输入，迟到帧仍由原 generation 守卫丢弃。
- `internal/formwatch/tracker.go:37`：同候选两次、间隔 ≥750ms 后给出一个内存 ID；摘要与 Session/Run/BackendID 去重。两次有效消失、已知终止、工作台确认删除或换 Run/pane 才移除。断连/复制/漏列只未知；不猜答案。新 occurrence 独立 ID；查看仍 pending，snooze 仅本次 UI 内存。
- `internal/ui/form_inference.go:29`：显式事项先占 256 总上限，同 Run/pane 压住推断（含 snooze）。已观察表单被可信事项覆盖后，可信关闭也不允许未变化画面复活；直到消失或另一候选。不同 Run 的显式和推断可共存。
- `internal/pet/model.go:33`：推断及混合计数显示 WAIT?，待办固定标题 `Possible terminal form (inferred; verify)`；固定详情明确 last observed。原可信事项仍 WAIT / ! 或 ?，未知仍 LINK。
- 推断仅是 UI 快照，不经 ReportAttention，不写 SQLite，不出现在 CLI attention-list/status。无新 Agent 权限、审批接口或自动输入能力；可信事件合同及原输入 FIFO 不变。点击仍经过输入排空、ID/版本和 scoped Run/pane 核验及原连接验证，只导航。待办 snooze 对推断不调用持久 API。

首版的实际限制：**只能从当前已连接 pane 发现新表单**。切走保留最后观察到的推断，回去重新看；后台首次出现但未打开的 form 没有可靠实时屏幕输入，本轮没有为其加连接/捕获轮询。跨进程删除只表现为发现缺失时仍属于未知，不会凭漏列静默清除；本次 UI 中已确认删除可立即清除。达到32条后不再接纳新候选，直到有效清除释放位置。隐藏光标的全屏选择器、任意多选、非声明问句样式不覆盖。缺少引用/示例特征且与真表单视觉完全一样的裸示例仍可能误报，故始终明确推断，不授予安全决策能力。

## RED → GREEN 与可复现检查

[证据目录](evidence/2026-12-02-form-inference/)仅有公开合成样本、编译/测试及元数据指纹，无现场表单、凭据或普通终端内容。

| 检查 | 结果/证据 |
| --- | --- |
| 未上报 form 旧行为 | `TestUnreportedNativeFormPublishesInferredReminder`：同款帧经 Model.Update、两次 poll 后事项 0，保存 [RED](evidence/2026-12-02-form-inference/red.log.txt)；实现后 1 个 Inferred pending |
| 实际固定解码器 | `TestUnreportedFormPSMuxDecoderToWorkbenchObserver`：net.Pipe 的真实 OpenPSMux/rows_v2 解码 → generation 已验证的 UI 帧 → observer；无 CLI/凭据/上报，无自动输入 |
| 完整本地实时链 | `internal/pet/form_inference_e2e_test.go`：受控 Service 将同一 Session/Run 的 net.Pipe 交给实际工作台 Init/Update 和 poll 调度，真实 Companion.Publish/project 产生 WAIT?；替身发送空实时页，两个观察后 FREE，send-keys 计数 0。约 4 秒含出现及清除；不是原生 HWND/Windows/实际 Agent，见 [原始记录](evidence/2026-12-02-form-inference/live-pipeline.log.txt) |
| 正向/误报/资源 | fixture、Continue/Proceed、Unicode；普通问号/输出、伪 JSON、引用/缩进/围栏/Example、旧实时历史、copy/offset、隐藏格/光标、满宽疑似续行、超预算；32 条上限与不留正文 |
| 生命周期/焦点 | 100 次同 form 去重；单次缺帧不清、有效双观察消失清、再次出现新 ID；更换 Run/终止；A→B→A、旧代次、只读 cache 不可检测；1000 帧无 poll 不识别 |
| 显式优先修复 | 初版暴露“可信 pending 消失后旧推断复活”，保存 [第二条 RED](evidence/2026-12-02-form-inference/red-explicit-close.log.txt)，加 occurrence 级 suppress 后通过 |
| 流身份修复 | 列表改 BackendID、保留旧流时，初版误把画面归新 pane，保存 [第三条 RED](evidence/2026-12-02-form-inference/red-stream-identity.log.txt)；改用连接时原目标后通过。只约束本次检测，不借此宣称解决所有运行期重定向 |
| 确认删除 | [删除生命周期 RED](evidence/2026-12-02-form-inference/red-deletion-lifecycle.log.txt) 证明仅漏列规则会留下推断；在既有成功删除回执中移除内存条目。取消/失败不执行该路径，已有删除测试及新回归通过 |
| 桌宠与投递 | 一千次 Publish 合并唤醒、推断/显式混合优先、点击仅导航、viewed 仍 pending、清除 FREE；WAIT? 在 96/144/192 DPI 的既有 caption tokens 内适配 |

命令（使用仓库 Go 1.27.4 与固定模块；不需要 Windows）：

```sh
go test ./internal/formwatch ./internal/ui ./internal/pet \
  -run 'Test(Unreported|Inferred|ExplicitLifecycle|FormInference|FormDetector|Recognizable|RunIsolation)' -count=1 -v
go test ./internal/formwatch -run TestFormScanBudget -count=1 -v
go test ./internal/formwatch -run '^$' -bench BenchmarkBoundedFormScan -benchmem -count=3
```

Windows 后续可在隔离测试会话执行下列公开 PowerShell 示例（本轮**未执行**）：

```powershell
[Console]::WriteLine('Allow the simulated operation? [y/N]')
[Console]::ReadLine() | Out-Null
Write-Output 'FORM_CLOSED'
```

它只创建同款原生输入等待，不调用 ASD 报告。查看 WAIT?／待办来源，回原窗自行输入后核对清除；不要在用户日常会话代执行或记录答案。

## 性能与最终检查

每 poll 最多 16KiB、4096 style run、200 行；拒绝超预算时不清已有提示。新增 0 个连接/捕获往返/每事件协程/定时器，没有全文 per-frame 扫描或新原始输出队列。32 个跟踪条目内联约 19.3KiB（编译结构 19712 字节，不含共享 Session 字符串；只有摘要、固定说明和时戳）。临时扫描/格映射分配随调用释放，不留屏幕副本。

最终隔离性能数据与检查状态见下方补记；此前并行回归期间的测量保留为 `concurrent-*`，不与隔离 benchmark 混合。500×200 稠密样本会触及预算拒绝，耗时只代表有界拒绝成本，不能称成功识别整屏。

### 最终补记

最终源码指纹和物理行数见 [implementation-source.json](evidence/2026-12-02-form-inference/implementation-source.json)。生产文件全部 ≤500 行（本次修改 workspace.go 为 497、model.go 为 486）；保留所有旧本地提交。实现的 Git 提交为本报告所在本地提交，父提交是上述 main 基线。

| 最终检查 | 实际结果 |
| --- | --- |
| go test ./... | 通过；[日志](evidence/2026-12-02-form-inference/accepted-all.log.txt)，含未变化包的缓存命中 |
| go test -race ./... | 通过；[日志](evidence/2026-12-02-form-inference/accepted-race.log.txt)，含未变化包的缓存命中 |
| 定向可重跑回归 | 通过；[详细日志](evidence/2026-12-02-form-inference/accepted-focused.log.txt) |
| go vet ./... / go mod verify | 通过；[vet](evidence/2026-12-02-form-inference/accepted-vet.log.txt)／[modules](evidence/2026-12-02-form-inference/accepted-modules.log.txt) |
| Windows amd64、CGO_ENABLED=0 build ./cmd/asd | 退出 0；[构建日志](evidence/2026-12-02-form-inference/accepted-windows-cross-build.log.txt)为空表示无错误；只交叉构建，无原生执行 |
| source limits / catalog --generated / diff --check | 通过；339 个既有 TC ID 不变，TC-ATTN-006 更新设计范围，catalog 仍 designed/not_run；不计作产品测试 |

隔离性能样本（Darwin amd64，Intel i7-9750H，Go 1.27.4，无本轮其他测试/构建并跑）：160×50／1921 run／1000 次，p50 **59.254µs**、p95 **113.995µs**、p99 **235.660µs**、max **502.557µs**，320 次分配/scan，低于本地 p99 10ms/512 分配的宽松回归门槛。见[原始分位数](evidence/2026-12-02-form-inference/isolated-budget.log.txt)。这不是 Windows 实体输入反馈或工作集测量。

| 窗口/负载 | 三次 ns/op 范围 | B/op / allocs/op |
| --- | --- | --- |
| 120×32，高样式密度，识别成功 | 30,828–31,476 | 23,752 / 179 |
| 160×50，高样式密度，识别成功 | 58,999–59,923 | 52,792 / 320 |
| 500×200，稠密超预算，返回未知 | 84,868–88,594 | 33,528 / 231 |

[三轮 benchmark](evidence/2026-12-02-form-inference/isolated-bench.log.txt)；第二次生产态最多每秒调用一次，实际瞬态分配约 52KiB/s（160×50 此样本），不能当作常驻内存增长。零输入/一千帧不扫描与合并 pet wake 的回归另行通过，没有新增无界队列。

保留开发失败：最初单元 oracle 将“关闭代码围栏”误写成有效消失（实际为未知，依然不提醒）；协议探针曾引入 pet→ui 的包循环、随后剩余测试引用未清；均已修正测试组织。初次全量受 sandbox 禁止 loopback listener 影响，未跳过这些用例，改在授权的本机端口环境完成最终全量。原始失败与 pre-sticky／concurrent 日志按文件名区分，不能计作最终绿色或隔离性能样本。

## 待验与最小现场证据

Windows 未连接。未证明真实 Agent 的 form、ConPTY 到帧保真、原生 Anya/Cat 的 WAIT? 字形、最小化/隐藏/关闭、实体点击、其他 DPI/字体、背景 pane、新增内存工作集及长稳。交叉编译不等于这些通过。用户的实际 Agent 若不属于已声明格式，仍可能没有推断；这不是适配器已启用的证据。

后续只需 Agent 名称/版本和**可公开重建的最小同款格式**（不要真实问题、选项正文、答案或 token），以及光标是否隐藏、live/copy 模式、脱敏 Session/Run/pane 关联、桌宠 FREE/LINK/WAIT? 与工作台 Alt+A 是否有推断。若声称显式上报成功，再核对去正文/凭据的调用退出码、ID/version/state 及同 scope 身份；不能为本轮诊断去打开用户数据库执行可能迁移/失效化的 CLI。
