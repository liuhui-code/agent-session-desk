# 固定 Bubble Tea 输出锁补丁

ADR-0097 §6.5。上游稳定 **v2.1.2**，MIT；ZIP SHA256 `234d50d77b43e87b1629c43295be45799352b1d088871eddf292a9bf950e1627`，Go H1 `vB3XAcHhLB2gR3HOHpwO3lHB3nbvaowIgL3e5x/DUZo=`。依据官方同 tag 的 `tea.go`／`cursed_renderer.go`，保留完整 LICENSE。`output.patch` 是唯一行为改动输入；`split/main.go` 只按顶层声明分片，保持原声明体、初始化文件顺序、平台后缀和构建约束。`package_names.json` 固定原 Darwin/Windows 依赖导入名，不升级依赖。

在仓库根目录、Go 1.27.4 环境准备到**新目录**：

```sh
python3 -B tools/experiments/tea-output-isolation/prepare.py \
  --archive /absolute/path/to/v2.1.2.zip \
  --destination /absolute/path/to/fresh-source \
  --patch tools/experiments/tea-output-isolation/output.patch
```

核对 `ASD_SOURCE.json` 全部原始／patched／generated 文件摘要，保留原测试和 LICENSE；替换 `third_party/bubbletea` 时不得直接覆盖未核对的目录或手改生成 Go。源级验证：

```sh
python3 -B tools/ci/verify_fixed_tea.py
python3 -B tools/ci/test_fixed_tea.py --output /absolute/path/to/fresh-test-evidence
ASD_V2_HOST_FAIRNESS=1 go test -race ./internal/ui \
  -run 'TestWorkspace(FormProgresses|RawLimit|HostWriteFailure)'
```

原模块测试使用生产父依赖图，golden v0.1.0／go-udiff v0.4.1仅写入临时mod/sum；不修改根依赖。原始源码无补丁的分片对照也必须运行，不能把生成成功当行为相同；工具保留原测试，根 `go test ./...` 不会自动执行嵌套模块原测试。Windows脚本／CI步骤的存在不等于已执行。

补丁：唯一原执行序列做物理 Write，I/O期间释放 View／Raw准入锁；当前View可替换，Raw最多512KiB待写；原调用返回前不报告退休，错误／短写不重放，正常退出仍排空已接受查询。实际物理显示、宿主本身阻塞和Windows恢复仍单独验收。完整证据、被拒候选和限制见 `docs/testing/results/2026-12-07-terminal-default-rollout.md`。
