# 桌宠常驻置顶回归

2026-12-17，基线 `c75c240f`，关联 ADR-0129、FL-020 和 TC-ATTN-031。

基线创建窗口时就设置了 `WS_EX_TOPMOST`、`WS_EX_NOACTIVATE`，鼠标激活返回 `MA_NOACTIVATE`。几何与拖动使用 `SWP_NOZORDER`。原托盘路径只调用 `ShowWindow(SW_SHOWNOACTIVATE)`，普通应用切换没有置顶恢复逻辑。正常保持置顶的窗口应高于普通窗口，单次普通切换本身不足以证明 Windows 移除了置顶位。已确认的代码缺口是层级丢失后，原显示与前台变化路径没有显式重建置顶。现场究竟是层级丢失、其他窗口也处于置顶层，还是宿主全屏变化，因未能到现场采样而未确定。[SetWindowPos 语义](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setwindowpos)。

启动和恢复统一以 `HWND_TOPMOST` 显示，同时使用 `SWP_NOACTIVATE` 保留前台和键盘焦点。前台变化只排队修复自有窗口。若可见时收到窗口位置变化且置顶位丢失，也走同一修复，合并重复工作。隐藏时不处理被动修复，明确从托盘显示时才重新置顶。钩子在现有消息线程安装和撤销，无额外轮询。用户主动点击打开工作台仍走原导航路径。[SetWinEventHook](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-setwineventhook) · [UnhookWinEvent](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nf-winuser-unhookwinevent)。

## 验证范围

- 本地 RED 以保留原层级的参数等效模拟旧显示路径，实测收到 `NOZORDER` 和空插入位置，失败。修正后 GREEN 证实每次显式显示是 `HWND_TOPMOST + 0x53`，被动修复是 `HWND_TOPMOST + 0x13`。两者均不激活、不移动、不缩放。连续前台事件合并，排队后隐藏不会恢复可见，失败的投递或置顶允许后续动作再次尝试。这是生产策略的本地参数和生命周期测试。
- 新增 `TestWindowsResidentPetStaysTopmostWithoutActivation`。用同一进程实际运行常驻桌宠，两个受控普通窗口覆盖宠物并轮流拥有编辑框焦点，比较真实 Z 序、扩展窗口样式、可见性和窗口矩形。覆盖主动降级、前台切换、隐藏期间切换和托盘回调恢复。夹具无法取得初始前台时明确跳过。该测试必须在独立交互桌面启用 `ASD_NATIVE_PET_INTERACTIVE=1` 执行。
- 本地 `go test -json ./...` 和 `go test -race -json ./...` 分别通过 27 个包，1,444 个顶层测试和 1,867 个子测试，无失败。两次各有 245 条跳过的测试记录及 6 个无测试包。`go vet ./...`、`go mod verify`、生产源文件行数检查和测试目录生成校验均通过。使用 `GOOS=windows GOARCH=amd64` 交叉构建了产品与 `internal/pet` 测试二进制，并核对两者均为 Windows x86-64 可执行文件。
- `ssh windows-pc` 仅尝试一次只读连通性检查，端口 22 超时。没有采集用户桌面状态，也未在 Windows 执行本轮测试或替换 demo。早期桌宠样机曾实测扩展样式与不抢焦点，只代表[当时的构建](2026-11-26-pet-demo.md)。
- DeepSeek 工作包在预备阶段失败，没有返回补丁。本地完成了原生测试代码和交叉构建。首次构建前工作盘用尽，清理了可重建的 Go 缓存条目后重新应用及核对变更。
