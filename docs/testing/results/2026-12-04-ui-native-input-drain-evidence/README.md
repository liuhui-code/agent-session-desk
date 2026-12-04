# UI原生排空回执局部证据

对应[报告](../2026-12-04-ui-native-input-drain.md)及ADR-0097第4.16节，基线041ad2b。全部是公开合成输入、Model／worker夹具或结构元数据，无用户会话／form／输入／clipboard／终端正文。源和产物摘要用于构建证明，不对用户数据取摘要。

- `baseline-ui-drain-red`／`baseline-navigation-paste-red`：从固定Git commit薄导出internal＋go.mod／go.sum，叠加归档测试夹具后，实际断言native Drain未调用及导航接管新Paste。不是编译RED或用户Windows现场。
- `unwrapped-hook-classification-red`：同一隔离源上加初始匿名Drain hook，旧可恢复分类导致错误切目标；源码片段与逐文件指纹保留。此未包装hook是瞬时候选，不是基线／发布版原有能力。新包装类型使完成不确定优先终止并安全格式化typed cause。
- 初期`ui-drain-*`／`navigation-paste-red`原始反馈环保留。最初就绪helper仅atomic标志、会等下一条Tea消息；1s不作native延迟。最终改为明确entered广播，固定RED与GREEN重新执行。
- `full1-*`：第一轮完整普通检查2825 pass／2skip／2fail，两项旧连接buffer回归失败即停止，没有运行后续race／vet／module。831输入前后相同。原失败source片段保留，测试期望未降低；接管／执行分离后旧两项及新的native-cap buffer回归通过。
- `ui-drain-matrix-*`／`ui-buffer-drain-green`：实际Model及原worker，12类action、切换／导航／关闭／退出、已提交删除通知及迟到回执；copy／mouse等能力是明确记录标记的替身，不是native交付。当前真正的Go排空／原pane证据另沿[前轮](../2026-12-04-terminal-input-drain-evidence/README.md)，两者不拼成完整runtime端到端。
- `full2-*`是容量修改前一次完整通过（普通／race各2828／2skip），与其831份冻结源及交叉产物分开保存，不作后来容量修复的通过证明。
- `capacity-red`及其source／fixture：故意暂停consumer，在原buffer64项＋resize时拒绝index63；实际Model／queue包络，无native吞吐／OS调度／Windows结论。固定64普通＋1初始化进展格后，新普通不得借格，原鼠标63项／释放规则不放大；`ui-capacity-green`与最终全量另验。归档包含失败时两个产品片段和最终测试，不提高帧／native信用。
- `all`／`race`／`go-checks`：最终源码的两次完整不同检查，各2830 pass／2 Windows条件skip，不合计。模块和vet另列。`go-inputs-*`包含最终832份源／根模块，含归档参考，不是831个产品编译单元。
- `windows-products`与三个build日志：分别exit 0的ASD、terminal和UI测试二进制交叉编译，全部未执行／安装／整包发布。编译测试二进制不算Windows测试运行。
- `runtime-reuse-verification`：80个owned Rust模块、14份prepared源码树／14角色及固定Windows psmux字节与9d881fa匹配；本轮未改／重建Rust。原构建材料沿[9d881fa证据](../2026-12-04-terminal-input-scheduling-evidence/README.md)，不把复用算新构建。

复查RED可在固定041ad2b导出的internal及模块文件上覆盖归档`fixed-red-test-fixture.go`，运行日志中的对应测试；分类RED另外使用归档未包装hook候选片段。`reproduce_baseline.py`保留实际执行参数，逐份source JSON固定输入；已执行副本在任务临时目录，不能当成默认产品或用户环境。

文本／JSONL／源码／harness gzip原样保存，Go片段也以.gz保存，避免形成额外Go package。`archive-verification.json`逐份记录解压后与临时原件一致，`SHA256.json`覆盖所有文件（不含自身）。未新增运行依赖、未复制iTerm2代码；原源MIT notice保持。最终审计只匹配本轮及复用隔离映像，不是全部用户进程／孤儿shell普查。完整Connection／native有序命令、A2／host／delta和Windows门禁仍未完成。
