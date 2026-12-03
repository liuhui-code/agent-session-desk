# 502 定位证据

固定源与逐文件摘要见 source-comparison.json；所有操作仅在临时源码／安装副本。本目录没有用户安装、代理地址／凭据、CDN 签名 URL 或原始网络错误正文。

- diagnosis_test.go.txt：实际执行的合成阶段／状态安全矩阵及真实回环 CONNECT 代理；依赖原仓库 updater 测试的 setup／transportFunc。
- alpha5-final-characterization.txt：7／16 定向通过；main-final-characterization.txt 和 alpha5-final-race.txt 各 4／10。先前最小循环也保留，不累计重复运行数量。
- public_probe_test.go.txt、public-alpha5-client.json/txt：Alpha 5 原有 assets/get 的分段公网探针。**探针进程成功不代表 exe 下载完成**；正文在 120 秒超时，Go 最终完整性判定见 public-assessment.json。
- curl_control.py.txt、curl-control.json/txt：相同公开 URL 的独立无认证 curl 对照，也在产品流超时。脚本只输出受限状态／时长／摘要，stderr 只记是否存在，不转储 URL。
- public-assessment.json：鲜取 release 身份／资产元数据、各请求是否完整的明确判定；部分流摘要只在原探针结果中保留。

本地复现（Go 1.27.4，POSIX 示例，目录应为新的自有临时目录）：

```sh
git archive v0.1.0-alpha.5 go.mod go.sum internal cmd | tar -xf - -C /private/tmp/asd-502-copy
cp docs/testing/results/2026-12-03-update-502-evidence/diagnosis_test.go.txt /private/tmp/asd-502-copy/internal/updater/diagnosis_test.go
cd /private/tmp/asd-502-copy
go test -count=1 -v -run '^TestDiagnosis(502|Proxy|Client|200)' ./internal/updater
go test -race -count=1 -v -run '^TestDiagnosis(502|Proxy|Client|200)' ./internal/updater
```

先创建空目标目录。副本默认不包含任何用户安装；test setup 创建并清理自己的临时安装，真实代理测试只监听回环。普通诊断不访问 GitHub。

公网探针需另复制 public_probe_test.go.txt 到副本 updater 目录并**显式**设置 `ASD_502_PUBLIC=1 ASD_502_RECEIPT=/private/tmp/asd-502-public.json`，只运行 `TestDiagnosisPublicAlpha6`。它将进行实际公开下载，网络结果随环境变化；其 150 秒父期限用于观察子请求，不是完整 U 的两分钟总期限。curl_control.py.txt 是本轮 macOS 路径的单次记录脚本，不是交付给 Windows 用户的安装工具。

EVIDENCE_SHA256SUMS 核对仓库可读文本字节；不提交下载到的部分 exe、公开 metadata 原 body 或任何用户数据。没有改产品源文件、发布资产或网络设置。
