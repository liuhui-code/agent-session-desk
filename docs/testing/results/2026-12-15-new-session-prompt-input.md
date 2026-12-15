# 2026-12-15：新建后重复目录提示与确认 Enter 输入归属

依据 [ADR-0118](../../adr/0118-confirmation-enter-input-ownership.md)，关联 FL-001／FL-002／FL-018、TC-LCH-001。界面改版暂停，本轮不改变样式。

## 结果及尚未确认的现场

**后续现场补充：** 用户已确认 Alpha 8，侧栏 +／n／N，完全不操作仍持续新增。下文“尚未提供”是初轮调查时的状态；独立 repeat 修复不能解释这条现场，进一步对照见[无输入追查](2026-12-15-new-session-autonomous-prompt.md)。

**已确定并修复一处实际额外输入缺口；尚不能声称用户现场的持续刷新已完整复现或唯一归因。** 用户尚未提供版本、创建入口，以及松开按键后是继续新增行还是同一行重绘。异步提问仍未收到答案，不以等待时间代替确认。

本地基线 main `0f25c15670c2436936bb8e4107c450824e7f3394`，`release.Version=0.1.0-alpha.8`；相对已发布 `a1741d4e` 只有说明／发布证据变化，产品源码相同。工作区开始时干净。用户 Windows 测试机只读 SSH 探测超时，未访问其安装、会话、历史、设置或剪贴板。

## 创建与输入链路

| 入口 | 启动与回执 | Enter 的归属 |
| --- | --- | --- |
| 侧栏 + | `beginSessionCreation → workspaceSessionLaunch → openLaunchDialog → submitLaunchDialog → acceptListedSession` | 表单确认仅创建并加入列表，原活动 Run 保持；之后列表 Enter 明确打开新 Session |
| n | `startQuickLaunch → Start → quickLaunchEvent → acceptLaunchedSession` | 直接按最近配置创建，不需要模拟 Enter |
| N | `workspaceLaunchEdit → openLaunchDialog → submitLaunchDialog → acceptLaunchedSession` | 字段 Enter 前进；按钮 Enter／Ctrl+S 才提交，成功后聚焦新视图 |
| P | `profilesEvent → launchProfile → buildProfileLaunch → Start → acceptLaunchedSession` | 预置列表 Enter 提交，成功后聚焦新视图 |

`simpleLaunch`／`buildProfileLaunch` 把首条命令放入普通 shell 的启动参数。Windows Manager 只为实际新 Start 派生 PSReadLine bootstrap；持久化 Launch 仍是原描述。创建回执、连接和重连没有把首命令作为 UI 文本追加或模拟 Enter。

`pollWorkspace → refreshWorkspace → workspaceWrite(refresh)` 在 writer 内调用 `Connection.Refresh`；v2 只唤醒取屏，旧协议是 `dump-state`。Resize 走 viewport 操作，绘制读取当前完整 Screen；这些路径与 `SendText／SendKeyEvent` 分开。不能仅因为刷新周期接近症状就把它判为输入。

## 确定性 RED → GREEN

`TestNewSessionConfirmationRepeatDoesNotBecomeTerminalInput` 控制 Start 的异步屏障，分别用 +／N／P 创建；+ 成功后再用独立 Enter 打开列表项。原确认／打开事件被消费，但回执清除模态并交出焦点后，三个 `IsRepeat=true` 的 Enter 进入终端 writer。三个入口各实际记录到 `[key:Enter key:Enter key:Enter]`。这是输入方法的调用记录，不是用屏幕文字猜测 Enter。

最小修复只有 Model 中一个布尔状态、路由前调用和独立的 `confirmation_enter.go`：导航确认 Enter 的显式重复事件保持原归属，异步创建／打开成功也不能转投终端。抬键、其他按键或新的非 repeat Enter 释放状态；终端自身开始的 Enter 长按仍正常发送。不做时间去抖、不猜抬键、不改终端或启动脚本。

相同三入口 GREEN：额外 Enter 为零，之后显式正文＋Enter 各一次。另覆盖 +／n／N／P 创建后的三轮刷新／尺寸通知／列表发现、原 Run 明确重连、零首命令／Enter 重放，以及重连后正常输入。单独验证终端原生 repeat 保持、没有 release 信息时新的 Enter 立即可用。

**能力边界：修复依赖宿主明确提供 repeat 信息。** 固定 Win32 decoder 的 repeat count 可展开成普通 press，VT 本身也未必报告 release／repeat；本轮没有改宿主协议或据此猜测物理长按。因此该 RED 不能直接当作用户 Windows 现场的完整键盘复现，更不能解释没有输入事件时的无限提示符增长。

## 独立真实 shell 对照

- macOS PowerShell 7.5.4，实际 PTY，原样 `Prepare`，分别空命令及首条命令；启动后无输入观察 3 秒新增输出字节均为 0。之后手动命令写文件一次，首命令文件一次，shell 正常退出 0。除必要 CPR 回答，不向 shell 发送额外 Enter。该驱动和原始合成终端字节留证，不是 Windows 结果。
- Windows Server 2025，公开 Alpha 8 ZIP SHA256 `82837b38eb680a55fc18e79a619df4ae757697826681c9a6fc87ee75e96b7d8a`，配套 psmux `1b9758d4488f244dd653c4a4e1cd3cbcd29793961e969c87d717c54094224a83`。真实 PowerShell 5.1.26100.33822／pwsh 7.6.10，补全开／关四组；每组使用隔离目录、独立 shell 和同一原 Session/Run 重连。
- Windows fixture 的首命令仅安装可计数的合成 prompt 并写启动标记，不读取用户历史。每阶段连续三秒 GET 式取屏／Refresh，正常初始／明确输入后／重连后／再输入后的 prompt 次数分别保持 1／2／2／3，首命令文件仅一行，正常输入与重连后输入各一行。它能区分 shell 再次执行 prompt 与仅重复取屏，不是实体 Windows Terminal 的逐帧绘制／物理按键证据；无首命令的 Windows 路径还需现场组合复验。开／关指是否经过 Prepare，测试未独立断言模块版本或建议／补全功能，不借此宣布 PSReadLine 全部兼容或排除任意初始化失败。

### Windows 执行记录

| 运行 | 源码与结果 |
| --- | --- |
| [49553990342](https://github.com/liuhui-code/agent-session-desk/actions/runs/49553990342) | `65e9e626`，检出失败：仓库历史证据路径超过默认 Windows Git 路径限制；未执行产品测试。诊断分支随后在 checkout 前启用 long paths。 |
| [49554427131](https://github.com/liuhui-code/agent-session-desk/actions/runs/49554427131) | `41fb65fd`，三组通过；PowerShell 5.1 关闭补全首次等待 prompt 超时，未覆盖早期失败采集，保持 fail，不能补称通过或根因已明。 |
| [49555289757](https://github.com/liuhui-code/agent-session-desk/actions/runs/49555289757) | `0f7c8057`，移动失败观察注册位置以保留早期屏幕／文件，原 10 秒等待和产品脚本不改；4 子项全部通过，56.371 秒。首次超时原因仍未知。 |
| [49556347708](https://github.com/liuhui-code/agent-session-desk/actions/runs/49556347708) | `5b665a83`，补相同尺寸通知与 93×31→73×30→93×31 的真实 viewport 往返；四组原生子项全部通过，55.420 秒。Windows 模型回归 3 顶层／12 含子项通过，3.074 秒，均零 fail／skip。最终本地 UI 两份生产源码和回归文件与该源逐字节相同。 |

这些运行只使用诊断分支 `diagnose/new-session-idle-20261215`，没有替换远端 main 的正式 gates 工作流，没有发布或修改任何 Release／标签。诊断分支把已注册的手动工作流入口用于该隔离测试；正式 main 的工作流保持原样。

## 本地验证

| 检查 | 实际结果 |
| --- | --- |
| 定向 race 10 轮 | 新建确认／空闲刷新重连／正常 Enter 三个顶层、九个子项，exit 0，33.181 秒；不相加为独立场景覆盖 |
| `go test -json ./...` | 1,387 顶层／3,189 含子测试 pass，186／243 skip，0 fail，27 测试 package pass；未变化 package 可复用 Go 缓存 |
| 首次全量 race | 磁盘耗尽导致六 package 构建或 testlog 写入失败；不是断言／data race 失败，原日志保留，不记通过 |
| `go test -race -p 1 -json ./...` | 清理本轮／已完成发行的可重建临时材料后，串行包构建 exit 0；同样 1,387／3,189 pass、186／243 skip，0 fail，27 package pass |
| `go vet ./...`／`go mod verify` | exit 0，all modules verified |
| source limits／catalog check／diff check | 通过；339 用例仍 designed／not_run，仅 TC-LCH-001 设计扩充，无 Windows 完整验收回填 |

初版新回归在 quick-new／P 路径还误把已解析的 `/bin/sh` 与默认 `sh` 当不同 shell；仅在测试中比较 basename 并统一原 helper 输入后，重跑只剩三个真实 Enter RED。两份失败输出均保留。

## 委派与剩余门槛

DeepSeek v4-pro 只读追踪提供了异步回执后 repeat 转投的候选，Codex 以三入口写入 RED 独立验证。另一只读测试建议被工具自动校验调用 `go` 时因 PATH 不含 go 返回 needs_codex；未生成补丁。随后限定测试文件的 bounded packet 在请求阶段失败，0 API calls。没有接受 worker 补丁，所有实现、native fixture、审核和实际检查由 Codex 完成。

证据在 [索引](2026-12-15-new-session-prompt-evidence/index.json)，包括压缩前后摘要。正式源码保留 `new_shell_idle_windows_test.go` 的显式 opt-in 回归，普通测试不冒充 Windows 执行；main 的正式工作流未更改。发布与用户日常安装均未改变。当前仍缺用户现场版本／创建入口、松开键后的行为和实体宿主输入／绘制对照。若完全无按键仍持续新增目录行，应沿该原 Session 继续区分 shell prompt 调用计数、输入写入计数及宿主重绘，不能用本修复或 CI 组件通过关闭原现场问题。
