# Windows 日常入口默认 Anya

2026-11-29，用户明确要求更新 Windows 并默认 Anya。沿用 [ADR-0078](../../adr/0078-bounded-selectable-pet-characters.md) 的启动角色参数，未改产品代码或全局 cat 默认。使用此前验证的干净 a9c1e2a1a3fdaa56cc804e9f2c55d0c000726f65 构建；本轮没有重新执行此前 Go／原生套件，不把跨编译当作 Windows 测试。

## 安装与实际检查

- 原日常入口 asd-snippets-c2ac2c0.exe（c2ac2c0）通过自身 update probe／status，起初无 pending／repair。交互会话检查发现原工作台未运行，无须关闭用户窗口。
- 仅修改既有集成启动脚本的角色参数为 `--pet --pet-style anya`；脚本和 alpha.json 原件留在 Windows 私有交付目录，并同步清单中的脚本摘要。local-host.json、ui.toml、launch.toml、last-launch.toml 四份既有配置前后摘要一致，其余受检查的可选配置当时不存在。
- 临时适配器调用现有 newUpdateEngine／Stage／Apply，保留真实离线门禁、程序与终端库摘要校验、兼容探针及元数据完整性／快照验证；未新增公开本地旁加载命令。metadata v11／ui v7 等格式和终端库保持相同。适配器编译后从产品源码删除，仅归档文本。
- Windows 实际定向执行 TestAuthorizedAnyaDailyInstall **1／1 通过**，4.08 秒。入口为 asd-update-1.exe，SHA256 `34992e1a653a275c45fd116748aac94ae4764ba7a09eccc8a01deceedbc277f0`；旧入口与 backup-1.sqlite3 回退记录保留，无 pending／repair。见[引擎回执](2026-11-29-anya-daily-evidence/engine.log)与[本地合同](2026-11-29-anya-daily-evidence/asd-update.json)。local-anya-a9c1e2a 是本次私有部署标识，不是 GitHub 已发布版本。
- 原桌面快捷方式只启动一次。新工作台 PID 2740／FILETIME 134403987697598441 的镜像摘要、实际 Anya 参数及同 PID 可见原生桌宠均核对。未发送终端正文、未强杀进程、未调用剪贴板；当前实例留给用户查看。[交付结果](2026-11-29-anya-daily-evidence/result.json)。
- live list 前后都为空，摘要相同；没有创建测试会话或批准事项。这只证明该次观察为空，不能作为五会话或真实 Agent 恢复验收。配置摘要一致也不等于保存了 Agent 对话历史。

四帧素材布局为左上微笑睁眼、右上闭眼眨眼、左下举手提醒、右下歪头疑问；见[原素材](../../../internal/pet/assets/anya.png)。本轮确认进程按 Anya 启动并有可见桌宠，没有为拍表情制造日常待办，也没有将素材图当作实体桌面交互证据。

## 首轮失败与收尾

首轮部署脚本在 PowerShell 向临时 Go 测试适配器传递未引用的 `-test.run` 时被拆成 `-test`，尚未进入 Stage／Apply；脚本已选择 Anya，但旧程序入口未变、未启动。保存[原失败](2026-11-29-anya-daily-evidence/result-attempt1.json)，只读确认旧入口、配置、无 pending／repair 后，将适配器参数完整引用，续跑未重复前面的脚本写入或程序启动。不能把首轮写成通过。

两个已完成且原动作匹配的私有部署任务已删除，新日常实例仍以原 PID／FILETIME／镜像运行。[最终检查](2026-11-29-anya-daily-evidence/final-check.json)的单点私有提交约 61.1 MiB、工作集约 29.8 MiB；这是完整工作台当时一个观察点，不是桌宠独占开销或长期预算。私有备份、配置正文、终端输出不入库；最小结果及控制脚本文本的[摘要索引](2026-11-29-anya-daily-evidence/sha256.json)保留。

公开 Alpha 2 标签与附件没有替换。全局默认、真实 Agent、所有表情／实体菜单交互、长期资源和整体接受范围沿用[角色专项报告](2026-11-29-anya-pet.md)的限制。

本轮文档收尾通过 source limits（生产文件不超过 500 行）、catalog --generated（339 项结构校验，零产品测试执行）和 git diff --check。Git 记录为本交付文档提交，产品源提交仍是 a9c1e2a；没有为本次安装配置变化重跑全量测试。
