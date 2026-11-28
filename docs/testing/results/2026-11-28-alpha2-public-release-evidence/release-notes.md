Windows x64 Alpha 2，实验性预发布，未签名。

下载 **asd-windows-x64-0.1.0-alpha.2.zip**，完整解压后双击 **Start.cmd**。不需要 WSL、Go 或 PowerShell 7。首次使用建议解压到新目录；不会自动替换日常安装。

本版包含：

- 独立英文 Windows Terminal、空工作区、默认普通 Terminal 新标签；固定启动入口跟随更新清单选择程序。
- F7 指令片段库：全局／项目配置、搜索、预览后粘贴，不追加 Enter。
- Alt+1～9 直达当前已打开的视图，可在快捷键配置中修改或禁用；Alt+J/K 继续可用。
- 有界屏幕／历史读取：`read --start-line -200 --end-line 20 SESSION_ID`，最多 2000 行／64 KiB；重复读取不消费内容、不写入终端。
- 诊断与恢复中心、Agent 可选恢复协议、桌宠待办提醒及外置 Markdown 查看；终端接入仍可用任意 executable/args/cwd/env。
- 移除底部导航的 Expand／Collapse 提示，保留原折叠操作。
- 显式下载、备份、程序切换、回退和中断修复；没有后台自动更新进程。历史 Alpha 1 没有更新合同，需完整 ZIP 交付。

Windows 10 19045 的定向原生更新／CLI／UI／范围读取检查已通过；真实终端流程验证了新建、编号切换、草稿、片段和无新输出重复读取。实际范围及失败轮见报告。

公网更新补验：本机 Windows 的真实 GitHub 下载在既有两分钟上限超时，未进入 apply／rollback；不能宣称本机公网更新通过。Mac 匿名下载全部六附件已通过，Windows 本地受控更新／回退／中断修复通过。

已知限制：STAB-009 空宿主残留与 STAB-010 冷 CLI stop 拒绝仍未复现结案；旧 CI 资源驱动与当前窗口所有权启动路径不兼容（STAB-011），没有完整资源接受。真实 Agent、完整 IME／鼠标矩阵、干净新 VM、长期资源预算及整体许可审计仍开放。本版不是稳定版或所有 Windows 的兼容承诺。

程序／launcher 来源：b7a97d70b35764dc66e6f44d188e186b74b32c02，Go 1.27.4 干净 windows/amd64 构建。完整 ZIP SHA256：db26ab3a6f86d4c7bf93fc6f64abf04a63d70ebcf174b1d7cd930c75fc135057。附同字节更新 exe、更新合同、文件清单、SHA256SUMS、许可证及修改 psmux 源码。

[使用说明](https://github.com/liuhui-code/agent-session-desk/blob/main/docs/WINDOWS_PORTABLE.md) · [配置与 Agent 接入](https://github.com/liuhui-code/agent-session-desk/blob/main/docs/CONFIGURATION.md) · [更新说明](https://github.com/liuhui-code/agent-session-desk/blob/main/docs/UPDATES.md) · [实际发布验证](https://github.com/liuhui-code/agent-session-desk/blob/main/docs/testing/results/2026-11-28-alpha2-public-release.md)
