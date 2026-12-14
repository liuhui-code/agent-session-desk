# Alpha 7 发布记录

2026-12-14。用户明确授权将当前代码合并 main、push 并发布 GitHub 新版。干净开发源 `dbde61a4778088f520f0b5ab4357ee7bda0eb915` 相对原 main `4f112795d273c1be424b43b05d45cdceb4289e9d` 有 184 提交，fast-forward 后普通推送成功；前两次 HTTP 分块传输中断，远端核对未变化，改有界缓冲后成功，未 force／丢提交。

本轮准备 `v0.1.0-alpha.7`。版本识别 RED 显示旧 Alpha 6，变更常量后 GREEN；全套实际结果与最终产品提交、工作流、资产、公开状态在完成后追加，准备阶段不宣称已公开。

默认 v2 固定 psmux `1b9758d4488f244dd653c4a4e1cd3cbcd29793961e969c87d717c54094224a83`，对应源码 ZIP `ceaa015120589ada70b08177c13fad15e574589ba0588fa93c2b9b8feb8d631d`，原生构建与源码匹配证据见 [程序观察报告](2026-12-13-program-observation.md)。本轮逐文件重核既有受控构建负载，118 项匹配，不从日常 data／设置采集。Go notices 与实际程序 28 个嵌入模块集合一致；完整发行许可审计仍开放。

Windows 日常机 SSH 本轮超时，未执行远端发布操作；改在 hosted Windows 上保持原原生合同、七场景资源、独立 Verify，另测实际 v2 bundle。历史 Alpha 3 保留作隔离兼容 fixture；草稿临时 distribution 输入按 asset ID 和摘要绑定，公开前移除，最终仅六附件。产品／launcher 在同一干净 revision 构建，由实际 Windows 程序生成 update 合同，不能手填合同或在测量后换 exe。

功能范围见 ADR-0098／0103／0110／0111 与各自实际报告。十份仅后台末帧、当前画面另算、512 KiB 总预算不变，单活动连接仍重建。右键 Add to chat 沿原 Run Paste，不额外 Enter；原生真实 Codex 的既有 11 顶层／19 含子项结果属于先前 `68d2fbf4`，不能冒用为本次新字节的实体宿主验证。Alpha 7 的 runtime 与 Alpha 6 不同，旧 U／仅程序跨 runtime 升级拒绝；使用完整 ZIP 新目录，不自动迁移活 Run／Agent 历史。metadata v12、UI v7；未签名实验预发行，完整桌面／IME／真实 Agent／新字节长稳和整体资源接受仍开放。

CodexSaver 发布审查被路由为 needs_codex（protected domain，0 模型请求），本轮发布集成由 Codex 完成，无工作者补丁应用。

## v2 原生测试消费者适配

准备提交 `5094ac7f` 的 Linux Verify 与 Windows 命令专项已通过；独立 Windows 基础合同已进入资源阶段，尚未作为最终发布结果。审查本轮新启用的 bundle flow 发现它原为 legacy 消费者：直接读取 Rows、没有绑定／应用 v2 视图，也没有释放持有帧。仅将测试消费端适配为 v2 Bind／Apply、独立有界 Snapshot／Release 和单最新观察泵；普通 legacy 路径沿原接口。Unicode 精确输入、40 行历史、alternate resize、原 PID／Session／Run 和重开断言保持，等待尺寸消费者也释放帧；不改产品输入、runtime 或协议门槛。最终提交需重新执行门禁，旧候选状态另存。

## 原生资源失败与退出顺序 RED→GREEN

准备源 278fc699cab4cb04ce2cea06d6c4b578101b9ca0 的 Verify 49186838801：Linux success，Windows 基础 native checks success，但资源失败，不能作为发布通过。Windows Server 2025 10.0.26100、镜像 win25-vs2026 20261207.335.1、PowerShell 7.6.10；仅完成 5 阶段／65 快照，managed-0 两次 q 为 0，managed-1 / recovery-idle 后 q 为 1。所选 fixture 有限输出实际完成 2499 行／639744 字节，after-load ACK 收到，F6 管理 footer 明确后才发送 q；不是焦点未确认时盲送。失败发生在 Stop-Manager 原非零退出门槛，不降低标准。资源原始 artifact 16707011688（467427 字节）SHA256 f6205252338ded28e443ee74d9e93787693be83cad056259ac7ca5821d299c36，本地回下载一致；失败摘要与事件另存。

Go 新回归在管理 q 返回 QuitMsg 后模拟框架最后恢复写入，原代码确定得到 host clipboard output unavailable or write failed（RED）。Update 内 Model.Close 同时关闭了物理输出；现抽出 prepareQuit 仅停止模型、视图、输入，外部 Close 在 Program.Run 返回后再关闭 host output、收尾可靠复制 ticket。四个内部退出点统一，保留实际错误；GREEN 及相关排空／复制收尾 race 回归通过。原生完整复验结果完成后追加，不能仅据 Go 测试宣称现场已修复，也不将较早 3db697da 未知 exit 1 改为通过。

资源助手新增失败后所属 driver pane 的最后 200 行取证及小型 routing fixture，原 gate、退出等待、所属进程检查不改。若取证自身失败仍保留原非零错误；不访问用户剪贴板或日常目录。


后续只读代码追踪实际委派给 deepseek-v4-pro（1 次请求），工作者指出终端 reader 错误自身不直接产生 CLI 非零状态，并因缺少 Close／物理输出定义请求回 Codex；该报告未确认根因、无补丁或命令执行。Codex 独立读取 Close 与 host output、添加上述 RED、实现修复并复验；不将工作者推测作为产品证据。

同源 portable 49186876657 的原七场景资源测量完成，但只读 GITHUB_TOKEN 下载未公开草稿输入返回 HTTP 403，未进入 v2 专项或正式打包；它不能替代独立 Verify 的资源失败。自动审批拒绝给 portable job 增加 contents:write，理由为扩大 CI 仓库写权限超出发布授权。该修改没有提交／应用；保留 contents:read，以仅授权该单文件的 GitHub 短时只读下载链接交付，仍核对 asset ID、SHA256、固定源码与实际 runtime 合同。临时链接经 event 文件读取并遮蔽，不进入源码／证据，不向 runner 发送账号或仓库写凭据。输入获取前置，过期／错摘要早停；没有提前公开输入或减少门禁。

只读链接方案随后也被自动审批拒绝，理由是短时 bearer URL 可能保留于 workflow 元数据；该方案未实际发送或运行。两项方案均停止，不再要求用户批准。最终采用无凭据的公开静态输入分支 release-input/v2-20261214，准确输入提交 8a41214317e02b1c7cc1f60bdf47c2a8f9c757c6，三个根文件：README、5855 字节逐文件清单、6189022 字节输入 ZIP。ZIP 的 48 文件全部限定为 terminal-runtime、licenses、psmux-source.zip，逐项 SHA256 复核；没有 asd 程序、账号或会话数据。普通非 force 推送成功，未将二进制并入 main。CI 保持只读，按准确 Git 提交取得公开输入，原摘要和合同校验保持。前述授权问题已由更小权限替代解决，无需提高 CI 权限或传访问令牌。
