# 底部导航移除组展开／折叠提示

2026-11-28，维护前基线 31e9667。用户明确要求去掉 Expand／Collapse，按 [ADR-0077](../../adr/0077-remove-group-fold-footer-hints.md)仅删默认管理底栏和 curated 提示；分组操作保持。

两个现有上下文测试先得到真实 RED：分组底栏仍显示 Enter Collapse，curated 仍显示 Tab Collapse。移除生成项后定向检查 Footer 及既有分组折叠不串输入，已通过，见 [RED](2026-11-28-footer-fold-hints-evidence/red.txt)／[GREEN](2026-11-28-footer-fold-hints-evidence/green.txt)。生产代码物理行数与 git diff --check 通过。没有新增样式数值／依赖／持久数据／后台进程。

本轮按用户的 UI 快速迭代要求，只运行相关渲染／行为检查及源码／文档检查；不以此宣称完整稳定性或 Windows 桌面通过。最终公开字节的 Windows 验证归入[发布报告](2026-11-28-alpha2-public-release.md)。
