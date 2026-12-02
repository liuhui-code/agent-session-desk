# Alpha 4 两项门禁修复与复验

2026-12-02，从已推送 f88ed46 继续；[原失败记录](2026-12-02-alpha4-public-release.md)及所有提交保留。只在本机隔离 fixture 和 GitHub Windows runner 执行，不连接日常 Windows。用户授权通过两项门禁后继续同版本预发布，不覆盖旧 tag／Release。

## 初始反馈环

- STAB-015：独立真实 SQLite 写者持有 BEGIN IMMEDIATE；未改生产的 store.Open 约 1.02 秒返回原 SQLITE_BUSY，原“每个并发 Open 必成功”前提确定 RED。后续分开并发 Save、并发 Open、持锁 fresh／v11／v12 的失败无半迁移与解锁恢复，不重放用户任务。
- STAB-011：原空帧和旧中文标题／页脚识别保留为基线。诊断探针只在全新目录下载固定官方 Terminal ZIP，启动真实 attached psmux → 原 asd.exe，观察 pane_title／原生窗口交接和当前英文工作区。先验证启动环境和原窗口链，再改正式采样探针；不先删窗口守卫，也不把 CLI 成功当作工作区可用。

关键决定见 [ADR-0085](../../adr/0085-release-gate-probes-and-initialization-contention.md)。实际运行、RED／GREEN、资源统计与发布结论在后续追加，诊断 workflow 不发布。
