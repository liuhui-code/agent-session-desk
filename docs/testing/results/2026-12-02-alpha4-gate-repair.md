# Alpha 4 两项门禁修复与复验

2026-12-02，从已推送 f88ed46 继续；[原失败记录](2026-12-02-alpha4-public-release.md)及所有提交保留。只在本机隔离 fixture 和 GitHub Windows runner 执行，不连接日常 Windows。用户授权通过两项门禁后继续同版本预发布，不覆盖旧 tag／Release。

## 初始反馈环

- STAB-015：独立真实 SQLite 写者持有 BEGIN IMMEDIATE；未改生产的 store.Open 约 1.02 秒返回原 SQLITE_BUSY，原“每个并发 Open 必成功”前提确定 RED。后续分开并发 Save、并发 Open、持锁 fresh／v11／v12 的失败无半迁移与解锁恢复，不重放用户任务。
- STAB-011：原空帧和旧中文标题／页脚识别保留为基线。诊断探针只在全新目录下载固定官方 Terminal ZIP，启动真实 attached psmux → 原 asd.exe，观察 pane_title／原生窗口交接和当前英文工作区。先验证启动环境和原窗口链，再改正式采样探针；不先删窗口守卫，也不把 CLI 成功当作工作区可用。

关键决定见 [ADR-0085](../../adr/0085-release-gate-probes-and-initialization-contention.md)。实际运行、RED／GREEN、资源统计与发布结论在后续追加，诊断 workflow 不发布。

第一轮真实宿主探针 run 46849374983：原产品已通过真实 Windows Terminal／活祖先链／token 绑定，随后明确报 `workbench title acknowledgement unavailable`。实际 attached client 与 server 父链都保留；pane_title 一直为主机名，未启动 TUI。固定 psmux 默认 `allow_set_title=false`，`propagate_osc_titles` 先检查该开关；因此原始 title 不会进入 pane_title，探针无法转发。下一轮仅在隔离测量 config 显式开启 allow-set-title，继续观察真实标题，不预先改 HWND 标题、不改产品守卫。

第二轮 run 46850209860：只开启 allow-set-title，真实产品／Terminal 启动成功，观察到真实 pane_title 后才开启 host 标题转发。原空工作区显示英文 Navigation 页脚，已不再有旧标题／中文常驻页脚。正式资源入口接入 attached client、真实 HWND／PID／创建时间／nonce 属性及标题核验；终端模式页脚隐藏，需单次下游 fixture ACK 才建立受控焦点，再以 F6 和可见管理页脚复核后 q。未知焦点仍拒绝退出文字。测量 Terminal 及辅助开销并入单独 driver 组，不计产品合计；该分组扩展的 RED→GREEN 保留。原采样、窗口、输出负载、原进程与清理条件未减少。

正式资源首轮 run 46851365386：Windows SQLite 定向 race 全部通过；真实产品在测量时钟 668.6 ms 发出标题，随后 C# 观察器首次 Add-Type 冷编译使核验直到 3899.5 ms 才完成，产品原三秒 title 应答预算已过。失败为测量器自身启动开销，不延长产品期限；下一轮在启动与计时前初始化观察器，并把拒绝时的 alive／path／绑定数／caption 单独报告。原失败和时间线保留。

观察器预热后的 run 46852331913：四档托管工作区／输入 ACK／关闭重开／原 nonce 解除和窗口关闭均完成，全部 22 个采样阶段、279 个快照；direct-10 的第二个夹具在 25 秒只写 1993 行，未达原 2000 行门槛，整体仍 failure，最后十个夹具只能按严格原身份兜底结束，六项正常清理不能当七项。没有降低门槛或称为产品低吞吐。另识别 Windows redirected anonymous pipe 的同步读取可能占据共享 .NET pool，增加受控阻塞读取的确定性排空回归；下一轮使用最多二十个固定长期 reader 排空 direct 夹具双流，错误必须 join，实际负载速率／大小／时长和门槛完全不变。此为测试脚手架改动，旧 CI 的调度根因仍按证据区分。
