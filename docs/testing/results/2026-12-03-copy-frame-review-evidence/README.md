# 复制帧审查实际证据

[主报告](../2026-12-03-copy-frame-forwarding-review.md)、[复测脚本与命令](../../../../tools/experiments/copy-frame-review/README.md)。只新增报告／隔离探针，无产品行为修改、Windows连接、用户终端或剪贴板访问、部署、推送／发布。结构计数不能替代用户反馈延迟／峰值RSS或原生验收。

| 文件 | 范围 |
| --- | --- |
| [provenance.json](provenance.json) | 工作树基点、109个准备后源码成员重新核对、未插桩native二进制摘要、平台／修改界线 |
| [source-fingerprints.json](source-fingerprints.json) | 本轮审查到的Go／patch／module与最终探针SHA256；初次探针按下述迭代演进，不能宣称所有旧轮次均运行最终版本 |
| [upstream-sources.json](upstream-sources.json) | 21个固定WezTerm源码/文档/许可文件，官方tree blob SHA1＋文件SHA256；新tmux nativecopy三个文件固定URL/SHA256；iTerm2本地selection两个固定官方blob；其余沿[此前核验清单](../2026-12-03-iterm-stream-comparison-evidence/upstream-sources.json) |
| [wire.json](wire.json) | 最终主负载：191×69普通／copy、冻结copy背景输出、500×200、另一个TCP读者暂停；只存bytes/frame/NC/mode/row-change、合成数字与剪贴板记录数量，无原始终端内容。此轮finally正常kill；后加endpoint验证只在queue组执行 |
| [queue.json](queue.json) | 修正后的64次有限突发begin＋真实drag/dump；3完整画面＋62NC；fast最终选区约51.6ms；新连接保留原pane选择；端点关闭验证。旧字段名all_command_snapshots_remain=false是诊断观察，合法NC不算失败；最终脚本改名full_frames_at_least_request_count |
| [queue-paced.json](queue-paced.json) | 间隔20ms的64次同类请求；41完整画面＋26NC／约4.95MB，非无限积压／高水位证明；最终观察时间含主动发送耗时 |
| [slot.json](slot.json) | 精确抽取实际FrameSlot函数＋实际compact模块：1001push→1wake、Arc共享；clipboard／error在writer之前覆盖；合成pad的allocation探针，不是端到端copy量／峰值内存 |
| [checks.json](checks.json) | 既有终端Go合同普通／race各10顶层、36含子测试，0fail/skip；source limits及catalog实际输出 |
| [go-contract.jsonl](go-contract.jsonl)、[go-contract-race.jsonl](go-contract-race.jsonl) | 对应原始Go JSON日志；现有capability／ACK／fallback／损坏／LF／身份／clipboard／Screen合并合同，不是新增Windows运行 |
| [source-limits.txt](source-limits.txt)、[catalog.txt](catalog.txt) | Python源≤500行及目录验证；catalog不执行产品测试，339设计基线不提升 |

保留的探针修正：

- [initial-harness-timeout.json](initial-harness-timeout.json)：探针错误保留socket两秒deadline，自己的reader先timeout，后续0B无效；不是产品空闲错误。正常finally结束自有session。
- [initial-wire-insufficient-mode-counters.json](initial-wire-insufficient-mode-counters.json)：缺少copy/frame-row-change细分，且slow阶段负载未建立，不能用于大窗口慢读结论。双client状态与clipboard记录是有效独立观察，最终轮次又复验。
- [initial-slow-load-not-established.json](initial-slow-load-not-established.json)：补mode计数后，发现yank已退出copy而额外Escape到了shell，下一条合成命令无效；最终改后端mode-only quit、确证500×200输出前进。这些是探针输入错误，未修改产品。
- [initial-queue-empty-selection.json](initial-queue-empty-selection.json)：空行／重复begin未形成期待最终选区，超时而非队列溢出。
- [initial-queue-repeated-begin.json](initial-queue-repeated-begin.json)：补非空行后仍误把重复begin当移动；最终用实际pane-mouse drag通过。两轮finally均验证私有endpoint关闭。
- 首次catalog误传`--check`仅工具调用失败，随后正确`check --generated`通过；记录在provenance，不当产品失败。

原191×69 2,238,384→24,197 B、混合legacy/compact、Unicode/OSC8/search/resize/dense拒绝与完整候选包均引用[原实施证据](../2026-12-03-negotiated-compact-views.md)，不是本轮重新执行。tmux原生分段/partial-escape实验也沿前报告；iTerm2和WezTerm本轮只有固定源码对照，没有GUI/mux运行。Windows纯闲置、writer失败清退、实际系统复制、宿主滚动条、CPU/RSS与完整原生门禁仍待验。
