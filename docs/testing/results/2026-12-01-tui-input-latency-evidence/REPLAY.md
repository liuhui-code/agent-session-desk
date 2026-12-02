# 诊断证据与重放

本目录为 2026-12-01 的隔离测量、12-02 的源码续查。没有 Windows、真实 Agent、实际宿主滚动条或屏幕像素测量；没有修改产品行为。后续重放仅限新建隔离目录，不在用户运行目录／会话执行。

## 内容与来源

- `versions.json` 固定两份产品 Git 对象；`snapshot-integrity.json` 保存执行时全部原文件不变及八份附加测试的 SHA256。临时目录不是永久交付物，归档文本与 Git 对象才是重放入口。
- `execution.json` 是两版各 ModelCost、Program、Gestures、Decode 的八次执行；另三个 execution 文件记录 SameSession、IdleStress、HostDecoderComponent 的六次执行。共 **14 次 Go 诊断调用**，各 exit 0；不冒充全量回归。部分收据无时间戳，含时间戳者无时区偏移，不用来建立 Windows 跨进程时钟依据。
- `main/`、`alpha3/` 保存最终 summary／逐样本 JSONL、执行输出、CPU／block／mutex pprof 和已有文本摘要。`analysis.json` 按 **version → family → case** 汇总；同名 Program shell-idle 与 SameSession shell-idle 分开，不能覆盖。最终表格由各原 summary 自动生成。`derive-analysis.py.txt` 只读取归档，重建派生汇总／表格，不运行测量。
- `dependency-sources.json` 固定实际 Go 模块和 psmux 归档／成员摘要；`source-comparison.json` 是先前 25 条关键路径对照，`host/product-entry-comparison.json` 是后续入口补查。
- `host/` 为官方源码读取的 URL／SHA256、annotated tag 与 commit 对象，以及固定 Go 源码重新读取摘要。WT tag／commit 的十文件 SHA256 一致。**未复制 WT 源码进入产品；没有运行 WT 二进制。** 下载中曾有 `conapi32.cpp`／`terminal_writer.go` 的 404，未当作存在的源文件或证据。
- `rust/` 保存固定 vt100 parser／原 serializer 片段诊断的 Cargo 文件、源文本、九行结果、当时构建警告、库完整性及片段摘要和 MIT 许可。构建警告为 unused imports。没有保存带退出码／起止时间的独立 Rust run 收据：只能据原结果、源与当时构建输出复查，不能追补不存在的运行日志；本轮未为补收据重复测量。
- `development/` 保留初始 fixture 前置失败、修正后的定向通过、标记修正前的 lifecycle pilot，以及 idle 准备失配产生的 `[no tests to run]`。**这些不计入最终 14 次诊断通过。** `development/main/additional-model-cost-run.txt` 是额外组件试跑日志，不与最终 model-run 重复计数。更早试跑未全部永久保留，不能宣称所有开发尝试均有完整逐样本记录。
- `index.json` 给出其自身以外全部本目录文件 SHA256／字节数。pprof 含 fixture／本地源码路径，不含用户会话采集。

## Go 重放步骤（说明；12-02 未重新执行）

准备 Go 1.27.4、原 go.mod／sum 的依赖。原测量环境 darwin/amd64、macOS 26.6.2，默认调度和 GC，开启探针中的 CPU／block／mutex 采样；这些采样自身有开销。缺少 CPU 型号／核心数的可信收据，不补造硬件信息。

1. 用 Git archive 将 `versions.json` 中两个对象分别展开至全新临时目录；保留产品原文件，不修改依赖。不要把当前工作树替换成旧版本。
2. 将本目录八个 `latency_diagnostic_*.go.txt` 去掉 `.txt` 后复制到各快照的 `internal/ui/`。逐个对照 `snapshot-integrity.json` 的 SHA256。不是复制到真实产品工作树。
3. 为每个版本建立不同的全新输出目录，令 `ASD_LATENCY_OUT` 为其绝对路径，清除 `ASD_LATENCY_CASE`。版本／测试依次执行，不并行制造 CPU 争用。每条均加 `-count=1 -v`，使用原收据中的超时。

```text
go test ./internal/ui -run '^TestDiagnosticLatencyModelCost$' -count=1 -v -timeout 240s
go test ./internal/ui -run '^TestDiagnosticLatencyProgram$' -count=1 -v -timeout 240s
go test ./internal/ui -run '^TestDiagnosticLatencyGestures$' -count=1 -v -timeout 240s
go test ./internal/ui -run '^TestDiagnosticLatencyDecode$' -count=1 -v -timeout 240s
go test ./internal/ui -run '^TestDiagnosticLatencySameSession$' -count=1 -v
go test ./internal/ui -run '^TestDiagnosticLatencyIdleStress$' -count=1 -v -timeout 90s
go test ./internal/ui -run '^TestDiagnosticLatencyHostDecoderComponent$' -count=1 -v
```

4. 检查测试确实执行、没有 skip／`no tests to run`，记录版本／时间／退出码；不要覆盖本目录原结果。用相应快照构建信息解析 pprof；Go pprof 可读取原 profile 的符号，源码行浏览需相应固定源文件。
5. 新结果是一次复测，不能回填为本轮原始数据或 Windows 证据。相同屏幕的首次／后续会受调度、采样和 GC 影响；本轮两个版本各一组最终结果不足以声明亚毫秒级版本回归。

输入经原 os.Pipe／UV／Tea Program／Model／View／renderer，终点是计时 Writer 返回。下游为实际 Go OpenPSMux 适配器接 net.Pipe 合成 peer，不是原 psmux server。唯一 100 ms sleep 故障注入在 slow-sink-controlled；其余普通慢样本没有注入该等待。唯一 marker 只关联 fixture。

完整 UTF-8／SGR 解码组件不覆盖部分 ESC 等待、OS 输入、Win32 console records 或主循环派发等待。终端输入通过原 FIFO 后等待合成 peer 的回显帧；表单则本地更新 Value。Writer 返回不表示物理画面已显示，也不表示 Agent 接受了输入。

## 数据解释保护

- 每个反馈条件 30 样本；mouse burst 仅 i=0/10/20，暴露 n=3，其他 27 为普通控制。经验分位数沿用排序后 floor((n−1)×q)。不得以 p50 表示 burst 或用这三个暴露样本估计可靠生产 p99。
- 8 ms 移动段实际约 1.41 秒；其后的按键 Begin 重新计时，不包含注入时长。连续输出为请求 60 fps，实际 frames_emitted／elapsed 另算，且包含按键回显。没有测应用 stdout／外层 ConPTY 的真实字节率。
- 120×32／160×50／240×70 窗口对应 93×31／125×49／191×69 pane。runs_requested=8 经整除实际常为 9；逐格 requested=500 实际为 pane 列数。最后回显行改变形状，不能用基准 run 数冒充每一帧完全相同。
- live-drag 仅第一例进入 copy，其余 29 为重选；SameSession 的六阶段固定同一逻辑身份／连接，但只是帧状态 fixture，没有真实子进程启动／退出。copy peer 的持续变化不是原生冻结复制页行为的完整模拟。
- Go peer 没有真正 2000 行历史。Decode 中 191×69 带 legacy content 的超限形状只记录 above_frame_limit，不当正常解码帧计时；它们不是 Windows 发生超限的证明。
- Model 分配是一次操作的累计分配，不是 RSS；聚合 block 时间含正常 goroutine 空闲，不是死锁时间。普通 sink 很快与正向慢 sink 需分开，不将后者算现场证据。

## Rust 组件重放

从 Alpha 3 源归档取得 `crates/vt100-psmux`，先核对归档 SHA256 `536b372ae1de96bc084a5dab44e7fba5cd8a9947fda224ce3da5d094e7588767` 和 `rust-library-integrity.json`。原 crate 源不变；Cargo.toml 只将本地 path 指向新临时 crate 路径。将本目录 `Cargo.toml.txt`／`Cargo.lock.txt`／`main.rs.txt` 恢复为独立临时项目的 Cargo.toml／Cargo.lock／src/main.rs，Rust 1.95.0 下 `cargo run --release --locked`；依赖缓存完整时可加 `--offline`。保存新结果，不替换本轮九行数据。

parser 和 public rows serializer／helper 为固定原代码；历史遍历是从 read_all_lines 适配的循环，**不是完整 server、fast dump 或 ConPTY 的计时**。宽 93/125/191、固定高 49，历史 0/2000/5000，每操作 30 次；5000 为非默认压力。输入流一次解析成本也不是每键成本。原片段和来源遵守随存 MIT 许可，未新增运行依赖。

后续实机抓取与单变量区分见[宿主续查](../2026-12-02-tui-host-output-latency.md)；本目录没有该部分通过证据。
