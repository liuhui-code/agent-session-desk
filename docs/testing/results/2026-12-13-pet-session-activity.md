# 2026-12-13 桌宠聚合会话状态

范围见 [ADR-0105](../../adr/0105-pet-session-activity-aggregation.md)。用户确认 freeze 指 FREE／空闲，要求任一待人工即 WAIT、全部空闲才 FREE、其余 RUN。初轮修改源码与文档，尚未交付 Windows；用户随后要求更新 demo，原生回归与入口交付见下节。

## 实现与 RED→GREEN

修改前源码基线为 `a41122c1`。原桌宠只消费待办，未接收会话活动。先添加临时聚合字段和行为测试，尚未接线时实际失败：

- `TestPetAggregatesSessionActivityWithHumanAttentionFirst/one-working` 与 `all-working-or-unknown`：`got FREE, want RUN`。
- `TestIdleActivityExpiryDoesNotKeepPetFreeOrRenewObservation`：有效期限到达后仍为 idle。
- `TestRunningCaptionHasGlyphsAndUsesRunningPose`：`missing glyph U`。
- `TestCompanionSnapshotIncludesAllSessionActivityNotOnlyOpenTabs`：已收到一条 quiet 观察，但发布总数和空闲数仍 `{0 0 …}`。

之后接入全部当前 Session 行的 Total／Idle／最早有效期，不以 Tab／可见侧栏为范围，重用当前与后台原生观察和原有活动回执／动画tick发布。增加RUN及U字形；其余四帧、样式tokens、输入与提醒授权保持。无到期pending时，元数据失败／过期及原流失败／同步均使用RUN；原工作台仍显示独立错误。WAIT?来源／不确定性、数量、查看、snooze及原身份导航保持。

第一次相关包回归中，旧FREE?／SYNC／LINK断言按新用户决策失败，更新为RUN并保留原时间／目标守卫断言。新矩阵的quiet夹具把OutputAgeMillis留为0，实际代表刚输出，`idle=1 want=2`；修正夹具为已静默。精确15秒边界另发现需要禁止把刚到期观察当作受监督保留，补精确边界守卫；后台过期不延长至较新的元数据时间。两次失败均未记为通过。

最终定向六项顶层（含状态组合子项）通过，覆盖任一working／unknown、全部quiet、后台waiting、idle／done／paused／error、旧Run、不完整／精确过期、legacy输出→quiet发布、原时间不续期及RUN字形／四档DPI边界。原UI→宠物推断表单链路清除时允许FREE或RUN：清除待办不再等价全部空闲，仍断言零自动输入。

## 完整检查与限制

最终允许回环监听的 `go test -json ./...` 与 `go test -race -json ./...` 均 exit 0：各3032通过／243条件跳过（含子项），1293顶层通过／186顶层跳过，24包通过／5包无测试。vet、module verify、Windows amd64的asd／asd-pet交叉构建、500行门禁、catalog --generated与diff检查均exit 0。

初轮普通与race在默认沙箱均exit 1：各2975通过／242跳过／5失败（含父子项）。四个包的本机TCP／httptest监听被拒绝 `bind: operation not permitted`，release／updater panic导致该包后续测试未执行。未改测试或放宽断言；以require_escalated允许原有本机监听后完整复验通过。失败与成功四轮JSONL压缩日志、准确统计、失败原文及Go源码／模块摘要见[证据](2026-12-13-pet-session-activity-evidence/checks.json)。不同轮次不得相加为测试通过数。目录TC-ATTN-004只补设计，339项仍为designed/not_run，局部实际执行不提升目录整体状态。

CodexSaver尝试两份只读工作包：代码边界审查超时（120s），文档／测试草案由router返回needs_codex（命中protected关键字）。没有可用worker结果或应用的worker补丁，模型未确认。Codex接管实现、测试、最终审查与检查，不伪称DeepSeek已完成审查。

初轮不新增依赖或外部库API，不需要Context7；当时 Windows 仅完成交叉构建。下列后续原生执行另记，已有历史结果不归给本轮构建。真实Agent、长期资源和整体验收仍按原门槛。

## Windows demo 后续交付（2026-12-13）

用户明确要求更新 Windows demo。实际产品为 clean `2c88c26b3ad570fc41c868cea827cdb41a313079` 普通构建，`vcs.modified=false`，程序 SHA256 `389292aa2ae0527549e36357b4de36d3639f40d1fb0c9d58e39ae4e8a90d71f6`。本次没有修改产品代码；初轮完整 Go／race／vet／module 等结果继续按上文引用，初轮记录的15项源码／模块指纹与当前文件全部一致，没有把旧结果计为新执行。

Windows 10 19045、PowerShell 7.7.0 的原生 UI 套件 **546 顶层／1462 含子项通过，12 条件跳过**；pet 套件 **39 顶层／62 含子项通过，1 条件跳过**，两套均 exit 0、零失败。UI 包含本轮全部会话／后台聚合、过期边界模型，以及实际普通 PowerShell quiet／output 和隔离真实 Codex 状态链路；pet 包含 WAIT 优先、RUN 字形／DPI边界、过期、Win32 GDI／窗口归属、角色切换与眨眼。`ASD_NATIVE_PET_INTERACTIVE=1` 明确执行窗口类测试；原有实时阻塞表单全链路因未提供其专用 fixture／CLI 参数跳过，不能据此宣称新桌宠真实多会话桌面链路通过。完整跳过列表见 counts。四个传输产物（程序、UI测试、pet测试、公开夹具ZIP）在 Windows 逐一通过 SHA256 比对。

交付在 **2026-12-13 18:59:18 北京时间**完成：复用原更新锁，确认 UI 已关闭、manifest 未变且无 pending／intent 后，将原 `alpha.json` 非覆盖备份为 `alpha.before-pet-2c88c26b.json`，同目录原子切换到 `asd-pet-activity-2c88c26b.exe`。原 **Agent Session Desk v2 Status Test** 快捷方式文件哈希前后一致，固定 launcher 的实际 probe 解析到 clean `2c88c26b`。旧程序和旧入口备份保留，新 alpha SHA256 为 `9b38e9002f28d72373d74a1ef20b4ad2242d44821d3eb4c3fac8084158173282`。

namespace、状态格式及 runtime 合同保持；psmux SHA256 仍为 `1b9758d4488f244dd653c4a4e1cd3cbcd29793961e969c87d717c54094224a83`。交付前后 **2/2** 原后台 runtime 的 PID／FILETIME 集合相同（仅归档数量与相等布尔值），用户 data 文件读／写均0，未启动用户工作台。用户重新双击原快捷方式即可使用。精确任务 `AsdPetActivityNative20261213` 已移除，隔离测试与测试 runtime 镜像剩余0，强制停止0；本轮无剪贴板API。

首个直接 encoded-command 交付尝试被 Windows 以“命令行太长。”拒绝。先只读确认旧alpha／entrypoint完全未变，新程序、备份及回执均不存在，再改用已上传文件的短调用执行；没有盲目重放未知提交。该失败单列归档。

本次 CodexSaver 使用 `deepseek-v4-pro` 返回只读静态覆盖草案；其自动复验因 `go: command not found` exit127 而转回 Codex，没有 worker 补丁。Codex复核发现草案提示的审批优先／pending过期已有其他测试覆盖，并亲自审查上述 Windows 真实日志。交付未使用新库API，沿用现有构建／更新操作，不涉及依赖升级。

[后续证据](2026-12-13-pet-session-activity-evidence/windows-delivery/index.json)包含源码／产物指纹、原生日志、准确计数、环境、脚本、失败与交付／清理回执。Windows JSON 的CRLF与buildinfo尾空白原字节另存`.raw.gz`，文本为LF／去尾空白投影。本轮没有启动用户工作台，也没有新桌宠实际多会话状态变化的实体截图流程；不提升实体鼠标／IME、真实多Agent、长期资源、整体验收或公开发布状态。
