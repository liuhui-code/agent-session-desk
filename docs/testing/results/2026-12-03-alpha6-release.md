# Alpha 6 发布记录

2026-12-03。用户授权将干净 fix/codex-form-observation 的 c695f8f 合入 main 并发布下一未占用 Alpha。远端 main 核对为 9baddbd6aadbda7aedf51f4f78e87a9199aaa566，属于修复源祖先；Alpha 6 标签未占用。保留 48a508e／afc210a 和全部前置提交，不覆盖旧版本，不修改用户日常安装或会话。

## 发布准备

版本识别先 RED（实际仍为 Alpha 5）后 GREEN；七项发布工具测试、源码 500 行限制、目录生成检查通过。新增 Windows 原生受控隐藏光标选择器的 live-grid 采集与清除测试，官方 psmux 及既有发布 bundle 分别执行；这不是 Windows 真实 Codex 或桌面宠物验收。测试交叉编译通过，不冒充原生执行。

沿 ADR-0072 现有 Verify、Windows portable 全门禁，从同一准确 main 提交构建产品及 launcher，保留资源原标准、兼容验证和失败证据。增加 command-entry 专项在相同提交复验 ADR-0092。待门禁完成后才创建新 tag／草稿预发行，核对六附件后公开并匿名下载复核。

功能与边界见 [命令启动](2026-12-03-command-launch.md)、[真实 Codex 表单](2026-12-03-codex-form-reminders.md)、ADR-0092／0093。真实 Codex 0.173.0 帧来自本机隔离 PTY 与无凭据本地模型替身；Windows CI 为受控程序与原生后端。用户 Windows Terminal、真实 npm 安装、实体 WAIT? 与切会话仍待验证。

metadata 保持 v12、UI v7，其余配置 v1；同格式 Alpha 5 受管理便携安装可按 U 审阅并就地升级，Alpha 4 可用显式 CLI 合同；Alpha 3 v11 不支持仅程序更新跨格式。需同一 scope/runtime、干净候选和正常关闭 UI；完整 ZIP 另目录不是自动迁移活会话。最终以实际合同对照为准。

本节为准备阶段记录，尚不宣称公开或门禁通过；后文追加准确提交、运行和附件核验。证据见 [目录](2026-12-03-alpha6-release-evidence/)。

## 首轮受控探针编码修正

3771677 的命令专项 47040331602：已有命令入口、bare codex、默认 shell、参数和缺失 PATH 全通过；新增 live-grid 测试等待识别超时。a61a06f 在 47040771339 保留完整测试自有帧，两个后端均实际得到 `> 1. Yes, proceed (y)`，而输入脚本源码为 `› 1.`。画面采集完整（32 行，未截断），断点在严格选中符匹配前。Windows PowerShell 的 Console 输出编码将该符号替换为 ASCII `>`；这不是已验证 Codex 的 UTF-8 输出，也不是采集丢行。

只给受控 PowerShell fixture 显式设置 UTF-8 Console.OutputEncoding，继续严格检查真实 Codex `›` 签名；没有将任意 `>` 文本放宽成阻塞表单。失败及诊断原日志留在证据目录；原 Verify 因后续 main 被取代而取消的结果不计为通过，旧 portable 结果亦不用于发布。最终准确提交重新执行完整门禁，未创建旧候选标签或 Release。
