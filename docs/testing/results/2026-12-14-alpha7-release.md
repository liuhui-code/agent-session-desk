# Alpha 7 发布记录

2026-12-14。用户明确授权将当前代码合并 main、push 并发布 GitHub 新版。干净开发源 `dbde61a4778088f520f0b5ab4357ee7bda0eb915` 相对原 main `4f112795d273c1be424b43b05d45cdceb4289e9d` 有 184 提交，fast-forward 后普通推送成功；前两次 HTTP 分块传输中断，远端核对未变化，改有界缓冲后成功，未 force／丢提交。

本轮准备 `v0.1.0-alpha.7`。版本识别 RED 显示旧 Alpha 6，变更常量后 GREEN；全套实际结果与最终产品提交、工作流、资产、公开状态在完成后追加，准备阶段不宣称已公开。

默认 v2 固定 psmux `1b9758d4488f244dd653c4a4e1cd3cbcd29793961e969c87d717c54094224a83`，对应源码 ZIP `ceaa015120589ada70b08177c13fad15e574589ba0588fa93c2b9b8feb8d631d`，原生构建与源码匹配证据见 [程序观察报告](2026-12-13-program-observation.md)。本轮逐文件重核既有受控构建负载，118 项匹配，不从日常 data／设置采集。Go notices 与实际程序 28 个嵌入模块集合一致；完整发行许可审计仍开放。

Windows 日常机 SSH 本轮超时，未执行远端发布操作；改在 hosted Windows 上保持原原生合同、七场景资源、独立 Verify，另测实际 v2 bundle。历史 Alpha 3 保留作隔离兼容 fixture；草稿临时 distribution 输入按 asset ID 和摘要绑定，公开前移除，最终仅六附件。产品／launcher 在同一干净 revision 构建，由实际 Windows 程序生成 update 合同，不能手填合同或在测量后换 exe。

功能范围见 ADR-0098／0103／0110／0111 与各自实际报告。十份仅后台末帧、当前画面另算、512 KiB 总预算不变，单活动连接仍重建。右键 Add to chat 沿原 Run Paste，不额外 Enter；原生真实 Codex 的既有 11 顶层／19 含子项结果属于先前 `68d2fbf4`，不能冒用为本次新字节的实体宿主验证。Alpha 7 的 runtime 与 Alpha 6 不同，旧 U／仅程序跨 runtime 升级拒绝；使用完整 ZIP 新目录，不自动迁移活 Run／Agent 历史。metadata v12、UI v7；未签名实验预发行，完整桌面／IME／真实 Agent／新字节长稳和整体资源接受仍开放。

CodexSaver 发布审查被路由为 needs_codex（protected domain，0 模型请求），本轮发布集成由 Codex 完成，无工作者补丁应用。

## v2 原生测试消费者适配

准备提交 `5094ac7f` 的 Linux Verify 与 Windows 命令专项已通过；独立 Windows 基础合同已进入资源阶段，尚未作为最终发布结果。审查本轮新启用的 bundle flow 发现它原为 legacy 消费者：直接读取 Rows、没有绑定／应用 v2 视图，也没有释放持有帧。仅将测试消费端适配为 v2 Bind／Apply、独立有界 Snapshot／Release 和单最新观察泵；普通 legacy 路径沿原接口。Unicode 精确输入、40 行历史、alternate resize、原 PID／Session／Run 和重开断言保持，等待尺寸消费者也释放帧；不改产品输入、runtime 或协议门槛。最终提交需重新执行门禁，旧候选状态另存。
