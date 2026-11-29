Windows x64 实验性预发布，包含 Anya（阿尼亚）桌宠。

- 完整 ZIP 双击 **Start.cmd**，默认显示 Anya。四个表情：微笑睁眼、闭眼眨眼、举手提醒、歪头疑问；右键 Character: Cat / Anya 可临时切换。
- 提醒仍使用已有授权／选择事项；点击只定位原工作台／原表单，不代答或授权。
- 修正逐帧托盘更新／销毁等待；优化图像缩放临时分配，保持原图像缓存字节与眨眼锚点。
- 保留英文空工作区、原会话配置、F7 片段、Alt+数字及有界范围读取。没有新增常驻服务。

推荐下载 **asd-windows-x64-0.1.0-alpha.3.zip**，完整解压到新目录后双击 Start.cmd。不要覆盖正在使用的安装目录；原数据留在旧目录。仅程序更新不会替换旧 Start.cmd 的启动参数，旧入口如需 Anya 请显式使用 `--pet --pet-style anya`。

产品／固定 launcher 来源：`3835d8427d876b80212a1c5ec4fc931888dba36b`，Go 1.27.4、windows/amd64、干净构建。附 SHA256SUMS、负载清单、更新合同、第三方许可及原修改 psmux 源码。Alpha 2 保留。

验证：Windows 10 上最终构建的 23 项桌宠／参数／原表单联动定向检查通过，零失败／跳过。完整 ZIP 的 298 项负载校验及两次 Windows 实际空首开／默认 Anya／正常退出 0 已通过，测试任务与私有实例已清理。本轮没有重跑完整新建／输入切换矩阵。CI run 46223966735：Linux 检查通过，Windows 普通／race／vet／模块及原生检查阶段通过；后续资源阶段因 “Normal Tab workspace did not become ready in its driver ConPTY” 失败，与既有 STAB-011 现象一致。CI 整体不是通过，未关闭资源接受。准确状态见仓库 `docs/testing/results/2026-11-29-alpha3-public-release.md`。

未签名预发布。真实 Agent、完整 Windows／输入矩阵、长期资源及整体发行接受仍开放。既有 Windows 公网 CLI 下载曾在两分钟上限超时（STAB-012），本版不宣称已修复；可使用完整 ZIP。旧 CI 资源观察器和独立 GUI-only Demo 的退出观察仍单独记录。
