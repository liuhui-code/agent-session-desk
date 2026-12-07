# 终端v2：格式求值的状态观察边界

从本地`ce03e558`接续ADR-0097 §6.11。前轮两个本地提交、updater、会话删除、输入／paste及流／frame修复完整保留。本轮为同步`#()`移出Main的必要代码重构，**还没有接通worker／Main RPC，也没有解除实际Main阻塞**。不推送、发布、连接Windows或操作用户安装／会话。

[原始日志、摘要与复跑方法](2026-12-08-terminal-format-context-evidence/README.md)保存本轮编译差异、完整失败集合及角色边界。11只读匹配本轮3个精确test image为0，不读参数／环境、不结束其他进程，不作全部子树或Windows清理证明。

## 改动与实际入口

同一套原格式解释器的19个函数改为依赖`format_context::Context`。原AppState通过窄adapter提供只读观察，变量getter、搜索、native parser及同步／status cache仍使用原实现；没有重写一套格式语法、克隆AppState或移动原生句柄。shorthand保持原percent转义、无session和pane／window语义；client仍按id排序，窗口／pane循环仍含floats。借用转发保留原`&&AppState`／`&&mut AppState`调用，不要求改上游调用点。

新增Frame携带7项原thread-local求值标志。它在嵌套返回／unwind恢复旧值；active format Scope内的named-buffer名称复制前计费，无Scope保持原合同，不代表已接作业owner。不记录名称、普通输出或输入。未知变量仍与合法空值区分，读失败不能借None伪装未知变量。这不是可序列化AppState／对话上下文，也不是Session/Run或批准权限。

| 入口／组件 | 当前证据 | 尚未完成 |
| --- | --- | --- |
| `format-context.patch`／AppState adapter | 正式prepared source接原解释器及旧Main调用点 | 实际仍在Main上求值 |
| 无AppState provider | 替身提供值／枚举／shell结果，验证解释器可不借原生状态运行 | 不是原生PTY或生产RPC |
| Frame | 7标志、嵌套／unwind、过量名称拒绝 | 尚未跨实际worker／Main消息传递 |
| 同步`#()` | `Context for AppState::shell → format::run_shell_command → Command::output`原路径仍在 | 有界实际作业、单次执行／结果、取消及子进程回收 |
| CONTROL owner／目标 | 原guard／输入及代次保护不变 | 原owner跨作业、观察／完成时的Session/Run／native身份复核 |
| runtime／默认 | 本轮没有替换验收pin、程序或安装；仍是前轮5a7bd5b3材料 | worker及完整本地／Windows门禁通过后推广 |

准备manifest新增`format_context_dispatch = local-only; bounded Main job/RPC not connected`，防止将可编译源码当成已接入异步终端。原700ms双pane `#()`诊断见[前轮记录](2026-12-07-terminal-legacy-input-admission.md)，没有改250ms标准或把替身provider当GREEN。

## 回归

原01构建暴露泛型接口与旧`&&mut AppState`自动deref的差异；它是本轮引入的编译问题，不归入原Rust失败。先用两个显式reborrow在green1验证语义，再用共享／可变借用转发实现保留既有调用，最终未修改window_ops调用点。03初步5个过滤器均实际执行、无零项；具体过滤器和计数见原始日志。正式结果以04构建／07执行为准，`first`／`green1`／`final`／`final2`／`final3`仅为中间源角色，没有手工覆盖最终测试树。

新增6项合同：未选分支不执行、条件／间接展开顺序、窗口／pane／client／目标枚举、合法空值与未知键、嵌套共享／可变借用、7项Frame标志捕获和返回恢复（嵌套unwind样例改变pane／sessionless）、shell输出字面性、同步相同脚本每occurrence分别执行，以及超额Frame名称在复制前失败且后续shell不执行。部分行为在同一测试中断言，不把断言数当测试数；这里的shell结果由无原生句柄provider提供，**没有执行真实子命令来证明异步Main**。

07同时执行原格式测试、CONTROL owner、旧输入预算及新Context合同；05仅Windows完整Rust Main测试目标交叉构建，没有Windows执行。Go源码和依赖没有改变，06按仓库约定运行Go／race／vet／module及结构检查，Go结果大部分来自缓存，不作新一轮原生Go端到端证据。339 catalog只验证目录结构；不是339项产品执行。

## 完整对照结果

07定向212项执行通过，包含原160项格式测试和6项新合同，不与08重复相加。08／09完整Rust为4,844通过、96失败、1 ignored；相对前轮4,838／96／1，失败名称集合完全相同，新增6项通过。原92失败及四项大paste兼容差异保留，没有改原测试、预算或忽略失败。

正式final4 source共272成员，逐项验证manifest SHA256 `7a618f828962b027eef1772935403e28ae2914a53bee73a2d0282c3d21014f34`；Cargo.lock仍为`36d4f0b7c3a141c1baab7b9d1a1810a654d2438a7d084e4ff28a9657a97b6164`。自有Rust最大475行，Python／Go／PowerShell检查通过。06普通／race各2,939 pass／205skip，均23个package报告cached；vet／module verify、10项准备器测试和catalog检查通过。

05Windows Rust完整Main测试目标仅交叉编译，未执行。本轮没有交叉构建新的release runtime、改验收pin或重打Go portable；前轮`5a7bd5b3`／`cabb0636…`材料保持原角色，不能把它们当成本轮Context源码的已执行产物。Windows整包／交互和长时门槛不变。

## 来源与下一条实际接线

固定psmux [20aa1d7254ee93f64dafa059ef89341d9767470a的format.rs](https://github.com/psmux/psmux/blob/20aa1d7254ee93f64dafa059ef89341d9767470a/src/format.rs)为MIT，Copyright (c) 2025 Godwin Sam Josh。`format_context_local`抽取／适配原getter、shorthand及搜索，明确保留原LICENSE／版权归属；trait、Frame和新合同为ASD独立MIT。未复制iTerm2／tmux代码，没有依赖或Cargo.lock升级。

下一条必须将实际CONTROL格式请求接固定作业：保留原owner／permit和限额、懒求值／每occurrence一次、真实结果、相同pane/native／Session/Run身份；worker的状态观察经有界Main消息，不能将整个可变AppState借给线程。真实spawn、stdout后代持有、取消、超限及慢pane公平性均须实际测试。不能只把AppState adapter改成status cache来令同步RED消失。

格式getter／regex及CONTROL结果完整资源计费、copy/search与冻结退出、公平性和四项大paste兼容差异仍是本地待办。Windows整包升级回退、真实键鼠／剪贴板／IME／Agent、慢宿主与8小时原shell闲置恢复单列未验。普通默认与goal仍未完成，ADR门槛不变。
