# Alpha 6 发布记录

2026-12-03。用户授权将干净 fix/codex-form-observation 的 c695f8f 合入 main 并发布下一未占用 Alpha。远端 main 核对为 9baddbd6aadbda7aedf51f4f78e87a9199aaa566，属于修复源祖先；Alpha 6 标签未占用。保留 48a508e／afc210a 和全部前置提交，不覆盖旧版本，不修改用户日常安装或会话。

## 发布准备

版本识别先 RED（实际仍为 Alpha 5）后 GREEN；七项发布工具测试、源码 500 行限制、目录生成检查通过。新增 Windows 原生受控隐藏光标选择器的 live-grid 采集与清除测试，官方 psmux 及既有发布 bundle 分别执行；这不是 Windows 真实 Codex 或桌面宠物验收。测试交叉编译通过，不冒充原生执行。

沿 ADR-0072 现有 Verify、Windows portable 全门禁，从同一准确 main 提交构建产品及 launcher，保留资源原标准、兼容验证和失败证据。增加 command-entry 专项在相同提交复验 ADR-0092。待门禁完成后才创建新 tag／草稿预发行，核对六附件后公开并匿名下载复核。

功能与边界见 [命令启动](2026-12-03-command-launch.md)、[真实 Codex 表单](2026-12-03-codex-form-reminders.md)、ADR-0092／0093。真实 Codex 0.173.0 帧来自本机隔离 PTY 与无凭据本地模型替身；Windows CI 为受控程序与原生后端。用户 Windows Terminal、真实 npm 安装、实体 WAIT? 与切会话仍待验证。

metadata 保持 v12、UI v7，其余配置 v1；同格式 Alpha 5 受管理便携安装可按 U 审阅并就地升级，Alpha 4 可用显式 CLI 合同；Alpha 3 v11 不支持仅程序更新跨格式。需同一 scope/runtime、干净候选和正常关闭 UI；完整 ZIP 另目录不是自动迁移活会话。最终以实际合同对照为准。

本节为准备阶段记录，尚不宣称公开或门禁通过；后文追加准确提交、运行和附件核验。证据见 [目录](2026-12-03-alpha6-release-evidence/)。
