# 重放 d → Alt+J

使用 Go 1.27.4，在 main `674a96e2` 与发布 tag 指向的 `07a81c0b` 分别执行。仅临时 SQLite 与受控后端，不启动 Windows 或用户会话。

从仓库导出 tag 到自建临时目录，避免改动当前源码：

```sh
mkdir -p /tmp/asd-alpha7-diagnostic-source
git archive v0.1.0-alpha.7 cmd internal third_party go.mod go.sum | tar -x -C /tmp/asd-alpha7-diagnostic-source
```

对 main 根目录与上述 tag 源目录分别生成 overlay JSON：Replace 的键为对应根下 `internal/ui/d_altj_diagnostic_test.go` 的绝对路径，值为本目录 `diagnostic_test.go.txt` 的绝对路径。该文件名不实际写入 internal/。然后在各自源码根运行（按实际 JSON 路径替换）：

```sh
go test -overlay OVERLAY_PATH ./internal/ui -run '^TestDiagnosticD' -v -count=1
go test -race -overlay OVERLAY_PATH ./internal/ui -run '^TestDiagnosticD' -v -count=5
go test -overlay OVERLAY_PATH ./internal/ui -run '^TestDiagnosticStoppedView' -v -count=1
go test ./internal/ui -run 'TestStopRemainsDistinctFromDeleteAndKeepsReadOnlyView|TestSessionStop|TestAltNavigationSkipsRetainedNoninteractiveViews' -count=1
```

第 1／2 项 exit 0 表示复现／对照成立；第 3 项在未修复版本**预期 exit 1**，保留缺陷 RED；最后是旧用例通过对照。不要把观察性通过当作修复通过，也不要把临时 source 里的 Go build-info 当发布 exe 验证。
