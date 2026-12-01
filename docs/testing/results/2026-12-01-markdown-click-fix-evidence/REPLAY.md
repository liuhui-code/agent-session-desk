# 修复复查与证据边界

主结论见[实际报告](../2026-12-01-markdown-click-fix.md)，设计见 [ADR-0083](../../../adr/0083-preserve-explicit-document-links-and-visible-ranges.md)。本目录不含用户文件、真实 Agent 输出或二进制。`archive-index.json` 覆盖本目录除索引自身外的全部文件；压缩日志用标准 gzip 解开即可逐条检查 Go JSON 事件。

## 产品与来源

- 基线 `6b21116`；最终产品与测试的逐文件 SHA256 在 source-fingerprints.json。对提交工作树核验这些摘要，不用报告文件存在来代替执行证据。
- `unchanged-boundaries.json` 证明路径解析、目录服务、两类 Windows opener、启动参数、原鼠标分发和依赖与基线逐字节一致。
- upstream.json 给出固定官方源码与许可 SHA256／URL；可按 URL 取回并核对。这里只保存引用和许可，没有复制上游 Lua／TypeScript 实现或运行它们。
- internal/terminal/testdata/markdown 中四份 JSON 来自上一轮固定 parser／serializer 探针，与 [6b21116 的帧证据](../2026-12-01-markdown-click-evidence/REPLAY.md)逐字节相同。没有把生成 JSON 当成 Windows ConPTY 实测。

## 重跑本地回归

使用 Go 1.27.4 和原 go.mod／go.sum，在当前源码目录：

```sh
go test ./internal/terminal ./internal/ui ./internal/document ./internal/manager -run 'Test(Markdown|Display|PSMuxBoundsExplicit)' -count=1 -json
go test ./... -count=1 -json
go test -race ./... -count=1 -json
go vet ./...
go mod verify
python3 -B tools/ci/check_source_limits.py
python3 -B tools/test_catalog.py check --generated
```

完整套件需要在测试自身的 loopback 地址监听 TCP／HTTP，不能在禁止本地监听的沙箱里假称通过。测试不启用 Windows native opt-in，也不启动真实编辑器。Windows cross-build 只检查编译：

```sh
GOOS=windows GOARCH=amd64 go build -o /absolute/temporary/asd.exe ./cmd/asd
```

`local-checks.json`／两个 complete-exit.json 记录最终命令结果，summary.json 从对应 JSONL 统计 test pass／skip／fail 与 package 事件，不把 package pass 加进 test 数量。普通与 race 是两次运行，不相加为“通过 3992 项不同测试”。唯一测试 skip 是非 Windows 的 TestWindowsLaunchEnvironmentAndScriptBoundary；4 个 package skip 表示无测试文件。

## RED 与分段探针

若复查原来的两个断点，在新的隔离临时目录从基线 Git archive 解包 `internal go.mod go.sum`，**只**复制当前 `internal/ui/workspace_document_links_test.go` 到该快照，保留四份原帧在相同相对路径，再运行该文件里的两个 TestMarkdown。它们不引用新增 Link 字段，可在旧产品上编译，分别因丢失目标和满宽守卫失败。不要把所有新测试一次复制到旧源码，其他测试需要新增类型，编译失败不能当业务 RED。

各阶段保存的日志：osc8-red.txt／border-red-final.txt 是核心 RED；snapshot-red.txt、page-red.txt、projection-first.txt、copy-width-red.txt 分别锁定缓存、翻页、组合字符与复制绘制格的不确定性。对应 GREEN 或最终 targeted-final.jsonl 另存。osc8-green.txt 是第一次未成功的尝试；border-green.txt 是未用 import 导致的构建失败，不能计为通过。最终所有分支以 targeted-final 和 complete 日志为准。

真实 OpenPSMux 读取 net.Pipe 合成帧，固定 SGR decoder 还原修饰和坐标，Model 保留原路由；文档服务／打开函数为替身。路径与原 Run 的 Manager 校验用既有临时文件测试独立核对。正常／异常 stream、BTab、键盘绑定等由完整 Go 套件回归，不等同 Windows 现场复现。

初次 all-tests／race-tests 的失败与完整原始日志保留：本地监听被沙箱拒绝。允许回环监听后的 all-tests-complete／race-tests-complete 均以退出 0 完成。最后追加复制格及不完整引号安全检查后完整重跑，最终 source-fingerprints 对应这次源码；此后只补文档和证据，没有后改产品后沿用旧测试。quote-red.txt 保存不完整引号仍被当裸目标接受的失败，最终定向日志验证拒绝。
