# Alpha 4 发布准备与门禁记录

2026-12-02。用户授权普通快进推送 main 并发布下一份 Alpha prerelease；不移动旧标签／覆盖旧 Release，不改 Windows 日常安装或启动会话。初始干净 HEAD 为 `73f3255e73827b74b5cd6edbb16c12e7a0948d56`，远端 main 为 `dc34a909476e76d284baf2be177b34cb851055ac`，恰好十个提交，已核实祖先关系。公开最新预发布为 Alpha 3，检查时 Alpha 4 标签／Release 均不存在。

## 推送与检查

首次 push 连接中断；只读确认远端仍为旧值后，HTTP/1.1 普通 push 成功，独立 GitHub API 确认 main 到达 73f3255。原始回执在[证据目录](2026-12-02-alpha4-public-release-evidence/)。没有 force、标签覆盖或发布操作。

[Verify 46837207756](https://github.com/liuhui-code/agent-session-desk/actions/runs/46837207756) 已完成：Linux job 成功，Windows 原生合同阶段成功，后续资源阶段报 `Normal Tab workspace did not become ready in its driver ConPTY.`，整体 **failure**。[job 状态](2026-12-02-alpha4-public-release-evidence/verify-jobs.json)与[失败日志](2026-12-02-alpha4-public-release-evidence/verify-failed.log)保留。现象与开放的 STAB-011 相同，不能推断所有根因一致；旧资源观察器仍要求旧标题／中文常驻页脚，启动命令与当前窗口所有权交接也不同。本轮不放松 owner 保护、不修改该门禁来制造通过、不拿新候选 CLI workflow 替代资源接受。未通过时阻止本轮公开发布。

## 干净候选准备

原程序版本常量仍为 Alpha 3。新版本识别测试先 RED 后改为 `0.1.0-alpha.4`；版本包复验通过。首次全包测试在沙箱回环监听被拒绝，沙箱外原测试通过，没有修改测试语义。离线负载校验新增篡改拒绝回归，先 RED 后 GREEN，发布工具共六项通过；500 行和 catalog 检查通过，catalog 只验证结构。

按 ADR-0072 增加只产出 artifact 的手动 Windows portable workflow：核对完整预期提交与干净树，保留现有 windows.ps1 原生门禁，构建同提交程序／固定 launcher，以实际 Windows 程序生成合同，固定摘要下载历史运行库／许可／源码及官方 Terminal，再调用原打包器。不得复用旧产品字节、手填原生合同或自动创建标签／Release。最终候选的实际运行与资产状态在后文追加，准备记录不等于构建通过。

新 CLI 验证器只在独立临时 fixture 执行离线命令：完整初始负载检查后核对版本／真实 probe／launcher，以真实 Alpha 3 建 v11 空库、保留 v11 备份、新程序迁移 v12、旧程序拒读 v12、旧 updater 拒绝新格式。偏好／快捷键字节不变检查仅证明这些离线 CLI 未重写文件，不能当作 UI 配置装载或真实有数据迁移验收。

## 变更及边界

候选涵盖十个已保留提交中的会话删除、BackTab／类型化输入、严格流帧与错误分型、OSC 8 Markdown 目标和显示格命中、工作区 View／复制移动有界优化；拟发行说明见[候选说明](2026-12-02-alpha4-public-release-evidence/release-notes.md)。产品原测试／探针证据分别见相应 12-01／12-02 报告，不重复计数或提升 Windows 接受。

metadata 从 Alpha 3 v11 升至 v12，旧同格式程序更新拒绝跨格式升级；v12 不能由 Alpha 3 回读。完整包新目录不自动搬数据／Run／Agent 对话，明确作用域和旧备份后才能显式迁移。UI v7、其余配置 v1 与运行库哈希保持；[便携说明](../../WINDOWS_PORTABLE.md)和[更新边界](../../UPDATES.md)同步。

Windows 日常测试机离线，本轮不连接；Ctrl+C、Agent 退出后现场冻结、Windows Terminal 最右侧滚动条及共同迟缓、实体 Ctrl+单击和删除等仍待实机验证。GitHub Windows Server CLI／原生合同检查不等于 Windows Terminal 实体桌面测试。
