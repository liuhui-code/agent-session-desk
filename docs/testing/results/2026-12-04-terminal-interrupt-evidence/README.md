# v2原中断路由作业证据

对应[实施记录](../2026-12-04-terminal-interrupt-delivery.md)、ADR-0097第4.12节及输入合同；仅固定源码、公开fixture、构建指纹和结构输出，没有用户终端／输入／clipboard正文及其摘要。

- `interrupt-queue-red`：新route factory／dispatch尚无入口的编译RED；`interrupt-queue-green`为最初76项，不混成最终结果。
- `late-etx-red`：76 pass／1 fail，确实出现关闭后迟到ETX；`late-etx-green`为添加关闭复核后的77项。最终`verified-native-contract`为78项，含原queue／remainder、三项新合同、共享policy及自有Unix PTY。
- `exact-router-api-final`：6项通过，含1项共享policy。`api-final-main.rs.gz`保留固定上游MIT notice；直接提取原／observed helper，Win32 API和process snapshot均为惰性替身，检查实际函数控制流、调用／mode／legacy差分，不证明Windows模式、PID生存期、信号处理或全局锁公平性。
- `exact-router-api-green`是相同功能的早期临时checker输出，最终以`api-final`及其source／fixture hash为准。
- `exact-key-api-final`：原KEY_EVENT函数及续写7项，含4项共享policy；`input-contract`为51项schema／assembly／ledger／payload合同。不与78／6项相加，不代证ConPTY或Agent。
- `go-control-phase-red/green`：新增安全常量分型的RED／GREEN；`wrong-filter`没有实际执行该测试，不能记通过。最终`all.jsonl.gz`、`race.jsonl.gz`和`go-checks`保留完整检查、两项Windows条件skip及耗时。
- `verified-*-source-manifest`、source-verification、native-builds：最终九角色、186／187文件、77 owned模块逐项匹配。`queue-source`及`late-etx-source`为较早来源，不混成最终代码。
- `windows-products`／`windows-*-build`：正常未注册v2的最终交叉构建，未执行、安装或打包升级。源码／产物hash不能提升原生门禁。
- `go-inputs-before/after/check`：821份仓库Go源码／根模块输入冻结，含归档参考源，不代表产品编译单元数。

原始文本／JSONL和测试harness材料gzip原样保存，`archive-verification.json`逐份记录解压与临时原件一致；`SHA256.json`覆盖全部归档文件（不含自身）。Cargo/lib材料仅属隔离harness，不是新产品依赖或完整后端。最终作业均确认终态后，仅按任务映像路径／编译器审计，无匹配，无用户进程操作或额外强制清理。
