# 本地重放

Go 1.27.4，在包含本轮实现的仓库根执行：

```sh
go test ./internal/ui -run 'TestManagementD|TestSeparateStop|TestTerminalFocusD|TestSessionStop|TestStopRemains|TestSessionDeletion|TestAltNavigationSkips' -count=1
go test ./...
go test -race ./...
go vet ./...
go mod verify
python3 -B tools/ci/check_source_limits.py
python3 -B tools/test_catalog.py check --generated
```

需要完整普通测试环境支持既有回环 HTTP 夹具。可选 ASD_TEST_PWSH 指向隔离 PowerShell runtime，以执行已有真实 PTY 用例；本轮实际完整检查沿用前轮已校验工具路径，未使用个人历史。

RED 来源：用 Go overlay 仅把 `internal/ui/workspace_keys.go` 映射为基线 `ae0e766d` 的同文件内容，其他文件使用本轮源码，运行：

```sh
go test -overlay OVERLAY_PATH ./internal/ui -run 'TestManagementDDeletesSessionAndRevokesAllAltTargets/retained=false/noncurrent-unseen' -count=1
```

这会重新得到 d 进入 Stop 而非持久删除的失败，预期 exit 1。请把临时 overlay 源保存为 `.txt`，避免被 `go test ./...` 当独立 package。完整 overlay JSON 的键是原 Go 文件绝对路径，值是临时旧源码文本绝对路径；不覆盖实际产品文件。

所有数据库、身份和终端后端均为合成夹具。实际测试源码在 internal/ui/session_d_deletion_test.go 与 session_d_bindings_test.go，不执行用户会话删除。
