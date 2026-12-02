# STAB-014 修复证据

关联[实际报告](../2026-12-02-tui-latency-fix.md)、[ADR-0084](../../../adr/0084-bounded-workspace-presentation-and-copy-motion.md)。全为隔离 fixture／本地源码验证；没有 Windows 连接、用户会话操作或真实 Agent／编辑器执行。

## 最终结果与基线

- 基线使用已提交的 `../2026-12-01-tui-input-latency-evidence/main/`；代码为 0f2d06b，与 4c93b83 的产品相同。原数据／证据未修改，不将隔天的小差异当精确版本性能结论。
- `candidate-overlay.json`：Git archive 4c93b83 后覆盖列出的九个产品／测试文件；`source-verification.json` 核对其与最终工作树一致、原八份诊断测试完全不变、七份固定模块文件 SHA256 一致。只有两个新产品文件，未改依赖或后台。
- `after/` 保存最终五项诊断的全部 JSONL／pprof 与 CPU 摘要；对应 `final-after-*.json/txt` 记 argv、cwd、UTC 起点、耗时和退出码。输出目录均为 `/private/tmp/asd-tui-fix-20261202/candidate-results`；执行时环境变量 `ASD_LATENCY_OUT` 指向它，`ASD_LATENCY_CASE` 未设置。五项依次运行，未与完整普通／race 回归并行。
- Program／Gestures／IdleStress／SameSession 共 27 个反馈条件、810 样本；ModelCost 12 条件、每条件 120 次。窗口／样式／帧率请求、n、完整分布、burst n=3、普通 n=27 与阶段均见 `comparison.json`。分位数沿用 floor((n−1)×q)，不能以 n=3 支持生产 p99。
- `analyze.py.txt` 从原基线与新 JSONL 建立对照；`render-report.py.txt` 生成报告表格。脚本只分析已有结果，不运行测量。`input_to_update_derived_ms` 仅在逐样本有 input→Read、Read→Filter、Filter→Update 三段时相加，未给缺失字段补时间。
- `final-full-normal`／`final-full-race` 为最终根目录完整套件，各 820 顶层通过／2005 含子项通过，零失败、1 个非 Windows 跳过；`suite-summary.json` 保存 skip 身份。JSONL 日志 gzip 无损归档，`compressed-logs.json` 保存解压后 SHA256／字节数；收据同时保留 original_log 和归档 log 名，不依赖已删除的临时明文。
- vet／模块校验／Windows amd64 交叉构建收据单列；后者没有运行 exe。结构／生成文档和源码 500 行检查不是产品测试。最终 `checks.json`、`index.json` 保存检查与本目录摘要（索引不计自身）。

## 失败、RED 与中间候选

- `red-view-work.txt`／`red-copy-motion.txt` 是最初工具观察的人工逐字转存核心段，标明对应命令与退出 1；没有补造原先不存在的精确起止收据。其他 red／green 的完整输出和执行收据由 `run_check.py.txt` 留存。
- 原模块 cache 留下目录但部分源码缺失，初次 go test 构建失败，不能当作行为 RED；随后使用新 `.../mod-cache` 下载 go.sum 固定依赖。首次完整失败输出未全部转存，此处不宣称已保存该尝试全部日志。
- 首次重建快照使用本机 Python 不支持的 extractall(filter=...)，之后 Go 因无 go.mod 退出；`pilot/after-program-preparation-failed.*` 保留后者收据／原输出，不当产品失败。改用可信 Git archive 展开后才开始实际探针。
- `pilot/results/`、`pilot/after-*` 是最初边界尚未补齐的中间候选测量；`pilot/full-go-normal.*` 留存完整套件发现 footer 缓存失效的失败。**不把这些结果当最终修复的通过证据。**
- `pilot/candidate-overlay.json` 保存当时哈希；`pilot/sources/*.go.txt` 从修复差异还原并逐个匹配原记录 SHA256，`restored-source-check.json` 证明一致。可在独立 4c93b83 快照复现缺少缓存建立戳／错误首末行合并的中间状态；不覆盖主工作树。
- 最终回归保留旧 footer 断言，不通过改断言掩盖缓存问题。复制释放预留的拒绝原因直接返回，避免并发观察 queue len 的时间差。

## 重放

使用 Go 1.27.4 及固定 go.mod／sum，在全新临时目录展开 4c93b83，覆盖 `candidate-overlay.json` 对应的本提交源文件，并核对 SHA256。再从旧证据复制八个 `latency_diagnostic_*.go.txt` 到临时 internal/ui，去掉 `.txt`；不要复制到用户运行目录。设置新的绝对 `ASD_LATENCY_OUT`，依次执行原探针：

```text
go test ./internal/ui -run '^TestDiagnosticLatencyProgram$' -count=1 -v -timeout 240s
go test ./internal/ui -run '^TestDiagnosticLatencyGestures$' -count=1 -v -timeout 240s
go test ./internal/ui -run '^TestDiagnosticLatencyIdleStress$' -count=1 -v -timeout 90s
go test ./internal/ui -run '^TestDiagnosticLatencyModelCost$' -count=1 -v -timeout 240s
go test ./internal/ui -run '^TestDiagnosticLatencySameSession$' -count=1 -v -timeout 90s
```

原八份探针没有侵入框架或产品源码。输入为 os.Pipe／SGR，实际适配器接 net.Pipe 合成 peer；终点为 Writer 返回。命令到达 peer 不等于 Agent 接受或完成；同连接六阶段只是帧状态，不启动真实子进程。只有 slow-sink-controlled 明确等待 100 ms，普通慢样本不注入该延迟。

不要覆盖本目录；新复测另记时间／版本／系统。后续重放若更换硬件／Go／依赖或关闭采样，必须标记不同条件。Model MemStats／GC 是组件累计成本，不是常驻 RSS；CPU profile 包括 fixture，反馈更快会缩短持续输出的总时长，不能据总样本 CPU 秒宣称等时稳态降幅。

正式源码回归按各收据运行普通／race、vet、go mod verify；Windows 交叉构建设置 GOOS=windows、GOARCH=amd64。针对性测试覆盖 Noop 分配、hover／新帧刷新、复制端点／键／松开／新手势、边缘压力、首末行及取消等待；原程序鼠标、模式／尺寸／切换／输入排空、键盘、Markdown、删除和异常流仍在完整套件中。

## 上游与原生边界

`upstream-sources.json` 固定 xterm.js WriteBuffer 7f598a36753f4d950ee63dc91bd6a92290f7e037、WezTerm 7caaf136e49c7f1785be69403c54a734a6ce6f27 的 mux／config 和 MIT 许可；原实现只阅读，两个许可原文随存，未移植上游代码。固定 Bubble Tea／UV 来源与原探针相同；Context7 索引不是版本升级依据。`source-verification.json` 另固定随包 psmux 的 window_ops.rs，检查首末行滚动与 release 语义；后台源码和二进制未修改。

这里没有验证 Windows Terminal 宿主 scrollbar、外层 ConPTY 背压、真实 Win32 输入、物理像素、原生剪贴板最终选区或 Windows 常驻内存。原生待验包括快速拖选后立即松开时的后台已发布选区／实际剪贴板端点，不能由合成 peer 的坐标回显替代。快照也不是逐次模式事件日志；未观察到的瞬时模式仍是不确定。
