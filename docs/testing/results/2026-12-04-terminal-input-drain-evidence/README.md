# 输入排空观察证据

对应[报告](../2026-12-04-terminal-input-drain.md)及ADR-0097第4.15节，基线9d881fa。全部公开合成数据，无用户会话、输入、表单、剪贴板或终端正文。源／产物摘要只用于构建证据。

- `drain-public-red`为新增公开API尚不存在的编译RED，不作用户现场故障复现。`drain-public-green`是同一逐阶段测试的GREEN；后续peer／safety日志保留增量回归，不伪造每条都曾在旧产品运行失败。
- `drain-peer-green`／`drain-safety-green`使用合成net.Pipe协议peer及实际Go codec／sender／supervisor，不是完整原生后端。分别确认received、final、credit与Write退出、取消只作用观察、前序快照与单观察者、丢失信用及known-written／uncertain、safe rejection、只读／空排空及明确未发送取消。无额外wire或输入重放。
- `drain-complete-green`含一个真实固定后端认证／Main／pane-writer／Unix PTY用例；900ms停滞是在完整view字节后暂停Write返回，不是实际慢socket／Windows／ConPTY。60ms排空observer deadline之后，原输入和shell身份保留；后续原操作约905ms完成。完整ordinary／race再次独立执行，不累加为更多类别覆盖。
- `all`／`race`／`go-checks`为完整冻结输入的两次不同检查，不合计。Windows PATH/PATHEXT两个条件skip不算Windows运行。vet、模块验证另列。
- `runtime-reuse-verification`逐项重验9d881fa的80个owned模块／14源码树／14隔离角色及Windows psmux字节；本轮未改或重建Rust。原始source manifest／native构建与MIT notice沿[上一证据目录](../2026-12-04-terminal-input-scheduling-evidence/README.md)，不把复用算新构建／新Windows执行。
- `windows-*-build`／`windows-products`仅本轮ASD与终端测试二进制交叉编译。均未运行、安装或整包升级，不是原生Windows接受。
- `go-inputs-*`及`native-drain-timing`保存828份源／根模块冻结和单次结构时点，含归档参考源，不是828个产品编译单元，不是反馈分位数。
- `document-script-failure`记录内联文档脚本在执行前的源编码错误和原串行shell掩盖退出码的边界。保留的明确UTF-8 `update_docs.py`修正后重新生成／检查catalog；该工具失败不计产品RED或通过，Go输入不变。

文本／JSONL和文档harness gzip原样保存，`archive-verification.json`记录逐份解压后与临时原件一致；`SHA256.json`覆盖全部归档文件（不含自身）。本轮不新增运行依赖，不复制iTerm2代码，不修改用户环境。最终审计仅匹配本轮／复用fixture路径，不是全部用户进程或孤儿shell普查。A2全部实际堆／RSS／OS资源、完整UI有序命令、delta和Windows门禁继续开放。
