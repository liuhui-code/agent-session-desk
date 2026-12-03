# 终端流与子程序返回探针

仅诊断工具，不是产品依赖，不连接 Windows／Agent 服务，不读取私人配置或历史。

```sh
python3 -B tools/experiments/terminal-stream/probe_backend_idle.py \
  --archive /path/to/psmux-source.zip --output /tmp/asd-idle-probe-new
python3 -B tools/experiments/terminal-stream/probe_shell_return.py \
  --output /tmp/asd-posix-shell-new.json
```

输出路径必须不存在，原证据不覆盖。第一项只用本机 rustc 编译 Alpha 3 固定归档中的原 `is_read_retry`，校验归档／成员／函数 SHA256，检查空闲超时形态与真正重置的分流；不会运行 TCP、Windows 或后端循环。提取函数为 psmux MIT，版权见 [LICENSE](../../../third_party/psmux/LICENSE)。

第二项仅支持 POSIX PTY，使用隔离 HOME／cwd 的 `/bin/sh -i` 和合成 Python 子程序。核对子程序发出 alternate-screen／鼠标／光标进入及退出序列，回到原 shell PID，空闲超过 3 秒再运行命令，正常退出。不会启动真正 Agent，也没有连接产品 UI、psmux、ConPTY 或执行 VT 屏幕解析；不得称为 Windows／产品端到端验证。只保留合成阶段、时长和布尔结果，终端原文不写入报告。失败清理仅针对该探针创建的 shell。

应用内部的 Model/FIFO、PSMux 读取、真实回环 TCP RST、帧边界和代次守卫由 Go 回归分别验证。实际范围、关键失败及 Windows 缺口见[报告](../../../docs/testing/results/2026-12-01-terminal-stream-after-agent.md)。

## 2026-12-03 固定后端真实本机闲置／复制帧探针

`idle_diagnostic_test.go.txt` 是本地 Go overlay 测试源，不编入产品。需要 Go 1.27.4、从固定公开 psmux-source.zip 原样构建的本机后端，测试只在 POSIX 本机执行；Windows 发布 exe 不可直接替代本机探针。固定源／构建／失败前置与实际结果见[专项报告](../../../docs/testing/results/2026-12-03-idle-terminal-stream.md)。没有新增后端产品补丁或依赖，许可证沿 psmux MIT。探针只记录长度、类别、数字 PID／pane 和合成身份，不写终端正文、密钥、端点或帧 JSON。

在仓库根目录，把临时 overlay JSON 的 `Replace` 设为：虚拟绝对路径 `internal/terminal/idle_diagnostic_test.go` → 本 `.txt` 的绝对路径，再显式设置 `ASD_IDLE_BACKEND` 为自有本机 psmux 构建，运行 `go test -overlay /tmp/owned-overlay.json -count=1 -timeout=230s -v -run TestDiagnostic ./internal/terminal`。它创建唯一临时 HOME／namespace／registry、真实 `/bin/sh -i`、禁 warm 和用户配置；15 秒不发刷新，然后每秒刷新到 180 秒，核对原 shell 的数字 PID 和命令回显；无 Agent、真实后端但无 ASD 逻辑 Run，不能称 Windows 默认 PowerShell E2E。

另设 `ASD_IDLE_SECONDS=0 ASD_COPY_PROBE=1`，只跑 `TestDiagnosticPublishedBackendDefaultShellIdle`，是独立的 **191×69 显式 copy-mode 超限对照**，不是闲置通过。完整 dump 只在内存核对 JSON／字段长度，随后丢弃，不保存正文。默认三分钟基线首轮运行的精确源码另归档为 idle-baseline-probe.go.txt；后续添加上述可选对照不追认为基线重跑。脚本不允许选择用户会话，只针对自行创建的临时根；结束只调用该根／namespace 的 kill-session，审计清理须另留结果。
