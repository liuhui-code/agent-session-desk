# 按连接协商的 compact-v1 候选

[ADR-0095](../../../docs/adr/0095-negotiated-compact-terminal-views.md) 与[实际验证](../../../docs/testing/results/2026-12-03-negotiated-compact-views.md)。本目录独立实现协议机制，不复制 iTerm2 代码；固定上游 psmux 3.4.0／既有 mouse+resize 适配源由 Alpha 发布 `psmux-source.zip` 提供，MIT 许可证沿 [third_party/psmux/LICENSE](../../../third_party/psmux/LICENSE)。无依赖升级。

在新目录准备，不能对承载现有 Run 的 runtime 应用补丁：

```sh
python3 -B tools/experiments/psmux-compact-view/prepare.py \
  --archive /isolated/psmux-source.zip --destination /isolated/new-source
cd /isolated/new-source/psmux-alpha.1
rustc --edition 2021 --test src/compact_view.rs -o /isolated/wire-tests
/isolated/wire-tests
cargo build --locked --offline --bin psmux
cargo xwin build --locked --offline --release --target x86_64-pc-windows-msvc --bin psmux
```

本轮 Rust 1.95.0、cargo-xwin 0.23.0；本机 macOS native 真实 PTY 和 Windows x64 **交叉构建**分别记账。新 Windows `psmux.exe` 9,537,536 字节，SHA256 `623714c155dd4096f0dc4baad11141344d46277d5301cc34d8dd1dad92a04b72`。同名源码版本号不能认证此能力。只有完整三文件固定哈希 profile 才能选显式 bundle；ConPTY/OpenConsole 保持旧固定哈希。

## Go 构建与更新边界

协议协商始终启用，与构建标签无关。普通 Go 构建保留已发布 legacy runtime 的 updater 合同；`-tags compactruntime` 只选择**新完整包的 updater runtime 合同**。两种构建均可严格验证并连接两种固定 bundle，按连接真实能力选择表示。该标签不改变数据库／键位／输入，也不能把旧服务变成新服务。旧原生客户端无需标签，继续 PERSISTENT。

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -tags compactruntime -trimpath -buildvcs=true -o /isolated/new/asd.exe ./cmd/asd
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=true -o /isolated/new/asd-launch.exe ./cmd/asd-launch
```

完整新目录携带匹配 runtime，保留旧安装。原 updater 仍拒绝跨 runtime 的程序单独更新／回退；本轮没有更换默认发布工作流的旧 runtime 输入，也没有发布候选。未来推广须把完整候选 runtime／源及 native 合同纳入发布流程，不能把旧 Alpha 的 `asd-update.json` 当新候选合同。跨编译准备包不冒充原生验证／可发布包。

## 可重复测试

```sh
ASD_COMPACT_BACKEND=/isolated/new-source/psmux-alpha.1/target/debug/psmux \
ASD_COMPACT_DENSE=1 go test ./internal/terminal -run '^TestCompactActualBackend$' -v -count=1
```

同测试指向固定旧后端，应在 191×69 copy 阶段 RED（约 2.24 MB）；此前普通 shell 输入与 legacy fallback 应通过。新后端 GREEN 包含同 pane 原协议混合客户端、Unicode／OSC8、选区、搜索、最大视口、原 shell 后续输入及真正高密度超限的完整拒绝。`ASD_COMPACT_IDLE_SECONDS=180` 可额外跑无 Agent 空闲；`ASD_COMPACT_DENSE` 不设置则不触发最终故意断开视图的高密度异常。

Windows **待运行**，不能将以下命令存在或交叉编译成功记作执行证据：

```powershell
$env:ASD_COMPACT_TEST='1'
$env:ASD_COMPACT_BUNDLE='C:\isolated\new\terminal-runtime'
$env:ASD_PSMUX_TEST_BINARY="$env:ASD_COMPACT_BUNDLE\psmux.exe"
$env:ASD_PSMUX_TEST_SHA256='623714c155dd4096f0dc4baad11141344d46277d5301cc34d8dd1dad92a04b72'
$env:ASD_FIXTURE_TEST_BINARY='C:\isolated\asd-fixture.exe'
go test -tags compactruntime ./internal/backend -run '^TestWindowsCompactRuntime' -v -count=1
```

它复用真实 Windows harness，选择 bundle 时还核对实际 PID／FILETIME／DLL 宿主，不用假 helper 代替 ConPTY。用户 Windows Terminal 的纯默认 PowerShell 闲置、真实 Agent 返回、实体交互、慢宿主写出和资源门禁仍要独立执行；不触碰用户日常会话。
