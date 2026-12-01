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
