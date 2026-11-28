# Alt+1～9 直达已打开视图：实施与验证

2026-11-28，源码基线 d18af65。关联 [ADR-0075](../../adr/0075-numbered-open-tab-shortcuts.md)、FL-004／005／012／015／018、TC-FOC-003／009。本轮已实现并完成本机检查、Windows 定向模型与三夹具实际 Windows Terminal 按键验证；真实 Agent、完整键盘矩阵及发布范围独立记账。

## 实现与 TDD

原 Alt+J/K 的方向切换复用通用循环索引，不能直接把缺失的第九个位置交给它。先经 Model.Update 的 Alt+2 真实行为 RED（仍停在第一视图），增加有界数字动作处理后通过；第二个行为测试明确抓到 Alt+9 在两个视图中错误循环，加入范围检查后通过。配置文件测试先报 unknown action workspace.tab_2，再登记九个静态动作后通过。RED 和 GREEN 分开保存在本轮证据目录。

最终九项 UI 顶层覆盖原 Run 直达、不泄漏按键、缺失编号、全部九个位置与锁定标志、已接受输入排空／切换中不改投、原焦点／侧栏／临时揭示、视图排序与关闭、配置重绑／禁用、片段模态、其他修饰及空视图；其中焦点和配置路径各有两个子场景。配置包另有一项原生文件载入／重绑／禁用／冲突测试。观察器／内存流行为不替代真实 Terminal 或 Agent。

没有新增依赖、持久字段、轮询、worker 或进程；不改后端输入与身份守卫。仅复用已有 activateWorkspace；仍只有一个活动客户端和四份／512 KiB 额外缓存。此结构约束不是新的 RSS／长期资源接受。

## 本机检查

`go test ./...`、`go test -race ./...`、`go vet ./...`、`go mod verify` 已成功；未变包可能使用缓存。生产 Go 文件不超过 500 行；新增测试文件独立组织。catalog 只扩展原 TC-FOC-003／009 的设计内容，339 项 designed／not_run 基线不变，生成校验不是产品执行。

## Windows 与交付边界

Windows amd64 构建和定向测试程序已生成，程序 SHA256 `673a963c26655026232b0a98c297be4a1049f47b8e6fb9f34ace54cf60a475c4`。它基于 d18af65 工作区修改，build info 明确 modified=true，为诊断字节；实际原生结果及源文件指纹单独保存，不以交叉编译充当 Windows 执行。使用独立目录，不覆盖日常安装或公开发行。


## 已取得的 Windows 执行证据

原生 UI 9 顶层／13 含子场景、配置文件 1 顶层通过，零失败／跳过，见 [windows-model-tests.json](2026-11-28-numbered-tabs-evidence/windows-model-tests.json)。模型覆盖全部九个位置，不是九个真实终端的实体键盘证据。程序及模型测试 SHA256、变更文件及私有驱动指纹见 [fingerprints.json](2026-11-28-numbered-tabs-evidence/fingerprints.json)。

第一次真实场景在首个 Start 返回 psmux command timeout，尚未取得 Run 回执、打开 UI 或发送数字键；原生 doctor 随后成功、冷 list 为空、私有进程为零。保留 [原失败](2026-11-28-numbered-tabs-evidence/desktop-first-failure.json)与[只读核对](2026-11-28-numbered-tabs-evidence/first-scope-probe.json)，不自动重放不确定 Start。

第二轮使用新的 runtime／namespace／state 和相同产品字节，仅清除测试控制器进程的 PSModulePath。三个原夹具与 Run 已创建，UI 取得唯一 owner endpoint；随后 SetForegroundWindow 未取得原前台，驱动在任何键鼠输入前退出。没有把这轮记作数字快捷键行为失败，也不能据此归因第一轮超时。随后尝试向精确原宿主发送正常 WM_CLOSE，20 秒等待仍超时，未强杀也未 Stop Run。后续只读审计发现原 UI／宿主已退出；没有保留其最终 exit code，不推断退出原因或补记正常退出。[早期回收超时](2026-11-28-numbered-tabs-evidence/early-cleanup-timeout.json)独立保留。

真实 Agent、完整键盘／IME、资源预算与发布接受仍开放。新增动作仅为静态定义；本轮没有执行新的长稳／完整 RSS 资源实验，不拿上轮片段库的内存值作为新行为的接受结果。

原始第二轮回执见 [desktop-second-blocked.json](2026-11-28-numbered-tabs-evidence/desktop-second-blocked.json)。它仍是该次前台阻塞的历史记录，不能改写成后续成功。

## 解锁后的实际按键与最终回收

用户解锁后续跑。一次误用非交互 SSH 桌面的恢复观察和一次交互恢复均在原宿主查找阶段停止，未执行新建或输入；两份失败分别保留为 [noninteractive-resume-blocked.json](2026-11-28-numbered-tabs-evidence/noninteractive-resume-blocked.json) 和 [interactive-resume-no-host.json](2026-11-28-numbered-tabs-evidence/interactive-resume-no-host.json)。随后的精确私有镜像审计证明旧 UI／宿主不存在，原三个夹具仍运行且输入为零；最终驱动仅重开 UI，不重复 Start 原 Run。

最终 [desktop-passed.json](2026-11-28-numbered-tabs-evidence/desktop-passed.json) 保留 25 个累计事件（前 5 个来自创建阶段）、9 个累计 CLI 回执。三个原 fixture PID 6356／10344／23416 的 FILETIME／路径在恢复前逐个校验；新 UI PID 16544 由唯一消息端点确定，每次键鼠输入前检查原 endpoint、前台归属和无用户按键按住。使用原生 Win32 SendInput，通过真实 Windows Terminal／psmux 路径；不是实体键盘，也不是实际 Agent。

实际覆盖 Alt+3→2→1，A／C／B 各自留下草稿，回到原 A 后保持草稿；再次 Alt+1 和缺失 Alt+9 均不换目标。三份草稿仅在显式 Enter 后各收到一次，随后 B／C 草稿仍在原目标。管理模式 Alt+2 保留管理焦点；片段模态内 Alt+1 不切换，Esc 后恢复原 B。独立 [fixture-journals.json](2026-11-28-numbered-tabs-evidence/fixture-journals.json) 的每个 started 后仅有一条准确 DRAFT_A／B／C 输入，无快捷键、模态输入或自动提交泄漏。

创建后、交互后、UI 关闭后三次 list 的三个 Session／Run／backend ID、名称、命令及 available 状态完全相同。最终 UI 通过管理 q 退出，保留的 Process.Handle 取得 exit 0，宿主随后结束；三个原 Session 逐个正常 Stop 成功且原夹具句柄观察结束。最终 [final-audit.json](2026-11-28-numbered-tabs-evidence/final-audit.json) 记录私有产品镜像为零、五个动作校验通过的已结束任务移除且无残留；零强杀、零剪贴板 API。早期 UI 的未知退出码仍保持未知。

仅有一次 ready 时 UI 内存快照：Private 62,234,624 bytes（59.35 MiB）、Working Set 28,078,080 bytes（26.78 MiB）。不是全进程树、增长趋势或预算接受；本轮未新增长稳实验。

原始回执经 Windows home 脱敏，保留原文件 SHA256；程序、测试、变更源及驱动指纹见 fingerprints.json，收尾确认已测试 Go 源字节未变。339 项 catalog 仍为设计基线；本轮结果另存，不将部分执行提升为整体验收。本轮只在本地 Git 保存功能、文档及证据，不覆盖日常 Windows 安装，不推送远端或更新公开 Alpha。
