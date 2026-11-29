# Alpha 3 Windows 预发布

2026-11-29，用户明确授权 push main 并重新发布。准备 v0.1.0-alpha.3，沿用 ADR-0072／0078；保留已公开 Alpha 2，不移动或覆盖旧标签／附件。

本轮包含 Anya 内置四帧、角色菜单、逐像素分配优化与原生托盘绘制／销毁修正。新完整 ZIP 的 Start.cmd 显式传入 --pet --pet-style anya；asd.cmd 继续转发用户参数，通用 CLI 缺省保持。已有程序更新不会替换 Start.cmd，不能声称更新旧 exe 会自动改变旧入口的角色。

Start.cmd 的一条行为先 RED（缺少 Anya 启动参数），再 GREEN；记录与实际完整包、最终干净构建、Windows 执行、CI 和公开附件核验将在本报告收尾。此前 Anya 的[原生／资源证据](2026-11-29-anya-pet.md)及[日常交付](2026-11-29-anya-daily.md)各自保持对应字节，不直接套用为新构建已通过。

继续实验性未签名预发布；真实 Agent、完整 Windows／输入矩阵、长期资源、STAB-011 的旧 CI 资源观察器、STAB-012 的 Windows 公网更新超时及 STAB-013 的独立 GUI-only Demo 退出观察仍开放。使用真实 asd.exe 工作台，原终端库／官方 Terminal 候选与数据格式保持；没有新增后台服务。
