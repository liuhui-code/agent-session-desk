# 下载修复验证证据

实现源固定 **5ae9e3bf16f346de1a04872fa5b908e1e53c9fb3**；implementation-source.json 和 public-source-hashes.json 校验实现／测试与公网执行快照。windows-build.json 另核对同提交 clean Windows 构建；交叉编译不等于执行。

- final-test-counts.json：完整普通／race 各 928 顶层／2179 含子项通过，两项非 Windows skip。
- final-*-events.jsonl：保留完整测试生命周期与关键下载诊断的投影；不是原始 JSONL。raw-log-index.json 记录 `/private/tmp/asd-updater-fix-20261203/` 原 JSONL 摘要／大小。
- progress-wire-red-cleanup.txt：固定 436ea22 的有效旧默认两分钟 RED；progress-wire-green.txt 和最终事件记录为新默认成功。baseline_*_test.go.txt 是当时执行的旧源探针版本。
- retry-red-corrected.txt、retry-green.txt，ui-budget-red/green.txt，size-diagnostic-red/green.txt，retry-after-overflow-red/green.txt：逐行为回归；早期夹具问题和初版无效慢流探针保留，解释见上级报告。
- matrix-tls.txt、updater-race.txt：受控真实回环 TLS 和并发检查。最终全套普通／race 还覆盖之后补充的 EOF／大小、零字节进度、退避时刻及 Retry-After 溢出。
- public-pipeline.json/txt：最终同源在 macOS 临时安装中的真实 GitHub 下载、校验和暂存；current／previous／数据不变，不执行 Windows exe。public-first-* 为较早成功快照，不能代替最终同源，也不做速度 A/B。
- public_pipeline_test.go.txt：一次性隔离探针源，不加入普通测试或自动公网轮询；读取的 Alpha 5 输入是此前已验证的公开临时包，非用户安装。

当前源常规复验：

```sh
go test -count=1 -v -run '^TestDownload' ./internal/updater
go test -race -count=1 ./internal/updater ./internal/ui ./internal/cli
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
go mod verify
python3 -B tools/test_catalog.py check --generated
python3 -B tools/ci/check_source_limits.py
```

需要回环端口权限。Go 1.27.4 的 synctest 只用于内存 HTTP／受控 reader 虚拟时间，真实 TLS 使用回环 TCP，不混用真实网络与虚拟时钟。所有安装／数据均 t.TempDir，不读写用户安装。

旧源 RED 在新建临时目录复验：`git archive 436ea22 go.mod go.sum internal cmd` 解压后，复制本目录 baseline_helper_test.go.txt／baseline_progress_test.go.txt 分别为 updater 包的同名 `_test.go`，仅运行 `TestDownloadProgressingAlpha6SizedBodySurvivesOldTwoMinuteLimit`。不要把包含新类型断言的当前整套测试直接复制到旧源；预期失败为虚拟 2m0s。该 RED 不是 Windows 或真实公网测试。

所有 URL、代理和正文敏感 marker 都只是受控测试字面量；没有真实签名参数、认证或用户内容。EVIDENCE_SHA256SUMS 核对 Git 文本字节。未在本目录放 exe／数据库／用户配置，二进制仅位于上述自有临时目录。
