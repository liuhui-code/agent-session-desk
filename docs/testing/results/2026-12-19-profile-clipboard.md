# Profiles 表单粘贴修复

2026-12-19，TC-LCH-001，补充 ADR-0122。

`TestProfileEditorClipboardShortcutInsertsAtCursor` 在修复前通过公开的 Model.Update 路径发送 Ctrl+V，得到 `Profile editor dropped Ctrl+V`。已有 Profiles 测试直接注入宿主的粘贴正文，覆盖了另一条路径。编辑器关闭了文本组件内置的剪贴板读取，原先只在终端焦点下为 Ctrl+V 接入了 Windows 读取器。

修复后，编辑器在名称、目录和首条命令字段复用该读取器。粘贴按原光标位置写入草稿，统一应用已有单行和字节上限；切换字段、缩到下限以下、退出编辑或收到直接粘贴会取消旧请求。合成回归覆盖中文中间插入、超限、多行、读取失败、失效回执、键重复及 Save 上不读取剪贴板。粘贴测试没有写入预置库或启动 Run。

本地 Profiles／剪贴板相关测试 51 个顶层通过，1 个证据导出测试因未指定导出目录跳过。默认沙箱下全量测试的两个 HTTP 测试包无法绑定回环端口，允许回环端口后常规和竞态测试均通过。`go vet`、模块校验、源文件行数和 catalog 检查通过。

Windows 10 build 19045 使用新编译的 `ui.test.exe`，在独立临时目录执行 37 个选定的 Profiles／剪贴板顶层测试，全部通过。测试注入剪贴板内容和按键事件，现场 Windows Terminal 的按键与系统剪贴板交互仍待手动确认。

现有桌面入口已切换到 demo `v0.1.0-demo.profile-clipboard.20261219`。独立复核启动器解析到 `asd-profile-clipboard-20261219-2434e5d5.exe`，二进制 SHA-256 为 `2434e5d586ce2519ddb6cc33be3862c5c4ecf3ca4829c0fd2bb805278d63b992`。源树以 `19f53992` 和本地工作区变更构建，源码清单 SHA-256 为 `2cf9cb49982328d9cea5d79b4cc4971bb4694344e6c189149fd35169edaa7572`。旧入口文件保留，部署前后 psmux 原进程身份一致。没有启动用户工作台或访问实际剪贴板。GitHub 仍为原发布版本。
