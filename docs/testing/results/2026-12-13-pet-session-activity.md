# 2026-12-13 桌宠聚合会话状态

范围见 [ADR-0105](../../adr/0105-pet-session-activity-aggregation.md)。用户确认 freeze 指 FREE／空闲，要求任一待人工即 WAIT、全部空闲才 FREE、其余 RUN。本轮修改源码与文档，未更新 Windows 日常入口或执行本轮原生桌宠／桌面。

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

本轮不新增依赖或外部库API，不需要Context7。Windows仅完成交叉构建；已有原生和桌面历史结果不代表本轮构建，真实Agent、长期资源和整体验收仍按原门槛。
