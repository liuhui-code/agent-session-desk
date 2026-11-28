# Alpha 2 正式公开预发布

2026-11-28，用户明确授权 push 和发布可用版本。沿用 [ADR-0072](../../adr/0072-reproducible-windows-portable-delivery.md)，发布 v0.1.0-alpha.2 的 Windows amd64 便携预发布。此报告初始为准备记录；最终源提交、干净字节、CI、实际包验证与公开资产结果收尾追加。

本轮包含修正的 live 发现发布边界、F7 有界指令片段、Alt+1～9 编号直达和有界屏幕／回滚范围读取。没有增加任务队列消费者或后台提醒 Host。现有 Alpha 1 保留，Alpha 2 草稿旧附件仅在新包验证后替换；不移动已公开 tag。

沿用固定 psmux 开发候选／ConPTY／官方 Terminal；程序与 launcher 从同一干净提交构建，附实际模块许可证、原 NOTICE 和修改后端源码。保留 STAB-009／010 的未复现状态，真实 Agent、完整 Windows／IME／实体输入和长稳／总体资源／许可接受仍开放，不称为稳定版。
