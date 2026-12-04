# v2输入mode准备证据

对应[实施记录](../2026-12-04-terminal-mode-preparation.md)、ADR-0097第4.13节。只包含固定源／公开fixture、结构计数、构建指纹和测试输出，不包含用户终端／输入／clipboard正文及其摘要。

- `mode-queue-red/green`：新原队列query API的编译RED与最初81项；最终`verified-native-contract`为84项，含scope／pool／queue／remainder共享policy、自有Unix PTY及受控query，不是Windows API／全局console锁验证。
- `order-red2-source-manifest`及`order-red2-dispatch.rs.gz`：新准备机制配旧候选选择规则的单变量诊断突变，不是产品版本。`real-main-order-confirmed-red`由实际AUTH／Main／raw reader确认后继X先于原Tab；最终首项交接屏障恢复顺序。
- `real-main-query-fixture-not-exercised`：初次Unix PID stub使query未执行的harness失败，不计产品RED；`real-main-order-red`只看到成功标记缺失，比confirmed RED弱，分别保留。
- `real-main-mode-green`：第一次两个用例里Go本地3s先于peer报错，旧测试预期失当，未改变产品预算。`real-main-mode-final`为分开本地／后端时钟后的三个实际Main／PTY通过；最终结构采样以完整all／race及`*-mode-timing`为准。
- `mode-codec-red`、`mode-phase-red/green`：新拒绝常量与安全阶段分型证据，不能把特定peer字符串当可信日志。
- `full1-all.jsonl.gz`／`full1-go-checks`：首轮完整ordinary 2790 pass／2 skip／1 fail，未启动race。`event-duplicate-reproduction`为既有fixture 100次中5 fail；`event-duplicate-gated-green`为消费者屏障后100 pass。未修改产品非法事件拒绝逻辑，不隐去失败。
- `all.jsonl.gz`／`race.jsonl.gz`／`go-checks`：最终2791／2，保留原条件skip。`full1-go-inputs-before`、`before-timer-split`、`before-structural-timing`与最终before／after／check区分Go测试来源，最终823份逐项一致。
- `verified-*-source-manifest`／source-verification／native-builds：80模块与11角色，正常／9个非fault fixture各189文件，fault为190；早期queue／input／integration及RED来源单列，不混为最终来源。
- `exact-key-api-final`（7）／`exact-interrupt-api-final`（6）／`input-contract`（51）：原固定函数惰性API替身及schema／assembly／ledger合同，不与84项重复相加。生成harness保留原MIT notice。
- `windows-products`／`windows-*-build`：Go与正常未注册v2的psmux交叉构建，psmux实际8m07s；未执行、打包升级或安装，不是原生Windows接受。

文本／JSONL与harness材料gzip原样保存；`archive-verification.json`记录逐份解压后与临时原件一致。`SHA256.json`覆盖全部归档文件（不含自身），不对用户终端数据取摘要。Cargo/lib仅属隔离harness，不是新增产品依赖或完整runtime；源按固定ZIP、累计patch与80模块重建。清理审计只在全部已知作业终态后核对本轮映像路径／编译器，无匹配，不做用户进程或安装操作。
