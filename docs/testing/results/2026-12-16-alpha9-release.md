# Alpha 9 发布记录

2026-12-16，发布准备；尚未公开。用户确认 Windows 实机不可用，明确授权提交、普通推送 main、执行既有 CI、发布下一可用版本并验证标签／附件。原生 Windows Terminal + 改绑不在已完成交付内。

## 已完成范围与发布输入

本地 main 原有提交无需重复合并：0d156705 的确认 Enter 重复事件隔离；680b5b1f 的 PowerShell 补全失败时完整恢复原模块／读行器；aa0ee27d 的阿尼亚 RUN 伏案写作业动画；89f0a4ec 撤除误加侧栏 + 并补回归／固定宿主审计。P 预置入口保持。历史 d 删除、HTTP question 监听与缓存能力沿用 Alpha 8，不重复声称为本版新增。

远端 main 核对为 0f25c15670c2436936bb8e4107c450824e7f3394，是本地 89f0a4ec 的祖先；远端领先 0、本地领先 6。核对时最新公开版本 Alpha 8，Alpha 9 tag／Release 均未占用。选择 v0.1.0-alpha.9，先版本测试失败再更新常量，版本 RED／GREEN 及七项发布工具测试见证据目录。

沿用公开离线输入 commit 9eacb1a95d208ec0f7d984c4c74dc542686947b5，ZIP SHA256 2f64f3e5d921fc68fa995ddcdc9091338ba3ea2015adc782df9e6462c109afee；runtime、许可证与源码来源不变，无私人配置或会话数据。正式 Verify、windows-portable 和命令入口专项沿原流程运行，contents:read、固定源码／runtime 检查与资源门槛不放宽。

## 证据边界

本地撤除／输入／P 模型回归、完整 Go／race／vet／模块及 Windows 交叉编译见[入口报告](2026-12-16-native-host-plus.md)。这些不替代本版同源 CI，更不替代用户 Windows 实机。

Windows 用户机现不可用。本版的原生 + 改绑仍未交付，现有原生按钮继续打开普通 Terminal；仅撤除了误加的侧栏 +。新建仍走 n／N，P 保持原预置行为。真实 CLI HTTP 联调、用户 Windows Terminal／IME／实体键鼠、完整资源与长稳接受仍待验。

本报告将随实际 CI、受测候选、唯一注释标签、草稿／公开回下载结果更新；当前不预填成功、版本产物或附件摘要。

## 分工

尝试将随包说明／发布说明和只读附件合同复核分别委派给 CodexSaver；等待数分钟未返回结果后终止本轮等待，由 Codex接管。没有返回可审核的 worker 补丁、模型元数据或测试结果，没有应用 worker 改动。实际文档、版本检查、同源门禁调度和发布核验由 Codex 完成；不把未返回的任务算成已交付实现。
