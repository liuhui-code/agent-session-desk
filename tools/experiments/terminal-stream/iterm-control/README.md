# 原生 tmux 控制协议小探针

只用 Python 标准库和显式本机 tmux；创建唯一临时 HOME、私有 socket、空配置和自有 shell。不连接默认 server，不读取用户配置或会话，不运行 iTerm2 GUI、Agent 或 Windows。脚本不保存终端／协议正文，只留长度／类别／身份与生命周期。

```sh
python3 -B tools/experiments/terminal-stream/iterm-control/probe_tmux.py \
  --tmux /absolute/path/to/tmux --output /tmp/new-owned-probe.json
```

结果文件必须不存在。固定复验版本为本机 tmux 3.3a，其 binary SHA256、原生界线及对应固定官方源码见[研究报告](../../../../docs/testing/results/2026-12-03-iterm-stream-and-tmux-comparison.md)。脚本自有八秒命令预算／8 MiB 诊断行与回复预算不代表 tmux 或 iTerm2 的限额；没有慢消费者 pause-after 的运行验证。正常及失败均只结束本轮私有 socket 的 server。

覆盖 191×69 下 copy 前后 capture、resize、六秒静默、有控制字节的约 2.24 MB 有限输出、不完整 OSC 等待及后续完整序列。native pending 缓存在 timeout 后可能仍非空，必须按实际结果记录，不能猜状态已恢复。首次清理判断错误与后续复验完整留证，不当作上游故障。该脚本不使用上游代码，无新模块依赖；产品代码保持不变。
