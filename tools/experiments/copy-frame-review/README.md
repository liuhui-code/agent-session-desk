# 复制转发只读审查探针

配套[报告](../../../docs/testing/results/2026-12-03-copy-frame-forwarding-review.md)。不修改产品，不连接默认 server；仅明确的新临时 HOME／registry、私有 namespace、owned shell／TCP。不是 Windows Terminal、ConPTY、Agent 或 GUI 性能验收。

`probe.py` 限定 macOS：固定 psmux 的非 Windows 系统剪贴板 setter 是 no-op，raw reader 只统计 JSON，不重发 OSC52，也不调用系统 clipboard。**不要放宽平台检查后直接在 Windows 执行 yank 阶段**。输出仅结构计数、合成循环整数及选区坐标；终端／剪贴板正文、密钥、端点均不落盘。结果路径由调用者选私有目录；脚本使用有限合成负载，不依赖真实 Agent。

```sh
python3 -B tools/experiments/copy-frame-review/probe.py \
  --binary /isolated/compact-candidate/psmux --output /tmp/new-wire.json
python3 -B tools/experiments/copy-frame-review/probe.py \
  --binary /isolated/compact-candidate/psmux --queue --output /tmp/new-queue.json
python3 -B tools/experiments/copy-frame-review/probe.py \
  --binary /isolated/compact-candidate/psmux --queue --queue-pace-ms 20 \
  --output /tmp/new-paced-queue.json
python3 -B tools/experiments/copy-frame-review/slot_probe.py \
  --source /isolated/compact-source/psmux-alpha.1 --output /tmp/new-slot.json
```

固定源／binary 摘要见报告；候选从[现有 prepare](../psmux-compact-view/README.md)在新目录重建，不能 patch 活服务。`slot_probe.py` 只在临时目录抽取固定源 `types.rs` 的实际 FrameSlot/register/push/deregister 函数，链接该源独立 MIT `compact_view.rs`，用 rustc 编译，**不打开 socket／剪贴板**。抽取内容 SHA256 与原文件 SHA256 记录在输出。它也用计数分配器测实际 compact 构造、Arc clone 和 ReplyStream 使用的动态格式化表达式；不等于整体 producer/Go 的分配数、memcpy量或峰值RSS。被抽取的上游 MIT 许可沿 [psmux LICENSE](../../../third_party/psmux/LICENSE)，不把抽取代码迁入产品。

nominal 100Hz 不等于实际100Hz；Python sleep／JSON读取／debug producer均影响速率。slow TCP 与慢 Model.Next 是不同层。reply测试用实际一次begin＋后续pane-mouse drag，批量与paced分开；时间含主动发送间隔，不得当用户反馈延迟。64次请求出现NC是合法结果，不要求每次都保存一张全量。运行失败和脚本误用的旧证据保留，不能当成产品故障或丢弃后宣称全通过。

`probe.py` 的 finally 只结束自己创建的 session；最终版本另验证其私有端点停止接受连接，不强杀外部进程。每个Python文件不足500物理行。已有 Go 协商、LF／损坏／身份、clipboard合同用于定向复验，不重复完整发布门禁。
