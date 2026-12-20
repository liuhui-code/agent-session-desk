# 2026-12-20 Windows demo 更新

Windows 10 build 19045 的 **Agent Session Desk v2 Status Test** 桌面快捷方式已指向最新工作区构建。启动清单标记 `v0.1.0-demo.latest.20261220`。通过原启动器执行 `version` 返回 `Agent Session Desk 0.1.0-alpha.11 19f5399 dirty`。构建使用 `19f5399221d0a845b95a26386e1402f663f370be` 和当前工作区改动，1,464 个构建输入与已有候选程序的源码指纹清单一致。

| 项目 | 实际值 |
| --- | --- |
| 程序 | `asd-latest-20261220-85d9cc4b.exe` |
| 程序 SHA-256 | `85d9cc4b1c0d6f408bbf1bb536808d88b160ebcea6fdcf7e848df6e4ff3d4237` |
| 源码清单 SHA-256 | `6fccf1d0378d27286b4f51c8f0262448781607c19fcbafc2abb0a6c0ba8c2ce2` |
| 已安装启动清单 SHA-256 | `f4b94a05c8a42d2bb2135ccfdf74f3f57ccd330f864d23a835d36ddb5bcdacf8` |
| 回退清单 | `alpha.before-asd-latest-20261220-85d9cc4b.json` |
| 保留的旧程序 | `asd-pointer-caret-20261219-5285ebef.exe` |

隔离 Windows 回归通过 28 个 UI 和 3 个后端顶层用例，含子项共 76 项，零失败、零跳过。覆盖原生合成 CodeAgent 提问出现和清除、PowerShell 5.1／7 各两个独立 Run 在 `cd` 后的 Markdown 解析、Ctrl 悬浮和点击模型、选区光标、预置表单粘贴、分组层级及底行模式反馈。首次执行因 Windows 命令长度限制被拒，随后使用暂存脚本。第一轮测试缺少四个 Markdown 画面夹具及 PowerShell 7 的实际路径，补齐后以同一二进制复验通过。隔离 psmux 残留为零。

切换前核对运行时兼容字段和三个文件的指纹。持启动器更新锁原子替换清单并保存旧版本，切换前后原 demo 的 psmux 数量均为零。独立 SSH 复查确认原快捷方式、清单入口、程序指纹和启动器版本。此次仅启动版本探测及隔离用例，用户工作台、会话文件及 GitHub 发布保持原状态。实际桌面操作、系统编辑器打开和真实华为 CodeAgent 仍待现场验证。

后续使用相同程序指纹的隔离副本，完成六个 PowerShell 会话的桌面重开、34 次编号导航、草稿与命令归属核验，并另验元数据恢复及受控 Alpha 10→11 升级回退。该轮使用普通 PowerShell，保留真实 Agent、编辑器和原现场超时的验证边界。[六会话实际复验](2026-12-20-six-shell-reopen.md)。
